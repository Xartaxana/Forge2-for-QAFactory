// card: C3-1, C4-15
// Package local confines the free-request writers to the chosen work directory.
package local

import (
	"cmp"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Store struct {
	ApprovedDigest                           string
	WorkInfo                                 os.FileInfo
	Package, Project, Work, Version, Session string
	Request                                  string // the request whose stage writes, "" at the command line: knowledge.answerRule reads it
	Redact                                   func(string) string
	Wait                                     time.Duration
}

var ErrBusy = errors.New("record busy: retry the operation")

// ErrReadLimit means a confined file exceeded the caller's read bound.
var ErrReadLimit = errors.New("work file exceeds read limit")

// ErrSecret means the secret table matches the text: only other words help, a later try does not.
var ErrSecret = errors.New("secret detected: mask the value before recording it")

func (s Store) Check(value string) error {
	if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return errors.New("expected UTF-8 text without NUL")
	}
	// The table runs on the raw text AND on the model view: a key split by U+200E is one key to the model, yet dropping
	// that character can also remove a match the raw text had (`\bbearer` after it), so neither form alone is enough
	// (review t-10622LOQ, finding 1). The third form also drops the zero-width splitters, for this judgment only (N1d).
	// An innocent U+200E is in no match on any form, so it is not refused. A form equal to the one before it is not judged
	// again: plain text costs one table run, as before the three forms (re-review t-10632LOQ R2, 2.5x on 1 MiB).
	v := ModelView(value)
	for i, form := range [...]string{value, v, joined(v)} {
		if i == 1 && form == value || i == 2 && form == v {
			continue
		}
		if s.RedactText(form) != form {
			return ErrSecret
		}
	}
	return nil
}

// RedactJoined is the table on shown text with its zero-width characters dropped, each hit mapped back to the shown text, so
// a key split by U+200B is redacted and an innocent U+200B outside every hit stays shown (Thai text unchanged; N1e). The hits
// are the one changed run between the common head and tail of the joined text and its redaction (the table is a function, its
// spans are not given): a zero-width character between two hits goes with them. The doors that print stored text call it
// after their own redaction: the knowledge view and the install report. It asks RedactText, so a split word is read with its
// value on the next line too.
func (s Store) RedactJoined(shown string) string {
	j := joined(shown)
	if s.Redact == nil || j == shown {
		return shown
	}
	out := s.RedactText(j)
	if out == j {
		return shown
	}
	head, tail := 0, 0
	for head < len(j) && head < len(out) && j[head] == out[head] {
		head++
	}
	for tail < len(j)-head && tail < len(out)-head && j[len(j)-1-tail] == out[len(out)-1-tail] {
		tail++
	}
	from, to := shownAt(shown, head, len(j)-tail)
	return shown[:from] + out[head:len(out)-tail] + shown[to:]
}

// shownAt maps the joined run [from, to) back to shown: from lands after the zero-width characters before its first byte, to
// right after its last byte, so the zero-width characters around the run stay shown; an empty run is an empty run at from.
func shownAt(shown string, from, to int) (f, t int) {
	f, n := len(shown), 0
	for i := 0; i < len(shown); {
		r, w := utf8.DecodeRuneInString(shown[i:])
		if !zeroWidth(r) {
			if from >= n && from < n+w && f == len(shown) {
				f = i + from - n
			}
			if to > n && to <= n+w {
				t = i + to - n
			}
			n += w
		}
		i += w
	}
	if to <= from {
		t = f
	}
	return f, t
}

// joined is text without the characters a model reads through as nothing, every other byte kept as it is (an invalid one too,
// so shownAt maps it back byte for byte). Check judges this form; shown text keeps them outside a hit (RedactJoined).
func joined(text string) string {
	if strings.IndexFunc(text, zeroWidth) < 0 {
		return text
	}
	var b strings.Builder
	for i := 0; i < len(text); {
		r, w := utf8.DecodeRuneInString(text[i:])
		if !zeroWidth(r) {
			b.WriteString(text[i : i+w])
		}
		i += w
	}
	return b.String()
}

// zeroWidth is U+00AD, U+200B, U+2060 or U+FEFF: a splitter of a key to a model, and a word break in Thai and Khmer (U+200B).
func zeroWidth(r rune) bool { return r == 0xAD || r == 0x200B || r == 0x2060 || r == 0xFEFF }

// lineEnds are the breaks other than "\n" that a reader may take for a line end (CommonMark: a lone CR; U+0085, U+2028,
// U+2029; UAX #14: VT, FF; common line splitters: U+001C-U+001E). The one list: toLF folds them, RedactText cuts at them.
const lineEnds = "\r\v\f\x1c\x1d\x1e\u0085\u2028\u2029"

// toLF makes each line end, "\r\n" as one, a "\n".
var toLF = lineEndFolder()

func lineEndFolder() *strings.Replacer {
	pairs := []string{"\r\n", "\n"}
	for _, r := range lineEnds {
		pairs = append(pairs, string(r), "\n")
	}
	return strings.NewReplacer(pairs...)
}

// ModelView is the text as a model reads it: line ends made "\n"; the bidi controls (U+200E, U+200F, U+202A-U+202E,
// U+2066-U+2069), the tag characters (U+E0000-U+E007F) and the control characters (a terminal obeys ESC) dropped; U+200C and U+200D stay, a Persian word needs them.
// The one home: Check here and the knowledge view call it (local cannot import knowledge).
func ModelView(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsControl(r) && r != '\n' && r != '\t', r == 0x200E || r == 0x200F, r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069, r >= 0xE0000 && r <= 0xE007F:
			return -1
		}
		return r
	}, toLF.Replace(text))
}

// Mask is the word a redaction leaves for a secret: its one home, so a redactor's output can be read back (HiddenSpans).
const Mask = "<secret>"

// RedactText is Redact, nil-safe: a reason or a project text printed to the role may quote a secret. It also reads a value
// that stands on the line after its word, by the same table with the two lines asked as one (D-136CWD). What Redact hides
// stays hidden; a redactor that did more than put Mask keeps its own output, no pair read.
func (s Store) RedactText(text string) string {
	if s.Redact == nil {
		return text
	}
	today := s.Redact(text)
	was := HiddenSpans(text, today)
	if Masked(text, was) != today {
		return today
	}
	found := s.pairs(text, was)
	if len(found) == 0 {
		return today
	}
	return Masked(text, append(was, found...))
}

// pairs walks the lines and returns the values, not yet inside a span of was, that the table hides when each stands on one
// line after the last non-blank line before it. No byte is moved: the spans are places in text.
func (s Store) pairs(text string, was []MaskSpan) []MaskSpan {
	var found []MaskSpan
	word := ""
	for at := 0; at < len(text); {
		end, next := len(text), len(text)
		if i := strings.IndexAny(text[at:], "\n"+lineEnds); i >= 0 {
			_, w := utf8.DecodeRuneInString(text[at+i:])
			end, next = at+i, at+i+w
		}
		if line := strings.TrimSpace(text[at:end]); line != "" {
			v := strings.TrimSpace(strings.TrimPrefix(line, "- "))
			to := at + len(strings.TrimRightFunc(text[at:end], unicode.IsSpace))
			// the first span that reaches the value's end is the only one that can hold it
			i, _ := slices.BinarySearchFunc(was, to, func(a MaskSpan, to int) int { return cmp.Compare(a.To, to) })
			hidden := i < len(was) && was[i].From <= to-len(v)
			if word != "" && !hidden && s.paired(word, v) {
				found = append(found, MaskSpan{to - len(v), to})
			}
			word = line
		}
		at = next
	}
	return found
}

// paired says whether the table hides the own characters of the value line v on one line after the key of the word line: the
// whole line when it ends with ":" or "=", of any other line only its last field, such as a scheme word.
func (s Store) paired(word, v string) bool {
	key, open := word, strings.HasSuffix(word, ":") || strings.HasSuffix(word, "=")
	if !open {
		f := strings.Fields(word)
		key = f[len(f)-1]
		key = key[strings.LastIndexAny(key, ":=")+1:] // "x-api-key:demo" is a complete header, no word
	}
	own := valueOwn(v, open)
	if own == "" {
		return false
	}
	pair := s.Redact(key + " " + v)
	if strings.HasSuffix(pair, own) {
		return false
	}
	alone := s.Redact(v) // what the table hides without the word is hidden already
	return alone == Mask || !strings.HasSuffix(pair, alone)
}

// valueOwn is the value's own characters (the last field of v less its opening quotes) when v is a value line, else "": one
// field after an open key (8 or more, or quoted 16 or more) or after another word line (20 or more), or a scheme word and a
// value (20 or more). The lengths and characters are the table's own rows'; a long shape asks for a digit or both cases.
func valueOwn(v string, open bool) string {
	f := strings.Fields(v)
	two := len(f) == 2 && only(f[0], "") && unicode.IsLetter(rune(f[0][0]))
	if len(f) != 1 && !two {
		return ""
	}
	last := f[len(f)-1]
	own := strings.TrimLeft(last, `"'`)
	if !shaped(bare(own), two, open, own != last) {
		return ""
	}
	return own
}

// shaped says whether w, a value less its quotes and padding, has the shape its place asks: after a scheme word, after an
// open key (quoted or not), or after another word line.
func shaped(w string, two, open, quoted bool) bool {
	letter, digit := strings.IndexFunc(w, unicode.IsLetter) >= 0, strings.IndexFunc(w, unicode.IsDigit) >= 0
	long := len(w) >= 20 && (letter && digit || mixed(w))
	plain := only(w, "_+/-")
	switch {
	case two:
		return plain && long
	case open:
		return plain && (letter && digit && len(w) >= 8 || quoted && len(w) >= 16)
	}
	return only(w, "._~+/-") && long
}

// bare is own less one closing comma or semicolon (legal only after a closing quote: bare, the line is code), closing quotes
// and base64 padding; "" for that bare mark, for a trailing "=" that is no padding (a name with its sign) and for a path.
func bare(own string) string {
	w := own
	if n := len(w); n > 0 && (w[n-1] == ',' || w[n-1] == ';') {
		if w = w[:n-1]; !strings.HasSuffix(w, `"`) && !strings.HasSuffix(w, "'") {
			return ""
		}
	}
	w = strings.TrimRight(w, `"'`)
	if p := strings.TrimRight(w, "="); p != w {
		if len(w)-len(p) > 2 || len(w)%4 != 0 || !only(p, "+/") || !mixed(p) {
			return ""
		}
		w = p
	}
	if strings.HasPrefix(w, "/") {
		return ""
	}
	return w
}

// only says whether every character of w is an ASCII letter, a digit or one of more.
func only(w, more string) bool {
	return strings.IndexFunc(w, func(r rune) bool {
		return !(r <= unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) || strings.ContainsRune(more, r))
	}) < 0
}

func mixed(w string) bool {
	return strings.IndexFunc(w, unicode.IsUpper) >= 0 && strings.IndexFunc(w, unicode.IsLower) >= 0
}

// MaskSpan is a run of bytes [From, To) a redaction hides.
type MaskSpan struct{ From, To int }

// HiddenSpans is where out, a redaction of reading, hides it: the redactor gives no spans, so each piece it kept between two
// masks is found in the reading in turn. A piece not found hides the rest of the reading, and a redaction with no mask in it
// (a redactor with another word) hides it whole.
func HiddenSpans(reading, out string) []MaskSpan {
	if out == reading {
		return nil
	}
	pieces := strings.Split(out, Mask)
	if len(pieces) == 1 || !strings.HasPrefix(reading, pieces[0]) {
		return []MaskSpan{{0, len(reading)}}
	}
	var spans []MaskSpan
	at := len(pieces[0])
	for i, piece := range pieces[1:] {
		next := strings.Index(reading[at:], piece)
		if i == len(pieces)-2 { // the last piece is the reading's tail, not its first occurrence
			next = -1
			if strings.HasSuffix(reading[at:], piece) {
				next = len(reading) - at - len(piece)
			}
		}
		if next < 0 {
			return append(spans, MaskSpan{at, len(reading)})
		}
		spans = append(spans, MaskSpan{at, at + next})
		at += next + len(piece)
	}
	return spans
}

// Masked is text with one Mask for each run of overlapping spans, every other byte as it stands.
func Masked(text string, spans []MaskSpan) string {
	slices.SortFunc(spans, func(a, b MaskSpan) int { return cmp.Or(a.From-b.From, a.To-b.To) })
	var b strings.Builder
	at := 0 // past the last hidden byte
	for _, s := range spans {
		if s.From >= at {
			b.WriteString(text[at:s.From])
			b.WriteString(Mask)
		}
		at = max(at, s.To)
	}
	b.WriteString(text[at:])
	return b.String()
}

// Validate each component without following links into another store or the package.
func validate(r *os.Root, name string) error {
	if !fs.ValidPath(name) || !filepath.IsLocal(name) || name == "." || strings.ContainsAny(name, "\\:") {
		return errors.New("expected a relative work file")
	}
	parts := strings.Split(name, "/")
	if PackageName(parts[0]) {
		return errors.New("the installed package is read-only")
	}
	return ordinaryPath(r, parts)
}

// PackageName says whether a first path part names the installed package, which no store opens.
func PackageName(part string) bool {
	lower := strings.ToLower(part)
	return lower == "factory" || strings.HasPrefix(lower, "factory.")
}

// Component is the one rule for a single name inside the work directory: no
// trailing dot or space and no Windows device name, because Windows reads those
// as another file or refuses them (g2 finding 8: a journal ticket was recorded
// that no folder could be made for). Callers outside the store reuse it.
func Component(part string) error {
	if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
		return errors.New("the name ends in . or space; drop it")
	}
	if device(part) {
		return errors.New("the name is a Windows device name; rename it, for example CON-1")
	}
	return nil
}

// device follows Go's internal filepathlite isReservedName: the stem is the part
// before the first dot, with trailing spaces trimmed (so "CON .x" is CON), and
// COM and LPT take a digit 1-9 or a superscript one, two or three.
func device(part string) bool {
	stem := strings.ToUpper(part)
	if i := strings.IndexByte(stem, '.'); i >= 0 {
		stem = stem[:i]
	}
	stem = strings.TrimRight(stem, " ")
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	for _, prefix := range []string{"COM", "LPT"} {
		if rest, ok := strings.CutPrefix(stem, prefix); ok {
			switch rest {
			case "1", "2", "3", "4", "5", "6", "7", "8", "9", "\u00b9", "\u00b2", "\u00b3":
				return true
			}
		}
	}
	return false
}

func ordinaryPath(r *os.Root, parts []string) error {
	// Every component first: the walk below stops at the first name that does not
	// exist yet, which would leave "new/CON" and "new/x." unchecked.
	for _, part := range parts {
		if err := Component(part); err != nil {
			// re-review t-10295PGG F2: the refusal names the part, not only the rule.
			return fmt.Errorf("work path part %q: %w", part, err)
		}
	}
	for i := range parts {
		info, err := r.Lstat(filepath.FromSlash(strings.Join(parts[:i+1], "/")))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if i < len(parts)-1 && !info.IsDir() || i == len(parts)-1 && !info.Mode().IsRegular() {
			return fmt.Errorf("work path %q requires ordinary directories and a regular file", strings.Join(parts[:i+1], "/"))
		}
	}
	return nil
}

func (s Store) access(name string, write bool, fn func(*os.Root, string) error) (err error) {
	info, err := os.Lstat(s.Work)
	if err != nil {
		return err
	}
	if !info.IsDir() || s.WorkInfo != nil && !os.SameFile(info, s.WorkInfo) {
		return errors.New("work root is not an ordinary directory")
	}
	r, err := os.OpenRoot(s.Work)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	opened, err := r.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		return errors.New("work root changed while opening")
	}
	if err = validate(r, name); err != nil {
		return err
	}
	if write {
		if err = r.MkdirAll(filepath.FromSlash(path.Dir(name)), 0700); err != nil {
			return err
		}
	}
	return fn(r, filepath.FromSlash(name))
}

func (s Store) Read(name string) ([]byte, error) {
	var data []byte
	err := s.access(name, false, func(r *os.Root, p string) error {
		var err error
		data, err = r.ReadFile(p)
		return err
	})
	return data, err
}

// ReadBounded uses the same confined read door and never returns a truncated
// record. It reads at most limit+1 bytes from the file.
func (s Store) ReadBounded(name string, limit int64) (data []byte, err error) {
	err = s.access(name, false, func(r *os.Root, p string) error {
		var err error
		data, err = readLimited(r, p, limit)
		return err
	})
	if err != nil {
		return nil, err
	}
	return data, nil
}

// readLimited is the one bounded confined read: ReadBounded and RegularFile
// both go through it, so the limit guard lives once (t-10504LOQ F1: a copy
// lost the MaxInt64 guard and limit+1 wrapped into a silent empty read).
func readLimited(r *os.Root, p string, limit int64) (data []byte, err error) {
	if limit < 1 || limit == 1<<63-1 {
		return nil, errors.New("invalid work file read limit")
	}
	f, err := r.Open(p)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	data, err = io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && int64(len(data)) > limit {
		return nil, ErrReadLimit
	}
	return data, err
}

func fresh(r *os.Root, p string, data []byte) error {
	f, err := r.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	if err = errors.Join(writeErr, f.Close()); err != nil {
		return errors.Join(err, r.Remove(p))
	}
	return nil
}

func (s Store) Create(name string, data []byte) error {
	return s.access(name, true, func(r *os.Root, p string) error { return fresh(r, p, data) })
}

func (s Store) Write(name string, data []byte) error {
	return s.access(name, true, func(r *os.Root, p string) error {
		tmp := p + "." + rand.Text() + ".tmp"
		if err := fresh(r, tmp, data); err != nil {
			return err
		}
		if err := r.Rename(tmp, p); err != nil {
			return errors.Join(err, r.Remove(tmp))
		}
		return nil
	})
}

// Caller holds the record lock. Replacing the complete log preserves the old
// bytes on failure and avoids writing through an existing hard link.
func (s Store) Append(name string, data []byte) error {
	prior, err := s.Read(name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if len(prior) > 0 && prior[len(prior)-1] != '\n' {
		prior = append(prior, '\n')
	}
	return s.Write(name, append(prior, data...))
}

func (s Store) Locked(name string, change func() error) error {
	wait := s.Wait
	if wait == 0 {
		wait = 10 * time.Second
	}
	until := time.Now().Add(wait)
	return s.access(name+".lock", true, func(r *os.Root, p string) (err error) {
		owner := fmt.Appendf(nil, "%d %s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339Nano))
		for {
			err = fresh(r, p, owner)
			if !errors.Is(err, fs.ErrExist) {
				break
			}
			if time.Now().After(until) {
				// g1 F6, g3 seam: a crashed holder leaves the file; the Lead decided no
				// breaking by age or pid, so the error names the lock and the act.
				lock := filepath.Join(s.Work, p)
				return fmt.Errorf("%w: lock %s is held; no factory command running? delete %s", ErrBusy, lock, lock)
			}
			time.Sleep(200 * time.Millisecond)
		}
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, releaseLock(r, p)) }()
		return change()
	})
}

// Unpublish the shared name before deletion. On Windows a deleted name
// can remain unavailable to exclusive creates while other handles close.
// Only remove this owner's retired file, never a successor's live lock.
func releaseLock(r *os.Root, name string) error {
	retired := name + "." + rand.Text() + ".retired"
	if err := r.Rename(name, retired); err != nil {
		return err
	}
	return r.Remove(retired)
}

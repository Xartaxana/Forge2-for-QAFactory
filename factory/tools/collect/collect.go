// card: C4-9

// Package collect keeps the person's words, faults of the factory and a request's paths, doubts and returns in the project, and packs them into one file.
package collect

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"factory/tools/journal"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/paths"
)

// Usage is the command's form, printed with every refusal of a mistyped call.
const Usage = "collect words --file <file> | collect finding [--kind <word>] [--task <id>] --file <file> | collect pack [--questions <word>]"

// Step is one path step; free builds Steps and calls Path (NC).
type Step struct {
	Action string   `json:"action"`
	Read   []string `json:"read"`
	Gap    string   `json:"gap,omitempty"`
}

type pathLine struct {
	Steps   []Step  `json:"steps"`
	Version string  `json:"factory_version"`
	At      string  `json:"at"`
	Story   *string `json:"story"`
	Stage   *string `json:"stage"`
	Group   *string `json:"group"`
	Kind    *string `json:"kind"`
}

// CheckArgs refuses any shape but the command's forms; it opens nothing.
func CheckArgs(args []string) error {
	_, err := parse(args)
	return err
}

// parse reads `words`, `finding` or `pack` with its flags. A kind is never refused; a task is checked for its form only,
// so a finding met outside a request, or of one nobody knows, is not lost.
func parse(args []string) (map[string]string, error) {
	forms := map[string]map[string]bool{"words": {"file": true}, "finding": {"file": true, "kind": true, "task": true}, "pack": {"questions": true}}
	if len(args) > 0 && forms[args[0]] != nil {
		got, rest := local.Options(args[1:], forms[args[0]], true)
		if rest == nil && (args[0] == "pack" || got["file"] != "") {
			if task := got["task"]; task != "" {
				if err := journal.ValidTicket(task); err != nil { // the caller gave a task, not a number
					return nil, local.Usage(strings.Replace(err.Error(), "number", "task", 1), Usage)
				}
			}
			return got, nil
		}
	}
	return nil, local.Usage("collect takes words --file <file>, finding with --file <file>, or pack", Usage)
}

// Run stores the words or the finding of the named file under the work root, or packs what is stored.
func Run(s local.Store, args []string, out io.Writer) error {
	got, err := parse(args)
	if err != nil {
		return err
	}
	if s.Redact == nil {
		return errors.New("secret redaction is unavailable")
	}
	if args[0] == "pack" {
		return pack(s, got["questions"], whoami(), out)
	}
	if args[0] == "finding" {
		return finding(s, got["kind"], got["task"], got["file"], out)
	}
	return words(s, got["file"], out)
}

const maxInput = 1 << 20

// maxFinding bounds a finding's file as it is read: a text of maxInput, each byte at most six in JSON, and its other fields.
const maxFinding = 7 * maxInput

func readInput(path, noun, shorten string) ([]byte, error) {
	text, err := local.ReadText(path, maxInput, noun, shorten)
	if err != nil {
		return nil, err
	}
	if !plain(text) {
		return nil, errors.New("input must be UTF-8 without NUL")
	}
	return []byte(text), nil
}

// plain is the one form of a text in collect/: UTF-8 without NUL.
func plain(v string) bool { return utf8.ValidString(v) && !strings.ContainsRune(v, 0) }

// kinds and gaps are the factory's own words for a finding's kind and a step's gap.
var (
	kinds = []string{"broken", "poor_result", "no_page", "missing"}
	gaps  = []string{"no_page", "partial", "not_found", "file_missing", "fact_missing", "permission_missing", "tool"}
)

// word is one of the known words, matched after trimming and lower case; any other is kept as written, as one cleaned
// line of at most 40 characters (W-779IMT: no word is lost for being unfamiliar).
func word(s local.Store, v string, known ...string) (string, error) {
	v = strings.Join(strings.Fields(v), " ")
	if low := strings.ToLower(v); slices.Contains(known, low) {
		return low, nil
	}
	v, err := clean(s, v)
	if cut(v) != v { // a path or a name cut in half would be known to no later cleaning
		v = newHider(s, whoami(), nil).text(v)
	}
	return cut(v), err
}

// cut is a free word at its limit of 40 characters.
func cut(v string) string {
	if r := []rune(v); len(r) > 40 {
		return string(r[:40])
	}
	return v
}

// Found is one fault of the factory, a `factory_findings` row of RULES.md, and one file of collect/findings; Err says why
// the file could not be read, and then only File is set.
type Found struct {
	File    string `json:"-"`
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Task    string `json:"task"`
	Version string `json:"factory_version"`
	At      string `json:"at"`
	Err     error  `json:"-"`
}

// finding is the one writer of collect/findings. It touches no request, stage or gate, so it works after a stop too.
func finding(s local.Store, kind, task, path string, out io.Writer) error {
	b, err := readInput(path, "finding", "send a shorter sentence")
	if err != nil {
		return err
	}
	written := strings.TrimSpace(string(b))
	text, err := clean(s, written)
	if err != nil {
		return err
	}
	if kind, err = word(s, kind, kinds...); err != nil {
		return err
	}
	if task, err = clean(s, task); err != nil {
		return err
	}
	row := Found{Kind: cmp.Or(kind, "other"), Text: text, Task: task, Version: s.Version, At: time.Now().UTC().Format(time.RFC3339Nano)}
	if _, err = writeRow(s, "findings", row); err != nil {
		return err
	}
	if text != written {
		_, err = fmt.Fprintln(out, "A secret or a mail address was removed from your sentence.")
	}
	return err
}

// Findings is the one reader of collect/findings: every file, oldest first by the stamp and number in its name, an
// unreadable one in its place with its cause. An absent folder is no finding; an unreadable one is an error.
func Findings(s local.Store) ([]Found, error) {
	names, err := list(s, "findings")
	if err != nil {
		return nil, err
	}
	var out []Found
	for _, name := range names {
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		var f Found
		b, err := s.ReadBounded("collect/findings/"+name, maxFinding)
		if err == nil {
			err = json.Unmarshal(b, &f)
		}
		if err == nil && f.Text == "" {
			err = errors.New("holds no finding")
		}
		if err != nil {
			f = Found{Err: err}
		}
		f.File = name
		out = append(out, f)
	}
	return out, nil
}

// list is the one lister of a collect folder, oldest first by the stamp and number in a name. An absent folder lists
// nothing; a link or a file in its place, or in collect's, is an error and never an empty list.
func list(s local.Store, dir string) ([]string, error) {
	path := s.Work
	for _, part := range []string{"collect", dir} {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		if err == nil && !info.IsDir() {
			err = fmt.Errorf("collect/%s is a link or not a folder", dir)
		}
		if err != nil {
			return nil, err
		}
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	slices.SortFunc(names, func(a, b string) int { // the stamps have one length, so a longer name holds a larger number
		as, _, _ := strings.Cut(a, "-")
		bs, _, _ := strings.Cut(b, "-")
		return cmp.Or(cmp.Compare(as, bs), cmp.Compare(len(a), len(b)), cmp.Compare(a, b))
	})
	return names, nil
}

func words(s local.Store, path string, out io.Writer) error {
	b, err := readInput(path, "words", "send shorter words")
	if err != nil {
		return err
	}
	redacted := mask(s, string(b))
	if len(redacted) > maxInput {
		return errors.New("the words with secrets removed exceed 1 MiB: send shorter words")
	}
	if !plain(redacted) {
		return errors.New("invalid redacted words")
	}
	if err = s.Check(redacted); err != nil {
		return errors.New("redacted words still contain sensitive data")
	}
	if _, err = create(s, "words", "-request.txt", []byte(redacted)); err != nil {
		return err
	}
	if redacted != string(b) {
		_, err = fmt.Fprintln(out, "A secret or a mail address was removed from your words.")
	}
	return err
}

// Path normalizes the steps and writes the one path file; it returns the file's project-relative
// slash path. Free calls it: one writer per collect file.
func Path(s local.Store, story string, steps []Step) (string, error) {
	index, err := pagescheck.ReadIndex(s.Package)
	if err != nil {
		return "", err
	}
	if err = normalize(s, index, steps); err != nil {
		return "", err
	}
	now := time.Now().UTC()
	if err = checkAll(s, s.Version, story); err != nil {
		return "", err
	}
	resolved, err := storyForFile(s, story)
	if err != nil {
		return "", err
	}
	line := pathLine{Steps: steps, Version: s.Version, At: now.Format(time.RFC3339Nano), Story: optional(resolved)}
	return writeRow(s, "paths", line)
}

// writeRow is the one tail of a collect file: the row as one JSON line, created, returned project-relative.
func writeRow(s local.Store, dir string, row any) (string, error) {
	b, err := json.Marshal(row)
	if err != nil {
		return "", err
	}
	name, err := create(s, dir, ".json", append(b, '\n'))
	if err != nil {
		return "", err
	}
	return paths.WorkRel(s.Project, s.Work, name)
}

// checkAll refuses the first value that carries a secret; the order is the caller's.
func checkAll(s local.Store, values ...string) error {
	for _, v := range values {
		if err := s.Check(v); err != nil {
			return err
		}
	}
	return nil
}

// emailRe is a backstop only: masking names and other personal data is the planner's work, said in
// its brief (W-593LOQ); a mail address the planner left in must not reach the collector.
var emailRe = regexp.MustCompile(`[\p{L}\p{N}._%+-][\p{L}\p{N}._%+'!#$&*?^~-]*(?:@|%40)[\p{L}\p{N}_-]+(\.[\p{L}\p{N}_-]+)+`)

// \p{L} so an address with Cyrillic or other non-Latin letters is masked too (F6).

// doubtRow is the doubt file's one shape.
type doubtRow struct {
	Between       string `json:"between"`
	Why           string `json:"why"`
	RequestMasked string `json:"request_masked"`
}

// Doubt masks and redacts the three texts again and writes the one doubt file; it returns the file's
// project-relative path. Free calls it; as the one writer of a doubt file it holds the required field itself (review t-10383LOQ N1).
func Doubt(s local.Store, between, why, requestMasked string) (string, error) {
	if strings.TrimSpace(requestMasked) == "" {
		return "", errors.New("doubt needs request_masked: the request with names and personal data masked")
	}
	row := doubtRow{between, why, requestMasked}
	for _, v := range []*string{&row.Between, &row.Why, &row.RequestMasked} {
		c, err := clean(s, *v)
		if err != nil {
			return "", err
		}
		*v = c
	}
	return writeRow(s, "doubt", row)
}

// mask hides secrets and mail addresses. The secret table reads first: the address mask would eat the `@` by which a
// password in a link is known.
func mask(s local.Store, v string) string {
	return s.RedactText(emailRe.ReplaceAllString(s.RedactText(v), "[masked]"))
}

// clean is the one mask and check step of a collect text: a new mask pattern reaches every writer.
func clean(s local.Store, v string) (string, error) {
	v = mask(s, v)
	return v, s.Check(v)
}

type returnRow struct {
	Stage    string   `json:"stage"`
	Group    int      `json:"group"`
	Problems []string `json:"problems"`
	Version  string   `json:"factory_version"`
	At       string   `json:"at"`
}

// Return keeps the problem lines a gate sent back to the agent (W-675LOQ: run n7-20's return text was found only in
// transcripts); masked and redacted like a doubt, one file under collect/return, returned as a project-relative path.
// Free is its one caller; no CLI action reads or writes it.
func Return(s local.Store, stage string, group int, problems []string) (string, error) {
	if len(problems) == 0 {
		return "", errors.New("a return needs at least one problem line")
	}
	row := returnRow{Stage: stage, Group: group, Version: s.Version, At: time.Now().UTC().Format(time.RFC3339Nano)}
	if err := checkAll(s, stage, s.Version); err != nil {
		return "", err
	}
	for _, p := range problems {
		c, err := clean(s, p)
		if err != nil {
			return "", err
		}
		row.Problems = append(row.Problems, c)
	}
	return writeRow(s, "return", row)
}

// A free path is evidence even if its ticket cannot be read or resolved.
func storyForFile(s local.Store, story string) (string, error) {
	if story == "" {
		return "", nil
	}
	value, err := journal.ResolveTicket(s, story)
	if err != nil {
		// PathEnd resolves again under the journal lock and records the outcome.
		return "", nil
	}
	return value, s.Check(value)
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ignore keeps collect/ out of the project's repository whatever its ignore rules say (W-848CWD). A file of 0 bytes is a
// cut write and is filled; anything else that stands there is a person's and stays.
func ignore(s local.Store) error {
	const name = "collect/.gitignore"
	info, err := os.Lstat(filepath.Join(s.Work, filepath.FromSlash(name)))
	if err == nil {
		if info.Mode().IsRegular() && info.Size() == 0 {
			return s.Write(name, []byte("*\n"))
		}
		return nil
	}
	if err = s.Create(name, []byte("*\n")); errors.Is(err, os.ErrExist) { // another command was first
		return nil
	}
	return err
}

// create makes the ignore file before the record, so git never has one to take; tail is the name after its number.
func create(s local.Store, dir, tail string, b []byte) (string, error) {
	if err := ignore(s); err != nil {
		return "", err
	}
	stamp := time.Now().UTC().Format("20060102T150405Z")
	for n := 1; ; n++ {
		name := fmt.Sprintf("collect/%s/%s-%d%s", dir, stamp, n, tail)
		if err := s.Create(name, b); err != nil {
			if errors.Is(err, os.ErrExist) {
				continue
			}
			return "", err
		}
		return name, nil
	}
}

func normalize(s local.Store, index pagescheck.Index, steps []Step) error {
	if len(steps) == 0 {
		return errors.New("name at least one step")
	}
	for i := range steps {
		gap, err := word(s, steps[i].Gap, gaps...)
		if err != nil {
			return err
		}
		steps[i].Gap = gap
		if err = checkAll(s, append([]string{steps[i].Action}, steps[i].Read...)...); err != nil {
			return err
		}
		action, err := resolveAction(s, index.Actions, steps[i].Action)
		if err != nil {
			return err
		}
		steps[i].Action = action
		if steps[i].Read == nil {
			steps[i].Read = []string{}
		}
		for j, page := range steps[i].Read {
			id, err := resolvePage(s, index.Pages, page)
			if err != nil {
				return err
			}
			steps[i].Read[j] = id
		}
	}
	return nil
}

func resolveAction(s local.Store, actions []pagescheck.Action, value string) (string, error) {
	for _, a := range actions {
		if value == a.ID || value == a.Text {
			return a.ID, nil
		}
	}
	if strings.HasPrefix(value, "other: ") && strings.TrimSpace(strings.TrimPrefix(value, "other: ")) != "" {
		if err := s.Check(value); err != nil {
			return "", err
		}
		return value, nil
	}
	return "", fmt.Errorf("unknown action %q; use an actions id or its text, or other: <words>", value)
}

func resolvePage(s local.Store, pages []pagescheck.Page, value string) (string, error) {
	// A pointer is an id, the index's file string, or a path: absolute, or relative to the project.
	candidate := filepath.FromSlash(value)
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(s.Project, candidate)
	}
	for _, p := range pages {
		if value == p.ID || value == p.File {
			return p.ID, nil
		}
		name, ok := pagescheck.PagePath(p.File)
		if !ok {
			continue
		}
		rel, same, err := paths.Rel(filepath.Join(s.Package, filepath.FromSlash(name)), candidate)
		if err != nil {
			return "", fmt.Errorf("page %q: %w", value, err)
		}
		if same && rel == "." {
			return p.ID, nil
		}
	}
	return "", fmt.Errorf("unknown page %q; use a page id or path of craft-pages.yaml", value)
}

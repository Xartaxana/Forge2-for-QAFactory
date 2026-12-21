// card: L-343JGZ (node N1b-1)

// Package hook judges the literal write positions of a shell command's text. shell.go reads
// a dialect row and nothing else: no shell, tool or harness name lives here (axis 8, C1-2).
//
// What the reader reads: a simple command (prefix words, the command word, options, operands and
// redirects), commands joined by the dialect's separators, quotes, escapes, comments and heredocs.
// A literal operand of a writer the rows name, in that form, is a position, or the text is
// unjudged. Everything else a shell's grammar allows (a subshell, a substitution, a variable, a
// glob, a function, an alias, a command string given to another program, a writer the rows do
// not name) is the remainder of F1 and is never chased by a new rule here. Two forms are not read, named
// here once: a value glued to a short option or an option-shaped operand after the end-of-options
// mark, and a directory change inside a pipeline or a background command. Two false reds stay: an
// option's value read as an operand is listed as a position (a size or a date given to an option);
// the judge refuses an unsure call, the safe way.
package hook

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	hostadapter "factory/tools/host_adapter"
)

type kind int

const (
	word kind = iota
	sep
	redir
	read // a redirect whose target is consumed, not a position
	here
)

type token struct {
	text string
	lit  bool // no expansion character outside a literal quote: the text is the path
	kind kind
}

// Positions lists the literal write positions of one command text, relative ones joined to cwd
// with "/" and never cleaned (a ".." segment stays visible to the judge). A `root` row's verb
// yields root, the project root the caller holds. unjudged is true when the text cannot be read
// as the dialect writes it (unknown dialect, unbalanced quote, a trailing escape, an
// unterminated heredoc, a redirect with no target, a `chdir` or prefix the reader cannot follow,
// a `~` word, a `root` row with an empty root): the caller is unsure, and an unsure bound call is
// refused. A variable, glob, subshell or command-string operand is not a literal position: it is
// the remainder of the text reader (F1), not a reason to chase more rules.
func Positions(d hostadapter.Dialect, text, cwd, root string) (paths []string, unjudged bool) {
	if d.Unknown != "" || len(d.Writers) == 0 {
		return nil, true
	}
	s := scan(d, text, cwd, root)
	return s.out, s.bad
}

// Commands is the command split of one command text, read once for every caller (a second splitter beside it refused an honest
// answer that named a command in a heredoc or a quoted operand): for each simple command its words after the prefix words, the
// command word first, a quoted operand one word, heredoc bodies and comments dropped. unjudged is Positions' signal; a dialect
// with no reader rows yields no commands and unjudged.
func Commands(d hostadapter.Dialect, text, cwd, root string) (cmds [][]string, unjudged bool) {
	if d.Unknown != "" || len(d.Writers) == 0 {
		return nil, true
	}
	s := scan(d, text, cwd, root)
	return s.cmds, s.bad
}

// scan reads every command of the text in order: Positions keeps what they write, Commands what they are.
func scan(d hostadapter.Dialect, text, cwd, root string) *scanner {
	toks, bad := lex(d, strings.TrimPrefix(text, "\xef\xbb\xbf"))
	s := &scanner{d: d, cwd: cwd, root: root, bad: bad}
	var cmd []token
	for _, t := range toks {
		if t.kind != sep {
			cmd = append(cmd, t)
			continue
		}
		s.command(cmd)
		cmd = nil
	}
	s.command(cmd)
	return s
}

func operators(d hostadapter.Dialect) []token {
	var ops []token
	for _, s := range d.Separators {
		ops = append(ops, token{text: s, kind: sep})
	}
	for _, s := range d.Redirects {
		ops = append(ops, token{text: s, kind: redir})
	}
	for _, s := range d.Reads {
		ops = append(ops, token{text: s, kind: read})
	}
	ops = append(ops, token{text: d.Heredoc, kind: here})
	ops = slices.DeleteFunc(ops, func(o token) bool { return o.text == "" })
	// longest first, so ">>" is not read as ">" twice
	slices.SortStableFunc(ops, func(a, b token) int { return cmp.Compare(len(b.text), len(a.text)) })
	return ops
}

// match finds the operator at the head of rest; one that starts with a letter or digit ("2>")
// opens a word only, so "a2>b" keeps its "a2".
func match(ops []token, rest string, inWord bool) (token, bool) {
	for _, o := range ops {
		first, _ := utf8.DecodeRuneInString(o.text)
		if strings.HasPrefix(rest, o.text) && !(inWord && (unicode.IsLetter(first) || unicode.IsDigit(first))) {
			return o, true
		}
	}
	return token{}, false
}

// lexer splits text into words and operators, unquoting once. A heredoc's delimiter and body are
// dropped (the body is data, not commands), and so is a comment.
type lexer struct {
	d         hostadapter.Dialect
	ops       []token
	s         string
	i         int
	w         strings.Builder
	in, lit   bool // a word is open; no expansion character so far
	wantDelim bool
	quote     string
	pending   []string
	toks      []token
	bad       bool
}

func lex(d hostadapter.Dialect, s string) ([]token, bool) {
	l := &lexer{d: d, ops: operators(d), s: s, lit: true}
	for l.i < len(l.s) {
		l.step()
	}
	l.flush()
	return l.toks, l.bad || l.quote != "" || len(l.pending) > 0 || l.wantDelim
}

func (l *lexer) flush() {
	if !l.in {
		return
	}
	if l.wantDelim {
		l.pending, l.wantDelim = append(l.pending, l.w.String()), false
	} else {
		l.toks = append(l.toks, token{text: l.w.String(), lit: l.lit})
	}
	l.w.Reset()
	l.in, l.lit = false, true
}

// step reads one unit at the head of the rest of the text.
func (l *lexer) step() {
	rest := l.s[l.i:]
	r, n := utf8.DecodeRuneInString(rest)
	expanding := l.quote == "" || slices.Contains(l.d.Expanding, l.quote)
	switch {
	case l.quote != "" && strings.HasPrefix(rest, l.quote):
		l.i, l.quote = l.i+len(l.quote), ""
	case !expanding:
		l.w.WriteString(rest[:n])
		l.i += n
	case l.d.Escape != "" && strings.HasPrefix(rest, l.d.Escape):
		l.escape(rest)
	case l.quote != "":
		l.char(rest[:n], r)
	case unicode.IsSpace(r) && !strings.HasPrefix(rest, "\n"):
		l.flush()
		l.i += n
	case !l.in && l.d.Comment != "" && strings.HasPrefix(rest, l.d.Comment):
		l.i += strings.IndexByte(rest+"\n", '\n')
	default:
		l.plain(rest, r, n)
	}
}

func (l *lexer) char(c string, r rune) {
	l.w.WriteString(c)
	l.lit = l.lit && !strings.ContainsRune(l.d.Dynamic, r)
	l.i += len(c)
}

// escape reads the escape at the head of rest. An escape before a newline drops both. Inside a
// quote it guards the quote, itself and the `dynamic` characters; before any other it stays.
func (l *lexer) escape(rest string) {
	next := rest[len(l.d.Escape):]
	if next == "" {
		l.bad, l.i = true, len(l.s)
		return
	}
	l.i += len(l.d.Escape)
	if strings.HasPrefix(next, "\n") {
		l.i++
		return
	}
	l.in = true
	if l.quote != "" && !l.guards(next) {
		l.w.WriteString(l.d.Escape)
		return
	}
	_, m := utf8.DecodeRuneInString(next)
	l.w.WriteString(next[:m])
	l.i += m
}

func (l *lexer) guards(next string) bool {
	r, _ := utf8.DecodeRuneInString(next)
	return strings.HasPrefix(next, l.quote) || strings.HasPrefix(next, l.d.Escape) || strings.ContainsRune(l.d.Dynamic, r)
}

// plain reads a character outside a quote: a quote mark, an operator or a word character.
func (l *lexer) plain(rest string, r rune, n int) {
	if q := slices.IndexFunc(l.d.Quotes, func(q string) bool { return q != "" && strings.HasPrefix(rest, q) }); q >= 0 {
		l.quote, l.in = l.d.Quotes[q], true
		l.i += len(l.quote)
		return
	}
	if o, ok := match(l.ops, rest, l.in); ok {
		l.operator(o)
		return
	}
	l.in = true
	l.char(rest[:n], r)
}

func (l *lexer) operator(o token) {
	l.flush()
	l.bad = l.bad || l.wantDelim
	l.i += len(o.text)
	switch {
	case o.kind == here:
		l.wantDelim = true
	case o.kind == redir:
		l.redirect(o)
	case o.text == "\n" && len(l.pending) > 0:
		after, ok := skipBodies(l.s[l.i:], l.pending)
		l.i, l.pending, l.bad = len(l.s)-len(after), nil, l.bad || !ok
		l.toks = append(l.toks, token{text: o.text, kind: sep})
	default:
		l.toks = append(l.toks, token{text: o.text, kind: o.kind})
	}
}

// redirect emits a redirect token, unless the fd_dup mark and digits follow (2>&1 duplicates a
// descriptor and writes no file); a mark and a word (>&f) is a redirect to the file f.
func (l *lexer) redirect(o token) {
	rest := l.s[l.i:]
	if l.d.FdDup != "" && strings.HasPrefix(rest, l.d.FdDup) {
		l.i += len(l.d.FdDup)
		digits := len(rest[len(l.d.FdDup):]) - len(strings.TrimLeft(rest[len(l.d.FdDup):], "0123456789"))
		if digits > 0 {
			l.i += digits
			return
		}
	}
	l.toks = append(l.toks, token{text: o.text, kind: o.kind})
}

// skipBodies drops one heredoc body per delimiter; false when a terminator never comes.
func skipBodies(s string, delims []string) (string, bool) {
	for _, delim := range delims {
		for done := false; !done; {
			if s == "" {
				return "", false
			}
			line, after, _ := strings.Cut(s, "\n")
			s, done = after, strings.TrimRight(line, "\r") == delim
		}
	}
	return s, true
}

// scanner reads the commands of one text in order; cwd moves with a `chdir` command.
type scanner struct {
	d         hostadapter.Dialect
	cwd, root string
	out       []string
	cmds      [][]string // each command's words after the prefix words, for Commands
	bad       bool
}

// command reads one command's tokens: redirect targets, then the prefix words, then the first
// writer row that fits.
func (s *scanner) command(cmd []token) {
	words := s.unwrap(s.targets(cmd))
	if len(words) == 0 {
		return
	}
	s.cmds = append(s.cmds, texts(words))
	name := Base(words[0].text)
	args := words[1:]
	if slices.Contains(s.d.Chdir, name) {
		s.chdir(args)
		return
	}
	for _, w := range s.d.Writers {
		if slices.Contains(w.Cmd, name) && fits(w, args) {
			s.apply(w, args)
			return
		}
	}
}

// Base is a command word without its folder, whichever separator the text writes: the one cut of a command word, for the writer
// rows here and the person-only match in hook.go.
func Base(word string) string { return word[strings.LastIndexAny(word, `/\`)+1:] }

func texts(words []token) []string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w.text
	}
	return out
}

// targets lists a redirect's target as a position (a `reads` target is only consumed) and
// returns the plain words.
func (s *scanner) targets(cmd []token) (words []token) {
	for i := 0; i < len(cmd); i++ {
		switch {
		case cmd[i].kind == word:
			words = append(words, cmd[i])
		case i+1 >= len(cmd) || cmd[i+1].kind != word:
			s.bad = true
		default:
			if cmd[i].kind == redir {
				s.add(cmd[i+1])
			}
			i++
		}
	}
	return words
}

// unwrap drops the leading prefix words and NAME=value words; a listed prefix followed by its
// own option cannot be followed, so the text is unjudged.
func (s *scanner) unwrap(w []token) []token {
	for len(w) > 0 {
		listed := slices.Contains(s.d.Prefixes, w[0].text)
		if !listed && !assign(w[0].text) {
			break
		}
		w = w[1:]
		if listed && len(w) > 0 && isOption(w[0].text) {
			s.bad = true
		}
	}
	return w
}

func assign(s string) bool {
	i := strings.IndexByte(s, '=')
	return i > 0 && !unicode.IsDigit(rune(s[0])) && !strings.ContainsFunc(s[:i], func(r rune) bool {
		return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func isOption(s string) bool { return strings.HasPrefix(s, "-") && len(s) > 1 }

// cluster is a short option group such as "-rt": a dash and ASCII letters only.
func cluster(s string) bool {
	return len(s) > 1 && s[0] == '-' && s[1] != '-' && !strings.ContainsFunc(s[1:], func(r rune) bool {
		return r >= 0x80 || !unicode.IsLetter(r)
	})
}

// resolve joins a literal operand to cwd; a `~` word is not a place the text names, so unjudged.
func (s *scanner) resolve(t token) (string, bool) {
	if strings.HasPrefix(t.text, "~") {
		s.bad = true
		return "", false
	}
	if !t.lit || t.text == "" { // an empty operand names no file
		return "", false
	}
	return join(s.cwd, t.text), true
}

func (s *scanner) add(t token) {
	if p, ok := s.resolve(t); ok && !slices.Contains(s.d.Sinks, p) {
		s.out = append(s.out, p)
	}
}

func (s *scanner) chdir(args []token) {
	if len(args) != 1 || args[0].text == "-" {
		s.bad = true
		return
	}
	if p, ok := s.resolve(args[0]); ok {
		s.cwd = p
	} else {
		s.bad = true
	}
}

// argv is one command's arguments split by the row that reads them.
type argv struct {
	ops, vals            []token // operands; values of the row's flag
	scripted, ended, bad bool
}

func (s *scanner) parse(w hostadapter.Writer, args []token) (p argv) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case p.ended:
			p.ops = append(p.ops, a)
		case s.d.EndOfOptions != "" && a.text == s.d.EndOfOptions:
			p.ended = true
		case !isOption(a.text):
			p.ops = append(p.ops, a)
		default:
			i += s.option(&p, w, args, i)
		}
	}
	return p
}

// option reads one option word and returns how many following words it took as its value.
func (s *scanner) option(p *argv, w hostadapter.Writer, args []token, i int) (used int) {
	a := args[i]
	if w.Skip > 0 && slices.ContainsFunc(s.d.ScriptFlags, func(f string) bool { return strings.HasPrefix(a.text, f) }) {
		p.scripted = true // the script rides in an option, so no operand is the script
		if slices.Contains(s.d.ScriptFlags, a.text) {
			return 1
		}
		return 0
	}
	v, next, ok := carries(w.Flag, a)
	switch {
	case !ok:
	case !next:
		p.vals = append(p.vals, v)
	case i+1 < len(args):
		p.vals, used = append(p.vals, args[i+1]), 1
	default:
		p.bad = true
	}
	return used
}

// carries says whether option a is one of the row's flags: "-t" or "--long" takes the next word,
// "--long=v" holds the value v, and a short group ending in the letter ("-rt") takes the next word.
func carries(flags []string, a token) (v token, next, ok bool) {
	for _, f := range flags {
		switch {
		case a.text == f:
			return v, true, true
		case strings.HasPrefix(f, "--") && strings.HasPrefix(a.text, f+"="):
			return token{text: a.text[len(f)+1:], lit: a.lit}, false, true
		case len(f) == 2 && cluster(a.text) && strings.HasSuffix(a.text, f[1:]):
			return v, true, true
		}
	}
	return v, false, false
}

// apply adds the positions a fitting row names.
func (s *scanner) apply(w hostadapter.Writer, args []token) {
	if w.At == "root" {
		s.bad = s.bad || s.root == ""
		if s.root != "" {
			s.out = append(s.out, s.root)
		}
		return
	}
	p := s.parse(w, args)
	s.bad = s.bad || p.bad
	for _, t := range p.vals {
		s.add(t)
	}
	switch w.At {
	case "all":
		skip := w.Skip
		if p.scripted {
			skip = 0
		}
		for _, t := range p.ops[min(skip, len(p.ops)):] {
			s.add(t)
		}
	case "last":
		if len(p.ops) > 0 {
			s.add(p.ops[len(p.ops)-1])
		}
	}
}

// fits says whether a writer row applies to these arguments: a `root` verb is any operand equal
// to the verb's words (a verb with a flag needs the flag too); a `when` flag is a prefix, or a
// letter inside a short group.
func fits(w hostadapter.Writer, args []token) bool {
	has := func(s string) bool { return slices.ContainsFunc(args, func(a token) bool { return a.text == s }) }
	switch w.At {
	case "flag":
		return slices.ContainsFunc(args, func(a token) bool { _, _, ok := carries(w.Flag, a); return ok })
	case "root":
		return slices.ContainsFunc(w.Verbs, func(v string) bool {
			return !slices.ContainsFunc(strings.Fields(v), func(f string) bool { return !has(f) })
		})
	}
	return len(w.When) == 0 || slices.ContainsFunc(args, func(a token) bool {
		return slices.ContainsFunc(w.When, func(p string) bool { return flagged(a.text, p) })
	})
}

func flagged(a, p string) bool {
	return strings.HasPrefix(a, p) || len(p) == 2 && cluster(a) && strings.Contains(a, p[1:])
}

// drive is an ASCII letter and a colon, then a separator or the end of the word.
func drive(p string) bool {
	return len(p) > 1 && p[1] == ':' && p[0] < 0x80 && unicode.IsLetter(rune(p[0])) &&
		(len(p) == 2 || p[2] == '/' || p[2] == '\\')
}

func join(cwd, p string) string {
	if cwd == "" || strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) || drive(p) {
		return p
	}
	if p == "." {
		return cwd
	}
	return strings.TrimRight(cwd, "/") + "/" + p
}

// card: L-343JGZ (node N1b-1)

// Package hook judges the literal write positions of a shell command's text. shell.go reads
// a dialect row and nothing else: no shell, tool or harness name lives here (axis 8, C1-2).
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
	here
)

type token struct {
	text string
	lit  bool // no expansion character outside a literal quote: the text is the path
	kind kind
}

type op struct {
	text string
	kind kind
}

// Positions lists the literal write positions of one command text, relative ones joined to cwd
// with "/" and never cleaned (a ".." segment stays visible to the judge). unjudged is true when
// the text cannot be read as the dialect writes it (unknown dialect, unbalanced quote, a
// trailing escape, an unterminated heredoc, a redirect with no target): the caller is unsure,
// and an unsure bound call is refused. A variable, glob, subshell or `sh -c` operand is not a
// literal position: it is the residual of the text reader (F1), not a reason to chase more rules.
func Positions(d hostadapter.Dialect, text, cwd string) (paths []string, unjudged bool) {
	if d.Unknown != "" || len(d.Writers) == 0 {
		return nil, true
	}
	toks, bad := lex(d, strings.TrimPrefix(text, "\uFEFF"))
	var cmd []token
	run := func() {
		got, b := scan(d, cmd, cwd)
		paths, bad, cmd = append(paths, got...), bad || b, nil
	}
	for _, t := range toks {
		if t.kind == sep {
			run()
		} else {
			cmd = append(cmd, t)
		}
	}
	run()
	return paths, bad
}

func operators(d hostadapter.Dialect) []op {
	var ops []op
	for _, s := range d.Separators {
		ops = append(ops, op{s, sep})
	}
	for _, s := range d.Redirects {
		ops = append(ops, op{s, redir})
	}
	ops = append(ops, op{d.Heredoc, here})
	ops = slices.DeleteFunc(ops, func(o op) bool { return o.text == "" })
	// longest first, so ">>" is not read as ">" twice
	slices.SortStableFunc(ops, func(a, b op) int { return cmp.Compare(len(b.text), len(a.text)) })
	return ops
}

// match finds the operator at the head of rest; one that starts with a letter or digit ("2>")
// opens a word only, so "a2>b" keeps its "a2".
func match(ops []op, rest string, inWord bool) (op, bool) {
	for _, o := range ops {
		first, _ := utf8.DecodeRuneInString(o.text)
		if strings.HasPrefix(rest, o.text) && !(inWord && (unicode.IsLetter(first) || unicode.IsDigit(first))) {
			return o, true
		}
	}
	return op{}, false
}

// lex splits text into words and operators, unquoting once. A heredoc's delimiter and body are
// dropped (the body is data, not commands).
func lex(d hostadapter.Dialect, s string) (toks []token, bad bool) {
	ops := operators(d)
	var w strings.Builder
	var pending []string
	in, lit, wantDelim, quote := false, true, false, ""
	flush := func() {
		if !in {
			return
		}
		if wantDelim {
			pending, wantDelim = append(pending, w.String()), false
		} else {
			toks = append(toks, token{text: w.String(), lit: lit})
		}
		w.Reset()
		in, lit = false, true
	}
	for i := 0; i < len(s); {
		rest := s[i:]
		r, n := utf8.DecodeRuneInString(rest)
		expanding := quote == "" || slices.Contains(d.Expanding, quote)
		switch {
		case quote != "" && strings.HasPrefix(rest, quote):
			i, quote = i+len(quote), ""
		case !expanding:
			w.WriteString(rest[:n])
			i += n
		case d.Escape != "" && strings.HasPrefix(rest, d.Escape):
			next := rest[len(d.Escape):]
			if next == "" {
				return toks, true
			}
			_, m := utf8.DecodeRuneInString(next)
			if quote != "" && !strings.HasPrefix(next, quote) && !strings.HasPrefix(next, d.Escape) {
				m = 0 // inside a quote the escape guards only the quote and itself
				w.WriteString(d.Escape)
			}
			w.WriteString(next[:m])
			in = true
			i += len(d.Escape) + m
		case quote != "":
			w.WriteString(rest[:n])
			lit = lit && !strings.ContainsRune(d.Dynamic, r)
			i += n
		case unicode.IsSpace(r) && !strings.HasPrefix(rest, "\n"):
			flush()
			i += n
		default:
			if q := slices.IndexFunc(d.Quotes, func(q string) bool { return q != "" && strings.HasPrefix(rest, q) }); q >= 0 {
				quote, in = d.Quotes[q], true
				i += len(quote)
			} else if o, ok := match(ops, rest, in); ok {
				flush()
				bad = bad || wantDelim
				i += len(o.text)
				switch {
				case o.kind == here:
					wantDelim = true
				case o.kind == redir && d.FdDup != "" && strings.HasPrefix(s[i:], d.FdDup):
					i += len(d.FdDup)
					for i < len(s) && s[i] >= '0' && s[i] <= '9' { // 2>&1 duplicates a descriptor, writes no file
						i++
					}
				case o.text == "\n" && len(pending) > 0:
					after, ok := skipBodies(s[i:], pending)
					i, pending, bad = len(s)-len(after), nil, bad || !ok
					toks = append(toks, token{text: o.text, kind: sep})
				default:
					toks = append(toks, token{text: o.text, kind: o.kind})
				}
			} else {
				w.WriteString(rest[:n])
				in = true
				lit = lit && !strings.ContainsRune(d.Dynamic, r)
				i += n
			}
		}
	}
	flush()
	return toks, bad || quote != "" || len(pending) > 0 || wantDelim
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

// scan reads one command's tokens: redirect targets first, then the first writer row that fits.
func scan(d hostadapter.Dialect, cmd []token, cwd string) (out []string, bad bool) {
	var words []token
	add := func(t token) {
		if t.lit && t.text != "" { // an empty operand names no file
			out = append(out, join(cwd, t.text))
		}
	}
	for i := 0; i < len(cmd); i++ {
		switch {
		case cmd[i].kind == redir && (i+1 >= len(cmd) || cmd[i+1].kind != word):
			bad = true
		case cmd[i].kind == redir:
			add(cmd[i+1])
			i++
		case cmd[i].kind == word:
			words = append(words, cmd[i])
		}
	}
	if len(words) == 0 {
		return out, bad
	}
	name := words[0].text[strings.LastIndexAny(words[0].text, `/\`)+1:]
	args := words[1:]
	for _, w := range d.Writers {
		if !slices.Contains(w.Cmd, name) || !fits(w, args) {
			continue
		}
		if w.At == "root" {
			return append(out, join(cwd, ".")), bad
		}
		var ops []token
		for i, a := range args {
			isFlag := strings.HasPrefix(a.text, "-") && len(a.text) > 1
			if w.At == "flag" && a.text == w.Flag && i+1 < len(args) {
				add(args[i+1])
			} else if w.At == "flag" && a.text == w.Flag {
				bad = true
			} else if !isFlag {
				ops = append(ops, a)
			}
		}
		switch w.At {
		case "all":
			for _, t := range ops[min(w.Skip, len(ops)):] {
				add(t)
			}
		case "last":
			if len(ops) > 0 {
				add(ops[len(ops)-1])
			}
		}
		break
	}
	return out, bad
}

// fits says whether a writer row applies to these arguments: a git verb is any operand equal to
// the verb's words (a verb with a flag needs the flag too); a `when` flag is a prefix.
func fits(w hostadapter.Writer, args []token) bool {
	has := func(s string) bool { return slices.ContainsFunc(args, func(a token) bool { return a.text == s }) }
	switch {
	case w.At == "flag":
		return has(w.Flag)
	case w.At == "root":
		return slices.ContainsFunc(w.Verbs, func(v string) bool {
			return !slices.ContainsFunc(strings.Fields(v), func(f string) bool { return !has(f) })
		})
	}
	return len(w.When) == 0 || slices.ContainsFunc(args, func(a token) bool {
		return slices.ContainsFunc(w.When, func(p string) bool { return strings.HasPrefix(a.text, p) })
	})
}

func join(cwd, p string) string {
	if cwd == "" || strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) || len(p) > 1 && p[1] == ':' {
		return p
	}
	if p == "." {
		return cwd
	}
	return strings.TrimRight(cwd, "/") + "/" + p
}

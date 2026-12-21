// card: L-343JGZ (node N1b-1)

package hook

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	hostadapter "factory/tools/host_adapter"
)

// posix is the shipped row: the test reads the data a project gets, not a copy of it.
func posix(t *testing.T) hostadapter.Dialect {
	t.Helper()
	rules, err := hostadapter.HookRules(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return rules.Dialects["posix"]
}

func TestPositions(t *testing.T) {
	d := posix(t)
	long := strings.Repeat("touch a;", 100000)
	for _, tc := range []struct {
		name, text, cwd string
		want            []string
	}{
		// (1) the spec's rows, strongest first
		{"git switch", "git switch other", "/p", []string{"/p"}},
		{"git rm", "git rm a", "/p", []string{"/p"}},
		{"git reset hard needs the flag", "git reset --soft x; git reset --hard", "/p", []string{"/p"}},
		{"cp -t", "cp -t src/ a", "/p", []string{"/p/src/"}},
		{"cp last", "cp a b", "/p", []string{"/p/b"}},
		{"ln", "ln -s ../src L", "/p", []string{"/p/L"}},
		{"mv both", "mv a b", "/p", []string{"/p/a", "/p/b"}},
		{"redirect and tee", "echo x > a; tee b", "/p", []string{"/p/a", "/p/b"}},
		{"heredoc body is data", "cat > f <<EOF\nit's; rm z\nEOF\ntouch g", "/p", []string{"/p/f", "/p/g"}},
		{"sed -i skips the script", "sed -i s/a/b/ f", "/p", []string{"/p/f"}},
		{"sed without -i", "sed s/a/b/ f", "/p", nil},
		// (cli-args) quotes, spaces, non-ASCII, empty, repeated flag, a document as an argument
		{"quoted once", `touch "a b" 'c d'`, "/p", []string{"/p/a b", "/p/c d"}},
		{"nested quotes", `touch "a'b" 'c"d'`, "/p", []string{`/p/a'b`, `/p/c"d`}},
		{"escaped space", `touch a\ b`, "", []string{"a b"}},
		{"non-ASCII", "touch caf\u00e9 \u6587\u4ef6", "/p", []string{"/p/caf\u00e9", "/p/\u6587\u4ef6"}},
		{"empty operand", `touch "" a`, "/p", []string{"/p/a"}},
		{"flag twice", "cp -t a -t b x", "/p", []string{"/p/a", "/p/b"}},
		{"json document stays one data word", `echo '{"a":"$x"; rm b}' > out`, "/p", []string{"/p/out"}},
		{"command text as data", `tee '$(rm a) | b'`, "/p", []string{"/p/$(rm a) | b"}},
		// residual: not literal positions, and not unjudged
		{"variable glob subshell sh -c", "touch $F *.go \"$(x)\" `y`; sh -c 'rm a'", "/p", nil},
		{"descriptor duplicate", "echo hi 2>&1", "/p", nil},
		{"dev null is a position", "echo hi 2>/dev/null", "/p", []string{"/dev/null"}},
		{"absolute stays", "rm /abs/x", "/p", []string{"/abs/x"}},
		{"no cwd keeps relative", "rm x", "", []string{"x"}},
		{"dotdot stays visible", "rm ../x", "/p", []string{"/p/../x"}},
		{"background separator", "sleep 1 & rm a", "/p", []string{"/p/a"}},
		// generic: magnitude, nesting, encoding
		{"empty text", "", "/p", nil},
		{"one word", "ls", "/p", nil},
		{"subshell in subshell", "(( rm a ))", "/p", nil},
		{"CRLF ends", "touch a\r\ntouch b\r\n", "/p", []string{"/p/a", "/p/b"}},
		{"BOM", "\ufefftouch a", "/p", []string{"/p/a"}},
		{"not UTF-8", "touch \xff\xfe", "/p", []string{"/p/\xff\xfe"}},
	} {
		got, unjudged := Positions(d, tc.text, tc.cwd)
		if unjudged || !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q -> %q unjudged=%v, want %q", tc.name, tc.text, got, unjudged, tc.want)
		}
	}
	if got, unjudged := Positions(d, long, "/p"); unjudged || len(got) != 100000 {
		t.Errorf("long line: %d positions, unjudged=%v", len(got), unjudged)
	}
}

func TestPositionsUnjudged(t *testing.T) {
	d := posix(t)
	for name, text := range map[string]string{
		"unbalanced double quote": `touch "a`,
		"unbalanced single quote": `touch 'a`,
		"trailing escape":         `touch a\`,
		"heredoc never ends":      "cat <<EOF\nx",
		"heredoc with no body":    "cat <<EOF",
		"heredoc with no word":    "cat <<; ls",
		"redirect without target": "echo >",
		"redirect then separator": "echo > ; ls",
		"flag without operand":    "cp a -t",
	} {
		if _, unjudged := Positions(d, text, "/p"); !unjudged {
			t.Errorf("%s: %q judged", name, text)
		}
	}
	for name, d := range map[string]hostadapter.Dialect{
		"unknown":     {Unknown: "no tool"},
		"zero":        {},
		"empty marks": {Quotes: []string{""}, Separators: []string{""}, Writers: d.Writers},
	} {
		if _, unjudged := Positions(d, "touch a", "/p"); name != "empty marks" && !unjudged {
			t.Errorf("%s dialect judged", name)
		}
	}
}

// card: C1-9
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// expected from the C1-9 dispatch: ceilings are inclusive, the coverage
// floor is inclusive, and missing or empty data must not pass.
func TestJudgeBoundaries(t *testing.T) {
	root := t.TempDir()
	write := func(name, data string) string {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("go.mod", "module example.test/m\n\ngo 1.26\n")
	budget := write("budgets.json", `{"rows":{"crap_limit":{"unit":"limit","ceiling":20},"go_cyclomatic":{"unit":"limit","ceiling":15},"go_coverage":{"unit":"limit","floor":85}}}`)
	profile := filepath.Join(root, "cover.out")
	run := func(body, coverage string) (int, error) {
		t.Helper()
		write("main.go", "package main\nfunc f() { "+body+" }\n")
		write("cover.out", coverage)
		var out bytes.Buffer
		return judge(root, profile, budget, &out)
	}
	row := func(total, hit int) string {
		return fmt.Sprintf("mode: set\nexample.test/m/main.go:2.12,2.13 %d %d\nexample.test/m/main.go:2.14,2.15 %d 0\n", hit, 1, total-hit)
	}
	if n, err := run("println(1)", row(100, 85)); err != nil || n != 0 {
		t.Fatalf("coverage at floor: %d %v", n, err)
	}
	if n, err := run("println(1)", row(100, 84)); err != nil || n != 1 {
		t.Fatalf("coverage below floor: %d %v", n, err)
	}
	if n, err := run("println(1)", row(10000, 8499)); err != nil || n != 1 {
		t.Fatalf("coverage rounding up to the floor: %d %v", n, err)
	}
	if n, err := run(strings.Repeat("if true {} ;", 14), row(100, 100)); err != nil || n != 0 {
		t.Fatalf("complexity at ceiling: %d %v", n, err)
	}
	if n, err := run(strings.Repeat("if true {} ;", 15), row(100, 100)); err != nil || n != 1 {
		t.Fatalf("complexity above ceiling: %d %v", n, err)
	}
	if n, err := run("func() { "+strings.Repeat("if true {} ;", 15)+" }()", row(100, 100)); err != nil || n != 1 {
		t.Fatalf("nested decisions must count toward their parent: %d %v", n, err)
	}
	// Hand count of every decision arm of complexity(): base 1; the if, && and
	// || are 3; the range is 1; `case 1` and `case 2, 3` are 2 while default
	// adds nothing; the select case is 1 while its default adds nothing.
	// 1 + 3 + 1 + 2 + 1 = 8, so a ceiling of 7 reports exactly "cyclomatic 8 > 7".
	arms := "a, b := 1, 2; c := make(chan int); if a > 0 && b > 0 || a < 0 {}; for i := range []int{1} { _ = i }; " +
		"switch a { case 1: case 2, 3: default: }; select { case <-c: default: }"
	tight := write("tight.json", `{"rows":{"crap_limit":{"unit":"limit","ceiling":20},"go_cyclomatic":{"unit":"limit","ceiling":7},"go_coverage":{"unit":"limit","floor":85}}}`)
	write("main.go", "package main\nfunc f() { "+arms+" }\n")
	write("cover.out", row(100, 100))
	var armsOut bytes.Buffer
	if n, err := judge(root, profile, tight, &armsOut); err != nil || n != 1 || !strings.Contains(armsOut.String(), "f cyclomatic 8 > 7") {
		t.Fatalf("each decision arm counts once: %d %v %s", n, err, &armsOut)
	}
	// A fully covered 95-statement sibling keeps the aggregate above the
	// floor. The uncovered function alone fails CRAP (5 + 25 = 30).
	write("main.go", "package main\nfunc risky() { "+strings.Repeat("if true {} ;", 4)+" }\nfunc safe() { println(1) }\n")
	write("cover.out", "mode: set\nexample.test/m/main.go:2.15,2.16 5 0\nexample.test/m/main.go:3.14,3.15 95 1\n")
	var out bytes.Buffer
	if n, err := judge(root, profile, budget, &out); err != nil || n != 1 || !strings.Contains(out.String(), "risky crap 30") {
		t.Fatalf("independent risk and weighted coverage: %d %v %s", n, err, &out)
	}
	// K3 of C1-9: crap_limit comes from the budgets file. Function: 4 ifs, so
	// complexity 5; 20 statements, 3 covered, miss 17/20 = 0.85. By hand:
	// 5 + 25*0.85^3 = 5 + 25*0.614125 = 20.353125, between 20 and 21.
	write("main.go", "package main\nfunc f() { "+strings.Repeat("if true {} ;", 4)+" }\n")
	write("cover.out", "mode: set\nexample.test/m/main.go:2.12,2.13 3 1\nexample.test/m/main.go:2.14,2.15 17 0\n")
	for limit, want := range map[int]int{21: 0, 20: 1} {
		b := write(fmt.Sprintf("b%d.json", limit), fmt.Sprintf(`{"rows":{"crap_limit":{"unit":"limit","ceiling":%d},"go_cyclomatic":{"unit":"limit","ceiling":15},"go_coverage":{"unit":"limit","floor":0}}}`, limit))
		var k3 bytes.Buffer
		if n, err := judge(root, profile, b, &k3); err != nil || n != want {
			t.Fatalf("crap_limit %d: %d findings, want %d: %v %s", limit, n, want, err, &k3)
		}
	}
	if _, err := run("println(1)", "mode: set\n"); err == nil {
		t.Fatal("empty profile accepted")
	}
	write("main.go", "package main\nvar f = func() { println(1) }\n")
	if _, err := functions(filepath.Join(root, "main.go")); err == nil {
		t.Fatal("unmeasured package-level function literal accepted")
	}
	write("other.go", "package main\nfunc missing() { println(1) }\n")
	if _, err := run("println(1)", row(100, 100)); err == nil {
		t.Fatal("missing file accepted")
	}
}

func TestExactCRAP(t *testing.T) {
	// expected from the dispatch formula: c + c²*(1 - coverage)³,
	// compared to the ceiling without rounding.
	if !exceedsCRAP(20, 38, 39, 20) {
		t.Fatal("20.0067 must fail even though a one-decimal report prints 20.0")
	}
	if exceedsCRAP(4, 0, 1, 20) {
		t.Fatal("20 must pass")
	}
	if !exceedsCRAP(4, 0, 1, 19) {
		t.Fatal("20 must exceed 19")
	}
	if !exceedsCRAP(5, 1, 7, 20) {
		t.Fatal("just over 20 must fail")
	}
	if exceedsCRAP(5, 1, 5, 20) {
		t.Fatal("below 20 must pass")
	}
}

// Each row is a profile line the reader must refuse, or accept once.
func TestParseBlockRows(t *testing.T) {
	for _, bad := range []string{
		"garbage",
		"other.test/x/a.go:1.1,1.2 1 1",
		"example.test/m/../a.go:1.1,1.2 1 1",
		"example.test/m/a.go:0.1,1.2 1 1",
		"example.test/m/a.go:2.1,1.2 1 1",
	} {
		if _, _, err := parseBlock(bad, "example.test/m"); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	rel, b, err := parseBlock("example.test/m/a.go:1.2,3.4 5 6", "example.test/m")
	if err != nil || rel != "a.go" || b != (block{position{1, 2}, position{3, 4}, 5, 6}) {
		t.Fatalf("good row: %s %v %v", rel, b, err)
	}
}

// Hidden, vendor, testdata and nested-module folders and _test files are not sources.
func TestSourceFilesSkips(t *testing.T) {
	root := t.TempDir()
	for name, data := range map[string]string{
		"a.go": "package a", "a_test.go": "package a", "sub/b.go": "package b",
		".h/c.go": "package c", "vendor/d.go": "package d", "testdata/e.go": "package e",
		"nested/go.mod": "module n", "nested/f.go": "package f", "note.txt": "x",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := sourceFiles(root)
	if err != nil || strings.Join(got, ",") != "a.go,sub/b.go" {
		t.Fatalf("sources: %v %v", got, err)
	}
}

// expected from crap4go's CyclomaticComplexity (counts every case and comm clause, default
// included) against the gocyclo rule here: the flag reports exactly the default clauses.
func TestDefaultsFlag(t *testing.T) {
	root := t.TempDir()
	for name, data := range map[string]string{
		"go.mod":       "module example.test/m\n\ngo 1.26\n",
		"budgets.json": `{"rows":{"crap_limit":{"unit":"limit","ceiling":0},"go_cyclomatic":{"unit":"limit","ceiling":0},"go_coverage":{"unit":"limit","floor":0}}}`,
		"cover.out":    "mode: set\nexample.test/m/main.go:2.12,2.13 1 1\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	defer func() { showDefaults = false }()
	for _, c := range []struct {
		body string
		want int
		crap string
	}{
		{"switch 1 { case 1: default: }", 1, "3"},
		{"var v any; switch v.(type) { case int: default: }", 1, "3"},
		{"c := make(chan int); select { case <-c: default: }", 1, "3"},
		{"func() { switch 1 { default: } }()", 1, "2"},
		{"switch 1 { case 1: }", 0, "2"},
	} {
		src := "package main\nfunc f() { " + c.body + " }\n"
		if err := os.WriteFile(filepath.Join(root, "main.go"), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
		var off, on bytes.Buffer
		showDefaults = false
		_, errOff := judge(root, filepath.Join(root, "cover.out"), filepath.Join(root, "budgets.json"), &off)
		showDefaults = true
		_, errOn := judge(root, filepath.Join(root, "cover.out"), filepath.Join(root, "budgets.json"), &on)
		if errOff != nil || errOn != nil || strings.Contains(off.String(), "defaults") {
			t.Fatalf("%s: off %q (%v) on %v", c.body, off.String(), errOff, errOn)
		}
		// Flag off: bytes as before; on: the same text with the suffix on each finding line.
		for _, kind := range []string{"cyclomatic", "crap"} {
			if !strings.Contains(on.String(), kind) || !strings.Contains(off.String(), kind) {
				t.Fatalf("%s: no %s line: %s", c.body, kind, on.String())
			}
		}
		suffix := fmt.Sprintf(" defaults %d\n", c.want)
		on2 := crapToken.ReplaceAllString(on.String(), "")
		if strings.Count(on2, suffix) != 2 || strings.ReplaceAll(on2, suffix, "\n") != off.String() {
			t.Fatalf("%s: want suffix %q on both lines:\n%s\nvs off:\n%s", c.body, suffix, on.String(), off.String())
		}
		// F5 of the t-10316PGG re-review: the stripping above hides a judgeFile that drops the token,
		// so the crap line's tail is read whole; at 1/1 coverage crap4go's score is c+n itself.
		crapWant, crapLine := fmt.Sprintf(" defaults %d crap4go-crap %s\n", c.want, c.crap), ""
		for _, l := range strings.SplitAfter(on.String(), "\n") {
			if strings.Contains(l, " crap ") {
				crapLine = l
			}
		}
		if !strings.HasSuffix(crapLine, crapWant) {
			t.Fatalf("%s: crap line %q, want tail %q", c.body, crapLine, crapWant)
		}
	}
}

var crapToken = regexp.MustCompile(` crap4go-crap [\d.]+`)

// expected from crap4go: complexity 2 plus one default is 3, and score(3, 2, 4) = 9*(2/4)^3 + 3 = 4.125.
func TestCrapSuffixAtDefault(t *testing.T) {
	defer func() { showDefaults = false }()
	fn := function{complexity: 2, defaults: 1}
	showDefaults = true
	if got := crapSuffix(fn, 2, 4); got != " defaults 1 crap4go-crap 4.125" {
		t.Fatalf("on: %q", got)
	}
	showDefaults = false
	if got := crapSuffix(fn, 2, 4); got != "" {
		t.Fatalf("off: %q", got)
	}
}

// expected from the pre-change main(): exit 2 for missing flags, unreadable inputs and a bad flag,
// 1 when findings are reported, 0 when none; the report goes to stdout, the reason to stderr.
func TestRunExitCodes(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	defer func() { showDefaults = false }()
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.test/m\n\ngo 1.26\n")
	write("main.go", "package main\nfunc f() { println(1) }\n")
	write("good.json", `{"rows":{"crap_limit":{"unit":"limit","ceiling":20},"go_cyclomatic":{"unit":"limit","ceiling":15},"go_coverage":{"unit":"limit","floor":85}}}`)
	write("bad.json", `{}`)
	write("clean.out", "mode: set\nexample.test/m/main.go:2.12,2.13 10 1\n")
	write("low.out", "mode: set\nexample.test/m/main.go:2.12,2.13 10 0\n")
	write("junk.out", "nonsense\n")
	for _, c := range []struct {
		name string
		args []string
		code int
		out  string
		err  string
	}{
		{"no flags", nil, 2, "", "required"},
		{"no budgets", []string{"-profile", "clean.out"}, 2, "", "required"},
		{"extra arg", []string{"-profile", "clean.out", "-budgets", "good.json", "x"}, 2, "", "required"},
		{"unknown flag", []string{"-nope"}, 2, "", "flag provided but not defined"},
		{"bad profile", []string{"-profile", "junk.out", "-budgets", "good.json"}, 2, "", "cannot judge"},
		{"bad budgets", []string{"-profile", "clean.out", "-budgets", "bad.json"}, 2, "", "cannot judge"},
		{"clean run", []string{"-profile", "clean.out", "-budgets", "good.json"}, 0, "go-crap: 0 findings", ""},
		{"finding run", []string{"-profile", "low.out", "-budgets", "good.json", "-defaults"}, 1, "new: coverage 0/10", ""},
	} {
		var out, errb bytes.Buffer
		if code := run(c.args, &out, &errb); code != c.code || !strings.Contains(out.String(), c.out) || !strings.Contains(errb.String(), c.err) {
			t.Errorf("%s: code %d out %q err %q", c.name, code, out.String(), errb.String())
		}
	}
}

// expected from: the text-and-complexity-commands spec, section 4 rows 5 and 6: both roads name the same functions; with a limit
// of 2, b at the limit is not named and c one above is; -profile beside -cyclomatic and a module with no function are exit 2.
func TestCyclomaticRoad(t *testing.T) {
	t.Chdir(t.TempDir())
	for name, data := range map[string]string{
		"go.mod":    "module example.test/m\n\ngo 1.26\n",
		"two.json":  `{"rows":{"crap_limit":{"unit":"limit","ceiling":20},"go_cyclomatic":{"unit":"limit","ceiling":2},"go_coverage":{"unit":"limit","floor":0}}}`,
		"main.go":   "package main\nfunc a() {}\nfunc b() { if true {} }\nfunc c() { if true {}; if true {} }\n",
		"cover.out": "mode: set\nexample.test/m/main.go:3.12,3.13 1 1\nexample.test/m/main.go:4.12,4.13 1 1\n",
	} {
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(code int, want string, args ...string) {
		t.Helper()
		var out, errb bytes.Buffer
		if got := run(append(args, "-budgets", "two.json"), &out, &errb); got != code || out.String() != want {
			t.Errorf("%v: code %d out %q err %q", args, got, out.String(), errb.String())
		}
	}
	line := "new: main.go::c cyclomatic 3 > 2\n"
	check(1, "go-crap: 1 findings; coverage 2/2 (100%)\n"+line, "-profile", "cover.out")
	check(1, "go-cyclomatic: 1 findings; 3 functions\n"+line, "-cyclomatic")
	check(2, "", "-cyclomatic", "-profile", "cover.out")
	if err := os.Remove("main.go"); err != nil {
		t.Fatal(err)
	}
	check(2, "", "-cyclomatic")
}

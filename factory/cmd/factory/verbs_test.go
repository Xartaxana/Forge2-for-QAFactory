// card: C4-14

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
)

var verbPattern = regexp.MustCompile(`(?:^|[^/.\w-])factory ([a-z_]+)(?: ([a-z_]+))?`)

// Expected from: START and every assignment row name only shipped verbs (g3 finding 1, g4 finding 1; B-15): every
// `factory <word> [<word>]` they print is a command of the table and, when a verb, a word of its usage. A page is read
// whole as prose, and its code spans as printed commands.
func TestNamedVerbsAreShipped(t *testing.T) {
	items, err := rows.ReadAssignments("../..")
	if err != nil {
		t.Fatal(err)
	}
	texts := verbSources(t)
	spans := regexp.MustCompile(`\x60[^\x60]+\x60`).FindAllString(texts["START.md"], -1)
	index, err := pagescheck.ReadIndex("../..")
	if err != nil {
		t.Fatal(err)
	}
	problems := append(append(rowVerbProblems(items), unshippedVerbs(spans, true)...), commandVerbProblems(commandTexts(index.Common))...)
	for _, problem := range append(problems, pageVerbProblems(texts)...) {
		t.Error(problem)
	}
}

// isPage: a page describes the product to its reader and instructs no party.
func isPage(path string) bool { return path == "README.md" || strings.HasPrefix(path, "docs/") }

// pageSpan is a code span of one line; a fence is no span, so the prose after it is not read as a command.
var pageSpan = regexp.MustCompile(`\x60[^\x60\n]+\x60`)

func pageVerbProblems(texts map[string]string) (problems []string) {
	for _, path := range slices.Sorted(maps.Keys(texts)) {
		if !isPage(path) {
			continue
		}
		found := append(unshippedVerbs([]string{texts[path]}, false), unshippedVerbs(pageSpan.FindAllString(texts[path], -1), true)...)
		for _, problem := range found {
			problems = append(problems, path+": "+problem)
		}
	}
	return problems
}

// withoutPages: the overview holds the whole usage output, so a page that counted would name every verb.
func withoutPages(texts map[string]string) map[string]string {
	kept := maps.Clone(texts)
	maps.DeleteFunc(kept, func(path, _ string) bool { return isPage(path) })
	return kept
}

// commandTexts is the text of every command of the package.
func commandTexts(c pagescheck.Common) (lines []string) {
	for _, name := range c.CommandNames() {
		command, _ := c.Command(name)
		lines = append(lines, command.Text...)
	}
	return lines
}

// commandVerbProblems: the command text is prose with printed commands in it; `<factory>` stands for the executable
// (entry command spec N1), so a command it names must exist.
func commandVerbProblems(text []string) []string {
	var read []string
	for _, line := range text {
		read = append(read, strings.ReplaceAll(line, "<factory>", "factory"))
	}
	return unshippedVerbs(read, false)
}

// Expected from: B-15, the check can fail: a row naming a verb of no command or a word outside a usage is reported.
func TestUnshippedVerbIsNamed(t *testing.T) {
	got := unshippedVerbs([]string{"run factory free nosuch now", "run factory nosuch", "run factory free next"}, true)
	if len(got) != 2 || !strings.Contains(got[0], "free nosuch") || !strings.Contains(got[1], "factory nosuch") {
		t.Errorf("problems: %q", got)
	}
	if prose := unshippedVerbs([]string{"the factory has a row: run factory free nosuch"}, false); len(prose) != 1 || !strings.Contains(prose[0], "free nosuch") {
		t.Errorf("prose: %q", prose)
	}
	// entry command spec N1 test (3): the command text names no unshipped verb.
	if got := commandVerbProblems([]string{"run `<factory> free nosuch`"}); len(got) != 1 || !strings.Contains(got[0], "free nosuch") {
		t.Errorf("command text: %q", got)
	}
	// F2: a printed line of a row naming the removed `factory context --free` is no prose.
	if got := rowVerbProblems([]rows.Assignment{{Lines: []string{"run factory context --free"}}}); len(got) != 1 {
		t.Errorf("a row line naming a removed command passed: %q", got)
	}
	// Expected from: a page names no word outside a shipped command's usage, and the finding says which page.
	if got := pageVerbProblems(map[string]string{"docs/x.md": "Run factory free nosuch."}); len(got) != 1 || !strings.HasPrefix(got[0], "docs/x.md: ") || !strings.Contains(got[0], "free nosuch") {
		t.Errorf("page: %q", got)
	}
	// Expected from: a code span of a page that names no command of the table is reported; prose about the factory is not.
	if got := pageVerbProblems(map[string]string{"README.md": "The factory is light. Run `factory nosuch`."}); len(got) != 1 || !strings.Contains(got[0], "factory nosuch") {
		t.Errorf("page span: %q", got)
	}
}

// verbSources are the texts a party of a project reads, by path under factory/; Go files give their string literals
// alone. The one reader of both directions of the verb test (R4).
func verbSources(t *testing.T) map[string]string {
	t.Helper()
	texts := map[string]string{}
	for _, pattern := range []string{"START.md", "README.md", "docs/*.md", "craft/*.md", "data/*.yaml", "data/hosts/*.yaml", "tools/*/*.go"} {
		files, err := filepath.Glob("../../" + pattern)
		if err != nil || len(files) == 0 {
			t.Fatal("no source", pattern, err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasSuffix(file, ".go") {
				b = []byte(goStrings(t, b))
			}
			texts[strings.TrimPrefix(filepath.ToSlash(file), "../../")] = string(b)
		}
	}
	return texts
}

// goStrings are a Go file's string literals, one per line.
func goStrings(t *testing.T, src []byte) string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	ast.Inspect(file, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			text, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, text)
		}
		return true
	})
	return strings.Join(out, "\n")
}

// unnamedVerbs is the converse of unshippedVerbs: a verb of usages that no text names, and an allow row that is not
// needed. A verb is named where a text outside its own package and outside every allow row's package (idle code tells
// no party anything) holds `factory <verb>` with a word of its usage (a flag counts by its word), or, for a one-word
// usage, with no word of a command after it: "a new factory version asks for it" is prose (R2, review t-10789IMT).
func unnamedVerbs(usages, texts, allow map[string]string) (findings []string) {
	named := map[string]bool{}
	for path, text := range texts {
		if pkg, _, ok := strings.Cut(strings.TrimPrefix(path, "tools/"), "/"); ok && allow[pkg] != "" {
			continue
		}
		for _, m := range verbPattern.FindAllStringSubmatch(strings.ReplaceAll(text, " --", " "), -1) {
			usage, ok := usages[m[1]]
			if ok && !strings.HasPrefix(path, "tools/"+m[1]+"/") && (!strings.Contains(usage, " ") && m[2] == "" || m[2] != "" && inUsage(usage, m[2])) {
				named[m[1]] = true
			}
		}
	}
	for _, verb := range slices.Sorted(maps.Keys(usages)) {
		if !named[verb] && allow[verb] == "" {
			findings = append(findings, "factory "+verb+" is named by no instruction")
		}
	}
	for _, verb := range slices.Sorted(maps.Keys(allow)) {
		if _, ok := usages[verb]; !ok || named[verb] {
			findings = append(findings, "allow row "+verb+" is named or is no command: drop it")
		}
	}
	return findings
}

// Expected from: W-691IMT item 2 (the digest and self-check draft, section 4): the shipped program holds only what a
// party of a project runs.
func TestShippedVerbsAreNamed(t *testing.T) {
	texts := verbSources(t)
	for path, verb := range map[string]string{"START.md": "free", "tools/free/state.go": "free"} {
		if !strings.Contains(texts[path], "factory "+verb+" ") {
			t.Fatal("the sources are not read", path)
		}
	}
	allow := map[string]string{} // no verb is kept idle: the story flow's code lies on branch w/story-flow (W-748IMT)
	for _, finding := range unnamedVerbs(commandUsages(), withoutPages(texts), allow) {
		t.Error(finding)
	}
}

// Expected from: the draft's test row 2 and R2: the check can fail.
func TestUnnamedVerbIsFound(t *testing.T) {
	usages := map[string]string{"alpha": "alpha run", "beta": "beta run", "gamma": "gamma run [--all]", "one": "one"}
	texts := map[string]string{"START.md": "`factory gamma --all`, factory alpha is here, the factory one", "tools/beta/x.go": "factory beta run"}
	got := unnamedVerbs(usages, texts, map[string]string{"gamma": "word", "ghost": "word"})
	want := []string{"factory alpha ", "factory beta ", "allow row gamma ", "allow row ghost "}
	if len(got) != len(want) {
		t.Fatalf("findings: %q", got)
	}
	for i := range want {
		if !strings.HasPrefix(got[i], want[i]) {
			t.Errorf("finding %d: %q", i, got[i])
		}
	}
	// Expected from: a verb named only on a page is named by no instruction, so the pages are dropped.
	kept := withoutPages(map[string]string{"START.md": "s", "README.md": "r", "docs/x.md": "d"})
	if !maps.Equal(kept, map[string]string{"START.md": "s"}) {
		t.Errorf("kept: %q", kept)
	}
}

// commandUsages is the usage of every command of the executable's table, by verb.
func commandUsages() map[string]string {
	usages := map[string]string{}
	for _, c := range commands() {
		usages[c.name] = c.usage
	}
	return usages
}

func inUsage(usage, word string) bool {
	return regexp.MustCompile(`\b` + word + `\b`).MatchString(usage)
}

// rowVerbProblems: a row's text is prose ("the factory has" names no command), so its first words are left alone; its
// lines are printed instructions, so a command named there must exist (review t-10387LOQ F2).
func rowVerbProblems(items []rows.Assignment) (problems []string) {
	for _, row := range items {
		problems = append(problems, unshippedVerbs(row.Lines, true)...)
		problems = append(problems, unshippedVerbs([]string{row.Text}, false)...)
	}
	return problems
}

// unshippedVerbs: strict names a first word that is no command too (a code span); prose leaves such words alone.
func unshippedVerbs(texts []string, strict bool) (problems []string) {
	usages := commandUsages()
	for _, text := range texts {
		for _, m := range verbPattern.FindAllStringSubmatch(text, -1) {
			usage, ok := usages[m[1]]
			if !ok {
				if strict {
					problems = append(problems, fmt.Sprintf("%q names factory %s, which is no command", text, m[1]))
				}
			} else if m[2] != "" && !inUsage(usage, m[2]) {
				problems = append(problems, fmt.Sprintf("%q names factory %s %s; usage is %q", text, m[1], m[2], usage))
			}
		}
	}
	return problems
}

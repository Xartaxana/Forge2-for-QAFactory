// card: C4-14

package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
)

var verbPattern = regexp.MustCompile(`(?:^|[^/.\w-])factory ([a-z_]+)(?: ([a-z_]+))?`)

// Expected from: START and every assignment row name only shipped verbs (g3 finding 1, g4 finding 1; B-15): every
// `factory <word> [<word>]` they print is a command of the table and, when a verb, a word of its usage.
func TestNamedVerbsAreShipped(t *testing.T) {
	items, err := rows.ReadAssignments("../..")
	if err != nil {
		t.Fatal(err)
	}
	start, err := os.ReadFile("../../START.md")
	if err != nil {
		t.Fatal(err)
	}
	spans := regexp.MustCompile(`\x60[^\x60]+\x60`).FindAllString(string(start), -1)
	index, err := pagescheck.ReadIndex("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range append(append(rowVerbProblems(items), unshippedVerbs(spans, true)...), commandVerbProblems(index.Common.CommandText)...) {
		t.Error(problem)
	}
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
}

// rowVerbProblems: a row's text is prose ("the factory has" names no command), so its first words are left alone; its
// host_unproven and lines are printed instructions, so a command named there must exist (review t-10387LOQ F2).
func rowVerbProblems(items []rows.Assignment) (problems []string) {
	for _, row := range items {
		problems = append(problems, unshippedVerbs(append([]string{row.HostUnproven}, row.Lines...), true)...)
		problems = append(problems, unshippedVerbs([]string{row.Text}, false)...)
	}
	return problems
}

// unshippedVerbs: strict names a first word that is no command too (a code span); prose leaves such words alone.
func unshippedVerbs(texts []string, strict bool) (problems []string) {
	usages := map[string]string{}
	for _, c := range commands() {
		usages[c.name] = c.usage
	}
	for _, text := range texts {
		for _, m := range verbPattern.FindAllStringSubmatch(text, -1) {
			usage, ok := usages[m[1]]
			if !ok {
				if strict {
					problems = append(problems, fmt.Sprintf("%q names factory %s, which is no command", text, m[1]))
				}
			} else if m[2] != "" && !regexp.MustCompile(`\b`+m[2]+`\b`).MatchString(usage) {
				problems = append(problems, fmt.Sprintf("%q names factory %s %s; usage is %q", text, m[1], m[2], usage))
			}
		}
	}
	return problems
}

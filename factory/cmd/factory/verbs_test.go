// card: C4-14

package main

import (
	"os"
	"regexp"
	"testing"

	"factory/tools/rows"
)

var verbPattern = regexp.MustCompile("(?:^|[^/.\\w-])factory ([a-z_]+)(?: ([a-z_]+))?")

// Expected from: START and the free row name only shipped verbs (g3 finding 1, g4 finding 1): every
// `factory <word> [<word>]` they print is a command of the table and, when a verb, a word of its usage.
func TestNamedVerbsAreShipped(t *testing.T) {
	items, err := rows.ReadAssignments("../..")
	if err != nil {
		t.Fatal(err)
	}
	free, found := rows.FindAssignment(items, "free", "")
	if !found {
		t.Fatal("no free row")
	}
	texts := append([]string{free.HostUnproven}, free.Lines...)
	start, err := os.ReadFile("../../START.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, span := range regexp.MustCompile("`[^`]+`").FindAllString(string(start), -1) {
		texts = append(texts, span)
	}
	usages := map[string]string{}
	for _, c := range commands() {
		usages[c.name] = c.usage
	}
	for _, text := range texts {
		for _, m := range verbPattern.FindAllStringSubmatch(text, -1) {
			usage, ok := usages[m[1]]
			if !ok {
				t.Errorf("%q names factory %s, which is no command", text, m[1])
				continue
			}
			if m[2] != "" && !regexp.MustCompile(`\b`+m[2]+`\b`).MatchString(usage) {
				t.Errorf("%q names factory %s %s; usage is %q", text, m[1], m[2], usage)
			}
		}
	}
}

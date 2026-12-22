// card: C3-2, C4-6

package main

import (
	"io"
	"regexp"
	"strings"
	"testing"

	"factory/tools/journal"
	"factory/tools/record"
)

// Expected from C4-6 K10 and C3-2 K20. A validated live goal wins over
// the request description; a refile moves the words onto the story's own line.
func TestTicketGoals(t *testing.T) {
	root, _ := fixture(t)
	s, err := openStore(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = prepare(&s, true, io.Discard); err != nil {
		t.Fatal(err)
	}
	const id = "PROJ-3"
	if err = record.Init(s, id, "story", "", "comparison"); err != nil {
		t.Fatal(err)
	}
	if err = record.Init(s, "OTHER", "story", "", "comparison"); err != nil {
		t.Fatal(err)
	}
	setGoal := func(value string) {
		t.Helper()
		_, err := record.Add(s, id, "sources", []record.Draft{{Section: "understanding", Fields: map[string]any{"goal": value}}})
		if err != nil {
			t.Fatal(err)
		}
	}
	setGoal("Check the catalog")
	if got := invoke(t, root, 0, "journal", "tickets"); !strings.Contains(got, "Check the catalog") {
		t.Fatalf("expected the single story goal: %s", got)
	}
	r, err := journal.Start(s, id)
	if err != nil {
		t.Fatal(err)
	}
	invoke(t, root, 0, "journal", "refile", "--request", r.ID, "--about", "fallback")
	list := invoke(t, root, 0, "journal", "tickets")
	if !strings.Contains(list, "Check the catalog") || strings.Contains(list, "fallback") {
		t.Fatal(list)
	}
	setGoal("competing goal")
	list = invoke(t, root, 0, "journal", "tickets")
	if !strings.Contains(list, "fallback") || strings.Contains(list, "Check the catalog") || strings.Contains(list, "competing goal") {
		t.Fatal(list)
	}
	invoke(t, root, 0, "journal", "refile", "--request", r.ID, "--to", "other")
	if next := invoke(t, root, 0, "journal", "tickets"); !regexp.MustCompile("OTHER [^\n]*: fallback").MatchString(next) {
		t.Fatal(next)
	}
}

// card: C3-2, C4-6

package main

import (
	"io"
	"strings"
	"testing"

	"factory/tools/journal"
	"factory/tools/record"
)

// Expected from C4-6 K10 and C3-2 K20. A validated live goal wins over
// the request description. An unattached route-none record is not a task.
func TestTicketGoals(t *testing.T) {
	root, _ := fixture(t)
	s, err := approvedStore(root)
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
	if err = record.Init(s, "OTHER", "none", "", "comparison"); err != nil {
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
	context := invoke(t, root, 0, "context", "--free")
	if !strings.Contains(context, "Check the catalog") || strings.Contains(context, "OTHER") {
		t.Fatalf("expected the single story goal: %s", context)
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
	if next := invoke(t, root, 0, "journal", "tickets"); !strings.Contains(next, "OTHER ") || !strings.Contains(next, "fallback") {
		t.Fatal(next)
	}
}

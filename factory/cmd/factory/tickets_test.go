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

// Expected from S1-2 (Q18): a story's ticket shows the request's words, as a free request's does; a refile
// moves the words onto the ticket it names.
func TestTicketGoals(t *testing.T) {
	root, _ := fixture(t)
	s, err := openStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = prepare(&s, true, io.Discard); err != nil {
		t.Fatal(err)
	}
	r, err := journal.Start(s, "PROJ-3")
	if err != nil {
		t.Fatal(err)
	}
	if err = record.Init(s, r.ID, "PROJ-3", "story", "sources", "comparison"); err != nil {
		t.Fatal(err)
	}
	if _, err = record.Add(s, r.ID, "sources", "", []record.Draft{{Section: "understanding", Fields: map[string]any{"goal": "Check the catalog"}}}); err != nil {
		t.Fatal(err)
	}
	invoke(t, root, 0, "journal", "refile", "--request", r.ID, "--about", "the request's words")
	if list := invoke(t, root, 0, "journal", "tickets"); !strings.Contains(list, "the request's words") || strings.Contains(list, "Check the catalog") {
		t.Fatal(list)
	}
	invoke(t, root, 0, "journal", "refile", "--request", r.ID, "--to", "other")
	if next := invoke(t, root, 0, "journal", "tickets"); !regexp.MustCompile("other [^\n]*: the request's words").MatchString(next) {
		t.Fatal(next)
	}
}

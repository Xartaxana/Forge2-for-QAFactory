// card: C3-1, A27
package record_test

import (
	"testing"

	"factory/tools/record"
)

// Expected from S2 N2: the empty marker speaks for its own stage, group and section.
func TestEmptyOutcomePerGroup(t *testing.T) {
	s := start(t, "live")
	write(t, s, "tests", record.Draft{Section: "tests", Empty: "no_autotests_planned"}) // group g1
	row := []record.Draft{data("tests", fields{"what": "a"})}
	if _, err := record.Add(s, "Fix_1", "tests", "g2", row); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, s)
	_, err := record.Add(s, "Fix_1", "tests", "g1", row)
	unchanged(t, s, before, err)
}

// Expected from S2 N2, its edges and seams R6: what a tool writes, and what nobody else may do with it.
func TestToolRows(t *testing.T) {
	s := start(t, "live")
	empty := record.Draft{Section: "questions", Empty: "no_questions"}
	write(t, s, "tests", empty)  // Q-1
	write(t, s, "report", empty) // Q-2, another stage's marker
	asked := data("questions", fields{"text": "is it meant?"})
	for _, bad := range []record.Draft{data("findings", fields{"text": "a"}), empty, {Section: "questions", From: []string{"Q-1"}, Fields: asked.Fields}} {
		before := snapshot(t, s)
		_, err := record.AddTool(s, "Fix_1", "tests", "g1", []record.Draft{bad})
		unchanged(t, s, before, err)
	}
	// no leave of reds or tests names exits
	for _, at := range [][2]string{{"reds", ""}, {"tests", "g1"}} {
		if _, err := record.AddTool(s, "Fix_1", at[0], at[1], []record.Draft{asked, data("exits", fields{"verdict": "met"})}); err != nil {
			t.Fatal(err)
		}
	}
	if got := load(t, s); got.Rows[0].State != "stale" || len(got.Live("questions")) != 3 || got.Live("exits")[1].Group != "g1" {
		t.Fatal(got.Rows)
	}
	write(t, s, "tests", record.Draft{Section: "findings", From: []string{"Q-3"}, Fields: fields{"question": "Q-3"}})
	if _, err := record.AddTool(s, "Fix_1", "tests", "g1", []record.Draft{data("questions", fields{"answers": "Q-3", "reply": "yes"})}); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, s)
	_, err := record.Add(s, "Fix_1", "tests", "g1", []record.Draft{asked})
	unchanged(t, s, before, err)
	unchanged(t, s, before, record.Stale(s, "Fix_1", []string{"Q-3"}, "withdrawn"))
	_, err = record.Revise(s, "Fix_1", "reds", "", "Q-3", empty)
	unchanged(t, s, before, err)
	if len(load(t, s).Live("findings")) != 1 {
		t.Fatal("the finding did not survive the answer")
	}
}

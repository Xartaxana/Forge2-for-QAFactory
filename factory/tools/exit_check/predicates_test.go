// card: C3-3, A27

package exitcheck

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"factory/tools/changes"
	pagescheck "factory/tools/pages_check"
	"factory/tools/record"
)

func item(id, stage, group, section string) record.Item {
	return record.Item{ID: id, Stage: stage, Group: group, State: "live", Draft: record.Draft{Section: section, Fields: map[string]any{"text": "private material"}}}
}

func emptyItem(id, stage, group, section, kind string) record.Item {
	row := item(id, stage, group, section)
	row.Empty, row.Fields = kind, nil
	return row
}

func shipped(t *testing.T, gate string) []pagescheck.GateRule {
	t.Helper()
	rules, err := pagescheck.ReadGateRules("../..")
	if err != nil {
		t.Fatal(err)
	}
	return pagescheck.Family(rules, gate, "exit")
}

// Expected from S2 N1: only this stage's and group's live rows fill a leave; an empty marker beside rows stays a problem;
// an empty required list is met and an unknown stage is not; a row no code judges and no row at all are unknowns.
func TestLeavesFilled(t *testing.T) {
	d := readStory(t, testStore(t))
	g2 := []record.Item{}
	for _, section := range d.Required("tests") {
		g2 = append(g2, item(section, "tests", "2", section))
	}
	g1 := slices.Clone(g2[1:]) // all but the first required section
	for i := range g1 {
		g1[i].Group = "1"
	}
	sources := func(extra ...record.Item) []record.Item {
		return append([]record.Item{item("S", "sources", "", "sources"), item("U", "sources", "", "understanding")}, extra...)
	}
	req := item("R", "sources", "", "requirements")
	// G1 rows with sources and requirements filled; understanding comes from the row's own extras.
	noU := func(extra ...record.Item) []record.Item {
		return append([]record.Item{item("S", "sources", "", "sources"), req}, extra...)
	}
	u := item("U", "sources", "", "understanding")
	stale := u
	stale.State = "stale"
	revised := stale
	revised.ID, revised.Supersedes = "U2", "U"
	for _, tc := range []struct {
		name, stage, group, gate, verdict, want string
		rows                                    []record.Item
	}{
		{"filled", "sources", "", "G1", "met", "", sources(req)},
		{"missing", "sources", "", "G1", "refused", "requirements", sources()},
		{"another stage", "sources", "", "G1", "refused", "requirements", sources(item("R", "plan", "", "requirements"))},
		{"marker beside rows", "sources", "", "G1", "refused", "understanding", sources(req, emptyItem("E", "sources", "", "understanding", "no_understanding"))},
		{"group 2 full", "tests", "2", "G4", "met", "", g2},
		{"group 2 pays no debt of group 1", "tests", "1", "G4", "refused", "cases", append(slices.Clone(g2), g1...)},
		{"empty required", "report", "", "G1", "met", "", nil},
		{"declared empty word", "sources", "", "G1", "met", "", noU(emptyItem("E", "sources", "", "understanding", "no_understanding"))},
		{"undeclared empty word", "sources", "", "G1", "refused", "understanding", noU(emptyItem("E", "sources", "", "understanding", "no_questions"))},
		{"stale row", "sources", "", "G1", "refused", "understanding", noU(stale)},
		{"no resurrection", "sources", "", "G1", "refused", "understanding", noU(u, revised)},
		{"unknown stage", "unbuilt", "", "G1", "unknown", "stages", nil},
		{"no gate row", "report", "", "T4", "unknown", "gate-rules", nil},
	} {
		s := d
		s.Rows = tc.rows
		rules := shipped(t, tc.gate)
		if tc.gate == "T4" {
			rules = nil
		}
		r := Check(rules, Input{Story: s, Stage: tc.stage, Group: tc.group})
		got := ""
		if len(r.Debts) > 0 {
			got = r.Debts[0].Row
			if r.Debts[0].Rule != tc.gate || !strings.HasPrefix(r.Debts[0].What, rules[0].Debt) || !slices.Equal(r.Debts[0].Doors, []string{rules[0].Door}) || strings.Contains(r.Debts[0].What, "private") {
				t.Errorf("%s: debt lost its witness or door: %+v", tc.name, r.Debts[0])
			}
		} else if len(r.Unknowns) > 0 {
			got = r.Unknowns[0].Rule
		}
		if r.Verdict != tc.verdict || got != tc.want {
			t.Errorf("%s: want %s %q, got %+v", tc.name, tc.verdict, tc.want, r)
		}
	}
	form := Check(shipped(t, "T4"), Input{Story: d, Stage: "report"})
	if form.Verdict != "unknown" || len(form.Unknowns) != 1 || form.Unknowns[0].Rule != "T4" {
		t.Errorf("a row no story code judges met: %+v", form)
	}
}

// Expected from S2 N1: the closing look at reds sees the results of both groups; the map holds the shipped rows' story predicates and no other.
func TestRedsSeesBothGroups(t *testing.T) {
	d := readStory(t, testStore(t))
	d.Rows = []record.Item{item("RES-1", "tests", "1", "results"), item("RES-2", "tests", "2", "results")}
	var got []string
	for _, note := range Check(shipped(t, "G5"), Input{Story: d, Stage: "reds"}).Diagnostics {
		got = append(got, note.Row)
	}
	if !slices.Equal(got, []string{"RES-1", "RES-2"}) {
		t.Fatal(got)
	}
	rules, err := pagescheck.ReadGateRules("../..")
	var story []string
	for _, rule := range rules {
		if rule.When == "exit" && !slices.Contains(pagescheck.FreeForms, rule.Predicate) {
			story = append(story, rule.Predicate)
		}
	}
	slices.Sort(story)
	if names := slices.Sorted(maps.Keys(predicates)); err != nil || !slices.Equal(names, slices.Compact(story)) {
		t.Fatal(names, story, err)
	}
}

// probe runs Check with one rule whose predicate is judge, registered for this test only.
func probe(t *testing.T, judge func(Input) ([]Gap, string, []Provisional), in Input) Result {
	t.Helper()
	predicates["probe"] = judge
	defer delete(predicates, "probe")
	return Check([]pagescheck.GateRule{{ID: "P", Predicate: "probe"}}, in)
}

// Expected from S2 N1: a group sees its own rows and the rows of no group, never another group's; with no group every row.
func TestGroupSees(t *testing.T) {
	row := func(id, stage, group, section string, fields map[string]any) record.Item {
		r := item(id, stage, group, section)
		r.Fields = fields
		return r
	}
	check := map[string]any{"requirement": "R", "then": []string{"a"}}
	d := readStory(t, testStore(t))
	d.Rows = []record.Item{
		row("R", "sources", "", "requirements", nil),
		row("CHK-1", "plan", "", "checks", check),
		row("CHK-2", "tests", "2", "checks", check),
		row("CAS-1", "tests", "1", "cases", map[string]any{"checks": []string{"CHK-1"}}),
		row("CAS-2", "tests", "1", "cases", map[string]any{"checks": []string{"CHK-2"}}),
	}
	for _, tc := range []struct {
		gate, stage, group string
		want               []string
	}{
		{"G4", "tests", "1", []string{"CAS-2"}},
		{"G5", "reds", "", []string{"CHK-1.1", "CHK-2.1"}},
	} {
		var got []string
		for _, note := range Check(shipped(t, tc.gate), Input{Story: d, Stage: tc.stage, Group: tc.group}).Diagnostics {
			got = append(got, note.Row)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: want %v, got %v", tc.stage, tc.want, got)
		}
	}
}

// Expected from S2 N1: a predicate that answers unknown is never met.
func TestUnknownPredicate(t *testing.T) {
	cannot := func(Input) ([]Gap, string, []Provisional) { return nil, "cannot tell", nil }
	r := probe(t, cannot, Input{Story: readStory(t, testStore(t)), Stage: "report"})
	if r.Verdict != "unknown" || len(r.Unknowns) != 1 || r.Unknowns[0].Rule != "P" {
		t.Fatal(r)
	}
}

// Expected from S2 N1: until the change is compared NoChange says "not compared" and Hash answers an error;
// a caller's own values stay.
func TestNotCompared(t *testing.T) {
	d := readStory(t, testStore(t))
	var seen Input
	keep := func(in Input) ([]Gap, string, []Provisional) { seen = in; return nil, "", nil }
	probe(t, keep, Input{Story: d, Stage: "report"})
	if seen.NoChange != "not compared" || seen.Hash == nil {
		t.Fatalf("no defaults: %q", seen.NoChange)
	}
	if _, err := seen.Hash("x"); err == nil || err.Error() != "not compared" {
		t.Fatal(err)
	}
	own := func(string) (string, error) { return "mine", nil }
	probe(t, keep, Input{Story: d, Stage: "report", NoChange: "no git", Hash: own})
	if h, err := seen.Hash("x"); seen.NoChange != "no git" || h != "mine" || err != nil {
		t.Fatalf("caller's values lost: %q %q %v", seen.NoChange, h, err)
	}
	probe(t, keep, Input{Story: d, Stage: "report", Changed: []changes.Change{}})
	if seen.NoChange != "" {
		t.Fatalf("a compared change called %q", seen.NoChange)
	}
}

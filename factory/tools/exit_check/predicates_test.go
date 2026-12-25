// card: C3-3, A27

package exitcheck

import (
	"maps"
	"slices"
	"strings"
	"testing"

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
			if r.Debts[0].Rule != tc.gate || !strings.HasPrefix(r.Debts[0].What, rules[0].Debt) || !slices.Equal(r.Debts[0].Doors, []string{rules[0].Door}) {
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

// Expected from S2 N1: the closing look at reds sees the results of both groups; the map and gatePairs name the same story predicates.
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
	if names := slices.Sorted(maps.Keys(predicates)); !slices.Equal(names, slices.Sorted(slices.Values(pagescheck.StoryPredicates()))) {
		t.Fatal(names)
	}
}

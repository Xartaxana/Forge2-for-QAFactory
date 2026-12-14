// card: C3-3, A27

package exitcheck

import (
	"slices"
	"strings"
	"testing"

	"factory/tools/record"
)

func item(id, section string, fields map[string]any) record.Item {
	return record.Item{ID: id, Stage: "sources", State: "live", Draft: record.Draft{Section: section, Fields: fields}}
}

// C3-3 K2/K3/K7/K8, AR-23: only this stage and group, live rows,
// no implicit success on an absent section or an undeclared empty kind.
func TestRowOrEmpty(t *testing.T) {
	rules, ok := loadRules("../..")
	if !ok {
		t.Fatal("cannot read shipped rules")
	}
	rule := rules["X1"]
	allowed := func(section, kind string) bool { return kind == "no_"+section }
	row := item("REQ-1", "requirements", map[string]any{"text": "private material"})
	empty := item("REQ-2", "requirements", nil)
	empty.Empty = "no_requirements"
	badEmpty, wrongGroup, wrongStage, stale := empty, row, row, row
	badEmpty.Empty = "no_questions"
	wrongGroup.Group = "elsewhere"
	wrongStage.Stage = "plan"
	stale.State = "stale"
	revised := stale
	revised.Supersedes, revised.ID = row.ID, "REQ-3"
	unrelated := item("SRC-4", "sources", map[string]any{"text": "read me"})
	for _, tc := range []struct {
		name     string
		rows     []record.Item
		wantDebt bool
	}{
		{"missing", nil, true}, {"explicit", []record.Item{empty}, false},
		{"actual", []record.Item{row, unrelated}, false}, {"both", []record.Item{empty, row}, true},
		{"wrong empty", []record.Item{badEmpty}, true}, {"stale", []record.Item{stale}, true},
		{"different scope", []record.Item{wrongGroup, wrongStage}, true},
		{"no resurrection", []record.Item{row, revised}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := result("QA-1", "sources")
			s := record.Story{Rows: tc.rows}
			r.checkLeaves(rule, []string{"requirements"}, s.Live(""), allowed)
			if (len(r.Debts) != 0) != tc.wantDebt {
				t.Fatalf("unexpected debts: %+v", r)
			}
			if !tc.wantDebt {
				return
			}
			d := r.Debts[0]
			if r.ExitCode() != 1 || d.Row != "requirements" || d.Rule != "X1" || d.OwedBy != "sources" || d.Kind != "refused" ||
				!strings.HasPrefix(d.What, rule.Debt) || !slices.Equal(d.Doors, []string{rule.Door}) || strings.Contains(d.What, "private") {
				t.Fatalf("debt lost its witness or door: %+v", r)
			}
		})
	}
}

// C3-3 K11, frame 2 OUTCOME: one explained outcome per issued ID.
// Only a linked live question can witness "asked"; text alone cannot.
func TestKnowledgeOutcome(t *testing.T) {
	rules, ok := loadRules("../..")
	if !ok {
		t.Fatal("cannot read shipped rules")
	}
	issued := []string{"KN-1", "KN-2", "KN-3", "KN-4"}
	done := item("F-1", "findings", map[string]any{"about": "knowledge:KN-1", "outcome": "done"})
	na := item("F-2", "findings", map[string]any{"about": "knowledge:KN-2", "outcome": "not_applicable", "why": "not in this release"})
	unavailable := item("F-3", "findings", map[string]any{"about": "knowledge:KN-3", "outcome": "unavailable", "attempts": []any{"looked in the supplied notes"}})
	asked := item("F-4", "findings", map[string]any{"about": "knowledge:KN-4", "outcome": "asked", "question": "Q-1"})
	question := item("Q-1", "questions", map[string]any{"text": "Which version?"})
	unrelated := item("F-5", "findings", map[string]any{"about": "REQ-3"})
	base := []record.Item{asked, question, done, na, unavailable, unrelated}
	run := func(ids []string, items []record.Item) Result {
		s := record.Story{Rows: items}
		r := result("QA-1", "sources")
		r.checkKnowledge(rules["X7"], ids, s.Live(""))
		return r
	}
	if got := run(issued, base); len(got.Debts) != 0 {
		t.Fatal(got)
	}
	if got := run([]string{}, []record.Item{unrelated}); len(got.Debts) != 0 {
		t.Fatal(got)
	}
	for _, tc := range []struct {
		name   string
		change func([]record.Item) []record.Item
	}{
		{"missing ID", func(v []record.Item) []record.Item { return v[:4] }},
		{"unlinked question", func(v []record.Item) []record.Item { v[1].State = "stale"; return v }},
		{"empty question", func(v []record.Item) []record.Item { v[1].Empty = "no_questions"; return v }},
		{"wrong group", func(v []record.Item) []record.Item { v[0].Group = "B"; return v }},
		{"wrong stage", func(v []record.Item) []record.Item { v[2].Stage = "product"; return v }},
		{"duplicate outcome", func(v []record.Item) []record.Item { return append(v, done) }},
		{"unissued ID", func(v []record.Item) []record.Item {
			return append(v, item("F-6", "findings", map[string]any{"about": "knowledge:KN-9", "outcome": "done"}))
		}},
		{"unknown outcome", func(v []record.Item) []record.Item {
			v[2].Fields = map[string]any{"about": "knowledge:KN-1", "outcome": "claimed"}
			return v
		}},
		{"missing why", func(v []record.Item) []record.Item {
			v[3].Fields = map[string]any{"about": "knowledge:KN-2", "outcome": "not_applicable", "why": " "}
			return v
		}},
		{"blank attempt", func(v []record.Item) []record.Item {
			v[4].Fields = map[string]any{"about": "knowledge:KN-3", "outcome": "unavailable", "attempts": []string{"looked", " "}}
			return v
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := run(issued, tc.change(slices.Clone(base)))
			if len(got.Debts) != 1 || got.Debts[0].Rule != "X7" || got.ExitCode() != 1 {
				t.Fatalf("unexpected result: %+v", got)
			}
		})
	}
}

func TestUnknownBinding(t *testing.T) {
	for _, ids := range [][]string{nil, {""}, {" "}, {"KN-2", "KN-2"}, {"KN-1/../KN-3"}} {
		if validIssued(ids) {
			t.Fatalf("invalid issued IDs: %q", ids)
		}
	}
	if !validIssued([]string{}) || !validIssued([]string{"KN-1", "KN-5"}) {
		t.Fatal("lost an explicit list")
	}
}

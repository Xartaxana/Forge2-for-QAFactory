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
	rule, _, ok := loadRules("../..")
	if !ok {
		t.Fatal("cannot read shipped rules")
	}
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

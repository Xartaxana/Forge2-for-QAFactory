// card: C3-3, A27

package exitcheck

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pagescheck "factory/tools/pages_check"
)

// Expected from A27 section 1 and C3-3 K1. W1 is a build check, never
// an extra stage debt. A missing, unsupported or partial table cannot pass.
func TestThinGateTable(t *testing.T) {
	rules, err := pagescheck.ReadGateRules("../..")
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 3 || !supported(rules) {
		t.Fatalf("unexpected shipped rules: %+v", rules)
	}
	for i, rule := range rules {
		if !strings.Contains(rule.Door, "row") || !strings.Contains(rule.Origin, rule.ID) {
			t.Errorf("%s: no move or source in the table", rule.ID)
		}
		for _, bad := range []struct{ field, value string }{
			{"checks", "not_built"}, {"when", "stop"}, {"protects", " "}, {"owner", "other"},
		} {
			change := append([]pagescheck.GateRule(nil), rules...)
			switch bad.field {
			case "checks":
				change[i].Predicate = bad.value
			case "when":
				change[i].When = bad.value
			case "protects":
				change[i].Protects = bad.value
			case "owner":
				change[i].Owner = bad.value
			}
			if supported(change) {
				t.Errorf("accepted broken %s on %s", bad.field, rule.ID)
			}
		}
	}
}

// C3-3 AR-18: distinguish no due rules (3) from a record read failure
// (2), and never return a false success or echo an untrusted path.
func TestAbsentGateRules(t *testing.T) {
	root := t.TempDir()
	record := readStory(t, testStore(t))
	data := filepath.Join(root, "data")
	if err := os.Mkdir(data, 0700); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		"", `{"schema":"gate-rules/1","rows":[]}`, `{}`,
		`{"schema":"gate-rules/1","rows":[{"id":"W1","when":"ci","checks":"rows_walk","door":"Fix the stage row","debt":"Broken link"}]}`,
	} {
		if body != "" {
			if err := os.WriteFile(filepath.Join(data, "gate-rules.yaml"), []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
		}
		r := Check(root, "sources", record, []string{})
		expect(t, r, 3, "unknown", 0, 1)
		if r.Unknowns[0].Rule != "gate-rules" {
			t.Fatal("missing or partial table not identified", r)
		}
	}
	u := Unreadable("../private", "invalid value")
	b, err := json.Marshal(u)
	if err != nil || strings.Contains(string(b), "private") || strings.Contains(string(b), "invalid value") || strings.Contains(string(b), "null") {
		t.Fatalf("bad refusal: %s (%v)", b, err)
	}
	if u.ExitCode() != 2 || u.Verdict != "unknown" || len(u.Unknowns) != 1 || (Result{}).ExitCode() == 0 {
		t.Fatalf("read error accepted: %+v", u)
	}
}

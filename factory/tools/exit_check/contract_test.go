// card: C3-3, A27

package exitcheck

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
		// implied column present, but no rule carries the knowledge predicate
		`{"schema":"gate-rules/1","rows":[{"id":"X1","implied":true,"over":["leaves"],"when":"exit","checks":"row_or_empty","owner":"data","class":"presence","debt":"d","door":"d","protects":"p","origin":"o","on_unknown":"ask"}]}`,
	} {
		if body != "" {
			if err := os.WriteFile(filepath.Join(data, "gate-rules.yaml"), []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
		}
		r := Check(root, "sources", record)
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

// card: C3-2, A27

package rows

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// Expected from: C3-2 stage table with A27's thin leaves. Delivery is a
// separate reach check, not an X1 obligation. Only tests can group checks.
func TestLoadShippedStory(t *testing.T) {
	routes, err := Routes("../..")
	stages, ok := routes["story"]
	if err != nil || !ok {
		t.Fatal(err, ok)
	}
	want := map[string]string{
		"sources": "sources understanding requirements questions",
		"product": "runs evidence",
		"plan":    "expectations checks diff_hunks",
		"tests":   "cases tests links runs results evidence",
		"reds":    "reds bugs",
		"report":  "results",
	}
	if len(stages) != len(want) {
		t.Fatalf("got %d stages", len(stages))
	}
	for _, s := range stages {
		if !slices.Equal(s.Required, strings.Fields(want[s.ID])) {
			t.Errorf("%s requires %v", s.ID, s.Required)
		}
		if *s.Grouped != (s.ID == "tests") || s.ID == "tests" && s.ParallelMax != 2 {
			t.Errorf("unexpected grouping at %s", s.ID)
		}
	}
	report := stages[len(stages)-1]
	if !slices.Contains(report.Optional, "delivery") || !slices.Equal(report.Reads, []string{"*"}) {
		t.Error("report must read all live sections and allow delivery")
	}
}

// Expected from: C3-2 K1, K2, K4 and A27. Broken package data cannot
// silently select a different plan or return a runnable prefix.
func TestLoadRefusesBrokenStory(t *testing.T) {
	root := testpkg.Package(t, "craft")
	dir := filepath.Join(root, "data")
	for _, tc := range []struct{ name, file, old, replacement, reason string }{
		{"missing launch table", "launches", "", "", "launches.yaml (A1)"},
		{"missing brief table", "assignments", "", "", "assignments.yaml"},
		{"zero cap", "launches", `"tokens":300000`, `"tokens":0`, "nonpositive cap"},
		{"no warning", "launches", `"warn_at":0.8`, `"warn_at":1`, "warning"},
		{"bad lease", "launches", `"stand":"none"`, `"stand":"skip"`, "stand"},
		{"unknown scope", "launches", `"read","write_work"`, `"read","all"`, "tools"},
		{"repeated scope", "launches", `"read","write_work"`, `"read","read"`, "tools"},
		{"wrong X1", "gate-rules", "row_or_empty", "knowledge_outcome", "gate-rules.yaml (C3-3)"},
		{"unreadable gate", "gate-rules", "{", "[", "gate-rules.yaml (C3-3)"},
		{"unreadable schema", "record-schema", "{", "[", "record-schema.yaml (C3-1)"},
		{"unreadable key table", "knowledge-keys", "{", "[", "expected a JSON object"},
		{"missing table", "routes", "", "", "routes.yaml"},
		{"wrong schema", "stages", "stages/1", "stages/2", "schema"},
		{"duplicate key", "routes", `"id":`, `"id":"story", "id":`, "duplicate"},
		{"undeclared field", "stages", `"id":`, `"command":"x", "id":`, "unknown field"},
		{"dangling stage", "routes", `"plan"`, `"other"`, "other"},
		{"repeated step", "routes", `"product"`, `"sources"`, "repeated"},
		{"ambiguous definition", "stages", `"id": "reds"`, `"id": "tests"`, "tests"},
		{"invalid section", "stages", `"unknowns"`, `"../unknowns"`, "invalid"},
		{"conflicting leaf", "stages", `"exits"`, `"questions"`, "repeated"},
		{"future read", "stages", `"reads": ["sources"`, `"reads": ["tests"`, "earlier"},
		{"partial report", "stages", `["*"]`, `["results"]`, "all live"},
		{"missing craft", "stages", `"test-design"`, `"unnamed"`, "unnamed"},
		{"premature stop", "stages", `"stop": "none"`, `"stop": "approve"`, "stop"},
		{"absent index", "craft-pages", "", "", "craft-pages.yaml"},
		{"stage on no route", "routes", `"reds", `, "", "on no route"},
		{"free route is a route", "record-schema", `"free_route": "none"`, `"free_route": "story"`, "free_route"},
		{"launch_at undefined stage", "assignments", `"launch_at": ["tests", "report"]`, `"launch_at": ["tests", "nowhere"]`, `launch_at names undefined stage "nowhere"`},
		{"staged row with launch_at", "assignments", `"stage": "sources",`, `"stage": "sources", "launch_at": ["plan"],`, "launch_at on a staged row"},
		{"route row without stages", "routes", `["sources", "product", "plan", "tests", "reds", "report"]`, `[]`, "empty route"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edit(t, filepath.Join(dir, tc.file+".yaml"), tc.old, tc.replacement)
			got, err := Routes(root)
			if got != nil || err == nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("got %d stages, error %v; want %q", len(got), err, tc.reason)
			}
		})
	}
}

func edit(t *testing.T, path, old, replacement string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(b), old) {
		t.Fatalf("missing fixture fragment %q: %v", old, err)
	}
	t.Cleanup(func() {
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	})
	if old == "" {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err = os.WriteFile(path, []byte(strings.Replace(string(b), old, replacement, 1)), 0600); err != nil {
		t.Fatal(err)
	}
}

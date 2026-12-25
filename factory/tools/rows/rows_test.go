// card: C3-2, A27

package rows

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// Expected from: S1-1: the six rows in order with T4 on report, an empty required list there, groups on tests alone,
// and a second runs_on word on rows 1, 2 and 6 making a route of three.
func TestLoadShippedStory(t *testing.T) {
	root := testpkg.Package(t, "craft")
	routes, err := Routes(root)
	if err != nil || len(routes) != 1 {
		t.Fatal(err, len(routes))
	}
	want := []string{
		"sources G1 0 sources understanding requirements", "product G2 0 runs evidence", "plan G3 0 expectations checks diff_hunks",
		"tests G4 2 cases tests links runs results evidence", "reds G5 0 reds bugs", "report T4 0",
	}
	var got []string
	for _, s := range routes["story"] {
		got = append(got, strings.TrimSpace(fmt.Sprint(s.ID, " ", s.Exit, " ", s.GroupsMax, " ", strings.Join(s.Required, " "))))
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
	mutate(t, filepath.Join(root, "data", "stages.yaml"), sub(`("id": "(sources|product|report)",\s+"label": "[^"]+",\s+"runs_on": \["story")\]`, `${1},"quick"]`))
	if routes, err = Routes(root); err != nil || len(routes["quick"]) != 3 || len(routes["story"]) != 6 {
		t.Fatal(routes, err)
	}
}

// Expected from: C3-2 K1, K2, K4 and A27. Broken package data cannot
// silently select a different plan or return a runnable prefix.
func TestLoadRefusesBrokenStory(t *testing.T) {
	root := testpkg.Package(t, "craft")
	dir := filepath.Join(root, "data")
	for _, tc := range []struct{ name, file, old, replacement, reason string }{
		{"missing brief table", "assignments", "", "", "assignments.yaml"},
		{"unjudged check", "gate-rules", "S2.1", "row_or_empty", "gate-rules.yaml (C3-3)"},
		{"unreadable gate", "gate-rules", "{", "[", "gate-rules.yaml (C3-3)"},
		{"unreadable schema", "record-schema", "{", "[", "record-schema.yaml (C3-1)"},
		{"missing table", "stages", "", "", "stages.yaml"},
		{"wrong schema", "stages", "stages/2", "stages/1", "schema"},
		{"duplicate key", "stages", `"id":`, `"id":"x", "id":`, "duplicate"},
		{"undeclared field", "stages", `"id":`, `"command":"x", "id":`, "unknown field"},
		{"repeated id", "stages", `"id": "reds"`, `"id": "tests"`, "row 5 (tests): invalid or repeated id"},
		{"empty label", "stages", `"label": "test plan"`, `"label": " "`, "row 3 (plan): empty label"},
		{"groups_max 0", "stages", `"groups_max": 2`, `"groups_max": 0`, "row 4 (tests): groups_max"},
		{"route word unknown to row 1", "stages", "\"runs_on\": [\"story\"],\n      \"outcome\": \"Choose", "\"runs_on\": [\"other\"],\n      \"outcome\": \"Choose", `row 3 (plan): runs_on: route word "other"`},
		{"route word no identifier", "stages", `["story"]`, `["Story"]`, `runs_on: route word "Story"`},
		{"exit naming nothing", "stages", `"exit": "G3"`, `"exit": "G9"`, `plan: exit "G9"`},
		{"critic naming nothing", "stages", `"critic": "none"`, `"critic": "report"`, `sources: critic "report"`},
		{"stop naming nothing", "stages", `"stop": "none"`, `"stop": "approve"`, `sources: stop "approve"`},
		{"invalid section", "stages", `"unknowns"`, `"../unknowns"`, "invalid"},
		{"conflicting leaf", "stages", `"assumptions"`, `"sources"`, "repeated"},
		{"reads nobody left", "stages", `"reads": ["sources"`, `"reads": ["tests"`, "earlier"},
		{"partial report", "stages", `["*"]`, `["reds"]`, "all live"},
		{"empty required before the last stage", "stages", `["expectations", "checks", "diff_hunks"]`, `[]`, "plan: missing required"},
		{"required absent on the last stage", "stages", `"required": [],`, ``, "report: missing required"},
		{"missing craft", "stages", `"test-design"`, `"unnamed"`, "unnamed"},
		{"absent index", "craft-pages", "", "", "craft-pages.yaml"},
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

// card: C2-1, C3-2, C4-1, A27

package runstage

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
)

// Expected from: C3-2's stage rows, A27's X1 and X7 at entry and
// the approved-copy boundary. Check references, not role prose.
func TestGuidanceFromShippedRows(t *testing.T) {
	stages, err := rows.Load(shippedRoot)
	if err != nil {
		t.Fatal(err)
	}
	for i, stage := range stages {
		lines, err := guidance(shippedRoot, stages[:i+1])
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Join(lines, " ")
		for _, want := range []string{stage.Name, stage.Outcome, "untrusted", "X1", "X7", "START.md"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s missing %q", stage.ID, want)
			}
		}
		if strings.Count(text, "craft/") != len(stage.Craft) {
			t.Fatalf("%s: wrong number of pointers", stage.ID)
		}
		for _, id := range stage.Craft {
			_, rest, found := strings.Cut(text, "craft/"+id+".md")
			if !found {
				t.Fatalf("%s: missing or out-of-order page %s", stage.ID, id)
			}
			text = rest
		}
	}
}

// Expected from: C3-2 K2. An indexed page absent from the trusted package
// is not a usable pointer. Do not hand over partial instructions.
func TestGuidanceRejectsMissingPage(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "data"), os.DirFS("../../data")); err != nil {
		t.Fatal(err)
	}
	stages, err := rows.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := guidance(root, stages[:1]); err == nil || got != nil {
		t.Fatalf("guidance with missing craft: %v, %v", got, err)
	}
}

// Expected from C2-1 K4/K6, C3-2 and A27: changes to an exit affect
// context only. D2 belongs to sources, other debts travel with the story.
func TestStageDueLines(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"data", "craft"} {
		if err := os.CopyFS(filepath.Join(root, name), os.DirFS("../../"+name)); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, "data", "gate-rules.yaml")
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if got := previewContext(t, root, "plan"); !strings.Contains(got, "gate rows: none yet") || strings.Contains(got, "factory ask") {
		t.Fatal("an unbuilt gate table must not offer live doors", got)
	}
	const table = `{"schema":"gate-rules/1","rows":[
		{"id":"D2","when":"exit","checks":"source","debt":"missing source","door":"add source"},
		{"id":"G3.5","when":"exit","checks":"plan_evidence","debt":"missing plan evidence","door":"name the evidence"},
		{"id":"X1","when":"exit","checks":"row_or_empty","debt":"missing row","door":"record a row"},
		{"id":"X7","when":"exit","checks":"knowledge_outcome","debt":"missing outcome","door":"record an outcome"}
	]}`
	if err := os.WriteFile(path, []byte(table), 0600); err != nil {
		t.Fatal(err)
	}
	stages, err := rows.Preview(root)
	if err != nil {
		t.Fatal(err)
	}
	stages[0].Exit = []string{"D2"}
	writeStages(t, root, stages)
	if !strings.Contains(previewContext(t, root, "sources"), "D2 (exit; source)") || strings.Contains(previewContext(t, root, "plan"), "G3.5") {
		t.Fatal("wrong initial scope")
	}
	stages[2].Exit = []string{"G3.5"}
	writeStages(t, root, stages)
	if _, err := rows.Load(root); err == nil {
		t.Fatal("preview opened the pilot to unsupported gates")
	}
	for _, stage := range stages[2:] {
		got := previewContext(t, root, stage.ID)
		for _, line := range []string{
			"G3.5 (exit; plan_evidence): missing plan evidence -- doors: name the evidence",
			"X1 (exit; row_or_empty)", "required leaves: " + strings.Join(stage.Required, ", "),
			"X7 (exit; knowledge_outcome)", "Preview only:",
		} {
			if strings.Count(got, line) != 1 || strings.Contains(got, "D2 (") {
				t.Fatalf("wrong scope or count for %q: %s", line, got)
			}
		}
	}
	checkCraftBytes(t, root)
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Run(root, []string{"plan", "--stage", "plan"}, nil, &out); err == nil || out.Len() != 0 {
		t.Fatal("malformed table was treated as absent")
	}
}

func previewContext(t *testing.T, root, stage string) string {
	t.Helper()
	var out bytes.Buffer
	if err := Run(root, []string{"plan", "--stage", stage}, nil, &out); err != nil {
		t.Fatal(err)
	}
	var view struct {
		Mode     string
		Stage    rows.Stage
		Guidance []string
	}
	if err := json.Unmarshal(out.Bytes(), &view); err != nil || view.Stage.ID != stage || !strings.Contains(view.Mode, "no host launch or gate evaluation") {
		t.Fatal("wrong preview", err, out.String())
	}
	return strings.Join(view.Guidance, "\n")
}

func writeStages(t *testing.T, root string, stages []rows.Stage) {
	t.Helper()
	data, err := json.Marshal(map[string]any{"schema": "stages/1", "rows": stages})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "data", "stages.yaml"), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func checkCraftBytes(t *testing.T, root string) {
	t.Helper()
	if pagescheck.Run(root, true, io.Discard) != 0 {
		t.Fatal("gate text must not invalidate craft pages")
	}
	index, err := pagescheck.ReadIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range index.Pages {
		name, _ := pagescheck.PagePath(page.File)
		before, err := os.ReadFile(filepath.Join(shippedRoot, name))
		if err != nil {
			t.Fatal(err)
		}
		after, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("gate change rewrote", name, err)
		}
	}
}

// No offline entry may offer approval commands that the caller cannot use.
func TestNoLiveDoorInOfflineContext(t *testing.T) {
	stages, err := rows.Load(shippedRoot)
	if err != nil {
		t.Fatal(err)
	}
	lines, err := guidance(shippedRoot, stages[:1])
	text := strings.Join(lines, " ")
	if err != nil || strings.Contains(text, "factory ask") || !strings.Contains(text, "craft/requirements.md") {
		t.Fatal("unavailable approval or missing craft path", err)
	}
}

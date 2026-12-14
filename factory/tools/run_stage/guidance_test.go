// card: C3-2, C4-1, A27

package runstage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/rows"
)

// Expected from: C3-2's stage rows, A27's X1 and X7 at entry and
// the approved-copy boundary. Check references, not role prose.
func TestGuidanceFromShippedRows(t *testing.T) {
	stages, err := rows.Load(shippedRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, stage := range stages {
		lines, err := guidance(shippedRoot, stage, true)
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
	if got, err := guidance(root, stages[0], true); err == nil || got != nil {
		t.Fatalf("guidance with missing craft: %v, %v", got, err)
	}
}

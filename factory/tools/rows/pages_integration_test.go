// card: C3-2, C2-1

package rows

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCraftReferencesUseRegularPages(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"data", "craft"} {
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS("../../"+dir)); err != nil {
			t.Fatal(err)
		}
	}
	ids := []string{"requirements", "report"}
	want := []string{"craft/requirements.md", "craft/report.md"}
	paths, err := CraftReferences(root, ids)
	if err != nil || !slices.Equal(paths, want) {
		t.Fatal(paths, err)
	}
	if err := os.Remove(filepath.Join(root, "craft", "report.md")); err != nil {
		t.Fatal(err)
	}
	paths, err = CraftReferences(root, ids)
	if err == nil || !strings.Contains(err.Error(), "craft/report.md") || paths != nil {
		t.Fatal(paths, err)
	}
}

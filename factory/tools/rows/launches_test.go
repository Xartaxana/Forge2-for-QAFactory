// card: A1, L-467LOQ (node N4a)

package rows

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Expected from: the shipped launches.yaml (free_plan: wall_s 2400, tools read write exec web) and A1's strict table:
// a field the row type does not name is refused, as the walk refuses it.
func TestReadLaunches(t *testing.T) {
	items, err := ReadLaunches("../..")
	if err != nil {
		t.Fatal(err)
	}
	row, ok := FindLaunch(items, "performer", "free_plan")
	if !ok || row.Wall != 2400 || !slices.Equal(row.Tools, []string{"read", "write", "exec", "web"}) {
		t.Errorf("free_plan row: %v %v", row, ok)
	}
	if _, ok := FindLaunch(items, "performer", "nope"); ok {
		t.Error("an absent stage was found")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "data/launches.yaml"), []byte(`{"schema":"launches/1","rows":[{"kind":"performer","stage":"x","wall_s":5,"surprise":1}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadLaunches(dir); err == nil {
		t.Error("an unknown field was accepted")
	}
}

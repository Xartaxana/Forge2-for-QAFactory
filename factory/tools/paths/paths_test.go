// card: C4-15

package paths

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Expected from C4-15: nearest physical directory wins, files and Git roots do not.
func TestMarkerWalk(t *testing.T) {
	outer, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	inner := filepath.Join(outer, "sub")
	start := filepath.Join(inner, ".git")
	if err := os.MkdirAll(start, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := Find(start); err == nil || !strings.Contains(err.Error(), "no root: walked") {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(start, Marker), nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{outer, inner} {
		if err := os.Mkdir(filepath.Join(dir, Marker), 0700); err != nil {
			t.Fatal(err)
		}
		r, err := Find(start)
		if err != nil || r.Project != dir || r.Work != filepath.Join(dir, Marker) {
			t.Fatalf("%+v %v", r, err)
		}
	}
	alias := filepath.Join(outer, "link")
	if err := os.Symlink(start, alias); err != nil {
		t.Skip(err)
	}
	if r, err := Find(alias); err != nil || r.Project != inner {
		t.Fatal(r, err)
	}
	if err := os.Symlink(outer, filepath.Join(inner, Marker, Marker)); err != nil {
		t.Fatal(err)
	}
	if _, err := Find(filepath.Join(inner, Marker)); err == nil {
		t.Fatal("linked marker accepted")
	}
}

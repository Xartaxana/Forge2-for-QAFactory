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

// C4-15 Rel: separators, case and outside (F12 of the PR 101 review).
func TestRel(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Proj")
	for _, c := range []struct {
		target string
		fold   bool
		want   string
		inside bool
	}{
		{filepath.Join(root, "a", "b"), false, "a/b", true},
		{root + string(filepath.Separator) + "a" + string(filepath.Separator) + ".." + string(filepath.Separator) + "c", false, "c", true},
		{root, false, ".", true},
		{filepath.Join(filepath.Dir(root), "proj", "x"), false, "", false},
		{filepath.Join(filepath.Dir(root), "proj", "x"), true, "x", true},
		{root + "2", true, "", false},
		{filepath.Dir(root), true, "", false},
		{filepath.Join(root, "..", "Other"), true, "", false},
	} {
		if got, inside := rel(root, c.target, c.fold); got != c.want || inside != c.inside {
			t.Errorf("rel(%q, %q, %v) = %q, %v", root, c.target, c.fold, got, inside)
		}
	}
	if _, inside := Rel(root, filepath.Join(root, "x")); !inside {
		t.Fatal("Rel refused a child")
	}
}

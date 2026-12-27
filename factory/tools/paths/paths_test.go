// card: C4-15

package paths

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// setFolds sets the package's one fold for a test and restores it when the test ends (the tests are not parallel).
func setFolds(t *testing.T, v bool) {
	old := folds
	folds = v
	t.Cleanup(func() { folds = old })
}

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
	if !testpkg.Symlink(t, start, alias) {
		t.Skip("no link")
	}
	if r, err := Find(alias); err != nil || r.Project != inner {
		t.Fatal(r, err)
	}
	if !testpkg.Symlink(t, outer, filepath.Join(inner, Marker, Marker)) {
		t.Skip("no link")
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
		setFolds(t, c.fold)
		if got, inside, err := Rel(root, c.target); got != c.want || inside != c.inside || err != nil {
			t.Errorf("Rel(%q, %q, fold %v) = %q, %v", root, c.target, c.fold, got, inside)
		}
	}
	if _, inside, err := Rel(root, filepath.Join(root, "x")); !inside || err != nil {
		t.Fatal("Rel refused a child", err)
	}
}

// R2: a name under the work root prints relative to the project root with `/`
// (RULES Delivery and reporting); a work root outside it refuses with no name (F-b).
func TestWorkRel(t *testing.T) {
	project := filepath.Join(t.TempDir(), "Proj")
	if got, err := WorkRel(project, filepath.Join(project, Marker), "stories/QA-1"); got != ".light-factory/stories/QA-1" || err != nil {
		t.Fatalf("inside: %q, %v", got, err)
	}
	got, err := WorkRel(project, filepath.Join(filepath.Dir(project), "Other"), "stories/QA-1")
	if got != "" || err == nil || !strings.Contains(err.Error(), "work root lies outside the project") {
		t.Fatalf("outside: %q, %v", got, err)
	}
}

// C1: a volume root has a trailing separator; its children are inside.
func TestRelVolumeRoot(t *testing.T) {
	vol := filepath.VolumeName(t.TempDir()) + string(filepath.Separator)
	setFolds(t, false)
	for target, want := range map[string]string{vol: ".", filepath.Join(vol, "a"): "a", filepath.Join(vol, "a", "b"): "a/b"} {
		if got, inside, err := Rel(vol, target); got != want || !inside || err != nil {
			t.Errorf("Rel(%q, %q) = %q, %v, %v", vol, target, got, inside, err)
		}
	}
}

// C1: an Abs error is returned, never folded into "outside".
func TestRelAbsError(t *testing.T) {
	gone := t.TempDir()
	t.Chdir(gone)
	if err := os.Remove(gone); err != nil {
		t.Skip(err)
	}
	if _, err := filepath.Abs("x"); err == nil {
		t.Skip("Abs works without a working directory here")
	}
	if _, inside, err := Rel("x", "y"); err == nil || inside {
		t.Fatal("Abs error folded", inside, err)
	}
}

// Expected from part B r4 F4: the marker segment compares with Rel's fold, a trailing dot or space trimmed first.
func TestIsMarker(t *testing.T) {
	for seg, want := range map[string][2]bool{ // without fold, with fold
		".light-factory": {true, true}, ".LIGHT-FACTORY": {false, true}, ".light-factory.": {true, true},
		".Light-Factory. ": {false, true}, "light-factory": {false, false}, ".light-factory2": {false, false},
	} {
		setFolds(t, false)
		off := IsMarker(seg)
		setFolds(t, true)
		if got := [2]bool{off, IsMarker(seg)}; got != want {
			t.Errorf("IsMarker(%q) = %v, want %v", seg, got, want)
		}
	}
}

// Expected from project-knowledge spec N4 item 1: suffix forms are cut, absolute is kept, empty names nothing, outside is not inside.
func TestPlace(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Proj")
	abs := filepath.Join(filepath.Dir(root), "other", "f.md")
	for _, c := range []struct {
		ref    string
		want   string
		inside bool
		ok     bool
	}{
		{" a/b.go ", filepath.Join(root, "a", "b.go"), true, true},
		{"a/b.go#top", filepath.Join(root, "a", "b.go"), true, true},
		{"a/b_test.go::TestX", filepath.Join(root, "a", "b_test.go"), true, true},
		{"a/b.go:12", filepath.Join(root, "a", "b.go"), true, true},
		{abs, abs, false, true},
		{"../x", filepath.Join(filepath.Dir(root), "x"), false, true},
		{" #top", "", false, false},
		{"", "", false, false},
	} {
		if p, in, ok := Place(root, c.ref); p != c.want || in != c.inside || ok != c.ok {
			t.Errorf("Place(%q) = %q %v %v, want %q %v %v", c.ref, p, in, ok, c.want, c.inside, c.ok)
		}
	}
}

// Expected from the N2 card (finding 7 of t-10590LOQ): Resolve gives a new file under a link its target's name, refuses a `..` segment
// (any separator) before a link is read, and refuses a dangling link on the way; Same folds as this system folds.
func TestResolve(t *testing.T) {
	base, err := Canon(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(base, "real", "docs"), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		filepath.Join(base, "real", "docs", "new", "a.go"): filepath.Join(base, "real", "docs", "new", "a.go"),
		filepath.Join(base, "real"):                        filepath.Join(base, "real"),
		filepath.Join(base, "a..b", "x"):                   filepath.Join(base, "a..b", "x"),
	} {
		if got, err := Resolve(path); err != nil || got != want {
			t.Errorf("Resolve(%q) = %q, %v", path, got, err)
		}
	}
	t.Run("links", func(t *testing.T) { // a refused link skips visibly: a run that never made one proves nothing
		if !testpkg.Symlink(t, filepath.Join(base, "real"), filepath.Join(base, "link")) {
			t.Skip("no link")
		}
		if got, err := Resolve(filepath.Join(base, "link", "docs", "new.go")); err != nil || got != filepath.Join(base, "real", "docs", "new.go") {
			t.Errorf("a new file under a link: %q %v", got, err)
		}
		if !testpkg.Symlink(t, filepath.Join(base, "gone"), filepath.Join(base, "dangling")) {
			t.Skip("no link")
		}
		for _, p := range []string{"dangling", filepath.Join("dangling", "x.go")} {
			if _, err := Resolve(filepath.Join(base, p)); err == nil {
				t.Errorf("a dangling link on the way passed: %s", p)
			}
		}
	})
	for _, p := range []string{"free/t-1/docs/L/../../src/a.go", "..", `a\..\b`, base + "/link/../x", "a/../"} {
		// finding 10 of t-10758IMT: a caller names the move by the sentinel, not by its own split of the text (`a\..\b` on Linux)
		if _, err := Resolve(p); !errors.Is(err, errDotDot) || !strings.Contains(err.Error(), "holds a .. segment; name it without") {
			t.Errorf("Resolve(%q): %v", p, err)
		}
	}
	if Same("A", "a") != folds || !Same("a", "a") || Same("a", "b") {
		t.Error("Same")
	}
}

// Expected from the Architect's ruling on finding 2 of t-10755IMT: a Windows junction, which EvalSymlinks leaves in place, is
// resolved by Resolve and Canon alike; a junction loop is an error. Windows only.
func TestJunctions(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("a junction is a Windows link")
	}
	base, err := Canon(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	junction := func(link, target string) {
		t.Helper()
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Fatalf("mklink: %v %s", err, out)
		}
	}
	if err := os.MkdirAll(filepath.Join(base, "outside", "docs"), 0o700); err != nil {
		t.Fatal(err)
	}
	junction(filepath.Join(base, "J"), filepath.Join(base, "outside"))
	if got, err := Resolve(filepath.Join(base, "J", "new", "a.go")); err != nil || got != filepath.Join(base, "outside", "new", "a.go") {
		t.Errorf("a new file under a junction: %q %v", got, err)
	}
	if a, b := Canon(filepath.Join(base, "J", "docs")); b != nil || a != filepath.Join(base, "outside", "docs") {
		t.Errorf("Canon through a junction: %q %v", a, b)
	}
	if err := os.Mkdir(filepath.Join(base, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	junction(filepath.Join(base, "y"), filepath.Join(base, "x"))
	if err := os.Remove(filepath.Join(base, "x")); err != nil {
		t.Fatal(err)
	}
	junction(filepath.Join(base, "x"), filepath.Join(base, "y"))
	if _, err := Canon(filepath.Join(base, "x")); err == nil || !strings.Contains(err.Error(), "too many links") {
		t.Errorf("a junction loop: %v", err)
	}
	if err := os.Mkdir(filepath.Join(base, "gone"), 0o700); err != nil {
		t.Fatal(err)
	}
	junction(filepath.Join(base, "dang"), filepath.Join(base, "gone"))
	if err := os.Remove(filepath.Join(base, "gone")); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(filepath.Join(base, "dang", "x.go")); err == nil {
		t.Error("a new file under a dangling junction passed")
	}
	if err := os.MkdirAll(filepath.Join(base, "outside", Marker), 0o700); err != nil {
		t.Fatal(err)
	}
	if r, err := Find(filepath.Join(base, "J", "docs")); err != nil || r.Project != filepath.Join(base, "outside") {
		t.Errorf("Find under a junction: %+v %v", r, err)
	}
}

// card: L-343JGZ (node N3)

package changes

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// sh runs a real git (and nothing else) in dir; the identity flags keep the person's config out of it.
func sh(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

func put(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// repo is a repository with a.txt, b.txt and a .gitignore committed (none when empty is set: git init only).
func repo(t *testing.T, empty bool) string {
	t.Helper()
	dir := t.TempDir()
	sh(t, dir, "init", "-q")
	if !empty {
		put(t, dir, "a.txt", "a")
		put(t, dir, "b.txt", "b")
		put(t, dir, ".gitignore", "*.log\n")
		sh(t, dir, "add", ".")
		sh(t, dir, "commit", "-q", "-m", "one")
	}
	return dir
}

func names(cs []Change) (out []string) {
	for _, c := range cs {
		out = append(out, c.Path)
	}
	return out
}

// Expected from the card's rows 2, 3 and 11 (rulings Q1): her work in progress at the start is never shown untouched, shown when it
// changes again or is reverted; a commit, a rename (both sides), a deletion and a new file are shown; an ignored file is not.
func TestSinceTheBaseline(t *testing.T) {
	for _, c := range []struct {
		name        string
		empty       bool
		before, act func(t *testing.T, d string)
		want        []string
	}{
		{"her dirty file untouched", false, func(t *testing.T, d string) { put(t, d, "a.txt", "mine") }, func(*testing.T, string) {}, nil},
		{"her dirty file changed again", false, func(t *testing.T, d string) { put(t, d, "a.txt", "mine") }, func(t *testing.T, d string) { put(t, d, "a.txt", "mine2") }, []string{"a.txt"}},
		{"her dirty file reverted", false, func(t *testing.T, d string) { put(t, d, "a.txt", "mine") }, func(t *testing.T, d string) { put(t, d, "a.txt", "a") }, []string{"a.txt"}},
		{"a commit of the agent", false, func(*testing.T, string) {}, func(t *testing.T, d string) { put(t, d, "b.txt", "x"); sh(t, d, "commit", "-q", "-am", "two") }, []string{"b.txt"}},
		{"a rename", false, func(*testing.T, string) {}, func(t *testing.T, d string) { sh(t, d, "mv", "a.txt", "c.txt") }, []string{"a.txt", "c.txt"}},
		{"a deletion", false, func(*testing.T, string) {}, func(t *testing.T, d string) {
			if err := os.Remove(filepath.Join(d, "b.txt")); err != nil {
				t.Fatal(err)
			}
		}, []string{"b.txt"}},
		{"a new file, an ignored one, a leading dash, non-ASCII", false, func(*testing.T, string) {}, func(t *testing.T, d string) {
			put(t, d, "n.txt", "n")
			put(t, d, "x.log", "x")
			put(t, d, "-dash.txt", "d")
			put(t, d, "\u00e9.txt", "e")
		}, []string{"-dash.txt", "n.txt", "\u00e9.txt"}},
		{"no commit yet", true, func(*testing.T, string) {}, func(t *testing.T, d string) { put(t, d, "n.txt", "n") }, []string{"n.txt"}},
		{"detached head and a merge in progress", false, func(*testing.T, string) {}, func(t *testing.T, d string) {
			sh(t, d, "checkout", "-q", "--detach")
			put(t, d, ".git/MERGE_HEAD", strings.TrimSpace(gitOut(t, d, "rev-parse", "HEAD"))+"\n")
			put(t, d, "n.txt", "n")
		}, []string{"n.txt"}},
	} {
		d := repo(t, c.empty)
		c.before(t, d)
		b := Take(d)
		if !b.Valid() || b.None != "" {
			t.Fatalf("%s: baseline %+v", c.name, b)
		}
		c.act(t, d)
		got, err := Since(d, b)
		if want := slices.Sorted(slices.Values(c.want)); err != nil || !slices.Equal(slices.Sorted(slices.Values(names(got))), want) {
			t.Errorf("%s: %v %v, want %v", c.name, names(got), err, want)
		}
	}
}

func gitOut(t *testing.T, d string, args ...string) string {
	t.Helper()
	out, err := git(d, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Expected from the plan review F3 and the card's row 13 (a monorepo): the project is a subfolder, the person's environment and
// config would point git elsewhere or cut it to the cwd; every call still reads the repository at its top, and a path outside the
// project has no project-relative name.
func TestGitChildIgnoresTheEnvironment(t *testing.T) {
	d := repo(t, false)
	other := repo(t, false)
	sh(t, d, "config", "diff.relative", "true")
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	t.Setenv("GIT_WORK_TREE", other)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(other, ".git", "index"))
	t.Setenv("GIT_LITERAL_PATHSPECS", "1")
	sub := filepath.Join(d, "sub")
	put(t, d, "sub/keep.txt", "k")
	b := Take(sub)
	put(t, d, "sub/new.txt", "n")
	put(t, d, "other/o.txt", "o")
	put(t, d, "b.txt", "changed")
	got, err := Since(sub, b)
	if err != nil || !slices.Equal(names(got), []string{"b.txt", "other/o.txt", "sub/new.txt"}) {
		t.Fatalf("%v %v", got, err)
	}
	if rel := []string{got[0].Rel, got[1].Rel, got[2].Rel}; !slices.Equal(rel, []string{"", "", "new.txt"}) {
		t.Errorf("project-relative names %q", rel)
	}
}

// Expected from the card's rows 8, 9 and 12 and the plan review F5: no git and no repository say why in None, never an error; a
// call over its time is an error naming it; a link is its target text and never followed, a FIFO is unknown, a newline name is whole.
func TestFailuresAndOddFiles(t *testing.T) {
	if b := Take(t.TempDir()); b.None == "" || b.Valid() && b.Dirty != nil {
		t.Errorf("a folder with no .git: %+v", b)
	}
	d, withGit := repo(t, false), filepath.Dir(gitPath(t))
	t.Setenv("PATH", t.TempDir())
	if b := Take(d); b.None == "" {
		t.Errorf("no git on PATH: %+v", b)
	}
	t.Setenv("PATH", withGit)
	defer func(old time.Duration) { Limit = old }(Limit)
	b := Take(d)
	Limit = time.Millisecond
	if _, err := Since(d, b); err == nil || !strings.Contains(err.Error(), "did not answer") {
		t.Errorf("git over its time: %v", err)
	}
	t.Run("odd names", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("a newline in a name, os.Symlink and mkfifo are refused on Windows: the odd-name rows run on Linux and macOS")
		}
		Limit = time.Minute
		put(t, d, "a\nb.txt", "n")
		if err := os.Symlink("/etc/passwd", filepath.Join(d, "ln")); err != nil {
			t.Fatal(err)
		}
		if err := exec.Command("mkfifo", filepath.Join(d, "fifo")).Run(); err != nil {
			t.Fatal(err)
		}
		got, err := Since(d, b)
		hashes := map[string]string{}
		for _, c := range got {
			hashes[c.Path] = c.Hash
		}
		if err != nil || hashes["ln"] != "link:/etc/passwd" || hashes["fifo"] != "" || len(hashes["a\nb.txt"]) != 64 {
			t.Errorf("odd files: %v %v", hashes, err)
		}
	})
}

func gitPath(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Expected from the plan review F4 and the battery's record-file rows: a baseline is read as valid only with its commit as a hash
// (it goes on a command line) and a present dirty list.
func TestValid(t *testing.T) {
	id := strings.Repeat("a", 40)
	for _, c := range []struct {
		b  Base
		ok bool
	}{{Base{None: "no git"}, true}, {Base{Commit: id, Dirty: []Dirt{}}, true}, {Base{Commit: id}, false}, {Base{Dirty: []Dirt{}}, false}, {Base{Commit: "--output=x", Dirty: []Dirt{}}, false}} {
		if c.b.Valid() != c.ok {
			t.Errorf("%+v valid %v", c.b, !c.ok)
		}
	}
}

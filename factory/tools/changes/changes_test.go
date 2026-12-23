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

	"factory/tools/testpkg"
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
	testpkg.Must(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755))
	testpkg.Must(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644))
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

// module puts a second repository in dir as the submodule sm, committed; set is one git config call that hides its changes.
func module(set ...string) func(t *testing.T, d string) {
	return func(t *testing.T, d string) {
		sh(t, d, "-c", "protocol.file.allow=always", "submodule", "add", "-q", repo(t, false), "sm")
		sh(t, d, append([]string{"config"}, set...)...)
		sh(t, d, "commit", "-q", "-am", "sm")
	}
}

func names(cs []Change) (out []string) {
	for _, c := range cs {
		out = append(out, c.Path)
	}
	return out
}

// Expected from the card's rows 2, 3 and 11 (rulings Q1): her work in progress at the start is never shown untouched, shown when it
// changes again or is reverted; a commit, a rename (both sides), a deletion and a new file are shown; an ignored file is not. From the
// code review F2: a submodule's change is shown whatever its settings (the git-child battery's row), a file only touched never is.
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
		{"a deletion", false, func(*testing.T, string) {}, func(t *testing.T, d string) { testpkg.Must(t, os.Remove(filepath.Join(d, "b.txt"))) }, []string{"b.txt"}},
		{"a new file, an ignored one, a leading dash, non-ASCII", false, func(*testing.T, string) {}, func(t *testing.T, d string) {
			put(t, d, "n.txt", "n")
			put(t, d, "x.log", "x")
			put(t, d, "-dash.txt", "d")
			put(t, d, "\u00e9.txt", "e")
		}, []string{"-dash.txt", "n.txt", "\u00e9.txt"}},
		{"no commit yet", true, func(*testing.T, string) {}, func(t *testing.T, d string) { put(t, d, "n.txt", "n") }, []string{"n.txt"}},
		{"detached head and a merge in progress", false, func(*testing.T, string) {}, func(t *testing.T, d string) {
			sh(t, d, "checkout", "-q", "--detach")
			put(t, d, ".git/MERGE_HEAD", testpkg.Ok(git(d, "rev-parse", "HEAD"))(t))
			put(t, d, "n.txt", "n")
		}, []string{"n.txt"}},
		{"a new file in a submodule", false, module("user.name", "t"), func(t *testing.T, d string) { put(t, d, "sm/n.txt", "n") }, []string{"sm"}},
		{"a submodule's file, diff.ignoreSubmodules=all", false, module("diff.ignoreSubmodules", "all"), func(t *testing.T, d string) { put(t, d, "sm/a.txt", "x") }, []string{"sm"}},
		{"a commit in a submodule, .gitmodules ignore=all", false, module("-f", ".gitmodules", "submodule.sm.ignore", "all"), func(t *testing.T, d string) { put(t, d, "sm/a.txt", "x"); sh(t, d+"/sm", "commit", "-q", "-am", "in") }, []string{"sm"}},
		{"only touched, diff.autoRefreshIndex=false", false, func(t *testing.T, d string) { sh(t, d, "config", "diff.autoRefreshIndex", "false") }, func(t *testing.T, d string) {
			testpkg.Must(t, os.Chtimes(filepath.Join(d, "a.txt"), time.Unix(1, 0), time.Unix(1, 0)))
		}, nil},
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
	if err != nil || !slices.Equal(names(got), []string{"b.txt", "other/o.txt", "sub/new.txt"}) || got[0].Rel+got[1].Rel != "" || got[2].Rel != "new.txt" {
		t.Errorf("%+v %v", got, err)
	}
}

// Expected from the walk of 1.1.0 on a second harness (W-698IMT): its sandbox passes git's trust of the project by GIT_CONFIG_*;
// a setting given that way reaches the call (here one git refuses), so the trust does too.
func TestGitChildKeepsTheHarnessSettings(t *testing.T) {
	d := repo(t, false)
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "core.quotePath")
	t.Setenv("GIT_CONFIG_VALUE_0", "nonsense")
	if b := Take(d); !strings.Contains(strings.ToLower(b.None), "quotepath") {
		t.Errorf("the harness's git settings did not reach the call: %+v", b)
	}
}

// Expected from the card's rows 8 and 12 and the plan review F5: no git and no repository say why in None, never an error; a link is its target text and never followed, a FIFO is unknown, a newline name is whole.
func TestFailuresAndOddFiles(t *testing.T) {
	if b := Take(t.TempDir()); b.None == "" || b.Valid() && b.Dirty != nil {
		t.Errorf("a folder with no .git: %+v", b)
	}
	d, withGit := repo(t, false), filepath.Dir(testpkg.Ok(exec.LookPath("git"))(t))
	t.Setenv("PATH", t.TempDir())
	if b := Take(d); b.None == "" {
		t.Errorf("no git on PATH: %+v", b)
	}
	t.Setenv("PATH", withGit)
	t.Run("odd names", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("a newline in a name, os.Symlink and mkfifo are refused on Windows: the odd-name rows run on Linux and macOS")
		}
		b := Take(d)
		put(t, d, "a\nb.txt", "n")
		testpkg.Must(t, os.Symlink("/etc/passwd", filepath.Join(d, "ln")))
		testpkg.Must(t, exec.Command("mkfifo", filepath.Join(d, "fifo")).Run())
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

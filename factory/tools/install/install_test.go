// card: C4-14
package install

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

const testVersion = "factory source example"

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func release(t *testing.T, text string) string {
	t.Helper()
	source := t.TempDir()
	put(t, filepath.Join(source, "START.md"), text)
	put(t, filepath.Join(source, "bin", "test-system", "factory"), "binary")
	put(t, filepath.Join(source, ".git", "HEAD"), "excluded")
	return source
}

func approved(t *testing.T, source string) string {
	t.Helper()
	var out bytes.Buffer
	if err := Run(source, testVersion, []string{"--digest"}, &out); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(out.String())
}

func execute(t *testing.T, source, project string, extra ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	args := append([]string{"--project", project, "--trust-sha256", approved(t, source)}, extra...)
	err := Run(source, testVersion, args, &out)
	return out.String(), err
}

func succeed(t *testing.T, source, project, state string, extra ...string) {
	t.Helper()
	got, err := execute(t, source, project, extra...)
	if err != nil || !strings.HasPrefix(got, "install: "+state+" "+testVersion) ||
		!strings.HasSuffix(got, "follow .light-factory/factory/START.md\n") {
		t.Fatalf("%s: %q, %v", state, got, err)
	}
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if !strings.HasPrefix(lines[len(lines)-2], "next, for ") {
		t.Fatalf("%s: line before last: %q", state, got)
	}
}

func refused(t *testing.T, err error, contains string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), contains) {
		t.Fatalf("expected refusal containing %q, got %v", contains, err)
	}
}

func absent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected %s absent, got %v", path, err)
	}
}

func TestInstallLifecycle(t *testing.T) {
	project := filepath.Join(t.TempDir(), "project space")
	put(t, filepath.Join(project, ".git", "HEAD"), "project")
	source := release(t, "first")
	work := filepath.Join(project, marker)
	dest := filepath.Join(work, current)
	succeed(t, source, project, "new")
	absent(t, filepath.Join(dest, ".git"))
	// row 3: the receipt is exactly the one key, the digest `install --digest` prints; row 6: the place check and the installed-copy refusal.
	if got := read(t, filepath.Join(work, receipt)); got != `{"tree":"`+approved(t, source)+`"}` {
		t.Fatal(got)
	}
	if got, err := Approved(dest, work); err != nil || got != approved(t, source) {
		t.Fatalf("approved: %q %v", got, err)
	}
	refused(t, approvedErr(source, work), "installed factory copy")
	if got := read(t, filepath.Join(work, ".gitignore")); !strings.Contains(got, "/install.json*") || !strings.Contains(got, "/request.md\n/reply.md\n/stopped.json*\n") {
		t.Fatal(got)
	}
	_, err := execute(t, dest, project)
	refused(t, err, "release copy outside")
	succeed(t, source, project, "replaced") // the same release again: copied again, the receipt back in place
	updateLifecycle(t, project, work, dest)
}

func approvedErr(pkg, work string) error {
	_, err := Approved(pkg, work)
	return err
}

func updateLifecycle(t *testing.T, project, work, dest string) {
	t.Helper()
	next, third := release(t, "second"), release(t, "third")
	put(t, filepath.Join(dest, "START.md"), "edited")
	succeed(t, next, project, "replaced")
	if got := read(t, filepath.Join(dest, "START.md")); got != "second" {
		t.Fatal(got)
	}
	// row 5 (GQ1): no kept old copy, no lock folder.
	absent(t, filepath.Join(work, incoming))
	if err := os.Remove(filepath.Join(work, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	succeed(t, third, project, "replaced")
	absent(t, filepath.Join(work, ".gitignore"))
	put(t, filepath.Join(work, "stories", "case", "record.yaml"), "unreadable header")
	// story-code-out spec, Edges: a stories folder in the project holds no install and is left as it stands.
	succeed(t, next, project, "replaced")
	if got := read(t, filepath.Join(work, "stories", "case", "record.yaml")); got != "unreadable header" {
		t.Fatal(got)
	}
}

// Expected from: story-code-out spec, Edges: an install over a package that holds the four data files leaves none behind.
func TestUpgradeLeavesNoDroppedFile(t *testing.T) {
	project, old := t.TempDir(), release(t, "old")
	files := []string{"stages", "routes", "record-schema", "empty-outcomes"}
	for _, name := range files {
		put(t, filepath.Join(old, "data", name+".yaml"), "{}")
	}
	succeed(t, old, project, "new")
	succeed(t, release(t, "new"), project, "replaced")
	for _, name := range files {
		absent(t, filepath.Join(project, marker, current, "data", name+".yaml"))
	}
}

// F1: the exec bit is outside the digest, and an installed bin file has it.
func TestExecBitOutsideDigest(t *testing.T) {
	source, project := release(t, "release"), t.TempDir()
	bin := filepath.Join(source, "bin", "test-system", "factory")
	plain := approved(t, source)
	if err := os.Chmod(bin, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(source, "START.md"), 0755); err != nil {
		t.Fatal(err)
	}
	if got := approved(t, source); got != plain {
		t.Fatalf("exec bits changed the digest: %s vs %s", got, plain)
	}
	succeed(t, source, project, "new")
	dest := filepath.Join(project, marker, current)
	for name, want := range map[string]bool{"bin/test-system/factory": true, "START.md": false} {
		info, err := os.Stat(filepath.Join(dest, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && (info.Mode().Perm()&0111 != 0) != want {
			t.Fatalf("%s mode %v, executable want %v", name, info.Mode(), want)
		}
	}
}

func TestInstallRecovery(t *testing.T) {
	project := t.TempDir()
	work := filepath.Join(project, marker)
	dest := filepath.Join(work, current)
	source := release(t, "release")
	succeed(t, source, project, "new")
	// a cut after the old copy moved into the lock folder: no copy, no receipt (G1), the lock stands.
	put(t, filepath.Join(work, staged, "partial"), "unfinished")
	if err := os.Rename(dest, filepath.Join(work, oldCopy)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(work, receipt)); err != nil {
		t.Fatal(err)
	}
	refused(t, approvedErr(dest, work), "factory install --project")
	_, err := execute(t, source, project)
	refused(t, err, "--after-cut")
	succeed(t, source, project, "new", "--after-cut")
	absent(t, filepath.Join(work, incoming))
	if _, err := Approved(dest, work); err != nil {
		t.Fatal(err)
	}
	// a cut after the swap: the new copy stands, the old receipt is gone, so no store command runs it under the old identity.
	put(t, filepath.Join(work, incoming, "package", "partial"), "unfinished")
	if err := os.Remove(filepath.Join(work, receipt)); err != nil {
		t.Fatal(err)
	}
	refused(t, approvedErr(dest, work), "factory install --project")
	succeed(t, source, project, "replaced", "--after-cut")
	if _, err := Approved(dest, work); err != nil {
		t.Fatal(err)
	}
	// G1: the receipt leaves before the swap, so an install that cannot remove it replaces nothing.
	if err := os.Remove(filepath.Join(work, receipt)); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(work, receipt, "foreign"), "preserve")
	_, err = execute(t, release(t, "second"), project)
	refused(t, err, "remove the old receipt")
	if got := read(t, filepath.Join(dest, "START.md")); got != "release" {
		t.Fatal(got)
	}
}

func TestInstallRefusals(t *testing.T) {
	source, project := release(t, "release"), t.TempDir()
	work := filepath.Join(project, marker)
	digest := approved(t, source)
	cases := []struct {
		args []string
		msg  string
	}{
		{nil, "approved digest"},
		{[]string{"--missing"}, "flag provided"},
		{[]string{"--digest", "--project", project}, "approved digest"},
		{[]string{"--project", project, "--trust-sha256", strings.Repeat("0", 64)}, "differs"},
		{[]string{"--project", source, "--trust-sha256", digest}, "release copy outside"},
	}
	for _, c := range cases {
		refused(t, Run(source, testVersion, c.args, io.Discard), c.msg)
	}
	absent(t, work)
	absent(t, filepath.Join(source, marker))
	// Expected from: card K2 test row 2 (W-693IMT): an install reads no project knowledge; the first reader names a broken store.
	put(t, filepath.Join(work, "knowledge.yaml"), `{"version":2,"events":[]}`)
	succeed(t, source, project, "new")
}

func TestInstallProhibitsLinks(t *testing.T) {
	project, source := t.TempDir(), release(t, "release")
	outside := t.TempDir()
	link := filepath.Join(project, marker)
	if !testpkg.Symlink(t, outside, link) {
		t.Skip("no link")
	}
	_, err := execute(t, source, project)
	refused(t, err, "symbolic links")
	absent(t, filepath.Join(outside, current))
	if !testpkg.Symlink(t, filepath.Join(source, "START.md"), filepath.Join(source, ".hidden")) {
		t.Skip("no link")
	}
	refused(t, Run(source, testVersion, []string{"--digest"}, io.Discard), "symbolic links")
}

// Expected from plan node C: a named ticket in the session refuses no install.
func TestInstallWithTicketSet(t *testing.T) {
	t.Setenv("FACTORY_STORY", "case")
	if _, err := execute(t, release(t, "release"), t.TempDir()); err != nil {
		t.Fatal(err)
	}
}

func TestNonPackagePaths(t *testing.T) {
	source := release(t, "release")
	for _, c := range []struct {
		path  string
		extra []string
		msg   string
	}{
		{marker, nil, "real project directory"},
		{filepath.Join(marker, current), nil, "package directory"},
		{filepath.Join(marker, incoming, "foreign"), []string{"--after-cut"}, "unrelated files"},
		{filepath.Join(marker, receipt, "foreign"), nil, "then run the install again"},
	} {
		project := t.TempDir()
		path := filepath.Join(project, c.path)
		put(t, path, "preserve")
		_, err := execute(t, source, project, c.extra...)
		refused(t, err, c.msg)
		if got := read(t, path); got != "preserve" {
			t.Fatal(got)
		}
	}
	if err := Run(t.TempDir(), testVersion, []string{"--digest"}, io.Discard); err == nil {
		t.Fatal("hashed a non-package")
	}
	refused(t, Run(source, "", []string{"--project", t.TempDir(), "--trust-sha256", approved(t, source)}, io.Discard), "version line")
	refused(t, Run(source, "", []string{"--project", t.TempDir(), "--trust-sha256", approved(t, source)}, io.Discard), "install another approved release")
	_, err := execute(t, source, filepath.Join(t.TempDir(), "missing"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected nonexistent project: %v", err)
	}
}

func TestSwapRestoresCurrentOnMissingStagedCopy(t *testing.T) {
	project, source := t.TempDir(), release(t, "release")
	work := filepath.Join(project, marker)
	succeed(t, source, project, "new")
	root, err := os.OpenRoot(work)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	keep, err := swap(root, true)
	if keep || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected rolled-back swap, got keep=%v err=%v", keep, err)
	}
	if got := read(t, filepath.Join(work, current, "START.md")); got != "release" {
		t.Fatal(got)
	}
	absent(t, filepath.Join(work, oldCopy))
}

func TestStagedCopyRequiresApprovedBytes(t *testing.T) {
	releasePath := release(t, "release")
	known := approved(t, releasePath)
	put(t, filepath.Join(releasePath, "data", "added"), "modified")
	work, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.OpenRoot(releasePath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := errors.Join(source.Close(), work.Close()); err != nil {
			t.Error(err)
		}
	})
	if err := work.Mkdir(incoming, 0700); err != nil {
		t.Fatal(err)
	}
	refused(t, stageCopy(work, source, known), "changed during copy")
	absent(t, filepath.Join(work.Name(), current))
}

// Row 2: every state of install.json but one valid lowercase tree is one refusal naming the install door; a rerun install restores it.
func TestApprovedReadsReceipt(t *testing.T) {
	project, source := t.TempDir(), release(t, "release")
	work := filepath.Join(project, marker)
	dest := filepath.Join(work, current)
	succeed(t, source, project, "new")
	good := read(t, filepath.Join(work, receipt))
	tree := approved(t, source)
	// Malformed project knowledge belongs to the later project-read step.
	put(t, filepath.Join(work, "knowledge.yaml"), "unreadable")
	if _, err := Approved(dest, work); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(work, "knowledge.yaml")); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"empty": "", "no key": "{}", "null": `{"tree":null}`, "number": `{"tree":5}`, "doubled": `{"tree":"` + tree + `","tree":"` + tree + `"}`,
		"unknown key": `{"tree":"` + tree + `","at":"x"}`, "not hex": `{"tree":"` + strings.Repeat("z", 64) + `"}`,
		"uppercase": `{"tree":"` + strings.ToUpper(tree) + `"}`, "oversize": `{"tree":"` + tree + `"}` + strings.Repeat(" ", 5000),
	} {
		t.Run(name, func(t *testing.T) {
			put(t, filepath.Join(work, receipt), text)
			refused(t, approvedErr(dest, work), "factory install --project")
			succeed(t, source, project, "replaced")
			if read(t, filepath.Join(work, receipt)) != good {
				t.Fatal("the rerun install did not restore the receipt")
			}
		})
	}
	if err := os.Remove(filepath.Join(work, receipt)); err != nil {
		t.Fatal(err)
	}
	refused(t, approvedErr(dest, work), "factory install --project")
	t.Run("link", func(t *testing.T) {
		if !testpkg.Symlink(t, filepath.Join(source, "START.md"), filepath.Join(work, receipt)) {
			t.Skip("no link")
		}
		refused(t, approvedErr(dest, work), "factory install --project")
	})
}

// expected from: t-10294PGG I2 (AR-9): one parser gates cmd and Run, exit 2.
func TestCheckArgs(t *testing.T) {
	digest := strings.Repeat("a", 64)
	for _, args := range [][]string{nil, {"--bogus"}, {"--digest", "extra"}, {"--project", "p"}, {"--project", "p", "--trust-sha256", "xx"},
		{"--digest", "--project", "p"}, {"--project"}, {"--project", "p", "--project", "q", "--trust-sha256", digest}, {"--digest", "--digest"}, {"--project", "p", "--trust-sha256", digest, "extra"}} {
		check, run := CheckArgs(args), Run("", testVersion, args, io.Discard)
		var coded interface{ ExitCode() int }
		if check == nil || run == nil || check.Error() != run.Error() || !errors.As(run, &coded) || coded.ExitCode() != 2 || !strings.Contains(check.Error(), "use factory install") {
			t.Errorf("%q: check %v run %v", args, check, run)
		}
	}
	// the largest shapes pass the check, one --project among them; Run's refusal is no usage error.
	for _, args := range [][]string{{"--digest"}, {"--project", "p", "--trust-sha256", digest, "--after-cut"}, {"--project", "p", "--trust-sha256", digest}} {
		var coded interface{ ExitCode() int }
		if err := CheckArgs(args); err != nil {
			t.Errorf("%q: %v", args, err)
		}
		if err := Run("", testVersion, args, io.Discard); errors.As(err, &coded) {
			t.Errorf("%q: usage after a good check: %v", args, err)
		}
	}
}

// A program of the old copy still runs: the finished update says so, and so does a repeat with the flag.
func TestUpdateOverARunningCopy(t *testing.T) {
	refused(t, leftover(errors.New("swap failed"), errors.New("denied")), "swap failed\ndenied")
	if runtime.GOOS != "windows" {
		t.Skip("only Windows keeps a running program from being deleted")
	}
	project, source := t.TempDir(), release(t, "first")
	put(t, filepath.Join(source, "bin", "hold.exe"), read(t, filepath.Join(os.Getenv("SystemRoot"), "System32", "PING.EXE")))
	succeed(t, source, project, "new")
	held := exec.Command(filepath.Join(project, marker, current, "bin", "hold.exe"), "-n", "60", "127.0.0.1")
	testpkg.Must(t, held.Start())
	_, err := execute(t, release(t, "second"), project)
	_, again := execute(t, source, project, "--after-cut")
	testpkg.Must(t, held.Process.Kill())
	if held.Wait() == nil {
		t.Error("the held program ended by itself")
	}
	refused(t, err, "the new copy is installed")
	refused(t, again, "nothing was installed by this run")
}

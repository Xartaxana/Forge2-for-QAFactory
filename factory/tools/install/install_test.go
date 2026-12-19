// card: C4-14
package install

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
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
	// N4: setup is the operator's; the line before the last no longer sends the chat.
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if !strings.HasPrefix(lines[len(lines)-2], "operator, in this clean terminal") {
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
	old := filepath.Join(work, previous)
	succeed(t, source, project, "new")
	absent(t, filepath.Join(dest, ".git"))
	if err := Verify(dest, work, approved(t, source)); err != nil {
		t.Fatal(err)
	}
	refused(t, Verify(source, work, approved(t, source)), "installed factory copy")
	initial := read(t, filepath.Join(work, receipt))
	if got := read(t, filepath.Join(work, ".gitignore")); !strings.Contains(got, "/install.json*") {
		t.Fatal(got)
	}
	succeed(t, source, project, "unchanged")
	succeed(t, dest, project, "installed-here")
	if got := read(t, filepath.Join(work, receipt)); got != initial {
		t.Fatal("no-op rewrote the receipt")
	}
	updateLifecycle(t, project, work, dest, old, approved(t, source))
}

func updateLifecycle(t *testing.T, project, work, dest, old, trusted string) {
	t.Helper()
	next := release(t, "second")
	put(t, filepath.Join(dest, "START.md"), "edited")
	refused(t, Verify(dest, work, trusted), "independently approved digest")
	succeed(t, next, project, "replaced")
	if got := read(t, filepath.Join(old, "START.md")); got != "edited" {
		t.Fatal(got)
	}
	_, err := execute(t, old, project)
	refused(t, err, "release copy outside")
	if err := os.Remove(filepath.Join(work, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	succeed(t, release(t, "third"), project, "replaced")
	if got := read(t, filepath.Join(old, "START.md")); got != "second" {
		t.Fatal(got)
	}
	absent(t, filepath.Join(work, ".gitignore"))
	put(t, filepath.Join(work, "stories", "case", "record.yaml"), "unreadable header")
	_, err = execute(t, next, project)
	refused(t, err, "move .light-factory/stories aside")
	if got := read(t, filepath.Join(dest, "START.md")); got != "third" {
		t.Fatal(got)
	}
	// The named door: stories aside, install, stories back.
	aside := filepath.Join(project, "stories.aside")
	if err := os.Rename(filepath.Join(work, "stories"), aside); err != nil {
		t.Fatal(err)
	}
	succeed(t, next, project, "replaced")
	if err := os.Rename(aside, filepath.Join(work, "stories")); err != nil {
		t.Fatal(err)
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
	if err := os.Rename(dest, filepath.Join(work, previous)); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(work, staged, "partial"), "unfinished")
	refused(t, Verify(dest, work, approved(t, source)), "incomplete")
	_, err := execute(t, source, project)
	refused(t, err, "--after-cut")
	succeed(t, source, project, "new", "--after-cut")
	absent(t, filepath.Join(work, incoming))
	if got := read(t, filepath.Join(work, previous, "START.md")); got != "release" {
		t.Fatal(got)
	}
	if err := os.Remove(filepath.Join(work, receipt)); err != nil {
		t.Fatal(err)
	}
	refused(t, Verify(dest, work, approved(t, source)), "installation receipt")
	_, err = execute(t, source, project)
	refused(t, err, "--after-cut")
	succeed(t, source, project, "unchanged", "--after-cut")
	if err := Verify(dest, work, approved(t, source)); err != nil {
		t.Fatal(err)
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
	put(t, filepath.Join(work, "knowledge.yaml"), `{"version":1,"events":[{"kind":"set","key":"work_root","value":"elsewhere","seq":1}]}`)
	_, err := execute(t, source, project)
	refused(t, err, "work_root")
	absent(t, filepath.Join(work, current))
	put(t, filepath.Join(work, "knowledge.yaml"), "invalid")
	_, err = execute(t, source, project)
	refused(t, err, "knowledge")
	// expected from: t-10294PGG ruling 2 (AR-9): the refusal names the move that works.
	refused(t, err, "move knowledge.yaml aside")
	absent(t, filepath.Join(work, current))
}

func TestInstallProhibitsLinks(t *testing.T) {
	project, source := t.TempDir(), release(t, "release")
	outside := t.TempDir()
	link := filepath.Join(project, marker)
	if err := os.Symlink(outside, link); err != nil {
		t.Skip(err)
	}
	_, err := execute(t, source, project)
	refused(t, err, "symbolic links")
	absent(t, filepath.Join(outside, current))
	if err := os.Symlink(filepath.Join(source, "START.md"), filepath.Join(source, ".hidden")); err != nil {
		t.Fatal(err)
	}
	refused(t, Run(source, testVersion, []string{"--digest"}, io.Discard), "symbolic links")
}

func TestInstallRespectsLaunch(t *testing.T) {
	source, project := release(t, "release"), t.TempDir()
	for _, value := range []string{"case", ""} {
		t.Setenv("FACTORY_STORY", value)
		_, err := execute(t, source, project)
		refused(t, err, "outside a launch")
		absent(t, filepath.Join(project, marker))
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
		{filepath.Join(marker, previous, "foreign"), nil, "factory.previous is not a complete package; move .light-factory/factory.previous aside and rerun the approved install"},
		{filepath.Join(marker, incoming, "foreign"), []string{"--after-cut"}, "unrelated files"},
		{filepath.Join(marker, receipt, "foreign"), nil, "must be a regular file"},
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

// A receipt that is a link keeps node's refusal, not the regular-file text.
func TestReceiptLinkRefused(t *testing.T) {
	project, source := t.TempDir(), release(t, "release")
	put(t, filepath.Join(project, "target"), "x")
	if err := os.MkdirAll(filepath.Join(project, marker), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(project, "target"), filepath.Join(project, marker, receipt)); err != nil {
		t.Skip(err)
	}
	_, err := execute(t, source, project)
	refused(t, err, "symbolic links")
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
	prior, err := inspect(root)
	if err != nil {
		t.Fatal(err)
	}
	keep, err := swap(root, prior)
	if keep || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected rolled-back swap, got keep=%v err=%v", keep, err)
	}
	if err := Verify(filepath.Join(work, current), work, approved(t, source)); err != nil {
		t.Fatal(err)
	}
	absent(t, filepath.Join(work, previous))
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

func TestVerifyRequiresIndependentApproval(t *testing.T) {
	project, source := t.TempDir(), release(t, "release")
	work := filepath.Join(project, marker)
	dest := filepath.Join(work, current)
	trust := approved(t, source)
	succeed(t, source, project, "new")
	refused(t, Verify(dest, work, ""), "approved package SHA-256 digest")

	// Malformed project knowledge belongs to the later project-read step.
	put(t, filepath.Join(work, "knowledge.yaml"), "unreadable")
	if err := Verify(dest, work, strings.ToUpper(trust)); err != nil {
		t.Fatal(err)
	}
	refused(t, CheckWork(work), "knowledge.yaml")

	// Matching local files and receipt do not replace independent approval.
	put(t, filepath.Join(dest, "START.md"), "substituted")
	var local witness
	file := filepath.Join(work, receipt)
	orig := read(t, file)
	if err := json.Unmarshal([]byte(read(t, file)), &local); err != nil {
		t.Fatal(err)
	}
	local.Tree = approved(t, dest)
	forged, err := json.Marshal(local)
	if err != nil {
		t.Fatal(err)
	}
	put(t, file, string(forged))
	refused(t, Verify(dest, work, trust), "independently approved digest")

	// C2: an unknown receipt field is refused, not skipped.
	// expected from: t-10295PGG F1: the control receipt is the original, so the
	// refusal below can only come from the extra field.
	put(t, filepath.Join(dest, "START.md"), "release")
	put(t, file, orig)
	if err = Verify(dest, work, trust); err != nil {
		t.Fatal(err)
	}
	put(t, file, strings.Replace(orig, `"answers"`, `"extra":1,"answers"`, 1))
	refused(t, Verify(dest, work, trust), "installation receipt")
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

// card: L-430PKP (task t-10703LOQ, node N6 END BUILD)

package dashboard

import (
	"errors"
	"factory/tools/local"
	"factory/tools/testpkg"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// counted replaces Start for one test: it counts the starts and returns err.
func counted(t *testing.T, err error) *int {
	t.Helper()
	n, old := new(int), Start
	Start = func(_ local.Store) error { *n++; return err }
	t.Cleanup(func() { Start = old })
	return n
}

// Expected from: draft-b N6 tests 3-4 (R2): a launch field -> no start; FACTORY_STORY alone -> one start; a start error -> build-error.txt.
func TestEndBuildEnv(t *testing.T) {
	s := pageWorld(t)
	t.Setenv("FACTORY_STORY", "QA-1")
	n := counted(t, nil)
	EndBuild(s)
	if *n != 1 {
		t.Errorf("FACTORY_STORY alone: %d starts", *n)
	}
	t.Setenv("FACTORY_AGENT", "")
	EndBuild(s)
	if *n != 1 {
		t.Errorf("a launch field, even empty: %d starts", *n)
	}
	testpkg.Must(t, os.Unsetenv("FACTORY_AGENT")) // Setenv above restores it at the end of the test
	counted(t, errors.New("no exec"))
	EndBuild(s)
	b, err := os.ReadFile(filepath.Join(s.Work, folder, "build-error.txt"))
	if err != nil || !strings.Contains(string(b), "no exec") || !strings.Contains(string(b), "previous page is kept") {
		t.Errorf("build-error.txt %q: %v", b, err)
	}
}

// Expected from: review t-10704LOQ F4 (battery: a link in the last component): a link in place of build.log is refused and its target untouched.
func TestEndBuildLogLink(t *testing.T) {
	s := pageWorld(t)
	testpkg.Must(t, place(s))
	target := filepath.Join(t.TempDir(), "target")
	testWrite(t, target, "keep")
	if err := os.Symlink(target, filepath.Join(s.Work, folder, "build.log")); err != nil {
		t.Skip(err)
	}
	old := executable // a regressed guard must fail on the exec error, never start the test binary
	executable = func() (string, error) { return filepath.Join(t.TempDir(), "absent"), nil }
	t.Cleanup(func() { executable = old })
	if err := startEnd(s); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Errorf("a linked build.log: %v", err)
	}
	if b := testpkg.Ok(os.ReadFile(target))(t); string(b) != "keep" {
		t.Errorf("the target was written: %q", b)
	}
}

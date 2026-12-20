// card: L-430PKP (task t-10703LOQ, node N6 END BUILD)

package dashboard

import (
	"errors"
	"factory/tools/local"
	"factory/tools/testpkg"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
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

// Expected from: draft-b N6 test 2: a child sleeping 2 s is released and the caller returns under 0.5 s.
func TestEndBuildNeverWaits(t *testing.T) {
	s := pageWorld(t)
	dir, pid := t.TempDir(), filepath.Join(t.TempDir(), "pid")
	script := filepath.Join(dir, "factory")
	testWrite(t, script, "#!/bin/sh\necho $$ > "+pid+"\nexec sleep 2\n")
	if err := os.Chmod(script, 0o700); err != nil {
		t.Fatal(err)
	}
	old := executable
	executable = func() (string, error) { return script, nil }
	t.Cleanup(func() { executable = old })
	t0 := time.Now()
	EndBuild(s)
	if d := time.Since(t0); d > 500*time.Millisecond {
		t.Errorf("the caller waited %v", d)
	}
	for i := 0; i < 100; i++ { // the child writes its pid, then is killed: no process of a test outlives it
		if b, err := os.ReadFile(pid); err == nil && strings.TrimSpace(string(b)) != "" {
			testpkg.Must(t, syscall.Kill(testpkg.Ok(strconv.Atoi(strings.TrimSpace(string(b))))(t), syscall.SIGKILL))
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := os.Stat(filepath.Join(s.Work, folder, "build.log")); err != nil {
		t.Errorf("no build.log: %v", err)
	}
}

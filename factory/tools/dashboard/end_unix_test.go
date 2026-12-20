// card: L-430PKP (task t-10703LOQ, node N6 END BUILD)
//go:build unix

package dashboard

import (
	"factory/tools/testpkg"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Expected from: draft-b N6 test 2: a child sleeping 2 s is released and the caller returns under 0.5 s.
func TestEndBuildNeverWaits(t *testing.T) {
	s := pageWorld(t)
	dir, pid := t.TempDir(), filepath.Join(t.TempDir(), "pid")
	script := filepath.Join(dir, "factory")
	testWrite(t, script, "#!/bin/sh\necho $$ > "+pid+"\nexec sleep 2\n")
	if err := os.Chmod(script, 0o700); err != nil {
		t.Fatal(err)
	}
	old, oldStart := executable, Start
	executable, Start = func() (string, error) { return script, nil }, StartEnd // main's wiring
	t.Cleanup(func() { executable, Start = old, oldStart })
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

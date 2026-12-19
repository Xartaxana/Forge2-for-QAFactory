// card: L-467LOQ (node NQ)

package main

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// Expected from: part C NQ launch boundary (C-1, ruling 10, 13.2): with the launch fields of an open stage_start row set, `free said`,
// `run`, `resume`, `start` and `host_adapter grant` are refused and change nothing; `free ask` is allowed for that stage alone.
func TestLaunchedStageReachesOnlyItsOwnAsk(t *testing.T) {
	pkg, _ := fixture(t)
	project := testpkg.Ok(os.Getwd())(t)
	id, record := "r-launch1", filepath.Join(project, ".light-factory", "free", "r-launch1")
	// the rows `start` and `next` leave when the planner's brief is out: its stage_start row is the open one
	rows := `{"kind":"start","mode":"live"}` + "\n" + `{"kind":"road","road":"led"}` + "\n" + `{"kind":"stage_start","stage":"free_plan","group":0,"attempt":1,"brief":"b.md"}` + "\n"
	testpkg.Must(t, os.MkdirAll(record, 0o700))
	testpkg.Must(t, os.WriteFile(filepath.Join(record, "stages.jsonl"), []byte(rows), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(record, "q.md"), []byte("Which route?"), 0o600))
	onboarded(t)
	request := filepath.Join(project, "request.txt")
	for k, v := range map[string]string{"FACTORY_KIND": "performer", "FACTORY_STAGE": "free_plan", "FACTORY_ATTEMPT": "free_plan/0/1"} {
		t.Setenv(k, v)
	}
	state := func() [32]byte { // the bytes of the rows, the question files and the grant, not their names
		files := testpkg.Ok(filepath.Glob(filepath.Join(record, "questions", "*")))(t)
		grant := testpkg.Ok(filepath.Glob(filepath.Join(project, ".light-factory", "*", "launch-grant.json")))(t)
		h := sha256.New()
		for _, f := range slices.Concat([]string{filepath.Join(record, "stages.jsonl")}, files, grant) {
			h.Write(append([]byte(f+"\n"), testpkg.Ok(os.ReadFile(f))(t)...))
		}
		return [32]byte(h.Sum(nil))
	}
	before := state()
	for _, args := range [][]string{{"free", "said", "--task", id, "--question", "1"}, {"free", "run", "--task", id}, {"free", "resume", "--task", id, "--choice", "stop"},
		{"free", "start", "--request-file", request}, {"host_adapter", "grant", "--answer", "grant"}} {
		if out := invoke(t, pkg, 1, args...); !strings.Contains(out, "launch") {
			t.Errorf("%v: the refusal does not name the launch: %s", args, out)
		}
	}
	if state() != before {
		t.Error("a refused command changed the record")
	}
	ask := []string{"free", "ask", "--task", id, "--blocks", "the route", "--file", filepath.Join(record, "q.md")}
	t.Setenv("FACTORY_STAGE", "free_check")
	if out := invoke(t, pkg, 1, ask...); !strings.Contains(out, "only factory free ask for its own stage") {
		t.Errorf("another stage's ask: %s", out)
	}
	t.Setenv("FACTORY_STAGE", "free_plan")
	t.Setenv("FACTORY_ATTEMPT", "free_plan/0/2") // another attempt of the same stage
	if out := invoke(t, pkg, 1, ask...); !strings.Contains(out, "only factory free ask for its own stage") {
		t.Errorf("another attempt's ask: %s", out)
	}
	t.Setenv("FACTORY_ATTEMPT", "free_plan/0/1")
	invoke(t, pkg, 0, ask...)
	if _, err := os.Stat(filepath.Join(record, "questions", "1.json")); err != nil {
		t.Errorf("the stage's own ask was not recorded: %v", err)
	}
}

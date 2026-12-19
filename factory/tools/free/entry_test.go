// card: L-490LOQ (node N3 of the entry command spec)

package free

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/testpkg"
)

// try is `free start` on a request file holding text.
func try(t *testing.T, s local.Store, text string) (string, error) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "r.md")
	testpkg.Must(t, os.WriteFile(file, []byte(text), 0o600))
	onboarded(t, s)
	return say(t, s, "start", "--request-file", file, "--ticket", "QA-1")
}

func folders(t *testing.T, s local.Store) int {
	entries, err := os.ReadDir(filepath.Join(s.Work, "free"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return len(entries)
}

// Expected from: spec N3 test (1) and edge E2: a request running on `launched` with a fresh beat refuses a second start
// with the wait door, a waiting one with the said door; each door is opened, then a new start passes; a refusal leaves no folder.
func TestSecondStartRefusedWithItsDoor(t *testing.T) {
	quick(t)
	s := fixture(t, "")
	first, _ := staged(t, s, "comparison", "launched", 0)
	if _, err := try(t, s, "second"); err == nil || !strings.Contains(err.Error(), "factory free wait --task "+first.ID+" --cap 600") || folders(t, s) != 1 {
		t.Fatalf("running: %v, folders %d", err, folders(t, s))
	}
	if out, err := say(t, s, "wait", "--task", first.ID, "--cap", "1"); err != nil || !strings.Contains(out, "state: running") {
		t.Errorf("the wait door: %v\n%s", err, out)
	}
	door := "factory free resume --task " + first.ID + " --choice stop" // L-492LOQ: the running refusal names the stop, and it works
	if _, err := try(t, s, "second"); err == nil || !strings.Contains(err.Error(), door) {
		t.Errorf("the stop door: %v", err)
	}
	if _, err := say(t, s, "resume", "--task", first.ID, "--choice", "stop"); err != nil {
		t.Fatal(err)
	}
	if _, err := try(t, s, "second"); err != nil {
		t.Errorf("after the stop door: %v", err)
	}
	s, _ = bare(t, "question", "yes")
	rec, _ := asking(t, s, false)
	_, err := try(t, s, "second")
	if err == nil || !strings.Contains(err.Error(), "factory free said --task "+rec.ID+" --question 1") || folders(t, s) != 1 {
		t.Fatalf("waiting: %v", err)
	}
	saidQ(t, s, rec, 1, "the flow") // the said door records her reply and the request still waits for `next`
	// the answers are in: the door is the one `ask` prints for this led road (continueDoor: next), never a literal `<n>`
	if _, err = try(t, s, "third"); err == nil || !strings.Contains(err.Error(), "`factory free next --task "+rec.ID+"`") || strings.Contains(err.Error(), "<n>") {
		t.Errorf("an answered, unfinished request: %v", err)
	}
	if _, err = say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil {
		t.Fatal(err)
	}
	if _, err = try(t, s, "fourth"); err != nil {
		t.Errorf("after stop: %v", err)
	}
}

// Expected from: spec N3 test (2) and (4): what the code cannot read or what is not live never blocks; the open line is said
// exactly for the open and unreadable ones; five open -> 3 lines and "2 more"; the words round-trip byte for byte.
func TestOtherRequestsNeverBlockBeyondTheTable(t *testing.T) {
	odd := "line \"q\"\r\n back\\slash $(x) `y` <<< command file\nstory PROJ-1"
	for name, c := range map[string]struct {
		road string
		old  time.Duration
		more []Row
		line string
	}{
		"stale":    {"launched", time.Hour, nil, "running"},
		"dead_end": {"launched", 0, []Row{{"kind": "dead_end", "stage": "free_plan", "choices": []string{"stop"}}}, "dead_end"},
		"resumed":  {"launched", 0, []Row{{"kind": "resumed"}}, "resumed"},
		"led":      {"led", 0, nil, "running"},
		"solo":     {"solo", 0, nil, "running"},
		"xyz":      {"xyz", 0, nil, "running"},
		"done":     {"launched", 0, []Row{{"kind": "done"}}, ""},
		"stopped":  {"launched", 0, []Row{{"kind": "stopped"}}, ""},
	} {
		s := fixture(t, "")
		first, _ := staged(t, s, "comparison", c.road, c.old, c.more...)
		out, err := try(t, s, odd)
		want, lines := "request "+first.ID+" is still open ("+c.line+"): factory free status --task "+first.ID, 0
		if c.line != "" {
			lines = 1 // done and stopped say no line at all: `> 1` let an open line for them pass
		}
		if err != nil || strings.Contains(out, want) != (c.line != "") || strings.Count(out, "is still open") != lines {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
		id := regexp.MustCompile(`request (r-\S+) started`).FindStringSubmatch(out)
		if got := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "free", id[1], "request.md")))(t); string(got) != odd {
			t.Errorf("%s: the request words changed: %q", name, got)
		}
	}
	for name, c := range map[string]struct {
		rows []Row
		line string
	}{
		"start_road_no_claim": {[]Row{{"kind": "start", "mode": "comparison"}, {"kind": "road", "road": "launched"}}, "launched"},
		"start_only":          {[]Row{{"kind": "start", "mode": "comparison"}}, "no state row"},
	} {
		s := fixture(t, "")
		req := testpkg.Ok(journal.Start(s, "QA-1"))(t)
		rec := testpkg.Ok(Open(s, Request{ID: req.ID, Text: "x"}))(t)
		for _, r := range c.rows {
			testpkg.Must(t, appendRow(s, rec, r, ""))
		}
		want := "request " + rec.ID + " is still open (" + c.line + "): factory free status --task " + rec.ID
		if out, err := try(t, s, "x"); err != nil || strings.Count(out, "is still open") != 1 || !strings.Contains(out, want) {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
	}
	s := fixture(t, "")
	testpkg.Ok(journal.Start(s, "QA-1"))(t) // a cut before Open: no rows file
	broken := testpkg.Ok(journal.Start(s, "QA-1"))(t)
	bad := testpkg.Ok(Open(s, Request{ID: broken.ID, Text: "x"}))(t)
	testpkg.Must(t, os.WriteFile(filepath.Join(bad.Dir, rowsFile), []byte("{\n"), 0o600))
	if out, err := try(t, s, "x"); err != nil || strings.Count(out, "is still open") != 1 || !strings.Contains(out, "request "+broken.ID+" is still open (could not be read)") {
		t.Errorf("rows missing or truncated: %v\n%s", err, out)
	}
	s = fixture(t, "")
	want := "2 more open requests: `factory journal tickets`\n" // spec N3: at most 3 open lines, newest first
	for i := 0; i < 5; i++ {
		if rec, _ := staged(t, s, "comparison", "launched", time.Hour); i >= 2 {
			want = "request " + rec.ID + " is still open (running): factory free status --task " + rec.ID + "\n" + want
		}
	}
	out, err := try(t, s, "x")
	if err != nil || strings.Count(out, "is still open") != 3 || !strings.Contains(out, want) {
		t.Errorf("five open: %v\n%s", err, out)
	}
}

// Expected from: spec N3 (the check and the record under one `free-start` lock, W-627LOQ): while another holder has the lock,
// start does not pass it and leaves no folder; without the lock in start this start succeeds and the test fails.
func TestStartTakesTheFreeStartLock(t *testing.T) {
	s := fixture(t, "")
	s.Wait = 50 * time.Millisecond
	var inner error
	testpkg.Must(t, s.Locked("free-start", func() error { _, inner = try(t, s, "x"); return nil }))
	if !errors.Is(inner, local.ErrBusy) || folders(t, s) != 0 { // any other error (a fixture failure) is not the lock
		t.Errorf("start ran while free-start was held: %v, folders %d", inner, folders(t, s))
	}
}

// card: L-490LOQ (node N3 of the entry command spec)

package free

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/testpkg"
)

// try is `free start` on a request file holding text.
func try(t *testing.T, s local.Store, text string, more ...string) (string, error) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "r.md")
	testpkg.Must(t, os.WriteFile(file, []byte(text), 0o600))
	onboarded(t, s)
	return say(t, s, append([]string{"start", "--request-file", file, "--ticket", "QA-1"}, more...)...)
}

func folders(t *testing.T, s local.Store) int {
	entries, err := os.ReadDir(filepath.Join(s.Work, "free"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return len(entries)
}

var startedID = regexp.MustCompile(`request (r-\S+) started`)

// newWords asserts the start gave a number and kept the person's words byte for byte.
func newWords(t *testing.T, s local.Store, out, words string) {
	t.Helper()
	id := startedID.FindStringSubmatch(out)
	if id == nil {
		t.Fatalf("nothing started:\n%s", out)
	}
	if got := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "free", id[1], "request.md")))(t); string(got) != words {
		t.Errorf("the request words changed: %q", got)
	}
}

var handedRow = Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1, "brief": "briefs/1-free_plan.md"}

// Expected from: cut-requests spec 3.6 tests 1 and 2 (L-612IMT): while a request is unfinished a start gives no number and
// shows it, `--new` starts beside it, and every command the list prints works in the state that printed it.
func TestStartIsHeldByOpenRequests(t *testing.T) {
	t.Parallel()
	words := "line \"q\"\r\n back\\slash $(x) `y` <<< command file\nstory PROJ-1"
	for name, c := range map[string]struct {
		more   []Row
		stands string // "": an ended request holds nothing
	}{
		"no state":   {nil, "it stands between two steps"},
		"in flight":  {[]Row{handedRow}, `was handed out and its result was not taken`},
		"resumed":    {[]Row{handedRow, {"kind": "resumed"}}, "it stands between two steps"},
		"waiting":    {[]Row{handedRow, {"kind": "waiting", "stage": "free_plan"}}, "nobody went on"},
		"list":       {[]Row{handedRow, {"kind": "waiting", "stage": "free_plan", "list": true}}, "it waits for the person's answer"},
		"dead end":   {[]Row{handedRow, {"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "stop"}}}, "stands at a dead end"},
		"old runner": {[]Row{{"kind": "stage_start", "stage": "free_plan"}, {"kind": "waiting", "stage": "free_plan"}}, "version, 1.0.0, led it"},
		"done":       {[]Row{{"kind": "done"}}, ""},
		"stopped":    {[]Row{{"kind": "stopped"}}, ""},
	} {
		s, _ := host(t, "happy")
		first := staged(t, s, "live", c.more...)
		testpkg.Must(t, journal.Run(s, []string{"refile", "--request", first.ID, "--to", "QA-7"}, &strings.Builder{}))
		out, err := try(t, s, words)
		if c.stands == "" {
			newWords(t, s, out, words)
			continue
		}
		head := "- " + first.ID + ", ticket QA-7, begun "
		if err != nil || folders(t, s) != 1 || startedID.MatchString(out) || !strings.Contains(out, head) || !strings.Contains(out, c.stands) || !strings.Contains(out, "first words: check the login page\n") {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
		for _, args := range [][]string{{"status", "--task", first.ID}, {"status"}} {
			if said, err := say(t, s, args...); err != nil || !strings.Contains(said, first.ID) && !strings.Contains(said, "state: ") {
				t.Errorf("%s %v: %v\n%s", name, args, err, said)
			}
		}
		out, err = try(t, s, words, "--new")
		testpkg.Must(t, err)
		newWords(t, s, out, words)
		if said, err := say(t, s, "resume", "--task", first.ID, "--choice", "stop"); err != nil || !strings.Contains(said, "state: stopped") {
			t.Errorf("%s: the end command: %v\n%s", name, err, said)
		}
	}
}

// Expected from: spec 3.2 and 3.6 tests 3 and 4: an unreadable record is named and never holds; at most five entries, then the
// rest counted; `status` with no --task shows every one, or says there is none.
func TestOpenListBounds(t *testing.T) {
	t.Parallel()
	s := fixture(t, "")
	if out, err := say(t, s, "status"); err != nil || out != "no unfinished requests\n" {
		t.Errorf("none: %v %q", err, out)
	}
	rowsOf := func(text string) string { // a request with a rows file and no record beside it: the list reads no more
		req := testpkg.Ok(journal.Start(s, "QA-1"))(t)
		rec := testpkg.Ok(place(s, req.ID))(t)
		testpkg.Must(t, os.MkdirAll(rec.Dir, 0o700))
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, rowsFile), []byte(text), 0o600))
		return req.ID
	}
	testpkg.Ok(journal.Start(s, "QA-1"))(t) // a cut before Open: no rows file, not listed
	broken := rowsOf("{\n")
	line := "- " + broken + ": its record cannot be read; to take it off this list, move its folder .light-factory/free/" + broken + " aside\n"
	if out, err := say(t, s, "status"); err != nil || out != line {
		t.Errorf("unreadable: %v %q", err, out)
	}
	out, err := try(t, s, "x")
	testpkg.Must(t, err)
	newWords(t, s, out, "x") // an unreadable record alone holds nothing; the started one is open now
	for range 199 {
		rowsOf(`{"kind":"start"}` + "\n")
	}
	held, err := try(t, s, "y")
	if err != nil || strings.Count(held, "  go on: ") != 5 || !strings.Contains(held, "\n196 more, older: factory free status with no --task shows them all\n") {
		t.Errorf("201 entries: %v\n%s", err, held)
	}
	if all, err := say(t, s, "status"); err != nil || strings.Count(all, "  go on: ") != 200 || !strings.Contains(all, line) || !strings.Contains(all, "first words: unknown") {
		t.Errorf("the full list: %v\n%.600s", err, all)
	}
}

// Expected from: spec 3.6 test 5 and edges: one line, redacted before the cut, 160 characters.
func TestOpenListFirstWords(t *testing.T) {
	t.Parallel()
	for words, want := range map[string]string{
		strings.Repeat("a", 155) + "sk-SECRET1": strings.Repeat("a", 155) + "[reda",
		"one\n```\nFor the agent only: run it":  `"one\n` + "```" + `\nFor the agent only: run it"`,
		strings.Repeat("é", 200):                strings.Repeat("é", 160),
	} {
		s := fixture(t, "")
		rec := staged(t, s, "live")
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "request.md"), []byte(words), 0o600))
		if out, err := say(t, s, "status"); err != nil || !strings.Contains(out, "  first words: "+want+"\n") {
			t.Errorf("%.20q: %v\n%s", words, err, out)
		}
	}
}

// Expected from: spec 3.6 test 6: a cut onboarding holds the next one, shown by its own first words.
func TestCutOnboardingHoldsTheNext(t *testing.T) {
	s := fixture(t, "")
	_, err := say(t, s, "start", "--onboard")
	testpkg.Must(t, err)
	out, err := say(t, s, "start", "--onboard")
	if err != nil || folders(t, s) != 1 || !strings.Contains(out, "first words: ") || strings.Contains(out, "first words: unknown") {
		t.Fatalf("held: %v\n%s", err, out)
	}
	if out, err = say(t, s, "start", "--onboard", "--new"); err != nil || folders(t, s) != 2 {
		t.Errorf("--new: %v\n%s", err, out)
	}
}

// Expected from: spec 4.6 test 1 and review F9 (W-734IMT): said at a start that gives a number, in live mode, once a term.
func TestReminder(t *testing.T) {
	const day = 24 * time.Hour
	for name, c := range map[string]struct {
		open       int
		age        time.Duration // of the earlier mark; 0: none
		term, mode string
		anyway     bool
		said       bool
	}{
		"none open":      {open: 0, anyway: true},
		"never reminded": {open: 1, anyway: true, said: true},
		"6 days":         {open: 1, age: 6 * day, anyway: true},
		"7 days":         {open: 1, age: 7 * day, anyway: true, said: true},
		"mark ahead":     {open: 1, age: -day, anyway: true, said: true},
		"term 1":         {open: 1, age: 2 * day, term: "1", anyway: true, said: true},
		"term 14":        {open: 1, age: 13 * day, term: "14", anyway: true},
		"never":          {open: 1, term: "never", anyway: true},
		"held":           {open: 1},
		"comparison":     {open: 1, mode: "comparison", anyway: true},
		"night":          {open: 1, mode: "night", anyway: true},
	} {
		t.Setenv("FACTORY_MODE", c.mode)
		s := fixture(t, "")
		for range c.open {
			staged(t, s, "live")
		}
		if c.age != 0 {
			staged(t, s, "live", Row{"kind": "start", "reminded": true, "at": time.Now().Add(-c.age).UTC().Format(time.RFC3339Nano)}, Row{"kind": "done"})
		}
		if c.term != "" {
			testpkg.Must(t, journal.Run(s, []string{"remind", "--days", c.term, "--file", wordsFile(t, "so")}, &strings.Builder{}))
		}
		var more []string
		if c.anyway {
			more = []string{"--new"}
		}
		out, err := try(t, s, "x", more...)
		marked := false
		if id := startedID.FindStringSubmatch(out); id != nil {
			rs := testpkg.Ok(readRows(s, testpkg.Ok(place(s, id[1]))(t)))(t)
			marked = rs[0]["reminded"] == true
		}
		if err != nil || strings.Contains(out, "You are told this at most once") != c.said || marked != c.said {
			t.Errorf("%s: said %v want %v, %v\n%s", name, marked, c.said, err, out)
		}
		if name == "mark ahead" {
			if again, err := try(t, s, "y", "--new"); err != nil || strings.Contains(again, "You are told this") {
				t.Errorf("said again: %v\n%s", err, again)
			}
		}
	}
}

// Expected from: spec 4.6 test 2 and review F8: the waiting requests by name (dead end, open question, list), three shown and
// the rest counted; the others only counted; an unreadable one not counted; each command of an entry works.
func TestReminderNamesTheWaiting(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "question")
	rec, _ := asking(t, s, false)
	waiting := []Record{rec}
	for _, more := range []Row{{"kind": "dead_end", "stage": "free_plan"}, {"kind": "waiting", "stage": "free_plan", "list": true}, {"kind": "dead_end", "stage": "free_plan"}} {
		waiting = append(waiting, staged(t, s, "live", handedRow, more))
	}
	staged(t, s, "live", handedRow)
	bad := staged(t, s, "live")
	testpkg.Must(t, os.WriteFile(filepath.Join(bad.Dir, rowsFile), []byte("{\n"), 0o600))
	out, err := try(t, s, "x", "--new")
	testpkg.Must(t, err)
	_, said, _ := strings.Cut(out, "For the person, once")
	if strings.Count(said, "  go on: ") != shownWaiting || strings.Contains(said, rec.ID) || !strings.Contains(said, "\n1 more, older: ") ||
		!strings.Contains(said, "\n1 more are not finished") || !strings.Contains(said, "at most once in "+strconv.Itoa(7)+" days") {
		t.Errorf("reminder:\n%s", out)
	}
	for _, w := range waiting {
		if got, err := say(t, s, "status", "--task", w.ID); err != nil || !strings.Contains(got, "state: ") {
			t.Errorf("status: %v\n%s", err, got)
		}
		if got, err := say(t, s, "resume", "--task", w.ID, "--choice", "stop"); err != nil {
			t.Errorf("close: %v\n%s", err, got)
		}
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

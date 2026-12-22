// card: L-343JGZ (node N3)

package free

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"factory/tools/changes"
	"factory/tools/opened"
	"factory/tools/testpkg"
)

// gitWorld is a stub host whose project is a repository with one commit, a request set up in it with its baseline taken, and a
// runner for it; the executor stage's exit is the one checked.
func gitWorld(t *testing.T, mode string) (*runner, string) {
	t.Helper()
	s, _ := host(t, "happy")
	rec, id := setup(t, s, mode)
	r := testpkg.Ok(newRunner(s, rec, id))(t)
	r.live = mode == "live"
	return r, id
}

func write(t *testing.T, r *runner, name string) {
	t.Helper()
	testpkg.Must(t, os.MkdirAll(filepath.Join(r.s.Project, filepath.Dir(name)), 0o755))
	testpkg.Must(t, os.WriteFile(filepath.Join(r.s.Project, name), []byte(name), 0o644))
}

// Expected from the card's rows 1, 5, 7 and 15 and the rulings (F2): a change outside the places she opened parks the request on
// ONE question (the first 20 paths and the count of the rest); her keep passes it and writes no opened row; allow is refused naming
// keep and undo; undo leaves the file asked again; a kept file changed again is asked again.
func TestExitQuestionKeepAndUndo(t *testing.T) {
	r, _ := gitWorld(t, "live")
	st := r.table[1]
	for i := 0; i < 21; i++ {
		write(t, r, "src/f"+string(rune('a'+i))+".go")
	}
	if err := r.changes(st, 0); !errors.Is(err, errStop) {
		t.Fatalf("the exit did not park: %v", err)
	}
	qs := testpkg.Ok(questionsOf(r.s, r.rec, testpkg.Ok(readRows(r.s, r.rec))(t)))(t)
	if len(qs) != 1 || len(qs[0].Changes) != 20 || !strings.Contains(qs[0].Text, " and 1 more") || strings.Join(qs[0].Options, ",") != "keep,undo" {
		t.Fatalf("question: %+v", qs)
	}
	if _, err := say(t, r.s, "said", "--task", r.rec.ID, "--question", "1", "--option", "allow"); err == nil || !strings.Contains(err.Error(), "keep, undo") {
		t.Errorf("allow on a changes question: %v", err)
	}
	for _, bad := range [][]string{{"--option", "keep", "--option", "undo"}, {"--option", ""}} {
		if _, err := say(t, r.s, append([]string{"said", "--task", r.rec.ID, "--question", "1"}, bad...)...); err == nil {
			t.Errorf("said %q passed", bad)
		}
	}
	if _, err := say(t, r.s, "said", "--task", r.rec.ID, "--question", "1", "--option", "keep"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(r.s.Work, "opened.jsonl")); err == nil {
		t.Error("keep wrote an opened row")
	}
	// the 21st path is asked next; undo answered and the file still there asks again
	for want := 2; want <= 3; want++ {
		r.claim = testpkg.Ok(claim(r.s, r.rec, "running", nil, Row{}))(t) // `run` takes the request on after an answer
		if err := r.changes(st, 0); !errors.Is(err, errStop) {
			t.Fatalf("round %d: %v", want, err)
		}
		if _, err := say(t, r.s, "said", "--task", r.rec.ID, "--question", "2", "--option", "undo"); err != nil && want == 2 {
			t.Fatal(err)
		}
	}
	if qs = testpkg.Ok(questionsOf(r.s, r.rec, testpkg.Ok(readRows(r.s, r.rec))(t)))(t); len(qs) != 3 || len(qs[1].Changes) != 1 {
		t.Errorf("after undo the file is asked again: %d questions", len(qs))
	}
}

// Expected from the card's row 6 and 9: nobody asked -> carried, one debt row naming the paths, no waiting; git over its time ->
// the same question with an empty `changes`, and her keep goes on.
func TestExitUnattendedAndCannotList(t *testing.T) {
	r, _ := gitWorld(t, "night")
	write(t, r, "src/a.go")
	if err := r.changes(r.table[1], 0); err != nil {
		t.Fatal(err)
	}
	rs := testpkg.Ok(readRows(r.s, r.rec))(t)
	if d := kindRows(rs, "debt"); len(d) != 1 || !strings.Contains(str(d[0]["problem"]), "src/a.go") || lastKind(rs, "waiting") >= 0 {
		t.Errorf("unattended: %v", kinds(rs))
	}
	r, _ = gitWorld(t, "live")
	defer func(old time.Duration) { changes.Limit = old }(changes.Limit)
	changes.Limit = time.Millisecond
	if err := r.changes(r.table[1], 0); !errors.Is(err, errStop) {
		t.Fatalf("cannot list: %v", err)
	}
	if q := testpkg.Ok(questionsOf(r.s, r.rec, testpkg.Ok(readRows(r.s, r.rec))(t)))(t)[0]; q.Changes == nil || len(q.Changes) != 0 || !strings.Contains(q.Text, "git could not say") {
		t.Errorf("cannot-list question: %+v", q)
	}
	if _, err := say(t, r.s, "said", "--task", r.rec.ID, "--question", "1", "--option", "keep"); err != nil {
		t.Fatal(err)
	}
	r.claim = testpkg.Ok(claim(r.s, r.rec, "running", nil, Row{}))(t)
	if err := r.changes(r.table[1], 0); err != nil {
		t.Errorf("a kept cannot-list question still stops: %v", err)
	}
}

// Expected from the card's rows 8 and 16 and the plan review F7: no baseline.json, or one the strict reader refuses, is one debt row
// said once; no git is the same. Every bad file gives the no-baseline words.
func TestBaselineTable(t *testing.T) {
	r, _ := gitWorld(t, "live")
	row := testpkg.Ok(changesRow(r.items))(t)
	id := strings.Repeat("a", 40)
	for name, body := range map[string]string{"empty": "", "brace": "{", "dirty null": `{"commit":"` + id + `","dirty":null,"none":""}`, "dirty string": `{"commit":"` + id + `","dirty":"x","none":""}`,
		"duplicate key": `{"commit":"` + id + `","commit":"` + id + `","dirty":[],"none":""}`, "unknown key": `{"commit":"` + id + `","dirty":[],"none":"","x":1}`,
		"commit as a flag": `{"commit":"--output=x","dirty":[],"none":""}`, "over the bound": `{"commit":"` + id + `","dirty":[],"none":"` + strings.Repeat("x", maxRecord) + `"}`, "absent": "\x00"} {
		file := filepath.Join(r.rec.Dir, baselineFile)
		if body == "\x00" {
			testpkg.Must(t, os.Remove(file))
		} else {
			testpkg.Must(t, os.WriteFile(file, []byte(body), 0o644))
		}
		if _, debt, cannot, err := exitChanges(r.s, r.rec, nil, row, "x"); err != nil || cannot != "" || debt != row.Lines[lineNoBase] {
			t.Errorf("%s: debt %q cannot %q err %v", name, debt, cannot, err)
		}
	}
	if err := r.changes(r.table[1], 0); err != nil || r.changes(r.table[1], 0) != nil || len(kindRows(testpkg.Ok(readRows(r.s, r.rec))(t), "debt")) != 1 {
		t.Error("the no-baseline debt row is not written exactly once")
	}
}

// Expected from the card's row 14, the plan review F13 (a dead end prints what a stop prints) and the plan review F7 (the `changes` key null or a string): a stop prints the stop line with the
// paths and writes no question; a question whose `changes` is not an object offers no option.
func TestStopPrintsAndBadChangesKey(t *testing.T) {
	r, _ := gitWorld(t, "live")
	write(t, r, "src/a.go")
	out, err := say(t, r.s, "resume", "--task", r.rec.ID, "--choice", "stop")
	if err != nil || !strings.Contains(out, "src/a.go") || !strings.Contains(out, "nothing is undone for you") || len(testpkg.Ok(questionsOf(r.s, r.rec, testpkg.Ok(readRows(r.s, r.rec))(t)))(t)) != 0 {
		t.Errorf("stop print: %q %v", out, err)
	}
	r, _ = gitWorld(t, "live")
	write(t, r, "src/dead.go")
	testpkg.Must(t, appendRow(r.s, r.rec, Row{"kind": "dead_end", "stage": "free_execute", "why": "w"}, r.claim))
	if out, err := say(t, r.s, "status", "--task", r.rec.ID); err != nil || !strings.Contains(out, "src/dead.go") || !strings.Contains(out, "nothing is undone for you") {
		t.Errorf("dead-end print: %q %v", out, err)
	}
	for _, v := range []any{nil, "x"} {
		n := testpkg.Ok(writeQuestion(r.s, r.rec, Row{"stage": "free_execute"}, "b", "t", map[string]any{"options": []string{"keep"}, "changes": v}))(t)
		if err := optionOffered(testpkg.Ok(questionsOf(r.s, r.rec, testpkg.Ok(readRows(r.s, r.rec))(t)))(t)[n-1], "keep", r.rec.ID); err == nil {
			t.Errorf("a `changes` of %v offered keep", v)
		}
	}
}

// Expected from the card's row 4: a change in a place she opened on the current branch is not shown; the same kind of place opened
// on another branch is shown.
func TestOpenedPlaceOfThisBranch(t *testing.T) {
	r, _ := gitWorld(t, "live")
	for n, o := range []opened.Row{{Glob: "tests/**", Branch: opened.Branch(r.s.Project)}, {Glob: "spec/**", Branch: "other"}} {
		o.Question, o.Option = n+1, "allow"
		testpkg.Must(t, opened.Add(r.s, o))
	}
	write(t, r, "tests/a.go")
	write(t, r, "spec/b.go")
	left, _, _, err := exitChanges(r.s, r.rec, nil, testpkg.Ok(changesRow(r.items))(t), "x")
	if err != nil || len(left) != 1 || left[0].Rel != "spec/b.go" {
		t.Errorf("left %+v %v", left, err)
	}
}

// Expected from the card's row 10 and the rulings' L5: on the agent's road `next` prints the changes question, a repeated `next`
// writes no second one, `said --option keep` answers it and `next` goes on.
func TestAgentRoadAsksOnce(t *testing.T) {
	s, _ := bare(t, "happy", "yes")
	rec, _ := begin(t, s)
	testpkg.Must(t, os.Remove(filepath.Join(rec.Dir, baselineFile))) // `start` ran in a folder with no git: a real one takes its place
	tracked(t, s, rec)
	testpkg.Ok(turn(t, s, rec))(t)
	testpkg.Must(t, os.MkdirAll(filepath.Join(s.Project, "src"), 0o755))
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Project, "src", "b.go"), []byte("b"), 0o644))
	for range 2 {
		out, err := say(t, s, "next", "--task", rec.ID)
		if qs := testpkg.Ok(questionsOf(s, rec, testpkg.Ok(readRows(s, rec))(t)))(t); err != nil || !strings.Contains(out, "src/b.go") || len(qs) != 1 {
			t.Fatalf("next: %v, %d questions\n%s", err, len(qs), out)
		}
	}
	testpkg.Ok(say(t, s, "said", "--task", rec.ID, "--question", "1", "--option", "keep"))(t)
	if out, err := say(t, s, "next", "--task", rec.ID); err != nil || !strings.Contains(out, "Brief: ") {
		t.Errorf("next after keep: %v\n%s", err, out)
	}
}

// Expected from the plan review F1: what the last stage's return turn writes is seen at that stage's exit.
func TestReturnTurnOfTheLastStageIsChecked(t *testing.T) {
	s, _ := host(t, "happy")
	save := `"from": "%DATA%/gates/ok/rec/save.json",`
	patched(t, "happy", `"op": "copy",
    `+save, `"op": "copy", "when": "return",
    `+save, `"to": "out/answer.md"
   },`, `"to": "out/answer.md"
   },
   {"op": "write", "when": "return", "to": "src/late.go", "text": "late"},`)
	rec, rs := drive(t, s, "live")
	qs := testpkg.Ok(questionsOf(s, rec, rs))(t)
	if i := lastKind(rs, "gate_return"); i < 0 || rs[i]["stage"] != "free_final" || lastState(rs) != "waiting" || len(qs) != 1 || qs[0].Changes["src/late.go"] == "" {
		t.Errorf("questions %+v, rows %v", qs, kinds(rs))
	}
	// L5 on the launched road: a `run` repeated while the question waits is refused and asks nothing new
	if _, err := say(t, s, "run", "--task", rec.ID); err == nil || len(testpkg.Ok(questionsOf(s, rec, rs))(t)) != 1 {
		t.Errorf("a repeated run: %v", err)
	}
}

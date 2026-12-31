// card: L-343JGZ (node N3)

package free

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"factory/tools/changes"
	"factory/tools/local"
	"factory/tools/opened"
	"factory/tools/testpkg"
)

// gitWorld is a stub host whose project is a repository with one commit, a request set up in it with its baseline taken, and a
// runner for it; the onboarding stage's exit, the last of its route, is the one checked.
func gitWorld(t *testing.T) *runner {
	t.Helper()
	s, _ := host(t, "happy")
	rec := setup(t, s, "live")
	r := testpkg.Ok(newRunner(s, rec))(t)
	r.out = io.Discard               // a park prints its question
	r.plan = &Plan{Route: "onboard"} // so table[1] is the route's last exit; no plan.json is written, so no output is named
	return r
}

func write(t *testing.T, s local.Store, name, text string) {
	t.Helper()
	testpkg.Must(t, os.MkdirAll(filepath.Join(s.Project, filepath.Dir(name)), 0o755))
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Project, name), []byte(text), 0o644))
}

// many writes n files named <number><tail>, src/ before the rest of a list.
func many(t *testing.T, s local.Store, n int, tail string) {
	t.Helper()
	for i := range n {
		write(t, s, fmt.Sprintf("src/%04d%s", i, tail), "x")
	}
}

func questions(t *testing.T, s local.Store, rec Record) []Q {
	t.Helper()
	return testpkg.Ok(questionsOf(s, rec, testpkg.Ok(readRows(s, rec))(t)))(t)
}

// answer is her closed answer to question n.
func answer(t *testing.T, r *runner, n int, option string) {
	t.Helper()
	testpkg.Ok(say(t, r.s, "said", "--task", r.rec.ID, "--question", fmt.Sprint(n), "--option", option))(t)
}

// Expected from the card's rows 1, 5, 7 and 15 and the rulings (F2; F3 and F4 of the code review): 65 files outside the places she
// opened park the request on ONE question that holds them all and shows 20 and the count of the rest; one keep covers them and writes
// no opened row; allow is refused naming keep and undo; a kept file changed again is not asked again (D-126CWD); undo leaves a file asked again.
func TestExitQuestionKeepAndUndo(t *testing.T) {
	t.Parallel()
	r := gitWorld(t)
	st := r.table[1]
	many(t, r.s, 65, ".go")
	if err := r.changes(st, 0); !errors.Is(err, errHanded) {
		t.Fatalf("the exit did not park: %v", err)
	}
	qs := questions(t, r.s, r.rec)
	if len(qs) != 1 || len(qs[0].Changes) != 65 || strings.Count(qs[0].Text, "src/") != 20 || !strings.Contains(qs[0].Text, " and 45 more, all listed in this question's file") || strings.Join(qs[0].Options, ",") != "keep,undo" {
		t.Fatalf("question: %+v", qs)
	}
	for _, bad := range [][]string{{"offered: keep, undo", "allow"}, {"", "keep", "--option", "undo"}, {"", ""}} {
		if _, err := say(t, r.s, append([]string{"said", "--task", r.rec.ID, "--question", "1", "--option"}, bad[1:]...)...); err == nil || !strings.Contains(err.Error(), bad[0]) {
			t.Errorf("said %q: %v", bad[1:], err)
		}
	}
	answer(t, r, 1, "keep")
	places := testpkg.Ok(os.ReadDir(r.s.Work))(t)
	if err := r.changes(st, 0); err != nil || strings.Contains(fmt.Sprint(places), opened.File) {
		t.Fatalf("one keep did not cover the list, or wrote an opened row: %v %v", err, places)
	}
	write(t, r.s, "src/0064.go", "changed again")
	if err := r.changes(st, 0); err != nil {
		t.Fatalf("a kept file changed again is asked: %v", err)
	}
	write(t, r.s, "src/late.go", "new")
	for n := 2; n <= 3; n++ { // a new file is asked, and again after undo with the file still there
		if err := r.changes(st, 0); !errors.Is(err, errHanded) {
			t.Fatalf("question %d: %v", n, err)
		}
		if qs = questions(t, r.s, r.rec); len(qs) != n || len(qs[n-1].Changes) != 1 || qs[n-1].Changes["src/late.go"] == "" {
			t.Fatalf("question %d: %+v", n, qs[1:])
		}
		answer(t, r, n, "undo")
	}
	wait := func() { testpkg.Ok(endWaiting(r.s, r.rec, testpkg.Ok(readRows(r.s, r.rec))(t)))(t) } // as `next` does first
	wait()
	if err := r.changes(st, 0); !errors.Is(err, errHanded) {
		t.Fatalf("question 4: %v", err)
	}
	// L-606IMT (run story-1b: her word went in as text and the same question came back): words settle nothing here either, the
	// option is taken after them as on a permission, and the first option stands.
	for i, word := range []string{"", "undo", "keep"} {
		n := 4 + i
		out := saidQ(t, r.s, r.rec, n, "leave it for now")
		if !strings.Contains(out, "words settle nothing") || !strings.Contains(out, "then factory free next --task "+r.rec.ID) || strings.Contains(out, "recorded") {
			t.Errorf("words to question %d name no way on: %s", n, out)
		}
		if out = testpkg.Ok(say(t, r.s, "status", "--task", r.rec.ID))(t); strings.Contains(out, "answers in; continue") || !strings.Contains(out, "then factory free next") || !strings.Contains(out, "--task "+r.rec.ID+" --choice without") {
			t.Errorf("status over words alone, question %d: %s", n, out)
		}
		if word != "" {
			answer(t, r, n, word)
		}
		if out = testpkg.Ok(say(t, r.s, "status", "--task", r.rec.ID))(t); word == "keep" && !strings.Contains(out, "answers in; continue") { // question 4's words hold no later wait
			t.Errorf("status after keep: %s", out)
		}
		wait()
		if err := r.changes(st, 0); word == "keep" && err != nil || word != "keep" && !errors.Is(err, errHanded) {
			t.Fatalf("question %d, %q after words: %v", n, word, err)
		}
	}
	if err := saidOption(t, r.s, r.rec, 6, "undo"); err == nil || !strings.Contains(err.Error(), "answered already") {
		t.Errorf("a second option: %v", err)
	}
	testpkg.Must(t, appendRow(r.s, r.rec, Row{"kind": "stopped"}))
	if out := saidQ(t, r.s, r.rec, 6, "why?"); !strings.Contains(out, "the changed files stay as they are") {
		t.Errorf("words on an ended request: %s", out)
	}
}

// Expected from the rulings on the code review (F3, C1): nobody asked, one question over the whole run holds all 65 files, no debt
// row and no waiting; the end print shows the question with its paths and that nobody was asked.
func TestExitUnattended(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	rec := setup(t, s, "night")
	many(t, s, 65, ".go")
	walk(t, s, rec)
	rs, qs := testpkg.Ok(readRows(s, rec))(t), questions(t, s, rec)
	if len(qs) != 1 || len(qs[0].Changes) != 65 || qs[0].Stage != "free_final" || count(rs, "carried") != 1 || count(rs, "debt")+count(rs, "waiting") != 0 {
		t.Errorf("%d questions, rows %v", len(qs), kinds(rs))
	}
	out, err := say(t, s, "status", "--task", rec.ID)
	if err != nil || !strings.Contains(out, "state: done") || !strings.Contains(out, "src/0000.go") || !strings.Contains(out, " and 45 more") || !strings.Contains(out, "reply used: not answered: nobody was asked") {
		t.Errorf("the end print: %v\n%s", err, out)
	}
}

// Expected from the card's row 9 and the rulings on the code review (F3): git over its time, or a list too large to be read back, is
// a question with an empty `changes` that says why, and her keep goes on.
func TestExitCannotList(t *testing.T) { // not parallel: changes.Limit is one for the whole process
	defer func(old time.Duration) { changes.Limit = old }(changes.Limit)
	for _, c := range []struct {
		limit time.Duration
		files int
		why   string
	}{{time.Minute, 1700, "1700 files changed, too many to list"}, {0, 1, "git did not answer in 0s"}} {
		r := gitWorld(t)
		many(t, r.s, c.files, strings.Repeat("&", 100)) // JSON writes & in six bytes: 1700 names pass the record's 1 MiB
		changes.Limit = c.limit
		if err := r.changes(r.table[1], 0); !errors.Is(err, errHanded) {
			t.Fatalf("%s: %v", c.why, err)
		}
		if q := questions(t, r.s, r.rec)[0]; q.Changes == nil || len(q.Changes) != 0 || !strings.Contains(q.Text, c.why) {
			t.Errorf("%s: %+v", c.why, q)
		}
		if _, err := say(t, r.s, "said", "--task", r.rec.ID, "--question", "1", "--file", wordsFile(t, "option: why?")); err == nil || !strings.Contains(err.Error(), "--option <the word>") {
			t.Errorf("%s: words that read as a chosen option: %v", c.why, err)
		}
		saidQ(t, r.s, r.rec, 1, "keep") // the measured reply of L-606IMT: the one word, by --file
		if err := r.changes(r.table[1], 0); err != nil {
			t.Errorf("%s: a kept question still stops: %v", c.why, err)
		}
	}
}

// Expected from the card's rows 8 and 16 and the plan review F7: no baseline.json, or one the strict reader refuses, is one debt row
// said once; no git is the same. Every bad file gives the no-baseline words.
func TestBaselineTable(t *testing.T) {
	t.Parallel()
	r := gitWorld(t)
	row := testpkg.Ok(linesRow(r.items, "changes_question", lineCount))(t)
	id := strings.Repeat("a", 40)
	file := filepath.Join(r.rec.Dir, baselineFile)
	for name, body := range map[string]string{"empty": "", "brace": "{", "dirty null": `{"commit":"` + id + `","dirty":null,"none":""}`, "dirty string": `{"commit":"` + id + `","dirty":"x","none":""}`,
		"duplicate key": `{"commit":"` + id + `","commit":"` + id + `","dirty":[],"none":""}`, "unknown key": `{"commit":"` + id + `","dirty":[],"none":"","x":1}`,
		"no commit": `{"dirty":[],"none":""}`, "commit as a flag": `{"commit":"--output=x","dirty":[],"none":""}`, "over the bound": `{"commit":"` + id + `","dirty":[],"none":"` + strings.Repeat("x", maxRecord) + `"}`} {
		testpkg.Must(t, os.WriteFile(file, []byte(body), 0o644))
		if _, _, debt, cannot, err := exitChanges(r.s, r.rec, nil, row, "x"); err != nil || cannot != "" || debt != row.Lines[lineNoBase] {
			t.Errorf("%s: debt %q cannot %q err %v", name, debt, cannot, err)
		}
	}
	testpkg.Must(t, os.Remove(file)) // absent: the same words, as a debt row
	err := errors.Join(r.changes(r.table[1], 0), r.changes(r.table[1], 0))
	if d := kindRows(testpkg.Ok(readRows(r.s, r.rec))(t), "debt"); err != nil || len(d) != 1 || d[0]["problem"] != row.Lines[lineNoBase] {
		t.Errorf("the no-baseline debt row is not written exactly once: %v %v", d, err)
	}
	r = gitWorld(t) // a stop before the last exit: no gate has said it, so the print does
	testpkg.Must(t, os.Remove(filepath.Join(r.rec.Dir, baselineFile)))
	if out, err := say(t, r.s, "resume", "--task", r.rec.ID, "--choice", "stop"); err != nil || strings.Count(out, row.Lines[lineNoBase]) != 1 {
		t.Errorf("a stop with no baseline: %q %v", out, err)
	}
}

// Expected from the card's row 14, the plan review F13 (a dead end prints what a stop prints) and the plan review F7 (the `changes` key null or a string): a stop prints the stop line with the
// paths and writes no question; a question whose `changes` is not an object offers no option.
func TestStopPrintsAndBadChangesKey(t *testing.T) {
	t.Parallel()
	r := gitWorld(t)
	many(t, r.s, 65, ".go")
	out, err := say(t, r.s, "resume", "--task", r.rec.ID, "--choice", "stop")
	if err != nil || !strings.Contains(out, "src/0000.go") || !strings.Contains(out, " and 45 more, not shown here") || !strings.Contains(out, "nothing is undone for you") || len(questions(t, r.s, r.rec)) != 0 {
		t.Errorf("stop print: %q %v", out, err)
	}
	r = gitWorld(t)
	write(t, r.s, "src/dead.go", "x")
	testpkg.Must(t, appendRow(r.s, r.rec, Row{"kind": "dead_end", "stage": "free_execute", "why": "w"}))
	if out, err := say(t, r.s, "status", "--task", r.rec.ID); err != nil || !strings.Contains(out, "src/dead.go") || !strings.Contains(out, "nothing is undone for you") {
		t.Errorf("dead-end print: %q %v", out, err)
	}
	for _, v := range []any{nil, "x"} {
		n := testpkg.Ok(writeQuestion(r.s, r.rec, Row{"stage": "free_execute"}, "b", "t", map[string]any{"options": []string{"keep"}, "changes": v}))(t)
		if err := optionOffered(questions(t, r.s, r.rec)[n-1], "keep", r.rec.ID); err == nil {
			t.Errorf("a `changes` of %v offered keep", v)
		}
	}
}

// Expected from the card's row 4: a change in a place she opened on the current branch is not shown; the same kind of place opened
// on another branch is shown.
func TestOpenedPlaceOfThisBranch(t *testing.T) {
	t.Parallel()
	r := gitWorld(t)
	testpkg.Must(t, opened.Add(r.s, opened.Row{Glob: "tests/**", Branch: opened.Branch(r.s.Project), Question: 1, Option: "allow"}))
	testpkg.Must(t, opened.Add(r.s, opened.Row{Glob: "spec/**", Branch: "other", Question: 2, Option: "allow"}))
	write(t, r.s, "tests/a.go", "a")
	write(t, r.s, "spec/b.go", "b")
	left, _, _, _, err := exitChanges(r.s, r.rec, nil, testpkg.Ok(linesRow(r.items, "changes_question", lineCount))(t), "x")
	if err != nil || len(left) != 1 || left[0].Rel != "spec/b.go" {
		t.Errorf("left %+v %v", left, err)
	}
}

// Expected from: spec 20261223 edges "asked once" and "the list is what lies outside": her allow at onboarding holds on another branch.
func TestExitAllowAtOnboardingHoldsOnEveryBranch(t *testing.T) {
	t.Parallel()
	r := gitWorld(t)
	o := newReq(t, r.s, true, 0, "free_plan")
	file := filepath.Join(o.rec.Dir, "b.md")
	testpkg.Must(t, os.WriteFile(file, []byte("May I write the tests?"), 0o600))
	testpkg.Ok(askBan(t, r.s, o.rec, file, "--ban", "write", "--glob", "tests/**"))(t)
	testpkg.Must(t, saidOption(t, r.s, o.rec, 1, "allow"))
	write(t, r.s, ".git/HEAD", "ref: refs/heads/story\n")
	write(t, r.s, "tests/a.go", "a")
	write(t, r.s, "src/b.go", "b")
	left, _, _, _, err := exitChanges(r.s, r.rec, nil, testpkg.Ok(linesRow(r.items, "changes_question", lineCount))(t), "x")
	if err != nil || len(left) != 1 || left[0].Rel != "src/b.go" {
		t.Errorf("left %+v %v", left, err)
	}
}

// Expected from: spec 20261223 item 5 and edge "the three wordings"; item 4: status lists the same answers in the same order.
func TestBriefNamesThePlacesAnswered(t *testing.T) {
	t.Parallel()
	r := gitWorld(t)
	says := func(want string) {
		t.Helper()
		if got := testpkg.Ok(r.brief(r.table[0], 0))(t); !strings.Contains(got, "the later decides): "+want+". ") {
			t.Errorf("want %q in:\n%s", want, got)
		}
	}
	says("none yet")
	for i, row := range []opened.Row{{Glob: "a/**", Option: "allow"}, {Glob: "c/**", Option: "deny", Branch: opened.Any}, {Glob: "b\n/**", Option: "allow"}} {
		row.Branch, row.Question = cmp.Or(row.Branch, opened.Branch(r.s.Project)), i+1
		testpkg.Must(t, opened.Add(r.s, row))
	}
	here := " on branch " + opened.Branch(r.s.Project) + ": changes allowed"
	says("a/**" + here + `; c/** on every branch: not allowed; "b\n/**"` + here)
	if out := testpkg.Ok(say(t, r.s, "status", "--task", r.rec.ID))(t); !strings.Contains(out, "a/**"+here+"\nc/** on every branch: not allowed\n") {
		t.Errorf("status: %s", out)
	}
}

// Expected from the card's row 10 and the rulings' L5: on the agent's road `next` prints the changes question over all 65 files, a
// repeated `next` writes no second one, `said --option keep` answers it and `next` goes on.
func TestAgentRoadAsksOnce(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "answer")
	rec, _ := begin(t, s)
	testpkg.Must(t, os.Remove(filepath.Join(rec.Dir, baselineFile))) // `start` ran in a folder with no git: a real one takes its place
	tracked(t, s, rec)
	testpkg.Ok(turn(t, s, rec))(t)
	many(t, s, 65, ".go")
	for range 2 {
		out, err := say(t, s, "next", "--task", rec.ID)
		if qs := questions(t, s, rec); err != nil || !strings.Contains(out, "src/0000.go") || len(qs) != 1 || len(qs[0].Changes) != 65 {
			t.Fatalf("next: %v, %d questions\n%s", err, len(qs), out)
		}
	}
	testpkg.Ok(say(t, s, "said", "--task", rec.ID, "--question", "1", "--option", "keep"))(t)
	if out, err := say(t, s, "next", "--task", rec.ID); err != nil || !strings.Contains(out, "state: done") {
		t.Errorf("next after keep: %v\n%s", err, out)
	}
}

// Expected from the plan review F1: what the last stage's return turn writes is seen at that stage's exit.
func TestReturnTurnOfTheLastStageIsChecked(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	save := `"from": "%DATA%/gates/ok/rec/save.json",`
	patched(t, s, "happy", `"op": "copy",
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
	// L5: a `next` repeated while the question waits asks nothing new
	if _, err := say(t, s, "next", "--task", rec.ID); err != nil || len(testpkg.Ok(questionsOf(s, rec, rs))(t)) != 1 {
		t.Errorf("a repeated next: %v", err)
	}
}

// Expected from: spec 2 item 3 and plan review F11: a changed file at the last stage's end and the list come in one print, the
// keep/undo question named by its own number; answered first, the list is shown again in the same wait.
func TestListAndKeepUndoInOneStop(t *testing.T) {
	t.Parallel()
	s, _ := listWorld(t, []any{"a?"}, true, `"to": "out/answer.md"
   },`, `"to": "out/answer.md"
   },
   {"op": "write", "to": "src/late.go", "text": "late"},`)
	rec := setup(t, s, "live")
	out := walk(t, s, rec)
	if !strings.Contains(out, "question 2 of the factory (its own number):") || !strings.Contains(out, "src/late.go") || !strings.Contains(out, "1. a?") {
		t.Fatalf("one stop: %s", out)
	}
	testpkg.Ok(say(t, s, "said", "--task", rec.ID, "--question", "2", "--option", "keep"))(t)
	out = testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
	if rs := testpkg.Ok(readRows(s, rec))(t); count(rs, "waiting") != 1 || !strings.Contains(out, "1. a?") || strings.Contains(out, "of the factory") {
		t.Errorf("the list again: %v\n%s", kinds(rs), out)
	}
}

// Expected from: spec 20261225 free fixes 3.7 (D-126CWD): a place the plan names holds the request's own results; a deletion,
// a wide name and a level below `notes/*` are asked; a kept file is not asked again; status lists results and surprises apart.
// Expected from R7 and reviews F5, G7, H3: a denied place is asked and marked, and a damaged or oversized store passes no output.
func TestOutputsAreNotAsked(t *testing.T) {
	t.Parallel()
	r := gitWorld(t)
	write(t, r.s, "gone/old.txt", "x")
	testpkg.Must(t, os.Remove(filepath.Join(r.rec.Dir, baselineFile)))
	testpkg.Ok(takeBaseline(r.s, r.rec))(t) // the file is now in the baseline's dirty list
	testpkg.Must(t, os.Remove(filepath.Join(r.s.Project, "gone/old.txt")))
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "plan.json"), []byte(`{"outputs":["./bugs/","src/**/*_test.go","gone",".","**/*.go","*.md","notes/*",5,"closed/"]}`), 0o600))
	for _, name := range []string{"bugs/BUG-1.md", "src/a/x_test.go", "src/a/x.go", "top.md", "kept.md", "notes/deep/x.md", "5 (not a string)", "closed/a.md"} {
		write(t, r.s, name, "y")
	}
	testpkg.Ok(writeQuestion(r.s, r.rec, Row{"stage": "free_execute"}, "b", "t", map[string]any{"options": []string{"keep"}, "changes": map[string]string{"gone/old.txt": "x", "kept.md": "x"}}))(t)
	answer(t, r, 1, "keep")
	testpkg.Must(t, opened.Add(r.s, opened.Row{Glob: "closed/**", Branch: opened.Any, Question: 2, Option: "deny"}))
	row, asked := testpkg.Ok(linesRow(r.items, "changes_question", lineCount))(t), testpkg.Ok(readRows(r.s, r.rec))(t)
	left, made, _, _, err := exitChanges(r.s, r.rec, asked, row, "x")
	names := func(cs []changes.Change) (out []string) {
		for _, c := range cs {
			out = append(out, c.Rel)
		}
		return out
	}
	if got := fmt.Sprint(names(made), names(left)); err != nil || got != "[bugs/BUG-1.md src/a/x_test.go] [5 (not a string) closed/a.md gone/old.txt notes/deep/x.md src/a/x.go top.md]" {
		t.Errorf("made and left: %s %v", got, err)
	}
	for _, c := range []struct {
		kind    string
		deleted bool
	}{{"dead_end", true}, {"done", false}} {
		testpkg.Must(t, appendRow(r.s, r.rec, Row{"kind": c.kind, "stage": "free_execute", "why": "w"}))
		out, err := say(t, r.s, "status", "--task", r.rec.ID)
		if err != nil || !strings.Contains(out, "bugs/BUG-1.md") || strings.Contains(out, "gone/old.txt (deleted)") != c.deleted || strings.Contains(out, "(deleted)") != c.deleted || strings.Contains(out, "closed/a.md (you answered deny for this place)") != c.deleted {
			t.Errorf("status after %s: %v\n%s", c.kind, err, out)
		}
	}
	const allow, cut = `{"glob":"closed/**","branch":":any","option":"allow","question":1}` + "\n", `{"glob":"closed/**","branch":"*","option":"deny",`
	for name, text := range map[string]string{"cut": cut, "over the bound": strings.Repeat(" ", opened.Max+1), "allow before the cut": allow + cut} {
		testpkg.Must(t, os.WriteFile(filepath.Join(r.s.Work, opened.File), []byte(text), 0o600))
		left, made, _, _, err = exitChanges(r.s, r.rec, asked, row, "x")
		if got := names(left); err != nil || len(made) != 0 || !slices.Contains(got, "closed/a.md") || !slices.Contains(got, "bugs/BUG-1.md") || !slices.Contains(got, "src/a/x_test.go") {
			t.Errorf("%s: made %v left %v %v", name, names(made), got, err)
		}
	}
}

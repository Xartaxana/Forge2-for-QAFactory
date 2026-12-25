// card: C4-3

package free

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	storyrecord "factory/tools/record"
	"factory/tools/testpkg"
)

// talk is a story request's two verbs of a question: ask (the text in a file of the folder) and said.
func talk(t *testing.T, r *runner, rec Record) (ask func(string, ...string) string, said func(string, string) string) {
	ask = func(text string, flags ...string) string {
		p := filepath.Join(rec.Dir, "evidence", "q.md")
		testpkg.Must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		testpkg.Must(t, os.WriteFile(p, []byte(text), 0o600))
		return testpkg.Ok(say(t, r.s, append([]string{"ask", "--task", rec.ID, "--blocks", "b", "--file", p}, flags...)...))(t)
	}
	said = func(n, words string) string {
		return testpkg.Ok(say(t, r.s, "said", "--task", rec.ID, "--question", n, "--file", wordsFile(t, words)))(t)
	}
	return ask, said
}

// recorded is the live rows of a section, each as its stage, group and the named fields.
func recorded(t *testing.T, r *runner, rec Record, section string, names ...string) (out []string) {
	t.Helper()
	for _, row := range testpkg.Ok(storyrecord.Load(r.s, rec.ID))(t).Live(section) {
		parts := []string{row.Stage, row.Group}
		for _, name := range names {
			parts = append(parts, row.Text(name))
		}
		out = append(out, strings.Join(parts, "|"))
	}
	return out
}

// Expected from: part S2, N4's and N2's test lines; the dispatch's edges 1, 4, 8, 9 to 14.
func TestStoryBugQuestion(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	inMode(t, rec, "comparison")
	ask, said := talk(t, r, rec)
	seen := map[string]string{} // each step's last brief
	products := 0
	_, out := leadIt(t, r, rec, nil, "", func(step string, b drafts, _ *string) drafts {
		rs := testpkg.Ok(readRows(r.s, rec))(t)
		stage, _, _ := strings.Cut(step, "/")
		seen[step] = briefOf(t, rec, rs, stage, num(rs[lastKind(rs, "stage_start")], "group"))
		switch step {
		case "sources":
			ask("which plan?")
			if got := ask("is sk-SECRET1 meant to blink?", "--bug"); got != "recorded; go on, nothing waits for this\n" {
				t.Error("ask --bug:", got)
			}
		case "product":
			if products++; products == 1 {
				door := testpkg.Ok(r.doorText(rs, r.led[1], 0, 1, "b", false))(t)
				if !strings.Contains(door, "meant to blink?") || !strings.Contains(door, "nothing waits for this; go on") || !strings.Contains(door, "--question 2 ") ||
					strings.Contains(door, "which plan") || strings.Contains(door, "sk-SECRET1") {
					t.Error("the door:", door)
				}
				ask("a second thing?", "--bug")
				return nil // the factory's rows are no sign of work: the step is handed once more
			}
			if got := said("2", "flickers wrongly, sk-SECRET1"); !strings.Contains(got, "it goes into the next brief, or, when none follows, it is named at the end") {
				t.Error("said:", got)
			}
			return append(b, storyrecord.Draft{Section: "findings", Fields: map[string]any{"text": "blinks", "question": "Q-2"}})
		case "report":
			said("3", "too late")
		}
		return b
	})
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	if products != 2 || lastState(rs) != "done" || count(rs, "waiting") != 0 || count(rs, "carried") != 1 {
		t.Fatal(products, kinds(rs))
	}
	for step, want := range map[string][2]bool{"plan": {true, false}, "tests/all": {false, false}, "report": {false, true}} {
		reply, open := strings.Contains(seen[step], "flickers wrongly, "), strings.Contains(seen[step], "asked, not answered:\na second thing?")
		if reply != want[0] || open != want[1] {
			t.Error("the reply goes into one brief, an open question into the last alone:", step, reply, open)
		}
	}
	if !strings.Contains(out, "their words, not taken in: ") || !strings.Contains(out, "too late") {
		t.Error("the end:", out)
	}
	testpkg.Must(t, mirror(r.s, rec, t.Output())) // a second run adds nothing
	testpkg.Must(t, mirror(r.s, rec, t.Output()))
	got := recorded(t, r, rec, "questions", "n", "form", "answers", "reply", "why")
	want := []string{"sources||1|question|||", "sources||2|bug|||", "sources||||Q-1||nobody was asked: unattended", "product||3|bug|||",
		"product||||Q-2|flickers wrongly, ", "report||||Q-4|too late|"}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i := range want {
		if !strings.HasPrefix(got[i], want[i]) || strings.Contains(got[i], "sk-SECRET1") {
			t.Errorf("row %d: %s, want %s", i, got[i], want[i])
		}
	}
	if found := recorded(t, r, rec, "findings", "text"); !slices.Contains(found, "product||blinks") {
		t.Error("the finding on the question:", found)
	}
}

// Expected from: part S2, N4's test line on live mode; the dispatch's edges 11 and 13.
func TestStoryBugAnsweredLive(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	ask, said := talk(t, r, rec)
	steps, out := leadIt(t, r, rec, nil, "", func(_ string, b drafts, _ *string) drafts {
		ask("which plan?")
		ask("meant to blink?", "--bug")
		return b
	})
	if len(steps) != 1 || !strings.Contains(out, "which plan?") || !strings.Contains(out, "nothing waits for this; go on. Show them:\n2. meant to blink?") {
		t.Fatal("the wait:", steps, out)
	}
	said("1", "the monthly one")
	said("2", "yes, meant")
	turns := 0
	leadIt(t, r, rec, nil, "", func(step string, b drafts, _ *string) drafts {
		if step == "sources" { // the answer turn writes nothing more
			turns++
			return nil
		}
		return b
	})
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	handed := slices.DeleteFunc(kindRows(rs, "stage_start"), func(row Row) bool { return row["bug_answer"] == nil })
	if turns != 1 || len(handed) != 1 || !holds(handed[0], "answer", 1) || !holds(handed[0], "bug_answer", 2) || holds(handed[0], "answer", 2) || lastState(rs) != "done" {
		t.Error("one answer turn, both numbers in its row:", turns, handed, kinds(rs))
	}
}

// Expected from: the dispatch's edges 5 and 9.
func TestAskBugRefused(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	plain, _ := begin(t, r.s)
	testpkg.Ok(say(t, r.s, "next", "--task", plain.ID))(t)
	for _, c := range []struct {
		rec   Record
		want  string
		flags []string
	}{
		{plain, "without --bug", []string{"--bug"}},
		{rec, "as two questions", []string{"--bug", "--ban", "write", "--glob", "tests/*"}},
	} {
		p := filepath.Join(c.rec.Dir, "q.md")
		testpkg.Must(t, os.WriteFile(p, []byte("q"), 0o600))
		_, err := say(t, r.s, append([]string{"ask", "--task", c.rec.ID, "--blocks", "b", "--file", p}, c.flags...)...)
		if err == nil || !strings.Contains(err.Error(), c.want) || isFile(c.rec.Dir, "questions/1.json") {
			t.Error(c.flags, err)
		}
	}
	testpkg.Ok(say(t, r.s, "ask", "--task", plain.ID, "--blocks", "b", "--file", filepath.Join(plain.Dir, "q.md")))(t)
	if isFile(plain.Dir, "record.yaml") {
		t.Error("a free request holds a record")
	}
	for mode, held := range map[string]int{"live": 0, "comparison": 0, "night": 1} {
		if open, _ := partition([]Q{{Stage: "x", Bug: true}}, []Row{{"kind": "start", "mode": mode}}, "x"); len(open) != held {
			t.Error("a bug question holds the stage in night alone:", mode, open)
		}
	}
}

// Expected from: part S2, N2's edges and its cut test; the dispatch's edges 2, 3, 6, 7, 17, 19.
func TestStoryMirrorCut(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	r.s.Wait = time.Millisecond
	ask, _ := talk(t, r, rec)
	lock := filepath.Join(r.s.Work, "free-"+rec.ID+"-record.lock")
	testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "stage_start", "stage": "tests", "group": 2, "group_name": "b", "returned": true, "brief": "b", "attempt": 1}))
	testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "gate_return", "stage": "tests", "group": 2}))
	testpkg.Must(t, os.WriteFile(lock, nil, 0o600))
	if got := ask("meant?", "--bug"); !strings.Contains(got, "the next factory free next adds them") || !isFile(rec.Dir, "questions/1.json") {
		t.Error("a busy record at ask:", got)
	}
	testpkg.Must(t, os.Remove(lock))
	testpkg.Must(t, mirror(r.s, rec, t.Output()))
	testpkg.Must(t, os.WriteFile(lock, nil, 0o600)) // nothing to mirror before the gate, so only the mirror after it needs the lock
	_, err := say(t, r.s, "next", "--task", rec.ID)
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	if err == nil || count(rs, "gate") != 1 || lastState(rs) == "dead_end" {
		t.Fatal("the mirror's error stops next before left:", err, kinds(rs))
	}
	testpkg.Must(t, os.Remove(lock))
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	rs = testpkg.Ok(readRows(r.s, rec))(t)
	problems, _ := strs(rs[lastKind(rs, "gate")]["problems"])
	if lastState(rs) != "dead_end" || len(problems) == 0 || !strings.Contains(str(stateRow(rs)["why"]), problems[0]) {
		t.Fatal("no problem lost:", kinds(rs), problems, stateRow(rs))
	}
	exits := recorded(t, r, rec, "exits", "verdict", "returns", "rounds", "critic")
	if !slices.Equal(exits, []string{"tests|b|stopped|1|0|none"}) {
		t.Error("the exits row:", exits)
	}
	testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "retry"))(t)
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	rs = testpkg.Ok(readRows(r.s, rec))(t)
	if n := len(testpkg.Ok(storyrecord.Load(r.s, rec.ID))(t).Rows); n != 2 || num(rs[lastKind(rs, "stage_start")], "seq") != n {
		t.Error("seq counts the mirror's rows:", n, rs[lastKind(rs, "stage_start")])
	}
}

// Expected from: the dispatch's edge 18; part S2 N2, the report's end.
func TestStoryMirrorRoute(t *testing.T) {
	t.Parallel()
	pkg, rec, r := story(t)
	findingsOnly(t, pkg)
	var before []string
	leadIt(t, r, rec, []string{"a", "b"}, "", func(step string, b drafts, _ *string) drafts {
		if step == "report" {
			before = recorded(t, r, rec, "")
		}
		if strings.HasPrefix(step, "tests/") {
			return drafts{{Section: "findings", Empty: "no_findings"}}
		}
		return b
	})
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	after := recorded(t, r, rec, "")
	if lastState(rs) != "done" || count(rs, "gate_return") != 0 || len(after) != len(before)+1 {
		t.Fatal(kinds(rs), len(before), len(after))
	}
	want := []string{"sources||met|0", "product||met|0", "plan||met|0", "tests|a|met|0", "tests|b|met|0", "reds||met|0", "report||met|0"}
	if exits := recorded(t, r, rec, "exits", "verdict", "returns"); !slices.Equal(exits, want) {
		t.Error(exits)
	}
}

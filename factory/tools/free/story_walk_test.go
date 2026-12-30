// card: L-698CWD

package free

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"factory/tools/local"
	story "factory/tools/record"
	"factory/tools/testpkg"
)

// walker is the stand-in worker of the walk: it writes the least rows each gate asks, through the call `factory record` makes,
// as the step and checker the request says are in flight.
type walker struct {
	t    *testing.T
	s    local.Store
	rec  Record
	n    int // briefs checked
	owed int // returns asked for
}

func (w *walker) add(batch ...story.Draft) {
	w.t.Helper()
	by := testpkg.Ok(StepOf(w.s, w.rec.ID))(w.t)
	testpkg.Ok(story.Add(w.s, w.rec.ID, by, batch))(w.t)
}

// a slot nobody filled, or a piece of the spec nobody replaced.
var leftOver = regexp.MustCompile(`%\(\w*\)|\{[A-Z]+\}|(?m)^ The aim of a story`)

// next runs `next`, checks every brief it has handed, and returns its print and the last of them.
func (w *walker) next() (out, brief string) {
	w.t.Helper()
	out, brief = nextBrief(w.t, w.s, w.rec)
	rs := testpkg.Ok(readRows(w.s, w.rec))(w.t)
	starts := kindRows(rs, "stage_start")
	for ; w.n < len(starts); w.n++ {
		r := starts[w.n]
		text := string(testpkg.Ok(os.ReadFile(filepath.Join(w.rec.Dir, str(r["brief"]))))(w.t))
		if found := leftOver.FindString(text); found != "" {
			w.t.Errorf("%s: %s is left in the brief", r["brief"], found)
		}
		w.t.Logf("brief %s/%d part %d %s: %d bytes", r["stage"], num(r, "group"), num(r, "page"), str(r["moment"]), len(text))
	}
	return out, brief
}

func (w *walker) reply(args ...string) {
	w.t.Helper()
	testpkg.Ok(say(w.t, w.s, append([]string{"said", "--task", w.rec.ID, "--file", wordsFile(w.t, "did it")}, args...)...))(w.t)
}

// owes runs `next` before the step wrote anything: the gate gives the step back, so a row or a checker shipped with no asks
// turns the walk red here.
func (w *walker) owes(lacks string) {
	w.t.Helper()
	w.owed++
	out, brief := w.next()
	holdsAll(w.t, out+brief, []string{lacks, "This step goes on from work of the stage"}) // the worker that lives
}

// stop answers a stop with words and lets the step take them in: what it shows then is printed and the next step handed in
// that call (the owner's word, 29.12.2026), whose print and brief it returns.
func (w *walker) stop(n int, change func()) (out, brief string) {
	w.t.Helper()
	testpkg.Ok(say(w.t, w.s, "said", "--task", w.rec.ID, "--question", strconv.Itoa(n), "--file", wordsFile(w.t, "one thing is missing")))(w.t)
	w.next()
	change()
	out, brief = w.next()
	holdsAll(w.t, out, []string{fmt.Sprintf("question %d\n", n+1), "Changed since you last looked"})
	return out, brief
}

// Expected from: part A node A6's test line and part C section 10: a whole story over the shipped package from
// `start --flow story` to `done`, both stops agreed and answered with words, a blocking question beside one, one finding with
// send_back and one without, one reply to the final list; no slot left empty, the record's gate green at each step.
func TestShippedStoryWalk(t *testing.T) {
	t.Parallel()
	s := fixture(t, "")
	repository(t, s.Project)
	rec, _ := begin(t, s, "--flow", "story")
	w := &walker{t: t, s: s, rec: rec}
	for _, name := range []string{"out/shot.png", "out/run.log", "out/bug.md", "out/case.md", "out/test_a.py"} {
		write(t, s, name, name)
	}

	// sources: the question the step cannot settle alone stands beside the stop
	w.next()
	write(t, s, rec.Rel+"/evidence/q.md", "Which total is right?")
	testpkg.Ok(say(t, s, "ask", "--task", rec.ID, "--blocks", "the total", "--file", filepath.Join(rec.Dir, "evidence", "q.md")))(t)
	w.owes("nothing is recorded in sources")
	w.add(draft("sources", recOf("what", "the ticket", "where", "QA-1", "read", "opened")),
		draft("understanding", recOf("text", "a member cancels a booking")),
		draft("requirements", recOf("text", "a cancelled booking leaves the list", "sources", []any{"SRC-1"})))
	w.next() // the gate, then the stop
	testpkg.Ok(say(t, s, "said", "--task", rec.ID, "--question", "1", "--file", wordsFile(t, "the shown one")))(t)
	w.stop(2, func() { w.add(draft("requirements", recOf("text", "the member is told", "sources", []any{"SRC-1"}))) })

	// plan, handed with the repeat
	testpkg.Ok(say(t, s, "said", "--task", rec.ID, "--question", "3", "--file", wordsFile(t, "thanks")))(t) // after the gate: takes no consent back
	_, brief := w.next()                                                                                    // the planner is at work, so they reach it before its gate
	holdsAll(t, brief, []string{"The person said this while this step was at work, to question 3"})
	w.owes("have no check")
	w.add(draft("targets", recOf("name", "the cancel", "weight", "main")), draft("requirements", recOf("text", "the seat is free again", "sources", []any{"SRC-1"})),
		draft("checks", recOf("requirements", []any{"REQ-1", "REQ-2", "REQ-3"}, "what", "cancel a booking", "then", []any{"it leaves the list"}, "proves", []any{"REQ-1, REQ-2, REQ-3"}, "level", "e2e", "mode", "auto", "mode_why", ".")))
	for _, doc := range []string{"requirements", "cases", "autotests", "bugs", "questions", "report"} {
		w.add(draft("delivery", recOf("doc", doc, "why", "the project keeps none")))
	}
	w.next() // the gate, then the second reading
	w.owes("this reading was not closed")
	w.add(draft("findings", recOf("text", "Plan changed: a check was added", "closes", "the ticket")))
	out, _ := w.next() // the stop: neither what the second reader changed is shown nor what they agreed to at the first
	holdsAll(t, out, []string{"A second reader who did not write the plan", "REQ-3; ", "assumptions: nothing recorded"}, "Plan changed: a check", "REQ-1; ", "REQ-2; ")
	holdsAll(t, out, []string{"autotests proposed: 0"})
	_, brief = w.stop(4, func() { w.add(draft("assumptions", recOf("text", "one member at a time", "why", "no word"))) })
	holdsAll(t, brief, []string{"You are the tester of one story"})

	// testing, a reply to each part but the last
	for p := 1; p < 4; p++ {
		w.reply("--page", strconv.Itoa(p))
		w.next()
	}
	w.owes("have no result")
	w.add(draft("runs", recOf("command", "run the tests", "output", "out/run.log", "ended", "finished", "stand", "local", "build", "1.0")),
		draft("evidence", recOf("files", []any{"out/shot.png"}, "shows", "the list after the cancel", "run", "RUN-1")),
		draft("tests", recOf("name", "test_cancel", "files", []any{"out/test_a.py"}, "origin", "new")),
		draft("links", recOf("expected", "CHK-1.1", "test", "TST-1", "assert", "out/test_a.py:3")),
		draft("results", recOf("expected", "CHK-1.1", "result", "failed", "run", "RUN-1", "evidence", []any{"EVD-1"})),
		draft("cases", recOf("checks", []any{"CHK-1"}, "path", "out/case.md")),
		draft("bugs", recOf("title", "it stays", "file", "out/bug.md", "rests_on", []any{"REQ-1"}, "severity", "major", "proof", []any{"EVD-1"})),
		draft("reds", recOf("expected", "CHK-1.1", "cause", "product", "bugs", []any{"BUG-1"})),
		draft("findings", recOf("about", []any{"TGT-1"}, "looks", 1.0, "text", "looked")))
	w.next()

	// the two checkers, the first in two parts
	w.reply("--checker", "1", "--page", "1")
	w.next()
	w.owes("nothing is recorded in findings")
	w.add(draft("findings", recOf("about", []any{"TGT-1"}, "looks", 1.0, "text", "walked it")))
	w.next()
	w.owes("this reading was not closed")
	w.add(draft("findings", recOf("text", "the test checks too little", "send_back", "assert the message too")),
		draft("findings", recOf("text", "a remark", "closes", "the ticket and the test")))

	// the return, then the report
	fresh := "Give this brief file to a subagent with a fresh context"
	out, brief = w.next()
	holdsAll(t, out+brief, []string{fresh, "assert the message too", "What the check sent back"}, "a remark")
	w.owes("came back and is not answered")
	w.add(draft("findings", recOf("text", "asserted it", "answers", []any{"FND-4"})))
	out, brief = w.next() // the gate, then the critic reads the mend
	holdsAll(t, out+brief, []string{fresh, "## Your second reading", "- FND-4: assert the message too; answered in FND-6: asserted it"})
	w.owes("this reading was not closed")
	w.add(draft("findings", recOf("text", "closed: the assert is there", "about", []any{"FND-4"}, "closes", "the test")))
	_, brief = w.next() // REQ-3 came after the list of question 3, the first one shown once corrected (part B 5.3)
	holdsAll(t, brief, []string{"1 of 3 (REQ-3), counted from the list of question 3, the stop after sources and understanding; one that was only reworded"})
	save := func(more string) {
		write(t, s, rec.Rel+"/save.json", `{"answer":"out/case.md","verdict":{"word":"not ready","why":"BUG-1"},"defects":[{"title":"it stays","severity":"major","file":"out/bug.md"}],"knowledge":[],"path":[],"tests":[]`+more+`}`)
	}
	write(t, s, rec.Rel+"/save.json", `{"answer":"out/case.md","defects":[{"title":"it stays","severity":"major","file":"out/bug.md"}],"knowledge":[],"path":[]}`)
	w.owes("verdict")
	save(`,"questions_open":[{"title":"which total","text":"Which total is right?","waits_for":"your word"}]`)
	out, _ = w.next()
	holdsAll(t, out, []string{"said --task " + rec.ID + " --question 6 "})

	// the reply to the final list goes to the tester, then to the report
	testpkg.Ok(say(t, s, "said", "--task", rec.ID, "--question", "6", "--file", wordsFile(t, "1 the shown one")))(t)
	out, brief = w.next()
	holdsAll(t, out+brief, []string{fresh, "take the answers in. You may be new to this work", "1 the shown one"})
	w.add(draft("findings", recOf("text", "nothing changes")))
	out, brief = w.next()
	holdsAll(t, out+brief, []string{fresh, "This story was closed with a report once"})
	var open strings.Builder
	testpkg.Must(t, StoryOpen(s, rec.ID, &open)) // what the gate would hold against the old save.json
	holdsAll(t, open.String(), []string{"has no `answers`"}, "nothing is open")
	save(`,"questions_open":[],"answers":[{"question":"1","effect":"nothing","checked":"the list"}]`)
	w.next()

	want := []string{"story_sources", "waiting", "story_sources", "gate story_sources",
		"story_plan", "gate story_plan",
		"story_plan_check", "waiting", "story_plan_check", "gate story_plan_check",
		"story_test", "story_test p2", "story_test p3", "story_test p4", "gate story_test",
		"story_check 1", "story_check 1 p2", "gate story_check", "story_check 2", "gate story_check",
		"story_test p4", "gate story_test", "story_check 2", "gate story_check", "story_report", "waiting",
		"story_test p4", "gate story_test", "story_report", "gate story_report", "done"}
	var got []string
	for _, r := range testpkg.Ok(readRows(s, rec))(t) {
		switch kind := kindOf(r); kind {
		case "waiting", "done":
			got = append(got, kind)
		case "gate":
			got = append(got, fmt.Sprintf("gate %s", r["stage"]))
		case "stage_start":
			step := str(r["stage"])
			if k := num(r, "group"); k > 0 {
				step += " " + strconv.Itoa(k)
			}
			if p := num(r, "page"); p > 1 {
				step += " p" + strconv.Itoa(p)
			}
			got = append(got, step)
		}
	}
	// a gate's own return hands the step again: the walk asks for it above, so it is no row of the road
	if got = slices.Compact(got); !slices.Equal(got, want) {
		t.Errorf("road:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// each return was asked for by owes above: none more, and no step left on a debt
	if rs := testpkg.Ok(readRows(s, rec))(t); count(rs, "gate_return") != w.owed || count(rs, "debt") != 0 {
		t.Errorf("returns %d, asked for %d, debts %d", count(rs, "gate_return"), w.owed, count(rs, "debt"))
	}
	t.Logf("record: %d bytes", len(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "record.yaml")))(t)))
}

func recOf(pairs ...any) rec {
	out := rec{}
	for i := 0; i < len(pairs); i += 2 {
		out[pairs[i].(string)] = pairs[i+1]
	}
	return out
}

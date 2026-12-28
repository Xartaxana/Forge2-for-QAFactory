// card: L-698CWD

package free

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/knowledge"
	"factory/tools/opened"
	story "factory/tools/record"
	"factory/tools/testpkg"
)

// stopWorld is a request at a step of the invented flow `tale`, which stops after it, with the step's text of the stop.
func stopWorld(t *testing.T, mode string) (*runner, Record, *strings.Builder) {
	t.Helper()
	s, _ := host(t, "happy")
	addRows(t, s, []string{gather}, []string{stopTexts})
	rec := staged(t, s, mode, Row{"kind": "stage_start", "stage": "tale_gather", "group": 0, "attempt": 1, "brief": "b.md", "replies": map[string]any{}})
	out := &strings.Builder{}
	r := testpkg.Ok(newRunner(s, rec))(t)
	r.out = out
	return r, rec, out
}

func requirement(text string) story.Draft {
	return draft("requirements", map[string]any{"text": text, "sources": "SRC-1"})
}

func source(what string) story.Draft {
	return draft("sources", map[string]any{"what": what, "where": "T-1", "read": "api"})
}

// stopped calls openStop and reads what it left: the number of questions and the last one.
func stopped(t *testing.T, r *runner) (int, Q) {
	t.Helper()
	testpkg.Must(t, r.openStop(testpkg.Ok(freeTable(r.s))(t)[5], []string{"a gap"}))
	qs := testpkg.Ok(questionsOf(r.s, r.rec, nil))(t)
	return len(qs), qs[len(qs)-1]
}

func holdsAll(t *testing.T, text string, has []string, lacks ...string) {
	t.Helper()
	for _, want := range has {
		if !strings.Contains(text, want) {
			t.Errorf("lacks %q:\n%s", want, text)
		}
	}
	for _, not := range lacks {
		if strings.Contains(text, not) {
			t.Errorf("holds %q:\n%s", not, text)
		}
	}
}

// Expected from: part A section 5 and A3's test lines; seams S13 (consent holds for the version the person saw).
func TestStopHoldsForWhatWasSeen(t *testing.T) {
	t.Parallel()
	r, rec, _ := stopWorld(t, "live")
	s := r.s
	testpkg.Must(t, story.Init(s, rec.ID))
	tell(t, r, planner, source("ticket"), requirement("a total"))
	pending := func() (out []int) {
		qs := testpkg.Ok(questionsOf(s, rec, nil))(t)
		_, pend := partition(qs, testpkg.Ok(readRows(s, rec))(t), "tale_gather")
		for _, q := range pend {
			out = append(out, q.N)
		}
		return out
	}
	again := func(want int, when string) Q {
		t.Helper()
		n, q := stopped(t, r)
		if n != want {
			t.Fatalf("%s: %d questions, want %d:\n%s", when, n, want, q.Text)
		}
		return q
	}
	q := again(1, "first")
	holdsAll(t, q.Text, []string{"sources\nSRC-1; ", "REQ-1; sources: SRC-1; text: a total", "\nassumptions: nothing recorded", "open: a gap", rec.Rel + "/record.yaml"}, "Changed")
	again(1, "open")

	saidQ(t, s, rec, 1, "add the tax")
	if !slices.Equal(pending(), []int{1}) {
		t.Errorf("words do not go back: %v", pending())
	}
	again(1, "words not handed on")
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "stage_start", "stage": "tale_gather", "brief": "b.md", "answer": []int{1}, "replies": map[string]any{"1": 1}}))
	holdsAll(t, saidQ(t, s, rec, 1, "for firms alone"), []string{"when the step ends, words go to it"}, "unless") // said while the step works on the first words
	if !slices.Equal(pending(), []int{1}) {
		t.Errorf("later words do not go back: %v", pending())
	}
	again(1, "later words not handed on")
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "stage_start", "stage": "tale_gather", "brief": "b.md", "answer": []int{1}, "replies": map[string]any{"1": 2}}))
	testpkg.Ok(story.Revise(s, rec.ID, planner, []story.Change{{ID: "REQ-1", Fields: map[string]any{"text": "a total with tax"}}}))(t)
	q = again(2, "words handed on")
	holdsAll(t, q.Text, []string{"Changed since you last looked:\nrequirements\nREQ-2; ", "The rest stands."}, "\nSRC-1; ", "assumptions")
	if _, err := say(t, s, "said", "--task", rec.ID, "--question", "1", "--file", wordsFile(t, "yes")); err == nil || !strings.Contains(err.Error(), "asked again as question 2") {
		t.Errorf("words to a replaced stop: %v", err)
	}

	saidQ(t, s, rec, 2, " Go_on.\n")
	if log, _, err := opened.Read(s); err != nil || len(log) != 0 || len(pending()) != 0 {
		t.Errorf("go_on: log %v %v, pending %v", log, err, pending())
	}
	closed := "the stop after tale_gather; what it showed: questions/2.json"
	qs := testpkg.Ok(questionsOf(s, rec, nil))(t)
	holdsAll(t, askedText(s, qs, testpkg.Ok(readRows(s, rec))(t)), []string{closed, "reply used: ### reply 1\noption: go_on", "add the tax"}, "REQ-2; ")
	holdsAll(t, testpkg.Ok(r.partAnswer(qs[1]))(t), []string{closed}, "REQ-2; ")
	tell(t, r, planner, draft("sources", map[string]any{"what": "their answer", "where": "question 1", "read": "."}))
	again(2, "passed, their answer alone")
	testpkg.Ok(story.Revise(s, rec.ID, planner, []story.Change{{ID: "SRC-1", Fields: map[string]any{"read": "page"}}}))(t)
	holdsAll(t, again(3, "a shown source reworded").Text, []string{"SRC-3; "}, "REQ-2; ")
	saidQ(t, s, rec, 3, "go_on")
	tell(t, r, planner, requirement("a receipt"))
	holdsAll(t, again(4, "a row added").Text, []string{"REQ-3; "}, "REQ-2; ")
	saidQ(t, s, rec, 4, "go_on")
	end(t, r, "REQ-3")
	holdsAll(t, again(5, "a row ended").Text, []string{"REQ-3; ended: not needed"}, "\nrequirements")
	saidQ(t, s, rec, 5, "go_on")
	again(5, "the end of a row is said once")

	tell(t, r, planner, draft("sources", map[string]any{"what": "a page read after they agreed; left out: the refund", "where": "question bank of the wiki, page 3", "read": "api"}))
	holdsAll(t, again(6, "a source they never saw").Text, []string{"left out: the refund"}, "REQ-2; ")
	saidQ(t, s, rec, 6, "go_on")

	saidQ(t, s, rec, 6, "wait, no") // go_on then words goes back
	if !slices.Equal(pending(), []int{6}) {
		t.Errorf("words after go_on: %v", pending())
	}
	saidQ(t, s, rec, 6, "go_on") // and words then go_on passes: the last reply decides
	if len(pending()) != 0 {
		t.Errorf("go_on after words: %v", pending())
	}
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "gate", "stage": "tale_gather"}))
	holdsAll(t, saidQ(t, s, rec, 6, "too late"), []string{"every brief from the next on carries these words"})
	holdsAll(t, askedText(s, testpkg.Ok(questionsOf(s, rec, nil))(t), testpkg.Ok(readRows(s, rec))(t)), []string{"not taken in: ### reply 4\ntoo late"}, "waiting for their stage")
	if _, err := say(t, s, "said", "--task", rec.ID, "--question", "6", "--file", wordsFile(t, "option: go_on")); err == nil || !strings.Contains(err.Error(), "begin with `option: `") {
		t.Errorf("words posing as consent: %v", err)
	}
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "stage_start", "stage": "tale_gather", "brief": "c.md", "answer": []int{6}, "replies": map[string]any{"6": 4}}))
	tell(t, r, planner, requirement("a second pass"))
	again(7, "the step was handed again after its gate")
	saidQ(t, s, rec, 7, "not yet")
	holdsAll(t, askedText(s, testpkg.Ok(questionsOf(s, rec, nil))(t), testpkg.Ok(readRows(s, rec))(t)), []string{"waiting for their stage: ### reply 1\nnot yet"})
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "waiting", "stage": "tale_gather", "open": []int{7}})) // and given back at the open stop
	if err := r.hand(testpkg.Ok(freeTable(s))(t)[5], 0, 1, "again", true); !errors.Is(err, errHanded) || !strings.HasSuffix(strings.Join(kinds(testpkg.Ok(readRows(s, rec))(t)), " "), "waiting resumed stage_start") {
		t.Errorf("a step is at work while the request waits: %v", err)
	}
}

// Expected from: part A section 5 (modes; the step's own questions stand beside the stop) and A3's test lines.
func TestStopAsAQuestion(t *testing.T) {
	t.Parallel()
	for mode, want := range map[string]string{"comparison": "carried", "live": "waiting"} {
		r, rec, out := stopWorld(t, mode)
		st := testpkg.Ok(freeTable(r.s))(t)[5]
		testpkg.Must(t, story.Init(r.s, rec.ID))
		file := filepath.Join(rec.Dir, "q.md")
		testpkg.Must(t, os.WriteFile(file, []byte("Which tax?"), 0o600))
		testpkg.Ok(say(t, r.s, "ask", "--task", rec.ID, "--blocks", "the total", "--file", file))(t)
		stopped(t, r)
		err := r.asked(st, 0, false)
		rs := testpkg.Ok(readRows(r.s, rec))(t)
		at := lastKind(rs, want)
		switch {
		case mode == "live" && (!errors.Is(err, errHanded) || count(rs, "waiting") != 1 || !holds(rs[at], "open", 1) || !holds(rs[at], "open", 2)):
			t.Errorf("live: %v %v", err, rs)
		case mode != "live" && (err != nil || count(rs, "waiting") != 0 || count(rs, "carried") != 2 || num(rs[at], "n") != 2 || out.Len() != 0):
			t.Errorf("comparison: %v %v %q", err, kinds(rs), out)
		}
		if mode != "live" { // consent to a carried stop is kept as said, and asks nothing again
			testpkg.Ok(say(t, r.s, "said", "--task", rec.ID, "--question", "2", "--option", "go_on"))(t)
		}
		if n, _ := stopped(t, r); n != 2 {
			t.Errorf("%s: a second stop beside an %s one", mode, want)
		}
	}
}

// Expected from: the other vendor's reading of the whole story, part 1 finding 4: words added to an answer while the step
// works on it go to the step once more, and once they were handed on nothing goes round again.
func TestLaterWordsReachTheirStep(t *testing.T) {
	t.Parallel()
	r, rec, _ := stopWorld(t, "live")
	file := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(file, []byte("Is it a fault?"), 0o600))
	testpkg.Ok(say(t, r.s, "ask", "--task", rec.ID, "--blocks", "the total", "--file", file))(t)
	for i, words := range []string{"yes", "for guests alone"} {
		saidQ(t, r.s, rec, 1, words)
		for _, want := range []int{1, 0} {
			rs := testpkg.Ok(readRows(r.s, rec))(t)
			if _, pend := partition(testpkg.Ok(questionsOf(r.s, rec, rs))(t), rs, "tale_gather"); len(pend) != want {
				t.Errorf("%q: %d wait for the step, want %d", words, len(pend), want)
			}
			testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "stage_start", "stage": "tale_gather", "brief": "b.md", "answer": []int{1}, "replies": map[string]any{"1": i + 1}}))
		}
	}
}

// Expected from: the critic's re-review of the story's fixes, findings 1 and 6: what `said` promises words added to an answer
// after the asking step's gate is what then happens to them.
func TestWordsToAPassedStep(t *testing.T) {
	t.Parallel()
	gate := Row{"kind": "gate", "stage": "free_plan", "group": 0}
	for _, c := range []struct {
		after []Row
		want  string
	}{
		{[]Row{gate}, "the step that asked is passed"},
		{[]Row{gate, {"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "stop"}}}, "--choice retry hands it to the stage"},
		{[]Row{gate, {"kind": "dead_end", "stage": "free_plan", "ceiling": []string{"stages"}, "question": "Go on?"}}, "after go_on the next brief carries these words"},
		{[]Row{{"kind": "carried", "n": 1, "stage": "free_plan", "why": "w"}}, "the step that asked is passed"},
	} {
		s, _ := host(t, "happy")
		rec := staged(t, s, "live", Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1, "brief": "b.md", "replies": map[string]any{}})
		testpkg.Ok(writeQuestion(s, rec, Row{"stage": "free_plan"}, "x", "Which tax?", nil))(t)
		for _, row := range c.after {
			testpkg.Must(t, appendRow(s, rec, row))
		}
		holdsAll(t, saidQ(t, s, rec, 1, "for guests alone"), []string{c.want})
	}
}

// Expected from: the same re-review, finding 2: the second stop leaves out what they agreed to at the first, by consent that
// stood when the work went past it: not one taken back before the gate, and one given to a carried stop counts.
func TestSecondStopLeavesOutWhatTheyAgreedTo(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		say     func(r *runner, rec Record)
		repeats bool
	}{
		"taken back, asked again, carried": {func(r *runner, rec Record) {
			saidQ(t, r.s, rec, 1, "go_on")
			saidQ(t, r.s, rec, 1, "wait, no")
			testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "stage_start", "stage": "tale_gather", "brief": "b.md", "answer": []int{1}, "replies": map[string]any{"1": 2}}))
			n, _ := stopped(t, r)
			testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "carried", "n": n, "stage": "tale_gather", "why": "w"}))
		}, true},
		"carried, then agreed": {func(r *runner, rec Record) {
			testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "carried", "n": 1, "stage": "tale_gather", "why": "w"}))
			testpkg.Ok(say(t, r.s, "said", "--task", rec.ID, "--question", "1", "--option", "go_on"))(t)
		}, false},
		"carried, no word": {func(r *runner, rec Record) {
			testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "carried", "n": 1, "stage": "tale_gather", "why": "w"}))
		}, true},
	} {
		r, rec, _ := stopWorld(t, "live")
		testpkg.Must(t, story.Init(r.s, rec.ID))
		tell(t, r, planner, source("ticket"), requirement("a total"))
		stopped(t, r)
		c.say(r, rec)
		own, agreed := looks(testpkg.Ok(questionsOf(r.s, rec, nil))(t), "story_plan_check")
		lines, _, err := r.stopShown(testpkg.Ok(story.Load(r.s, rec.ID))(t), []string{"requirements"}, own, agreed)
		if got := strings.Contains(strings.Join(lines, "\n"), "REQ-1; "); err != nil || got != c.repeats {
			t.Errorf("%s: repeats %v, want %v: %q %v", name, got, c.repeats, lines, err)
		}
	}
}

// Expected from: part A A7 (fork F1): their answer lifts the stop of that step alone; no other source or value is taken.
func TestStopLiftedByTheirWord(t *testing.T) {
	t.Parallel()
	for _, step := range []string{"story_plan_check", "tale_gather"} {
		r, rec, out := stopWorld(t, "live")
		testpkg.Must(t, story.Init(r.s, rec.ID))
		keys := filepath.Join(r.s.Package, "data", "knowledge-keys.yaml")
		table := strings.Replace(string(testpkg.Ok(os.ReadFile(keys))(t)), `"story_plan_check"`, `"story_plan_check","tale_gather"`, 1)
		testpkg.Must(t, os.WriteFile(keys, []byte(table), 0o600))
		file := filepath.Join(rec.Dir, "q.md")
		testpkg.Must(t, os.WriteFile(file, []byte("Stop each time?"), 0o600))
		testpkg.Ok(say(t, r.s, "ask", "--task", rec.ID, "--blocks", "the total", "--file", file))(t)
		saidQ(t, r.s, rec, 1, "never stop")
		set := func(value, source string) error {
			_, _, err := knowledge.Set(r.s, "stops."+step, value, source, "project")
			return err
		}
		answer := "answer:" + rec.ID + "/1"
		if other, value := set("lifted", "page:wiki"), set("off", answer); other == nil || value == nil || !strings.Contains(value.Error(), "lifted") {
			t.Fatal(other, value)
		}
		testpkg.Must(t, set("lifted", answer))
		stopped(t, r)
		rs := testpkg.Ok(readRows(r.s, rec))(t)
		at, lifted := lastKind(rs, "carried"), step == "tale_gather"
		if lifted != (at >= 0 && rs[at]["why"] == "lifted by the person's standing word") || lifted != strings.Contains(out.String(), "questions/2.json") {
			t.Errorf("%s lifted: %v, print %q", step, kinds(rs), out)
		}
		if lifted { // cut after the stop was written and before it was carried
			log := filepath.Join(rec.Dir, "stages.jsonl")
			whole := string(testpkg.Ok(os.ReadFile(log))(t))
			testpkg.Must(t, os.WriteFile(log, []byte(whole[:strings.LastIndex(strings.TrimSpace(whole), "\n")+1]), 0o600))
			testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "waiting", "stage": step, "open": []int{2}})) // or they were asked already
			stopped(t, r)
			if n, q := stopped(t, r); n != 2 || !q.open() || !slices.Equal(kinds(testpkg.Ok(readRows(r.s, rec))(t))[2:], []string{"waiting", "carried", "resumed"}) {
				t.Errorf("a cut leaves the lifted stop open: %d %v", n, q)
			}
			holdsAll(t, saidQ(t, r.s, rec, 2, "and this"), []string{"every brief from the next on carries these words"})
		}
		testpkg.Must(t, os.WriteFile(filepath.Join(r.s.Work, "knowledge.yaml"), []byte("{"), 0o600))
		if knowledge.StopLifted(r.s, step) {
			t.Error("a store that cannot be read lifts the stop")
		}
	}
}

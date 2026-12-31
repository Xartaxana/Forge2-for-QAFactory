// card: L-698CWD

package free

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/knowledge"
	"factory/tools/local"
	story "factory/tools/record"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// addRows puts a flow of invented word behind the free rows of the world's table, and its texts in front of the assignments.
func addRows(t *testing.T, s local.Store, stages, texts []string) {
	t.Helper()
	change := func(file string, edit func(string) string) {
		path := filepath.Join(s.Package, "data", file+".yaml")
		testpkg.Must(t, os.WriteFile(path, []byte(edit(string(testpkg.Ok(os.ReadFile(path))(t)))), 0o600))
	}
	change("free-stages", func(text string) string {
		i, j := strings.Index(text, ",\n    {\"id\":\"story_"), strings.Index(text, "\n  ],\n  \"ceilings\"") // the tale stands in place of the shipped story
		text = strings.Replace(text[:i]+text[j:], `"flows": ["story"]`, `"flows": ["tale"]`, 1)
		return strings.Replace(text, "\n  ],\n  \"ceilings\"", ",\n"+strings.Join(stages, ",\n")+"\n  ],\n  \"ceilings\"", 1)
	})
	change("assignments", func(text string) string {
		text = strings.NewReplacer(`"kind": "part_stop"`, `"kind": "shipped_stop"`, `"kind": "part_check_return"`, `"kind": "shipped_return"`).Replace(text) // the tale's own stand in their place
		return strings.Replace(text, `"rows": [`, `"rows": [`+"\n"+strings.Join(texts, ",")+",", 1)
	})
}

// The flow's first row and the texts of its stop; stopWorld of stop_test.go takes them too.
const (
	gather    = `{"id":"tale_gather","label":"gathering","runs_on":["tale"],"exit":"T4","core":[{"moment":"tale_start","pages":["report"]}],"stop":["sources","requirements","assumptions"]}`
	stopTexts = `{"kind":"part_stop","stage":null,"text":"any step","lines":["Changed since you last looked:","The rest stands."]},{"kind":"part_stop","stage":"tale_gather","text":"%(shown)s\nopen: %(problems)s\nwhole: %(record)s\nprint cut: %(task)s; answer: --task %(task_id)s"}`
)

var tail = []string{
	`{"id":"tale_build","label":"building","runs_on":["tale"],"exit":"T4","core":[{"moment":"tale_plan","pages":["levels"]},{"moment":"tale_more","pages":["bug"]}]}`,
	`{"id":"tale_check","label":"checking","runs_on":["tale"],"exit":"T4","checkers":[{"id":"tale_tester","label":"the second tester","core":[{"moment":"tale_look","pages":["deep-look"]}]},{"id":"tale_critic","label":"the critic","core":[{"moment":"tale_weigh","pages":["manual-pass"]},{"moment":"tale_again","pages":["regression"]}]}]}`,
	`{"id":"tale_report","label":"reporting","runs_on":["tale"],"exit":"T4","core":[{"moment":"tale_end","pages":["exploration"]}]}`,
}

// flowWorld is a git project with a package that holds the flow `tale`, whose first row is `first`.
func flowWorld(t *testing.T, first string) local.Store {
	t.Helper()
	s, _ := host(t, "happy")
	texts := []string{stopTexts, `{"kind":"part_said_header","stage":"tale_report","text":"### Checker %(id)s after %(pg)s\n\n"}`}
	for _, id := range []string{"tale_gather", "tale_build", "tale_tester", "tale_critic", "tale_report"} {
		texts = append(texts, `{"kind":"performer","stage":"`+id+`","text":"I am `+id+`\n%(request)s %(task)s %(task_id)s %(language)s %(minutes)s\n%(knowledge)s\n%(form)s\n%(said)s\n%(targets)s\n%(runs)s%(need)s\n%(core)s"}`)
	}
	for _, m := range []string{"tale_more", "tale_again"} {
		texts = append(texts, `{"kind":"moment","stage":"`+m+`","text":"## Part %(n)s of %(of)s\n%(pages)s\n%(task)s %(id)s %(task_id)s"}`)
	}
	addRows(t, s, append([]string{first}, tail...), texts)
	repository(t, s.Project)
	return s
}

// told is a started tale whose stand-in worker has written its one record file, valid for every step.
func told(t *testing.T, s local.Store) Record {
	t.Helper()
	rec, _ := begin(t, s, "--flow", "tale")
	write(t, s, "out/a.png", "a")
	write(t, s, "out/answer.md", "a")
	write(t, s, rec.Rel+"/save.json", string(testpkg.Ok(os.ReadFile("testdata/gates/ok/rec/save.json"))(t)))
	return rec
}

// nextBrief runs `next` and returns its print and the brief in flight.
func nextBrief(t *testing.T, s local.Store, rec Record) (out, brief string) {
	t.Helper()
	out, err := say(t, s, "next", "--task", rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	rs := testpkg.Ok(readRows(s, rec))(t)
	if at := lastKind(rs, "stage_start"); at >= 0 {
		brief = string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, str(rs[at]["brief"]))))(t))
	}
	return out, brief
}

// road is the rows that show where a request went.
func road(rs []Row) (out []string) {
	for _, r := range rs {
		switch kindOf(r) {
		case "stage_start":
			out = append(out, fmt.Sprintf("%s/%d p%d/%d %s", r["stage"], num(r, "group"), num(r, "page"), num(r, "of"), str(r["moment"])))
		case "gate":
			out = append(out, "gate "+str(r["stage"]))
		case "waiting", "done":
			out = append(out, kindOf(r))
		}
	}
	return out
}

// Expected from: part A sections 1, 3, 4 and 5 and A2's test lines: a flow of four rows, one with two checkers, a stop and
// steps of two parts, walked from `start --flow` to `done`; the reply to a last part is not asked for.
func TestFlowWalkFromStartToDone(t *testing.T) {
	t.Parallel()
	s := flowWorld(t, gather)
	rec := told(t, s)
	pageFile := func(pg string) string { return "`" + rec.Rel + "/pages/" + pg + ".md`" }
	refused := func(args ...string) {
		t.Helper()
		refusedWith(t, s, []string{"factory free said --task " + rec.ID + " " + strings.Join(args, " ")}, "next", "--task", rec.ID)
	}
	answer := func(args ...string) {
		t.Helper()
		testpkg.Ok(say(t, s, append([]string{"said", "--task", rec.ID, "--file", wordsFile(t, "did it")}, args...)...))(t)
	}

	_, brief := nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"I am tale_gather\n", "check the login page", "### Page report\n"})
	out, _ := nextBrief(t, s, rec) // the gate, then the stop
	holdsAll(t, out, []string{"sources: nothing recorded", "--task " + rec.ID})
	testpkg.Ok(say(t, s, "said", "--task", rec.ID, "--question", "1", "--option", "go_on"))(t)

	out, brief = nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"I am tale_build", "### Page levels\n", "## Runs\n"}, "### Page bug")
	holdsAll(t, out, []string{"said --task " + rec.ID + " --page 1 "})
	holdsAll(t, testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t), []string{"(part 1 of 2)"})
	refused("--page", "1")
	refusedWith(t, s, []string{"page 0 is no part of this step"}, "said", "--task", rec.ID, "--page", "0", "--file", wordsFile(t, "x"))
	early := []string{"was not handed out yet", "factory free status --task " + rec.ID}
	refusedWith(t, s, early, "said", "--task", rec.ID, "--page", "2", "--file", wordsFile(t, "x"))
	answer("--page", "1")
	_, brief = nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"## Part 2 of 2\n### Page bug\n", "did it", pageFile("levels")}, "### Page levels")

	out, brief = nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"I am tale_tester\n", "### Page deep-look\n"})
	holdsAll(t, out, nil, "Before that")
	refusedWith(t, s, early, "said", "--task", rec.ID, "--checker", "2", "--page", "1", "--file", wordsFile(t, "x"))
	_, brief = nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"I am tale_critic\n", "### Page manual-pass\n"})
	refused("--checker", "2", "--page", "1")
	answer("--checker", "2", "--page", "1")
	_, brief = nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"## Part 2 of 2\n### Page regression\n", pageFile("manual-pass")}, "### Page manual-pass")

	_, brief = nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"I am tale_report", "### Page exploration\n"})
	out, _ = nextBrief(t, s, rec)
	want := []string{"tale_gather/0 p1/1 tale_start", "waiting", "gate tale_gather",
		"tale_build/0 p1/2 tale_plan", "tale_build/0 p2/2 tale_more", "gate tale_build",
		"tale_check/1 p1/1 tale_look", "gate tale_check", "tale_check/2 p1/2 tale_weigh", "tale_check/2 p2/2 tale_again", "gate tale_check",
		"tale_report/0 p1/1 tale_end", "gate tale_report", "done"}
	if got := road(testpkg.Ok(readRows(s, rec))(t)); !slices.Equal(got, want) {
		t.Errorf("road:\n%s\nwant:\n%s\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"), out)
	}
}

// refusedWith fails unless the command is refused with every one of the words.
func refusedWith(t *testing.T, s local.Store, words []string, args ...string) {
	t.Helper()
	_, err := say(t, s, args...)
	if err == nil {
		t.Fatalf("%v accepted", args)
	}
	holdsAll(t, err.Error(), words)
}

// Expected from: part A sections 2 to 5, 7 and 9 and A2's test lines; the sentence at each row names its own.
func TestFlowRefusalsAndCuts(t *testing.T) {
	t.Parallel()
	asking := strings.Replace(gather, `"stop":["sources","requirements","assumptions"]`, `"asks":["filled:findings"]`, 1)
	for name, c := range map[string]struct {
		first string
		run   func(*testing.T, local.Store)
	}{
		// section 3: each refusal of the start names its door and leaves nothing behind
		"start refused": {gather, func(t *testing.T, s local.Store) {
			file := wordsFile(t, "check the cart")
			refusedWith(t, s, []string{"factory free start --onboard"}, "start", "--request-file", file, "--flow", "tale")
			refusedWith(t, s, []string{`--flow "saga" is no flow`, "known: tale", "without --flow"}, "start", "--request-file", file, "--flow", "saga")
			refusedWith(t, s, []string{"--flow goes without --onboard"}, "start", "--request-file", file, "--flow", "tale", "--onboard")
			if got, err := os.ReadDir(filepath.Join(s.Work, "free")); len(got) != 0 {
				t.Error(got, err)
			}
		}},
		// F1: the free side of the shared table reaches its checker's last brief; `--page` alone is refused there as before
		"a free request beside the flow": {gather, func(t *testing.T, s local.Store) {
			rec := setup(t, s, "live")
			testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
			refusedWith(t, s, []string{"--checker <n> --page <p>"}, "said", "--task", rec.ID, "--page", "1", "--file", wordsFile(t, "x"))
			walk(t, s, rec)
			if rs := testpkg.Ok(readRows(s, rec))(t); kindOf(rs[len(rs)-1]) != "done" || count(rs, "gate") != 5 {
				t.Error(road(rs))
			}
		}},
		// section 9: a flow the table no longer has
		"a flow that is gone": {gather, func(t *testing.T, s local.Store) {
			rec := staged(t, s, "live")
			testpkg.Must(t, appendRow(s, rec, Row{"kind": "start", "mode": "live", "flow": "saga"}))
			refusedWith(t, s, []string{`started as "saga", which this version of the package does not have`, "--choice stop"}, "next", "--task", rec.ID)
			testpkg.Ok(say(t, s, "resume", "--task", rec.ID, "--choice", "stop"))(t)
		}},
		// sections 4 and 7: an unread record refuses before anything is written, and `stop` still ends the request, at the list too
		"a record unread": {gather, func(t *testing.T, s local.Store) {
			rec := told(t, s)
			nextBrief(t, s, rec)
			nextBrief(t, s, rec)
			testpkg.Ok(say(t, s, "said", "--task", rec.ID, "--question", "1", "--option", "go_on"))(t)
			before := testpkg.Ok(readRows(s, rec))(t)
			write(t, s, rec.Rel+"/record.yaml", "{}")
			doors := []string{"the story's record cannot be read", "factory record load --task " + rec.ID, "--choice stop"}
			refusedWith(t, s, doors, "next", "--task", rec.ID)
			refusedWith(t, s, doors, "said", "--task", rec.ID, "--page", "1", "--file", wordsFile(t, "x"))
			if rs := testpkg.Ok(readRows(s, rec))(t); len(rs) != len(before) {
				t.Error("written:", rs[len(before):])
			}
			testpkg.Must(t, appendRow(s, rec, Row{"kind": "waiting", "stage": "tale_gather", "list": true}))
			testpkg.Ok(say(t, s, "resume", "--task", rec.ID, "--choice", "stop"))(t)
			if rs := testpkg.Ok(readRows(s, rec))(t); lastState(rs) != "stopped" || count(rs, "resumed") != 0 {
				t.Error(road(rs), lastState(rs))
			}
		}},
		// section 1: the places of results are the record's `delivery`; an unread record names none, so everything is asked
		"delivery": {gather, func(t *testing.T, s local.Store) {
			write(t, s, "src/gone.png", "g") // there at the start, so its removal is a change
			rec := told(t, s)
			tell(t, &runner{s: s, rec: rec}, planner, draft("delivery", map[string]any{"doc": "cases", "path": "docs"}),
				draft("delivery", map[string]any{"doc": "bugs", "why": "a tracker"}))
			write(t, s, "docs/case.md", "x")
			write(t, s, "src/code.go", "x")
			row, err := rows.ReadAssignments(s.Package)
			testpkg.Must(t, err)
			question, _ := rows.FindAssignment(row, "changes_question", "")
			asked := func() (out []string) {
				left, _, _, _, err := exitChanges(s, rec, testpkg.Ok(readRows(s, rec))(t), question, "tale_gather")
				testpkg.Must(t, err)
				for _, c := range left {
					out = append(out, c.Rel)
				}
				slices.Sort(out)
				return out
			}
			if got := asked(); !slices.Equal(got, []string{"src/code.go"}) {
				t.Error("read:", got)
			}
			// spec 4.4: what the record names as evidence or as a run's output is the factory's own; a findings row names product code too
			for _, name := range []string{"src/shot.png", "src/run.log", "src/found.go"} {
				write(t, s, name, name)
			}
			tell(t, &runner{s: s, rec: rec}, teller, draft("runs", map[string]any{"command": "c", "output": "src/run.log", "ended": "finished", "stand": "s", "build": "b"}),
				draft("evidence", map[string]any{"files": []any{"src/shot.png", "src/gone.png"}, "shows": "s", "run": "RUN-1"}),
				draft("findings", map[string]any{"text": "seen", "files": []any{"src/found.go"}}))
			testpkg.Must(t, os.Remove(filepath.Join(s.Project, "src", "gone.png")))
			if got := asked(); !slices.Equal(got, []string{"src/code.go", "src/found.go", "src/gone.png"}) {
				t.Error("evidence:", got)
			}
			write(t, s, rec.Rel+"/record.yaml", "{}")
			if got := asked(); !slices.Equal(got, []string{"docs/case.md", "src/code.go", "src/found.go", "src/gone.png", "src/run.log", "src/shot.png"}) {
				t.Error("unread:", got)
			}
		}},
		// W-1028MOB: what the project knows of a stand reaches every step of a flow, a found row too; one of the project is as before
		"rows of a stand": {gather, func(t *testing.T, s local.Store) {
			readme(t, s)
			testpkg.Ok(knowledge.Add(s, knowledge.Entry{Text: "a plain finding", Source: "found:README.md", Scope: "project"}))(t)
			if _, _, err := knowledge.Set(s, "stand.name", "phone", "found:README.md", "project"); err != nil {
				t.Fatal(err)
			}
			testpkg.Ok(knowledge.Add(s, knowledge.Entry{Text: "the only device, screen 1080x2400", Source: "found:README.md", Scope: "stand:phone"}))(t)
			rec := told(t, s)
			r := testpkg.Ok(newRunner(s, rec))(t)
			for _, st := range r.table {
				k := min(1, len(st.Checkers))
				if got := testpkg.Ok(r.brief(st, k))(t); !strings.Contains(got, "(stand:phone) the only device, screen 1080x2400") || strings.Contains(got, "a plain finding") {
					t.Errorf("%s: %s", st.ID, got)
				}
			}
		}},
		// sections 4 and 9: an added page comes with the first part, once; a checker the step lacks is the first one; a page the index lacks is left out
		"added pages": {gather, func(t *testing.T, s local.Store) {
			rec := told(t, s)
			add := func(step string, checker float64, page string) story.Draft {
				f := map[string]any{"step": step, "page": page, "why": "."}
				if checker > 0 {
					f["checker"] = checker
				}
				return draft("added_pages", f)
			}
			tell(t, &runner{s: s, rec: rec}, planner, add("tale_build", 0, "bug"), add("tale_build", 0, "report"), add("tale_build", 0, "report"),
				add("tale_check", 2, "levels"), add("tale_check", 9, "stand"), add("tale_report", 0, "nope"))
			r := testpkg.Ok(newRunner(s, rec))(t)
			for at, want := range map[[2]int]string{{1, 0}: "levels report|bug", {2, 1}: "deep-look stand", {2, 2}: "manual-pass levels|regression", {3, 0}: "exploration"} {
				var got []string
				for _, p := range r.parts(r.table[at[0]], at[1]) {
					got = append(got, strings.Join(p.Pages, " "))
				}
				if strings.Join(got, "|") != want {
					t.Errorf("%v: %v, want %s", at, got, want)
				}
			}
		}},
		// section 5: an answer nobody had yet goes to the step before its form is judged and before the person is stopped
		"an answer before the stop": {strings.Replace(gather, `"stop":`, `"asks":["filled:findings"],"stop":`, 1), func(t *testing.T, s local.Store) {
			rec := told(t, s)
			nextBrief(t, s, rec)
			write(t, s, rec.Rel+"/evidence/q.md", "Which tax?")
			testpkg.Ok(say(t, s, "ask", "--task", rec.ID, "--blocks", "the total", "--file", filepath.Join(rec.Dir, "evidence/q.md")))(t)
			saidQ(t, s, rec, 1, "the local one")
			for range 3 {
				nextBrief(t, s, rec)
			}
			var got []string
			for _, r := range testpkg.Ok(readRows(s, rec))(t) {
				got = append(got, strings.TrimSpace(fmt.Sprint(kindOf(r), " ", cmp.Or(r["answer"], r["open"], any("")))))
			}
			if want := []string{"start", "stage_start", "stage_start [1]", "gate_return", "stage_start", "waiting [2]"}; !slices.Equal(got, want) {
				t.Error(got)
			}
		}},
		// section 5: the step's own blocking question and the stop park the step once; words go to the step, which is asked again
		"a question and words at a stop": {gather, func(t *testing.T, s local.Store) {
			rec := told(t, s)
			nextBrief(t, s, rec)
			write(t, s, rec.Rel+"/evidence/q.md", "Which tax?")
			testpkg.Ok(say(t, s, "ask", "--task", rec.ID, "--blocks", "the total", "--file", filepath.Join(rec.Dir, "evidence/q.md")))(t)
			nextBrief(t, s, rec)
			rs := testpkg.Ok(readRows(s, rec))(t)
			if at := lastKind(rs, "waiting"); count(rs, "waiting") != 1 || !holds(rs[at], "open", 1) || !holds(rs[at], "open", 2) {
				t.Fatal(rs)
			}
			saidQ(t, s, rec, 1, "the local one")
			saidQ(t, s, rec, 2, "add the tax")
			_, brief := nextBrief(t, s, rec)
			holdsAll(t, brief, []string{"add the tax", "the local one", "`" + rec.Rel + "/pages/report.md`"}, "### Page report")
			tell(t, &runner{s: s, rec: rec}, story.Writer{Step: "story_plan"}, source("their words"), requirement("a tax"))
			// the corrected list is printed and the next step handed in the same call: nobody is waited for (the owner's word, 29.12.2026)
			out, brief := nextBrief(t, s, rec)
			holdsAll(t, out, []string{"question 3\n", "worked on once more", "a tax"})
			holdsAll(t, brief, []string{"I am tale_build"})
			rs = testpkg.Ok(readRows(s, rec))(t)
			if at := lastKind(rs, "carried"); count(rs, "waiting") != 1 || at < 0 || rs[at]["why"] != shownOn || strings.Count(out, "worked on once more") != 1 {
				t.Error(road(rs), out)
			}
		}},
		// section 4, the gate: a row's asks come back with its form, and `load --open` prints each line once
		"a row that asks the record": {asking, func(t *testing.T, s local.Store) {
			rec := told(t, s)
			nextBrief(t, s, rec)
			var open strings.Builder
			testpkg.Must(t, StoryOpen(s, rec.ID, &open))
			_, brief := nextBrief(t, s, rec)
			const lacks = "nothing is recorded in findings"
			if strings.Count(open.String(), lacks) != 1 || strings.Count(brief, lacks) != 1 {
				t.Error(open.String(), brief)
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c.run(t, flowWorld(t, c.first))
		})
	}
}

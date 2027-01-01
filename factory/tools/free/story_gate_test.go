// card: L-698CWD

package free

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/local"
	story "factory/tools/record"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

type rec = map[string]any

// tale is a route of invented word over the steps the record's schema names.
var tale = []rows.FreeStage{
	{ID: "story_sources", Flow: "tale"}, {ID: "story_plan", Flow: "tale"}, {ID: "story_test", Flow: "tale"},
	{ID: "story_check", Flow: "tale", FlowKeys: rows.FlowKeys{Checkers: []rows.Checker{{}, {}}}},
}

var (
	planner  = story.Writer{Step: "story_plan"}
	teller   = story.Writer{Step: "story_test"}
	checking = story.Writer{Step: "story_check", Checker: 1}
)

// telling is a story with SRC-1, REQ-1, CHK-1 of one expected result by an unfamiliar mode and CHK-2 done by hand.
func telling(t *testing.T) *runner {
	t.Helper()
	project := t.TempDir()
	work := filepath.Join(project, ".light-factory")
	testpkg.Must(t, os.Mkdir(work, 0o700))
	s := local.Store{Package: pkgRoot, Project: project, Work: work, Redact: func(raw string) string { return raw }}
	r := &runner{s: s, rec: testpkg.Ok(place(s, "r-1"))(t), table: tale, index: []string{"p1"}}
	testpkg.Must(t, story.Init(s, "r-1"))
	write(t, s, "full.log", "all")
	check := func(mode string) story.Draft {
		return draft("checks", rec{"requirements": "REQ-1", "what": "add", "then": "sum", "level": "wide", "mode": mode, "mode_why": "."})
	}
	tell(t, r, planner, draft("sources", rec{"what": "ticket", "where": "T-1", "read": "api"}),
		draft("requirements", rec{"text": "a total", "sources": "SRC-1"}), check("automated"), check("manual"))
	return r
}

// taleStep is a step of the tale whose row names one ask.
func taleStep(step, ask string) rows.FreeStage {
	return rows.FreeStage{ID: step, Flow: "tale", FlowKeys: rows.FlowKeys{Asks: []string{ask}}}
}

func draft(section string, fields rec) story.Draft {
	return story.Draft{Section: section, Fields: fields}
}

func tell(t *testing.T, r *runner, w story.Writer, batch ...story.Draft) {
	t.Helper()
	testpkg.Ok(story.Add(r.s, r.rec.ID, w, batch))(t)
}

func end(t *testing.T, r *runner, id string) {
	t.Helper()
	_, _, err := story.Stale(r.s, r.rec.ID, planner, []string{id}, "not\nneeded")
	testpkg.Must(t, err)
}

func delivery(t *testing.T, r *runner, places map[string]string) {
	t.Helper()
	for _, doc := range []string{"requirements", "cases", "autotests", "bugs", "questions", "report"} {
		fields := rec{"doc": doc, "why": "."}
		if path := places[doc]; path != "" {
			fields = rec{"doc": doc, "path": path}
		}
		tell(t, r, planner, draft("delivery", fields))
	}
}

// defects writes save.json with one defect of full.log an id.
func defects(t *testing.T, r *runner, ids ...string) {
	t.Helper()
	var out []string
	for _, id := range ids {
		out = append(out, `{"id":"`+id+`","title":"t","file":"full.log"}`)
	}
	write(t, r.s, ".light-factory/free/r-1/save.json", `{"defects":[`+strings.Join(out, ",")+`]}`)
}

// twoBugs records two bugs of one file and the defects with these ids.
func twoBugs(ids ...string) func(*testing.T, *runner) {
	return func(t *testing.T, r *runner) {
		bug := draft("bugs", rec{"title": "t", "file": "full.log", "rests_on": "REQ-1", "severity": "low", "proof": "CHK-1"})
		tell(t, r, teller, bug, bug)
		delivery(t, r, nil)
		defects(t, r, ids...)
	}
}

// expected from: part B section 7, the table of asks and their texts, and section 8 (a reason is any words; an unfamiliar mode
// asks a link). Each row: what the ask says, then nothing once it is put right the way that text names.
func TestStoryAsks(t *testing.T) {
	outside := filepath.ToSlash(filepath.Join(t.TempDir(), "reqs.md"))
	testpkg.Must(t, os.WriteFile(outside, []byte("x"), 0o600))
	for _, c := range []struct {
		ask, step string
		checker   int
		before    func(*testing.T, *runner)
		want      []string
		after     func(*testing.T, *runner)
	}{
		{"filled:findings", "story_check", 1, nil,
			[]string{"nothing is recorded in findings; add rows, or one row with none and why (factory record add)"},
			func(t *testing.T, r *runner) {
				tell(t, r, checking, story.Draft{Section: "findings", None: "."})
			}},
		{"closed", "story_check", 1, func(t *testing.T, r *runner) {
			tell(t, r, checking, draft("findings", rec{"text": "cut after this"}))
			tell(t, r, story.Writer{Step: "story_check", Checker: 2}, draft("findings", rec{"text": "another's end", "closes": "all"}))
		}, []string{"this reading was not closed"},
			func(t *testing.T, r *runner) {
				tell(t, r, checking, draft("findings", rec{"text": "nothing more", "closes": "the ticket"}))
			}},
		// part E, E3: the row that closed the reading was revised and closes nothing now
		{"closed", "story_check", 1, func(t *testing.T, r *runner) {
			tell(t, r, checking, draft("findings", rec{"text": "end", "closes": "all"}))
			testpkg.Ok(story.Revise(r.s, "r-1", checking, []story.Change{{ID: "FND-1", Fields: rec{"closes": nil}}}))(t)
		}, []string{"this reading was not closed"},
			func(t *testing.T, r *runner) {
				tell(t, r, checking, draft("findings", rec{"text": "nothing more", "closes": "the ticket"}))
			}},
		{"targets", "story_plan", 0, nil,
			[]string{"needs `targets`: the parts of the request's scope in this product, at least one of them main; put it right in the targets rows"},
			func(t *testing.T, r *runner) {
				tell(t, r, planner, draft("targets", rec{"name": "cart", "weight": "main"}))
			}},
		{"requirements", "story_plan", 0, func(t *testing.T, r *runner) {
			tell(t, r, planner, draft("requirements", rec{"text": "a tax", "sources": "SRC-1"}))
			testpkg.Ok(story.Revise(r.s, "r-1", planner, []story.Change{{ID: "REQ-1", Fields: rec{"text": "a sum"}}}))(t) // its checks follow
		}, []string{"REQ-2 have no check: add a check, or a checks row with not_checked",
			"CHK-1 names REQ-1, which REQ-3 says in other words, CHK-2 names REQ-1, which REQ-3 says in other words: hold each"},
			func(t *testing.T, r *runner) {
				tell(t, r, planner, draft("checks", rec{"requirements": "REQ-2", "not_checked": "."}))
				testpkg.Ok(story.Revise(r.s, "r-1", planner, []story.Change{{ID: "CHK-1", Fields: rec{"requirements": "REQ-3"}},
					{ID: "CHK-2", Fields: rec{"requirements": "REQ-3"}}, {ID: "REQ-3", Fields: rec{"sources": "SRC-1"}}}))(t) // the same words ask nothing
			}},
		{"added_pages", "story_plan", 0, func(t *testing.T, r *runner) {
			tell(t, r, planner, draft("added_pages", rec{"step": "story_check", "page": "p1", "why": "."}),
				draft("added_pages", rec{"step": "story_plan", "page": "p1", "why": "."}),
				draft("added_pages", rec{"step": "story_test", "checker": 1.0, "page": "p1", "why": "."}),
				draft("added_pages", rec{"step": "story_test", "page": "p9", "why": "."}))
		}, []string{"ADP-1: checker is missing or unknown: story_check has 2 checkers, ADP-2: 'story_plan' is no later step of this route, " +
			"ADP-3: checker is missing or unknown: story_test has 0 checkers, ADP-4: page 'p9' is not in the index; " +
			"correct it with factory record revise, or end it with factory record stale"},
			func(t *testing.T, r *runner) {
				for _, id := range []string{"ADP-1", "ADP-2", "ADP-3", "ADP-4"} {
					end(t, r, id)
				}
			}},
		{"delivery", "story_plan", 0, nil,
			[]string{"delivery names no place for requirements, cases, autotests, bugs, questions, report: add doc with path, or with why there is none"},
			func(t *testing.T, r *runner) { delivery(t, r, nil) }},
		{"results", "story_test", 0, nil,
			[]string{"CHK-1.1, CHK-2.1 have no result: name them in a results row, or as not run with why"},
			func(t *testing.T, r *runner) {
				tell(t, r, teller, draft("results", rec{"expected": []any{"CHK-1.1", "CHK-2.1"}, "result": "not run", "why": "."}))
			}},
		{"links", "story_test", 0, nil,
			[]string{"CHK-1.1 has no link: name its test and assert, or why no test proves it"},
			func(t *testing.T, r *runner) {
				tell(t, r, teller, draft("links", rec{"expected": "CHK-1.1", "why": "."}))
			}},
		{"cases", "story_test", 0, nil,
			[]string{"CHK-1, CHK-2 stands in no case: name its file, or why it needs none"},
			func(t *testing.T, r *runner) {
				tell(t, r, teller, draft("cases", rec{"checks": []any{"CHK-1", "CHK-2"}, "why": "."}))
			}},
		{"reds", "story_test", 0, func(t *testing.T, r *runner) {
			tell(t, r, teller, draft("evidence", rec{"files": "full.log", "shows": "x", "stand": "s", "build": "b"}),
				draft("results", rec{"expected": "CHK-1.1", "result": "failed", "evidence": "EVD-1"}))
		}, []string{"CHK-1.1 failed and no reds row names it: say the cause, and the bug or why it is none"},
			func(t *testing.T, r *runner) {
				tell(t, r, teller, draft("reds", rec{"expected": "CHK-1.1", "cause": "test", "why": "."}))
			}},
		{"account", "story_test", 0, func(t *testing.T, r *runner) {
			tell(t, r, planner, draft("targets", rec{"name": "cart", "weight": "main"}))
		}, []string{"no account of 'cart'", "; add a findings row whose about names the target, with looks or not_looked"},
			func(t *testing.T, r *runner) {
				tell(t, r, teller, draft("findings", rec{"about": "TGT-1", "looks": 1.0}))
			}},
		{"account", "story_test", 0, nil, []string{"; add the targets rows first"}, func(t *testing.T, r *runner) {
			tell(t, r, teller, draft("targets", rec{"name": "cart", "weight": "main"}), draft("findings", rec{"about": "TGT-1", "not_looked": "."}))
		}},
		{"answers", "story_test", 0, func(t *testing.T, r *runner) {
			tell(t, r, checking, draft("findings", rec{"text": "x", "send_back": "redo"}))
			tell(t, r, teller, draft("targets", rec{"name": "cart", "weight": "main"}), draft("findings", rec{"about": "TGT-1", "looks": 1.0, "answers": "FND-1"})) // names it and says nothing of it
		}, []string{"FND-1 came back and is not answered: say what was done, or why nothing, in a findings row with answers and text"},
			func(t *testing.T, r *runner) {
				tell(t, r, teller, draft("findings", rec{"text": "done", "answers": "FND-1"}))
			}},
		// The checker's finding names the ended row too, and is not the tester's to change.
		{"refs", "story_test", 0, func(t *testing.T, r *runner) {
			tell(t, r, checking, draft("findings", rec{"about": "REQ-1", "text": "x"}))
			end(t, r, "REQ-1")
		}, []string{"CHK-1 names REQ-1, CHK-2 names REQ-1, which was ended: revise it, or end it too"},
			func(t *testing.T, r *runner) { end(t, r, "CHK-1"); end(t, r, "CHK-2") }},
		{"verdict", "story_report", 0, nil, []string{"save.json` is missing: the request asks to test the product"},
			func(t *testing.T, r *runner) {
				write(t, r.s, ".light-factory/free/r-1/save.json", `{"verdict":{"word":"ready","why":"."}}`)
			}},
		{"six_results", "story_report", 0, func(t *testing.T, r *runner) {
			testpkg.Must(t, os.Mkdir(filepath.Join(r.s.Project, "empty"), 0o700))
			write(t, r.s, "tests/a/one_test", "x")
			tell(t, r, teller, draft("bugs", rec{"title": "t", "file": "full.log", "rests_on": "REQ-1", "severity": "low", "proof": "CHK-1"}))
			delivery(t, r, map[string]string{"requirements": outside, "cases": "empty", "autotests": "tests", "report": "out.md"})
		}, []string{"DEL-2 (cases: empty), DEL-6 (report: out.md) holds no file here: write it, or revise the row: path null, and in why where it is kept or why there is none",
			"BUG-1 (full.log) is not in defects: add it to `defects` of save.json"},
			func(t *testing.T, r *runner) {
				write(t, r.s, "empty/case.md", "x")
				testpkg.Ok(story.Revise(r.s, "r-1", planner, []story.Change{{ID: "DEL-6", Fields: rec{"path": nil, "why": "in a tracker"}}}))(t)
				write(t, r.s, ".light-factory/free/r-1/save.json", `{"defects":[{"file":"./full.log"}]}`)
			}},
		// part B 5.1 and 5.2: two defects of one shared file over one bug row; the report step adds the row itself
		{"six_results", "story_report", 0, func(t *testing.T, r *runner) {
			tell(t, r, teller, draft("bugs", rec{"title": "t", "file": "full.log", "rests_on": "REQ-1", "severity": "low", "proof": "CHK-1"}))
			delivery(t, r, nil)
			write(t, r.s, ".light-factory/free/r-1/save.json", `{"defects":[{"title":"first","file":"full.log"},{"title":"second","file":"./full.log"}]}`)
		}, []string{"'second' (./full.log) is in defects of save.json and has no row of its own in bugs: add it with factory record add (bugs: title, file, rests_on, severity, proof; and a reds row when an expected result failed for it), or take it out of defects when a row there already says it"},
			func(t *testing.T, r *runner) {
				tell(t, r, story.Writer{Step: "story_report"}, draft("bugs", rec{"title": "u", "file": "full.log", "rests_on": "REQ-1", "severity": "low", "proof": "CHK-1"}))
			}},
		// part E, E6: two bugs of one file, the defects saying which by id; then one id that names both, then a tracker's keys
		{"six_results", "story_report", 0, twoBugs("BUG-1", "BUG-1"),
			[]string{"BUG-2 (full.log) is not in defects: add it to `defects` of save.json, or name it in the id of the defect that says it too"},
			func(t *testing.T, r *runner) { defects(t, r, "BUG-1, BUG-2", "BUG-1") }},
		{"six_results", "story_report", 0, twoBugs("BUG-1", "BUG-1"), []string{"BUG-2 (full.log) is not in defects"},
			func(t *testing.T, r *runner) { defects(t, r, "AB-7", "AB-8") }},
		// two bugs, each with a file of its own, are joined by the id of one defect too
		{"six_results", "story_report", 0, func(t *testing.T, r *runner) {
			write(t, r.s, "other.log", "all")
			for _, file := range []string{"full.log", "other.log"} {
				tell(t, r, teller, draft("bugs", rec{"title": "t", "file": file, "rests_on": "REQ-1", "severity": "low", "proof": "CHK-1"}))
			}
			delivery(t, r, nil)
			defects(t, r, "BUG-1")
		}, []string{"BUG-2 (other.log) is not in defects"}, func(t *testing.T, r *runner) { defects(t, r, "BUG-1, BUG-2") }},
		// the review of release 2.0.0: two defects whose ids are swapped lead the reader of each to the other bug's file
		{"six_results", "story_report", 0, func(t *testing.T, r *runner) {
			write(t, r.s, "other.log", "all")
			for _, file := range []string{"full.log", "other.log"} {
				tell(t, r, teller, draft("bugs", rec{"title": "t", "file": file, "rests_on": "REQ-1", "severity": "low", "proof": "CHK-1"}))
			}
			delivery(t, r, nil)
			write(t, r.s, ".light-factory/free/r-1/save.json", `{"defects":[{"id":"BUG-2","title":"a","file":"full.log"},{"id":"BUG-1","title":"b","file":"other.log"}]}`)
		}, []string{"'a' (full.log), 'b' (other.log) is in defects of save.json"}, func(t *testing.T, r *runner) {
			write(t, r.s, ".light-factory/free/r-1/save.json", `{"defects":[{"id":"BUG-2","title":"a","file":"other.log"},{"id":"BUG-1","title":"b","file":"full.log"}]}`)
		}},
	} {
		t.Run(c.ask, func(t *testing.T) {
			r := telling(t)
			if c.before != nil {
				c.before(t, r)
			}
			asked := func() []string { return testpkg.Ok(r.storyAsks(taleStep(c.step, c.ask), c.checker))(t) }
			got := asked()
			for _, want := range c.want {
				if !has(got, want) {
					t.Fatalf("want %q in %q", want, got)
				}
			}
			c.after(t, r)
			if got = asked(); len(got) != 0 {
				t.Fatalf("still %q", got)
			}
		})
	}
}

// expected from: part B sections 7 and 9 (every ask has a function; an unknown ask and an unread record are errors) and section 6
// (who writes: the step in flight; `nothing is open; end your step`).
func TestStoryStep(t *testing.T) {
	r := telling(t)
	for _, name := range strings.Fields("filled:sources closed targets requirements added_pages delivery results links cases reds account answers refs verdict six_results") {
		if _, err := r.storyAsks(taleStep("story_test", name), 0); err != nil {
			t.Error(err)
		}
	}
	// A step with checkers asks each his own; one with no targets above him can put nothing right, so he is not held.
	tell(t, r, checking, draft("findings", rec{"text": "the first checker's own"}))
	st := rows.FreeStage{ID: "story_check", FlowKeys: rows.FlowKeys{Checkers: []rows.Checker{{Asks: []string{"account"}}, {Asks: []string{"filled:findings"}}}}}
	if one, two := testpkg.Ok(r.storyAsks(st, 1))(t), testpkg.Ok(r.storyAsks(st, 2))(t); len(one) != 0 || len(two) != 1 {
		t.Error(one, two)
	}
	if _, err := r.storyAsks(st, 3); err == nil || !strings.Contains(err.Error(), "no checker 3") {
		t.Error(err)
	}
	for _, name := range []string{"reasons", "filled", "filled:sorces", "targets:sources"} {
		if _, err := r.storyAsks(taleStep("story_test", name), 0); err == nil || !strings.Contains(err.Error(), "'"+name+"'") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := StepOf(r.s, "r-1"); err == nil || !strings.Contains(err.Error(), "factory free next --task r-1") {
		t.Fatal(err)
	}
	// A free step stands in for a story step until the story's rows land: the form of its exit, then nothing.
	s, _ := host(t, "happy")
	held := setup(t, s, "live")
	testpkg.Must(t, story.Init(s, held.ID))
	testpkg.Must(t, appendRow(s, held, Row{"kind": "stage_start", "stage": "free_final", "group": 0}))
	if w, err := StepOf(s, held.ID); err != nil || w != (story.Writer{Step: "free_final"}) {
		t.Fatal(w, err)
	}
	open := func() string {
		var out strings.Builder
		testpkg.Must(t, StoryOpen(s, held.ID, &out))
		return out.String()
	}
	if got := open(); !strings.Contains(got, "save.json` is missing") {
		t.Fatal(got)
	}
	write(t, s, held.Rel+"/save.json", `{"answer":"final message","path":[]}`)
	if got := open(); got != "nothing is open; end your step\n" {
		t.Fatal(got)
	}
	testpkg.Must(t, appendRow(s, held, Row{"kind": "done"}))
	if _, err := StepOf(s, held.ID); err == nil || !strings.Contains(err.Error(), "has ended") {
		t.Fatal(err)
	}
	write(t, r.s, ".light-factory/free/r-1/record.yaml", "{}")
	if _, err := r.storyAsks(tale[0], 0); err == nil || !strings.Contains(err.Error(), "restore it") {
		t.Fatal(err)
	}
}

// expected from: the story rework's spec, C5.2 and edges E10, E14: a blocked result is given back unless a failed one
// stands behind it; a loop has none, and the walk ends.
func TestBlockedGate(t *testing.T) {
	r := telling(t)
	tell(t, r, planner, draft("checks", rec{"requirements": "REQ-1", "what": "walk", "then": []any{"a", "b", "c", "d"}, "level": "wide", "mode": "auto", "mode_why": "."}))
	tell(t, r, teller, draft("evidence", rec{"files": "full.log", "shows": "x", "stand": "s", "build": "b"}))
	say := func(expected, word, by string) {
		t.Helper()
		fields := rec{"expected": expected, "result": word, "evidence": "EVD-1"}
		if by != "" {
			fields["blocked_by"] = by
		}
		tell(t, r, teller, draft("results", fields))
	}
	asked := func(want ...string) {
		t.Helper()
		got := testpkg.Ok(r.storyAsks(taleStep("story_test", "results"), 0))(t)
		out := strings.Join(got, "\n")
		stuck := ""
		if _, line, ok := strings.Cut(out, "with why\n"); ok {
			stuck, _, _ = strings.Cut(line, " is blocked")
		}
		if strings.Join(want, ", ") != stuck {
			t.Fatalf("want %q given back, got %q", want, out)
		}
	}
	say("CHK-3.1", "blocked", "CHK-3.2") // RES-1: behind a blocked one with a failed one behind it
	say("CHK-3.2", "blocked", "CHK-3.3")
	say("CHK-3.3", "failed", "")         // RES-3
	say("CHK-3.4", "blocked", "CHK-3.4") // RES-4: by itself
	asked("CHK-3.4")
	retell := func(id string, fields rec) {
		t.Helper()
		testpkg.Ok(story.Revise(r.s, "r-1", teller, []story.Change{{ID: id, Fields: fields}}))(t)
	}
	retell("RES-3", rec{"result": "passed"}) // the blocker passes
	asked("CHK-3.1", "CHK-3.2", "CHK-3.4")
	retell("RES-2", rec{"blocked_by": "CHK-3.1"}) // two by each other
	asked("CHK-3.1", "CHK-3.2", "CHK-3.4")
	retell("RES-6", rec{"result": "passed", "blocked_by": nil}) // the door: correct the row
	asked("CHK-3.1", "CHK-3.4")
}

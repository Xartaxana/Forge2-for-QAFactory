// card: L-698CWD

package free

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/local"
	storyrecord "factory/tools/record"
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
	planner  = storyrecord.Writer{Step: "story_plan"}
	teller   = storyrecord.Writer{Step: "story_test"}
	checking = storyrecord.Writer{Step: "story_check", Checker: 1}
)

// telling is a story with SRC-1, REQ-1, CHK-1 of one expected result by an unfamiliar mode and CHK-2 done by hand.
func telling(t *testing.T) *runner {
	t.Helper()
	project := t.TempDir()
	work := filepath.Join(project, ".light-factory")
	testpkg.Must(t, os.Mkdir(work, 0o700))
	s := local.Store{Package: pkgRoot, Project: project, Work: work, Redact: func(raw string) string { return raw }}
	r := &runner{s: s, rec: testpkg.Ok(place(s, "r-1"))(t), table: tale, index: []string{"p1"}}
	testpkg.Must(t, storyrecord.Init(s, "r-1"))
	write(t, s, "full.log", "all")
	check := func(mode string) storyrecord.Draft {
		return draft("checks", rec{"requirements": "REQ-1", "what": "add", "then": "sum", "level": "wide", "mode": mode})
	}
	tell(t, r, planner, draft("sources", rec{"what": "ticket", "where": "T-1", "read": "api"}),
		draft("requirements", rec{"text": "a total", "sources": "SRC-1"}), check("automated"), check("manual"))
	return r
}

func draft(section string, fields rec) storyrecord.Draft {
	return storyrecord.Draft{Section: section, Fields: fields}
}

func tell(t *testing.T, r *runner, w storyrecord.Writer, batch ...storyrecord.Draft) {
	t.Helper()
	_, err := storyrecord.Add(r.s, "r-1", w, batch)
	testpkg.Must(t, err)
}

func end(t *testing.T, r *runner, id string) {
	t.Helper()
	_, _, err := storyrecord.Stale(r.s, "r-1", planner, []string{id}, "gone")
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
				tell(t, r, checking, storyrecord.Draft{Section: "findings", None: "."})
			}},
		{"targets", "story_plan", 0, nil,
			[]string{"needs `targets`: the parts of the request's scope in this product, at least one of them main; put it right in the targets rows"},
			func(t *testing.T, r *runner) {
				tell(t, r, planner, draft("targets", rec{"name": "cart", "weight": "main"}))
			}},
		{"requirements", "story_plan", 0, func(t *testing.T, r *runner) {
			tell(t, r, planner, draft("requirements", rec{"text": "a tax", "sources": "SRC-1"}))
		}, []string{"REQ-2 have no check: add a check, or a checks row with not_checked"},
			func(t *testing.T, r *runner) {
				tell(t, r, planner, draft("checks", rec{"requirements": "REQ-2", "not_checked": "."}))
			}},
		{"added_pages", "story_plan", 0, func(t *testing.T, r *runner) {
			tell(t, r, planner, draft("added_pages", rec{"step": "story_check", "page": "p1", "why": "."}),
				draft("added_pages", rec{"step": "tale_end", "page": "p1", "why": "."}),
				draft("added_pages", rec{"step": "story_test", "checker": 1.0, "page": "p1", "why": "."}),
				draft("added_pages", rec{"step": "story_test", "page": "p9", "why": "."}))
		}, []string{"ADP-1: checker is missing or unknown: story_check has 2 checkers, ADP-2: 'tale_end' is no step of this route, " +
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
		}, []string{"target 'cart' of the plan has no entry", "; add a findings row whose about names the target, with looks or not_looked"},
			func(t *testing.T, r *runner) {
				tell(t, r, teller, draft("findings", rec{"about": "TGT-1", "looks": 1.0}))
			}},
		{"answers", "story_test", 0, func(t *testing.T, r *runner) {
			tell(t, r, checking, draft("findings", rec{"text": "x", "send_back": "redo"}))
		}, []string{"FND-1 came back and is not answered: say what was done, or why nothing, in a findings row with answers"},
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
		}, []string{"cases: empty, report: out.md is not there: write it, or say why there is none (delivery)",
			"BUG-1 (full.log) is not in defects: add it to `defects` of save.json"},
			func(t *testing.T, r *runner) {
				write(t, r.s, "empty/case.md", "x")
				write(t, r.s, "out.md", "x")
				write(t, r.s, ".light-factory/free/r-1/save.json", `{"defects":[{"file":"./full.log"}]}`)
			}},
	} {
		t.Run(c.ask, func(t *testing.T) {
			r := telling(t)
			if c.before != nil {
				c.before(t, r)
			}
			st := tale[0]
			st.ID = c.step
			asked := func() []string { return testpkg.Ok(r.storyAsks([]string{c.ask}, st, c.checker))(t) }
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
	for _, name := range strings.Fields("filled:sources targets requirements added_pages delivery results links cases reds account answers refs verdict six_results") {
		if _, err := r.storyAsks([]string{name}, tale[2], 0); err != nil {
			t.Error(err)
		}
	}
	for _, name := range []string{"reasons", "filled", "filled:sorces", "targets:sources"} {
		if _, err := r.storyAsks([]string{name}, tale[2], 0); err == nil || !strings.Contains(err.Error(), "'"+name+"'") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := StepOf(r.s, "r-1"); err == nil || !strings.Contains(err.Error(), "factory free next --task r-1") {
		t.Fatal(err)
	}
	// A free step stands in for a story step until the story's rows land: the form of its exit, then nothing.
	s, _ := host(t, "happy")
	held := setup(t, s, "live")
	testpkg.Must(t, storyrecord.Init(s, held.ID))
	testpkg.Must(t, appendRow(s, held, Row{"kind": "stage_start", "stage": "free_final", "group": 0}))
	if w, err := StepOf(s, held.ID); err != nil || w != (storyrecord.Writer{Step: "free_final"}) {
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
	write(t, s, held.Rel+"/record.yaml", "{}")
	if _, err := r.storyAsks(nil, tale[0], 0); err != nil {
		t.Fatal(err)
	}
	write(t, r.s, ".light-factory/free/r-1/record.yaml", "{}")
	if _, err := r.storyAsks(nil, tale[0], 0); err == nil || !strings.Contains(err.Error(), "restore it") {
		t.Fatal(err)
	}
}

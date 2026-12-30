// card: L-698CWD

package free

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	story "factory/tools/record"
	"factory/tools/testpkg"
)

// reword puts `with` for every `old` in a data file of the test's package and gives the file's path.
func reword(t *testing.T, s local.Store, file, old, with string) string {
	t.Helper()
	path := filepath.Join(s.Package, "data", file+".yaml")
	testpkg.Must(t, os.WriteFile(path, []byte(strings.ReplaceAll(string(testpkg.Ok(os.ReadFile(path))(t)), old, with)), 0o600))
	return path
}

// Expected from: part A section 6 and A4's test lines: the findings with `send_back` go to the step `back` names; the steps
// after the check follow. C-F3: the reply to the open list goes to that step too, and then the last step alone. The story
// fixes after the fifth pass, part B sections 3.1-3.4 and its N1 test lines: while a return is left the last checker reads the
// mend, at most `returns` times, and what nobody read is named to the report.
func TestCheckReturn(t *testing.T) {
	t.Parallel()
	const back, gate, sum, last = "story_test/0 p2/2 tale_more", "gate story_test", "tale_sum/0 p1/1 tale_add", "tale_report/0 p1/1 tale_end"
	const again, seen, summed = "story_check/2 p2/2 tale_again", "gate story_check", "gate tale_sum"
	words := []string{"Back from the check:", ": redo the sum\n", ": redo the tax\n"}
	two := []rec{{"text": "a", "send_back": "redo the sum"}, {"text": "b", "send_back": "redo\nthe tax"}, {"text": "c"}}
	critic := story.Writer{Step: "story_check", Checker: 2}
	brief := func(t *testing.T, s local.Store, rec Record) string {
		t.Helper()
		_, text := nextBrief(t, s, rec)
		return text
	}
	write2 := func(t *testing.T, s local.Store, rec Record, w story.Writer, rows ...rec) {
		t.Helper()
		for _, row := range rows {
			tell(t, &runner{s: s, rec: rec}, w, draft("findings", row))
		}
	}
	// mend takes the mend's brief and answers ids
	mend := func(t *testing.T, s local.Store, r Record, ids ...any) string {
		t.Helper()
		text := brief(t, s, r)
		write2(t, s, r, teller, rec{"text": "redone", "answers": ids, "about": ids})
		return text
	}
	// ends has rows end before the return and by the mend; old cuts `ended` out of the return's row, as a package before it wrote it
	ends := func(before, old bool) func(*testing.T, local.Store, Record, string) {
		return func(t *testing.T, s local.Store, r Record, _ string) {
			write(t, s, "full.log", "all")
			check := rec{"requirements": "REQ-1", "what": "add", "then": "sum", "level": "wide", "mode": "auto", "mode_why": "."}
			test := rec{"name": "sum", "files": "full.log", "origin": "new"}
			tell(t, &runner{s: s, rec: r}, teller, draft("sources", rec{"what": "ticket", "where": "T-1", "read": "api"}),
				draft("requirements", rec{"text": "a total", "sources": "SRC-1"}), draft("checks", check), draft("tests", test), draft("tests", test))
			drop := func(id, why string) {
				_, _, err := story.Stale(s, r.ID, teller, []string{id}, why)
				testpkg.Must(t, err)
			}
			if before {
				drop("TST-2", "gone before")
			}
			brief(t, s, r)
			drop("TST-1", "joined\nanother")
			drop("CHK-1", "asks nothing")
			write2(t, s, r, teller, rec{"text": "redone", "answers": []any{"FND-1", "FND-2"}})
			if old {
				path := filepath.Join(r.Dir, "stages.jsonl")
				cut := regexp.MustCompile(`"ended":\[[^\]]*\],`).ReplaceAll(testpkg.Ok(os.ReadFile(path))(t), nil)
				testpkg.Must(t, os.WriteFile(path, cut, 0o600))
				holdsAll(t, brief(t, s, r), []string{"## Your second reading"}, ", ended:")
			} else {
				holdsAll(t, brief(t, s, r), []string{"checks, ended: CHK-1 (asks nothing)", "tests, ended: TST-1 (joined another)"}, "TST-2")
			}
		}
	}
	// spoke has the second reading write rows of its own, and then the report names what counts as unread
	spoke := func(write func(*testing.T, local.Store, Record), unread []string, read ...string) func(*testing.T, local.Store, Record, string) {
		return func(t *testing.T, s local.Store, r Record, _ string) {
			mend(t, s, r, "FND-1", "FND-2")
			brief(t, s, r)
			write(t, s, r)
			brief(t, s, r)
			holdsAll(t, brief(t, s, r), unread, read...)
		}
	}
	noClosing := func(t *testing.T, s local.Store, r Record) {
		write2(t, s, r, critic, rec{"text": "half", "about": []any{"FND-1", "FND-2"}})
	}
	endedRow := func(t *testing.T, s local.Store, r Record) {
		write2(t, s, r, critic, rec{"text": "one", "about": []any{"FND-1"}}, rec{"text": "two", "about": []any{"FND-2"}, "closes": "all"})
		_, _, err := story.Stale(s, r.ID, critic, []string{"FND-5"}, "not so")
		if err != nil {
			t.Fatal(err)
		}
	}
	reported := []string{back, gate, again, seen, sum, summed, last}
	for name, c := range map[string]struct {
		sent    []rec
		to      string // the row `back` names
		returns string // of the check's row
		n       int    // check_return rows at the end
		run     func(t *testing.T, s local.Store, rec Record, assignments string)
		want    []string // the road past the check's gate
	}{
		"two go back once, a form return repeats them": {two, "story_test", `"returns":2,`, 1, func(t *testing.T, s local.Store, rec Record, _ string) {
			text := brief(t, s, rec)
			holdsAll(t, text, append(words, "Read once.", "`"+rec.Rel+"/pages/levels.md`"), "### Page levels", "FND-3")
			save := string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "save.json")))(t))
			write(t, s, rec.Rel+"/save.json", "{}")
			holdsAll(t, brief(t, s, rec), words)
			write(t, s, rec.Rel+"/save.json", save)
			holdsAll(t, brief(t, s, rec), []string{"## Your second reading", "- FND-1: redo the sum; no answer is recorded"}, words[0])
			brief(t, s, rec)
		}, []string{back, back, gate, again, seen, sum}},
		"a cut before the hand-out, a step of one part": {two, "tale_gather", `"returns":2,`, 1, func(t *testing.T, s local.Store, rec Record, assignments string) {
			whole := testpkg.Ok(os.ReadFile(assignments))(t)
			testpkg.Must(t, os.WriteFile(assignments, []byte(strings.Replace(string(whole), "part_check_return", "gone", 1)), 0o600))
			refusedWith(t, s, []string{"the part_check_return row needs its 2 lines"}, "next", "--task", rec.ID)
			testpkg.Must(t, os.WriteFile(assignments, whole, 0o600))
			out, text := nextBrief(t, s, rec)
			holdsAll(t, text, words)
			holdsAll(t, out, []string{"Give this brief file to a subagent with a fresh context"})
		}, []string{"tale_gather/0 p1/1 tale_start"}},
		"nothing goes back": {two[2:], "story_test", `"returns":2,`, 0, func(t *testing.T, s local.Store, rec Record, _ string) {
			holdsAll(t, brief(t, s, rec), nil, "## Your second reading")
		}, []string{sum}},
		"a reply to the open list": {two, "story_test", "", 1, func(t *testing.T, s local.Store, rec Record, _ string) {
			save := strings.TrimSuffix(strings.TrimSpace(string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "save.json")))(t))), "}")
			write(t, s, rec.Rel+"/save.json", save+`,"questions_open":["Which tax?"]}`)
			holdsAll(t, brief(t, s, rec), []string{"Nobody reads."})
			for range 3 {
				brief(t, s, rec)
			}
			saidQ(t, s, rec, 1, "the local one")
			holdsAll(t, brief(t, s, rec), []string{"I am tale_build", "the local one", "the tale's list"}, words[0])
			write(t, s, rec.Rel+"/save.json", save+`,"answers":[{"question":"1"}]}`)
			brief(t, s, rec)
			brief(t, s, rec)
		}, []string{back, gate, sum, summed, last, "waiting", back, gate, last, "gate tale_report", "done"}},
		"still wrong after the first mend": {two, "story_test", `"returns":2,`, 2, func(t *testing.T, s local.Store, r Record, _ string) {
			mend(t, s, r, "FND-1", "FND-2")
			holdsAll(t, brief(t, s, r), []string{"## Your second reading", "- FND-1: redo the sum; answered in FND-4: redone", "findings: FND-4"})
			write2(t, s, r, critic, rec{"text": "still wrong", "send_back": "still wrong", "about": []any{"FND-1"}}, rec{"text": "fine", "about": []any{"FND-2"}, "closes": "all"})
			holdsAll(t, mend(t, s, r, "FND-5"), []string{"Nobody reads.", "- FND-5: still wrong"}, "redo the sum")
			brief(t, s, r)
			holdsAll(t, brief(t, s, r), []string{"- FND-5: still wrong; answered in FND-7: redone", "findings: FND-7", "no number: the person agreed to no list"}, "- FND-1:", "- FND-2:")
		}, []string{back, gate, again, seen, back, gate, sum, summed, last}},
		"a reading cut": {two, "story_test", `"returns":2,`, 1, func(t *testing.T, s local.Store, r Record, _ string) {
			reword(t, s, "free-stages", `"label":"the critic",`, `"label":"the critic","asks":["closed"],`)
			write2(t, s, r, critic, rec{"text": "end", "closes": "all"})
			mend(t, s, r, "FND-1", "FND-2")
			brief(t, s, r)
			write2(t, s, r, critic, rec{"text": "half", "about": []any{"FND-1"}})
			holdsAll(t, brief(t, s, r), []string{"this reading was not closed", "## Your second reading"})
			write2(t, s, r, critic, rec{"text": "end", "closes": "the rest"})
			brief(t, s, r)
		}, []string{back, gate, again, again, seen, sum}},
		"a ceiling at the second return": {two, "story_test", `"returns":2,`, 2, func(t *testing.T, s local.Store, r Record, _ string) {
			mend(t, s, r, "FND-1", "FND-2")
			brief(t, s, r)
			write2(t, s, r, critic, rec{"text": "still wrong", "send_back": "still wrong", "about": []any{"FND-1"}})
			used := len(kindRows(testpkg.Ok(readRows(s, r))(t), "stage_start"))
			reword(t, s, "free-stages", `"max":110`, fmt.Sprintf(`"max":%d`, used))
			brief(t, s, r)
			if rs := testpkg.Ok(readRows(s, r))(t); lastKind(rs, "dead_end") < lastKind(rs, "check_return") || count(rs, "check_return") != 2 {
				t.Error(kinds(rs))
			}
			testpkg.Ok(say(t, s, "resume", "--task", r.ID, "--choice", "go_on"))(t)
			holdsAll(t, brief(t, s, r), []string{"- FND-5: still wrong"})
		}, []string{back, gate, again, seen, back}},
		"an older package's return": {two, "story_test", `"returns":2,`, 1, func(t *testing.T, s local.Store, r Record, _ string) {
			mend(t, s, r, "FND-1", "FND-2")
			path := filepath.Join(r.Dir, "stages.jsonl")
			old := regexp.MustCompile(`"rows":\d+,`).ReplaceAll(testpkg.Ok(os.ReadFile(path))(t), nil)
			testpkg.Must(t, os.WriteFile(path, old, 0o600))
			brief(t, s, r)
			holdsAll(t, brief(t, s, r), []string{"- FND-1: redo the sum; answered in FND-4: redone", "- FND-2: redo the tax"}, "findings: FND-4")
		}, []string{back, gate, sum, summed, last}},
		"the reading asks": {two, "story_test", `"returns":2,`, 1, func(t *testing.T, s local.Store, r Record, _ string) {
			mend(t, s, r, "FND-1", "FND-2")
			brief(t, s, r)
			write(t, s, r.Rel+"/evidence/q.md", "Which total is right?")
			testpkg.Ok(say(t, s, "ask", "--task", r.ID, "--blocks", "the total", "--file", filepath.Join(r.Dir, "evidence", "q.md")))(t)
			brief(t, s, r)
			saidQ(t, s, r, 1, "the local one")
			holdsAll(t, brief(t, s, r), []string{"## Your second reading", "the local one"})
			write2(t, s, r, critic, rec{"text": "closed", "about": []any{"FND-1"}, "closes": "all"})
			brief(t, s, r)
			holdsAll(t, brief(t, s, r), []string{"- FND-2: redo the tax", "findings: FND-4"}, "- FND-1:")
		}, []string{back, gate, again, "waiting", again, seen, sum, summed, last}},
		"the repair ended rows":           {two, "story_test", `"returns":2,`, 1, ends(true, false), []string{back, gate, again}},
		"nothing was ended at the return": {two, "story_test", `"returns":2,`, 1, ends(false, false), []string{back, gate, again}},
		"a return with no ended":          {two, "story_test", `"returns":2,`, 1, ends(false, true), []string{back, gate, again}},
		"a reading with no closing row": {two, "story_test", `"returns":2,`, 1,
			spoke(noClosing, []string{"- FND-1: redo the sum", "- FND-2: redo the tax"}), reported},
		"the row that named it was ended": {two, "story_test", `"returns":2,`, 1,
			spoke(endedRow, []string{"- FND-1: redo the sum"}, "- FND-2:"), reported},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := flowWorld(t, strings.Replace(gather, `,"stop":["sources","requirements","assumptions"]`, "", 1))
			reword(t, s, "free-stages", `"id":"tale_check",`, `"id":"tale_check",`+c.returns+`"back":"`+c.to+`",`)
			assignments := reword(t, s, "assignments", `"rows": [`, `"rows": [{"kind":"performer","stage":"tale_sum","text":"I am tale_sum"},
{"kind":"part_check_return","stage":null,"text":"Back from the check:\n%(reader)s\n%(findings)s\n%(task)s %(task_id)s","lines":["Read once.","Nobody reads."]},
{"kind":"part_answer_list","stage":"tale_build","text":"the tale's list %(task)s"},`)
			reword(t, s, "free-stages", `{"id":"tale_report"`, `{"id":"tale_sum","label":"summing","runs_on":["tale"],"exit":"T4","core":[{"moment":"tale_add","pages":["stand"]}]},
{"id":"tale_report"`)
			// the record takes rows by the schema's step names, so the two steps that write it here bear them
			reword(t, s, "assignments", `"stage": "story_test"`, `"stage": "shipped_test"`) // the shipped rows of those names stand aside
			for _, file := range []string{"free-stages", "assignments"} {
				reword(t, s, file, `"tale_check"`, `"story_check"`)
				reword(t, s, file, `"tale_build"`, `"story_test"`)
			}
			rec := told(t, s)
			for _, part := range [][]string{nil, {"--page", "1"}, nil, nil, {"--checker", "2", "--page", "1"}} {
				nextBrief(t, s, rec)
				if part != nil {
					testpkg.Ok(say(t, s, append([]string{"said", "--task", rec.ID, "--file", wordsFile(t, "did it")}, part...)...))(t)
				}
			}
			nextBrief(t, s, rec)
			for _, sent := range c.sent {
				tell(t, &runner{s: s, rec: rec}, checking, draft("findings", sent))
			}
			c.run(t, s, rec, assignments)
			rs := testpkg.Ok(readRows(s, rec))(t)
			got := road(rs)
			got = got[slices.Index(got, again)+2:]
			files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "return", "*.json")))(t)
			if n := count(rs, "check_return"); !slices.Equal(got, c.want) || n != c.n || len(files) != n+count(rs, "gate_return") {
				t.Error(got, n, files)
			}
		})
	}
}

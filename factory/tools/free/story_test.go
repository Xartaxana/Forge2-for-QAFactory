// card: C4-1

package free

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	storyrecord "factory/tools/record"
	"factory/tools/testpkg"
)

// story is criticStory with no critic, so a test of the performers' road keeps its steps.
func story(t *testing.T) (s string, rec Record, r *runner) {
	t.Helper()
	s, rec, r = criticStory(t)
	for _, cell := range []string{"G3.C", "G4.C", "T4.C"} {
		swap(t, s, "stages.yaml", `"critic": "`+cell+`"`, `"critic": "none"`)
	}
	return s, rec, testpkg.Ok(newRunner(r.s, rec))(t)
}

// criticStory is a host world whose store may make a record, on the shipped cells.
func criticStory(t *testing.T) (s string, rec Record, r *runner) {
	t.Helper()
	w, _ := host(t, "happy")
	w.ApprovedDigest = strings.Repeat("a", 64)
	rec, _ = begin(t, w, "--flow", "story")
	return w.Package, rec, testpkg.Ok(newRunner(w, rec))(t)
}

// swap replaces old in a file of the package copy.
func swap(t *testing.T, pkg, file, old, with string) {
	t.Helper()
	p := filepath.Join(pkg, "data", file)
	b := string(testpkg.Ok(os.ReadFile(p))(t))
	if !strings.Contains(b, old) {
		t.Fatal("not in", file, old)
	}
	testpkg.Must(t, os.WriteFile(p, []byte(strings.ReplaceAll(b, old, with)), 0o600))
}

// Expected from: part S1, S1-3 and its three test lines; the dispatch's edges 1 to 5.
func TestStartFlow(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	s.ApprovedDigest = strings.Repeat("a", 64)
	file := wordsFile(t, "check the login page")
	if _, err := say(t, s, "start", "--request-file", file, "--flow", "story"); err == nil || !strings.Contains(err.Error(), "--onboard --request-file") {
		t.Fatal("no onboarding mark: the guard's door", err)
	}
	onboarded(t, s)
	for _, c := range [][]string{{"--flow", "nosuch"}, {"--flow", "story", "--onboard"}} {
		_, err := say(t, s, append([]string{"start", "--request-file", file}, c...)...)
		if err == nil || !strings.Contains(err.Error(), "--flow") || c[1] == "nosuch" && !strings.Contains(err.Error(), "the flows: story") {
			t.Errorf("%v: %v", c, err)
		}
	}
	if dirs := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "free", "r-*")))(t); len(dirs) != 0 {
		t.Fatal("a refused start wrote", dirs)
	}
	s.ApprovedDigest = "" // the record cannot be made
	if _, err := say(t, s, "start", "--request-file", file, "--flow", "story"); err == nil {
		t.Fatal("started without its record")
	}
	if out := testpkg.Ok(say(t, s, "status"))(t); strings.Contains(out, "r-") {
		t.Error("a failed start is listed:", out)
	}
	s.ApprovedDigest = strings.Repeat("a", 64)
	out := testpkg.Ok(say(t, s, "start", "--request-file", file, "--flow", "story", "--new"))(t)
	id := strings.Fields(out[strings.Index(out, "request r-"):])[1]
	rec := testpkg.Ok(lookup(s, id))(t)
	rs := testpkg.Ok(readRows(s, rec))(t)
	d := testpkg.Ok(storyrecord.Load(s, id))(t)
	if rs[0]["flow"] != "story" || d.Ticket == "" || d.Ticket != rs[0]["ticket"] || d.Route != "story" || d.Entry != "sources" {
		t.Errorf("start row %v, header %+v", rs[0], d)
	}
	testpkg.Ok(say(t, s, "next", "--task", id))(t)
	plain, _ := begin(t, s)
	if rows := testpkg.Ok(readRows(s, plain))(t); rows[0]["flow"] != nil || isFile(plain.Dir, "record.yaml") {
		t.Error("a free request names a flow or holds a record", rows[0])
	}
	// the flow left the package (edge 1): lists and starts go on, the runner refuses by name, stop works
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "stage_start", "stage": "plan", "brief": "b"}))
	p := filepath.Join(rec.Dir, rowsFile)
	gone := strings.Replace(string(testpkg.Ok(os.ReadFile(p))(t)), `"flow":"story"`, `"flow":"gone"`, 1)
	testpkg.Must(t, os.WriteFile(p, []byte(gone), 0o600))
	for _, c := range [][]string{{"status"}, {"status", "--task", id}, {"start", "--request-file", file}, {"start", "--request-file", file, "--new"}} {
		if _, err := say(t, s, c...); err != nil {
			t.Error("a flow the package lost:", c, err)
		}
	}
	if _, err := say(t, s, "next", "--task", id); err == nil || !strings.Contains(err.Error(), "--choice stop") {
		t.Error("next on a lost flow:", err)
	}
	if _, err := newRunner(s, rec); err == nil || !strings.Contains(err.Error(), "gone") || !strings.Contains(err.Error(), "--task "+id+" --choice stop") {
		t.Error("the runner of a lost flow:", err)
	}
	testpkg.Ok(say(t, s, "resume", "--task", id, "--choice", "stop"))(t)
}

// Expected from: seams Q25.
func TestStartRowExtra(t *testing.T) {
	t.Parallel()
	r := &runner{answers: []int{1}, bugs: []int{2}}
	extra := r.delivered()
	extra["seq"] = 3
	row := r.startRow(nil, leadStage{ID: "x"}, 0, 1, "b", false, extra)
	if row["seq"] != 3 || row["bug_answer"] == nil || row["answer"] == nil {
		t.Error(row)
	}
	defer func() {
		if recover() == nil {
			t.Error("a set key was overwritten")
		}
	}()
	r.startRow(nil, leadStage{ID: "x"}, 0, 1, "b", false, Row{"answer": 9})
}

// Expected from: part S1, S1-5's test lines; S1-4 (groups: a check with no check_group is `all`).
func TestStoryBriefs(t *testing.T) {
	t.Parallel()
	pkg, rec, r := story(t)
	add := func(stage string, section string, fields map[string]any) {
		t.Helper()
		testpkg.Ok(storyrecord.Add(r.s, rec.ID, stage, "", []storyrecord.Draft{{Section: section, Fields: fields}}))(t)
	}
	add("sources", "sources", map[string]any{"text": "the request"})
	add("sources", "requirements", map[string]any{"text": "a login works", "source": "SRC-1"})
	add("plan", "checks", map[string]any{"requirement": "REQ-1", "check_group": "login"})
	add("plan", "checks", map[string]any{"requirement": "REQ-1"})
	r.group = "login"
	briefs := map[string]string{}
	for _, st := range r.led {
		got, err := r.brief(st, btoi(st.GroupsMax > 0))
		if err != nil || strings.Contains(got, "%(") || strings.Contains(got, "--stage") || strings.Contains(got, "--group") {
			t.Fatalf("%s: %v\n%s", st.ID, err, got)
		}
		briefs[st.ID] = got
	}
	door := testpkg.Ok(r.door(nil, r.led[3], "b", true))(t)
	asked := testpkg.Ok(r.askText(r.led[3], []Q{{N: 1, Text: "q"}}, -1))(t)
	if name := r.led[3].Label + " login"; !strings.Contains(door, name) || !strings.Contains(asked, name) {
		t.Errorf("the door or the question lacks %q:\n%s\n%s", name, door, asked)
	}
	for stage, wants := range map[string][]string{
		"sources": {"check the login page", "pages/requirements.md", "### sources (required)", "Each required section needs"},
		"plan":    {"The most groups for one stand is 1,", "component, api", "auto, manual, person, none, or your own word", "--section requirements (live rows: 1)"},
		"tests": {"finished, timed out, cut, or your own word", "group `login` of the checks: CHK-1.", "one of: passed, failed, not run, unknown", "the empty word no_cases",
			"a row id, a stage's id, or <tag>:<name>, the tag one of: knowledge, plan, onboard, file", "<check id>.<number of the item of its `then`>"},
		"report": {"--section checks (live rows: 2)"},
	} {
		for _, want := range wants {
			if !strings.Contains(briefs[stage], want) {
				t.Errorf("%s brief lacks %q\n%s", stage, want, briefs[stage])
			}
		}
	}
	if strings.Contains(briefs["sources"], "### questions") {
		t.Error("a tool's section is offered to the performer")
	}
	if got := briefs["tests"]; strings.Contains(got, "- sha256") || strings.Contains(got, "- bytes") {
		t.Error("a field code writes is offered:", got)
	}
	r.group = ""
	if _, err := r.brief(r.led[3], 1); err == nil || !strings.Contains(err.Error(), "no group name") {
		t.Error("a group with no name:", err)
	}
	testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "stage_start", "stage": "tests", "group": 1, "group_name": "login", "brief": "b", "attempt": 1}))
	if stage, group, critic, err := StepOf(r.s, rec.ID); err != nil || stage != "tests" || group != "login" || critic {
		t.Error("the step in flight at tests:", stage, group, critic, err)
	}
	// the story critic's spec, 4.3: a `critic` above 0 on the stage_start row says whose step it is
	testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "stage_start", "stage": "tests", "group": 1, "group_name": "login", "brief": "b", "attempt": 1, "critic": 1}))
	if _, _, critic, err := StepOf(r.s, rec.ID); err != nil || !critic {
		t.Error("a critic's step in flight:", critic, err)
	}
	if out := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t); !strings.Contains(out, "tests login") {
		t.Error("the step's label lacks its group:", out)
	}
	// seams of leg B2's F7 and the label of a waiting story: the group's word is kept on one line, and a waiting row's number finds it
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	waits := append(rs, Row{"kind": "waiting", "stage": "tests", "group": float64(1)})
	record := filepath.Join(rec.Dir, "record.yaml")
	good := testpkg.Ok(os.ReadFile(record))(t)
	for _, damaged := range []bool{false, true} {
		if damaged {
			testpkg.Must(t, os.WriteFile(record, []byte("{"), 0o600))
		}
		found := testpkg.Ok(gateFinds(r.s, rec, waits))(t)
		if len(found) == 0 || !strings.HasPrefix(str(found[0]["line"]), r.led[3].Label+" login: ") {
			t.Error("a waiting story at a group, damaged", damaged, found)
		}
	}
	testpkg.Must(t, os.WriteFile(record, good, 0o600))
	testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "stage_start", "stage": "tests", "group": 2, "group_name": "two\nlines", "brief": "b", "attempt": 1}))
	for _, got := range []string{testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t), testpkg.Ok(say(t, r.s, "status"))(t), r.named(r.led[3], "two\nlines").Label} {
		if strings.Contains(got, "two\nlines") || !strings.Contains(got, "two lines") {
			t.Errorf("a group word with a line break: %q", got)
		}
	}
	swap(t, pkg, "record-schema.yaml", `"check_group": {`, `"zz_added": {"type": "text", "readers": ["record"], "from_stage": "plan"}, "check_group": {`)
	if got, err := r.brief(r.led[2], 0); err != nil || !strings.Contains(got, "- zz_added: text") {
		t.Errorf("an added field: %v\n%s", err, got)
	}
	swap(t, pkg, "stages.yaml", `"groups_max": 1`, `"groups_max": 3`) // the shipped 1 is also the code's fallback
	r = testpkg.Ok(newRunner(r.s, rec))(t)
	if got, err := r.brief(r.led[2], 0); err != nil || !strings.Contains(got, "The most groups for one stand is 3,") {
		t.Errorf("the number of the row: %v\n%s", err, got)
	}
	swap(t, pkg, "assignments.yaml", `"stage": "plan",`, `"stage": "other",`)
	r = testpkg.Ok(newRunner(r.s, rec))(t)
	if _, err := r.brief(r.led[2], 0); err == nil || !strings.Contains(err.Error(), "performer row for the stage plan") {
		t.Errorf("no performer row: %v", err)
	}
}

// leadIt is the stub of a story: after each brief `next` hands, the rows of its stage and, at the report, save.json. A stage in
// `skip` leaves nothing; `edit` may change what a step writes. A critic's step (marked `?`) and a fix round (`!`) leave what
// `edit` gives alone. It returns the steps handed, as stage or stage/group with their mark, and the last print.
func leadIt(t *testing.T, r *runner, rec Record, checks []string, skip string, edit ...func(step string, batch []storyrecord.Draft, save *string) []storyrecord.Draft) (steps []string, out string) {
	t.Helper()
	empty := map[string][]string{
		"sources": {"no_understanding understanding"}, "product": {"no_runs runs", "no_evidence evidence"},
		"plan":  {"no_expectations expectations", "no_diff_hunks diff_hunks"},
		"tests": {"no_cases cases", "no_autotests_planned tests", "no_autotests_planned links", "no_runs runs", "no_results results", "no_evidence evidence"},
		"reds":  {"no_reds reds", "no_bugs bugs"},
	}
	save := `{"answer":"final message","verdict":{"word":"ready","why":"x"},"path":[{"action":"story","pages":["report"],"gap":"none"}]}`
	for range 20 {
		out = testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
		if !strings.Contains(out, "Brief: ") {
			return steps, out
		}
		rs := testpkg.Ok(readRows(r.s, rec))(t)
		row := rs[lastKind(rs, "stage_start")]
		stage, name := str(row["stage"]), str(row["group_name"])
		extra := strings.Repeat("?", btoi(num(row, "critic") > 0)) + strings.Repeat("!", btoi(num(row, "fix") > 0))
		steps = append(steps, strings.TrimSuffix(stage+"/"+name, "/")+extra)
		if extra != "" {
			if num(row, "fix") > 0 && !strings.HasPrefix(out, "Give this brief file") {
				t.Error("a fix round goes to a fresh subagent:", out)
			}
			var batch []storyrecord.Draft
			for _, f := range edit {
				batch = f(steps[len(steps)-1], batch, &save)
			}
			if stage == "report" {
				testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "save.json"), []byte(save), 0o600))
			}
			if len(batch) > 0 {
				testpkg.Ok(storyrecord.Add(r.s, rec.ID, stage, name, batch))(t)
			}
			continue
		}
		if stage+"/"+name == skip {
			continue
		}
		var batch []storyrecord.Draft
		for _, e := range empty[stage] {
			word, section, _ := strings.Cut(e, " ")
			batch = append(batch, storyrecord.Draft{Section: section, Empty: word})
		}
		switch stage {
		case "sources":
			batch = append(batch, storyrecord.Draft{Section: "sources", Fields: map[string]any{"text": "the request"}},
				storyrecord.Draft{Section: "requirements", Fields: map[string]any{"text": "a login works", "source": "SRC-1"}})
		case "plan":
			for _, c := range checks {
				batch = append(batch, checkOf(c))
			}
			if len(checks) == 0 {
				batch = append(batch, storyrecord.Draft{Section: "checks", Empty: "no_checks"})
			}
		case "tests":
			if len(checks) > 0 { // the test's copy of the table asks `findings` alone of a group
				batch = []storyrecord.Draft{{Section: "findings", Fields: map[string]any{"text": "seen in " + name}}}
			}
		}
		batch = append(batch, targetsOf(stage)...)
		for _, f := range edit {
			batch = f(steps[len(steps)-1], batch, &save)
		}
		if stage == "report" {
			testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "save.json"), []byte(save), 0o600))
		}
		if len(batch) > 0 {
			testpkg.Ok(storyrecord.Add(r.s, rec.ID, stage, name, batch))(t)
		}
		testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t)
		if listed := testpkg.Ok(say(t, r.s, "status"))(t); name != "" && !strings.Contains(listed, "tests "+name) {
			t.Error("the open list lacks the group:", listed)
		}
	}
	t.Fatal("the story did not stop", steps)
	return nil, ""
}

// checkOf is a check planned into the group, or into none.
func checkOf(group string) storyrecord.Draft {
	f := map[string]any{"requirement": "REQ-1"}
	if group != "" {
		f["check_group"] = group
	}
	return storyrecord.Draft{Section: "checks", Fields: f}
}

// The list of targets the first stage leaves, and an account of it.
const (
	listedBlock  = `[{"name":"login page","weight":"main"},{"name":"login API","weight":"ordinary"}]`
	accountBlock = `[{"target":"login page","looks":1},{"target":"login API","looks":1}]`
)

func fence(block string) string { return "```targets\n" + block + "\n```" }

// targetsRow is the findings row that holds a stage's block.
func targetsRow(text string) storyrecord.Draft {
	return storyrecord.Draft{Section: "findings", Fields: map[string]any{"about": "plan:targets", "text": text}}
}

// targetsOf is what a stage of a whole story leaves of the targets: the first the list, the next two an account.
func targetsOf(stage string) []storyrecord.Draft {
	block := map[string]string{"sources": listedBlock, "product": accountBlock, "plan": accountBlock}[stage]
	if block == "" {
		return nil
	}
	return []storyrecord.Draft{targetsRow(fence(block))}
}

// findingsOnly makes the grouped stage of the package copy require `findings` alone.
func findingsOnly(t *testing.T, pkg string) {
	t.Helper()
	swap(t, pkg, "stages.yaml", `"required": ["cases", "tests", "links", "runs", "results", "evidence"],
        "optional": [`, `"required": ["findings"], "optional": ["cases", "tests", "links", "runs", "results", "evidence", `)
	swap(t, pkg, "stages.yaml", `"reds", "findings", "assumptions", "questions"`, `"reds", "assumptions", "questions"`)
	swap(t, pkg, "empty-outcomes.yaml", `{"kind": "no_runs",`, `{"kind": "no_findings", "section": "findings", "words": "no findings"}, {"kind": "no_runs",`)
}

// Expected from: part S1, S1-4's test lines (a whole route; a damaged record); seams Q17, Q24.
func TestStoryRoute(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	steps, out := leadIt(t, r, rec, nil, "")
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	if strings.Join(steps, " ") != "sources product plan tests/all reds report" || lastState(rs) != "done" ||
		count(rs, "gate_return") != 0 || count(rs, "debt") != 1 || pathLines(t, r.s) != 1 || !strings.Contains(out, "answer: final message") {
		t.Fatal(steps, kinds(rs), pathLines(t, r.s), out)
	}
	brief := testpkg.Ok(filepath.Glob(filepath.Join(rec.Dir, "briefs", "*-tests.md")))(t)
	if len(brief) != 1 || !strings.Contains(string(testpkg.Ok(os.ReadFile(brief[0]))(t)), "group `all` of the checks: none.") {
		t.Error("the group all with no check:", brief)
	}
	// seams Q26 and part S2 N1: a report that leaves no save.json is handed three times, then a dead end, never done
	_, rec, r = story(t)
	steps, _ = leadIt(t, r, rec, nil, "report/")
	if rs = testpkg.Ok(readRows(r.s, rec))(t); strings.Count(strings.Join(steps, " "), "report") != 3 || lastState(rs) != "dead_end" {
		t.Error("a report with no save.json:", steps, kinds(rs))
	}
	// a damaged record: at `report`, whose own gate opens no record, over a good save.json (the verdict's F1), and at `sources`
	refused := func(stage string) (good []byte) {
		file, log := filepath.Join(rec.Dir, "record.yaml"), filepath.Join(rec.Dir, rowsFile)
		good = testpkg.Ok(os.ReadFile(file))(t)
		testpkg.Must(t, os.WriteFile(file, []byte("{"), 0o600))
		before := testpkg.Ok(os.ReadFile(log))(t)
		_, err := say(t, r.s, "next", "--task", rec.ID)
		if err == nil || !strings.Contains(err.Error(), "record.yaml") || !strings.Contains(err.Error(), "factory record load --task "+rec.ID) ||
			string(testpkg.Ok(os.ReadFile(log))(t)) != string(before) {
			t.Fatalf("next over a damaged record at %s: %v", stage, err)
		}
		return good
	}
	_, rec, r = story(t)
	steps, _ = leadIt(t, r, rec, nil, "", func(step string, b []storyrecord.Draft, save *string) []storyrecord.Draft {
		if step == "report" {
			testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "save.json"), []byte(*save), 0o600))
			testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "record.yaml"), refused(step), 0o600))
		}
		return b
	})
	if rs = testpkg.Ok(readRows(r.s, rec))(t); steps[len(steps)-1] != "report" || lastState(rs) != "done" {
		t.Error("the record mended:", steps, kinds(rs))
	}
	_, rec, r = story(t)
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	refused("sources")
	testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "stop"))(t)
}

// Expected from: the dispatch's edges 2, 3 and 13; part S1, S1-4's group test lines.
func TestStoryDeadEndInAGroup(t *testing.T) {
	t.Parallel()
	pkg, rec, r := story(t)
	findingsOnly(t, pkg)
	steps, out := leadIt(t, r, rec, []string{"a", "b", "c"}, "tests/b")
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	if lastState(rs) != "dead_end" {
		t.Fatal("no dead end:", steps, kinds(rs))
	}
	end := stateRow(rs)
	// b: handed, handed once more for its empty step, returned once
	if strings.Join(steps, " ") != "sources product plan tests/a tests/b tests/b tests/b" || num(end, "group") != 2 ||
		!strings.Contains(str(end["why"]), "groups of checks not led: c") || count(rs, "debt") != 0 {
		t.Fatal(steps, kinds(rs), end, out)
	}
	stopped := `The step "` + r.led[3].Label + ` b" stopped`
	if status := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t); !strings.Contains(str(end["question"]), stopped) || !strings.Contains(status, stopped) || !strings.Contains(status, "It cannot be shown which files") {
		t.Errorf("the dead end lacks %q: %v\n%s", stopped, end["question"], status)
	}
	_, gone, g := story(t)
	findingsOnly(t, g.s.Package)
	leadIt(t, g, gone, []string{"a", "b"}, "tests/b")
	testpkg.Ok(say(t, g.s, "resume", "--task", gone.ID, "--choice", "stop"))(t)
	if status := testpkg.Ok(say(t, g.s, "status", "--task", gone.ID))(t); !strings.Contains(status, "stopped at: "+g.led[3].Label+" b\n") {
		t.Errorf("a stopped story names no step:\n%s", status)
	}
	testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "retry", "--file", wordsFile(t, "retry-b")))(t)
	steps, _ = leadIt(t, r, rec, []string{"a", "b", "c"}, "")
	if strings.Join(steps, " ") != "tests/b tests/c reds report" {
		t.Error("after the retry:", steps)
	}
	// F2: the words of a retry are for the group whose dead end it answered, not for the next one
	rs = testpkg.Ok(readRows(r.s, rec))(t)
	if b, c := briefOf(t, rec, rs, "tests", 2), briefOf(t, rec, rs, "tests", 3); !strings.Contains(b, "retry-b") || strings.Contains(c, "retry-b") {
		t.Errorf("the retry's words:\nb: %s\nc: %s", b, c)
	}
	// and a stage with no groups still gets the words of its own retry
	_, rec, r = story(t)
	findingsOnly(t, r.s.Package)
	leadIt(t, r, rec, []string{"a"}, "reds/")
	testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "retry", "--file", wordsFile(t, "retry-reds")))(t)
	leadIt(t, r, rec, []string{"a"}, "")
	if got := briefOf(t, rec, testpkg.Ok(readRows(r.s, rec))(t), "reds", 0); !strings.Contains(got, "retry-reds") {
		t.Error("a retry without groups:", got)
	}
	// F6: a row that names no group word is refused with its way out, which works
	_, rec, r = story(t)
	testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "stage_start", "stage": "tests", "group": 1, "returned": true, "brief": "b", "attempt": 1}))
	way := "factory free resume --task " + rec.ID + " --choice stop"
	if _, err := say(t, r.s, "next", "--task", rec.ID); err == nil || !strings.Contains(err.Error(), way) || strings.Contains(err.Error(), "its gate") {
		t.Error("a group with no word:", err)
	}
	testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "stop"))(t)
}

// Expected from: L-643XKW, every go_on with words binds all later steps, on a story's stages too (F1).
func TestStoryWordsAtCeilings(t *testing.T) {
	t.Parallel()
	pkg, rec, r := story(t)
	findingsOnly(t, pkg)
	testpkg.Ok(say(t, r.s, "ceiling", "--set", "stages=1", "--task", rec.ID))(t)
	var said []string
	held := map[string]int{} // how many words were said before the step was handed
	for range 10 {
		steps, _ := leadIt(t, r, rec, []string{"a", "b"}, "")
		for _, s := range steps {
			held[s] = len(said)
		}
		if lastState(testpkg.Ok(readRows(r.s, rec))(t)) != "dead_end" {
			break
		}
		said = append(said, fmt.Sprintf("said-%d;", len(said)))
		testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "go_on", "--file", wordsFile(t, said[len(said)-1])))(t)
	}
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	for step, brief := range map[string]string{"tests/b": briefOf(t, rec, rs, "tests", 2), "report": briefOf(t, rec, rs, "report", 0)} {
		if held[step] == 0 {
			t.Error("no stop before", step, held)
		}
		for _, w := range said[:held[step]] {
			if strings.Count(brief, w) != 1 {
				t.Errorf("%s holds %q %d times:\n%s", step, w, strings.Count(brief, w), brief)
			}
		}
	}
}

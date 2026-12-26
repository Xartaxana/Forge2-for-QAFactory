// card: C4-1

package free

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	storyrecord "factory/tools/record"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// briefs is every stage's brief of a story over a fixture record, the request's id made a placeholder.
func briefs(t *testing.T, mode string) (map[string]string, *runner, Record) {
	t.Helper()
	_, rec, r := criticStory(t)
	add := func(stage, section string, fields map[string]any) {
		testpkg.Ok(storyrecord.Add(r.s, rec.ID, stage, "", []storyrecord.Draft{{Section: section, Fields: fields}}))(t)
	}
	add("sources", "sources", map[string]any{"text": "the request"})
	add("sources", "requirements", map[string]any{"text": "a login works", "source": "SRC-1"})
	add("plan", "checks", map[string]any{"requirement": "REQ-1", "check_group": "login"})
	add("sources", "findings", targetsRow(fence(listedBlock)).Fields)
	inMode(t, rec, mode)
	r = testpkg.Ok(newRunner(r.s, rec))(t)
	r.group = "login"
	out := map[string]string{}
	for _, st := range r.led {
		out[st.ID] = strings.ReplaceAll(testpkg.Ok(r.brief(st, btoi(st.GroupsMax > 0)))(t), rec.ID, "<task>")
	}
	return out, r, rec
}

// Expected from: the dispatch's edge 10 and part S1, S1-5's last test line: the golden pins every stage's brief in live, and
// the critic spec's 4.6 every critic's. A change of a text is made here on purpose, by the words of its part.
func TestStoryGolden(t *testing.T) {
	t.Parallel()
	got, r, rec := briefs(t, "live")
	r.critic = 1
	for _, st := range r.led {
		if st.Critic != "none" {
			got[st.ID+" critic"] = strings.ReplaceAll(testpkg.Ok(r.brief(st, btoi(st.GroupsMax > 0)))(t), rec.ID, "<task>")
		}
	}
	var want map[string]string
	testpkg.Must(t, json.Unmarshal(testpkg.Ok(os.ReadFile("testdata/story/golden.json"))(t), &want))
	if len(want) != len(got) {
		t.Fatal("stages", len(want), len(got))
	}
	for stage, brief := range got {
		if brief != want[stage] {
			t.Errorf("%s: not the pinned text\n%s", stage, brief)
		}
	}
}

// Expected from: part S1, S1-5's test lines; part P, P3's test line; part S2, N4 (part_ask_bug: live and comparison, not night);
// finding M2 of the third verdict of step 4 (a retry's words and learned facts stand in findings, so product and tests load it).
func TestStoryBriefParts(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"live", "comparison", "night"} {
		got, r, rec := briefs(t, mode)
		for stage, brief := range got {
			const waits = "\n## What waits for the person's word\n"
			if strings.Count(brief, waits) != 1 || strings.Index(brief, waits) > strings.Index(brief, "\n## What no page foresaw") {
				t.Errorf("%s in %s: the safety block, once and before the closing part", stage, mode)
			}
			if strings.Contains(brief, "--bug") != (mode != "night") {
				t.Errorf("%s in %s: the bug-or-not line", stage, mode)
			}
			runs := slices.Contains([]string{"product", "tests", "reds"}, stage)
			if runs != strings.Contains(brief, "## Runs") || runs != (strings.Contains(brief, "`finished`") && strings.Contains(brief, "`quote`")) {
				t.Errorf("%s: part_runs and part_proof", stage)
			}
			// part S, S1-1: the build rule where the product is met, and no second word on the places it may be read
			if strings.Count(brief, "\n## The build under test\n") != btoi(runs) || runs && strings.Contains(brief, "are not yours to read") {
				t.Errorf("%s in %s: part_build", stage, mode)
			}
			if (stage == "product" || stage == "tests") && !strings.Contains(brief, "--section findings") {
				t.Errorf("%s in %s is not told to load findings", stage, mode)
			}
			for _, page := range regexp.MustCompile(`<task>/pages/[a-z-]+\.md`).FindAllString(brief, -1) {
				if _, found, err := rec.read(r.s, "pages/"+filepath.Base(page)); err != nil || !found {
					t.Error(stage, "names a page that is not there:", page)
				}
			}
		}
		for _, st := range r.led { // the stage's own text: what brief adds for both roads (part_ask) is not this list's
			text := testpkg.Ok(r.stageText(st, btoi(st.GroupsMax > 0)))(t)
			for _, word := range []string{"--stage", "--group", "plan.json", "work.json", "checker"} {
				if strings.Contains(text, word) {
					t.Errorf("%s names %s", st.ID, word)
				}
			}
		}
	}
	pagesFromTheRow(t)
	s := fixture(t, "")
	rec, plan := sealed(t, s)
	r := testpkg.Ok(newRunner(s, rec))(t)
	r.plan = plan
	st := stageOf(t, "free_execute")
	free := testpkg.Ok(r.brief(leadStage{ID: st.ID, Free: &st}, 0))(t)
	if strings.Contains(free, "--bug") || strings.Contains(free, "`quote`") {
		t.Error("a free brief holds a story's part:", free)
	}
}

// Expected from: part D, The shared text (its table and the path row) and part S2, N1 (a story always tests the product); the
// free words from the pinned free brief (package rows' golden.json); a missing line from the dispatch's otherwise.
func TestSaveForm(t *testing.T) {
	t.Parallel()
	got, r, _ := briefs(t, "live")
	for _, words := range []string{`{"answer": "`, ` "verdict": {`, ` "defects": [`, ` "tests": [`, ` "questions_open":[`, ` "knowledge": [`, ` "existing": [`,
		"a bug of the record stands with its words and severity unchanged", "; a story always tests the product.", "(a `sources` row names it)",
		"has a row per requirement.", `"found_by": "<the stage that found it>"`, ` "path": [{"action": "story", "pages": ["<ids of the craft pages you opened>"], "gap": "none|`,
		"what you learned yourself.", "Each question of the record whose reply", "the `tests` and `cases` rows with `origin: existing` checked",
		"yours and the record's questions with no answer, its `findings` rows of `kind` `question` included, merged", "only the action `story` and page ids"} {
		if strings.Count(got["report"], words) != 1 {
			t.Errorf("the report brief does not say once: %s", words)
		}
	}
	var cases []struct{ Name, Want string }
	testpkg.Must(t, json.Unmarshal(testpkg.Ok(os.ReadFile("../rows/testdata/briefs/golden.json"))(t), &cases))
	i := slices.IndexFunc(cases, func(c struct{ Name, Want string }) bool { return c.Name == "FINAL" })
	m := &maker{items: r.items}
	form := m.saveForm("part_save_free", Record{Rel: ".task", ID: "r-1"})
	if m.err != nil || i < 0 || !strings.Contains(cases[i].Want, "\n"+form+"\n4. Your final message") {
		t.Errorf("the free form is not the pinned one: %v\n%s", m.err, form)
	}
	m.items = slices.Clone(r.items)
	k := slices.IndexFunc(m.items, func(a rows.Assignment) bool { return a.Kind == "part_save_story" })
	m.items[k].Lines = m.items[k].Lines[1:]
	if form = m.saveForm("part_save_story", Record{}); form != "" || m.err == nil || !strings.Contains(m.err.Error(), "package defect: assignments.yaml: the row part_save_story has no line 11") {
		t.Errorf("a missing line: %v", m.err)
	}
}

// Expected from: the last round's edge 1 (its words for a story) and its test line; the free bytes are the rows of main before
// the places were cut out of them (testdata/story/shared-free.json, each slot printed as <its name>).
func TestSharedParts(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	door := ""
	next := func() string {
		door = testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
		_, brief := lastBrief(t, r.s, rec)
		return brief
	}
	asks := next()
	flight := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t)
	again := next()
	cutDoor := door
	ask, said := talk(t, r, rec)
	ask("which stand?")
	said("1", "the test one")
	answered := next()
	testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "dead_end", "stage": "sources", "why": "died", "choices": []string{"retry", "stop"}}))
	testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "retry", "--file", wordsFile(t, "use stand B")))(t)
	retried := next()
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "questions/2.json"), []byte(`{"stage":"sources","text":"left open","list":true}`), 0o600))
	r.answers = []int{2}
	list := testpkg.Ok(r.withList(r.led[0], ""))(t)
	const cut = "write the record file this brief asks for, or the record rows, and only then end."
	const forgot = "or forgot to write what this brief asks for; rows and files that stand may be from before. You finish the step."
	for _, c := range []struct{ name, text, want string }{
		{"part_ask", asks, "A question no part of your work stops for is asked at once too, by the words on it above (at the report stage it goes into `questions_open` of `save.json`), and the person"},
		{"part_cut in a brief", again, cut}, {"part_cut in status", flight, cut},
		{"part_cut in a brief", again, forgot}, {"part_cut in status", flight, forgot},
		{"part_cut_door", cutDoor, "This step did not write what its brief asks for, so it is handed out once more."},
		{"part_retry_words", retried, "use stand B\n\nWhere they differ from the request, they decide. Later stages do not see them: put what they change into " +
			"the rows this brief has you write, and what fits none of them into a `findings` row (at the report stage, into the answer)."},
		{"part_answer", answered, "scope}: at the report stage in `knowledge` of `save.json`, at any other stage no row."},
		{"part_answer_list", list, "asks for (save.json), beside"},
	} {
		if !strings.Contains(c.text, c.want) {
			t.Errorf("%s lacks: %s\n%s", c.name, c.want, c.text)
		}
		for _, word := range []string{"questions_open` of your record file", "work.json", "plan.json", "onboard.json", "checker", "not_done", "into the plan", "its record file", "no record file"} {
			if strings.Contains(c.text, word) {
				t.Errorf("%s names %s to a story", c.name, word)
			}
		}
	}
	var free map[string]string
	testpkg.Must(t, json.Unmarshal(testpkg.Ok(os.ReadFile("testdata/story/shared-free.json"))(t), &free))
	for kind, names := range map[string]string{"part_ask": "task_id places", "part_answer": "task_id n question reply", "part_cut": "task", "part_answer_list": "task",
		"part_retry_words": "words", "part_cut_door": ""} {
		slots := map[string]string{}
		for _, name := range strings.Fields(names) {
			slots[name] = "<" + name + ">"
		}
		if got := render(t, r.items, kind, slots); got != free[kind] {
			t.Errorf("%s: not the old bytes\n%s", kind, got)
		}
	}
	// the dispatch's otherwise: a missing line is named with its row, before a brief goes out
	for _, c := range []struct{ last, want string }{
		{"did not write what its brief asks for", "the row part_road_story has no line 12"},
		{"the record cannot hold these words; they stand in the rows of the request", "the row part_bug_words has no line 8"},
	} {
		pkg, rec, r := story(t)
		swap(t, pkg, "assignments.yaml", ",\n        \""+c.last+"\"", "")
		if _, err := say(t, r.s, "next", "--task", rec.ID); err == nil || !strings.Contains(err.Error(), "package defect: assignments.yaml: "+c.want) {
			t.Errorf("want %q, got %v", c.want, err)
		}
	}
}

// Expected from: the last round's edge 2 (B2 of the code review): a section a stage's own text tells it to write is one it may
// leave (stages.yaml); a text several stages share says which stage writes none.
func TestStorySectionsToWrite(t *testing.T) {
	t.Parallel()
	_, _, r := story(t)
	r.group = "login"
	order, section := regexp.MustCompile(`(?i)\b(write|add|record one|give|gets?)\b`), regexp.MustCompile("`([a-z_]+)`(?:,? and `[a-z_]+`)? rows?\\b|\"section\": \"([a-z_]+)\"")
	for _, st := range r.led {
		row, _ := rows.FindAssignment(r.items, "performer", st.ID)
		m := &maker{items: r.items}
		text, found := m.fill(row.Text, r.storyOwn(m, st, row.Text)), 0
		for _, sentence := range regexp.MustCompile(`[.;:]\s`).Split(text, -1) {
			if !order.MatchString(sentence) {
				continue
			}
			for _, name := range section.FindAllStringSubmatch(sentence, -1) {
				found++
				one := name[1] + name[2]
				if !slices.Contains(slices.Concat(st.Story.Required, st.Story.Optional), one) && !strings.Contains(text, "(a stage whose form below has no `"+one+"` writes none)") {
					t.Errorf("%s is told to write %s, which it does not leave: %s", st.ID, one, sentence)
				}
			}
		}
		if runs := slices.Contains([]string{"product", "plan", "tests", "reds"}, st.ID); m.err != nil || runs && found < 2 {
			t.Errorf("%s: %d sections read, %v", st.ID, found, m.err)
		}
		if !slices.Contains(st.Story.Optional, "findings") { // part_ask sends every stage's open question there
			t.Errorf("%s leaves no findings", st.ID)
		}
	}
}

// Expected from: part C, C2's test line: every word in backticks in its three texts is a section or field of the schema, a
// word of the empty outcomes, or one of the values listed here.
func TestStoryLinesName(t *testing.T) {
	t.Parallel()
	read := func(name string, into any) {
		testpkg.Must(t, json.Unmarshal(testpkg.Ok(os.ReadFile("../../data/"+name))(t), into))
	}
	var schema struct {
		Sections map[string]struct{ Fields map[string]any }
	}
	var empties struct{ Rows []struct{ Kind string } }
	read("record-schema.yaml", &schema)
	read("empty-outcomes.yaml", &empties)
	known := map[string]bool{"done": true, "not_applicable": true, "unavailable": true, "existing": true, "none": true, "plan:change": true}
	for name, section := range schema.Sections {
		known[name] = true
		for field := range section.Fields {
			known[field] = true
		}
	}
	for _, row := range empties.Rows {
		known[row.Kind] = true
	}
	items := testpkg.Ok(rows.ReadAssignments("../.."))(t)
	for stage, first := range map[string]string{"plan": "Read the developer's change", "tests": "Write the `tests` row", "reds": "Write one `reds` row"} {
		row, _ := rows.FindAssignment(items, "performer", stage)
		_, text, found := strings.Cut(row.Text, first)
		text, _, _ = strings.Cut(first+text, " Why:")
		words := regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(text, -1)
		if !found || len(words) == 0 {
			t.Fatal(stage, "the part's text is not read")
		}
		for _, w := range words {
			if form, _, _ := strings.Cut(w[1], ":"); !known[w[1]] && !slices.Contains([]string{"found", "answer", "none"}, form) {
				t.Errorf("%s names `%s`, no section, field or known value", stage, w[1])
			}
		}
	}
}

// Expected from: part T, N3-1: the two pages a look on the page is made by come from the one row of the free table.
func pagesFromTheRow(t *testing.T) {
	t.Helper()
	other, rec, was := story(t)
	swap(t, other, "free-stages.yaml", `"test_page":"deep-look","view_page":"manual-pass"`, `"test_page":"stand","view_page":"bug"`)
	r := testpkg.Ok(newRunner(was.s, rec))(t)
	for _, i := range []int{2, 3} { // plan, tests
		text := testpkg.Ok(r.stageText(r.led[i], 0))(t)
		if !strings.Contains(text, "/pages/stand.md`") || !strings.Contains(text, "/pages/bug.md`") {
			t.Error(r.led[i].ID, "names other pages:", text)
		}
	}
	if text := testpkg.Ok(r.stageText(r.led[1], 0))(t); !strings.Contains(text, "read `"+rec.Rel+"/pages/stand.md` and break") { // product
		t.Error("product breaks by another page:", text)
	}
}

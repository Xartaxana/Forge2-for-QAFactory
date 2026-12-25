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
	_, rec, r := story(t)
	add := func(stage, section string, fields map[string]any) {
		testpkg.Ok(storyrecord.Add(r.s, rec.ID, stage, "", []storyrecord.Draft{{Section: section, Fields: fields}}))(t)
	}
	add("sources", "sources", map[string]any{"text": "the request"})
	add("sources", "requirements", map[string]any{"text": "a login works", "source": "SRC-1"})
	add("plan", "checks", map[string]any{"requirement": "REQ-1", "check_group": "login"})
	inMode(t, rec, mode)
	r = testpkg.Ok(newRunner(r.s, rec))(t)
	r.group = "login"
	out := map[string]string{}
	for _, st := range r.led {
		out[st.ID] = strings.ReplaceAll(testpkg.Ok(r.brief(st, btoi(st.GroupsMax > 0)))(t), rec.ID, "<task>")
	}
	return out, r, rec
}

// Expected from: the dispatch's edge 10 and part S1, S1-5's last test line: the golden pins every stage's brief in live. A
// change of a text is made here on purpose, by the words of its part.
func TestStoryGolden(t *testing.T) {
	t.Parallel()
	got, _, _ := briefs(t, "live")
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

// Expected from: part S1, S1-5's test lines; part P, P3's test line; part S2, N4 (part_ask_bug: live and comparison, not night).
func TestStoryBriefParts(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"live", "comparison", "night"} {
		got, r, rec := briefs(t, mode)
		for stage, brief := range got {
			if strings.Contains(brief, "--bug") != (mode != "night") {
				t.Errorf("%s in %s: the bug-or-not line", stage, mode)
			}
			runs := slices.Contains([]string{"product", "tests", "reds"}, stage)
			if runs != strings.Contains(brief, "## Runs") || runs != (strings.Contains(brief, "`finished`") && strings.Contains(brief, "`quote`")) {
				t.Errorf("%s: part_runs and part_proof", stage)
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
		"yours and the record's questions with no answer, merged", "only the action `story` and page ids"} {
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

// card: C4-1

package free

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	storyrecord "factory/tools/record"
	"factory/tools/testpkg"
)

// story is a host world whose store may make a record.
func story(t *testing.T) (s string, rec Record, r *runner) {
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
	before := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, rowsFile)))(t)
	_, err := say(t, s, "next", "--task", id)
	if err == nil || !strings.Contains(err.Error(), "not built") || string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, rowsFile)))(t)) != string(before) {
		t.Error("next on a story:", err)
	}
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
	for stage, wants := range map[string][]string{
		"sources": {"check the login page", "pages/requirements.md", "### sources (required)", "Each required section needs"},
		"plan":    {"at most 2 groups", "component, api", "auto, manual, person, none, or your own word", "--section requirements (live rows: 1)"},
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
	if out := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t); !strings.Contains(out, "tests login") {
		t.Error("the step's label lacks its group:", out)
	}
	swap(t, pkg, "record-schema.yaml", `"check_group": {`, `"zz_added": {"type": "text", "readers": ["record"], "from_stage": "plan"}, "check_group": {`)
	if got, err := r.brief(r.led[2], 0); err != nil || !strings.Contains(got, "- zz_added: text") {
		t.Errorf("an added field: %v\n%s", err, got)
	}
	swap(t, pkg, "assignments.yaml", `"stage": "plan",`, `"stage": "other",`)
	r = testpkg.Ok(newRunner(r.s, rec))(t)
	if _, err := r.brief(r.led[2], 0); err == nil || !strings.Contains(err.Error(), "performer row for the stage plan") {
		t.Errorf("no performer row: %v", err)
	}
}

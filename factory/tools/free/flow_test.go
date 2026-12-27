// card: L-698CWD

package free

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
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
		text = strings.Replace(text, `"rows": [`, `"flows": ["tale"], "rows": [`, 1)
		return strings.Replace(text, "\n  ],\n  \"ceilings\"", ",\n"+strings.Join(stages, ",\n")+"\n  ],\n  \"ceilings\"", 1)
	})
	change("assignments", func(text string) string {
		return strings.Replace(text, `"rows": [`, `"rows": [`+"\n"+strings.Join(texts, ",")+",", 1)
	})
}

// The stops' texts, shared with stop_test.go.
const (
	gather    = `{"id":"tale_gather","label":"gathering","runs_on":["tale"],"exit":"T4","core":[{"moment":"tale_start","pages":["report"]}],"stop":["sources","requirements","assumptions"]}`
	stopTexts = `{"kind":"part_stop","stage":null,"text":"any step","lines":["Changed since you last looked:","The rest stands."]},{"kind":"part_stop","stage":"tale_gather","text":"%(shown)s\nopen: %(problems)s\nwhole: %(record)s\nprint cut: %(task)s; answer: --task %(task_id)s"}`
)

var tail = []string{
	`{"id":"tale_build","label":"building","runs_on":["tale"],"exit":"T4","core":[{"moment":"tale_plan","pages":["levels"]},{"moment":"tale_more","pages":["bug"]}]}`,
	`{"id":"tale_check","label":"checking","runs_on":["tale"],"exit":"T4","checkers":[{"id":"tale_tester","label":"the second tester","core":[{"moment":"tale_look","pages":["deep-look"]}]},{"id":"tale_critic","label":"the critic","core":[{"moment":"tale_weigh","pages":["manual-pass"]},{"moment":"tale_again","pages":["regression"]}]}]}`,
	`{"id":"tale_report","label":"reporting","runs_on":["tale"],"exit":"T4","core":[{"moment":"tale_end","pages":["exploration"]}]}`,
}

// flowWorld is a git project with a package that holds the flow `tale`.
func flowWorld(t *testing.T) local.Store {
	t.Helper()
	s, _ := host(t, "happy")
	texts := []string{stopTexts, `{"kind":"part_said_header","stage":"tale_report","text":"### Checker %(id)s after %(pg)s\n\n"}`}
	for _, id := range []string{"tale_gather", "tale_build", "tale_tester", "tale_critic", "tale_report"} {
		texts = append(texts, `{"kind":"performer","stage":"`+id+`","text":"I am `+id+` %(id)s %(checker)s\n%(request)s %(task)s %(task_id)s %(language)s %(minutes)s\n%(knowledge)s\n%(form)s\n%(said)s\n%(targets)s\n%(runs)s%(need)s\n%(core)s"}`)
	}
	for _, m := range []string{"tale_more", "tale_again"} {
		texts = append(texts, `{"kind":"moment","stage":"`+m+`","text":"## Part %(n)s of %(of)s\n%(pages)s\n%(task)s %(id)s %(task_id)s"}`)
	}
	addRows(t, s, append([]string{gather}, tail...), texts)
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "one"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = s.Project
		testpkg.Must(t, cmd.Run())
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Project, ".git", "info", "exclude"), []byte("out/\n"), 0o644))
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

// next runs `next` and returns its print and the brief in flight.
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
	s := flowWorld(t)
	rec := told(t, s)
	pageFile := func(pg string) string { return "`" + rec.Rel + "/pages/" + pg + ".md`" }
	refused := func(args ...string) {
		t.Helper()
		_, err := say(t, s, "next", "--task", rec.ID)
		want := "factory free said --task " + rec.ID + " " + strings.Join(args, " ")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want a refusal naming %q, got %v", want, err)
		}
	}
	answer := func(args ...string) {
		t.Helper()
		testpkg.Ok(say(t, s, append([]string{"said", "--task", rec.ID, "--file", wordsFile(t, "did it")}, args...)...))(t)
	}

	_, brief := nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"I am tale_gather  \n", "check the login page", "### Page report\n"})
	out, _ := nextBrief(t, s, rec) // the gate, then the stop
	holdsAll(t, out, []string{"sources: nothing recorded", "--task " + rec.ID})
	testpkg.Ok(say(t, s, "said", "--task", rec.ID, "--question", "1", "--option", "go_on"))(t)

	out, brief = nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"I am tale_build", "### Page levels\n"}, "### Page bug")
	holdsAll(t, out, []string{"said --task " + rec.ID + " --page 1 "})
	holdsAll(t, testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t), []string{"(part 1 of 2)"})
	refused("--page", "1")
	answer("--page", "1")
	_, brief = nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"## Part 2 of 2\n### Page bug\n", "did it", pageFile("levels")}, "### Page levels")

	out, brief = nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"I am tale_tester 1 the second tester\n", "### Page deep-look\n"})
	holdsAll(t, out, nil, "Before that")
	_, brief = nextBrief(t, s, rec)
	holdsAll(t, brief, []string{"I am tale_critic 2 the critic\n", "### Page manual-pass\n"})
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

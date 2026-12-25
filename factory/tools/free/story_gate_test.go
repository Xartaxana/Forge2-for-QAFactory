// card: C4-1

package free

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	storyrecord "factory/tools/record"
	secretrows "factory/tools/secret_rows"
	"factory/tools/testpkg"
)

type drafts = []storyrecord.Draft

// inMode rewrites the mode of the start row: FACTORY_MODE is the process's, and the tests run side by side.
func inMode(t *testing.T, rec Record, mode string) {
	t.Helper()
	p := filepath.Join(rec.Dir, rowsFile)
	b := string(testpkg.Ok(os.ReadFile(p))(t))
	testpkg.Must(t, os.WriteFile(p, []byte(strings.Replace(b, `"mode":"live"`, `"mode":"`+mode+`"`, 1)), 0o600))
}

// briefOf is the text of the last brief of a stage and group.
func briefOf(t *testing.T, rec Record, rs []Row, stage string, k int) string {
	t.Helper()
	return string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, str(stepRow(rs, stage, k)["brief"]))))(t))
}

// atDeadEnd holds what a story's problem left after the one return gives in a mode: live asks, comparison stops; never
// done, no further brief.
func atDeadEnd(t *testing.T, r *runner, rec Record, mode string, why ...string) {
	t.Helper()
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	end := stateRow(rs)
	want := map[string]string{"live": "dead_end", "comparison": "stopped"}[mode]
	if kindOf(end) != want || (str(end["question"]) != "") != (mode == "live") || count(rs, "gate_return") != 1 || count(rs, "done") != 0 {
		t.Fatal(mode, kinds(rs), end)
	}
	for _, w := range why {
		if slices.ContainsFunc(kindRows(rs, "debt"), func(d Row) bool { return strings.Contains(str(d["problem"]), w) }) {
			t.Error("a story's problem became a debt:", w)
		}
		if !strings.Contains(str(end["why"]), w) {
			t.Errorf("%s: the why lacks %q: %v", mode, w, end["why"])
		}
	}
	if out, err := say(t, r.s, "next", "--task", rec.ID); strings.Contains(out, "Brief: ") {
		t.Error("a brief after the end:", out, err)
	}
}

// Expected from: the leg's edge 6 (seams Q24, Q26, R1); part S2 N1's test lines.
func TestStoryFinalRecord(t *testing.T) {
	t.Parallel()
	const verdict = `"verdict":{"word":"ready","why":"x"}`
	for _, c := range []struct{ name, mode, fields, why string }{
		{"an empty path", "live", verdict + `,"path":[]`, "`action` `story`"},
		{"an empty path", "comparison", verdict + `,"path":[]`, "`action` `story`"},
		{"other actions only", "live", verdict + `,"path":[{"action":"inspect","pages":[],"gap":"none"}]`, "`action` `story`"},
		{"no verdict", "comparison", `"path":[{"action":"story","pages":[],"gap":"none"}]`, "`verdict`"},
	} {
		t.Run(c.name+" "+c.mode, func(t *testing.T) {
			t.Parallel()
			_, rec, r := story(t)
			inMode(t, rec, c.mode)
			steps, _ := leadIt(t, r, rec, nil, "", func(_ string, b drafts, save *string) drafts {
				*save = `{"answer":"final message",` + c.fields + `}`
				return b
			})
			if n := len(steps); steps[n-2] != "report" || steps[n-1] != "report" || steps[n-3] == "report" {
				t.Fatal("not returned once:", steps)
			}
			atDeadEnd(t, r, rec, c.mode, c.why)
		})
	}
	s, _ := host(t, "happy") // the free request's save.json has `"path":[]` and passes
	if _, rs := drive(t, s, "comparison"); lastState(rs) != "done" || count(rs, "gate_return") != 0 {
		t.Error("a free request with an empty path:", kinds(rs))
	}
}

// Expected from: the dispatch's edge 2; seams R9, R12.
func TestStoryGroups(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		checks          []string
		late            []string // added while the first group works
		want, last, ids string   // the groups led in order; the name and check ids of the last one's brief after a late check
	}{
		{[]string{"", ""}, nil, "tests/all", "", ""},
		{[]string{"wishlist"}, nil, "tests/wishlist", "", ""},
		{[]string{"pay by card", "sync"}, []string{"sync"}, "tests/pay by card|tests/sync", "sync", "CHK-2, CHK-3"},
		{[]string{"zoom", "", "sync", "zoom"}, []string{"mail"}, "tests/zoom|tests/all|tests/sync|tests/mail", "mail", "CHK-5"},
	} {
		t.Run(c.want, func(t *testing.T) {
			t.Parallel()
			pkg, rec, r := story(t)
			findingsOnly(t, pkg)
			late := c.late
			steps, _ := leadIt(t, r, rec, c.checks, "", func(step string, b drafts, _ *string) drafts {
				if strings.HasPrefix(step, "tests/") {
					for _, g := range late {
						b = append(b, checkOf(g))
					}
					late = nil
				}
				return b
			})
			rs := testpkg.Ok(readRows(r.s, rec))(t)
			led := slices.DeleteFunc(steps, func(s string) bool { return !strings.HasPrefix(s, "tests/") })
			// the one debt is the changes' of a project with no version control: none is of the groups
			if strings.Join(led, "|") != c.want || lastState(rs) != "done" || count(rs, "gate_return") != 0 || count(rs, "debt") != 1 {
				t.Fatal(led, kinds(rs))
			}
			if name := "group `" + c.last + "` of the checks: " + c.ids + "."; c.last != "" && !strings.Contains(briefOf(t, rec, rs, "tests", len(led)), name) {
				t.Errorf("the late check: the last brief lacks %q", name)
			}
		})
	}
}

// Expected from: the dispatch's edge 3; part S1, S1-4 (stop at the list of report in live).
func TestStoryListAtReport(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	_, out := leadIt(t, r, rec, nil, "", func(_ string, b drafts, save *string) drafts {
		*save = strings.Replace(*save, `"answer"`, `"questions_open":[{"title":"guest cart","text":"Keep the cart of a guest?","waits_for":"owner"}],"answer"`, 1)
		return b
	})
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	if end := stateRow(rs); kindOf(end) != "waiting" || end["list"] != true || end["stage"] != "report" || !strings.Contains(out, "Keep the cart of a guest?") || pathLines(t, r.s) != 0 {
		t.Fatal(kinds(rs), out)
	}
	if got := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t); !strings.Contains(got, "Keep the cart of a guest?") {
		t.Error("status of a waiting story:", got)
	}
	testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "stop"))(t)
	after := testpkg.Ok(readRows(r.s, rec))(t)
	if lastState(after) != "done" || count(after, "stage_start") != count(rs, "stage_start") || count(after, "saved") != 1 || pathLines(t, r.s) != 1 {
		t.Error("stop at the list:", kinds(after), pathLines(t, r.s))
	}
}

// Expected from: the dispatch's edge 4; the leg's edges 3 and 8 (a group's row never pays another's debt).
func TestStoryMissingSectionInAGroup(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ mode, group, notLed string }{
		{"comparison", "wishlist", "sync, zoom"},
		{"live", "sync", "zoom"},
	} {
		t.Run(c.mode+" "+c.group, func(t *testing.T) {
			t.Parallel()
			pkg, rec, r := story(t)
			findingsOnly(t, pkg)
			inMode(t, rec, c.mode)
			steps, _ := leadIt(t, r, rec, []string{"wishlist", "sync", "zoom"}, "", func(step string, b drafts, _ *string) drafts {
				if step == "tests/"+c.group {
					return drafts{{Section: "requirements", Fields: map[string]any{"text": "seen in " + c.group, "source": "SRC-1"}}}
				}
				return b
			})
			atDeadEnd(t, r, rec, c.mode, "findings", "groups of checks not led: "+c.notLed)
			if status := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t); c.mode == "comparison" && !strings.Contains(status, "stopped at: "+r.led[3].Label+" "+c.group+"\n") {
				t.Errorf("the stopped story's step:\n%s", status)
			}
			rs := testpkg.Ok(readRows(r.s, rec))(t)
			got := briefOf(t, rec, rs, "tests", num(rs[lastKind(rs, "stage_start")], "group"))
			if !strings.Contains(got, "found this") || !strings.Contains(got, "Add the missing row") || steps[len(steps)-1] != "tests/"+c.group {
				t.Error("the one return:", steps, got)
			}
		})
	}
}

// Expected from: the dispatch's edge 5; the leg's edge 7; part S1's trace note on a requirement with no check.
func TestStoryDiagnostics(t *testing.T) {
	t.Parallel()
	const note = "No live check with obligations for requirement."
	for _, drop := range []string{"", "expectations"} { // the plan stage writes all, then leaves one required section out once
		_, rec, r := story(t)
		n := 0
		leadIt(t, r, rec, nil, "", func(step string, b drafts, _ *string) drafts {
			if step != "plan" || drop == "" {
				return b
			}
			n++
			return slices.DeleteFunc(b, func(d storyrecord.Draft) bool { return (d.Section == drop) == (n == 1) })
		})
		rs := testpkg.Ok(readRows(r.s, rec))(t)
		brief := briefOf(t, rec, rs, "plan", 0)
		seen := strings.Index(brief, "Seen, not owed:")
		if lastState(rs) != "done" || count(rs, "gate_return") != btoi(drop != "") || count(rs, "debt") != 1 ||
			(seen >= 0) != (drop != "") || seen >= 0 && !strings.Contains(brief[seen:], note) {
			t.Error(drop, kinds(rs), brief)
		}
		for _, row := range kindRows(rs, "gate_return") {
			if problems, _ := strs(row["problems"]); strings.Contains(strings.Join(problems, "\n"), note) {
				t.Error("a diagnostic is owed:", problems)
			}
		}
	}
}

// Expected from: the dispatch's edge 6; the leg's edge 5 (W-732IMT).
func TestStoryEmptyStep(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name                  string
		write                 []int // the new rows the product step writes at each of its hand-outs, -1 the rest
		handed, cuts, returns int
		state                 string
	}{
		{"empty once", []int{0, -1}, 2, 1, 0, "done"},
		{"empty always", []int{0, 0, 0}, 3, 1, 1, "dead_end"},
		{"one row written", []int{1, -1}, 2, 0, 1, "done"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, rec, r := story(t)
			n, done := 0, 0
			leadIt(t, r, rec, nil, "", func(step string, b drafts, _ *string) drafts {
				if step != "product" {
					return b
				}
				to := len(b)
				if keep := c.write[min(n, len(c.write)-1)]; keep >= 0 {
					to = done + keep
				}
				b, done, n = b[done:to], to, n+1
				return b
			})
			rs := testpkg.Ok(readRows(r.s, rec))(t)
			cuts := slices.DeleteFunc(kindRows(rs, "stage_start"), func(row Row) bool { return row["cut"] != true })
			if n != c.handed || len(cuts) != c.cuts || count(rs, "gate_return") != c.returns || lastState(rs) != c.state {
				t.Error(n, len(cuts), kinds(rs))
			}
			for _, row := range cuts {
				first := testpkg.Ok(filepath.Glob(filepath.Join(rec.Dir, "briefs", "2-product.md")))(t)
				got := string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, str(row["brief"]))))(t))
				if len(first) != 1 || !strings.HasPrefix(got, string(testpkg.Ok(os.ReadFile(first[0]))(t))) {
					t.Error("not the same brief once more:", got)
				}
			}
		})
	}
}

// Expected from: the dispatch's edge 7; the leg's edge 10.
func TestStoryCutAtTheEnd(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	leadIt(t, r, rec, nil, "")
	p := filepath.Join(rec.Dir, rowsFile)
	lines := strings.SplitAfter(strings.TrimSuffix(string(testpkg.Ok(os.ReadFile(p))(t)), "\n"), "\n")
	if last := lines[len(lines)-1]; !strings.Contains(last, `"done"`) {
		t.Fatal("the last row is not done:", last)
	}
	testpkg.Must(t, os.WriteFile(p, []byte(strings.Join(lines[:len(lines)-1], "")), 0o600))
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	if lastState(rs) != "done" || count(rs, "saved") != 1 || pathLines(t, r.s) != 1 {
		t.Error("after the cut:", kinds(rs), pathLines(t, r.s))
	}
}

// Expected from: the dispatch's edge 8; the leg's edge 14; the labels are the package's rows.
func TestStoryStatusAtEachStage(t *testing.T) {
	t.Parallel()
	pkg, rec, r := story(t)
	findingsOnly(t, pkg)
	r = testpkg.Ok(newRunner(r.s, rec))(t)
	label := map[string]string{}
	for _, st := range r.led {
		label[st.ID] = st.Label
	}
	var seen int
	steps, _ := leadIt(t, r, rec, []string{"wishlist", "sync"}, "", func(step string, b drafts, _ *string) drafts {
		stage, name, _ := strings.Cut(step, "/")
		want := strings.TrimSpace(label[stage] + " " + name)
		one := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t)
		list := testpkg.Ok(say(t, r.s, "status"))(t)
		if !strings.Contains(one, want) || !strings.Contains(list, want) {
			t.Errorf("%s: status lacks %q\n%s\n%s", step, want, one, list)
		}
		seen++
		return b
	})
	if seen != len(steps) || seen != 7 {
		t.Error("not every stage was seen:", steps)
	}
}

// Expected from: part S2, the exit check verb's four test lines; the dispatch's edges 4 to 7.
func TestExitCheck(t *testing.T) {
	t.Parallel()
	pkg, rec, r := story(t)
	findingsOnly(t, pkg)
	said := func() (string, error) {
		t.Helper()
		var out strings.Builder
		before := testpkg.Snapshot(t, rec.Dir)
		err := ExitCheck(r.s, rec.ID, &out)
		if !maps.Equal(before, testpkg.Snapshot(t, rec.Dir)) {
			t.Error("exit check wrote into the request's folder")
		}
		return out.String(), err
	}
	refused := func(want ...string) {
		t.Helper()
		out, err := said()
		for _, w := range want {
			if err == nil || out != "" || !strings.Contains(err.Error(), w) {
				t.Errorf("want a refusal with %q: %q %v", w, out, err)
			}
		}
	}
	refused("factory free next --task " + rec.ID) // no step in flight
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	// no row here for the mirror: G1 to G5 judge a stage's required sections and T4 save.json, never `questions` or `exits`
	out, err := said() // before the first row
	for _, name := range r.led[0].Story.Required {
		if err == nil || !strings.Contains(out, name) {
			t.Errorf("before the first row %s is not named: %q %v", name, out, err)
		}
	}
	add := func(batch ...storyrecord.Draft) {
		t.Helper()
		testpkg.Ok(storyrecord.Add(r.s, rec.ID, "sources", "", batch))(t)
	}
	add(storyrecord.Draft{Section: "sources", Fields: map[string]any{"text": "the request"}})
	out, err = said()
	if err == nil {
		t.Error("a section is still missing:", out)
	}
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	returned := kindRows(testpkg.Ok(readRows(r.s, rec))(t), "gate_return")
	if len(returned) != 1 {
		t.Fatal("no return", returned)
	}
	if problems, _ := strs(returned[0]["problems"]); out != "- "+strings.Join(problems, "\n- ")+"\n" {
		t.Errorf("the check's lines are not the return's: %q\n%q", out, problems)
	}
	add(storyrecord.Draft{Section: "understanding", Empty: "no_understanding"}, storyrecord.Draft{Section: "requirements", Fields: map[string]any{"text": "a login works", "source": "SRC-1"}}, targetsRow(fence(listedBlock)))
	if out, err := said(); err != nil || !strings.HasPrefix(out, "nothing is missing") {
		t.Error("all there:", out, err)
	}
	stopped := testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "stop"))(t)
	if !strings.Contains(stopped, "stopped at: "+r.led[0].Label+"\n") {
		t.Errorf("stopped while it ran:\n%s", stopped)
	}
	refused("factory free next --task " + rec.ID)

	// a step at tests reads its own group (a's finding pays nothing of b's); the report shows T4's and opens the record first
	pkg, rec, r = story(t)
	findingsOnly(t, pkg)
	leadIt(t, r, rec, []string{"a", "b"}, "", func(step string, b drafts, _ *string) drafts {
		switch step {
		case "tests/b":
			if out, err := said(); err == nil || !strings.Contains(out, "findings") {
				t.Error("group b:", out, err)
			}
		case "report":
			if out, err := said(); err == nil || !strings.Contains(out, "save.json") {
				t.Error("the report:", out, err)
			}
			// fix round's edge 1: a problem that quotes a key-shaped word of save.json is printed masked, not dropped
			// The fixture's table knows one literal, which no line end can cross: the shipped table adds the Bearer shape.
			shipped, known := testpkg.Ok(secretrows.Load(r.s.Package))(t), r.s.Redact
			r.s.Redact = func(x string) string { return shipped(known(x)) }
			const key, token = "sk-SECRET1", "0123456789abcdef0123456789abcdef"
			for secret, level := range map[string]string{key: key, token: `Bearer\n` + token} {
				testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "save.json"), []byte(`{"tests":[{"level":"`+level+`","passed":-1}]}`), 0o600))
				if out, err := said(); err == nil || strings.Contains(out, secret) || !strings.Contains(out, "`passed` of `tests`") {
					t.Error("a secret in save.json:", out, err)
				}
			}
			r.s.Redact = known
			file := filepath.Join(rec.Dir, "record.yaml")
			good := testpkg.Ok(os.ReadFile(file))(t)
			testpkg.Must(t, os.WriteFile(file, []byte("{"), 0o600))
			refused("record.yaml", "factory record load --task "+rec.ID)
			testpkg.Must(t, os.WriteFile(file, good, 0o600))
		}
		return b
	})
	s, _ := host(t, "happy")
	rec, _ = begin(t, s)
	r.s = s
	refused("its gate runs at factory free next")
}

// Expected from: part T, N1-2: the record takes the texts the brief tells a stage to write for a build the product does not name.
func TestStoryNoBuildRow(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	testpkg.Must(t, os.MkdirAll(filepath.Join(rec.Dir, "evidence"), 0o755))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "evidence", "health.log"), []byte("up"), 0o600))
	testpkg.Ok(storyrecord.Add(r.s, rec.ID, "product", "", drafts{{Section: "runs", Fields: map[string]any{
		"purpose": "health", "command": "curl -sf qa/health", "run": rec.Rel + "/evidence/health.log", "exit_said": "0", "ended": "finished", "stand": "qa", "build": "unknown: the version route", "build_from": "the product names no build"}}}))(t)
}

// Expected from: part T, N2's table of states, N2-1 and N2-2: each state through ExitCheck, then through the door it names.
func TestStoryTargets(t *testing.T) {
	t.Parallel()
	const door = "the plan named here is the first stage's list"
	good, one := fence(listedBlock), fence(`[{"target":"LOGIN PAGE ","looks":2}]`)
	row := func(b string) []string { return []string{fence(b)} }
	for _, c := range []struct {
		name, stage, how string
		rows, want       []string // the stage's block rows in order; none wanted is a pass
	}{
		{"no block", "sources", "", []string{"- login page"}, []string{"needs `targets`"}},
		{"unclosed", "sources", "", []string{"```targets\n" + listedBlock}, []string{"needs `targets`"}},
		{"an empty list", "sources", "", row("[]"), []string{"needs `targets`"}},
		{"no main", "sources", "", row(`[{"name":"a","weight":"ordinary"}]`), []string{"0 main targets"}},
		{"blank, twice, no weight", "sources", "", row(`[{"name":"a","weight":"main"},{"name":" A","weight":"x"},{"name":"","weight":"main"},{"name":"b"}]`),
			[]string{"is named twice", "target 3 needs `name`", "target 'b': `weight`"}},
		{"an own weight", "sources", "", row(`[{"name":"a","weight":"main"},{"name":"b","weight":"critical"}]`), nil},
		{"withdrawn", "sources", "stale", []string{good}, []string{"needs `targets`"}},
		{"a broken last block", "sources", "", []string{good, fence("[")}, []string{"needs `targets`"}},
		{"a mended last block", "sources", "", []string{fence("["), good}, nil},
		{"no block", "product", "", []string{"looked at it"}, []string{"`findings of product` has no ```targets block"}},
		{"an empty account", "product", "", row("[]"), []string{"'login page'", "'login API'"}},
		{"one missing", "product", "", []string{one}, []string{"'login API'"}},
		{"looks as text", "product", "", row(`[{"target":"login page","looks":"3"},{"target":"login API","not_looked":"no stand"}]`), []string{"'login page'"}},
		{"renamed, and one of its own", "product", "", row(`[{"target":"sign in","looks":1},{"target":"login API","looks":1}]`), []string{"'login page'"}},
		{"reasons", "product", "", row(`[{"target":"login page","not_looked":"no stand"},{"target":"login API","looks":1},{"target":"more","looks":1}]`), nil},
		{"a broken last block", "product", "", []string{fence(accountBlock), fence("[")}, []string{"has no ```targets block"}},
		{"the list revised here", "product", "revise", nil, []string{"has no ```targets block"}},
		{"the list withdrawn here", "product", "stale", nil, []string{"has no ```targets block"}},
		{"only the earlier account", "plan", "", nil, []string{"`findings of plan` has no"}},
		{"no list", "plan", "no list", nil, nil},
		{"accounted", "plan", "", []string{fence(accountBlock)}, nil},
	} {
		t.Run(c.stage+" "+c.name, func(t *testing.T) {
			t.Parallel()
			r, rec, add := targetsAt(t, c.stage, c.how, c.rows)
			said := func() (string, error) {
				var out strings.Builder
				err := ExitCheck(r.s, rec.ID, &out)
				return out.String(), err
			}
			out, err := said()
			if len(c.want) == 0 && (err != nil || !strings.HasPrefix(out, "nothing is missing")) {
				t.Fatal("not a pass:", out, err)
			}
			for _, w := range c.want {
				if err == nil || !strings.Contains(out, w) || !strings.Contains(out, door) {
					t.Errorf("want %q with its door: %q %v", w, out, err)
				}
			}
			if c.name == "one missing" && strings.Contains(out, "'login page'") {
				t.Error("an accounted target is named:", out)
			}
			briefHasTargets(t, r, c.stage, c.how != "no list")
			if len(c.want) > 0 {
				add(c.stage, targetsOf(c.stage)...)
				if out, err := said(); err != nil {
					t.Error("the door does not open:", out, err)
				}
			}
		})
	}
}

// briefHasTargets: N2-3, a story with no list is handed no block; the first stage never is.
func briefHasTargets(t *testing.T, r *runner, stage string, listed bool) {
	t.Helper()
	i := testpkg.Ok(r.at(stage))(t)
	if stage != "sources" && strings.Contains(testpkg.Ok(r.stageText(r.led[i], 0))(t), "## The request's targets") != listed {
		t.Error("the block of targets in the brief")
	}
}

// targetsAt is a story with its step in flight at stage: the earlier stages' blocks, the stage's required rows, then its block
// rows in order; `how` withdraws them, revises the list's row at the stage, or leaves the story with no list.
func targetsAt(t *testing.T, stage, how string, blocks []string) (r *runner, rec Record, add func(string, ...storyrecord.Draft) []string) {
	t.Helper()
	own := map[string]drafts{
		"sources": {{Section: "sources", Fields: map[string]any{"text": "the request"}}, {Section: "understanding", Empty: "no_understanding"},
			{Section: "requirements", Fields: map[string]any{"text": "a login works", "source": "SRC-1"}}},
		"product": {{Section: "runs", Empty: "no_runs"}, {Section: "evidence", Empty: "no_evidence"}},
		"plan":    {{Section: "expectations", Empty: "no_expectations"}, {Section: "checks", Empty: "no_checks"}, {Section: "diff_hunks", Empty: "no_diff_hunks"}},
	}
	_, rec, r = story(t)
	add = func(at string, batch ...storyrecord.Draft) []string {
		return testpkg.Ok(storyrecord.Add(r.s, rec.ID, at, "", batch))(t)
	}
	add("sources", own["sources"]...)
	var list []string
	if stage != "sources" {
		add(stage, own[stage]...)
		if how != "no list" {
			list = add("sources", targetsOf("sources")...)
		}
	}
	if stage == "plan" {
		add("product", targetsOf("product")...)
	}
	for _, text := range blocks {
		list = add(stage, targetsRow(text))
	}
	switch how {
	case "stale":
		if stage != "sources" { // a broken newer row the first stage withdrew itself
			list = append(list, add("sources", targetsRow(fence("[")))...)
		}
		testpkg.Must(t, storyrecord.Stale(r.s, rec.ID, list, "withdrawn"))
	case "revise":
		testpkg.Ok(storyrecord.Revise(r.s, rec.ID, stage, "", list[0], targetsRow("more targets")))(t)
	}
	testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "stage_start", "stage": stage, "brief": "b", "attempt": 1}))
	return r, rec, add
}

// Expected from: part T, review fix 3: an account missed twice is one debt and the story goes on, also after a cut.
func TestStoryAccountDebt(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	inMode(t, rec, "comparison")
	n := 0
	leadIt(t, r, rec, nil, "", func(step string, b drafts, _ *string) drafts {
		if step != "product" {
			return b
		}
		if n++; n > 1 { // the one return: a row is written, still with no block
			return drafts{{Section: "findings", Fields: map[string]any{"text": "looked"}}}
		}
		return slices.DeleteFunc(b, func(d storyrecord.Draft) bool { return d.Section == "findings" })
	})
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	debts := func(rs []Row) (n int) {
		for _, d := range kindRows(rs, "debt") {
			n += btoi(strings.Contains(str(d["problem"]), "findings of product"))
		}
		return n
	}
	if lastState(rs) != "done" || count(rs, "gate_return") != 1 || count(rs, "stopped") != 0 || debts(rs) != 1 {
		t.Fatal(kinds(rs))
	}
	exits := testpkg.Ok(storyRecordOf(r.s, rec))(t).Live("exits")
	i := slices.IndexFunc(exits, func(x storyrecord.Item) bool { return x.Stage == "product" })
	if i < 0 || exits[i].Text("verdict") != "went_on" { // node 5, N5-8: the stage passed with a debt
		t.Error("the exits row of product:", i, exits)
	}
	p := filepath.Join(rec.Dir, rowsFile)
	lines := strings.SplitAfter(string(testpkg.Ok(os.ReadFile(p))(t)), "\n")
	i = slices.IndexFunc(lines, func(l string) bool {
		return strings.Contains(l, `"kind":"debt"`) && strings.Contains(l, "findings of product")
	})
	testpkg.Must(t, os.WriteFile(p, []byte(strings.Join(lines[:i], "")), 0o600))
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	if rs = testpkg.Ok(readRows(r.s, rec))(t); debts(rs) != 1 || count(rs, "dead_end")+count(rs, "stopped") != 0 {
		t.Error("after the cut:", kinds(rs))
	}
}

// card: C4-1

package free

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	storyrecord "factory/tools/record"
	"factory/tools/testpkg"
)

// withdraw stales the live rows of a group's sections, its checks among them, and names them.
func withdraw(t *testing.T, r *runner, rec Record, group string, sections ...string) (ids []string) {
	t.Helper()
	d := testpkg.Ok(storyRecordOf(r.s, rec))(t)
	for _, row := range d.Live("") {
		if slices.Contains(sections, row.Section) && (row.Group == group || row.Text("check_group") == group) {
			ids = append(ids, row.ID)
		}
	}
	if len(ids) > 0 {
		testpkg.Must(t, storyrecord.Stale(r.s, rec.ID, ids, "withdrawn"))
	}
	return ids
}

// reportDebts are the lines of the debts of stage report: a story of this fixture holds one of `sources` too.
func reportDebts(rs []Row) (lines string) {
	for _, row := range kindRows(rs, "debt") {
		if row["stage"] == "report" && !strings.HasPrefix(str(row["problem"]), "It cannot be shown which files") {
			lines += str(row["line"]) + "\n"
		}
	}
	return lines
}

// Expected from: node 5 (W-818CWD, D-129CWD 1, 2, 4), its tests N5-1, N5-1b, N5-2 and N5-3; "a needed row of any group is stale or missing".
func TestStoryEndReadsEveryGroup(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, mode, at, group string // at the step `at`, the needed row of `group` goes
		sections              []string
		add                   drafts
		list, mend            bool // the report leaves an open question; the report withdraws the group's check after the return
	}{
		{"stale", "live", "tests/b", "a", []string{"findings"}, nil, false, false},
		{"stale with its check", "live", "tests/b", "a", []string{"findings", "checks"}, nil, false, false},
		{"never led", "live", "reds", "c", nil, drafts{checkOf("c")}, false, false},
		{"stale, comparison", "comparison", "tests/b", "a", []string{"findings"}, nil, false, false},
		{"stale, an answered list", "live", "tests/b", "a", []string{"findings"}, nil, true, false},
		{"stale, a new line after the answer", "live", "tests/b", "a", []string{"findings"}, nil, true, false},
		{"never led, then withdrawn", "live", "reds", "c", nil, drafts{checkOf("c")}, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			pkg, rec, r := story(t)
			findingsOnly(t, pkg)
			inMode(t, rec, c.mode)
			said, reports, gone := "", 0, []string(nil)
			fresh := c.name == "stale, a new line after the answer" // given back once more, as no brief said it
			walk := func(step string, b drafts, save *string) drafts {
				if step == "report" {
					if reports++; reports == 1 {
						var out strings.Builder
						if err := ExitCheck(r.s, rec.ID, &out); err == nil { // save.json is not written yet
							t.Error("exit check at report:", out.String())
						}
						said = out.String()
					}
					if c.list { // asked until the person answers, then taken in
						field := `"questions_open":[{"title":"cart","text":"Keep it?","waits_for":"owner"}],`
						if reports > 2 {
							field = `"answers":[{"question":"1"}],`
						}
						*save = strings.Replace(*save, `"answer"`, field+`"answer"`, 1)
					}
					if fresh && reports == 3 { // the answer's turn
						withdraw(t, r, rec, "b", "findings")
					}
					if c.mend && reports == 2 {
						withdraw(t, r, rec, c.group, "checks")
					}
				}
				if step != c.at {
					return b
				}
				gone = withdraw(t, r, rec, c.group, c.sections...)
				return append(b, c.add...)
			}
			leadIt(t, r, rec, []string{"a", "b"}, "", walk)
			if c.list {
				saidQ(t, r.s, rec, 1, "yes")
				leadIt(t, r, rec, []string{"a", "b"}, "", walk)
			}
			rs := testpkg.Ok(readRows(r.s, rec))(t)
			if lastState(rs) != "done" || count(rs, "gate_return") != 1+btoi(fresh) || count(rs, "stopped") != 0 {
				t.Fatalf("want one return per line, then the report taken: %v %v", kinds(rs), stateRow(rs)["why"])
			}
			problems, _ := strs(kindRows(rs, "gate_return")[0]["problems"])
			if len(problems) == 0 || !strings.Contains(said, "- "+problems[0]+"\n") {
				t.Errorf("exit check does not print the gate's line:\n%q\n%q", said, problems)
			}
			debts, verdict := reportDebts(rs), "went_on"
			status := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t)
			want := []string{r.led[3].Label + " " + c.group + ": ", "findings"}
			if c.name == "stale" {
				want = append(want, gone[0])
			}
			if c.mend {
				want, verdict = nil, "met"
				if debts != "" {
					t.Error("a line put right is a debt:", debts)
				}
			}
			for _, part := range want {
				if !strings.Contains(debts, part) || !strings.Contains(status, "debt: "+r.led[len(r.led)-1].Label+": "+want[0]) {
					t.Errorf("the debt lacks %q: %s\n%s", part, debts, status)
				}
			}
			exits := testpkg.Ok(storyRecordOf(r.s, rec))(t).Live("exits")
			if got := exits[len(exits)-1].Text("verdict"); got != verdict {
				t.Errorf("the report's exits row says %q, want %q", got, verdict)
			}
		})
	}
}

// Expected from: node 5, N5-6: a form problem of the report ends as before (seams R1), beside a group's line too.
func TestStoryEndWithAFormProblemBesideAGroupLine(t *testing.T) {
	t.Parallel()
	pkg, rec, r := story(t)
	findingsOnly(t, pkg)
	leadIt(t, r, rec, []string{"a", "b"}, "", func(step string, b drafts, save *string) drafts {
		if step == "tests/b" {
			withdraw(t, r, rec, "a", "findings")
		}
		*save = `{"answer":"final message","path":[{"action":"story","pages":["report"],"gap":"none"}]}`
		return b
	})
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	if why := str(stateRow(rs)["why"]); lastState(rs) != "dead_end" || !strings.Contains(why, "`verdict`") || strings.Contains(why, "tests a: ") {
		t.Fatal(kinds(rs), why)
	}
	testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "retry"))(t)
	leadIt(t, r, rec, []string{"a", "b"}, "")
	if rs = testpkg.Ok(readRows(r.s, rec))(t); lastState(rs) != "done" || count(rs, "gate_return") != 1 || !strings.Contains(reportDebts(rs), "tests a: ") {
		t.Error("after the retry:", kinds(rs), stateRow(rs)["why"], reportDebts(rs))
	}
}

// Expected from: node 5, N5-7: a cut between the gate row and the debts, the line's words changed since.
func TestStoryEndDebtsAfterACut(t *testing.T) {
	t.Parallel()
	pkg, rec, r := story(t)
	findingsOnly(t, pkg)
	leadIt(t, r, rec, []string{"a", "b"}, "", func(step string, b drafts, _ *string) drafts {
		if step == "tests/b" {
			withdraw(t, r, rec, "a", "findings")
		}
		return b
	})
	p := filepath.Join(rec.Dir, rowsFile)
	lines := strings.SplitAfter(string(testpkg.Ok(os.ReadFile(p))(t)), "\n")
	i := slices.IndexFunc(lines, func(l string) bool {
		return strings.Contains(l, `"kind":"gate"`) && strings.Contains(l, `"stage":"report"`)
	})
	cut := strings.Join(lines[:i], "") + strings.ReplaceAll(lines[i], "way out: ", "way out: changed ")
	testpkg.Must(t, os.WriteFile(p, []byte(cut), 0o600))
	for i := range 2 {
		if _, err := say(t, r.s, "next", "--task", rec.ID); (err != nil) != (i > 0) { // the second finds the story ended
			t.Fatal("next:", i, err)
		}
		rs := testpkg.Ok(readRows(r.s, rec))(t)
		var problems []string
		for _, row := range kindRows(rs, "debt") {
			if row["stage"] == "report" && !strings.HasPrefix(str(row["problem"]), "It cannot be shown which files") {
				problems = append(problems, str(row["problem"]))
			}
		}
		if lastState(rs) != "done" || count(rs, "dead_end") != 0 || len(problems) != 1 || !strings.Contains(problems[0], "way out: changed ") {
			t.Fatal(kinds(rs), problems)
		}
	}
}

// Expected from: the code verdict on Q51 and Q53, inputs A, C and D; node 5, N5-4: what was refused is taken with a debt.
func TestStoryEndAfterAChangeAtReds(t *testing.T) {
	t.Parallel()
	revise := func(t *testing.T, r *runner, rec Record) string {
		t.Helper()
		d := testpkg.Ok(storyRecordOf(r.s, rec))(t)
		i := slices.IndexFunc(d.Rows, func(row storyrecord.Item) bool {
			return row.Section == "findings" && row.Stage == "tests" && row.Group == "a"
		})
		return testpkg.Ok(storyrecord.Revise(r.s, rec.ID, "reds", "", d.Rows[i].ID, storyrecord.Draft{Section: "findings", Fields: map[string]any{"text": "repaired"}}))(t)
	}
	for _, c := range []struct {
		name string
		act  func(t *testing.T, r *runner, rec Record) (add drafts, debt []string) // debt: what the debt's line names; none: no debt
	}{
		{"A: a row revised", func(t *testing.T, r *runner, rec Record) (drafts, []string) {
			revise(t, r, rec)
			return nil, nil
		}},
		{"C: every check withdrawn", func(t *testing.T, r *runner, rec Record) (drafts, []string) {
			testpkg.Must(t, storyrecord.Stale(r.s, rec.ID, []string{"CHK-1"}, "out of scope"))
			return nil, nil
		}},
		{"the correction withdrawn", func(t *testing.T, r *runner, rec Record) (drafts, []string) {
			id := revise(t, r, rec)
			testpkg.Must(t, storyrecord.Stale(r.s, rec.ID, []string{id}, "gone"))
			return nil, []string{"tests a: ", "(withdrawn: " + id + ")"}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			pkg, rec, r := story(t)
			findingsOnly(t, pkg)
			var want []string
			leadIt(t, r, rec, []string{"a"}, "", func(step string, b drafts, _ *string) drafts {
				if step != "reds" {
					return b
				}
				add, debt := c.act(t, r, rec)
				want = debt
				return append(b, add...)
			})
			rs := testpkg.Ok(readRows(r.s, rec))(t)
			debts := reportDebts(rs)
			if lastState(rs) != "done" || count(rs, "gate_return") != btoi(want != nil) || (debts != "") != (want != nil) {
				t.Fatal(kinds(rs), stateRow(rs)["why"], debts)
			}
			for _, part := range want {
				if !strings.Contains(debts, part) {
					t.Errorf("the debt lacks %q: %s", part, debts)
				}
			}
		})
	}
}

// Expected from: the re-review of Q51, finding N1 (input G in two modes, the sole row); its dispatch's `otherwise` (both rows).
func TestStoryEndWithARowMadeTheEmptyWord(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, mode string
		checks     []string
		two        bool              // group a writes two findings
		emptied    map[string]string // step: the finding it revises into the empty word
	}{
		{"G: one of two", "live", []string{"a"}, true, map[string]string{"reds": "FND-1"}},
		{"G: one of two", "night", []string{"a"}, true, map[string]string{"reds": "FND-1"}},
		{"the sole row", "live", []string{"a"}, false, map[string]string{"reds": "FND-1"}},
		{"both rows", "live", []string{"a", "b"}, true, map[string]string{"tests/b": "FND-1", "reds": "FND-2"}},
	} {
		t.Run(c.name+", "+c.mode, func(t *testing.T) {
			t.Parallel()
			pkg, rec, r := story(t)
			findingsOnly(t, pkg)
			inMode(t, rec, c.mode)
			leadIt(t, r, rec, c.checks, "", func(step string, b drafts, _ *string) drafts {
				if step == "tests/a" && c.two {
					return append(b, b...)
				}
				if id := c.emptied[step]; id != "" {
					stage, group, _ := strings.Cut(step, "/")
					testpkg.Ok(storyrecord.Revise(r.s, rec.ID, stage, group, id, storyrecord.Draft{Section: "findings", Empty: "no_findings"}))(t)
				}
				if step == "tests/b" { // the empty word is b's whole answer
					return nil
				}
				return b
			})
			if rs := testpkg.Ok(readRows(r.s, rec))(t); lastState(rs) != "done" || count(rs, "saved") != 1 || count(rs, "gate_return") != 0 {
				t.Error("want done and saved:", kinds(rs), stateRow(rs)["why"])
			}
		})
	}
}

// Expected from: seams Q53; the labels are stages.yaml's rows.
func TestStoryStopAtACeiling(t *testing.T) {
	t.Parallel()
	const done = "Done so far: sources and requirements, product look, test plan, tests a."
	// b's step is silent, so the fifth hand-out is b's first and the sixth is b's once more
	for max, at := range map[string]string{"4": "stopped at: tests\n", "5": "stopped at: tests b\n"} {
		pkg, rec, r := story(t)
		findingsOnly(t, pkg)
		testpkg.Ok(say(t, r.s, "ceiling", "--set", "stages="+max, "--task", rec.ID))(t)
		leadIt(t, r, rec, []string{"a", "b"}, "tests/b")
		rs := testpkg.Ok(readRows(r.s, rec))(t)
		if q := str(stateRow(rs)["question"]); !strings.Contains(q, done) {
			t.Errorf("max %s: the question lacks %q: %s", max, done, q)
		}
		testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "stop"))(t)
		if status := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t); !strings.Contains(status, at) {
			t.Errorf("max %s: status lacks %q:\n%s", max, at, status)
		}
	}
}

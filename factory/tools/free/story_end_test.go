// card: C4-1

package free

import (
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	storyrecord "factory/tools/record"
	"factory/tools/testpkg"
)

// Expected from: seams Q51's test row; its invariant "a needed row of any group is stale or missing".
func TestStoryEndReadsEveryGroup(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, at, group string // at the step `at`, the needed row of `group` goes
		sections        []string
		add             drafts
	}{
		{"stale", "tests/b", "a", []string{"findings"}, nil},
		{"stale with its check", "tests/b", "a", []string{"findings", "checks"}, nil},
		{"never led", "reds", "c", nil, drafts{checkOf("c")}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			pkg, rec, r := story(t)
			findingsOnly(t, pkg)
			said := ""
			walk := func(step string, b drafts, _ *string) drafts {
				if step == "report" {
					var out strings.Builder
					if err := ExitCheck(r.s, rec.ID, &out); err == nil { // save.json is not written yet
						t.Error("exit check at report:", out.String())
					}
					said = out.String()
				}
				if step != c.at {
					return b
				}
				var ids []string
				d := testpkg.Ok(storyRecordOf(r.s, rec))(t)
				for _, row := range d.Live("") {
					if slices.Contains(c.sections, row.Section) && (row.Group == c.group || row.Text("check_group") == c.group) {
						ids = append(ids, row.ID)
					}
				}
				if len(ids) > 0 {
					testpkg.Must(t, storyrecord.Stale(r.s, rec.ID, ids, "withdrawn"))
				}
				return append(b, c.add...)
			}
			leadIt(t, r, rec, []string{"a", "b"}, "", walk)
			rs := testpkg.Ok(readRows(r.s, rec))(t)
			why, want := str(stateRow(rs)["why"]), r.led[3].Label+" "+c.group+": "
			if lastState(rs) != "dead_end" || count(rs, "gate_return") != 1 || !strings.Contains(why, want) || !strings.Contains(why, "findings") {
				t.Fatalf("want a refused report naming %q: %v %s", want, kinds(rs), why)
			}
			if c.name == "stale" && !strings.Contains(why, "FND-1") {
				t.Error("the withdrawn row is not named:", why)
			}
			problems, _ := strs(kindRows(rs, "gate_return")[0]["problems"])
			if len(problems) == 0 || !strings.Contains(said, "- "+problems[0]+"\n") {
				t.Errorf("exit check does not print the gate's line:\n%q\n%q", said, problems)
			}
			// the row given back in its own group: the report's gate passes
			testpkg.Ok(storyrecord.Add(r.s, rec.ID, "tests", c.group, drafts{{Section: "findings", Fields: map[string]any{"text": "again"}}}))(t)
			testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "retry"))(t)
			leadIt(t, r, rec, []string{"a", "b"}, "")
			if rs = testpkg.Ok(readRows(r.s, rec))(t); lastState(rs) != "done" {
				t.Error("the row given back:", kinds(rs), stateRow(rs)["why"])
			}
		})
	}
}

// Expected from: the code verdict on Q51 and Q53, inputs A, C and D and its "withdrawn later is still refused and named".
func TestStoryEndAfterAChangeAtReds(t *testing.T) {
	t.Parallel()
	revise := func(t *testing.T, s local.Store, id string) {
		testpkg.Ok(storyrecord.Revise(s, id, "reds", "", "FND-1", storyrecord.Draft{Section: "findings", Fields: map[string]any{"text": "repaired"}}))(t)
	}
	for _, c := range []struct {
		name   string
		checks []string
		act    func(t *testing.T, s local.Store, id string) drafts
		why    []string // what the refused report names; none: done
		retry  string   // the check the report's step withdraws after `retry`
	}{
		{"A: a row revised", []string{"a"}, func(t *testing.T, s local.Store, id string) drafts {
			revise(t, s, id)
			return nil
		}, nil, ""},
		{"C: every check withdrawn", []string{"a"}, func(t *testing.T, s local.Store, id string) drafts {
			testpkg.Must(t, storyrecord.Stale(s, id, []string{"CHK-1"}, "out of scope"))
			return nil
		}, nil, ""},
		{"the correction withdrawn", []string{"a"}, func(t *testing.T, s local.Store, id string) drafts {
			revise(t, s, id)
			testpkg.Must(t, storyrecord.Stale(s, id, []string{"FND-2"}, "gone"))
			return nil
		}, []string{"tests a: ", "(withdrawn: FND-2)"}, ""},
		{"D: a group never led", []string{"a", "b"}, func(*testing.T, local.Store, string) drafts {
			return drafts{checkOf("c")}
		}, []string{"tests c: ", "factory record stale"}, "CHK-3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			pkg, rec, r := story(t)
			findingsOnly(t, pkg)
			leadIt(t, r, rec, c.checks, "", func(step string, b drafts, _ *string) drafts {
				if step != "reds" {
					return b
				}
				return append(b, c.act(t, r.s, rec.ID)...)
			})
			rs := testpkg.Ok(readRows(r.s, rec))(t)
			want := "done"
			if c.why != nil {
				want = "dead_end"
			}
			if lastState(rs) != want {
				t.Fatal("want", want, kinds(rs), stateRow(rs)["why"])
			}
			for _, part := range c.why {
				if why := str(stateRow(rs)["why"]); !strings.Contains(why, part) {
					t.Errorf("the refusal lacks %q: %s", part, why)
				}
			}
			if c.retry == "" {
				return
			}
			testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "retry"))(t)
			leadIt(t, r, rec, c.checks, "", func(_ string, b drafts, _ *string) drafts {
				testpkg.Must(t, storyrecord.Stale(r.s, rec.ID, []string{c.retry}, "not led"))
				return b
			})
			if rs = testpkg.Ok(readRows(r.s, rec))(t); lastState(rs) != "done" {
				t.Error("the named way:", kinds(rs), stateRow(rs)["why"])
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

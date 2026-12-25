// card: C4-1

package free

import (
	"slices"
	"strings"
	"testing"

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

// card: L-335JGZ

package free

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	storyrecord "factory/tools/record"
	"factory/tools/testpkg"
)

// marked is a critic's finding with the mark, and the method when one is given.
func marked(mark, method string) storyrecord.Draft {
	f := map[string]any{"mark": mark, "text": "seen: " + mark}
	if method != "" {
		f["method"] = method
	}
	return storyrecord.Draft{Section: "findings", Fields: f}
}

// openOf is the id of the first live finding marked open.
func openOf(t *testing.T, r *runner, rec Record) string {
	t.Helper()
	for _, f := range testpkg.Ok(storyrecord.Load(r.s, rec.ID))(t).Live("findings") {
		if f.Text("mark") == "open" {
			return f.ID
		}
	}
	t.Fatal("no open finding")
	return ""
}

// wordsOf is, per stage, the `critic` and `rounds` of its exits row.
func wordsOf(t *testing.T, r *runner, rec Record) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, row := range testpkg.Ok(storyrecord.Load(r.s, rec.ID))(t).Live("exits") {
		out[row.Stage] = row.Text("critic") + " " + row.Text("rounds")
	}
	return out
}

// Expected from: critic spec 1.1, 4.4, 8 (T1); W-482XPQ: a finding is no dead end and holds no gate.
func TestCriticRounds(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		settledAt     int // the reading that marks the finding fixed; 0: none
		rounds, steps string
	}{
		{0, "2", "plan plan? plan! plan? plan! plan? tests/all tests/all? reds report report?"},
		{2, "1", "plan plan? plan! plan? tests/all tests/all? reds report report?"},
	} {
		_, rec, r := criticStory(t)
		reads, id := 0, ""
		steps, out := leadIt(t, r, rec, nil, "", func(step string, b []storyrecord.Draft, _ *string) []storyrecord.Draft {
			switch {
			case step == "plan?":
				if reads++; reads == c.settledAt {
					testpkg.Ok(storyrecord.Revise(r.s, rec.ID, "plan", "", id, marked("fixed", "independent")))(t)
					return nil
				}
				return []storyrecord.Draft{marked("open", "independent")}
			case step == "plan!":
				if id = openOf(t, r, rec); c.settledAt == 0 { // a fix worker that was cut: not handed again
					return nil
				}
				return []storyrecord.Draft{{Section: "findings", Fields: map[string]any{"about": id, "text": "repaired"}}}
			case strings.HasSuffix(step, "?"):
				return []storyrecord.Draft{marked("note", "independent")}
			}
			return b
		})
		rs := testpkg.Ok(readRows(r.s, rec))(t)
		if got := strings.Join(steps, " "); got != "sources product "+c.steps || lastState(rs) != "done" || count(rs, "dead_end") != 0 {
			t.Fatal(got, kinds(rs), out)
		}
		if got := wordsOf(t, r, rec); got["plan"] != "independent "+c.rounds || got["sources"] != "none 0" {
			t.Error(c.rounds, got)
		}
		later := briefOf(t, rec, rs, "plan", 0)
		if !strings.Contains(later, "This is a later reading") || !strings.Contains(later, id) || strings.Contains(later, "factory free ask") {
			t.Error("a later reading's brief:", later)
		}
		if told := strings.Contains(briefOf(t, rec, rs, "reds", 0), "left these findings open: "); told != (c.settledAt == 0) {
			t.Error("what is unsettled travels:", c.rounds, told)
		}
	}
}

// Expected from: critic spec 1.2 and 8 (T3): silence is never approval; a probe's method word counts for neither.
func TestCriticSilent(t *testing.T) {
	t.Parallel()
	probe := marked("note", "value")
	for _, c := range []struct {
		silent, steps string
		want          map[string]string
	}{
		{"plan?", "plan plan? plan? tests/all tests/all? reds report report?", map[string]string{"plan": "silent 0", "tests": "not_independent 0", "report": "independent 0"}},
		{"report?", "plan plan? tests/all tests/all? reds report report? report?", map[string]string{"plan": "independent 0", "tests": "not_independent 0", "report": "silent 0"}},
	} {
		_, rec, r := criticStory(t)
		steps, out := leadIt(t, r, rec, nil, "", func(step string, b []storyrecord.Draft, _ *string) []storyrecord.Draft {
			switch {
			case !strings.HasSuffix(step, "?"):
				return b
			case step == c.silent:
				return nil
			case step == "tests/all?" && c.silent == "report?": // one such word is enough
				return []storyrecord.Draft{marked("note", "not_independent"), marked("note", "independent")}
			case step == "tests/all?":
				return []storyrecord.Draft{marked("travels", "")}
			}
			return []storyrecord.Draft{marked("note", "independent"), probe}
		})
		if got := strings.Join(steps, " "); got != "sources product "+c.steps {
			t.Fatal(got, out)
		}
		if again := briefOf(t, rec, testpkg.Ok(readRows(r.s, rec))(t), strings.TrimSuffix(c.silent, "?"), 0); !strings.Contains(again, "left this step unfinished") {
			t.Error("a critic handed again is not told why:", again)
		}
		got := wordsOf(t, r, rec)
		for stage, want := range c.want {
			if got[stage] != want {
				t.Error(c.silent, stage, got[stage])
			}
		}
		if strings.Contains(out, "nobody but its author read this report") != (c.silent == "report?") {
			t.Error("the end's line on a silent report critic:", out)
		}
	}
}

// Expected from: critic spec 3, 4.4 (door) and 8 (T4).
func TestCriticAtReport(t *testing.T) {
	t.Parallel()
	_, rec, r := criticStory(t)
	steps, out := leadIt(t, r, rec, nil, "", func(step string, b []storyrecord.Draft, save *string) []storyrecord.Draft {
		switch {
		case step == "report":
			*save = strings.Replace(*save, "{", `{"questions_open":["which user?"],`, 1)
		case step == "report?":
			return []storyrecord.Draft{marked("open", "independent")}
		case strings.HasSuffix(step, "?"):
			return []storyrecord.Draft{marked("note", "independent")}
		}
		return b
	})
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	if !strings.HasSuffix(strings.Join(steps, " "), "report report? report! report? report! report?") || !answerGiven(rs) {
		t.Fatal("the list goes out after the critic:", steps, kinds(rs), out)
	}
	const open = "a second reader's finding is still open: seen: open"
	if status := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t); !strings.Contains(status, open) {
		t.Error("status at the wait:", status)
	}
	n := strconv.Itoa(testpkg.Ok(questionsOf(r.s, rec, rs))(t)[0].N)
	testpkg.Ok(say(t, r.s, "said", "--task", rec.ID, "--question", n, "--file", wordsFile(t, "the admin")))(t)
	turn := testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	if !strings.HasPrefix(turn, "Give this brief file") {
		t.Error("the answer turn is not the critic's:", turn)
	}
	save := `{"answer":"final message","answers":[{"question":"` + n + `"}],"verdict":{"word":"ready","why":"x"},"path":[{"action":"story","pages":["report"],"gap":"none"}]}`
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "save.json"), []byte(save), 0o600))
	out = testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	rs = testpkg.Ok(readRows(r.s, rec))(t)
	if lastState(rs) != "done" || !strings.Contains(out, open) || num(lastStart(rs, "report"), "critic") != 0 {
		t.Fatal("after the answer turn:", kinds(rs), out)
	}
	r.critic = 1 // a report returned after that turn is read again
	if brief := testpkg.Ok(r.brief(r.led[len(r.led)-1], 0))(t); strings.Contains(brief, "you take the answers in") {
		t.Error("a critic is told to take the answers in:", brief)
	}
	// after a dead end and a retry the count starts anew; what an earlier critic left open is still named
	again := append(rs, Row{"kind": "stage_start", "stage": "report", "critic": 1.0, "seq": 1000.0})
	if rd := testpkg.Ok(r.readingOf(r.led[len(r.led)-1], again, testpkg.Ok(storyrecord.Load(r.s, rec.ID))(t)))(t); len(rd.open) != 0 || len(rd.left) != 4 { // its three, and the silent one
		t.Error("an older open finding is lost at the end:", rd)
	}
}

// Expected from: critic spec 4.4 and 8 (T7): work rewritten after a reading is owed a new one.
func TestCriticAfterReturn(t *testing.T) {
	t.Parallel()
	_, rec, r := criticStory(t)
	ask, said := talk(t, r, rec)
	reads := 0
	steps, out := leadIt(t, r, rec, nil, "", func(step string, b []storyrecord.Draft, save *string) []storyrecord.Draft {
		if step == "report?" {
			reads++
		} else if step == "report" && reads == 0 {
			ask("meant to blink?", "--bug")
			said("1", "no")
		}
		switch {
		case step == "report":
			*save = `{"answer":"final message","verdict":{"word":"ready","why":"x"},"path":[{"action":"story","pages":["report"],"gap":"none"}]}`
		case step == "report?" && reads == 1: // the report's step left a question, answered since
			return []storyrecord.Draft{marked("open", "independent")}
		case step == "report?" && reads == 2: // settles it, and breaks the file
			*save = "{"
			testpkg.Ok(storyrecord.Revise(r.s, rec.ID, "report", "", openOf(t, r, rec), marked("fixed", "independent")))(t)
			return nil
		case step == "report?":
			return nil
		case strings.HasSuffix(step, "?"):
			return []storyrecord.Draft{marked("note", "independent")}
		}
		return b
	})
	if !strings.HasSuffix(strings.Join(steps, " "), "report report? report! report? report report? report?") || wordsOf(t, r, rec)["report"] != "silent 1" {
		t.Fatal(steps, wordsOf(t, r, rec), out)
	}
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	for _, row := range kindRows(rs, "stage_start") {
		if (num(row, "critic") > 0 || num(row, "fix") == 0) && row["bug_answer"] != nil {
			t.Error("the reply goes to the next performer, the fix round, never to a critic:", row)
		}
	}
	if brief := briefOf(t, rec, rs, "report", 0); strings.Contains(brief, "This is a later reading") {
		t.Error("with no finding open the whole report is read again:", brief)
	}
}

// Expected from: critic spec 6 (E7, E16) and 8 (T6).
func TestCriticInFlight(t *testing.T) {
	t.Parallel()
	_, rec, r := criticStory(t)
	steps, out := leadIt(t, r, rec, nil, "", func(step string, b []storyrecord.Draft, _ *string) []storyrecord.Draft {
		switch {
		case step == "plan": // an older record: a performer was offered `mark` then
			return append(b, marked("open", ""))
		case step == "plan?": // a critic that quotes a targets block
			quoted := marked("note", "independent")
			quoted.Fields["text"] = fence(`[]`)
			return []storyrecord.Draft{quoted}
		case strings.HasSuffix(step, "?"):
			return []storyrecord.Draft{marked("note", "independent")}
		}
		return b
	})
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	if got := strings.Join(steps, " "); strings.Contains(got, "!") || count(rs, "gate_return") != 0 {
		t.Fatal("an older mark opens a round, or a quoted block is the stage's:", got, out)
	}
	if brief := briefOf(t, rec, rs, "reds", 0); !strings.Contains(brief, "left these findings open: "+openOf(t, r, rec)) {
		t.Error("an older mark is not named:", brief)
	}
}

// Expected from: critic spec 3, a ceiling at the critic's hand-out: after go_on the critic is handed, the plan is not run again.
func TestCriticAtACeiling(t *testing.T) {
	t.Parallel()
	_, rec, r := criticStory(t)
	testpkg.Ok(say(t, r.s, "ceiling", "--set", "stages=3", "--task", rec.ID))(t)
	leadIt(t, r, rec, nil, "")
	testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "go_on"))(t)
	if steps, out := leadIt(t, r, rec, nil, ""); steps[0] != "plan?" {
		t.Error(steps, out)
	}
}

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

// firstBrief is the first brief handed for a stage: its performer's.
func firstBrief(t *testing.T, rec Record, rs []Row, stage string) string {
	t.Helper()
	for _, row := range kindRows(rs, "stage_start") {
		if row["stage"] == stage {
			return string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, str(row["brief"]))))(t))
		}
	}
	t.Fatal("no brief for", stage)
	return ""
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
				id = openOf(t, r, rec)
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
		if told := strings.Contains(firstBrief(t, rec, rs, "tests"), "left these findings open: "); told != (c.settledAt == 0) {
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
		{"report?", "plan plan? tests/all tests/all? reds report report? report?", map[string]string{"plan": "independent 0", "report": "silent 0"}},
	} {
		_, rec, r := criticStory(t)
		steps, out := leadIt(t, r, rec, nil, "", func(step string, b []storyrecord.Draft, _ *string) []storyrecord.Draft {
			switch {
			case !strings.HasSuffix(step, "?"):
				return b
			case step == c.silent:
				return nil
			case step == "tests/all?":
				return []storyrecord.Draft{marked("travels", "")}
			}
			return []storyrecord.Draft{marked("note", "independent"), probe}
		})
		if got := strings.Join(steps, " "); got != "sources product "+c.steps {
			t.Fatal(got, out)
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
}

// Expected from: critic spec 4.4 and 8 (T7): work rewritten after a reading is owed a new one.
func TestCriticAfterReturn(t *testing.T) {
	t.Parallel()
	_, rec, r := criticStory(t)
	broken := false
	steps, out := leadIt(t, r, rec, nil, "", func(step string, b []storyrecord.Draft, save *string) []storyrecord.Draft {
		switch {
		case step == "report":
			*save = `{"answer":"final message","verdict":{"word":"ready","why":"x"},"path":[{"action":"story","pages":["report"],"gap":"none"}]}`
		case step == "report?" && !broken:
			broken, *save = true, "{"
			return []storyrecord.Draft{marked("note", "independent")}
		case step == "report?":
			return nil
		case strings.HasSuffix(step, "?"):
			return []storyrecord.Draft{marked("note", "independent")}
		}
		return b
	})
	if !strings.HasSuffix(strings.Join(steps, " "), "report report? report report? report?") || wordsOf(t, r, rec)["report"] != "silent 0" {
		t.Fatal(steps, wordsOf(t, r, rec), out)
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
	if brief := firstBrief(t, rec, rs, "tests"); !strings.Contains(brief, "left these findings open: "+openOf(t, r, rec)) {
		t.Error("an older mark is not named:", brief)
	}
}

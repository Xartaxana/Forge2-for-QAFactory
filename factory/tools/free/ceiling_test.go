// card: L-589NRG

package free

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"factory/tools/local"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// Expected from: spec r4, "Tests of N2" rows 2, 3, 6, 7, 9, and the words of its part_why_ceiling table.
func TestCeilingWordOrder(t *testing.T) {
	t.Parallel()
	s := fixture(t, "")
	rec, _ := record(t, s, "start@0 waiting@0 ceiling@-") // a waiting request spends no time, however slow the run; the nameless word gives one note
	spent := func(of string) string {
		return "\nceiling: time at work: 0s of 5h35m0s (the factory's default)\nceiling: steps handed out: 0 of " + of + "\nfree: 1 ceiling line(s) in " + rec.Rel + "/stages.jsonl cannot be read and hold nothing"
	}
	for _, c := range [][]string{
		{"work_s=default", "", "time at work: at most 5h35m0s (the factory's default)"},
		{"stages=default", "", "steps handed out: at most 110 (the factory's default)"},
		{"stages=50", "", "steps handed out: at most 50 (the person's word for this project)"},
		{"stages=30", rec.ID, "steps handed out: at most 30 (the person's word for this request)" + spent("30 (the person's word for this request)")},
		{"stages=default", rec.ID, "steps handed out: at most 50 (the person's word for this project)" + spent("50 (the person's word for this project)")},
		{"stages=default", "", "steps handed out: at most 110 (the factory's default)"},
	} {
		args := []string{"ceiling", "--set", c[0]}
		if c[1] != "" {
			args = append(args, "--task", c[1])
		}
		if out, err := say(t, s, args...); err != nil || out != c[2]+"\n" {
			t.Errorf("%v: %q %v", args, out, err)
		}
	}
}

func TestCeilingRefusedWords(t *testing.T) {
	t.Parallel()
	s := fixture(t, "")
	rec := staged(t, s, "live")
	const number = "free: a ceiling is a whole number from 1 to 1000000000, or the word default"
	const unknown = `free: no ceiling is named "nope"; the names: work_s, stages`
	before := testpkg.Snapshot(t, s.Work)
	refused := func(want string, args []string) {
		for _, more := range [][]string{nil, {"--task", rec.ID}} {
			all := append(append([]string{"ceiling"}, more...), args...)
			if out, err := say(t, s, all...); err == nil || !strings.Contains(err.Error(), want) || out != "" {
				t.Errorf("%v: %q %v", all, out, err)
			}
		}
	}
	refused(unknown, []string{"--set", "nope=5"})
	refused("a required flag is missing: --set;", nil)
	for _, set := range []string{"stages", "stages=", "stages=0", "stages=-1", "stages=+5", "stages=1.5", "stages=ten", "stages=1000000001", "stages=18446744073709551616"} {
		refused(number, []string{"--set", set})
	}
	if !maps.Equal(before, testpkg.Snapshot(t, s.Work)) {
		t.Errorf("a refusal wrote")
	}
	for _, n := range []string{"1", "1000000000"} {
		if out, err := say(t, s, "ceiling", "--set", "stages="+n); err != nil || !strings.Contains(out, "at most "+n+" (") {
			t.Errorf("%s: %q %v", n, out, err)
		}
	}
	short := fixture(t, testpkg.Package(t))
	data := filepath.Join(short.Package, "data", "assignments.yaml")
	text := strings.Replace(string(testpkg.Ok(os.ReadFile(data))(t)), `"no step yet",`, "", 1)
	testpkg.Must(t, os.WriteFile(data, []byte(text), 0o600))
	if _, err := say(t, short, "ceiling", "--set", "stages=7"); err == nil || len(testpkg.Snapshot(t, short.Work)) != 0 {
		t.Errorf("a short text row wrote: %v %v", testpkg.Snapshot(t, short.Work), err)
	}
}

// stagesHeld is the steps ceiling that holds, whose word it is, and the notes.
func stagesHeld(t *testing.T, s local.Store, rec Record) (int, int, string) {
	t.Helper()
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	rs := testpkg.Ok(readRows(s, rec))(t)
	list, notes, err := ceilings(s, items, rec, rs)
	testpkg.Must(t, err)
	if len(list) != 2 || list[1].Name != "stages" {
		t.Fatalf("%v", list)
	}
	return list[1].Max, list[1].whose, strings.Join(notes, "\n")
}

func TestCeilingLinesThatCannotBeUsed(t *testing.T) {
	t.Parallel()
	bad := strings.Join([]string{`{"kind":"ceiling","name":"stages","max":9`, `{"kind":"ceiling","name":"stages","max":0}`,
		`{"kind":"ceiling","name":"nope","max":9}`, `{"kind":"other","name":"stages","max":9}`, `{"kind":"ceiling","name":"stages"}`,
		`{"kind":"ceiling","name":"stages","max":null}`, `{"kind":"ceiling","name":"stages","max":"5"}`, `{"kind":"ceiling","name":"stages","max":1000000001}`}, "\n") + "\n"
	const good = `{"kind":"ceiling","name":"stages","max":1,"max":50,"by":"x"}`
	const eight = "free: 8 ceiling line(s) in .light-factory/ceilings.jsonl cannot be read and hold nothing"
	const unread = "free: .light-factory/ceilings.jsonl cannot be read ("
	for _, c := range []struct {
		name, file string
		max, whose int
		note       string
	}{
		{"good row first", good + "\n" + bad, 50, ceilingProject, eight},
		{"no good row", bad, 110, ceilingDefault, eight},
		{"empty file", "", 110, ceilingDefault, ""},
		{"over the bound", good + strings.Repeat(" ", 1<<20), 110, ceilingDefault, unread},
		{"a folder", "folder", 110, ceilingDefault, unread},
	} {
		s := fixture(t, "")
		file := filepath.Join(s.Work, "ceilings.jsonl")
		if c.file == "folder" {
			testpkg.Must(t, os.Mkdir(file, 0o700))
		} else {
			testpkg.Must(t, os.WriteFile(file, []byte(c.file), 0o600))
		}
		max, whose, note := stagesHeld(t, s, staged(t, s, "live"))
		ok := note == c.note
		if c.note == unread {
			ok = strings.HasPrefix(note, unread) && strings.HasSuffix(note, ") and holds nothing")
		}
		if max != c.max || whose != c.whose || !ok {
			t.Errorf("%s: %d %d %q", c.name, max, whose, note)
		}
	}
	s := fixture(t, "")
	rec := staged(t, s, "live", Row{"kind": "ceiling", "name": "stages", "max": 0})
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "ceilings.jsonl"), []byte(good), 0o600))
	if max, whose, note := stagesHeld(t, s, rec); max != 50 || whose != ceilingProject || note != "free: 1 ceiling line(s) in "+rec.Rel+"/stages.jsonl cannot be read and hold nothing" {
		t.Errorf("the request's bad row: %d %d %q", max, whose, note)
	}
}

func TestCeilingRefusesAClosedRequest(t *testing.T) {
	t.Parallel()
	s := fixture(t, "")
	for _, c := range []struct {
		row  Row
		want string
	}{
		{Row{"kind": "stopped"}, "has ended"},
		{Row{"kind": "stage_start"}, "does not take it up"},
		{Row{"kind": "running"}, "does not take it up"},
	} {
		rec := staged(t, s, "live", c.row)
		before := sum(t, rec, s)
		if _, err := say(t, s, "ceiling", "--set", "stages=5", "--task", rec.ID); err == nil || !strings.Contains(err.Error(), c.want) || sum(t, rec, s) != before {
			t.Errorf("%v: %v", c.row, err)
		}
	}
}

// record writes a request's rows from "kind@seconds" words ("-": no time, "~": `at` is a number; "resumed/go_on": the choice).
func record(t *testing.T, s local.Store, words string) (Record, []Row) {
	t.Helper()
	rec := staged(t, s, "live")
	var file strings.Builder
	for _, w := range strings.Fields(words) {
		kind, when, _ := strings.Cut(w, "@")
		kind, choice, _ := strings.Cut(kind, "/")
		row := Row{"kind": kind, "choice": choice, "brief": "b"}
		if n, err := strconv.ParseFloat(when, 64); err == nil {
			row["at"] = base.Add(time.Duration(n * 1e9)).Format(time.RFC3339Nano)
		} else if when == "~" {
			row["at"] = 5
		}
		file.Write(append(testpkg.Ok(json.Marshal(row))(t), '\n'))
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, rowsFile), []byte(file.String()), 0o600))
	return rec, testpkg.Ok(readRows(s, rec))(t)
}

// base is ahead of the real clock: under `status` the interval from the last row to now counts nothing.
var base = time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)

// Expected from: spec r4, "Tests of N3" rows 15, 7, 18, 9, 8; N3 items 1 to 3 (whole seconds, at most 1000000000).
func TestCeilingCount(t *testing.T) {
	t.Parallel()
	s := fixture(t, "")
	text := testpkg.Ok(linesRow(testpkg.Ok(rows.ReadAssignments(s.Package))(t), "part_why_ceiling", ceilingLines))(t)
	for _, c := range []struct {
		counter, words    string
		now, gapMax, used int
		why               string
	}{
		{"work_seconds", "start@0 p@14399", 14399, 14400, 14399, ""},
		{"work_seconds", "start@0 p@14400", 14400, 14400, 14400, ""},
		{"work_seconds", "start@0 p@14401", 14401, 14400, 14400, ""},
		{"work_seconds", "start@0 p@28800", 28800, 14400, 14400, ""},
		{"work_seconds", "start@0 p@18000 p@36000", 36000, 14400, 28800, ""},
		{"work_seconds", "start@0 p@900000000 p@1800000000", 1800000000, 1000000000, 1000000000, ""},
		{"work_seconds", "start@0 waiting@60 resumed@5060 p@5120", 5120, 14400, 120, ""},
		{"work_seconds", "start@0 dead_end@60 resumed@5060 p@5120", 5120, 14400, 120, ""},
		{"work_seconds", "start@0 waiting@60", 5060, 14400, 60, ""},
		{"work_seconds", "start@0 done@60 knowledge_x@90", 5060, 14400, 60, ""},
		{"work_seconds", "start@0 p@- p@60", 60, 14400, 60, ""},
		{"work_seconds", "start@0 waiting@- p@5000", 5000, 14400, 0, ""},
		{"work_seconds", "start@0 waiting@- resumed@- p@5000", 5000, 14400, 0, ""},
		{"work_seconds", "start@- stage_start@~", 100, 14400, 0, "the record holds no time"},
		{"stage_starts", "start@- stage_start@~", 100, 14400, 1, ""},
		{"work_seconds", "start@0 waiting@10 zzz@20", 100, 14400, 10, ""},
		{"work_seconds", "start@3600 p@0", 0, 14400, 0, ""},
		{"work_seconds", "start@0 p@60", 30, 14400, 60, ""},
		{"work_seconds", "start@0 p@0.2 p@0.9 p@1", 1, 14400, 1, ""},
		{"work_seconds", "start@0 p@60 dead_end@100 resumed/go_on@200 p@230", 230, 14400, 30, ""},
		{"stage_starts", "start@0 stage_start@1 resumed/answered@2 stage_start@3 stage_start@4 resumed/without@5 stage_start@6 resumed/retry@7 stage_start@8", 9, 0, 5, ""},
		{"stage_starts", "start@0 stage_start@1 stage_start@2 resumed/go_on@3 stage_start@4", 9, 0, 1, ""},
	} {
		_, rs := record(t, s, c.words)
		now := base.Add(time.Duration(c.now) * time.Second)
		used, why := counters[c.counter](counted{rs, portionStart(rs), now, rows.Ceiling{GapMax: c.gapMax}, text.Lines})
		if used != c.used || why != c.why {
			t.Errorf("%s: %d %q, want %d %q", c.words, used, why, c.used, c.why)
		}
	}
}

// Expected from: spec r4, "Tests of N3" rows 13 and 19, N3 item 12, the lines 6, 7, 8, 12 of part_why_ceiling.
func TestCeilingStatus(t *testing.T) {
	t.Parallel()
	odd := testpkg.Package(t, "craft")
	data := filepath.Join(odd, "data", "free-stages.yaml")
	text := strings.Replace(string(testpkg.Ok(os.ReadFile(data))(t)), `"counter":"stage_starts"`, `"counter":"nope"`, 1)
	testpkg.Must(t, os.WriteFile(data, []byte(text), 0o600))
	const note = "free: 1 ceiling line(s) in .light-factory/ceilings.jsonl cannot be read and hold nothing\n"
	const steps = "\nceiling: steps handed out: 1 of 50 (the person's word for this project)\n" + note
	for _, c := range []struct{ pkg, words, last string }{
		{"", "start@0 stage_start@60", "ceiling: time at work: 1m0s of 5h35m0s (the factory's default)" + steps},
		{"", "start@0 stage_start@60 stopped@120 p@500", "ceiling: time at work: 2m0s of 5h35m0s (the factory's default)" + steps},
		{"", "start@0 running@60", ""},
		{odd, "start@- stage_start@-", "ceiling: time at work: not counted: the record holds no time\nceiling: steps handed out: not counted: this version has no code for the counter nope\n" + note},
	} {
		s := fixture(t, c.pkg)
		rec, _ := record(t, s, c.words)
		testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, ceilingsFile), []byte(`{"kind":"ceiling","name":"stages","max":50}`+"\nx\n"), 0o600))
		before := testpkg.Snapshot(t, s.Work)
		out, err := say(t, s, "status", "--task", rec.ID)
		if err != nil || !strings.HasSuffix(out, c.last) || strings.Count(out, "ceiling: ") != strings.Count(c.last, "ceiling: ") || !maps.Equal(before, testpkg.Snapshot(t, s.Work)) {
			t.Errorf("%s: %v\n%s", c.words, err, out)
		}
	}
}

// ok is a command that must work; its print.
func ok(t *testing.T, s local.Store, rec Record, args ...string) string {
	t.Helper()
	out, err := say(t, s, append(args, "--task", rec.ID)...)
	testpkg.Must(t, err)
	return out
}

func last(t *testing.T, s local.Store, rec Record, kind string) Row {
	t.Helper()
	rs := testpkg.Ok(readRows(s, rec))(t)
	return rs[lastKind(rs, kind)]
}

// Expected from: spec r4, "Tests of N3" rows 1, 2 and "Tests of N2" row 10, N3 items 5 to 9.
func TestCeilingStopsAndGoesOn(t *testing.T) {
	t.Parallel()
	free, freeLog := host(t, "happy")
	drive(t, free, "live")
	s, log := host(t, "happy")
	rec := setup(t, s, "live")
	ok(t, s, rec, "ceiling", "--set", "stages=2")
	testpkg.Ok(turn(t, s, rec))(t)
	testpkg.Ok(turn(t, s, rec))(t)
	out := testpkg.Ok(turn(t, s, rec))(t)
	q := str(last(t, s, rec, "dead_end")["question"])
	rs := testpkg.Ok(readRows(s, rec))(t)
	if len(kindRows(rs, "stage_start")) != 2 || len(kindRows(rs, "dead_end")) != 1 || !strings.Contains(out, q) || !strings.Contains(q, "(steps handed out). Spent: ") ||
		!strings.Contains(q, "Counted from the start of the request. Done so far: planning, doing the work.") || !strings.Contains(q, "(go_on)") {
		t.Fatalf("%v\n%s", kinds(rs), out)
	}
	for i := 0; strings.Contains(out, "(go_on)") && i < 9; i++ {
		ok(t, s, rec, "resume", "--choice", "go_on")
		out = walk(t, s, rec)
	}
	ran := func(log string) (out string) {
		for _, l := range launches(t, log) {
			out += fmt.Sprint(l["stage"], " ", l["attempt"], ";")
		}
		return out
	}
	rs = testpkg.Ok(readRows(s, rec))(t)
	if lastState(rs) != "done" || len(kindRows(rs, "saved")) != 1 || len(kindRows(rs, "doubted")) != 1 || ran(log) != ran(freeLog) {
		t.Errorf("%v\n%s\n%s", kinds(rs), ran(log), ran(freeLog))
	}
	s, _ = host(t, "happy") // N2 row 10: a number said at the stop holds after go_on
	rec = setup(t, s, "live")
	ok(t, s, rec, "ceiling", "--set", "stages=1")
	testpkg.Ok(turn(t, s, rec))(t)
	testpkg.Ok(turn(t, s, rec))(t)
	ok(t, s, rec, "ceiling", "--set", "stages=500")
	ok(t, s, rec, "resume", "--choice", "go_on")
	testpkg.Ok(turn(t, s, rec))(t)
	if out := testpkg.Ok(turn(t, s, rec))(t); !strings.Contains(out, "Brief: ") || strings.Contains(out, "Ceiling of") {
		t.Errorf("500 does not hold: %s", out)
	}
	s, rec = listWorld(t, []any{"a?"}, false) // a stage that passed its gate, stopped when handed again and then returned: it stays done
	walk(t, s, rec)
	ok(t, s, rec, "ceiling", "--set", "stages=1")
	saidQ(t, s, rec, 1, "yes")
	walk(t, s, rec)
	ok(t, s, rec, "resume", "--choice", "go_on")
	walk(t, s, rec)
	rs = testpkg.Ok(readRows(s, rec))(t)
	if q := str(last(t, s, rec, "dead_end")["question"]); len(kindRows(rs, "dead_end")) != 2 || !strings.Contains(q, "Done so far: planning, doing the work, checking 1, checking 2.") {
		t.Errorf("a stage handed again: %v\n%s", kinds(rs), q)
	}
}

// Expected from: spec r4, "Tests of N3" row 17 and the table of N3 item 9 (a cut hand-out, the return).
func TestCeilingCutStep(t *testing.T) {
	t.Parallel()
	s, rec := handedOnly(t, "free_plan", 0, 0)
	ok(t, s, rec, "ceiling", "--set", "stages=1")
	for i, c := range []struct{ handed, returns, stops int }{{1, 0, 1}, {2, 0, 1}, {2, 1, 2}, {3, 1, 2}} {
		if i%2 == 1 {
			ok(t, s, rec, "resume", "--choice", "go_on")
		}
		ok(t, s, rec, "next")
		rs := testpkg.Ok(readRows(s, rec))(t)
		cut := last(t, s, rec, "stage_start")["cut"] == true
		if len(kindRows(rs, "stage_start")) != c.handed || cut != (i == 1 || i == 2) || len(kindRows(rs, "gate_return")) != c.returns || len(kindRows(rs, "dead_end")) != c.stops {
			t.Errorf("call %d: %v", i, kinds(rs))
		}
	}
}

// Expected from: spec r4, "Tests of N3" row 4 and the table of N3 item 9.
func TestCeilingSamePlace(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		stub, limit, stage string
		page               int
	}{{"pages3", "3", "free_check", 2}, {"question", "1", "free_plan", 1}, {"planbad", "2", "free_plan", 1}} {
		s, _ := host(t, c.stub)
		rec := setup(t, s, "live")
		ok(t, s, rec, "ceiling", "--set", "stages="+c.limit)
		walk(t, s, rec)
		switch c.stub {
		case "question":
			saidQ(t, s, rec, 1, "the flow is meant")
			ok(t, s, rec, "next")
		case "planbad":
			ok(t, s, rec, "resume", "--choice", "retry")
			ok(t, s, rec, "next")
		}
		stop := last(t, s, rec, "dead_end")
		if stop["ceiling"] == nil || c.stub == "planbad" && !strings.Contains(str(stop["question"]), "Done so far: no step yet.") {
			t.Fatalf("%s: %v", c.stub, stop)
		}
		ok(t, s, rec, "resume", "--choice", "go_on")
		testpkg.Ok(turn(t, s, rec))(t)
		row := last(t, s, rec, "stage_start")
		brief := string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, str(row["brief"]))))(t))
		if row["stage"] != c.stage || num(row, "page") != c.page || c.stub == "question" && !strings.Contains(brief, "the flow is meant") {
			t.Errorf("%s: %v", c.stub, row)
		}
		if c.stub == "planbad" {
			walk(t, s, rec)
			if why := str(last(t, s, rec, "dead_end")["why"]); why != "it failed again after your retry" {
				t.Errorf("after the retry: %s", why)
			}
		}
	}
}

// Expected from: spec r4, "Tests of N3" row 12 and the table of N3 item 6.
func TestCeilingModes(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"comparison", "night", "no start row", "zzz"} {
		s, _ := host(t, "happy")
		start := Row{"kind": "start", "mode": mode}
		if mode == "no start row" {
			start = Row{"kind": "point"}
		}
		rec := setupAs(t, s, start, "check the login page")
		ok(t, s, rec, "ceiling", "--set", "stages=1")
		ok(t, s, rec, "next")
		ok(t, s, rec, "next")
		rs := testpkg.Ok(readRows(s, rec))(t)
		row, kind, stops := rs[lastKind(rs, stateKinds...)], "dead_end", 0
		if mode == "comparison" {
			kind, stops = "stopped", 1
		}
		if kindOf(row) != kind || row["ceiling"] == nil || str(row["why"]) == "" || len(kindRows(rs, "stopped")) != stops {
			t.Fatalf("%s: %v", mode, row)
		}
		if mode != "comparison" {
			ok(t, s, rec, "resume", "--choice", "go_on")
			if out := ok(t, s, rec, "next"); !strings.Contains(out, "Brief: ") {
				t.Errorf("%s: %s", mode, out)
			}
		}
	}
}

// Expected from: spec r4, "Tests of N3" row 5, N3 item 8, "otherwise" (any value of `ceiling` marks a ceiling stop).
func TestCeilingChoices(t *testing.T) {
	t.Parallel()
	s := fixture(t, "")
	stop := func(v any) Row { return Row{"kind": "dead_end", "stage": "free_plan", "ceiling": v} }
	for _, c := range []struct {
		row     Row
		want    string
		choices []string
	}{
		{stop([]string{"stages"}), "go_on, stop", []string{"retry", "without", "GO_ON", " go_on", "go_on ", "\u0433o_on", `"go_on"`, "go_*", `{"choice":"go_on"}`}},
		{stop([]string{"stages"}), "bad or missing value near", []string{""}},
		{stop(nil), "go_on, stop", []string{"retry"}},
		{stop(0), "go_on, stop", []string{"retry"}},
		{stop("x"), "go_on, stop", []string{"retry"}},
		{Row{"kind": "dead_end", "stage": "free_plan"}, "retry, stop", []string{"go_on"}},
		{Row{"kind": "waiting", "stage": "free_plan"}, "without, stop", []string{"go_on"}},
		{Row{"kind": "point"}, "only --choice stop ends it now", []string{"go_on"}},
	} {
		rec := staged(t, s, "live", c.row)
		before := sum(t, rec, s)
		for _, w := range c.choices {
			if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", w); err == nil || !strings.Contains(err.Error(), c.want) || sum(t, rec, s) != before {
				t.Errorf("%v %q: %v", c.row, w, err)
			}
		}
	}
	rec := staged(t, s, "live", stop(1))
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "go_on", "--choice", "go_on"); err == nil {
		t.Error("a flag given twice")
	}
	if out := ok(t, s, rec, "resume", "--choice", "stop"); !strings.Contains(out, "state: stopped") {
		t.Error(out)
	}
}

// Expected from: spec r4, "Tests of N3" rows 3, 6 and 11: a point row puts the sum of the portion at exactly `at` seconds.
func TestCeilingAtTheNumber(t *testing.T) {
	t.Parallel()
	const near = "Ceiling of this request, spent so far: time at work: "
	for _, c := range []struct {
		at          int
		stages, say string
	}{
		{79, "9", ""}, {80, "9", near + "1m20s of 1m40s (the person's word for this request).\n"}, {99, "9", near + "1m39s of"},
		{100, "9", "(time at work). Spent:"}, {101, "9", "(time at work). Spent:"}, {100, "1", "(time at work, steps handed out)"},
	} {
		s, rec := handedOnly(t, "free_plan", 0, 0)
		ok(t, s, rec, "ceiling", "--set", "work_s=100")
		ok(t, s, rec, "ceiling", "--set", "stages="+c.stages)
		start := at(testpkg.Ok(readRows(s, rec))(t)[0])
		testpkg.Must(t, appendRow(s, rec, Row{"kind": "point", "at": start.Add(time.Duration(c.at) * time.Second).Format(time.RFC3339Nano)}))
		out := ok(t, s, rec, "next")
		brief := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, str(last(t, s, rec, "stage_start")["brief"]))))(t)
		if !strings.Contains(out, c.say) || c.say == "" && strings.Contains(out, "Ceiling of") || strings.Contains(out, "state: dead_end") != (c.at >= 100) || strings.Contains(string(brief), "Ceiling of") {
			t.Errorf("%d %s: %s", c.at, c.stages, out)
		}
	}
}

// Expected from: spec r4, "Tests of N3" rows 6, 10 (a number below what is spent) and 13 (not counted: no stop).
func TestCeilingLook(t *testing.T) {
	t.Parallel()
	odd := testpkg.Package(t, "craft")
	data := filepath.Join(odd, "data", "free-stages.yaml")
	text := strings.Replace(string(testpkg.Ok(os.ReadFile(data))(t)), `"counter":"stage_starts"`, `"counter":"nope"`, 1)
	testpkg.Must(t, os.WriteFile(data, []byte(text), 0o600))
	const five = "start@0 stage_start@1 stage_start@2 stage_start@3 stage_start@4 stage_start@5"
	for _, c := range []struct {
		pkg, words, set string
		lines           int
		stops           bool
	}{
		{"", "start@0 stage_start@1 stage_start@2 stage_start@3", "stages=5", 0, false},
		{"", "start@0 stage_start@1 stage_start@2 stage_start@3 stage_start@4", "stages=5", 1, false},
		{"", five, "stages=1", 0, true},
		{odd, "start@- stage_start@-", "stages=1", 0, false},
	} {
		s := fixture(t, c.pkg)
		rec, rs := record(t, s, c.words)
		testpkg.Ok(say(t, s, "ceiling", "--set", c.set))(t)
		r := testpkg.Ok(newRunner(s, rec))(t)
		out, err := r.ceiling(rs, r.table[0])
		if strings.Count(out, "Ceiling of this request") != c.lines || c.lines == 0 && out != "" || errors.Is(err, errStop) != c.stops || err != nil && !c.stops {
			t.Errorf("%s: %q %v", c.words, out, err)
		}
	}
	s, rec := handedOnly(t, "free_plan", 0, 0)
	ok(t, s, rec, "ceiling", "--set", "work_s=1")
	point := func(from string) { // two seconds of work, counted from the last row of that kind
		testpkg.Must(t, appendRow(s, rec, Row{"kind": "point", "at": at(last(t, s, rec, from)).Add(2 * time.Second).Format(time.RFC3339Nano)}))
	}
	point("start")
	for i := range 2 {
		if out := ok(t, s, rec, "next"); !strings.Contains(out, "state: dead_end") {
			t.Fatalf("%d: %s", i, out)
		}
		ok(t, s, rec, "resume", "--choice", "go_on")
		point("resumed") // before the hand-out: a portion still hands its first brief
		if out := ok(t, s, rec, "next"); !strings.Contains(out, "Brief: ") {
			t.Fatalf("%d: %s", i, out)
		}
	}
}

// Expected from: spec r4, "Tests of N3" row 16, N3 item 8.
func TestCeilingOtherDoors(t *testing.T) {
	t.Parallel()
	s, rec := handedOnly(t, "free_plan", 0, 0)
	q := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(q, []byte("which page?"), 0o600))
	ok(t, s, rec, "ask", "--blocks", "the page", "--file", q)
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "dead_end", "stage": "free_plan", "ceiling": []string{"stages"}, "question": "Go on?"}))
	for _, args := range [][]string{{"next"}, {"ask", "--blocks", "x", "--file", q}} {
		before := testpkg.Snapshot(t, s.Work)
		_, err := say(t, s, append(args, "--task", rec.ID)...)
		if err == nil || !strings.Contains(err.Error(), "factory free status --task "+rec.ID) || !strings.Contains(err.Error(), "<go_on|stop>") || !maps.Equal(before, testpkg.Snapshot(t, s.Work)) {
			t.Errorf("%s: %v", args[0], err)
		}
	}
	if out := ok(t, s, rec, "status"); !strings.Contains(out, "Go on?") {
		t.Error(out)
	}
	out := saidQ(t, s, rec, 1, "the login page")
	kept := testpkg.Snapshot(t, rec.Dir)[filepath.Join(rec.Dir, "questions", "1.answer.md")]
	if !strings.Contains(out, "after go_on") || strings.Contains(out, "--choice") || !strings.Contains(kept, "the login page") {
		t.Error(out)
	}
}

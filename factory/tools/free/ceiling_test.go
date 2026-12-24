// card: L-589NRG

package free

import (
	"encoding/json"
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
	rec := staged(t, s, "live")
	for _, c := range [][]string{
		{"work_s=default", "", "time at work: at most 5h35m0s (the factory's default)"},
		{"stages=default", "", "steps handed out: at most 110 (the factory's default)"},
		{"stages=50", "", "steps handed out: at most 50 (the person's word for this project)"},
		{"stages=30", rec.ID, "steps handed out: at most 30 (the person's word for this request)"},
		{"stages=default", rec.ID, "steps handed out: at most 50 (the person's word for this project)"},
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

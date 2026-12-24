// card: L-589NRG

package free

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	cases := map[string][]string{
		unknown:                              {"--set", "nope=5"},
		"bad or missing value":               {"--set", ""},
		`near "--set"`:                       {"--set", "stages=5", "--set", "stages=6"},
		`near "7"`:                           {"--set", "stages=5", "7"},
		"a required flag is missing: --set;": {},
	}
	before := testpkg.Snapshot(t, s.Work)
	refused := func(want string, args []string) {
		for _, more := range [][]string{nil, {"--task", rec.ID}} {
			all := append(append([]string{"ceiling"}, more...), args...)
			if out, err := say(t, s, all...); err == nil || !strings.Contains(err.Error(), want) || out != "" {
				t.Errorf("%v: %q %v", all, out, err)
			}
		}
	}
	for want, args := range cases {
		refused(want, args)
	}
	for _, set := range []string{"stages", "stages=", "stages=0", "stages=-1", "stages=+5", "stages=1.5", "stages=ten", "stages= 5", `stages="5"`,
		`stages={"max":5}`, "stages=$(x)", "stages=" + string(rune(0xFF15)), "stages=1000000001", "stages=18446744073709551616"} {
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
		{"good row last", bad + good, 50, ceilingProject, eight},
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

func TestCeilingRecordRowsAreNotWords(t *testing.T) {
	t.Parallel()
	s := fixture(t, "")
	rec := staged(t, s, "live", Row{"kind": "stage_start", "brief": "b.md"}, Row{"kind": "gate"}, Row{"kind": "gate"})
	if max, whose, note := stagesHeld(t, s, rec); max != 110 || whose != ceilingDefault || note != "" {
		t.Errorf("%d %d %q", max, whose, note)
	}
}

// card: L-467LOQ (node N4a)

package free

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"factory/tools/local"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// Expected from: the one writer's lock: appends from two writers at once are all kept.
func TestRowsOfTwoWriters(t *testing.T) {
	t.Parallel()
	s := fixture(t, "")
	s.Wait = time.Minute
	var wg sync.WaitGroup
	many := Record{ID: "t3", name: "free/t3"}
	for range 2 {
		wg.Go(func() {
			for range 100 {
				if err := appendRow(s, many, Row{"kind": "beat"}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	if rs, err := readRows(s, many); err != nil || len(rs) != 200 {
		t.Errorf("rows: %d %v", len(rs), err)
	}
}

// Expected from: the NB golden record (rows/testdata/briefs/record/checks/1.said.md), the file R1's golden test pins:
// the replies in page order, the block header per page, "(no reply)" for none.
func TestWriteSaid(t *testing.T) {
	s := fixture(t, "")
	rec, plan := sealed(t, s)
	want, err := os.ReadFile("../rows/testdata/briefs/record/checks/1.said.md")
	if err != nil {
		t.Fatal(err)
	}
	table := rows.Walk(shipped(t), "")
	testpkg.Must(t, os.Remove(rec.Dir+"/checks/1.said.md"))
	testpkg.Must(t, os.Remove(rec.Dir+"/checks/2.said.md"))
	for _, c := range []struct {
		page  int
		reply string
	}{{2, "nothing new"}, {1, "Found a missing label on the form."}} { // out of order: the file keeps page order
		if err := writeSaid(s, rec, table, plan, 1, c.page, c.reply); err != nil {
			t.Fatal(err)
		}
	}
	if got := testpkg.Ok(os.ReadFile(rec.Dir + "/checks/1.said.md"))(t); string(got) != string(want) {
		t.Errorf("said file:\n%s", got)
	}
}

// Expected from: part_said_header as data (assignments.yaml) and F6: the file is found by the rendered header, so a
// reworded row still keeps page 1's block when page 2 is written.
func TestSaidBlocksFollowTheHeaderRow(t *testing.T) {
	s, _ := host(t, "happy")
	file := s.Package + "/data/assignments.yaml"
	b := testpkg.Ok(os.ReadFile(file))(t)
	if !strings.Contains(string(b), "### Checker %(id)s after page") {
		t.Fatal("the header row moved")
	}
	testpkg.Must(t, os.WriteFile(file, []byte(strings.Replace(string(b), "### Checker %(id)s after page", "### Checker %(id)s, after page", 1)), 0o600))
	rec, plan := sealed(t, s)
	for page, reply := range []string{"first", "second"} {
		if err := writeSaid(s, rec, rows.Walk(shipped(t), ""), plan, 1, page+1, reply); err != nil {
			t.Fatal(err)
		}
	}
	if got := testpkg.Ok(os.ReadFile(rec.Dir + "/checks/1.said.md"))(t); strings.Count(string(got), ", after page") != 2 || !strings.Contains(string(got), "first") || !strings.Contains(string(got), "second") {
		t.Errorf("said file:\n%s", got)
	}
}

// Expected from: re-review F9 rest (one name builder for Open and lookup, with Open's refusals): an id that names
// another folder, and a work root outside the project, are refused by `run` in the words `start` uses.
func TestLookupRefusesLikeOpen(t *testing.T) {
	s := fixture(t, "")
	testpkg.Must(t, os.MkdirAll(s.Work+"/free/x/y", 0o755))
	testpkg.Must(t, os.WriteFile(s.Work+"/free/x/y/stages.jsonl", []byte("{\"kind\":\"start\"}\n"), 0o600))
	out := s
	out.Work = t.TempDir()
	for _, c := range []struct {
		s  local.Store
		id string
	}{{s, "x/y"}, {s, "../x"}, {out, "r1"}} {
		_, lerr := lookup(c.s, c.id)
		_, oerr := Open(c.s, Request{ID: c.id, Text: "x"})
		if lerr == nil || oerr == nil || lerr.Error() != oerr.Error() {
			t.Errorf("id %q: lookup %v; Open %v", c.id, lerr, oerr)
		}
	}
	// part B Common (every new read states broken): a stages.jsonl line that is not a JSON object is refused by its
	// line number, never skipped (a skip would make a later stage read fewer rows)
	testpkg.Must(t, os.WriteFile(s.Work+"/free/x/stages.jsonl", []byte("{\"kind\":\"start\"}\n{\"kind\":\n"), 0o600))
	if rs, err := readRows(s, Record{ID: "x", name: "free/x"}); err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("broken line: %v %v", rs, err)
	}
	// part B Common (every new read states oversized): whole rows past the 1 MiB record bound are refused, not cut
	testpkg.Must(t, os.WriteFile(s.Work+"/free/x/stages.jsonl", []byte(strings.Repeat("{\"kind\":\"beat\"}\n", maxRecord/16+1)), 0o600))
	if rs, err := readRows(s, Record{ID: "x", name: "free/x"}); err == nil {
		t.Errorf("oversized rows file: %d rows read", len(rs))
	}
}

// Expected from: verdict t-10428LOQ (checker half) and W-632LOQ and spec 20261217-whole-scope-look r2 (F5, test 6): with no save.json to answer, the end print says what the
// executor did not do and the targets it did not look at, as it wrote them; with save.json the final stage judged, so neither is printed.
func TestEndPrintLeftOnlyWithoutSave(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	rec, _ := drive(t, s, "live")
	save := filepath.Join(rec.Dir, "save.json")
	if err := os.Remove(save); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "work.json"), []byte(`{"not_done":[{"what":"w","why":"y"}],"targets":[{"target":"t","looks":0,"not_looked":"r"}]}`), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "checks", "1.md"), []byte("f\n```targets\n[{\"target\":\"t\",\"looks\":0,\"not_looked\":\"q\"}]\n```\n"), 0o600))
	out := testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t)
	if !strings.Contains(out, "not done: w -- y\n") || !strings.Contains(out, "not looked by the executor: t -- r\n") || !strings.Contains(out, "not looked by checker 1: t -- q\n") {
		t.Errorf("no save.json:\n%s", out)
	}
	testpkg.Must(t, os.WriteFile(save, []byte(`{"answer":"final message","path":[]}`), 0o600))
	if out = testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t); strings.Contains(out, "not done:") || strings.Contains(out, "not looked by") {
		t.Errorf("save.json present:\n%s", out)
	}
}

// Expected from: owner's word W-649LOQ (the factory says in chat what was done to existing tests and cases): the end print's
// `existing` lines from save.json, else work.json; a present field never prints nothing, an absent one prints nothing.
func TestExistingNotes(t *testing.T) {
	t.Parallel()
	head := "existing tests and test cases changed (tell the person in your chat message, not in the report; a text test case in most detail):\n"
	two := `{"existing":[{"what":"login_test.go TestLogin","where":"app repo","action":"extended","how":"adds a locked-account case"},{"what":"TC-7 Reset","where":"TMS","action":"deleted","how":""}]}`
	cases := []struct{ name, save, work, want string }{
		{"save two entries", two, `{"existing":[{"what":"ignored"}]}`, head + "- extended: login_test.go TestLogin (app repo) -- adds a locked-account case\n- deleted: TC-7 Reset (TMS)\n"},
		{"save without the field reads work", `{"answer":"a"}`, `{"existing":[{"what":"a_test.go TestA","where":"repo","action":"changed","how":"new data"}]}`, head + "- changed: a_test.go TestA (repo) -- new data\n"},
		{"a lost check is said", `{"existing":[{"what":"TestB","action":"deleted","how":"","lost":"the page is gone; nothing checks the export"}]}`, ``, head + "- deleted: TestB -- lost: the page is gone; nothing checks the export\n"},
		{"empty list", `{"existing":[]}`, ``, "existing tests and test cases: none changed\n"},
		{"not a list", `{"existing":"none"}`, ``, "existing tests and test cases: `existing` of save.json is not a list\n"},
		{"work not a list", ``, `{"existing":{}}`, "existing tests and test cases: `existing` of work.json is not a list\n"},
		{"entry is a number", `{"existing":[5]}`, ``, head + "- entry 1 is not readable\n"},
		{"no field anywhere", `{"answer":"a"}`, `{"done":[]}`, ""},
	}
	for _, c := range cases {
		files := map[string]string{"work.json": c.work}
		if c.work == "" {
			delete(files, "work.json")
		}
		r, s := saver(t, checked, files)
		var save map[string]any
		if c.save != "" {
			testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(c.save), 0o600))
			save, _ = readObject(s.Project, r.rec.Dir, "save.json")
		}
		var out strings.Builder
		existingNotes(s, r.rec, save, &printer{w: &out})
		if out.String() != c.want {
			t.Errorf("%s: got %q, want %q", c.name, out.String(), c.want)
		}
	}
}

// Expected from: re-review t-10839IMT N3: a wait with no time, or whose clock stepped back, is unknown, never a negative figure.
func TestTimingUnknown(t *testing.T) {
	wait := func(from, to string) string {
		return timing([]Row{{"kind": "waiting", "at": from}, {"kind": "resumed", "at": to}})
	}
	for _, c := range [][3]string{{"2026-12-23T10:01:00Z", "2026-12-23T10:05:00Z", "240 s"}, {"2026-12-23T10:05:00Z", "2026-12-23T10:01:00Z", "unknown"},
		{"2026-12-23T10:05:00Z", "", "unknown"}, {"", "2026-12-23T10:05:00Z", "unknown"}} {
		if got := wait(c[0], c[1]); got != "waiting for the person: "+c[2]+"\n" {
			t.Errorf("%q to %q: %q, want %s", c[0], c[1], got, c[2])
		}
	}
}

// Expected from: spec r4, "Tests of N3" row 14 (N3 item 4).
func TestTimingAtADeadEnd(t *testing.T) {
	end := Row{"kind": "dead_end", "at": "2026-12-23T10:01:00Z"}
	answered := timing([]Row{end, {"kind": "resumed", "at": "2026-12-23T10:01:30Z"}})
	if open := timing([]Row{end}); answered != "waiting for the person: 30 s\n" || open != "waiting for the person: 0 s\n" {
		t.Errorf("answered %q, open %q", answered, open)
	}
}

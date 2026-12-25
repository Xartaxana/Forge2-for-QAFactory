// card: C4-4, A9, A29
package record_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/record"
)

const (
	out   = own + "evidence/out.txt" // "FAIL a\r\nok test_login\r\n"
	other = own + "evidence/other.txt"
)

// launch is a runs row in P2's form; change replaces fields, an empty word drops one.
func launch(ended, file string, change ...string) record.Draft {
	row := fields{"command": "go test", "run": file, "exit_said": "1", "ended": ended, "stand": "none: unit tests", "build": "unknown: no version route"}
	return data("runs", with(row, change))
}

func capture(file string, change ...string) record.Draft {
	return data("evidence", with(fields{"path": file, "shows": "the screen"}, change))
}

func outcome(result string, change ...string) record.Draft {
	return data("results", with(fields{"obligation": "CHK-1.1", "result": result}, change))
}

func with(row fields, change []string) fields {
	for n := 0; n+1 < len(change); n += 2 {
		if key, value := change[n], change[n+1]; value == "" {
			delete(row, key)
		} else if key == "evidence" {
			row[key] = []string{value}
		} else {
			row[key] = value
		}
	}
	return row
}

// unnamed is a capture that keeps a file and names no run.
func unnamed(file string) record.Draft {
	return capture(file, "stand", "none: x", "build", "unknown: x")
}

const kept = "EVD-1 keeps this file; save this launch's output in a file of its own; if EVD-1's own output was overwritten, withdraw EVD-1 with factory record stale"

const tied = "evidence: EVD-1 keeps the output of RUN-1, which was withdrawn or replaced; name the live launch in EVD-1's run with factory record revise, or launch the check again into a file of its own"

// proofAdd writes one row at the stage that leaves its section.
func proofAdd(s local.Store, row record.Draft) error {
	stage := map[string]string{"results": "tests"}[row.Section]
	if stage == "" {
		stage = "product"
	}
	_, err := record.Add(s, "Fix_1", stage, groupOf(stage), []record.Draft{row})
	return err
}

// proved is a record with one check, the saved files and the rows before the one under test.
func proved(t *testing.T, before ...record.Draft) local.Store {
	t.Helper()
	s := start(t, "live")
	write(t, s, "plan", data("checks", fields{"then": []string{"holds"}, "scale": "unit"}))
	for file, body := range map[string]string{out: "FAIL a\r\nok test_login\r\n", other: "seen", own + "evidence/empty.txt": "", "root.txt": "x", ".light-factory/free/Fix_2/evidence/out.txt": "x"} {
		save(t, s, file, body)
	}
	for _, row := range before {
		if err := proofAdd(s, row); err != nil {
			t.Fatal(row, err)
		}
	}
	return s
}

// Expected from part P node P2: its test list and the refusal texts of its points 3 to 6.
func TestProof(t *testing.T) {
	unfinished := []string{`passed on RUN-1 needs run and quote: its ended is "`, "launch the check again in a part that finishes", "write result unknown with why"}
	bare := []string{"passed needs a launch whose ended is finished and whose output is not empty, or a capture; way out: "}
	cut, done := launch("cut", out), launch("finished", out)
	quoted := outcome("passed", "run", "RUN-1", "quote", " ok test_login\n")
	table := []struct {
		name   string
		before []record.Draft
		row    record.Draft
		want   []string // none: accepted
	}{
		{"timed out", []record.Draft{launch("timed out", out)}, outcome("passed", "run", "RUN-1"), unfinished},
		{"cut", []record.Draft{cut}, outcome("passed", "run", "RUN-1"), unfinished},
		{"an unfamiliar word", []record.Draft{launch("aborted by the lab", out)}, outcome("passed", "run", "RUN-1"), unfinished},
		{"no output", []record.Draft{launch("finished", own+"evidence/empty.txt")}, outcome("passed", "run", "RUN-1"), []string{`or a capture; RUN-1 has ended "finished", 0 bytes; way out: `}},
		{"a capture of a cut run", []record.Draft{cut, capture(other, "run", "RUN-1")}, outcome("passed", "evidence", "EVD-1"), unfinished},
		{"the same with a quote", []record.Draft{cut, capture(other, "run", "RUN-1")}, outcome("passed", "evidence", "EVD-1", "quote", "ok"), unfinished},
		{"a cut output kept as a capture", []record.Draft{cut, capture(out, "stand", "none: x", "build", "unknown: x")}, outcome("passed", "evidence", "EVD-1"), unfinished},
		{"quote stands", []record.Draft{launch("timed out", out)}, quoted, nil},
		{"a quote of two lines over a CRLF file", []record.Draft{cut}, outcome("passed", "run", "RUN-1", "quote", "FAIL a\nok test_login"), nil},
		{"a launch on a file its bare capture keeps", []record.Draft{unnamed(out)}, cut, []string{kept}},
		{"the same after a pass on the capture", []record.Draft{unnamed(out), outcome("passed", "evidence", "EVD-1")}, cut, []string{kept}},
		{"quote absent from the file", []record.Draft{cut}, outcome("passed", "run", "RUN-1", "quote", "ok test_logout"), []string{"quote: this text does not stand in " + out + "; copy a part of one line"}},
		{"quote blank", []record.Draft{cut}, outcome("passed", "run", "RUN-1", "quote", " "), []string{"quote: expected text; door: "}},
		{"quote secret", []record.Draft{cut}, outcome("passed", "run", "RUN-1", "quote", "private-value"), []string{"quote: leave the secret value out; a part of the line is enough"}},
		{"no proof", nil, outcome("passed"), bare},
		{"no proof, unknown", nil, outcome("unknown", "why", "seen only"), nil},
		{"not run without why", nil, outcome("not run"), []string{"not run needs why: one sentence"}},
		{"failed without proof", nil, outcome("failed"), []string{"failed needs a launch's output or a capture that is not empty; way out: save what you saw to a file under " + own + "evidence/"}},
		{"failed on a cut launch", []record.Draft{cut}, outcome("failed", "run", "RUN-1"), nil},
		{"passed on a capture alone", []record.Draft{capture(other, "stand", "qa", "build", "7", "build_from", "page")}, outcome("passed", "evidence", "EVD-1"), nil},
		{"no result word", nil, outcome("", "result", "", "why", "x"), []string{"result is needed: passed, failed, not run or unknown"}},
		{"another result word", nil, outcome("skipped"), []string{"result: use one of passed, failed, not run, unknown; your own word goes into why"}},
		{"unknown build and no stand", []record.Draft{done}, outcome("passed", "run", "RUN-1"), nil},
		{"unknown alone", nil, launch("cut", out, "build", "unknown"), []string{"build: say what was tried: unknown: <what was tried>"}},
		{"unknown with a colon", nil, launch("cut", out, "build", "Unknown:"), []string{"build: say what was tried"}},
		{"unknown with a space", nil, launch("cut", out, "build", "unknown: "), []string{"build: say what was tried"}},
		{"no stand, no why", nil, launch("cut", out, "stand", "none"), []string{"stand: say why: none: <why none is needed, or what was tried>"}},
		{"build without a source", nil, launch("cut", out, "build", "7"), []string{"build_from is needed: the command or place"}},
		{"no command", nil, launch("cut", out, "command", ""), []string{"command is needed: the command as run"}},
		{"no shows", nil, capture(out, "shows", ""), []string{"shows is needed: one sentence: what it shows"}},
		{"a capture of nothing", nil, capture(out), []string{"evidence needs run, or stand and build"}},
		{"output at the root", nil, launch("cut", "root.txt"), []string{"run: a run or a capture keeps a file of this request; copy it to " + own + "evidence/ and name the copy"}},
		{"another request's output", nil, launch("cut", ".light-factory/free/Fix_2/evidence/out.txt"), []string{"copy it to " + own + "evidence/"}},
		{"outside the project", nil, launch("cut", "../x"), []string{"run: name one ordinary file inside the project by its path from the project's root; copy a file kept elsewhere to " + own + "evidence/, and of a folder"}},
		{"no file", nil, capture(own+"evidence/no.txt", "stand", "qa", "build", "unknown: x"), []string{"path: no file at " + own + "evidence/no.txt; save the output under " + own + "evidence/"}},
		{"a supplied digest", nil, launch("cut", out, "sha256", "1", "command", "private-value"), []string{"sha256 and bytes are measured by code: leave them out"}},
		{"a supplied size", nil, capture(out, "bytes", "1"), []string{"sha256 and bytes are measured by code: leave them out"}},
		{"the same bytes again", []record.Draft{done}, capture(out, "run", "RUN-1"), nil},
	}
	for _, tc := range table {
		t.Run(tc.name, func(t *testing.T) {
			s := proved(t, tc.before...)
			before := snapshot(t, s)
			err := proofAdd(s, tc.row)
			if len(tc.want) == 0 {
				if err != nil {
					t.Fatal(err)
				}
				if err := os.RemoveAll(filepath.Join(s.Project, own+"evidence")); err != nil {
					t.Fatal(err)
				}
				load(t, s) // a lost file never makes the record unreadable
				return
			}
			unchanged(t, s, before, err)
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("want %q in %v", want, err)
				}
			}
		})
	}
}

// Expected from P2 points 5 to 7: a file stands for one content, a quote for the measured one, and no result outlives its proof.
func TestProofFiles(t *testing.T) {
	s := proved(t, launch("finished", out))
	refused := func(row record.Draft, want string) {
		t.Helper()
		before := snapshot(t, s)
		err := proofAdd(s, row)
		unchanged(t, s, before, err)
		if !strings.Contains(err.Error(), want) {
			t.Error(err)
		}
	}
	gone := "quote: " + out + " is no longer the output RUN-1 was measured on; put that output back, or withdraw RUN-1 with factory record stale"
	save(t, s, out, "a second launch")
	for _, path := range []string{out, "./" + strings.Replace(out, "/", "//", 1)} {
		refused(launch("finished", path), "RUN-1 keeps this file; save this launch's output in a file of its own; if RUN-1's own output was overwritten, withdraw RUN-1 with factory record stale")
	}
	refused(outcome("passed", "run", "RUN-1", "quote", "launch"), gone)
	if err := os.Remove(filepath.Join(s.Project, out)); err != nil {
		t.Fatal(err)
	}
	refused(outcome("passed", "run", "RUN-1", "quote", "launch"), gone)
	big := strings.Repeat("x", 9<<20)
	save(t, s, own+"evidence/big.txt", big)
	if err := proofAdd(s, launch("aborted by the lab", own+"evidence/big.txt")); err != nil {
		t.Fatal(err)
	}
	if row := load(t, s).Live("runs")[1]; row.Text("bytes") != strconv.Itoa(len(big)) || row.Text("ended") != "aborted by the lab" || row.Text("sha256") != record.Digest([]byte(big)) {
		t.Fatal(row.Text("bytes"), row.Text("ended"))
	}
	save(t, s, out, "a third launch")
	if err := record.Stale(s, "Fix_1", []string{"RUN-1"}, "overwritten"); err != nil {
		t.Fatal(err)
	}
	if err := proofAdd(s, launch("finished", out)); err != nil {
		t.Fatal(err) // a withdrawn row keeps no file
	}
	s = proved(t)
	before := snapshot(t, s)
	_, err := record.Add(s, "Fix_1", "product", "", []record.Draft{unnamed(out), launch("cut", out)})
	unchanged(t, s, before, err)
	if !strings.Contains(err.Error(), kept) {
		t.Error(err)
	}
	s = proved(t, unnamed(out), launch("cut", other))
	before = snapshot(t, s)
	_, err = record.Revise(s, "Fix_1", "product", "", "RUN-1", launch("cut", out))
	unchanged(t, s, before, err)
	if !strings.Contains(err.Error(), kept) {
		t.Error(err) // a revision that moves onto the captured file is a new launch on it
	}
}

// Expected from P2 points 4 and 7: a load judges as the write did.
func TestProofLoad(t *testing.T) {
	passed := []record.Draft{launch("finished", out), outcome("passed", "run", "RUN-1")}
	for name, tc := range map[string]struct {
		rows []record.Draft
		row  int
		key  string
		word string
		want string
	}{
		"the run turned cut":                       {passed, 1, "ended", "cut", "passed on RUN-1 needs run and quote"},
		"a cut run after the capture, on its file": {[]record.Draft{unnamed(out), launch("cut", other), outcome("passed", "evidence", "EVD-1")}, 2, "run", out, "passed on RUN-1 needs run and quote"},
		"a size that does not print back":          {passed, 1, "bytes", "00", "expected a stored file bytes"},
	} {
		s := proved(t, tc.rows...)
		reseal(t, s, func(d *record.Story) { d.Rows[tc.row].Fields[tc.key] = tc.word })
		if _, err := record.Load(s, "Fix_1"); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Error(name, err)
		}
	}
}

// Expected from P2 point 7: a proof corrected or withdrawn makes what rests on it stale.
func TestProofGoesStale(t *testing.T) {
	named := []record.Draft{launch("finished", out), capture(other, "run", "RUN-1"), outcome("passed", "run", "RUN-1"), outcome("passed", "evidence", "EVD-1")}
	bare := []record.Draft{launch("finished", out), unnamed(out), outcome("passed", "evidence", "EVD-1")}
	withdraw := func(id string) func(local.Store) error {
		return func(s local.Store) error { return record.Stale(s, "Fix_1", []string{id}, "wrong") }
	}
	revise := func(s local.Store) error {
		_, err := record.Revise(s, "Fix_1", "product", "", "RUN-1", launch("cut", out))
		return err
	}
	for name, tc := range map[string]struct {
		rows   []record.Draft
		change func(local.Store) error
		live   []string
		again  string // the refusal of a new pass on EVD-1; empty: not tried
	}{
		"a capture withdrawn":                {named, withdraw("EVD-1"), []string{"CHK-1", "RUN-1", "RES-1"}, ""},
		"a run withdrawn":                    {named, withdraw("RUN-1"), []string{"CHK-1"}, ""},
		"a run revised":                      {named, revise, []string{"CHK-1", "RUN-2"}, ""},
		"the run a bare capture keeps cut":   {bare, revise, []string{"CHK-1", "EVD-1", "RUN-2"}, "passed on RUN-2 needs run and quote"},
		"the run a bare capture keeps taken": {bare, withdraw("RUN-1"), []string{"CHK-1", "EVD-1"}, tied},
	} {
		s := proved(t, tc.rows...)
		if err := tc.change(s); err != nil {
			t.Error(name, err)
			continue
		}
		var live []string
		for _, row := range load(t, s).Live("") {
			live = append(live, row.ID)
		}
		if !slices.Equal(live, tc.live) {
			t.Error(name, live)
		}
		if tc.again == "" {
			continue
		}
		if err := proofAdd(s, outcome("passed", "evidence", "EVD-1")); err == nil || !strings.Contains(err.Error(), tc.again) {
			t.Error(name, err)
		}
	}
	// the way out: the launch moves to another file, then the bare capture is revised to name the live one
	s := proved(t, bare[:2]...)
	_, moved := record.Revise(s, "Fix_1", "product", "", "RUN-1", launch("finished", other))
	stopped := proofAdd(s, outcome("failed", "evidence", "EVD-1"))
	_, renamed := record.Revise(s, "Fix_1", "product", "", "EVD-1", capture(out, "run", "RUN-2"))
	if err := proofAdd(s, outcome("failed", "evidence", "EVD-2")); err != nil || moved != nil || renamed != nil || stopped == nil || !strings.Contains(stopped.Error(), tied) {
		t.Error(moved, stopped, renamed, err)
	}
}

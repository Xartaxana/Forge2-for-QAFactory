// card: C3-3, A27

package exitcheck

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/record"
	"factory/tools/testpkg"
)

func testStore(t *testing.T) local.Store {
	t.Helper()
	pkg, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return storeAt(t, pkg)
}

func storeAt(t *testing.T, pkg string) local.Store {
	t.Helper()
	project := t.TempDir()
	work := filepath.Join(project, ".light-factory")
	if err := os.Mkdir(work, 0o700); err != nil {
		t.Fatal(err)
	}
	s := local.Store{Package: pkg, Project: project, Work: work, ApprovedDigest: strings.Repeat("a", 64), Redact: func(s string) string { return s }}
	if err := record.Init(s, "QA-1", "QA-1", "story", "sources", "comparison"); err != nil {
		t.Fatal(err)
	}
	return s
}

func readStory(t *testing.T, s local.Store) record.Story {
	t.Helper()
	d, err := record.Load(s, "QA-1")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func expect(t *testing.T, r Result, code int, verdict string, debts, unknowns int) {
	t.Helper()
	if r.ExitCode() != code || r.Verdict != verdict || len(r.Debts) != debts || len(r.Unknowns) != unknowns {
		t.Fatalf("want %d %s, %d debts and %d unknowns; got %d %+v", code, verdict, debts, unknowns, r.ExitCode(), r)
	}
}

// A27, C3-3 K2/K3/K7/K11, AR-18: use the real typed writer and checked
// snapshot. X7 is never met here (F-a): the list is bound at a launch.
func TestLocalExit(t *testing.T) {
	s := testStore(t)
	got := Check(s.Package, "sources", readStory(t, s))
	expect(t, got, 1, "refused", 4, 1)
	for i, name := range []string{"sources", "understanding", "requirements", "questions"} {
		if got.Debts[i].Row != name || got.Debts[i].Rule != "X1" {
			t.Fatal(got)
		}
	}
	if got.Unknowns[0].Rule != "X7" || !strings.Contains(got.Unknowns[0].Default, "knowledge list") {
		t.Fatal(got)
	}
	_, err := record.Add(s, "QA-1", "sources", "", []record.Draft{
		{Section: "sources", Fields: map[string]any{"text": "private copied request"}},
		{Section: "requirements", From: []string{"SRC-1"}, Fields: map[string]any{"source": "SRC-1", "text": "intent"}},
		{Section: "understanding", Fields: map[string]any{"goal": "check intent"}},
		{Section: "questions", Empty: "no_questions"},
	})
	if err != nil {
		t.Fatal(err)
	}
	d := readStory(t, s)
	before, err := s.Read("free/QA-1/record.yaml")
	if err != nil {
		t.Fatal(err)
	}
	got = Check(s.Package, "sources", d)
	expect(t, got, 3, "unknown", 0, 1)
	encoded, err := json.Marshal(got)
	if err != nil || bytes.Contains(encoded, []byte("private")) || bytes.Contains(encoded, []byte("null")) {
		t.Fatal(string(encoded), err)
	}
	after, err := s.Read("free/QA-1/record.yaml")
	if err != nil || !bytes.Equal(before, after) || !reflect.DeepEqual(d, readStory(t, s)) {
		t.Fatal("exit check wrote to a record", err)
	}
}

// AR-28: an unknown stage, a bad gate table and an
// unreadable record are never an empty success; a routed stage never meets X7.
func TestUnknownExit(t *testing.T) {
	s := testStore(t)
	d := readStory(t, s)
	expect(t, Check(s.Package, "sources", record.Story{}), 2, "unknown", 0, 1)
	expect(t, Check(t.TempDir(), "sources", d), 3, "unknown", 0, 1)
	expect(t, Check(s.Package, "unbuilt", d), 3, "unknown", 0, 1)
	for _, stage := range []string{"sources", "plan", "report"} {
		got := Check(s.Package, stage, d)
		if got.ExitCode() == 0 || got.Verdict == "met" || got.Unknowns[len(got.Unknowns)-1].Rule != "X7" {
			t.Fatal(stage, got)
		}
	}
	pkg := testpkg.Package(t)
	if err := os.WriteFile(filepath.Join(pkg, "data", "gate-rules.yaml"), []byte(`{"schema":"gate-rules/1","rows":[{"id":"X1"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := Check(pkg, "sources", d); got.ExitCode() != 3 || got.Unknowns[0].Rule != "gate-rules" {
		t.Fatal(got)
	}
}

// Expected from: C3-3 N1, G3.2/G3.3, G4.1/G4.3 and G6.2 (structural subset).
// Each row builds its own record, then lists the diagnostics at one stage.
func TestLocalCoverage(t *testing.T) {
	f := func(section string, v map[string]any, from ...string) record.Draft {
		return record.Draft{Section: section, Fields: v, From: from}
	}
	type m = map[string]any
	base := []record.Draft{f("sources", m{"text": "source"}), f("requirements", m{"source": "SRC-1", "text": "refund"}),
		f("understanding", m{"checking": []string{"REQ-1"}}), {Section: "questions", Empty: "no_questions"}}
	plan := []record.Draft{f("checks", m{"requirement": "REQ-1", "then": []string{"zero", "no charge"}}), {Section: "diff_hunks", Empty: "no_diff_hunks"}}
	// the fixture rows of a launch have the proof fields, so the later proof check refuses none of them
	const out = ".light-factory/free/QA-1/evidence/out.txt"
	run := f("runs", m{"command": "go test", "run": out, "exit_said": "1", "ended": "finished", "stand": "none: unit tests", "build": "unknown: no version route"})
	tested := []record.Draft{f("tests", m{"checks": []string{"CHK-1"}, "requirement": "REQ-1"}), run, f("results", m{"obligation": "CHK-1.1", "result": "failed", "run": "RUN-1"}, "TST-1")}
	bugs := []record.Draft{f("bugs", m{"title": "charge"}), f("bugs", m{"linked": []string{"BUG-1"}}), f("reds", m{"bug": "BUG-1", "cause": "product_bug"})}
	for _, tc := range []struct {
		name, final      string
		plan, tests, red []record.Draft
		stale            []string
		stage            string
		want             []string
	}{
		{"unplanned requirement", "report", nil, nil, nil, nil, "plan", []string{"REQ-1"}},
		{"planned", "report", plan, nil, nil, nil, "plan", nil},
		{"unlinked tests result seen at the final stage", "report", plan, tested, nil, nil, "report", []string{"RES-1", "CHK-1.2"}},
		{"renamed final stage gives the same notes", "finish", plan, tested, nil, nil, "finish", []string{"RES-1", "CHK-1.2"}},
		{"two live results for one key", "report", plan, append(slices.Clone(tested), f("results", m{"obligation": "CHK-1.1", "result": "passed", "run": "RUN-1"})), nil, nil, "tests", []string{"TST-1", "RES-1", "RES-2"}},
		{"stale source", "report", nil, nil, nil, []string{"SRC-1"}, "sources", []string{"REQ-1"}},
		{"stale requirement", "report", nil, nil, nil, []string{"REQ-1"}, "sources", []string{"UND-1"}},
		{"stale requirement of a check", "report", plan, nil, nil, []string{"REQ-1"}, "plan", []string{"CHK-1"}},
		{"stale bug", "report", nil, nil, bugs, []string{"BUG-1"}, "reds", []string{"BUG-2", "RED-1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pkg := testpkg.Package(t)
			for file, old := range map[string]string{"routes.yaml": `"report"`, "stages.yaml": `"id": "report"`, "assignments.yaml": `"report"`} {
				p := filepath.Join(pkg, "data", file)
				b, err := os.ReadFile(p)
				if err == nil {
					err = os.WriteFile(p, []byte(strings.ReplaceAll(string(b), old, strings.Replace(old, "report", tc.final, 1))), 0600)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			s := storeAt(t, pkg)
			if err := s.Write("free/QA-1/evidence/out.txt", []byte("1 failed")); err != nil {
				t.Fatal(err)
			}
			for i, rows := range [][]record.Draft{base, tc.plan, tc.tests, tc.red} {
				if _, err := record.Add(s, "QA-1", []string{"sources", "plan", "tests", "reds"}[i], "", rows); err != nil && rows != nil {
					t.Fatal(i, err)
				}
			}
			if err := record.Stale(s, "QA-1", tc.stale, "withdrawn"); tc.stale != nil && err != nil {
				t.Fatal(err)
			}
			r := Check(pkg, tc.stage, readStory(t, s))
			var got []string
			for _, d := range r.Diagnostics {
				got = append(got, d.Row)
			}
			if !slices.Equal(got, tc.want) || r.Unknowns[0].Rule != "X7" {
				t.Fatalf("want %v got %+v", tc.want, r)
			}
		})
	}
}

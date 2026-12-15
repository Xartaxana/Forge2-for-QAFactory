// card: C3-3, A27

package exitcheck

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/record"
)

func testStore(t *testing.T) local.Store {
	t.Helper()
	pkg, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	s := local.Store{Package: pkg, Work: t.TempDir(), ApprovedDigest: strings.Repeat("a", 64), Redact: func(s string) string { return s }}
	if err := record.Init(s, "QA-1", "story", "", "comparison"); err != nil {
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
// snapshot. A record's own claims must never turn missing launch IDs into [].
func TestLocalExit(t *testing.T) {
	s := testStore(t)
	d := readStory(t, s)
	check := func(ids []string) Result { return Check(s.Package, "sources", d, ids) }
	got := check(nil)
	expect(t, got, 1, "refused", 4, 1)
	for i, name := range []string{"sources", "understanding", "requirements", "questions"} {
		if got.Debts[i].Row != name || got.Debts[i].Rule != "X1" {
			t.Fatal(got)
		}
	}
	if got.Unknowns[0].Rule != "X7" || !strings.Contains(got.Unknowns[0].Default, "applicable") {
		t.Fatal(got)
	}
	if got := check([]string{"KN-1", "KN-2"}); len(got.Debts) != 6 || got.Debts[4].Row != "knowledge:KN-1" || got.Debts[5].Row != "knowledge:KN-2" {
		t.Fatal(got)
	}
	_, err := record.Add(s, "QA-1", "sources", []record.Draft{
		{Section: "sources", Fields: map[string]any{"text": "private copied request"}},
		{Section: "requirements", From: []string{"SRC-1"}, Fields: map[string]any{"source": "SRC-1", "text": "intent"}},
		{Section: "understanding", Fields: map[string]any{"goal": "check intent"}},
		{Section: "questions", Empty: "no_questions"},
	})
	if err != nil {
		t.Fatal(err)
	}
	d = readStory(t, s)
	expect(t, check(nil), 3, "unknown", 0, 1)
	expect(t, check([]string{}), 0, "met", 0, 0)
	expect(t, check([]string{"KN-1"}), 1, "refused", 1, 0)
	ids, err := record.Add(s, "QA-1", "sources", []record.Draft{
		{Section: "findings", Fields: map[string]any{"about": "knowledge:KN-1", "text": "Private explanation", "outcome": "not_applicable", "why": "not in this release"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	d = readStory(t, s)
	before, err := s.Read("stories/QA-1/record.yaml")
	if err != nil {
		t.Fatal(err)
	}
	expect(t, check(nil), 3, "unknown", 0, 1)
	expect(t, check([]string{}), 1, "refused", 1, 0)
	got = check([]string{"KN-1"})
	expect(t, got, 0, "met", 0, 0)
	encoded, err := json.Marshal(got)
	if err != nil || bytes.Contains(encoded, []byte("private")) || bytes.Contains(encoded, []byte("null")) {
		t.Fatal(string(encoded), err)
	}
	after, err := s.Read("stories/QA-1/record.yaml")
	if err != nil || !bytes.Equal(before, after) || !reflect.DeepEqual(d, readStory(t, s)) {
		t.Fatal("exit check wrote to a record", err)
	}
	if err := record.Stale(s, "QA-1", ids, "no longer current"); err != nil {
		t.Fatal(err)
	}
	d = readStory(t, s)
	expect(t, check([]string{"KN-1"}), 1, "refused", 1, 0)
}

// AR-28: absence of a gate table, unknown stages, no assigned route and
// unreadable records are not variants of an empty successful check.
func TestUnknownExit(t *testing.T) {
	s := testStore(t)
	d := readStory(t, s)
	expect(t, Check(s.Package, "sources", record.Story{}, nil), 2, "unknown", 0, 1)
	expect(t, Check(t.TempDir(), "sources", d, []string{}), 3, "unknown", 0, 1)
	expect(t, Check(s.Package, "unbuilt", d, []string{}), 3, "unknown", 0, 1)
	d.Route = "none"
	expect(t, Check(s.Package, "sources", d, nil), 3, "unknown", 0, 1)
	d.Follows = "story"
	expect(t, Check(s.Package, "sources", d, nil), 1, "refused", 4, 1)
}

// Expected from: C3-3 N1, G3.2/G3.3, G4.1/G4.3 and G6.2 (structural
// subset only). A real revision may leave live field references to history.
// Only a matching link and an outcome per obligation close the local trace;
// neither a reported failure nor a blocked check establishes trusted proof.
func TestLocalCoverage(t *testing.T) {
	s := testStore(t)
	type fields = map[string]any
	row := func(section string, values fields, from ...string) record.Draft {
		return record.Draft{Section: section, Fields: values, From: from}
	}
	add := func(stage string, rows ...record.Draft) {
		t.Helper()
		if _, err := record.Add(s, "QA-1", stage, rows); err != nil {
			t.Fatal(err)
		}
	}
	revise := func(stage, id string, replacement record.Draft) {
		t.Helper()
		if _, err := record.Revise(s, "QA-1", stage, id, replacement); err != nil {
			t.Fatal(err)
		}
	}
	stale := func(id string) {
		t.Helper()
		if err := record.Stale(s, "QA-1", []string{id}, "withdrawn"); err != nil {
			t.Fatal(err)
		}
	}
	want := func(stage string, ids ...string) {
		t.Helper()
		r := Check(s.Package, stage, readStory(t, s), nil)
		expect(t, r, 3, "unknown", 0, 1)
		if r.Unknowns[0].Rule != "X7" || len(r.Diagnostics) != len(ids) {
			t.Fatal(r)
		}
		for i, d := range r.Diagnostics {
			if d.Row != ids[i] || d.Stage != stage || !strings.HasPrefix(d.Rule, "local-") ||
				d.What == "" || !strings.Contains(d.Door, "record") {
				t.Fatal(r)
			}
		}
	}
	add("sources", row("sources", fields{"text": "source"}),
		row("requirements", fields{"source": "SRC-1", "text": "empty"}),
		row("requirements", fields{"text": "refund"}),
		row("understanding", fields{"checking": []string{"REQ-1", "REQ-2"}}),
		record.Draft{Section: "questions", Empty: "no_questions"})
	add("plan", row("expectations", fields{"requirement": "REQ-1"}),
		row("checks", fields{"requirement": "REQ-1", "then": []string{"zero", "no charge"}}),
		row("checks", fields{"requirement": "REQ-2", "mode": "manual"}),
		record.Draft{Section: "diff_hunks", Empty: "no_diff_hunks"})
	want("plan", "CHK-2", "REQ-2")
	known := Check(s.Package, "plan", readStory(t, s), []string{})
	expect(t, known, 0, "met", 0, 0)
	if len(known.Diagnostics) != 2 || known.Diagnostics[0].Rule != "local-trace" || known.Diagnostics[1].Rule != "local-plan" {
		t.Fatal(known)
	}
	missing := Check(s.Package, "plan", readStory(t, s), []string{"KN-1"})
	expect(t, missing, 1, "refused", 1, 0)
	if missing.Debts[0].Rule != "X7" || len(missing.Diagnostics) != 2 {
		t.Fatal(missing)
	}
	revise("plan", "CHK-2", row("checks", fields{"requirement": "REQ-2", "then": []string{"refund"}, "variant": "mock"}))
	want("plan")
	add("tests", row("requirements", fields{"text": "late discovery", "placement": "free wording"}))
	want("plan", "REQ-3")
	want("sources")
	stale("REQ-3")
	want("plan")
	const path = "stories/QA-1/case.md"
	if err := s.Write(path, []byte("Inspect both requirements.")); err != nil {
		t.Fatal(err)
	}
	add("tests", row("cases", fields{"path": path, "checks": []string{"CHK-1", "CHK-3"}}),
		row("tests", fields{"checks": []string{"CHK-1"}, "requirement": "REQ-1"}),
		row("links", fields{"obligation": "CHK-1.1", "test": "TST-1", "check": "CHK-3"}),
		row("results", fields{"obligation": "CHK-1.1", "status": "failed", "variant": "other"}, "TST-1"),
		record.Draft{Section: "runs", Empty: "no_runs"}, record.Draft{Section: "evidence", Empty: "no_evidence"})
	want("tests", "TST-1", "LNK-1", "RES-1")
	revise("tests", "LNK-1", row("links", fields{"obligation": "CHK-1.1", "test": "TST-1"}))
	want("tests")
	add("report", row("results", fields{"obligation": "CHK-1.2", "status": "blocked", "reason": "out of stock"}))
	want("report", "CHK-3.1")
	add("report", row("results", fields{"obligation": "CHK-3.1", "status": "not_run", "variant": "mock"}))
	want("report")
	// A direct report check must also expose an earlier conflict, even
	// when both results are owned by tests and the report adds no duplicate.
	add("tests", row("results", fields{"obligation": "CHK-1.1", "status": "passed"}))
	want("tests", "RES-4")
	conflict := Check(s.Package, "report", readStory(t, s), nil)
	expect(t, conflict, 3, "unknown", 0, 1)
	if d := conflict.Diagnostics; len(d) != 1 || d[0].Row != "RES-4" || d[0].Stage != "tests" {
		t.Fatal(conflict)
	}
	stale("RES-4")
	// Frame 2a: CHK-1 leaves the variant open, but CHK-3 pins it.
	add("tests", row("results", fields{"obligation": "CHK-3.1", "status": "passed", "variant": "other"}))
	want("tests", "RES-5")
	revise("tests", "RES-5", row("results", fields{"obligation": "CHK-1.2", "status": "passed"}, "TST-1"))
	want("tests", "RES-6")
	stale("RES-6")
	want("report")
	add("report", row("results", fields{"obligation": "CHK-1.1", "status": "passed"}))
	want("report", "RES-7")
	want("tests")
	revise("tests", "TST-1", row("tests", fields{"checks": []string{"CHK-3"}}))
	add("tests", row("results", fields{"obligation": "CHK-1.1", "status": "blocked"}))
	want("tests", "LNK-2", "TST-2")
	add("tests", row("results", fields{"obligation": "CHK-3.1", "status": "blocked", "variant": "mock"}))
	revise("plan", "CHK-3", row("checks", fields{"requirement": "REQ-2", "then": []string{"new"}}))
	want("plan")
	want("tests", "CASE-1", "LNK-2", "TST-2", "RES-9")
	add("reds", row("bugs", fields{"text": "charge"}), row("bugs", fields{"linked": []string{"BUG-1"}}),
		row("reds", fields{"bug": "BUG-1", "cause": "product_bug"}))
	want("reds")
	revise("reds", "BUG-1", row("bugs", fields{"text": "revised charge"}))
	want("reds", "BUG-2", "RED-1")
	revise("sources", "SRC-1", row("sources", fields{"text": "new rule"}))
	want("sources", "REQ-1")
	revise("sources", "REQ-1", row("requirements", fields{"text": "new", "source": "SRC-2"}))
	want("sources", "UND-1")
	revise("sources", "UND-1", row("understanding", fields{"checking": []string{"REQ-2", "REQ-4"}}))
	want("sources")
}

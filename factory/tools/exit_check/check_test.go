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

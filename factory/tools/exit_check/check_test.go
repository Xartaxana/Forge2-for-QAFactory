// card: C3-3, A27

package exitcheck

import (
	"os"
	"path/filepath"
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
		{"unplanned requirement", "reds", nil, nil, nil, nil, "plan", []string{"REQ-1"}},
		{"planned", "reds", plan, nil, nil, nil, "plan", nil},
		{"unlinked tests result seen at the final stage", "reds", plan, tested, nil, nil, "reds", []string{"RES-1", "CHK-1.2"}},
		{"renamed final stage gives the same notes", "finish", plan, tested, nil, nil, "finish", []string{"RES-1", "CHK-1.2"}},
		{"two live results for one key", "reds", plan, append(slices.Clone(tested), f("results", m{"obligation": "CHK-1.1", "result": "passed", "run": "RUN-1"})), nil, nil, "tests", []string{"TST-1", "RES-1", "RES-2"}},
		{"stale source", "reds", nil, nil, nil, []string{"SRC-1"}, "sources", []string{"REQ-1"}},
		{"stale requirement", "reds", nil, nil, nil, []string{"REQ-1"}, "sources", []string{"UND-1"}},
		{"stale requirement of a check", "reds", plan, nil, nil, []string{"REQ-1"}, "plan", []string{"CHK-1"}},
		{"stale bug", "reds", nil, nil, bugs, []string{"BUG-1"}, "reds", []string{"BUG-2", "RED-1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pkg := testpkg.Package(t)
			for file, old := range map[string]string{"stages.yaml": `"id": "reds"`, "assignments.yaml": `"reds"`, "record-schema.yaml": `"from_stage": "reds"`} {
				p := filepath.Join(pkg, "data", file)
				b, err := os.ReadFile(p)
				if err == nil {
					err = os.WriteFile(p, []byte(strings.ReplaceAll(string(b), old, strings.Replace(old, "reds", tc.final, 1))), 0600)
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
				if _, err := record.Add(s, "QA-1", []string{"sources", "plan", "tests", tc.final}[i], []string{"", "", "g1", ""}[i], rows); err != nil && rows != nil {
					t.Fatal(i, err)
				}
			}
			if err := record.Stale(s, "QA-1", tc.stale, "withdrawn"); tc.stale != nil && err != nil {
				t.Fatal(err)
			}
			group := ""
			if tc.stage == "tests" {
				group = "g1"
			}
			r := Check(shipped(t, "G1"), Input{Story: readStory(t, s), Stage: tc.stage, Group: group})
			var got []string
			for _, d := range r.Diagnostics {
				got = append(got, d.Row)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("want %v got %+v", tc.want, r)
			}
		})
	}
}

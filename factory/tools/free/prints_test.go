// card: L-467LOQ (node NE)

package free

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// Expected from: plan 10a (host_unproven kept byte-identical in `free start`, each `next` and first in each slot while the
// host is unproven, none when proven; the untrusted line in each slot; "runs no flow" in `free start`; and once, in the first `next` only):
// every string is read from the free row itself, never copied here.
func TestFreeRowPrintsKept(t *testing.T) {
	for _, isProven := range []bool{false, true} {
		old := proven
		t.Cleanup(func() { proven = old })
		proven = func(local.Store) bool { return isProven }
		s, _ := bare(t, "happy", "yes")
		items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
		front, _ := rows.FindAssignment(items, "free", "")
		rec, start := begin(t, s)
		outs := []string{start}
		for n, stage := range []string{"free_plan", "free_execute"} {
			out, err := turn(t, s, rec)
			if has := strings.Contains(out, front.Lines[rows.FreeLineNoFlow]); has != (n == 0) {
				t.Errorf("proven %v: %s: the no-flow line on next: %v (first next only)", isProven, stage, has)
			}
			brief := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, fmt.Sprintf("briefs/%d-%s.md", n+1, stage))))(t)
			if err != nil || !strings.Contains(string(brief), front.Lines[rows.FreeLineUntrusted]) {
				t.Fatalf("%s: %v\n%s", stage, err, brief)
			}
			outs = append(outs, string(brief))
		}
		if !strings.Contains(start, front.Lines[rows.FreeLineNoFlow]) {
			t.Errorf("proven %v: the no-flow line is missing from start:\n%s", isProven, start)
		}
		for i, out := range outs {
			if has := strings.Contains(out, front.HostUnproven+"\n"); has == isProven {
				t.Errorf("proven %v: print %d has host_unproven: %v", isProven, i, has)
			}
		}
	}
}

// Expected from: spec 20261219-free-request-quality Q1 test (5): after `resume --choice retry` at a dead end on road `led`, the next brief
// holds the untrusted line and, while the host is unproven, host_unproven (the prefix is not skipped after `resumed`).
func TestRetryBriefKeepsTheKnowledgePrefix(t *testing.T) {
	old := proven
	t.Cleanup(func() { proven = old })
	proven = func(local.Store) bool { return false }
	s, _ := bare(t, "planbad", "yes")
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	front, _ := rows.FindAssignment(items, "free", "")
	rec, _ := begin(t, s, "--mode", "live")
	for range 3 {
		testpkg.Ok(turn(t, s, rec))(t)
	}
	if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry"); err != nil {
		t.Fatal(out, err)
	}
	_, err := say(t, s, "next", "--task", rec.ID)
	out := string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "briefs/3-free_plan.md")))(t))
	if err != nil || !strings.Contains(out, front.Lines[rows.FreeLineUntrusted]) || !strings.Contains(out, front.HostUnproven+"\n") {
		t.Errorf("the brief after retry: %v\n%s", err, out)
	}
}

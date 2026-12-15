// card: C3-2

package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"factory/tools/rows"
)

// Expected from C3-2 K1/K2 and A27: pilot mode never softens a finding;
// only the explicitly named not-built checks may be left out of pilot CI.
func TestRowsWalkStatus(t *testing.T) {
	gap := []string{"launches.yaml: launch assignments not built"}
	miss := []string{"plan: reads an undeclared section"}
	for _, tc := range []struct {
		name   string
		result rows.WalkResult
		pilot  bool
		code   int
		text   string
	}{
		{"strict no gaps", rows.WalkResult{}, false, 0, "W1: passed"},
		{"strict incomplete", rows.WalkResult{NotBuilt: gap}, false, 3, "W1 not built:"},
		{"pilot incomplete", rows.WalkResult{NotBuilt: gap}, true, 0, "full W1 is not built"},
		{"pilot broken", rows.WalkResult{Findings: miss, NotBuilt: gap}, true, 1, "W1 finding:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if got := renderWalk(tc.result, nil, tc.pilot, &out); got != tc.code || !strings.Contains(out.String(), tc.text) {
				t.Fatalf("exit %d, output %q", got, out.String())
			}
			if tc.code != 0 && strings.Contains(out.String(), "passed") {
				t.Fatalf("failure was reported as passed: %q", out.String())
			}
		})
	}
}

type failedWalkOut struct{}

func (failedWalkOut) Write([]byte) (int, error) { return 0, errors.New("stdout closed") }

func TestRowsWalkReportsFindingsBeforeReadError(t *testing.T) {
	var out, errs bytes.Buffer
	stderr = &errs
	t.Cleanup(func() { stderr = os.Stderr })
	got := renderWalk(rows.WalkResult{Findings: []string{"unknown read"}}, errors.New("unreadable schema"), true, &out)
	if got != 1 || out.String() != "W1 finding: unknown read\n" || errs.String() != "unreadable schema\n" {
		t.Fatal(got, out.String(), errs.String())
	}
}

func TestRowsWalkCLI(t *testing.T) {
	for _, cmd := range [][]string{{"rows"}, {"rows", "walk", "--wrong"}} {
		invoke(t, "../..", 2, cmd...)
	}
	invoke(t, t.TempDir(), 1, "rows", "walk", "--pilot")
	if got := checkRows("../..", []string{"walk", "--pilot"}, failedWalkOut{}); got != 1 {
		t.Fatalf("report error: exit %d", got)
	}
}

// card: C3-5, A27

package docsbuild

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/paths"
	"factory/tools/record"
)

const reportDraft = folder + "facts/test_report.draft.md"

var draftCommand = []string{"draft", "--story", "QA-1", "--doc", "test_report"}

func readDraft(t *testing.T, s local.Store, args []string) string {
	t.Helper()
	var out bytes.Buffer
	if err := Run(s, args, &out); err != nil {
		t.Fatal(err)
	}
	path := folder + "facts/" + args[slices.Index(args, "--doc")+1] + ".draft.md"
	b, err := s.Read(path)
	if err != nil || out.String() != fmt.Sprintf("ok %s/%s %x\n", paths.Marker, path, sha256.Sum256(b)) {
		t.Fatal("draft receipt", err, out.String())
	}
	return string(b)
}

func draftRows(t *testing.T, s local.Store) {
	t.Helper()
	const note = "![private](https://invalid.test)\n# passed $99"
	add := func(stage string, rows ...record.Draft) {
		if _, err := record.Add(s, "QA-1", stage, rows); err != nil {
			t.Fatal(stage, err)
		}
	}
	add("sources",
		record.Draft{Section: "sources", Fields: map[string]any{"text": note}},
		record.Draft{Section: "requirements", From: []string{"SRC-1"}, Fields: map[string]any{"source": "SRC-1", "text": note}},
		record.Draft{Section: "requirements", Fields: map[string]any{"text": "private unplanned"}},
		record.Draft{Section: "questions", Empty: "no_questions"})
	add("plan", record.Draft{Section: "checks", From: []string{"REQ-1"}, Fields: map[string]any{"requirement": "REQ-1", "then": []string{note, "blocked", "missing"}}})
	add("tests",
		record.Draft{Section: "tests", From: []string{"CHK-1"}, Fields: map[string]any{"text": note}},
		record.Draft{Section: "links", From: []string{"CHK-1", "TST-1"}, Fields: map[string]any{"obligation": "CHK-1.1", "test": "TST-1"}},
		record.Draft{Section: "results", From: []string{"CHK-1"}, Fields: map[string]any{"obligation": "CHK-1.1", "status": "failed", "reason": note}},
		record.Draft{Section: "results", From: []string{"CHK-1"}, Fields: map[string]any{"obligation": "CHK-1.2", "status": "blocked"}})
}

// Rebuild even at the same sequence. Never trust, overwrite or append to
// existing author facts, row prose, private notes or previous Markdown.
func TestDraftRebuild(t *testing.T) {
	s := fixture(t)
	empty := readDraft(t, s, draftCommand)
	if !strings.Contains(empty, "Requirements: not recorded") || !strings.Contains(empty, "No check outcomes planned") {
		t.Fatal(empty)
	}
	draftRows(t, s)
	id, err := record.AskLocal(s, "QA-1", "report", "private question")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Write(report, []byte("private | passed")); err != nil {
		t.Fatal(err)
	}
	before, err := s.Read(folder + "record.yaml")
	if err != nil {
		t.Fatal(err)
	}
	got := readDraft(t, s, draftCommand)
	again := readDraft(t, s, []string{"draft", "--doc", "test_report", "--story", "QA-1"})
	current, err := s.Read(folder + "record.yaml")
	if err != nil || !bytes.Equal(before, current) || got != again {
		t.Fatal("unstable draft or record changed", err)
	}
	for _, want := range []string{"Local draft", "Requirements: 2", "Questions: explicitly empty", "Requirement 1 | Check 1.1 | Test 1 | Result 1", "evidence not recorded", "Check 1.2", "blocked", "Check 1.3", "not recorded: result", "Reported failures (unverified): Result 1", "Requirement 2: no check outcomes planned", "No approval or delivery"} {
		if !strings.Contains(got, want) {
			t.Error(want, got)
		}
	}
	for _, bad := range []string{"QA-1", "REQ-", "CHK-", "RES-", "private", "https:", "$99", "passed"} {
		if strings.Contains(got, bad) {
			t.Error(bad, got)
		}
	}
	if err := record.AnswerLocal(s, "QA-1", "report", id, "private answer"); err != nil {
		t.Fatal(err)
	}
	if readDraft(t, s, draftCommand) != got {
		t.Fatal("private note entered the draft")
	}
	if err := record.Resume(s, "QA-1", "report"); err != nil {
		t.Fatal(err)
	}
	if err := record.Stale(s, "QA-1", []string{"SRC-1"}, "private"); err != nil {
		t.Fatal(err)
	}
	revised := readDraft(t, s, draftCommand)
	if strings.Contains(revised, "Result 1") || !strings.Contains(revised, "Requirements: 1") {
		t.Fatal(revised)
	}
	prior, err := s.Read(report)
	if err != nil || string(prior) != "private | passed" {
		t.Fatal("facts overwritten", err)
	}
}

// Expected from C3-5 K1/K2/K4/K5 and the C4-3 local note boundary.
// Neither actor text nor a previous facts file supplies Markdown.
func TestEarlyDraft(t *testing.T) {
	s := fixture(t)
	draftRows(t, s)
	id, err := record.AskLocal(s, "QA-1", "plan", "private question")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ doc, gap string }{
		{"understanding", "Requirement 1: placement not established"},
		{"test_plan", "Requirement 2: no check outcomes planned"},
	} {
		args := []string{"draft", "--doc", tc.doc, "--story", "QA-1"}
		path := folder + "facts/" + tc.doc + ".yaml"
		if err := s.Write(path, []byte("private prior facts")); err != nil {
			t.Fatal(err)
		}
		got := readDraft(t, s, args)
		prior, err := s.Read(path)
		if err != nil || string(prior) != "private prior facts" || got != readDraft(t, s, args) {
			t.Fatal("unstable draft or facts overwritten", err)
		}
		for _, bad := range []string{"QA-1", "REQ-", "SRC-", "CHK-", "Result 1", "private", "https:", "$99", "passed", id} {
			if strings.Contains(got, bad) {
				t.Fatal(bad, got)
			}
		}
		for _, want := range []string{tc.gap, "Unconfirmed: Requirement 2", "Questions: explicitly empty", "No approval or delivery"} {
			if !strings.Contains(got, want) {
				t.Fatal(want, got)
			}
		}
		if tc.doc == "understanding" {
			if strings.Contains(got, "Check 1") || strings.Contains(got, "pending") {
				t.Fatal("later work in understanding", got)
			}
		} else {
			if !strings.Contains(got, "pending") || !strings.Contains(got, "Critic findings: not built") {
				t.Fatal(got)
			}
			if err := record.AnswerLocal(s, "QA-1", "plan", id, "private answer"); err != nil {
				t.Fatal(err)
			}
			next := readDraft(t, s, args)
			if !strings.Contains(next, "answered locally") || !strings.Contains(next, "Unconfirmed: Requirement 2") || strings.Contains(next, "private") {
				t.Fatal(next)
			}
		}
	}
}

func TestDraftRefusal(t *testing.T) {
	s := fixture(t)
	if err := s.Create(reportDraft, []byte("prior")); err != nil {
		t.Fatal(err)
	}
	refuse := func(args []string) {
		var out bytes.Buffer
		if err := Run(s, args, &out); err == nil || out.Len() != 0 {
			t.Fatal("false receipt", args, out.String())
		}
	}
	refuse([]string{"draft", "--story", "QA-1", "--doc", "manual_pass_report"})
	refuse([]string{"draft", "--story", "QA-1", "--doc", "../path"})
	refuse([]string{"draft", "--story", "other", "--doc", "test_report"})
	if _, err := record.Add(s, "QA-1", "tests", []record.Draft{{Section: "cases", Fields: map[string]any{"path": reportDraft}}}); err == nil {
		t.Fatal("case path alias")
	}
	if err := s.Write(folder+"record.yaml", []byte("broken")); err != nil {
		t.Fatal(err)
	}
	refuse(draftCommand)
	b, err := s.Read(reportDraft)
	if err != nil || string(b) != "prior" {
		t.Fatal("overwritten", err)
	}
	s = fixture(t)
	if err := s.Create(folder+"facts", []byte("not a folder")); err != nil {
		t.Fatal(err)
	}
	refuse(draftCommand)
}

// A typed reference alone need not cascade when its check is withdrawn.
// Preserve the failed claim and the broken link rather than claiming success.
func TestDraftDetachedFailure(t *testing.T) {
	s := fixture(t)
	draftRows(t, s)
	_, err := record.Add(s, "QA-1", "tests", []record.Draft{{Section: "results", Fields: map[string]any{"obligation": "CHK-1.3", "status": "failed"}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := record.Stale(s, "QA-1", []string{"CHK-1"}, "withdrawn"); err != nil {
		t.Fatal(err)
	}
	b, _ := readFacts(t, s)
	got := readDraft(t, s, draftCommand)
	for _, want := range []string{"Reported failures (unverified): Result 1", "Result 1: result without a current check outcome", fmt.Sprintf("%x", sha256.Sum256(b))} {
		if !strings.Contains(got, want) {
			t.Error(want, got)
		}
	}
}

func TestDraftEvidenceAndVocabulary(t *testing.T) {
	for _, tc := range []struct {
		status string
		file   bool
		want   string
	}{
		{"passed", true, "reported clean (unverified)"},
		{"bug", true, "reported issue (unverified)"},
		{"passed", false, "Evidence 1: evidence missing"},
		{"failed", false, "Reported failures (unverified): Result 1"},
		{"pending", true, "Planned for a person: Check 1.2"},
		{"not_run", false, "not run"},
	} {
		f := summarize(sample(tc.status), map[string]bool{"EVD-1": tc.file}, nil)
		got := string(renderDraft(f, [32]byte{}))
		if !strings.Contains(got, tc.want) || strings.Contains(got, "passed") || strings.Contains(got, "EVD-") {
			t.Error(tc.want, got)
		}
	}
	const hostile = "![link](https://invalid.test)"
	f := summarize(sample("failed"), nil, nil)
	f.Trace[0].Reason = hostile
	f.Gaps = append(f.Gaps, hostile)
	if got := string(renderDraft(f, [32]byte{})); strings.Contains(got, hostile) || !strings.Contains(got, unverified) || !strings.Contains(got, "needs review") {
		t.Fatal(got)
	}
}

// expected from: A3 report edge and G6.4; local notes never confirm a late requirement.
func TestDraftLateRequirements(t *testing.T) {
	items := sample("passed")
	fromTests := items[1]
	fromReport := item("REQ-2", "requirements", map[string]any{"source": "SRC-1", "text": "never echo this"})
	fromTests.Stage, fromReport.Stage = "tests", "report"
	items[1] = fromTests
	items = append(items, fromReport)
	f := summarize(items, map[string]bool{"EVD-1": true}, nil, fromTests, fromReport)
	if len(f.Unconfirmed) != 2 || f.Trace[0].Outcome != unverified || f.Trace[0].Reason != "unconfirmed dependency" {
		t.Fatal("late requirement credited as confirmed", f)
	}
	draft := string(renderDraft(f, [32]byte{}))
	for _, line := range []string{
		"Added after the local plan checkpoint (not confirmed): Requirement 1, Requirement 2",
		"Requirement 2: no check outcomes planned",
	} {
		if !strings.Contains(draft, line) {
			t.Fatal("missing", line)
		}
	}
	if strings.Contains(draft, "never echo this") || strings.Contains(draft, "REQ-2") {
		t.Fatal("raw late requirement in draft")
	}
}

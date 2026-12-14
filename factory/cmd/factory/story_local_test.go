// card: C4-1, C3-3, C3-5, A27

package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	exitcheck "factory/tools/exit_check"
	"factory/tools/record"
)

func localBasketPackets(t *testing.T) func(string) []record.Draft {
	t.Helper()
	if err := os.WriteFile(filepath.FromSlash(".light-factory/"+basketCase), []byte("Check zero and one item."), 0600); err != nil {
		t.Fatal(err)
	}
	var prior []record.Row
	return func(stage string) []record.Draft {
		t.Helper()
		var batch []record.Draft
		for _, row := range basketPacket(t, stage, prior) {
			if row.Section != "delivery" {
				batch = append(batch, basketDraft(t, row))
				prior = append(prior, record.Row{Stage: stage, Entry: row})
			}
		}
		return batch
	}
}

func wantDiagnostic(t *testing.T, raw, rule, row, detail string) {
	t.Helper()
	var result exitcheck.Result
	if json.Unmarshal([]byte(raw), &result) != nil || len(result.Diagnostics) != 1 {
		t.Fatal("expected one diagnostic", raw)
	}
	d := result.Diagnostics[0]
	if d.Rule != rule || d.Row != row || !strings.Contains(d.What, detail) || d.Door == "" || len(result.Debts) != 0 {
		t.Fatal("missing diagnostic or unexpected gate debt", raw)
	}
}

func TestLocalPlanDiagnostics(t *testing.T) {
	root, _ := fixture(t)
	const id = basketStory
	invoke(t, root, 0, "story", "start", "--story", id, "--route", "none", "--follows", "story", "--mode", "live")
	packet := localBasketPackets(t)
	advance := lateAdvance(t, root, id, func() string { return invoke(t, root, 0, "record", "load", "--story", id) })
	advance("sources", "product", packet("sources"))
	advance("product", "plan", packet("product"))
	raw := advance("plan", "tests", []record.Draft{
		{Section: "expectations", Empty: "no_expectations"},
		{Section: "checks", Empty: "no_checks"},
		{Section: "diff_hunks", Empty: "no_diff_hunks"},
	})
	wantDiagnostic(t, raw, "local-plan", "REQ-1", "check")
	raw = invoke(t, root, 3, "exit_check", "--story", id, "--stage", "plan", "--when", "exit")
	wantDiagnostic(t, raw, "local-plan", "REQ-1", "check")
}

func TestOneLocalStoryToDraft(t *testing.T) {
	root, _ := fixture(t)
	const id = basketStory
	steps := strings.Fields("sources product plan tests reds report")
	resume := []string{"story", "resume", "--story", id}
	advance := func(stage string, code int, drafts []record.Draft) string {
		t.Helper()
		return invokeJSON(t, root, code, map[string]any{"rows": drafts}, "story", "advance", "--story", id, "--stage", stage)
	}
	readProgress := func(raw, want string, count int) {
		t.Helper()
		var result record.LocalProgress
		if err := json.Unmarshal([]byte(raw), &result); err != nil || result.Story != id ||
			result.Next != want || result.Completed != count || result.X7 != "unknown" {
			t.Fatal("wrong resumed state or a claimed gate exit", raw, err)
		}
	}
	snapshot := func() string {
		t.Helper()
		return invoke(t, root, 0, "record", "load", "--story", id)
	}
	readProgress(invoke(t, root, 0, "story", "start", "--story", id, "--route", "none", "--follows", "story", "--mode", "live"), "sources", 0)
	invoke(t, root, 1, "story", "start", "--story", id, "--route", "none", "--follows", "story", "--mode", "live")
	packet := localBasketPackets(t)
	before := snapshot()
	advance("sources", 1, []record.Draft{{Section: "sources", Fields: map[string]any{"text": "incomplete"}}})
	if snapshot() != before {
		t.Fatal("refusal changed the canonical story")
	}
	for i, stage := range steps {
		readProgress(invoke(t, root, 0, resume...), stage, i)
		drafts := packet(stage)
		if stage == "plan" {
			before := snapshot()
			out := advance(stage, 1, []record.Draft{
				{Section: "expectations", Empty: "no_expectations"},
				{Section: "diff_hunks", Empty: "no_diff_hunks"},
			})
			if !strings.Contains(out, "X1 checks") || snapshot() != before {
				t.Fatal("missing checks leaf was not an atomic refusal", out)
			}
		}
		if stage == "tests" {
			before := snapshot()
			late := record.Draft{Section: "requirements", From: []string{"SRC-1"},
				Fields: map[string]any{"source": "SRC-1", "text": "Also check the discounted total."}}
			out := advance(stage, 1, append(append([]record.Draft{}, drafts...), late))
			if !strings.Contains(out, "REQ-2") || snapshot() != before {
				t.Fatal("late requirement without found_while must be refused atomically", out)
			}
		}
		next := ""
		if i+1 < len(steps) {
			next = steps[i+1]
		}
		readProgress(advance(stage, 0, drafts), next, i+1)
		saved := snapshot()
		advance(stage, 1, drafts)
		if snapshot() != saved {
			t.Fatal("replaying a checkpoint changed the record", i, stage)
		}
	}
	invoke(t, root, 3, "exit_check", "--story", id, "--stage", "report", "--when", "exit")
	facts := reportSnapshot(t, root, id)
	if len(facts.Trace) != 2 || facts.Trace[0].Reason != "evidence not recorded" ||
		facts.Trace[1].Reason != "blocked" || facts.Summary["could_not_verify"] != 2 {
		t.Fatal("canonical facts lost the failure or misrepresented evidence", facts)
	}
	saved := snapshot()
	digests := localDrafts(t, root, id, nil)
	if snapshot() != saved || strings.TrimSpace(invoke(t, root, 0, "record", "load", "--story", id, "--section", "delivery")) != "[]" {
		t.Fatal("a local draft changed the story or created a delivery")
	}
	invoke(t, root, 0, "record", "stale", "--story", id, "--id", "SRC-1", "--reason", "fixture source withdrawn")
	readProgress(invoke(t, root, 0, resume...), "sources", 0)
	localDrafts(t, root, id, digests)
	startRepair := snapshot()
	advance("sources", 1, []record.Draft{{Section: "sources", Fields: map[string]any{"text": "incomplete repair"}}})
	if snapshot() != startRepair {
		t.Fatal("partial repair consumed rows or a checkpoint")
	}
	replacement := []record.Draft{
		{Section: "sources", Fields: map[string]any{"text": "Corrected basket reference"}},
		{Section: "requirements", From: []string{"SRC-2"}, Fields: map[string]any{"source": "SRC-2", "text": "Empty costs zero."}},
		{Section: "understanding", From: []string{"REQ-2"}, Fields: map[string]any{"goal": "Check the total", "checking": []string{"REQ-2"}}},
	}
	readProgress(advance("sources", 0, replacement), "product", 1)
	readProgress(advance("product", 0, []record.Draft{}), "plan", 2)
	lateRepair := record.Draft{Section: "requirements", From: []string{"SRC-2"},
		Fields: map[string]any{"source": "SRC-2", "text": "Also check the discounted total."}}
	invokeJSON(t, root, 0, map[string]any{"rows": []record.Draft{lateRepair}},
		"record", "add", "--story", id, "--stage", "sources")
	readProgress(invoke(t, root, 0, resume...), "sources", 0)
	readProgress(advance("sources", 0, []record.Draft{}), "product", 1)
	readProgress(advance("product", 0, []record.Draft{}), "plan", 2)
	out := advance("plan", 1, []record.Draft{{Section: "expectations", Empty: "no_expectations"}})
	if !strings.Contains(out, "X1 checks") || !strings.Contains(out, "advisory local-plan REQ-2") ||
		!strings.Contains(out, "advisory local-plan REQ-3") {
		t.Fatal("repair hid uncovered requirements", out)
	}
	var repairedPlan []record.Draft
	for _, req := range []string{"REQ-2", "REQ-3"} {
		repairedPlan = append(repairedPlan,
			record.Draft{Section: "expectations", Fields: map[string]any{"requirement": req, "kind": "source"}},
			record.Draft{Section: "checks", From: []string{req}, Fields: map[string]any{"requirement": req, "then": []string{"confirm the total"}}},
		)
	}
	readProgress(advance("plan", 0, repairedPlan), "tests", 3)
}

// C3-5 K1/K2: withdrawing the basket source changes all three projections,
// even though staling rows does not advance the record sequence.
func localDrafts(t *testing.T, root, id string, prior map[string]string) map[string]string {
	t.Helper()
	digests := map[string]string{}
	for _, d := range []struct{ doc, first, last string }{
		{"understanding", "Requirement 1 | Source 1", "checking"},
		{"test_plan", "Requirement 1 | Check 1", "Check 1.2"},
		{"test_report", "Requirement 1 | Check 1.1 | Test 1 | Result 1", "Result 2"},
	} {
		body, digest := localDraft(t, root, id, d.doc)
		if prior == nil {
			if !strings.Contains(body, d.first) || !strings.Contains(body, d.last) {
				t.Fatal("missing live trace", body)
			}
		} else if digest == prior[d.doc] || strings.Contains(body, "Requirement 1") || strings.Contains(body, "Check 1.") || strings.Contains(body, "Result 1") {
			t.Fatal("draft reused stale facts or outcomes", body)
		}
		digests[d.doc] = digest
	}
	return digests
}

func localDraft(t *testing.T, root, id, doc string) (string, string) {
	t.Helper()
	body := readDraftReceipt(t, root, id, doc)
	digest := readLocalFacts(t, root, id, doc, nil)
	assertMatchingFacts(t, body, digest)
	return body, digest
}

func readDraftReceipt(t *testing.T, root, id, doc string) string {
	t.Helper()
	name := ".light-factory/stories/" + id + "/facts/" + doc
	out := invoke(t, root, 0, "docs_build", "draft", "--story", id, "--doc", doc)
	body, err := os.ReadFile(filepath.FromSlash(name + ".draft.md"))
	if err != nil || strings.TrimSpace(out) != fmt.Sprintf("ok %s.draft.md %x", name, sha256.Sum256(body)) {
		t.Fatal("draft receipt mismatch", err, out)
	}
	return string(body)
}

func assertMatchingFacts(t *testing.T, body, digest string) {
	t.Helper()
	if !strings.Contains(body, "Matching facts (SHA-256): "+digest) {
		t.Fatal("facts mismatch", body)
	}
}

// Expected from: A3, C3-3 and C4-1. A local checkpoint is not approval.
// Keep the original basket work across two shortfalls and one reported gap.
func TestLocalLateRequirements(t *testing.T) {
	root, _ := fixture(t)
	const id = basketStory
	invoke(t, root, 0, "story", "start", "--story", id, "--route", "none", "--follows", "story", "--mode", "live")
	packet := localBasketPackets(t)
	snapshot := func() string { return invoke(t, root, 0, "record", "load", "--story", id) }
	advance := lateAdvance(t, root, id, snapshot)
	late := func(source, found string) record.Draft {
		return record.Draft{Section: "requirements", Fields: map[string]any{
			"text": "Check the discount found during " + found, "source": source, "found_while": found}}
	}
	advance("sources", "product", packet("sources"))
	advance("product", "plan", packet("product"))
	advance("plan", "tests", packet("plan"))
	tests := append(packet("tests"), late("SRC-1", "other: checking the price"))
	invoke(t, root, 0, "record", "pause", "--story", id, "--stage", "tests", "--reason", "inspect price")
	advance("tests", "refused", tests)
	invoke(t, root, 0, "record", "resume", "--story", id, "--stage", "tests")
	advance("tests", "refused", append(tests, late("REQ-1", "tests")))
	advance("tests", "refused", append(tests, record.Draft{Section: "requirements", Fields: map[string]any{"text": "No source.", "found_while": "tests"}}))
	duplicate := record.Draft{Section: "results", Fields: map[string]any{"obligation": "CHK-1.1", "status": "green"}}
	wantDiagnostic(t, advance("tests", "plan", append(tests, duplicate)), "local-trace", "RES-2", "one live result")
	invoke(t, root, 0, "record", "stale", "--story", id, "--id", "RES-2", "--reason", "duplicate")
	brief := invoke(t, root, 0, "story", "context", "--story", id, "--stage", "plan")
	if !strings.Contains(brief, `"unconfirmed":["REQ-2"]`) {
		t.Fatal("scope preview lost the pending late requirement", brief)
	}
	empty := []record.Draft{}
	check := record.Draft{Section: "checks", Fields: map[string]any{"requirement": "REQ-2", "then": []string{"discount applies"}}}
	expectation := record.Draft{Section: "expectations", Fields: map[string]any{"requirement": "REQ-2", "kind": "source"}}
	wantDiagnostic(t, advance("plan", "tests", []record.Draft{expectation}), "local-plan", "REQ-2", "check")
	invoke(t, root, 0, "record", "stale", "--story", id, "--id", "EXP-2", "--reason", "review expectation")
	wantDiagnostic(t, advance("plan", "tests", []record.Draft{check}), "local-plan", "REQ-2", "expectation")
	invokeJSON(t, root, 0, map[string]any{"rows": []record.Draft{expectation}}, "record", "add", "--story", id, "--stage", "plan")
	advance("plan", "tests", empty)
	advance("tests", "reds", empty)
	advance("reds", "plan", append(packet("reds"), late("SRC-1", "analysis")))
	invoke(t, root, 0, "record", "stale", "--story", id, "--id", "REQ-3", "--reason", "duplicate")
	advance("plan", "tests", empty)
	advance("tests", "reds", empty)
	advance("reds", "report", empty)
	report := packet("report")
	advance("report", "refused", append(report, late("SRC-1", " ")))
	wantDiagnostic(t, advance("report", "", append(report, late("SRC-1", "report"))), "local-trace", "CHK-2.1", "result")
	result := record.Draft{Section: "results", Fields: map[string]any{"obligation": "CHK-2.1", "status": "passed"}}
	invokeJSON(t, root, 0, map[string]any{"rows": []record.Draft{result}}, "record", "add", "--story", id, "--stage", "report")
	if out := advance("report", "", empty); strings.Contains(out, "local-trace") || strings.Contains(out, "local-plan") {
		t.Fatal("repair left obsolete diagnostics", out)
	}
	assertLateReport(t, root, id, snapshot())
	var d record.Story
	invoke(t, root, 0, "record", "stale", "--story", id, "--id", "REQ-2", "--reason", "withdrawn")
	advance("plan", "tests", empty)
	advance("tests", "reds", empty)
	advance("reds", "report", empty)
	advance("report", "", empty)
	if json.Unmarshal([]byte(snapshot()), &d) != nil || len(d.Live("checks")) != 1 || d.Live("checks")[0].ID != "CHK-1" || len(d.Live("results")) != 2 {
		t.Fatal("withdrawing one requirement damaged an unrelated check or left a dangling result")
	}
}

func lateAdvance(t *testing.T, root, id string, snapshot func() string) func(string, string, []record.Draft) string {
	return func(stage, next string, rows []record.Draft) string {
		t.Helper()
		code, before := 0, ""
		if next == "refused" {
			code, before = 1, snapshot()
		}
		raw := invokeJSON(t, root, code, map[string]any{"rows": rows}, "story", "advance", "--story", id, "--stage", stage)
		if code == 1 {
			if snapshot() != before {
				t.Fatal("refusal changed the story", raw)
			}
			return raw
		}
		var p record.LocalProgress
		if json.Unmarshal([]byte(raw), &p) != nil || p.Next != next || p.X7 != "unknown" {
			t.Fatal("wrong checkpoint after discovery", raw)
		}
		return raw
	}
}

func assertLateReport(t *testing.T, root, id, snapshot string) {
	t.Helper()
	raw := invoke(t, root, 0, "story", "resume", "--story", id)
	var d record.Story
	if !strings.Contains(raw, `"unconfirmed":["REQ-2","REQ-4"]`) || json.Unmarshal([]byte(snapshot), &d) != nil ||
		d.ApprovedPlanSeq != nil || len(d.Live("requirements")) != 3 || len(d.Live("checks")) != 2 || len(d.Live("results")) != 3 ||
		d.Live("requirements")[1].Stage != "tests" || d.Live("requirements")[2].Stage != "report" {
		t.Fatal("lost original scope or invented approval", raw)
	}
	out := invoke(t, root, 3, "exit_check", "--story", id, "--stage", "report", "--when", "exit")
	if !strings.Contains(out, `"row":"REQ-2"`) || !strings.Contains(out, `"row":"REQ-4"`) ||
		strings.Count(out, "unconfirmed") != 2 || !strings.Contains(out, "not proven") {
		t.Fatal("late requirements not visible as provisional", out)
	}
	facts := reportSnapshot(t, root, id)
	if !slices.Equal(facts.LateRequirements, []string{"REQ-2", "REQ-4"}) ||
		!slices.Contains(facts.Gaps, "no obligations for requirement: REQ-4") ||
		len(facts.Trace) != 3 || facts.Trace[2].Outcome != "could not verify" {
		t.Fatal("report lost the gap or credited the unconfirmed requirement", facts)
	}
	for _, doc := range []string{"understanding", "test_plan"} {
		var early struct {
			Unconfirmed []string `json:"unconfirmed"`
		}
		readLocalFacts(t, root, id, doc, &early)
		if !slices.Equal(early.Unconfirmed, facts.LateRequirements) {
			t.Fatal("late requirements are not provisional in", doc, early.Unconfirmed)
		}
	}
}

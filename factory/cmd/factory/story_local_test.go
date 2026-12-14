// card: C4-1, C3-3, C3-5, A27

package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/record"
)

func TestOneLocalStoryToDraft(t *testing.T) {
	root, _ := fixture(t)
	const id = basketStory
	steps := strings.Fields("sources product plan tests reds report")
	resume := []string{"story", "local", "resume", "--story", id}
	advance := func(stage string, code int, drafts []record.Draft) string {
		t.Helper()
		return invokeJSON(t, root, code, map[string]any{"rows": drafts}, "story", "local", "advance", "--story", id, "--stage", stage)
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
	readProgress(invoke(t, root, 0, "story", "local", "start", "--story", id), "sources", 0)
	invoke(t, root, 1, "story", "local", "start", "--story", id)
	if err := os.WriteFile(filepath.FromSlash(".light-factory/"+basketCase), []byte("Check zero and one item."), 0600); err != nil {
		t.Fatal(err)
	}
	before := snapshot()
	advance("sources", 1, []record.Draft{{Section: "sources", Fields: map[string]any{"text": "incomplete"}}})
	if snapshot() != before {
		t.Fatal("refusal changed the canonical story")
	}
	var prior []record.Row
	for i, stage := range steps {
		readProgress(invoke(t, root, 0, resume...), stage, i)
		packet := basketPacket(t, stage, prior)
		drafts := []record.Draft{}
		for _, row := range packet {
			if row.Section == "delivery" {
				continue
			}
			drafts = append(drafts, basketDraft(t, row))
			prior = append(prior, record.Row{Stage: stage, Entry: row})
		}
		if stage == "plan" {
			before := snapshot()
			out := advance(stage, 1, []record.Draft{
				{Section: "expectations", Empty: "no_expectations"},
				{Section: "checks", Empty: "no_checks"},
				{Section: "diff_hunks", Empty: "no_diff_hunks"},
			})
			if !strings.Contains(out, "REQ-1") || snapshot() != before {
				t.Fatal("uncovered live requirement was not an atomic refusal", out)
			}
		}
		if stage == "tests" {
			before := snapshot()
			late := record.Draft{Section: "requirements", From: []string{"SRC-1"},
				Fields: map[string]any{"source": "SRC-1", "text": "Also check the discounted total."}}
			out := advance(stage, 1, append(append([]record.Draft{}, drafts...), late))
			if !strings.Contains(out, "REQ-2") || snapshot() != before {
				t.Fatal("late uncovered requirement was lost or written without its check", out)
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
	out := invoke(t, root, 0, "docs_build", "draft", "--story", id, "--doc", "test_report")
	path := ".light-factory/stories/" + id + "/facts/test_report.draft.md"
	body, err := os.ReadFile(filepath.FromSlash(path))
	if err != nil || strings.TrimSpace(out) != fmt.Sprintf("ok %s %x", path, sha256.Sum256(body)) ||
		!strings.Contains(string(body), "Requirement 1") || !strings.Contains(string(body), "Result 1") || !strings.Contains(string(body), "Result 2") {
		t.Fatal("expected a private draft with both outcomes and a matching receipt", err)
	}
	if strings.TrimSpace(invoke(t, root, 0, "record", "load", "--story", id, "--section", "delivery")) != "[]" {
		t.Fatal("local report created a delivery")
	}
	invoke(t, root, 0, "record", "stale", "--story", id, "--id", "SRC-1", "--reason", "fixture source withdrawn")
	readProgress(invoke(t, root, 0, resume...), "sources", 0)
	newReceipt := invoke(t, root, 0, "docs_build", "draft", "--story", id, "--doc", "test_report")
	newBody, err := os.ReadFile(filepath.FromSlash(path))
	if err != nil || newReceipt == out || strings.Contains(string(newBody), "Result 1") ||
		strings.TrimSpace(newReceipt) != fmt.Sprintf("ok %s %x", path, sha256.Sum256(newBody)) {
		t.Fatal("draft reused a stale outcome", err)
	}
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
	out = advance("plan", 1, []record.Draft{{Section: "expectations", Empty: "no_expectations"}})
	if !strings.Contains(out, "REQ-2") || !strings.Contains(out, "REQ-3") {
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

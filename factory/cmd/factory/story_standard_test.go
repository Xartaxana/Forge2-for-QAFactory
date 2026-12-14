// card: C4-1, A27, C3-1, C3-3, C3-5, C4-3, C4-8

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

// expected from: C4-1, C3-1, C3-3, C3-5, C4-3, C4-8. A basket incorrectly
// charges for one item at zero quantity; a second check remains unobserved.
// The synthetic replay carries each draft in a text row. Only the operator
// transfers those drafts into the story. The fixture cannot supply proof.
const basketStory = "QA-BASKET"
const basketCase = "stories/" + basketStory + "/basket.md"

func basketPacket(t *testing.T, stage string, prior []record.Row) []record.Entry {
	t.Helper()
	var rows []record.Entry
	add := func(section string, fields map[string]any, from ...string) {
		data, err := json.Marshal(record.Draft{Section: section, Fields: fields, From: from})
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, record.Entry{Section: section, Text: string(data)})
	}
	empty := func(section string) {
		rows = append(rows, record.Entry{Section: section, EmptyReason: "no_" + section})
	}
	need := func(section string) record.Item {
		for _, row := range prior {
			if row.Section == section {
				return record.Item{Draft: basketDraft(t, row.Entry)}
			}
		}
		t.Fatal("missing handoff", stage, section)
		return record.Item{}
	}
	switch stage {
	case "sources":
		add("sources", map[string]any{"text": "The basket total is five times the item count."})
		add("requirements", map[string]any{"source": "SRC-1", "text": "Empty costs zero; two cost ten."}, "SRC-1")
		add("understanding", map[string]any{"goal": "Check the total", "checking": []string{"REQ-1"}}, "REQ-1")
		empty("questions")
	case "product":
		if need("requirements").Text("source") != "SRC-1" {
			t.Fatal("lost requirement source")
		}
		empty("runs")
		empty("evidence")
		add("findings", map[string]any{"text": "Only zero and one item are available in this fixture."}, "REQ-1")
	case "plan":
		if need("findings").Text("text") == "" || need("requirements").Text("text") == "" {
			t.Fatal("missing scope or oracle")
		}
		add("expectations", map[string]any{"requirement": "REQ-1", "kind": "source"})
		add("checks", map[string]any{"requirement": "REQ-1", "then": []string{"zero", "ten"}}, "EXP-1")
		empty("diff_hunks")
	case "tests":
		if !slices.Equal(need("checks").List("then"), []string{"zero", "ten"}) {
			t.Fatal("wrong expectations")
		}
		total := func(n int) int { return max(1, n) * 5 } // seeded wrong minimum
		if total(0) == 0 || total(1) != 5 {
			t.Fatal("seed not detected or failed positive control")
		}
		add("cases", map[string]any{"path": basketCase, "checks": []string{"CHK-1"}})
		add("tests", map[string]any{"text": "basket total", "checks": []string{"CHK-1"}}, "CHK-1")
		add("links", map[string]any{"obligation": "CHK-1.1", "test": "TST-1"}, "TST-1")
		empty("runs")
		empty("evidence")
		add("results", map[string]any{"obligation": "CHK-1.1", "status": "failed",
			"reason": fmt.Sprintf("empty got %d instead of 0; one got %d", total(0), total(1))}, "CHK-1", "TST-1")
	case "reds":
		result := need("results")
		if result.Text("status") != "failed" || result.Text("obligation") != "CHK-1.1" {
			t.Fatal("failure lost")
		}
		add("bugs", map[string]any{"text": "minimum charge", "fact": result.Text("reason")}, "RES-1")
		add("reds", map[string]any{"bug": "BUG-1", "cause": "product_bug"}, "BUG-1")
	case "report":
		if need("reds").Text("bug") != "BUG-1" || need("findings").Text("text") == "" {
			t.Fatal("missing failure analysis or unobserved scope")
		}
		add("results", map[string]any{"status": "blocked", "obligation": "CHK-1.2", "reason": need("findings").Text("text")}, "CHK-1", "FND-1")
		rows = append(rows, record.Entry{Section: "delivery", Text: "Synthetic only: " + need("bugs").Text("fact") + "; two could not be verified."})
	default:
		t.Fatal("unknown stage", stage)
	}
	return rows
}

func basketDraft(t *testing.T, row record.Entry) record.Draft {
	t.Helper()
	if row.EmptyReason != "" {
		return record.Draft{Section: row.Section, Empty: row.EmptyReason}
	}
	var d record.Draft
	if err := json.Unmarshal([]byte(row.Text), &d); err != nil || row.Section != d.Section {
		t.Fatal("wrong draft", row, err)
	}
	return d
}

// The synthetic prefix remains in memory. Persist drafts in one operator
// record only after replay validates all six handoffs.
func TestBasketReplay(t *testing.T) {
	root, _ := fixture(t)
	stages := strings.Fields("sources product plan tests reds report")
	var sheet record.Record
	steps := []map[string]any{}
	var batches [][]record.Draft
	prefix := func() map[string]any { return map[string]any{"kind": "synthetic", "steps": steps} }
	for _, stage := range stages {
		raw := invokeJSON(t, root, 0, prefix(), "story", "next")
		var next struct {
			Stage  struct{ ID string }
			Inputs []record.Row
		}
		if err := json.Unmarshal([]byte(raw), &next); err != nil || next.Stage.ID != stage {
			t.Fatal(raw, err)
		}
		all := sheet.Read(nil)
		var prior []record.Row
		for _, ref := range next.Inputs {
			if ref.Seq < 1 || ref.Seq > len(all) || all[ref.Seq-1].Stage != ref.Stage || all[ref.Seq-1].Section != ref.Section {
				t.Fatal("unresolved handoff", ref)
			}
			prior = append(prior, all[ref.Seq-1])
		}
		reply := basketPacket(t, stage, prior)
		if err := sheet.Commit(stage, reply); err != nil {
			t.Fatal(err)
		}
		steps = append(steps, map[string]any{"stage": stage, "knowledge_given": []string{}, "rows": reply})
		var drafts []record.Draft
		for _, row := range reply {
			if row.Section != "delivery" {
				drafts = append(drafts, basketDraft(t, row))
			}
		}
		batches = append(batches, drafts)
	}
	var final struct {
		ReportSHA256 string `json:"fixture_report_sha256"`
		Status       string
	}
	raw := invokeJSON(t, root, 0, prefix(), "story", "replay")
	want := "Synthetic only: empty got 5 instead of 0; one got 5; two could not be verified."
	if err := json.Unmarshal([]byte(raw), &final); err != nil || final.ReportSHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(want))) || !strings.Contains(final.Status, "unmeasured") {
		t.Fatal(raw, err)
	}
	if entries, err := os.ReadDir(".light-factory/stories"); len(entries) != 0 || err != nil && !os.IsNotExist(err) {
		t.Fatal("synthetic replay left a saved story", entries, err)
	}
	invoke(t, root, 0, "story", "start", "--story", basketStory, "--route", "none", "--follows", "story", "--mode", "live")
	if err := os.WriteFile(filepath.FromSlash(".light-factory/"+basketCase), []byte("Check zero and one item."), 0600); err != nil {
		t.Fatal(err)
	}
	out := invokeJSON(t, root, 0, map[string]string{"text": "Which item count is unavailable?"}, "record", "ask-local", "--story", basketStory, "--stage", "sources")
	var id string
	if err := json.Unmarshal([]byte(out), &id); err != nil || id == "" {
		t.Fatal("missing local question", err)
	}
	invokeJSON(t, root, 0, map[string]string{"text": "Two items are unavailable."}, "record", "answer-local", "--story", basketStory, "--stage", "sources", "--id", id)
	invoke(t, root, 0, "record", "resume", "--story", basketStory, "--stage", "sources")
	for i, stage := range stages {
		advanceBasket(t, root, stage, batches[i])
		basketOperator(t, root, stage, id)
		raw := invoke(t, root, 3, "exit_check", "--story", basketStory, "--stage", stage, "--when", "exit")
		var gate exitcheck.Result
		if err := json.Unmarshal([]byte(raw), &gate); err != nil || len(gate.Debts) != 0 ||
			len(gate.Unknowns) != 1 || gate.Unknowns[0].Rule != "X7" || gate.Verdict != "unknown" {
			t.Fatal(raw, err)
		}
	}
	invoke(t, root, 0, "record", "check", "--story", basketStory)
	f := reportSnapshot(t, root, basketStory)
	if f.Summary["could_not_verify"] != 2 || !slices.Equal(f.NotProven, []string{"CHK-1.1", "CHK-1.2"}) ||
		!slices.Equal(f.ReportedFailures, []string{"RES-1"}) || len(f.Trace) != 2 {
		t.Fatal("operator credited a synthetic run or lost a failure", f)
	}
	a, b := f.Trace[0], f.Trace[1]
	if a.Requirement != "REQ-1" || a.Obligation != "CHK-1.1" || a.Reason != "evidence not recorded" ||
		!slices.Equal(a.Tests, []string{"TST-1"}) || !slices.Equal(a.Results, []string{"RES-1"}) ||
		b.Requirement != "REQ-1" || b.Obligation != "CHK-1.2" || b.Reason != "blocked" ||
		len(b.Tests) != 0 || !slices.Equal(b.Results, []string{"RES-2"}) {
		t.Fatal("operator credited a synthetic run or lost a result", f)
	}
}

// These local notes, facts and previews remain outside the synthetic replay.
func basketOperator(t *testing.T, root, stage, id string) {
	t.Helper()
	switch stage {
	case "sources":
		var f struct {
			Placement struct{ Checking []string }
			Notes     []struct{ ID, Status string } `json:"local_questions"`
		}
		readLocalFacts(t, root, basketStory, "understanding", &f)
		if !slices.Equal(f.Placement.Checking, []string{"REQ-1"}) || len(f.Notes) != 1 || f.Notes[0].ID != id || f.Notes[0].Status != "answered locally" {
			t.Fatal("missing scope or local answer", f)
		}
	case "plan":
		var f struct {
			Plan struct {
				Checks []struct {
					Check, Requirement string
					Obligations        []string
				}
			}
		}
		readLocalFacts(t, root, basketStory, "test_plan", &f)
		c := f.Plan.Checks
		if len(c) != 1 || c[0].Check != "CHK-1" || c[0].Requirement != "REQ-1" || !slices.Equal(c[0].Obligations, []string{"CHK-1.1", "CHK-1.2"}) {
			t.Fatal("missing obligations", f)
		}
	case "tests":
		proposal := json.RawMessage(`{"form":"[{id}]","tests":[{"test":"TST-1","before":"basket total","after":"[CASE-1] basket total"}]}`)
		out := invokeJSON(t, root, 2, proposal, "case_ids", "preview", "--story", basketStory)
		var link struct {
			Publication string
			Matched     int
		}
		if err := json.Unmarshal([]byte(out), &link); err != nil || link.Matched != 1 || link.Publication != "unknown" {
			t.Fatal("invalid local case preview", out, err)
		}
	}
}

// card: C3-5, A27

package docsbuild

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"factory/tools/record"
)

func item(id, section string, fields map[string]any) record.Item {
	return record.Item{ID: id, Draft: record.Draft{Section: section, Fields: fields}}
}

func sample(status string) []record.Item {
	runStatus := "green"
	if status == "bug" || status == "red" {
		runStatus = "failed"
	}
	return []record.Item{
		item("SRC-1", "sources", map[string]any{"text": "do not copy raw input"}),
		item("REQ-1", "requirements", map[string]any{"source": "SRC-1"}),
		item("CHK-1", "checks", map[string]any{"requirement": "REQ-1", "then": []string{"a", "b"}, "mode": "person"}),
		item("RES-1", "results", map[string]any{"obligation": "CHK-1.1", "status": status, "run": "RUN-1", "evidence": []string{"EVD-1"}}),
		item("RUN-1", "runs", map[string]any{"status": runStatus}),
		item("EVD-1", "evidence", map[string]any{"run": "RUN-1", "path": "ignored"}),
	}
}

// C3-5 K1, K5, K7. A linked file is not independent confirmation.
func TestClaimBoundaries(t *testing.T) {
	for _, tc := range []struct {
		status       string
		present      bool
		outcome, gap string
		left         int
	}{
		{"passed", false, unverified, "evidence missing: EVD-1", 2},
		{"green", true, reportedClean, "not independently verified", 2},
		{"bug", true, reportedIssue, "not independently verified", 2},
		{"red", false, unverified, "evidence missing: EVD-1", 2},
		{"pending", true, unverified, "pending: judgment owed", 1},
		{"not_run", true, unverified, "not_run", 2},
	} {
		t.Run(tc.status, func(t *testing.T) {
			items := sample(tc.status)
			f := summarize(items, map[string]bool{"EVD-1": tc.present}, nil)
			if len(f.Trace) != 2 || f.Trace[0].Outcome != tc.outcome || !strings.Contains(f.Trace[0].Reason, tc.gap) ||
				len(f.LeftToPerson) != tc.left || len(f.NotProven) != 2 || f.Trace[1].Outcome != unverified {
				t.Fatalf("unsubstantiated facts: %+v", f)
			}
			b, err := json.Marshal(f)
			if err != nil || strings.Contains(string(b), "do not copy") || strings.Contains(string(b), "passed") {
				t.Fatal("raw input or pass", err)
			}
		})
	}
}

func TestWholeLists(t *testing.T) {
	items := []record.Item{{ID: "BUG-1", Draft: record.Draft{Section: "bugs", Empty: "no_bugs"}}}
	for i := 1; i <= 300; i++ {
		items = append(items, item(fmt.Sprintf("REQ-%d", i), "requirements", nil))
	}
	items = append(items, item("INTERNAL-1", "factory_findings", map[string]any{"text": "confidential"}))
	f := summarize(items, nil, []string{"tests"})
	if f.Sections["requirements"].Count != 300 || f.Sections["requirements"].IDs[299] != "REQ-300" ||
		f.Sections["bugs"].Empty[0] != "no_bugs" || f.Sections["tests"].Status != "not recorded: tests" || f.Summary != nil {
		t.Fatal("absent, empty or whole-list contract lost")
	}
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "INTERNAL") || strings.Contains(string(b), "confidential") || strings.Contains(string(b), "factory_findings") {
		t.Fatal("internal defect disclosed")
	}
}

// C3-5 K2/K7: one result must not borrow a witness from another run.
func TestTraceability(t *testing.T) {
	items := append(sample("passed"),
		item("TST-1", "tests", nil), item("TST-2", "tests", nil),
		item("LNK-1", "links", map[string]any{"obligation": "CHK-1.1", "test": "TST-1"}),
		item("LNK-2", "links", map[string]any{"obligation": "CHK-1.1", "test": "TST-2"}),
		item("LNK-3", "links", map[string]any{"obligation": "CHK-1.2", "test": "TST-1"}),
		item("ASM-1", "assumptions", nil))
	items[5].Fields["run"] = "RUN-2"
	f := summarize(items, map[string]bool{"EVD-1": true}, nil)
	if len(f.Trace[0].Tests) != 2 || len(f.Trace[1].Tests) != 1 || f.Trace[0].Outcome != unverified ||
		f.Trace[0].Reason != "run and evidence not linked" || f.Unconfirmed[0] != "ASM-1" {
		t.Fatal(f)
	}
	items = append(items, items[3])
	if got := summarize(items, nil, nil); got.Trace[0].Reason != "multiple live results; review needed" {
		t.Fatal(got.Trace)
	}
}

func TestIncompleteSources(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		edit         func([]record.Item)
	}{
		{"missing requirement", "requirement not recorded", func(a []record.Item) { a[2].Fields["requirement"] = "REQ-7" }},
		{"missing source", "requirement source unconfirmed", func(a []record.Item) { a[1].Fields["source"] = "SRC-8" }},
		{"no evidence", "evidence not recorded", func(a []record.Item) { delete(a[3].Fields, "evidence") }},
		{"stale evidence", "evidence is not live", func(a []record.Item) { a[5].Empty = "no_evidence" }},
		{"timeout", "run status does not support result", func(a []record.Item) { a[4].Fields["status"] = "timeout" }},
		{"run failed", "run status does not support result", func(a []record.Item) { a[4].Fields["status"] = "failed" }},
		{"other environment", "execution variant not aligned", func(a []record.Item) { a[2].Fields["variant"] = "other" }},
		{"other evidence", "evidence variant not aligned", func(a []record.Item) { a[5].Fields["variant"] = "other" }},
		{"unknown status", "result not recognized", func(a []record.Item) { a[3].Fields["status"] = "uncertain" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := sample("green")
			tc.edit(a)
			f := summarize(a, map[string]bool{"EVD-1": true}, nil)
			if f.Trace[0].Reason != tc.reason || f.Trace[0].Outcome != unverified {
				t.Fatal(f.Trace)
			}
		})
	}
}
func TestUnconfirmedAndUnassigned(t *testing.T) {
	a := append(sample("green"), item("ASM-1", "assumptions", nil),
		item("EXP-1", "expectations", map[string]any{"requirement": "REQ-1"}),
		item("REQ-2", "requirements", map[string]any{"source": "SRC-1"}),
		item("RES-2", "results", map[string]any{"status": "failed", "obligation": "CHK-9.2"}))
	a[7].From = []string{"ASM-1", "REQ-1"}
	f := summarize(a, map[string]bool{"EVD-1": true}, nil)
	if f.Trace[0].Outcome != unverified || f.Trace[0].Reason != "unconfirmed dependency" ||
		strings.Join(f.Unconfirmed, ",") != "REQ-1,ASM-1" || strings.Join(f.FailureClaims, ",") != "RES-2" ||
		strings.Join(f.Gaps, ",") != "no obligations for requirement: REQ-2,result without live obligation: RES-2" {
		t.Fatal(f)
	}
}

func TestIncompleteProjection(t *testing.T) {
	a := sample("red")
	delete(a[2].Fields, "then")
	f := summarize(a, nil, nil)
	if f.Summary != nil || len(f.Gaps) != 4 || len(f.FailureClaims) != 1 {
		t.Fatal("orphan result must not yield a clean count", f)
	}
}

func TestNoBorrowedLinks(t *testing.T) {
	a := append(sample("green"), item("TST-1", "tests", nil),
		item("LNK-1", "links", map[string]any{"obligation": "CHK-1.1", "test": "TST-1", "check": "CHK-7"}),
		item("TST-2", "tests", map[string]any{"checks": []string{"CHK-2"}}),
		item("LNK-2", "links", map[string]any{"obligation": "CHK-1.1", "test": "TST-2"}),
		item("TST-3", "tests", map[string]any{"requirement": "REQ-3"}),
		item("LNK-3", "links", map[string]any{"obligation": "CHK-1.1", "test": "TST-3"}))
	f := summarize(a, map[string]bool{"EVD-1": true}, nil)
	if len(f.Trace[0].Tests) != 0 || len(f.Gaps) != 3 {
		t.Fatal(f)
	}
}

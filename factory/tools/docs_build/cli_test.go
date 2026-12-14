// card: C3-5, A27

package docsbuild

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/paths"
	"factory/tools/record"
)

const folder = "stories/QA-1/"
const report = folder + "facts/test_report.yaml"

var command = []string{"facts", "--story", "QA-1", "--doc", "test_report"}

func fixture(t *testing.T) local.Store {
	t.Helper()
	s := local.Store{Package: "../..", Work: t.TempDir(), ApprovedDigest: strings.Repeat("a", 64),
		Redact: func(text string) string { return strings.ReplaceAll(text, "secret!", "***") }}
	if err := record.Init(s, "QA-1", "none", "story", "live"); err != nil {
		t.Fatal(err)
	}
	return s
}

func readDoc(t *testing.T, s local.Store, doc string) []byte {
	t.Helper()
	command := []string{"facts", "--doc", doc, "--story", "QA-1"}
	report := folder + "facts/" + doc + ".yaml"
	var out bytes.Buffer
	if err := Run(s, command, &out); err != nil {
		t.Fatal(err)
	}
	b, err := s.Read(report)
	if err != nil {
		t.Fatal(err)
	}
	if out.String() != fmt.Sprintf("ok %s/%s %x\n", paths.Marker, report, sha256.Sum256(b)) {
		t.Fatal(out.String())
	}
	return b
}

func readFacts(t *testing.T, s local.Store) ([]byte, facts) {
	t.Helper()
	b := readDoc(t, s, "test_report")
	var f facts
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return b, f
}

// K1, K2, K5. A new snapshot is selected through the canonical reader;
// superseding a source also removes requirements that depended on it.
func TestLocalFacts(t *testing.T) {
	s := fixture(t)
	source := record.Draft{Section: "sources", Fields: map[string]any{"text": "private raw text $99"}}
	rows := []record.Draft{source, {Section: "requirements", From: []string{"SRC-1"}, Fields: map[string]any{"source": "SRC-1", "text": "intent"}},
		{Section: "questions", Empty: "no_questions"}}
	if _, err := record.Add(s, "QA-1", "sources", rows); err != nil {
		t.Fatal(err)
	}
	original, err := s.Read(folder + "record.yaml")
	if err != nil {
		t.Fatal(err)
	}
	b, f := readFacts(t, s)
	again, _ := readFacts(t, s)
	current, err := s.Read(folder + "record.yaml")
	if err != nil || !bytes.Equal(b, again) || !bytes.Equal(original, current) {
		t.Fatal("unstable facts or record changed", err)
	}
	if bytes.Contains(b, []byte("$99")) || bytes.Contains(b, []byte("private")) || f.Seq != 3 || f.Story != "QA-1" ||
		f.Sections["tests"].Status != "not recorded: tests" || strings.Join(f.Sections["questions"].Empty, ",") != "no open questions" ||
		f.Sections["requirements"].Count != 1 || f.Summary != nil || f.NotCritiqued != "whole story" {
		t.Fatal(string(b))
	}
	if _, err = record.Revise(s, "QA-1", "sources", "SRC-1", source); err != nil {
		t.Fatal(err)
	}
	next, g := readFacts(t, s)
	if bytes.Equal(next, b) || g.Seq != 4 || g.Sections["requirements"].Count != 0 ||
		strings.Join(g.Sections["sources"].IDs, ",") != "SRC-2" {
		t.Fatal("stale or superseded source survived", string(next))
	}
}

func TestRefusalKeepsSnapshot(t *testing.T) {
	s := fixture(t)
	saved, _ := readFacts(t, s)
	for _, args := range [][]string{
		nil, {"facts", "--story", "../x", "--doc", "test_report"},
		{"facts", "--doc", "test_report", "--story", "absent"},
		{"facts", "--story", "QA-1", "--doc", "../other"},
	} {
		var out bytes.Buffer
		if err := Run(s, args, &out); err == nil || out.Len() != 0 {
			t.Fatal("false receipt", args, out.String())
		}
	}
	if err := s.Write(folder+"record.yaml", []byte("not a record")); err != nil {
		t.Fatal(err)
	}
	if err := Run(s, command, io.Discard); err == nil {
		t.Fatal("invalid record treated as empty")
	}
	current, err := s.Read(report)
	if err != nil || !bytes.Equal(saved, current) {
		t.Fatal("replaced previous facts", err)
	}
	t.Setenv("FACTORY_STORY", "")
	if err := Run(s, command, io.Discard); err == nil || !strings.Contains(err.Error(), "operator") {
		t.Fatal("worker accepted", err)
	}
}

func TestConfinedEvidence(t *testing.T) {
	s := fixture(t)
	for name, content := range map[string]string{
		folder + "evidence/short": "x", folder + "evidence/full": "secret! raw content",
		folder + "evidence/empty": "", "stories/QA-2/evidence/other": "x",
	} {
		if err := s.Create(name, []byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"empty", "missing", "../record.yaml", "secret!"} {
		if hasEvidence(s, folder, folder+"evidence/"+name) {
			t.Fatal(name)
		}
	}
	if !hasEvidence(s, folder, folder+"evidence/short") || !hasEvidence(s, folder, folder+"evidence/full") ||
		hasEvidence(s, folder, "stories/QA-2/evidence/other") {
		t.Fatal("incorrect evidence boundary")
	}
}
func TestNoReceiptOnUnsafeOutput(t *testing.T) {
	s := fixture(t)
	if err := s.Create(folder+"facts", []byte("existing regular file")); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Run(s, command, &out); err == nil || out.Len() != 0 {
		t.Fatal("failed replacement returned a receipt")
	}
	b, err := s.Read(folder + "facts")
	if err != nil || string(b) != "existing regular file" {
		t.Fatal("replaced a non-directory", err)
	}
}

// Expected from C3-5 K1/K2/K4/K5: an early document has its own live
// inputs, not a cut-down report. Withdrawing a source takes its chain out.
func TestEarlyFacts(t *testing.T) {
	s := fixture(t)
	for _, batch := range []struct {
		stage string
		rows  []record.Draft
	}{
		{"sources", []record.Draft{
			{Section: "sources", Fields: map[string]any{"text": "private raw input"}},
			{Section: "requirements", From: []string{"SRC-1"}, Fields: map[string]any{"source": "SRC-1", "placement": "private raw input"}},
			{Section: "requirements", Fields: map[string]any{"text": "unresolved"}},
			{Section: "understanding", Fields: map[string]any{"checking": []string{"REQ-1"}}},
			{Section: "questions", Empty: "no_questions"},
			{Section: "findings", Fields: map[string]any{"text": "private source note"}},
			{Section: "assumptions", Fields: map[string]any{"text": "private assumption"}},
		}},
		{"product", []record.Draft{{Section: "assumptions", Fields: map[string]any{"reason": "private reasoning"}}}},
		{"plan", []record.Draft{
			{Section: "findings", Fields: map[string]any{"about": "plan:coverage"}},
			{Section: "checks", From: []string{"REQ-1"}, Fields: map[string]any{"requirement": "REQ-1", "then": []string{"first", "second"}}},
		}},
		{"tests", []record.Draft{
			{Section: "results", From: []string{"CHK-1"}, Fields: map[string]any{"obligation": "CHK-1.1", "status": "passed"}},
		}},
		// A36: this is a later exploration goal, not a G3.P plan finding.
		{"reds", []record.Draft{{Section: "findings", Fields: map[string]any{"about": "plan:exploration"}}}},
	} {
		if _, err := record.Add(s, "QA-1", batch.stage, batch.rows); err != nil {
			t.Fatal(batch.stage, err)
		}
	}
	for _, doc := range []string{"understanding", "test_plan"} {
		b := readDoc(t, s, doc)
		var view brief
		if err := json.Unmarshal(b, &view); err != nil {
			t.Fatal(err)
		}
		if view.Seq != 12 || view.Schema != strings.ReplaceAll(doc, "_", "-")+"-facts/1" ||
			view.Sections["requirements"].Count != 2 || view.Sections["questions"].Status != "explicitly empty" ||
			view.Sections["assumptions"].Count != 1 || len(view.Gaps) == 0 ||
			len(view.Unconfirmed) != 2 || view.Unconfirmed[0] != "REQ-2" {
			t.Fatal(string(b))
		}
		for _, bad := range []string{"private", "RES-1", "FND-3", "reported_outcomes", "delivery_ready", "traceability"} {
			if bytes.Contains(b, []byte(bad)) {
				t.Fatal("outside scope", bad, string(b))
			}
		}
		if doc == "understanding" {
			if view.Plan != nil || view.Placement == nil || view.Unconfirmed[1] != "ASM-1" || strings.Join(view.Placement.Checking, ",") != "REQ-1" ||
				strings.Join(view.Placement.Unplaced, ",") != "REQ-2" || strings.Join(view.Sections["findings"].IDs, ",") != "FND-1" ||
				!bytes.Contains(b, []byte("SRC-1")) || bytes.Contains(b, []byte("CHK-1")) {
				t.Fatal(string(b))
			}
		} else if view.Plan == nil || view.Placement != nil || view.Unconfirmed[1] != "ASM-2" || len(view.Plan.Checks) != 1 || view.Plan.Checks[0].Requirement != "REQ-1" ||
			strings.Join(view.Plan.Checks[0].Obligations, ",") != "CHK-1.1,CHK-1.2" || strings.Join(view.Plan.WithoutObligations, ",") != "REQ-2" ||
			strings.Join(view.Sections["findings"].IDs, ",") != "FND-2" || bytes.Contains(b, []byte("SRC-1")) ||
			view.Sections["critic_findings"].Status != "not built: critic_findings" {
			t.Fatal(string(b))
		}
	}
	if err := record.Stale(s, "QA-1", []string{"SRC-1"}, "withdrawn"); err != nil {
		t.Fatal(err)
	}
	for _, doc := range []string{"understanding", "test_plan"} {
		b := readDoc(t, s, doc)
		if bytes.Contains(b, []byte("REQ-1")) || bytes.Contains(b, []byte("CHK-1")) || !bytes.Contains(b, []byte("REQ-2")) {
			t.Fatal(string(b))
		}
	}
}

// C4-3 local notes are not approvals. Keep the two question channels
// separate even when the operator answers between snapshots at the same seq.
func TestEarlyNotes(t *testing.T) {
	s := fixture(t)
	id, err := record.AskLocal(s, "QA-1", "plan", "private question")
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"pending", "answered locally"} {
		if status != "pending" {
			if err := record.AnswerLocal(s, "QA-1", "plan", id, "private answer"); err != nil {
				t.Fatal(err)
			}
		}
		b := readDoc(t, s, "test_plan")
		var view brief
		if err := json.Unmarshal(b, &view); err != nil || view.Seq != 0 || len(view.Notes) != 1 ||
			view.Notes[0] != (note{id, status}) || bytes.Contains(b, []byte("private")) || view.Sections["questions"].Status != "not recorded: questions" {
			t.Fatal(string(b), err)
		}
		if bytes.Contains(readDoc(t, s, "understanding"), []byte(id)) {
			t.Fatal("later question exposed")
		}
	}
}

// card: C3-1, C3-3, C3-5, C4-1

package main

import (
	"bytes"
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

// Seed a bare snapshot for low-level edits without simulating a host launch.
func seedRecord(t *testing.T, root, id, mode string) {
	t.Helper()
	s, err := approvedStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := prepare(&s, true); err != nil {
		t.Fatal(err)
	}
	if err := record.Init(s, id, "story", "", mode); err != nil {
		t.Fatal(err)
	}
}

func TestRecordCLIPauseResume(t *testing.T) {
	root, _ := fixture(t)
	const id = "QA-REC"
	seedRecord(t, root, id, "comparison")
	invoke(t, root, 0, "record", "pause", "--story", id, "--stage", "sources", "--reason", "Wait for local fixtures")
	before := invoke(t, root, 0, "record", "load", "--story", id)
	if !strings.Contains(before, `"state":"stopped"`) || !strings.Contains(before, "Wait for local fixtures") {
		t.Fatal(before)
	}
	invoke(t, root, 1, "record", "resume", "--story", id, "--stage", "tests")
	if got := invoke(t, root, 0, "record", "load", "--story", id); got != before {
		t.Fatal("wrong resume changed story", got)
	}
	invoke(t, root, 0, "record", "resume", "--story", id, "--stage", "sources")
	after := invoke(t, root, 0, "record", "load", "--story", id)
	if !strings.Contains(after, `"state":"open"`) || strings.Contains(after, "Wait for local fixtures") {
		t.Fatal(after)
	}
	invoke(t, root, 0, "record", "check", "--story", id)
	invoke(t, root, 1, "record", "load", "--story", id, "--section", "unspecified")
}

func TestRecordCLIRefusesMalformedInput(t *testing.T) {
	for _, cmd := range [][]string{
		{}, {"unknown"}, {"init"}, {"pause", "--story", "QA", "unexpected"},
	} {
		if _, err := parseRecord(cmd); err == nil {
			t.Fatal("accepted", cmd)
		}
	}
	root, _ := fixture(t)
	s, err := approvedStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = prepare(&s, false); err != nil {
		t.Fatal(err)
	}
	a := recordArgs{action: "add", story: "QA-REC", stage: "sources"}
	for _, input := range []string{"{", `{"rows":[]}`, `{"rows":[{"by":"person"}]}`, strings.Repeat("x", (1<<20)+1)} {
		var out bytes.Buffer
		if err := writeRecord(s, a, strings.NewReader(input), &out); err == nil || out.Len() != 0 {
			t.Fatal(err, out.String())
		}
	}
}

func TestExitCLIIsNotAnApproval(t *testing.T) {
	root, _ := fixture(t)
	invoke(t, root, 2, "exit_check", "--story", "QA", "--stage", "sources", "--when", "after_critic")
	invoke(t, root, 2, "exit_check", "--story", "QA", "--stage", "sources", "--when", "exit", "--issued", "none")
	missing := invoke(t, root, 2, "exit_check", "--story", "QA", "--stage", "sources", "--when", "exit")
	if !strings.Contains(missing, `"verdict":"unknown"`) || strings.Contains(missing, filepath.Dir(root)) {
		t.Fatal(missing)
	}
	seedRecord(t, root, "QA", "live")
	checked := invoke(t, root, 1, "exit_check", "--story", "QA", "--stage", "sources", "--when", "exit")
	if !strings.Contains(checked, `"rule":"X1"`) || !strings.Contains(checked, `"rule":"X7"`) || strings.Contains(checked, `"verdict":"met"`) {
		t.Fatal(checked)
	}
}

func TestLocalRecordCommandsRefuseAWorker(t *testing.T) {
	root, _ := fixture(t)
	for _, key := range []string{"FACTORY_STORY", "FACTORY_AGENT", "FACTORY_ATTEMPT", "FACTORY_KIND", "FACTORY_GROUP", "FACTORY_STAGE"} {
		t.Setenv(key, "")
		invoke(t, root, 1, "story", "start", "--story", "QA-BLOCKED", "--route", "none", "--follows", "story", "--mode", "live")
		invoke(t, root, 1, "docs_build", "facts", "--story", "QA-BLOCKED", "--doc", "test_report")
		invoke(t, root, 2, "exit_check", "--story", "QA-BLOCKED", "--stage", "sources", "--when", "exit")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(".light-factory", "stories", "QA-BLOCKED")); !os.IsNotExist(err) {
		t.Fatal("blocked commands left story files", err)
	}
}

func TestRecordCLIUsesOneWriter(t *testing.T) {
	root, _ := fixture(t)
	s, err := approvedStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = prepare(&s, false); err != nil {
		t.Fatal(err)
	}
	seedRecord(t, root, "QA-WRITE", "live")
	const row = `{"rows":[{"section":"sources","fields":{"text":"synthetic source"}}]}`
	for _, tc := range []struct {
		action, id, result string
	}{
		{"add", "", "SRC-1"},
		{"revise", "SRC-1", "SRC-2"},
	} {
		var out bytes.Buffer
		a := recordArgs{action: tc.action, story: "QA-WRITE", stage: "sources", id: tc.id}
		if err := runRecord(s, a, strings.NewReader(row), &out); err != nil || !strings.Contains(out.String(), tc.result) {
			t.Fatal(tc.action, err, out.String())
		}
	}
	invoke(t, root, 0, "record", "stale", "--story", "QA-WRITE", "--id", "SRC-2", "--reason", "withdrawn")
	invoke(t, root, 0, "record", "empty", "--story", "QA-WRITE", "--stage", "sources", "--section", "questions", "--kind", "no_questions")
	if out := invoke(t, root, 0, "record", "load", "--story", "QA-WRITE", "--section", "sources"); strings.TrimSpace(out) != "[]" {
		t.Fatal(out)
	}
}

// Expected from C3-1 Derived, C3-3 X1/X7, C4-1 stopped and C3-5:
// fixing a missing section is not approval; withdrawing its source
// invalidates a claim even when the record sequence does not move.
func TestLocalRecordHandoff(t *testing.T) {
	root, _ := fixture(t)
	const id = "QA-JOIN"
	add := func(stage, input string) {
		t.Helper()
		invokeJSON(t, root, 0, json.RawMessage(input), "record", "add", "--story", id, "--stage", stage)
	}
	check := func(code int, verdict string, missing ...string) {
		t.Helper()
		raw := invoke(t, root, code, "exit_check", "--story", id, "--stage", "sources", "--when", "exit")
		var r exitcheck.Result
		if err := json.Unmarshal([]byte(raw), &r); err != nil || r.Verdict != verdict ||
			len(r.Unknowns) != 1 || r.Unknowns[0].Rule != "X7" || len(r.Debts) != len(missing) {
			t.Fatal("unexpected gate result", raw, err)
		}
		for i, debt := range r.Debts {
			if debt.Rule != "X1" || debt.Row != missing[i] {
				t.Fatal("wrong missing leaf", raw)
			}
		}
	}

	seedRecord(t, root, id, "comparison")
	add("sources", `{"rows":[
		{"section":"sources","fields":{"text":"basket rule"}},
		{"section":"requirements","from":["SRC-1"],"fields":{"source":"SRC-1","text":"an empty basket totals zero"}},
		{"section":"understanding","fields":{"goal":"check the total"}}]}`)
	check(1, "refused", "questions")
	invoke(t, root, 0, "record", "pause", "--story", id, "--stage", "sources", "--reason", "review the rule")
	empty := []string{"record", "empty", "--story", id, "--stage", "sources", "--section", "questions", "--kind", "no_questions"}
	invoke(t, root, 1, empty...)
	invoke(t, root, 0, "record", "resume", "--story", id, "--stage", "sources")
	check(1, "refused", "questions")
	invoke(t, root, 0, empty...)
	check(3, "unknown")

	add("plan", `{"rows":[{"section":"checks","from":["REQ-1"],"fields":{"requirement":"REQ-1","then":["zero"]}}]}`)
	add("tests", `{"rows":[{"section":"results","from":["CHK-1"],"fields":{"obligation":"CHK-1.1","status":"passed"}}]}`)
	before := reportSnapshot(t, root, id)
	if before.Seq != 6 || before.Summary["could_not_verify"] != 1 || before.Summary["reported_clean"] != 0 ||
		!slices.Equal(before.NotProven, []string{"CHK-1.1"}) || len(before.Trace) != 1 ||
		before.Trace[0].Requirement != "REQ-1" || before.Trace[0].Obligation != "CHK-1.1" ||
		before.Trace[0].Outcome != "could not verify" || !slices.Equal(before.Trace[0].Results, []string{"RES-1"}) {
		t.Fatal("unsupported pass must stay unverified", before)
	}
	invoke(t, root, 0, "record", "stale", "--story", id, "--id", "SRC-1", "--reason", "rule withdrawn")
	check(1, "refused", "sources", "requirements")
	after := reportSnapshot(t, root, id)
	if before.Seq != after.Seq || after.Summary != nil || len(after.Trace) != 0 || len(after.NotProven) != 0 ||
		strings.TrimSpace(invoke(t, root, 0, "record", "load", "--story", id, "--section", "results")) != "[]" {
		t.Fatal("stale claim survived or sequence changed", after)
	}
}

type reportView struct {
	Seq              int            `json:"record_seq"`
	LateRequirements []string       `json:"local_late_requirements"`
	Gaps             []string       `json:"gaps"`
	ReportedFailures []string       `json:"reported_failures"`
	NotProven        []string       `json:"not_proven"`
	Summary          map[string]int `json:"reported_outcomes"`
	Delivery         string         `json:"delivery_ready"`
	Trace            []struct {
		Requirement string
		Obligation  string
		Outcome     string
		Results     []string
		Tests       []string
		Reason      string `json:"not_proven_because"`
	} `json:"traceability"`
}

func readLocalFacts(t *testing.T, root, id, doc string, dst any) string {
	t.Helper()
	receipt := invoke(t, root, 0, "docs_build", "facts", "--story", id, "--doc", doc)
	name := ".light-factory/stories/" + id + "/facts/" + doc + ".yaml"
	b, err := os.ReadFile(filepath.FromSlash(name))
	digest := fmt.Sprintf("%x", sha256.Sum256(b))
	if err != nil || strings.TrimSpace(receipt) != "ok "+name+" "+digest {
		t.Fatal("invalid facts receipt", receipt, err)
	}
	if dst != nil {
		if err := json.Unmarshal(b, dst); err != nil {
			t.Fatal("invalid facts", doc, err)
		}
	}
	return digest
}

func reportSnapshot(t *testing.T, root, id string) reportView {
	t.Helper()
	var f reportView
	readLocalFacts(t, root, id, "test_report", &f)
	if f.Trace == nil || f.NotProven == nil ||
		!strings.HasPrefix(f.Delivery, "not assessed:") {
		t.Fatal("invalid report", f)
	}
	return f
}

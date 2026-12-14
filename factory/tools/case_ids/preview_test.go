// card: C4-8
package caseids_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	caseids "factory/tools/case_ids"
	"factory/tools/local"
	"factory/tools/record"
)

func TestPreview(t *testing.T) {
	// Expected from C4-8 K4, K6 and K7: not a publication verdict. Only live
	// local test/case links can explain proposed ID annotations in this slice.
	s := local.Store{Package: "../..", Work: t.TempDir(), ApprovedDigest: strings.Repeat("a", 64),
		Redact: func(raw string) string { return strings.ReplaceAll(raw, "private-value", "masked") }}
	if err := record.Init(s, "sample", "story", "", "comparison"); err != nil {
		t.Fatal(err)
	}
	add := func(stage string, drafts ...record.Draft) {
		t.Helper()
		if _, err := record.Add(s, "sample", stage, drafts); err != nil {
			t.Fatal(err)
		}
	}
	row := func(section string, fields map[string]any) record.Draft {
		return record.Draft{Section: section, Fields: fields}
	}
	add("sources", row("requirements", map[string]any{"text": "empty total"}), row("requirements", map[string]any{"text": "item total"}))
	add("plan", row("checks", map[string]any{"requirement": "REQ-1", "then": []string{"zero"}}), row("checks", map[string]any{"requirement": "REQ-2", "then": []string{"five"}}))
	const file = "stories/sample/note.md"
	if err := s.Write(file, []byte("check total")); err != nil {
		t.Fatal(err)
	}
	add("tests", row("cases", map[string]any{"path": file, "checks": []string{"CHK-1", "CHK-2"}}),
		row("cases", map[string]any{"path": file, "checks": []string{"CHK-1"}}),
		row("tests", map[string]any{"checks": []string{"CHK-1"}}),
		row("tests", map[string]any{"checks": []string{"CHK-1"}, "requirement": "REQ-2"}),
		row("tests", map[string]any{"checks": []string{"CHK-2"}}))
	snapshot := func() []byte {
		t.Helper()
		b, err := s.Read("stories/sample/record.yaml")
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	before := snapshot()
	run := func(test, form, old, next string, code, n, duplicates int) {
		t.Helper()
		b, err := json.Marshal(map[string]any{"form": form, "tests": []map[string]string{{"test": test, "before": old, "after": next}}})
		if err != nil {
			t.Fatal(err)
		}
		got, err := caseids.Preview(s, "sample", bytes.NewReader(b))
		if err != nil || got.ExitCode() != code || got.Matched != n || got.Duplicates != duplicates || got.Publication != "unknown" || (len(got.Findings) == 0) != (code == 2) {
			t.Errorf("expected %d, %d links, %d repeats; got %+v %v", code, n, duplicates, got, err)
		}
	}
	const form = "[{id}]"
	for _, tc := range []struct{ old, next string }{
		{"assert a[0] == 1", "assert a[1] == 1"},
		{"assert a[0] == 1", "[CASE-1] assert a[0] == 2"},
		{"x", "  [CASE-1]x"},
		{"x\ny\n", "x\n"},
		{"x", "[CASE-10] x"},
		{"x", "[CASE-] x"},
		{"x", "x"},
		{"x\r\n", "[CASE-1]\nx\r\n"},
		{"[CASE-1] x", "x [CASE-1]"},
	} {
		run("TST-1", form, tc.old, tc.next, 1, 0, 0)
	}
	run("TST-2", form, "x", "[CASE-1] x", 1, 0, 0)
	run("TST-8", form, "x", "[CASE-1] x", 1, 0, 0)
	run("TST-1", "", "x", "[CASE-1] x", 1, 0, 0)
	run("TST-1", form, "basket", "[CASE-1] basket", 2, 1, 0)
	run("TST-1", form, "test('total')", "test('[CASE-1] total')", 2, 1, 0)
	run("TST-1", "// case {id}", "x\r\n", "    // case CASE-1\r\nx\r\n", 2, 1, 0)
	run("TST-1", form, "x", "x\t[CASE-1]", 2, 1, 0)
	run("TST-1", form, "x", "[CASE-1] [CASE-1] x", 2, 1, 1)
	run("TST-1", form, "x", "[CASE-1] x [CASE-1]", 2, 1, 1)
	// A repeated annotation is still a duplicate when the same link already
	// existed on this line or another line of the supplied test.
	run("TST-1", form, "[CASE-1] x", "[CASE-1] [CASE-1] x", 2, 0, 1)
	run("TST-1", form, "[CASE-1] x\ny\n", "[CASE-1] x\n[CASE-1]\n[CASE-2] y\n", 2, 1, 1)
	run("TST-1", form, "test('\\ud800')", "[CASE-1] test('\\ud800')", 2, 1, 0)
	run("TST-1", form, "\n", "[CASE-1]\n", 2, 1, 0)
	run("TST-1", form, "\n", "[CASE-1]\n\n", 2, 1, 0)
	run("TST-3", form, "x", "[CASE-1] x", 2, 1, 0)
	const pair = `{"test":"TST-1","before":"x","after":"[CASE-1] x"}`
	dup, err := caseids.Preview(s, "sample", strings.NewReader(`{"form":"[{id}]","tests":[`+pair+","+pair+`]}`))
	if err != nil || dup.ExitCode() != 1 || dup.Matched != 1 || len(dup.Findings) != 1 {
		t.Fatal("duplicate sample was not reported", dup, err)
	}
	for _, raw := range []string{"{}", "!", "{\"tests\":[{}]}",
		`{"form":"[{id}]","tests":[{"test":"TST-1","before":"\ud800x","after":"[CASE-1] \ud801x"}]}`,
		`{"form":"[{id}]","tests":[{"test":"TST-1","before":"\ufffd","after":"[CASE-1] \ufffd"}]}`,
		`{"form":"\ud800{id}","tests":[` + pair + `]}`,
		`{"form":"[{id}]{id}","tests":[` + pair + `]}`,
		`{"form":"[{id}]","tests":[` + pair + `],"receipt":"forbidden"}`,
		"{\"form\":\"[{id}]\",\"tests\":[{\"test\":\"TST-1\",\"after\":\"[CASE-1]\"}]}",
		"{\"form\":\"[{id}]\",\"tests\":[{\"test\":\"TST-1\",\"before\":\"private-value\",\"after\":\"[CASE-1]\"}]}",
		strings.Repeat(" ", 1<<20+1)} {
		if _, err := caseids.Preview(s, "sample", strings.NewReader(raw)); err == nil || strings.Contains(err.Error(), "private-value") {
			t.Fatal("unreadable or unsafe input", err)
		}
	}
	if !bytes.Equal(before, snapshot()) {
		t.Fatal("preview edited the story")
	}
	if err := record.Stale(s, "sample", []string{"CHK-2"}, "withdrawn"); err != nil {
		t.Fatal(err)
	}
	run("TST-3", form, "x", "[CASE-1] x", 1, 0, 0)
	run("TST-1", form, "x", "[CASE-1] x", 2, 1, 0)
	if err := record.Stale(s, "sample", []string{"CASE-1"}, "withdrawn"); err != nil {
		t.Fatal(err)
	}
	run("TST-1", form, "x", "[CASE-1] x", 1, 0, 0)
}

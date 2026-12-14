// card: C4-3, C4-8

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalQuestionCommands(t *testing.T) {
	root, _ := fixture(t)
	const story = "LOCAL-Q"
	invoke(t, root, 0, "record", "init", "--story", story, "--route", "story")
	ask := []string{"record", "ask-local", "--story", story, "--stage", "sources"}
	out := invokeJSON(t, root, 0, map[string]string{"text": "Which basket fixture applies?"}, ask...)
	var id string
	if err := json.Unmarshal([]byte(out), &id); err != nil || id == "" {
		t.Fatal("local question identifier missing", err)
	}
	resume := []string{"record", "resume", "--story", story, "--stage", "sources"}
	invoke(t, root, 1, resume...)
	answer := []string{"record", "answer-local", "--story", story, "--stage", "sources", "--id", id}
	words := "Use the blue basket. " + strings.Repeat("Keep the basket empty. ", 3200)
	invokeJSON(t, root, 0, map[string]string{"text": words}, answer...)
	invokeJSON(t, root, 1, map[string]string{"text": "Replace the original answer."}, answer...)
	invoke(t, root, 0, resume...)
	record := invoke(t, root, 0, "record", "load", "--story", story)
	if !strings.Contains(record, words) || strings.Contains(record, "Replace the original answer.") {
		t.Fatal("local answer was not preserved")
	}
	if strings.TrimSpace(invoke(t, root, 0, "record", "load", "--story", story, "--section", "questions")) != "[]" {
		t.Fatal("local note became an authoritative question")
	}
}

func TestCaseIDPreviewCommand(t *testing.T) {
	root, _ := fixture(t)
	const story = "LOCAL-CASES"
	invoke(t, root, 0, "record", "init", "--story", story, "--route", "story")
	add := func(stage, input string) {
		t.Helper()
		invokeJSON(t, root, 0, json.RawMessage(input), "record", "add", "--story", story, "--stage", stage)
	}
	add("sources", `{"rows":[{"section":"sources","fields":{"text":"basket rule"}},
		{"section":"requirements","from":["SRC-1"],"fields":{"source":"SRC-1","text":"empty basket total is zero"}}]}`)
	add("plan", `{"rows":[{"section":"checks","from":["REQ-1"],"fields":{"requirement":"REQ-1","then":["zero"]}}]}`)
	if err := os.WriteFile(filepath.FromSlash(".light-factory/stories/LOCAL-CASES/cases.txt"), []byte("basket case"), 0600); err != nil {
		t.Fatal(err)
	}
	add("tests", `{"rows":[{"section":"cases","from":["CHK-1"],"fields":{"checks":["CHK-1"],"path":"stories/LOCAL-CASES/cases.txt"}},
		{"section":"tests","from":["CHK-1"],"fields":{"checks":["CHK-1"],"path":"stories/LOCAL-CASES/tests.txt"}}]}`)
	preview := []string{"case_ids", "preview", "--story", story}
	before := invoke(t, root, 0, "record", "load", "--story", story)
	valid := json.RawMessage(`{"form":"[{id}]","tests":[{"test":"TST-1","before":"item","after":"[CASE-1] item"}]}`)
	out := invokeJSON(t, root, 2, valid, preview...)
	if !json.Valid([]byte(out)) || !strings.Contains(out, "unknown") {
		t.Fatal("local preview must not confirm delivery", out)
	}
	invokeJSON(t, root, 1, json.RawMessage(`{"form":"[{id}]","tests":[{"test":"TST-1","before":"item","after":"[CASE-999] item"}]}`), preview...)
	if invoke(t, root, 0, "record", "load", "--story", story) != before {
		t.Fatal("preview edited the story")
	}
}

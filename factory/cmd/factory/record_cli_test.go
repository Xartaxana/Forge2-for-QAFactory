// card: C3-1, C3-3, C3-5, C4-1

package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/record"
)

// Seed a bare snapshot for low-level edits without simulating a host launch.
func seedRecord(t *testing.T, root, id, mode string) {
	t.Helper()
	s, err := openStore(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := prepare(&s, true, io.Discard); err != nil {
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
	s, err := openStore(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = prepare(&s, false, io.Discard); err != nil {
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
		invoke(t, root, 2, "exit_check", "--story", "QA-BLOCKED", "--stage", "sources", "--when", "exit")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(".light-factory", "stories", "QA-BLOCKED")); !os.IsNotExist(err) {
		t.Fatal("blocked commands left story files", err)
	}
}

// F-f: a session holding a free ticket keeps that ticket's record; a worker
// marker still refuses. These rows run in node D's DoD (cmd compiles after D).
func TestRecordFreeSession(t *testing.T) {
	root, _ := fixture(t)
	t.Setenv("FACTORY_STORY", "QA-1")
	// NA F1: a start with no route is a usage error naming the flag, never a stored-state refusal.
	if got := invoke(t, root, 2, "record", "start", "--story", "QA-1", "--mode", "live"); !strings.Contains(got, "--route <routes.yaml id>") {
		t.Fatal(got)
	}
	// NA R1: a route routes.yaml does not list is refused before any write, naming its ids (data/routes.yaml: story).
	if got := invoke(t, root, 1, "record", "start", "--story", "QA-1", "--route", "bogus", "--mode", "live"); !strings.Contains(got, "is not a route of routes.yaml") || !strings.Contains(got, "one of story") {
		t.Fatal(got)
	}
	if _, err := os.Stat(filepath.Join(".light-factory", "stories", "QA-1", "record.yaml")); !os.IsNotExist(err) {
		t.Fatal("a refused start left a record", err)
	}
	invoke(t, root, 0, "record", "start", "--story", "QA-1", "--mode", "live", "--route", "story")
	s, err := openStore(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = prepare(&s, false, io.Discard); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	const sourcesRow = `{"rows":[{"section":"sources","fields":{"text":"ask for the build"}}]}`
	if err = runRecord(s, recordArgs{action: "add", story: "QA-1", stage: "sources"}, strings.NewReader(sourcesRow), &out); err != nil || !strings.Contains(out.String(), "SRC-1") {
		t.Fatal(err, out.String())
	}
	if got := invoke(t, root, 0, "record", "load", "--story", "QA-1"); !strings.Contains(got, "ask for the build") {
		t.Fatal(got)
	}
	if got := invoke(t, root, 1, "record", "add", "--story", "QA-2"); !strings.Contains(got, "QA-1") {
		t.Fatal("the refusal must name this session's ticket:", got)
	}
	t.Setenv("FACTORY_KIND", "worker")
	if got := invoke(t, root, 1, "record", "load", "--story", "QA-1"); !strings.Contains(got, "outside a factory launch") {
		t.Fatal(got)
	}
}

func TestRecordEmptyTicketIsAMarker(t *testing.T) {
	root, _ := fixture(t)
	t.Setenv("FACTORY_STORY", "")
	if got := invoke(t, root, 1, "record", "load", "--story", "QA-1"); !strings.Contains(got, "outside a factory launch") {
		t.Fatal(got)
	}
}

func TestRecordCLIUsesOneWriter(t *testing.T) {
	root, _ := fixture(t)
	s, err := openStore(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = prepare(&s, false, io.Discard); err != nil {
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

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

func readFacts(t *testing.T, s local.Store) ([]byte, facts) {
	t.Helper()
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

// card: C3-2, A27
package context

import (
	"bytes"
	"strings"
	"testing"

	"factory/tools/record"
)

// Expected from C3-2 and A27: source and unsafe text stay by reference.
// A rejected stage cannot print even a partial handoff.
func TestLocalStageReader(t *testing.T) {
	unsetKind(t)
	s := testStore(t, "../..")
	s.ApprovedDigest = strings.Repeat("a", 64)
	if _, err := record.StartLocal(s, "NEW"); err != nil {
		t.Fatal(err)
	}
	batch := []record.Draft{
		{Section: "sources", Fields: map[string]any{"text": "private source"}},
		{Section: "requirements", Fields: map[string]any{"text": "Check the total"}},
		{Section: "requirements", Fields: map[string]any{"text": "private`value"}},
		{Section: "understanding", Fields: map[string]any{"goal": "Check the basket"}},
		{Section: "questions", Empty: "no_questions"},
	}
	if _, err := record.AdvanceLocal(s, "NEW", "sources", batch, func(record.Story, string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := LocalStage(s, "NEW", "report", &out); err == nil || out.Len() != 0 {
		t.Fatal("wrong stage produced a context")
	}
	if err := LocalStage(s, "NEW", "product", &out); err != nil || !strings.Contains(out.String(), "Check the total") ||
		!strings.Contains(out.String(), "REQ-2") || strings.Contains(out.String(), "private") || !strings.Contains(out.String(), "SRC-1") {
		t.Fatal(out.String(), err)
	}
}

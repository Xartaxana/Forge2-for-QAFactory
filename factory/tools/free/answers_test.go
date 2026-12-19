// card: L-418PKP (node N2)

package free

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/knowledge"
	"factory/tools/testpkg"
)

// Expected from spec N2 item 4 (R2 of r2): the three errors and the question with its replies in order, trimmed.
func TestAnswerOf(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := staged(t, s, "live", "led", 0, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1})
	file := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(file, []byte("Raise?"), 0o600))
	if _, err := say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", file, "--key", "raise_permission", "--options", `["true","false"]`); err != nil {
		t.Fatal(err)
	}
	if knowledge.Answers == nil {
		t.Fatal("the free package must wire knowledge.Answers")
	}
	for _, c := range []struct {
		task string
		n    int
		want string
	}{{"r-00000000", 1, "no request"}, {rec.ID, 9, "no question 9"}, {rec.ID, 1, "not answered yet"}} {
		if _, err := AnswerOf(s, c.task, c.n); err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "free start") { // F8: no stage door inside knowledge's line
			t.Errorf("%v: %v", c, err)
		}
	}
	saidQ(t, s, rec, 1, "true\n")
	saidQ(t, s, rec, 1, "  maybe ")
	q, err := AnswerOf(s, rec.ID, 1)
	if err != nil || q.Key != "raise_permission" || q.Scope != "project" || !slices.Equal(q.Options, []string{"true", "false"}) || !slices.Equal(q.Replies, []string{"true", "maybe"}) {
		t.Errorf("answered: %+v %v", q, err)
	}
}

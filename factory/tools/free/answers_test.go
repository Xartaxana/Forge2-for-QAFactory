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

// Expected from spec r7 item 1: the three errors and the question's replies in order, trimmed; no key fields.
func TestAnswerOf(t *testing.T) {
	s, _ := host(t, "happy")
	rec := staged(t, s, "live", Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1, "brief": "b.md"})
	file := filepath.Join(rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(file, []byte("Raise?"), 0o600))
	if _, err := say(t, s, "ask", "--task", rec.ID, "--blocks", "x", "--file", file); err != nil {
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
	// A39 spec N1 test 5 (W4; the edge "rows cannot be read"): open until the request ends, and unknown is not open.
	open := func(want bool) {
		t.Helper()
		if q, err := AnswerOf(s, rec.ID, 1); err != nil || q.Open != want || !slices.Equal(q.Replies, []string{"true", "maybe"}) {
			t.Errorf("answered: %+v %v, open wants %v", q, err, want)
		}
	}
	open(true)
	rows := filepath.Join(rec.Dir, rowsFile)
	good := testpkg.Ok(os.ReadFile(rows))(t)
	testpkg.Must(t, os.WriteFile(rows, append(slices.Clone(good), "{broken\n{\"kind\":\"state\"}\n"...), 0o600))
	open(false)
	testpkg.Must(t, os.WriteFile(rows, good, 0o600))
	testpkg.Ok(say(t, s, "resume", "--task", rec.ID, "--choice", "stop"))(t)
	open(false)
}

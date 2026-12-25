// card: L-664CWD

package knowledge

import (
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// Expected from: L-664CWD spec 2.11 T4 and E9, E10, E12: the row is the person's words to every reader and writer of the store.
func TestLateRowIsTheirs(t *testing.T) {
	t.Parallel()
	s := store(t)
	id := testpkg.Ok(AddLate(s, "r-1", "secret_patterns: none", "as I said"))(t)
	for _, args := range [][]string{
		{"stale", id, "--why", "old", "--source", "found:x"},
		{"add", "--text", "new", "--source", "found:x", "--scope", "project", "--supersedes", id},
	} {
		if _, err := runOut(t, s, args...); err == nil || !strings.Contains(err.Error(), "from the person's answer") {
			t.Errorf("%v: %v", args, err)
		}
	}
	if _, err := runOut(t, s, "add", "--text", "forged", "--source", "late-answer:r-1", "--scope", "project"); err == nil || !strings.Contains(err.Error(), "a source is") {
		t.Errorf("a forged source: %v", err)
	}
	if got := testpkg.Ok(Rows(s))(t); !strings.Contains(got, "had ended: as I said (their answer)") {
		t.Errorf("rows: %s", got)
	}
	if got := runOK(t, s, "list"); !strings.Contains(got, "secret_patterns: none") {
		t.Errorf("list: %s", got)
	}
}

// card: C4-1

package free

import (
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// Expected from: seams Q53; the labels are stages.yaml's rows.
func TestStoryStopAtACeiling(t *testing.T) {
	t.Parallel()
	const done = "Done so far: sources and requirements, product look, test plan, tests 1."
	// b's step is silent, so the fifth hand-out is b's first and the sixth is b's once more
	for max, at := range map[string]string{"4": "stopped at: tests\n", "5": "stopped at: tests b\n"} {
		pkg, rec, r := story(t)
		findingsOnly(t, pkg)
		testpkg.Ok(say(t, r.s, "ceiling", "--set", "stages="+max, "--task", rec.ID))(t)
		leadIt(t, r, rec, []string{"a", "b"}, "tests/b")
		rs := testpkg.Ok(readRows(r.s, rec))(t)
		if q := str(stateRow(rs)["question"]); !strings.Contains(q, done) {
			t.Errorf("max %s: the question lacks %q: %s", max, done, q)
		}
		testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "stop"))(t)
		if status := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t); !strings.Contains(status, at) {
			t.Errorf("max %s: status lacks %q:\n%s", max, at, status)
		}
	}
}

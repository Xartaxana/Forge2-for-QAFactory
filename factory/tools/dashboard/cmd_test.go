// card: L-430PKP (task t-10703LOQ, node N6 END BUILD)

package dashboard

import (
	"factory/tools/local"
	"factory/tools/testpkg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Expected from: draft-b N6 test 1 and edges: over the cap the previous page stays, build-error.txt names the cap; within it the
// page is written; the arguments `page --end` are one parse.
func TestPageEnd(t *testing.T) {
	s := pageWorld(t)
	index := filepath.Join(s.Work, folder, "index.html")
	if err := page(s, built, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	before := testpkg.Ok(os.ReadFile(index))(t)
	oldB, oldU := buildHTML, capUnit
	t.Cleanup(func() { buildHTML, capUnit = oldB, oldU })
	buildHTML = func(_ local.Store, now time.Time) ([]byte, error) {
		time.Sleep(time.Second)
		return []byte("late"), nil
	}
	capUnit = time.Millisecond // end_build_cap_s 60 -> 60 ms
	err := pageEnd(s, built, &strings.Builder{})
	b := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, folder, "build-error.txt")))(t)
	after := testpkg.Ok(os.ReadFile(index))(t)
	if err == nil || !strings.Contains(string(b), "end_build_cap_s of 60 s") || string(after) != string(before) {
		t.Errorf("over the cap: %v, error file %q, page kept %v", err, b, string(after) == string(before))
	}
	buildHTML, capUnit = oldB, oldU
	if err = Run(s, []string{"page", "--end"}, &strings.Builder{}); err != nil {
		t.Errorf("within the cap: %v", err)
	}
	if after = testpkg.Ok(os.ReadFile(index))(t); !strings.Contains(string(after), "Free request cost") {
		t.Error("the end build wrote no page")
	}
	if CheckArgs([]string{"page", "--end", "--end"}) == nil || CheckArgs([]string{"page", ""}) == nil {
		t.Error("CheckArgs took a flag twice or an empty one")
	}
}

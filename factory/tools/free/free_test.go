// card: L-360JGZ (node N3 of the project-knowledge spec 20261218)

package free

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/knowledge"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// Expected from: spec N3 item 2 and edges: an unmarked store refuses a plain start before anything is recorded, naming the
// door; --onboard starts the onboarding (its start row says so, request.md is the factory's own text); the marker lets a plain
// start go on; both flags or neither is a usage refusal.
func TestStartNeedsOnboarding(t *testing.T) {
	s := fixture(t, "")
	file := filepath.Join(t.TempDir(), "r.md")
	testpkg.Must(t, os.WriteFile(file, []byte("check the login page"), 0o600))
	_, err := say(t, s, "start", "--request-file", file)
	if err == nil || !strings.Contains(err.Error(), "factory free start --onboard") || folders(t, s) != 0 {
		t.Fatalf("unmarked store: %v, folders %d", err, folders(t, s))
	}
	for _, args := range [][]string{{"start"}, {"start", "--onboard", "--request-file", file}} {
		if _, err = say(t, s, args...); err == nil || !strings.Contains(err.Error(), "exactly one of --request-file") {
			t.Errorf("%v: %v", args, err)
		}
	}
	out, err := say(t, s, "start", "--onboard", "--ticket", "QA-1")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := lookup(s, strings.Fields(out[strings.Index(out, "request r-"):])[1])
	if err != nil {
		t.Fatal(err)
	}
	rs := testpkg.Ok(readRows(s, rec))(t)
	text, found, err := rec.read(s, "request.md")
	if err != nil || !found {
		t.Fatalf("request.md: found %v, %v", found, err)
	}
	want, _ := rows.FindAssignment(testpkg.Ok(rows.ReadAssignments(s.Package))(t), "part_onboard_request", "")
	if rs[0]["onboard"] != true || text != want.Text {
		t.Errorf("start row %v, request.md %q", rs[0], text)
	}
	testpkg.Must(t, knowledge.MarkOnboarded(s, "r-1"))
	if _, err = say(t, s, "start", "--request-file", file, "--ticket", "QA-1"); err != nil {
		t.Errorf("a marked store: %v", err)
	}
}

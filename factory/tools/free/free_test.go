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
	if err == nil || !strings.Contains(err.Error(), "factory free start --onboard --request-file "+file+" ") || folders(t, s) != 0 {
		t.Fatalf("unmarked store: %v, folders %d", err, folders(t, s))
	}
	if _, err = say(t, s, "start"); err == nil || !strings.Contains(err.Error(), "give --request-file") {
		t.Errorf("start with neither: %v", err)
	}
	// With their words the onboarding request is the plan text, then their words after it; an unreadable file refuses.
	if _, err = say(t, s, "start", "--onboard", "--request-file", file+".none"); err == nil || !strings.Contains(err.Error(), "cannot be read") {
		t.Errorf("unreadable words file: %v", err)
	}
	out, err := say(t, s, "start", "--onboard", "--request-file", file, "--ticket", "QA-1")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := lookup(s, strings.Fields(out[strings.Index(out, "request r-"):])[1])
	if err != nil {
		t.Fatal(err)
	}
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	plan, _ := rows.FindAssignment(items, "part_onboard_request", "")
	got, found, err := rec.read(s, "request.md")
	if err != nil || !found || !strings.HasPrefix(got, plan.Text) || !strings.Contains(got[len(plan.Text):], "check the login page") {
		t.Errorf("request.md with their words: %q", got)
	}
	s = fixture(t, "")
	out, err = say(t, s, "start", "--onboard", "--ticket", "QA-1")
	if err != nil {
		t.Fatal(err)
	}
	rec, err = lookup(s, strings.Fields(out[strings.Index(out, "request r-"):])[1])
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
	// the onboarding above is still open: the marked store's start is held by it, and --new starts
	if out, err = say(t, s, "start", "--request-file", file, "--ticket", "QA-1", "--new"); err != nil || !strings.Contains(out, " started; record ") {
		t.Errorf("a marked store: %v\n%s", err, out)
	}
}

// Expected from: spec 20261222-duplicates-merge M1 row 2: the mode has one carrier, FACTORY_MODE; the flag is no flag.
func TestStartHasNoModeFlag(t *testing.T) {
	if err := CheckArgs([]string{"start", "--request-file", "f", "--mode", "live"}); err == nil || strings.Contains(err.Error(), "<mode>") {
		t.Errorf("%v", err)
	}
}

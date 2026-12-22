// card: L-360JGZ (node N3 of the project-knowledge spec 20261218)

package free

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// Expected from: node T of the node order file, its test rows and edges (W-694IMT, W-695IMT) and the rulings on its code
// review: a stale receipt with the grant standing gets one test launch; a failed or hung one leaves the request agent-led, told
// at every start with the command that repeats it, and is not repeated; no grant, `none` or a current receipt launch nothing.
func TestStartRepeatsTheTestLaunch(t *testing.T) {
	const confirmed, failed, unfinished = `"state":"confirmed"`, `"state":"UNPROVEN","why":"x"`, `"state":"UNPROVEN","why":"did not finish"`
	for name, c := range map[string]struct {
		edit                          []string // the receipt's replaced pairs
		hello, grant, road, why, line string   // line: what the one printed line about a launch holds; "" prints none
		tries                         int
	}{
		"package":            {[]string{`"d1"`, `"d0"`}, "", "grant", "launched", "launch confirmed", "It worked", 1},
		"harness":            {[]string{`"v1"`, `"v0"`}, "", "grant", "launched", "launch confirmed", "It worked", 1},
		"failed old harness": {[]string{`"v1"`, `"v0"`, confirmed, failed}, "", "grant", "launched", "launch confirmed", "It worked", 1},
		"fails":              {[]string{`"d1"`, `"d0"`}, "fail", "grant", "led", "did not answer", "probe --profile stub", 1},
		"hangs":              {[]string{`"d1"`, `"d0"`}, "hang", "grant", "led", "ran past its cap", "ran past its cap", 1},
		"lock left":          {[]string{`"d1"`, `"d0"`}, "", "grant", "led", "record busy", "record busy", 0},
		"killed start":       {[]string{confirmed, unfinished}, "", "grant", "led", "did not finish", "did not finish", 0},
		"none":               {[]string{`"d1"`, `"d0"`}, "", "none", "led", "package changed", "", 0},
		"no grant":           {[]string{`"d1"`, `"d0"`}, "", "", "led", "package changed", "", 0},
		"current":            {nil, "", "grant", "launched", "launch confirmed", "", 0},
	} {
		t.Run(name, func(t *testing.T) {
			s, logFile := host(t, "happy")
			t.Setenv("FREE_HELLO", c.hello)
			probe := filepath.Join(s.Work, "host-probe.json")
			receipt := string(testpkg.Ok(os.ReadFile(probe))(t))
			testpkg.Must(t, os.WriteFile(probe, []byte(strings.NewReplacer(c.edit...).Replace(receipt)), 0o600))
			grant := filepath.Join(s.Work, "launch-grant.json")
			given := string(testpkg.Ok(os.ReadFile(grant))(t))
			testpkg.Must(t, os.WriteFile(grant, []byte(strings.Replace(given, `:"grant"`, `:"`+c.grant+`"`, 1)), 0o600))
			if name == "lock left" {
				s.Wait = time.Millisecond
				testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "host-probe.lock"), nil, 0o600))
			}
			for start := range 2 {
				rec, out := begin(t, s)
				rs := testpkg.Ok(readRows(s, rec))(t)
				lines := strings.Count(out, "had no test launch yet") + strings.Count(out, "The test launch for this")
				if rs[1]["road"] != c.road || !strings.Contains(str(rs[1]["why"]), c.why) || lines != min(len(c.line), 1) || !strings.Contains(out, c.line) {
					t.Fatalf("start %d: road row %v\n%s", start, rs[1], out)
				}
				if c.road == "launched" {
					await(t, s, rec, "done")
					break
				}
			}
			if b, err := os.ReadFile(logFile + ".hello"); string(b) != map[int]string{1: "1"}[c.tries] || (err == nil) != (c.tries == 1) {
				t.Errorf("test launches %q, want %d", b, c.tries)
			}
		})
	}
	// the road is decided before the record: a start cut at the launch's line has recorded no request
	s, _ := host(t, "happy")
	t.Setenv("FREE_HELLO", "fail")
	probe := filepath.Join(s.Work, "host-probe.json")
	testpkg.Must(t, os.WriteFile(probe, []byte(strings.Replace(string(testpkg.Ok(os.ReadFile(probe))(t)), `"d1"`, `"d0"`, 1)), 0o600))
	onboarded(t, s)
	file := filepath.Join(t.TempDir(), "r.txt")
	testpkg.Must(t, os.WriteFile(file, []byte("x"), 0o600))
	r, w := io.Pipe()
	testpkg.Must(t, r.Close())
	err := Run(s, []string{"start", "--ticket", "QA-1", "--request-file", file}, w)
	if ids := testpkg.Ok(journal.Requests(s))(t); !errors.Is(err, io.ErrClosedPipe) || len(ids) != 0 {
		t.Errorf("a cut start: %v, requests %v", err, ids)
	}
}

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
	if _, err = say(t, s, "start", "--request-file", file, "--ticket", "QA-1"); err != nil {
		t.Errorf("a marked store: %v", err)
	}
}

// Expected from: spec 20261222-duplicates-merge M1 row 2: the mode has one carrier, FACTORY_MODE; the flag is no flag.
func TestStartHasNoModeFlag(t *testing.T) {
	if err := CheckArgs([]string{"start", "--request-file", "f", "--mode", "live"}); err == nil || strings.Contains(err.Error(), "<mode>") {
		t.Errorf("%v", err)
	}
}

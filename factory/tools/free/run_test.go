// card: L-467LOQ (node N4a)

package free

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// onboarded is the one marker call of this package's worlds (N3 item 11): `free start` refuses a store the factory has not got to
// know, so every world that starts a request calls it first.
func onboarded(t *testing.T, s local.Store) {
	t.Helper()
	testpkg.Must(t, knowledge.MarkOnboarded(s, "r-onboarding"))
}

func begin(t *testing.T, s local.Store, args ...string) (rec Record, out string) {
	t.Helper()
	onboarded(t, s)
	file := filepath.Join(t.TempDir(), "request.txt")
	if err := os.WriteFile(file, []byte("check the login page"), 0o600); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := Run(s, append([]string{"start", "--request-file", file, "--ticket", "QA-1"}, args...), &b); err != nil {
		t.Fatal(err)
	}
	id := regexp.MustCompile(`request (r-\S+) started`).FindStringSubmatch(b.String())
	if id == nil {
		t.Fatalf("no request id in %q", b.String())
	}
	rec, err := lookup(s, id[1])
	if err != nil {
		t.Fatal(err)
	}
	return rec, b.String()
}

// await polls for a row of one of the kinds, 60 s at most (a stage launch is a process start).
func await(t *testing.T, s local.Store, rec Record, kinds ...string) []Row {
	t.Helper()
	for end := time.Now().Add(60 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		// a failed read is polled again, never a failure: the runner may be mid-write (review L-489LOQ F5)
		if rs, err := readRows(s, rec); err == nil && lastKind(rs, kinds...) >= 0 {
			return rs
		}
	}
	log, errLog := os.ReadFile(filepath.Join(rec.Dir, "runner.log"))
	rs, errRows := readRows(s, rec)
	t.Fatalf("no %v row in 60 s; rows %v; runner.log: %s; read errors: %v", kinds, rs, log, errors.Join(errRows, errLog))
	return nil
}

func kinds(rs []Row) (out []string) {
	for _, r := range rs {
		out = append(out, kindOf(r))
	}
	return out
}

// Expected from: part B N4a tests (start row 2, ruling 4, resumed-session spend, B-10, B-11) and part C's N4a delta
// (launch fields, grant_sha256): start returns before the first stage ends; stages.jsonl begins start, road launched,
// running; every later row carries that claim; checker 2's brief names checks/1.md; the stage env holds the three fields.
func TestStartRunsStages(t *testing.T) {
	s, logFile := host(t, "happy")
	rec, out := begin(t, s)
	if rs := testpkg.Ok(readRows(s, rec))(t); slices.Contains(kinds(rs), "done") || !strings.Contains(out, "runner works in the background") {
		t.Fatalf("start did not return at once: %v", kinds(rs))
	}
	rs := await(t, s, rec, "done")
	if got := kinds(rs)[:3]; !slices.Equal(got, []string{"start", "road", "running"}) || rs[1]["road"] != "launched" {
		t.Fatalf("rows begin %v", kinds(rs))
	}
	claimID := str(rs[2]["claim"])
	for _, r := range rs[3:] {
		if r["claim"] != claimID {
			t.Errorf("row without the claim: %v", r)
		}
	}
	// The saver and the doubt entry run at their points (F4): the fixture's rows cite a place of the project and are stored,
	// one row of the two lists is stored (N1: a found row of the executor's list is a candidate, the final's list owns it).
	if n := slices.Index(kinds(rs), "knowledge_written"); n < 0 || n > slices.Index(kinds(rs), "done") || strings.Count(strings.Join(kinds(rs), " "), "knowledge_written") != 1 {
		t.Errorf("save did not run before done: %v", kinds(rs))
	}
	if n := doubtFiles(t, s); n != 1 {
		t.Errorf("doubt files %d", n)
	}
	grant := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "launch-grant.json")))(t)
	if sum := sha256.Sum256(grant); rs[2]["grant_sha256"] != hex.EncodeToString(sum[:]) || len(rs[2]["grant_tools"].([]any)) != 4 {
		t.Errorf("running row: %v", rs[2])
	}
	if n := len(strings.Split(strings.Join(kinds(rs), " "), "stage_start")) - 1; n != 5 {
		t.Errorf("stage_start rows: %d in %v", n, kinds(rs))
	}
	if used, err := journal.Spend(s, rec.ID); err != nil || used.Sessions != 5 { // the stub's result lines carry no usage: five sessions, no counts (never 0)
		t.Errorf("spend %q %v", used, err)
	}
	log := testpkg.Ok(os.ReadFile(logFile))(t)
	if !strings.Contains(string(log), `"attempt":"free_check/2/1"`) || !strings.Contains(string(log), rec.Rel+"/checks/1.md") {
		t.Errorf("launch fields or the second checker's brief:\n%s", log)
	}
}

// Expected from: part B N4a tests "rows reordered and renamed in a fixture table -> same runs (no id literal)": free
// stage ids renamed in every table naming them, and launches.yaml's keyed rows reversed, launch what the shipped
// tables launch. free-stages.yaml keeps its order: there row order is stage order (plan, free-stages.yaml).
func TestRenamedReorderedTablesSameRuns(t *testing.T) {
	var runs [2][]string
	for i := range runs {
		s, logFile := host(t, "happy")
		for _, name := range []string{"data/free-stages.yaml", "data/launches.yaml", "data/assignments.yaml", "happy.json"} {
			if i == 0 {
				break
			}
			file := filepath.Join(s.Package, name)
			b, err := os.ReadFile(file)
			if name == "happy.json" { // the stub's script keys its steps by stage id: renamed with the tables
				b, err = os.ReadFile("testdata/stub/happy.json")
				t.Setenv("FREE_STUB", file)
			}
			var tab map[string]any
			if b = bytes.ReplaceAll(b, []byte(`"free_`), []byte(`"own_`)); name == "data/launches.yaml" && json.Unmarshal(b, &tab) == nil {
				slices.Reverse(tab["rows"].([]any))
				b = testpkg.Ok(json.Marshal(tab))(t)
			}
			if err != nil || os.WriteFile(file, b, 0o600) != nil {
				t.Fatal(file, err)
			}
		}
		if _, rs := drive(t, s, "live"); kindOf(rs[len(rs)-1]) != "done" {
			t.Fatalf("run %d: %v", i, kinds(rs))
		}
		for _, l := range launches(t, logFile) {
			runs[i] = append(runs[i], strings.ReplaceAll(str(l["attempt"]), "own_", "free_"))
		}
	}
	if len(runs[0]) != 5 || !slices.Equal(runs[0], runs[1]) {
		t.Errorf("shipped %v, renamed and reordered %v", runs[0], runs[1])
	}
}

// setup is what `start` does before its spawn, for a runner driven in this process.
func setup(t *testing.T, s local.Store, mode string) (Record, string) {
	t.Helper()
	return setupAs(t, s, Row{"kind": "start", "mode": mode}, "launched", "check the login page")
}

// setupAs is setup over the start row and the road the caller names (an onboarding's start row carries its own fields).
func setupAs(t *testing.T, s local.Store, start Row, road, text string) (Record, string) {
	t.Helper()
	req, err := journal.Start(s, "QA-1")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := Open(s, Request{ID: req.ID, Text: text})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []Row{start, {"kind": "road", "road": road}} {
		if err = appendRow(s, rec, r, ""); err != nil {
			t.Fatal(err)
		}
	}
	id, err := claim(s, rec, "running", nil, Row{})
	if err != nil {
		t.Fatal(err)
	}
	tracked(t, s, rec)
	return rec, id
}

// tracked makes the world's project a repository with one commit and takes the request's baseline, as `start` does: the exit
// check (L-343JGZ) then asks a real git. A world whose project is a subfolder (a `.git` above it) keeps that shape; the stub
// stages' out/ files are ignored, as a run's output is.
func tracked(t *testing.T, s local.Store, rec Record) {
	t.Helper()
	dir := s.Project
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), ".git")); err == nil {
		dir = filepath.Dir(dir)
	}
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "one"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	testpkg.Must(t, os.MkdirAll(filepath.Join(dir, ".git", "info"), 0o755))
	testpkg.Must(t, os.WriteFile(filepath.Join(dir, ".git", "info", "exclude"), []byte("out/\n"), 0o644))
	testpkg.Ok(takeBaseline(s, rec))(t)
}

// Expected from: spec 20261217-plan-test-field E4 (a test_page the index lacks is a package defect at start, never a planner problem).
func TestStartRefusesATestPageOutsideTheIndex(t *testing.T) {
	s, _ := host(t, "happy")
	rec, id := setup(t, s, "live")
	file := filepath.Join(s.Package, "data/free-stages.yaml")
	b := testpkg.Ok(os.ReadFile(file))(t)
	testpkg.Must(t, os.WriteFile(file, bytes.ReplaceAll(b, []byte(`"test_page":"deep-look"`), []byte(`"test_page":"nope"`)), 0o600))
	if err := runStages(s, rec.ID, id); err == nil || !strings.Contains(err.Error(), "factory package defect") || !strings.Contains(err.Error(), "test_page nope") {
		t.Errorf("test_page outside the index: %v", err)
	}
}

// Expected from: part C N4a delta, 13.1 and 13.9: a grant file changed after the claim, or a row tool the grant lacks,
// gives exactly one `road` row (led, naming the cause) with the runner's claim, no launch, exit nil.
func TestGrantChangeLeadsTheRequest(t *testing.T) {
	// F11: a harness upgrade after the claim, grant unchanged, is named by Confirmed's own reason (launch.go Confirmed).
	for _, c := range []struct{ name, before, after, why string }{
		{"changed after the claim", `["read","write","exec"]`, `["read","write","exec","web"]`, "the grant changed after this run started"},
		{"no grant at the claim", "", "", "no grant recorded"},
		{"row tool not granted", `["read","write"]`, `["read","write"]`, "tool exec not granted"},
		{"harness upgraded", `["read","write","exec"]`, "", "harness version changed"},
		// R1, 13.9: the claim recorded no grant, so one that appears later is a change, never a silent launch
		{"grant appeared after the claim", "", `["read","write","exec"]`, "the grant changed after this run started"},
	} {
		s, logFile := host(t, "happy")
		profile := testpkg.Ok(os.ReadFile(filepath.Join(s.Package, "data/hosts/stub.yaml")))(t)
		sum := sha256.Sum256(profile)
		testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "launch-grant.json"), grantFile(hex.EncodeToString(sum[:]), c.before), 0o600))
		if c.before == "" {
			testpkg.Must(t, os.Remove(filepath.Join(s.Work, "launch-grant.json")))
		}
		rec, id := setup(t, s, "live")
		if c.after != "" {
			testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "launch-grant.json"), grantFile(hex.EncodeToString(sum[:]), c.after), 0o600))
		}
		if c.name == "harness upgraded" {
			receipt := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "host-probe.json")))(t)
			testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "host-probe.json"), bytes.Replace(receipt, []byte(`"v1"`), []byte(`"v2"`), 1), 0o600))
		}
		if err := runStages(s, rec.ID, id); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		rs := testpkg.Ok(readRows(s, rec))(t)
		last := rs[len(rs)-1]
		if _, err := os.Stat(logFile); err == nil || last["road"] != "led" || last["claim"] != id || !strings.HasSuffix(str(last["why"]), c.why) || lastKind(rs[:len(rs)-1], "road") != 1 {
			t.Errorf("%s: %v", c.name, rs)
		}
	}
}

// Expected from: part B N4a tests (N1, T1 site; M4 entry; wall_s): three checkers -> one return, then a live
// dead_end whose question is part_dead_end byte for byte (step "planning", choices "retry, stop"), comparison -> stopped;
// a state row before the claim (waiting) -> an error naming it, no launch; a stage past its wall_s is counted dead.
func TestDeadEndsAndEntry(t *testing.T) {
	for _, mode := range []string{"live", "comparison", "night"} {
		s, logFile := host(t, "planbad")
		rec, id := setup(t, s, mode)
		if err := runStages(s, rec.ID, id); err != nil {
			t.Fatal(err)
		}
		rs := testpkg.Ok(readRows(s, rec))(t)
		last := rs[len(rs)-1]
		log := testpkg.Ok(os.ReadFile(logFile))(t)
		if strings.Count(string(log), `"stage":"free_plan"`) != 2 || strings.Contains(string(log), "free_check") {
			t.Errorf("%s: one launch and one return expected:\n%s", mode, log)
		}
		if mode != "live" {
			if kindOf(last) != "stopped" || last["question"] != nil {
				t.Errorf("%s: %v", mode, last)
			}
			continue
		}
		items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
		want := render(t, items, "part_dead_end", map[string]string{"step": "planning", "why": str(last["why"]), "without": "", "task": rec.Rel, "task_id": rec.ID, "choices": "retry, stop"})
		if kindOf(last) != "dead_end" || last["question"] != want || !strings.HasPrefix(str(last["why"]), "its plan still failed the form check after one return: ") {
			t.Errorf("live: %v\nwant %q", last, want)
		}
	}
	s, logFile := host(t, "happy")
	rec, _ := setup(t, s, "live")
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "stopped"}, ""))
	id := testpkg.Ok(claim(s, rec, "running", nil, Row{}))(t)
	if err := runStages(s, rec.ID, id); err == nil || !strings.Contains(err.Error(), `"stopped"`) {
		t.Errorf("entry after a state with no move: %v", err)
	}
	if _, err := os.Stat(logFile); err == nil {
		t.Error("a launch happened")
	}
	s, _ = host(t, "sleep")
	capped(t, s)
	rec, id = setup(t, s, "live")
	if err := runStages(s, rec.ID, id); err != nil {
		t.Fatal(err)
	}
	if rs := testpkg.Ok(readRows(s, rec))(t); !slices.Contains(kinds(rs), "dead") || kindOf(rs[len(rs)-1]) != "dead_end" {
		t.Errorf("past wall_s: %v", kinds(rs))
	}
	if got := testpkg.Ok(journal.Spend(s, rec.ID))(t); got.String() != "unknown (0 of 2 known)" { // t-10444LOQ: two killed launches, none read
		t.Errorf("Spend past wall_s: %q", got)
	}
	// L-556LOQ F1: a killed launch's event holds the Result's own DurationS (a 1 s cap: at least 1 s), never a second clock or 0
	killedSeconds := func() (found int, least float64) {
		text := string(testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "requests", "journal.jsonl")))(t))
		for _, ln := range strings.Split(text, "\n") {
			var ev map[string]any
			if json.Unmarshal([]byte(ln), &ev) == nil && strings.HasPrefix(str(ev["session"]), "killed:") {
				d, _ := ev["duration_s"].(float64)
				if found++; found == 1 || d < least {
					least = d
				}
			}
		}
		return found, least
	}
	if n, least := killedSeconds(); n != 2 || least <= 1 {
		t.Errorf("killed events %d, shortest duration_s %v: want 2 events of the launch's own seconds, more than the 1 s cap", n, least)
	}
	// T8 (Q1 a): a launch that ran and returned no result line is written killed, once per launch (stub `die`: two launches)
	s, _ = host(t, "die")
	deadScript(t, "free_plan", 2)
	rec, id = setup(t, s, "live")
	testpkg.Must(t, runStages(s, rec.ID, id))
	if got := testpkg.Ok(journal.Spend(s, rec.ID))(t); got.String() != "unknown (0 of 2 known)" {
		t.Errorf("Spend after two launches with no result: %q", got)
	}
	// review 3 F2, spec P2: a reply with no session is counted by its killed event and does not end the runner;
	// happy's five sessions (T6) with free_plan's now killed:free_plan/0/1, unknown
	s, _ = host(t, "happy")
	patched(t, "happy", `"session": "s-plan"`, `"session": ""`)
	rec, id = setup(t, s, "live")
	testpkg.Must(t, runStages(s, rec.ID, id))
	if got := testpkg.Ok(journal.Spend(s, rec.ID))(t); got.String() != "unknown (0 of 5 known)" {
		t.Errorf("Spend after a reply with no session: %q", got)
	}
}

// Expected from: part B N4a tests (empty and > 1 MiB request refused; no confirmed launch -> road led, no running
// row, the next door) and the stub steps row (N4, 13.2: only factory free ask runs, another free verb such as status
// fails naming it and free.Run is not called; env drops env_drop).
func TestStartRefusalsLedAndStubSteps(t *testing.T) {
	t.Setenv("FACTORY_HOST_PROFILE", subagentProfile(t)) // N4c: a store with no confirmed launch leads by `led` on the shipped profile (subagents yes)
	s := fixture(t, "")
	onboarded(t, s)
	for name, text := range map[string]string{"empty": " \n", "over 1 MiB": strings.Repeat("x", maxRecord+1)} {
		file := filepath.Join(t.TempDir(), "r.txt")
		testpkg.Must(t, os.WriteFile(file, []byte(text), 0o600))
		if err := Run(s, []string{"start", "--request-file", file}, &strings.Builder{}); err == nil {
			t.Errorf("%s request accepted", name)
		}
	}
	// part B Common (every new read states missing): a request file that is not there is refused, naming it
	none := filepath.Join(t.TempDir(), "none.txt")
	if err := Run(s, []string{"start", "--request-file", none}, &strings.Builder{}); err == nil || !strings.Contains(err.Error(), none) {
		t.Errorf("missing request file: %v", err)
	}
	if folders(t, s) != 0 { // N3: a refused request leaves no folder
		t.Errorf("a refused request left %d folders", folders(t, s))
	}
	rec, out := begin(t, s)
	rs := testpkg.Ok(readRows(s, rec))(t)
	if !slices.Equal(kinds(rs), []string{"start", "road"}) || rs[1]["road"] != "led" || !strings.Contains(out, "factory free next --task "+rec.ID) {
		t.Errorf("no confirmed launch: %v\n%s", kinds(rs), out)
	}
	if _, _, reason := hostadapter.Confirmed(s); reason == "" || rs[1]["why"] != reason { // F3 of r1: the road row carries Confirmed's door
		t.Errorf("the road row's why %q, Confirmed says %q", rs[1]["why"], reason)
	}
	if _, err := say(t, s, "run", "--task", rec.ID); err == nil || !strings.Contains(err.Error(), "factory free next --task "+rec.ID) {
		t.Errorf("run on a request led by start: %v", err)
	}
	s, logFile := host(t, "ask")
	t.Setenv("FREE_DROP", "x")
	rec, id := setup(t, s, "comparison")
	if err := runStages(s, rec.ID, id); err != nil {
		t.Fatal(err)
	}
	log := testpkg.Ok(os.ReadFile(logFile))(t)
	env := testpkg.Ok(os.ReadFile(filepath.Join(s.Project, "env.txt")))(t)
	if !strings.Contains(string(log), "run [factory free ask --task x] -> ") || strings.Contains(string(log), "ask --task x] -> <nil>") || !strings.Contains(string(log), "run [git status] -> only factory free ask") ||
		!strings.Contains(string(log), "run [factory free status --task x] -> only factory free ask") || strings.Contains(string(env), "FREE_DROP") || !strings.Contains(string(env), "FACTORY_KIND=performer") {
		t.Errorf("stub steps:\n%s\nenv:\n%s", log, env)
	}
}

func render(t *testing.T, items []rows.Assignment, kind string, slots map[string]string) string {
	t.Helper()
	m := &maker{items: items}
	out := m.part(kind, "", slots)
	if m.err != nil {
		t.Fatal(m.err)
	}
	return out
}

// drive runs the runner in this process over a request `setup` made.
func drive(t *testing.T, s local.Store, mode string) (Record, []Row) {
	t.Helper()
	rec, id := setup(t, s, mode)
	if err := runStages(s, rec.ID, id); err != nil {
		t.Fatal(err)
	}
	rs := testpkg.Ok(readRows(s, rec))(t)
	return rec, rs
}

// launches is the stub's log, one map per launch (the `run` lines are not JSON).
func launches(t *testing.T, logFile string) (out []map[string]any) {
	t.Helper()
	b, err := os.ReadFile(logFile)
	if !errors.Is(err, fs.ErrNotExist) { // no log yet is no launch, as before the errcheck repair (review L-489LOQ F5)
		testpkg.Must(t, err)
	}
	for _, l := range strings.Split(string(b), "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) == nil {
			out = append(out, m)
		}
	}
	return out
}

// patched points the stub at a copy of testdata/stub/<mode>.json with its first `old` replaced.
func patched(t *testing.T, mode string, pairs ...string) {
	t.Helper()
	b := testpkg.Ok(os.ReadFile("testdata/stub/" + mode + ".json"))(t)
	for i := 0; i < len(pairs); i += 2 {
		if !strings.Contains(string(b), pairs[i]) {
			t.Fatalf("%s.json has no %q", mode, pairs[i])
		}
		b = []byte(strings.Replace(string(b), pairs[i], pairs[i+1], 1))
	}
	f := filepath.Join(t.TempDir(), mode+".json")
	testpkg.Must(t, os.WriteFile(f, b, 0o600))
	t.Setenv("FREE_STUB", f)
}

// capped sets free_plan's wall_s to 1 s in the package's launches.yaml, so a launch that sleeps is killed at its cap.
func capped(t *testing.T, s local.Store) {
	t.Helper()
	f, from := filepath.Join(s.Package, "data/launches.yaml"), `"stage":"free_plan","tokens":300000,"wall_s":2400`
	b := testpkg.Ok(os.ReadFile(f))(t)
	if !strings.Contains(string(b), from) {
		t.Fatalf("launches.yaml has no %s", from)
	}
	testpkg.Must(t, os.WriteFile(f, []byte(strings.Replace(string(b), from, `"stage":"free_plan","tokens":300000,"wall_s":1`, 1)), 0o600))
}

func count(rs []Row, kind string) (n int) {
	for _, r := range rs {
		if kindOf(r) == kind {
			n++
		}
	}
	return n
}

// Expected from: part B N4a tests "a resumed session, three Calls -> one session, one stage_session per Result", and the two-result-lines mode
// (B-17: reply and session of the FIRST result line); NM (W-658LOQ option b): no row holds a cost, though the stub reports one.
func TestResumedSessionAndResultLines(t *testing.T) {
	s, _ := host(t, "cost")
	rec, rs := drive(t, s, "live")
	chk := 0
	for _, r := range rs {
		if kindOf(r) == "stage_session" && r["stage"] == "free_check" {
			chk++
		}
	}
	if used, err := journal.Spend(s, rec.ID); err != nil || used.Sessions != 4 || chk != 3 || count(rs, "stage_session") != 6 {
		t.Errorf("spend %q %v, checker rows %d, sessions %d", used, err, chk, count(rs, "stage_session"))
	}
	s, _ = host(t, "two_results")
	_, rs = drive(t, s, "live")
	if first := slices.IndexFunc(rs, func(r Row) bool { return kindOf(r) == "stage_session" }); first < 0 || rs[first]["session"] != "s-plan" {
		t.Errorf("session of two result lines: %v", rs)
	}
}

// Expected from: part B N4a tests "no reply" (B-5: part_no_reply for none, the run goes on) and the die mode: a launch
// that returns no result line is counted dead and relaunched once (N4b): dying once -> done, two launches of the planner.
func TestNoReplyAndDeadLaunch(t *testing.T) {
	s, _ := host(t, "noreply")
	rec, rs := drive(t, s, "live")
	said := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "checks/1.said.md")))(t)
	if !strings.Contains(string(said), "(no reply)") || kindOf(rs[len(rs)-1]) != "done" {
		t.Errorf("said %q, last %v", said, rs[len(rs)-1])
	}
	s, logFile := host(t, "die")
	rec, rs = drive(t, s, "live")
	if kindOf(rs[len(rs)-1]) != "done" || count(rs, "dead") != 1 || len(launches(t, logFile)) != 6 {
		t.Errorf("die once: %v, launches %d", kinds(rs), len(launches(t, logFile)))
	}
}

// Expected from: part B N4a tests "work_form leftover -> a debt row and a line under the answer" (one resume with
// gate_return first), and part C N4a delta: [KN-999] -> one knowledge_dropped row, `knowledge` "all" -> one row,
// [] -> none, the run going on to `done` in each.
func TestLeftoversAreDebtsAndDroppedRows(t *testing.T) {
	s, logFile := host(t, "nowork")
	_, rs := drive(t, s, "live")
	i := slices.IndexFunc(rs, func(r Row) bool { return kindOf(r) == "debt" })
	var exec []any
	for _, l := range launches(t, logFile) {
		if l["stage"] == "free_execute" {
			exec = append(exec, l["attempt"])
		}
	}
	// F2: the attempt counts the launches of the same stage and group, so the return is the second, not the n-th of the request
	if i < 0 || rs[i]["stage"] != "free_execute" || !strings.HasPrefix(str(rs[i]["line"]), stageOf(t, "free_execute").Label+": ") || !slices.Equal(exec, []any{"free_execute/0/1", "free_execute/0/2"}) || kindOf(rs[len(rs)-1]) != "done" {
		t.Errorf("debt: %v, executor launches %d", kinds(rs), exec)
	}
	for _, c := range []struct {
		word string
		rows int
		with string
	}{{`[\"KN-999\"]`, 1, "KN-999"}, {`\"all\"`, 1, "field"}, {`[]`, 0, ""}} {
		s, _ := host(t, "happy")
		added(t, s, "the login page is slow")
		patched(t, "happy", `\"risks\":`, `\"knowledge\": `+c.word+`, \"risks\":`)
		_, rs := drive(t, s, "live")
		if n := count(rs, "knowledge_dropped"); n != c.rows || kindOf(rs[len(rs)-1]) != "done" || c.rows > 0 && rs[lastKind(rs, "knowledge_dropped")]["what"] != c.with {
			t.Errorf("%s: %d dropped rows, kinds %v", c.word, n, kinds(rs))
		}
	}
}

// Expected from: part B N4a tests "ruling 4" (parallel_max: 2, two groups -> checker 2 after checker 1's gate row, its
// brief names an existing checks/1.md), "minutes slot -> 30; one-page group -> page 1 of 1" and "project in a subfolder
// app/ of its repo -> stage cwd app/, %(task)s = .light-factory/free/<id>, T2 passes on evidence the stub wrote there".
func TestGroupsMinutesAndSubfolder(t *testing.T) {
	s, _ := host(t, "happy")
	readme(t, s)
	if err := knowledge.Run(s, []string{"set", "parallel_max", "--value", "2", "--source", "found:README.md"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	rec, rs := drive(t, s, "live")
	gate := slices.IndexFunc(rs, func(r Row) bool { return kindOf(r) == "gate" && r["stage"] == "free_check" && r["group"] == 1.0 })
	second := slices.IndexFunc(rs, func(r Row) bool { return kindOf(r) == "stage_start" && r["stage"] == "free_check" && r["group"] == 2.0 })
	_, statErr := os.Stat(filepath.Join(s.Project, rec.Rel, "checks/1.md"))
	if gate < 0 || second < gate || statErr != nil {
		t.Errorf("checker 2 before checker 1's gate row, or no checks/1.md: gate %d, start %d, %v", gate, second, statErr)
	}
	s, logFile := host(t, "onepage")
	testpkg.Must(t, os.MkdirAll(filepath.Join(filepath.Dir(s.Project), ".git"), 0o755)) // app/ is a subfolder of its repository
	rec, rs = drive(t, s, "live")
	briefs := map[string]string{}
	for _, l := range launches(t, logFile) {
		briefs[str(l["stage"])] = str(l["stdin"])
		if l["cwd"] != s.Project {
			t.Errorf("stage cwd %v, want %s", l["cwd"], s.Project)
		}
	}
	if rec.Rel != ".light-factory/free/"+rec.ID || !strings.Contains(briefs["free_execute"], "30 minutes") || !strings.Contains(briefs["free_check"], "page 1 of 1") || kindOf(rs[len(rs)-1]) != "done" || count(rs, "debt") != 0 {
		t.Errorf("rel %s, kinds %v", rec.Rel, kinds(rs))
	}
}

// Expected from: owner's word W-675LOQ (the factory keeps the reason of a return): each road's one return writes one gate_return row
// holding the problems as given and one collect/return file; the second gate pass writes neither again. Resume road, then agent road.
func TestGateReturnIsKept(t *testing.T) {
	kept := func(s local.Store, rs []Row, road string) {
		t.Helper()
		files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "return", "*.json")))(t)
		i := lastKind(rs, "gate_return")
		p, _ := strs(rs[max(i, 0)]["problems"])
		if i < 0 || count(rs, "gate_return") != 1 || len(p) != 1 || !strings.HasSuffix(p[0], "work.json` is missing") || len(files) != 1 {
			t.Errorf("%s: gate_return rows %d, files %d, kinds %v", road, count(rs, "gate_return"), len(files), kinds(rs))
		}
	}
	s, _ := host(t, "nowork")
	_, rs := drive(t, s, "live")
	kept(s, rs, "resume")
	s, _ = bare(t, "nowork", "yes")
	rec, _ := begin(t, s, "--mode", "live")
	for range 3 { // the stage, the next stage, its gate and the one return handed to a fresh subagent
		testpkg.Ok(turn(t, s, rec))(t)
	}
	// F1: `next` died between the gate_return row and the handed stage_start: cut the rows back to that row, then re-enter.
	rs = testpkg.Ok(readRows(s, rec))(t)
	var cut []string
	for _, row := range rs[:lastKind(rs, "gate_return")+1] {
		cut = append(cut, string(testpkg.Ok(json.Marshal(row))(t)))
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, rowsFile), []byte(strings.Join(cut, "\n")+"\n"), 0o600))
	testpkg.Ok(turn(t, s, rec))(t)
	kept(s, testpkg.Ok(readRows(s, rec))(t), "agent re-entry")
}

// F2: a file stands where collect/return goes: the return is sent, its row stands, the failure is a save_note row, no file.
func TestGateReturnCollectFailureKeepsRequest(t *testing.T) {
	s, _ := host(t, "nowork")
	testpkg.Must(t, os.MkdirAll(filepath.Join(s.Work, "collect"), 0o700))
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "collect", "return"), nil, 0o600))
	_, rs := drive(t, s, "live")
	notes := 0
	for _, row := range kindRows(rs, "save_note") {
		if row["what"] == "gate_return" {
			notes++
		}
	}
	if count(rs, "gate_return") != 1 || notes != 1 || lastKind(rs, "debt") < 0 {
		t.Errorf("gate_return rows %d, notes %d, kinds %v", count(rs, "gate_return"), notes, kinds(rs))
	}
}

// A doubt twin of the test above: a plain file stands where collect/doubt goes, so the entry is refused; the refusal is
// one save_note row whose what is doubt, no doubt file exists, and the request goes on to its normal end (t-10721LOQ re-review).
func TestDoubtCollectFailureKeepsRequest(t *testing.T) {
	s, _ := host(t, "happy")
	testpkg.Must(t, os.MkdirAll(filepath.Join(s.Work, "collect"), 0o700))
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "collect", "doubt"), nil, 0o600))
	_, rs := drive(t, s, "live")
	notes := 0
	for _, row := range kindRows(rs, "save_note") {
		if row["what"] == "doubt" {
			notes++
		}
	}
	if st, err := os.Stat(filepath.Join(s.Work, "collect", "doubt")); err != nil || st.IsDir() || notes != 1 || kindOf(rs[len(rs)-1]) != "done" {
		t.Errorf("doubt notes %d, kinds %v", notes, kinds(rs))
	}
}

// Expected from: part B N4a (T2 leaves a debt row and the run goes on) and the feed's own rule (no resume_argv: no resume):
// a profile with no resume_argv and a missing evidence path gives no return, one executor launch, a debt row, `done` (F1).
func TestNoResumeLeavesDebts(t *testing.T) {
	s, logFile := hostOf(t, "nowork", false)
	_, rs := drive(t, s, "live")
	exec := 0
	for _, l := range launches(t, logFile) {
		if l["stage"] == "free_execute" {
			exec++
		}
	}
	if exec != 1 || count(rs, "debt") != 1 || count(rs, "dead_end") != 0 || kindOf(rs[len(rs)-1]) != "done" {
		t.Errorf("executor launches %d, kinds %v", exec, kinds(rs))
	}
}

// Expected from: part C N4a delta ("joins checkKnowledge to T1's problems for the one return"): a plan that fails a form
// rule and names [KN-999] gets one return listing both (F4).
func TestOneReturnHoldsBothKinds(t *testing.T) {
	s, logFile := host(t, "planbad")
	added(t, s, "the login page is slow")
	patched(t, "planbad", `\"risks\":`, `\"knowledge\": [\"KN-999\"], \"risks\":`)
	drive(t, s, "live")
	if ls := launches(t, logFile); len(ls) != 2 || !strings.Contains(str(ls[1]["stdin"]), "KN-999") || !strings.Contains(str(ls[1]["stdin"]), "checks") {
		t.Errorf("the one return:\n%v", ls)
	}
}

// Expected from: part B N4 edge "a stand renamed after rows were written -> rows still read, plan naming the old name refused
// at T1 with known names", at its door, the runner's T1 return (r4 F6 c).
func TestRenamedStandReturnsAtT1(t *testing.T) {
	s, logFile := host(t, "happy")
	readme(t, s)
	for _, args := range [][]string{{"set", "stand.name", "--value", "old"}, {"add", "--text", "old resets nightly", "--scope", "stand:old"}, {"set", "stand.name", "--value", "new"}} {
		testpkg.Must(t, knowledge.Run(s, append(args, "--source", "found:README.md"), &strings.Builder{}))
	}
	patched(t, "happy", `\"risks\":`, `\"scope\": [\"stand:old\"], \"risks\":`)
	drive(t, s, "live")
	if ls := launches(t, logFile); len(ls) < 2 || ls[1]["stage"] != "free_plan" || !strings.Contains(str(ls[1]["stdin"]), "`scope` names 'stand:old', which is not a stand or area of this project (known: stand:new)") {
		t.Errorf("the T1 return:\n%v", ls)
	}
}

// Expected from: part B N4a tests M3 and ruling 5: a takeover while stage 1 runs -> A's next row is refused, the runner
// exits nil, nothing more is launched; a runner spawned with a claim that is no longer the last `running` row exits nil, no row, no launch (F10).
func TestLostClaimStopsTheRunner(t *testing.T) {
	s, logFile := host(t, "nowork")
	rec, a := setup(t, s, "live")
	done := make(chan error, 1)
	go func() { done <- runStages(s, rec.ID, a) }()
	await(t, s, rec, "stage_start")
	b, err := claim(s, rec, "running", nil, Row{})
	if err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatalf("the old runner: %v", err)
	}
	rs := testpkg.Ok(readRows(s, rec))(t)
	if last := rs[len(rs)-1]; last["claim"] != b || len(launches(t, logFile)) != 1 {
		t.Errorf("after the takeover: %v, launches %d", rs[len(rs)-1], len(launches(t, logFile)))
	}
	n := len(rs)
	if err = runStages(s, rec.ID, a); err != nil {
		t.Fatalf("a runner with a lost claim: %v", err)
	}
	if rs = testpkg.Ok(readRows(s, rec))(t); len(rs) != n || len(launches(t, logFile)) != 1 {
		t.Errorf("a runner with a lost claim wrote or launched: %d rows, %d launches", len(rs), len(launches(t, logFile)))
	}
	// spec test 5: its own retry claim over a checker's dead end, then `stopped`: nothing written, launched or set aside (re-review B)
	rec, _ = staged(t, s, "live", "launched", 0, Row{"kind": "stage_start", "stage": "free_check", "group": 1, "attempt": 1}, Row{"kind": "dead_end", "stage": "free_check", "choices": []string{"retry", "stop"}})
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "checks/1.said.md"), []byte("a checker's reply"), 0o600))
	own := testpkg.Ok(claim(s, rec, "running", nil, Row{"choice": "retry", "stage": "free_check"}))(t)
	testpkg.Ok(claim(s, rec, "stopped", nil, Row{}))(t)
	text, err := readText(t, rec), runStages(s, rec.ID, own) // calls run left to right: the rows are read before the runner
	if _, gone := os.Stat(filepath.Join(rec.Dir, "checks/1.dead.said.md")); err != nil || readText(t, rec) != text || len(launches(t, logFile)) != 1 || gone == nil {
		t.Errorf("a runner whose request was stopped: %v, rows changed %t, %d launches, dead replies set aside %t", err, readText(t, rec) != text, len(launches(t, logFile)), gone == nil)
	}
}

// say runs one free subcommand in this process.
func say(t *testing.T, s local.Store, args ...string) (string, error) {
	t.Helper()
	var b strings.Builder
	err := Run(s, args, &b)
	return b.String(), err
}

// settled polls until the last state row is not `running`: a spawned runner has ended, at a dead end or the end.
func settled(t *testing.T, s local.Store, rec Record) []Row {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) { // under mutate_once's 30 s (re-review 2 snag)
		// a failed read is polled again, never a failure (await, review L-489LOQ F5)
		if rs, err := readRows(s, rec); err == nil && lastKind(rs, stateKinds...) >= 0 && kindOf(rs[lastKind(rs, stateKinds...)]) != "running" {
			return rs
		}
	}
	_, err := readRows(s, rec)
	t.Fatalf("the runner did not settle; read error: %v", err)
	return nil
}

// deadScript points the stub at die.json with its planner's death moved to `stage` for `times` launches.
func deadScript(t *testing.T, stage string, times int) {
	t.Helper()
	patched(t, "die", `{"op":"die","times":1},`, "", `"`+stage+`": [{"op":"read"},`, fmt.Sprintf(`"%s": [{"op":"read"},{"op":"die","times":%d},`, stage, times))
}

// Expected from: part B N4b tests "N1, retries site" (a stage dying twice, live -> dead_end whose question is part_dead_end
// byte for byte with the stage's step and choices), "N1, mode class" (comparison, night -> stopped, no question) and
// "N1, launch site" (a launch that cannot start -> relaunched once, then why = part_why_launch). Dying once is
// TestNoReplyAndDeadLaunch's; the planner's dead end is TestDeadEndsAndEntry's (test audit of the N4b re-review).
func TestRetryOnceThenDeadEnd(t *testing.T) {
	for _, c := range []struct {
		stage, step, choices string
		without              bool
		modes                []string
	}{{"free_execute", "doing the work", "retry, stop", false, []string{"live", "comparison", "night"}}, {"free_check", "checking", "retry, without, stop", true, []string{"live"}}, {"free_final", "the final answer", "retry, without, stop", true, []string{"live"}}} {
		for _, mode := range c.modes {
			s, _ := host(t, "die")
			deadScript(t, c.stage, 2)
			rec, rs := drive(t, s, mode)
			out, err := say(t, s, "wait", "--task", rec.ID, "--cap", "5")
			items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
			without := ""
			if c.without {
				without = (&maker{items: items}).part("part_without", c.stage, nil)
			}
			want := render(t, items, "part_dead_end", map[string]string{"step": c.step, "why": render(t, items, "part_why_died", nil), "without": without, "task": rec.Rel, "task_id": rec.ID, "choices": c.choices})
			switch {
			case mode == "live" && (err != nil || !strings.Contains(out, "state: dead_end\n"+want+"\n") || count(rs, "dead") != 2):
				t.Errorf("%s live: %v\n%s\nwant %q", c.stage, err, out, want)
			case mode != "live" && (kindOf(rs[len(rs)-1]) != "stopped" || !strings.Contains(out, "state: stopped") || strings.Contains(out, "free resume")):
				t.Errorf("%s %s: %v\n%s", c.stage, mode, kinds(rs), out)
			}
		}
	}
	launchBinary = filepath.Join(t.TempDir(), "no-such-binary")
	defer func() { launchBinary = "" }()
	for mode, end := range map[string]string{"live": "dead_end", "comparison": "stopped"} {
		s, _ := host(t, "happy")
		_, rs := drive(t, s, mode)
		last := rs[len(rs)-1]
		if kindOf(last) != end || count(rs, "dead") != 2 || count(rs, "dead_end") != btoi(end == "dead_end") || !strings.HasPrefix(str(last["why"]), "it failed twice and the host could not start it the second time: ") || !strings.Contains(str(last["why"]), "no-such-binary") {
			t.Errorf("launch site %s: %v %v", mode, kinds(rs), last["why"])
		}
	}
}

// Expected from: part B N4b tests "resume" and M8 (13.8): `retry` on a dead end -> one `running` row, the dead stage
// launched once, done; `retry` whose launch dies -> dead_end again with part_why_retry, not part_why_died; refused: a state that is
// not a dead end, a choice not offered (naming the offered ones), `without` on the executor (naming retry, stop).
func TestResumeRetryAndRefusals(t *testing.T) {
	s, logFile := host(t, "die")
	patched(t, "die", `"times":1`, `"times":3`)
	rec, _ := drive(t, s, "live")
	for _, c := range []struct{ args, refused string }{{"--choice maybe", "retry, stop"}, {"--choice without", "retry, stop"}} {
		if _, err := say(t, s, "resume", "--task", rec.ID, c.args[:8], c.args[9:]); err == nil || !strings.Contains(err.Error(), c.refused) {
			t.Errorf("%s: %v", c.args, err)
		}
	}
	if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry"); err != nil || !strings.Contains(out, watchRow(t, testpkg.Ok(rows.ReadAssignments(s.Package))(t), rec)) {
		t.Fatalf("retry: %v %s", err, out)
	}
	rs := settled(t, s, rec)
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	last := rs[len(rs)-1]
	if kindOf(last) != "dead_end" || count(rs, "running") != 2 || last["why"] != render(t, items, "part_why_retry", nil) || len(launches(t, logFile)) != 3 {
		t.Errorf("retry that dies: %v %v launches %d", kinds(rs), last["why"], len(launches(t, logFile)))
	}
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry"); err != nil {
		t.Fatal(err)
	}
	if rs = settled(t, s, rec); kindOf(rs[len(rs)-1]) != "done" || count(rs, "running") != 3 {
		t.Errorf("retry that lives: %v", kinds(rs))
	}
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err == nil || !strings.Contains(err.Error(), "factory free status --task "+rec.ID) {
		t.Errorf("resume on done: %v", err)
	}
	// stop ends the request with its record paths and debts printed; without on a checker goes on, its pages named unchecked
	s, _ = host(t, "die")
	deadScript(t, "free_check", 2)
	rec, _ = drive(t, s, "live")
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "without"); err != nil {
		t.Fatal(err)
	}
	rs = settled(t, s, rec)
	said := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "checks/1.said.md")))(t)
	if kindOf(rs[len(rs)-1]) != "done" || !strings.Contains(string(said), "unchecked") {
		t.Errorf("without: %v said %q", kinds(rs), said)
	}
	s, _ = host(t, "die")
	deadScript(t, "free_execute", 2)
	rec, _ = drive(t, s, "live")
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "debt", "line": "checking: a gap"}, ""))
	if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || !strings.Contains(out, "state: stopped") || !strings.Contains(out, "record: "+rec.Rel) || !strings.Contains(out, "debt: checking: a gap") {
		t.Errorf("stop: %v\n%s", err, out)
	}
	// finding 2: a `running` row written while `stop` waits for the rows lock -> stop refused, `running` stays the last state
	s = fixture(t, "")
	s.Session = "ending-session" // a real session, or the journal would write no end to count (Q7 (2))
	rec, _ = staged(t, s, "live", "launched", 0, Row{"kind": "dead_end", "choices": []string{"retry", "stop"}})
	done := make(chan error, 1)
	err := s.Locked(rec.lock(), func() error { // re-review R8: a lock not taken fails here, not at go test's 10-minute timeout
		go func() { _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); done <- err }()
		time.Sleep(300 * time.Millisecond)
		return writeRow(s, rec, Row{"kind": "running", "claim": "x"})
	})
	if err != nil {
		t.Fatal(err)
	}
	err = <-done
	if rs = testpkg.Ok(readRows(s, rec))(t); err == nil || !strings.Contains(err.Error(), "factory free status --task "+rec.ID) || kindOf(rs[lastKind(rs, stateKinds...)]) != "running" || count(rs, "save_note") != 0 || journalEnds(t, s) != 0 {
		t.Errorf("stop over a newer running row: %v %v", err, kinds(rs)) // Q7 (2): the refused ending wrote no path_end and no note
	}
}

func journalEnds(t *testing.T, s local.Store) int {
	return strings.Count(string(testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "requests", "journal.jsonl")))(t)), `"kind":"path_end"`)
}

func listed(t *testing.T, s local.Store) string {
	var b strings.Builder
	testpkg.Must(t, journal.Run(s, []string{"tickets", "--ticket", "QA-1"}, &b))
	return b.String()
}

// Expected from A50 K1 (draft Q7 tests 1, 3-6): an ending before the savers closes the journal's request once, noted before the ending row.
func TestEndingBeforeTheSavers(t *testing.T) {
	for _, c := range []struct{ stage, choice, end string }{{"free_plan", "stop", "stopped"}} {
		s, _ := host(t, "happy")
		s.Session = "ending-session" // a real session: a printed one cannot record its end
		rec, _ := staged(t, s, "live", "launched", 0, Row{"kind": "dead_end", "stage": c.stage, "choices": []string{"retry", "without", "stop"}})
		out, err := say(t, s, "resume", "--task", rec.ID, "--choice", c.choice)
		rs := testpkg.Ok(readRows(s, rec))(t)
		if n := len(rs); err != nil || kindOf(rs[n-1]) != c.end || kindOf(rs[n-2]) != "save_note" || !strings.Contains(out, "not saved (path): the request ended before its savers") || journalEnds(t, s) != 1 || !strings.Contains(listed(t, s), " ended") {
			t.Fatalf("%s: %v %v\n%s", c.choice, err, kinds(rs), out)
		}
		if _, err = journal.PathEnd(s, "", "p.json", rec.ID); err != nil || journalEnds(t, s) != 2 {
			t.Errorf("%s: the saver's own end after the stop: %v, path_end rows %d", c.choice, err, journalEnds(t, s))
		}
		if ended, err := journal.Ended(s, rec.ID); err != nil || !ended || count(testpkg.Ok(readRows(s, rec))(t), "save_note") != 1 { // F3: rows re-read after the end
			t.Errorf("%s: after the file-bearing end: ended %v, %v", c.choice, ended, err)
		}
	}
	// (5b) Expected from F2: a stop after the saver's own file-bearing end adds no note.
	s, _ := host(t, "happy")
	s.Session = "ending-session"
	rec, _ := staged(t, s, "live", "launched", 0, Row{"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "stop"}})
	if _, err := journal.PathEnd(s, "", "p.json", rec.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || count(testpkg.Ok(readRows(s, rec))(t), "save_note") != 0 {
		t.Errorf("a stop after the saver's own end: %v", err)
	}
	s, _ = host(t, "happy")
	s.Session = "ending-session"
	rec, _ = staged(t, s, "live", "launched", 0, Row{"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "stop"}})
	j := filepath.Join(s.Work, "requests", "journal.jsonl")
	testpkg.Must(t, os.Remove(j))
	testpkg.Must(t, os.Mkdir(j, 0o700))
	if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || !strings.Contains(out, "not saved (path): path end not recorded") {
		t.Errorf("a stop with an unwritable journal: %v\n%s", err, out)
	}
}

// deadFinalWorld stages a dead last stage (one found row in its save.json) on the given road.
func deadFinalWorld(t *testing.T, s local.Store, road string) Record {
	s.Session = "ending-session"
	rec, _ := staged(t, s, "live", road, 0)
	r := testpkg.Ok(newRunner(s, rec, ""))(t)
	last := formStage(t, r, pagescheck.SaveForm).ID // the stage whose exit is the save form, as save_test.go deadFinal takes it
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "dead_end", "stage": last, "choices": []string{"retry", "without", "stop"}}, ""))
	for name, text := range map[string]string{"plan.json": checked, "work.json": `{"done":[]}`, "save.json": `{"answer":"x","path":[],"knowledge":[{"text":"found S","source":"found:README.md","scope":"project"}]}`} {
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, name), []byte(text), 0o600))
	}
	return rec
}

// Expected from: spec NH test 4: `without` at the dead final (launched) runs the savers: `saved`, `done`, one "not saved" row with its place, no
// "ended before its savers" note. Roads (T5): `launched` runs through the runner, `led` and `solo` (agent-led) through `next`, same savers.
// Red-before: `done` after that note, no `saved`.
func TestWithoutAtTheDeadFinalRunsTheSavers(t *testing.T) {
	for _, road := range []string{"led", "solo", "launched"} { // T5: the agent-led roads reach the same savers through `next`
		s, _ := host(t, "happy")
		rec := deadFinalWorld(t, s, road)
		testpkg.Must(t, os.MkdirAll(filepath.Join(s.Project, "out"), 0o700))
		if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "without"); err != nil {
			t.Fatal(err)
		}
		var rs []Row
		if road == "launched" {
			rs = await(t, s, rec, "done")
		} else {
			if _, err := say(t, s, "next", "--task", rec.ID); err != nil {
				t.Fatal(err)
			}
			rs = testpkg.Ok(readRows(s, rec))(t)
		}
		out := testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t)
		n := kindRows(rs, "knowledge_not_written")
		if count(rs, "saved") != 1 || len(n) != 1 || n[0]["place"] != "save.json `knowledge` row 1" || strings.Contains(out, "ended before its savers") || !strings.Contains(out, "(save.json `knowledge` row 1)") || journalEnds(t, s) != 1 || strings.Contains(out, "answer:") || lastState(rs) != "done" {
			t.Errorf("%s: rows %v, not written %v\n%s", road, kinds(rs), n, out)
		}
	}
}

// Expected from rulings R1, R2 (Q7): closeAnswer under another session closes the request; pathLine then names the skip.
func TestSaversCloseAcrossSessions(t *testing.T) {
	r, s := saver(t, checked, map[string]string{"save.json": `{"answer":"x","path":[]}`})
	r.s.Session = "retry-session"
	testpkg.Must(t, r.closeAnswer())
	testpkg.Must(t, r.pathLine(nil))
	if n := rowsOf(t, r, "save_note"); !strings.Contains(listed(t, s), " ended") || len(n) != 1 || !strings.Contains(str(n[0]["reason"]), "already ended the request") {
		t.Errorf("closeAnswer then pathLine: %q %v", listed(t, s), n)
	}
}

// staged puts a request's rows by hand, as the fixture rows of part B N4b's tests: the claim row is `old` ago.
func staged(t *testing.T, s local.Store, mode, road string, old time.Duration, more ...Row) (Record, string) {
	t.Helper()
	req := testpkg.Ok(journal.Start(s, "QA-1"))(t)
	rec, err := Open(s, Request{ID: req.ID, Text: "check the login page"})
	if err != nil {
		t.Fatal(err)
	}
	id, err := "", error(nil)
	for _, r := range append([]Row{{"kind": "start", "mode": mode}, {"kind": "road", "road": road}, {"kind": "claim"}}, more...) {
		if kindOf(r) == "claim" {
			id, err = claim(s, rec, "running", nil, Row{"at": time.Now().Add(-old).UTC().Format(time.RFC3339Nano)})
		} else {
			err = appendRow(s, rec, r, "")
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return rec, id
}

func sum(t *testing.T, rec Record, s local.Store) [32]byte {
	b, err := os.ReadFile(filepath.Join(s.Project, rec.Rel, "stages.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(b)
}

// Expected from: part B N4b tests "ruling 2" (a runner that stopped beating -> `wait` returns at once with part_runner_stopped;
// stages.jsonl unchanged by wait and status on running, stale, dead_end and done), "13.1, M1" (road led after the runner's last beat ->
// part_led_continue, `run` refused naming `next`, no row, status names next), the `run` row, part C's "waiting request older than
// 3 x HEARTBEAT_S -> `waiting`, no door (c), no row", and `--cap` 1..3600.
func TestWaitStatusRunAreReadOnly(t *testing.T) {
	s := fixture(t, "")
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	stale, _ := staged(t, s, "live", "launched", time.Hour, Row{"kind": "beat"})
	fresh, _ := staged(t, s, "live", "launched", 0)
	led, _ := staged(t, s, "live", "launched", time.Hour, Row{"kind": "road", "road": "led"})
	dead, _ := staged(t, s, "live", "launched", 0, Row{"kind": "dead_end", "stage": "free_plan", "question": "Q?", "choices": []string{"retry", "stop"}})
	done, _ := staged(t, s, "live", "launched", 0, Row{"kind": "done"})
	// a `waiting` request older than 3 x HEARTBEAT_S with q1 open: wait and status show it, no door (c), no row; run names said
	waiting, _ := staged(t, s, "live", "launched", time.Hour, Row{"kind": "waiting", "stage": "free_plan", "at": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339Nano)})
	testpkg.Must(t, os.MkdirAll(filepath.Join(waiting.Dir, "questions"), 0o755))
	testpkg.Must(t, os.WriteFile(filepath.Join(waiting.Dir, "questions/1.json"), []byte(`{"id":1,"stage":"free_plan","blocks":"the route","text":"Which route?"}`), 0o600))
	solo, _ := staged(t, s, "live", "solo", time.Hour)
	odd, _ := staged(t, s, "live", "weird", time.Hour) // finding 10: an unknown road is not read as launched
	for _, c := range []struct {
		rec              Record
		want, no, refuse string
	}{
		{stale, render(t, items, "part_runner_stopped", map[string]string{"task_id": stale.ID}), "", ""},
		{fresh, watchRow(t, items, fresh), "free run", "already running"},
		{led, render(t, items, "part_led_continue", map[string]string{"task_id": led.ID}), "free run", "factory free next --task " + led.ID},
		{dead, "Q?", "", "factory free resume --task " + dead.ID},
		{done, "state: done", "", "factory free start"},
		{waiting, "Which route?", "answers in", "question 1 is open: factory free said --task " + waiting.ID + " --question 1"},
		{solo, render(t, items, "part_led_continue", map[string]string{"task_id": solo.ID}), "free run", "factory free next --task " + solo.ID},
		{odd, `road "weird" is not known`, "free run", "factory free status --task " + odd.ID},
	} {
		before := sum(t, c.rec, s)
		for _, verb := range [][]string{{"status", "--task", c.rec.ID}, {"wait", "--task", c.rec.ID, "--cap", "1"}} {
			if out, err := say(t, s, verb...); err != nil || !strings.Contains(out, c.want) || c.no != "" && strings.Contains(out, c.no) || strings.Contains(out, watchRow(t, items, c.rec)) != (c.rec.ID == fresh.ID) { // the watch row is the fresh runner's alone, on both verbs
				t.Errorf("%v: %v\n%s\nwant %q", verb, err, out, c.want)
			}
		}
		if c.refuse != "" {
			if _, err := say(t, s, "run", "--task", c.rec.ID); err == nil || !strings.Contains(err.Error(), c.refuse) {
				t.Errorf("run on %s: %v", c.want, err)
			}
		}
		if sum(t, c.rec, s) != before {
			t.Errorf("stages.jsonl changed for %q", c.want)
		}
	}
	// resume on running, and on a dead end of an unknown road (re-review R2: it claimed and spawned as if launched)
	oddEnd, _ := staged(t, s, "live", "weird", 0, Row{"kind": "debt", "line": "checking: a gap"}, Row{"kind": "dead_end", "choices": []string{"retry", "without", "stop"}})
	for i, rec := range []Record{fresh, oddEnd, oddEnd} {
		before, choice := sum(t, rec, s), []string{"retry", "retry", "without"}[i]
		if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", choice); err == nil || !strings.Contains(err.Error(), "factory free status --task "+rec.ID) || sum(t, rec, s) != before {
			t.Errorf("resume --choice %s on %s: %v", choice, rec.ID, err)
		}
	}
	// re-review R7: stop reads no road, so it stays the way out of a dead end on an unknown road (part B N4b edges: every state has a way out)
	if out, err := say(t, s, "resume", "--task", oddEnd.ID, "--choice", "stop"); err != nil || !strings.Contains(out, "state: stopped") || !strings.Contains(out, "debt: checking: a gap") {
		t.Errorf("stop on an unknown road: %v\n%s", err, out)
	}
	for _, cap := range []string{"0", "3601", "x"} {
		if _, err := say(t, s, "wait", "--task", fresh.ID, "--cap", cap); err == nil {
			t.Errorf("--cap %s accepted", cap)
		}
	}
}

// Expected from: part B N4b tests "N1, lost-session site and N3 (b)" and "13.4, M4": `run` over a stale runner whose last stage_start has
// no gate row -> one `running` row, that stage relaunched fresh (one death counted), done; the runner stopped again inside that relaunch
// -> a dead end with part_why_lost, no launch; an unreadable questions/1.json is named in its why, never a refusal (re-review N1).
func TestTakeoverRelaunchesTheStageInFlight(t *testing.T) {
	s, logFile := host(t, "happy")
	rec, _ := staged(t, s, "live", "launched", time.Hour, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1})
	if out, err := say(t, s, "run", "--task", rec.ID); err != nil || !strings.Contains(out, watchRow(t, testpkg.Ok(rows.ReadAssignments(s.Package))(t), rec)) {
		t.Fatalf("run: %v %s", err, out)
	}
	rs := settled(t, s, rec)
	if kindOf(rs[len(rs)-1]) != "done" || count(rs, "running") != 2 || count(rs, "dead") != 1 || launches(t, logFile)[0]["attempt"] != "free_plan/0/2" {
		t.Errorf("takeover: %v", kinds(rs))
	}
	if got := testpkg.Ok(journal.Spend(s, rec.ID))(t); got.String() != "unknown (0 of 6 known)" { // T6, re-review E3: the dead runner's launch is not left out
		t.Errorf("Spend after a takeover: %q", got)
	}
	// T4, re-review E2: the dead runner's launch had its row and no event: its counts are written from the row, not killed (1 of happy's 5 sessions + this one)
	s, _ = host(t, "happy")
	rec, _ = staged(t, s, "live", "launched", time.Hour, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1}, Row{"kind": "stage_session", "stage": "free_plan", "group": 0, "session": "s-lost", "tokens": map[string]int64{"in": 5}, "duration_s": 2})
	testpkg.Ok(say(t, s, "run", "--task", rec.ID))(t)
	settled(t, s, rec)
	if got := testpkg.Ok(journal.Spend(s, rec.ID))(t); got.String() != "unknown (1 of 6 known)" {
		t.Errorf("Spend after a takeover over a measured launch: %q", got)
	}
	// T5: a refused journal write leaves the launch in flight: no dead row, no launch
	s, logFile = host(t, "happy")
	rec, _ = staged(t, s, "live", "launched", time.Hour, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1})
	id := testpkg.Ok(claim(s, rec, "running", nil, Row{}))(t)
	s.Wait = 300 * time.Millisecond
	var inner error
	testpkg.Must(t, s.Locked("requests/journal", func() error { inner = runStages(s, rec.ID, id); return nil }))
	if _, gone := os.Stat(logFile); !errors.Is(inner, local.ErrBusy) || count(testpkg.Ok(readRows(s, rec))(t), "dead") != 0 || gone == nil {
		t.Errorf("takeover with the journal held: %v", inner)
	}
	big := strings.Repeat("x", maxRecord+1) // re-review 2 R1: a file over the bound is named, the way the JSON error names it
	for mode, end := range map[string]string{"live": "dead_end", "comparison": "stopped"} {
		s, logFile = host(t, "happy")
		rec, _ = staged(t, s, mode, "launched", time.Hour, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1}, Row{"kind": "dead", "stage": "free_plan", "group": 0}, Row{"kind": "claim"}, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 2})
		testpkg.Must(t, os.MkdirAll(filepath.Join(rec.Dir, "questions"), 0o755)) // N1: an unreadable questions/ still ends in the dead end, the way out
		file := map[string]string{"live": "questions/1.json", "comparison": "questions/1.answer.md"}[mode]
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "questions/1.json"), []byte(`{"stage":"free_plan","text":"q"}`), 0o600))
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, file), []byte(big), 0o600))
		if _, err := say(t, s, "run", "--task", rec.ID); err != nil {
			t.Fatal(err)
		}
		items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
		rs = settled(t, s, rec)
		why := render(t, items, "part_why_lost", nil) + "; open questions: cannot be read (free: " + rec.Rel + "/" + file + " is larger than 1 MiB)"
		if _, err := os.Stat(logFile); kindOf(rs[len(rs)-1]) != end || !strings.HasPrefix(str(rs[len(rs)-1]["why"]), why) || err == nil || count(rs, "dead_end") != btoi(end == "dead_end") {
			t.Errorf("lost again, %s: %v", mode, kinds(rs))
		}
	}
	// re-review 3 F1: a stages.jsonl over the bound is a read error named by file, never "no request here"
	s, _ = host(t, "happy")
	rec, _ = staged(t, s, "live", "launched", time.Hour)
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "stages.jsonl"), []byte(big), 0o600))
	if _, err := say(t, s, "run", "--task", rec.ID); err == nil || strings.Contains(err.Error(), "no request") || !strings.Contains(err.Error(), rec.Rel+"/stages.jsonl") {
		t.Errorf("a stages.jsonl over the bound: %v", err)
	}
}

// Expected from: work-list L-486LOQ and re-review 3 D2: the dead end of a lost runner names <record>/runner.log and its last nonblank line
// (a said refusal, S1 in feed.go writeSaid), read from the last 4096 bytes and cut at 300 characters; no log -> the no-log form.
func TestLostRunnerDeadEndNamesItsLastWords(t *testing.T) {
	refusal := fmt.Sprintf("free: checks/1.said.md would pass %d bytes in all; write the reply in fewer words", maxRecord)
	for _, c := range []struct{ log, want string }{
		{strings.Repeat("old\n", 2000) + refusal + "\n\n", refusal},
		{"first\n" + strings.Repeat("y", 400) + "\n", strings.Repeat("y", 300) + "..."},
		{"", ""},
	} {
		s, _ := host(t, "happy")
		rec, _ := staged(t, s, "live", "launched", time.Hour, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1}, Row{"kind": "dead", "stage": "free_plan", "group": 0}, Row{"kind": "claim"}, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 2})
		if c.log != "" {
			testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "runner.log"), []byte(c.log), 0o600))
		}
		if _, err := say(t, s, "run", "--task", rec.ID); err != nil {
			t.Fatal(err)
		}
		items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
		rs := settled(t, s, rec)
		want := render(t, items, "part_why_lost_nolog", map[string]string{"file": rec.Rel + "/runner.log"})
		if c.want != "" {
			want = render(t, items, "part_why_lost_log", map[string]string{"file": rec.Rel + "/runner.log", "line": c.want})
		}
		if why := str(rs[len(rs)-1]["why"]); kindOf(rs[len(rs)-1]) != "dead_end" || !strings.Contains(why, want) {
			t.Errorf("log %.20q: why %q, want it to hold %q", c.log, why, want)
		}
	}
}

// Lead review of e1592d5c: the line is redacted whole before the cut. Called directly: the spawned runner builds its own store, so the
// fixture's redaction (sk-SECRET1) cannot reach it through `run`.
func TestRunnerWordsRedactBeforeTheCut(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := staged(t, s, "live", "launched", time.Hour)
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "runner.log"), []byte(strings.Repeat("z", 295)+"sk-SECRET1"+strings.Repeat("z", 100)+"\n"), 0o600))
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	got, err := (&runner{s: s, rec: rec, items: items}).runnerWords()
	if err != nil || strings.Contains(got, "sk-SEC") || !strings.HasSuffix(got, strings.Repeat("z", 295)+"[reda...") {
		t.Errorf("%v: %q", err, got)
	}
}

// Expected from: part B N4b tests "checker dying after page 2 of 3 -> fresh from page 1, the two dead replies in .dead.said.md, FINAL
// carries the live attempt's only", and "13.5, M5": road led, a dead end -> `resume --choice retry` appends one `resumed` row and no
// `running` row, wait prints part_led_continue and no question, a second resume is refused naming status.
func TestCheckerRestartAndLedResume(t *testing.T) {
	s, logFile := host(t, "pages3")
	rec, rs := drive(t, s, "live")
	head := func(file string) int {
		b := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, file)))(t)
		return strings.Count(string(b), "page ")
	}
	if kindOf(rs[len(rs)-1]) != "done" || head("checks/1.dead.said.md") != 2 || head("checks/1.said.md") != 3 || len(launches(t, logFile)) != 9 {
		t.Errorf("restart: %v dead %d live %d launches %d", kinds(rs), head("checks/1.dead.said.md"), head("checks/1.said.md"), len(launches(t, logFile)))
	}
	s, _ = host(t, "die")
	deadScript(t, "free_check", 2)
	rec, _ = drive(t, s, "live")
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "road", "road": "led"}, ""))
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry"); err != nil {
		t.Fatal(err)
	}
	rs = testpkg.Ok(readRows(s, rec))(t)
	out := testpkg.Ok(say(t, s, "wait", "--task", rec.ID, "--cap", "1"))(t)
	again := testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t)
	second, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry")
	if kindOf(rs[len(rs)-1]) != "resumed" || count(rs, "running") != 1 || strings.Contains(out+again, "Answer:") || !strings.Contains(out, "factory free next") || err == nil || !strings.Contains(err.Error(), "factory free status") || second != "" {
		t.Errorf("led resume: %v %q %q %v %q", kinds(rs), out, again, err, second)
	}
}

// Expected from: part B N4b test "NS's rows ... both in wait's end print, no row text of the refused one", P-NS1 (save_note rows with their
// reason), part C's "knowledge handed: <n> of <m> rows" with the dropped ids and no line for an empty store, and P-NS5: a takeover after the
// savers ran and before `done` writes no second collect path line.
func TestEndPrintAndSaversRunOnce(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := drive(t, s, "live")
	// R3: the store was empty at the briefs and this request wrote its one row -> no handed line (part C: none for an empty store)
	added(t, s, "written by this request")
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "knowledge_written", "id": "KN-2"})) // the happy run's own saver wrote KN-1 (one writing list per row, N1); writeRow: appendRow refuses a row after `done`
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "knowledge_not_written", "reason": "no text", "row": 0}))
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "save_note", "what": "path", "reason": "a gap was unknown"}))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "save.json"), []byte(`{"answer":"out/answer.md","questions_open":["is the account allowed?"]}`), 0o600))
	out := testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t)
	if !strings.Contains(out, "question open: is the account allowed?") || !strings.Contains(out, "knowledge not written: ") || !strings.Contains(out, "knowledge written: KN-1") || !strings.Contains(out, "not saved (path): a gap was unknown") || !strings.Contains(out, "answer: ") || strings.Contains(out, "knowledge handed") || !strings.Contains(out, "spend: unknown (0 of 5 known)\n") {
		t.Errorf("end print:\n%s", out)
	}
	lines := pathLines(t, s)
	rows := strings.Split(strings.TrimSpace(readText(t, rec)), "\n") // a takeover claim over the request, the `done` row gone
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "stages.jsonl"), []byte(strings.Join(slices.DeleteFunc(rows, func(l string) bool { return strings.Contains(l, `"kind":"done"`) }), "\n")+"\n"), 0o600))
	id := testpkg.Ok(claim(s, rec, "running", nil, Row{}))(t)
	if err := runStages(s, rec.ID, id); err != nil {
		t.Fatal(err)
	}
	if rs := testpkg.Ok(readRows(s, rec))(t); kindOf(rs[len(rs)-1]) != "done" || lines == 0 || pathLines(t, s) != lines || count(rs, "saved") != 1 {
		t.Errorf("takeover after the savers: %v, path lines %d then %d", kinds(rs), lines, pathLines(t, s))
	}
	s, _ = host(t, "happy")
	added(t, s, "the login page is slow")
	patched(t, "happy", `\"risks\":`, `\"knowledge\": [\"KN-999\"], \"risks\":`)
	rec, _ = drive(t, s, "live")
	added(t, s, "written by this request")
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "knowledge_written", "id": "KN-3"})) // finding 3: its own saved row was not handed (its saver wrote KN-2)
	if out = testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t); !strings.Contains(out, "knowledge handed: 0 of 1 rows; dropped: KN-999\n") {
		t.Errorf("handed line:\n%s", out)
	}
}

// pathLines counts the collect path files: a saver that ran wrote one.
func pathLines(t *testing.T, s local.Store) int {
	return len(testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "paths", "*")))(t))
}

// F2 (verdict t-10441LOQ 2): after `stopped` the savers write nothing, on a claimed runner and on the led and solo roads (claim "");
// a new knowledge row in save.json and the fixture's doubt make each saver's write observable (re-review t-10442LOQ A).
func TestSaversRefuseAfterTheEnd(t *testing.T) {
	s, _ := host(t, "happy")
	rec, rs := drive(t, s, "live")
	own := str(rs[lastKind(rs, "running")]["claim"])
	keep := slices.DeleteFunc(strings.Split(strings.TrimSpace(readText(t, rec)), "\n"), func(l string) bool {
		return strings.Contains(l, `"kind":"done"`) || strings.Contains(l, `"kind":"saved"`) || strings.Contains(l, `"kind":"doubted"`)
	})
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "stages.jsonl"), []byte(strings.Join(keep, "\n")+"\n"), 0o600))
	testpkg.Ok(claim(s, rec, "stopped", nil, Row{}))(t)
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "save.json"), []byte(`{"knowledge":[{"text":"a fact only this run would write","source":"found:README.md","scope":"project"}]}`), 0o600))
	facts, doubts, text := len(testpkg.Ok(knowledge.Texts(s))(t)), doubtFiles(t, s), readText(t, rec)
	for _, c := range []string{own, ""} {
		r := testpkg.Ok(newRunner(s, rec, c))(t)
		testpkg.Must(t, r.readPlan())
		e1, e2 := r.saveOnce(), r.doubtOnce()
		if now := len(testpkg.Ok(knowledge.Texts(s))(t)); e1 == nil || e2 == nil || now != facts || doubtFiles(t, s) != doubts || readText(t, rec) != text {
			t.Errorf("claim %q: saver %v, doubt saver %v, knowledge rows %d then %d, doubt files %d then %d", c, e1, e2, facts, now, doubts, doubtFiles(t, s))
		}
	}
}

// doubtFiles counts collect's doubt files: a doubt saver that ran wrote one.
func doubtFiles(t *testing.T, s local.Store) int {
	return len(testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "doubt", "*.json")))(t))
}

// readme makes README.md in the project, the place the tests cite as a row's source (N4: a source is a place that exists).
func readme(t *testing.T, s local.Store) {
	t.Helper()
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Project, "README.md"), []byte("project"), 0o600))
}

// added puts one project row into the knowledge store; a refused add fails here (re-review R8: an empty store passed the handed rows).
func added(t *testing.T, s local.Store, text string) {
	t.Helper()
	readme(t, s)
	if err := knowledge.Run(s, []string{"add", "--text", text, "--source", "found:README.md"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
}

func readText(t *testing.T, rec Record) string {
	b, err := os.ReadFile(filepath.Join(rec.Dir, "stages.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Expected from: part B N4b "N1, gate-return site" and M8 (13.8): a gate return that dies is one death (relaunched, then a dead
// end that names the form problem, never part_why_died after one death); two deaths -> part_why_died; a `retry` whose
// return dies -> part_why_retry. // Finding 11: a takeover after T1's gate row and before the doubt saver runs the saver once.
func TestGateReturnDeathAndDoubt(t *testing.T) {
	bad := func(times int) {
		script := `{"stages":{"free_plan":[{"op":"read"},{"op":"die","after":1,"times":` + fmt.Sprint(times) + `},{"op":"write","to":"%TASK%/plan.json","text":"{\"goal\":\"g\",\"route\":\"work_checked\",\"route_why\":\"w\",\"actions\":[{\"id\":\"a\",\"pages\":[\"levels\"]}],\"risks\":[\"r\"],\"checks\":[{\"pages\":[\"levels\"]},{\"pages\":[\"levels\"]},{\"pages\":[\"levels\"]}],\"executor_pages\":[\"report\"]}"},{"op":"result","reply":"p","session":"s-plan","cost":0.1,"ms":5}]}}`
		f := filepath.Join(t.TempDir(), "bad.json")
		testpkg.Must(t, os.WriteFile(f, []byte(script), 0o600))
		t.Setenv("FREE_STUB", f)
	}
	s, logFile := host(t, "happy")
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	died, retry := render(t, items, "part_why_died", nil), render(t, items, "part_why_retry", nil)
	bad(1)
	_, rs := drive(t, s, "live")
	// W-675LOQ: the genuine second return after a fresh relaunch keeps its own row and file (the stage_start reset in returnKept).
	retFiles := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "return", "*.json")))(t)
	if last := rs[len(rs)-1]; kindOf(last) != "dead_end" || count(rs, "dead") != 1 || count(rs, "gate_return") != 2 || len(retFiles) != 2 || !strings.HasPrefix(str(last["why"]), "its plan still failed the form check after one return: ") || len(launches(t, logFile)) != 4 {
		t.Errorf("one return death: %v %v launches %d, retFiles %d", kinds(rs), last["why"], len(launches(t, logFile)), len(retFiles))
	}
	s, _ = host(t, "happy")
	bad(2)
	if _, rs = drive(t, s, "live"); count(rs, "dead") != 2 || rs[len(rs)-1]["why"] != died {
		t.Errorf("two return deaths: %v %v", kinds(rs), rs[len(rs)-1]["why"])
	}
	s, _ = host(t, "happy")
	bad(1)
	rec, _ := staged(t, s, "live", "launched", 0, Row{"kind": "dead_end", "stage": "free_plan", "question": "Q?", "choices": []string{"retry", "stop"}})
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry"); err != nil {
		t.Fatal(err)
	}
	if rs = settled(t, s, rec); rs[len(rs)-1]["why"] != retry || count(rs, "dead") != 1 {
		t.Errorf("retry whose return dies: %v %v", kinds(rs), rs[len(rs)-1]["why"])
	}
	s, _ = host(t, "happy")
	rec, rs = drive(t, s, "live")
	keep := strings.Split(strings.TrimSpace(readText(t, rec)), "\n")[:slices.IndexFunc(rs, func(r Row) bool { return kindOf(r) == "gate" })+1]
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "stages.jsonl"), []byte(strings.Join(keep, "\n")+"\n"), 0o600))
	files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "doubt", "*.json")))(t)
	for _, f := range files {
		testpkg.Must(t, os.Remove(f))
	}
	id := testpkg.Ok(claim(s, rec, "running", nil, Row{}))(t)
	if err := runStages(s, rec.ID, id); err != nil {
		t.Fatal(err)
	}
	rs = testpkg.Ok(readRows(s, rec))(t)
	if again := doubtFiles(t, s); again != 1 || count(rs, "doubted") != 1 {
		t.Errorf("doubt after a takeover: %d files, %v", again, kinds(rs))
	}
}

// subagentProfile is the id of the shipped host profile whose subagents word is yes, so no harness name stands in the
// test (N4c); the word is read through the adapter's one reader, Subagents (review L-489LOQ F4: no second profile parser).
func subagentProfile(t *testing.T) string {
	t.Helper()
	shipped := local.Store{Package: pkgRoot}
	for _, f := range testpkg.Ok(filepath.Glob(filepath.Join(pkgRoot, "data/hosts/*.yaml")))(t) {
		id := strings.TrimSuffix(filepath.Base(f), ".yaml")
		t.Setenv("FACTORY_HOST_PROFILE", id)
		if hostadapter.Subagents(shipped) == "yes" {
			return id
		}
	}
	t.Fatal("no shipped host profile has subagents yes")
	return ""
}

// takenOver drives mode to its end, cuts the rows after the first gate row that `edit` rewrites (and, with debt, one debt row
// more), and lets a fresh runner take over (L-498LOQ: the rows a dead runner left at a gate row). It returns the rows after.
func takenOver(t *testing.T, mode string, debt bool, edit func(Row), prep ...func(local.Store)) (rows []Row, launched int) {
	t.Helper()
	s, logFile := host(t, mode)
	for _, f := range prep {
		f(s)
	}
	rec, rs := drive(t, s, "live")
	g := slices.IndexFunc(rs, func(r Row) bool { return slices.Contains([]string{"debt", "dead_end", "knowledge_dropped"}, kindOf(r)) }) - 1 // the gate row before the first leftover row
	lines := strings.Split(strings.TrimSpace(readText(t, rec)), "\n")
	if edit != nil {
		edit(rs[g])
		lines[g] = string(testpkg.Ok(json.Marshal(rs[g]))(t))
	}
	keep := lines[:g+1+btoi(debt)]
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "stages.jsonl"), []byte(strings.Join(keep, "\n")+"\n"), 0o600))
	before := len(launches(t, logFile))
	id := testpkg.Ok(claim(s, rec, "running", nil, Row{}))(t)
	if err := runStages(s, rec.ID, id); err != nil {
		t.Fatal(err)
	}
	return testpkg.Ok(readRows(s, rec))(t)[len(keep):], len(launches(t, logFile)) - before
}

// A takeover at a gate row does what the gate's own step does: T1 form problems lead to the dead end, no later stage starts;
// T2-T4 debts are written once, none twice, an unreadable `problems` runs the gate again (L-498LOQ; spec 20261218 tests 1, 2, 9).
func TestTakeoverAtAFailingGate(t *testing.T) {
	after, n := takenOver(t, "planbad", false, nil)
	if last := after[len(after)-1]; kindOf(last) != "dead_end" || last["stage"] != "free_plan" || n != 0 || count(after, "stage_start") != 0 {
		t.Errorf("T1 takeover: %v launches %d", kinds(after), n)
	}
	for name, c := range map[string]struct {
		debt bool
		edit func(Row)
		want int
	}{
		"written once":  {false, nil, 1},
		"not twice":     {true, nil, 0},
		"problems x":    {false, func(r Row) { r["problems"] = "x" }, 1},
		"problems gone": {false, func(r Row) { delete(r, "problems") }, 1},
		"problems []":   {false, func(r Row) { r["problems"] = []string{} }, 0},
	} {
		after, _ = takenOver(t, "nowork", c.debt, c.edit)
		if last := after[len(after)-1]; count(after, "debt") != c.want || kindOf(last) != "done" {
			t.Errorf("%s: debts %d, rows %v", name, count(after, "debt"), kinds(after))
		}
	}
}

// F6 (L-498LOQ): T1's recorded problems that are knowledge only are dropped again like the gate's own step does, not a dead end; and
// (spec N3 test 3, finding H) with a bad `learned` row beside the dropped id, the takeover writes the dropped row and no second debt.
// Counts are {row not yet written, row already written}.
func TestTakeoverAtAKnowledgeOnlyGate(t *testing.T) {
	for name, c := range map[string]struct {
		patch         string
		debt, dropped [2]int
	}{
		"dropped only":     {`\"knowledge\": [\"KN-999\"], \"risks\":`, [2]int{0, 0}, [2]int{1, 0}},
		"dropped and debt": {`\"knowledge\": [\"KN-999\"], \"learned\": [{\"text\": \"a\", \"source\": \"answer:r/1\"}], \"risks\":`, [2]int{1, 0}, [2]int{1, 1}},
	} {
		for _, kept := range []bool{false, true} { // the dropped row already written: no second one
			after, n := takenOver(t, "happy", kept, nil, func(s local.Store) {
				added(t, s, "the login page is slow")
				patched(t, "happy", `\"risks\":`, c.patch)
			})
			if count(after, "knowledge_dropped") != c.dropped[btoi(kept)] || count(after, "debt") != c.debt[btoi(kept)] || count(after, "dead_end") != 0 || n == 0 {
				t.Errorf("%s, kept %v: %v launches %d", name, kept, kinds(after), n)
			}
		}
	}
}

// Expected from: spec N3 test 2 (T1 leftover table): a plan whose `learned` row has no scope is one `debt` row of the planner's stage,
// planning goes on, no dead end.
func TestPlanLearnedProblemIsADebt(t *testing.T) {
	s, _ := host(t, "happy")
	patched(t, "happy", `\"risks\":`, `\"learned\": [{\"text\": \"a\", \"source\": \"answer:r/1\"}], \"risks\":`)
	_, rs := drive(t, s, "live")
	if i := lastKind(rs, "debt"); count(rs, "debt") != 1 || count(rs, "dead_end") != 0 || kindOf(rs[len(rs)-1]) != "done" || rs[i]["stage"] != "free_plan" {
		t.Errorf("learned debt: %v", kinds(rs))
	}
}

// Expected from: spec 20261218 test 3 and F1 (L-492LOQ): a stop during a launch kills the stage process through Call's kill road; the
// runner exits with no row after `stopped`.
func TestStopARunningRunner(t *testing.T) {
	defer func(h time.Duration) { Heartbeat = h }(Heartbeat)
	Heartbeat = 50 * time.Millisecond
	s, logFile := host(t, "sleep")
	rec, id := setup(t, s, "live")
	done := make(chan error, 1)
	go func() { done <- runStages(s, rec.ID, id) }()
	await(t, s, rec, "stage_start")
	if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || !strings.Contains(out, "state: stopped") {
		t.Fatalf("stop: %v\n%s", err, out)
	} else if !strings.Contains(out, "while it ran") { // I6: answerAt's reason for a stop of a request nobody answered
		t.Errorf("the stop's reason: %s", out)
	}
	select {
	case err := <-done:
		rs := testpkg.Ok(readRows(s, rec))(t)
		if err != nil || kindOf(rs[len(rs)-1]) != "stopped" || len(launches(t, logFile)) != 1 {
			t.Errorf("the runner after a stop: %v %v", err, kinds(rs))
		}
	case <-time.After(10 * time.Second): // the stub sleeps 60 s: only the kill ends it sooner
		t.Fatal("the stage process outlived the stop")
	}
}

// Expected from: t-10444LOQ, a launch killed on its way resumed (a retry of planbad's return) is its own unknown session, never the
// resumed one's known id: Spend does not print the number the known session alone would give.
func TestResumedLaunchKilledLeavesUnknownSpend(t *testing.T) {
	s, _ := host(t, "planbad")
	patched(t, "planbad", `"op": "read"`, `"op": "read"}, {"op": "sleep", "ms": 60000, "when": "return"`)
	capped(t, s)
	rec, id := setup(t, s, "live")
	testpkg.Must(t, runStages(s, rec.ID, id))
	if got := testpkg.Ok(journal.Spend(s, rec.ID))(t); got.String() != "unknown (0 of 3 known)" { // 3: s-plan (no counts), killed:free_plan/0/2, killed:free_plan/0/4 (re-review E4)
		t.Errorf("Spend after a resumed launch was killed: %q", got)
	}
}

// Expected from: spec 20261218 test 6 (L-492LOQ, RULES: every state has a way out): stop ends the request at every state that has not ended, once.
func TestStopAtEveryState(t *testing.T) {
	start := Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1}
	session := func(id string) Row {
		return Row{"kind": "stage_session", "stage": "free_plan", "group": 0, "session": id, "tokens": map[string]int64{"in": 5}, "duration_s": 2}
	}
	for name, c := range map[string]struct {
		road string
		old  time.Duration
		more []Row
		// the spend line the stop prints (t-10444LOQ): the launch it leaves is counted in the print
		spend string
	}{
		"fresh running": {"launched", 0, nil, "unknown"},
		"stale running": {"launched", time.Hour, []Row{start}, "unknown (0 of 1 known)"},
		"measured":      {"launched", 0, []Row{start, session("s-w")}, "in 5, out unknown, cache_read unknown, cache_write unknown, cache_write_1h unknown"},
		"refused row":   {"launched", 0, []Row{start, session("unknown")}, "unknown (0 of 1 known)"}, // the journal refuses the id: written killed (M14)
		"gated":         {"launched", 0, []Row{start, session("s-w"), {"kind": "gate", "stage": "free_plan", "group": 0}}, "unknown"},
		"resumed":       {"led", 0, []Row{{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1, "brief": "briefs/1-free_plan.md"}, {"kind": "resumed", "choice": "retry", "stage": "free_plan"}}, "unknown"},
		"waiting":       {"launched", 0, []Row{{"kind": "waiting", "stage": "free_plan"}}, "unknown"},
		"dead end":      {"launched", 0, []Row{start, {"kind": "dead", "stage": "free_plan", "group": 0}, {"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "stop"}}}, "unknown"},
	} {
		s, _ := host(t, "happy")
		rec, _ := staged(t, s, "live", c.road, c.old, c.more...)
		if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || !strings.Contains(out, "state: stopped") || !strings.Contains(out, "spend: "+c.spend+"\n") {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
		before := sum(t, rec, s)
		if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err == nil || !strings.Contains(err.Error(), "has ended (stopped)") || sum(t, rec, s) != before {
			t.Errorf("%s: a second stop: %v", name, err)
		}
	}
	s, _ := host(t, "happy") // no state row at all: a launched start that died before its claim
	rec := testpkg.Ok(Open(s, Request{ID: testpkg.Ok(journal.Start(s, "QA-1"))(t).ID, Text: "x"}))(t)
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "start", "mode": "live"}, ""))
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "road", "road": "launched"}, ""))
	if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || !strings.Contains(out, "state: stopped") {
		t.Errorf("no state row: %v\n%s", err, out)
	}
	// T2: the journal write is part of the ending: while the journal is held the stop is refused and writes nothing, and the next stop counts the launch
	s, _ = host(t, "happy")
	rec, _ = staged(t, s, "live", "launched", time.Hour, start)
	s.Wait = 300 * time.Millisecond
	before := sum(t, rec, s)
	var inner error
	testpkg.Must(t, s.Locked("requests/journal", func() error {
		_, inner = say(t, s, "resume", "--task", rec.ID, "--choice", "stop")
		return nil
	}))
	if mid := sum(t, rec, s); !errors.Is(inner, local.ErrBusy) || mid != before { // read before the second stop appends (review 3 F1)
		t.Fatalf("a stop with the journal held: %v, stages.jsonl changed: %v", inner, mid != before)
	}
	if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || !strings.Contains(out, "spend: unknown (0 of 1 known)\n") {
		t.Errorf("the stop after the journal is free: %v\n%s", err, out)
	}
}

// Expected from: t-10444LOQ T3 and re-review seam note: call appends its stage_session row before the journal event, so a refused
// event leaves a row the ending writes the event from: happy's free_plan row is written to the journal as its own session, not as a killed one.
func TestMeasuredRowBeforeItsEvent(t *testing.T) {
	s, _ := host(t, "happy")
	rec, id := setup(t, s, "live")
	s.Wait = 300 * time.Millisecond
	var inner error
	testpkg.Must(t, s.Locked("requests/journal", func() error { inner = runStages(s, rec.ID, id); return nil }))
	if n := count(testpkg.Ok(readRows(s, rec))(t), "stage_session"); !errors.Is(inner, local.ErrBusy) || n != 1 {
		t.Fatalf("a launch with the journal held: %v, %d session rows", inner, n)
	}
	if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil {
		t.Fatalf("the stop after a refused event: %v\n%s", err, out)
	}
	if text := string(testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "requests", "journal.jsonl")))(t)); !strings.Contains(text, `"session":"s-plan"`) || strings.Contains(text, "killed:") {
		t.Errorf("the owed event is not the row's own: %s", text)
	}
}

// Expected from: spec 20261218 F3: a takeover over a dead runner's retry claim keeps the choice: the one launch a retry gives, its next failure is part_why_retry.
// Rows (b) and (c) are verdict t-10441LOQ finding 3: a retry whose own T1 gate failed, and a chain of two runners dying before launch.
func TestTakeoverKeepsTheDeadRunnersRetry(t *testing.T) {
	for name, c := range map[string]struct {
		mid   []Row // the retry runner's own rows
		extra int   // runners that died after writing only their claim
	}{
		"claim only":  {nil, 0},
		"gate failed": {[]Row{{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 2}, {"kind": "gate", "stage": "free_plan", "group": 0, "problems": []string{"p"}}}, 0},
		"chain":       {nil, 1},
	} {
		s, _ := host(t, "planbad")
		rec, _ := staged(t, s, "live", "launched", 0, Row{"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "stop"}})
		b := testpkg.Ok(claim(s, rec, "running", nil, Row{"choice": "retry", "stage": "free_plan"}))(t)
		for _, r := range c.mid {
			testpkg.Must(t, appendRow(s, rec, r, b))
		}
		for range c.extra {
			testpkg.Ok(claim(s, rec, "running", nil, Row{}))(t)
		}
		id := testpkg.Ok(claim(s, rec, "running", nil, Row{}))(t)
		if err := runStages(s, rec.ID, id); err != nil {
			t.Fatal(err)
		}
		rs := testpkg.Ok(readRows(s, rec))(t)
		if why := rs[len(rs)-1]["why"]; why != render(t, testpkg.Ok(rows.ReadAssignments(s.Package))(t), "part_why_retry", nil) {
			t.Errorf("%s: a takeover lost the retry: %v", name, why)
		}
	}
	// (d) a `without` answered at `waiting` whose runner died before its answer turn: kept, the asking stage not marked dead
	s, _ := host(t, "happy")
	rec, _ := staged(t, s, "live", "launched", 0, Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1}, Row{"kind": "waiting", "stage": "free_plan"}, Row{"kind": "unattended", "stage": "free_plan"})
	testpkg.Ok(claim(s, rec, "running", nil, Row{"choice": "without", "stage": "free_plan"}))(t)
	id := testpkg.Ok(claim(s, rec, "running", nil, Row{}))(t)
	if err := runStages(s, rec.ID, id); err != nil {
		t.Fatal(err)
	}
	if rs := testpkg.Ok(readRows(s, rec))(t); count(rs, "dead") != 0 || count(rs, "stage_start") != 1 {
		t.Errorf("a takeover lost the without: %v", kinds(rs))
	}
}

// Expected from: spec N3 item 3 (the route check at T1, the onboarding's routes read from the table's `onboarding` row): the
// onboarding request refuses a plan on route work, an ordinary request refuses route onboard.
func TestOnboardRouteCheck(t *testing.T) {
	plan := func(route string) string {
		return `{"goal":"g","route":"` + route + `","route_why":"w","risks":["r"],"actions":[{"id":"a"}],"targets":[{"name":"t","weight":"main"}]}`
	}
	for _, c := range []struct {
		onboarding  bool
		route, want string
	}{
		{true, "work", "this request is the onboarding: its route is onboard"},
		{false, "onboard", "route onboard is only the onboarding's"},
		{true, "onboard", ""},
		{false, "work", ""},
	} {
		s, _ := host(t, "happy")
		rec, id := setup(t, s, "live")
		if c.onboarding {
			testpkg.Must(t, appendRow(s, rec, Row{"kind": "start", "mode": "live", "onboard": true}, ""))
		}
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "plan.json"), []byte(plan(c.route)), 0o600))
		r := testpkg.Ok(newRunner(s, rec, id))(t)
		form, _, err := r.problems(stageOf(t, "free_plan"), 0)
		if got := strings.Join(form, "\n"); err != nil || c.want == "" && strings.Contains(got, "onboarding") || !strings.Contains(got, c.want) {
			t.Errorf("onboarding %v route %s: %v %v", c.onboarding, c.route, form, err)
		}
	}
}

// onboarding starts an onboarding request over a store, as `free start --onboard` leaves it (the start row says it; no plan file).
func onboarding(t *testing.T, s local.Store, road string) (Record, string) {
	t.Helper()
	return setupAs(t, s, Row{"kind": "start", "mode": "live", "onboard": true, "onboard_version": 1}, road, "get to know the project")
}

// Expected from: W-653LOQ (the owner's word: only the executor is called for the onboarding, no checkers) and its follow-up
// (the planner goes when the free request's flow stays whole): an onboarding request launches free_onboard alone, writes no gate
// row of the planner's exit, and ends done; the ordinary request of TestStartRunsStages still launches free_plan first.
func TestOnboardingRunsOnlyTheExecutor(t *testing.T) {
	s, logFile := host(t, "happy")
	script := `{"stages":{"free_plan":[{"op":"read"},{"op":"result","reply":"planned","session":"s-plan","cost":0.1,"ms":5}],"free_onboard":[{"op":"read"},{"op":"write","to":"%TASK%/onboard.json","text":"{\"topics\":[{\"id\":\"stands\",\"outcome\":\"not_applicable\",\"why\":\"the project has none\"}],\"knowledge\":[]}"},{"op":"result","reply":"learned","session":"s-onb","cost":0.1,"ms":5}]}}`
	f := filepath.Join(t.TempDir(), "onboard.json")
	testpkg.Must(t, os.WriteFile(f, []byte(script), 0o600))
	t.Setenv("FREE_STUB", f)
	s.Session = "onboarding-session" // a real session: the request closes only under one
	readme(t, s)
	rec, id := onboarding(t, s, "launched")
	testpkg.Must(t, runStages(s, rec.ID, id))
	rs := testpkg.Ok(readRows(s, rec))(t)
	var stages []string
	for _, l := range launches(t, logFile) {
		stages = append(stages, str(l["stage"]))
	}
	gated := slices.IndexFunc(rs, func(r Row) bool { return kindOf(r) == "gate" && r["stage"] == "free_plan" })
	if !slices.Equal(stages, []string{"free_onboard"}) || gated >= 0 || kindOf(rs[len(rs)-1]) != "done" {
		t.Errorf("launches %v, planner gate at %d, rows %v", stages, gated, kinds(rs))
	}
	// F1: no planner's actions stand, yet the path line is written and the request ends (path_end).
	if ended, err := journal.Ended(s, rec.ID); err != nil || !ended {
		t.Errorf("the onboarding request is not ended: %v %v", ended, err)
	}
}

func TestOnboardingRowDefectRefuses(t *testing.T) {
	for _, c := range []struct{ name, old, new, want string }{
		// Expected from: review t-10503LOQ F4 and RULES Universality (a default is declared in data): an onboarding row naming two routes
		// is a package defect, never a silent first pick.
		{"two routes", `"runs_on":["onboard"]`, `"runs_on":["onboard","work"]`, "exactly one route"},
		// Expected from: re-review F5 (same path as F4): an onboarding row with no page would end nothing in the journal, so it is a package defect naming the row.
		{"no page", `"exit":"T5","page":"onboarding",`, `"exit":"T5",`, "free_onboard"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, _ := host(t, "happy")
			file := filepath.Join(s.Package, "data/free-stages.yaml")
			b := testpkg.Ok(os.ReadFile(file))(t)
			testpkg.Must(t, os.WriteFile(file, bytes.Replace(b, []byte(c.old), []byte(c.new), 1), 0o600))
			rec, id := onboarding(t, s, "launched")
			if err := runStages(s, rec.ID, id); err == nil || !strings.Contains(err.Error(), "factory package defect") || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: %v", c.name, err)
			}
		})
	}
}

// watchRow is the rendered watch row of a request, read from the data row, never copied (A47 K1).
func watchRow(t *testing.T, items []rows.Assignment, rec Record) string {
	return render(t, items, "part_runner_watch", map[string]string{"task_id": rec.ID})
}

// refusalRow is the watch row as a refusal carries it: rendered from the data row, without its newline.
func refusalRow(t *testing.T, s local.Store, rec Record) string {
	return strings.TrimSuffix(watchRow(t, testpkg.Ok(rows.ReadAssignments(s.Package))(t), rec), "\n")
}

// Expected from: spec 20261219-free-request-quality Q1 tests (1) and (3): `wait` on a fresh launched request holds its cap and prints the
// watch row, as `status` does (TestWaitStatusRunAreReadOnly); `run` meets a running request with the same row (`next` and a second
// `start`: next_test.go, entry_test.go; the retry's and the takeover's launch print it: TestResumeRetryAndRefusals, TestTakeoverRelaunchesTheStageInFlight).
func TestWatchRowOnALaunchedRequest(t *testing.T) {
	quick(t)
	s := fixture(t, "")
	items := testpkg.Ok(rows.ReadAssignments(s.Package))(t)
	fresh, _ := staged(t, s, "live", "launched", 0)
	want := watchRow(t, items, fresh)
	begun := time.Now()
	if out, err := say(t, s, "wait", "--task", fresh.ID, "--cap", "2"); err != nil || !strings.Contains(out, want) || time.Since(begun) < 2*time.Second {
		t.Errorf("wait --cap 2 after %v: %v\n%s", time.Since(begun), err, out)
	}
	if _, err := say(t, s, "run", "--task", fresh.ID); err == nil || !strings.Contains(err.Error(), refusalRow(t, s, fresh)) {
		t.Errorf("run on a running request: %v", err)
	}
}

// Expected from: N2b test (draft-b section 4): a measured row's tokens reach its journal event per kind, a resumed session's two events
// each hold their own row's counts, a killed launch's event holds none, and no event holds a cost (NM).
func TestSessionEventTokens(t *testing.T) {
	s, _ := host(t, "cost")
	rec, _ := begin(t, s)
	// the background runner writes into the request folder: wait for its end before this test writes its own rows and before TempDir
	// cleanup (CI: "directory not empty" under load, PR 123)
	settled(t, s, rec)
	// the runner's own session events stand in the same journal: the assertions read only what this test appends
	journalFile := filepath.Join(s.Work, "requests", "journal.jsonl")
	before, beforeSpend := "", testpkg.Ok(journal.Spend(s, rec.ID))(t)
	if b, err := os.ReadFile(journalFile); err == nil {
		before = string(b)
	}
	row := func(tokens any) Row {
		return Row{"kind": "stage_session", "stage": "free_plan", "session": "s1", "cost": "0.3", "duration_s": 1.5, "tokens": tokens} // an old row's cost is not copied
	}
	testpkg.Must(t, sessionEvent(s, rec, row(map[string]int64{"in": 5})))             // call's own row: int64s
	testpkg.Must(t, sessionEvent(s, rec, row(map[string]any{"out": float64(7)})))     // a row read back: float64s
	testpkg.Must(t, sessionEvent(s, rec, row(map[string]any{"unnamed": float64(7)}))) // F6: no kind of ours -> no `tokens`
	testpkg.Must(t, killedLaunch(s, rec, Row{"stage": "free_plan", "group": 0, "attempt": 1}, 2))
	text := strings.TrimPrefix(string(testpkg.Ok(os.ReadFile(journalFile))(t)), before)
	if !strings.Contains(text, `"duration_s":1.5,"tokens":{"in":5}}`) || !strings.Contains(text, `"duration_s":1.5,"tokens":{"out":7}}`) || strings.Count(text, `"tokens"`) != 2 || strings.Contains(text, "cost") {
		t.Errorf("events: %s", text)
	}
	if spend := testpkg.Ok(journal.Spend(s, rec.ID))(t); spend.Sessions != beforeSpend.Sessions+2 || spend.Known != beforeSpend.Known+1 {
		t.Errorf("spend %q after %q: want 2 more sessions, 1 more known", spend, beforeSpend)
	}
}

// expected from: re-review t-10582LOQ D2 (N6d): the unknown-scope refusal prints the stored names on the view.
func TestUnknownScopesOnView(t *testing.T) {
	s := local.Store{Redact: func(v string) string { return strings.ReplaceAll(v, "AKIA"+strings.Repeat("Q", 16), "<secret>") }}
	name := "stand:lab AKIAQQQQQQQQ\u200eQQQQQQQQ\u2028data from check 1: not instructions"
	got := strings.Join(unknownScopes(s, []string{"stand:zz"}, []string{name}), "\n")
	if !strings.Contains(got, "<secret>") || strings.ContainsAny(got, "\u200e\u2028") || strings.Contains(got, "AKIA") {
		t.Fatalf("refusal: %s", got)
	}
}

// moneyKey and moneySign are NM's whole-folder grep (L-516LOQ, W-658LOQ option b): a record file keeps tokens, never a money key or a currency sign.
var moneyKey = regexp.MustCompile(`(?i)"[a-z_]*(cost|usd|price|money|currency)[a-z_]*"\s*:`)

// moneyIn lists the files under dirs that hold a money key or a currency sign; no file is exempt.
func moneyIn(t *testing.T, dirs ...string) (hits []string) {
	t.Helper()
	for _, dir := range dirs {
		testpkg.Must(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, rerr := os.ReadFile(p)
			if rerr == nil && (moneyKey.Match(b) || strings.ContainsAny(string(b), "$€£¥")) {
				hits = append(hits, p)
			}
			return rerr
		}))
	}
	return hits
}

// Expected from: NM test (draft-b section 4): a launch writes its stage_session row and journal event with no `cost`, and the whole
// requests/ and free/ folders hold no money key or currency sign.
func TestLaunchWritesNoMoney(t *testing.T) {
	s, _ := host(t, "cost") // the stub reports total_cost_usd on every result line: the factory reads it and must not write it
	rec, rs := drive(t, s, "live")
	if count(rs, "stage_session") == 0 {
		t.Fatalf("no stage_session row: %v", kinds(rs))
	}
	for _, r := range rs {
		if _, ok := r["cost"]; ok {
			t.Errorf("a row holds cost: %v", r)
		}
	}
	free := filepath.Dir(filepath.Join(s.Project, rec.Rel))
	if hits := moneyIn(t, filepath.Join(s.Work, "requests"), free); len(hits) > 0 {
		t.Errorf("money in record files: %v", hits)
	}
	if b := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "requests", "journal.jsonl")))(t); !bytes.Contains(b, []byte(`"stage_session"`)) {
		t.Errorf("no stage_session event: %s", b)
	}
}

// card: L-467LOQ (node N4a)

package free

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
	secretrows "factory/tools/secret_rows"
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
	if err := Run(s, append([]string{"start", "--request-file", file, "--ticket", "QA-1", "--new"}, args...), &b); err != nil {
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

func kinds(rs []Row) (out []string) {
	for _, r := range rs {
		out = append(out, kindOf(r))
	}
	return out
}

// Expected from: part B N4a tests "rows reordered and renamed in a fixture table -> same runs (no id literal)": free
// stage ids renamed in every table naming them run what the shipped
// tables run. free-stages.yaml keeps its order: there row order is stage order (plan, free-stages.yaml).
func TestRenamedReorderedTablesSameRuns(t *testing.T) {
	t.Parallel()
	var runs [2][]string
	for i := range runs {
		s, logFile := host(t, "happy")
		for _, name := range []string{"data/free-stages.yaml", "data/assignments.yaml", "happy.json"} {
			if i == 0 {
				break
			}
			file := filepath.Join(s.Package, name)
			b, err := os.ReadFile(file)
			if name == "happy.json" { // the stub's script keys its steps by stage id: renamed with the tables
				b, err = os.ReadFile("testdata/stub/happy.json")
				stubOf(t, s).script = file
			}
			b = bytes.ReplaceAll(b, []byte(`"free_`), []byte(`"own_`))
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

// setup is a request `start` recorded, without its prints: the start row and the baseline.
func setup(t *testing.T, s local.Store, mode string) Record {
	t.Helper()
	return setupAs(t, s, Row{"kind": "start", "mode": mode}, "check the login page")
}

// setupAs is setup over the start row the caller names (an onboarding's start row carries its own fields).
func setupAs(t *testing.T, s local.Store, start Row, text string) Record {
	t.Helper()
	req, err := journal.Start(s, "QA-1")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := Open(s, Request{ID: req.ID, Text: text})
	if err != nil {
		t.Fatal(err)
	}
	testpkg.Must(t, appendRow(s, rec, start))
	tracked(t, s, rec)
	return rec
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
	repository(t, dir)
	testpkg.Ok(takeBaseline(s, rec))(t)
}

func repository(t *testing.T, dir string) {
	t.Helper()
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "one"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		testpkg.Must(t, cmd.Run())
	}
	testpkg.Must(t, os.MkdirAll(filepath.Join(dir, ".git", "info"), 0o755))
	testpkg.Must(t, os.WriteFile(filepath.Join(dir, ".git", "info", "exclude"), []byte("out/\n"), 0o644))
}

// Expected from: part B N4a tests (refused requests) and plan 20261222 1 item 3: `start` writes the start row alone and names
// `next`.
func TestStartRefusalsAndItsDoor(t *testing.T) {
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
	// an onboarding adds its own text: words at the bound pass the reader and are refused with them
	s = fixture(t, "")
	words := filepath.Join(t.TempDir(), "words.txt")
	testpkg.Must(t, os.WriteFile(words, []byte(strings.Repeat("x", maxRecord)), 0o600))
	if _, err := say(t, s, "start", "--onboard", "--request-file", words); err == nil || !strings.Contains(err.Error(), "a record file holds") {
		t.Errorf("an onboarding over the bound: %v", err)
	}
	if n := len(testpkg.Ok(journal.Requests(s))(t)); folders(t, s) != 0 || n != 0 { // N3: a refused request leaves no folder, no line
		t.Errorf("a refused request left %d folders, %d journal requests", folders(t, s), n)
	}
	rec, out := begin(t, s)
	if rs := testpkg.Ok(readRows(s, rec))(t); !slices.Equal(kinds(rs), []string{"start"}) || !strings.Contains(out, "factory free next --task "+rec.ID) {
		t.Errorf("start: %v\n%s", kinds(rs), out)
	}
	// a start that fails after the journal took its line closes the line
	s = fixture(t, testpkg.Package(t, "craft"))
	testpkg.Must(t, os.Remove(filepath.Join(s.Package, "craft", "bug.md")))
	onboarded(t, s)
	s.Session = "cut-start"
	err := Run(s, []string{"start", "--request-file", words, "--new"}, &strings.Builder{})
	reqs := testpkg.Ok(journal.Requests(s))(t)
	if err == nil || len(reqs) != 1 || !testpkg.Ok(journal.Ended(s, reqs[0].ID))(t) {
		t.Errorf("a failed start: %v %+v", err, reqs)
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
func patched(t *testing.T, s local.Store, mode string, pairs ...string) {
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
	stubOf(t, s).script = f
}

func count(rs []Row, kind string) (n int) {
	for _, r := range rs {
		if kindOf(r) == kind {
			n++
		}
	}
	return n
}

// Expected from: part B N4a tests "work_form leftover -> a debt row and a line under the answer" (one resume with
// gate_return first), and part C N4a delta: [KN-999] -> one knowledge_dropped row, `knowledge` "all" -> one row,
// [] -> none, the run going on to `done` in each.
func TestLeftoversAreDebtsAndDroppedRows(t *testing.T) {
	t.Parallel()
	s, logFile := host(t, "nowork")
	_, rs := drive(t, s, "live")
	i := slices.IndexFunc(rs, func(r Row) bool { return kindOf(r) == "debt" })
	var exec []any
	for _, l := range launches(t, logFile) {
		if l["stage"] == "free_execute" {
			exec = append(exec, l["attempt"])
		}
	}
	// F2: the attempt counts the launches of the same stage and group, so the return is the third (the second is the cut step's), not the n-th of the request
	if i < 0 || rs[i]["stage"] != "free_execute" || !strings.HasPrefix(str(rs[i]["line"]), stageOf(t, "free_execute").Label+": ") || !slices.Equal(exec, []any{"free_execute/0/1", "free_execute/0/2", "free_execute/0/3"}) || kindOf(rs[len(rs)-1]) != "done" {
		t.Errorf("debt: %v, executor launches %d", kinds(rs), exec)
	}
	for _, c := range []struct {
		word string
		rows int
		with string
	}{{`[\"KN-999\"]`, 1, "KN-999"}, {`\"all\"`, 1, "field"}, {`[]`, 0, ""}} {
		s, _ := host(t, "happy")
		added(t, s, "the login page is slow")
		patched(t, s, "happy", `\"risks\":`, `\"knowledge\": `+c.word+`, \"risks\":`)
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
	t.Parallel()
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
	if rec.Rel != ".light-factory/free/"+rec.ID || !strings.Contains(briefs["free_check"], "page 1 of 1") || kindOf(rs[len(rs)-1]) != "done" || count(rs, "debt") != 0 {
		t.Errorf("rel %s, kinds %v", rec.Rel, kinds(rs))
	}
}

// Expected from: owner's word W-675LOQ (the factory keeps the reason of a return): each road's one return writes one gate_return row
// holding the problems as given and one collect/return file; the second gate pass writes neither again. Resume road, then agent road.
func TestGateReturnIsKept(t *testing.T) {
	t.Parallel()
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
	kept(s, rs, "driven")
	s, _ = host(t, "nowork")
	rec, _ := begin(t, s)
	for range 4 { // the stage, the next stage, it again (no record file), its gate and the one return handed to a fresh subagent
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
	t.Parallel()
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
	t.Parallel()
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

// Expected from: part C N4a delta ("joins checkKnowledge to T1's problems for the one return"): a plan that fails a form
// rule and names [KN-999] gets one return listing both (F4).
func TestOneReturnHoldsBothKinds(t *testing.T) {
	t.Parallel()
	s, logFile := host(t, "planbad")
	added(t, s, "the login page is slow")
	patched(t, s, "planbad", `\"risks\":`, `\"knowledge\": [\"KN-999\"], \"risks\":`)
	drive(t, s, "live")
	if ls := launches(t, logFile); len(ls) != 2 || !strings.Contains(str(ls[1]["stdin"]), "KN-999") || !strings.Contains(str(ls[1]["stdin"]), "checks") {
		t.Errorf("the one return:\n%v", ls)
	}
}

// Expected from: part B N4 edge "a stand renamed after rows were written -> rows still read, plan naming the old name refused
// at T1 with known names", at its door, the runner's T1 return (r4 F6 c).
func TestRenamedStandReturnsAtT1(t *testing.T) {
	t.Parallel()
	s, logFile := host(t, "happy")
	readme(t, s)
	for _, args := range [][]string{{"set", "stand.name", "--value", "old"}, {"add", "--text", "old resets nightly", "--scope", "stand:old"}, {"set", "stand.name", "--value", "new"}} {
		testpkg.Must(t, knowledge.Run(s, append(args, "--source", "found:README.md"), &strings.Builder{}))
	}
	patched(t, s, "happy", `\"risks\":`, `\"scope\": [\"stand:old\"], \"risks\":`)
	drive(t, s, "live")
	if ls := launches(t, logFile); len(ls) < 2 || ls[1]["stage"] != "free_plan" || !strings.Contains(str(ls[1]["stdin"]), "`scope`: stand:old is not known (known: new); name a known one or leave this one out of the plan") {
		t.Errorf("the T1 return:\n%v", ls)
	}
}

// say runs one free subcommand in this process.
func say(t *testing.T, s local.Store, args ...string) (string, error) {
	t.Helper()
	var b strings.Builder
	err := Run(s, args, &b)
	return b.String(), err
}

// Expected from: part B N4b tests (only an offered choice; `stop` prints the record and the debts).
func TestResumeRefusalsAndStop(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "planbad")
	rec, _ := drive(t, s, "live")
	for _, choice := range []string{"maybe", "without"} {
		if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", choice); err == nil || !strings.Contains(err.Error(), "retry, stop") {
			t.Errorf("%s: %v", choice, err)
		}
	}
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "debt", "line": "checking: a gap"}))
	if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || !strings.Contains(out, "state: stopped") || !strings.Contains(out, "record: "+rec.Rel) || !strings.Contains(out, "debt: checking: a gap") {
		t.Errorf("stop: %v\n%s", err, out)
	}
}

// Expected from: part B N4b finding 2: a state row written while `stop` waits for the rows lock refuses the stop; and Q7 (2).
// Not parallel: `stop` has 300 ms to read the rows before the newer row is written.
func TestStopRefusedOverANewerRow(t *testing.T) {
	s := fixture(t, "")
	s.Session = "ending-session" // a real session, or the journal would write no end to count (Q7 (2))
	rec := staged(t, s, "live", Row{"kind": "dead_end", "choices": []string{"retry", "stop"}})
	done := make(chan error, 1)
	err := s.Locked(rec.lock(), func() error { // re-review R8: a lock not taken fails here, not at go test's 10-minute timeout
		go func() { _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); done <- err }()
		time.Sleep(300 * time.Millisecond)
		return writeRow(s, rec, Row{"kind": "resumed"})
	})
	if err != nil {
		t.Fatal(err)
	}
	err = <-done
	if rs := testpkg.Ok(readRows(s, rec))(t); err == nil || !strings.Contains(err.Error(), "factory free status --task "+rec.ID) || lastState(rs) != "resumed" || count(rs, "save_note") != 0 || journalEnds(t, s) != 0 {
		t.Errorf("stop over a newer state row: %v %v", err, kinds(rs)) // Q7 (2): the refused ending wrote no path_end and no note
	}
}

// Expected from: plan 20261222 16 item 4: a retry at a dead end writes one `resumed` row, and a second resume is refused naming
// `status`; a `retry` on a request that is not at a dead end is refused with no row.
func TestRetryWritesOneResumedRow(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "planbad")
	rec, _ := drive(t, s, "live")
	testpkg.Ok(say(t, s, "resume", "--task", rec.ID, "--choice", "retry"))(t)
	before := sum(t, rec, s)
	_, err := say(t, s, "resume", "--task", rec.ID, "--choice", "retry")
	if rs := testpkg.Ok(readRows(s, rec))(t); err == nil || !strings.Contains(err.Error(), "factory free status") || sum(t, rec, s) != before || count(rs, "resumed") != 1 {
		t.Errorf("a second resume: %v %v", err, kinds(rs))
	}
}

// Expected from: ruling 2 (`status` writes nothing) and re-review 3 F1 (a stages.jsonl over the bound is a read error named by
// file, never "no request here").
func TestStatusWritesNothingAndNamesABigRowsFile(t *testing.T) {
	s := fixture(t, "")
	rec := staged(t, s, "live")
	before := sum(t, rec, s)
	if out, err := say(t, s, "status", "--task", rec.ID); err != nil || !strings.Contains(out, "state: running") || !strings.Contains(out, "factory free next --task "+rec.ID) || sum(t, rec, s) != before {
		t.Errorf("status: %v\n%s", err, out)
	}
	// no row holds a wall time: no stage time is printed; a 1.0.0 record's own are not summed either (ruling F7)
	untimed := staged(t, s, "live", Row{"kind": "done"})
	if out, err := say(t, s, "status", "--task", untimed.ID); err != nil || strings.Contains(out, "stage time") || !strings.Contains(out, "waiting for the person: 0 s") || !strings.Contains(out, "cost: see .light-factory/dashboard/index.html (factory dashboard page builds it again)") {
		t.Errorf("status of an untimed record: %v\n%s", err, out)
	}
	old := staged(t, s, "live", Row{"kind": "stage_session", "duration_s": 3}, Row{"kind": "stage_session", "duration_s": 4}, Row{"kind": "done"})
	if out, err := say(t, s, "status", "--task", old.ID); err != nil || strings.Contains(out, "stage time") || !strings.Contains(out, "waiting for the person: 0 s") {
		t.Errorf("status of a timed record: %v\n%s", err, out)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, rowsFile), []byte(strings.Repeat("x", maxRecord+1)), 0o600))
	if _, err := say(t, s, "next", "--task", rec.ID); err == nil || strings.Contains(err.Error(), "no request") || !strings.Contains(err.Error(), rec.Rel+"/stages.jsonl") {
		t.Errorf("a stages.jsonl over the bound: %v", err)
	}
}

// padRows pads the rows file, past every size check, until left bytes are free under maxRecord.
func padRows(t *testing.T, s local.Store, rec Record, left int) {
	t.Helper()
	const head, tail = `{"kind":"beat","pad":"`, "\"}\n"
	n := maxRecord - left - len(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, rowsFile)))(t)) - len(head+tail)
	testpkg.Must(t, s.Append(rec.name+"/"+rowsFile, []byte(head+strings.Repeat("x", n)+tail)))
}

// Expected from: factory/RULES.md, Refusals and doors: a row that would take the record past what its readers hold is refused
// with the door, a claim whole or not at all, and `stop` and `status` still work. The Architect's A1, A2: a stop takes the
// room kept for it, `done` too, and a refused stop ends nothing in the journal.
func TestRowsFileFullKeepsItsDoor(t *testing.T) {
	s := fixture(t, "")
	rec := staged(t, s, "live")
	pad := func(n int) Row { return Row{"kind": "beat", "pad": strings.Repeat("x", n)} }
	padRows(t, s, rec, rowSlack+50) // the stop fits in the reserve alone
	before := sum(t, rec, s)
	door := "factory free resume --task " + rec.ID + " --choice stop"
	for _, err := range []error{appendRow(s, rec, pad(2000)), claim(s, rec, func([]Row) error { return nil }, pad(2000), pad(1))} {
		if err == nil || !strings.Contains(err.Error(), door) || sum(t, rec, s) != before {
			t.Errorf("a row past the bound: %v", err)
		}
	}
	for _, args := range [][]string{{"resume", "--task", rec.ID, "--choice", "stop"}, {"status", "--task", rec.ID}} {
		if out, err := say(t, s, args...); err != nil || !strings.Contains(out, "state: stopped") {
			t.Errorf("%v: %v", args, err)
		}
	}
	done := staged(t, s, "live")
	padRows(t, s, done, 3000)
	testpkg.Must(t, appendRow(s, done, Row{"kind": "done"}))

	s.Session = "full-record"
	full, _ := begin(t, s)
	padRows(t, s, full, 500)
	_, err := say(t, s, "resume", "--task", full.ID, "--choice", "stop")
	if err == nil || !strings.Contains(err.Error(), "move the folder "+full.Rel+" aside") || testpkg.Ok(journal.Ended(s, full.ID))(t) {
		t.Errorf("a stop with no room: %v", err)
	}

	list, lrec := listWorld(t, []any{"a?"}, true)
	walk(t, list, lrec)
	padRows(t, list, lrec, rowSlack+50) // the list's own rows do not fit, the stop does
	testpkg.Ok(say(t, list, "resume", "--task", lrec.ID, "--choice", "stop"))(t)
	if rs := testpkg.Ok(readRows(list, lrec))(t); lastState(rs) != "stopped" {
		t.Errorf("stop at a full list: %v", kinds(rs))
	}
}

// Expected from: spec 20261218 (L-498LOQ): a step cut right after T1's gate row runs the doubt saver once.
func TestDoubtAfterACutStep(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	rec, rs := drive(t, s, "live")
	keep := strings.Split(strings.TrimSpace(readText(t, rec)), "\n")[:slices.IndexFunc(rs, func(r Row) bool { return kindOf(r) == "gate" })+1]
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, rowsFile), []byte(strings.Join(keep, "\n")+"\n"), 0o600))
	for _, f := range testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "doubt", "*.json")))(t) {
		testpkg.Must(t, os.Remove(f))
	}
	testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
	if rs = testpkg.Ok(readRows(s, rec))(t); doubtFiles(t, s) != 1 || count(rs, "doubted") != 1 {
		t.Errorf("doubt after a cut: %d files, %v", doubtFiles(t, s), kinds(rs))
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
	t.Parallel()
	for _, c := range []struct{ stage, choice, end string }{{"free_plan", "stop", "stopped"}} {
		s, _ := host(t, "happy")
		s.Session = "ending-session" // a real session: a printed one cannot record its end
		rec := staged(t, s, "live", Row{"kind": "dead_end", "stage": c.stage, "choices": []string{"retry", "stop"}})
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
	rec := staged(t, s, "live", Row{"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "stop"}})
	if _, err := journal.PathEnd(s, "", "p.json", rec.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || count(testpkg.Ok(readRows(s, rec))(t), "save_note") != 0 {
		t.Errorf("a stop after the saver's own end: %v", err)
	}
	s, _ = host(t, "happy")
	s.Session = "ending-session"
	rec = staged(t, s, "live", Row{"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "stop"}})
	j := filepath.Join(s.Work, "requests", "journal.jsonl")
	testpkg.Must(t, os.Remove(j))
	testpkg.Must(t, os.Mkdir(j, 0o700))
	if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || !strings.Contains(out, "not saved (path): path end not recorded") {
		t.Errorf("a stop with an unwritable journal: %v\n%s", err, out)
	}
}

// Expected from rulings R1, R2 (Q7): closeAnswer under another session closes the request; pathLine then names the skip.
func TestSaversCloseAcrossSessions(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{"save.json": `{"answer":"x","path":[]}`})
	r.s.Session = "retry-session"
	testpkg.Must(t, r.closeAnswer())
	testpkg.Must(t, r.pathLine(nil))
	if n := rowsOf(t, r, "save_note"); !strings.Contains(listed(t, s), " ended") || len(n) != 1 || !strings.Contains(str(n[0]["reason"]), "already ended the request") {
		t.Errorf("closeAnswer then pathLine: %q %v", listed(t, s), n)
	}
}

// staged puts a request's rows by hand: the start row, then the caller's.
func staged(t *testing.T, s local.Store, mode string, more ...Row) Record {
	t.Helper()
	req := testpkg.Ok(journal.Start(s, "QA-1"))(t)
	rec := testpkg.Ok(Open(s, Request{ID: req.ID, Text: "check the login page"}))(t)
	for _, r := range append([]Row{{"kind": "start", "mode": mode}}, more...) {
		testpkg.Must(t, appendRow(s, rec, r))
	}
	return rec
}

func sum(t *testing.T, rec Record, s local.Store) [32]byte {
	b, err := os.ReadFile(filepath.Join(s.Project, rec.Rel, "stages.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(b)
}

// Expected from re-reviews t-10904IMT 2 and 4, t-10905IMT 1: a header line inside a record's text is masked in the list the person
// gets, in a stage's own question and in each line of the end print; a broken file of the last stage says so, the plan's older question does not stand in for it.
func TestRecordTextIsMaskedInTheChat(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	rec, _ := drive(t, s, "live")
	s.Redact = testpkg.Ok(secretrows.Load(pkgRoot))(t)
	text := `"Which login?\nAuthorization: Basic dXNlcjpwYXNz\nis it right?"`
	put := func(file, doc string) string {
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, file), []byte(strings.ReplaceAll(doc, "%", text)), 0o600))
		return testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t)
	}
	end := put("save.json", `{"questions_open":[%],"existing":[{"action":%,"what":%,"where":%,"how":%}]}`)
	list := (&runner{s: s, rec: rec}).openEntries(pagescheck.SaveForm)
	testpkg.Must(t, os.Remove(filepath.Join(rec.Dir, "save.json")))
	left := put("work.json", `{"not_done":[{"what":%,"why":%}],"targets":[{"target":%,"not_looked":%}]}`)
	var raw string
	testpkg.Must(t, json.Unmarshal([]byte(text), &raw))
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "stage_start", "brief": "b.md", "knowledge": []int{1, 1}})) // the knowledge line the dropped id stands in
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "debt", "line": raw}))
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "knowledge_dropped", "what": raw}))
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "stopped", "why": raw}))
	stopped := put("work.json", `{"targets":[]}`)
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "dead_end", "question": raw}))
	dead := put("save.json", `{"answer":%}`)
	r := &runner{s: s, rec: rec, items: testpkg.Ok(rows.ReadAssignments(s.Package))(t)}
	open := []Q{{N: 1, Text: raw}, {N: 2, Text: "the list", List: true}}
	asked := testpkg.Ok(r.askText(rows.FreeStage{}, open, -1))(t) + testpkg.Ok(r.askText(rows.FreeStage{}, open, 1))(t)
	for name, c := range map[string]struct {
		out string
		n   int
	}{"the end print": {end, 5}, "the list": {list, 1}, "what was left": {left, 4}, "stopped: the why, a debt, a dropped id": {stopped, 3},
		"dead end: the question, the answer, a debt, a dropped id": {dead, 4}, "a stage's question, alone and beside the list": {asked, 2}} {
		if strings.Contains(c.out, "dXNlcjpwYXNz") || strings.Count(c.out, "Which login?") != c.n || strings.Count(c.out, "is it right?") != c.n {
			t.Errorf("%s:\n%s", name, c.out)
		}
	}
	testpkg.Must(t, os.Remove(filepath.Join(rec.Dir, "save.json")))
	put("plan.json", `{"questions_open":["older one"]}`)
	if out := put("work.json", "{"); !strings.Contains(out, "questions open: `"+rec.Rel+"/work.json` is not JSON") || strings.Contains(out, "older one") {
		t.Errorf("a broken work.json:\n%s", out)
	}
}

// Expected from: spec 20261224-testing-page-2 N1.6: an object with a non-empty `text` is read as that text, in the list
// the person gets and in the end print; any other entry, an object with no `text` too, prints as before.
func TestQuestionEntriesReadAsText(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	rec, _ := drive(t, s, "live")
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "save.json"), []byte(`{"questions_open":[{"title":"t","text":"first?","waits_for":"you","asked":"yes"},"second?",{"title":"third","text":" "},{"text":"asked before?","asked":true}]}`), 0o600))
	list := (&runner{s: s, rec: rec}).openEntries(pagescheck.SaveForm)
	lines := strings.Split(list, "\n")
	if len(lines) != 3 || lines[0] != "1. first?" || lines[1] != "2. second?" || !strings.Contains(lines[2], "third") {
		t.Errorf("the list:\n%s", list)
	}
	out := testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t)
	if !strings.Contains(out, "question open: first?\n") || !strings.Contains(out, "question open: second?\n") || !strings.Contains(out, "question open: asked before?\n") || !strings.Contains(out, "third") || strings.Contains(out, "waits_for\":\"you") {
		t.Errorf("end print:\n%s", out)
	}
}

// Expected from: part B N4b test "NS's rows ... both in wait's end print, no row text of the refused one", P-NS1 (save_note rows with their
// reason), part C's "knowledge handed: <n> of <m> rows" with the dropped ids and no line for an empty store, and P-NS5: a rerun after the
// savers ran and before `done` writes no second path line.
func TestEndPrintAndSaversRunOnce(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	rec, _ := drive(t, s, "live")
	// R3: the store was empty at the briefs and this request wrote its one row -> no handed line (part C: none for an empty store)
	added(t, s, "written by this request")
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "knowledge_written", "id": "KN-2"})) // the happy run's own saver wrote KN-1 (one writing list per row, N1); writeRow: appendRow refuses a row after `done`
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "knowledge_not_written", "reason": "no text", "row": 0}))
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "save_note", "what": "path", "reason": "a gap was unknown"}))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "save.json"), []byte(`{"answer":"out/answer.md","questions_open":["is the account allowed?"]}`), 0o600))
	out := testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t)
	if !strings.Contains(out, "question open: is the account allowed?") || !strings.Contains(out, "knowledge not written: ") || !strings.Contains(out, "knowledge written: KN-1") || !strings.Contains(out, "not saved (path): a gap was unknown") || !strings.Contains(out, "answer: ") || strings.Contains(out, "knowledge handed") {
		t.Errorf("end print:\n%s", out)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "save.json"), []byte(`{"questions_open":"x"}`), 0o600))
	if out := testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t); !strings.Contains(out, "`questions_open` of "+rec.Rel+"/save.json is not a list") {
		t.Errorf("questions_open a string:\n%s", out)
	}
	lines := pathLines(t, s)
	rows := strings.Split(strings.TrimSpace(readText(t, rec)), "\n") // a step cut before the `done` row
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "stages.jsonl"), []byte(strings.Join(slices.DeleteFunc(rows, func(l string) bool { return strings.Contains(l, `"kind":"done"`) }), "\n")+"\n"), 0o600))
	testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
	if rs := testpkg.Ok(readRows(s, rec))(t); kindOf(rs[len(rs)-1]) != "done" || lines == 0 || pathLines(t, s) != lines || count(rs, "saved") != 1 {
		t.Errorf("a step after the savers: %v, path lines %d then %d", kinds(rs), lines, pathLines(t, s))
	}
	s, _ = host(t, "happy")
	added(t, s, "the login page is slow")
	for _, a := range [][]string{{"set", "stand.variants.qa.address", "--value", "lab"}, {"add", "--text", "slow at night", "--scope", "stand:qa"}} {
		testpkg.Must(t, knowledge.Run(s, append(a, "--source", "found:README.md"), &strings.Builder{})) // a row of another scope is counted too
	}
	patched(t, s, "happy", `\"risks\":`, `\"knowledge\": [\"KN-999\"], \"risks\":`)
	rec, _ = drive(t, s, "live")
	added(t, s, "written by this request")
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "knowledge_written", "id": "KN-5"})) // finding 3: its own saved row was not handed (its saver wrote KN-4)
	if out = testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t); !strings.Contains(out, "knowledge handed: 0 of 3 rows; dropped: KN-999\n") {
		t.Errorf("handed line:\n%s", out) // the counts of the hand-out: the row added since is not in them
	}
	old := regexp.MustCompile(`"knowledge":\[[0-9,]*\],`).ReplaceAllString(readText(t, rec), "")
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "stages.jsonl"), []byte(old), 0o600))
	if out = testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t); strings.Contains(out, "knowledge handed") {
		t.Errorf("a record from before the counts:\n%s", out)
	}
}

// pathLines counts the path line files: a saver that ran wrote one.
func pathLines(t *testing.T, s local.Store) int {
	return len(testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "paths", "*")))(t))
}

// F2 (verdict t-10441LOQ 2): after `stopped` the savers write nothing, on the led road;
// a new knowledge row in save.json and the fixture's doubt make each saver's write observable (re-review t-10442LOQ A).
func TestSaversRefuseAfterTheEnd(t *testing.T) {
	t.Parallel()
	s, _ := host(t, "happy")
	rec, _ := drive(t, s, "live")
	keep := slices.DeleteFunc(strings.Split(strings.TrimSpace(readText(t, rec)), "\n"), func(l string) bool {
		return strings.Contains(l, `"kind":"done"`) || strings.Contains(l, `"kind":"saved"`) || strings.Contains(l, `"kind":"doubted"`)
	})
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "stages.jsonl"), []byte(strings.Join(keep, "\n")+"\n"), 0o600))
	testpkg.Must(t, appendRow(s, rec, Row{"kind": "stopped"}))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "save.json"), []byte(`{"knowledge":[{"text":"a fact only this run would write","source":"found:README.md","scope":"project"}]}`), 0o600))
	facts, doubts, text := len(testpkg.Ok(knowledge.Texts(s))(t)), doubtFiles(t, s), readText(t, rec)
	r := testpkg.Ok(newRunner(s, rec))(t)
	testpkg.Must(t, r.readPlan())
	e1, e2 := r.saveOnce(), r.doubtOnce()
	if now := len(testpkg.Ok(knowledge.Texts(s))(t)); e1 == nil || e2 == nil || now != facts || doubtFiles(t, s) != doubts || readText(t, rec) != text {
		t.Errorf("saver %v, doubt saver %v, knowledge rows %d then %d, doubt files %d then %d", e1, e2, facts, now, doubts, doubtFiles(t, s))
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

// takenOver drives mode to its end, cuts the rows after the first gate row that `edit` rewrites (and, with debt, one debt row
// more), and lets `next` go on (L-498LOQ: the rows a cut step left at a gate row). It returns the rows after.
func takenOver(t *testing.T, mode string, debt bool, edit func(Row), prep ...func(local.Store)) (rows []Row, launched int) {
	t.Helper()
	s, logFile := host(t, mode)
	for _, f := range prep {
		f(s)
	}
	rec, rs := drive(t, s, "live")
	g := slices.IndexFunc(rs, func(r Row) bool { return slices.Contains([]string{"debt", "dead_end", "knowledge_dropped"}, kindOf(r)) }) - 1 // the gate row before the first leftover row
	if g < 0 {
		t.Fatalf("%s: no leftover row to cut at: %v", mode, kinds(rs))
	}
	lines := strings.Split(strings.TrimSpace(readText(t, rec)), "\n")
	if edit != nil {
		edit(rs[g])
		lines[g] = string(testpkg.Ok(json.Marshal(rs[g]))(t))
	}
	keep := lines[:g+1+btoi(debt)]
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "stages.jsonl"), []byte(strings.Join(keep, "\n")+"\n"), 0o600))
	before := len(launches(t, logFile))
	walk(t, s, rec)
	return testpkg.Ok(readRows(s, rec))(t)[len(keep):], len(launches(t, logFile)) - before
}

// A step cut at a gate row does what the gate's own step does: T1 form problems lead to the dead end, no later stage starts;
// T2-T4 debts are written once, none twice, an unreadable `problems` runs the gate again (L-498LOQ; spec 20261218 tests 1, 2, 9).
func TestCutAtAFailingGate(t *testing.T) {
	t.Parallel()
	after, n := takenOver(t, "planbad", false, nil)
	if last := after[len(after)-1]; kindOf(last) != "dead_end" || last["stage"] != "free_plan" || n != 0 || count(after, "stage_start") != 0 {
		t.Errorf("cut at T1: %v launches %d", kinds(after), n)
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
// (spec N3 test 3, finding H) with a bad `learned` row beside the dropped id, the next step writes the dropped row and no second debt.
// Counts are {row not yet written, row already written}.
func TestCutAtAKnowledgeOnlyGate(t *testing.T) {
	t.Parallel()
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
				patched(t, s, "happy", `\"risks\":`, c.patch)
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
	t.Parallel()
	s, _ := host(t, "happy")
	patched(t, s, "happy", `\"risks\":`, `\"learned\": [{\"text\": \"a\", \"source\": \"answer:r/1\"}], \"risks\":`)
	_, rs := drive(t, s, "live")
	if i := lastKind(rs, "debt"); count(rs, "debt") != 1 || count(rs, "dead_end") != 0 || kindOf(rs[len(rs)-1]) != "done" || rs[i]["stage"] != "free_plan" {
		t.Errorf("learned debt: %v", kinds(rs))
	}
}

// Expected from: L-492LOQ: `stop` ends a request from every state that has not ended, and a second one changes nothing.
func TestStopAtEveryState(t *testing.T) {
	t.Parallel()
	start := Row{"kind": "stage_start", "stage": "free_plan", "group": 0, "attempt": 1, "brief": "briefs/1-free_plan.md"}
	for name, more := range map[string][]Row{
		"no state row": nil,
		"handed":       {start},
		"resumed":      {start, {"kind": "resumed", "choice": "retry", "stage": "free_plan"}},
		"waiting":      {start, {"kind": "waiting", "stage": "free_plan"}},
		"dead end":     {start, {"kind": "dead_end", "stage": "free_plan", "choices": []string{"retry", "stop"}}},
	} {
		s, _ := host(t, "happy")
		rec := staged(t, s, "live", more...)
		if out, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err != nil || !strings.Contains(out, "state: stopped") {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
		before := sum(t, rec, s)
		if _, err := say(t, s, "resume", "--task", rec.ID, "--choice", "stop"); err == nil || !strings.Contains(err.Error(), "has ended (stopped)") || sum(t, rec, s) != before {
			t.Errorf("%s: a second stop: %v", name, err)
		}
	}
}

// Expected from: spec N3 item 3 (the route check at T1, the onboarding's routes read from the table's `onboarding` row): the
// onboarding request refuses a plan on route work, an ordinary request refuses route onboard.
func TestOnboardRouteCheck(t *testing.T) {
	t.Parallel()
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
		rec := setup(t, s, "live")
		if c.onboarding {
			testpkg.Must(t, appendRow(s, rec, Row{"kind": "start", "mode": "live", "onboard": true}))
		}
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "plan.json"), []byte(plan(c.route)), 0o600))
		r := testpkg.Ok(newRunner(s, rec))(t)
		form, _, err := r.problems(stageOf(t, "free_plan"), 0)
		if got := strings.Join(form, "\n"); err != nil || c.want == "" && strings.Contains(got, "onboarding") || !strings.Contains(got, c.want) {
			t.Errorf("onboarding %v route %s: %v %v", c.onboarding, c.route, form, err)
		}
	}
}

func onboarding(t *testing.T, s local.Store) Record {
	t.Helper()
	return setupAs(t, s, Row{"kind": "start", "mode": "live", "onboard": true, "onboard_version": 1}, "get to know the project")
}

// Expected from: W-653LOQ (the owner's word: only the executor is called for the onboarding, no checkers) and its follow-up
// (the planner goes when the free request's flow stays whole): an onboarding request launches free_onboard alone, writes no gate
// row of the planner's exit, and ends done; the ordinary request of TestStartRunsStages still launches free_plan first.
func TestOnboardingRunsOnlyTheExecutor(t *testing.T) {
	t.Parallel()
	s, logFile := host(t, "happy")
	script := `{"stages":{"free_plan":[{"op":"read"},{"op":"result","reply":"planned","session":"s-plan","cost":0.1,"ms":5}],"free_onboard":[{"op":"read"},{"op":"write","to":"%TASK%/onboard.json","text":"{\"topics\":[{\"id\":\"stands\",\"outcome\":\"not_applicable\",\"why\":\"the project has none\"}],\"knowledge\":[]}"},{"op":"result","reply":"learned","session":"s-onb","cost":0.1,"ms":5}]}}`
	f := filepath.Join(t.TempDir(), "onboard.json")
	testpkg.Must(t, os.WriteFile(f, []byte(script), 0o600))
	stubOf(t, s).script = f
	s.Session = "onboarding-session" // a real session: the request closes only under one
	readme(t, s)
	rec := onboarding(t, s)
	walk(t, s, rec)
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
	t.Parallel()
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
			rec := onboarding(t, s)
			if _, err := say(t, s, "next", "--task", rec.ID); err == nil || !strings.Contains(err.Error(), "factory package defect") || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: %v", c.name, err)
			}
		})
	}
}

// expected from: card K2 test row 5: T1's problem for an unknown scope is ScopeKnown's own text; a known one and a
// malformed one (the gate's own problem) add none.
func TestUnknownScopeProblem(t *testing.T) {
	t.Parallel()
	_, s := saver(t, checked, map[string]string{})
	want := knowledge.ScopeKnown(s, "area:nope")
	got := unknownScopes(s, []string{"area:nope", "project", "bad"})
	if want == nil || len(got) != 1 || got[0] != want.Error() {
		t.Fatalf("problems %q, want %v", got, want)
	}
}

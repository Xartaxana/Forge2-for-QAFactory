// card: L-467LOQ (node N4a)

package free

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"factory/tools/local"
	"factory/tools/testpkg"
)

// Every stage of the stub subagent is this binary again, started by turn with this process's environment, and a race-built
// process sleeps 1 s at its exit unless GORACE says otherwise. Those sleeps were most of the package's race run (L-501LOQ:
// 595 s; the setting was lost with the stub's rewrite of 22.12.2026 and the run grew back to 171 s on CI, L-669CWD). It is
// set for the stages only: this process read its own GORACE before init ran. A caller's own atexit_sleep_ms is kept.
func init() {
	if !strings.Contains(os.Getenv("GORACE"), "atexit_sleep_ms") {
		testpkg.Must(testpkg.Panics, os.Setenv("GORACE", strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0")))
	}
}

// TestStagesSkipTheRaceExitSleep fails when the setting above is lost again: turn gives each stage this environment.
func TestStagesSkipTheRaceExitSleep(t *testing.T) {
	if got := os.Getenv("GORACE"); !strings.Contains(got, "atexit_sleep_ms") {
		t.Fatalf("GORACE is %q: under -race every stage of the stub subagent sleeps 1 s at its exit", got)
	}
}

// TestMain turns this test binary into the stub subagent (FREE_STUB=<script>): a script is {"stages": {<stage id>: [steps]}}
// of read, sleep, write, copy, result, run (only factory free ask) and env steps; each run is logged to FREE_STUB_LOG.
func TestMain(m *testing.M) {
	for _, f := range testpkg.Ok(filepath.Glob(filepath.Join(pkgRoot, "data", "hosts", "*.yaml")))(testpkg.Panics) { // a harness's own session variable is not the tests'
		testpkg.Must(testpkg.Panics, os.Unsetenv(regexp.MustCompile(`env:(\w+)`).FindStringSubmatch(string(testpkg.Ok(os.ReadFile(f))(testpkg.Panics)))[1]))
	}
	script := os.Getenv("FREE_STUB")
	if script == "" {
		testpkg.Must(testpkg.Panics, os.Unsetenv("FACTORY_MODE")) // the caller's mode is not the tests'
		os.Exit(m.Run())
	}
	os.Exit(harness(script))
}

type step struct {
	Op, From, To, Text, Reply, When string // When: "fresh", "answer" (its stdin holds part_answer) or "return" (gate_return) limits the step to that kind of run
	Argv                            []string
	Ms                              int
}

func harness(path string) int {
	raw := testpkg.Ok(os.ReadFile(path))(testpkg.Panics)
	stage, attempt := os.Getenv("FREE_STAGE"), os.Getenv("FREE_ATTEMPT")
	group := strings.Split(attempt, "/")[min(1, len(strings.Split(attempt, "/"))-1)]
	text := strings.NewReplacer("%GROUP%", group, "%DATA%", os.Getenv("FREE_DATA")).Replace(string(raw))
	var sc struct{ Stages map[string][]step }
	if json.Unmarshal([]byte(text), &sc) != nil {
		return 3
	}
	var in []byte
	task := ""
	for _, st := range sc.Stages[stage] {
		if st.When != "" && st.When != runMode(in) {
			continue
		}
		st.To, st.From, st.Text = strings.ReplaceAll(st.To, "%TASK%", task), strings.ReplaceAll(st.From, "%TASK%", task), strings.ReplaceAll(st.Text, "%TASK%", task)
		for i := range st.Argv { // %TASK% the record's folder, %ID% the request's id
			st.Argv[i] = strings.NewReplacer("%TASK%", task, "%ID%", filepath.Base(task)).Replace(st.Argv[i])
		}
		switch st.Op {
		case "read":
			in, task = readBrief(stage, attempt)
		case "sleep":
			time.Sleep(time.Duration(st.Ms) * time.Millisecond)
		case "write", "copy":
			b := []byte(st.Text)
			if st.Op == "copy" {
				b = testpkg.Ok(os.ReadFile(st.From))(testpkg.Panics)
			}
			testpkg.Must(testpkg.Panics, os.MkdirAll(filepath.Dir(st.To), 0o755))
			testpkg.Must(testpkg.Panics, os.WriteFile(st.To, b, 0o644))
		case "result": // the subagent's final message; `walk` gives a checker's to `said`
			fmt.Printf("{\"result\":%q}\n", st.Reply)
		case "env":
			env := os.Environ()
			slices.Sort(env)
			testpkg.Must(testpkg.Panics, os.WriteFile(st.To, []byte(strings.Join(env, "\n")), 0o644))
		case "run": // N4, M2: only `factory free ask ...`, through this binary's own Run; its answer is logged
			var err error
			if len(st.Argv) > 2 && slices.Equal(st.Argv[:2], []string{"factory", "free"}) && st.Argv[2] == "ask" {
				var s local.Store
				testpkg.Must(testpkg.Panics, json.Unmarshal([]byte(os.Getenv("FREE_STORE")), &s))
				err = Run(s, st.Argv[2:], io.Discard)
			} else {
				err = fmt.Errorf("only factory free ask can be run here, not %v", st.Argv)
			}
			logLine(fmt.Sprintf("run %v -> %v", st.Argv, err))
		}
	}
	return 0
}

// runMode is the kind of run a step's When names; a helper so harness stays under the function bound (re-review N2).
func runMode(in []byte) string {
	switch {
	case strings.Contains(string(in), "The person answered your question"):
		return "answer"
	case strings.Contains(string(in), "The gate after your stage found this"):
		return "return"
	}
	return "fresh"
}

// readBrief is the `read` step: the brief on stdin, the record folder it names, and one line of the run log.
func readBrief(stage, attempt string) (in []byte, task string) {
	in = testpkg.Ok(io.ReadAll(os.Stdin))(testpkg.Panics)
	task = regexp.MustCompile(`\.light-factory/free/[A-Za-z0-9_-]+`).FindString(string(in))                       // the brief names the record
	if dirs := testpkg.Ok(filepath.Glob(".light-factory/free/*"))(testpkg.Panics); task == "" && len(dirs) == 1 { // a return's text may not name it
		task = dirs[0]
	}
	line := testpkg.Ok(json.Marshal(map[string]any{"stage": stage, "attempt": attempt, "cwd": testpkg.Ok(os.Getwd())(testpkg.Panics), "stdin": string(in)}))(testpkg.Panics)
	logLine(string(line))
	return in, task
}

// logLine appends one line to the run log (FREE_STUB_LOG), the one writer of the `read` and `run` steps' lines.
func logLine(line string) {
	f := testpkg.Ok(os.OpenFile(os.Getenv("FREE_STUB_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600))(testpkg.Panics)
	testpkg.Ok(fmt.Fprintln(f, line))(testpkg.Panics)
	testpkg.Must(testpkg.Panics, f.Close())
}

// host is a store whose package is a copy of the shipped one, with the stub subagent's script testdata/stub/<mode>.json.
func host(t *testing.T, mode string) (s local.Store, logFile string) {
	t.Helper()
	s = fixture(t, t.TempDir())
	for _, dir := range []string{"data", "craft"} {
		err := filepath.WalkDir(filepath.Join(pkgRoot, dir), func(p string, d os.DirEntry, err error) error {
			rel := testpkg.Ok(filepath.Rel(pkgRoot, p))(t)
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(p)
			if err == nil {
				testpkg.Must(t, os.MkdirAll(filepath.Dir(filepath.Join(s.Package, rel)), 0o755))
				err = os.WriteFile(filepath.Join(s.Package, rel), b, 0o644)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	data := testpkg.Ok(filepath.Abs("testdata"))(t)
	logFile = filepath.Join(t.TempDir(), "runs.log")
	store := testpkg.Ok(json.Marshal(map[string]any{"Package": s.Package, "Project": s.Project, "Work": s.Work, "ApprovedDigest": s.ApprovedDigest}))(t)
	stubs.Store(s.Package, &stub{script: filepath.Join(data, "stub", mode+".json"), env: []string{"FREE_STUB_LOG=" + logFile, "FREE_DATA=" + filepath.ToSlash(data), "FREE_STORE=" + string(store)}})
	t.Cleanup(func() { stubs.Delete(s.Package) })
	return s, logFile
}

// stub is one world's stub subagent: its script, the variables its process gets and its last final message. It is kept per
// world and never in this process's environment, so the tests of the road run side by side (L-588NRG).
type stub struct {
	script, reply string
	env           []string
}

var stubs sync.Map // the store's package folder -> *stub

func stubOf(t *testing.T, s local.Store) *stub {
	t.Helper()
	v, ok := stubs.Load(s.Package)
	if !ok {
		t.Fatal("no stub subagent: the store is not host's")
	}
	return v.(*stub)
}

// turn is one turn of the road: `next`, then, when it handed a brief, the stage's work done by the stub subagent (the brief file
// on stdin, the stage's fields, the project root as cwd).
func turn(t *testing.T, s local.Store, rec Record) (string, error) {
	t.Helper()
	out, err := say(t, s, "next", "--task", rec.ID)
	rs := testpkg.Ok(readRows(s, rec))(t)
	if err != nil || !strings.Contains(out, "Brief: ") {
		return out, err
	}
	row := rs[lastKind(rs, "stage_start")]
	brief := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, str(row["brief"]))))(t)
	st := stubOf(t, s)
	cmd := exec.Command(os.Args[0])
	cmd.Dir, cmd.Stdin = s.Project, bytes.NewReader(brief)
	cmd.Env = append(append(os.Environ(), st.env...), "FREE_STUB="+st.script, fmt.Sprintf("FREE_ATTEMPT=%s/%d/%v", row["stage"], num(row, "group"), row["attempt"]), "FREE_STAGE="+str(row["stage"]))
	var noise bytes.Buffer // never the message: a coverage build's own exit complains there now and then (CI, 23.12.2026)
	cmd.Stderr = &noise
	said, err := cmd.Output()
	if err != nil {
		t.Fatalf("the agent's stage: %v %s%s", err, said, &noise)
	}
	var last struct{ Result string }
	lines := strings.Split(strings.TrimSpace(string(said)), "\n")
	if json.Unmarshal([]byte(lines[len(lines)-1]), &last) != nil {
		last.Result = "" // a stage with no result step says nothing
	}
	st.reply = last.Result
	return out, nil
}

var saidDoor = regexp.MustCompile(`--checker (\d+) --page (\d+)`)

// walk turns the request until `next` hands no more briefs (the end, a dead end or a question), giving each checker page its
// stub's reply; it returns the last print.
func walk(t *testing.T, s local.Store, rec Record) (out string) {
	t.Helper()
	for range 40 {
		out = testpkg.Ok(turn(t, s, rec))(t)
		if !strings.Contains(out, "Brief: ") {
			return out
		}
		if m := saidDoor.FindStringSubmatch(out); m != nil {
			k := testpkg.Ok(strconv.Atoi(m[1]))(t)
			p := testpkg.Ok(strconv.Atoi(m[2]))(t)
			testpkg.Must(t, reply(t, s, rec, k, p, stubOf(t, s).reply))
		}
	}
	t.Fatalf("the request did not stop: %s", out)
	return ""
}

// drive leads a new request of the mode until it stops.
func drive(t *testing.T, s local.Store, mode string) (Record, []Row) {
	t.Helper()
	rec := setup(t, s, mode)
	walk(t, s, rec)
	return rec, testpkg.Ok(readRows(s, rec))(t)
}

func reply(t *testing.T, s local.Store, rec Record, k, page int, text string) error {
	t.Helper()
	_, err := say(t, s, "said", "--task", rec.ID, "--checker", fmt.Sprint(k), "--page", fmt.Sprint(page), "--file", wordsFile(t, text))
	return err
}

// card: L-467LOQ (node N4a)

package free

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/local"
	"factory/tools/testpkg"
)

// The grant's two table readers are set by the executable (L-478LOQ); free's tests cannot import it, so these doubles
// stand for them, and cmd/factory's tests run the real ones over the shipped tables.
func init() {
	hostadapter.FreeTools = func(string) ([]string, error) { return []string{"read", "write", "exec", "web"}, nil }
	hostadapter.GrantText = func(string) (string, error) { return "(a) grant: the stages run with these tools: %(tools)s.\n", nil }
}

// Every stub launch and every spawned runner is this binary again: 595 s of the package's race run were their exit sleeps
// (L-501LOQ, measured: TestStartRunsStages 13.9 s -> under 1 s).
func init() {
	if !strings.Contains(os.Getenv("GORACE"), "atexit_sleep_ms") {
		testpkg.Must(testpkg.Panics, os.Setenv("GORACE", strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0")))
	}
}

// TestMain turns this test binary into the runner (FREE_AS_RUNNER, `free run ...`) or the stub host
// (FREE_STUB=<script>, any other call): a script is {"stages": {<stage id>: [steps]}} of read, sleep, write,
// copy, result, run (only factory free ask), env and exit steps; each launch is logged to FREE_STUB_LOG.
func TestMain(m *testing.M) {
	script := os.Getenv("FREE_STUB")
	switch {
	case script == "":
		os.Exit(m.Run())
	case slices.Contains(os.Args, "--version"):
		fmt.Println("v1")
		os.Exit(0)
	case len(os.Args) > 1 && os.Args[1] == "free" && os.Getenv("FREE_AS_RUNNER") != "":
		os.Exit(exit(Run(storeFromEnv(), os.Args[2:], os.Stdout)))
	case filepath.Base(filepath.Dir(testpkg.Ok(os.Getwd())(testpkg.Panics))) == "probe": // the test launch's folder
		os.Exit(hello())
	}
	os.Exit(harness(script))
}

// hello answers a test launch as FREE_HELLO says: with its input (the marker) and a session, "fail" with nothing,
// "hang" past the cap; each one is counted in <log>.hello.
func hello() int {
	in := testpkg.Ok(io.ReadAll(os.Stdin))(testpkg.Panics)
	counter("hello")
	switch os.Getenv("FREE_HELLO") {
	case "fail":
		return 1
	case "hang":
		time.Sleep(time.Minute)
	}
	fmt.Printf("{\"type\":\"result\",\"result\":%q,\"session_id\":\"h\"}\n", in)
	return 0
}

func exit(err error) int {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func storeFromEnv() (s local.Store) {
	testpkg.Must(testpkg.Panics, json.Unmarshal([]byte(os.Getenv("FREE_AS_RUNNER")), &s))
	return s
}

type step struct {
	Op, From, To, Text, Reply, Session, When string // When: "fresh", "answer" (its stdin holds part_answer) or "return" (resumed, no answer) limits the step to that kind of launch
	Argv                                     []string
	Ms, Times, After                         int
	Cost                                     float64
	Seq                                      []float64 // result: the cost of the n-th launch that names a Seq (counter file beside the log)
}

// counter is a counter file beside the log: each call returns its old value and adds one (die N times, cost sequence).
func counter(name string) int {
	file := os.Getenv("FREE_STUB_LOG") + "." + name
	n := 0
	if b, err := os.ReadFile(file); err == nil { // an absent file is the first call
		n = testpkg.Ok(strconv.Atoi(string(b)))(testpkg.Panics)
	} else if !os.IsNotExist(err) {
		testpkg.Must(testpkg.Panics, err)
	}
	testpkg.Must(testpkg.Panics, os.WriteFile(file, []byte(strconv.Itoa(n+1)), 0o644))
	return n
}

func harness(path string) int {
	raw := testpkg.Ok(os.ReadFile(path))(testpkg.Panics)
	stage, attempt := os.Getenv("FACTORY_STAGE"), os.Getenv("FACTORY_ATTEMPT")
	group := strings.Split(attempt, "/")[min(1, len(strings.Split(attempt, "/"))-1)]
	text := strings.NewReplacer("%GROUP%", group, "%DATA%", os.Getenv("FREE_DATA")).Replace(string(raw))
	var sc struct{ Stages map[string][]step }
	if json.Unmarshal([]byte(text), &sc) != nil {
		return 3
	}
	var in []byte
	task := ""
	for _, st := range sc.Stages[stage] {
		if st.When != "" && st.When != launchMode(in) {
			continue
		}
		st.To, st.From, st.Text = strings.ReplaceAll(st.To, "%TASK%", task), strings.ReplaceAll(st.From, "%TASK%", task), strings.ReplaceAll(st.Text, "%TASK%", task)
		for i := range st.Argv { // %TASK% the record's folder, %ID% the request's id
			st.Argv[i] = strings.NewReplacer("%TASK%", task, "%ID%", filepath.Base(task)).Replace(st.Argv[i])
		}
		switch st.Op {
		case "read":
			in, task = readBrief(stage, attempt)
		case "die": // no result line, exit 1, for the Times launches after the first After that reach this step
			if n := counter("die"); n >= st.After && n < st.After+st.Times {
				return 1
			}
		case "sleep":
			time.Sleep(time.Duration(st.Ms) * time.Millisecond)
		case "write", "copy":
			b := []byte(st.Text)
			if st.Op == "copy" {
				b = testpkg.Ok(os.ReadFile(st.From))(testpkg.Panics)
			}
			testpkg.Must(testpkg.Panics, os.MkdirAll(filepath.Dir(st.To), 0o755))
			testpkg.Must(testpkg.Panics, os.WriteFile(st.To, b, 0o644))
		case "result":
			if len(st.Seq) > 0 {
				st.Cost = st.Seq[min(counter("seq"), len(st.Seq)-1)]
			}
			fmt.Printf("{\"type\":\"result\",\"result\":%q,\"session_id\":%q,\"total_cost_usd\":%v}\n", st.Reply, st.Session, st.Cost)
		case "env":
			env := os.Environ()
			slices.Sort(env)
			testpkg.Must(testpkg.Panics, os.WriteFile(st.To, []byte(strings.Join(env, "\n")), 0o644))
		case "run": // N4, M2: only `factory free ask ...`, through this binary's own Run; its answer is logged
			var err error
			if len(st.Argv) > 2 && slices.Equal(st.Argv[:2], []string{"factory", "free"}) && st.Argv[2] == "ask" {
				err = Run(storeFromEnv(), st.Argv[2:], io.Discard)
			} else {
				err = fmt.Errorf("only factory free ask can be run here, not %v", st.Argv)
			}
			logLine(fmt.Sprintf("run %v -> %v", st.Argv, err))
		}
	}
	return 0
}

// launchMode is the kind of launch a step's When names: "answer" (its stdin holds part_answer), "return" (resumed with the
// gate's problems, not their words) or "fresh"; a helper so harness stays under the function bound (re-review N2).
func launchMode(in []byte) string {
	switch {
	case strings.Contains(string(in), "The person answered your question"):
		return "answer"
	case slices.Contains(os.Args, "--resume"):
		return "return"
	}
	return "fresh"
}

// readBrief is the `read` step: the launch's stdin, the record folder it names, and one line of the launch log.
func readBrief(stage, attempt string) (in []byte, task string) {
	in = testpkg.Ok(io.ReadAll(os.Stdin))(testpkg.Panics)
	task = regexp.MustCompile(`\.light-factory/free/[A-Za-z0-9_-]+`).FindString(string(in))                       // the brief names the record
	if dirs := testpkg.Ok(filepath.Glob(".light-factory/free/*"))(testpkg.Panics); task == "" && len(dirs) == 1 { // a return turn's text does not name it
		task = dirs[0]
	}
	line := testpkg.Ok(json.Marshal(map[string]any{"stage": stage, "attempt": attempt, "args": os.Args[1:], "cwd": testpkg.Ok(os.Getwd())(testpkg.Panics), "stdin": string(in)}))(testpkg.Panics)
	logLine(string(line))
	return in, task
}

// logLine appends one line to the launch log (FREE_STUB_LOG), the one writer of the `read` and `run` steps' lines.
func logLine(line string) {
	f := testpkg.Ok(os.OpenFile(os.Getenv("FREE_STUB_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600))(testpkg.Panics)
	testpkg.Ok(fmt.Fprintln(f, line))(testpkg.Panics)
	testpkg.Must(testpkg.Panics, f.Close())
}

// launchBinary, when set by a test, is the profile's launch binary in place of the stub.
var launchBinary string

// host is a store whose package is a copy of the shipped one plus a profile "stub" whose launch is this test
// binary, with a receipt and the person's grant for it: the one confirmed-launch fixture. The script
// is testdata/stub/<mode>.json.
func host(t *testing.T, mode string) (local.Store, string) { return hostOf(t, mode, true) }

// hostOf is host with or without the profile's resume_argv (F1: a profile that cannot resume).
func hostOf(t *testing.T, mode string, resume bool) (s local.Store, logFile string) {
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
	exe := os.Args[0]
	argv := exe
	if launchBinary != "" { // N1 launch site: a profile whose launch names a binary that is not there; its version check still runs
		argv = launchBinary
	}
	prof := map[string]any{"id": "stub", "origin": "shipped", "names": []string{"stub"}, "entry_place": "x", "session_source": "provided", "subagents": "yes",
		"launch": map[string]any{"status": "unknown: stub", "hello": "%(marker)s", "hello_wall_s": 5, "argv": []string{argv}, "resume_argv": []string{"--resume", "%(session)s"}, "version_argv": []string{exe, "--version"}, "env_drop": []string{"FREE_DROP"},
			"result": map[string]string{"type": "result", "reply": "result", "session": "session_id", "cost": "total_cost_usd", "usage": "unknown: stub"}, "tools_flag": "--tools",
			"tool_argv": map[string]any{"read": map[string]any{"argv": []string{"r"}, "says": "read"}, "write": map[string]any{"argv": []string{"w"}, "says": "write"}, "exec": map[string]any{"argv": []string{"x"}, "says": "exec"}, "web": map[string]any{"argv": []string{"b"}, "says": "web"}}}}
	if !resume {
		delete(prof["launch"].(map[string]any), "resume_argv")
	}
	profile := testpkg.Ok(json.Marshal(prof))(t)
	put := func(root, name string, data []byte) {
		testpkg.Must(t, os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755))
		if err := os.WriteFile(filepath.Join(root, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(s.Package, "data/hosts/stub.yaml", profile)
	sum := sha256.Sum256(profile)
	hash := hex.EncodeToString(sum[:])
	s.ApprovedDigest = "d1"
	receipt := testpkg.Ok(json.Marshal(map[string]any{"package_digest": s.ApprovedDigest, "profile": "stub", "sha256": hash, "launch": map[string]string{"state": "confirmed", "harness_version": "v1"}}))(t)
	put(s.Work, "host-probe.json", receipt)
	put(s.Work, "launch-grant.json", grantFile(hash, `["read","write","exec","web"]`))
	data := testpkg.Ok(filepath.Abs("testdata"))(t)
	logFile = filepath.Join(t.TempDir(), "launches.log")
	env := testpkg.Ok(json.Marshal(map[string]any{"Package": s.Package, "Project": s.Project, "Work": s.Work, "ApprovedDigest": s.ApprovedDigest}))(t)
	for k, v := range map[string]string{"FACTORY_HOST_PROFILE": "stub", "FREE_STUB": filepath.Join(data, "stub", mode+".json"), "FREE_STUB_LOG": logFile, "FREE_DATA": filepath.ToSlash(data), "FREE_AS_RUNNER": string(env), "FACTORY_MODE": ""} {
		t.Setenv(k, v)
	}
	if _, ok, why := hostadapter.Confirmed(s); !ok {
		t.Fatal("fixture host is not confirmed: " + why)
	}
	return s, logFile
}

func grantFile(profileSHA, tools string) []byte {
	return fmt.Appendf(nil, `{"answer":"grant","tools":%s,"profile":"stub","profile_sha256":%q,"source":"person","at":"2026-12-16T00:00:00Z"}`, tools, profileSHA)
}

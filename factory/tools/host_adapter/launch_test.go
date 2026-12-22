// card: L-467LOQ (node NL, NP)

package hostadapter

import (
	"bufio"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/testpkg"
)

// Every stub launch is this binary again (L-501LOQ, as free's stub_test.go).
func init() {
	if !strings.Contains(os.Getenv("GORACE"), "atexit_sleep_ms") {
		testpkg.Must(testpkg.Panics, os.Setenv("GORACE", strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0")))
	}
}

// TestMain turns this test binary into the stub host when LAUNCH_STUB names a mode.
func TestMain(m *testing.M) {
	mode := os.Getenv("LAUNCH_STUB")
	line := func(cost float64, reply string) {
		fmt.Printf("{\"type\":\"result\",\"result\":%q,\"session_id\":\"s1\",\"total_cost_usd\":%v}\n", reply, cost)
	}
	switch mode {
	case "":
		os.Exit(m.Run())
	case "two":
		fmt.Println(`{"type":"assistant"}`)
		line(0.3, "first")
		line(0.2, "second")
	case "costs":
		line(0.3, "a")
		line(0.9, "b")
		line(0.6, "c")
	case "usage": // cache_read is missing and cache_write is past 10^12: both must come back absent, never 0
		fmt.Println(`{"type":"result","result":"r","session_id":"s1","total_cost_usd":0.5,"usage":{"input_tokens":5,"output_tokens":7,"cache_creation_input_tokens":2,"cache_creation":{"ephemeral_5m_input_tokens":10000000000000,"ephemeral_1h_input_tokens":3}}}`)
	case "usage-last", "usage-first": // two result lines, the larger cost 0.9 with its usage (last) or without it (first)
		u := `,"usage":{"input_tokens":4}`
		fmt.Printf("{\"type\":\"result\",\"total_cost_usd\":0.5%s}\n{\"type\":\"result\",\"total_cost_usd\":0.9%s}\n", map[bool]string{true: u}[mode == "usage-first"], map[bool]string{true: u}[mode == "usage-last"])
	case "nap": // a result line with no duration field, after a known wait (a harness whose profile lacks that field)
		time.Sleep(300 * time.Millisecond)
		fmt.Println(`{"type":"result","result":"r","session_id":"s1"}`)
	case "sleep":
		time.Sleep(time.Minute)
	case "none":
		fmt.Println(`{"type":"assistant"}`)
	case "host": // the harness of NP's rows: --version, or one hello launch that echoes its marker
		if slices.Contains(os.Args, "--version") {
			fmt.Println(os.Getenv("LAUNCH_VERSION"))
			os.Exit(0)
		}
		in, errIn := io.ReadAll(os.Stdin)
		cwd, errCwd := os.Getwd()
		entries, errDir := os.ReadDir(".")
		f, err := os.OpenFile(os.Getenv("LAUNCH_CALLS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err == nil {
			_, err = fmt.Fprintf(f, "%s|%d|%v\n", filepath.ToSlash(cwd), len(entries), os.Args[1:])
			err = errors.Join(err, f.Close())
		}
		testpkg.Must(testpkg.Panics, errors.Join(errIn, errCwd, errDir, err))
		if seen, err := os.ReadFile("../../host-probe.json"); err == nil { // the receipt as it stands while the launch runs
			testpkg.Must(testpkg.Panics, os.WriteFile(os.Getenv("LAUNCH_CALLS")+".receipt", seen, 0o600))
		}
		marker := strings.TrimSuffix(strings.TrimPrefix(string(in), "Reply with the single word "), ".")
		switch os.Getenv("LAUNCH_BAD") {
		case "marker":
			marker = "nope"
		case "session":
			fmt.Printf("{\"type\":\"result\",\"result\":%q}\n", marker)
			os.Exit(0)
		}
		line(0.04, marker)
	case "info":
		cwd, err := os.Getwd()
		testpkg.Must(testpkg.Panics, err)
		info, err := json.Marshal([]any{os.Args[1:], cwd, os.Getenv("NP_SECRET_KEY"), os.Getenv("NP_KEPT")})
		testpkg.Must(testpkg.Panics, err)
		line(0, string(info))
	}
	os.Exit(0)
}

// stub is a launch whose host is this test binary in mode (fields named as the stub prints them).
func stub(t *testing.T, mode string) Launch {
	t.Helper()
	t.Setenv("LAUNCH_STUB", mode)
	return granted(t, Launch{Status: "confirmed", Argv: []string{os.Args[0]}, ResumeArgv: []string{"--resume", "%(session)s"}, Dir: t.TempDir(),
		Result: ResultFields{Type: "result", Reply: "result", Session: "session_id", Cost: "total_cost_usd"}})
}

// granted is l built the only way a launch runs: through Granted with the person's grant.
func granted(t *testing.T, l Launch) Launch {
	t.Helper()
	l, err := l.Granted(Record{Answer: "grant", read: true}, nil, nil)
	testpkg.Must(t, err)
	return l
}

// expected from: B card NL tests (Call row, env_drop row, cost row, resume row).
func TestCall(t *testing.T) {
	for _, c := range []struct {
		mode, reply, cost string
	}{{"two", "first", "0.3"}, {"costs", "a", "0.9"}, {"none", "", "unknown"}} {
		res, err := stub(t, c.mode).Call(nil, "", 5*time.Second)
		if err != nil || res.Reply != c.reply || res.Cost != c.cost || res.DurationS <= 0 {
			t.Errorf("%s: %+v %v", c.mode, res, err)
		}
	}
	// N2: the marker is the profile's value, not a code word
	odd := stub(t, "two")
	odd.Result.Type = "assistant"
	if res, err := odd.Call(nil, "", 5*time.Second); err != nil || res.Reply != "" || res.Session != "" || res.Cost != "unknown" {
		t.Errorf("type value from data: %+v %v", res, err)
	}
	// L-556LOQ: the duration is the factory's own wall clock, not a result field: a profile with no duration key still gets it
	nap := stub(t, "nap")
	if res, err := nap.Call(nil, "", 5*time.Second); err != nil || res.DurationS < 0.3 {
		t.Errorf("own clock: %+v %v", res, err)
	}
	l := stub(t, "sleep")
	start := time.Now()
	if res, err := l.Call(nil, "", 300*time.Millisecond); !errors.Is(err, ErrCap) || time.Since(start) > 5300*time.Millisecond || res.DurationS < 0.3 {
		t.Errorf("cap: %+v %v after %v", res, err, time.Since(start))
	}
	l = stub(t, "info")
	// a stem row (ending in *) drops every name it starts, and only those: the shipped profile drops its secret by a stem,
	// since the package never writes that variable's name out (secret_scan, t-10395LOQ)
	l.EnvDrop, l.extra = []string{"NP_SECRET_*"}, []string{"--tools=x"}
	t.Setenv("NP_SECRET_KEY", "x")
	t.Setenv("NP_KEPT", "kept")
	res, err := l.Call(nil, "s0", 5*time.Second)
	if err != nil || strings.Contains(res.Reply, `"x"`) || !strings.Contains(res.Reply, `"kept"`) || !strings.Contains(res.Reply, `["--resume","s0","--tools=x"]`) || !strings.Contains(res.Reply, strings.ReplaceAll(l.Dir, `\`, `\\`)) {
		t.Errorf("env, argv, cwd: %q %v", res.Reply, err)
	}
	if res, err = stub(t, "info").Call(nil, "", time.Minute); err != nil || !strings.HasPrefix(res.Reply, `[[],`) {
		t.Errorf("no tool config, no resume: argv holds nothing: %q %v", res.Reply, err)
	}
	// review L-489LOQ F2: input the launch could not be handed is an error, never a reply read without it (the stub exits 0)
	if _, err = stub(t, "info").Call(iotest.ErrReader(errors.New("stdin broke")), "", time.Minute); err == nil || !strings.Contains(err.Error(), "the launch's input could not be written: stdin broke") {
		t.Errorf("unwritten input: %v", err)
	}
	l.Dir = ""
	// F5: every variable dropped -> an empty environment, not the whole one
	t.Setenv("LAUNCH_STUB", "")
	var names []string
	for _, kv := range os.Environ() {
		n, _, _ := strings.Cut(kv, "=")
		names = append(names, n)
	}
	if cmd := testpkg.Ok(granted(t, Launch{Argv: []string{"x"}, EnvDrop: names}).Command(nil, ""))(t); cmd.Env == nil || len(cmd.Env) != 0 {
		t.Errorf("env after dropping all: %v", cmd.Env)
	}
	// review note (Windows): env names are case-insensitive there, so a row drops every case of its name; dropping more is safe
	t.Setenv("np_gone", "x")
	t.Setenv("np_secret_key", "x")
	cmd := testpkg.Ok(granted(t, Launch{Argv: []string{"x"}, EnvDrop: []string{"NP_GONE", "NP_SECRET_*"}}).Command(nil, ""))(t)
	kept := slices.DeleteFunc(slices.Clone(cmd.Env), func(kv string) bool { // only the NP_ names: the rest of the env holds tokens
		return !strings.HasPrefix(strings.ToLower(kv), "np_")
	})
	if !slices.Equal(kept, []string{"NP_KEPT=kept"}) {
		t.Errorf("a case variant of a dropped name or stem kept: %v", kept)
	}
	if _, err = l.Call(nil, "", time.Minute); err == nil {
		t.Error("empty Dir started a process")
	}
	if _, err = granted(t, Launch{Argv: []string{"x"}}).Command(nil, "s"); err == nil || !strings.Contains(err.Error(), "no resume") {
		t.Errorf("resume without resume_argv: %v", err)
	}
	// F5: a launch Granted did not build carries no deny_argv and no launch fields, so it never starts
	if _, err = (Launch{Argv: []string{"x"}, Dir: t.TempDir()}).Call(nil, "", time.Second); err == nil || !strings.Contains(err.Error(), "no grant") {
		t.Errorf("launch without a grant started: %v", err)
	}
}

func TestCost(t *testing.T) {
	l := Launch{Result: ResultFields{Cost: "c"}}
	if got := l.Cost(map[string]any{"c": 0.3}); got != "0.3" {
		t.Errorf("cost: %s", got)
	}
	if got := (Launch{}).Cost(map[string]any{"c": 0.3}); got != "unknown" {
		t.Errorf("no cost field: %s", got)
	}
	for _, bad := range []any{"Infinity", "NaN", "1e3", "0x1p-2", "-0.3", -0.3, math.Inf(1)} {
		if got := l.Cost(map[string]any{"c": bad}); got != "unknown" {
			t.Errorf("cost %v: %s", bad, got)
		}
	}
	// N3: what NJ's validCost refuses: a signed zero, text over 32 characters
	for _, bad := range []any{1e-40, 1e40, strings.Repeat("1", 40)} {
		if got := l.Cost(map[string]any{"c": bad}); got != "unknown" {
			t.Errorf("long cost %v: %s", bad, got)
		}
	}
	if got := l.Cost(map[string]any{"c": math.Copysign(0, -1)}); got != "0" {
		t.Errorf("negative zero: %s", got)
	}
	if got := l.Cost(map[string]any{"c": "0.25"}); got != "0.25" {
		t.Errorf("decimal string: %s", got)
	}
	if got := l.Cost(map[string]any{}); got != "unknown" {
		t.Errorf("line lacks it: %s", got)
	}
}

func TestShippedAndFixtureProfiles(t *testing.T) {
	shipped := local.Store{Package: "../.."}
	// each shipped profile as its file says it: a launch with no argv is no launch, an absent subagents word is unknown (AR-1)
	for id, file := range shippedFiles(t) {
		t.Setenv("FACTORY_HOST_PROFILE", id)
		_, ok, why := Confirmed(shipped)
		if len(file.Launch.Argv) == 0 && why != "profile has no launch" {
			t.Errorf("%s: %q", id, why)
		}
		if ok || why == "" || Subagents(shipped) != cmp.Or(file.Subagents, "unknown") {
			t.Errorf("%s: confirmed or subagents %q", id, Subagents(shipped))
		}
	}
	s := store(t)
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-one")
	row := func(launch, extra string) string {
		return `{"id":"fixture-one","origin":"shipped","names":["t"],"entry_place":"e","session_source":"provided","launch":` + launch + extra + `}`
	}
	good := `{"status":"unknown: x"}`
	for launch, extra := range map[string]string{good: `,"subagents":"maybe"`, `"unknown: old"`: "", `{}`: "", `{"status":"confirmed"}`: "", `{"status":"confirmed","argv":["h"]}`: "",
		`{"status":"confirmed","argv":["h"],"resume_argv":["--resume"]}`: ""} {
		pkgProfile(t, s, "fixture-one", row(launch, extra))
		err := CheckProfile(s.Package, "fixture-one")
		want := "launch" // F4: the refusal names the field
		if strings.Contains(launch, "resume_argv") {
			want = "resume_argv" // N1
		}
		if extra != "" {
			want = "yes|no|unknown"
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("accepted or unnamed %s %s: %v", launch, extra, err)
		}
	}
	// review L-489LOQ F1: env_drop is a secret filter, so a row it cannot read (empty, a lone *, a * before the end) is
	// refused at load, naming the row; a trailing-star stem and an exact name load
	// review N2: whitespace or `=` in a row (a hand edit) matches no name and passes the secret, so it is refused too
	for r, refused := range map[string]bool{`""`: true, `"*"`: true, `"NP_*_KEY"`: true, `"NP_SECRET_KEY "`: true, `"NP_SECRET KEY"`: true,
		`"NP_SECRET_KEY=x"`: true, `"NP_SECRET_*"`: false, `"NP_KEPT"`: false} {
		pkgProfile(t, s, "fixture-one", row(`{"status":"unknown: x","env_drop":[`+r+`]}`, ""))
		if err := CheckProfile(s.Package, "fixture-one"); refused != (err != nil) || refused && !strings.Contains(err.Error(), "launch.env_drop row "+r) {
			t.Errorf("env_drop %s: %v", r, err)
		}
	}
	pkgProfile(t, s, "fixture-one", row(good, ""))
	if _, ok, _ := Confirmed(s); ok || Subagents(s) != "unknown" {
		t.Error("unlike host: not unknown or halted")
	}
	pkgProfile(t, s, "fixture-one", row(good, `,"subagents":"no"`))
	if Subagents(s) != "no" {
		t.Error("subagents word not read")
	}
}

// cardArgv is card NP's shipped argv after the harness binary (brief 5 Facts); the binary is the profile's own word.
var cardArgv = []string{"-p", "--output-format", "stream-json", "--verbose", "--strict-mcp-config", "--permission-mode", "acceptEdits"}

// hostFileRow is what a test reads off a shipped profile file itself, not through load.
type hostFileRow struct {
	Subagents string `json:"subagents"`
	Launch    struct {
		Argv []string `json:"argv"`
	} `json:"launch"`
}

// shippedFiles is every shipped profile by id: the ids are the package's data, listed as `list` lists them.
func shippedFiles(t *testing.T) map[string]hostFileRow {
	t.Helper()
	ids := map[string]bool{}
	testpkg.Must(t, collectIDs("../../data/hosts", ids))
	files := map[string]hostFileRow{}
	for id := range ids {
		var row hostFileRow
		raw, err := os.ReadFile("../../" + hostFile(id))
		testpkg.Must(t, errors.Join(err, json.Unmarshal(raw, &row)))
		files[id] = row
	}
	if len(files) == 0 {
		t.Fatal("no shipped profile")
	}
	return files
}

// launchHost is the shipped profile whose launch argv is the card's (the launch row card NP measured).
func launchHost(t *testing.T) string {
	t.Helper()
	for id, file := range shippedFiles(t) {
		if len(file.Launch.Argv) > 0 && slices.Equal(file.Launch.Argv[1:], cardArgv) {
			return id
		}
	}
	t.Fatalf("no shipped profile launches with %v", cardArgv)
	return ""
}

// launchStore is a store whose host fixture-one is the shipped launch row (launchHost) with the
// harness replaced by this test binary in mode "host" (its calls land in the returned file).
func launchStore(t *testing.T) (local.Store, string) {
	t.Helper()
	s := store(t)
	hostProfile(t, s, func(map[string]any) {})
	calls := filepath.Join(t.TempDir(), "calls")
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-one")
	t.Setenv("LAUNCH_STUB", "host")
	t.Setenv("LAUNCH_VERSION", "9.1")
	t.Setenv("LAUNCH_CALLS", calls)
	return s, calls
}

// hostProfile writes fixture-one as the shipped launch row (launchHost) with the harness replaced by
// this test binary; edit changes its launch object first.
func hostProfile(t *testing.T, s local.Store, edit func(launch map[string]any)) {
	t.Helper()
	raw, err := os.ReadFile("../../" + hostFile(launchHost(t)))
	if err != nil {
		t.Fatal(err)
	}
	var p map[string]any
	if err = json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	p["id"], p["session_id_from"] = "fixture-one", "env:FIXTURE_SESSION_ID"
	launch := p["launch"].(map[string]any)
	launch["argv"], launch["version_argv"] = []string{os.Args[0]}, []string{os.Args[0], "--version"}
	edit(launch)
	raw, err = json.Marshal(p)
	testpkg.Must(t, err)
	pkgProfile(t, s, "fixture-one", string(raw))
}

// callCount is the stub host's launches so far; no calls file yet is none.
func callCount(t *testing.T, calls string) int {
	t.Helper()
	data, err := os.ReadFile(calls)
	if !errors.Is(err, os.ErrNotExist) {
		testpkg.Must(t, err)
	}
	return strings.Count(string(data), "\n")
}

// expected from: card NP tests rows 1 and 2 (receipt, grant, version, profile bytes, package digest; no grant, none).
func TestProbeConfirmsOnlyWithTheGrant(t *testing.T) {
	s, calls := launchStore(t)
	out, err := run(t, s, "probe", "--profile", "fixture-one")
	if err != nil || !strings.Contains(out, "host_adapter grant --answer") || !strings.Contains(out, "launch: not confirmed: no grant") || callCount(t, calls) != 0 {
		t.Fatalf("no grant: %q %v calls %d", out, err, callCount(t, calls))
	}
	if _, err = run(t, s, "grant", "--answer", "none"); err != nil {
		t.Fatal(err)
	}
	out, err = run(t, s, "probe")
	if err != nil || strings.Contains(out, "host_adapter grant --answer") || callCount(t, calls) != 0 {
		t.Errorf("none asks no more and launches nothing: %q %v calls %d", out, err, callCount(t, calls))
	}
	if _, ok, why := Confirmed(s); ok || !strings.Contains(why, "no launch") {
		t.Errorf("none confirmed: %s", why)
	}
	// N7: the person's `none` stands; the one test row of the refusal, then the door they use
	if _, err = run(t, s, "grant", "--answer", "grant"); err == nil || !strings.Contains(err.Error(), "--replace") || !strings.Contains(err.Error(), "the person") {
		t.Fatalf("a standing none was replaced without --replace: %v", err)
	}
	if _, err = run(t, s, "grant", "--answer", "grant", "--replace"); err != nil {
		t.Fatal(err)
	}
	out, err = run(t, s, "probe")
	testpkg.Must(t, err)
	data := testpkg.Ok(os.ReadFile(calls))(t)
	// L-494LOQ: the line measure/tools/arm.py install_factory reads, kept for test_score.py FAKE
	line := ""
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "launch: ") {
			line = l + "\n"
		}
	}
	golden := filepath.Join("testdata", "launch-confirmed.golden")
	if os.Getenv("UPDATE_GOLDEN") != "" {
		testpkg.Must(t, os.WriteFile(golden, []byte(line), 0o644))
	}
	if want := testpkg.Ok(os.ReadFile(golden))(t); string(want) != line {
		t.Errorf("launch line differs from %s (UPDATE_GOLDEN=1 rewrites): %q", golden, line)
	}
	if !strings.Contains(out, "launch: confirmed; harness 9.1; test launch cost 0.04") || !strings.Contains(string(data), "/probe/") || !strings.Contains(string(data), "|0|[") || !strings.Contains(string(data), "Bash(git push:*)") || strings.Contains(string(data), "--allowedTools") {
		t.Errorf("hello launch: %q calls %q (a new empty folder under probe/, deny_argv, no tools flag)", out, data)
	}
	if _, ok, why := Confirmed(s); !ok {
		t.Fatalf("grant and receipt: %s", why)
	}
	// F9 of the plan review: a receipt of another package digest, of another selected profile, or with a doubled profile key confirms nothing
	t.Run("receipt bindings", func(t *testing.T) {
		other := s
		other.ApprovedDigest = strings.Repeat("a", 64)
		if _, ok, _ := Confirmed(other); ok {
			t.Error("another package digest confirmed")
		}
		t.Setenv("FACTORY_HOST_PROFILE", "fixture-two")
		// fixture-two gets a launch and its own grant first: else the grant refuses before the receipt, which still names fixture-one
		one := testpkg.Ok(os.ReadFile(filepath.Join(s.Package, "data", "hosts", "fixture-one.yaml")))(t)
		pkgProfile(t, s, "fixture-two", strings.Replace(string(one), `"fixture-one"`, `"fixture-two"`, 1))
		if _, err := run(t, s, "grant", "--answer", "grant", "--replace"); err != nil {
			t.Fatal(err)
		}
		if _, ok, why := Confirmed(s); ok || !strings.Contains(why, "probe profile differs") {
			t.Errorf("another selected profile: %v %q", ok, why)
		}
		t.Setenv("FACTORY_HOST_PROFILE", "")
		good := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "host-probe.json")))(t)
		testpkg.Must(t, s.Write("host-probe.json", append([]byte(`{"profile":"fixture-two",`), good[1:]...)))
		if _, ok, _ := Confirmed(s); ok {
			t.Error("a doubled profile key confirmed")
		}
		testpkg.Must(t, s.Write("host-probe.json", good))
	})
	// F11: a tool config stored absolute is not passed to the hello launch, which runs no tools
	cfg := filepath.Join(t.TempDir(), "mcp.json")
	testpkg.Must(t, os.WriteFile(cfg, []byte(`{"mcpServers":{"srv-a":{}}}`), 0o600))
	if _, err = run(t, s, "grant", "--answer", "grant", "--tool-config", cfg, "--replace"); err != nil {
		t.Fatal(err)
	}
	before := testpkg.Ok(os.ReadFile(calls))(t)
	_, err = run(t, s, "probe")
	testpkg.Must(t, err)
	after := testpkg.Ok(os.ReadFile(calls))(t)
	if len(after) <= len(before) || strings.Contains(string(after[len(before):]), "--mcp-config") {
		t.Errorf("hello launch with a tool config: %q", after[len(before):])
	}
	for _, bad := range []string{"marker", "session"} { // a reply without the marker, or with no session id, confirms nothing
		t.Setenv("LAUNCH_BAD", bad)
		if out, err = run(t, s, "probe"); err != nil || !strings.Contains(out, "launch: not confirmed") {
			t.Errorf("%s: %q %v", bad, out, err)
		}
	}
	t.Setenv("LAUNCH_BAD", "")
	_, err = run(t, s, "probe")
	testpkg.Must(t, err)
	t.Setenv("LAUNCH_VERSION", "9.2")
	if _, ok, why := Confirmed(s); ok || !strings.Contains(why, "harness version changed") {
		t.Errorf("version: %v %s", ok, why)
	}
	t.Setenv("LAUNCH_VERSION", "9.1")
	digest := s.ApprovedDigest
	s.ApprovedDigest = "ab"
	if _, ok, _ := Confirmed(s); ok {
		t.Error("package digest changed")
	}
	s.ApprovedDigest = digest
	// adversarial: a receipt edited to confirmed with another profile sha is not a receipt
	rec := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "host-probe.json")))(t)
	bad := strings.Replace(string(rec), `"sha256": "`, `"sha256": "00`, 1)
	if err = s.Write("host-probe.json", []byte(bad)); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := Confirmed(s); ok {
		t.Error("edited receipt confirmed")
	}
	// F3: a valid profile with other bytes, after a confirmed probe: no grant stands, the person is asked again
	if err = s.Write("host-probe.json", rec); err != nil {
		t.Fatal(err)
	}
	if _, ok, why := Confirmed(s); !ok {
		t.Fatalf("restored receipt: %s", why)
	}
	hostProfile(t, s, func(launch map[string]any) { launch["hello"] = "Say the single word %(marker)s." })
	if g, ok := Grant(s); ok || !strings.Contains(g.Why, "this profile") {
		t.Errorf("grant stood for changed profile bytes: %+v", g)
	}
	if ask, err := GrantAsk(s); err != nil || ask == "" {
		t.Errorf("changed profile asks again: %q %v", ask, err)
	}
}

// expected from: node T's rulings on its code review (findings 1, 3, 5): no grant, nothing told; a failure on another harness
// version is tried once, the receipt saying so while it runs; a lock left launches nothing; an unfinished launch is told.
func TestConfirmedOrTried(t *testing.T) {
	s, calls := launchStore(t)
	start := func(ok bool, profile, why string, launches int) {
		t.Helper()
		gotOK, gotProfile, gotWhy := ConfirmedOrTried(s)
		if gotOK != ok || gotProfile != profile || !strings.Contains(gotWhy, why) || callCount(t, calls) != launches {
			t.Errorf("%v %q %q, launches %d", gotOK, gotProfile, gotWhy, callCount(t, calls))
		}
	}
	start(false, "", "no probe receipt", 0)
	testpkg.Ok(run(t, s, "grant", "--answer", "grant"))(t)
	t.Setenv("LAUNCH_BAD", "marker")
	testpkg.Ok(run(t, s, "probe", "--profile", "fixture-one"))(t)
	t.Setenv("LAUNCH_BAD", "")
	t.Setenv("LAUNCH_VERSION", "9.2")
	start(true, "fixture-one", "", 2)
	seen := string(testpkg.Ok(os.ReadFile(calls + ".receipt"))(t))
	if !strings.Contains(seen, "did not finish") || !strings.Contains(seen, "9.2") {
		t.Errorf("the receipt during the launch: %s", seen)
	}
	testpkg.Ok(run(t, s, "probe", "--profile", "fixture-one"))(t) // the operator repeats it: the confirmation stands meanwhile
	if during := string(testpkg.Ok(os.ReadFile(calls + ".receipt"))(t)); !strings.Contains(during, `"confirmed"`) {
		t.Errorf("the receipt during a repeated probe: %s", during)
	}
	testpkg.Must(t, s.Write("host-probe.json", []byte(seen))) // as a start killed in that launch leaves it
	start(false, "fixture-one", "did not finish", 3)
	t.Setenv("LAUNCH_VERSION", "9.3")
	s.Wait = time.Millisecond
	testpkg.Must(t, s.Write("host-probe.lock", nil))
	start(false, "fixture-one", "record busy", 3)
	t.Setenv("LAUNCH_VERSION", "")
	start(false, "", "", 3)
}

// expected from: card NP tests rows 3 to 5 (brief 5 Facts argv; C-2, C-8) on the shipped profile.
func TestGrantedArgv(t *testing.T) {
	shipped := local.Store{Package: "../.."}
	t.Setenv("FACTORY_HOST_PROFILE", launchHost(t))
	p, _, err := active(shipped)
	if err != nil {
		t.Fatal(err)
	}
	l, dir := p.Launch, t.TempDir()
	l.Dir = dir
	cfg := filepath.Join(dir, "mcp.json")
	body := []byte(`{"mcpServers":{"srv-a":{}}}`)
	sum := sha256.Sum256(body)
	if err = os.WriteFile(cfg, body, 0o600); err != nil {
		t.Fatal(err)
	}
	g := Record{Answer: "grant", read: true, Tools: []string{"read", "write", "exec", "web", "web2"}, ToolConfig: cfg, ConfigSHA256: hex.EncodeToString(sum[:]), Servers: []string{"srv-a", "b"}}
	// F10: a Record literal that never came off the person's file is no grant
	if _, err = l.Granted(Record{Answer: "grant", Tools: g.Tools}, g.Tools, nil); err == nil || !strings.Contains(err.Error(), "no grant") {
		t.Errorf("literal record: %v", err)
	}
	argsOf := func(tools ...string) []string {
		got, err := l.Granted(g, tools, nil)
		if err != nil {
			t.Fatal(err)
		}
		return testpkg.Ok(got.Command(nil, ""))(t).Args
	}
	// F2: the launch fields reach the process through Granted's env alone
	withEnv, err := l.Granted(g, []string{"read"}, []string{"NP_FIELD=1"})
	testpkg.Must(t, err)
	if cmd := testpkg.Ok(withEnv.Command(nil, ""))(t); len(cmd.Env) == 0 || cmd.Env[len(cmd.Env)-1] != "NP_FIELD=1" {
		t.Errorf("launch field not in the process env")
	}
	args := argsOf("read", "write", "exec", "web")
	i := slices.Index(args, "--allowedTools")
	harness := slices.Concat(l.Argv[:1], cardArgv)
	if i != len(harness) || !slices.Equal(args[:i], harness) {
		t.Fatalf("argv up to --allowedTools: %v", args)
	}
	group := args[i+1 : i+1+slices.IndexFunc(args[i+1:], func(a string) bool { return strings.HasPrefix(a, "--") })]
	slices.Sort(group)
	if !slices.Equal(group, []string{"Bash", "Edit", "Write", "mcp__b", "mcp__srv-a"}) {
		t.Errorf("tool group %v", group)
	}
	for _, want := range []string{"Bash(git push:*)", "Bash(factory host_adapter grant:*)", "Bash(factory free said:*)", "Bash(factory free run:*)", "Bash(factory free resume:*)", "Bash(factory free start:*)", cfg} {
		if !slices.Contains(args, want) {
			t.Errorf("missing %s", want)
		}
	}
	if slices.Index(args, "--mcp-config")+1 != slices.Index(args, cfg) || slices.Contains(args, "--settings") || slices.Contains(args, "--model") || slices.IndexFunc(args, func(a string) bool { return strings.HasSuffix(a, ".json") && a != cfg }) >= 0 {
		t.Errorf("config argument or a word the measured launch lacks: %v", args)
	}
	for _, none := range [][]string{nil, {"read"}} {
		if slices.Contains(argsOf(none...), "--allowedTools") {
			t.Errorf("%v: tools flag without a tool argv", none)
		}
	}
	l.ToolArgv = map[string]ToolRow{"web": {Argv: []string{"Fetch"}}, "web2": {Argv: []string{"mcp__%(server)s"}}, "read": {}, "write": {Argv: []string{"Edit", "Write"}}}
	if args = argsOf("web", "web2"); !slices.Contains(args, "Fetch") || !slices.Contains(args, "mcp__b") || !slices.Contains(args, "mcp__srv-a") {
		t.Errorf("slot expanded per server only where the entry holds it: %v", args)
	}
	// the grant holds read and write: exec is not granted; write_work has no argv
	narrow := g
	narrow.Tools = []string{"read", "write", "write_work"}
	if _, err = l.Granted(narrow, []string{"read", "write", "exec"}, nil); !errors.Is(err, ErrNotGranted) || !strings.Contains(err.Error(), "exec") {
		t.Errorf("exec: %v", err)
	}
	if _, err = l.Granted(narrow, []string{"write_work"}, nil); err == nil || !strings.Contains(err.Error(), "write_work") {
		t.Errorf("write_work: %v", err)
	}
	// C-2: a server added to the config after the grant -> no server tool, no config, named
	if err = os.WriteFile(cfg, []byte(`{"mcpServers":{"srv-a":{},"x":{}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := l.Granted(g, []string{"web2"}, nil)
	testpkg.Must(t, err)
	if cmd := testpkg.Ok(got.Command(nil, ""))(t); slices.ContainsFunc(cmd.Args, func(a string) bool { return strings.HasPrefix(a, "mcp__") || a == "--mcp-config" }) || len(got.Dropped) != 2 {
		t.Errorf("changed config: %v dropped %v", cmd.Args, got.Dropped)
	}
	if _, err = granted(t, Launch{Argv: []string{filepath.Join(dir, "none")}, Dir: dir}).Call(nil, "", time.Second); !errors.Is(err, ErrHostLaunch) {
		t.Errorf("missing binary: %v", err)
	}
}

// expected from: card NP tests rows "13.9", "launch-grant.json missing, not JSON, {}, over 1 MiB", adversarial rows, `says` in the question.
func TestGrantFile(t *testing.T) {
	s, _ := launchStore(t)
	if _, err := run(t, s, "grant", "--answer", "grant"); err != nil {
		t.Fatal(err)
	}
	g, ok := Grant(s)
	raw, err := s.Read("launch-grant.json")
	testpkg.Must(t, err)
	sum := sha256.Sum256(raw)
	if !ok || g.FileSHA256 != hex.EncodeToString(sum[:]) || !slices.Equal(g.Tools, []string{"read", "write", "exec", "web"}) {
		t.Fatalf("grant %+v ok %v", g, ok)
	}
	wide := strings.Replace(string(raw), `"tools": [`, `"tools": [ "web", `, 1)
	testpkg.Must(t, s.Write("launch-grant.json", []byte(wide)))
	if g2, ok := Grant(s); !ok || g2.FileSHA256 == g.FileSHA256 || g2.ProfileSHA256 != g.ProfileSHA256 {
		t.Errorf("widened: %+v", g2)
	}
	for _, c := range []struct{ name, content, why string }{{"missing", "", "no grant recorded"}, {"empty", "", "empty"}, {"not JSON", "yes", "not a grant"},
		{"{}", "{}", "this profile"}, {"all", strings.Replace(string(raw), `"grant"`, `"all"`, 1), "this profile"}, {"another profile", strings.Replace(string(raw), `fixture-one`, `fixture-two`, 1), "this profile"},
		{"another profile sha", regexp.MustCompile(`"profile_sha256": "[0-9a-f]{64}"`).ReplaceAllString(string(raw), `"profile_sha256": "`+strings.Repeat("0", 64)+`"`), "this profile"},
		{"over 1 MiB", strings.Repeat(" ", 1<<20+1), "1 MiB"}} {
		if c.name != "missing" {
			testpkg.Must(t, s.Write("launch-grant.json", []byte(c.content)))
		} else {
			testpkg.Must(t, os.Remove(filepath.Join(s.Work, "launch-grant.json")))
		}
		if g, ok := Grant(s); ok || !strings.Contains(g.Why, c.why) {
			t.Errorf("%s: %+v %v", c.name, g, ok)
		}
	}
	if _, err := run(t, s, "grant", "--answer", "yes please"); err == nil || !strings.Contains(err.Error(), "grant") || !strings.Contains(err.Error(), "none") {
		t.Errorf("free word: %v", err)
	}
	// a person's config: servers read from it, a name that is not a word refused
	cfg := filepath.Join(t.TempDir(), "c.json")
	testpkg.Must(t, os.WriteFile(cfg, []byte(`{"mcpServers":{"srv-a":{}}}`), 0o600))
	if _, err := run(t, s, "grant", "--answer", "grant", "--tool-config", cfg, "--replace"); err != nil {
		t.Fatal(err)
	}
	if g, _ := Grant(s); !slices.Equal(g.Servers, []string{"srv-a"}) || g.ToolConfig != cfg || len(g.ConfigSHA256) != 64 {
		t.Errorf("config grant: %+v", g)
	}
	testpkg.Must(t, os.WriteFile(cfg, []byte(`{"mcpServers":{"a b":{}}}`), 0o600))
	if _, err := run(t, s, "grant", "--answer", "grant", "--tool-config", cfg, "--replace"); err == nil || strings.Contains(err.Error(), "a launch answer stands") {
		t.Errorf("server name with a space: %v", err)
	}
	// F4: a recorded answer, `none` included, is asked no more (C-10)
	for _, answer := range []string{"grant", "none"} {
		if _, err := run(t, s, "grant", "--answer", answer, "--replace"); err != nil {
			t.Fatal(err)
		}
		if ask, err := GrantAsk(s); ask != "" || err != nil {
			t.Errorf("asked after %s: %q %v", answer, ask, err)
		}
	}
	// F12: a tool_argv row with no says is a profile defect, named at load
	hostProfile(t, s, func(launch map[string]any) {
		delete(launch["tool_argv"].(map[string]any)["web"].(map[string]any), "says")
	})
	if err := CheckProfile(s.Package, "fixture-one"); err == nil || !strings.Contains(err.Error(), "tool_argv.web") {
		t.Errorf("row with no says: %v", err)
	}
	// F1: the consent text is the profile's words for the tools recorded, not text copied into the row
	if err := os.Remove(filepath.Join(s.Work, "launch-grant.json")); err != nil {
		t.Fatal(err)
	}
	hostProfile(t, s, func(launch map[string]any) {
		launch["tool_argv"].(map[string]any)["web"].(map[string]any)["says"] = "browse with WEBWORD"
	})
	if ask, err := GrantAsk(s); err != nil || !strings.Contains(ask, "run commands; browse with WEBWORD.") || strings.Contains(ask, "browser tools") {
		t.Errorf("question not from the profile: %q %v", ask, err)
	}
	// data joint: the question shows each tool's `says`
	tools := shippedLaunch(t).ToolArgv
	ask, err := GrantAsk(local.Store{Package: "../.."})
	if ask == "" || err != nil {
		t.Fatalf("no question: %v", err)
	}
	for _, row := range tools {
		if !strings.Contains(ask, row.Says) {
			t.Errorf("part_grant lacks %q", row.Says)
		}
	}
	if strings.Contains(ask, "%(") {
		t.Errorf("slot left in the question: %q", ask)
	}
}

func shippedLaunch(t *testing.T) Launch {
	t.Helper()
	t.Setenv("FACTORY_HOST_PROFILE", launchHost(t))
	p, _, err := active(local.Store{Package: "../.."})
	if err != nil {
		t.Fatal(err)
	}
	return p.Launch
}

// A closed cancel channel kills the launch through the cap's own kill road (L-492LOQ F1): the stage process is gone at once.
func TestCallCancelKillsTheLaunch(t *testing.T) {
	cancel := make(chan struct{})
	time.AfterFunc(200*time.Millisecond, func() { close(cancel) })
	start := time.Now()
	if _, err := stub(t, "sleep").CallCancel(nil, "", time.Minute, cancel); !errors.Is(err, ErrCancelled) || time.Since(start) > 5*time.Second {
		t.Errorf("cancel: %v after %v", err, time.Since(start))
	}
}

// Expected from: N2b test (draft-b section 4): a result line with usage -> tokens per kind, a kind missing or past 10^12 absent,
// a profile whose usage is `unknown: <tried>` -> no tokens; the profile row refuses a kind that is no token kind.
func TestCallTokens(t *testing.T) {
	l := stub(t, "usage")
	l.Result.Usage = ResultUsage{Kinds: map[string]string{"in": "usage.input_tokens", "out": "usage.output_tokens", "cache_read": "usage.cache_read_input_tokens",
		"cache_write": "usage.cache_creation.ephemeral_5m_input_tokens", "cache_write_1h": "usage.cache_creation.ephemeral_1h_input_tokens"}}
	res, err := l.Call(nil, "", 5*time.Second)
	if want := (map[string]int64{"in": 5, "out": 7, "cache_write_1h": 3}); err != nil || !maps.Equal(res.Tokens, want) {
		t.Errorf("tokens %v %v, want %v", res.Tokens, err, want)
	}
	l.Result.Usage = ResultUsage{Unknown: "unknown: no result usage read (N8)"}
	if res, err = l.Call(nil, "", 5*time.Second); err != nil || res.Tokens != nil {
		t.Errorf("unknown usage: %v %v", res.Tokens, err)
	}
	// review t-10725LOQ F4: the scope rides the counts only where the profile's row says `launch`; absent or another word, nothing
	l.Result.Usage = ResultUsage{Kinds: map[string]string{"in": "usage.input_tokens"}}
	for scope, want := range map[string]int64{"launch": 1, "": 0, "running_total": 0} {
		l.Result.UsageScope = scope
		if res, err = l.Call(nil, "", 5*time.Second); err != nil || res.Tokens[scopeKey] != want || res.Tokens["in"] != 5 {
			t.Errorf("scope %q: %v %v, want %d", scope, res.Tokens, err, want)
		}
	}
	var shipped struct{ Launch struct{ Result ResultFields } }
	raw, err := os.ReadFile("../../" + hostFile("claude-code")) // the row's carrier is the README of measure/runs/20261220-resume-usage
	if testpkg.Must(t, errors.Join(err, json.Unmarshal(raw, &shipped))); shipped.Launch.Result.UsageScope != "launch" {
		t.Errorf("claude-code usage_scope %q", shipped.Launch.Result.UsageScope)
	}
	if l.Result.Usage.Kinds = map[string]string{"total": "x"}; l.valid() == nil {
		t.Error("a usage kind that is no token kind was accepted")
	}
}

// Expected from: review t-10575LOQ F2: one capped line reader for the result lines and the transcript files; an over-cap line
// is skipped whole, a last line with no newline is taken.
func TestReadLineCap(t *testing.T) {
	r := bufio.NewReaderSize(strings.NewReader(strings.Repeat("x", maxResultLen+10)+"\nok\nlast"), 4096)
	var got []string
	for line := readLine(r); line != nil; line = readLine(r) {
		got = append(got, string(line))
	}
	if !slices.Equal(got, []string{"", "ok", "last"}) {
		t.Errorf("%q", got)
	}
}

// Expected from: review t-10597LOQ F1 (the Lead's rule): tokens are the kept cost's own line's, a line with no usage gives none.
func TestCallTokensSameLine(t *testing.T) {
	for mode, want := range map[string]map[string]int64{"usage-first": nil, "usage-last": {"in": 4}} {
		l := stub(t, mode)
		l.Result.Usage = ResultUsage{Kinds: map[string]string{"in": "usage.input_tokens"}}
		if res, err := l.Call(nil, "", 5*time.Second); err != nil || res.Cost != "0.9" || !maps.Equal(res.Tokens, want) {
			t.Errorf("%s: %+v %v", mode, res, err)
		}
	}
}

// Expected from: review t-10597LOQ F3: a line is over the cap when its content is, whatever its line end.
func TestReadCappedLineCap(t *testing.T) {
	for _, c := range []struct{ in, want string }{{"123456789\n", "123456789"}, {"1234567890\n", "1234567890"}, {"12345678901\n", ""}, {"1234567890\r\n", "1234567890"}, {"12345678901", ""}, {"123456789", "123456789"}} {
		line, over, err := readCappedLine(bufio.NewReaderSize(strings.NewReader(c.in), 16), 10)
		if err != nil && err != io.EOF || string(line) != c.want || over != (c.want == "") {
			t.Errorf("%q: %q over %v", c.in, line, over)
		}
	}
}

// Expected from: review t-10597LOQ F5/F2: a usage row present and empty, or with an empty path, is refused naming the row; the journal's
// `tokens` names every kind the launch can read. Re-review t-10606LOQ R1: one string-row rule, `unknown: <tried>` with something tried,
// for the usage row and launch.status alike; R2: the refusal is read for both the row and its reason.
func TestUsageRowRefused(t *testing.T) {
	for in, want := range map[string]string{`{}`: "an empty row", `null`: "an empty row", `""`: "an empty row", `{"in":""}`: "empty path", `"none"`: "must be `unknown: <tried>`",
		`"unknown:"`: "must be `unknown: <tried>`", `"unknown: "`: "must be `unknown: <tried>`", `"unknown: x"`: "", `{"in":"a.b"}`: ""} {
		var u ResultUsage
		testpkg.Must(t, json.Unmarshal([]byte(in), &u))
		if err := u.check(false); (err == nil) != (want == "") || err != nil && (!strings.Contains(err.Error(), "launch.result.usage: ") || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v", in, err)
		}
	}
	for _, status := range []string{"", "unknown:", "unknown: ", "unknown:x"} {
		if err := (Launch{Status: status}).valid(); err == nil || !strings.HasPrefix(err.Error(), "launch.status ") {
			t.Errorf("status %q: %v", status, err)
		}
	}
	if err := (ResultUsage{}).check(true); err == nil || !strings.Contains(err.Error(), "launch.result.usage") { // a launch with no usage row
		t.Errorf("missing row: %v", err)
	}
	if err := (ResultUsage{}).check(false); err != nil { // a status-only profile
		t.Errorf("status-only: %v", err)
	}
	var got []string // from the tags, so a kind added to journal.Tokens alone goes red too (a marshalled value omits a field it never set)
	for f := range reflect.TypeFor[journal.Tokens]().Fields() {
		if tag := strings.Split(f.Tag.Get("json"), ",")[0]; tag != scopeKey { // the scope marker is no kind
			got = append(got, tag)
		}
	}
	if !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(journal.TokenKinds))) {
		t.Errorf("journal tokens %v, launch kinds %v", got, journal.TokenKinds)
	}
}

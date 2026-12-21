// card: L-343JGZ (node N1b-2)

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/testpkg"
)

type panicReader struct{}

func (panicReader) Read([]byte) (int, error) { panic("test") }

// hookRun is one `factory hook` through run's `hook` row: exit code, stdout, stderr.
func hookRun(t *testing.T, pkg string, in io.Reader, args ...string) (int, string, string) {
	t.Helper()
	var out, errs bytes.Buffer
	stderr, stdin = &errs, in
	t.Cleanup(func() { stderr, stdin = os.Stderr, os.Stdin })
	code := run(pkg, append([]string{"hook"}, args...), &out)
	return code, out.String(), errs.String()
}

func event(t *testing.T, tool string, input map[string]any) *strings.Reader {
	t.Helper()
	cwd, err := os.Getwd()
	data, err2 := json.Marshal(map[string]any{"session_id": "S", "cwd": cwd, "tool_name": tool, "tool_input": input})
	testpkg.Must(t, err)
	testpkg.Must(t, err2)
	return strings.NewReader(string(data))
}

// padded is a well-formed Read event of exactly size bytes (a pad key holds the rest), so only its size can refuse it.
func padded(t *testing.T, size int) *strings.Reader {
	t.Helper()
	cwd, err := os.Getwd()
	testpkg.Must(t, err)
	base, err := json.Marshal(map[string]any{"session_id": "S", "cwd": cwd, "tool_name": "Read", "tool_input": map[string]any{}, "pad": ""})
	testpkg.Must(t, err)
	return strings.NewReader(strings.Replace(string(base), `"pad":""`, `"pad":"`+strings.Repeat("p", size-len(base))+`"`, 1))
}

// TestHookExits (4): through the command's row every unreadable input exits 2 with the marker on stderr, never 1, nothing on
// stdout; a project pattern is judged in Write and Bash and the `<secret>` rewrite passes; an unbound call is silent.
func TestHookExits(t *testing.T) {
	project, pkg := installed(t)
	t.Setenv("FACTORY_TRUST_SHA256", "") // the data below is broken on purpose: the digest check has its own row
	with, without := testpkg.HostIDs(t, pkg)
	good := []string{"--point", "outward_write", "--profile", with}
	product := map[string]any{"file_path": filepath.Join(project, "src", "a.go"), "content": "x"}
	check := func(name string, wantCode int, in io.Reader, args ...string) string {
		t.Helper()
		code, out, errs := hookRun(t, pkg, in, args...)
		if code != wantCode || out != "" || wantCode == 2 != strings.HasPrefix(errs, marker) || wantCode == 0 && errs != "" {
			t.Errorf("%s: exit %d stdout %q stderr %q", name, code, out, errs)
		}
		return errs
	}
	check("unbound call", 0, event(t, "Write", product), good...)
	t.Setenv("FACTORY_KIND", "performer")
	if errs := check("bound product write", 2, event(t, "Write", product), good...); !strings.Contains(errs, "patches/") {
		t.Errorf("door: %q", errs)
	}
	for name, args := range map[string][]string{"no flags": nil, "missing profile": good[:2], "missing point": good[2:], "empty point": {"--point", "", "--profile", with},
		"point twice": append([]string{"--point", "secrets"}, good...), "unknown point": {"--point", "observe", "--profile", with}, "unknown flag": append([]string{"--x", "y"}, good...),
		"unknown profile": {"--point", "secrets", "--profile", "nosuch"}, "profile unknown:": {"--point", "secrets", "--profile", without}} {
		check(name, 2, event(t, "Write", product), args...)
	}
	for name, in := range map[string]io.Reader{"panic": panicReader{}, "not JSON": strings.NewReader("{"), "empty": strings.NewReader(""), "no input": strings.NewReader(`{"session_id":"S","cwd":"/","tool_name":"Write"}`),
		"one byte over 1 MiB": padded(t, hostadapter.MaxEvent+1)} {
		check(name, 2, in, good...)
	}
	check("exactly 1 MiB", 0, padded(t, hostadapter.MaxEvent), good...) // a well-formed event of the limit is read (finding 13)
	t.Run("broken package files", func(t *testing.T) { brokenFiles(t, project, pkg, with, check, good) })
	t.Run("unreadable journal", func(t *testing.T) {
		t.Setenv("FACTORY_KIND", "")
		testpkg.Must(t, os.Unsetenv("FACTORY_KIND"))
		testpkg.Must(t, os.MkdirAll(filepath.Join(project, ".light-factory", "requests", "journal.jsonl"), 0o700))
		check("journal is a folder", 2, event(t, "Write", product), good...)
	})
	t.Run("no project", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if code, out, errs := hookRun(t, testpkg.Package(t), event(t, "Write", product), good...); code != 2 || out != "" || !strings.HasPrefix(errs, marker) {
			t.Errorf("a package with no project: %d %q %q", code, out, errs)
		}
	})
}

// brokenFiles: the package files the hook reads, each damaged in turn (a copy of the data is edited, then put back).
func brokenFiles(t *testing.T, project, pkg, with string, check func(string, int, io.Reader, ...string) string, good []string) {
	product := map[string]any{"file_path": filepath.Join(project, "src", "a.go"), "content": "x"}
	for _, f := range []string{"data/hook-points.yaml", "data/secret-patterns.yaml", "data/hosts/" + with + ".yaml"} {
		path := filepath.Join(pkg, f)
		saved, err := os.ReadFile(path)
		testpkg.Must(t, err)
		for name, body := range map[string][]byte{"missing": nil, "garbage": []byte("not json"), "truncated": saved[:len(saved)/2]} {
			if body == nil {
				testpkg.Must(t, os.Remove(path))
			} else {
				testpkg.Must(t, os.WriteFile(path, body, 0o600))
			}
			check(f+" "+name, 2, event(t, "Write", product), good...)
		}
		testpkg.Must(t, os.WriteFile(path, saved, 0o600))
	}
	t.Setenv("FACTORY_TRUST_SHA256", strings.Repeat("0", 64))
	check("wrong digest", 2, event(t, "Write", product), good...)
	t.Setenv("FACTORY_TRUST_SHA256", "")
}

// TestHookSecrets (4): a project pattern the person answered (N1a) is judged in Write and Bash; the rewrite passes. An unknown
// dialect judges the secret and leaves the write position unjudged; unbalanced quotes refuse with the shell door.
func TestHookSecrets(t *testing.T) {
	project, pkg := installed(t)
	t.Setenv("FACTORY_TRUST_SHA256", "")
	t.Setenv("FACTORY_KIND", "performer")
	row := `{"kind":"set","seq":1,"key":"secret_patterns","value":"zzq-[0-9]{4}-proj","source":"answer:T1/1","by":"session"}`
	testpkg.Must(t, os.WriteFile(filepath.Join(project, ".light-factory", "knowledge.yaml"), []byte(`{"version":1,"events":[`+row+`]}`), 0o600))
	secret := "zzq" + "-4417-" + "proj"
	with, _ := testpkg.HostIDs(t, pkg)
	args := []string{"--point", "secrets", "--profile", with}
	for _, tc := range []struct {
		tool  string
		input map[string]any
		want  int
	}{
		{"Write", map[string]any{"file_path": filepath.Join(project, "src", "a"), "content": "k " + secret}, 2},
		{"Bash", map[string]any{"command": "echo " + secret}, 2},
		{"Write", map[string]any{"file_path": filepath.Join(project, "src", "a"), "content": "k <secret>"}, 0},
		{"Bash", map[string]any{"command": "echo <secret>"}, 0},
	} {
		code, out, errs := hookRun(t, pkg, event(t, tc.tool, tc.input), args...)
		if code != tc.want || out != "" || strings.Contains(errs, "4417") || tc.want == 2 && !strings.HasPrefix(errs, marker) {
			t.Errorf("%s %v: exit %d stderr %q", tc.tool, tc.input, code, errs)
		}
	}
	profile := filepath.Join(pkg, "data", "hosts", with+".yaml")
	saved, err := os.ReadFile(profile)
	testpkg.Must(t, err)
	testpkg.Must(t, os.WriteFile(profile, []byte(strings.ReplaceAll(string(saved), `"dialect":"posix"`, `"dialect":"powershell"`)), 0o600))
	write := map[string]any{"command": "echo x > " + filepath.Join(project, "src", "a")}
	if code, _, errs := hookRun(t, pkg, event(t, "Bash", write), "--point", "outward_write", "--profile", with); code != 0 || errs != "" {
		t.Errorf("unknown dialect leaves the position unjudged: %d %q", code, errs)
	}
	if code, _, _ := hookRun(t, pkg, event(t, "Bash", map[string]any{"command": "echo " + secret}), args...); code != 2 {
		t.Errorf("unknown dialect still judges the secret: %d", code)
	}
	testpkg.Must(t, os.WriteFile(profile, saved, 0o600))
	code, _, errs := hookRun(t, pkg, event(t, "Bash", map[string]any{"command": "echo 'x > src/a"}), "--point", "outward_write", "--profile", with)
	if code != 2 || !strings.Contains(errs, "cannot be read") {
		t.Errorf("unbalanced quotes: %d %q", code, errs)
	}
}

const marker = "light-factory refused: "

// launchEnv sets or clears the launch fields of a stage of the request the walks below build: set, the hook binds by them; clear,
// the next command is the person's.
func launchEnv(t *testing.T, on bool) {
	t.Helper()
	for k, v := range map[string]string{"FACTORY_KIND": "performer", "FACTORY_STAGE": "free_plan", "FACTORY_ATTEMPT": "free_plan/0/1"} {
		t.Setenv(k, v)
		if !on {
			testpkg.Must(t, os.Unsetenv(k))
		}
	}
}

// walkWorld is a project holding a git repository with src/a.go and a request whose stage is running; hookWrite is the hook's verdict
// on the agent writing the product file (exit code and stderr).
func walkWorld(t *testing.T, id string) (pkg, profile, record string, hookWrite func() (int, string)) {
	t.Helper()
	pkg, _ = fixture(t)
	project := testpkg.Ok(os.Getwd())(t)
	record = filepath.Join(project, ".light-factory", "free", id)
	rows := `{"kind":"start","mode":"live"}` + "\n" + `{"kind":"road","road":"led"}` + "\n" + `{"kind":"stage_start","stage":"free_plan","group":0,"attempt":1,"brief":"b.md"}` + "\n"
	testpkg.Must(t, os.MkdirAll(filepath.Join(record, "evidence"), 0o700))
	testpkg.Must(t, os.WriteFile(filepath.Join(record, "stages.jsonl"), []byte(rows), 0o600))
	testpkg.Must(t, os.MkdirAll(filepath.Join(project, "src"), 0o700))
	testpkg.Must(t, os.MkdirAll(filepath.Join(project, ".git"), 0o700))
	testpkg.Must(t, os.WriteFile(filepath.Join(project, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(project, "src", "a.go"), []byte("package a"), 0o600))
	onboarded(t)
	profile, _ = testpkg.HostIDs(t, pkg)
	product := map[string]any{"file_path": filepath.Join(project, "src", "a.go"), "content": "x"}
	return pkg, profile, record, func() (int, string) {
		code, _, errs := hookRun(t, pkg, event(t, "Write", product), "--point", "outward_write", "--profile", profile)
		return code, errs
	}
}

// TestAskDoorWalked (finding 2 of t-10758IMT; RULES: a test opens every door a refusal names): the refused product write names the
// place of the question file and `free ask --ban write`; the agent writes the question there (the hook lets it), asks, the person
// answers `allow`, and the same write then exits 0.
func TestAskDoorWalked(t *testing.T) {
	id := "r-door1"
	pkg, profile, record, hookWrite := walkWorld(t, id)
	launchEnv(t, true)
	code, door := hookWrite()
	if code != 2 || !strings.Contains(door, "free/<task>/evidence/<name>.md") || !strings.Contains(door, "free ask --task <id> --ban write") {
		t.Fatalf("the door: %d %q", code, door)
	}
	question := filepath.Join(record, "evidence", "q.md") // <name> = q, the place the door names
	if c, _, errs := hookRun(t, pkg, event(t, "Write", map[string]any{"file_path": question, "content": "May I write the tests?"}), "--point", "outward_write", "--profile", profile); c != 0 {
		t.Fatalf("the place the door names is refused: %d %q", c, errs)
	}
	testpkg.Must(t, os.WriteFile(question, []byte("May I write the tests?"), 0o600))
	invoke(t, pkg, 0, "free", "ask", "--task", id, "--blocks", "the tests", "--file", question, "--ban", "write", "--glob", "src/**")
	if code, _ = hookWrite(); code != 2 {
		t.Errorf("a question asked opens nothing: %d", code)
	}
	launchEnv(t, false)
	invoke(t, pkg, 0, "free", "said", "--task", id, "--question", "1", "--option", "allow")
	launchEnv(t, true)
	if code, door = hookWrite(); code != 0 {
		t.Errorf("after her allow: %d %q", code, door)
	}
}

// TestStopDoorWalked (finding 2): on a session-bound request the refused write names `free resume --choice stop`; run, it ends the
// request and the same call exits 0 (the session is then bound to nothing).
func TestStopDoorWalked(t *testing.T) {
	id := "r-0a1b2c3d"
	pkg, profile, _, hookWrite := walkWorld(t, id)
	var row struct {
		From string `json:"session_id_from"`
	}
	testpkg.Must(t, json.Unmarshal(testpkg.Ok(os.ReadFile(filepath.Join(pkg, "data", "hosts", profile+".yaml")))(t), &row))
	t.Setenv("FACTORY_HOST_PROFILE", profile)
	t.Setenv(strings.TrimPrefix(row.From, "env:"), "S") // the person's command runs in the chat's own session, so its stop closes that session's request
	start := `{"kind":"free_start","at":"2026-12-21T10:00:00Z","session":"S","request":"` + id + `","ticket":"LOCAL-1","ticket_by":"assigned"}` + "\n"
	testpkg.Must(t, os.MkdirAll(filepath.Join(".light-factory", "requests"), 0o700))
	testpkg.Must(t, os.WriteFile(filepath.Join(".light-factory", "requests", "journal.jsonl"), []byte(start), 0o600))
	code, door := hookWrite()
	if code != 2 || !strings.Contains(door, "free resume --task "+id+" --choice stop") {
		t.Fatalf("the door: %d %q", code, door)
	}
	invoke(t, pkg, 0, "free", "resume", "--task", id, "--choice", "stop")
	if code, door = hookWrite(); code != 0 {
		t.Errorf("after the stop: %d %q", code, door)
	}
}

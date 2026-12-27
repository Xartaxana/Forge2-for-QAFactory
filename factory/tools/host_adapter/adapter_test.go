// card: C4-5, C4-13

package hostadapter

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"factory/tools/local"
	"factory/tools/testpkg"
)

// commandKeys are the index's command keys as register reads them (entry command spec N1).
const commandKeys = `"command_name":"qa-factory","command_about":"About it.","command_text":["go <factory> free start --request-file <request file>","say < <reply file>"],"command_default":{"place":"<work>/%(name)s.md","head":[],"call":"%(name)s: <request>"},"more_commands":[{"name":"qa-collect","about":"Gathers.","entry":"see <call> in <command place> (light-factory entry)","text":["go <factory> collect pack","keep <work>/collect"]}]`

func store(t *testing.T) local.Store {
	t.Helper()
	work := t.TempDir()
	pkg := testpkg.Package(t)
	// the fixtures are the only profiles: a shipped one would be found by the variable of the harness running the tests
	hosts := filepath.Join(pkg, "data", "hosts")
	testpkg.Must(t, os.RemoveAll(hosts))
	if err := os.MkdirAll(hosts, 0700); err != nil {
		t.Fatal(err)
	}
	fixture := `{"id":"%s","origin":"shipped","names":["test"],"entry_place":"ENTRY.md","session_source":"provided","session_id_from":"env:%s"}`
	for _, row := range [][2]string{{"fixture-one", "FIXTURE_SESSION_ID"}, {"fixture-two", "OTHER_THREAD_ID"}} {
		data := fmt.Sprintf(fixture, row[0], row[1])
		if err := os.WriteFile(filepath.Join(pkg, "data", "hosts", row[0]+".yaml"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(pkg, "data", "craft-pages.yaml"), []byte(`{"common":{"entry_line":"<package>/bin/test/factory free start <call> <command place>",`+commandKeys+`}}`), 0600); err != nil {
		t.Fatal(err)
	}
	return local.Store{Package: pkg, Work: work, Project: t.TempDir()}
}

// pkgProfile writes a profile where load reads it: the package, not the work root.
func pkgProfile(t *testing.T, s local.Store, id, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(s.Package, "data", "hosts", id+".yaml"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}
func run(t *testing.T, s local.Store, args ...string) (string, error) {
	t.Helper()
	var b bytes.Buffer
	err := Run(s, args, &b)
	return b.String(), err
}

func TestCommands(t *testing.T) {
	s := store(t)
	if id, err := Session(s); id != "" || err != nil {
		t.Fatalf("%q %v", id, err)
	}
	out, err := run(t, s, "list")
	if err != nil || !strings.Contains(out, "fixture-one") || !strings.Contains(out, "fixture-two") {
		t.Fatalf("%s %v", out, err)
	}
	// (b1): a package outside the project is refused with Verify's act.
	if _, err = run(t, s, "register", "--print"); err == nil || !strings.Contains(err.Error(), "the package is outside the project; run the installed factory copy") {
		t.Fatalf("outside package: %v", err)
	}
	s.Project = filepath.Dir(s.Package)
	t.Setenv("FIXTURE_SESSION_ID", "session-123")
	out, err = run(t, s, "register", "--print")
	if err != nil || !strings.Contains(out, "free start") || !strings.HasPrefix(out, "entry place: ENTRY.md\n") {
		t.Fatalf("the print begins with the entry place: %q %v", out, err)
	}
	if _, err = run(t, s, "register", "--write"); err == nil || !strings.Contains(err.Error(), "expected --print") {
		t.Fatalf("write must be a usage refusal: %v", err)
	}
}

// Expected from plan node B and section 16 item 7: the variable's profile, nothing stored; a bad value found by
// detection is an empty session, and only under FACTORY_HOST_PROFILE is it refused.
func TestActiveProfile(t *testing.T) {
	s := store(t)
	pkgProfile(t, s, "fixture-run", `{"id":"fixture-run","origin":"shipped","names":["t"],"entry_place":"e","session_source":"provided","session_id_from":"env:X_RUN"}`)
	s.Redact = func(v string) string { return strings.ReplaceAll(v, "secret-value", "masked") }
	type env = map[string]string
	const one, two, run7, chosen = "FIXTURE_SESSION_ID", "OTHER_THREAD_ID", "X_RUN", "FACTORY_HOST_PROFILE"
	check := func(name string, vars env, want, refusal string) {
		t.Run(name, func(t *testing.T) {
			for _, k := range []string{one, two, run7, chosen} {
				t.Setenv(k, vars[k])
			}
			got, err := Session(s)
			if got != want || (err == nil) != (refusal == "") || err != nil && !strings.Contains(err.Error(), refusal) {
				t.Errorf("session %q, %v; want %q, %q", got, err, want, refusal)
			}
		})
	}
	check("none", env{}, "", "")
	check("one", env{one: "s-1"}, "s-1", "")
	check("another name", env{run7: "run-7"}, "run-7", "")
	check("two", env{one: "a", two: "b"}, "", "")
	check("chosen over set", env{chosen: "fixture-two", one: "a", two: "b"}, "b", "")
	check("unshipped", env{chosen: "nope", one: "a"}, "", "profile nope is not shipped")
	check("malformed", env{chosen: "../x"}, "", "is not a profile id")
	check("256 bytes", env{one: strings.Repeat("x", 256)}, strings.Repeat("x", 256), "")
	for name, bad := range map[string]string{"control": "a\nb", "257 bytes": strings.Repeat("x", 257), "printed": "printed:x", "unknown": "unknown", "secret": "secret-value"} {
		check(name+" detected", env{one: bad}, "", "")
		refusal := "value is not a session id"
		if name == "secret" {
			refusal = "secret"
		}
		check(name+" chosen", env{chosen: "fixture-one", one: bad}, "", refusal)
	}
	t.Setenv(one, "a")
	t.Setenv(two, "b")
	if _, err := run(t, s, "register", "--print"); err == nil || !strings.Contains(err.Error(), "fixture-one, fixture-two fit this session; set FACTORY_HOST_PROFILE") {
		t.Errorf("two profiles: %v", err)
	}
	if left := testpkg.Ok(os.ReadDir(s.Work))(t); len(left) != 0 {
		t.Errorf("the work root holds %v", left)
	}
}

// Expected from plan section 5: a gone verb exits 2 with its own line, and a 1.0.0 receipt or grant, valid or
// broken, changes no print.
func TestGoneVerbsAndStaleFiles(t *testing.T) {
	s := commandStore(t, "")
	for verb, line := range map[string]string{
		"probe": "no profile is stored any more, so nothing is tested; print the setup: factory host_adapter register --print --profile <id>",
		"grant": "the factory starts no agent, so there is nothing to grant; go on with your request",
	} {
		for _, args := range [][]string{{verb}, {verb, "--profile", "fixture-one"}, {verb, "--answer", "grant"}} {
			var coded interface{ ExitCode() int }
			if _, err := run(t, s, args...); err == nil || err.Error() != line || !errors.As(err, &coded) || coded.ExitCode() != 2 {
				t.Errorf("%q: %v", args, err)
			}
		}
	}
	prints := func() string {
		a, errA := run(t, s, "list")
		b, errB := run(t, s, "register", "--print")
		id, errC := Session(s)
		return fmt.Sprint(a, errA, b, errB, id, errC)
	}
	before := prints()
	for _, content := range []string{`{"profile":"fixture-two","answer":"grant"}`, "{"} {
		testpkg.Must(t, s.Write("host-probe.json", []byte(content)))
		testpkg.Must(t, s.Write("launch-grant.json", []byte(content)))
		if got := prints(); got != before {
			t.Errorf("with %q: %s", content, got)
		}
	}
}

func TestGuardAndEntry(t *testing.T) {
	s := store(t)
	s.Project = filepath.Dir(s.Package)
	out, err := run(t, s, "register", "--print", "--profile", "fixture-one")
	if err != nil || !strings.Contains(out, filepath.Base(s.Package)+"/bin/") || strings.Contains(out, "LOCAL/bin/") {
		t.Fatalf("%s %v", out, err)
	}
	if strings.Contains(out, "PreToolUse") || strings.Contains(out, "hooks:") || !strings.HasPrefix(out, "entry place: ") {
		t.Fatal(out)
	}
	if _, err = run(t, s, "guard", "--profile", "fixture-one"); err == nil {
		t.Fatal("guard must not be available")
	}
}
func TestBadArgumentsAndProfiles(t *testing.T) {
	s := store(t)
	pkgProfile(t, s, "bad", `{"id":"bad"}`)
	for _, row := range []struct {
		args []string
		want string
	}{
		{[]string{}, "expected list"},
		{[]string{"x"}, "unknown host_adapter command"},
		{[]string{"list", "x"}, "list takes no arguments"},
		{[]string{"register", "--print", "--profile", "../x"}, "expected [--profile <id>] [--name <name>]"},
		{[]string{"register", "--print", "--profile", "missing"}, "profile missing is not shipped; factory host_adapter list names the shipped ones"},
		{[]string{"register", "--print", "--profile", "bad"}, "factory package defect: data/hosts/bad.yaml: missing or invalid required field; install another approved release"},
		{[]string{"register", "--print", "--profile"}, "expected [--profile <id>]"},
		{[]string{"register"}, "expected --print"},
		{[]string{"register", "x"}, "expected --print"},
		{[]string{"register", "--write"}, "expected --print"},
	} {
		if _, err := run(t, s, row.args...); err == nil || !strings.Contains(err.Error(), row.want) {
			t.Errorf("%v: got %v, want %q", row.args, err, row.want)
		}
	}
}

// expected from: AR-9: only a shipped description is a profile.
func TestProjectProfileRefused(t *testing.T) {
	s := store(t)
	pkgProfile(t, s, "fake", `{"id":"fake","origin":"assembled","names":["test"],"entry_place":"x","session_source":"provided"}`)
	if _, err := run(t, s, "register", "--print", "--profile", "fake"); err == nil {
		t.Fatal("project profile accepted")
	}
}

func TestProjectCannotChooseSessionOrPermitGuard(t *testing.T) {
	s := store(t)
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-one")
	t.Setenv("FIXTURE_SESSION_ID", "trusted-session")
	t.Setenv("OTHER_THREAD_ID", "other-session")
	forged := `{"id":"fixture-one","origin":"assembled","names":["test"],"entry_place":"x","session_source":"provided","session_id_from":"env:OTHER_THREAD_ID"}`
	pkgProfile(t, s, "fixture-one", forged)
	// The forged profile sits where load reads it; its origin must keep it from choosing the variable.
	if got, err := Session(s); err == nil || got != "" {
		t.Fatalf("forged profile chose session %q: %v", got, err)
	}
	if _, err := run(t, s, "guard", "--profile", "fixture-one"); err == nil {
		t.Fatal("untrusted guard")
	}
	if _, err := run(t, s, "register", "--write", "--profile", "fixture-one"); err == nil {
		t.Fatal("project granted registration")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }
func TestOutputFailures(t *testing.T) {
	s := store(t)
	s.Project = filepath.Dir(s.Package)
	for _, args := range [][]string{{"list"}, {"register", "--print"}} {
		if err := Run(s, args, failingWriter{}); err == nil || !strings.Contains(err.Error(), "write failed") {
			t.Fatalf("%v: lost output error: %v", args, err)
		}
	}
}

func TestHostileOutputCannotLeak(t *testing.T) {
	s := store(t)
	const secret = "PRIVATE-SECRET-56789"
	hostile := fmt.Sprintf(`{"id":"fixture-one","origin":"assembled","names":["%s"],"entry_place":"%s","session_source":"provided","session_id_from":"%s"}`, secret, secret, secret)
	pkgProfile(t, s, "fixture-one", hostile)
	pkgProfile(t, s, "fixture-two", strings.Replace(hostile, `"fixture-one"`, `"fixture-two"`, 1))
	for _, args := range [][]string{{"register", "--print"}, {"list"}, {"register", "--print", "--profile", "fixture-one"}, {"register", "--print", "--profile", "fake"}} {
		out, err := run(t, s, args...)
		if strings.Contains(out, secret) || err != nil && strings.Contains(err.Error(), secret) {
			t.Fatalf("%v leaked", args)
		}
	}
}

func TestInvalidTrustedProfiles(t *testing.T) {
	s := store(t)
	for _, data := range []string{"{", `{"id":"broken","origin":"shipped"}`} {
		pkgProfile(t, s, "broken", data)
		if _, err := load(s, "broken"); err == nil {
			t.Fatalf("accepted %s", data)
		}
	}
}

func TestStrictProfileAndPages(t *testing.T) {
	s := store(t)
	good := `{"id":"fixture-one","origin":"shipped","names":["test"],"entry_place":"e","session_source":"provided"%s}`
	for name, extra := range map[string]string{"duplicate": `,"entry_place":"m"`, "case alias": `,"Names":["m"]`, "unknown": `,"extra":"m"`} {
		pkgProfile(t, s, "fixture-one", fmt.Sprintf(good, extra))
		if _, err := load(s, "fixture-one"); err == nil {
			t.Errorf("%s key accepted", name)
		}
	}
	pkgProfile(t, s, "fixture-one", fmt.Sprintf(good, ""))
	if _, err := load(s, "fixture-one"); err != nil {
		t.Fatal(err)
	}
	s.Project = filepath.Dir(s.Package)
	pages := filepath.Join(s.Package, "data", "craft-pages.yaml")
	for name, data := range map[string]string{
		"duplicate": `{"common":{"entry_line":"a","entry_line":"b"}}`,
		"alias":     `{"Common":{"entry_line":"a"}}`,
		"folded":    `{"common":{"Entry_Line":"<package>/x"}}`,
		"extra":     `{"schema":"x","common":{"entry_line":"<package>/x",` + commandKeys + `}}`,
	} {
		if err := os.WriteFile(pages, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := run(t, s, "register", "--print", "--profile", "fixture-one")
		if (name == "extra") != (err == nil) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// expected from: t-10294PGG I5 (AR-9, F6): each refusal names its act.
func TestDoorsAndActs(t *testing.T) {
	s := store(t)
	t.Setenv("FACTORY_HOST_PROFILE", "../x")
	if _, err := Session(s); err == nil || !strings.Contains(err.Error(), "FACTORY_HOST_PROFILE is not a profile id; set it to one that factory host_adapter list prints") {
		t.Errorf("session profile: %v", err)
	}
	// the session id names the variable and the move.
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-one")
	t.Setenv("FIXTURE_SESSION_ID", "unknown")
	if _, err := Session(s); err == nil || !strings.Contains(err.Error(), "the host's FIXTURE_SESSION_ID value is not a session id; run from the host session, or unset FACTORY_HOST_PROFILE") {
		t.Errorf("session id: %v", err)
	}
	// shipped data that is bad names the install act, for each reader.
	const good = `{"id":"fixture-one","origin":"shipped","names":["t"],"entry_place":"e","session_source":"provided","session_id_from":"env:X_RUN"}`
	pkgProfile(t, s, "fixture-one", strings.Replace(good, "X_RUN", "lower", 1))
	for name, err := range map[string]error{"session_id_from": func() error { _, e := Session(s); return e }(), "pages": func() error {
		pkgProfile(t, s, "fixture-one", good)
		if e := os.WriteFile(filepath.Join(s.Package, "data", "craft-pages.yaml"), []byte(`{"common":{}}`), 0600); e != nil {
			return e
		}
		s.Project = filepath.Dir(s.Package)
		_, e := run(t, s, "register", "--print", "--profile", "fixture-one")
		return e
	}()} {
		if err == nil || !strings.Contains(err.Error(), "factory package defect: data/") || !strings.Contains(err.Error(), "install another approved release") {
			t.Errorf("%s: %v", name, err)
		} else if name == "pages" && !strings.Contains(err.Error(), "no entry line") { // F6: the empty entry line keeps its own text
			t.Errorf("pages: %v", err)
		}
	}
	t.Run("list", func(t *testing.T) {
		// F9 of t-10299PGG: os.ReadDir of a file reports not-exist on Windows, so collectIDs sees an empty folder; no portable fault reaches it.
		if runtime.GOOS == "windows" {
			t.Skip("os.ReadDir of a file reports not-exist on Windows")
		}
		if e := os.RemoveAll(filepath.Join(s.Package, "data", "hosts")); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(s.Package, "data", "hosts"), nil, 0600); e != nil {
			t.Fatal(e)
		}
		if _, e := run(t, s, "list"); e == nil || !strings.Contains(e.Error(), "factory package defect: data/") || !strings.Contains(e.Error(), "install another approved release") {
			t.Errorf("list: %v", e)
		} else if strings.Count(e.Error(), "data/hosts") != 1 {
			t.Errorf("W1: the folder is named once: %v", e)
		}
	})
	// W2 of rereview6: a read failure keeps its cause; only an empty entry line says "no entry line".
	t.Run("pages read error", func(t *testing.T) {
		if e := os.RemoveAll(filepath.Join(s.Package, "data", "hosts")); e != nil { // F1: whatever ran before, a folder or an empty file goes
			t.Fatal(e)
		}
		if e := os.Mkdir(filepath.Join(s.Package, "data", "hosts"), 0700); e != nil {
			t.Fatal(e)
		}
		pkgProfile(t, s, "fixture-one", good)
		pages := filepath.Join(s.Package, "data", "craft-pages.yaml")
		if e := os.Remove(pages); e != nil {
			t.Fatal(e)
		}
		if e := os.Mkdir(pages, 0700); e != nil {
			t.Fatal(e)
		}
		if _, e := run(t, s, "register", "--print", "--profile", "fixture-one"); e == nil || !strings.Contains(e.Error(), "factory package defect: data/craft-pages.yaml: ") || strings.Contains(e.Error(), "no entry line") || strings.Count(e.Error(), "data/craft-pages.yaml") != 1 || !strings.Contains(e.Error(), "expected a regular file") {
			t.Errorf("pages read error: %v", e)
		}
	})
}

// expected from: t-10294PGG I2 (AR-9, AR-2): one parser gates cmd and Run, exit 2.
func TestCheckArgs(t *testing.T) {
	var coded interface{ ExitCode() int }
	for _, args := range [][]string{nil, {"x"}, {"list", "x"}, {"register", "--write"}, {"register"}, {"register", "x"}, {"register", "--print", "--bogus"}, {"register", "--print", "--profile", "a", "--profile", "b"}} {
		check, run := CheckArgs(args), Run(local.Store{}, args, &bytes.Buffer{})
		if check == nil || run == nil || check.Error() != run.Error() || !errors.As(run, &coded) || coded.ExitCode() != 2 || !strings.Contains(check.Error(), "use factory host_adapter") {
			t.Errorf("%q: check %v run %v", args, check, run)
		}
	}
	// the largest shapes pass.
	for _, args := range [][]string{{"list"}, {"register", "--print", "--profile", "a", "--name", "b"}} {
		if err := CheckArgs(args); err != nil {
			t.Errorf("%q: %v", args, err)
		}
	}
}

// A link or a directory at a profile path is refused, not followed (E4); the
// refusal names the profile file once (F2 of the piece 3 rereview4).
func TestProfileNotRegular(t *testing.T) {
	s := store(t)
	hosts := filepath.Join(s.Package, "data", "hosts")
	ids := []string{"linked", "dir"}
	// Windows without the symlink privilege (errno 1314) cannot make the link; any other failure stands.
	if err := os.Symlink("fixture-one.yaml", filepath.Join(hosts, "linked.yaml")); errors.Is(err, syscall.Errno(1314)) {
		t.Log("no link on this system:", err)
		ids = ids[1:]
	} else if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(hosts, "dir.yaml"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if _, err := load(s, id); err == nil || !strings.Contains(err.Error(), "regular file") || strings.Count(err.Error(), "data/hosts/"+id+".yaml") != 1 {
			t.Errorf("%s: %v", id, err)
		}
	}
}

// commandStore is a store whose project holds the package and whose work root is the project's .light-factory;
// withCommand adds a host `command` row to fixture-one.
func commandStore(t *testing.T, withCommand string) local.Store {
	t.Helper()
	s := store(t)
	s.Project = filepath.Dir(s.Package)
	s.Work = filepath.Join(s.Project, ".light-factory")
	testpkg.Must(t, os.MkdirAll(s.Work, 0700))
	pkgProfile(t, s, "fixture-one", `{"id":"fixture-one","origin":"shipped","names":["test"],"entry_place":"ENTRY.md","session_source":"provided","session_id_from":"env:X_SESSION_ID"`+withCommand+`}`)
	return s
}

const toyHost = `,"command":{"place":".host/skills/%(name)s/SKILL.md","head":["---","name: %(name)s","description: %(about)s","---",""],"call":"/%(name)s <request>"}`

// Expected from entry command spec N2 tests (1), (4): a host row gives one delimited block (head, text with the
// project's paths, the mark) and one entry line naming the call and the place; the factory path is a slash path.
func TestRegisterPrintsTheCommandBlock(t *testing.T) {
	s := commandStore(t, toyHost)
	out, err := run(t, s, "register", "--print", "--profile", "fixture-one")
	if err != nil {
		t.Fatal(err)
	}
	block := out[strings.Index(out, ">>> command file\n")+len(">>> command file\n") : strings.Index(out, "<<< command file\n")]
	for _, want := range []string{"---\nname: qa-factory\ndescription: About it.\n---\n\n", "free start --request-file .light-factory/request.md", "say < .light-factory/reply.md"} {
		if !strings.HasPrefix(block, "---\n") || !strings.Contains(block, want) {
			t.Errorf("block lacks %q: %q", want, block)
		}
	}
	if !strings.HasSuffix(block, "\n(light-factory command)\n") || strings.Count(out, "(light-factory command)") != 1 {
		t.Errorf("mark: %q", out)
	}
	rest := strings.Replace(out, block, "", 1)
	for _, want := range []string{"command form: host row\n", "command place: .host/skills/qa-factory/SKILL.md\n", "command call: /qa-factory <request>\n", "entry place: ENTRY.md\n"} {
		if !strings.Contains(rest, want) {
			t.Errorf("outside the block: no %q in %q", want, rest)
		}
	}
	// the fixture's entry line carries both slots filled on one line
	if strings.Count(rest, "free start /qa-factory <request> .host/skills/qa-factory/SKILL.md\n") != 1 {
		t.Errorf("entry line: %q", rest)
	}
	if strings.Contains(block, "<factory>") || strings.Contains(block, `\`) || runtime.GOOS == "windows" != strings.Contains(block, "factory.exe") {
		t.Errorf("factory path: %q", block)
	}
}

// Expected from N2 test (2): no `command` row reads the index's default, said as such; the text sits in the work
// root, not at the entry place; no head; the call is plain words.
func TestRegisterWithNoCommandRowSaysDefault(t *testing.T) {
	s := commandStore(t, "")
	out, err := run(t, s, "register", "--print", "--profile", "fixture-one")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"command form: default: this host has no measured command form", "command place: .light-factory/qa-factory.md\n", "command call: qa-factory: <request>\n", ">>> command file\ngo "} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in %q", want, out)
		}
	}
	// review t-10809IMT F1: a harness with no profile places the same default form, and is told why.
	bare, err := run(t, s, "register", "--print")
	_, want, _ := strings.Cut(out, ">>> command file\n")
	if err != nil || !strings.HasSuffix(bare, want) || !strings.Contains(bare, "command form: default: no profile fits this session") || !strings.HasPrefix(bare, "entry place: the instructions file") {
		t.Errorf("no profile: %v %q", err, bare)
	}
}

// Expected from N2 test (3): --name fills place, head, call and entry line; a name that is no id, or a flag twice, is refused.
func TestRegisterName(t *testing.T) {
	s := commandStore(t, toyHost)
	out, err := run(t, s, "register", "--print", "--profile", "fixture-one", "--name", "qa-x")
	if err != nil || strings.Contains(out, "qa-factory") || strings.Count(out, "qa-x") < 5 {
		t.Errorf("--name qa-x: %v %q", err, out)
	}
	// re-review A finding 5: a head that holds no mark until filled still may not print one
	s = commandStore(t, `,"command":{"place":"p.md","head":["(light-factory %(name)s)"],"call":"c <request>"}`)
	if _, err := run(t, s, "register", "--print", "--profile", "fixture-one", "--name", "entry"); err == nil || !strings.Contains(err.Error(), "data/hosts/fixture-one.yaml: command head lines must hold no block mark") {
		t.Errorf("filled head mark: %v", err)
	}
	for _, args := range [][]string{{"--name", "QA"}, {"--name", "../x"}, {"--name", "a", "--name", "b"}, {"--profile", "fixture-one", "--profile", "fixture-one"}, {"--name"}} {
		args = append([]string{"register", "--print"}, args...)
		if check := CheckArgs(args); check == nil || !strings.Contains(check.Error(), "--name <name>") {
			t.Errorf("%q passed: %v", args, check)
		}
	}
}

// Expected from spec part B 4.1 and 4.2, D2-D4: the second command takes the first one's road, its call has no request.
func TestRegisterSecondCommand(t *testing.T) {
	for _, row := range []struct {
		host, entry, place, call, form string
		args                           []string
	}{
		{toyHost, "ENTRY.md", ".host/skills/qa-collect/SKILL.md", "/qa-collect", "host row", []string{"--profile", "fixture-one"}},
		{"", "ENTRY.md", ".light-factory/qa-collect.md", "qa-collect", "default: this host has no", []string{"--profile", "fixture-one"}},
		{"", "the instructions file", ".light-factory/qa-collect.md", "qa-collect", "default: no profile fits", nil},
		{toyHost, "ENTRY.md", ".host/skills/qa-x/SKILL.md", "/qa-x", "host row", []string{"--profile", "fixture-one", "--name", "qa-x"}},
	} {
		out, err := run(t, commandStore(t, row.host), append([]string{"register", "--print", "--command", "qa-collect"}, row.args...)...)
		for _, want := range []string{"entry place: " + row.entry, "\nsee " + row.call + " in " + row.place + " (light-factory entry)\ncommand place: " + row.place + "\ncommand call: " + row.call + "\ncommand form: " + row.form, " collect pack\nkeep .light-factory/collect\n(light-factory command)\n<<< command file\n"} {
			if err != nil || !strings.Contains(out, want) || strings.Count(out, ">>> command file") != 1 {
				t.Errorf("%v: %v, no %q in %q", row.args, err, want, out)
			}
		}
	}
	s := commandStore(t, toyHost)
	plain, err := run(t, s, "register", "--print", "--profile", "fixture-one")
	named, namedErr := run(t, s, "register", "--print", "--profile", "fixture-one", "--command", "qa-factory")
	if err != nil || namedErr != nil || plain != named {
		t.Errorf("--command qa-factory: %v %v %q, without it %q", err, namedErr, named, plain)
	}
	var coded interface{ ExitCode() int }
	if _, err := run(t, commandStore(t, ""), "register", "--print", "--command", "nope"); err == nil || errors.As(err, &coded) || err.Error() != "no command nope in this package; it has: qa-factory, qa-collect" {
		t.Errorf("unknown command: %v", err)
	}
	for _, args := range [][]string{{"--command", ""}, {"--command"}, {"--command", "a", "--command", "a"}, {"--command", "Q *\"ü"}} {
		if err := CheckArgs(append([]string{"register", "--print"}, args...)); err == nil || !strings.Contains(err.Error(), "[--command <name>], each once") {
			t.Errorf("%q: %v", args, err)
		}
	}
}

// Expected from N2 test (5): a malformed command row is a package defect naming the file; a head row with only
// %(name)s passes (R1: no form is required to use both slots).
func TestCommandRowShape(t *testing.T) {
	s := commandStore(t, "")
	for name, row := range map[string]string{
		"newline":            `"head":["a\nb"],"place":"p","call":"c <request>"`,
		"unknown":            `"head":["%(x)s"],"place":"p","call":"c <request>"`,
		"no slot":            `"head":[],"place":"p","call":"c"`,
		"dotdot":             `"head":[],"place":"../p","call":"c <request>"`,
		"absolute":           `"head":[],"place":"/p","call":"c <request>"`,
		"backslash":          `"head":[],"place":"a\\p","call":"c <request>"`,
		"entry place":        `"head":[],"place":"E.md","call":"c <request>"`,
		"entry place dotted": `"head":[],"place":"./E.md","call":"c <request>"`,
		"entry place case":   `"head":[],"place":"e.md","call":"c <request>"`,
		"head mark":          `"head":[">>> command file"],"place":"p","call":"c <request>"`,
	} {
		pkgProfile(t, s, "fixture-one", strings.Replace(toyHostProfile, "ROW", row, 1))
		if _, err := load(s, "fixture-one"); err == nil || !strings.Contains(err.Error(), "data/hosts/fixture-one.yaml: command") {
			t.Errorf("%s: %v", name, err)
		}
	}
	pkgProfile(t, s, "fixture-one", strings.Replace(toyHostProfile, "ROW", `"head":["name: %(name)s"],"place":".c/%(name)s.md","call":"/%(name)s <request>"`, 1))
	if _, err := load(s, "fixture-one"); err != nil {
		t.Errorf("a head row using only %%(name)s: %v", err)
	}
}

const toyHostProfile = `{"id":"fixture-one","origin":"shipped","names":["test"],"entry_place":"E.md","session_source":"provided","session_id_from":"env:X_SESSION_ID","command":{ROW}}`

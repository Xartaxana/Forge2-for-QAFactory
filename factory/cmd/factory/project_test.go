// card: C3-2, C4-14

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"

	"factory/tools/install"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/stop"
	"factory/tools/testpkg"
)

// sessionVar is the session variable a shipped profile file names: the names are the package's data.
func sessionVar(t *testing.T, file string) string {
	t.Helper()
	var p struct {
		From string `json:"session_id_from"`
	}
	testpkg.Must(t, json.Unmarshal(testpkg.Ok(os.ReadFile(file))(t), &p))
	return strings.TrimPrefix(p.From, "env:")
}

// installed makes a project holding the real package, the way an operator does.
func installed(t *testing.T) (string, string) {
	t.Helper()
	t.Setenv("FACTORY_STORY", "") // restored after the test
	testpkg.Must(t, os.Unsetenv("FACTORY_STORY"))
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src := testpkg.Package(t, "craft") // `free start` copies the craft pages into its record
	// the harness running the tests must not be the session of the project under test
	t.Setenv("FACTORY_HOST_PROFILE", "")
	for _, file := range testpkg.Ok(filepath.Glob(filepath.Join(src, "data", "hosts", "*.yaml")))(t) {
		t.Setenv(sessionVar(t, file), "")
	}
	if err = os.MkdirAll(filepath.Join(src, "bin", "t"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(src, "START.md"), []byte("start"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(src, "bin", "t", "factory"), []byte("binary"), 0o600); err != nil {
		t.Fatal(err)
	}
	var digest bytes.Buffer
	if err = install.Run(src, versionLine(), []string{"--digest"}, &digest); err != nil {
		t.Fatal(err)
	}
	sum := strings.TrimSpace(digest.String())
	if err = install.Run(src, versionLine(), []string{"--project", project, "--trust-sha256", sum}, io.Discard); err != nil {
		t.Fatal(err)
	}
	t.Chdir(project)
	return project, filepath.Join(project, ".light-factory", "factory")
}

// invoke runs one command; stdout and stderr land in one buffer, as the source
// helper read them before refusals moved to stderr.
func invoke(t *testing.T, root string, want int, args ...string) string {
	t.Helper()
	var b bytes.Buffer
	stderr = &b
	t.Cleanup(func() { stderr = os.Stderr })
	if code := run(root, args, &b); code != want {
		t.Fatalf("%v: exit %d: %s", args, code, b.String())
	}
	stderr = os.Stderr
	return b.String()
}

// fixture is the installed package in a session of the first shipped profile.
func fixture(t *testing.T) (string, string) {
	t.Helper()
	_, pkg := installed(t)
	profiles, err := filepath.Glob(filepath.Join(pkg, "data", "hosts", "*.yaml"))
	if err != nil || len(profiles) == 0 {
		t.Fatalf("the installed package holds no host profile: %v", err)
	}
	sort.Strings(profiles)
	t.Setenv(sessionVar(t, profiles[0]), "fixture-session")
	var digest bytes.Buffer
	testpkg.Must(t, install.Run(pkg, versionLine(), []string{"--digest"}, &digest))
	return pkg, strings.TrimSpace(digest.String())
}

func TestApprovedStoreAndPrepare(t *testing.T) {
	_, pkg := installed(t)
	// R2 test row 1 (D-87IMT): a real project opens with no approved copy named.
	s, err := openStore(pkg)
	if err != nil || s.Redact == nil {
		t.Fatalf("approved store: %v", err)
	}
	// R1 test row 1 (D-87IMT): a store command waits on no setup step.
	if err = prepare(&s, false, io.Discard); err != nil {
		t.Fatalf("a store command in a fresh project must run: %v", err)
	}
	// the variable is data: the one of the first profile file of the installed package.
	profiles, err := filepath.Glob(filepath.Join(pkg, "data", "hosts", "*.yaml"))
	if err != nil || len(profiles) == 0 {
		t.Fatalf("the installed package holds no host profile: %v", err)
	}
	sort.Strings(profiles)
	t.Setenv(sessionVar(t, profiles[0]), "fixture-session")
	var warn bytes.Buffer
	if err = prepare(&s, false, &warn); err != nil || warn.Len() != 0 {
		t.Fatalf("without records: %v %q", err, warn.String())
	}
	if err = prepare(&s, true, &warn); err != nil || warn.Len() != 0 {
		t.Fatalf("records: %v %q", err, warn.String())
	}
	// Card K2 test row 10: a knowledge file nobody can read stops no journal command; the line says whose secret patterns are
	// not masked (the Lead on t-10801IMT: they live in that file).
	if err = os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte("version: 1\nevents: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = openStore(pkg); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	stderr = &errs
	t.Cleanup(func() { stderr = os.Stderr })
	if code := run(pkg, []string{"journal", "tickets"}, &out); code != 0 || strings.Contains(out.String(), "project knowledge") || strings.Count(errs.String(), "not your own") != 1 {
		t.Fatalf("journal with a broken knowledge file: exit %d out %q err %q", code, out.String(), errs.String())
	}
	out.Reset()
	errs.Reset()
	if code := run(pkg, []string{"knowledge", "list"}, &out); code != 1 || out.Len() != 0 || !strings.Contains(errs.String(), "move knowledge.yaml aside") {
		t.Fatalf("knowledge itself keeps its refusal: exit %d out %q err %q", code, out.String(), errs.String())
	}
}

// I5: the shipped profiles and the entry line are valid on the real installed package.
func TestRegisterOnInstalledPackage(t *testing.T) {
	_, pkg := installed(t)
	profiles, err := filepath.Glob(filepath.Join(pkg, "data", "hosts", "*.yaml"))
	if err != nil || len(profiles) == 0 {
		t.Fatalf("no profile: %v", err)
	}
	var errs bytes.Buffer
	stderr = &errs
	t.Cleanup(func() { stderr = os.Stderr })
	// Every shipped profile: one with no `command` row renders the shipped default (review A finding 2).
	for _, file := range profiles {
		id := strings.TrimSuffix(filepath.Base(file), ".yaml")
		var out bytes.Buffer
		errs.Reset()
		if code := run(pkg, []string{"host_adapter", "register", "--print", "--profile", id}, &out); code != 0 || errs.Len() != 0 || !strings.Contains(out.String(), ".light-factory/factory") {
			t.Fatalf("%s: exit %d out %q err %q", id, code, out.String(), errs.String())
		}
		if id == "claude-code" {
			checkRegisterGolden(t, out.String())
		}
		for _, more := range [][2]string{{"qa-collect", "collect pack"}, {"qa-story", "`.light-factory/factory/START.md`"}} {
			out.Reset()
			if code := run(pkg, []string{"host_adapter", "register", "--print", "--profile", id, "--command", more[0]}, &out); code != 0 || !strings.Contains(out.String(), more[1]) || strings.Count(out.String(), ">>> command file") != 1 {
				t.Fatalf("%s %s: exit %d out %q err %q", id, more[0], code, out.String(), errs.String())
			}
			// W-893CWD: a story starts only by the person's call of its command with their request; qa-collect takes none.
			if strings.Contains(out.String(), "<request>\ncommand form:") != (more[0] == "qa-story") {
				t.Errorf("%s %s: the call and its request: %q", id, more[0], out.String())
			}
		}
	}
}

// checkRegisterGolden compares the shipped claude-code print with the golden kept for N5's test_score.py REG to read
// (review B finding 4); UPDATE_GOLDEN=1 rewrites it. The platform segment is the one machine-bound part of the
// stdout: it is written as linux-amd64 (the package sits at .light-factory in an installed project, so no other part moves).
func checkRegisterGolden(t *testing.T, out string) {
	t.Helper()
	platform := runtime.GOOS + "-" + runtime.GOARCH
	out = strings.ReplaceAll(strings.ReplaceAll(out, platform+"/factory.exe", "linux-amd64/factory"), platform+"/factory", "linux-amd64/factory")
	checkGolden(t, "register-claude-code.golden", out)
}

// checkGolden is the one compare-or-rewrite of a golden under tools/host_adapter/testdata (L-494LOQ).
func checkGolden(t *testing.T, name, out string) {
	t.Helper()
	_, here, _, _ := runtime.Caller(0) // the test has changed directory by now
	golden := filepath.Join(filepath.Dir(here), "..", "..", "tools", "host_adapter", "testdata", name)
	if os.Getenv("UPDATE_GOLDEN") != "" {
		testpkg.Must(t, os.WriteFile(golden, []byte(out), 0o644))
	}
	if want := testpkg.Ok(os.ReadFile(golden))(t); string(want) != out {
		t.Errorf("%s differs from %s (UPDATE_GOLDEN=1 rewrites):\n%s", name, golden, out)
	}
}

// L-494LOQ: the real `knowledge list` stdout, kept for test_score.py CTX to read (arm.py FENCE and COMMON cut it).
func TestKnowledgeListGolden(t *testing.T) {
	project, pkg := installed(t)
	var out, errs bytes.Buffer
	stderr = &errs
	t.Cleanup(func() { stderr = os.Stderr })
	testpkg.Must(t, os.WriteFile(filepath.Join(project, "README"), []byte("x"), 0o600))
	if code := run(pkg, []string{"knowledge", "add", "--text", "row one", "--source", "found:README", "--scope", "project"}, &out); code != 0 {
		t.Fatalf("add: exit %d err %q", code, errs.String())
	}
	out.Reset()
	if code := run(pkg, []string{"knowledge", "list"}, &out); code != 0 {
		t.Fatalf("list: exit %d err %q", code, errs.String())
	}
	checkGolden(t, "knowledge-list.golden", out.String())
}

// expected from: t-10294PGG I3 (AR-9, g4 finding 12): a mistyped argument gets the command's form, exit 2,
// empty stdout, before any project opens. The walk fails for a later command with no check (S6).
func TestUsageBeforeStore(t *testing.T) {
	t.Chdir(t.TempDir())
	var errs bytes.Buffer
	stderr = &errs
	t.Cleanup(func() { stderr = os.Stderr })
	type row struct {
		args []string
		want string
	}
	var rows []row
	for _, c := range commands() {
		rows = append(rows, row{[]string{c.name, "--bogus"}, "use factory " + c.usage})
	}
	rows = append(rows, []row{{[]string{"journal", "tickets", "--bogus"}, "use factory journal"}, {[]string{"journal", "refile"}, "use factory journal"},
		{[]string{"knowledge", "get"}, "use factory knowledge"}, {[]string{"knowledge", "list", "--x"}, "use factory knowledge"},
		{[]string{"host_adapter", "probe", "--profile", "x"}, "factory host_adapter register --print --profile <id>"},
		{[]string{"host_adapter", "grant", "--answer", "grant"}, "the factory starts no agent, so there is nothing to grant"}, {[]string{"host_adapter", "register", "--bogus"}, "use factory host_adapter"},
		{[]string{"install", "--bogus"}, "use factory install"}, {[]string{"install", "--digest", "extra"}, "use factory install"},
		{[]string{"version", "x"}, "use factory version"},
		{[]string{"nosuch"}, "usage: factory journal"}, {[]string{"hook", "--point", "x"}, "usage: factory journal"}, {nil, "usage: factory version"},
		// story-code-out spec, Edges: a verb that left answers as any unknown command.
		{[]string{"exit_check", "--story", "S-1"}, "usage: factory version"}}...)
	for _, r := range rows {
		errs.Reset()
		var out bytes.Buffer
		if code := run("../..", r.args, &out); code != 2 || out.Len() != 0 || !strings.Contains(errs.String(), r.want) {
			t.Errorf("%v: exit %d out %q err %q", r.args, code, out.String(), errs.String())
		}
	}
	// at the edge: the largest accepted shapes still reach the store, now refused on stderr.
	for _, args := range [][]string{{"journal", "tickets"}, {"knowledge", "list", "--all"}, {"host_adapter", "register", "--print", "--profile", "x"}} {
		var out bytes.Buffer
		errs.Reset()
		if code := run("../..", args, &out); code != 1 || out.Len() != 0 || !strings.Contains(errs.String(), "no root") {
			t.Errorf("%v: exit %d out %q err %q", args, code, out.String(), errs.String())
		}
	}
}

// onboarded is this package's one marker call (N3 item 11): `free start` refuses a project the factory has not got to know, so a
// test that starts a request through the binary calls it first. It writes the marker into the project's own store.
func onboarded(t *testing.T) {
	t.Helper()
	root := testpkg.Ok(os.Getwd())(t) // the installed project, where `fixture` changed to
	testpkg.Must(t, knowledge.MarkOnboarded(local.Store{Project: root, Work: filepath.Join(root, ".light-factory")}, "r-onboarding"))
}

// freeStart runs `free start` over a request file and returns what it printed (NE: the one entry of a free request).
func freeStart(t *testing.T, root string, want int, extra ...string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "request.txt")
	if err := os.WriteFile(file, []byte("check the login page"), 0o600); err != nil {
		t.Fatal(err)
	}
	return invoke(t, root, want, append([]string{"free", "start", "--request-file", file}, extra...)...)
}

// Expected from card K2 test rows 2 and 10: the factory's own ticket is LOCAL-1 with no knowledge file and with a broken one,
// and a broken one is named at the start for the secret patterns it holds; the knowledge slot of a brief names it with the move
// that works.
func TestAssignedTicketNeedsNoKnowledge(t *testing.T) {
	for _, store := range []string{"", `{"version":2,"events":[]}`} {
		root, _ := fixture(t)
		var extra []string
		if store == "" {
			extra = []string{"--onboard"} // an empty project is onboarded first
		} else {
			testpkg.Must(t, os.WriteFile(filepath.Join(".light-factory", "knowledge.yaml"), []byte(store), 0o600))
		}
		got := freeStart(t, root, 0, extra...)
		if !strings.Contains(got, "LOCAL-1 (assigned)") || strings.Contains(got, "not your own") != (store != "") {
			t.Fatalf("store %q: %s", store, got)
		}
		if store == "" {
			continue
		}
		id := regexp.MustCompile(`request (r-[0-9a-f]+)`).FindStringSubmatch(got)
		next := invoke(t, root, 0, "free", "next", "--task", id[1])
		file := regexp.MustCompile(`Brief: (\S+)`).FindStringSubmatch(next)
		brief := string(testpkg.Ok(os.ReadFile(file[1]))(t))
		if !strings.Contains(brief, "project knowledge: unavailable") || !strings.Contains(brief, "move knowledge.yaml aside") {
			t.Fatalf("brief: %s", brief)
		}
	}
}

// Expected from C3-2 K20 and NE: one start through `free start`, no host line in it, the request's
// ticket kept on reread; a missing receipt refuses.
func TestInstalledRequest(t *testing.T) {
	root, digest := fixture(t)
	onboarded(t)
	first := freeStart(t, root, 0)
	id := regexp.MustCompile("request (r-[a-f0-9]{8}) started").FindStringSubmatch(first)
	if len(id) != 2 || !strings.Contains(first, "LOCAL-1 (assigned)") || strings.Contains(first, "UNPROVEN") {
		t.Fatalf("missing start: %s", first)
	}
	invoke(t, root, 0, "journal", "refile", "--request", id[1], "--to", "PROJ-7")
	if again := invoke(t, root, 0, "journal", "tickets"); !strings.Contains(again, "PROJ-7") {
		t.Fatal(again)
	}
	checkStarts(t, 1)
	// no variable names the package now: with the receipt gone the store refuses with the install door, and the receipt restores it.
	receipt := filepath.Join(".light-factory", "install.json")
	testpkg.Must(t, os.Remove(receipt))
	if got := freeStart(t, root, 1); !strings.Contains(got, "factory install --project") {
		t.Fatalf("no receipt: %s", got)
	}
	testpkg.Must(t, os.WriteFile(receipt, []byte(`{"tree":"`+digest+`"}`), 0o600))
	invoke(t, root, 2, "journal", "refile", "--request", id[1])
	t.Setenv("FACTORY_STORY", "")
	freeStart(t, root, 1)
	// F1: a differing session ticket refuses naming the flag `free start` takes; nothing is started.
	t.Setenv("FACTORY_STORY", "QA-1")
	if got := freeStart(t, root, 1, "--ticket", "QA-2"); !strings.Contains(got, "--ticket QA-1") || strings.Contains(got, "--story") {
		t.Errorf("differing ticket: %s", got)
	}
	if err := os.Unsetenv("FACTORY_STORY"); err != nil {
		t.Fatal(err)
	}
	checkStarts(t, 1)
}

func checkStarts(t *testing.T, n int) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(".light-factory", "requests", "journal.jsonl"))
	if err != nil || strings.Count(string(b), "free_start") != n {
		t.Fatalf("starts: %s %v", b, err)
	}
}

// Expected from plan node C (W-699IMT, D-89IMT: the factory starts no agent): a caller with the launch variables set works
// like any other.
func TestLaunchVariablesRefuseNothing(t *testing.T) {
	root, _ := fixture(t)
	onboarded(t)
	t.Setenv("FACTORY_KIND", "worker")
	t.Setenv("FACTORY_ATTEMPT", "")
	t.Setenv("FACTORY_STORY", "QA-1")
	id := regexp.MustCompile("r-[a-f0-9]{8}").FindString(freeStart(t, root, 0))
	for _, args := range [][]string{{"journal", "tickets"}, {"journal", "refile", "--request", id, "--to", "QA-1"}, {"host_adapter", "list"}, {"dashboard", "page"}} {
		invoke(t, root, 0, args...)
	}
}

// Expected from spec r7 items 3 and 6 and S10: the wiring reaches the binary: a row citing their recorded answer is stored by the binary's
// `knowledge set` after `free said` wrote the answer, and read back; without the answer file the same write is refused (the control: a
// build with no wiring would refuse both).
func TestHerAnswerReadsThroughTheBinary(t *testing.T) {
	root, _ := fixture(t)
	onboarded(t)
	id := regexp.MustCompile("request (r-[a-f0-9]{8}) started").FindStringSubmatch(freeStart(t, root, 0))
	if len(id) != 2 {
		t.Fatal("no request id")
	}
	dir := filepath.Join(".light-factory", "free", id[1], "questions")
	q := `{"id":1,"stage":"free_plan","blocks":"x","text":"Raise?"}`
	for name, text := range map[string]string{"1.json": q, "1.answer.md": "### reply 1\nyes, logs may be read\n"} {
		if err := os.MkdirAll(dir, 0o700); err != nil || os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600) != nil {
			t.Fatal(name, err)
		}
	}
	cite := []string{"knowledge", "set", "areas", "--value", "web, admin", "--source", "answer:" + id[1] + "/1"}
	invoke(t, root, 0, cite...)
	if got := invoke(t, root, 0, "knowledge", "list"); !strings.Contains(got, "areas: web, admin (their answer)") {
		t.Fatalf("their answer: %s", got)
	}
	if err := os.Remove(filepath.Join(dir, "1.answer.md")); err != nil {
		t.Fatal(err)
	}
	if got := invoke(t, root, 1, append(cite[:3:3], "--value", "other", "--source", "answer:"+id[1]+"/1")...); !strings.Contains(got, "no answer to cite") {
		t.Fatalf("no answer file: %s", got)
	}
}

// Expected from L-450PGG: a pattern they answered into secret_patterns reaches s.Redact (the shipped table leaves the probe), an invalid
// one refuses with its door, and an unreadable knowledge file keeps the shipped table with no refusal.
func TestAnsweredSecretPatternReachesRedactor(t *testing.T) {
	project, pkg := installed(t)
	probe := "lead " + "zzq" + "-4417-" + "proj" + " tail"
	know := filepath.Join(project, ".light-factory", "knowledge.yaml")
	write := func(value string) {
		row := `{"kind":"set","seq":1,"key":"secret_patterns","value":"` + value + `","source":"answer:T1/1","by":"session"}`
		testpkg.Must(t, os.WriteFile(know, []byte(`{"version":1,"events":[`+row+`]}`), 0o600))
	}
	open := func() (local.Store, error) { return openStore(pkg) }
	if s, err := open(); err != nil || s.Redact(probe) != probe {
		t.Fatalf("no knowledge file: the shipped table must leave the probe: %v %q", err, s.Redact(probe))
	}
	write("none")
	if s, err := open(); err != nil || s.Redact(probe) != probe {
		t.Fatalf("value none: %v", err)
	}
	write(`zzq-[0-9]{4}-proj`)
	if s, err := open(); err != nil || strings.Contains(s.Redact(probe), "4417") {
		t.Fatalf("answered pattern not applied: %v", err)
	}
	write(`zzq-[`)
	if _, err := open(); err == nil || !strings.Contains(err.Error(), "invalid project pattern") || !strings.Contains(err.Error(), "move knowledge.yaml aside") || !strings.Contains(err.Error(), "knowledge set secret_patterns --value") {
		t.Fatalf("invalid pattern: %v", err)
	}
	testpkg.Must(t, os.WriteFile(know, []byte("version: 1\nevents: []\n"), 0o600))
	if s, err := open(); err != nil || s.Redact(probe) != probe {
		t.Fatalf("unreadable knowledge: %v", err)
	}
}

// split runs one command with stdout and stderr apart.
func split(t *testing.T, root string, args ...string) (code int, out, errs string) {
	t.Helper()
	var o, e bytes.Buffer
	stderr = &e
	code = run(root, args, &o)
	stderr = os.Stderr
	return code, o.String(), e.String()
}

// Spec r4 rows 1, 2 and 12: under a stop only the listed commands run, a refused one writes nothing, its door opens.
func TestStopHoldsEveryCommand(t *testing.T) {
	root, _ := fixture(t)
	onboarded(t)
	id := regexp.MustCompile("r-[a-f0-9]{8}").FindString(freeStart(t, root, 0))
	file := filepath.Join(t.TempDir(), "words.txt")
	testpkg.Must(t, os.WriteFile(file, []byte("yes"), 0o600))
	type list struct {
		args  []string
		works bool
	}
	to := func(works bool, args ...string) list { return list{args, works} }
	lists := map[string][]list{
		"version":      {to(true)},
		"install":      {to(true, "--digest")},
		"host_adapter": {to(false, "list")},
		"knowledge":    {to(false, "list")},
		"journal":      {to(true, "tickets"), to(false, "refile", "--request", id, "--to", "QA-9"), to(false, "remind", "--days", "3")},
		"collect":      {to(false, "words", "--file", file), to(false, "pack")},
		"free": {to(true, "status"), to(true, "status", "--task", id), to(false, "start", "--request-file", file), to(false, "next", "--task", id),
			to(false, "resume", "--task", id, "--choice", "stop"), to(false, "said", "--task", id, "--question", "1", "--file", file),
			to(false, "ask", "--task", id, "--blocks", "x", "--file", file), to(false, "ceiling", "--set", "stages=50", "--task", id)},
		"dashboard": {to(false, "page"), to(false, "page", "--end"), to(false, "archive", id)},
		"record":    {to(false, "add", "--task", id, "--file", file), to(false, "stale", "--task", id, "--id", "RUN-1", "--reason", "x")},
		"stop":      {to(true), to(true, "--lift")},
	}
	for _, c := range commands() {
		if len(lists[c.name]) == 0 {
			t.Fatalf("%s: a command with no argument lists in this walk", c.name)
		}
		for _, l := range lists[c.name] {
			testpkg.Must(t, c.check(l.args))
			invoke(t, root, 0, "stop")
			line, _ := stop.Standing(".light-factory")
			before := testpkg.Snapshot(t, ".light-factory")
			code, out, errs := split(t, root, append([]string{c.name}, l.args...)...)
			switch {
			case l.works && (code != 0 || c.name == "free" && !strings.Contains(out, id)):
				t.Errorf("%s %v must work: %d %q %q", c.name, l.args, code, out, errs)
			case !l.works && (code != 1 || out != "" || errs != line+"\n"):
				t.Errorf("%s %v must be refused: %d %q %q", c.name, l.args, code, out, errs)
			case !l.works && !maps.Equal(before, testpkg.Snapshot(t, ".light-factory")):
				t.Errorf("%s %v wrote under a stop", c.name, l.args)
			}
		}
	}
	invoke(t, root, 0, "stop")
	_, _, errs := split(t, root, "free", "next", "--task", id)
	invoke(t, root, 0, strings.Fields(regexp.MustCompile(`factory (stop --lift)`).FindStringSubmatch(errs)[1])...) // no door in the refusal: the index fails the test
	if got := invoke(t, root, 0, "free", "next", "--task", id); !strings.Contains(got, "Brief: ") {
		t.Fatalf("after the lift: %s", got)
	}
	// row 7: stop depends on no receipt and no knowledge file
	testpkg.Must(t, os.Remove(filepath.Join(".light-factory", "install.json")))
	testpkg.Must(t, os.WriteFile(filepath.Join(".light-factory", "knowledge.yaml"), []byte("broken"), 0o600))
	invoke(t, root, 0, "stop")
	invoke(t, root, 0, "stop", "--lift")
}

// Spec r4 row 16: the look is at the install's target, not at the current folder.
func TestInstallSaysTheStop(t *testing.T) {
	pkg, digest := fixture(t)
	project := testpkg.Ok(os.Getwd())(t)
	work := filepath.Join(project, ".light-factory")
	release := t.TempDir()
	testpkg.Must(t, os.CopyFS(release, os.DirFS(pkg)))
	invoke(t, pkg, 0, "stop")
	line, _ := stop.Standing(work)
	t.Chdir(t.TempDir())
	for _, want := range []string{line + "\n", ""} {
		code, out, errs := split(t, release, "install", "--project", project, "--trust-sha256", digest)
		if _, stands := stop.Standing(work); code != 0 || !strings.HasPrefix(out, "install: replaced") || errs != want || stands != (want != "") {
			t.Fatalf("want %q: %d %q %q %v", want, code, out, errs, stands)
		}
		testpkg.Must(t, os.RemoveAll(filepath.Join(work, "stopped.json")))
	}
}

// Expected from spec collect-phase4 2.1 and 3 item 6: the program wires the counter, so a pack holds the started request;
// a request with no plan has the route word `unknown`.
func TestPackCarriesRequests(t *testing.T) {
	root, _ := fixture(t)
	onboarded(t)
	id := regexp.MustCompile("r-[a-f0-9]{8}").FindString(freeStart(t, root, 0))
	invoke(t, root, 0, "collect", "pack")
	files := testpkg.Ok(filepath.Glob(filepath.Join(".light-factory", "collect", "pack", "*")))(t)
	if b := testpkg.Ok(os.ReadFile(files[0]))(t); !strings.Contains(string(b), `"request": "`+id+`",`) || !strings.Contains(string(b), `"route": "unknown",`) {
		t.Error(string(b))
	}
}

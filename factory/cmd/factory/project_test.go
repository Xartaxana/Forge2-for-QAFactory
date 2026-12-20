// card: C3-2, C4-14

package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/install"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/rows"
	"factory/tools/testpkg"
)

// installed makes a project holding the real package, the way an operator does.
func installed(t *testing.T) (string, string) {
	t.Helper()
	for _, k := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_AGENT", "FACTORY_ATTEMPT", "FACTORY_STORY"} {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src := testpkg.Package(t, "craft") // `free start` copies the craft pages into its record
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
	t.Setenv("FACTORY_TRUST_SHA256", sum)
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

// fixture is the installed package with the approved copy named and the first
// shipped profile probed, so a command that needs the store can run.
func fixture(t *testing.T) (string, string) {
	t.Helper()
	project, pkg := installed(t)
	t.Setenv("FACTORY_SAFE_COPY", project)
	profiles, err := filepath.Glob(filepath.Join(pkg, "data", "hosts", "*.yaml"))
	if err != nil || len(profiles) == 0 {
		t.Fatalf("the installed package holds no host profile: %v", err)
	}
	sort.Strings(profiles)
	invoke(t, pkg, 0, "host_adapter", "probe", "--profile", strings.TrimSuffix(filepath.Base(profiles[0]), ".yaml"))
	return pkg, os.Getenv("FACTORY_TRUST_SHA256")
}

func TestApprovedStoreAndPrepare(t *testing.T) {
	project, pkg := installed(t)
	if _, err := approvedStore(pkg); err == nil || !strings.Contains(err.Error(), "FACTORY_SAFE_COPY") {
		t.Fatalf("no approved copy must name the variable: %v", err)
	}
	// I6, AR-4: the approved copy is the project, compared by the one resolver.
	for path, ok := range map[string]bool{project: true, project + string(filepath.Separator): true, filepath.Join(project, "sub"): false, filepath.Dir(project): false, ".": false} {
		t.Setenv("FACTORY_SAFE_COPY", path)
		if _, err := approvedStore(pkg); (err == nil) != ok {
			t.Fatalf("approved copy %q: %v", path, err)
		}
	}
	t.Setenv("FACTORY_SAFE_COPY", project)
	s, err := approvedStore(pkg)
	if err != nil || s.Redact == nil {
		t.Fatalf("approved store: %v", err)
	}
	t.Setenv("FACTORY_ATTEMPT", "")
	if _, err = approvedStore(pkg); err == nil || !strings.Contains(err.Error(), "FACTORY_ATTEMPT") {
		t.Fatalf("launch field: %v", err)
	}
	if err = os.Unsetenv("FACTORY_ATTEMPT"); err != nil {
		t.Fatal(err)
	}
	if err = prepare(&s, false, io.Discard); err == nil || strings.Count(err.Error(), "host_adapter probe --profile") != 1 {
		t.Fatalf("no probe must name its door once: %v", err)
	}
	// the profile id is data: the first profile file of the installed package.
	profiles, err := filepath.Glob(filepath.Join(pkg, "data", "hosts", "*.yaml"))
	if err != nil || len(profiles) == 0 {
		t.Fatalf("the installed package holds no host profile: %v", err)
	}
	sort.Strings(profiles)
	id := strings.TrimSuffix(filepath.Base(profiles[0]), ".yaml")
	if err = hostadapter.Run(s, []string{"probe", "--profile", id}, io.Discard); err != nil {
		t.Fatal(err)
	}
	var warn bytes.Buffer
	if err = prepare(&s, false, &warn); err != nil || warn.Len() != 0 {
		t.Fatalf("without records: %v %q", err, warn.String())
	}
	if err = prepare(&s, true, &warn); err != nil || warn.Len() != 0 {
		t.Fatalf("records: %v %q", err, warn.String())
	}
	// g2 finding 1: a knowledge file nobody can read warns and the journal goes on.
	if err = os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte("version: 1\nevents: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	def, defErr := knowledge.DefaultPrefix(s)
	if err = prepare(&s, true, &warn); err != nil || defErr != nil || def == "" || !strings.HasPrefix(warn.String(), "project knowledge: unavailable -- ") || s.Prefix != def {
		t.Fatalf("broken knowledge: %v %q", err, warn.String())
	}
	if _, err = approvedStore(pkg); err != nil {
		t.Fatal(err)
	}
	// F4 of t-10296PGG, AR-2, AR-27: through run, the warning is on stderr, the journal answers on stdout.
	var out, errs bytes.Buffer
	stderr = &errs
	t.Cleanup(func() { stderr = os.Stderr })
	if code := run(pkg, []string{"journal", "tickets"}, &out); code != 0 || !strings.Contains(errs.String(), "project knowledge: unavailable -- ") || strings.Contains(out.String(), "project knowledge") {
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
	project, pkg := installed(t)
	t.Setenv("FACTORY_SAFE_COPY", project)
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

// L-494LOQ: the real `knowledge applicable` stdout, kept for test_score.py CTX to read (arm.py FENCE and COMMON cut it).
func TestKnowledgeApplicableGolden(t *testing.T) {
	project, pkg := installed(t)
	t.Setenv("FACTORY_SAFE_COPY", project)
	s, err := approvedStore(pkg)
	testpkg.Must(t, err)
	if err = hostadapter.Run(s, []string{"probe", "--profile", "claude-code"}, io.Discard); err != nil { // knowledge refuses before a receipt
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	stderr = &errs
	t.Cleanup(func() { stderr = os.Stderr })
	testpkg.Must(t, os.WriteFile(filepath.Join(project, "README"), []byte("x"), 0o600))
	if code := run(pkg, []string{"knowledge", "add", "--text", "row one", "--source", "found:README", "--by", "session", "--applies", "all", "--scope", "project"}, &out); code != 0 {
		t.Fatalf("add: exit %d err %q", code, errs.String())
	}
	out.Reset()
	if code := run(pkg, []string{"knowledge", "applicable"}, &out); code != 0 {
		t.Fatalf("applicable: exit %d err %q", code, errs.String())
	}
	checkGolden(t, "knowledge-applicable.golden", out.String())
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
		{[]string{"host_adapter", "probe", "--profile"}, "use factory host_adapter"}, {[]string{"host_adapter", "register", "--bogus"}, "use factory host_adapter"},
		{[]string{"install", "--bogus"}, "use factory install"}, {[]string{"install", "--digest", "extra"}, "use factory install"},
		{[]string{"version", "x"}, "use factory version"}, {[]string{"pages_check", "--x"}, "use factory pages_check"},
		{[]string{"nosuch"}, "usage: factory journal"}, {nil, "usage: factory version"}}...)
	for _, r := range rows {
		errs.Reset()
		var out bytes.Buffer
		if code := run("../..", r.args, &out); code != 2 || out.Len() != 0 || !strings.Contains(errs.String(), r.want) {
			t.Errorf("%v: exit %d out %q err %q", r.args, code, out.String(), errs.String())
		}
	}
	// at the edge: the largest accepted shapes still reach the store, now refused on stderr.
	for _, args := range [][]string{{"journal", "tickets"}, {"knowledge", "list", "--all"}, {"host_adapter", "probe", "--profile", "x"}} {
		var out bytes.Buffer
		errs.Reset()
		if code := run("../..", args, &out); code != 1 || out.Len() != 0 || !strings.Contains(errs.String(), "no root") {
			t.Errorf("%v: exit %d out %q err %q", args, code, out.String(), errs.String())
		}
	}
}

func cleanCaller(t *testing.T) {
	t.Helper()
	for _, key := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_STORY", "FACTORY_AGENT", "FACTORY_ATTEMPT", "FACTORY_HOST_PROFILE", "FACTORY_SAFE_COPY", "FACTORY_TRUST_SHA256"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

// hostUnproven is the free row's host-control line, read from the package data (AR-1).
func hostUnproven(t *testing.T) string {
	t.Helper()
	// the fixtures change directory, so the package path is taken from the test's own file
	_, file, _, _ := runtime.Caller(0)
	items, err := rows.ReadAssignments(filepath.Join(filepath.Dir(file), "..", ".."))
	free, found := rows.FindAssignment(items, "free", "")
	if err != nil || !found || free.HostUnproven == "" {
		t.Fatalf("free row: %v %v", found, err)
	}
	return free.HostUnproven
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

// Expected from F-e: a project knowledge.yaml that cannot be read leaves the package row's prefix, so
// the assigned ticket is LOCAL-1 and the knowledge slot says it is unavailable.
func TestPrefixFallsBackWhenKnowledgeFails(t *testing.T) {
	root, _ := fixture(t)
	if err := os.WriteFile(filepath.Join(".light-factory", "knowledge.yaml"), []byte("version: 1\nevents: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := freeStart(t, root, 0)
	// F15: prepare says it once; the start's own marker read says nothing more
	if !strings.Contains(got, "LOCAL-1 (assigned)") || strings.Count(got, "project knowledge: unavailable") != 1 {
		t.Fatalf("no fallback: %s", got)
	}
}

// Expected from C3-2 K20 and NE: one start through `free start`, the unproven host line in it, the request's
// ticket kept on reread; a wrong digest or a launch field refuses.
func TestInstalledRequest(t *testing.T) {
	root, digest := fixture(t)
	onboarded(t)
	first := freeStart(t, root, 0)
	id := regexp.MustCompile("request (r-[a-f0-9]{8}) started").FindStringSubmatch(first)
	if len(id) != 2 || !strings.Contains(first, "LOCAL-1 (assigned)") || !strings.Contains(first, hostUnproven(t)) {
		t.Fatalf("missing start: %s", first)
	}
	invoke(t, root, 0, "journal", "refile", "--request", id[1], "--to", "PROJ-7")
	if again := invoke(t, root, 0, "journal", "tickets"); !strings.Contains(again, "PROJ-7") {
		t.Fatal(again)
	}
	checkStarts(t, 1)
	t.Setenv("FACTORY_TRUST_SHA256", strings.Repeat("0", 64))
	freeStart(t, root, 1)
	t.Setenv("FACTORY_TRUST_SHA256", digest)
	invoke(t, root, 2, "journal", "refile", "--request", id[1])
	for _, key := range []string{"FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_STORY"} {
		t.Setenv(key, "")
		freeStart(t, root, 1)
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	// F1: a differing session ticket refuses naming the flag `free start` takes; nothing is started.
	t.Setenv("FACTORY_STORY", "QA-1")
	if got := freeStart(t, root, 1, "--ticket", "QA-2"); !strings.Contains(got, "--ticket QA-1") || strings.Contains(got, "--story") {
		t.Errorf("differing ticket: %s", got)
	}
	if err := os.Unsetenv("FACTORY_STORY"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FACTORY_KIND", "")
	invoke(t, root, 1, "install", "--digest")
	freeStart(t, root, 1)
	checkStarts(t, 1)
}

func checkStarts(t *testing.T, n int) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(".light-factory", "requests", "journal.jsonl"))
	if err != nil || strings.Count(string(b), "free_start") != n {
		t.Fatalf("starts: %s %v", b, err)
	}
}

// A45 and C4-1. Empty launch fields still identify a caller inside a stage.
func TestOperatorRejectsPartialLaunchBeforeLookup(t *testing.T) {
	cleanCaller(t)
	for _, key := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_AGENT", "FACTORY_ATTEMPT", "FACTORY_STORY"} {
		for _, value := range []string{"", "attempt-X"} {
			t.Run(key+"-"+value, func(t *testing.T) {
				t.Setenv(key, value)
				for _, args := range [][]string{{"install", "--digest"}, {"host_adapter", "list"}} {
					got := invoke(t, "missing", 1, args...)
					if !strings.Contains(got, "launch") {
						t.Fatal(args, got)
					}
				}
				if key != "FACTORY_STORY" {
					got := freeStart(t, "missing", 1)
					if !strings.Contains(got, "launch") {
						t.Fatal(got)
					}
				}
			})
		}
	}
}

// Expected from L-478LOQ: the readers the executable sets give the shipped tables' words: the free stages' tool words
// (launches.yaml rows of the four free ids) and the part_grant row's text with its slot.
func TestGrantReadersOverShippedTables(t *testing.T) {
	tools, err := hostadapter.FreeTools("../..")
	if err != nil || !slices.Equal(tools, []string{"read", "write", "exec", "web"}) {
		t.Errorf("free tools: %v %v", tools, err)
	}
	if text, err := hostadapter.GrantText("../.."); err != nil || !strings.Contains(text, "%(tools)s") {
		t.Errorf("grant text: %q %v", text, err)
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
	cite := []string{"knowledge", "set", "raise_permission", "--value", "allowed for reading logs", "--source", "answer:" + id[1] + "/1"}
	invoke(t, root, 0, cite...)
	if got := invoke(t, root, 0, "knowledge", "get", "raise_permission"); !strings.HasPrefix(got, "allowed for reading logs (source: answer:"+id[1]+"/1)") {
		t.Fatalf("their answer: %s", got)
	}
	if err := os.Remove(filepath.Join(dir, "1.answer.md")); err != nil {
		t.Fatal(err)
	}
	if got := invoke(t, root, 1, append(cite[:3:3], "--value", "other", "--source", "answer:"+id[1]+"/1")...); !strings.Contains(got, "no answer to cite") {
		t.Fatalf("no answer file: %s", got)
	}
}

// expected from: review t-10622LOQ N6e: the install report prints a stored key through the package table, never whole;
// re-review t-10632LOQ N1e: a key split by U+200B too; R1: with no table to read, the message is withheld (fail-closed).
func TestInstallReportRedactsStoredKey(t *testing.T) {
	project, pkg := installed(t)
	sum := os.Getenv("FACTORY_TRUST_SHA256")
	var b bytes.Buffer
	stderr = &b
	t.Cleanup(func() { stderr = os.Stderr })
	for i, split := range []string{"\u200e", "\u200b", "\u200b"} {
		key := "secret_patterns.AKIA" + strings.Repeat("Q", 8) + split + strings.Repeat("Q", 8)
		row := `{"kind":"set","seq":1,"key":"` + key + `","value":"x","source":"found:x","by":"session"}`
		testpkg.Must(t, os.WriteFile(filepath.Join(project, ".light-factory", "knowledge.yaml"), []byte(`{"version":1,"events":[`+row+`]}`), 0o600))
		want := "knowledge"
		if i == 2 { // the table removed: the package of the review's scenario, approved by its own digest
			testpkg.Must(t, os.Remove(filepath.Join(pkg, "data", "secret-patterns.yaml")))
			var digest bytes.Buffer
			testpkg.Must(t, install.Run(pkg, versionLine(), []string{"--digest"}, &digest))
			sum, want = strings.TrimSpace(digest.String()), "reason withheld: secret-patterns.yaml"
		}
		b.Reset()
		if code := run(pkg, []string{"install", "--project", project, "--trust-sha256", sum}, io.Discard); code != 1 {
			t.Fatalf("%d: exit %d: %s", i, code, b.String())
		}
		if got := b.String(); !strings.Contains(got, want) || strings.Contains(got, "QQQQ") {
			t.Errorf("%d: report: %s", i, got)
		}
	}
}

// Expected from L-450PGG: a pattern they answered into secret_patterns reaches s.Redact (the shipped table leaves the probe), an invalid
// one refuses with its door, and an unreadable knowledge file keeps the shipped table with no refusal.
func TestAnsweredSecretPatternReachesRedactor(t *testing.T) {
	project, pkg := installed(t)
	t.Setenv("FACTORY_SAFE_COPY", project)
	probe := "lead " + "zzq" + "-4417-" + "proj" + " tail"
	know := filepath.Join(project, ".light-factory", "knowledge.yaml")
	write := func(value string) {
		row := `{"kind":"set","seq":1,"key":"secret_patterns","value":"` + value + `","source":"answer:T1/1","by":"session"}`
		testpkg.Must(t, os.WriteFile(know, []byte(`{"version":1,"events":[`+row+`]}`), 0o600))
	}
	open := func() (local.Store, error) { return approvedStore(pkg) }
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

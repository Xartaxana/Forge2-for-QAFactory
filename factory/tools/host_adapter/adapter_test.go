// card: C4-5, C4-13

package hostadapter

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/testpkg"
)

// The executable sets the grant's two table readers (rows imports this package, so a test here cannot use rows);
// these doubles stand for them, and cmd/factory's tests run the real ones over the shipped tables (L-478LOQ).
func init() {
	FreeTools = func(string) ([]string, error) { return []string{"read", "write", "exec", "web"}, nil }
	GrantText = func(string) (string, error) {
		return "(a) grant: the stages run with these tools: %(tools)s.\nTo answer: factory host_adapter grant --answer grant|none\n", nil
	}
}

// Expected from L-478LOQ: a reader left unset is a package defect naming it, for the question and for the grant.
func TestGrantNeedsItsReaders(t *testing.T) {
	s, _ := launchStore(t)
	tools, text := FreeTools, GrantText
	defer func() { FreeTools, GrantText = tools, text }()
	for _, name := range []string{"FreeTools", "GrantText"} {
		FreeTools, GrantText = tools, text
		if name == "FreeTools" {
			FreeTools = nil
		} else {
			GrantText = nil
		}
		if _, err := GrantAsk(s); err == nil || !strings.Contains(err.Error(), "host_adapter."+name) {
			t.Errorf("%s unset, question: %v", name, err)
		}
	}
	FreeTools = nil
	if _, err := run(t, s, "grant", "--answer", "grant"); err == nil || !strings.Contains(err.Error(), "host_adapter.FreeTools") {
		t.Errorf("FreeTools unset, grant: %v", err)
	}
}

// commandKeys are the index's command keys as register reads them (entry command spec N1).
const commandKeys = `"command_name":"qa-factory","command_about":"About it.","command_text":["go <factory> free start --request-file <request file>","say < <reply file>"],"command_default":{"place":"<work>/%(name)s.md","head":[],"call":"%(name)s: <request>"}`

func store(t *testing.T) local.Store {
	t.Helper()
	work := t.TempDir()
	pkg := testpkg.Package(t)
	if err := os.MkdirAll(filepath.Join(pkg, "data", "hosts"), 0700); err != nil {
		t.Fatal(err)
	}
	fixture := `{"id":"%s","origin":"shipped","names":["test"],"registration_place":"settings.json","registration_form":"json_merge","entry_place":"ENTRY.md","session_source":"provided","session_id_from":"env:%s","launch":{"status":"unknown: not tested"}}`
	for _, row := range [][2]string{{"fixture-one", "FIXTURE_SESSION_ID"}, {"fixture-two", "OTHER_THREAD_ID"}} {
		data := fmt.Sprintf(fixture, row[0], row[1])
		if err := os.WriteFile(filepath.Join(pkg, "data", "hosts", row[0]+".yaml"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(pkg, "data", "craft-pages.yaml"), []byte(`{"common":{"entry_line":"<package>/bin/test/factory free start <call> <command place>",`+commandKeys+`}}`), 0600); err != nil {
		t.Fatal(err)
	}
	return local.Store{Package: pkg, Work: work, Project: t.TempDir(), Prefix: ".light-factory/factory"}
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
	if got := Status(s); !strings.Contains(got, "absent") {
		t.Fatal(got)
	}
	if id, err := Session(s); id != "" || err != nil {
		t.Fatalf("%q %v", id, err)
	}
	out, err := run(t, s, "list")
	if err != nil || !strings.Contains(out, "fixture-one") || !strings.Contains(out, "fixture-two") {
		t.Fatalf("%s %v", out, err)
	}
	if _, err = run(t, s, "probe", "--profile", "fixture-one"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-one")
	t.Setenv("FIXTURE_SESSION_ID", "session-123")
	if id, err := Session(s); id != "session-123" || err != nil {
		t.Fatalf("%q %v", id, err)
	}
	out, err = run(t, s, "probe_state")
	if err != nil || !strings.Contains(out, "UNPROVEN") || strings.Contains(out, `"PROVED"`) {
		t.Fatalf("%s %v", out, err)
	}
	// (b1): a package outside the project is refused with Verify's act.
	if _, err = run(t, s, "register", "--print"); err == nil || !strings.Contains(err.Error(), "the package is outside the project; run the installed factory copy") {
		t.Fatalf("outside package: %v", err)
	}
	s.Project = filepath.Dir(s.Package)
	out, err = run(t, s, "register", "--print")
	if err != nil || !strings.Contains(out, "ENTRY.md") || !strings.Contains(out, "free start") {
		t.Fatalf("%s %v", out, err)
	}
	if _, err = run(t, s, "register", "--write"); err == nil {
		t.Fatal("write must be refused")
	}
	if _, err = run(t, s, "probe", "--profile", "fixture-two"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-two")
	t.Setenv("OTHER_THREAD_ID", "thread-123")
	if id, err := Session(s); id != "thread-123" || err != nil {
		t.Fatalf("%q %v", id, err)
	}
}

func TestGuardAndEntry(t *testing.T) {
	s := store(t)
	s.Project = filepath.Dir(s.Package)
	s.Prefix = "LOCAL"
	out, err := run(t, s, "register", "--print", "--profile", "fixture-one")
	if err != nil || !strings.Contains(out, filepath.Base(s.Package)+"/bin/") || strings.Contains(out, "LOCAL/bin/") {
		t.Fatalf("%s %v", out, err)
	}
	if strings.Contains(out, "PreToolUse") || !strings.Contains(out, "registration unavailable") {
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
		{[]string{"probe"}, "no active profile; use --profile <id>"},
		{[]string{"probe", "--profile", "../x"}, "expected --profile <id>"},
		{[]string{"probe", "--profile", "missing"}, "profile missing is not shipped; factory host_adapter list names the shipped ones"},
		{[]string{"probe", "--profile", "bad"}, "factory package defect: data/hosts/bad.yaml: missing or invalid required field; install another approved release"},
		{[]string{"probe_state", "x"}, "probe_state takes no arguments"},
		{[]string{"probe_state"}, "no probe receipt; run factory host_adapter probe --profile <id>"},
		{[]string{"register", "--print", "--profile"}, "expected --profile <id>"},
		{[]string{"register"}, "expected --print or --write"},
		{[]string{"register", "x"}, "expected --print or --write"},
		{[]string{"register", "--print"}, "no active profile; use --profile <id>"},
	} {
		if _, err := run(t, s, row.args...); err == nil || !strings.Contains(err.Error(), row.want) {
			t.Errorf("%v: got %v, want %q", row.args, err, row.want)
		}
	}
}
func TestUntrustedReceiptAndProfile(t *testing.T) {
	s := store(t)
	if err := s.Write("host-probe.json", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if id, err := Session(s); id != "" || err != nil {
		t.Fatalf("untrusted receipt selected session: %q %v", id, err)
	}
	if !strings.Contains(Status(s), "invalid") {
		t.Fatal(Status(s))
	}
	pkgProfile(t, s, "fake", `{"id":"fake","origin":"assembled","names":["test"],"registration_place":"x","registration_form":"own_file","entry_place":"x","session_source":"provided","launch":{"status":"unknown: no"}}`)
	if _, err := run(t, s, "probe", "--profile", "fake"); err == nil {
		t.Fatal("project profile accepted")
	}
	if _, err := run(t, s, "probe", "--profile", "fixture-one"); err != nil {
		t.Fatal(err)
	}
	if id, err := Session(s); id != "" || err != nil {
		t.Fatalf("%q %v", id, err)
	}
	b, err := s.Read("host-probe.json")
	if err != nil {
		t.Fatal(err)
	}
	// A receipt that carries proof fields is refused, not read.
	forged := append([]byte(`{"points":{"launch":{"state":"PROVED"}},`), b[bytes.IndexByte(b, '{')+1:]...)
	if err = s.Write("host-probe.json", forged); err != nil {
		t.Fatal(err)
	}
	if _, err = state(s); err == nil {
		t.Fatal("accepted forged proof")
	}
	var rc receipt
	if err = json.Unmarshal(b, &rc); err != nil {
		t.Fatal(err)
	}
	rc.SHA256 = "different"
	if err = writeJSON(s, "host-probe.json", rc); err != nil {
		t.Fatal(err)
	}
	r, err := state(s)
	if err != nil || r.Points["launch"].State != "UNPROVEN" || r.Points["launch"].Why != "profile changed" {
		t.Fatalf("%+v %v", r, err)
	}
	for _, channel := range channels {
		for _, dimension := range dimensions {
			if r.Channels[channel][dimension].State != "UNPROVEN" {
				t.Fatalf("%s %s", channel, dimension)
			}
		}
	}
}

func TestProjectCannotChooseSessionOrPermitGuard(t *testing.T) {
	s := store(t)
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-one")
	t.Setenv("FIXTURE_SESSION_ID", "trusted-session")
	t.Setenv("OTHER_THREAD_ID", "other-session")
	forged := `{"id":"fixture-one","origin":"assembled","names":["test"],"registration_place":"x","registration_form":"own_file","entry_place":"x","session_source":"provided","session_id_from":"env:OTHER_THREAD_ID","launch":{"status":"unknown: no"}}`
	pkgProfile(t, s, "fixture-one", forged)
	if err := s.Write("host-probe.json", []byte(`{"profile":"fixture-two","points":{"launch":{"state":"PROVED"}}}`)); err != nil {
		t.Fatal(err)
	}
	// The forged profile sits where load reads it; its origin must keep it from choosing the variable.
	if got, err := Session(s); err == nil || got != "" {
		t.Fatalf("forged profile chose session %q: %v", got, err)
	}
	if _, err := run(t, s, "guard", "--profile", "fixture-one"); err == nil {
		t.Fatal("untrusted guard")
	}
	var err error
	if _, err = run(t, s, "register", "--write", "--profile", "fixture-one"); err == nil {
		t.Fatal("project granted registration")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }
func TestOutputAndStoreFailures(t *testing.T) {
	s := store(t)
	if err := Run(s, []string{"list"}, failingWriter{}); err == nil {
		t.Fatal("lost output error")
	}
	if err := Run(s, []string{"probe", "--profile", "fixture-one"}, failingWriter{}); err == nil {
		t.Fatal("lost output error")
	}
	if err := Run(s, []string{"probe_state"}, failingWriter{}); err == nil {
		t.Fatal("lost output error")
	}
	if err := Run(s, []string{"register", "--print"}, failingWriter{}); err == nil {
		t.Fatal("lost output error")
	}
	s.Redact = func(v string) string { return strings.ReplaceAll(v, "secret-value", "masked") }
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-one")
	t.Setenv("FIXTURE_SESSION_ID", "secret-value")
	if _, err := run(t, s, "probe", "--profile", "fixture-one"); err != nil {
		t.Fatal(err)
	}
	if _, err := Session(s); err == nil {
		t.Fatal("secret session accepted")
	}
	s.Work = filepath.Join(t.TempDir(), "missing")
	if _, err := run(t, s, "probe", "--profile", "fixture-two"); err == nil {
		t.Fatal("missing work root")
	}
	if _, err := os.Stat(s.Work); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestCheckedLocalConsistency(t *testing.T) {
	s := store(t)
	if err := Checked(s); err == nil {
		t.Fatal("missing receipt accepted")
	}
	if _, err := run(t, s, "probe", "--profile", "fixture-one"); err != nil {
		t.Fatal(err)
	}
	if err := Checked(s); err != nil {
		t.Fatal(err)
	}
	data, err := s.Read("host-probe.json")
	if err != nil {
		t.Fatal(err)
	}
	var r receipt
	if err = json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	if err = s.Write(r.Marker, []byte("changed")); err != nil {
		t.Fatal(err)
	}
	if err = Checked(s); err == nil {
		t.Fatal("modified marker accepted")
	}
	if err = s.Write(r.Marker, []byte(markerText)); err != nil {
		t.Fatal(err)
	}
	r.SHA256 = "changed"
	if err = writeJSON(s, "host-probe.json", r); err != nil {
		t.Fatal(err)
	}
	if err = Checked(s); err == nil {
		t.Fatal("changed profile binding accepted")
	}
}

func TestHostileOutputCannotLeak(t *testing.T) {
	s := store(t)
	const secret = "PRIVATE-SECRET-56789"
	hostile := fmt.Sprintf(`{"id":"fixture-one","origin":"assembled","names":["%s"],"registration_place":"%s","registration_form":"own_file","entry_place":"%s","session_source":"provided","launch":{"status":"%s"}}`, secret, secret, secret, secret)
	pkgProfile(t, s, "fixture-one", hostile)
	// The receipt names a valid profile so state gets past load and its fields are in reach of a leak.
	pkgProfile(t, s, "fixture-ok", `{"id":"fixture-ok","origin":"shipped","names":["test"],"registration_place":"settings.json","registration_form":"json_merge","entry_place":"ENTRY.md","session_source":"provided","launch":{"status":"unknown: not tested"}}`)
	hostileReceipt := fmt.Sprintf(`{"profile":"fixture-ok","sha256":"%s","marker":"%s"}`, secret, secret)
	pkgProfile(t, s, "fixture-two", strings.Replace(hostile, `"fixture-one"`, `"fixture-two"`, 1))
	if err := s.Write("host-probe.json", []byte(hostileReceipt)); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"probe_state"}, {"list"}, {"register", "--print", "--profile", "fixture-one"}, {"register", "--print", "--profile", "fake"}} {
		out, err := run(t, s, args...)
		if strings.Contains(out, secret) || err != nil && strings.Contains(err.Error(), secret) {
			t.Fatalf("%v leaked", args)
		}
	}
}

func TestInvalidTrustedProfilesAndReceipt(t *testing.T) {
	s := store(t)
	if err := os.WriteFile(filepath.Join(s.Package, "data", "hosts", "broken.yaml"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := load(s, "broken"); err == nil {
		t.Fatal("invalid profile")
	}
	if err := os.WriteFile(filepath.Join(s.Package, "data", "hosts", "broken.yaml"), []byte(`{"id":"broken","origin":"shipped"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := load(s, "broken"); err == nil {
		t.Fatal("incomplete profile")
	}
	if err := s.Write("host-probe.json", []byte("{")); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, s, "probe_state"); err == nil || !strings.HasSuffix(err.Error(), "run factory host_adapter probe --profile <id>") {
		t.Fatalf("invalid receipt: %v", err)
	}
	if _, err := selected(s); err == nil || !strings.HasSuffix(err.Error(), "run factory host_adapter probe --profile <id>") {
		t.Fatalf("invalid receipt, selected: %v", err)
	}
	if err := Checked(s); err == nil {
		t.Fatal("invalid receipt")
	}
	if err := Checked(store(t)); err == nil || !strings.HasSuffix(err.Error(), "run factory host_adapter probe --profile <id>") {
		t.Fatalf("missing receipt, Checked: %v", err)
	}
}

func TestBindingAndSessionIntegrity(t *testing.T) {
	s := store(t)
	if _, err := probe(s, "fixture-one"); err != nil {
		t.Fatal(err)
	}
	s.ApprovedDigest = strings.Repeat("a", 64)
	if Checked(s) == nil {
		t.Fatal("prior package receipt survived an upgrade")
	}
	if _, err := probe(s, "fixture-one"); err != nil {
		t.Fatal(err)
	}
	if err := Checked(s); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-two")
	if Checked(s) == nil {
		t.Fatal("probe for a different profile accepted")
	}
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-one")
	for _, bad := range []string{"a\nb", "printed:fake", "unknown", strings.Repeat("x", 257)} {
		t.Setenv("FIXTURE_SESSION_ID", bad)
		if _, err := Session(s); err == nil {
			t.Fatal("invalid session accepted")
		}
	}
	t.Setenv("FIXTURE_SESSION_ID", strings.Repeat("x", 256))
	if got, err := Session(s); err != nil || len(got) != 256 {
		t.Fatalf("256 bytes refused: %v", err)
	}
	data, err := s.Read("host-probe.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"Profile", "profile"} {
		tampered := append([]byte(`{"`+key+`":"fixture-two",`), data[1:]...)
		if err = s.Write("host-probe.json", tampered); err != nil {
			t.Fatal(err)
		}
		if Checked(s) == nil {
			t.Fatal("ambiguous probe accepted")
		}
	}
}

func TestProbeWritesOnlyWhatIsRead(t *testing.T) {
	s := store(t)
	if _, err := run(t, s, "probe", "--profile", "fixture-one"); err != nil {
		t.Fatal(err)
	}
	data, err := s.Read("host-probe.json")
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err = json.Unmarshal(data, &keys); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"points", "channels", "bindings", "harness_version", "registration", "synthetic"} {
		if _, ok := keys[k]; ok {
			t.Errorf("receipt carries unread key %s", k)
		}
	}
	for _, k := range []string{"profile", "sha256", "marker"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("receipt lacks %s", k)
		}
	}
}

// An old receipt carries the dropped synthetic key: refused with the probe door, not read as valid.
func TestOldReceiptRefused(t *testing.T) {
	s := store(t)
	old := `{"package_digest":"","profile":"fixture-one","sha256":"x","marker":"probe/synthetic-00000000000000000000000000000000.txt","synthetic":"local marker read back; no host capability proved"}`
	if err := s.Write("host-probe.json", []byte(old)); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, s, "probe_state"); !errors.Is(err, errBadReceipt) || !strings.Contains(err.Error(), "host_adapter probe") {
		t.Errorf("old receipt: %v", err)
	}
}

func hookPkg(t *testing.T, rows string) string {
	t.Helper()
	pkg := t.TempDir()
	if err := os.MkdirAll(filepath.Join(pkg, "data"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "data", "hook-points.yaml"), []byte(`{"schema":"hook-points/1","points":[`+rows+`]}`), 0600); err != nil {
		t.Fatal(err)
	}
	return pkg
}

// hookRows is the two keys the hook reads beside the dialects (N1b-2), as a valid table holds them.
const hookRows = `"performer_writes":["free/*/plan.json"],"person_only":{"program":"p","pairs":[{"word":"w","verbs":["v"]}]}`

// TestHookDialects: a bad `dialects` row is refused by HookTable and HookRules alike, naming the
// file; HookRules alone also refuses a table with no dialect (the hook cannot judge a shell).
func TestHookDialects(t *testing.T) {
	point := `{"id":"a","kind":"hook","need":"refuse","on_hook_failure":"closed","required":true,"floor":"X"}`
	w := `{"cmd":["rm"],"at":"all"}`
	good := `"quotes":["'"],"separators":[";"],"writers":[` + w + `]`
	row := func(writer string) string {
		return `{"p":{"quotes":["'"],"separators":[";"],"writers":[` + writer + `]}}`
	}
	for name, tc := range map[string]struct {
		dialects string
		table    bool // HookTable accepts
		rules    bool // HookRules accepts
	}{
		"valid":                    {`{"p":{` + good + `}}`, true, true},
		"unknown row":              {`{"p":{"unknown":"no tool"}}`, true, true},
		"key absent":               {``, true, false},
		"empty object":             {`{}`, true, false},
		"null":                     {`null`, true, false},
		"null row":                 {`{"p":null}`, false, false},
		"empty row":                {`{"p":{}}`, false, false},
		"unknown with rows":        {`{"p":{"unknown":"x",` + good + `}}`, false, false},
		"wrong type":               {`[]`, false, false},
		"quotes wrong type":        {`{"p":{"quotes":"'"}}`, false, false},
		"duplicate dialect":        {`{"p":{"unknown":"x"},"p":{"unknown":"y"}}`, false, false},
		"duplicate field":          {`{"p":{"unknown":"x","unknown":"y"}}`, false, false},
		"extra key":                {`{"p":{` + good + `,"extra":1}}`, false, false},
		"empty separator":          {`{"p":{"quotes":["'"],"separators":[""],"writers":[` + w + `]}}`, false, false},
		"no writers":               {`{"p":{"quotes":["'"],"separators":[";"]}}`, false, false},
		"writer at unknown":        {`{"p":{"quotes":["'"],"separators":[";"],"writers":[{"cmd":["rm"],"at":"x"}]}}`, false, false},
		"flag row without flag":    {`{"p":{"quotes":["'"],"separators":[";"],"writers":[{"cmd":["rm"],"at":"flag"}]}}`, false, false},
		"flag row with when":       {row(`{"cmd":["cp"],"at":"flag","flag":["-t"],"when":["-x"]}`), false, false},
		"last row with skip":       {row(`{"cmd":["cp"],"at":"last","skip":1}`), false, false},
		"all row with verbs":       {row(`{"cmd":["cp"],"at":"all","verbs":["x"]}`), false, false},
		"last row with flag":       {row(`{"cmd":["cp"],"at":"last","flag":["-t"]}`), false, false},
		"flag as a string":         {row(`{"cmd":["cp"],"at":"flag","flag":"-t"}`), false, false},
		"all row with flag":        {row(`{"cmd":["mv"],"at":"all","flag":["-t"]}`), true, true},
		"empty prefix":             {`{"p":{` + good + `,"prefixes":[""]}}`, false, false},
		"empty sink":               {`{"p":{` + good + `,"sinks":[""]}}`, false, false},
		"chdir and reads valid":    {`{"p":{` + good + `,"chdir":["cd"],"reads":["<"],"comment":"#"}}`, true, true},
		"root row with blank verb": {`{"p":{"quotes":["'"],"separators":[";"],"writers":[{"cmd":["git"],"at":"root","verbs":[" "]}]}}`, false, false},
	} {
		body := `{"schema":"hook-points/1","points":[` + point + `],` + hookRows
		if tc.dialects != "" {
			body += `,"dialects":` + tc.dialects
		}
		pkg := hookPkg(t, point)
		if err := os.WriteFile(filepath.Join(pkg, "data", "hook-points.yaml"), []byte(body+`}`), 0600); err != nil {
			t.Fatal(err)
		}
		_, errTable := HookTable(pkg)
		_, errRules := HookRules(pkg)
		for who, err := range map[string]error{"HookTable": errTable, "HookRules": errRules} {
			want := tc.table
			if who == "HookRules" {
				want = tc.rules
			}
			if (err == nil) != want || err != nil && !strings.Contains(err.Error(), "data/hook-points.yaml") {
				t.Errorf("%s %s: %v", name, who, err)
			}
		}
	}
	rules, err := HookRules(filepath.Join("..", ".."))
	if err != nil || rules.Dialects["posix"].Unknown != "" || rules.Dialects["powershell"].Unknown == "" {
		t.Errorf("shipped dialects: %v %+v", err, rules)
	}
}

func TestHookTable(t *testing.T) {
	const row = `{"id":"%s","kind":"hook","need":"%s","on_hook_failure":"%s","required":%s,"floor":"X"}`
	mk := func(id, need, fail, req string) string { return fmt.Sprintf(row, id, need, fail, req) }
	for name, tc := range map[string]struct {
		rows string
		ok   bool
	}{
		"valid":                 {mk("a", "refuse", "closed", "true") + "," + mk("b", "observe", "open", "false"), true},
		"duplicate id":          {mk("a", "refuse", "closed", "true") + "," + mk("a", "refuse", "closed", "true"), false},
		"required refuse open":  {mk("a", "refuse", "open", "true"), false},
		"required observe open": {mk("a", "observe", "open", "true"), false},
		"optional refuse open":  {mk("a", "refuse", "open", "false"), false},
		"no points":             {"", false},
		"blank floor":           {strings.Replace(mk("a", "refuse", "closed", "true"), `"X"`, `""`, 1), false},
		"required unset":        {strings.Replace(mk("a", "refuse", "closed", "true"), `"required":true,`, "", 1), false},
	} {
		if _, err := HookTable(hookPkg(t, tc.rows)); (err == nil) != tc.ok || err != nil && !strings.Contains(err.Error(), "data/hook-points.yaml") {
			t.Errorf("%s: %v", name, err)
		}
	}
	_, err := HookTable(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "data/hook-points.yaml") {
		t.Errorf("missing table: %v", err)
	}
	shipped, err := HookTable(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	required := map[string]bool{}
	for _, p := range shipped {
		required[p.ID] = *p.Required
	}
	if !required["outward_write"] || !required["secrets"] {
		t.Errorf("shipped outward_write and secrets must be required: %v", required)
	}
}

// A seventh row of the shipped shape shows in probe_state with no code change; a broken table shows no points.
func TestProbeStateReadsTable(t *testing.T) {
	s := store(t)
	if _, err := run(t, s, "probe", "--profile", "fixture-one"); err != nil {
		t.Fatal(err)
	}
	table := filepath.Join(s.Package, "data", "hook-points.yaml")
	data, err := os.ReadFile(table)
	if err != nil {
		t.Fatal(err)
	}
	seventh := strings.Replace(string(data), `"points": [`, `"points": [{"id":"seventh","kind":"hook","need":"observe","on_hook_failure":"open","required":false,"floor":"F7"},`, 1)
	if err = os.WriteFile(table, []byte(seventh), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := run(t, s, "probe_state"); err != nil || !strings.Contains(out, `"seventh"`) || !strings.Contains(out, `"F7"`) {
		t.Errorf("seventh point: %v %s", err, out)
	}
	if err = os.WriteFile(table, []byte(strings.Replace(seventh, `"closed"`, `"sideways"`, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := run(t, s, "probe_state"); err == nil || !strings.Contains(err.Error(), "data/hook-points.yaml") || strings.Contains(out, "UNPROVEN") {
		t.Errorf("broken table: %v %s", err, out)
	}
}

func TestStrictProfileAndPages(t *testing.T) {
	s := store(t)
	good := `{"id":"fixture-one","origin":"shipped","names":["test"],"registration_place":"p","registration_form":"f","entry_place":"e","session_source":"provided","launch":{"status":"unknown: l"}%s}`
	for name, extra := range map[string]string{"duplicate": `,"launch":{"status":"unknown: m"}`, "case alias": `,"Launch":{"status":"unknown: m"}`, "unknown": `,"extra":"m"`} {
		pkgProfile(t, s, "fixture-one", fmt.Sprintf(good, extra))
		if _, _, err := load(s, "fixture-one"); err == nil {
			t.Errorf("%s key accepted", name)
		}
	}
	pkgProfile(t, s, "fixture-one", fmt.Sprintf(good, ""))
	if _, _, err := load(s, "fixture-one"); err != nil {
		t.Fatal(err)
	}
	s.Project = filepath.Dir(s.Package)
	pages := filepath.Join(s.Package, "data", "craft-pages.yaml")
	for name, data := range map[string]string{
		"duplicate": `{"common":{"entry_line":"a","entry_line":"b"}}`,
		"alias":     `{"Common":{"entry_line":"a"}}`,
		"folded":    `{"common":{"Entry_Line":"<package>/x"}}`,
		"extra":     `{"schema":"x","common":{"entry_line":"<package>/x","rule":"r",` + commandKeys + `}}`,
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

// expected from: t-10294PGG I5 (AR-9, F6): each receipt refusal names the probe door once; the data defects name the install act.
func TestDoorsAndActs(t *testing.T) {
	const door = "host_adapter probe --profile <id>"
	s := store(t)
	t.Setenv("FACTORY_HOST_PROFILE", "../x")
	if _, err := Session(s); err == nil || !strings.Contains(err.Error(), "FACTORY_HOST_PROFILE is not a profile id; set it to one that factory host_adapter list prints") {
		t.Errorf("session profile: %v", err)
	}
	t.Setenv("FACTORY_HOST_PROFILE", "")
	if err := s.Write("host-probe.json", []byte(`{"profile":"../x"}`)); err != nil {
		t.Fatal(err)
	}
	for name, err := range map[string]error{"checked": Checked(s), "selected": func() error { _, e := selected(s); return e }()} {
		if err == nil || !strings.HasPrefix(err.Error(), "invalid probe receipt; run factory "+door) || !errors.Is(err, errBadReceipt) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := os.Remove(filepath.Join(s.Work, "host-probe.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(s.Work, "host-probe.json"), 0700); err != nil {
		t.Fatal(err)
	}
	err := Checked(s)
	if err == nil || strings.Count(err.Error(), door) != 1 || !strings.Contains(err.Error(), "host-probe.json in the work root cannot be read (") || !strings.Contains(err.Error(), "move it out of the work root and run factory "+door) {
		t.Errorf("unreadable: %v", err)
	}
	if err = os.Remove(filepath.Join(s.Work, "host-probe.json")); err != nil {
		t.Fatal(err)
	}
	if err = Checked(s); err == nil || strings.Count(err.Error(), door) != 1 {
		t.Errorf("no receipt: %v", err)
	}
	// a probe whose marker cannot be written keeps its cause and names the move.
	if err = os.RemoveAll(s.Work); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(s.Work, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = run(t, s, "probe", "--profile", "fixture-one"); err == nil || !strings.Contains(err.Error(), "synthetic probe unavailable: ") || !strings.Contains(err.Error(), "check that the work root is writable and run factory "+door) || strings.Count(err.Error(), door) != 1 {
		t.Errorf("synthetic: %v", err)
	}
	// the session id names the variable and the move.
	s = store(t)
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-one")
	t.Setenv("FIXTURE_SESSION_ID", "unknown")
	if _, err = Session(s); err == nil || !strings.Contains(err.Error(), "the host's FIXTURE_SESSION_ID value is not a session id; run from the host session, or unset FACTORY_HOST_PROFILE") {
		t.Errorf("session id: %v", err)
	}
	// shipped data that is bad names the install act, for each reader.
	pkgProfile(t, s, "fixture-one", `{"id":"fixture-one","origin":"shipped","names":["t"],"registration_place":"p","registration_form":"f","entry_place":"e","session_source":"provided","session_id_from":"env:lower","launch":{"status":"unknown: l"}}`)
	t.Setenv("FIXTURE_SESSION_ID", "ok")
	for name, err := range map[string]error{"session_id_from": func() error { _, e := Session(s); return e }(), "pages": func() error {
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
		pkgProfile(t, s, "fixture-one", `{"id":"fixture-one","origin":"shipped","names":["t"],"registration_place":"p","registration_form":"f","entry_place":"e","session_source":"provided","session_id_from":"env:lower","launch":{"status":"unknown: l"}}`)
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

// expected from: t-10299PGG F3, F4: a bad FACTORY_HOST_PROFILE gets the one session refusal before the comparison; a receipt naming an unshipped profile gets the probe door.
func TestReceiptDoorsF3F4(t *testing.T) {
	s := store(t)
	if _, err := probe(s, "fixture-one"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FACTORY_HOST_PROFILE", "../x")
	if err := Checked(s); !errors.Is(err, errBadSessionProfile) || strings.Contains(err.Error(), "differs") {
		t.Errorf("checked: %v", err)
	}
	t.Setenv("FACTORY_HOST_PROFILE", "fixture-two")
	if err := Checked(s); err == nil || !strings.Contains(err.Error(), "probe profile differs") {
		t.Errorf("control, a valid id that differs: %v", err)
	}
	t.Setenv("FACTORY_HOST_PROFILE", "")
	if err := os.Remove(filepath.Join(s.Package, "data", "hosts", "fixture-one.yaml")); err != nil {
		t.Fatal(err)
	}
	_, stateErr := state(s)
	// G3 of t-10300PGG: register --print and probe with no --profile read the receipt's id too.
	for name, err := range map[string]error{"checked": Checked(s), "state": stateErr, "register": Run(s, []string{"register", "--print"}, io.Discard), "probe": Run(s, []string{"probe"}, io.Discard)} {
		if err == nil || !strings.Contains(err.Error(), "profile fixture-one is not shipped") || !strings.HasSuffix(err.Error(), "; run factory host_adapter probe --profile <id>") || !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// expected from: t-10294PGG I2 (AR-9, AR-2): one parser gates cmd and Run, exit 2.
func TestCheckArgs(t *testing.T) {
	var coded interface{ ExitCode() int }
	for _, args := range [][]string{nil, {"x"}, {"list", "x"}, {"probe_state", "x"}, {"probe", "--profile"}, {"probe", "--profile", "../x"}, {"probe", "--profile", "a", "b"},
		{"register"}, {"register", "x"}, {"register", "--print", "--bogus"}, {"register", "--print", "--profile", "a", "--profile", "b"}} {
		check, run := CheckArgs(args), Run(local.Store{}, args, io.Discard)
		if check == nil || run == nil || check.Error() != run.Error() || !errors.As(run, &coded) || coded.ExitCode() != 2 || !strings.Contains(check.Error(), "use factory host_adapter") {
			t.Errorf("%q: check %v run %v", args, check, run)
		}
	}
	// the largest shapes pass; `register --write` is Run's consent refusal, exit 1.
	for _, args := range [][]string{{"list"}, {"probe"}, {"probe", "--profile", "a"}, {"probe_state"}, {"register", "--print", "--profile", "a"}, {"register", "--write", "x"}} {
		if err := CheckArgs(args); err != nil {
			t.Errorf("%q: %v", args, err)
		}
	}
	err := Run(local.Store{}, []string{"register", "--write"}, io.Discard)
	if err == nil || errors.As(err, &coded) || !strings.Contains(err.Error(), "registration refused") {
		t.Errorf("consent: %v", err)
	}
}

// A link or a directory at a profile path is refused, not followed (E4); the
// refusal names the profile file once (F2 of the piece 3 rereview4).
func TestProfileNotRegular(t *testing.T) {
	s := store(t)
	hosts := filepath.Join(s.Package, "data", "hosts")
	if err := os.Symlink("fixture-one.yaml", filepath.Join(hosts, "linked.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(hosts, "dir.yaml"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"linked", "dir"} {
		if _, _, err := load(s, id); err == nil || !strings.Contains(err.Error(), "regular file") || strings.Count(err.Error(), "data/hosts/"+id+".yaml") != 1 {
			t.Errorf("%s: %v", id, err)
		}
	}
}

// Proven is the typed host condition of the free context: no receipt and a probed
// profile both read as not proven (this build writes UNPROVEN everywhere).
func TestProven(t *testing.T) {
	s := store(t)
	if Proven(s) {
		t.Fatal("no receipt read as proven")
	}
	if _, err := run(t, s, "probe", "--profile", "fixture-one"); err != nil {
		t.Fatal(err)
	}
	if Proven(s) {
		t.Fatal("a probed profile read as proven")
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
	pkgProfile(t, s, "fixture-one", `{"id":"fixture-one","origin":"shipped","names":["test"],"registration_place":"settings.json","registration_form":"json_merge","entry_place":"ENTRY.md","session_source":"provided","session_id_from":"env:X_SESSION_ID","launch":{"status":"unknown: not tested"}`+withCommand+`}`)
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
		if _, _, err := load(s, "fixture-one"); err == nil || !strings.Contains(err.Error(), "data/hosts/fixture-one.yaml: command") {
			t.Errorf("%s: %v", name, err)
		}
	}
	pkgProfile(t, s, "fixture-one", strings.Replace(toyHostProfile, "ROW", `"head":["name: %(name)s"],"place":".c/%(name)s.md","call":"/%(name)s <request>"`, 1))
	if _, _, err := load(s, "fixture-one"); err != nil {
		t.Errorf("a head row using only %%(name)s: %v", err)
	}
}

const toyHostProfile = `{"id":"fixture-one","origin":"shipped","names":["test"],"registration_place":"s","registration_form":"json_merge","entry_place":"E.md","session_source":"provided","session_id_from":"env:X_SESSION_ID","launch":{"status":"unknown: not tested"},"command":{ROW}}`

// Expected from entry command spec N7 tests (1), (4) (F11 A, n7-7 replayed): after `grant`, `--answer none` and the
// same answer again are refused naming the person and --replace, and launch-grant.json is byte-identical.
func TestStandingGrantSurvivesTheAgent(t *testing.T) {
	s, _ := launchStore(t)
	testpkg.Must(t, func() error { _, err := run(t, s, "grant", "--answer", "grant"); return err }())
	before := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "launch-grant.json")))(t)
	for _, answer := range []string{"none", "grant"} {
		_, err := run(t, s, "grant", "--answer", answer)
		if err == nil || !strings.Contains(err.Error(), "only the person changes it") || !strings.Contains(err.Error(), "grant --answer none --replace") {
			t.Errorf("%s over a standing grant: %v", answer, err)
		}
		if after := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "launch-grant.json")))(t); !bytes.Equal(before, after) {
			t.Fatalf("%s changed the standing answer", answer)
		}
	}
}

// Expected from N7 tests (2), (3): each door shape passes CheckArgs and, run, records; --replace before --tool-config
// is refused; no file, an unreadable file and another profile's sha record without --replace.
func TestGrantDoors(t *testing.T) {
	s, _ := launchStore(t)
	cfg := filepath.Join(t.TempDir(), "c.json")
	testpkg.Must(t, os.WriteFile(cfg, []byte(`{"mcpServers":{"srv-a":{}}}`), 0o600))
	file := filepath.Join(s.Work, "launch-grant.json")
	for _, content := range []string{"", "not json", `{"answer":"grant","profile":"fixture-two","source":"person"}`} {
		if content != "" {
			testpkg.Must(t, os.WriteFile(file, []byte(content), 0o600))
		}
		if _, err := run(t, s, "grant", "--answer", "none"); err != nil {
			t.Errorf("record over %q refused: %v", content, err)
		}
		testpkg.Must(t, os.Remove(file))
	}
	for _, args := range [][]string{{"grant", "--answer", "grant", "--replace"}, {"grant", "--answer", "grant", "--tool-config", cfg, "--replace"}, {"grant", "--answer", "none", "--replace"}} {
		if err := CheckArgs(args); err != nil {
			t.Errorf("%q: %v", args, err)
		}
		if _, err := run(t, s, args...); err != nil {
			t.Errorf("%q: %v", args, err)
		}
		if g, ok := Grant(s); !ok || g.Answer != args[2] || args[2] == "grant" && len(args) == 6 && !slices.Equal(g.Servers, []string{"srv-a"}) {
			t.Errorf("%q recorded %+v", args, g)
		}
	}
	for _, args := range [][]string{{"grant", "--answer", "grant", "--replace", "--tool-config", cfg}, {"grant", "--answer", "none", "--tool-config", cfg}, {"grant", "--answer", "grant", "--replace", "--replace"}} {
		if err := CheckArgs(args); err == nil {
			t.Errorf("%q passed", args)
		}
	}
}

// Expected from: review t-10670LOQ F5 (W-658LOQ option b): a new launch receipt keeps tokens and holds no `cost`; an old receipt with
// `cost` is still read and its cost is never shown.
func TestLaunchReceiptHoldsNoCost(t *testing.T) {
	s, _ := launchStore(t)
	if _, err := run(t, s, "grant", "--answer", "grant"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, s, "probe", "--profile", "fixture-one"); err != nil {
		t.Fatal(err)
	}
	data := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "host-probe.json")))(t)
	if strings.Contains(string(data), `"cost"`) {
		t.Errorf("new receipt holds cost: %s", data)
	}
	old := strings.Replace(string(data), `"state": "confirmed"`, `"state": "confirmed", "cost": "0.77"`, 1)
	if old == string(data) {
		t.Fatalf("no confirmed launch to age: %s", data)
	}
	testpkg.Must(t, s.Write("host-probe.json", []byte(old)))
	out, err := run(t, s, "probe_state")
	if _, ok, why := Confirmed(s); err != nil || !ok || strings.Contains(out, "0.77") {
		t.Errorf("old receipt: %q %v %v %s", out, err, ok, why)
	}
}

// TestHookRuleRows: performer_writes and person_only are read by HookRules through the one decode; each defect of the two
// keys is refused naming the file, and HookTable (the points' reader) refuses what the decode cannot read.
func TestHookRuleRows(t *testing.T) {
	point := `{"id":"a","kind":"hook","need":"refuse","on_hook_failure":"closed","required":true,"floor":"X"}`
	dialect := `"dialects":{"p":{"quotes":["'"],"separators":[";"],"writers":[{"cmd":["rm"],"at":"all"}]}}`
	pair := `{"word":"w","verbs":["v"]}`
	po := func(inner string) string { return `"person_only":{` + inner + `}` }
	ok := `"performer_writes":["a"],` + po(`"program":"p","pairs":[`+pair+`]`)
	for name, tc := range map[string]struct {
		rows        string
		table, want bool
	}{
		"valid":              {ok, true, true},
		"both absent":        {``, true, false},
		"glob list empty":    {`"performer_writes":[],` + po(`"program":"p","pairs":[`+pair+`]`), true, false},
		"glob empty string":  {`"performer_writes":[""],` + po(`"program":"p","pairs":[`+pair+`]`), true, false},
		"person_only null":   {`"performer_writes":["a"],"person_only":null`, true, false},
		"no program":         {`"performer_writes":["a"],` + po(`"pairs":[`+pair+`]`), true, false},
		"no pairs":           {`"performer_writes":["a"],` + po(`"program":"p"`), true, false},
		"empty verb":         {`"performer_writes":["a"],` + po(`"program":"p","pairs":[{"word":"w","verbs":[""]}]`), true, false},
		"glob list wrong":    {`"performer_writes":"a",` + po(`"program":"p","pairs":[`+pair+`]`), false, false},
		"duplicate key":      {ok + `,"performer_writes":["b"]`, false, false},
		"unknown key in row": {`"performer_writes":["a"],` + po(`"program":"p","pairs":[`+pair+`],"x":1`), false, false},
		"unknown top key":    {ok + `,"extra":1`, false, false},
	} {
		pkg := hookPkg(t, point)
		body := `{"schema":"hook-points/1","points":[` + point + `],` + dialect
		if tc.rows != "" {
			body += `,` + tc.rows
		}
		if err := os.WriteFile(filepath.Join(pkg, "data", "hook-points.yaml"), []byte(body+`}`), 0600); err != nil {
			t.Fatal(err)
		}
		_, errTable := HookTable(pkg)
		_, errRules := HookRules(pkg)
		if (errTable == nil) != tc.table || (errRules == nil) != tc.want || errRules != nil && !strings.Contains(errRules.Error(), "data/hook-points.yaml") {
			t.Errorf("%s: table %v rules %v", name, errTable, errRules)
		}
	}
	rules, err := HookRules(filepath.Join("..", ".."))
	if err != nil || rules.PersonOnly.Program != "factory" || !slices.Contains(rules.PerformerWrites, "free/*/plan.json") {
		t.Errorf("shipped rows: %v %+v", err, rules)
	}
}

// TestPersonOnlyInDeny (finding 9 of t-10758IMT): each person_only row of the rules is in each shipped profile's deny_argv that has
// one, so the person's commands the hook refuses are denied to the launch too. At least one profile must carry the list.
func TestPersonOnlyInDeny(t *testing.T) {
	pkg := filepath.Join("..", "..")
	rules, err := HookRules(pkg)
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(pkg, "data", "hosts", "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, f := range files {
		id := strings.TrimSuffix(filepath.Base(f), ".yaml")
		p, _, err := load(local.Store{Package: pkg}, id)
		if err != nil || len(p.Launch.DenyArgv) == 0 {
			continue
		}
		checked++
		deny := strings.Join(p.Launch.DenyArgv, "\n")
		for _, pair := range rules.PersonOnly.Pairs {
			for _, verb := range pair.Verbs {
				if want := rules.PersonOnly.Program + " " + pair.Word + " " + verb; !strings.Contains(deny, want) {
					t.Errorf("%s: deny_argv lacks the person's command %q", id, want)
				}
			}
		}
	}
	if checked == 0 {
		t.Error("no shipped profile carries a deny_argv: the row proves nothing")
	}
}

// TestHookObject: the shipped profiles' hook rows read through HookOf; a payload becomes a Call by the rows (one translator),
// and every unreadable event is an error (record-file and generic battery rows).
func TestHookObject(t *testing.T) {
	pkg := filepath.Join("..", "..")
	with, without := testpkg.HostIDs(t, pkg)
	h, place, err := HookOf(pkg, with)
	if err != nil || place == "" || h.Event != "PreToolUse" {
		t.Fatalf("%s: %v %q %+v", with, err, place, h.Event)
	}
	if _, _, err = HookOf(pkg, without); err == nil || !strings.Contains(err.Error(), "data/hosts/"+without+".yaml") {
		t.Errorf("an `unknown:` hook row is an error naming the file: %v", err)
	}
	P := filepath.ToSlash(t.TempDir()) // absolute on every system
	ev := func(tool, input string) string {
		return `{"session_id":"s1","cwd":"` + P + `","tool_name":"` + tool + `","tool_input":` + input + `,"extra":[1]}`
	}
	for name, tc := range map[string]struct {
		in   string
		kind string // "" -> an error
		path string
		text string
	}{
		"write":              {ev("Write", `{"file_path":"`+P+`/a","content":"x"}`), "write", P + "/a", "x"},
		"edit empty text":    {ev("Edit", `{"file_path":"`+P+`/a"}`), "write", P + "/a", ""},
		"bash":               {ev("Bash", `{"command":"ls"}`), "exec", "", "ls"},
		"mcp prefix":         {ev("mcp__x__y", `{"q":1}`), "web", "", `{"q":1}`},
		"unknown tool":       {ev("Nope", `{}`), "refused", "", ""},
		"BOM and CRLF":       {"\ufeff{\r\n\"session_id\":\"s\",\"cwd\":\"" + P + "\",\"tool_name\":\"Read\",\"tool_input\":{}}", "read", "", ""},
		"empty":              {``, "", "", ""},
		"null":               {`null`, "", "", ""},
		"array":              {`[]`, "", "", ""},
		"session absent":     {`{"cwd":"` + P + `","tool_name":"Read","tool_input":{}}`, "", "", ""},
		"session wrong type": {`{"session_id":1,"cwd":"` + P + `","tool_name":"Read","tool_input":{}}`, "", "", ""},
		"cwd relative":       {`{"session_id":"s","cwd":"p","tool_name":"Read","tool_input":{}}`, "", "", ""},
		"input null":         {`{"session_id":"s","cwd":"` + P + `","tool_name":"Read","tool_input":null}`, "", "", ""},
		"path absent":        {ev("Write", `{"content":"x"}`), "", "", ""},
		"command wrong type": {ev("Bash", `{"command":["ls"]}`), "", "", ""},
		"over 1 MiB":         {ev("Write", `{"file_path":"`+P+`/a","content":"`+strings.Repeat("x", MaxEvent)+`"}`), "", "", ""},
		"just under 1 MiB":   {ev("Write", `{"file_path":"`+P+`/a","content":"`+strings.Repeat("x", MaxEvent-1000)+`"}`), "write", P + "/a", strings.Repeat("x", MaxEvent-1000)},
	} {
		c, err := Event(h, []byte(tc.in))
		if (err == nil) != (tc.kind != "") || err == nil && (c.Row.Kind != tc.kind || c.Path != tc.path || c.Text != tc.text) {
			t.Errorf("%s: %+v %v", name, c.Row.Kind, err)
		}
	}
}

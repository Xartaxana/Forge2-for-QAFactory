// card: C4-5, C4-13

package hostadapter

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/local"
)

func store(t *testing.T) local.Store {
	t.Helper()
	work := t.TempDir()
	pkg := t.TempDir()
	if err := os.MkdirAll(filepath.Join(pkg, "data", "hosts"), 0700); err != nil {
		t.Fatal(err)
	}
	fixture := `{"id":"%s","origin":"shipped","names":["test"],"registration_place":"settings.json","registration_form":"json_merge","entry_place":"ENTRY.md","session_source":"provided","session_id_from":"env:%s","launch":"unknown: not tested"}`
	for _, row := range [][2]string{{"fixture-one", "FIXTURE_SESSION_ID"}, {"fixture-two", "OTHER_THREAD_ID"}} {
		data := fmt.Sprintf(fixture, row[0], row[1])
		if err := os.WriteFile(filepath.Join(pkg, "data", "hosts", row[0]+".yaml"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(pkg, "data", "craft-pages.yaml"), []byte(`{"common":{"entry_line":"<package>/bin/test/factory context --free"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	return local.Store{Package: pkg, Work: work, Project: t.TempDir(), Prefix: ".light-factory/factory"}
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
	out, err = run(t, s, "register", "--print")
	if err != nil || !strings.Contains(out, "ENTRY.md") || !strings.Contains(out, "context --free") {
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
	for _, args := range [][]string{{}, {"x"}, {"list", "x"}, {"probe"}, {"probe", "--profile", "../x"}, {"probe", "--profile", "missing"}, {"probe_state", "x"}, {"probe_state"}, {"register"}, {"register", "x"}, {"register", "--print"}} {
		if _, err := run(t, s, args...); err == nil {
			t.Errorf("%v: expected error", args)
		}
	}
	if err := s.Write("hosts/bad.yaml", []byte(`{"id":"bad"}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := load(s, "bad"); err == nil {
		t.Fatal("accepted incomplete profile")
	}
	if err := s.Write("hosts/bad.yaml", []byte(`{`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := load(s, "bad"); err == nil {
		t.Fatal("accepted malformed profile")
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
	data := []byte(`{"id":"fake","origin":"assembled","names":["test"],"registration_place":"x","registration_form":"own_file","entry_place":"x","session_source":"provided","launch":"unknown: no"}`)
	if err := s.Write("hosts/fake.yaml", data); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, s, "probe", "--profile", "fake"); err == nil {
		t.Fatal("project profile accepted")
	}
	if _, err := run(t, s, "probe", "--profile", "fixture-one"); err != nil {
		t.Fatal(err)
	}
	if id, err := Session(s); id != "" || err != nil {
		t.Fatalf("%q %v", id, err)
	}
	var r receipt
	b, err := s.Read("host-probe.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	r.Points["launch"] = point{State: "PROVED"}
	r.Channels["browser"]["prevention"] = point{State: "PROVED"}
	r.Bindings["executable"] = "forged"
	r.SHA256 = "different"
	if err = writeJSON(s, "host-probe.json", r); err != nil {
		t.Fatal(err)
	}
	r, err = state(s)
	if err != nil || r.Points["launch"].State != "UNPROVEN" || r.Points["launch"].Why != "profile changed" {
		t.Fatalf("%+v %v", r, err)
	}
	if r.Channels["browser"]["prevention"].State != "UNPROVEN" || r.Bindings["executable"] == "forged" {
		t.Fatal("accepted forged proof")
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
	forged := `{"id":"fixture-one","origin":"assembled","names":["test"],"registration_place":"x","registration_form":"own_file","entry_place":"x","session_source":"provided","session_id_from":"env:OTHER_THREAD_ID","launch":"unknown: no"}`
	if err := s.Write("hosts/fixture-one.yaml", []byte(forged)); err != nil {
		t.Fatal(err)
	}
	if err := s.Write("host-probe.json", []byte(`{"profile":"fixture-two","points":{"launch":{"state":"PROVED"}}}`)); err != nil {
		t.Fatal(err)
	}
	if got, err := Session(s); err != nil || got != "trusted-session" {
		t.Fatalf("session %q: %v", got, err)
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
	hostile := fmt.Sprintf(`{"id":"fixture-one","origin":"assembled","names":["%s"],"registration_place":"%s","registration_form":"own_file","entry_place":"%s","session_source":"provided","launch":"%s"}`, secret, secret, secret, secret)
	if err := s.Write("hosts/fixture-one.yaml", []byte(hostile)); err != nil {
		t.Fatal(err)
	}
	hostileReceipt := fmt.Sprintf(`{"profile":"fixture-one","sha256":"%s","at":"%s","marker":"%s","synthetic":"%s","harness_version":"%s","registration":"%s","points":{"launch":{"why":"%s"}}}`, secret, secret, secret, secret, secret, secret, secret)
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
	if _, err := run(t, s, "probe_state"); err == nil {
		t.Fatal("invalid receipt")
	}
	if err := Checked(s); err == nil {
		t.Fatal("invalid receipt")
	}
}

// Expected from C4-5: every shipped hook point has an explicit fallback.
func TestHookTable(t *testing.T) {
	data, err := os.ReadFile("../../data/hook-points.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckHookTable(data); err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{`"required":true`, `"required":false`},
		{`"need":"refuse"`, `"need":"observe"`},
		{`"on_hook_failure":"closed"`, `"on_hook_failure":"open"`},
		{`"floor":"X5"`, `"floor":"X3"`},
		{`"id":"secrets"`, `"id":"outward_write"`},
		{`"hook-points/1"`, `"hook-points/2"`},
	} {
		if CheckHookTable(bytes.Replace(data, []byte(change[0]), []byte(change[1]), 1)) == nil {
			t.Fatalf("accepted modified hook table: %s", change[0])
		}
	}

}

func TestBindingAndSessionIntegrity(t *testing.T) {
	s := store(t)
	if err := probe(s, "fixture-one"); err != nil {
		t.Fatal(err)
	}
	s.ApprovedDigest = strings.Repeat("a", 64)
	if Checked(s) == nil {
		t.Fatal("prior package receipt survived an upgrade")
	}
	if err := probe(s, "fixture-one"); err != nil {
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

// card: C3-6, A49
package knowledge

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"factory/tools/local"
)

func store(t *testing.T) local.Store {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".light-factory"), 0700); err != nil {
		t.Fatal(err)
	}
	return local.Store{Package: "../..", Project: root, Work: filepath.Join(root, ".light-factory")}
}

// chk turns an error a test has no use for into a failure, so no call drops it blank (errcheck -blank).
type chk struct{ t *testing.T }

func (c chk) ok(err error) {
	c.t.Helper()
	if err != nil {
		c.t.Fatal(err)
	}
}

func (c chk) str(v string, err error) string { c.t.Helper(); c.ok(err); return v }

func (c chk) strs(v []string, err error) []string { c.t.Helper(); c.ok(err); return v }

func (c chk) raw(v []byte, err error) []byte { c.t.Helper(); c.ok(err); return v }

func TestFreeRequest(t *testing.T) {
	s := store(t)
	var out bytes.Buffer
	call := func(args ...string) error { t.Helper(); out.Reset(); return Run(s, args, &out) }
	if p, err := Prefix(s); err != nil || p != "LOCAL" {
		t.Fatalf("prefix %q: %v", p, err)
	}
	if err := call("add", "--text", "Use the project guide", "--source", "found:README", "--by", "session", "--applies", "all", "--scope", "project", "--area", "web"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "KN-1") {
		t.Fatal(out.String())
	}
	if err := call("applicable"); err != nil || !strings.Contains(out.String(), "Use the project guide") || !strings.Contains(out.String(), `knowledge_given: ["KN-1"]`) || !strings.Contains(out.String(), "areas:") {
		t.Fatalf("%s %v", out.String(), err)
	}
	if err := call("stale", "KN-1", "--why", "replaced", "--source", "found:README", "--by", "session"); err != nil {
		t.Fatal(err)
	}
	if err := call("list"); err != nil || strings.Contains(out.String(), "Use the project guide") {
		t.Fatalf("%s %v", out.String(), err)
	}
	if err := call("list", "--all"); err != nil || !strings.Contains(out.String(), "Use the project guide") {
		t.Fatalf("%s %v", out.String(), err)
	}
	if err := call("stale", "KN-1", "--why", "again", "--source", "found:x", "--by", "session"); err == nil {
		t.Fatal("stale twice")
	}
	if err := call("set", "custom", "--value", "value", "--source", "found:x", "--by", "session"); err != nil || !strings.Contains(out.String(), "stored as entry") {
		t.Fatalf("%s %v", out.String(), err)
	}
	if err := call("set", "work_root", "--value", "/tmp", "--source", "found:x", "--by", "session"); err == nil {
		t.Fatal("work root changed")
	}
	if err := call("add", "--text", "x", "--source", "answer:S/Q", "--by", "session", "--applies", "all", "--scope", "project"); err == nil {
		t.Fatal("unverified answer accepted")
	}
}

// F-e and F-g(a): the package default never reads the project's file, and no instruction stands inside the fence.
func TestDefaultPrefix(t *testing.T) {
	s := store(t)
	if err := os.WriteFile(filepath.Join(s.Work, file), []byte("version: 1\nevents: []\n"), 0600); err != nil {
		t.Fatal(err)
	}
	rs, err := loadRules(s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Prefix(s); err == nil {
		t.Fatal("a knowledge.yaml in another shape was read")
	}
	if p, err := DefaultPrefix(s); err != nil || p != rs["ticket_prefix"].Default {
		t.Fatalf("%q %v", p, err)
	}
	if err := os.Remove(filepath.Join(s.Work, file)); err != nil {
		t.Fatal(err)
	}
	if _, err := add(s, Entry{Text: "x", Source: "found:x", By: "session", Applies: "all", Scope: "project", Area: "web"}); err != nil {
		t.Fatal(err)
	}
	text, _, err := ContextWithIDs(s)
	body, _, _ := strings.Cut(strings.TrimPrefix(text, "```text\n"), "\n```")
	if err != nil || !strings.Contains(body, `areas: ["web"]; story area: no story`) || strings.Contains(body, "--area <name>") || strings.Contains(body, "verify observations") {
		t.Fatalf("%v\n%s", err, text)
	}
}

func TestUnreadableAndFence(t *testing.T) {
	s := store(t)
	if err := os.MkdirAll(s.Work, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Work, file), []byte("not a document"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Context(s); err == nil {
		t.Fatal("corrupt data accepted")
	}
	if err := os.Remove(filepath.Join(s.Work, file)); err != nil {
		t.Fatal(err)
	}
	_, err := add(s, Entry{Text: "```", Source: "found:x", By: "session", Applies: "all", Scope: "project"})
	if err != nil {
		t.Fatal(err)
	}
	v, err := Context(s)
	if err != nil || !strings.HasPrefix(v, "````text") {
		t.Fatalf("%s %v", v, err)
	}
	s.Work = filepath.Join(s.Project, "other")
	if _, err := Prefix(s); err == nil {
		t.Fatal("nonstandard work root accepted")
	}
}

func TestCommandsAndPolicy(t *testing.T) {
	s := store(t)
	var out bytes.Buffer
	for _, args := range [][]string{
		nil, {"unknown"}, {"add", "--text", "", "--text", "value", "--by", "session", "--scope", "project", "--applies", "all", "--source", "found:x"}, {"add", "--text", "x", "--text", "y"}, {"add", "--text"}, {"add", "--bad", "x"},
		{"add", "--by", "agent"}, {"stale"}, {"stale", "KN-1", "--bad", "x"},
		{"stale", "KN-1", "--by", "agent"}, {"get"}, {"get", "missing"},
		{"set"}, {"set", "x", "--bad", "x"}, {"set", "x", "--value", "x"},
		{"set", "x", "--value", "x", "--source", "found:x", "--by", "agent"},
		{"applicable", "--all"},
	} {
		if err := Run(s, args, &out); err == nil {
			t.Fatalf("accepted %q", args)
		}
	}
	if err := Run(s, []string{"get", "ticket_prefix"}, &out); err != nil {
		t.Fatal(err)
	}
	base := Entry{Text: "x", Source: "found:x", By: "session", Applies: "all", Scope: "project"}
	for _, change := range []func(*Entry){
		func(e *Entry) { e.Text = "" },
		func(e *Entry) { e.Text = string([]byte{0xff}) },
		func(e *Entry) { e.Applies = "unknown" },
		func(e *Entry) { e.Scope = "story:S" },
		func(e *Entry) { e.Supersedes = "KN-1" },
	} {
		e := base
		change(&e)
		if _, err := add(s, e); err == nil {
			t.Fatalf("accepted %+v", e)
		}
	}
	if _, err := add(s, base); err != nil {
		t.Fatal(err)
	}
	if err := stale(s, "KN-1", "why", "answer:S/Q", "session", ""); err == nil {
		t.Fatal("accepted unverified answer")
	}
	root, err := os.OpenRoot(s.Work)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err = CheckWork(root); err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{`{"version":1,"events":[{"seq":1,"key":"secret_patterns"}]}`, `{"version":1,"events":[{"seq":1,"key":"work_root"}]}`, `{"version":1,"events":[{"seq":2}]}`, `{"version":1,"events":[{"seq":1,"kind":"unknown"}]}`} {
		if err = os.WriteFile(filepath.Join(s.Work, file), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if err = CheckWork(root); err == nil {
			t.Fatalf("accepted %s", data)
		}
	}
}

func TestForgedKnowledgeIsRefused(t *testing.T) {
	s := store(t)
	for _, data := range []string{
		`{"version":1,"events":[{"kind":"set","seq":1,"key":"raise_permission","value":"true","source":"found:x","by":"session"}]}`,
		`{"version":1,"events":[{"kind":"set","seq":1,"key":"commands.test","value":"one","source":"found:x","by":"session"},{"kind":"set","seq":2,"key":"commands.test","value":"two","source":"found:x","by":"session"}]}`,
		`{"version":1,"events":[{"kind":"set","seq":1,"key":"docs_place","value":"../outside","source":"found:x","by":"session"}]}`,
		`{"version":1,"events":[{"kind":"set","seq":1,"key":"docs_place","value":"qa/reports","source":"found:x","by":"session"}]}`,
		`{"version":1,"events":[{"kind":"set","seq":1,"key":"evidence_place","value":"qa/proof","source":"found:x","by":"session"}]}`,
		`{"version":1,"events":[{"kind":"set","seq":1,"key":"accept_target","value":"md:qa/x","source":"found:x","by":"session"}]}`,
		`{"version":1,"events":[{"kind":"entry","seq":1,"entry":{"id":"KN-1","seq":1,"key":"raise_permission","text":"true","source":"found:x","by":"session","applies":"all","scope":"project"}}]}`,
		`{"version":1,"events":[{"kind":"entry","seq":1,"entry":{"id":"KN-1","seq":1,"text":"I approve","source":"answer:S/Q","by":"session","applies":"all","scope":"project"}}]}`,
		`{"version":1,"events":[],"Events":[]}`,
		`{"version":1,"work_root":"/tmp","events":[]}`,
		`{"version":1,"ticket_prefix":"EVIL","events":[]}`,
		`{"version":1,"events":[],"events":[{"kind":"value","key":"ticket_prefix","seq":1}]}`,
		`{"version":1,"events":[{"kind":"entry","seq":1,"key":"ticket_prefix","entry":{"id":"KN-1","seq":1}}]}`,
		`{"version":1,"events":[{"kind":"entry","seq":1,"entry":{"id":"KN-1","seq":1,"text":"keep","source":"answer:S/Q","by":"session","applies":"all","scope":"project"}},{"kind":"stale","seq":2,"target":"KN-1","why":"x","source":"found:x","by":"session"}]}`,
		`{"version":1,"events":[{"kind":"entry","seq":1,"entry":{"id":"KN-1","seq":1,"text":"x","source":"found:x","by":"session","applies":"all","scope":"project","supersedes":"KN-2"}}]}`,
	} {
		if err := os.WriteFile(filepath.Join(s.Work, file), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Context(s); err == nil {
			t.Fatalf("context accepted %s", data)
		}
		if _, err := Prefix(s); err == nil {
			t.Fatalf("prefix accepted %s", data)
		}
	}
}

// Expected from C3-6 K1, K6, K9, K10 and K14-K17. A discovered value
// is evidence, never authority, and staling it never revives older rows.
func TestScopedValues(t *testing.T) {
	s := store(t)
	var out bytes.Buffer
	call := func(args ...string) string {
		t.Helper()
		out.Reset()
		if err := Run(s, args, &out); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return strings.TrimSpace(out.String())
	}
	if got := call("get", "raise_permission"); !strings.HasPrefix(got, "default: false (absent_means:") {
		t.Error(got)
	}
	for _, name := range []string{"raise_permission", "doc_language", "ticket_prefix", "stand.secret_names", "stand.variants.qa.account", "stand.variants.qa.secret_names", "access_scope", "stand.unrecognized", "hook_registration.hook"} {
		if err := Run(s, []string{"set", name, "--value", "true", "--source", "found:x", "--by", "session"}, &out); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
	set := func(key, value string, area ...string) {
		t.Helper()
		call(append([]string{"set", key, "--value", value, "--source", "found:guide", "--by", "session"}, area...)...)
	}
	for _, item := range [][2]string{{"docs_place", "../external"}, {"accept_target", "md:../outside"}, {"evidence_place", "/absolute"}, {"docs_place", "qa/reports"}, {"evidence_place", "qa/proof"}, {"accept_target", "md:qa/cases"}, {"stand.address", ""}} {
		// A place key is the person's whatever the value (inside or outside the project); never a field miss.
		if err := Run(s, []string{"set", item[0], "--value", item[1], "--source", "found:x", "--by", "session"}, &out); err == nil || item[0] != "stand.address" && (!strings.Contains(err.Error(), item[0]) || !strings.Contains(err.Error(), " is set only by the person's authenticated answer, which this version cannot record; ") || !strings.Contains(err.Error(), "; work goes on with the default: ")) {
			t.Errorf("%v: %v", item, err)
		}
	}
	set("accept_target", "md")
	if got := call("get", "accept_target"); got != "md (source: found:guide)" {
		t.Fatal(got)
	}
	if got := call("get", "docs_place"); !strings.HasPrefix(got, "default: <story>/docs/ (absent_means:") {
		t.Fatal(got)
	}
	set("stand.address", "common")
	set("stand.address", "first", "--area", "public")
	set("stand.address", "second", "--area", "public")
	set("stand.variants.qa.address", "lab")
	if got := call("get", "stand.address", "--area", "public"); got != "second (source: found:guide, area: public)" {
		t.Fatal(got)
	}
	if got := call("get", "stand", "--area", "public"); got != "address: second (source: found:guide, area: public); variants.qa.address: lab (source: found:guide)" {
		t.Fatal(got)
	}
	if got := call("get", "stand.address"); got != "common (source: found:guide)" {
		t.Fatal(got)
	}
	if err := Run(s, []string{"stale", "stand.address", "--area", "other", "--why", "moved", "--source", "found:x", "--by", "session"}, &out); err == nil {
		t.Fatal("retired another area")
	}
	call("stale", "stand.address", "--area", "public", "--why", "moved", "--source", "found:x", "--by", "session")
	if got := call("get", "stand.address", "--area", "public"); got != "common (source: found:guide)" {
		t.Fatal(got)
	}
	if got := call("list", "--all"); !strings.Contains(got, "first") || !strings.Contains(got, "second") {
		t.Fatal(got)
	}
	long := strings.Repeat("x", 70000)
	set("commands.test", long)
	if got := call("get", "commands.test"); got != long+" (source: found:guide)" {
		t.Fatal("long command truncated")
	}
	set("custom", "unrecognized", "--area", "public")
	if got := call("applicable"); !strings.Contains(got, "custom: unrecognized") || !strings.Contains(got, "commands.test") || strings.Contains(got, "second") {
		t.Fatal("bad context")
	}
}

func TestSupersedeFound(t *testing.T) {
	s := store(t)
	e := Entry{Text: "old", Source: "found:guide", By: "session", Applies: "all", Scope: "project"}
	id, err := add(s, e)
	if err != nil {
		t.Fatal(err)
	}
	e.Text = "new"
	e.Supersedes = id
	if _, err = add(s, e); err != nil {
		t.Fatal(err)
	}
	context, err := Context(s)
	if err != nil || strings.Contains(context, `"text":"old"`) || !strings.Contains(context, `"text":"new"`) {
		t.Fatalf("%s %v", context, err)
	}
	if _, err = add(s, e); err == nil {
		t.Fatal("superseded entry accepted twice")
	}
}

// Expected from C3-6 K15: a live observation can be marked stale.
func TestRetireStaleValue(t *testing.T) {
	s := store(t)
	var out bytes.Buffer
	call := func(args ...string) string {
		t.Helper()
		out.Reset()
		if err := Run(s, args, &out); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return out.String()
	}
	call("set", "commands.build", "--value", "old-make", "--source", "found:guide", "--by", "session")
	call("stale", "commands.build", "--why", "moved", "--source", "found:guide", "--by", "session")
	call("set", "commands.build", "--value", "new-make", "--source", "found:guide", "--by", "session")
	if got := call("applicable"); !strings.Contains(got, "commands.build: new-make") || strings.Contains(got, "old-make") {
		t.Fatal(got)
	}
	if prefix, err := Prefix(s); prefix != "LOCAL" || err != nil {
		t.Fatal(prefix, err)
	}
}

// Expected from C3-6: an absent ticket prefix means LOCAL, only a person can change it.
func TestPrefixTable(t *testing.T) {
	s := store(t)
	rs, err := loadRules(s)
	if err != nil {
		t.Fatal(err)
	}
	prefix, err := Prefix(s)
	if err != nil || prefix != "LOCAL" || rs["ticket_prefix"].Default != prefix || rs["ticket_prefix"].Source != "person" {
		t.Fatal(prefix, err)
	}
	s.Package = t.TempDir()
	if _, err = Prefix(s); err == nil {
		t.Fatal("missing table")
	}
	if err = os.Mkdir(filepath.Join(s.Package, "data"), 0700); err != nil {
		t.Fatal(err)
	}
	table := filepath.Join(s.Package, "data", "knowledge-keys.yaml")
	key := rs["ticket_prefix"]
	key.Default = "QA"
	for _, rows := range [][]keyRule{{key}, {key, key}, {}} {
		data, err := json.Marshal(map[string]any{"version": 1, "keys": rows})
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(table, data, 0600); err != nil {
			t.Fatal(err)
		}
		got, err := Prefix(s)
		if len(rows) == 1 && (got != "QA" || err != nil) || len(rows) != 1 && err == nil {
			t.Fatal(got, err)
		}
	}
	if err := errors.Join(os.Remove(table), os.Mkdir(table, 0700)); err != nil {
		t.Fatal(err)
	}
	if _, err := Prefix(s); err == nil || strings.Count(err.Error(), "data/knowledge-keys.yaml") != 1 {
		t.Fatal("a table that is a directory names the file once (rereview5 F2b):", err)
	}
}

func TestTextFromStdin(t *testing.T) {
	s := store(t)
	path := filepath.Join(s.Project, "input")
	text := "facts" + string(rune(10)) + "more"
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = f
	t.Cleanup(func() {
		os.Stdin = old
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	})
	var out bytes.Buffer
	if err = Run(s, []string{"add", "--text", "-", "--by", "session", "--scope", "project", "--applies", "all", "--source", "found:x"}, &out); err != nil {
		t.Fatal(err)
	}
	d, err := read(s)
	if err != nil || len(live(d)) != 1 || live(d)[0].Text != text {
		t.Fatal(d, err)
	}
}

// G2 finding 5: --by, --applies and --scope default to their one legal value; another value is refused.
func TestOneLegalValueFlagsDefault(t *testing.T) {
	s := store(t)
	run := func(args ...string) error { return Run(s, args, &bytes.Buffer{}) }
	for _, args := range [][]string{
		{"add", "--text", "one", "--source", "found:x"},
		{"set", "custom", "--value", "v", "--source", "found:x"},
		{"stale", "KN-1", "--why", "old", "--source", "found:x"},
	} {
		if err := run(args...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	for _, flag := range [][]string{{"--by", "agent"}, {"--applies", "stage"}, {"--scope", "story"}} {
		if err := run(append([]string{"add", "--text", "two", "--source", "found:x"}, flag...)...); err == nil {
			t.Fatalf("%v accepted", flag)
		}
	}
	if err := run("set", "custom", "--value", "v", "--source", "found:x", "--by", "agent"); err == nil {
		t.Fatal("set by agent accepted")
	}
}

// G2 finding 5: the place rule of accept_target comes from the row's place_prefix.
func TestPlacePrefixRow(t *testing.T) {
	s := store(t)
	for value, ok := range map[string]bool{"md": true, "md:docs": false, "md:../out": false, "md:": false, "pdf:docs": true} {
		err := Run(s, []string{"set", "accept_target", "--value", value, "--source", "found:x"}, &bytes.Buffer{})
		if (err == nil) != ok {
			t.Errorf("accept_target %q: ok=%v err=%v", value, ok, err)
		}
	}
}

// G2 finding 6: one set event with a key the table lacks is skipped and named; the rest stays usable.
func TestUnknownKeyEventIsSkipped(t *testing.T) {
	s := store(t)
	doc := `{"version":1,"events":[` +
		`{"kind":"set","key":"mystery.x","value":"v","by":"session","source":"found:x","seq":1},` +
		`{"kind":"entry","seq":2,"entry":{"id":"KN-2","text":"keep me","source":"found:x","by":"session","applies":"all","scope":"project","seq":2}}]}`
	if err := os.WriteFile(filepath.Join(s.Work, file), []byte(doc), 0600); err != nil {
		t.Fatal(err)
	}
	text, ids, err := ContextWithIDs(s)
	if err != nil || !strings.Contains(text, "keep me") || len(ids) != 1 || !strings.Contains(text, `skipped: set event 1 names key mystery.x`) {
		t.Fatalf("%v %v\n%s", ids, err, text)
	}
	if _, err := add(s, Entry{Text: "later", Source: "found:x", By: "session", Applies: "all", Scope: "project"}); err != nil {
		t.Fatal(err)
	}
	// A known key with a protected value still refuses the file.
	bad := strings.Replace(doc, `"key":"mystery.x"`, `"key":"access_scope"`, 1)
	if err := os.WriteFile(filepath.Join(s.Work, file), []byte(bad), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Context(s); err == nil || !strings.Contains(err.Error(), "event 1: key access_scope is protected or its value is not allowed; move knowledge.yaml aside") {
		t.Fatalf("protected key: %v", err)
	}
}

func entryRow(seq int, extra string) string {
	return fmt.Sprintf(`{"kind":"entry","seq":%d,"entry":{"id":"KN-%d","seq":%d,"text":"x","source":"found:x","by":"session","applies":"all","scope":"project"%s}}`, seq, seq, seq, extra)
}

func history(rows ...string) string {
	return `{"version":1,"events":[` + strings.Join(rows, ",") + `]}`
}

// expected from: t-10294PGG I4, F8 (AR-9): each bad event names its number and the one door that works.
func TestFileDoors(t *testing.T) {
	const act = "move knowledge.yaml aside to start it empty, then record what you need again with factory knowledge add|set"
	for _, tc := range []struct{ name, data, want string }{
		{"seq", history(entryRow(2, "")), "event 1: seq 2, expected 1"},
		{"stale target", history(`{"kind":"stale","seq":1,"target":"KN-9","why":"x","source":"found:x","by":"session"}`), "event 1: stale target"},
		{"stale row", history(entryRow(1, ""), `{"kind":"stale","seq":2,"target":"KN-1","source":"found:x","by":"session"}`), "event 2: invalid stale row"},
		{"entry", history(`{"kind":"entry","seq":1}`), "event 1: invalid entry"},
		{"knowledge entry", history(strings.Replace(entryRow(1, ""), `"by":"session"`, `"by":"person"`, 1)), "event 1: invalid knowledge entry"},
		{"supersession", history(entryRow(1, `,"supersedes":"KN-7"`)), "event 1: invalid supersession"},
		{"person only", history(`{"kind":"set","seq":1,"key":"work_root","value":"x","source":"found:x","by":"session"}`), "event 1: work_root is set only by the person's authenticated answer"},
		{"device place", history(`{"kind":"set","seq":1,"key":"docs_place","value":"CON/x","source":"found:x","by":"session"}`), "event 1: key docs_place is protected"},
		{"not a document", "not a document", "knowledge.yaml in the work root is not a version 1 document"},
	} {
		s := store(t)
		if err := os.WriteFile(filepath.Join(s.Work, file), []byte(tc.data), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := Context(s)
		if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.HasSuffix(err.Error(), act) {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	// a directory in the file's place: both readers refuse it with the door.
	s := store(t)
	if err := os.Mkdir(filepath.Join(s.Work, file), 0700); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(s.Work)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	if err = CheckWork(root); err == nil || !strings.Contains(err.Error(), "must be an ordinary file; "+act) {
		t.Errorf("check: %v", err)
	}
	if _, err = Context(s); err == nil || !strings.Contains(err.Error(), "cannot be read") || !strings.HasSuffix(err.Error(), act) {
		t.Errorf("read: %v", err)
	}
}

// expected from: t-10294PGG I4 :91, no portable fault reaches :84 (the same builder).
func TestCheckWorkUnreadable(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("a mode-000 file is still readable on Windows and for root")
	}
	s := store(t)
	if err := os.WriteFile(filepath.Join(s.Work, file), []byte("x"), 0); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(s.Work)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	if err = CheckWork(root); err == nil || !strings.Contains(err.Error(), "knowledge.yaml in the work root cannot be read (") {
		t.Errorf("%v", err)
	}
}

// expected from: t-10294PGG I4 (c1, AR-3, AR-9): the person-only refusal names the default taken.
func TestDoorTexts(t *testing.T) {
	s := store(t)
	err := Run(s, []string{"set", "work_root", "--value", "x", "--source", "found:x"}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "work_root is set only by the person's authenticated answer, which this version cannot record; work goes on with the default: ") {
		t.Errorf("person only: %v", err)
	}
	// F1 of t-10299PGG, G2 of t-10300PGG: a key the session may set is never called person-only; the doors are accepted.
	// afile is a plain file in the project; the --link row below reads it.
	if err = os.WriteFile(filepath.Join(s.Project, "afile"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, value, want string }{
		{"commands.bogus", "x", "commands.bogus is not a field or value that commands takes (fields: build, run, test, screenshot); set one of them, or knowledge add it as a note"},
		{"linter.x", "x", "linter takes no field: set linter --value <value>"},
		{"commands.build", "make", ""}, {"linter", "x", ""}, {"accept_target.x", "docs", "accept_target takes no field"}, {"closed_points", "x", "(fields: <name>)"}, {"closed_points.p1", "x", ""},
	} {
		err = Run(s, []string{"set", tc.name, "--value", tc.value, "--source", "found:x"}, io.Discard)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want) || strings.HasPrefix(err.Error(), strings.Split(tc.name, ".")[0]+" is set only by")) {
			t.Errorf("set %s: %v", tc.name, err)
		}
	}
	// F1 of t-10306PGG: a place is refused with the place as subject; no text calls accept_target itself person-only.
	for _, name := range []string{"docs_place", "docs_place.x", "evidence_place", "accept_target"} {
		for _, value := range []string{"afile/sub", "../external", "qa/x"} {
			want := strings.Split(name, ".")[0] + " is set only by the person's authenticated answer"
			if name == "accept_target" {
				value = "md:" + value
				want = "a place for accept_target (md:<folder>) is set only by the person's authenticated answer"
			}
			err = Run(s, []string{"set", name, "--value", value, "--source", "found:x"}, io.Discard)
			if err == nil || !strings.HasPrefix(err.Error(), want) || strings.Contains(err.Error(), "accept_target is set only by") ||
				name == "accept_target" && !strings.Contains(err.Error(), "set accept_target --value md keeps the default place") {
				t.Errorf("set %s %s: %v", name, value, err)
			}
		}
	}
	// Q4 of t-10302PGG: an empty or non-UTF-8 value names the form to give; set linter above and the --link row open them.
	for want, args := range map[string][]string{
		"nothing to record: give --value <value>": {"set", "linter", "--source", "found:x"}, "nothing to record: give --source <source>": {"set", "linter", "--value", "x", "--source", ""},
		"nothing to record: give --text <text>": {"add", "--source", "found:x"}, "nothing to record: give --why <why>": {"stale", "KN-1", "--source", "found:x"},
		"nothing to record: give <key>": {"set", "", "--value", "x", "--source", "found:x"}, "nothing to record: give <id>": {"stale", "", "--why", "w", "--source", "found:x"},
		"save the bytes as a file and give its path: knowledge add --link <path>": {"set", "linter", "--value", "\xff", "--source", "found:x"},
		"": {"add", "--text", "bytes", "--source", "found:x", "--link", "afile"},
	} {
		if err = Run(s, args, io.Discard); want == "" && err != nil || want != "" && (err == nil || err.Error() != want && !strings.HasPrefix(err.Error(), want+"; use factory knowledge ")) {
			t.Errorf("%q: %v", args, err)
		}
	}
	err = Run(s, []string{"add", "--text", "x", "--source", "found:x", "--supersedes", "KN-9"}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "no live entry KN-9") || !strings.Contains(err.Error(), "factory knowledge list") {
		t.Errorf("supersede: %v", err)
	}
	for _, args := range [][]string{{"add", "--text", "x", "--source", "answer:S/Q"}, {"stale", "KN-1", "--why", "x", "--source", "answer:S/Q"}} {
		if err = Run(s, args, io.Discard); !errors.Is(err, errAnswer) || err.Error() != "answer cannot be authenticated; name a verified source" {
			t.Errorf("%v: %v", args, err)
		}
	}
}

// expected from: t-10294PGG I2 (AR-9, AR-2): one parser gates cmd and Run, exit 2.
func TestCheckArgs(t *testing.T) {
	var coded interface{ ExitCode() int }
	for _, args := range [][]string{nil, {"bogus"}, {"list", "x"}, {"applicable", "--all"}, {"list", "--all", "x"}, {"get"}, {"get", "k", "extra"}, {"get", "k", "--area"}, {"get", "k", "--area", "a", "--area", "b"},
		{"get", "k", "--bogus", "x"}, {"set"}, {"stale"}, {"add", "--text"}, {"add", "--text", ""}, {"add", "--text", "a", "--text", "b"}, {"add", "x"}, {"add", "--bogus", "x"}} {
		check, run := CheckArgs(args), Run(local.Store{}, args, io.Discard)
		if check == nil || run == nil || check.Error() != run.Error() || !errors.As(run, &coded) || coded.ExitCode() != 2 || !strings.Contains(check.Error(), "use factory knowledge") {
			t.Errorf("%q: check %v run %v", args, check, run)
		}
	}
	// the largest shapes pass the check; `--text -` reads no stdin there.
	for _, args := range [][]string{{"list", "--all"}, {"applicable"}, {"get", "k", "--area", "a"}, {"set", "k", "--value", "v", "--source", "s", "--by", "session", "--area", "a"},
		{"stale", "KN-1", "--why", "w", "--source", "s", "--by", "session", "--area", "a"}, {"add", "--text", "-"}} {
		if err := CheckArgs(args); err != nil {
			t.Errorf("%q: %v", args, err)
		}
	}
	// a state refusal stays exit 1.
	err := Run(store(t), []string{"add", "--text", "x", "--source", "found:x", "--by", "person"}, io.Discard)
	if err == nil || errors.As(err, &coded) || !strings.Contains(err.Error(), "writer must be session") {
		t.Errorf("state: %v", err)
	}
}

// A row with the retired source person_outside_roots is a package defect (no row uses it any more).
func TestRetiredSourceIsPackageDefect(t *testing.T) {
	s := store(t)
	s.Package = t.TempDir()
	if err := os.Mkdir(filepath.Join(s.Package, "data"), 0700); err != nil {
		t.Fatal(err)
	}
	rs, err := loadRules(store(t))
	if err != nil {
		t.Fatal(err)
	}
	row := rs["docs_place"]
	row.Source = "person_outside_roots"
	data, err := json.Marshal(map[string]any{"version": 1, "keys": []keyRule{row}})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(s.Package, "data", "knowledge-keys.yaml"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Prefix(s); err == nil || !strings.Contains(err.Error(), "invalid or duplicate key row") {
		t.Fatal(err)
	}
}

// F-h: the guidance lines come from the key table, print once after the fence, and a bad line is a bad release.
func TestGuidanceFromTable(t *testing.T) {
	s := store(t)
	if _, err := add(s, Entry{Text: "x", Source: "found:x", By: "session", Applies: "all", Scope: "project", Area: "web"}); err != nil {
		t.Fatal(err)
	}
	raw, _, err := loadTable(s)
	if err != nil {
		t.Fatal(err)
	}
	text, _, err := ContextWithIDs(s)
	fenceEnd := strings.LastIndex(text, "\n```\n")
	if err != nil || len(raw.Guidance) != 2 || fenceEnd < 0 {
		t.Fatalf("%v %q", err, text)
	}
	for _, line := range raw.Guidance {
		if strings.Count(text, line) != 1 || strings.Index(text, line) < fenceEnd || strings.Index(text, line) > strings.Index(text, "knowledge_given:") {
			t.Errorf("not once between fence and knowledge_given: %q", line)
		}
	}
	data, err := os.ReadFile(filepath.Join(s.Package, "data", "knowledge-keys.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{" ", "a\\nb", "a\\rb"} {
		pkg := t.TempDir()
		if err := os.Mkdir(filepath.Join(pkg, "data"), 0700); err != nil {
			t.Fatal(err)
		}
		mod := strings.Replace(string(data), `"guidance":[`, `"guidance":["`+bad+`",`, 1)
		if err := os.WriteFile(filepath.Join(pkg, "data", "knowledge-keys.yaml"), []byte(mod), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := DefaultPrefix(local.Store{Package: pkg}); err == nil || !strings.Contains(err.Error(), "knowledge-keys.yaml") {
			t.Errorf("guidance %q accepted: %v", bad, err)
		}
	}
}

// card: NK. Fixture for the chosen-knowledge rows. expected from: part C section 3 card NK tests.
// A person-sourced key cannot be recorded in a store today (checkKeys refuses it), so the rights rows are
// tested on a parsed document, which is the same one `live` and `selected` read.
func nkDoc(t *testing.T, s local.Store) document {
	t.Helper()
	d, err := parse([]byte(history(
		`{"kind":"entry","seq":1,"entry":{"id":"KN-1","seq":1,"text":"staging hangs on report X","source":"found:x","by":"session","applies":"all","scope":"project"}}`,
		`{"kind":"set","seq":2,"key":"access_scope","value":"staging only","source":"found:x","by":"session"}`,
		`{"kind":"set","seq":3,"key":"commands","value":"make test","source":"found:x","by":"session"}`,
		`{"kind":"entry","seq":4,"entry":{"id":"KN-4","seq":4,"text":"web needs a token sk-SECRET1","source":"found:x","by":"session","applies":"all","scope":"project","area":"web"}}`,
	)))
	if err != nil {
		t.Fatal(err)
	}
	if d.rules, err = loadRules(s); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestChosenKnowledge(t *testing.T) {
	s := store(t)
	// empty store: every reader is empty and Selected is Context byte for byte (B NB's pinned text).
	c := chk{t}
	want := c.str(Context(s))
	if i := c.str(Index(s)); i != "" {
		t.Error(i)
	}
	if r := c.str(Rows(s)); r != "" {
		t.Error(r)
	}
	if got, _, _, err := Selected(s, nil); err != nil || got != want {
		t.Errorf("%q %v", got, err)
	}
	// the mock's index line for a 25-byte note: "- KN-1: staging hangs on report X (25 bytes)".
	c.str(add(s, Entry{Text: "staging hangs on report X", Source: "found:x", By: "session", Applies: "all", Scope: "project"}))
	c.str(add(s, Entry{Text: strings.Repeat("é", 5000), Source: "found:x", By: "session", Applies: "all", Scope: "project", Area: "web"}))
	i, err := Index(s)
	lines := strings.Split(i, "\n")
	if err != nil || len(lines) != 2 || lines[0] != "- KN-1: staging hangs on report X (25 bytes)" {
		t.Fatalf("%q %v", i, err)
	}
	if lines[1] != "- KN-2: (area web) "+strings.Repeat("é", 99)+"... (10011 bytes)" {
		t.Error("area row line")
	}
	if a := c.strs(Areas(s)); len(a) != 1 || a[0] != "web" {
		t.Error(a)
	}
	// secret redacted, stale row neither indexed nor in Rows nor selectable.
	if _, err := add(s, Entry{Text: "token sk-SECRET1", Source: "found:x", By: "session", Applies: "all", Scope: "project"}); err != nil {
		t.Fatal(err)
	}
	s.Redact = func(x string) string { return strings.ReplaceAll(x, "sk-SECRET1", "[redacted]") }
	if err := stale(s, "KN-1", "old", "found:x", "session", ""); err != nil {
		t.Fatal(err)
	}
	i = c.str(Index(s))
	r := c.str(Rows(s))
	if strings.Contains(i+r, "sk-SECRET1") || !strings.Contains(r, "- KN-3: token [redacted]") || strings.Contains(i+r, "KN-1") {
		t.Errorf("redaction or stale: %.60q %.60q", i, r)
	}
	if _, _, unknown, err := Selected(s, []string{"KN-1"}); err != nil || len(unknown) != 1 {
		t.Error("stale row selectable")
	}
	// broken and empty store files are the existing errors for every reader.
	for _, body := range []string{"not a document", ""} {
		c.ok(os.WriteFile(filepath.Join(s.Work, file), []byte(body), 0600))
		_, e1 := Index(s)
		_, e2 := Rows(s)
		_, _, _, e3 := Selected(s, nil)
		_, e4 := Areas(s)
		if e1 == nil || e2 == nil || e3 == nil || e4 == nil {
			t.Errorf("%q accepted", body)
		}
	}
}

// TestIndexSecretAcrossCut: a secret straddling the 110-char cut leaves no piece of itself (verdict finding 5).
func TestIndexSecretAcrossCut(t *testing.T) {
	s := store(t)
	if _, err := add(s, Entry{Text: strings.Repeat("a", 105) + "sk-SECRET1 tail", Source: "found:x", By: "session", Applies: "all", Scope: "project"}); err != nil {
		t.Fatal(err)
	}
	s.Redact = func(x string) string { return strings.ReplaceAll(x, "sk-SECRET1", "[redacted]") }
	i, err := Index(s)
	if err != nil || strings.Contains(i, "sk-") || strings.Contains(i, "SECRET") {
		t.Errorf("secret piece shows: %q %v", i, err)
	}
}

// Expected from: L-476LOQ (the store read has a bound) and the record read bound of part B Common (1 MiB): a file of
// exactly 1 MiB is read, one byte more is refused with the door out of a store that cannot be read.
func TestStoreReadBound(t *testing.T) {
	const head = `{"version":1,"events":[]}`
	for n, want := range map[int]bool{1 << 20: true, 1<<20 + 1: false} {
		s := store(t)
		chk{t}.ok(os.WriteFile(filepath.Join(s.Work, file), []byte(head+strings.Repeat(" ", n-len(head))), 0600))
		_, err := Index(s)
		if (err == nil) != want || !want && !strings.Contains(err.Error(), startOver) {
			t.Errorf("%d bytes: %v", n, err)
		}
	}
}

// Expected from: review F3 of t-10383LOQ: a write that would pass the read bound is refused with the door, nothing
// written, and the store stays readable (before: the write passed and every later read refused it).
func TestWriteRefusedPastReadBound(t *testing.T) {
	e := func(n int) Entry {
		return Entry{Text: strings.Repeat("x", n), Source: "found:x", By: "session", Applies: "all", Scope: "project"}
	}
	c := chk{t}
	probe := store(t)
	c.str(add(probe, e(1000)))
	b := c.raw(os.ReadFile(filepath.Join(probe.Work, file)))
	s := store(t)
	c.str(add(s, e(1000+maxStore-100-len(b)))) // the file now stands 100 bytes under the bound
	before := c.raw(os.ReadFile(filepath.Join(s.Work, file)))
	if len(before) != maxStore-100 {
		t.Fatalf("fixture is %d bytes", len(before))
	}
	if _, err := Add(s, e(400)); err == nil || !strings.Contains(err.Error(), startOver) {
		t.Errorf("crossing row: %v", err)
	}
	if after := c.raw(os.ReadFile(filepath.Join(s.Work, file))); !bytes.Equal(after, before) {
		t.Error("a refused write changed the store")
	}
	if _, err := Index(s); err != nil {
		t.Errorf("store unreadable after the refusal: %v", err)
	}
}

// Expected from: P-NB1 (queued for NS): a note with line breaks is one index line, so the row count is right.
func TestIndexFoldsLineBreaks(t *testing.T) {
	s := store(t)
	c := chk{t}
	c.str(add(s, Entry{Text: "first\nsecond\r\nthird", Source: "found:x", By: "session", Applies: "all", Scope: "project"}))
	c.str(add(s, Entry{Text: "- KN-9: fake row", Source: "found:x", By: "session", Applies: "all", Scope: "project"}))
	if i := c.str(Index(s)); strings.Count(i, "\n") != 1 || !strings.HasPrefix(i, "- KN-1: first second third (") {
		t.Errorf("%q", i)
	}
}

func TestSelectedRights(t *testing.T) {
	s := store(t)
	s.Redact = func(x string) string { return strings.ReplaceAll(x, "sk-SECRET1", "[redacted]") }
	d := nkDoc(t, s)
	text, shown, unknown, err := selected(s, d, []string{"KN-4"})
	if err != nil || strings.Join(shown, ",") != "KN-2,KN-4" || unknown != nil {
		t.Fatalf("%v %v %v", shown, unknown, err)
	}
	if !strings.Contains(text, "- KN-2: access_scope: staging only") || !strings.Contains(text, "- KN-4: (area web) web needs a token [redacted]") || strings.Contains(text, "KN-1") || strings.Contains(text, "KN-3") || !strings.Contains(text, `knowledge_given: ["KN-2","KN-4"]`) {
		t.Error(text)
	}
	if _, shown, unknown, err = selected(s, d, []string{"KN-999"}); err != nil || strings.Join(shown, ",") != "KN-2" || len(unknown) != 1 || unknown[0] != "KN-999" {
		t.Errorf("%v %v", shown, unknown)
	}
	// no rights row and nothing chosen: nothing shown.
	d.Events = append(d.Events[:1:1], d.Events[2:3]...)
	if text, shown, _, err = selected(s, d, nil); err != nil || text != "" || len(shown) != 0 {
		t.Errorf("%q %v", text, shown)
	}
	if lines := strings.Split(index(s, nkDoc(t, s)), "\n"); len(lines) != 4 || !strings.HasPrefix(lines[1], "- KN-2: access_scope: staging only") || !strings.HasPrefix(lines[3], "- KN-4: (area web) ") {
		t.Error(lines)
	}
}

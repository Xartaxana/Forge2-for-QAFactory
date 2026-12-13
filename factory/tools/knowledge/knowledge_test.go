// card: C3-6, A49
package knowledge

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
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
	return local.Store{Project: root, Work: filepath.Join(root, ".light-factory")}
}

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
		nil, {"unknown"}, {"add", "--text"}, {"add", "--bad", "x"},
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
	if err := stale(s, "KN-1", "why", "answer:S/Q", "session"); err == nil {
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

// Expected from C3-6: an absent ticket prefix means LOCAL, only a person can change it.
func TestPrefixTable(t *testing.T) {
	data, err := os.ReadFile("../../data/knowledge-keys.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Keys []struct {
			Key, Default string
			Source       string `json:"source_must_be"`
		}
	}
	if err = json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	prefix, err := Prefix(store(t))
	if err != nil || len(table.Keys) != 1 {
		t.Fatal(err)
	}
	key := table.Keys[0]
	if key.Key != "ticket_prefix" || !knownKey(key.Key) || key.Default != prefix || key.Source != "person" {
		t.Fatal("invalid prefix policy")
	}
}

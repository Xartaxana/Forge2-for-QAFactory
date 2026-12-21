// card: L-343JGZ (node N1b-2)

package hook

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/local"
	"factory/tools/opened"
	pagescheck "factory/tools/pages_check"
)

// site is one temp world: a project holding the real package's data the way an install lays it out.
type site struct {
	t                                  *testing.T
	project, pkg, work, other, profile string
}

func newSite(t *testing.T) site {
	t.Helper()
	for _, k := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_AGENT", "FACTORY_ATTEMPT", "FACTORY_STORY", "FACTORY_TRUST_SHA256"} {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := site{t: t, project: filepath.Join(root, "proj"), other: filepath.Join(root, "elsewhere")}
	s.work, s.pkg = filepath.Join(s.project, ".light-factory"), filepath.Join(s.project, ".light-factory", "factory")
	if err = os.CopyFS(filepath.Join(s.pkg, "data"), os.DirFS(filepath.Join("..", "..", "data"))); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"src", "tests", ".git", ".light-factory/requests"} {
		if err = os.MkdirAll(filepath.Join(s.project, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err = os.MkdirAll(s.other, 0o700); err != nil {
		t.Fatal(err)
	}
	s.profile, _ = hostIDs(t, s.pkg)
	s.branch("main")
	return s
}

func (s site) branch(name string) {
	s.t.Helper()
	if err := os.WriteFile(filepath.Join(s.project, ".git", "HEAD"), []byte("ref: refs/heads/"+name+"\n"), 0o600); err != nil {
		s.t.Fatal(err)
	}
}

func (s site) at(rel string) string { return filepath.Join(s.project, filepath.FromSlash(rel)) }

// call runs the hook on one event; extra adds payload keys (agent_id, cwd).
func (s site) call(point, session, tool string, input map[string]any, extra map[string]any) (int, string) {
	s.t.Helper()
	ev := map[string]any{"session_id": session, "cwd": s.project, "tool_name": tool, "tool_input": input}
	for k, v := range extra {
		ev[k] = v
	}
	data, err := json.Marshal(ev)
	if err != nil {
		s.t.Fatal(err)
	}
	var errs strings.Builder
	return Run(s.pkg, Args{point, s.profile}, bytes.NewReader(data), &errs), errs.String()
}

func (s site) write(rel string) (string, map[string]any) {
	return "Write", map[string]any{"file_path": s.at(rel), "content": "x"}
}

func sh(text string) (string, map[string]any) { return "Bash", map[string]any{"command": text} }

// launch binds the call by the launch field of the hook's env.
func launch(t *testing.T) { t.Setenv("FACTORY_KIND", "performer") }

// TestRefusedWithDoors (1): each refusal exits 2, every stderr line headed by the marker, naming its door; the door's own move
// then passes in the same world (the legitimate version of the refused act).
func TestRefusedWithDoors(t *testing.T) {
	s := newSite(t)
	launch(t)
	outside := filepath.Join(s.other, "n.txt")
	type row struct {
		name, tool string
		in         map[string]any
		door, walk string // walk: a path (below the project) the door's move writes, "" when the door is a sentence to the person
	}
	var rows []row
	add := func(name, door, walk string, tool string, in map[string]any) {
		rows = append(rows, row{name, tool, in, door, walk})
	}
	patches, plan, evidence := ".light-factory/free/t-1/patches/a.patch", ".light-factory/free/t-1/plan.json", ".light-factory/free/t-1/evidence/n.txt"
	tool, in := "Write", map[string]any{"file_path": s.project + "/tests/../src/a.go", "content": "x"} // Join would clean the `..` away
	add("dotdot", "without `..`", evidence, tool, in)
	for name, text := range map[string]string{"mv": "mv src/a tests/a", "git switch": "git switch other", "sed -i": "sed -i s/a/b/ src/a.go", "heredoc": "cat > src/x <<EOF\nhi\nEOF", "redirect": "echo x > src/y"} {
		tool, in = sh(text)
		add(name, "free ask", patches, tool, in)
	}
	for _, rel := range []string{".light-factory/free/t-1/questions/1.answer.md", ".light-factory/free/t-1/checks/1.said.md", ".light-factory/free/t-1/pages/p1.md", ".light-factory/collect/x",
		".light-factory/probe/s/refuse-1", ".light-factory/requests/journal.jsonl", ".light-factory/opened.jsonl", ".light-factory/launch-grant.json", ".light-factory/factory/data/x.yaml"} {
		tool, in = s.write(rel)
		add(rel, "written by its commands", plan, tool, in)
	}
	add("outside", "evidence/", evidence, "Write", map[string]any{"file_path": outside, "content": "x"})
	add("person free said", "the person's", "", "Bash", map[string]any{"command": "/x/bin/factory free said --task t"})
	add("person env grant", "the person's", "", "Bash", map[string]any{"command": "env -u FACTORY_KIND factory host_adapter grant"})
	add("person exe suffix", "the person's", "", "Bash", map[string]any{"command": `"C:/x/factory.exe" host_adapter register`})
	add("spawn", "do this work in this launch", "", "Agent", map[string]any{})
	add("refused tool", "use Write", patches, "NotebookEdit", map[string]any{})
	add("no row", "use Write", patches, "NoSuchTool", map[string]any{})
	add("unbalanced quote", "cannot be read", patches, "Bash", map[string]any{"command": "echo 'x > src/a"})
	for _, r := range rows {
		code, door := s.call("outward_write", "S", r.tool, r.in, nil)
		lines := strings.Split(strings.TrimSpace(door), "\n")
		if code != Refuse || !strings.Contains(door, r.door) || !strings.HasPrefix(door, marker) || !strings.HasPrefix(lines[len(lines)-1], marker) {
			t.Errorf("%s: exit %d, stderr %q", r.name, code, door)
		}
		if tool, in := s.write(r.walk); r.walk != "" {
			if code, door = s.call("outward_write", "S", tool, in, nil); code != Allow || door != "" {
				t.Errorf("%s: the door's move %s: exit %d %q", r.name, r.walk, code, door)
			}
		}
	}
	t.Run("a link into src", func(t *testing.T) { linkRefused(t, s) })
}

// linkRefused: a write through a link into src/ is the product path (a junction on Windows, which needs no privilege).
func linkRefused(t *testing.T, s site) {
	link := s.at("tests/L")
	cmd := exec.Command("cmd", "/c", "mklink", "/J", link, s.at("src"))
	if runtime.GOOS != "windows" {
		cmd = exec.Command("ln", "-s", s.at("src"), link)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skip("no link:", err, string(out))
	}
	tool, in := s.write("tests/L/a.go")
	if code, door := s.call("outward_write", "S", tool, in, nil); code != Refuse || !strings.Contains(door, "patches/") {
		t.Errorf("link into src: %d %q", code, door)
	}
}

// TestAllowed (2): every performer_writes row, a new patches folder, an opened glob on its branch (and not on another).
func TestAllowed(t *testing.T) {
	s := newSite(t)
	launch(t)
	rules, err := rulesOf(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range rules {
		rel := strings.NewReplacer("/*/", "/t-1/", "<n>", "2", "**", "a/b", "*", "x").Replace(g)
		tool, in := s.write(".light-factory/" + rel)
		if code, door := s.call("outward_write", "S", tool, in, nil); code != Allow || door != "" {
			t.Errorf("%s: %d %q", rel, code, door)
		}
	}
	tool, in := s.write(".light-factory/free/t-1/patches/new/dir/x.patch")
	if code, door := s.call("outward_write", "S", tool, in, nil); code != Allow || door != "" {
		t.Errorf("a new patches folder: %d %q", code, door)
	}
	store := local.Store{Project: s.project, Work: s.work}
	if err = opened.Add(store, opened.Row{Glob: "src/ok/**", Branch: "main", Task: "t-1", Question: 1, Option: "allow", At: "2026-12-21T10:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	tool, in = s.write("src/ok/a_test.go")
	if code, _ := s.call("outward_write", "S", tool, in, nil); code != Allow {
		t.Errorf("opened glob on its branch: %d", code)
	}
	s.branch("other")
	if code, _ := s.call("outward_write", "S", tool, in, nil); code != Refuse {
		t.Errorf("opened glob on another branch: %d", code)
	}
	s.branch("main")
	if tool, in = s.write("src/closed/a.go"); true {
		if code, _ := s.call("outward_write", "S", tool, in, nil); code != Refuse {
			t.Errorf("a place no row opens (a knowledge-only permission opens nothing): %d", code)
		}
	}
}

// rulesOf reads gate-rules `over` through its one reader and checks each file name of it against the shipped globs; it returns the globs.
func rulesOf(s site) ([]string, error) {
	gates, err := pagescheck.ReadGateRules(s.pkg)
	if err != nil {
		return nil, err
	}
	w, err := open(s.pkg, s.profile)
	if err != nil {
		return nil, err
	}
	for _, g := range gates {
		for _, o := range g.Over {
			if !strings.Contains(o, ".") {
				continue // a kind of artifact, not a file
			}
			if (&judgment{world: w, cwd: s.project}).workRoot("free/x/"+strings.ReplaceAll(o, "<n>", "2")) != "" {
				return nil, os.ErrInvalid
			}
		}
	}
	return w.rules.PerformerWrites, nil
}

// TestBinding (3): who is judged. A launch field, an open request's session; another session and a printed request pass silent.
func TestBinding(t *testing.T) {
	s := newSite(t)
	journal := filepath.Join(s.work, "requests", "journal.jsonl")
	start := func(session string) string {
		return `{"kind":"free_start","at":"2026-12-21T10:00:00Z","session":"` + session + `","request":"r-0a1b2c3d","ticket":"LOCAL-1","ticket_by":"assigned"}` + "\n"
	}
	if err := os.WriteFile(journal, []byte(start("S1")+"{broken\n"+start("printed:S3")), 0o600); err != nil {
		t.Fatal(err)
	}
	tool, in := s.write("src/a.go")
	code, door := s.call("outward_write", "S1", tool, in, nil)
	if code != Refuse || !strings.Contains(door, "free resume --task r-0a1b2c3d --choice stop") || !strings.Contains(door, "patches/") {
		t.Errorf("an open request's session: %d %q", code, door)
	}
	for _, session := range []string{"S2", "S3", "printed:S3", "unknown"} {
		if code, door = s.call("outward_write", session, tool, in, nil); code != Allow || door != "" {
			t.Errorf("session %s is no request's: %d %q", session, code, door)
		}
	}
	if code, door = s.call("outward_write", "S1", "Agent", map[string]any{}, nil); code != Allow || door != "" {
		t.Errorf("a session-bound spawn: %d %q", code, door)
	}
	if code, _ = s.call("outward_write", "S1", tool, in, map[string]any{"agent_id": "child"}); code != Refuse {
		t.Errorf("a child's call is judged by the same id: %d", code)
	}
	if code, _ = s.call("outward_write", "S1", tool, in, map[string]any{"cwd": s.other}); code != Refuse {
		t.Errorf("a cwd outside the project: %d (the package's project is judged)", code)
	}
	launch(t)
	if code, _ = s.call("outward_write", "S2", tool, in, nil); code != Refuse {
		t.Errorf("a launch field binds any session: %d", code)
	}
	if code, door = s.call("outward_write", "S2", "Agent", map[string]any{}, nil); code != Refuse || !strings.Contains(door, "this launch") {
		t.Errorf("spawn under env: %d %q", code, door)
	}
}

// TestSecrets: the secrets point judges text of write, exec and web through the store's one detector; the door names no match.
func TestSecrets(t *testing.T) {
	s := newSite(t)
	launch(t)
	key := "AKIA" + "IOSFODNN7EXAMPLE"
	for tool, in := range map[string]map[string]any{"Write": {"file_path": s.at("src/a"), "content": "k=" + key}, "Bash": {"command": "echo " + key}, "WebSearch": {"query": key}} {
		code, door := s.call("secrets", "S", tool, in, nil)
		if code != Refuse || strings.Contains(door, key) || !strings.Contains(door, "<secret>") {
			t.Errorf("%s: %d %q", tool, code, door)
		}
	}
	if code, _ := s.call("secrets", "S", "Write", map[string]any{"file_path": s.at("src/a"), "content": "k=<secret>"}, nil); code != Allow {
		t.Errorf("the rewrite: %d", code)
	}
	if code, _ := s.call("secrets", "S", "Read", map[string]any{"file_path": key}, nil); code != Allow {
		t.Errorf("a read carries no text: %d", code)
	}
}

// hostIDs are the shipped host rows by what they hold: one with a hook object, one that says `unknown:`; the tests name no host.
func hostIDs(t testing.TB, pkg string) (with, without string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(pkg, "data", "hosts", "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		id := strings.TrimSuffix(filepath.Base(f), ".yaml")
		if _, _, err := hostadapter.HookOf(pkg, id); err == nil {
			with = id
		} else {
			without = id
		}
	}
	if with == "" || without == "" {
		t.Fatalf("shipped hosts: with %q without %q", with, without)
	}
	return with, without
}

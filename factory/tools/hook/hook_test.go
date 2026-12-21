// card: L-343JGZ (node N1b-2)

package hook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/opened"
	pagescheck "factory/tools/pages_check"
	"factory/tools/testpkg"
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
	s.profile, _ = testpkg.HostIDs(t, s.pkg)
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
	for _, rel := range []string{".light-factory/requests/journal.jsonl", ".light-factory/opened.jsonl", ".light-factory/launch-grant.json"} { // finding 14: the state files by Edit too
		add("Edit "+rel, "written by its commands", plan, "Edit", map[string]any{"file_path": s.at(rel), "old_string": "a", "new_string": "b"})
	}
	add("outside", "evidence/", evidence, "Write", map[string]any{"file_path": outside, "content": "x"})
	add("person free said", "the person's", "", "Bash", map[string]any{"command": "/x/bin/factory free said --task t"})
	add("env option before the program", "cannot be read", patches, "Bash", map[string]any{"command": "env -u FACTORY_KIND factory host_adapter grant"})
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
	// her free words about a place are a knowledge row, never an opened one: the write stays refused (finding 12)
	s.know(`{"kind":"entry","seq":1,"entry":{"id":"KN-1","seq":1,"text":"tests may be written in src/closed","source":"found:x","by":"session","applies":"all","scope":"project"}}`)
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
	// finding 3: a session binding narrows performer_writes to its own request (a mutant that skipped the narrowing passed unseen)
	planTool, planIn := s.write(".light-factory/free/r-0a1b2c3d/plan.json")
	if code, door = s.call("outward_write", "S1", planTool, planIn, nil); code != Allow || door != "" {
		t.Errorf("the own request's plan.json: %d %q", code, door)
	}
	planTool, planIn = s.write(".light-factory/free/r-other/plan.json")
	if code, _ = s.call("outward_write", "S1", planTool, planIn, nil); code != Refuse {
		t.Errorf("another request's plan.json: %d", code)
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

// know writes the project's knowledge file from event rows (her words), nothing when none.
func (s site) know(rows ...string) {
	s.t.Helper()
	testpkg.Must(s.t, os.WriteFile(filepath.Join(s.work, "knowledge.yaml"), []byte(`{"version":1,"events":[`+strings.Join(rows, ",")+`]}`), 0o600))
}

func place(seq int, key, value string) string {
	return fmt.Sprintf(`{"kind":"set","seq":%d,"key":%q,"value":%q,"source":"answer:T1/1","by":"person"}`, seq, key, value)
}

// TestPersonOnlyWords (finding 1): a person-only command is a command of the text, read by the shell reader's split: a heredoc
// body, a quoted operand and a comment name it without running it; as the command word it is refused after a prefix word, a
// separator and a path.
func TestPersonOnlyWords(t *testing.T) {
	s := newSite(t)
	launch(t)
	for name, tc := range map[string]struct {
		text string
		want int
	}{
		"heredoc body naming it": {"cat > .light-factory/free/t-1/answer.md <<EOF\nthe person runs factory free said --task t-1\nEOF", Allow},
		"quoted operand":         {`git commit -m "document factory free said"`, Allow},
		"comment":                {"ls # factory free said --task t", Allow},
		"command word":           {"factory free said --task t", Refuse},
		"after a prefix word":    {"time factory free said --task t", Refuse},
		"after a separator":      {"ls; factory free resume --task t --choice stop", Refuse},
		"after and, with a path": {"ls && /x/bin/factory host_adapter grant", Refuse},
	} {
		tool, in := sh(tc.text)
		if code, door := s.call("outward_write", "S", tool, in, nil); code != tc.want || tc.want == Refuse && !strings.Contains(door, "the person's") {
			t.Errorf("%s: exit %d %q", name, code, door)
		}
	}
}

// TestPlaces (finding 6): her docs_place and evidence_place join performer_writes when they lie below the work root, as the place
// and everything below it; outside it, absent, empty, unreadable or with a `..` they join nothing and refuse nothing by themselves.
func TestPlaces(t *testing.T) {
	s := newSite(t)
	launch(t)
	// N3: a leading slash names the filesystem root where paths.Place reads it absolute (Linux) and the project root where it does
	// not (Windows has no drive in it); the row follows the resolver, not a platform guess.
	slashWant := Allow
	if filepath.IsAbs("/x") {
		slashWant = Refuse
	}
	for name, tc := range map[string]struct {
		knowledge string // the file's text; "" removes it
		rel       string
		want      int
	}{
		"docs place, a file below it":                {place(1, "docs_place", ".light-factory/qa/docs"), ".light-factory/qa/docs/a/b.md", Allow},
		"the place itself":                           {place(1, "docs_place", ".light-factory/qa/docs"), ".light-factory/qa/docs", Allow},
		"evidence place":                             {place(1, "evidence_place", ".light-factory/qa/proof/"), ".light-factory/qa/proof/p.txt", Allow},
		"a sibling of the place":                     {place(1, "docs_place", ".light-factory/qa/docs"), ".light-factory/qa/docsx/a.md", Refuse},
		"the other key's place, unset":               {place(1, "docs_place", ".light-factory/qa/docs"), ".light-factory/qa/proof/p.txt", Refuse},
		"a place outside the work root":              {place(1, "docs_place", "qa/reports"), "qa/reports/a.md", Refuse},
		"outside place, opened row of the work root": {place(1, "docs_place", "qa/requests"), ".light-factory/requests/journal.jsonl", Refuse},
		"her absolute place inside the project":      {place(1, "docs_place", s.at(".light-factory/qa/docs")), ".light-factory/qa/docs/a.md", Allow},
		"a place with a leading slash":               {place(1, "docs_place", "/.light-factory/qa/docs"), ".light-factory/qa/docs/a.md", slashWant},
		"a place with a .. segment":                  {place(1, "docs_place", ".light-factory/x/../qa"), ".light-factory/qa/a.md", Refuse},
		"the work root itself":                       {place(1, "docs_place", ".light-factory"), ".light-factory/requests/journal.jsonl", Refuse},
		"an empty place":                             {place(1, "docs_place", ""), ".light-factory/qa/docs/a.md", Refuse},
		"no knowledge":                               {"", ".light-factory/qa/docs/a.md", Refuse},
		"unreadable knowledge":                       {"{garbage", ".light-factory/qa/docs/a.md", Refuse},
		"unreadable knowledge, own file":             {"{garbage", ".light-factory/free/t-1/plan.json", Allow},
	} {
		path := filepath.Join(s.work, "knowledge.yaml")
		if tc.knowledge == "" {
			testpkg.Must(t, os.RemoveAll(path))
		} else if strings.HasPrefix(tc.knowledge, `{"kind"`) {
			s.know(tc.knowledge)
		} else {
			testpkg.Must(t, os.WriteFile(path, []byte(tc.knowledge), 0o600))
		}
		tool, in := s.write(tc.rel)
		if code, door := s.call("outward_write", "S", tool, in, nil); code != tc.want {
			t.Errorf("%s: %s exit %d %q", name, tc.rel, code, door)
		}
	}
}

// TestUnreadableProfile (finding 8): an exec row naming a dialect the table has no row for is an unreadable profile, exit 2 (open
// refuses the profile before any binding is read, so one call proves both roads); the `unknown:` dialect row stays unjudged (cmd's TestHookSecrets).
func TestUnreadableProfile(t *testing.T) {
	s := newSite(t)
	file := filepath.Join(s.pkg, "data", "hosts", s.profile+".yaml")
	saved, err := os.ReadFile(file)
	testpkg.Must(t, err)
	body := strings.ReplaceAll(string(saved), `"dialect":"posix"`, `"dialect":"posx"`)
	if body == string(saved) {
		t.Fatal("the shipped profile names no posix dialect: the row below proves nothing")
	}
	testpkg.Must(t, os.WriteFile(file, []byte(body), 0o600))
	tool, in := sh("echo x > src/a.go")
	if code, door := s.call("outward_write", "S", tool, in, nil); code != Refuse || !strings.Contains(door, "cannot read the profile") || !strings.Contains(door, "posx") {
		t.Errorf("unbound: %d %q", code, door)
	}
}

// TestBadProjectPattern (finding 7): a project pattern that does not compile reaches the hook with knowledge's door, the file to move.
func TestBadProjectPattern(t *testing.T) {
	s := newSite(t)
	s.know(`{"kind":"set","seq":1,"key":"secret_patterns","value":"zz(","source":"answer:T1/1","by":"session"}`)
	tool, in := s.write("src/a.go")
	if code, door := s.call("secrets", "S", tool, in, nil); code != Refuse || !strings.Contains(door, "move knowledge.yaml aside") {
		t.Errorf("%d %q", code, door)
	}
}

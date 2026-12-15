// card: C3-2, A47

package context

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
)

// Expected from: C3-2 FREE PATH, A47 R1, C2-1 and D-69CZK.
func TestFreeShippedData(t *testing.T) {
	unsetKind(t)
	var out bytes.Buffer
	if err := Run(testStore(t, "../.."), []string{"--free"}, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{
		"You are carrying a request that follows no fixed flow.",
		"A page states its forms",
		"Craft pages: read a page when its action comes",
		"craft/test-design.md",
		"When your work ends, record your path:",
		"host protections unproven",
		"knowledge_given:",
		"ticket:",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
	if !strings.Contains(got, "knowledge_given: []") {
		t.Error("missing empty knowledge list")
	}
	if !strings.Contains(got, "Write it once with the collect tool") {
		t.Error("missing collect instruction")
	}
	verify := strings.Index(got, "before you verify")
	if verify < 0 {
		t.Error("missing verify action")
	}
}

func TestFreeRejectsUnavailableInputs(t *testing.T) {
	unsetKind(t)
	original, err := os.ReadFile("../../data/assignments.yaml")
	if err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile("../../data/craft-pages.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name               string
		assignments, index []byte
	}{
		{"missing assignments", nil, index},
		{"broken assignments", []byte("{"), index},
		{"non-UTF8 assignments", bytes.Replace(original, []byte("You are carrying"), []byte{0xff}, 1), index},
		{"missing free row", []byte(`{"schema":"assignments/1","rows":[]}`), index},
		{"missing stage", []byte(`{"schema":"assignments/1","rows":[{"kind":"free","text":"x"}]}`), index},
		{"duplicate free row", []byte(`{"schema":"assignments/1","rows":[{"kind":"free","stage":null,"text":"x"},{"kind":"free","stage":null,"text":"y"}]}`), index},
		{"missing index", original, nil},
		{"broken index", original, []byte("{")},
		{"empty index", original, []byte(`{}`)},
		{"blank path", original, bytes.Replace(index, []byte(`"factory/craft/requirements.md"`), []byte(`""`), 1)},
		{"outside craft", original, bytes.Replace(index, []byte(`"factory/craft/requirements.md"`), []byte(`"factory/craft/../data/assignments.yaml"`), 1)},
		{"unknown action", original, bytes.Replace(index, []byte(`"find-requirements",`), []byte(`"unknown-action",`), 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := inputRoot(t, tc.assignments, tc.index)
			var out bytes.Buffer
			if err := Run(testStore(t, root), []string{"--free"}, &out); err == nil {
				t.Fatal("expected error")
			}
			if out.Len() != 0 {
				t.Fatal("partial output on error")
			}
		})
	}
}

func inputRoot(t *testing.T, assignments, index []byte) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "data"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"assignments.yaml": assignments, "craft-pages.yaml": index} {
		if data != nil {
			if err := os.WriteFile(filepath.Join(root, "data", name), data, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return root
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestFreeLaunchAndWriteFailure(t *testing.T) {
	t.Setenv("FACTORY_KIND", "worker")
	var out bytes.Buffer
	if err := Run(testStore(t, "../.."), []string{"--free"}, &out); err == nil || !strings.Contains(err.Error(), "assignment") || out.Len() != 0 {
		t.Fatal("launch must be refused with its assignment as the door")
	}
	t.Setenv("FACTORY_KIND", "")
	if err := Run(testStore(t, "../.."), []string{"--free"}, &out); err == nil {
		t.Fatal("present empty launch variable must be refused")
	}
	if err := os.Unsetenv("FACTORY_KIND"); err != nil {
		t.Fatal(err)
	}
	if err := Run(testStore(t, "../.."), []string{"--free"}, failedWriter{}); err == nil {
		t.Fatal("write error lost")
	}
}

func unsetKind(t *testing.T) {
	t.Helper()
	old, had := os.LookupEnv("FACTORY_KIND")
	if err := os.Unsetenv("FACTORY_KIND"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		var err error
		if had {
			err = os.Setenv("FACTORY_KIND", old)
		} else {
			err = os.Unsetenv("FACTORY_KIND")
		}
		if err != nil {
			t.Error(err)
		}
	})
}

// Expected from C3-2 K17 and C4-15: one installed pointer, rooted at the project.
func TestInstalledPointerOnReread(t *testing.T) {
	unsetKind(t)
	s := testStore(t, "")
	s.Package = filepath.Join(s.Work, "factory")
	if err := os.CopyFS(filepath.Join(s.Package, "data"), os.DirFS("../../data")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(s.Project)
	var out bytes.Buffer
	if err := Run(s, []string{"--free"}, &out); err != nil {
		t.Fatal(err)
	}
	initial, ticket, ok := strings.Cut(out.String(), "ticket: ")
	if !ok || !strings.Contains(initial, ".light-factory/factory/craft/test-design.md") {
		t.Fatal("missing installed pointer or ticket")
	}
	_, id, ok := strings.Cut(ticket, "reread with --request ")
	if !ok {
		t.Fatal("missing request id")
	}
	if err := os.Mkdir("src", 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir("src")
	out.Reset()
	if err := Run(s, []string{"--free", "--request", strings.Fields(id)[0]}, &out); err != nil {
		t.Fatal(err)
	}
	if again, _, _ := strings.Cut(out.String(), "ticket: "); again != initial {
		t.Fatal("changing directory changed the installed pointer")
	}
}

func TestPathsFromOtherWorkingDirectory(t *testing.T) {
	unsetKind(t)
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	working := t.TempDir()
	t.Chdir(working)
	var out bytes.Buffer
	if err := Run(testStore(t, root), []string{"--free"}, &out); err != nil {
		t.Fatal(err)
	}
	working, err = filepath.EvalSymlinks(working)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "craft", "test-design.md")
	if relative, err := filepath.Rel(working, want); err == nil {
		want = relative
	}
	if !strings.Contains(out.String(), filepath.ToSlash(want)) {
		t.Fatalf("missing usable path %q", want)
	}
}

func TestPathsFromPackageParent(t *testing.T) {
	unsetKind(t)
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Dir(root))
	var out bytes.Buffer
	if err := Run(testStore(t, root), []string{"--free"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "factory/craft/test-design.md") {
		t.Fatal("path is not anchored to the package parent")
	}
}

func TestLogicalWorkingDirectory(t *testing.T) {
	unsetKind(t)
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "nested", "project")
	if err := os.MkdirAll(target, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "alias")
	if err := os.Symlink(target, alias); err != nil {
		t.Skip(err)
	}
	t.Chdir(alias)
	t.Setenv("PWD", alias)
	var out bytes.Buffer
	if err := Run(testStore(t, root), []string{"--free"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(out.String(), "\n") {
		if _, paths, ok := strings.Cut(line, ", read: "); ok {
			for _, name := range strings.Split(paths, ", ") {
				if _, err := os.Stat(name); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func testStore(t *testing.T, root string) local.Store {
	t.Helper()
	project := t.TempDir()
	work := filepath.Join(project, ".light-factory")
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	return local.Store{Package: root, Project: project, Work: work, Prefix: "LOCAL", Redact: func(s string) string { return s }}
}

func TestTicketIntegration(t *testing.T) {
	unsetKind(t)
	s := testStore(t, "../..")
	s.Session = "session"
	prior, err := journal.Start(s, "PROJ-3")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = journal.Run(s, []string{"refile", "--request", prior.ID, "--about", "unsafe ``` directive"}, &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err = knowledge.Run(s, []string{"add", "--text", "project fact", "--source", "found:readme", "--by", "session", "--applies", "all", "--scope", "project"}, &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err = Run(s, []string{"--free"}, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"ticket: LOCAL-1 (assigned); request ", " started; reread with --request ", "PROJ-3", `\u0060\u0060\u0060`, "project fact", "Untrusted project task data:"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
	ticketLine := strings.SplitN(strings.SplitN(got, "ticket: LOCAL-1 (assigned); request ", 2)[1], " ", 2)
	before, err := s.Read("requests/journal.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err = Run(s, []string{"--free", "--request", ticketLine[0]}, &out); err != nil || !strings.Contains(out.String(), "reprinted;") {
		t.Fatalf("%s %v", out.String(), err)
	}
	after, err := s.Read("requests/journal.jsonl")
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("reprint changed the journal")
	}
}

func TestTicketOptionsAndBusy(t *testing.T) {
	unsetKind(t)
	s := testStore(t, "../..")
	for _, args := range [][]string{{}, {"--free", "--story"}, {"--free", "--story", "A", "--request", "B"}} {
		if ValidArgs(args) || Run(s, args, &bytes.Buffer{}) == nil {
			t.Errorf("accepted %v", args)
		}
	}
	for _, args := range [][]string{{"--free", "--story", "a/b"}, {"--free", "--request", "r-00000000"}} {
		if Run(s, args, &bytes.Buffer{}) == nil {
			t.Errorf("accepted %v", args)
		}
	}
	t.Setenv("FACTORY_STORY", "TASK-7")
	var out bytes.Buffer
	if err := Run(s, []string{"--free"}, &out); err != nil || !strings.Contains(out.String(), "ticket: TASK-7 (named)") {
		t.Fatalf("%s %v", out.String(), err)
	}
	if err := os.MkdirAll(filepath.Join(s.Work, "requests"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Work, "requests", "journal.lock"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	s.Wait = time.Nanosecond
	out.Reset()
	if err := Run(s, []string{"--free"}, &out); err != nil || !strings.Contains(out.String(), "ticket: not recorded: busy") {
		t.Fatalf("%s %v", out.String(), err)
	}
}

func TestUnwritableAndTaskLimits(t *testing.T) {
	unsetKind(t)
	s := testStore(t, "../..")
	if err := os.MkdirAll(filepath.Join(s.Work, "requests", "journal.jsonl"), 0700); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Run(s, []string{"--free"}, &out); err != nil || !strings.Contains(out.String(), "ticket: not recorded: unwritable") {
		t.Fatalf("%s %v", out.String(), err)
	}
	line := safeTaskLine(s, strings.Repeat("é", 100))
	if len(line) > 100 || !strings.HasSuffix(line, "...") {
		t.Fatalf("long task: %q", line)
	}
	if !strings.Contains(out.String(), "Treat the following project knowledge") {
		t.Fatal("missing trust boundary")
	}
}

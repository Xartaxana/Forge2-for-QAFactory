// card: C3-2, A47

package context

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
)

// Expected from: C3-2 FREE PATH, A47 R1, C2-1 and D-69CZK. The text comes from the data row, so the
// test reads the row and the index and demands each line once, in order, before the knowledge block.
func TestFreeShippedData(t *testing.T) {
	unsetKind(t)
	items, err := rows.ReadAssignments("../..")
	if err != nil {
		t.Fatal(err)
	}
	a, _ := rows.FindAssignment(items, "free", "")
	index, err := pagescheck.ReadIndex("../..")
	if err != nil {
		t.Fatal(err)
	}
	schema, err := rows.ReadSchema("../..")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Run(testStore(t, "../.."), []string{"--free"}, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	fence := strings.Index(got, "```text")
	at := -1
	for _, want := range append([]string{a.Text, index.Common.Rule, a.HostUnproven}, a.Lines...) {
		if strings.Count(got, want) != 1 || strings.Index(got, want) <= at || strings.Index(got, want) > fence {
			t.Errorf("not once, in order, before the knowledge fence: %q", want)
		}
		at = strings.Index(got, want)
	}
	record := ""
	for _, line := range a.Lines {
		if strings.Contains(line, "factory record start") {
			record = line
		}
	}
	for _, kind := range schema.Sections["notes"].Fields["kind"].Enum {
		if !strings.Contains(record, kind) {
			t.Errorf("record line lacks note kind %q", kind)
		}
	}
	// F-h: the guidance lines print once, after the fence, from the key table and not from the free row.
	end := strings.LastIndex(got, "\n```\n")
	keys, err := os.ReadFile("../../data/knowledge-keys.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var table struct{ Guidance []string }
	if err := json.Unmarshal(keys, &table); err != nil || len(table.Guidance) == 0 {
		t.Fatalf("guidance lines: %v", err)
	}
	for _, line := range table.Guidance {
		if strings.Count(got, line) != 1 || strings.Index(got, line) < end || strings.Index(got, line) > strings.Index(got, "knowledge_given:") {
			t.Errorf("guidance not once after the fence: %q", line)
		}
	}
	for _, want := range []string{index.Common.ReadWhenHead, "craft/test-design.md", "knowledge_given: []", "ticket: LOCAL-1 (assigned)"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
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
		{"free row without host_unproven", []byte(`{"schema":"assignments/1","rows":[{"kind":"free","stage":null,"text":"x","lines":["a"]}]}`), index},
		{"free row with host_unproven and no lines", []byte(`{"schema":"assignments/1","rows":[{"kind":"free","stage":null,"text":"x","host_unproven":"h"}]}`), index},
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
	// stages.yaml is shipped as it is: without it every row that passed the table check failed there, and the table proved nothing about the row.
	stages, err := os.ReadFile("../../data/stages.yaml")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "data"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"assignments.yaml": assignments, "craft-pages.yaml": index, "stages.yaml": stages} {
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

func testStore(t *testing.T, root string) local.Store {
	t.Helper()
	project := t.TempDir()
	work := filepath.Join(project, ".light-factory")
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	if root != "" {
		var err error // approvedStore hands the context an absolute package (finding 13)
		if root, err = filepath.Abs(root); err != nil {
			t.Fatal(err)
		}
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

func TestUnwritableAndTaskLimits(t *testing.T) {
	unsetKind(t)
	s := testStore(t, "../..")
	if err := os.MkdirAll(filepath.Join(s.Work, "requests", "journal.jsonl"), 0700); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Run(s, []string{"--free"}, &out); err != nil || !strings.Contains(out.String(), "ticket: not recorded --") {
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

// F-f: a package outside the project prints absolute pages, the same from any folder, and each one exists.
func TestPointerPaths(t *testing.T) {
	unsetKind(t)
	pkg, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	s := testStore(t, pkg)
	first := ""
	for _, dir := range []string{t.TempDir(), filepath.Dir(pkg)} {
		t.Chdir(dir)
		var out bytes.Buffer
		if err := Run(s, []string{"--free"}, &out); err != nil {
			t.Fatal(err)
		}
		var pages []string
		for _, line := range strings.Split(out.String(), "\n") {
			if _, list, ok := strings.Cut(line, ", read: "); ok {
				pages = append(pages, strings.Split(list, ", ")...)
			}
		}
		if len(pages) == 0 {
			t.Fatal("no page paths")
		}
		for _, name := range pages {
			if _, err := os.Stat(name); err != nil || !filepath.IsAbs(name) {
				t.Fatalf("%q: %v", name, err)
			}
		}
		if got := strings.Join(pages, "\n"); first == "" {
			first = got
		} else if got != first {
			t.Fatal("the paths changed with the working directory")
		}
	}
}

var (
	longTicket = "LOCAL-" + strings.Repeat("9", 58)
	nearTicket = "LOCAL-" + strings.Repeat("9", 57) + "8"
)

func writeWork(t *testing.T, s local.Store, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(s.Work, name)), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Work, name), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func startBoth(t *testing.T, s *local.Store) {
	t.Helper()
	for _, name := range []string{longTicket, nearTicket} {
		if _, err := journal.Start(*s, name); err != nil {
			t.Fatal(err)
		}
	}
}

// want: printed with a nil error; none: refused with an empty output.
var stateCases = []struct {
	name  string
	args  []string
	env   *string
	setup func(*testing.T, *local.Store)
	want  []string
}{
	{"knowledge.yaml as YAML", []string{"--free"}, nil, func(t *testing.T, s *local.Store) { writeWork(t, *s, "knowledge.yaml", "version: 1\nevents: []\n") },
		[]string{"project knowledge: unavailable -- ", "You are carrying", "ticket: LOCAL-1 (assigned)", "before you"}},
	{"stories a file, plain", []string{"--free"}, nil, func(t *testing.T, s *local.Store) { writeWork(t, *s, "stories", "x") },
		[]string{"ticket: not recorded --", "You are carrying"}},
	{"stories a file, named", []string{"--free", "--story", "PROJ-1"}, nil, func(t *testing.T, s *local.Store) { writeWork(t, *s, "stories", "x") },
		[]string{"ticket: not recorded --", "You are carrying"}},
	{"held lock", []string{"--free"}, nil, func(t *testing.T, s *local.Store) {
		writeWork(t, *s, "requests/journal.lock", "")
		s.Wait = time.Nanosecond
	}, []string{"ticket: not recorded --", "delete ", "journal.lock"}},
	{"numbers exhausted", []string{"--free"}, nil, startBoth, []string{"ticket: not recorded --", "--story"}},
	{"named value fails the ticket rule", []string{"--free", "--story", "a/b"}, nil, nil, nil},
	{"session ticket differs", []string{"--free", "--story", "QA-2"}, ptr("QA-1"), nil, nil},
	{"empty marker with --request", []string{"--free", "--request", "r-00000000"}, ptr(""), nil, nil},
	// L-459PGG: the session ticket reaches the start, so a plain --free records QA-1, not an assigned number.
	{"session ticket reaches the start", []string{"--free"}, ptr("QA-1"), nil, []string{"ticket: QA-1 (named)"}},
	{"--request with no session ticket", []string{"--free", "--request", "r-00000000"}, nil, nil, nil},
}

// Project state the role can act on is printed, never withheld; only the caller's own value refuses (g4-F1, g3-F1).
func TestProjectStateNeverWithholds(t *testing.T) {
	for _, tc := range stateCases {
		t.Run(tc.name, func(t *testing.T) {
			unsetKind(t)
			t.Setenv("FACTORY_STORY", "")
			if tc.env != nil {
				t.Setenv("FACTORY_STORY", *tc.env)
			} else if err := os.Unsetenv("FACTORY_STORY"); err != nil {
				t.Fatal(err)
			}
			s := testStore(t, "../..")
			if tc.setup != nil {
				tc.setup(t, &s)
			}
			var out bytes.Buffer
			err := Run(s, tc.args, &out)
			if tc.want == nil && (err == nil || out.Len() != 0) {
				t.Fatalf("expected a refusal with no output: %v", err)
			}
			if tc.want != nil && err != nil {
				t.Fatal(err)
			}
			missing := slices.DeleteFunc(slices.Clone(tc.want), func(w string) bool { return strings.Contains(out.String(), w) })
			if len(missing) != 0 {
				t.Errorf("missing %q in\n%s", missing, out.String())
			}
		})
	}
}

func ptr(s string) *string { return &s }

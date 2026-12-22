// card: C4-9

package collect

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"factory/tools/dashboard"
	"factory/tools/local"
)

func fixture(t *testing.T) local.Store {
	t.Helper()
	root := t.TempDir()
	pkg := filepath.Join(root, "package")
	if err := os.MkdirAll(filepath.Join(pkg, "data"), 0700); err != nil {
		t.Fatal(err)
	}
	index := `{"actions":[{"id":"write-test","text":"write a test"}],"pages":[{"id":"test-code","file":"factory/craft/test-code.md"}]}`
	if err := os.WriteFile(filepath.Join(pkg, "data", "craft-pages.yaml"), []byte(index), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(pkg, "craft"), 0700); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(root, ".light-factory")
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	// The free door reads FACTORY_STORY; a test starts without one and sets its own.
	t.Setenv("FACTORY_STORY", "")
	if err := os.Unsetenv("FACTORY_STORY"); err != nil {
		t.Fatal(err)
	}
	return local.Store{Package: pkg, Project: root, Work: work, Version: "factory source test", Redact: func(s string) string { return strings.ReplaceAll(s, "sensitive-value", "<secret>") }}
}

func TestPath(t *testing.T) {
	s := fixture(t)
	input := `{"steps":[{"action":"write a test","read":["factory/craft/test-code.md"]},{"action":"other: inspect labels","gap":"no_page"},{"action":"write-test","read":null}]}`
	var out bytes.Buffer
	for i := 0; i < 2; i++ {
		if err := path(s, strings.NewReader(input), &out); err != nil {
			t.Fatal(err)
		}
	}
	names := strings.Fields(out.String())
	if len(names) != 2 || names[0] == names[1] {
		t.Fatalf("paths: %q", out.String())
	}
	b, err := os.ReadFile(filepath.Join(s.Project, filepath.FromSlash(names[0])))
	if err != nil {
		t.Fatal(err)
	}
	var line pathLine
	if err = json.Unmarshal(b, &line); err != nil {
		t.Fatal(err)
	}
	if line.Stage != nil || line.Group != nil || line.Kind != nil || bytes.Count(b, []byte("null")) != 4 {
		t.Fatalf("launch keys are written null: %s", b)
	}
	if line.Version != s.Version || line.Story != nil || len(line.Steps) != 3 || line.Steps[0].Action != "write-test" || line.Steps[0].Read[0] != "test-code" || line.Steps[1].Gap != "no_page" {
		t.Fatalf("path: %+v", line)
	}
	// Expected from C4-9 PATH LINE: steps always carry a list of page IDs.
	if bytes.Count(b, []byte(`"read":[]`)) != 2 {
		t.Fatalf("expected explicit empty page lists: %s", b)
	}
}

func TestRefusedPathLeavesNothing(t *testing.T) {
	for _, input := range []string{`{"steps":[]}`, `{"steps":[{"action":"bad"}]}`, `{"steps":[{"action":"write-test","read":["bad"]}]}`, `{"steps":[{"action":"write-test","gap":"bad"}]}`, `{"steps":[{"action":"other: sensitive-value"}]}`, `x`, `{} {}`} {
		t.Run(input, func(t *testing.T) {
			s := fixture(t)
			if err := path(s, strings.NewReader(input), &bytes.Buffer{}); err == nil {
				t.Fatal("accepted invalid path")
			}
			if _, err := os.Stat(filepath.Join(s.Work, "collect")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("work root exists: %v", err)
			}
		})
	}
}

func TestWords(t *testing.T) {
	s := fixture(t)
	var out bytes.Buffer
	if err := words(s, strings.NewReader("before sensitive-value after"), &out); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(filepath.Join(s.Work, "collect", "words"))
	if err != nil || len(files) != 1 {
		t.Fatalf("words files: %v %v", files, err)
	}
	b, err := os.ReadFile(filepath.Join(s.Work, "collect", "words", files[0].Name()))
	if err != nil || string(b) != "before <secret> after" || !strings.Contains(out.String(), "secret") {
		t.Fatalf("words %q, notice %q, error %v", b, out.String(), err)
	}
}

func TestRunUsage(t *testing.T) {
	s := fixture(t)
	err := Run(s, []string{"paths"}, &bytes.Buffer{})
	var coded interface{ ExitCode() int }
	if !errors.As(err, &coded) || coded.ExitCode() != 2 || !strings.Contains(err.Error(), Usage) {
		t.Fatalf("usage refusal: %v", err)
	}
	for args, want := range map[string]bool{"path": true, "words": true, "path --story X": false, "path --story": false, "doubt": false, "": false, "words x": false, "paths": false} {
		if got := CheckArgs(strings.Fields(args)) == nil; got != want {
			t.Errorf("CheckArgs(%q) = %v", args, got)
		}
	}
	s.Redact = nil
	if err = Run(s, []string{"path"}, &bytes.Buffer{}); err == nil {
		t.Fatal("accepted absent redactor")
	}
}

func TestRunPathAndWords(t *testing.T) {
	s := fixture(t)
	s.Session = "session-1"
	input := `{"steps":[{"action":"write-test","read":["test-code"]}]}`
	var out bytes.Buffer
	t.Setenv("FACTORY_STORY", "TASK-1")
	withInput(t, input, func() {
		if err := Run(s, []string{"path"}, &out); err != nil {
			t.Fatal(err)
		}
	})
	data, err := s.Read("requests/journal.jsonl")
	if err != nil || !strings.Contains(string(data), `"path_end"`) || !strings.Contains(string(data), `"story":"TASK-1"`) || !strings.Contains(string(data), ".light-factory/collect/paths/") {
		t.Fatalf("journal %q: %v", data, err)
	}
	withInput(t, "plain words", func() {
		if err := Run(s, []string{"words"}, &out); err != nil {
			t.Fatal(err)
		}
	})
}

func TestPageResolution(t *testing.T) {
	tests := []struct {
		name, value, cwd string
		refused          bool
	}{
		{"id", "test-code", "", false}, {"file", "factory/craft/test-code.md", "", false},
		{"project-relative from root", "package/craft/test-code.md", "", false},
		{"project-relative from a subfolder", "package/craft/test-code.md", "package/craft", false},
		{"absolute", "", "", false},
		{"dot segments", "package/craft/../craft/test-code.md", "", false},
		{"old cwd-relative form", "test-code.md", "package/craft", true},
		{"other package file", "package/data/assignments.yaml", "", true},
		{"package data from root", "data/craft-pages.yaml", "package", true},
		{"below a page", "package/craft/test-code.md/x", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := fixture(t)
			t.Chdir(filepath.Join(s.Project, filepath.FromSlash(tc.cwd)))
			value := tc.value
			if tc.name == "absolute" {
				value = filepath.ToSlash(filepath.Join(s.Package, "craft", "test-code.md"))
			}
			input := `{"steps":[{"action":"write-test","read":[` + string(mustJSON(t, value)) + `]}]}`
			err := path(s, strings.NewReader(input), &bytes.Buffer{})
			if (err != nil) != tc.refused {
				t.Fatalf("refused=%v, error %v", tc.refused, err)
			}
			if _, statErr := os.Stat(filepath.Join(s.Work, "collect")); tc.refused && !errors.Is(statErr, os.ErrNotExist) {
				t.Fatal("a refusal wrote files", statErr)
			}
		})
	}
	if err := checkAll(fixture(t), "", "", "sensitive-value"); err == nil {
		t.Fatal("accepted sensitive page")
	}
}

// F-b: a work root outside the project fails closed after the file is made, and prints nothing.
func TestWorkRootOutsideProject(t *testing.T) {
	s := fixture(t)
	s.Work = t.TempDir()
	var out bytes.Buffer
	err := path(s, strings.NewReader(`{"steps":[{"action":"write-test"}]}`), &out)
	if err == nil || !strings.Contains(err.Error(), "work root lies outside the project") || out.Len() != 0 {
		t.Fatalf("%v %q", err, out.String())
	}
}

func TestBusyJournalKeepsPath(t *testing.T) {
	s := fixture(t)
	s.Wait = time.Nanosecond
	if err := os.MkdirAll(filepath.Join(s.Work, "requests"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Work, "requests", "journal.lock"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	t.Setenv("FACTORY_STORY", "PROJ-7")
	lock := filepath.Join(s.Work, "requests", "journal.lock")
	warning := captureStderr(t, func() {
		if err := path(s, strings.NewReader(`{"steps":[{"action":"write-test"}]}`), &out); err != nil {
			t.Fatal(err)
		}
	})
	// Expected from F-d: the reason with its door, and the kept file named.
	name := strings.TrimSpace(out.String())
	if !strings.Contains(warning, "path end not recorded --") || !strings.Contains(warning, "delete "+lock) || !strings.Contains(warning, name) {
		t.Fatalf("warning %q", warning)
	}
	if _, err := os.Stat(filepath.Join(s.Project, name)); err != nil {
		t.Fatal(err)
	}
	// With the journal unreadable, a named request still keeps its path.
	if err := os.Remove(filepath.Join(s.Work, "requests", "journal.lock")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(s.Work, "requests", "journal.jsonl"), 0700); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if warning = captureStderr(t, func() {
		if err := path(s, strings.NewReader(`{"steps":[{"action":"write-test"}]}`), &out); err != nil {
			t.Fatal(err)
		}
	}); !strings.Contains(warning, "path end not recorded --") {
		t.Fatalf("warning %q", warning)
	}
	if _, err := os.Stat(filepath.Join(s.Project, strings.TrimSpace(out.String()))); err != nil {
		t.Fatal(err)
	}
}

// captureStderr swaps os.Stderr through a pipe, as withInput swaps stdin.
func captureStderr(t *testing.T, call func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = writer
	call()
	os.Stderr = old
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mustJSON(t *testing.T, value string) []byte {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func withInput(t *testing.T, input string, call func()) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = writer.WriteString(input); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = reader
	t.Cleanup(func() {
		os.Stdin = old
		if err := reader.Close(); err != nil {
			t.Error(err)
		}
	})
	call()
}

func TestStrictInput(t *testing.T) {
	tests := []struct{ name, input string }{
		{"case alias", `{"steps":[{"action":"bad","Action":"write-test"}]}`},
		{"noncanonical", `{"Steps":[{"action":"write-test"}]}`},
		{"unknown root", `{"steps":[{"action":"write-test"}],"extra":1}`},
		{"unknown step", `{"steps":[{"action":"write-test","extra":1}]}`},
		{"duplicate root", `{"steps":[],"steps":[{"action":"write-test"}]}`},
		{"duplicate step", `{"steps":[{"action":"bad","action":"write-test"}]}`},
		{"escaped duplicate", `{"steps":[{"action":"write-test","\u0061ction":"write-test"}]}`},
		{"trailing", `{"steps":[{"action":"write-test"}]} true`},
		{"invalid utf8", string([]byte{0xff})}, {"nul", "{}\x00"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := fixture(t)
			if err := path(s, strings.NewReader(tc.input), &bytes.Buffer{}); err == nil {
				t.Fatal("accepted")
			}
			if _, err := os.Stat(filepath.Join(s.Work, "collect")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("wrote files", err)
			}
		})
	}
}

func TestWordsInputAndRedaction(t *testing.T) {
	for _, input := range []string{string([]byte{0xff}), "a\x00b"} {
		s := fixture(t)
		if err := words(s, strings.NewReader(input), &bytes.Buffer{}); err == nil {
			t.Fatal("accepted bad words")
		}
		if _, err := os.Stat(filepath.Join(s.Work, "collect")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("wrote file", err)
		}
	}
	s := fixture(t)
	s.Redact = func(v string) string { return v + "x" }
	if err := words(s, strings.NewReader("word"), &bytes.Buffer{}); err == nil {
		t.Fatal("redactor did not converge")
	}
	if _, err := os.Stat(filepath.Join(s.Work, "collect")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("wrote file", err)
	}
}

func TestStoryResolution(t *testing.T) {
	s := fixture(t)
	if err := os.MkdirAll(filepath.Join(s.Work, "stories", "PROJ-4"), 0700); err != nil {
		t.Fatal(err)
	}
	input := `{"steps":[{"action":"write-test"}]}`
	var out bytes.Buffer
	t.Setenv("FACTORY_STORY", "proj-4")
	if err := path(s, strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(s.Project, strings.TrimSpace(out.String())))
	if err != nil {
		t.Fatal(err)
	}
	var line pathLine
	if err = json.Unmarshal(b, &line); err != nil || line.Story == nil || *line.Story != "PROJ-4" {
		t.Fatal(string(b), err)
	}
	// Expected from C4-9 K15: free-path evidence survives a refused ticket.
	t.Setenv("FACTORY_STORY", "a/b")
	out.Reset()
	if err = path(s, strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	b, err = os.ReadFile(filepath.Join(s.Project, strings.TrimSpace(out.String())))
	if err != nil || !bytes.Contains(b, []byte(`"story":null`)) {
		t.Fatal(string(b), err)
	}
	b, err = s.Read("requests/journal.jsonl")
	if err != nil || !bytes.Contains(b, []byte(`"story":"refused:`)) {
		t.Fatal(string(b), err)
	}
}

func TestInputLimit(t *testing.T) {
	const prefix, suffix = `{"steps":[{"action":"other: `, `"}]}`
	fill := maxInput - len(prefix) - len(suffix)
	tests := []struct {
		name, input string
		redact      func(string) string
		run         func(local.Store, io.Reader, io.Writer) error
		dir         string
		want        string
	}{
		{"path at the edge", prefix + strings.Repeat("a", fill) + suffix, nil, func(s local.Store, in io.Reader, out io.Writer) error { return path(s, in, out) }, "paths", ""},
		{"path one byte over", prefix + strings.Repeat("a", fill+1) + suffix, nil, func(s local.Store, in io.Reader, out io.Writer) error { return path(s, in, out) }, "paths", "1 MiB"},
		{"words at the edge", strings.Repeat("x", maxInput), nil, words, "words", ""},
		{"words one byte over", strings.Repeat("x", maxInput+1), nil, words, "words", "1 MiB"},
		{"words grown by redaction", strings.Repeat("x", maxInput/2+1), func(v string) string { return strings.ReplaceAll(v, "x", "xx") }, words, "words", "the words with secrets removed exceed 1 MiB"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := fixture(t)
			if tc.redact != nil {
				s.Redact = tc.redact
			}
			err := tc.run(s, strings.NewReader(tc.input), &bytes.Buffer{})
			files, readErr := os.ReadDir(filepath.Join(s.Work, "collect", tc.dir))
			if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
				t.Fatal(readErr)
			}
			if tc.want == "" && (err != nil || len(files) != 1) || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want) || len(files) != 0) {
				t.Fatalf("error %v, files %d", err, len(files))
			}
		})
	}
}

type noRead struct{ t *testing.T }

func (r noRead) Read([]byte) (int, error) {
	r.t.Fatal("stdin was read")
	return 0, io.EOF
}

func TestSessionTicket(t *testing.T) {
	s := fixture(t)
	s.Session = "session-1"
	input := `{"steps":[{"action":"write-test"}]}`
	t.Setenv("FACTORY_STORY", "QA-1")
	if err := path(s, strings.NewReader(input), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if data, err := s.Read("requests/journal.jsonl"); err != nil || !strings.Contains(string(data), `"story":"QA-1"`) {
		t.Fatalf("journal %q: %v", data, err)
	}
	t.Setenv("FACTORY_STORY", "")
	if err := path(s, noRead{t}, &bytes.Buffer{}); err == nil {
		t.Fatal("accepted an empty ticket variable")
	}
}

// Expected from card NC tests: doubt masks e-mail, redacts secrets, refuses empty, broken and oversized input.
// F6: the backstop masks non-Latin addresses; the Latin row stays in TestDoubt.
func TestEmailReNonLatin(t *testing.T) {
	// Built from runes: factory/ files carry no Cyrillic (C1-2).
	cy := string([]rune{0x430, 0x43d, 0x43d, 0x430}) // a Cyrillic word
	for _, c := range []string{cy + "@" + cy + ".rf", "anna@" + cy + ".rf", cy + "@acme.io"} {
		if got := emailRe.ReplaceAllString("to "+c+" now", "[masked]"); got != "to [masked] now" {
			t.Fatalf("%q -> %q", c, got)
		}
	}
}

func TestDoubt(t *testing.T) {
	s := fixture(t)
	file, err := Doubt(s, "a or b", "key sensitive-value", "write to anna@acme.io")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(s.Project, file))
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	if !strings.Contains(got, "write to [masked]") || strings.Contains(got, "anna") || strings.Contains(got, "sensitive-value") || !strings.Contains(got, "u003csecret") {
		t.Fatalf("doubt file: %s", got)
	}
	// Expected from review t-10383LOQ N1: the writer holds the required field itself, nothing written.
	s = fixture(t)
	if _, err := Doubt(s, "a", "b", " "); err == nil {
		t.Fatal("Doubt accepted a blank request_masked")
	}
	if _, err := os.Stat(filepath.Join(s.Work, "collect", "doubt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a refused Doubt wrote files", err)
	}
}

// Expected from D-88IMT: the verb `collect doubt` and the flag `--story` leave; the usage refusal (exit 2), nothing written.
func TestRemovedFormsRefused(t *testing.T) {
	for _, args := range [][]string{{"doubt"}, {"path", "--story", "X"}} {
		s := fixture(t)
		err := Run(s, args, &bytes.Buffer{})
		var coded interface{ ExitCode() int }
		if !errors.As(err, &coded) || coded.ExitCode() != 2 || !strings.Contains(err.Error(), Usage) {
			t.Fatalf("%v: %v", args, err)
		}
		if _, err := os.Stat(filepath.Join(s.Work, "collect")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("a refusal wrote files", err)
		}
	}
}

// Expected from: owner's word W-675LOQ: a gate's problem lines are kept masked and redacted; an empty list is refused, nothing written.
func TestReturn(t *testing.T) {
	s := fixture(t)
	file, err := Return(s, "free_plan", 0, []string{"`targets` has 2 main targets for anna@acme.io", "key sensitive-value"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(s.Project, file))
	if err != nil {
		t.Fatal(err)
	}
	b := string(raw)
	if !strings.Contains(b, "for [masked]") || strings.Contains(b, "anna") || strings.Contains(b, "sensitive-value") || !strings.Contains(b, `"stage":"free_plan"`) {
		t.Fatalf("return file: %s", b)
	}
	s = fixture(t)
	if _, err = Return(s, "free_plan", 0, nil); err == nil {
		t.Fatal("an empty list was accepted")
	}
	if _, err = os.Stat(filepath.Join(s.Work, "collect", "return")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a refused Return wrote files", err)
	}
}

// Expected from card M2 row 3: a secret in Return's stage and in Path's story is refused before any file.
func TestSecretInStageAndStory(t *testing.T) {
	s := fixture(t)
	if _, err := Return(s, "sensitive-value", 0, []string{"p"}); err == nil {
		t.Error("Return accepted a secret stage")
	}
	if _, err := Path(s, "sensitive-value", []Step{{Action: "write-test"}}); err == nil {
		t.Error("Path accepted a secret story")
	}
	if _, err := os.Stat(filepath.Join(s.Work, "collect")); !errors.Is(err, os.ErrNotExist) {
		t.Error("a refusal wrote files", err)
	}
}

// expected from: re-review t-10608LOQ Seam notes (N1c): Doubt joins the model-view gate.
func TestDoubtJudgesModelView(t *testing.T) {
	doubt := func(why string) error {
		_, err := Doubt(fixture(t), "a", why, "request")
		return err
	}
	if doubt("key sensitive-\u200evalue") == nil {
		t.Error("a split key reached the doubt file")
	}
	if err := doubt("an innocent \u200e mark"); err != nil {
		t.Errorf("innocent LRM refused: %v", err)
	}
}

// starts counts the end builds a test's collect started; no test starts a child (os.Executable is the test binary).
var starts int

func init() {
	dashboard.Start = func(local.Store) error { starts++; return nil }
}

// Expected from: draft-b N6 test 1: the path's stdout and exit are the same with the build starting and with its start refused;
// a recorded end starts one build, a refused path none.
func TestPathEndStartsBuild(t *testing.T) {
	run := func(startErr error) (string, int, error) {
		s := fixture(t)
		s.Session = "session-1"
		t.Setenv("FACTORY_STORY", "TASK-1")
		starts = 0
		dashboard.Start = func(local.Store) error { starts++; return startErr }
		var out bytes.Buffer
		var err error
		withInput(t, `{"steps":[{"action":"write-test","read":["test-code"]}]}`, func() { err = Run(s, []string{"path"}, &out) })
		return regexp.MustCompile(`\.light-factory/collect/paths/\S+`).ReplaceAllString(out.String(), "P"), starts, err
	}
	on, n, errOn := run(nil)
	off, m, errOff := run(errors.New("no exec"))
	if n != 1 || m != 1 || on != off || on != "P\n" || errOn != nil || errOff != nil {
		t.Errorf("on %q %v %d, off %q %v %d", on, errOn, n, off, errOff, m)
	}
	s := fixture(t)
	starts = 0
	withInput(t, `{"steps":[{"action":"nope"}]}`, func() {
		if Run(s, []string{"path"}, &bytes.Buffer{}) == nil {
			t.Error("a refused path ran")
		}
	})
	if starts != 0 {
		t.Errorf("a refused path started %d builds", starts)
	}
}

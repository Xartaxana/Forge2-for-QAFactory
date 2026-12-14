// card: C4-9

package collect

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	work := filepath.Join(root, ".light-factory")
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	return local.Store{Package: pkg, Project: root, Work: work, Version: "factory source test", Redact: func(s string) string { return strings.ReplaceAll(s, "sensitive-value", "<secret>") }}
}

func TestPath(t *testing.T) {
	s := fixture(t)
	t.Setenv("FACTORY_KIND", "launch")
	input := `{"steps":[{"action":"write a test","read":["factory/craft/test-code.md"]},{"action":"other: inspect labels","gap":"no_page"},{"action":"write-test","read":null}]}`
	var out bytes.Buffer
	for i := 0; i < 2; i++ {
		if err := path(s, "", strings.NewReader(input), &out); err != nil {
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
			if err := path(s, "", strings.NewReader(input), &bytes.Buffer{}); err == nil {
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
	if err := Run(s, []string{"unknown"}, &bytes.Buffer{}); err == nil {
		t.Fatal("accepted unknown command")
	}
	s.Redact = nil
	if err := Run(s, []string{"path"}, &bytes.Buffer{}); err == nil {
		t.Fatal("accepted absent redactor")
	}
}

func TestRunPathAndWords(t *testing.T) {
	s := fixture(t)
	s.Session = "session-1"
	if err := os.Unsetenv("FACTORY_KIND"); err != nil {
		t.Fatal(err)
	}
	input := `{"steps":[{"action":"write-test","read":["test-code"]}]}`
	var out bytes.Buffer
	withInput(t, input, func() {
		if err := Run(s, []string{"path", "--story", "TASK-1"}, &out); err != nil {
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

func TestPathFailuresAndRelativePage(t *testing.T) {
	s := fixture(t)
	// Runner checkout and temp directory may be on different volumes.
	t.Chdir(s.Project)
	page := filepath.Join(s.Package, "craft", "test-code.md")
	rel, err := filepath.Rel(mustGetwd(t), page)
	if err != nil {
		t.Fatal(err)
	}
	index := `{"steps":[{"action":"write-test","read":[` + string(mustJSON(t, filepath.ToSlash(rel))) + `]}]}`
	t.Setenv("FACTORY_KIND", "launch")
	if err = path(s, "sensitive-value", strings.NewReader(index), &bytes.Buffer{}); err == nil {
		t.Fatal("accepted sensitive story")
	}
	if err = path(s, "", strings.NewReader(index), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	// Expected from C3-2 K17 and C4-15: collect from a different folder.
	t.Chdir(s.Work)
	out := new(bytes.Buffer)
	if err = path(s, "", strings.NewReader(index), out); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(s.Project, strings.TrimSpace(out.String())))
	if err != nil || !bytes.Contains(raw, []byte(`"read":["test-code"]`)) {
		t.Fatal("wrong stored page", string(raw), err)
	}
	old := strings.Replace(index, filepath.ToSlash(rel), "../"+filepath.ToSlash(rel), 1)
	if err = path(s, "", strings.NewReader(old), out); err != nil {
		t.Fatal("legacy pointer", err)
	}
	if err = checkStep(s, step{Read: []string{"sensitive-value"}}); err == nil {
		t.Fatal("accepted sensitive page")
	}
}

func TestBusyJournalKeepsPath(t *testing.T) {
	s := fixture(t)
	s.Wait = time.Nanosecond
	if err := os.Unsetenv("FACTORY_KIND"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(s.Work, "requests"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Work, "requests", "journal.lock"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := path(s, "PROJ-7", strings.NewReader(`{"steps":[{"action":"write-test"}]}`), &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.Project, strings.TrimSpace(out.String()))); err != nil {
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
	if err := path(s, "PROJ-7", strings.NewReader(`{"steps":[{"action":"write-test"}]}`), &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.Project, strings.TrimSpace(out.String()))); err != nil {
		t.Fatal(err)
	}
}

func mustGetwd(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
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
		{"oversize", strings.Repeat(" ", maxInput+1)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := fixture(t)
			if err := path(s, "", strings.NewReader(tc.input), &bytes.Buffer{}); err == nil {
				t.Fatal("accepted")
			}
			if _, err := os.Stat(filepath.Join(s.Work, "collect")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("wrote files", err)
			}
		})
	}
}

func TestWordsInputAndRedaction(t *testing.T) {
	for _, input := range []string{string([]byte{0xff}), "a\x00b", strings.Repeat("x", maxInput+1)} {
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
	t.Setenv("FACTORY_KIND", "launch")
	if err := os.MkdirAll(filepath.Join(s.Work, "stories", "PROJ-4"), 0700); err != nil {
		t.Fatal(err)
	}
	input := `{"steps":[{"action":"write-test"}]}`
	var out bytes.Buffer
	if err := path(s, "../x", strings.NewReader(input), &out); err == nil {
		t.Fatal("unsafe story accepted")
	}
	if err := path(s, "proj-4", strings.NewReader(input), &out); err != nil {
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
	if err = os.Unsetenv("FACTORY_KIND"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FACTORY_STORY", "a/b")
	out.Reset()
	if err = path(s, "", strings.NewReader(input), &out); err != nil {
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

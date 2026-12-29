// card: C4-9

package collect

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/journal"
	"factory/tools/local"
	secretrows "factory/tools/secret_rows"
	"factory/tools/testpkg"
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
	return local.Store{Package: pkg, Project: root, Work: work, Version: "factory source test", Redact: func(s string) string { return strings.ReplaceAll(s, "sensitive-value", "<secret>") }}
}

func TestPath(t *testing.T) {
	s := fixture(t)
	var names []string
	for i := 0; i < 2; i++ {
		name, err := Path(s, "", []Step{{Action: "write a test", Read: []string{"factory/craft/test-code.md"}}, {Action: "other: inspect labels", Gap: "no_page"}, {Action: "write-test"}})
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	if names[0] == names[1] {
		t.Fatalf("paths: %q", names)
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
	for name, steps := range map[string][]Step{
		"no step":        {},
		"unknown action": {{Action: "bad"}},
		"unknown page":   {{Action: "write-test", Read: []string{"bad"}}},
		"secret action":  {{Action: "other: sensitive-value"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := fixture(t)
			if _, err := Path(s, "", steps); err == nil {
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
	if err := words(s, wordsFile(t, "before sensitive-value after"), &out); err != nil {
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
	// expected from: spec 3.1 item 2 and edge E13: a mail address, plain or in percent form, and a password in a link
	// (shipped secret table) leave no part in words or in a finding.
	s = fixture(t)
	s.Redact = testpkg.Ok(secretrows.Load(testpkg.Ok(filepath.Abs("../.."))(t)))(t)
	head, tail := "Zq7"+"mk", "Rv9"+"xt"
	input := wordsFile(t, "anna@acme.io anna%40acme.io postgres://app:"+head+"!"+tail+"@db.acme.io/x")
	out.Reset()
	testpkg.Must(t, words(s, input, &out))
	testpkg.Must(t, finding(s, "", "", input, io.Discard))
	stored := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "[fw]*", "*")))(t)
	for _, file := range stored {
		text := string(testpkg.Ok(os.ReadFile(file))(t))
		if strings.Count(text, "[masked]") < 2 || strings.Contains(text, "anna") || strings.Contains(text, head) || strings.Contains(text, tail) {
			t.Errorf("%s: %q", file, text)
		}
	}
	if len(stored) != 2 || !strings.Contains(out.String(), "mail address") {
		t.Fatal(stored, out.String())
	}
}

// expected from: spec section 3.1 and edges E1, E2, E3 (W-848CWD): git sees no collect path.
func TestCollectStaysOutOfGit(t *testing.T) {
	for name, planted := range map[string]map[string]string{
		"no rule":             nil,
		"work folder tracked": {".light-factory/notes.md": "n"},
		"root negates":        {".gitignore": "!.light-factory/collect/**\n"},
		"earlier version":     {".light-factory/collect/findings/20000101T000000Z-1.json": "old"},
	} {
		t.Run(name, func(t *testing.T) {
			s := fixture(t)
			git := gitIn(t, s.Project)
			git("init", "-q")
			for file, text := range planted {
				path := filepath.Join(s.Project, filepath.FromSlash(file))
				testpkg.Must(t, os.MkdirAll(filepath.Dir(path), 0o700))
				testpkg.Must(t, os.WriteFile(path, []byte(text), 0o400))
			}
			if name == "work folder tracked" {
				git("add", ".light-factory/notes.md")
			}
			input := wordsFile(t, "words")
			testpkg.Must(t, finding(s, "", "", input, io.Discard))
			testpkg.Must(t, words(s, input, io.Discard))
			testpkg.Ok(Path(s, "", []Step{{Action: "write-test"}}))(t)
			testpkg.Ok(Doubt(s, "a", "b", "c"))(t)
			record := testpkg.Ok(Return(s, "free_plan", 0, []string{"p"}))(t)
			if got := git("status", "--porcelain", "-uall"); strings.Contains(got, "collect/") {
				t.Fatal(got)
			}
			for file, text := range planted {
				if b, err := os.ReadFile(filepath.Join(s.Project, filepath.FromSlash(file))); err != nil || string(b) != text {
					t.Fatal(file, string(b), err)
				}
			}
			// The control: without the folder's own file git names the record.
			testpkg.Must(t, os.Remove(filepath.Join(s.Work, "collect", ".gitignore")))
			if got := git("status", "--porcelain", "-uall"); !strings.Contains(got, record) {
				t.Fatal(record, got)
			}
		})
	}
	// E3: 0 bytes are a cut write and are filled; other content and a link are kept.
	for before, want := range map[string]string{"": "*\n", "# mine\n": "# mine\n", "link": "elsewhere"} {
		s := fixture(t)
		file := filepath.Join(s.Work, "collect", ".gitignore")
		testpkg.Must(t, os.MkdirAll(filepath.Dir(file), 0o700))
		if before != "link" {
			testpkg.Must(t, os.WriteFile(file, []byte(before), 0o600))
		} else if !testpkg.Symlink(t, want, file) {
			continue
		}
		testpkg.Must(t, words(s, wordsFile(t, "words"), io.Discard))
		got, err := os.Readlink(file)
		if before != "link" {
			b, readErr := os.ReadFile(file)
			got, err = string(b), readErr
		}
		if err != nil || got != want {
			t.Errorf("%q: %q %v", before, got, err)
		}
	}
}

// gitIn is git in dir for a test: no inherited GIT_ key (a hook's GIT_DIR would reach the live repository), no excludes
// file of the machine (git ignores an absent one, while git on Windows refuses NUL), a fixed author; no git skips the test.
func gitIn(t *testing.T, dir string) func(args ...string) string {
	t.Helper()
	bin, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is absent:", err)
	}
	env := slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(v, "GIT_") })
	excludes := filepath.Join(t.TempDir(), "no-excludes")
	return func(args ...string) string {
		cmd := exec.Command(bin, append([]string{"-C", dir, "-c", "core.excludesFile=" + excludes, "-c", "user.name=t", "-c", "user.email=t@t.invalid", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatal(args, string(out), err)
		}
		return string(out)
	}
}

func TestRunUsage(t *testing.T) {
	s := fixture(t)
	err := Run(s, []string{"paths"}, &bytes.Buffer{})
	var coded interface{ ExitCode() int }
	if !errors.As(err, &coded) || coded.ExitCode() != 2 || !strings.Contains(err.Error(), Usage) {
		t.Fatalf("usage refusal: %v", err)
	}
	for args, want := range map[string]bool{"path": false, "words": false, "words --file x": true, "path --story X": false, "path --story": false, "doubt": false, "": false, "words x": false, "paths": false,
		"pack": true, "pack --questions declined": true, "pack x": false, "pack --questions a --questions b": false} {
		if got := CheckArgs(strings.Fields(args)) == nil; got != want {
			t.Errorf("CheckArgs(%q) = %v", args, got)
		}
	}
	s.Redact = nil
	err = Run(s, []string{"words", "--file", wordsFile(t, "w")}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "secret redaction is unavailable") {
		t.Fatal("accepted absent redactor", err)
	}
}

func TestRunWords(t *testing.T) {
	s := fixture(t)
	if err := Run(s, []string{"words", "--file", wordsFile(t, "plain words")}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if files, err := os.ReadDir(filepath.Join(s.Work, "collect", "words")); err != nil || len(files) != 1 {
		t.Fatalf("words files: %v %v", files, err)
	}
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
			_, err := Path(s, "", []Step{{Action: "write-test", Read: []string{value}}})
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
	name, err := Path(s, "", []Step{{Action: "write-test"}})
	if err == nil || !strings.Contains(err.Error(), "work root lies outside the project") || name != "" {
		t.Fatalf("%v %q", err, name)
	}
}

// wordsFile writes the words to a temporary file and returns its path.
func wordsFile(t *testing.T, words string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "words.md")
	if err := os.WriteFile(path, []byte(words), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestWordsInputAndRedaction(t *testing.T) {
	for _, input := range []string{string([]byte{0xff}), "a\x00b"} {
		s := fixture(t)
		if err := words(s, wordsFile(t, input), &bytes.Buffer{}); err == nil {
			t.Fatal("accepted bad words")
		}
		if _, err := os.Stat(filepath.Join(s.Work, "collect")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("wrote file", err)
		}
	}
	s := fixture(t)
	s.Redact = func(v string) string { return v + "x" }
	if err := words(s, wordsFile(t, "word"), &bytes.Buffer{}); err == nil {
		t.Fatal("redactor did not converge")
	}
	if _, err := os.Stat(filepath.Join(s.Work, "collect")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("wrote file", err)
	}
}

// expected from: brief 20261225-mask-doors, A "Doors": words with a value on the line after its word are masked, not refused.
func TestWordsPairMasked(t *testing.T) {
	s := fixture(t)
	pkg, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if s.Redact, err = secretrows.Load(pkg); err != nil {
		t.Fatal(err)
	}
	if err = words(s, wordsFile(t, "pass"+"word:\n"+"hunter2"+"hunter2"), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	stored, err := filepath.Glob(filepath.Join(s.Work, "collect", "*", "*request.txt"))
	if err != nil || len(stored) != 1 {
		t.Fatal("no stored words", stored, err)
	}
	if b, err := os.ReadFile(stored[0]); err != nil || string(b) != "pass"+"word:\n<secret>" {
		t.Fatalf("%q %v", b, err)
	}
}

func TestStoryResolution(t *testing.T) {
	s := fixture(t)
	if _, err := journal.Start(s, "PROJ-4"); err != nil {
		t.Fatal(err)
	}
	// Expected from C4-9 K15: free-path evidence survives a refused ticket.
	for story, want := range map[string]string{"proj-4": `"story":"PROJ-4"`, "a/b": `"story":null`} {
		name, err := Path(s, story, []Step{{Action: "write-test"}})
		if err != nil {
			t.Fatal(err)
		}
		if b, err := os.ReadFile(filepath.Join(s.Project, name)); err != nil || !bytes.Contains(b, []byte(want)) {
			t.Fatal(story, string(b), err)
		}
	}
}

func TestInputLimit(t *testing.T) {
	tests := []struct {
		name, input string
		redact      func(string) string
		want        string
	}{
		{"words at the edge", strings.Repeat("x", maxInput), nil, ""},
		{"words one byte over", strings.Repeat("x", maxInput+1), nil, "1048576 bytes"},
		{"words empty", " \n", nil, "the words file is empty"},
		{"words grown by redaction", strings.Repeat("x", maxInput/2+1), func(v string) string { return strings.ReplaceAll(v, "x", "xx") }, "the words with secrets removed exceed 1 MiB"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := fixture(t)
			if tc.redact != nil {
				s.Redact = tc.redact
			}
			err := words(s, wordsFile(t, tc.input), &bytes.Buffer{})
			files, readErr := os.ReadDir(filepath.Join(s.Work, "collect", "words"))
			if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
				t.Fatal(readErr)
			}
			if tc.want == "" && (err != nil || len(files) != 1) || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want) || len(files) != 0) {
				t.Fatalf("error %v, files %d", err, len(files))
			}
		})
	}
}

// Expected from card NC tests: doubt masks e-mail, redacts secrets, refuses empty, broken and oversized input.
// F6: the backstop masks non-Latin addresses; the Latin row stays in TestDoubt.
func TestEmailReNonLatin(t *testing.T) {
	// Built from runes: factory/ files carry no Cyrillic (C1-2).
	cy := string([]rune{0x430, 0x43d, 0x43d, 0x430}) // a Cyrillic word
	for _, c := range []string{cy + "@" + cy + ".rf", "anna@" + cy + ".rf", cy + "@acme.io", "anna!@acme.io", "o'brien@acme.io", "anna@my_host.io", "anna@x.my_host.io"} {
		if got := emailRe.ReplaceAllString("to "+c+" now", "[masked]"); got != "to [masked] now" {
			t.Fatalf("%q -> %q", c, got)
		}
	}
	for _, c := range []string{"'@my.org/pkg'", "pkg@latest", "root@db1", "@Test"} { // B2, edge 6: honest words stay
		if got := emailRe.ReplaceAllString(c, "[masked]"); got != c {
			t.Errorf("%q -> %q", c, got)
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

// Expected from: owner's word W-675LOQ: a gate's problem lines are kept masked and redacted; an empty list is refused, nothing written.
func TestReturn(t *testing.T) {
	s := fixture(t)
	file, err := Return(s, "free_plan", 0, []string{"`targets` has 0 main targets for anna@acme.io", "key sensitive-value"})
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

// Expected from: the spec of 24.12.2026 (factory blocks), sections 1 and 8 test 1, and section 4 (a torn file has its place).
func TestFinding(t *testing.T) {
	s := fixture(t)
	for _, args := range [][]string{{"finding"}, {"finding", "--file", wordsFile(t, " \n")}, {"finding", "--file", wordsFile(t, strings.Repeat("a", maxInput+1))}, {"finding", "--task", "..", "--file", wordsFile(t, "x")}} {
		if err := Run(s, args, &strings.Builder{}); err == nil || !strings.Contains(err.Error(), "file") && args[1] != "--task" {
			t.Errorf("%v: %v", args[:len(args)-1], err)
		}
	}
	if got, err := Findings(s); err != nil || len(got) != 0 {
		t.Fatalf("a refusal wrote: %v %v", got, err)
	}
	var out strings.Builder
	for _, args := range [][]string{{"--kind", "Odd   Thing"}, {"--kind", " Broken ", "--task", "QA-7"}, {"--task", "sensitive-value"}} {
		if err := Run(s, append(append([]string{"finding"}, args...), "--file", wordsFile(t, "sensitive-value at a@b.io")), &out); err != nil {
			t.Fatal(err)
		}
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "collect", "findings", "20000101T000000Z-2.json"), []byte("{"), 0600))
	got, err := Findings(s)
	if err != nil || len(got) != 4 || got[0].Err == nil || !strings.Contains(out.String(), "removed") {
		t.Fatalf("%+v %v %q", got, err, out.String())
	}
	for i, want := range []string{"Odd Thing|", "broken|QA-7", "other|<secret>"} {
		f := got[i+1]
		if f.Kind+"|"+f.Task != want || f.Text != "<secret> at [masked]" || f.Version != s.Version || f.At == "" || f.Err != nil {
			t.Errorf("row %d: %+v, want %s", i, f, want)
		}
	}
}

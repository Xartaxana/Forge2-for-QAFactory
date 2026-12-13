// card: C3-2, A47

package context

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Expected from: C3-2 FREE PATH, A47 R1, C2-1 and D-69CZK.
func TestFreeShippedData(t *testing.T) {
	unsetKind(t)
	var out bytes.Buffer
	if err := Free("../..", &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{
		"You handle a free request.",
		"A page states its forms",
		"Craft pages: read a page when its action comes",
		"craft/test-design.md",
		"When your work ends, record your path:",
		"project knowledge reader and ticket persistence are not yet built",
		"Consult authorized project sources",
		"factory has not saved this path",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(got, "knowledge_given: []") {
		t.Error("reported fabricated project knowledge")
	}
	if strings.Contains(got, "Write it once with the collect tool") {
		t.Error("suggested unavailable collect writer")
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
		{"non-UTF8 assignments", bytes.Replace(original, []byte("You handle"), []byte{0xff}, 1), index},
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
			if err := Free(root, &out); err == nil {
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
	if err := Free("../..", &out); err == nil || !strings.Contains(err.Error(), "assignment") || out.Len() != 0 {
		t.Fatal("launch must be refused with its assignment as the door")
	}
	t.Setenv("FACTORY_KIND", "")
	if err := Free("../..", &out); err == nil {
		t.Fatal("present empty launch variable must be refused")
	}
	if err := os.Unsetenv("FACTORY_KIND"); err != nil {
		t.Fatal(err)
	}
	if err := Free("../..", failedWriter{}); err == nil {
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

func TestPathsFromOtherWorkingDirectory(t *testing.T) {
	unsetKind(t)
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	working := t.TempDir()
	t.Chdir(working)
	var out bytes.Buffer
	if err := Free(root, &out); err != nil {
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
	if err := Free(root, &out); err != nil {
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
	if err := Free(root, &out); err != nil {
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

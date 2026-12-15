// card: C1-8

package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// expected from: C1-8 version and package layout, C2-1, C3-2 FREE PATH.
func TestCommands(t *testing.T) {
	t.Cleanup(func() { stderr = os.Stderr })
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
	root := filepath.Join("..", "..")
	installed := filepath.Join(root, "bin", "test-system", "factory")
	if packageRoot(installed) != root {
		t.Fatal("installed executable must use its package")
	}
	if packageRoot(filepath.Join(root, "development", "factory")) != "." {
		t.Fatal("development binary must use current directory")
	}
	for _, tc := range []struct {
		args     string
		code     int
		contains string
	}{
		{"version", 0, "factory source unknown\n"},
		{"version extra", 2, "use factory version"},
		{"pages_check", 0, ""},
		{"pages_check --write", 2, "use factory pages_check"},
		{"context --free", 1, "no root"},
		{"context", 2, "use factory context"},
		{"context --free --stage", 2, "use factory context"},
		{"", 2, "usage:"},
	} {
		var buf, errs bytes.Buffer
		stderr = &errs
		code := run(root, strings.Fields(tc.args), &buf)
		if got := buf.String() + errs.String(); code != tc.code || !strings.Contains(got, tc.contains) || (tc.code == 2 && buf.Len() != 0) {
			t.Errorf("%s: exit %d: %s", tc.args, code, got)
		}
	}
	t.Setenv("FACTORY_KIND", "worker")
	var out, errs bytes.Buffer
	stderr = &errs
	if code := run(root, []string{"context", "--free"}, &out); code != 1 || !strings.Contains(errs.String(), "FACTORY_KIND") {
		t.Fatalf("launch refusal: %d %s", code, errs.String())
	}
	stderr = os.Stderr
}

// Expected from g4 finding 12, plan review 6c: a bad shape of any tool refuses with one usage line,
// exit 2, stdout empty, before any project opens (the root "missing" would fail if one did).
func TestShapeRefusalsComeFirst(t *testing.T) {
	t.Cleanup(func() { stderr = os.Stderr })
	for _, tc := range []struct{ args, form string }{
		{"collect paths", "collect path"},
		{"context --free --story a --request b", "context --free"},
		{"pages_check --x", "pages_check"},
		{"rows walk --x", "rows walk"},
	} {
		var out, errs bytes.Buffer
		stderr = &errs
		code := run("missing", strings.Fields(tc.args), &out)
		if lines := strings.Count(strings.TrimSpace(errs.String()), "\n") + 1; code != 2 || out.Len() != 0 || lines != 1 || !strings.Contains(errs.String(), tc.form) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", tc.args, code, out.String(), errs.String())
		}
	}
}

// Expected from C1-8 K10: host compares the entire embedded source line.
func TestVersionWithEmbeddedSource(t *testing.T) {
	const digest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	original := source
	t.Cleanup(func() { source = original })
	source = digest
	var out bytes.Buffer
	if code := run(".", []string{"version"}, &out); code != 0 || out.String() != "factory source "+digest+"\n" {
		t.Fatalf("version: exit %d, output %q", code, out.String())
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestCommandWriteFailure(t *testing.T) {
	t.Setenv("FACTORY_KIND", "worker")
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"version"}, 1},
		{[]string{"context", "--free"}, 1},
		{[]string{"unknown"}, 2},
	} {
		if got := run("../..", tc.args, failedWriter{}); got != tc.code {
			t.Errorf("%v: exit %d, want %d", tc.args, got, tc.code)
		}
	}
}

type usageErr struct{}

func (usageErr) Error() string { return "bad use" }
func (usageErr) ExitCode() int { return 2 }

// expected from: refusals keep their door (RULES Refusals and doors); g4 finding 12 exit 2 for usage;
// t-10296PGG F6: report writes to stderr only.
func TestReport(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code int
		out  string
	}{{nil, 0, ""}, {errors.New("token abc"), 1, "token ###\n"}, {usageErr{}, 2, "bad use\n"}} {
		var b bytes.Buffer
		stderr = &b
		if got := report(tc.err, func(s string) string { return strings.ReplaceAll(s, "abc", "###") }); got != tc.code || b.String() != tc.out {
			t.Errorf("%v: exit %d out %q", tc.err, got, b.String())
		}
	}
	stderr = failedWriter{}
	if report(errors.New("x"), nil) != 1 {
		t.Error("a failed writer must keep the exit code")
	}
	stderr = os.Stderr
}

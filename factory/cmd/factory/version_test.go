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
		{"version extra", 2, "usage:"},
		{"pages_check", 0, ""},
		{"pages_check --write", 2, "usage:"},
		{"context --free", 1, "no root"},
		{"context", 2, "usage:"},
		{"context --free --stage", 2, "usage:"},
		{"", 2, "usage:"},
	} {
		var buf bytes.Buffer
		if code := run(root, strings.Fields(tc.args), &buf); code != tc.code || !strings.Contains(buf.String(), tc.contains) {
			t.Errorf("%s: exit %d: %s", tc.args, code, buf.String())
		}
	}
	t.Setenv("FACTORY_KIND", "worker")
	var out bytes.Buffer
	if code := run(root, []string{"context", "--free"}, &out); code != 1 || !strings.Contains(out.String(), "FACTORY_KIND") {
		t.Fatalf("launch refusal: %d %s", code, out.String())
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
		{[]string{"unknown"}, 2},
		{[]string{"context", "--free"}, 1},
	} {
		if got := run("../..", tc.args, failedWriter{}); got != tc.code {
			t.Errorf("%v: exit %d, want %d", tc.args, got, tc.code)
		}
	}
}

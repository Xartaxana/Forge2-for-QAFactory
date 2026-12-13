// card: C1-8

package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// expected from: C1-8 version and package layout, C2-1, C3-2 FREE PATH.
func TestCommands(t *testing.T) {
	root := filepath.Join("..", "..")
	installed := filepath.Join(root, "bin", "test-system", "factory")
	if packageRoot(installed) != root {
		t.Fatal("installed executable must use its package")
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
		{"context --free", 0, "requirements.md"},
		{"context", 2, "usage:"},
		{"context --free --stage", 2, "usage:"},
		{"", 2, "usage:"},
	} {
		var buf bytes.Buffer
		if code := run(root, strings.Fields(tc.args), &buf); code != tc.code || !strings.Contains(buf.String(), tc.contains) {
			t.Errorf("%s: exit %d: %s", tc.args, code, buf.String())
		}
	}
}

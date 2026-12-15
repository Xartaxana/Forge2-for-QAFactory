// card: C3-3

// Package testpkg gives a test its own copy of the factory package data.
// Imported by tests only; it is never linked into the binary.
package testpkg

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Package copies data (and the named dirs) of the factory package into a
// temp dir and returns it, so a test may break a data file without
// touching the shipped one (g2: four hand copies of this loop).
func Package(t testing.TB, dirs ...string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the factory package")
	}
	src := filepath.Join(filepath.Dir(file), "..", "..")
	dst := t.TempDir()
	for _, d := range append([]string{"data"}, dirs...) {
		if err := os.CopyFS(filepath.Join(dst, d), os.DirFS(filepath.Join(src, d))); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

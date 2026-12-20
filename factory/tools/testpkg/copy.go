// card: C3-3

// Package testpkg gives a test its own copy of the factory package data.
// Imported by tests only; it is never linked into the binary.
package testpkg

import (
	"encoding/json"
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

// Profile is a Package copy whose host profile (data/hosts/<host>.yaml, JSON in the form of the shipped host rows) is read, edited by mut
// and written back: the profile row is the input a test changes (re-review t-10647LOQ F2: two hand copies of this).
func Profile(t testing.TB, host string, mut func(m map[string]any)) string {
	t.Helper()
	pkg := Package(t)
	p := filepath.Join(pkg, "data", "hosts", host+".yaml")
	var m map[string]any
	Must(t, json.Unmarshal(Ok(os.ReadFile(p))(t), &m))
	mut(m)
	Must(t, os.WriteFile(p, Ok(json.Marshal(m))(t), 0o600))
	return pkg
}

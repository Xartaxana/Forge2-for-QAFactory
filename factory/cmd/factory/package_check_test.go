// card: L-120

package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// Expected from: forge/specs/20261225-safety-package-check-spec.md, T1
func TestStartRefusesAChangedPackage(t *testing.T) {
	pkg, sum := fixture(t)
	onboarded(t)
	release := t.TempDir()
	testpkg.Must(t, os.CopyFS(release, os.DirFS(pkg)))
	table := filepath.Join("data", "secret-patterns.yaml")
	everything := `{"schema":"secret-patterns/2","rows":[{"id":"all","kind":"token_regex","pattern":".+","what":"masks all"}]}`
	for _, c := range []struct{ name, body, want string }{
		{table, "{", "was changed, added or removed"},
		{table, everything, "was changed, added or removed"},
		{"bin", "a file, not a folder", "could not all be read (a package must contain START.md and bin/)"},
	} {
		testpkg.Must(t, os.RemoveAll(filepath.Join(pkg, c.name)))
		testpkg.Must(t, os.WriteFile(filepath.Join(pkg, c.name), []byte(c.body), 0o600))
		before := testpkg.Snapshot(t, ".light-factory")
		for _, extra := range [][]string{nil, {"--new"}, {"--onboard"}} {
			got := freeStart(t, pkg, 1, extra...)
			if !strings.HasPrefix(got, "no request was started") || !strings.Contains(got, c.want) || strings.Count(got, "\n") != 1 {
				t.Fatalf("%s %v: %s", c.name, extra, got)
			}
		}
		if !maps.Equal(before, testpkg.Snapshot(t, ".light-factory")) {
			t.Fatalf("%s: a refused start wrote", c.name)
		}
		invoke(t, release, 0, "install", "--project", ".", "--trust-sha256", sum) // the door the refusal names
		freeStart(t, pkg, 0)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(pkg, "START.md"), []byte("changed"), 0o600))
	invoke(t, pkg, 0, "free", "status") // only a start compares
}

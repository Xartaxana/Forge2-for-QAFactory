// card: L-589NRG

package testpkg

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// Snapshot is every file under the roots with its bytes, to prove that an act wrote nothing.
func Snapshot(t testing.TB, roots ...string) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, root := range roots {
		Must(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := os.ReadFile(p)
			files[p] = string(data)
			return err
		}))
	}
	return files
}

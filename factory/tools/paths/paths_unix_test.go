// card: C4-15
//go:build unix

package paths

import (
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// F10: a marker that is neither directory nor regular file (a junction's shape) is refused.
func TestIrregularMarkerRefused(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, Marker), 0600); err != nil {
		t.Skip(err)
	}
	if _, err := Find(dir); err == nil || !strings.Contains(err.Error(), "neither a directory nor a regular file") {
		t.Fatal(err)
	}
}

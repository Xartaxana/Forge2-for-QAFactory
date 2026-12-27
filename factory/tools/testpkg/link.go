// card: L-379JGZ

package testpkg

import (
	"errors"
	"os"
	"syscall"
	"testing"
)

// Symlink makes the link newname to oldname. It is false only where Windows refuses the link for want of the privilege
// (ERROR_PRIVILEGE_NOT_HELD), and the caller then leaves that case; any other failure stops the test, so a real one never
// passes as "no link" (review of collect phase 4, F5).
func Symlink(t testing.TB, oldname, newname string) bool {
	t.Helper()
	err := os.Symlink(oldname, newname)
	if errors.Is(err, syscall.Errno(1314)) {
		t.Log("no link on this system:", err)
		return false
	}
	if err != nil {
		t.Fatal(err)
	}
	return true
}

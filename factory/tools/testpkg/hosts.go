// card: L-343JGZ (node N1b-2)

package testpkg

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// HostIDs are the shipped host rows of a package by what they hold: one whose `hook` is an object, one whose `hook` says
// `unknown:`; the tests name no host. It reads the profile as data and imports no factory package, so a package that host_adapter
// imports (and host_adapter's own tests) can use it without a cycle.
func HostIDs(t testing.TB, pkg string) (with, without string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(pkg, "data", "hosts", "*.yaml"))
	Must(t, err)
	for _, f := range files {
		var row struct {
			Hook json.RawMessage `json:"hook"`
		}
		Must(t, json.Unmarshal(Ok(os.ReadFile(f))(t), &row))
		id := strings.TrimSuffix(filepath.Base(f), ".yaml")
		if strings.HasPrefix(string(row.Hook), "{") {
			with = id
		} else {
			without = id
		}
	}
	if with == "" || without == "" {
		t.Fatalf("shipped hosts: with %q without %q", with, without)
	}
	return with, without
}

// card: L-589NRG

package free

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/stop"
	"factory/tools/testpkg"
)

// Expected from spec r4 row 13: with a flag, the standing line, T8 and then the print without it, byte for byte; no file changes.
func TestStatusUnderAStop(t *testing.T) {
	s := fixture(t, "")
	rec := staged(t, s, "live", Row{"kind": "waiting", "stage": "free_plan"}) // at rest: nothing in the print moves with the clock
	flag := filepath.Join(s.Work, "stopped.json")
	for _, args := range [][]string{{"status"}, {"status", "--task", rec.ID}} {
		status := func() string {
			before := testpkg.Snapshot(t, s.Work)
			out := testpkg.Ok(say(t, s, args...))(t)
			if !maps.Equal(before, testpkg.Snapshot(t, s.Work)) {
				t.Errorf("%v wrote", args)
			}
			return out
		}
		plain := status()
		testpkg.Must(t, os.WriteFile(flag, []byte("x"), 0o600))
		line, _ := stop.Standing(s.Work)
		if got := status(); got != line+"\nBelow is where the work stood. Until the person lifts the stop, start or go on with no step named there; of the commands named there only factory free status works.\n"+plain || strings.Contains(plain, "is stopped") {
			t.Errorf("%v:\n%s\nwithout the flag:\n%s", args, got, plain)
		}
		testpkg.Must(t, os.Remove(flag))
	}
}

// Expected from spec r4 of N1, test row 15: of the verb table, `status` alone only reads; no arguments do not.
func TestReadOnlyVerbs(t *testing.T) {
	for verb := range subcommands {
		if got := ReadOnly([]string{verb}); got != (verb == "status") {
			t.Errorf("ReadOnly(%s) = %v", verb, got)
		}
	}
	if _, met := subcommands["status"]; !met || ReadOnly(nil) {
		t.Errorf("status in the table %v, ReadOnly(nil) %v", met, ReadOnly(nil))
	}
}

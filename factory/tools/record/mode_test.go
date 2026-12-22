// card: L-467LOQ (node N4a)

package record

import (
	"strings"
	"testing"

	"factory/tools/local"
)

// Expected from: part C N4a delta (Mode), less the flag (spec 20261222-duplicates-merge M1): FACTORY_MODE, else live, any other
// word refused naming the three words and FACTORY_MODE.
func TestModeWord(t *testing.T) {
	s := local.Store{Package: "../.."}
	for _, c := range []struct{ env, want, err string }{
		{"", "live", ""}, {"comparison", "comparison", ""}, {"night", "night", ""}, {"x", "", "live, comparison, night"},
	} {
		t.Setenv("FACTORY_MODE", c.env)
		got, err := ModeWord(s)
		if c.err == "" && (err != nil || got != c.want) || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err) || !strings.Contains(err.Error(), "FACTORY_MODE")) {
			t.Errorf("%+v: %q %v", c, got, err)
		}
	}
}

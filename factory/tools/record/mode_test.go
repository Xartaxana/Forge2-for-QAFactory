// card: L-467LOQ (node N4a)

package record

import (
	"strings"
	"testing"

	"factory/tools/local"
)

// Expected from: part C N4a delta (Mode): flag beats FACTORY_MODE, neither -> live, any other word refused naming the three words.
func TestModeWord(t *testing.T) {
	s := local.Store{Package: "../.."}
	for _, c := range []struct{ flag, env, want, err string }{
		{"", "", "live", ""}, {"", "comparison", "comparison", ""}, {"live", "comparison", "live", ""},
		{"nite", "", "", "live, comparison, night"}, {"", "x", "", "live, comparison, night"},
	} {
		t.Setenv("FACTORY_MODE", c.env)
		got, err := ModeWord(s, c.flag)
		if c.err == "" && (err != nil || got != c.want) || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err) || !strings.Contains(err.Error(), "--mode")) {
			t.Errorf("%+v: %q %v", c, got, err)
		}
	}
}

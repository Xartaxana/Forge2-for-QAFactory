// card: L-430PKP (task t-10689LOQ, node N5 (the serve verb is gone, W-691IMT); review t-10692LOQ F10)

package main

import (
	"strings"
	"testing"
)

// TestDashboardLaunchRefusal: the one launch refusal of a person's dashboard verb is operatorProject's, met through the binary's own table.
func TestDashboardLaunchRefusal(t *testing.T) {
	root, _ := fixture(t)
	t.Setenv("FACTORY_KIND", "worker")
	for _, args := range [][]string{{"dashboard", "page"}, {"dashboard", "page", "--end"}} {
		if got := invoke(t, root, 1, args...); !strings.Contains(got, "outside a factory launch") {
			t.Errorf("%v: %s", args[:2], got)
		}
	}
}

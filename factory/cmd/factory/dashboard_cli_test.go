// card: L-430PKP (task t-10689LOQ, node N5 SERVE; review t-10692LOQ F10)

package main

import (
	"strings"
	"testing"
)

// TestDashboardLaunchRefusal: the one launch refusal of a person's dashboard verb is operatorProject's, met through the binary's own table.
func TestDashboardLaunchRefusal(t *testing.T) {
	root, _ := fixture(t)
	t.Setenv("FACTORY_KIND", "worker")
	rate := []string{"dashboard", "rate", "add", "--model", "m", "--in", "1", "--out", "1", "--cache-read", "1", "--cache-write", "1", "--currency", "USD", "--tariff-date", "2026-12-01", "--source", "s"}
	for _, args := range [][]string{{"dashboard", "serve"}, rate} {
		if got := invoke(t, root, 1, args...); !strings.Contains(got, "outside a factory launch") {
			t.Errorf("%v: %s", args[:2], got)
		}
	}
}

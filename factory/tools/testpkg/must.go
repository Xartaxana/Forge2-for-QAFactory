// card: L-489LOQ

package testpkg

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// QuietRaceExit is the init of a test binary that spawns itself: a race build sleeps atexit_sleep_ms (1 s by default) before each process
// exits, ~1 s idle per stub launch (L-501LOQ). Children read GORACE from the environment set here; races are still reported.
func QuietRaceExit() {
	if !strings.Contains(os.Getenv("GORACE"), "atexit_sleep_ms") {
		Must(Panics, os.Setenv("GORACE", strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0")))
	}
}

// Must ends the test on an error a fixture step returned: errcheck -blank refused the `_` that let a failed
// fixture write pass as a green test (L-489LOQ), and one helper family serves every package (review F4).
func Must(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatal(err)
	}
}

// Ok is a fixture step's value, its error ending the test. It is curried because Go passes a multi-value
// call only as the sole argument: Ok(os.ReadFile(p))(t) reads in one expression, Ok(t, os.ReadFile(p)) does not compile.
func Ok[T any](v T, err error) func(testing.TB) T {
	return func(tb testing.TB) T {
		tb.Helper()
		Must(tb, err)
		return v
	}
}

// Panics is the TB of code where no test runs: a child process a test binary becomes (a stub host, a runner) or
// a package variable. Its Fatal panics, which ends that process with the error; the parent test reads that as its failure.
var Panics testing.TB = panics{}

// panics embeds testing.TB for its method set alone: Must and Ok call only Helper and Fatal, so the nil TB is never reached.
type panics struct{ testing.TB }

func (panics) Helper() {}

func (panics) Fatal(args ...any) { panic(fmt.Sprint(args...)) }

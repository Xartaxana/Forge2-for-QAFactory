// card: C4-14

package local

import (
	"errors"
	"fmt"
	"io/fs"
)

// usageError is a malformed request: the call's fault, exit 2 (g4 finding 12).
type usageError struct{ message string }

func (e usageError) Error() string { return e.message }
func (usageError) ExitCode() int   { return 2 }

// Usage is the one refusal for a mistyped argument: the problem and the
// command's form, built once for the four tools and cmd (RULES: a refusal's
// lines are built once).
func Usage(problem, form string) error {
	return usageError{fmt.Sprintf("%s; use factory %s", problem, form)}
}

// PackageDefect is the refusal for shipped data that is bad: a bad release or
// a dev build (F4 of t-10294PGG). No ExitCode: it is state, not a shape, exit 1.
func PackageDefect(what string) error {
	return fmt.Errorf("factory package defect: %s; install another approved release (factory install --project <folder> --trust-sha256 <digest>)", what)
}

// Cause is an error's words without the path the OS put in front: a refusal names the file once, in its own words
// (W1 of rereview6; free's fault and the readers of data/ files call it instead of unwrapping again).
func Cause(err error) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return fmt.Sprint(err) // Sprint, not Error(): free's fault passes a nil error and prints <nil>
}

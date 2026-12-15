// card: C4-14

package local

import "fmt"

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

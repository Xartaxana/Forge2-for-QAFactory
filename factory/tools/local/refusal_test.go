// card: C4-14

package local

import (
	"errors"
	"io/fs"
	"testing"
)

// F3: an OS error's words without its path; any other error is its own text.
func TestCause(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&fs.PathError{Op: "open", Path: "/abs/data/hosts", Err: errors.New("not a directory")}, "not a directory"},
		{errors.New("plain"), "plain"},
	} {
		if got := Cause(tc.err); got != tc.want {
			t.Errorf("%v: %q, want %q", tc.err, got, tc.want)
		}
	}
}

// expected from: t-10294PGG I1 (AR-9, g4 finding 12).
func TestRefusals(t *testing.T) {
	u := Usage("choose tickets or refile", "journal tickets")
	var coded interface{ ExitCode() int }
	if u.Error() != "choose tickets or refile; use factory journal tickets" || !errors.As(u, &coded) || coded.ExitCode() != 2 {
		t.Errorf("usage: %v", u)
	}
	d := PackageDefect("data/x.yaml: bad")
	const want = "factory package defect: data/x.yaml: bad; install another approved release (factory install --project <folder> --trust-sha256 <digest>)"
	if d.Error() != want || errors.As(d, &coded) {
		t.Errorf("defect: %v", d)
	}
}

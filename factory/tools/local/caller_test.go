// card: C4-5, C4-13

package local

import (
	"os"
	"strings"
	"testing"
)

// The one ticket choice of a free command: session value against the named one, FACTORY_STORY unset,
// blank and padded; the refusals carry the caller's own flag, or unset.
func TestSessionTicket(t *testing.T) {
	for _, c := range []struct {
		env   *string
		named string
		want  string
		fail  string
	}{
		{nil, "", "", ""},
		{nil, "qa-1", "qa-1", ""},
		{ptr(""), "", "", "FACTORY_STORY is empty: unset the variable"},
		{ptr(""), "qa-1", "", "FACTORY_STORY is empty"},
		{ptr(" QA-1 "), "", "QA-1", ""},
		{ptr("QA-1"), "qa-1", "qa-1", ""},
		{ptr("QA-1"), "QA-2", "", "this session holds ticket QA-1; use --ticket QA-1"},
	} {
		t.Setenv("FACTORY_STORY", "") // registers the restore; the unset follows
		if c.env != nil {
			t.Setenv("FACTORY_STORY", *c.env)
		} else if err := os.Unsetenv("FACTORY_STORY"); err != nil {
			t.Fatal(err)
		}
		got, err := SessionTicket("--ticket", c.named)
		if c.fail == "" && (err != nil || got != c.want) || c.fail != "" && (err == nil || !strings.Contains(err.Error(), c.fail)) {
			t.Errorf("%v %q: %q %v", c.env, c.named, got, err)
		}
	}
	for _, value := range []string{"", "x"} {
		t.Setenv("FACTORY_STORY", value)
		if !InLaunch() {
			t.Errorf("FACTORY_STORY=%q is not a launch marker", value)
		}
	}
}

func ptr(s string) *string { return &s }

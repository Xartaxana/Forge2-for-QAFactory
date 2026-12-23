// card: L-608IMT

package journal

import (
	"fmt"
	"testing"
)

// Expected from: spec 20261223-testing-page (a count is a whole number from 0, bounded at 1e9), one row at each side of a limit.
func TestCount(t *testing.T) {
	for _, c := range []struct {
		v    any
		want string
	}{
		{0.0, "0 true"}, {1e9, "1000000000 true"}, {1e9 + 1, "0 false"}, {-1.0, "0 false"}, {1.5, "0 false"}, {"2", "0 false"}, {nil, "0 false"},
	} {
		if got := fmt.Sprint(Count(c.v)); got != c.want {
			t.Errorf("%v: %s, want %s", c.v, got, c.want)
		}
	}
}

// Expected from: NamedBlock's own rule (N3): the last opened block counts; an unclosed or invalid one is found and gives nothing.
func TestNamedBlock(t *testing.T) {
	const open, end = "```targets\n", "\n```\n"
	for _, c := range []struct{ name, md, want string }{
		{"none", "text", "<nil> false"},
		{"other name", "```learned\n[1]" + end, "<nil> false"},
		{"one", "x\n" + open + "[1]" + end + "after", "[1] true"},
		{"the last of two", open + "[1]" + end + open + "[2]" + end, "[2] true"},
		{"spaces around the fences", " ```targets \n[3]\n ``` \n", "[3] true"},
		{"unclosed", open + "[1]", "<nil> true"},
		{"no JSON", open + "[1" + end, "<nil> true"},
		{"empty", open + end, "<nil> true"},
	} {
		if v, found := NamedBlock([]byte(c.md), "targets"); fmt.Sprint(v, " ", found) != c.want {
			t.Errorf("%s: %v %v, want %s", c.name, v, found, c.want)
		}
	}
}

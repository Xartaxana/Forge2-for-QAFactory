// card: C3-1, C3-3, C3-5, A27

package record

import (
	"slices"
	"strconv"
	"strings"
)

// ObligationID names one zero-based position in a check's then list.
func ObligationID(check string, position int) string {
	return check + "." + strconv.Itoa(position+1)
}

// LinkedTest is the same structural join for a local checkpoint and its
// facts. Both indexes must describe the same live, non-empty snapshot.
// Agreement is not evidence that the test ran or checked the right thing.
func (link Item) LinkedTest(byID map[string]Item, obligations map[string]bool) bool {
	obligation, check := link.Text("obligation"), link.Text("check")
	test := byID[link.Text("test")]
	id, _, _ := strings.Cut(obligation, ".")
	if !obligations[obligation] || test.Section != "tests" || check != "" && id != check {
		return false
	}
	if req := test.Text("requirement"); req != "" && byID[id].Text("requirement") != req {
		return false
	}
	refs := test.List("checks")
	return len(refs) == 0 || slices.Contains(refs, id)
}

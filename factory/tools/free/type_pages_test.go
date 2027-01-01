// card: L-409PKP (W-1028MOB)

package free

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

// Expected from: W-1028MOB (the page of a type that stands in the plan is handed to the tester by code); over the shipped table.
func TestTypePagesReachTheExecutor(t *testing.T) {
	s := fixture(t, "")
	rec, _ := sealed(t, s)
	r := testpkg.Ok(newRunner(s, rec))(t)
	for name, tc := range map[string]struct{ actions, named, want string }{
		"named at the action alone": {`{"id":"check-security","pages":["security","bug"]}`, `"deep-look"`, "deep-look security"},
		"named in both places":      {`{"id":"check-security","pages":["security"]}`, `"security","deep-look"`, "security deep-look"},
		"two actions, one page":     {`{"id":"a","pages":["privacy"]},{"id":"b","pages":["privacy"]}`, ``, "privacy"},
		"no type in the plan":       {`{"id":"write-bug","pages":["bug"]}`, `"deep-look"`, "deep-look"},
		"an action with no page":    {`{"id":"other"}`, `"deep-look"`, "deep-look"},
	} {
		testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "plan.json"), []byte(`{"goal":"g","route":"work_checked","tests_product":true,"actions":[`+tc.actions+`],"executor_pages":[`+tc.named+`]}`), 0o600))
		testpkg.Must(t, r.readPlan())
		if got := r.plan.ExecutorPages; !slices.Equal(got, strings.Fields(tc.want)) {
			t.Errorf("%s: %v, want %s", name, got, tc.want)
			continue
		}
		brief := testpkg.Ok(r.brief(stageOf(t, "free_execute"), 0))(t)
		for _, pg := range strings.Fields(tc.want) {
			if strings.Count(brief, "### Page "+pg+"\n") != 1 {
				t.Errorf("%s: page %s is not whole in the brief once", name, pg)
			}
		}
	}
}

// card: C3-1, C3-3, C3-5, A27

package record_test

import (
	"testing"

	"factory/tools/record"
)

// Expected from: C3-1 obligation subkeys and G4.1/G4.3. A typed join
// may still disagree on the requirement, or lose the test after revision.
func TestLiveTestIdentity(t *testing.T) {
	s := start(t, "comparison")
	write(t, s, "sources", data("requirements", fields{"text": "first"}), data("requirements", fields{"text": "second"}))
	write(t, s, "plan", data("checks", fields{"requirement": "REQ-1", "then": []string{"one", "two"}}))
	write(t, s, "tests", data("tests", fields{"checks": []string{"CHK-1"}}),
		data("tests", fields{"requirement": "REQ-2"}),
		data("links", fields{"test": "TST-1", "obligation": "CHK-1.2"}),
		data("links", fields{"test": "TST-2", "obligation": "CHK-1.2"}))
	linked := func() bool {
		t.Helper()
		rows := map[string]record.Item{}
		for _, row := range load(t, s).Live("") {
			rows[row.ID] = row
		}
		keys := map[string]bool{record.ObligationID("CHK-1", 1): true}
		if rows["LNK-2"].LinkedTest(rows, keys) {
			t.Fatal("joined a test for a different requirement")
		}
		return rows["LNK-1"].LinkedTest(rows, keys)
	}
	if !linked() {
		t.Fatal("lost the second obligation")
	}
	if _, err := record.Revise(s, "Fix_1", "tests", "g1", "TST-1", data("tests", fields{"checks": []string{"CHK-1"}})); err != nil {
		t.Fatal(err)
	}
	if linked() {
		t.Fatal("silently rewired the link to the replacement")
	}
}

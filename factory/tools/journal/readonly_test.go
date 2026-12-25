// card: L-589NRG

package journal

import "testing"

// Expected from spec r4 of N1, test row 15: of the verb table, `tickets` alone only reads; no arguments do not.
func TestReadOnlyVerbs(t *testing.T) {
	for verb := range allowed {
		if got := ReadOnly([]string{verb}); got != (verb == "tickets") {
			t.Errorf("ReadOnly(%s) = %v", verb, got)
		}
	}
	if _, met := allowed["tickets"]; !met || ReadOnly(nil) {
		t.Errorf("tickets in the table %v, ReadOnly(nil) %v", met, ReadOnly(nil))
	}
}

// card: C2-1, C3-2

package rows

import "fmt"

// DueExit takes the entered route prefix, ending at the current stage.
// A rule becomes due at its first declaration and continues on live rows.
// Implied rules come from the gate table's implied column.
func DueExit(stages []Stage) []string {
	var ids []string
	seen := map[string]bool{}
	for _, stage := range stages {
		for _, id := range stage.Exit {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// validateExit checks a stage's own list; the implied-rule placement is
// bound in walk.go::bindRules, where the table is at hand.
func (s Stage) validateExit() error {
	seen := map[string]bool{}
	for _, id := range s.Exit {
		if seen[id] {
			return fmt.Errorf("duplicate exit %s", id)
		}
		seen[id] = true
	}
	return nil
}

// card: C2-1, C3-2

package rows

import "fmt"

// validateExit checks a stage's own list; the implied-rule placement is
// bound by the package walk test, where the table is at hand.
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

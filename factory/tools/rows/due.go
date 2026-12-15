// card: C2-1, C3-2

package rows

import (
	"fmt"

	pagescheck "factory/tools/pages_check"
)

// DueExit takes the entered route prefix, ending at the current stage.
// A rule becomes due at its first declaration and continues on live rows.
// D2 only applies at sources. Implied X rules come from the gate table.
func DueExit(stages []Stage) []string {
	var ids []string
	seen := map[string]bool{}
	for _, stage := range stages {
		for _, id := range stage.Exit {
			if seen[id] || id == "D2" && stages[len(stages)-1].ID != "sources" {
				continue
			}
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

func (s Stage) validateExit() error {
	seen := map[string]bool{}
	for _, id := range s.Exit {
		if seen[id] {
			return fmt.Errorf("duplicate exit %s", id)
		}
		if pagescheck.Implied(id) || id == "D2" && s.ID != "sources" {
			return fmt.Errorf("misplaced exit %s", id)
		}
		seen[id] = true
	}
	return nil
}

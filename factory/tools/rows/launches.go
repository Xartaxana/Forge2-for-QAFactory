// card: A1, L-467LOQ (node N4a)

package rows

import (
	"errors"
	"fmt"
	"os"
)

// Launch is one row of launches.yaml: the caps and tool words of one launch kind of one stage.
type Launch = launch

// launchesOf is the one parse of launches.yaml (RULES, One action one way): walkLaunches and ReadLaunches both
// call it, so a field the walk would refuse never reaches a launch. A missing table is an error.
func launchesOf(r *os.Root) ([]launch, error) { return table[launch](r, "launches") }

// ReadLaunches is the free runner's read of the table: launchesOf over the package root.
func ReadLaunches(root string) (result []Launch, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("launches.yaml (A1): %w", err)
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	return launchesOf(r)
}

// FindLaunch is the row of one kind and stage.
func FindLaunch(items []Launch, kind, stage string) (Launch, bool) {
	for _, l := range items {
		if l.Kind == kind && l.Stage == stage {
			return l, true
		}
	}
	return Launch{}, false
}

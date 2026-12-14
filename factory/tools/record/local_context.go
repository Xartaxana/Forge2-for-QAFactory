// card: C3-2, C4-1, A27
package record

import (
	"errors"

	"factory/tools/rows"
)

// LocalPrefix binds the route prefix and progress to this one checked
// snapshot. Reopening the story after ResumeLocal could mix two revisions.
// The optional stage is a precondition, never a selector.
func (d Story) LocalPrefix(expected string) (LocalProgress, []rows.Stage, error) {
	if d.rules == nil || d.LocalCheckpoints == nil {
		return LocalProgress{}, nil, errNotLocal
	}
	if err := d.checkRoute(); err != nil {
		return LocalProgress{}, nil, err
	}
	p := d.progress([]string{})
	if p.Next == "" {
		return LocalProgress{}, nil, errors.New("local checkpoints complete; use factory story local resume to inspect progress")
	}
	if expected != "" && expected != p.Next {
		return LocalProgress{}, nil, errors.New("stage changed or out of order; use factory story local resume for the current stage")
	}
	prefix := make([]rows.Stage, 0, p.Completed+1)
	for _, id := range d.rules.order[:p.Completed+1] {
		prefix = append(prefix, d.rules.stages[id])
	}
	return p, prefix, nil
}

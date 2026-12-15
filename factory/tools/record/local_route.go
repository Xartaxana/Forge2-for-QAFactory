// card: C3-1, C3-3, C4-1, A27
package record

import (
	"errors"
	"slices"
)

// LocalProgress counts operator checkpoints only. Even "complete" makes
// no exit decision, authenticates no launch and grants no permission.
type LocalProgress struct {
	Story       string   `json:"story"`
	Next        string   `json:"next"`
	Completed   int      `json:"completed"`
	Status      string   `json:"status"`
	X7          string   `json:"x7"`
	IDs         []string `json:"ids"`
	Unconfirmed []string `json:"unconfirmed,omitempty"`
}

var errLaunched = errors.New("the local story route is for an operator outside a launch")

func (d Story) nextStage() string {
	if *d.LocalCheckpoints == len(d.rules.order) {
		return ""
	}
	return d.rules.order[*d.LocalCheckpoints]
}

func (d Story) checkRoute() error {
	if d.LocalCheckpoints == nil {
		return nil
	}
	n := *d.LocalCheckpoints
	if d.Mode != "live" || d.Route != "none" || d.Follows != "story" || n < 0 || n > len(d.rules.order) {
		return errors.New("invalid local story route or checkpoint count")
	}
	for _, stage := range d.rules.order[:n] {
		if d.Stages[stage].State != "open" {
			return errors.New("each checkpoint needs an entered, unpaused stage")
		}
	}
	for stage, state := range d.Stages {
		if state.State == "stopped" && stage != d.nextStage() {
			return errors.New("only the current local stage can be paused")
		}
	}
	return nil
}

// Revisions always belong to their original stage on a local route. Keep
// downstream work for rechecking, but invalidate affected checkpoints.
func (d Story) editSource(stage string, original Item) error {
	if d.LocalCheckpoints == nil {
		return d.enter(stage)
	}
	if stage != original.Stage {
		return errors.New("revise the row in its original local stage")
	}
	d.rewind(stage)
	return d.editable()
}

func (d Story) rewind(stage string) bool {
	if d.LocalCheckpoints == nil {
		return false
	}
	n := slices.Index(d.rules.order, stage)
	if n < 0 || n >= *d.LocalCheckpoints {
		return false
	}
	*d.LocalCheckpoints = n
	return true
}

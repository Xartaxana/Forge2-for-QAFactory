// card: C3-1, C3-3, C4-1, A27
package record

import (
	"errors"
	"fmt"
	"slices"

	"factory/tools/local"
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

var errNotLocal = errors.New("not a local story route; use factory story start with a new story")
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

func (d Story) progress(ids []string) LocalProgress {
	status := "ready"
	next := d.nextStage()
	if next == "" {
		status = "complete"
	} else if d.Stages[next].State == "stopped" {
		status = "paused"
	}
	p := LocalProgress{Story: d.Story, Next: next, Completed: *d.LocalCheckpoints, Status: status, X7: "unknown", IDs: ids}
	for _, req := range d.LocalLateRequirements() {
		p.Unconfirmed = append(p.Unconfirmed, req.ID)
	}
	return p
}

// StartLocal opts in at creation. Never convert an existing story or mirror a pilot.
func StartLocal(s local.Store, story string) (LocalProgress, error) {
	if local.InLaunch() {
		return LocalProgress{}, errLaunched
	}
	d := Story{Mode: "live", Route: "none", Follows: "story", LocalCheckpoints: new(int)}
	err := initialize(s, story, &d)
	if err != nil && !errors.Is(err, ErrSaved) {
		return LocalProgress{}, err
	}
	return d.progress([]string{}), err
}

// ResumeLocal is a read, not an answer to a question or a manual unpause.
func ResumeLocal(s local.Store, story string) (LocalProgress, error) {
	if local.InLaunch() {
		return LocalProgress{}, errLaunched
	}
	d, err := Load(s, story)
	if err != nil {
		return LocalProgress{}, err
	}
	if d.LocalCheckpoints == nil {
		return LocalProgress{}, errNotLocal
	}
	return d.progress([]string{}), nil
}

// AdvanceLocal stages a whole batch under the story lock. Check is the
// caller's read-only local validator: inspect this candidate, never reenter
// the store. A later stage can add requirements, so recheck the full prefix.
// Empty batches can checkpoint existing work after a correction.
func AdvanceLocal(s local.Store, story, stage string, batch []Draft, check func(Story, string) error) (LocalProgress, error) {
	if local.InLaunch() {
		return LocalProgress{}, errLaunched
	}
	if check == nil {
		return LocalProgress{}, errors.New("local checkpoint needs an exit check")
	}
	var p LocalProgress
	err := change(s, story, func(d *Story) error {
		if d.LocalCheckpoints == nil {
			return errNotLocal
		}
		previous := d.Seq
		ids, err := d.appendBatch(s, stage, batch)
		if err != nil {
			return err
		}
		if err := d.checkpoint(previous, check); err != nil {
			return err
		}
		p = d.progress(ids)
		return nil
	})
	if err != nil && !errors.Is(err, ErrSaved) {
		return LocalProgress{}, err
	}
	return p, err
}

// Check the complete candidate, including the finding stage. Only new
// planning work can wait, never an old debt or a malformed row. The value
// receiver keeps repairFrom off the saved story; only the counter persists.
func (d Story) checkpoint(previous int, check func(Story, string) error) error {
	if slices.ContainsFunc(d.Rows[previous:], d.needsLatePlan) {
		d.repairFrom = previous + 1
	}
	for _, owner := range d.rules.order[:*d.LocalCheckpoints+1] {
		if err := check(d, owner); err != nil {
			return fmt.Errorf("local checkpoint refused at %s: %w", owner, err)
		}
	}
	if d.repairFrom == 0 {
		*d.LocalCheckpoints++
	} else if !d.rewind("plan") {
		return errors.New("late requirement needs an earlier local plan checkpoint; check the story route")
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

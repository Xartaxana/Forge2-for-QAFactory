// card: C3-1, C4-1, C4-3
package record

import (
	"errors"
	"time"

	"factory/tools/local"
)

// Local open means editable only. Unentered stages are absent. A manual stop
// pauses this whole story; it is not an at_stop question or a host cut.
func (d Story) checkStates(s local.Store) error {
	if d.Free() && len(d.Stages) != 0 {
		return errors.New("a free record has no stage states")
	}
	stops := 0
	for stage, item := range d.Stages {
		if d.rules.stages[stage].ID == "" {
			return errors.New("unknown stage; use a stage from stages.yaml")
		}
		if _, err := time.Parse(time.RFC3339Nano, item.Since); err != nil {
			return errors.New("expected a stage timestamp")
		}
		switch item.State {
		case "open":
			if item.Reason != "" {
				return errors.New("unexpected stop reason on an open stage")
			}
		case "stopped":
			stops++
			if stops > 1 || !present(item.Reason) || s.Check(item.Reason) != nil {
				return errors.New("expected one manual stop with a valid reason")
			}
		default:
			return errors.New("only local open or stopped states are supported")
		}
	}
	return nil
}

func (d Story) editable() error {
	for _, state := range d.Stages {
		if state.State == "stopped" {
			return errors.New("story paused; use factory record resume with the paused stage")
		}
	}
	return nil
}

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func (d Story) enter(stage string) error {
	if err := d.editable(); err != nil {
		return err
	}
	if d.rules.stages[stage].ID == "" {
		return errors.New("unknown stage; use a stage from stages.yaml")
	}
	if d.Stages[stage].State == "" {
		d.Stages[stage] = StageState{State: "open", Since: now()}
	}
	return nil
}

var errFreePause = errors.New("a free record has no stage to pause; leave a notes row with kind next_step; factory record load reads it the next day")

// Pause and Resume change no row, approval or exit decision.
func Pause(s local.Store, story, stage, reason string) error {
	return change(s, story, func(d *Story) error {
		if d.Free() {
			return errFreePause
		}
		if err := d.enter(stage); err != nil {
			return err
		}
		if !present(reason) || s.Check(reason) != nil {
			return errors.New("give the reason for the local pause without secrets")
		}
		state := d.Stages[stage]
		state.State, state.Since, state.Reason = "stopped", now(), reason
		d.Stages[stage] = state
		return nil
	})
}

func Resume(s local.Store, story, stage string) error {
	return change(s, story, func(d *Story) error {
		if d.Free() {
			return errFreePause
		}
		state := d.Stages[stage]
		if state.State != "stopped" {
			return errors.New("resume only the stage paused manually in this story")
		}
		state.State, state.Since, state.Reason = "open", now(), ""
		d.Stages[stage] = state
		return nil
	})
}

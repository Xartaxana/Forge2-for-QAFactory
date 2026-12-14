// card: C3-1, C4-1, C4-3
package record

import (
	"errors"
	"fmt"
	"time"

	"factory/tools/local"
)

// Local open means editable only. Unentered stages are absent. A manual stop
// pauses this whole story; it is not an at_stop question or a host cut.
func (d Story) checkStates(s local.Store) error {
	stops := 0
	for stage, item := range d.Stages {
		if d.rules.stages[stage].ID == "" {
			return errors.New("unknown stage; use a stage from stages.yaml")
		}
		if err := d.checkStageDetails(s, stage, item); err != nil {
			return err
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
		if state.pending() {
			return errors.New("answer the local question with factory record answer-local before resuming")
		}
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
	if d.LocalCheckpoints != nil && d.nextStage() != stage {
		return errors.New("use the current stage from factory story local resume")
	}
	if d.Stages[stage].State == "" {
		d.Stages[stage] = StageState{State: "open", Since: now()}
	}
	return nil
}

// Pause and Resume change no row, approval or exit decision.
func Pause(s local.Store, story, stage, reason string) error {
	return change(s, story, func(d *Story) error {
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
		state := d.Stages[stage]
		if state.pending() {
			return errors.New("use factory record answer-local with the pending question before resuming")
		}
		if state.State != "stopped" {
			return errors.New("resume only the stage paused manually in this story")
		}
		state.State, state.Since, state.Reason = "open", now(), ""
		d.Stages[stage] = state
		return nil
	})
}

func (state StageState) pending() bool {
	n := len(state.LocalQuestions)
	return n > 0 && state.LocalQuestions[n-1].Answer == ""
}

func (d Story) localID(stage string, n int) string {
	return fmt.Sprintf("local:%s:%s:%d", d.Story, stage, n)
}

func (d Story) checkStageDetails(s local.Store, stage string, state StageState) error {
	if _, err := time.Parse(time.RFC3339Nano, state.Since); err != nil {
		return errors.New("expected a stage timestamp")
	}
	for i, q := range state.LocalQuestions {
		if d.Mode != "live" || q.ID != d.localID(stage, i+1) || !present(q.Text) || s.Check(q.Text) != nil {
			return errors.New("invalid local question or story mode")
		}
		if q.Answer == "" {
			if state.State != "stopped" || i+1 != len(state.LocalQuestions) {
				return errors.New("only the latest local question can hold a stage")
			}
		} else if !present(q.Answer) || s.Check(q.Answer) != nil {
			return errors.New("expected a nonblank local answer without secrets")
		}
	}
	return nil
}

// AskLocal binds one clarification to a manual pause, not an at_stop
// decision. No tool-authored questions row or authority is created.
func AskLocal(s local.Store, story, stage, text string) (string, error) {
	var id string
	err := change(s, story, func(d *Story) error {
		if d.Mode != "live" {
			return errors.New("local questions are unavailable in comparison and night modes")
		}
		if !present(text) || s.Check(text) != nil {
			return errors.New("supply a nonblank local question without secrets")
		}
		if err := d.enter(stage); err != nil {
			return err
		}
		state := d.Stages[stage]
		id = d.localID(stage, len(state.LocalQuestions)+1)
		state.LocalQuestions = append(state.LocalQuestions, LocalQuestion{ID: id, Text: text})
		state.State, state.Since, state.Reason = "stopped", now(), "local question: "+id
		d.Stages[stage] = state
		return nil
	})
	if err != nil && !errors.Is(err, ErrSaved) {
		return "", err
	}
	return id, err
}

// AnswerLocal records text once. It never resumes the stage or changes
// protected question rows, approved_plan_seq or project knowledge.
func AnswerLocal(s local.Store, story, stage, id, text string) error {
	return change(s, story, func(d *Story) error {
		state := d.Stages[stage]
		if !state.pending() || state.LocalQuestions[len(state.LocalQuestions)-1].ID != id {
			return errors.New("use the pending local question ID and its stage from factory record load")
		}
		if !present(text) || s.Check(text) != nil {
			return errors.New("supply a nonblank local answer without secrets")
		}
		state.LocalQuestions[len(state.LocalQuestions)-1].Answer = text
		return nil
	})
}

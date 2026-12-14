// card: C3-1, C4-1, A27

package runstage

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"

	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/record"
	"factory/tools/rows"
)

// Only the accepted prefix carries progress. The next stage, scoped inputs
// and report are derived, never trusted from an operator's packet.
type savedStory struct {
	storyBinding
	Goal               string        `json:"goal"`
	UntrustedKnowledge string        `json:"untrusted_knowledge"`
	KnowledgeGiven     []string      `json:"knowledge_given"`
	Steps              []stageOutput `json:"steps"`
	Pending            string        `json:"pending,omitempty"`
}

type savedView struct {
	storyRoute
	Path               string       `json:"path"`
	Story              string       `json:"story"`
	Goal               string       `json:"goal"`
	Status             string       `json:"status"`
	Stage              *rows.Stage  `json:"stage,omitempty"`
	Guidance           []string     `json:"guidance,omitempty"`
	Inputs             []record.Row `json:"inputs"`
	UntrustedKnowledge string       `json:"untrusted_knowledge,omitempty"`
	KnowledgeGiven     []string     `json:"knowledge_given"`
	Report             string       `json:"report,omitempty"`
	ReportSHA256       string       `json:"report_sha256,omitempty"`
	Delivery           string       `json:"delivery,omitempty"`
	Pending            string       `json:"pending,omitempty"`
}

// StartSaved pins the goal and the knowledge actually given to each stage.
func StartSaved(s local.Store, id, goal string, out io.Writer) error {
	if err := record.CheckAccess(s, id); err != nil {
		return err
	}
	if len(goal) > fixtureLimit || strings.TrimSpace(goal) == "" {
		return errors.New("provide a nonblank story goal within 1 MiB")
	}
	if err := s.Check(goal); err != nil {
		return err
	}
	return changeStory(s, id, out, func(q storySession) (savedStory, error) {
		if _, err := s.ReadBounded(q.path, 1); !errors.Is(err, fs.ErrNotExist) {
			return savedStory{}, errors.New("story already exists or is inaccessible; use factory story guide resume --story <id> or choose another ID")
		}
		context, ids, err := knowledge.ContextWithIDs(s)
		return savedStory{storyBinding: q.binding, Goal: goal, UntrustedKnowledge: context, KnowledgeGiven: ids, Steps: []stageOutput{}}, err
	})
}

// ResumeSaved reads one whole snapshot without taking a write lock or making directories.
func ResumeSaved(s local.Store, id string, out io.Writer) error {
	if err := record.CheckAccess(s, id); err != nil {
		return err
	}
	q, err := openStory(s, id)
	if err != nil {
		return err
	}
	d, err := q.read()
	if err != nil {
		return err
	}
	view, err := q.view(d)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(view)
}

// AdvanceSaved reads one packet before locking, then validates it against
// the fresh prefix. Waiting for operator input never holds another writer.
func AdvanceSaved(s local.Store, id string, in io.Reader, out io.Writer) error {
	if err := record.CheckAccess(s, id); err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(in, fixtureLimit+1))
	if err != nil || len(data) > fixtureLimit {
		return errors.New("cannot read the stage packet; retry with one JSON object within 1 MiB")
	}
	var step stageOutput
	if err := local.DecodeJSON(data, &step); err != nil {
		return errors.New("expected one stage packet with stage, rows, knowledge_given and any knowledge_outcome")
	}
	if err := s.Check(string(data)); err != nil {
		return err
	}
	return changeStory(s, id, out, func(q storySession) (savedStory, error) {
		d, err := q.read()
		if err != nil {
			return d, err
		}
		if len(d.Steps) == len(q.stages) {
			if _, err := q.view(d); err != nil {
				return d, err
			}
			return d, errors.New("story complete; use factory story guide resume --story <id> to read the report")
		}
		d.Steps = append(d.Steps, step)
		return d, nil
	})
}

func (q storySession) view(d savedStory) (savedView, error) {
	var v savedView
	n := len(d.Steps)
	if n > len(q.stages) {
		return v, errors.New("too many stages; restore the original guided record")
	}
	if err := d.check(q.store); err != nil {
		return v, err
	}
	sheet, _, err := drive(q.stages[:n], fixture{Steps: d.Steps}.performer())
	if err != nil {
		return v, err
	}
	v = savedView{storyRoute: d.storyRoute, Path: "guided", Story: d.Story, Goal: d.Goal, Inputs: []record.Row{}, KnowledgeGiven: []string{}}
	if d.Route == "story" {
		v.Path = "standard_pilot"
	}
	if d.Pending != "" {
		if d.Route != "story" || n >= len(q.stages) || q.stages[n].ID != d.Pending {
			return savedView{}, errors.New("invalid unsettled launch in saved story")
		}
		v.Status, v.Pending = "stopped", d.Pending
		return v, nil
	}
	if n == len(q.stages) {
		v.Report = fixtureReport(sheet.Read([]string{"delivery"}))
		if v.Report == "" {
			return v, errors.New("report needs one concrete local test report in delivery")
		}
		v.ReportSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(v.Report)))
		v.Status, v.Delivery = "complete", "local only; not delivered"
		return v, nil
	}
	stage := q.stages[n]
	v.Status, v.Stage, v.Inputs = "open", &stage, inputs(sheet, stage)
	v.UntrustedKnowledge, v.KnowledgeGiven = d.UntrustedKnowledge, d.KnowledgeGiven
	v.Guidance, err = guidance(q.store.Package, q.stages[:n+1], d.Route == "none")
	return v, err
}

// Check decoded fields as well as serialized input: a secret can span
// escaped characters, and a line-based rule needs the original line.
func (d savedStory) check(s local.Store) error {
	if len(d.Goal) > fixtureLimit || len(d.UntrustedKnowledge) > fixtureLimit {
		return errors.New("guided pilot needs a goal and knowledge snapshot within 1 MiB each; use references for large material")
	}
	if strings.TrimSpace(d.Goal) == "" || d.KnowledgeGiven == nil || d.UntrustedKnowledge == "" || d.Steps == nil {
		return errors.New("incomplete story; restore the original guided record")
	}
	values := []string{d.Goal, d.UntrustedKnowledge}
	values = append(values, d.KnowledgeGiven...)
	for _, step := range d.Steps {
		if !slices.Equal(step.KnowledgeGiven, d.KnowledgeGiven) {
			return errors.New("X7: copy the issued knowledge_given list in order and account for each entry")
		}
		for _, row := range step.Rows {
			values = append(values, row.Text, row.EmptyReason)
		}
		for _, outcome := range step.KnowledgeOutcome {
			values = append(values, outcome.Why, outcome.Question)
			values = append(values, outcome.Attempts...)
		}
	}
	for _, value := range values {
		if err := s.Check(value); err != nil {
			return err
		}
	}
	return nil
}

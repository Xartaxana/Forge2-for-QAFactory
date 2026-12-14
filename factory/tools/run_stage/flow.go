// card: C4-1, A27

// Package runstage moves one offline story through its trusted stage rows.
package runstage

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"

	"factory/tools/record"
	"factory/tools/rows"
)

type handoff struct {
	stage rows.Stage
	prior []record.Row
}

type stageOutput struct {
	Stage            string             `json:"stage"`
	Rows             []record.Entry     `json:"rows"`
	KnowledgeGiven   []string           `json:"knowledge_given"`
	KnowledgeOutcome []knowledgeOutcome `json:"knowledge_outcome"`
}

type knowledgeOutcome struct {
	ID       string   `json:"id"`
	Outcome  string   `json:"outcome"`
	Why      string   `json:"why"`
	Question string   `json:"question,omitempty"`
	Attempts []string `json:"attempts,omitempty"`
}

type stepReceipt struct {
	Stage     string `json:"stage"`
	ReadRows  int    `json:"read_rows"`
	WroteRows int    `json:"wrote_rows"`
}

type receipt struct {
	Status              string        `json:"status"`
	Mode                string        `json:"mode"`
	Steps               []stepReceipt `json:"steps"`
	FixtureReportSHA256 string        `json:"fixture_report_sha256"`
}

func walk(stages []rows.Stage, perform func(handoff) (stageOutput, error)) (receipt, error) {
	result := receipt{Mode: "offline fixture", Status: "unmeasured: no host launch"}
	sheet, steps, err := drive(stages, perform)
	if err != nil {
		return receipt{}, err
	}
	result.Steps = steps
	report := fixtureReport(sheet.Read([]string{"delivery"}))
	if report == "" {
		return receipt{}, errors.New("story stopped: report must supply one concrete fixture report")
	}
	result.FixtureReportSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(report)))
	return result, nil
}

func fixtureReport(delivery []record.Row) string {
	var report string
	for _, row := range delivery {
		if row.Stage != "report" {
			continue
		}
		if report != "" || strings.TrimSpace(row.Text) == "" {
			return ""
		}
		report = row.Text
	}
	return report
}

func drive(stages []rows.Stage, perform func(handoff) (stageOutput, error)) (*record.Record, []stepReceipt, error) {
	sheet := new(record.Record)
	steps := make([]stepReceipt, 0, len(stages))
	for _, stage := range stages {
		step, err := move(sheet, stage, perform)
		if err != nil {
			return nil, nil, fmt.Errorf("story stopped at %s: %w", stage.ID, err)
		}
		steps = append(steps, step)
	}
	return sheet, steps, nil
}

func move(sheet *record.Record, stage rows.Stage, perform func(handoff) (stageOutput, error)) (stepReceipt, error) {
	prior := inputs(sheet, stage)
	out, err := perform(handoff{stage, prior})
	if err != nil {
		return stepReceipt{}, err
	}
	if out.Stage != stage.ID {
		return stepReceipt{}, errors.New("fixture output does not match the current stage")
	}
	if err := leaves(stage, out.Rows); err != nil {
		return stepReceipt{}, err
	}
	if err := exitsKnowledge(out); err != nil {
		return stepReceipt{}, err
	}
	if err := sheet.Commit(stage.ID, out.Rows); err != nil {
		return stepReceipt{}, err
	}
	return stepReceipt{stage.ID, len(prior), len(out.Rows)}, nil
}

func inputs(sheet *record.Record, stage rows.Stage) []record.Row {
	if slices.Equal(stage.Reads, []string{"*"}) {
		return sheet.Read(nil)
	}
	return sheet.Read(append([]string{}, stage.Reads...))
}

func leaves(stage rows.Stage, entries []record.Entry) error {
	found := map[string]bool{}
	for _, e := range entries {
		if !slices.Contains(stage.Required, e.Section) && !slices.Contains(stage.Optional, e.Section) {
			return errors.New("fixture row is outside the stage's leaves")
		}
		found[e.Section] = true
	}
	for _, section := range stage.Required {
		if !found[section] {
			return fmt.Errorf("X1 needs section %s or an explicit empty reason", section)
		}
	}
	return nil
}

func exitsKnowledge(out stageOutput) error {
	if out.KnowledgeGiven == nil {
		return errors.New("X7 knowledge_given is unknown; use an explicit list")
	}
	owed := map[string]bool{}
	for _, id := range out.KnowledgeGiven {
		if strings.TrimSpace(id) == "" || owed[id] {
			return errors.New("X7 needs distinct, nonempty knowledge identifiers")
		}
		owed[id] = true
	}
	for _, entry := range out.KnowledgeOutcome {
		if !owed[entry.ID] || !explained(entry) {
			return errors.New("X7 refuses an unexpected or unexplained knowledge outcome")
		}
		delete(owed, entry.ID)
	}
	if len(owed) > 0 {
		return errors.New("X7 needs an outcome for each knowledge entry given")
	}
	return nil
}

func explained(entry knowledgeOutcome) bool {
	switch entry.Outcome {
	case "done":
		return true
	case "not_applicable":
		return strings.TrimSpace(entry.Why) != ""
	case "unavailable":
		return len(entry.Attempts) > 0 && !slices.ContainsFunc(entry.Attempts, func(s string) bool { return strings.TrimSpace(s) == "" })
	case "asked":
		return strings.TrimSpace(entry.Question) != ""
	}
	return false
}

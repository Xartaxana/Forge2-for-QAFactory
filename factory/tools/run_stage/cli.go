// card: C2-1, C4-1, A27

package runstage

import (
	"encoding/json"
	"errors"
	"io"
	"slices"

	"factory/tools/local"
	"factory/tools/rows"
)

const reportCondition = "report needs one concrete fixture report in delivery"

// Run provides a plan and an in-memory replay from a synthetic fixture only.
// It never uses project data, executes commands, or launches a host.
func Run(root string, args []string, in io.Reader, out io.Writer) error {
	switch {
	case len(args) == 3 && args[0] == "plan" && args[1] == "--stage":
		return previewStage(root, args[2], out)
	case slices.Equal(args, []string{"plan"}):
		return printPlan(root, out)
	case slices.Equal(args, []string{"replay"}):
		return replay(root, in, out)
	case slices.Equal(args, []string{"next"}):
		return next(root, in, out)
	default:
		return errors.New("usage: factory story plan [--stage <id>] | next < prefix.json | replay < fixture.json")
	}
}

// previewStage never passes the static rows to a mover or evaluates a gate.
func previewStage(root, id string, out io.Writer) error {
	stages, err := rows.Preview(root)
	if err != nil {
		return err
	}
	for i, stage := range stages {
		if stage.ID != id {
			continue
		}
		lines, err := guidance(root, stages[:i+1], true)
		if err != nil {
			return err
		}
		value := struct {
			Mode     string     `json:"mode"`
			Stage    rows.Stage `json:"stage"`
			Guidance []string   `json:"guidance"`
		}{"preview only: no host launch or gate evaluation", stage, lines}
		return json.NewEncoder(out).Encode(value)
	}
	return errors.New("unknown story stage; see factory story plan for stage IDs")
}

func printPlan(root string, out io.Writer) error {
	stages, err := rows.Load(root)
	if err != nil {
		return err
	}
	plan := struct {
		Mode            string       `json:"mode"`
		Stages          []rows.Stage `json:"stages"`
		FinishCondition string       `json:"finish_condition"`
	}{"preview only: no host launch", stages, reportCondition}
	return json.NewEncoder(out).Encode(plan)
}

type fixture struct {
	Kind  string        `json:"kind"`
	Steps []stageOutput `json:"steps"`
}

const fixtureLimit = 1 << 20

func readFixture(in io.Reader) (fixture, error) {
	var f fixture
	b, err := io.ReadAll(io.LimitReader(in, fixtureLimit+1))
	if err != nil || len(b) > fixtureLimit {
		return f, errors.New("could not read synthetic story fixture within 1 MiB")
	}
	if err := local.DecodeJSON(b, &f); err != nil || f.Kind != "synthetic" || f.Steps == nil {
		return f, errors.New("expected a synthetic story fixture")
	}
	return f, nil
}

func replay(root string, in io.Reader, out io.Writer) error {
	stages, err := rows.Load(root)
	if err != nil {
		return err
	}
	f, err := readFixture(in)
	if err != nil {
		return err
	}
	if len(f.Steps) != len(stages) {
		return errors.New("fixture must have one output per stage")
	}
	result, err := walk(stages, f.performer())
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(result)
}

func (f fixture) performer() func(handoff) (stageOutput, error) {
	n := 0
	return func(handoff) (stageOutput, error) {
		value := f.Steps[n]
		n++
		return value, nil
	}
}

func next(root string, in io.Reader, out io.Writer) error {
	stages, err := rows.Load(root)
	if err != nil {
		return err
	}
	f, err := readFixture(in)
	if err != nil {
		return err
	}
	if len(f.Steps) >= len(stages) {
		return errors.New("next needs an incomplete synthetic fixture; use replay on a complete fixture")
	}
	sheet, _, err := drive(stages[:len(f.Steps)], f.performer())
	if err != nil {
		return err
	}
	stage := stages[len(f.Steps)]
	refs := make([]rowRef, 0)
	for _, row := range inputs(sheet, stage) {
		refs = append(refs, rowRef{row.Stage, row.Seq, row.Section})
	}
	value := nextStage{Mode: "offline fixture", Stage: stage, Inputs: refs}
	if stage.ID == "report" {
		value.FinishCondition = reportCondition
	}
	return json.NewEncoder(out).Encode(value)
}

type nextStage struct {
	Mode            string     `json:"mode"`
	Stage           rows.Stage `json:"stage"`
	Inputs          []rowRef   `json:"inputs"`
	FinishCondition string     `json:"finish_condition,omitempty"`
}

type rowRef struct {
	Stage   string `json:"stage"`
	Seq     int    `json:"seq"`
	Section string `json:"section"`
}

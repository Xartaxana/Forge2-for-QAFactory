// card: C4-1, C3-3

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"factory/tools/context"
	exitcheck "factory/tools/exit_check"
	"factory/tools/local"
	"factory/tools/record"
)

const localStoryUsage = "usage: factory story start --story <id> --route none [--follows story] --mode live | resume --story <id> | context --story <id> [--stage <expected>] | advance --story <id> --stage <stage> < rows.json"

func storyLocal(s local.Store, args []string, out io.Writer) error {
	if len(args) < 3 || args[1] != "--story" || args[2] == "" {
		return errors.New(localStoryUsage)
	}
	action, id := args[0], args[2]
	var progress struct {
		record.LocalProgress
		Diagnostics []exitcheck.Diagnostic `json:"diagnostics,omitempty"`
	}
	var err error
	switch {
	case action == "start":
		return startStory(s, id, args[3:], out)
	case action == "resume" && len(args) == 3:
		progress.LocalProgress, err = record.ResumeLocal(s, id)
	case action == "context":
		return localContext(s, id, args[3:], out)
	case action == "advance" && len(args) == 5 && args[3] == "--stage":
		var rows []record.Draft
		if rows, err = readDrafts(s, os.Stdin); err == nil {
			progress.LocalProgress, err = record.AdvanceLocal(s, id, args[4], rows, localExit(s.Package, &progress.Diagnostics))
		}
	default:
		return errors.New(localStoryUsage)
	}
	if err != nil {
		return err
	}
	return printProgress(out, progress)
}

func printProgress(out io.Writer, progress any) error {
	if err := json.NewEncoder(out).Encode(progress); err != nil {
		return errors.New("use factory story resume to inspect progress before retrying")
	}
	return nil
}

func startStory(s local.Store, id string, args []string, out io.Writer) error {
	switch {
	case slices.Equal(args, []string{"--route", "none", "--mode", "live"}):
		// A voluntary task record carries no route or checkpoints.
		return record.Init(s, id, "none", "", "live")
	case slices.Equal(args, []string{"--route", "none", "--follows", "story", "--mode", "live"}):
		p, err := record.StartLocal(s, id)
		if err != nil {
			return err
		}
		return printProgress(out, p)
	case len(args) >= 2 && args[0] == "--route" && args[1] == "story":
		return errHostUnavailable
	default:
		return errors.New(localStoryUsage)
	}
}

func localContext(s local.Store, id string, args []string, out io.Writer) error {
	if len(args) == 0 {
		return context.LocalStage(s, id, "", out)
	}
	if len(args) != 2 || args[0] != "--stage" || args[1] == "" {
		return errors.New(localStoryUsage)
	}
	return context.LocalStage(s, id, args[1], out)
}

// A local checkpoint is not a gate exit. No flag, row or operator claim
// can pass X7; every other unknown stops this command.
func localExit(pkg string, diagnostics *[]exitcheck.Diagnostic) func(record.Story, string) error {
	return func(d record.Story, stage string) error {
		r := exitcheck.Check(pkg, stage, d, nil)
		if len(r.Debts) != 0 {
			return localRefusal(r)
		}
		if r.ExitCode() != 3 || len(r.Unknowns) != 1 || r.Unknowns[0].Rule != "X7" {
			return fmt.Errorf("cannot evaluate local checkpoint %s; check the approved package and story", stage)
		}
		// The full prefix is checked. A report can repeat findings from tests.
		for _, note := range r.Diagnostics {
			if note.Stage == stage {
				*diagnostics = append(*diagnostics, note)
			}
		}
		return nil
	}
}

// A rejected batch cannot be inspected later with exit_check.
func localRefusal(r exitcheck.Result) error {
	lines := make([]string, 0, len(r.Debts)+len(r.Diagnostics))
	for _, debt := range r.Debts {
		door := strings.Join(debt.Doors, " ")
		lines = append(lines, strings.TrimSpace(debt.Rule+" "+debt.Row+": "+debt.What+" "+door))
	}
	for _, note := range r.Diagnostics {
		lines = append(lines, "advisory "+note.Rule+" "+note.Row+": "+note.What)
	}
	return errors.New(strings.Join(lines, "; "))
}

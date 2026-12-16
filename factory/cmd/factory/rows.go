// card: C3-2

package main

import (
	"fmt"
	"io"
	"slices"

	"factory/tools/local"
	"factory/tools/rows"
)

const rowsUsage = "rows walk [--pilot]"

// rowsArgs is the one parse of the arguments, shared by the gate and the run: walk, or walk --pilot.
func rowsArgs(args []string) (pilot, ok bool) {
	if slices.Equal(args, []string{"walk"}) {
		return false, true
	}
	return true, slices.Equal(args, []string{"walk", "--pilot"})
}

// checkRowsArgs is the arguments' own parser, run before any package is read.
func checkRowsArgs(args []string) error {
	if _, ok := rowsArgs(args); !ok {
		return local.Usage("expected walk or walk --pilot", rowsUsage)
	}
	return nil
}

// Walk validates the installed package only. Pilot CI requires all built
// checks to pass without making the missing full W1 checks look green.
func checkRows(root string, args []string, out io.Writer) int {
	result, err := rows.Walk(root)
	pilot, _ := rowsArgs(args)
	return renderWalk(result, err, pilot, out)
}

func renderWalk(result rows.WalkResult, walkErr error, pilot bool, out io.Writer) int {
	if err := printWalk(out, "W1 finding", result.Findings); err != nil {
		return report(err, nil)
	}
	if err := printWalk(out, "W1 not built", result.NotBuilt); err != nil {
		return report(err, nil)
	}
	if walkErr != nil {
		return report(walkErr, nil)
	}
	if len(result.Findings) != 0 {
		return 1
	}
	if len(result.NotBuilt) != 0 && !pilot {
		return 3
	}
	line := "W1: passed"
	if len(result.NotBuilt) != 0 {
		line = "W1 pilot: shipped checks passed; full W1 is not built"
	}
	_, err := fmt.Fprintln(out, line)
	return report(err, nil)
}

func printWalk(out io.Writer, label string, items []string) error {
	for _, item := range items {
		if _, err := fmt.Fprintf(out, "%s: %s\n", label, item); err != nil {
			return err
		}
	}
	return nil
}

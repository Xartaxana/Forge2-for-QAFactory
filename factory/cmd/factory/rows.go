// card: C3-2

package main

import (
	"fmt"
	"io"
	"slices"

	"factory/tools/rows"
)

// Walk validates the installed package only. Pilot CI requires all built
// checks to pass without making the missing full W1 checks look green.
func checkRows(root string, args []string, out io.Writer) int {
	pilot := slices.Equal(args, []string{"walk", "--pilot"})
	if !pilot && !slices.Equal(args, []string{"walk"}) {
		return usage(out)
	}
	result, err := rows.Walk(root)
	return renderWalk(result, err, pilot, out)
}

func renderWalk(result rows.WalkResult, walkErr error, pilot bool, out io.Writer) int {
	if err := printWalk(out, "W1 finding", result.Findings); err != nil {
		return report(out, err, nil)
	}
	if err := printWalk(out, "W1 not built", result.NotBuilt); err != nil {
		return report(out, err, nil)
	}
	if walkErr != nil {
		return report(out, walkErr, nil)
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
	return report(out, err, nil)
}

func printWalk(out io.Writer, label string, items []string) error {
	for _, item := range items {
		if _, err := fmt.Fprintf(out, "%s: %s\n", label, item); err != nil {
			return err
		}
	}
	return nil
}

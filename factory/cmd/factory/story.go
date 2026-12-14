// card: C4-1, A27

package main

import (
	"errors"
	"io"
	"os"

	"factory/tools/local"
	runstage "factory/tools/run_stage"
)

// Only the typed operator path writes a story. A failed hosted launch
// cannot switch a comparison to a live agent or create any record.
func story(root string, args []string, out io.Writer) int {
	if local.InLaunch() {
		return report(out, errLaunched, nil)
	}
	if len(args) > 0 {
		switch args[0] {
		case "start", "resume", "context", "advance":
			return operatorProject(storyLocal)(root, args, out)
		case "next":
			if len(args) > 1 {
				return report(out, errHostUnavailable, nil)
			}
		}
	}
	return report(out, runstage.Run(root, args, os.Stdin, out), nil)
}

var errHostUnavailable = errors.New("no_move: host_launch; a verified host is unavailable")

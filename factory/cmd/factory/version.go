// card: C1-8

package main

import (
	"fmt"
	"io"
)

// Set by factory_build.py through -ldflags -X.
var source = "unknown"

func versionLine() string { return "factory source " + source }

func version(_ string, args []string, out io.Writer) int {
	if len(args) != 0 {
		return usage(out)
	}
	if _, err := fmt.Fprintln(out, versionLine()); err != nil {
		return 1
	}
	return 0
}

// card: C1-8

package main

import (
	"fmt"
	"io"
)

// Set by factory_build.py through -ldflags -X.
var source = "unknown"

func version(_ string, args []string, out io.Writer) int {
	if len(args) != 0 {
		return usage(out)
	}
	fmt.Fprintln(out, "factory source", source)
	return 0
}

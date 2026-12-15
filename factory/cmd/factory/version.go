// card: C1-8

package main

import (
	"fmt"
	"io"

	"factory/tools/local"
)

// Set by factory_build.py through -ldflags -X.
var source = "unknown"

func versionLine() string { return "factory source " + source }

func checkVersion(args []string) error {
	if len(args) != 0 {
		return local.Usage("version takes no arguments", "version")
	}
	return nil
}

func version(_ string, _ []string, out io.Writer) int {
	if _, err := fmt.Fprintln(out, versionLine()); err != nil {
		return 1
	}
	return 0
}

// card: C3-3, C4-1

package main

import (
	"io"

	"factory/tools/free"
	"factory/tools/local"
)

const exitSyntax = "exit check --task <id>"

// checkExitArgs is the arguments' own parser, run before any project opens.
func checkExitArgs(args []string) error {
	_, _, err := parseAction("exit", exitSyntax, args)
	return err
}

func exitCommand(s local.Store, args []string, out io.Writer) error {
	_, got, err := parseAction("exit", exitSyntax, args)
	if err != nil {
		return err
	}
	return free.ExitCheck(s, got["task"], out)
}

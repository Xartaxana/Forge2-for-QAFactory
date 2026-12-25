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
	_, err := parseExit(args)
	return err
}

func parseExit(args []string) (task string, err error) {
	_, got, err := parseAction("exit", exitSyntax, args)
	if err != nil {
		return "", err
	}
	return got["task"], needFlags(exitSyntax, got, "task")
}

func exitCommand(s local.Store, args []string, out io.Writer) error {
	task, err := parseExit(args)
	if err != nil {
		return err
	}
	return free.ExitCheck(s, task, out)
}

// card: C1-8, C3-2, C4-14

// Command factory runs the tools shipped with the QA factory.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"factory/tools/collect"
	"factory/tools/dashboard"
	"factory/tools/free"
	hostadapter "factory/tools/host_adapter"
	"factory/tools/install"
	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/paths"
)

// stderr takes every refusal and usage line: stdout carries command output
// only, because callers parse it (g4 finding 12, RULES Contracts).
var stderr io.Writer = os.Stderr

type command struct {
	name  string
	usage string
	run   func(string, []string, io.Writer) int
	check func([]string) error // the tool's own parser of the arguments; never nil, runs before any project opens
}

func commands() []command {
	return []command{
		{"version", "version", version, checkVersion},
		{"install", install.Usage, installPackage, install.CheckArgs},
		{"host_adapter", hostadapter.Usage, adapter, hostadapter.CheckArgs},
		{"knowledge", knowledge.Usage, project(knowledge.Run, false), knowledge.CheckArgs},
		{"journal", journal.Usage, project(journal.Run, true), journal.CheckArgs},
		{"record", recordSyntax, operatorProject(recordCommand), checkRecordArgs},
		{"exit_check", exitSyntax, checkExit, checkExitArgs},
		{"collect", collect.Usage, project(collect.Run, true), collect.CheckArgs},
		{"free", free.Usage, launchedFree(free.Run), free.CheckArgs},
		{"dashboard", dashboard.Usage, operatorProject(dashboard.Run), dashboard.CheckArgs},
	}
}

// usage prints the table of commands: an empty or unknown first word.
func usage() int {
	for _, c := range commands() {
		if _, err := fmt.Fprintln(stderr, "usage: factory", c.usage); err != nil {
			break
		}
	}
	return 2
}

func run(root string, args []string, out io.Writer) int {
	for _, c := range commands() {
		if len(args) > 0 && args[0] == c.name {
			if err := c.check(args[1:]); err != nil {
				return report(err, nil)
			}
			return c.run(root, args[1:], out)
		}
	}
	return usage()
}

// Installed tools read their own package even when called from another project.
// Development builds (go run) run from the module directory.
func packageRoot(executable string) string {
	bin := filepath.Dir(filepath.Dir(executable))
	if filepath.Base(bin) == "bin" {
		return filepath.Dir(bin)
	}
	return "."
}

func main() {
	dashboard.Start = dashboard.StartEnd // only the executable starts the end build; tests of run() start none
	exe, err := os.Executable()
	if err == nil {
		exe, err = paths.Canon(exe)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(run(packageRoot(exe), os.Args[1:], os.Stdout))
}

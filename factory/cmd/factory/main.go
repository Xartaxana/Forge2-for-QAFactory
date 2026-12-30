// card: C1-8, C3-2, C4-14

// Command factory runs the tools shipped with the QA factory.
package main

import (
	"errors"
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
	"factory/tools/stop"
)

// stderr takes every refusal and usage line: stdout carries command output
// only, because callers parse it (g4 finding 12, RULES Contracts).
var stderr io.Writer = os.Stderr

// dashboard imports collect, so the program hands collect the counter of requests; in an init, so run() holds it too.
func init() { collect.Requests = dashboard.Requests }

type command struct {
	name  string
	usage string
	run   func(string, []string, io.Writer) int
	check func([]string) error // the tool's own parser of the arguments; never nil, runs before any project opens

	whileStopped func([]string) bool // says these arguments run while the stop flag stands; nil: refused
}

func always([]string) bool { return true }

func commands() []command {
	return []command{
		{name: "version", usage: "version", run: version, check: checkVersion, whileStopped: always},
		{name: "install", usage: install.Usage, run: installPackage, check: install.CheckArgs, whileStopped: always},
		{name: "host_adapter", usage: hostadapter.Usage, run: adapter, check: hostadapter.CheckArgs},
		{name: "knowledge", usage: knowledge.Usage, run: project(knowledge.Run, false), check: knowledge.CheckArgs},
		{name: "journal", usage: journal.Usage, run: project(journal.Run, true), check: journal.CheckArgs, whileStopped: journal.ReadOnly},
		{name: "collect", usage: collect.Usage, run: project(collect.Run, true), check: collect.CheckArgs},
		{name: "free", usage: free.Usage, run: project(free.Run, true), check: free.CheckArgs, whileStopped: free.ReadOnly},
		{name: "record", usage: recordUsage, run: project(runRecord, false), check: checkRecord, whileStopped: recordReadOnly},
		{name: "dashboard", usage: dashboard.Usage, run: project(dashboard.Run, false), check: dashboard.CheckArgs},
		{name: "stop", usage: stop.Usage, run: stopFactory, check: stop.CheckArgs, whileStopped: always},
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
			if err := refusedByStop(c, args[1:]); err != nil {
				return report(err, nil)
			}
			return c.run(root, args[1:], out)
		}
	}
	return usage()
}

// refusedByStop is the one look at the stop flag (L-589NRG). Outside a project the error of Find is the refusal, the one the command itself would give.
func refusedByStop(c command, args []string) error {
	if c.whileStopped != nil && c.whileStopped(args) {
		return nil
	}
	root, err := paths.Find(".")
	if err != nil {
		return err
	}
	if line, stands := stop.Standing(root.Work); stands {
		return errors.New(line)
	}
	return nil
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

// card: C1-8, C3-2, C4-14

// Command factory runs the tools shipped with the QA factory.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"factory/tools/collect"
	"factory/tools/context"
	hostadapter "factory/tools/host_adapter"
	"factory/tools/install"
	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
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

const pagesUsage = "pages_check [--write-how-checked]"

func commands() []command {
	return []command{
		{"version", "version", version, checkVersion},
		{"pages_check", pagesUsage, checkPages, checkPagesArgs},
		{"rows", rowsUsage, checkRows, checkRowsArgs},
		{"install", install.Usage, installPackage, install.CheckArgs},
		{"host_adapter", hostadapter.Usage, adapter, hostadapter.CheckArgs},
		{"context", context.Usage, project(context.Run, true), checkContextArgs},
		{"knowledge", knowledge.Usage, project(knowledge.Run, false), knowledge.CheckArgs},
		{"journal", journal.Usage, project(journal.Run, true), journal.CheckArgs},
		{"record", recordSyntax, operatorProject(recordCommand), checkRecordArgs},
		{"exit_check", exitSyntax, checkExit, checkExitArgs},
		{"collect", collect.Usage, project(collect.Run, true), checkCollectArgs},
	}
}

// checkContextArgs runs context's own gate before any project opens.
func checkContextArgs(args []string) error {
	if !context.ValidArgs(args) {
		return local.Usage("name --free, alone or with --story <ticket> or --request <id>", context.Usage)
	}
	return nil
}

// checkCollectArgs runs collect's own gate before any project opens (g4 finding 12): one parser, in collect.
func checkCollectArgs(args []string) error {
	if !collect.ValidArgs(args) {
		return local.Usage("choose words or path, path alone or with --story <ticket>", collect.Usage)
	}
	return nil
}

// pagesArgs is the one parse of pages_check's arguments, shared by its gate and its run.
func pagesArgs(args []string) (write, ok bool) {
	if len(args) == 0 {
		return false, true
	}
	return true, slices.Equal(args, []string{"--write-how-checked"})
}

func checkPagesArgs(args []string) error {
	if _, ok := pagesArgs(args); !ok {
		return local.Usage("expected no arguments or --write-how-checked", pagesUsage)
	}
	return nil
}

func checkPages(root string, args []string, out io.Writer) int {
	write, _ := pagesArgs(args)
	return pagescheck.Run(root, write, out, stderr)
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
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(run(packageRoot(exe), os.Args[1:], os.Stdout))
}

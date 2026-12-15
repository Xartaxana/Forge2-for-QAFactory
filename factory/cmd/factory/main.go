// card: C1-8

// Command factory runs the tools shipped with the QA factory.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"factory/tools/journal"
	"factory/tools/knowledge"
	pagescheck "factory/tools/pages_check"
)

type command struct {
	name  string
	usage string
	run   func(string, []string, io.Writer) int
	ok    func([]string) bool // arguments fit the command's shape; checked before any project is opened
}

func commands() []command {
	return []command{
		{"version", "version", version, nil},
		{"pages_check", "pages_check [--write-how-checked]", checkPages, nil},
		{"install", "install --digest | --project <folder> --trust-sha256 <approved digest> [--after-cut]", installPackage, flagFirst},
		{"host_adapter", "host_adapter list | probe --profile <id> | probe_state | register --print", adapter, words(map[string]int{"list": 0, "probe": 2, "probe_state": 0, "register": -1})},
		{"knowledge", "knowledge add | get | set | stale | list | applicable", project(knowledge.Run, false), words(map[string]int{"add": -1, "get": -1, "set": -1, "stale": -1, "list": 1, "applicable": 0})},
		{"journal", "journal tickets | refile --request <id> --to <ticket>", project(journal.Run, true), words(map[string]int{"tickets": -1, "refile": -1})},
	}
}

func checkPages(root string, args []string, out io.Writer) int {
	write := slices.Equal(args, []string{"--write-how-checked"})
	if !write && len(args) != 0 {
		return usage(out)
	}
	return pagescheck.Run(root, write, out)
}

func usage(out io.Writer) int {
	for _, c := range commands() {
		if _, err := fmt.Fprintln(out, "usage: factory", c.usage); err != nil {
			return 2
		}
	}
	return 2
}

func run(root string, args []string, out io.Writer) int {
	for _, c := range commands() {
		if len(args) > 0 && args[0] == c.name {
			if c.ok != nil && !c.ok(args[1:]) {
				return usageOf(c)
			}
			return c.run(root, args[1:], out)
		}
	}
	return usage(out)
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

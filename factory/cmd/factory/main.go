// card: C1-8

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
	"factory/tools/dashboard"
	docsbuild "factory/tools/docs_build"
	"factory/tools/journal"
	"factory/tools/knowledge"
	pagescheck "factory/tools/pages_check"
	runfixture "factory/tools/run_fixture"
)

type command struct {
	name  string
	usage string
	run   func(string, []string, io.Writer) int
}

func commands() []command {
	return []command{
		{"version", "version", version},
		{"pages_check", "pages_check [--write-how-checked]", checkPages},
		{"rows", "rows walk [--pilot]", checkRows},
		{"install", "install --digest | --project <folder> --trust-sha256 <approved digest> [--after-cut]", installPackage},
		{"host_adapter", "host_adapter list | probe --profile <id> | probe_state | register --print", adapter},
		{"context", "context --free [--story <ticket> | --request <id>]", freeContext},
		{"knowledge", "knowledge add | get | set | stale | list | applicable", project(knowledge.Run, false)},
		{"journal", "journal tickets | refile --request <id> --to <ticket>", project(journal.Run, true)},
		{"record", recordSyntax, operatorProject(recordCommand)},
		{"grounding", groundingUsage, checkGrounding},
		{"case_ids", caseIDUsage, checkCaseIDs},
		{"exit_check", "exit_check --story <id> --stage <stage> --when exit", checkExit},
		{"docs_build", docsbuild.Usage, operatorProject(docsbuild.Run)},
		{"collect", "collect path | words", project(collect.Run, true)},
		{"dashboard", dashboard.Usage, runDashboard},
		{"run_fixture", runfixture.Usage, operatorProject(runfixture.Run)},
		{"story", "story start|next|resume | plan [--stage <id>] | next < prefix.json | replay < fixture.json | guide start|resume|advance | local start|resume|context|advance", story},
	}
}

func runDashboard(root string, args []string, out io.Writer) int {
	if err := dashboard.CheckOperator(); err != nil {
		return report(out, err, nil)
	}
	return project(dashboard.Run, false)(root, args, out)
}

func checkPages(root string, args []string, out io.Writer) int {
	write := slices.Equal(args, []string{"--write-how-checked"})
	if !write && len(args) != 0 {
		return usage(out)
	}
	return pagescheck.Run(root, write, out)
}

func freeContext(root string, args []string, out io.Writer) int {
	if !context.ValidArgs(args) {
		return usage(out)
	}
	return project(context.Run, true)(root, args, out)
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

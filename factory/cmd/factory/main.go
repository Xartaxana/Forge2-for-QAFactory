// card: C1-8

// Command factory runs the tools shipped with the QA factory.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"factory/tools/context"
	pagescheck "factory/tools/pages_check"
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
		{"context", "context --free", freeContext},
	}
}

func checkPages(root string, args []string, out io.Writer) int {
	write := slices.Equal(args, []string{"--write-how-checked"})
	if !write && len(args) != 0 {
		return usage(out)
	}
	return pagescheck.Run(root, write, out)
}

func freeContext(root string, args []string, out io.Writer) int {
	if !slices.Equal(args, []string{"--free"}) {
		return usage(out)
	}
	if err := context.Free(root, out); err != nil {
		if _, writeErr := fmt.Fprintln(out, "Cannot load free context:", err); writeErr != nil {
			fmt.Fprintln(os.Stderr, "Cannot report context error:", writeErr)
		}
		return 1
	}
	return 0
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

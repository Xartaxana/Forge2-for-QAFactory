// card: C3-2, C4-14

package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// stderr takes usage errors: stdout carries command output only (g4 finding 12).
var stderr io.Writer = os.Stderr

// words accepts a first word from the table with at most that many words after
// it (-1: any number). Options stay with each tool's own parser; this only
// keeps a bad word from reaching approvedStore, whose "no root" hid the usage.
func words(table map[string]int) func([]string) bool {
	return func(args []string) bool {
		if len(args) == 0 {
			return false
		}
		most, known := table[args[0]]
		return known && (most < 0 || len(args)-1 <= most)
	}
}

// flagFirst: install takes only flags, and its parser rejects the rest.
func flagFirst(args []string) bool {
	return len(args) > 0 && strings.HasPrefix(args[0], "-")
}

func usageOf(c command) int {
	if _, err := fmt.Fprintln(stderr, "usage: factory", c.usage); err != nil {
		fmt.Fprintln(os.Stderr, "Cannot report usage:", err)
	}
	return 2
}

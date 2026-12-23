// card: C3-2, A47

package rows

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

// Assignment is the package's brief. A blank Stage means the row explicitly
// declared a null stage, and can be used as the kind's fallback.
// Lines are the free row's printed instructions (A47): closed text lives in data.
type Assignment struct {
	Kind, Stage, Text string
	Lines             []string
}

type assignmentRow struct {
	Kind      string          `json:"kind"`
	Stage     json.RawMessage `json:"stage"`
	Text      string          `json:"text"`
	DefaultOf string          `json:"default_of,omitempty"`

	Lines []string `json:"lines,omitempty"`
}

// ReadAssignments is shared by the entry context and the build-time walk.
func ReadAssignments(root string) (result []Assignment, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("assignments.yaml (C3-2): %w", err)
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	entries, err := table[assignmentRow](r, "assignments")
	if err != nil {
		return nil, err
	}
	return compileAssignments(entries)
}

// Q2, B-2: the free row's lines are read by these names, never by a bare index.
const (
	FreeLineNoFlow    = 0
	FreeLineRefile    = 1
	FreeLineUntrusted = 2
)

func compileAssignments(entries []assignmentRow) ([]Assignment, error) {
	result := make([]Assignment, 0, len(entries))
	used := map[[2]string]bool{}
	for i, row := range entries {
		a, ok := validatedAssignment(row)
		key := [2]string{a.Kind, a.Stage}
		if !ok || used[key] {
			return nil, fmt.Errorf("assignments.yaml (C3-2): row %d has a bad kind, stage or text, lines on a staged row, a blank or multi-line instruction, or repeats kind/stage", i+1)
		}
		used[key] = true
		result = append(result, a)
	}
	return result, nil
}

func validatedAssignment(row assignmentRow) (Assignment, bool) {
	a := Assignment{Kind: row.Kind, Text: row.Text, Lines: row.Lines}
	if !identifier.MatchString(a.Kind) || strings.TrimSpace(a.Text) == "" {
		return a, false
	}
	if slices.ContainsFunc(a.Lines, func(l string) bool { return strings.TrimSpace(l) == "" || strings.ContainsAny(l, "\r\n") }) {
		return a, false
	}
	if string(row.Stage) == "null" {
		return a, true
	}
	err := json.Unmarshal(row.Stage, &a.Stage)
	// lines belong on a kind-wide row only: FindAssignment never reads them from a staged row (N1).
	return a, err == nil && identifier.MatchString(a.Stage) && len(a.Lines) == 0
}

// FindAssignment uses the exact stage before the kind-wide fallback.
func FindAssignment(items []Assignment, kind, stage string) (Assignment, bool) {
	var fallback Assignment
	for _, a := range items {
		if a.Kind != kind {
			continue
		}
		if a.Stage == stage {
			return a, true
		}
		if a.Stage == "" {
			fallback = a
		}
	}
	return fallback, fallback.Kind != ""
}

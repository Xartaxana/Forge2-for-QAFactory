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
// declared a null stage, and can be used as the kind's fallback. LaunchAt
// lists the stages a null-stage row also admits as launches ("*" is expanded
// to the stages.yaml ids on reading, so it never admits a free stage).
// HostUnproven and Lines are the free row's printed instructions (A47): closed text lives in data.
type Assignment struct {
	Kind, Stage, Text string
	LaunchAt          []string
	HostUnproven      string
	Lines             []string
}

type assignmentRow struct {
	Kind      string          `json:"kind"`
	Stage     json.RawMessage `json:"stage"`
	Text      string          `json:"text"`
	LaunchAt  []string        `json:"launch_at,omitempty"`
	DefaultOf string          `json:"default_of,omitempty"`

	HostUnproven string   `json:"host_unproven,omitempty"`
	Lines        []string `json:"lines,omitempty"`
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
	result, err = compileAssignments(entries)
	if err != nil {
		return nil, err
	}
	stages, err := table[Stage](r, "stages")
	if err != nil {
		return nil, err
	}
	expandLaunchAt(result, stages)
	return result, checkLaunchAt(result, stages)
}

// Q2, B-2: the free row's lines are read by these names, never by a bare index.
const (
	FreeLineNoFlow    = 0
	FreeLineRefile    = 1
	FreeLineUntrusted = 2
)

// expandLaunchAt turns "*" into the stages/1 ids, so a stage of another table
// (the free stages) is never admitted by it (ruling 7).
func expandLaunchAt(items []Assignment, stages []Stage) {
	for i := range items {
		if slices.Contains(items[i].LaunchAt, "*") {
			items[i].LaunchAt = slices.DeleteFunc(slices.Clone(items[i].LaunchAt), func(s string) bool { return s == "*" })
			for _, s := range stages {
				items[i].LaunchAt = append(items[i].LaunchAt, s.ID)
			}
		}
	}
}

// checkLaunchAt: a launch_at stage must be a defined stage, so a
// renamed stage cannot leave a launch pair that names nothing.
func checkLaunchAt(items []Assignment, stages []Stage) error {
	defined := map[string]bool{}
	for _, s := range stages {
		defined[s.ID] = true
	}
	for _, a := range items {
		for _, stage := range a.LaunchAt {
			if !defined[stage] {
				return fmt.Errorf("assignments.yaml (C3-2): %s launch_at names undefined stage %q", a.Kind, stage)
			}
		}
	}
	return nil
}

func compileAssignments(entries []assignmentRow) ([]Assignment, error) {
	result := make([]Assignment, 0, len(entries))
	used := map[[2]string]bool{}
	for i, row := range entries {
		a, ok := validatedAssignment(row)
		key := [2]string{a.Kind, a.Stage}
		if !ok || used[key] {
			return nil, fmt.Errorf("assignments.yaml (C3-2): row %d has a bad kind, stage or text, launch_at on a staged row, a staged host_unproven or lines, a blank or multi-line instruction, or repeats kind/stage", i+1)
		}
		used[key] = true
		result = append(result, a)
	}
	return result, nil
}

func validatedAssignment(row assignmentRow) (Assignment, bool) {
	a := Assignment{Kind: row.Kind, Text: row.Text, LaunchAt: row.LaunchAt, HostUnproven: row.HostUnproven, Lines: row.Lines}
	if !identifier.MatchString(a.Kind) || strings.TrimSpace(a.Text) == "" || strings.ContainsAny(a.HostUnproven, "\r\n") {
		return a, false
	}
	if slices.ContainsFunc(a.Lines, func(l string) bool { return strings.TrimSpace(l) == "" || strings.ContainsAny(l, "\r\n") }) {
		return a, false
	}
	if string(row.Stage) == "null" {
		return a, true
	}
	err := json.Unmarshal(row.Stage, &a.Stage)
	// launch_at, host_unproven and lines belong on a kind-wide row only: FindAssignment never reads them from a staged row (N1).
	return a, err == nil && identifier.MatchString(a.Stage) && len(row.LaunchAt) == 0 && a.HostUnproven == "" && len(a.Lines) == 0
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

// Launchable: a launch (kind, stage) needs the exact row, or the kind's
// null-stage row listing the stage. A null-stage row without launch_at
// (agent_led, free) admits no stage launch.
func Launchable(items []Assignment, kind, stage string) bool {
	a, ok := FindAssignment(items, kind, stage)
	return ok && (a.Stage == stage || slices.Contains(a.LaunchAt, stage))
}

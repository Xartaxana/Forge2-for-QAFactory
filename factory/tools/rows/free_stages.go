// card: C3-2, A27

package rows

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

// FreeStage is one row of free-stages/1 (A 3a). GroupsMax 0 means the row
// has none: one launch, ungrouped.
type FreeStage struct {
	ID, Label string
	RunsOn    []string
	Exit      string
	GroupsMax int
}

type freeRow struct {
	ID        string   `json:"id"`
	Label     string   `json:"label"`
	RunsOn    []string `json:"runs_on"`
	Exit      string   `json:"exit"`
	GroupsMax *int     `json:"groups_max"`
}

// freeRowProblem names what is wrong with one row, or "" (the first row's route words are the allowed list).
func freeRowProblem(row freeRow, seen map[string]bool, allowed []string) string {
	switch {
	case !identifier.MatchString(row.ID) || seen[row.ID]:
		return "invalid or repeated id"
	case strings.TrimSpace(row.Label) == "":
		return "empty label"
	case len(row.RunsOn) == 0:
		return "empty runs_on"
	case strings.TrimSpace(row.Exit) == "" || strings.ContainsAny(row.Exit, " ,\t\r\n"):
		return "exit must be one gate id"
	case row.GroupsMax != nil && *row.GroupsMax < 1:
		return "groups_max must be an integer >= 1"
	}
	for _, word := range row.RunsOn {
		if !identifier.MatchString(word) || !slices.Contains(allowed, word) {
			return fmt.Sprintf("route word %q is outside the first row's list", word)
		}
	}
	return ""
}

// FreeStages is the one reader of free-stages.yaml; the runner and the walk
// call it. A shipped package table: no size bound (B-12).
func FreeStages(r *os.Root) ([]FreeStage, error) {
	raw, err := table[freeRow](r, "free-stages")
	if err != nil {
		return nil, err
	}
	var out []FreeStage
	grouped, seen := false, map[string]bool{}
	for i, row := range raw {
		if why := freeRowProblem(row, seen, raw[0].RunsOn); why != "" {
			return nil, fmt.Errorf("free-stages.yaml (W-608LOQ): row %d (%s): %s", i+1, row.ID, why)
		}
		stage := FreeStage{ID: row.ID, Label: row.Label, RunsOn: row.RunsOn, Exit: row.Exit}
		if row.GroupsMax != nil {
			stage.GroupsMax, grouped = *row.GroupsMax, true
		}
		seen[row.ID] = true
		out = append(out, stage)
	}
	if !grouped {
		return nil, fmt.Errorf("free-stages.yaml (W-608LOQ): no row has groups_max, so the planner has no checker limit")
	}
	return out, nil
}

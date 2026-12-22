// card: C3-2, C3-1, A1

package rows

import (
	"fmt"
	"os"
)

// WalkResult gathers the broken links the load path finds; the package walk test adds its own to it.
type WalkResult struct {
	Findings []string
}

func (w *WalkResult) miss(format string, args ...any) {
	w.Findings = append(w.Findings, fmt.Sprintf(format, args...))
}

type launch struct {
	Kind      string   `json:"kind"`
	Stage     string   `json:"stage"`
	Tools     []string `json:"tools"`
	Tokens    int      `json:"tokens"`
	Wall      int      `json:"wall_s"`
	Turns     int      `json:"turns"`
	Stand     string   `json:"stand"`
	Before    string   `json:"before"`
	StoryWall int      `json:"story_wall_s"`
	WarnAt    float64  `json:"warn_at"`
	DefaultOf string   `json:"default_of,omitempty"`
}

func (w *WalkResult) walkLaunches(r *os.Root, stages []Stage, briefs []Assignment) error {
	launches, err := launchesOf(r)
	if err != nil {
		return err
	}
	free, err := FreeStages(r)
	if err != nil {
		return err
	}
	w.checkLaunches(stages, free, briefs, launches)
	return nil
}

func (w *WalkResult) checkLaunches(stages []Stage, free []FreeStage, briefs []Assignment, launches []launch) {
	known, isFree := map[string]bool{}, map[string]bool{}
	var order []string
	for _, stage := range stages {
		known[stage.ID] = true
		order = append(order, stage.ID)
	}
	// A free stage has one launch kind, performer (ruling 7); its ids join `known` on both paths.
	for _, f := range free {
		known[f.ID], isFree[f.ID] = true, true
		order = append(order, f.ID)
	}
	seen := map[[2]string]bool{}
	for _, row := range launches {
		key := [2]string{row.Kind, row.Stage}
		if !known[row.Stage] || seen[key] {
			w.miss("launches.yaml: unknown stage or duplicate launch %s/%s", row.Kind, row.Stage)
		}
		seen[key] = true
		if isFree[row.Stage] && row.Kind != "performer" {
			w.miss("launches.yaml: %s is a free stage and takes only a performer launch, not %s", row.Stage, row.Kind)
		}
		w.checkDeclaration(row)
		// A fallback row is no launchable role: free and agent-led requests create no stage launch (A1).
		if _, ok := FindAssignment(briefs, row.Kind, row.Stage); !ok {
			w.miss("launches.yaml: missing assignment for %s/%s", row.Kind, row.Stage)
		} else if !Launchable(briefs, row.Kind, row.Stage) {
			w.miss("launches.yaml: invalid launch pair %s/%s", row.Kind, row.Stage)
		}
	}
	// Stable refusal order: stages, then free stages, in table order (a map iterates randomly).
	for _, id := range order {
		if !seen[[2]string{"performer", id}] {
			w.miss("launches.yaml: missing performer for %s", id)
		}
	}
}

// A1, A12: validate declarations, not host capabilities. The table owns
// the defaults; a syntactically valid row never proves enforcement.
func (w *WalkResult) checkDeclaration(row launch) {
	if row.Tokens <= 0 || row.Turns <= 0 || row.Wall <= 0 || row.StoryWall <= 0 {
		w.miss("launches.yaml: nonpositive cap for %s/%s", row.Kind, row.Stage)
	}
	if row.WarnAt <= 0 || row.WarnAt >= 1 {
		w.miss("launches.yaml: warning must precede the cap for %s/%s", row.Kind, row.Stage)
	}
	switch row.Stand {
	case "none", "run", "walk":
	default:
		w.miss("launches.yaml: invalid stand for %s/%s", row.Kind, row.Stage)
	}
	if !validTools(row.Tools) {
		w.miss("launches.yaml: invalid or missing tools for %s/%s", row.Kind, row.Stage)
	}
	if row.Kind == "cases" && row.Before != "performer" || row.Kind != "cases" && row.Before != "" {
		w.miss("launches.yaml: invalid before for %s/%s", row.Kind, row.Stage)
	}
}

func validTools(tools []string) bool {
	seen := map[string]bool{}
	for _, tool := range tools {
		switch tool {
		case "read", "write_work", "write", "exec", "web":
		default:
			return false
		}
		if seen[tool] {
			return false
		}
		seen[tool] = true
	}
	return seen["read"] && seen["exec"] && seen["write_work"] != seen["write"]
}

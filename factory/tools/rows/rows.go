// card: C3-2, A27

// Package rows resolves the shipped story plan, not a launch authorization.
package rows

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"factory/tools/local"
)

type route struct {
	ID        string   `json:"id"`
	Stages    []string `json:"stages"`
	DefaultOf string   `json:"default_of,omitempty"`
}

type Leaves struct {
	Required []string `json:"required"`
	Optional []string `json:"optional"`
}

// Stage describes one handoff. Only the final report reads all live sections ("*").
type Stage struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Outcome     string   `json:"outcome"`
	Reads       []string `json:"reads"`
	Supplied    []string `json:"supplied,omitempty"`
	Leaves      `json:"leaves"`
	Craft       []string `json:"craft"`
	Exit        []string `json:"exit"`
	Critic      string   `json:"critic"`
	Stop        string   `json:"stop"`
	Grouped     *bool    `json:"grouped"`
	ParallelMax int      `json:"parallel_max"`
	DefaultOf   string   `json:"default_of,omitempty"`
}

// Routes uses the package root supplied by the caller, never a project
// override. Every route is validated; a caller looks its route up with a
// comma-ok and refuses a miss naming routes.yaml.
func Routes(root string) (map[string][]Stage, error) {
	return load(root, false)
}

func load(root string, preview bool) (routes map[string][]Stage, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	if !preview {
		if err := packageFiles(r); err != nil {
			return nil, err
		}
	}
	routes, err = readRoutes(r)
	if err != nil {
		return nil, err
	}
	files, err := readPages(root)
	if err != nil {
		return nil, err
	}
	if err := checkRouteStages(routes, files, preview); err != nil {
		return nil, err
	}
	if err := checkPlanData(r, root, allStages(routes), preview); err != nil {
		return nil, fmt.Errorf("%w; restore the trusted package", err)
	}
	return routes, nil
}

func checkRouteStages(routes map[string][]Stage, files craftFiles, preview bool) error {
	for _, id := range slices.Sorted(maps.Keys(routes)) {
		earlier := map[string]bool{}
		for i, stage := range routes[id] {
			// The static walk can inspect later portions. This pilot cannot run them.
			if !preview && (len(stage.Exit) != 0 || stage.Critic != "none" || stage.Stop != "none") {
				return fmt.Errorf("stages.yaml (C3-2): %s: expected no stage-specific gates, critic or stop", stage.ID)
			}
			if err := stage.check(i, len(routes[id]), earlier, files, preview); err != nil {
				return fmt.Errorf("stages.yaml (C3-2): %s: %w", stage.ID, err)
			}
		}
	}
	return nil
}

// allStages lists each stage once, in route-ID then route order.
func allStages(routes map[string][]Stage) []Stage {
	var all []Stage
	seen := map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(routes)) {
		for _, stage := range routes[id] {
			if !seen[stage.ID] {
				seen[stage.ID] = true
				all = append(all, stage)
			}
		}
	}
	return all
}

func checkPlanData(r *os.Root, root string, plan []Stage, preview bool) error {
	briefs, err := ReadAssignments(root)
	if err != nil {
		return err
	}
	var checked WalkResult
	if err := checked.walkLaunches(r, plan, briefs); err != nil {
		return err
	}
	if len(checked.Findings) != 0 {
		return fmt.Errorf("launches.yaml (A1): %s", strings.Join(checked.Findings, "; "))
	}
	if !preview {
		return checked.loadOtherData(r, root)
	}
	return nil
}

// readRoutes validates every routes.yaml row and every stage definition: no
// route count, no route literal, no stage count (AR-1: the variety is rows).
func readRoutes(r *os.Root) (map[string][]Stage, error) {
	rows, err := table[route](r, "routes")
	if err != nil {
		return nil, err
	}
	definitions, err := table[Stage](r, "stages")
	if err != nil {
		return nil, err
	}
	byID, err := stageIndex(definitions)
	if err != nil {
		return nil, err
	}
	routes, onRoute, err := bindRoutes(rows, byID)
	if err != nil {
		return nil, err
	}
	for id := range byID {
		if !onRoute[id] {
			return nil, fmt.Errorf("stages.yaml (C3-2): stage %q is on no route", id)
		}
	}
	return routes, nil
}

func bindRoutes(rows []route, byID map[string]Stage) (routes map[string][]Stage, onRoute map[string]bool, err error) {
	routes, onRoute = map[string][]Stage{}, map[string]bool{}
	for _, row := range rows {
		if !identifier.MatchString(row.ID) || routes[row.ID] != nil || len(row.Stages) == 0 {
			return nil, nil, fmt.Errorf("routes.yaml (C3-2): invalid, repeated or empty route %q", row.ID)
		}
		seen := map[string]bool{}
		for _, id := range row.Stages {
			stage, ok := byID[id]
			if !ok || seen[id] {
				return nil, nil, fmt.Errorf("routes.yaml (C3-2): undefined or repeated stage %q", id)
			}
			seen[id], onRoute[id] = true, true
			routes[row.ID] = append(routes[row.ID], stage)
		}
	}
	return routes, onRoute, nil
}

func stageIndex(definitions []Stage) (map[string]Stage, error) {
	byID := map[string]Stage{}
	for _, stage := range definitions {
		if !identifier.MatchString(stage.ID) || byID[stage.ID].ID != "" {
			return nil, fmt.Errorf("stages.yaml (C3-2): invalid or repeated stage %q", stage.ID)
		}
		byID[stage.ID] = stage
	}
	return byID, nil
}

func table[T any](r *os.Root, name string) ([]T, error) {
	var t struct {
		Schema string `json:"schema"`
		Rows   []T    `json:"rows"`
	}
	found, err := local.PackageData(r, "data/"+name+".yaml", &t)
	if err != nil {
		return nil, fmt.Errorf("%s.yaml (C3-2): %w", name, err)
	}
	if !found {
		return nil, fmt.Errorf("%s.yaml (C3-2): %w", name, os.ErrNotExist)
	}
	if t.Schema != name+"/1" || len(t.Rows) == 0 {
		return nil, fmt.Errorf("%s.yaml (C3-2): wrong schema or missing rows", name)
	}
	return t.Rows, nil
}

var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func (s Stage) checkDefinition() error {
	if strings.TrimSpace(s.Name) == "" || strings.TrimSpace(s.Outcome) == "" || len(s.Craft) == 0 {
		return errors.New("missing name, outcome or craft")
	}
	if s.Exit == nil || s.Critic == "" || s.Stop == "" {
		return errors.New("missing exit, critic or stop")
	}
	if s.Grouped == nil || s.ParallelMax < 1 || !*s.Grouped && s.ParallelMax != 1 {
		return errors.New("missing or inconsistent grouping")
	}
	return nil
}

func (s Stage) check(i, count int, earlier map[string]bool, pages craftFiles, static bool) error {
	var craftErr error
	if err := references(s.Craft, pages); err != nil {
		craftErr = fmt.Errorf("craft: %w", err)
	}
	// Check inputs before making this stage's outputs visible.
	inputs := earlier
	if static && len(s.Supplied) > 0 {
		inputs = maps.Clone(earlier)
		s.allowSupplied(inputs)
	}
	handoffErr := s.checkHandoff(i, count, inputs)
	return errors.Join(s.checkDefinition(), s.validateExit(), craftErr, handoffErr, s.Leaves.addTo(earlier))
}

func (s Stage) suppliedInputs() error {
	if len(s.Supplied) == 0 {
		return nil
	}
	readable := map[string]bool{}
	for _, id := range s.Reads {
		readable[id] = true
	}
	return references(s.Supplied, readable)
}

// Static eligibility only. Load still needs actual earlier producers on
// the sequential route: this does not simulate an earlier stage's exit.
func (s Stage) allowSupplied(earlier map[string]bool) {
	for _, id := range s.Supplied {
		if slices.Contains(s.Reads, id) && identifier.MatchString(id) {
			earlier[id] = true
		}
	}
}

func (s Stage) checkHandoff(i, count int, earlier map[string]bool) error {
	if err := s.suppliedInputs(); err != nil {
		return fmt.Errorf("supplied must be a subset of reads: %w", err)
	}
	if s.Reads == nil || (len(s.Reads) == 0) != (i == 0) {
		return errors.New("reads must be empty only for the first stage")
	}
	if i == count-1 {
		if !slices.Equal(s.Reads, []string{"*"}) {
			return errors.New("a route must end with a stage reading all live sections")
		}
		return nil
	}
	if err := references(s.Reads, earlier); err != nil {
		return fmt.Errorf("reads need earlier producers: %w", err)
	}
	return nil
}

func references[T any](ids []string, available map[string]T) error {
	seen := map[string]bool{}
	var missing []string
	for _, id := range ids {
		if _, ok := available[id]; !ok || seen[id] {
			missing = append(missing, id)
		}
		seen[id] = true
	}
	if len(missing) > 0 {
		return fmt.Errorf("unknown or repeated id %q", missing)
	}
	return nil
}

func (l Leaves) addTo(earlier map[string]bool) error {
	if len(l.Required) == 0 || l.Optional == nil {
		return errors.New("missing required or optional leaves")
	}
	seen := map[string]bool{}
	for _, id := range slices.Concat(l.Required, l.Optional) {
		if !identifier.MatchString(id) || seen[id] {
			return fmt.Errorf("invalid or repeated leave %q", id)
		}
		seen[id], earlier[id] = true, true
	}
	return nil
}

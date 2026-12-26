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
	pagescheck "factory/tools/pages_check"
)

type Leaves struct {
	Required []string `json:"required"`
	Optional []string `json:"optional"`
}

// Stage describes one handoff. Only the final report reads all live sections ("*").
type Stage struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	RunsOn  []string `json:"runs_on"`
	Exit    string   `json:"exit"`
	Outcome string   `json:"outcome"`
	Reads   []string `json:"reads"`
	Leaves  `json:"leaves"`
	Craft   []string `json:"craft"`
	Critic  string   `json:"critic"`
	Stop    string   `json:"stop"`
	// GroupsMax 0 means ungrouped, as on FreeStage; else the most groups of checks the planner names for one stand.
	GroupsMax int `json:"-"`
}

// stageRow is a row as the file holds it, so a written groups_max 0 is told from an absent one.
type stageRow struct {
	Stage
	Groups *int `json:"groups_max"`
}

// Routes uses the package root supplied by the caller, never a project
// override. Every route is validated; a caller looks its route up with a
// comma-ok and refuses a miss naming stages.yaml.
func Routes(root string) (routes map[string][]Stage, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	if err := packageFiles(r); err != nil {
		return nil, err
	}
	routes, err = readRoutes(r)
	if err != nil {
		return nil, err
	}
	files, err := readPages(root)
	if err != nil {
		return nil, err
	}
	rules, err := pagescheck.ReadGateRules(root)
	if err != nil {
		return nil, fmt.Errorf("%w; restore the trusted package", err)
	}
	if err := checkRouteStages(routes, files, rules); err != nil {
		return nil, err
	}
	if err := checkPlanData(r, root); err != nil {
		return nil, fmt.Errorf("%w; restore the trusted package", err)
	}
	return routes, nil
}

func checkRouteStages(routes map[string][]Stage, files craftFiles, rules []pagescheck.GateRule) error {
	for _, id := range slices.Sorted(maps.Keys(routes)) {
		earlier := map[string]bool{}
		for i, stage := range routes[id] {
			if err := errors.Join(stage.check(i, len(routes[id]), earlier, files), stage.doors(rules)); err != nil {
				return fmt.Errorf("stages.yaml (C3-2): %s: %w", stage.ID, err)
			}
		}
	}
	return nil
}

// doors refuses a gate that would be skipped silently: exit and critic each name a gate row, and no stop is defined yet.
func (s Stage) doors(rules []pagescheck.GateRule) error {
	var out []error
	if len(pagescheck.Family(rules, s.Exit, "exit")) == 0 {
		out = append(out, fmt.Errorf("exit %q names no gate row at exit", s.Exit))
	}
	if s.Critic != "none" && len(pagescheck.Family(rules, s.Critic, "critic")) == 0 {
		out = append(out, fmt.Errorf("critic %q names no defined row", s.Critic))
	}
	if s.Stop != "none" {
		out = append(out, fmt.Errorf("stop %q names no defined row", s.Stop))
	}
	return errors.Join(out...)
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

func checkPlanData(r *os.Root, root string) error {
	if _, err := ReadAssignments(root); err != nil {
		return err
	}
	var checked findings
	return checked.loadOtherData(r, root)
}

// readRoutes builds each route of the first row's runs_on words from the rows
// that name it, in row order (AR-1: the variety is rows).
func readRoutes(r *os.Root) (map[string][]Stage, error) {
	definitions, err := table[stageRow](r, "stages", "stages/2")
	if err != nil {
		return nil, err
	}
	routes, seen := map[string][]Stage{}, map[string]bool{}
	for i, row := range definitions {
		why := cellProblem(row.ID, row.Label, row.RunsOn, row.Exit, row.Groups, seen)
		if word := routeWordProblem(row.RunsOn, definitions[0].RunsOn); why == "" && word != "" {
			why = "runs_on: " + word
		}
		if why != "" {
			return nil, fmt.Errorf("stages.yaml (C3-2): row %d (%s): %s", i+1, row.ID, why)
		}
		seen[row.ID] = true
		stage := row.Stage
		if row.Groups != nil {
			stage.GroupsMax = *row.Groups
		}
		for _, word := range slices.Compact(slices.Sorted(slices.Values(row.RunsOn))) {
			routes[word] = append(routes[word], stage)
		}
	}
	return routes, nil
}

func table[T any](r *os.Root, name, schema string) ([]T, error) {
	var t struct {
		Schema string `json:"schema"`
		Rows   []T    `json:"rows"`
	}
	if err := read(r, name, &t); err != nil {
		return nil, err
	}
	if err := whole(name, t.Schema, schema, len(t.Rows)); err != nil {
		return nil, err
	}
	return t.Rows, nil
}

// read decodes data/<name>.yaml whole into into; a key into does not hold is refused.
func read(r *os.Root, name string, into any) error {
	found, err := local.PackageData(r, "data/"+name+".yaml", into)
	if err != nil {
		return fmt.Errorf("%s.yaml (C3-2): %w", name, err)
	}
	if !found {
		return fmt.Errorf("%s.yaml (C3-2): %w", name, os.ErrNotExist)
	}
	return nil
}

// whole refuses a table of another schema or with no rows.
func whole(name, got, want string, rows int) error {
	if got != want || rows == 0 {
		return fmt.Errorf("%s.yaml (C3-2): wrong schema or missing rows", name)
	}
	return nil
}

var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func (s Stage) checkDefinition() error {
	if strings.TrimSpace(s.Outcome) == "" || len(s.Craft) == 0 {
		return errors.New("missing outcome or craft")
	}
	return nil
}

func (s Stage) check(i, count int, earlier map[string]bool, pages craftFiles) error {
	var craftErr error
	if err := references(s.Craft, pages); err != nil {
		craftErr = fmt.Errorf("craft: %w", err)
	}
	// Check inputs before making this stage's outputs visible.
	handoffErr := s.checkHandoff(i, count, earlier)
	return errors.Join(s.checkDefinition(), craftErr, handoffErr, s.addTo(earlier, i == count-1))
}

func (s Stage) checkHandoff(i, count int, earlier map[string]bool) error {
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

// addTo takes an empty required list on the last stage of a route alone; an absent one nowhere.
func (l Leaves) addTo(earlier map[string]bool, last bool) error {
	if l.Required == nil || l.Optional == nil || len(l.Required) == 0 && !last {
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

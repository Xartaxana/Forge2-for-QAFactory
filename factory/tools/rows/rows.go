// card: C3-2, A27

// Package rows resolves the shipped story plan, not a launch authorization.
package rows

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
)

type route struct {
	ID     string   `json:"id"`
	Stages []string `json:"stages"`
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
	Leaves      `json:"leaves"`
	Craft       []string `json:"craft"`
	Exit        []string `json:"exit"`
	Critic      string   `json:"critic"`
	Stop        string   `json:"stop"`
	Grouped     *bool    `json:"grouped"`
	ParallelMax int      `json:"parallel_max"`
}

// Load uses the package root supplied by the caller, never a project override.
func Load(root string) (plan []Stage, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	routes, err := table[route](r, "routes")
	if err != nil {
		return nil, err
	}
	if len(routes) != 1 || routes[0].ID != "story" || len(routes[0].Stages) != 6 {
		return nil, errors.New("routes.yaml (C3-2): expected the six-stage story route")
	}
	definitions, err := table[Stage](r, "stages")
	if err != nil {
		return nil, err
	}
	index, err := pagescheck.ReadIndex(root)
	if err != nil {
		return nil, fmt.Errorf("craft-pages.yaml (C2-1): %w", err)
	}
	if index.Schema != "craft-pages/1" || len(index.Pages) == 0 {
		return nil, errors.New("craft-pages.yaml (C2-1): missing page index")
	}
	pages := map[string]bool{}
	for _, page := range index.Pages {
		if _, ok := pagescheck.PagePath(page.File); !ok || page.ID == "" || pages[page.ID] {
			return nil, errors.New("craft-pages.yaml (C2-1): invalid page index")
		}
		pages[page.ID] = true
	}
	return resolve(routes[0].Stages, definitions, pages)
}

func table[T any](r *os.Root, name string) ([]T, error) {
	var t struct {
		Schema string `json:"schema"`
		Rows   []T    `json:"rows"`
	}
	data, err := r.ReadFile("data/" + name + ".yaml")
	if err == nil {
		err = local.DecodeJSON(data, &t)
	}
	if err != nil {
		return nil, fmt.Errorf("%s.yaml (C3-2): %w", name, err)
	}
	if t.Schema != name+"/1" || len(t.Rows) == 0 {
		return nil, fmt.Errorf("%s.yaml (C3-2): wrong schema or missing rows", name)
	}
	return t.Rows, nil
}

var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func resolve(order []string, definitions []Stage, pages map[string]bool) ([]Stage, error) {
	byID := map[string]Stage{}
	for _, stage := range definitions {
		if !identifier.MatchString(stage.ID) || byID[stage.ID].ID != "" {
			return nil, fmt.Errorf("stages.yaml (C3-2): invalid or repeated stage %q", stage.ID)
		}
		byID[stage.ID] = stage
	}
	var plan []Stage
	earlier := map[string]bool{}
	for i, id := range order {
		stage, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("routes.yaml (C3-2): undefined or repeated stage %q", id)
		}
		delete(byID, id)
		if err := stage.check(i, len(order), earlier, pages); err != nil {
			return nil, fmt.Errorf("stages.yaml (C3-2): %s: %w", id, err)
		}
		plan = append(plan, stage)
	}
	if len(byID) != 0 {
		return nil, errors.New("stages.yaml (C3-2): stage outside the story route")
	}
	return plan, nil
}

func (s Stage) checkDefinition() error {
	if strings.TrimSpace(s.Name) == "" || strings.TrimSpace(s.Outcome) == "" || len(s.Craft) == 0 {
		return errors.New("missing name, outcome or craft")
	}
	if s.Exit == nil || len(s.Exit) != 0 || s.Critic != "none" || s.Stop != "none" {
		return errors.New("expected no stage-specific gates, critic or stop")
	}
	if s.Grouped == nil || s.ParallelMax < 1 || !*s.Grouped && s.ParallelMax != 1 {
		return errors.New("missing or inconsistent grouping")
	}
	return nil
}

func (s Stage) check(i, count int, earlier, pages map[string]bool) error {
	if err := s.checkDefinition(); err != nil {
		return err
	}
	if err := references(s.Craft, pages); err != nil {
		return fmt.Errorf("craft: %w", err)
	}
	if err := s.checkHandoff(i, count, earlier); err != nil {
		return err
	}
	return s.Leaves.addTo(earlier)
}

func (s Stage) checkHandoff(i, count int, earlier map[string]bool) error {
	if s.Reads == nil || (len(s.Reads) == 0) != (i == 0) {
		return errors.New("reads must be empty only for the first stage")
	}
	if i == count-1 {
		if s.ID != "report" || !slices.Equal(s.Reads, []string{"*"}) {
			return errors.New("story must end with a report reading all live sections")
		}
		// Delivery must be possible without turning the reach check into X1.
		if !slices.Contains(s.Optional, "delivery") {
			return errors.New("report must allow delivery as an optional leave")
		}
		return nil
	}
	if err := references(s.Reads, earlier); err != nil {
		return fmt.Errorf("reads need earlier producers: %w", err)
	}
	return nil
}

func references(ids []string, available map[string]bool) error {
	seen := map[string]bool{}
	for _, id := range ids {
		if !available[id] || seen[id] {
			return fmt.Errorf("unknown or repeated id %q", id)
		}
		seen[id] = true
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

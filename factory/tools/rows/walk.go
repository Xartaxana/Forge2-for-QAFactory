// card: C3-2, A27

package rows

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"factory/tools/knowledge"
	pagescheck "factory/tools/pages_check"
)

// WalkResult separates broken links from cards not built in this checkout.
// An incomplete walk is not a successful full W1 check.
type WalkResult struct {
	Findings []string
	NotBuilt []string
}

func (w *WalkResult) miss(format string, args ...any) {
	w.Findings = append(w.Findings, fmt.Sprintf(format, args...))
}

// Walk is a read-only build check on a factory source tree, not a check of
// the installed project's state. It never grants permission to run a stage.
// Integration status belongs to the data: a reader marked pending in
// knowledge-keys.yaml is NotBuilt, and neither a source stub nor deleting a
// key promotes it to built.
func Walk(root string) (result WalkResult, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	if err := packageFiles(r); err != nil {
		return result, err
	}
	routes, err := readRoutes(r)
	if err != nil {
		return result, err
	}
	free, err := FreeStages(r)
	if err != nil {
		return result, err
	}
	pages, err := readPages(root)
	if err != nil {
		return result, err
	}
	briefs, err := ReadAssignments(root)
	if err != nil {
		return result, err
	}
	rules, err := pagescheck.ReadGateRules(root)
	if err != nil {
		return result, err
	}
	schema, err := ReadSchema(root)
	if err != nil {
		return result, err
	}
	if err := result.walkPackage(r, root); err != nil {
		return result, err
	}
	pending, named, err := knowledge.PackageReaders(root)
	if err != nil {
		result.miss("knowledge-keys.yaml (C3-6): invalid knowledge table")
	}
	read := result.walkReaders(r, pending, named, schema)
	if _, ok := FindAssignment(briefs, "free", ""); !ok {
		result.miss("assignments.yaml: missing free assignment with null stage")
	}
	for _, id := range slices.Sorted(maps.Keys(routes)) {
		result.walkStages(r, routes[id], pages, briefs, rules)
		result.walkSchema(routes[id], schema, read)
	}
	stages := allStages(routes)
	result.walkRules(stages, free, rules)
	result.walkFree(free, stages, rules, briefs)
	if why := TiedPagesProblem(free, slices.Collect(maps.Keys(pages))); why != "" {
		result.miss("%s", why)
	}
	if err := result.walkLaunches(r, stages, briefs); err != nil {
		return result, err
	}
	slices.Sort(result.Findings)
	slices.Sort(result.NotBuilt)
	result.Findings = slices.Compact(result.Findings)
	return result, nil
}

func (w *WalkResult) walkStages(r *os.Root, plan []Stage, pages craftFiles, briefs []Assignment, rules []pagescheck.GateRule) {
	earlier := map[string]bool{}
	for i, stage := range plan {
		if err := stage.check(i, len(plan), earlier, pages, true); err != nil {
			w.miss("stages.yaml: %s: %v", stage.ID, err)
		}
		if _, ok := FindAssignment(briefs, "performer", stage.ID); !ok {
			w.miss("assignments.yaml: missing performer for %s", stage.ID)
		}
		due := DueExit(plan[:i+1])
		if _, err := pagescheck.DueRuleLines(rules, due, stage.Required); err != nil {
			w.miss("%s: %v", stage.ID, err)
		}
		w.walkCraft(r, stage, pages, due, rules)
	}
}

func (w *WalkResult) walkCraft(r *os.Root, s Stage, pages craftFiles, due []string, rules []pagescheck.GateRule) {
	available := false
	for _, id := range s.Craft {
		if _, err := pages.resolve(r, id); err != nil {
			w.miss("%s: %v", s.ID, err)
		} else {
			available = true
		}
	}
	if available {
		return
	}
	for _, rule := range rules {
		if rule.Implied {
			due = append(due, rule.ID)
		}
	}
	for _, id := range due {
		w.miss("%s: due rule %s has no usable craft page", s.ID, id)
	}
}

// walkRules is the cross-reference only; ReadGateRules validated each row.
func (w *WalkResult) walkRules(plan []Stage, free []FreeStage, rules []pagescheck.GateRule) {
	byID := map[string]pagescheck.GateRule{}
	for _, rule := range rules {
		byID[rule.ID] = rule
	}
	bound := map[string]bool{}
	for _, stage := range plan {
		w.bindRules(stage, byID, bound)
	}
	for _, f := range free {
		bound[f.Exit] = true
	}
	for _, rule := range rules {
		if rule.When != "ci" && !rule.Implied && !bound[rule.ID] {
			w.miss("gate-rules.yaml: orphan rule %s has no stage", rule.ID)
		}
	}
}

func (w *WalkResult) bindRules(stage Stage, byID map[string]pagescheck.GateRule, bound map[string]bool) {
	for _, id := range stage.Exit {
		rule, ok := byID[id]
		if !ok || rule.When != "exit" {
			w.miss("%s: unresolved exit %s", stage.ID, id)
		}
		if rule.Implied {
			w.miss("%s: misplaced exit %s", stage.ID, id)
		}
		bound[id] = true
	}
	if stage.Stop != "none" {
		if byID[stage.Stop].When != "stop" {
			w.miss("%s: unresolved stop %s", stage.ID, stage.Stop)
		}
		bound[stage.Stop] = true
	}
	if stage.Critic != "none" && stage.Critic != "craft" && !slices.Contains(stage.Craft, stage.Critic) {
		w.miss("%s: critic page %s outside craft", stage.ID, stage.Critic)
	}
}

// walkFree joins free-stages.yaml to the other tables (A 3a): the two stage
// tables share no id and no rule, and a free-form rule is never a story's.
func (w *WalkResult) walkFree(free []FreeStage, plan []Stage, rules []pagescheck.GateRule, briefs []Assignment) {
	byID := map[string]pagescheck.GateRule{}
	for _, rule := range rules {
		byID[rule.ID] = rule
	}
	story, storyExit := map[string]bool{}, map[string]bool{}
	for _, stage := range plan {
		story[stage.ID] = true
		for _, id := range stage.Exit {
			storyExit[id] = true
			if slices.Contains(pagescheck.FreeForms, byID[id].Predicate) {
				w.miss("%s: free-form rule %s is bound on a story stage", stage.ID, id)
			}
		}
	}
	for _, f := range free {
		rule, ok := byID[f.Exit]
		switch {
		case story[f.ID]:
			w.miss("free-stages.yaml: %s is also a stages.yaml id", f.ID)
		case !ok || rule.When != "exit":
			w.miss("%s: unresolved exit %s", f.ID, f.Exit)
		case rule.Implied:
			w.miss("%s: misplaced exit %s", f.ID, f.Exit)
		case !slices.Contains(pagescheck.FreeForms, rule.Predicate):
			w.miss("%s: exit %s is not a free form", f.ID, f.Exit)
		case storyExit[f.Exit]:
			w.miss("%s: exit %s is bound in both tables", f.ID, f.Exit)
		}
		w.walkFreeBriefs(f, briefs)
	}
}

func (w *WalkResult) walkFreeBriefs(f FreeStage, briefs []Assignment) {
	if _, found := FindAssignment(briefs, "performer", f.ID); !found {
		w.miss("assignments.yaml: missing performer for %s", f.ID)
	}
	_, first := FindAssignment(briefs, "feed_first", f.ID)
	_, next := FindAssignment(briefs, "feed_next", f.ID)
	if first != next || first && f.GroupsMax == 0 {
		w.miss("assignments.yaml: %s needs feed_first and feed_next together, on a stage with groups_max", f.ID)
	}
}

// card: C3-2, A27

package rows

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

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
func Walk(root string) (WalkResult, error) {
	// Integration status belongs to the build. Neither a source stub nor
	// deleting a knowledge key can promote a deferred reader to built.
	return walk(root, map[string]string{
		"ask": "C4-3", "case_ids": "C4-8", "evidence": "C4-4", "outward_write": "C4-5",
		"run_tests": "C4-4", "stand": "A9", "world": "C3-4",
	})
}

func walk(root string, deferred map[string]string) (result WalkResult, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	if err := packageFiles(r); err != nil {
		return result, err
	}
	plan, err := readStory(r)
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
	if err := result.walkPackage(r, root, deferred); err != nil {
		return result, err
	}
	if _, ok := FindAssignment(briefs, "free", ""); !ok {
		result.miss("assignments.yaml: missing free assignment with null stage")
	}
	result.walkStages(r, plan, pages, briefs, rules)
	result.walkRules(plan, rules)
	if err := result.walkSchema(r, plan); err != nil {
		return result, err
	}
	if err := result.walkLaunches(r, plan, briefs); err != nil {
		return result, err
	}
	slices.Sort(result.Findings)
	slices.Sort(result.NotBuilt)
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
		if _, err := pagescheck.DueLines(rules, due, stage.Required); err != nil {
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
		if pagescheck.Implied(rule.ID) {
			due = append(due, rule.ID)
		}
	}
	for _, id := range due {
		w.miss("%s: due rule %s has no usable craft page", s.ID, id)
	}
}

func (w *WalkResult) walkRules(plan []Stage, rules []pagescheck.GateRule) {
	byID := map[string]pagescheck.GateRule{}
	for _, rule := range rules {
		byID[rule.ID] = rule
		w.checkRule(rule)
	}
	bound := map[string]bool{}
	for _, stage := range plan {
		w.bindRules(stage, byID, bound)
	}
	for _, rule := range rules {
		if rule.When != "ci" && !pagescheck.Implied(rule.ID) && !bound[rule.ID] {
			w.miss("gate-rules.yaml: orphan rule %s has no stage", rule.ID)
		}
	}
	if rules != nil {
		w.checkFloor(byID)
	}
}

func (w *WalkResult) checkRule(rule pagescheck.GateRule) {
	if len(rule.Over) == 0 || strings.TrimSpace(rule.Owner) == "" || strings.TrimSpace(rule.Class) == "" ||
		strings.TrimSpace(rule.Protects) == "" || strings.TrimSpace(rule.Origin) == "" || strings.TrimSpace(rule.OnUnknown) == "" {
		w.miss("gate-rules.yaml: incomplete declaration for %s", rule.ID)
	}
	if rule.When == "ci" && rule.ID == "W1" {
		if rule.Predicate != "rows_walk" {
			w.miss("gate-rules.yaml: W1 needs rows_walk at ci")
		}
		return
	}
	if rule.When == "ci" || rule.Predicate != "row_or_empty" && rule.Predicate != "knowledge_outcome" {
		w.miss("gate-rules.yaml: unsupported predicate %q for %s", rule.Predicate, rule.ID)
	}
}

// A27's minimum is a contract, not a fallback when a table is missing.
func (w *WalkResult) checkFloor(byID map[string]pagescheck.GateRule) {
	if byID["X1"].When != "exit" || byID["X1"].Predicate != "row_or_empty" {
		w.miss("gate-rules.yaml: X1 needs row_or_empty at exit")
	}
	if byID["X7"].When != "exit" || byID["X7"].Predicate != "knowledge_outcome" {
		w.miss("gate-rules.yaml: X7 needs knowledge_outcome at exit")
	}
	if byID["W1"].When != "ci" {
		w.miss("gate-rules.yaml: W1 must resolve at ci")
	}
}

func (w *WalkResult) bindRules(stage Stage, byID map[string]pagescheck.GateRule, bound map[string]bool) {
	for _, id := range stage.Exit {
		rule, ok := byID[id]
		if !ok || rule.When != "exit" && rule.When != "after_critic" {
			w.miss("%s: unresolved exit %s", stage.ID, id)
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

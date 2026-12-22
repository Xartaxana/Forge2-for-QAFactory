// card: C3-2, A27, C2-1
// The package walk: a check of the factory's own tables and source tree, so a test
// and no part of the shipped program (W-691IMT item 2).

package rows

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/knowledge"
	pagescheck "factory/tools/pages_check"
)

// walkResult separates broken links from cards not built in this checkout.
// An incomplete walk is not a successful full W1 check.
type walkResult struct {
	findings
	NotBuilt []string
}

// freeForms are the free stages' exit predicates: the walk keeps them off stages/1 stages.
var freeForms = []string{pagescheck.PlanForm, pagescheck.WorkForm, pagescheck.CheckForm, pagescheck.SaveForm, pagescheck.OnboardForm}

// walk is a read-only build check on a factory source tree, not a check of
// the installed project's state. It never grants permission to run a stage.
// Integration status belongs to the data: a reader marked pending in
// knowledge-keys.yaml is NotBuilt, and neither a source stub nor deleting a
// key promotes it to built.
func walk(root string) (result walkResult, err error) {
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
	if why := tiedPagesProblem(free, slices.Collect(maps.Keys(pages))); why != "" {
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

func (w *walkResult) walkStages(r *os.Root, plan []Stage, pages craftFiles, briefs []Assignment, rules []pagescheck.GateRule) {
	earlier := map[string]bool{}
	for i, stage := range plan {
		if err := stage.check(i, len(plan), earlier, pages, true); err != nil {
			w.miss("stages.yaml: %s: %v", stage.ID, err)
		}
		if _, ok := FindAssignment(briefs, "performer", stage.ID); !ok {
			w.miss("assignments.yaml: missing performer for %s", stage.ID)
		}
		w.walkCraft(r, stage, pages, dueExit(plan[:i+1]), rules)
	}
}

func (w *walkResult) walkCraft(r *os.Root, s Stage, pages craftFiles, due []string, rules []pagescheck.GateRule) {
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
func (w *walkResult) walkRules(plan []Stage, free []FreeStage, rules []pagescheck.GateRule) {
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
		if !rule.Implied && !bound[rule.ID] {
			w.miss("gate-rules.yaml: orphan rule %s has no stage", rule.ID)
		}
	}
}

func (w *walkResult) bindRules(stage Stage, byID map[string]pagescheck.GateRule, bound map[string]bool) {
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
func (w *walkResult) walkFree(free []FreeStage, plan []Stage, rules []pagescheck.GateRule, briefs []Assignment) {
	byID := map[string]pagescheck.GateRule{}
	for _, rule := range rules {
		byID[rule.ID] = rule
	}
	story, storyExit := map[string]bool{}, map[string]bool{}
	for _, stage := range plan {
		story[stage.ID] = true
		for _, id := range stage.Exit {
			storyExit[id] = true
			if slices.Contains(freeForms, byID[id].Predicate) {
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
		case !slices.Contains(freeForms, rule.Predicate):
			w.miss("%s: exit %s is not a free form", f.ID, f.Exit)
		case storyExit[f.Exit]:
			w.miss("%s: exit %s is bound in both tables", f.ID, f.Exit)
		}
		w.walkFreeBriefs(f, briefs)
	}
}

func (w *walkResult) walkFreeBriefs(f FreeStage, briefs []Assignment) {
	if _, found := FindAssignment(briefs, "performer", f.ID); !found {
		w.miss("assignments.yaml: missing performer for %s", f.ID)
	}
	_, first := FindAssignment(briefs, "feed_first", f.ID)
	_, next := FindAssignment(briefs, "feed_next", f.ID)
	if first != next || first && f.GroupsMax == 0 {
		w.miss("assignments.yaml: %s needs feed_first and feed_next together, on a stage with groups_max", f.ID)
	}
}

// walkSchema links each leave of one route to a later reader. ReadSchema
// already refused an unknown section, field type or stage link.
func (w *walkResult) walkSchema(stages []Stage, schema *Schema, read map[string]bool) {
	later := map[string]bool{}
	for i := len(stages) - 1; i >= 0; i-- {
		w.checkLinks(stages[i], schema, read, later)
	}
}

func (w *walkResult) checkLinks(stage Stage, schema *Schema, read, later map[string]bool) {
	for _, section := range slices.Concat(stage.Required, stage.Optional) {
		if !later["*"] && !later[section] && !read[section] {
			w.miss("%s: no later stage or reader tool for leave %s", stage.ID, section)
		}
	}
	for _, section := range stage.Reads {
		if _, ok := schema.Sections[section]; !ok && section != "*" {
			w.miss("record-schema.yaml: %s reads unknown section %s", stage.ID, section)
		}
		later[section] = true
	}
}

// walkReaders joins reader names with the build. A reader marked pending in
// knowledge-keys.yaml is NotBuilt while it has no file and a finding once it
// has one; an unmarked reader without a file is a finding (A27).
func (w *walkResult) walkReaders(r *os.Root, pending map[string]string, named map[string]bool, schema *Schema) map[string]bool {
	read, field := map[string]bool{}, map[string]bool{}
	for section, def := range schema.Sections {
		for name, contract := range def.Fields {
			for _, reader := range contract.Readers {
				field[reader] = true
				if readerFile(r, reader) || pending[reader] != "" {
					read[section] = true
				} else {
					w.miss("record-schema.yaml: %s.%s has no production Go reader file for %q", section, name, reader)
				}
			}
		}
	}
	w.walkPending(r, pending, named, field)
	return read
}

// walkPending: a pending mark that no key and no schema field names is stale.
func (w *walkResult) walkPending(r *os.Root, pending map[string]string, named, field map[string]bool) {
	for name, card := range pending {
		built := readerFile(r, name)
		switch {
		case card != "" && !named[name] && !field[name]:
			w.miss("knowledge-keys.yaml (C3-6): pending reader %q is named by no key or field", name)
		case built && card != "":
			w.miss("knowledge-keys.yaml (C3-6): reader %q is built; drop its pending mark", name)
		case !built && card != "":
			w.NotBuilt = append(w.NotBuilt, fmt.Sprintf("knowledge-keys.yaml: %s (%s)", name, card))
		case !built:
			w.miss("knowledge-keys.yaml (C3-6): unknown reader %q", name)
		}
	}
}

// D-40: a tool's legacy .py name denotes a Go package, not a script.
// A test file or a directory by itself cannot witness a built reader.
func readerFile(r *os.Root, reader string) bool {
	name := strings.TrimSuffix(reader, ".py")
	if !identifier.MatchString(name) {
		return false
	}
	dir := "tools/" + name
	info, err := r.Lstat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	files, err := fs.Glob(r.FS(), dir+"/*.go")
	if err != nil {
		return false
	}
	for _, file := range files {
		base := path.Base(file)
		if strings.HasSuffix(base, "_test.go") || strings.HasPrefix(base, "_") || strings.HasPrefix(base, ".") {
			continue
		}
		info, err := r.Lstat(file)
		if err == nil && info.Mode().IsRegular() && info.Size() > 0 {
			return true
		}
	}
	return false
}

// tableReaders names the package that reads each table of bindings; a binding with no row here is a finding.
var tableReaders = map[string]string{
	"assignments.yaml": "rows", "craft-pages.yaml": "pages_check", "dashboard.yaml": "dashboard", "empty-outcomes.yaml": "rows",
	"free-stages.yaml": "rows", "gate-rules.yaml": "pages_check", "knowledge-keys.yaml": "knowledge", "launches.yaml": "rows",
	"rates.yaml": "dashboard", "record-schema.yaml": "rows", "routes.yaml": "rows", "secret-patterns.yaml": "secret_rows",
	"stages.yaml": "rows",
}

func (w *walkResult) walkPackage(r *os.Root, root string) error {
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	registered := map[string]bool{}
	for _, b := range bindings {
		registered[b.file] = true
		if reader := tableReaders[b.file]; !readerFile(r, reader) {
			w.miss("%s (%s): no production Go reader file for %q", b.file, b.card, reader)
		}
	}
	files, err := fs.Glob(r.FS(), "data/*.yaml")
	if err != nil {
		return err
	}
	for _, file := range files {
		if !registered[path.Base(file)] {
			w.miss("%s: no registered package reader", file)
		}
	}
	w.walkProfiles(r, abs)
	w.walkOtherTables(abs)
	return nil
}

func (files craftFiles) resolve(r *os.Root, id string) (string, error) {
	name, ok := files[id]
	if !ok {
		return "", fmt.Errorf("invalid craft pointer for %s; restore the trusted package", id)
	}
	info, err := r.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return "", fmt.Errorf("missing or unusable %s; restore the trusted package", name)
	}
	return name, nil
}

// dueExit takes the entered route prefix, ending at the current stage.
// A rule becomes due at its first declaration and continues on live rows.
// Implied rules come from the gate table's implied column.
func dueExit(stages []Stage) []string {
	var ids []string
	seen := map[string]bool{}
	for _, stage := range stages {
		for _, id := range stage.Exit {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// Expected from: ruling SQ1: the walk of the real factory tree has no finding; its not-built list is no finding.
func TestWalkRealTree(t *testing.T) {
	if got, err := walk("../.."); err != nil || len(got.Findings) != 0 {
		t.Fatalf("%q %v", got.Findings, err)
	}
}

// tiedPagesProblem is the one check that the first row's test_page and view_page, and any row's page, are craft pages: the walk
// calls it with the craft-pages ids; "" when all are, test_page named first (W-630LOQ, W-637LOQ).
func tiedPagesProblem(free []FreeStage, ids []string) string {
	if len(free) == 0 {
		return ""
	}
	if !slices.Contains(ids, free[0].TestPage) {
		return fmt.Sprintf("free-stages.yaml: test_page %s is not a page of craft-pages.yaml", free[0].TestPage)
	}
	if !slices.Contains(ids, free[0].ViewPage) {
		return fmt.Sprintf("free-stages.yaml: view_page %s is not a page of craft-pages.yaml", free[0].ViewPage)
	}
	for _, st := range free {
		if st.Page != "" && !slices.Contains(ids, st.Page) {
			return fmt.Sprintf("free-stages.yaml: page %s of %s is not a page of craft-pages.yaml", st.Page, st.ID)
		}
	}
	return ""
}

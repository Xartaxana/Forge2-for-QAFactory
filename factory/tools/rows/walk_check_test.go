// card: C3-2, A27, C2-1
// The package walk: a check of the free request's tables, their joins and the package's readers, so a test
// and no part of the shipped program (W-691IMT item 2).

package rows

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	pagescheck "factory/tools/pages_check"
	secretrows "factory/tools/secret_rows"
)

// tableReaders names the package that reads each table of data/; a table with no row here is a finding.
var tableReaders = map[string]string{
	"assignments.yaml": "rows", "craft-pages.yaml": "pages_check", "dashboard.yaml": "dashboard", "free-stages.yaml": "rows",
	"gate-rules.yaml": "pages_check", "knowledge-keys.yaml": "knowledge", "rates.yaml": "dashboard", "record-schema.yaml": "rows", "secret-patterns.yaml": "secret_rows",
}

type findings []string

func (w *findings) miss(format string, args ...any) { *w = append(*w, fmt.Sprintf(format, args...)) }

// walk is a read-only build check on a factory source tree. A table it cannot read is its error.
func walk(root string) (result findings, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	free, err := FreeStages(r)
	if err != nil {
		return nil, err
	}
	briefs, err := ReadAssignments(root)
	if err != nil {
		return nil, err
	}
	rules, err := pagescheck.ReadGateRules(root)
	if err != nil {
		return nil, err
	}
	index, err := pagescheck.ReadIndex(root)
	if err != nil {
		return nil, err
	}
	if err := result.walkPackage(r, root); err != nil {
		return nil, err
	}
	if _, ok := FindAssignment(briefs, "free", ""); !ok {
		result.miss("assignments.yaml: missing free assignment with null stage")
	}
	result.walkFree(free, rules, briefs)
	var pages []string
	for _, page := range index.Pages {
		pages = append(pages, page.ID)
	}
	schema, err := ReadSchema(root)
	if err != nil {
		return nil, err
	}
	result.walkFlows(free, briefs, schema, pages)
	if why := tiedPagesProblem(free, pages); why != "" {
		result.miss("%s", why)
	}
	return result, nil
}

// walkFree joins free-stages.yaml to the gate rules and the briefs (A 3a).
func (w *findings) walkFree(free []FreeStage, rules []pagescheck.GateRule, briefs []Assignment) {
	bound := map[string]bool{}
	for _, f := range free {
		bound[f.Exit] = true
		if !slices.ContainsFunc(rules, func(r pagescheck.GateRule) bool { return r.ID == f.Exit }) {
			w.miss("%s: unresolved exit %s", f.ID, f.Exit)
		}
		w.walkFreeBriefs(f, briefs)
	}
	for _, rule := range rules {
		if !bound[rule.ID] {
			w.miss("gate-rules.yaml: orphan rule %s has no stage", rule.ID)
		}
	}
}

func (w *findings) walkFreeBriefs(f FreeStage, briefs []Assignment) {
	performers := []string{f.ID}
	if f.Checkers != nil { // a flow's checkers have each their own text, under the checker's id
		performers = nil
		for _, c := range f.Checkers {
			performers = append(performers, c.ID)
		}
	}
	for _, id := range performers {
		if _, found := FindAssignment(briefs, "performer", id); !found {
			w.miss("assignments.yaml: missing performer for %s", id)
		}
	}
	_, first := FindAssignment(briefs, "feed_first", f.ID)
	_, next := FindAssignment(briefs, "feed_next", f.ID)
	if first != next || first && f.GroupsMax == 0 {
		w.miss("assignments.yaml: %s needs feed_first and feed_next together, on a stage with groups_max", f.ID)
	}
}

// walkFlows holds a flow's rows to the other tables: a moment row for each part past the first and no other, pages of the
// index in every part, and stop words that are sections of the record.
func (w *findings) walkFlows(free []FreeStage, briefs []Assignment, schema *Schema, pages []string) {
	late := map[string]bool{}
	for _, st := range free {
		parts := [][]Portion{st.Core}
		for _, c := range st.Checkers {
			parts = append(parts, c.Core)
		}
		for _, core := range parts {
			for i, p := range core {
				late[p.Moment] = i > 0
				for _, pg := range p.Pages {
					if !slices.Contains(pages, pg) {
						w.miss("free-stages.yaml: page %s of %s is not a page of craft-pages.yaml", pg, st.ID)
					}
				}
			}
		}
		for _, word := range st.Stop {
			if _, known := schema.Sections[word]; !known {
				w.miss("free-stages.yaml: the stop of %s names %s, which is no section", st.ID, word)
			}
		}
	}
	for moment, owed := range late {
		if _, found := FindAssignment(briefs, "moment", moment); found != owed {
			w.miss("assignments.yaml: moment %s: a part past the first has its row, the first has none", moment)
		}
	}
	for _, b := range briefs {
		if b.Kind == "moment" && !late[b.Stage] {
			w.miss("assignments.yaml: moment %s is no part past the first of any row", b.Stage)
		}
	}
}

// walkPackage: every data table has a named reader with a production Go file and is a regular non-empty file, and the
// secret table loads.
func (w *findings) walkPackage(r *os.Root, root string) error {
	for name, reader := range tableReaders {
		if info, err := r.Lstat("data/" + name); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			w.miss("%s: expected a regular table", name)
		}
		if !readerFile(r, reader) {
			w.miss("%s: no production Go reader file for %q", name, reader)
		}
	}
	files, err := fs.Glob(r.FS(), "data/*.yaml")
	if err != nil {
		return err
	}
	for _, file := range files {
		if tableReaders[path.Base(file)] == "" {
			w.miss("%s: no registered package reader", file)
		}
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if _, err := secretrows.Load(abs); err != nil {
		w.miss("secret-patterns.yaml (C4-11): invalid secret table")
	}
	return nil
}

// A test file or a directory by itself cannot witness a built reader.
func readerFile(r *os.Root, reader string) bool {
	files, err := fs.Glob(r.FS(), "tools/"+reader+"/*.go")
	if err != nil {
		return false
	}
	return slices.ContainsFunc(files, func(file string) bool {
		info, err := r.Lstat(file)
		return err == nil && !strings.HasSuffix(file, "_test.go") && info.Mode().IsRegular() && info.Size() > 0
	})
}

// Expected from: ruling SQ1: the walk of the real factory tree has no finding.
func TestWalkRealTree(t *testing.T) {
	if got, err := walk("../.."); err != nil || len(got) != 0 {
		t.Fatalf("%q %v", got, err)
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
	for _, pg := range free[0].TypePages {
		if !slices.Contains(ids, pg) {
			return fmt.Sprintf("free-stages.yaml: type_pages %s is not a page of craft-pages.yaml", pg)
		}
	}
	for _, st := range free {
		if st.Page != "" && !slices.Contains(ids, st.Page) {
			return fmt.Sprintf("free-stages.yaml: page %s of %s is not a page of craft-pages.yaml", st.Page, st.ID)
		}
	}
	return ""
}

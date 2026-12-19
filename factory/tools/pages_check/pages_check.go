// card: C2-1

// Package pagescheck validates the craft page index and generated checks.
package pagescheck

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
	"unicode/utf8"

	"factory/tools/local"
)

type Action struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}
type Page struct {
	ID             string   `json:"id"`
	File           string   `json:"file"`
	Title          string   `json:"title"`
	ReadWhen       []string `json:"read_when"`
	SeededSet      *string  `json:"seeded_set"`
	Statements     []string `json:"statements"`
	CriticCriteria []string `json:"critic_criteria"`
}
type NotCarried struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}
type Index struct {
	Schema     string       `json:"schema"`
	Common     Common       `json:"common"`
	Pages      []Page       `json:"pages"`
	Actions    []Action     `json:"actions"`
	NotCarried []NotCarried `json:"not_carried"`
}

// ReadIndex reads the JSON-formatted YAML index from the factory directory.
func ReadIndex(root string) (result Index, resultErr error) {
	var index Index
	r, err := os.OpenRoot(root)
	if err != nil {
		return index, err
	}
	defer func() {
		if closeErr := r.Close(); resultErr == nil && closeErr != nil {
			resultErr = closeErr
		}
	}()
	found, err := local.PackageData(r, "data/craft-pages.yaml", &index)
	if err == nil && !found {
		err = fmt.Errorf("data/craft-pages.yaml: %w", fs.ErrNotExist)
	}
	if err != nil {
		return index, err
	}
	return index, nil
}

// PagePath returns the path under the factory root for a valid page filename.
func PagePath(file string) (string, bool) {
	if !strings.HasPrefix(file, "factory/craft/") || path.Clean(file) != file {
		return "", false
	}
	p := strings.TrimPrefix(file, "factory/")
	name := strings.TrimSuffix(path.Base(p), ".md")
	if path.Dir(p) != "craft" || !strings.HasSuffix(p, ".md") || name == "" {
		return "", false
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return "", false
		}
	}
	if name[0] == '-' || name[len(name)-1] == '-' {
		return "", false
	}
	return p, true
}

// Run validates the complete index and all pages before changing any page. Every
// error: and warning: line goes to errs, only the answer to out (S-a of t-10299PGG;
// G6 of t-10300PGG: a warning is a finding, so a failing run leaves stdout empty).
func Run(root string, write bool, out, errs io.Writer) (status int) {
	index, err := ReadIndex(root)
	if err != nil {
		return reportFailure(errs, "error: %v\n", err)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return reportFailure(errs, "error: %v\n", err)
	}
	defer func() {
		if r.Close() != nil {
			status = 1
		}
	}()
	bad := false
	fail := func(format string, args ...any) {
		bad = true
		reportFailure(errs, "error: "+format+"\n", args...)
	}
	checkText := func(where, s string) {
		if strings.TrimSpace(s) == "" {
			fail("%s is empty", where)
		}
		if match := internalReference.FindString(s); match != "" {
			fail("%s contains internal reference %q", where, match)
		}
	}
	validateIndex(index, fail, checkText)
	actions := map[string]bool{}
	used := map[string]bool{}
	validateActions(index.Actions, actions, fail, checkText)
	homes := map[string][]string{}
	expected, allowed := statementIDs()
	add := func(id, home string) {
		if !allowed[id] {
			fail("unknown statement %q in %s", id, home)
		}
		homes[id] = append(homes[id], home)
	}
	files := map[string]bool{}
	checker := pageChecker{root: r, common: index.Common, warn: errs, write: write, fail: fail}
	validatePages(index.Pages, actions, used, files, add, &checker)
	validateCoverage(index, fail, homes, expected, add, used)
	validateFiles(r, fail, files)
	if bad {
		return 1
	}
	for _, c := range checker.changes {
		if e := r.WriteFile(c.name, []byte(c.text), c.mode); e != nil {
			return reportFailure(errs, "error: writing %s: %v\n", c.name, e)
		}
	}
	if _, err := fmt.Fprintln(out, "pages check: ok"); err != nil {
		return 1
	}
	return 0
}

func reportFailure(errs io.Writer, format string, args ...any) int {
	if _, err := fmt.Fprintf(errs, format, args...); err != nil {
		fmt.Fprintln(os.Stderr, "Cannot report page error:", err)
	}
	return 1
}

func validateActions(items []Action, actions map[string]bool, fail func(string, ...any), checkText func(string, string)) {
	for _, a := range items {
		if a.ID == "" || actions[a.ID] {
			fail("empty or duplicate action id %q", a.ID)
		}
		actions[a.ID] = true
		checkText("action "+a.ID, a.Text)
	}
}

// statementIDs returns the digest's required IDs and optional amendments.
func statementIDs() ([]string, map[string]bool) {
	var expected []string
	allowed := map[string]bool{}
	for _, group := range []struct {
		prefix   string
		max      int
		required bool
	}{{"refs:A", 38, true}, {"slices:A", 27, true}, {"amend:A", 37, false}} {
		for n := 1; n <= group.max; n++ {
			if group.prefix == "amend:A" && n == 36 {
				continue
			}
			id := fmt.Sprintf("%s%d", group.prefix, n)
			allowed[id] = true
			if group.required {
				expected = append(expected, id)
			}
		}
	}
	return expected, allowed
}

type change struct {
	name, text string
	mode       os.FileMode
}

func validateIndex(index Index, fail func(string, ...any), checkText func(string, string)) {
	if index.Schema != "craft-pages/1" {
		fail("invalid index schema %q", index.Schema)
	}
	if len(index.Pages) == 0 {
		fail("index has no pages")
	}
	if len(index.Actions) == 0 {
		fail("index has no actions")
	}
	checkText("common read_when_head", index.Common.ReadWhenHead)
	if strings.ContainsAny(index.Common.ReadWhenHead, "\r\n") {
		fail("common read_when_head must be one line")
	}
	for _, field := range []struct{ name, value string }{
		{"rule", index.Common.Rule}, {"manifesto_goal", index.Common.ManifestoGoal},
		{"critic_read_when", index.Common.CriticReadWhen}, {"path_line", index.Common.PathLine},
		{"entry_line", index.Common.EntryLine}, {"path_collect_suffix", index.Common.PathCollectSuffix},
		{"command_name", index.Common.CommandName}, {"command_about", index.Common.CommandAbout},
		{"command_default place", index.Common.CommandDefault.Place}, {"command_default call", index.Common.CommandDefault.Call},
	} {
		if strings.TrimSpace(field.value) == "" {
			fail("common %s is empty", field.name)
		}
	}
	validateCommand(index.Common, fail)
}

// CommandMarks are the lines register --print gives its block and the entry line; a command text line holding one
// would let arm.py read the block's edge inside the text (entry command spec 1.5).
var CommandMarks = []string{">>> command file", "<<< command file", "(light-factory command)", "(light-factory entry)"}

// HeldMark is the first of CommandMarks that s holds, "" when none: the one mark check the index and the host
// adapter both call (re-review A finding 2: three pasted loops).
func HeldMark(s string) string {
	for _, mark := range CommandMarks {
		if strings.Contains(s, mark) {
			return mark
		}
	}
	return ""
}

// validateCommand is the shape of the command keys: the name and the about fill any host's head, so one line and no
// colon (a colon breaks a front-matter value); the text holds no mark; the entry line names the call and the place.
func validateCommand(c Common, fail func(string, ...any)) {
	for _, field := range []struct{ name, value string }{{"command_name", c.CommandName}, {"command_about", c.CommandAbout}} {
		if strings.ContainsAny(field.value, "\r\n:") {
			fail("common %s must be one line with no colon", field.name)
		}
		// The head lines land in the printed block too: a mark in them breaks the arm's block parse.
		if mark := HeldMark(field.value); mark != "" {
			fail("common %s holds the mark %q", field.name, mark)
		}
	}
	if len(c.CommandText) == 0 {
		fail("common command_text is empty")
	}
	for n, line := range c.CommandText {
		if strings.TrimSpace(line) == "" || strings.ContainsAny(line, "\r\n") {
			fail("common command_text step %d must be one non-empty line", n+1)
		}
		if mark := HeldMark(line); mark != "" {
			fail("common command_text step %d holds the mark %q", n+1, mark)
		}
	}
	for _, slot := range []string{"<call>", "<command place>"} {
		if !strings.Contains(c.EntryLine, slot) {
			fail("common entry_line holds no %s", slot)
		}
	}
}

type pageChecker struct {
	root    *os.Root
	common  Common
	warn    io.Writer
	write   bool
	fail    func(string, ...any)
	changes []change
}

func validatePages(pages []Page, actions, used, files map[string]bool, add func(string, string), c *pageChecker) {
	ids := map[string]bool{}
	fail := c.fail
	for _, p := range pages {
		validatePageMetadata(p, ids, actions, used, add, fail)
		name, ok := PagePath(p.File)
		if !ok {
			fail("page %s has invalid file %q", p.ID, p.File)
			continue
		}
		if path.Base(name) != p.ID+".md" {
			fail("page %s file does not match its id: %s", p.ID, p.File)
		}
		if files[name] {
			fail("page %s repeats file %s", p.ID, p.File)
			continue
		}
		files[name] = true
		c.checkFile(p, name)
	}
}

func validatePageMetadata(p Page, ids, actions, used map[string]bool, add func(string, string), fail func(string, ...any)) {
	if p.ID == "" || ids[p.ID] {
		fail("empty or duplicate page id %q", p.ID)
	}
	ids[p.ID] = true
	if strings.TrimSpace(p.Title) == "" {
		fail("page %s has empty title", p.ID)
	}
	if len(p.ReadWhen) == 0 {
		fail("page %s has empty read_when", p.ID)
	}
	for _, a := range p.ReadWhen {
		if !actions[a] {
			fail("page %s names unknown action %q", p.ID, a)
		}
		used[a] = true
	}
	for _, s := range p.Statements {
		add(s, "page "+p.ID)
	}
}

func (c *pageChecker) checkFile(p Page, name string) {
	r, fail := c.root, c.fail
	b, found, e := local.RegularFile(r, name, 0)
	if errors.Is(e, local.ErrNotRegular) {
		fail("page %s file %s is not regular", p.ID, p.File)
		return
	}
	if e == nil && !found {
		// The OS tail stays as before L-461PGG (t-10498LOQ F2): the stat error is the one RegularFile met.
		_, e = r.Lstat(name)
		if e == nil {
			e = fs.ErrNotExist
		}
	}
	if e != nil {
		fail("page %s file %s: %v", p.ID, p.File, e)
		return
	}
	if !utf8.Valid(b) {
		fail("page %s is not UTF-8", p.ID)
		return
	}
	rendered, warnings, e := renderPage(string(b), c.common, p.CriticCriteria)
	for _, w := range warnings {
		if _, err := fmt.Fprintf(c.warn, "warning: page %s: %s\n", p.ID, w); err != nil {
			c.fail("writing warning: %v", err)
		}
	}
	if e != nil {
		fail("page %s: %v", p.ID, e)
		return
	}
	if rendered == string(b) {
		return
	}
	if !c.write {
		fail("page %s generated How checked is stale; run factory pages_check --write-how-checked", p.ID)
		return
	}
	info, e := r.Lstat(name) // the mode a rewrite keeps; the read above already proved a regular file
	if e != nil {
		fail("page %s file %s: %v", p.ID, p.File, e)
		return
	}
	c.changes = append(c.changes, change{name, rendered, info.Mode().Perm()})
}

func validateCoverage(index Index, fail func(string, ...any), homes map[string][]string, expected []string, add func(string, string), used map[string]bool) {
	for _, n := range index.NotCarried {
		if strings.TrimSpace(n.Reason) == "" {
			fail("not_carried %s has empty reason", n.ID)
		}
		add(n.ID, "not_carried")
	}
	for _, id := range expected {
		if len(homes[id]) == 0 {
			fail("statement %s has no home", id)
		}
	}
	keys := make([]string, 0, len(homes))
	for id := range homes {
		keys = append(keys, id)
	}
	sort.Strings(keys)
	for _, id := range keys {
		if len(homes[id]) > 1 {
			fail("statement %s has multiple homes: %s", id, strings.Join(homes[id], ", "))
		}
	}
	for _, a := range index.Actions {
		if !used[a.ID] {
			fail("action %s is not named by any page", a.ID)
		}
	}
}

func validateFiles(r *os.Root, fail func(string, ...any), files map[string]bool) {
	entries, e := fs.ReadDir(r.FS(), "craft")
	if e != nil {
		fail("craft: %v", e)
	} else {
		for _, entry := range entries {
			name := "craft/" + entry.Name()
			if strings.HasSuffix(entry.Name(), ".md") && !entry.IsDir() && !files[name] {
				fail("page file factory/%s has no index row", name)
			}
		}
	}
}

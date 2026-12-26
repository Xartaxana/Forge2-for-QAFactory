// card: C2-1
// The index's checks and the How checked renderer: a check of the factory's own package, so a test and no part of the
// shipped program (W-691IMT item 2).

package pagescheck

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"factory/tools/local"
)

var writeHowChecked = flag.Bool("write-how-checked", false, "regenerate the How checked blocks of the craft pages")

// run validates the complete index and all pages before changing any page. Every
// error: and warning: line goes to errs, only the answer to out (S-a of t-10299PGG;
// G6 of t-10300PGG: a warning is a finding, so a failing run leaves stdout empty).
func run(root string, write bool, out, errs io.Writer) (status int) {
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
	validateIndex(index, fail)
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

func validateIndex(index Index, fail func(string, ...any)) {
	if index.Schema != "craft-pages/1" {
		fail("invalid index schema %q", index.Schema)
	}
	if len(index.Pages) == 0 {
		fail("index has no pages")
	}
	if len(index.Actions) == 0 {
		fail("index has no actions")
	}
	for _, field := range []struct{ name, value string }{
		{"entry_line", index.Common.EntryLine},
		{"command_name", index.Common.CommandName}, {"command_about", index.Common.CommandAbout},
		{"command_default place", index.Common.CommandDefault.Place}, {"command_default call", index.Common.CommandDefault.Call},
	} {
		if strings.TrimSpace(field.value) == "" {
			fail("common %s is empty", field.name)
		}
	}
	validateCommand(index.Common, fail)
}

// validateCommand is the shape of the command keys: the name and the about fill any host's head, so one line and no
// colon (a colon breaks a front-matter value); the text holds no mark; the entry line names the call and the place.
func validateCommand(c Common, fail func(string, ...any)) {
	first, _ := c.Command("")
	validateOne(first, "command_", "entry_line", fail)
	seen := map[string]bool{first.Name: true}
	for _, cmd := range c.MoreCommands {
		if seen[cmd.Name] {
			fail("common more_commands %s repeats a name", cmd.Name)
		}
		seen[cmd.Name] = true
		validateOne(cmd, "more_commands "+cmd.Name+" ", "more_commands "+cmd.Name+" entry", fail)
	}
}

func validateOne(cmd Command, at, entry string, fail func(string, ...any)) {
	for _, field := range []struct{ name, value string }{{at + "name", cmd.Name}, {at + "about", cmd.About}} {
		if strings.TrimSpace(field.value) == "" {
			fail("common %s is empty", field.name)
		}
		if strings.ContainsAny(field.value, "\r\n:") {
			fail("common %s must be one line with no colon", field.name)
		}
		// The head lines land in the printed block too: a mark in them breaks the arm's block parse.
		if mark := HeldMark(field.value); mark != "" {
			fail("common %s holds the mark %q", field.name, mark)
		}
	}
	if len(cmd.Text) == 0 {
		fail("common %stext is empty", at)
	}
	for n, line := range cmd.Text {
		if strings.TrimSpace(line) == "" || strings.ContainsAny(line, "\r\n") {
			fail("common %stext step %d must be one non-empty line", at, n+1)
		}
		if mark := HeldMark(line); mark != "" {
			fail("common %stext step %d holds the mark %q", at, n+1, mark)
		}
	}
	for _, slot := range []string{"<call>", "<command place>"} {
		if !strings.Contains(cmd.Entry, slot) {
			fail("common %s holds no %s", entry, slot)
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
		fail("page %s generated How checked is stale; run go -C factory test ./tools/pages_check -run ^TestShippedIndex$ -args -write-how-checked", p.ID)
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

var internalReference = regexp.MustCompile(`(?i)\b(?:(?:refs|slices|amend):[AD][0-9]+|(?:W|D|L|FR|AR|FH)-[0-9]+[A-Z]*|C[0-9]+-[0-9]+|(?:AGENTS|CLAUDE|COORDINATOR|BOOT|PRINCIPLES)\.md)\b|(?i)\bforge/|\b(?-i:X[1-7]|G[1-6]\.(?:[0-9]+|C|P)|D[1-4]|W1|OB\.1)\b|\b[A-Z][A-Z0-9._-]* \((?:exit|after the critic reads); [^\r\n]+\): [^\r\n]+ -- doors:`)

// renderPage validates the handwritten self-check and replaces only the generated block.
func renderPage(src string, common Common, criteria []string) (string, []string, error) {
	if err := validateRenderInput(src, common, criteria); err != nil {
		return "", nil, err
	}
	start, end, warnings, err := renderSection(src)
	if err != nil {
		return "", warnings, err
	}
	body := src[start:end]
	block, err := selfCheckEnd(body, common)
	if err != nil {
		return "", warnings, err
	}
	block, eol, err := generatedBlock(body, block)
	if err != nil {
		return "", warnings, err
	}
	return src[:start+block] + renderCriteria(common, criteria, eol) + src[end:], warnings, nil
}

func validateRenderInput(src string, common Common, criteria []string) error {
	if len(common.CriticCriteria) == 0 {
		return fmt.Errorf("missing common critic criteria")
	}
	if internalReference.MatchString(src) {
		return fmt.Errorf("page contains an internal reference")
	}
	for _, line := range append(append([]string{common.HowCheckedHead, common.SelfCheckOpen, common.SelfCheckClose}, common.CriticCriteria...), criteria...) {
		if strings.TrimSpace(line) == "" || strings.ContainsAny(line, "\r\n") || internalReference.MatchString(line) {
			return fmt.Errorf("invalid criterion or heading: %q", line)
		}
	}
	return nil
}

func renderSection(src string) (int, int, []string, error) {
	sections := make(map[string][][2]int)
	for _, pos := range pageHeading.FindAllStringIndex(src, -1) {
		name := headingName(src, pos)
		sections[name] = append(sections[name], [2]int{pos[0], pos[1]})
	}
	var warnings []string
	for _, name := range []string{"Outcome", "Craft", "Examples"} {
		if len(sections[name]) == 0 {
			warnings = append(warnings, "missing section: "+name)
		}
	}
	if len(sections["How checked"]) != 1 {
		return 0, 0, warnings, fmt.Errorf("missing or duplicate How checked section")
	}
	return sections["How checked"][0][1], sectionEnd(src, sections["How checked"][0][1]), warnings, nil
}

func selfCheckEnd(body string, common Common) (int, error) {
	lines := strings.SplitAfter(body, "\n")
	open, close, offset := -1, -1, 0
	for _, line := range lines {
		text := strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if text == common.SelfCheckOpen {
			if open >= 0 {
				return 0, fmt.Errorf("duplicate self-check opening")
			}
			open = offset
		}
		if text == common.SelfCheckClose {
			if close >= 0 {
				return 0, fmt.Errorf("duplicate self-check closing")
			}
			close = offset
		}
		offset += len(line)
	}
	if open < 0 || close <= open {
		return 0, fmt.Errorf("missing or out-of-order self-check lines")
	}
	between := body[open+len(common.SelfCheckOpen) : close]
	if !regexp.MustCompile(`(?m)^[-*] +[^ \r\n]`).MatchString(between) {
		return 0, fmt.Errorf("self-check has no bullet")
	}
	return close + len(common.SelfCheckClose), nil
}

func generatedBlock(body string, block int) (int, string, error) {
	eol := "\n"
	if strings.HasPrefix(body[block:], "\r\n") {
		eol = "\r\n"
	}
	for block < len(body) && (body[block] == '\n' || body[block] == '\r') {
		block++
	}
	rest := body[block:]
	lines := strings.Split(strings.ReplaceAll(rest, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return 0, "", fmt.Errorf("missing generated block after self-check")
	}
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "- ") {
			return 0, "", fmt.Errorf("unexpected text in generated block after self-check")
		}
	}
	return block, eol, nil
}

func renderCriteria(common Common, criteria []string, eol string) string {
	var generated strings.Builder
	generated.WriteString(common.HowCheckedHead + eol + eol)
	for _, criterion := range append(append([]string{}, common.CriticCriteria...), criteria...) {
		generated.WriteString("- " + criterion + eol)
	}
	generated.WriteString(eol)
	return generated.String()
}

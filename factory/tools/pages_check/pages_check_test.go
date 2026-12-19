// card: C2-1

package pagescheck

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

func fixture(t *testing.T) (string, Index, string) {
	t.Helper()
	root := t.TempDir()
	for _, d := range []string{"data", "craft"} {
		if err := os.Mkdir(filepath.Join(root, d), 0755); err != nil {
			t.Fatal(err)
		}
	}
	idx := Index{Schema: "craft-pages/1", Common: Common{HowCheckedHead: "Check these:", SelfCheckOpen: "Ask yourself:", SelfCheckClose: "Say what remains open.", CriticCriteria: []string{"common criterion"}, ReadWhenHead: "Read:", CriticReadWhen: "review", Rule: "rule", ManifestoGoal: "goal", PathLine: "path", EntryLine: "call <call> at <command place>", PathCollectSuffix: "collect", CommandName: "qa-x", CommandAbout: "About it.", CommandText: []string{"step one"}, CommandDefault: CommandForm{Place: "<work>/%(name)s.md", Call: "%(name)s: <request>"}}, Actions: []Action{{ID: "work", Text: "do work"}}, Pages: []Page{{ID: "one", File: "factory/craft/one.md", Title: "One", ReadWhen: []string{"work"}, Statements: []string{"refs:A1"}, CriticCriteria: []string{"page criterion"}}}}
	for _, g := range []struct {
		prefix string
		max    int
	}{{"refs:A", 38}, {"slices:A", 27}} {
		for i := 1; i <= g.max; i++ {
			id := fmt.Sprintf("%s%d", g.prefix, i)
			if id != "refs:A1" {
				idx.NotCarried = append(idx.NotCarried, NotCarried{ID: id, Reason: "elsewhere"})
			}
		}
	}
	page := "## Outcome\n\nResult.\n\n## Craft\n\nWork.\n\n## How checked\n\nAsk yourself:\n- Is it right?\nSay what remains open.\n\nCheck these:\n\n- common criterion\n- page criterion\n\n## Examples\n\nExample.\n"
	if err := os.WriteFile(filepath.Join(root, "craft/one.md"), []byte(page), 0644); err != nil {
		t.Fatal(err)
	}
	return root, idx, page
}

func save(t *testing.T, root string, idx Index) {
	t.Helper()
	b, err := json.Marshal(idx)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "data/craft-pages.yaml"), b, 0644); err != nil {
		t.Fatal(err)
	}
}

// Expected from C2-1: the index is authoritative, one field per page property.
func TestReadIndexFields(t *testing.T) {
	root, _, _ := fixture(t)
	for _, extra := range []string{"", `,"read_when":[]`, `,"Read_When":[]`, `,"unlisted":true`, `,"seeded_set":{}`} {
		raw := `{"pages":[{"read_when":["work"],"seeded_set":"set-1"` + extra + `}]}`
		if err := os.WriteFile(filepath.Join(root, "data", "craft-pages.yaml"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := ReadIndex(root)
		if (extra == "") != (err == nil) {
			t.Errorf("extra %q got %v", extra, err)
		}
	}
}

func TestRun(t *testing.T) {
	cases := []struct {
		name, want string
		edit       func(*Index, *string)
	}{
		{"valid", "", nil},
		{"bad schema", "invalid index schema", func(i *Index, p *string) { i.Schema = "wrong" }},
		{"empty header", "common read_when_head is empty", func(i *Index, p *string) { i.Common.ReadWhenHead = "" }},
		{"empty collect suffix", "common path_collect_suffix is empty", func(i *Index, p *string) { i.Common.PathCollectSuffix = "" }},
		{"command mark", "command_text step 1 holds", func(i *Index, p *string) { i.Common.CommandText = []string{"<<< command file"} }},
		{"command name empty", "common command_name is empty", func(i *Index, p *string) { i.Common.CommandName = "" }},
		{"command about colon", "command_about must be one line with no colon", func(i *Index, p *string) { i.Common.CommandAbout = "About: it." }},
		{"command about mark", "command_about holds the mark", func(i *Index, p *string) { i.Common.CommandAbout = "Runs it (light-factory entry)" }},
		{"entry names no place", "entry_line holds no <command place>", func(i *Index, p *string) { i.Common.EntryLine = "call <call>" }},
		{"empty actions", "index has no actions", func(i *Index, p *string) { i.Actions = nil }},
		{"invalid UTF-8 page", "not UTF-8", func(i *Index, p *string) { *p += string([]byte{0xff}) }},
		{"duplicate", "refs:A1 has multiple homes", func(i *Index, p *string) {
			i.NotCarried = append(i.NotCarried, NotCarried{ID: "refs:A1", Reason: "duplicate"})
		}},
		{"missing home", "refs:A1 has no home", func(i *Index, p *string) { i.Pages[0].Statements = nil }},
		{"unknown id", "unknown statement", func(i *Index, p *string) { i.Pages[0].Statements = append(i.Pages[0].Statements, "refs:A99") }},
		{"amend accepted", "", func(i *Index, p *string) { i.Pages[0].Statements = append(i.Pages[0].Statements, "amend:A21") }},
		{"amend rejected", "unknown statement", func(i *Index, p *string) { i.Pages[0].Statements = append(i.Pages[0].Statements, "amend:A99") }},
		{"empty read when", "empty read_when", func(i *Index, p *string) { i.Pages[0].ReadWhen = nil }},
		{"unknown action", "unknown action", func(i *Index, p *string) { i.Pages[0].ReadWhen = []string{"absent"} }},
		{"unused action", "not named by any page", func(i *Index, p *string) { i.Actions = append(i.Actions, Action{ID: "idle", Text: "idle"}) }},
		{"bad page path", "invalid file", func(i *Index, p *string) { i.Pages[0].File = "factory/craft/../data/one.md" }},
		{"missing page", "file factory/craft/missing.md", func(i *Index, p *string) { i.Pages[0].File = "factory/craft/missing.md" }},
		{"missing self check", "self-check", func(i *Index, p *string) { *p = strings.Replace(*p, "Ask yourself:", "", 1) }},
		{"internal criterion", "invalid criterion", func(i *Index, p *string) { i.Pages[0].CriticCriteria = []string{"refs:A1"} }},
		{"internal action", "internal reference", func(i *Index, p *string) { i.Actions[0].Text = "see forge/rules" }},
		{"embedded gate", "internal reference", func(i *Index, p *string) { *p += "OTHER.1 (exit; row_or_empty): absent -- doors: record" }},
		{"shared gate id", "internal reference", func(i *Index, p *string) { *p += "Complete X7." }},
		{"decision id", "internal reference", func(i *Index, p *string) { *p += "See D-68ROH." }},
		{"worker rules", "internal reference", func(i *Index, p *string) { *p += "See CLAUDE.md." }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, idx, page := fixture(t)
			if tc.edit != nil {
				tc.edit(&idx, &page)
			}
			save(t, root, idx)
			if err := os.WriteFile(filepath.Join(root, "craft/one.md"), []byte(page), 0644); err != nil {
				t.Fatal(err)
			}
			var out, errs bytes.Buffer
			code := Run(root, false, &out, &errs)
			if (tc.want == "" && code != 0) || (tc.want != "" && (code != 1 || !strings.Contains(errs.String(), tc.want) || out.Len() != 0)) {
				t.Fatalf("code %d stdout %q stderr %s", code, out.String(), errs.String())
			}
		})
	}
	t.Run("output failure", checkOutputFailure)
	t.Run("two pages", checkDuplicateHomes)
	t.Run("unreadable index", func(t *testing.T) {
		var out, errs bytes.Buffer
		if code := Run(t.TempDir(), false, &out, &errs); code != 1 || out.Len() != 0 || !strings.HasPrefix(errs.String(), "error: ") {
			t.Fatalf("code %d stdout %q stderr %q", code, out.String(), errs.String())
		}
	})
}

// An absent page file keeps the OS tail it had before L-461PGG (t-10498LOQ F2, review 20261219).
func TestMissingPageTail(t *testing.T) {
	root, idx, _ := fixture(t)
	idx.Pages[0].File = "factory/craft/missing.md"
	save(t, root, idx)
	var out, errs bytes.Buffer
	if code := Run(root, false, &out, &errs); code != 1 || !strings.Contains(errs.String(), "no such file or directory") {
		t.Fatalf("code %d stderr %s", code, errs.String())
	}
}

// Expected from C2-1 K2: identify both conflicting pages.
func checkDuplicateHomes(t *testing.T) {
	root, idx, page := fixture(t)
	second := idx.Pages[0]
	second.ID, second.File = "two", "factory/craft/two.md"
	idx.Pages = append(idx.Pages, second)
	save(t, root, idx)
	if err := os.WriteFile(filepath.Join(root, "craft/two.md"), []byte(page), 0644); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	if Run(root, false, &out, &errs) != 1 || !strings.Contains(errs.String(), "refs:A1 has multiple homes: page one, page two") {
		t.Fatal("duplicate not attributed to both pages", errs.String())
	}
}

func checkOutputFailure(t *testing.T) {
	root, idx, _ := fixture(t)
	save(t, root, idx)
	out, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	var errs bytes.Buffer
	if code := Run(root, false, out, &errs); code != 1 {
		t.Fatalf("output failure returned %d", code)
	}
}

func TestPagePath(t *testing.T) {
	for _, tc := range []struct {
		file, want string
		ok         bool
	}{
		{"factory/craft/test-code.md", "craft/test-code.md", true},
		{"factory/craft/.md", "", false},
		{"factory/craft/../data/x.md", "", false},
		{"factory/craft/nested/x.md", "", false},
		{`factory/craft/a\b.md`, "", false},
		{"factory/craft/-bad.md", "", false},
		{"factory/craft/a b.md", "", false},
	} {
		got, ok := PagePath(tc.file)
		if got != tc.want || ok != tc.ok {
			t.Errorf("PagePath(%q) = %q, %t", tc.file, got, ok)
		}
	}
}

func TestWriteValidationAndWarning(t *testing.T) {
	root, idx, page := fixture(t)
	idx.Pages[0].CriticCriteria = []string{"changed"}
	save(t, root, idx)
	var out, errs bytes.Buffer
	if Run(root, false, &out, &errs) != 1 || !strings.Contains(errs.String(), "stale") {
		t.Fatal(errs.String())
	}
	idx.Pages[0].ReadWhen = nil
	save(t, root, idx)
	out.Reset()
	if Run(root, true, &out, &errs) != 1 {
		t.Fatal(out.String())
	}
	b, err := os.ReadFile(filepath.Join(root, "craft/one.md"))
	if err != nil || string(b) != page {
		t.Fatal("invalid index changed page", err)
	}
	idx.Pages[0].ReadWhen = []string{"work"}
	save(t, root, idx)
	out.Reset()
	if Run(root, true, &out, &errs) != 0 {
		t.Fatal(out.String())
	}
	b, err = os.ReadFile(filepath.Join(root, "craft/one.md"))
	if err != nil {
		t.Fatal(err)
	}
	prefix := strings.Split(page, "Check these:")[0]
	if !strings.HasPrefix(string(b), prefix) || !strings.Contains(string(b), "- changed") {
		t.Fatalf("wrong regeneration: %s", b)
	}
	out.Reset()
	if Run(root, false, &out, &errs) != 0 {
		t.Fatal(out.String())
	}
	page = strings.Replace(string(b), "## Examples", "## Other", 1)
	if err = os.WriteFile(filepath.Join(root, "craft/one.md"), []byte(page), 0644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if Run(root, false, &out, &errs) != 0 || !strings.Contains(errs.String(), "warning: page one: missing section: Examples") || out.String() != "pages check: ok\n" {
		t.Fatalf("stdout %q stderr %q", out.String(), errs.String())
	}
}

func TestOutsideSymlink(t *testing.T) {
	root, idx, _ := fixture(t)
	save(t, root, idx)
	if err := os.Remove(filepath.Join(root, "craft/one.md")); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("outside"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "craft/one.md")); err != nil {
		t.Skip(err)
	}
	var out, errs bytes.Buffer
	if Run(root, true, &out, &errs) != 1 || !strings.Contains(out.String()+errs.String(), "is not regular") {
		t.Fatal(out.String(), errs.String())
	}
	b, err := os.ReadFile(outside)
	if err != nil || string(b) != "outside" {
		t.Fatal("outside file changed", err)
	}
}

func TestShippedIndex(t *testing.T) {
	var out, errs bytes.Buffer
	if Run("../..", false, &out, &errs) != 0 {
		t.Fatal(out.String())
	}
}

// Expected from C2-1 K4 and F212: a bad index cannot erase the shared block.
func TestCannotEraseCriteria(t *testing.T) {
	root, idx, page := fixture(t)
	for _, tc := range []struct{ common, page []string }{
		{nil, idx.Pages[0].CriticCriteria},
		{[]string{}, idx.Pages[0].CriticCriteria},
		{[]string{"  "}, idx.Pages[0].CriticCriteria},
		{idx.Common.CriticCriteria, []string{" "}},
	} {
		idx.Common.CriticCriteria, idx.Pages[0].CriticCriteria = tc.common, tc.page
		save(t, root, idx)
		var out, errs bytes.Buffer
		if Run(root, true, &out, &errs) != 1 || !strings.Contains(errs.String(), "page one:") {
			t.Fatal("invalid criteria accepted", errs.String())
		}
		got, err := os.ReadFile(filepath.Join(root, "craft/one.md"))
		if err != nil || string(got) != page {
			t.Fatal("failed generation rewrote the page", err)
		}
	}
}

// Expected from g2-F7 and plan section 1: ReadGateRules is the one semantic
// validator; a doubtful table is refused and names its rule, never read as
// "not built". The floor is by predicate, so renamed IDs stay valid.
func TestGateRules(t *testing.T) {
	type rows = []map[string]any
	edit := func(t *testing.T, change func(rows) rows) ([]GateRule, error) {
		root := testpkg.Package(t)
		var table map[string]any
		raw, err := os.ReadFile(filepath.Join(root, gateFile))
		if err != nil || json.Unmarshal(raw, &table) != nil {
			t.Fatal("cannot read the shipped table", err)
		}
		var list rows
		for _, r := range table["rows"].([]any) {
			list = append(list, r.(map[string]any))
		}
		table["rows"] = change(list)
		if raw, err = json.Marshal(table); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, gateFile), raw, 0600); err != nil {
			t.Fatal(err)
		}
		return ReadGateRules(root)
	}
	set := func(i int, k string, v any) func(rows) rows {
		return func(r rows) rows { r[i][k] = v; return r }
	}
	extra := func(id, when, checks string) func(rows) rows {
		return func(r rows) rows {
			return append(r, map[string]any{"id": id, "over": []string{"x"}, "when": when, "checks": checks, "owner": "data",
				"class": "presence", "debt": "d", "door": "d", "protects": "p", "origin": "o", "on_unknown": "ask"})
		}
	}
	if rules, err := edit(t, func(r rows) rows { return r }); err != nil || len(rules) != 8 || rules[7].Predicate != OnboardForm || !rules[0].Implied || rules[2].Implied {
		t.Fatal("shipped table refused or implied wrong", rules, err)
	}
	renamed := func(r rows) rows { r[0]["id"], r[1]["id"] = "L1", "L7"; return r }
	if _, err := edit(t, renamed); err != nil {
		t.Fatal("renamed IDs refused", err)
	}
	for name, c := range map[string]struct {
		change func(rows) rows
		want   string
	}{
		"X1 swapped to knowledge_outcome": {set(0, "checks", "knowledge_outcome"), "row_or_empty"},
		"a second plan_form rule":         {extra("T9", "exit", "plan_form"), "found 2"},
		"a free form at ci":               {set(2, "checks", "plan_form"), `no code checks "plan_form" at "ci"`},
		"two row_or_empty exit rules":     {extra("X9", "exit", "row_or_empty"), "found 2"},
		"rows_walk at exit":               {set(2, "when", "exit"), `"W1"`},
		"implied on a ci rule":            {set(2, "implied", true), "implied rule must run at exit"},
		"blank on_unknown":                {set(0, "on_unknown", " "), `"X1"`},
		"duplicate id":                    {set(1, "id", "X1"), "duplicate id"},
		"unknown predicate":               {set(0, "checks", "mystery"), `"mystery"`},
		"after_critic rule":               {extra("D1", "after_critic", "doc_seen"), `rule "D1"`},
		"empty over":                      {set(0, "over", []string{}), "over is empty"},
		"two-line debt":                   {set(0, "debt", "a\nb"), `"X1"`},
	} {
		if _, err := edit(t, c.change); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want error with %q, got %v", name, c.want, err)
		}
	}
}

// Expected from g2 test notes: the required-leaves tail belongs to the
// predicate, and the due line carries the data row's own debt and door.
func TestDueRuleLines(t *testing.T) {
	rules, err := ReadGateRules(testpkg.Package(t))
	if err != nil {
		t.Fatal(err)
	}
	lines, err := DueRuleLines(rules, nil, []string{"checks", "tests"})
	if err != nil || len(lines) != 2 {
		t.Fatal(lines, err)
	}
	x1 := rules[0]
	for _, want := range []string{x1.Debt, x1.Door, "; required leaves: checks, tests"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("row_or_empty line lacks %q: %s", want, lines[0])
		}
	}
	if strings.Contains(lines[1], "required leaves") || !strings.Contains(lines[1], rules[1].Debt) {
		t.Error("knowledge_outcome line wrong:", lines[1])
	}
	rules[0].ID = "L1"
	lines, err = DueRuleLines(rules, nil, []string{"checks"})
	if err != nil || !strings.HasPrefix(lines[0], "L1 ") || !strings.Contains(lines[0], "required leaves: checks") {
		t.Error("renamed rule lost its leaves:", lines)
	}
}

// ReadIndex and ReadGateRules turn an absent file into a missing-file error
// (N4 of the re-review: PackageData reports absence as found=false).
func TestMissingTables(t *testing.T) {
	root := t.TempDir()
	if _, err := ReadIndex(root); !errors.Is(err, fs.ErrNotExist) {
		t.Error("ReadIndex on a missing file:", err)
	}
	if rules, err := ReadGateRules(root); rules != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Error("ReadGateRules on a missing file:", rules, err)
	}
}

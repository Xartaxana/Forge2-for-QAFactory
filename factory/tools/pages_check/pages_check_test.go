// card: C2-1

package pagescheck

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) (string, Index, string) {
	t.Helper()
	root := t.TempDir()
	for _, d := range []string{"data", "craft"} {
		if err := os.Mkdir(filepath.Join(root, d), 0755); err != nil {
			t.Fatal(err)
		}
	}
	idx := Index{Schema: "craft-pages/1", Common: Common{HowCheckedHead: "Check these:", SelfCheckOpen: "Ask yourself:", SelfCheckClose: "Say what remains open.", CriticCriteria: []string{"common criterion"}, ReadWhenHead: "Read:", CriticReadWhen: "review", Rule: "rule", ManifestoGoal: "goal", PathLine: "path", EntryLine: "entry", PathCollectSuffix: "collect"}, Actions: []Action{{ID: "work", Text: "do work"}}, Pages: []Page{{ID: "one", File: "factory/craft/one.md", Title: "One", ReadWhen: []string{"work"}, Statements: []string{"refs:A1"}, CriticCriteria: []string{"page criterion"}}}}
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
	if Run(root, true, &out, &errs) != 1 {
		t.Fatal(out.String())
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

// Expected from C2-1 K4/K6, A27 and frame 2c: every present X rule,
// precise phase and remedy; a broken table cannot mean "not built".
func TestGateTable(t *testing.T) {
	root, _, _ := fixture(t)
	if _, err := ReadGateRules(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("missing gate table not distinguished", err)
	}
	lines, err := DueLines(nil, nil, nil)
	if err != nil || len(lines) != 1 || lines[0] != "gate rows: none yet" {
		t.Fatal(lines, err)
	}
	const row = `{"id":"D1","when":"after_critic","checks":"doc_seen","debt":"changed report","door":"restore the reviewed bytes"}`
	const prefix = `{"schema":"gate-rules/1","rows":[`
	write := func(content string) ([]GateRule, error) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, gateFile), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		return ReadGateRules(root)
	}
	for _, bad := range []string{
		"{", prefix + "]}", prefix + row + "," + row + "]}",
		prefix + strings.Replace(row, "after_critic", "later", 1) + "]}",
		prefix + strings.Replace(row, "D1", "X7", 1) + "]}",
		prefix + strings.Replace(row, "changed report", " ", 1) + "]}",
	} {
		if got, err := write(bad); got != nil || err == nil || errors.Is(err, os.ErrNotExist) {
			t.Fatal("bad table accepted or reported as absent", got, err)
		}
	}
	table := prefix + row + `,{"id":"W1","when":"ci","checks":"walk","debt":"no reader","door":"fix the stage"}`
	for i := 1; i <= 7; i++ {
		table += fmt.Sprintf(`,{"id":"X%d","when":"exit","checks":"predicate","debt":"missing row","door":"supply a row"}`, i)
	}
	rules, err := write(table + "]}")
	if err != nil {
		t.Fatal(err)
	}
	lines, err = DueLines(rules, []string{"D1"}, []string{"checks"})
	if err != nil || len(lines) != 9 || strings.Count(strings.Join(lines, "\n"), "A rule marked after the critic reads") != 1 {
		t.Fatal("wrong number of due rows or headings", lines, err)
	}
	if lines[1] != "D1 (after the critic reads; doc_seen): changed report -- doors: restore the reviewed bytes" {
		t.Fatal(lines[1])
	}
	for i := 1; i <= 7; i++ {
		if !strings.HasPrefix(lines[i+1], fmt.Sprintf("X%d (exit; predicate): missing row -- doors: supply a row", i)) {
			t.Fatal("missing implied rule", i, lines)
		}
	}
	for _, id := range []string{"absent", "W1"} {
		if got, err := DueLines(rules, []string{id}, nil); err == nil || got != nil {
			t.Fatal("bad exit silently accepted", id)
		}
	}
}

// Expected from A27 section 1 and C3-3 K1. W1 is a build check, never
// an extra stage debt. A missing, unsupported or partial table cannot pass.
func TestThinGateTable(t *testing.T) {
	rules, err := ReadGateRules("../..")
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 3 || !SupportedPilot(rules) || SupportedPilot(rules[:2]) {
		t.Fatalf("unexpected shipped rules: %+v", rules)
	}
	for i, rule := range rules {
		if !strings.Contains(rule.Door, "row") || !strings.Contains(rule.Origin, rule.ID) {
			t.Errorf("%s: no move or source in the table", rule.ID)
		}
		for _, bad := range []struct{ field, value string }{
			{"checks", "not_built"}, {"when", "stop"}, {"protects", " "}, {"owner", "other"},
		} {
			change := append([]GateRule(nil), rules...)
			switch bad.field {
			case "checks":
				change[i].Predicate = bad.value
			case "when":
				change[i].When = bad.value
			case "protects":
				change[i].Protects = bad.value
			case "owner":
				change[i].Owner = bad.value
			}
			if SupportedPilot(change) {
				t.Errorf("accepted broken %s on %s", bad.field, rule.ID)
			}
		}
	}
}

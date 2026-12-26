// card: C3-1, A27

package rows

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

func TestReadSchemaShipped(t *testing.T) {
	s, err := ReadSchema(testpkg.Package(t, "craft"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Sections["questions"].Writer != "tool" {
		t.Errorf("writer column must come from data: %+v", s.Sections["questions"])
	}
	if len(s.Empty["requirements"]) != 0 || s.Empty["runs"]["no_runs"] == "" {
		t.Errorf("a never row stays out of Empty and a kind row stays in: %v", s.Empty)
	}
}

// What a brief prints of a section, line by line; package free's briefs do not count toward this package.
func TestSectionForm(t *testing.T) {
	shipped, err := ReadSchema(testpkg.Package(t, "craft"))
	testpkg.Must(t, err)
	own := &Schema{AboutTags: []string{"x", "y"}, Empty: map[string]map[string]string{"s": {"no_s": "none here"}},
		Sections: map[string]Section{"s": {Fields: map[string]Field{
			"c": {Type: "text", KnownFrom: "about_tags"}, "b": {Type: "text", Writer: "tool"}, "a": {Type: "text"}}}}}
	for _, tc := range []struct {
		name    string
		schema  *Schema
		section string
		whole   bool // want is the whole output, not one of its lines
		want    string
	}{
		{"tool field left out, empty word", own, "s", true, "- a: text\n- c: text, x, y, or your own word\n- with nothing to say: the empty word no_s (none here)"},
		{"section the schema lacks", shipped, "nosuch", true, ""},
		{"enum", shipped, "results", false, "- result: text, one of: passed, failed, not run, unknown"},
		{"known words", shipped, "assumptions", false, "- kind: text, reading, code_intended, common_logic, other, or your own word"},
		{"known_from", shipped, "checks", false, "- scale: text, " + strings.Join(shipped.Levels, ", ") + ", or your own word"},
		{"about", shipped, "findings", false, "- about: about, a row id, a stage's id, or <tag>:<name>, the tag one of: knowledge, plan, onboard, file"},
		{"obligation", shipped, "links", false, "- obligation: obligation, <check id>.<number of the item of its `then`>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.schema.SectionForm(tc.section, false)
			if tc.whole && got != tc.want || !tc.whole && !slices.Contains(strings.Split(got, "\n"), tc.want) {
				t.Errorf("want %q, got %q", tc.want, got)
			}
		})
	}
}

// Expected from the story critic's spec, 4.2: a critic's field is in a critic's form alone, its words closed; a section's
// writer is never a critic.
func TestCriticFieldForm(t *testing.T) {
	shipped, err := ReadSchema(testpkg.Package(t, "craft"))
	testpkg.Must(t, err)
	const mark = "- mark: text, one of: open, fixed, travels, note"
	critic, performer := shipped.SectionForm("findings", true), shipped.SectionForm("findings", false)
	if !slices.Contains(strings.Split(critic, "\n"), mark) || strings.Contains(performer, "- mark") {
		t.Error("critic:", critic, "performer:", performer)
	}
	findings := shipped.Sections["findings"]
	findings.Writer = "critic"
	shipped.Sections["findings"] = findings
	if err := shipped.checkSection("findings", map[string]bool{}, map[string]bool{"sources": true}); err == nil {
		t.Error("a section a critic writes passed")
	}
}

// Every input is an adversarial edit of the shipped tables; each errs toward refusal.
func TestReadSchema(t *testing.T) {
	root := testpkg.Package(t, "craft")
	never := `{"section": "requirements", "never": "a story names at least one requirement; requirements are derived even with no acceptance criteria"}`
	for _, tc := range []struct{ name, file, re, with, want string }{
		{"all prefixes R", "record-schema", `"prefix": "[A-Z]+"`, `"prefix": "R"`, "invalid name, prefix"},
		{"unknown ref target", "record-schema", `"refs:requirements"`, `"ref:nosuch"`, "invalid field"},
		{"known_from naming no list", "record-schema", `"known_from": "levels"`, `"known_from": "nosuch"`, "invalid field"},
		{"blank known word", "record-schema", `"known": \["reading"`, `"known": [" "`, "invalid field"},
		{"known beside known_from", "record-schema", `"known_from": "levels"`, `"known": ["x"], "known_from": "levels"`, "invalid field"},
		{"unknown from_stage", "record-schema", `"from_stage": "sources"`, `"from_stage": "nowhere"`, "invalid field"},
		{"no about_tags", "record-schema", `"about_tags": \[[^\]]*\],`, ``, "about_tags"},
		{"empty about_tags", "record-schema", `"about_tags": \[[^\]]*\]`, `"about_tags": []`, "about_tags"},
		{"blank about tag", "record-schema", `"about_tags": \["knowledge"`, `"about_tags": [" "`, "about_tags"},
		{"repeated about tag", "record-schema", `"about_tags": \["knowledge"`, `"about_tags": ["plan", "knowledge"`, "about_tags"},
		{"section writer other", "record-schema", `"writer": "tool",\s+"fields"`, `"writer": "other", "fields"`, "invalid name, prefix, writer"},
		{"field writer other", "record-schema", `"writer": "tool", "readers"`, `"writer": "other", "readers"`, "invalid field"},
		{"wrong outcomes schema", "empty-outcomes", `empty-outcomes/1`, `empty-outcomes/2`, "expected empty-outcomes/1"},
		{"repeated never row", "empty-outcomes", `"rows": \[`, `"rows": [` + never + `,`, "invalid or repeated never row"},
		{"required section not in the schema", "stages", `"understanding"`, `"nosuch"`, "missing section nosuch"},
		{"unknown section row", "empty-outcomes", `"rows": \[`, `"rows": [{"kind": "no_x", "section": "nosuch", "words": "x"},`, "unknown section"},
		{"kind never", "empty-outcomes", `"kind": "no_runs"`, `"kind": "never"`, "invalid or repeated section/kind"},
		{"kind and never in one row", "empty-outcomes", `\{"section": "sources", "never"`, `{"kind": "no_sources", "words": "x", "section": "sources", "never"`, "never row"},
		{"never row beside an empty row", "empty-outcomes", `"rows": \[`, `"rows": [{"kind": "no_requirements", "section": "requirements", "words": "none"},`, "both a never row and an empty row"},
		{"required section with no home", "empty-outcomes", `\Q` + never + `\E,`, ``, "needs one empty outcome or one never row"},
		{"blank never reason", "empty-outcomes", `"never": "the request itself is a source"`, `"never": " "`, "never row"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mutate(t, filepath.Join(root, "data", tc.file+".yaml"), sub(tc.re, tc.with))
			s, err := ReadSchema(root)
			if s != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want a refusal naming %q, got %v", tc.want, err)
			}
		})
	}
}

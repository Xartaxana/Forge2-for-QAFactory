// card: C3-1, A27

package rows

import (
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/testpkg"
)

func TestReadSchemaShipped(t *testing.T) {
	s, err := ReadSchema(testpkg.Package(t, "craft"))
	if err != nil {
		t.Fatal(err)
	}
	if s.FreeRoute != "none" || s.Sections["questions"].Writer != "tool" || s.Sections["notes"].Prefix != "NOTE" {
		t.Errorf("free route, writer column and notes section must come from data: %+v", s.FreeRoute)
	}
	if len(s.Empty["requirements"]) != 0 || s.Empty["runs"]["no_runs"] == "" {
		t.Errorf("a never row stays out of Empty and a kind row stays in: %v", s.Empty)
	}
}

// Every input is an adversarial edit of the shipped tables; each errs toward refusal.
func TestReadSchema(t *testing.T) {
	root := testpkg.Package(t, "craft")
	never := `{"section": "requirements", "never": "a story names at least one requirement; requirements are derived even with no acceptance criteria"}`
	for _, tc := range []struct{ name, file, re, with, want string }{
		{"all prefixes R", "record-schema", `"prefix": "[A-Z]+"`, `"prefix": "R"`, "invalid name, prefix"},
		{"unknown ref target", "record-schema", `"refs:requirements"`, `"ref:nosuch"`, "invalid field"},
		{"unknown from_stage", "record-schema", `"from_stage": "sources"`, `"from_stage": "nowhere"`, "invalid field"},
		{"free route is a route", "record-schema", `"free_route": "none"`, `"free_route": "story"`, "free_route"},
		{"no free route", "record-schema", `"free_route": "none",`, ``, "free_route"},
		{"writer other", "record-schema", `"writer": "tool"`, `"writer": "other"`, "writer"},
		{"writer tool on the free route", "record-schema", `"prefix": "NOTE",`, `"prefix": "NOTE", "writer": "tool",`, "writer tool on notes"},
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

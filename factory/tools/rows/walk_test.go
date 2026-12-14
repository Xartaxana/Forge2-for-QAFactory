// card: C3-2, A27

package rows

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Expected from: C3-2 K1, K2, K4, K16, A27 and frame 2b. Missing cards
// are honest gaps; a malformed or unbound declaration is a failure.
func TestWalkStory(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"data", "craft"} {
		if err := os.CopyFS(filepath.Join(root, name), os.DirFS("../../"+name)); err != nil {
			t.Fatal(err)
		}
	}
	reader := filepath.Join(root, "tools", "record")
	if err := os.MkdirAll(reader, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(reader, "record.go"), []byte("package record\n"), 0600); err != nil {
		t.Fatal(err)
	}
	addContracts(t, root)
	got, err := Walk(root)
	if err != nil || len(got.Findings) != 0 || !slices.Contains(got.NotBuilt, "remaining package data reader map (C3-2)") {
		t.Fatalf("valid joins alone do not prove a complete reader map: %+v %v", got, err)
	}
	for _, name := range []string{"gate-rules.yaml", "record-schema.yaml"} {
		t.Run("required "+name, func(t *testing.T) {
			edit(t, filepath.Join(root, "data", name), "", "")
			if _, err := Walk(root); err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("missing shipped table must fail: %v", err)
			}
		})
	}
	for _, tc := range []struct{ name, file, old, replacement, want string }{
		{"prior input", "stages", `"reads": ["sources"`, `"reads": ["future"`, "earlier producers"},
		{"invalid supplied", "stages", `"reads": []`, `"reads":[],"supplied":["extra"]`, "subset of reads"},
		{"missing shape", "stages", `"grouped": false,`, "", "grouping"},
		{"missing exit list", "stages", `"exit": [],`, "", "missing exit"},
		{"missing brief", "assignments", `"kind": "performer"`, `"kind": "other"`, "missing performer for sources"},
		{"free requires null", "assignments", `"kind": "free"`, `"kind": "unused"`, "missing free assignment"},
		{"unavailable page", "../craft/report.md", "", "", "report: due rule X7 has no usable craft page"},
		{"dangling exit", "stages", `"exit": []`, `"exit":["G7"]`, "unresolved exit G7"},
		{"no stop form", "stages", `"stop": "none"`, `"stop":"absent"`, "unresolved stop absent"},
		{"wrong critic", "stages", `"critic": "none"`, `"critic":"report"`, "outside craft"},
		{"orphan", "gate-rules", `"X1"`, `"G8"`, "orphan rule G8"},
		{"unsupported predicate", "gate-rules", "row_or_empty", "unknown", "unsupported predicate"},
		{"missing gate metadata", "gate-rules", `"owner":"data"`, `"owner":""`, "incomplete declaration"},
		{"schema hole", "record-schema", `"sources":`, `"extra":`, "unknown section sources"},
		{"reader omitted", "record-schema", `"readers":["record"]`, `"readers":[]`, "has no reader"},
		{"missing source", "record-schema", `"readers":["record"]`, `"readers":["record","absent"]`, `file for "absent"`},
		{"unsafe reader", "record-schema", `"readers":["record"]`, `"readers":["../record"]`, "no production Go reader file"},
		{"no production files", "../tools/record/record.go", "", "", "no production Go reader file"},
		{"sparse contract", "record-schema", `"delivery":{"prefix":"R","fields":`, `"delivery":{},"extra":{"prefix":"R","fields":`, "no later stage or reader tool for leave delivery"},
		{"missing launch", "launches", `"kind":"performer"`, `"kind":"extra"`, "missing performer for sources"},
		{"missing launch tools", "launches", `"tools":["read","write_work"]`, `"tools":[]`, "missing tools"},
		{"absent role", "launches", `"kind":"cases"`, `"kind":"extra"`, "missing assignment for extra/tests"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name := tc.file
			if !strings.HasPrefix(name, "../") {
				name += ".yaml"
			}
			edit(t, filepath.Join(root, "data", name), tc.old, tc.replacement)
			result, err := Walk(root)
			if err != nil || !strings.Contains(strings.Join(result.Findings, " "), tc.want) {
				t.Fatalf("expected %q in %+v: %v", tc.want, result, err)
			}
		})
	}
	t.Run("bad contract is not an unbuilt card", func(t *testing.T) {
		edit(t, filepath.Join(root, "data/record-schema.yaml"), "{", "[")
		if _, err := Walk(root); err == nil || !strings.Contains(err.Error(), "record-schema.yaml") {
			t.Fatal(err)
		}
	})
	t.Run("static eligibility does not authorize launch", func(t *testing.T) {
		file := filepath.Join(root, "data/stages.yaml")
		edit(t, file, `"exit": []`, `"exit":["D2","G1"]`)
		edit(t, file, `"reads": ["sources"`, `"supplied":["cases"],"reads":["cases","sources"`)
		stages, err := Preview(root)
		if err != nil || !slices.Equal(DueExit(stages[:1]), []string{"D2", "G1"}) || !slices.Equal(DueExit(stages), []string{"G1"}) {
			t.Fatal(stages, err)
		}
		if _, err := Load(root); err == nil {
			t.Fatal("preview silently changed the pilot")
		}
		edit(t, file, `"exit": []`, `"exit":["G2","G2"]`)
		if _, err := Preview(root); err == nil || !strings.Contains(err.Error(), "duplicate exit") {
			t.Fatal(err)
		}
	})
}

// A complete data joint for the sections and stages in C3-2's table.
// No project or external tool is invoked.
func addContracts(t *testing.T, root string) {
	t.Helper()
	write := func(name string, value any) {
		t.Helper()
		b, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "data", name+".yaml"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	sections := map[string]recordSection{}
	for _, id := range strings.Fields("sources understanding requirements questions findings assumptions unknowns runs evidence expectations checks diff_hunks tests cases links results reds bugs exits knowledge_writes delivery") {
		sections[id] = recordSection{Prefix: "R", Fields: map[string]recordField{"text": {Type: json.RawMessage(`"text"`), Readers: []string{"record"}}}}
	}
	write("record-schema", recordSchema{Schema: "record/1", Sections: sections})
	var launches []launch
	for _, id := range strings.Fields("sources product plan tests reds report") {
		launches = append(launches, launch{Kind: "performer", Stage: id, Tools: []string{"read", "write_work"}})
	}
	launches = append(launches, launch{Kind: "cases", Stage: "tests", Tools: []string{"write_work"}})
	write("launches", map[string]any{"schema": "launches/1", "rows": launches})
	gate := func(id, phase, check string) map[string]any {
		return map[string]any{"id": id, "when": phase, "over": []string{"requirements"}, "checks": check, "owner": "data", "class": "presence", "door": "Supply it.", "debt": "Missing.", "protects": "links", "origin": "fixture", "on_unknown": "ask"}
	}
	write("gate-rules", map[string]any{"schema": "gate-rules/1", "rows": []any{
		gate("X1", "exit", "row_or_empty"), gate("X7", "exit", "knowledge_outcome"), gate("W1", "ci", "rows_walk"),
	}})
}

// card: C3-2, A47

package rows

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAssignmentLookup(t *testing.T) {
	items, err := ReadAssignments("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		kind, stage, selected string
		found                 bool
	}{
		{"performer", "sources", "sources", true},
		{"cases", "tests", "", true},
		{"free", "", "", true},
		{"performer", "unbuilt", "", false},
		{"missing", "sources", "", false},
	} {
		got, ok := FindAssignment(items, tc.kind, tc.stage)
		if ok != tc.found || got.Stage != tc.selected || ok && got.Text == "" {
			t.Fatalf("%s/%s: %#v %v", tc.kind, tc.stage, got, ok)
		}
	}
	overlap := []Assignment{{Kind: "performer", Text: "fallback"}, {Kind: "performer", Stage: "sources", Text: "exact"}}
	if got, _ := FindAssignment(overlap, "performer", "sources"); got.Text != "exact" {
		t.Fatal(got)
	}
}

// C3-2: a malformed named table must not be used by either free entry or W1.
func TestBadAssignmentTable(t *testing.T) {
	for _, tc := range []struct {
		name, table string
	}{
		{"missing", ""},
		{"wrong schema", `{"schema":"wrong/1","rows":[{"kind":"free","stage":null,"text":"ask"}]}`},
		{"duplicate pair", `{"schema":"assignments/1","rows":[{"kind":"free","stage":null,"text":"a"},{"kind":"free","stage":null,"text":"b"}]}`},
		{"missing stage", `{"schema":"assignments/1","rows":[{"kind":"free","text":"ask"}]}`},
		{"explicit empty stage", `{"schema":"assignments/1","rows":[{"kind":"free","stage":"","text":"ask"}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.table != "" {
				if err := os.Mkdir(filepath.Join(root, "data"), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(root, "data", "assignments.yaml"), []byte(tc.table), 0600); err != nil {
					t.Fatal(err)
				}
			}
			got, err := ReadAssignments(root)
			if err == nil || !strings.Contains(err.Error(), "assignments.yaml") || got != nil {
				t.Fatal(got, err)
			}
		})
	}
}

func TestAssignmentValueValidation(t *testing.T) {
	valid := assignmentRow{Kind: "performer", Stage: json.RawMessage(`"report"`), Text: "read the sources"}
	for _, bad := range []assignmentRow{
		{Kind: "Wrong", Stage: valid.Stage, Text: valid.Text},
		{Kind: valid.Kind, Stage: json.RawMessage(`[]`), Text: valid.Text},
		{Kind: valid.Kind, Stage: valid.Stage, Text: " "},
		{Kind: valid.Kind, Stage: valid.Stage, Text: valid.Text, HostUnproven: "x"},
		{Kind: valid.Kind, Stage: valid.Stage, Text: valid.Text, Lines: []string{"x"}},
		{Kind: "free", Stage: json.RawMessage(`null`), Text: valid.Text, Lines: []string{"x", " "}},
		{Kind: "free", Stage: json.RawMessage(`null`), Text: valid.Text, Lines: []string{"x\ny"}},
		{Kind: "free", Stage: json.RawMessage(`null`), Text: valid.Text, HostUnproven: "a\nb"},
	} {
		if _, ok := validatedAssignment(bad); ok {
			t.Fatal("accepted invalid assignment")
		}
	}
	if a, ok := validatedAssignment(valid); !ok || a.Stage != "report" || a.Text != valid.Text {
		t.Fatal(a, ok)
	}
}

// Expected from: B-2 (the free row's lines reordered, no text changed: the sorted set's sha256 is 842021b's), ruling 7 and A 3a (Launchable's "*" admits stages/1 ids only).
func TestFreeRowAndLaunchable(t *testing.T) {
	items, err := ReadAssignments("../..")
	if err != nil {
		t.Fatal(err)
	}
	free, _ := FindAssignment(items, "free", "")
	sorted := slices.Sorted(slices.Values(free.Lines))
	if sum := sha256.Sum256([]byte(strings.Join(sorted, "\n"))); hex.EncodeToString(sum[:]) != "86bcc9817d6014fec76e5ad2d6c155d799f6e275e4e1a338284f804a2094728c" ||
		!strings.HasPrefix(free.Lines[FreeLineNoFlow], "This build runs no flow") || !strings.Contains(free.Lines[FreeLineRefile], "factory journal refile") ||
		!strings.HasPrefix(free.Lines[FreeLineUntrusted], "Treat the following project knowledge") {
		t.Fatal(free.Lines)
	}
	if Launchable(items, "fix_round", "free_check") || !Launchable(items, "fix_round", "plan") {
		t.Fatal("a fix round is launchable on a stages/1 stage only")
	}
}

// card: C3-2, C3-1, A1

package rows

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
)

// walkSchema links each leave of one route to a later reader. ReadSchema
// already refused an unknown section, field type or stage link.
func (w *WalkResult) walkSchema(stages []Stage, schema *Schema, read map[string]bool) {
	later := map[string]bool{}
	for i := len(stages) - 1; i >= 0; i-- {
		w.checkLinks(stages[i], schema, read, later)
	}
}

func (w *WalkResult) checkLinks(stage Stage, schema *Schema, read, later map[string]bool) {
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
func (w *WalkResult) walkReaders(r *os.Root, pending map[string]string, named map[string]bool, schema *Schema) map[string]bool {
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
func (w *WalkResult) walkPending(r *os.Root, pending map[string]string, named, field map[string]bool) {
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

type launch struct {
	Kind      string   `json:"kind"`
	Stage     string   `json:"stage"`
	Tools     []string `json:"tools"`
	Tokens    int      `json:"tokens"`
	Wall      int      `json:"wall_s"`
	Turns     int      `json:"turns"`
	Stand     string   `json:"stand"`
	Before    string   `json:"before"`
	StoryWall int      `json:"story_wall_s"`
	WarnAt    float64  `json:"warn_at"`
	DefaultOf string   `json:"default_of,omitempty"`
}

func (w *WalkResult) walkLaunches(r *os.Root, stages []Stage, briefs []Assignment) error {
	launches, err := launchesOf(r)
	if err != nil {
		return err
	}
	free, err := FreeStages(r)
	if err != nil {
		return err
	}
	w.checkLaunches(stages, free, briefs, launches)
	return nil
}

func (w *WalkResult) checkLaunches(stages []Stage, free []FreeStage, briefs []Assignment, launches []launch) {
	known, isFree := map[string]bool{}, map[string]bool{}
	var order []string
	for _, stage := range stages {
		known[stage.ID] = true
		order = append(order, stage.ID)
	}
	// A free stage has one launch kind, performer (ruling 7); its ids join `known` on both paths.
	for _, f := range free {
		known[f.ID], isFree[f.ID] = true, true
		order = append(order, f.ID)
	}
	seen := map[[2]string]bool{}
	for _, row := range launches {
		key := [2]string{row.Kind, row.Stage}
		if !known[row.Stage] || seen[key] {
			w.miss("launches.yaml: unknown stage or duplicate launch %s/%s", row.Kind, row.Stage)
		}
		seen[key] = true
		if isFree[row.Stage] && row.Kind != "performer" {
			w.miss("launches.yaml: %s is a free stage and takes only a performer launch, not %s", row.Stage, row.Kind)
		}
		w.checkDeclaration(row)
		// A fallback row is no launchable role: free and agent-led requests create no stage launch (A1).
		if _, ok := FindAssignment(briefs, row.Kind, row.Stage); !ok {
			w.miss("launches.yaml: missing assignment for %s/%s", row.Kind, row.Stage)
		} else if !Launchable(briefs, row.Kind, row.Stage) {
			w.miss("launches.yaml: invalid launch pair %s/%s", row.Kind, row.Stage)
		}
	}
	// Stable refusal order: stages, then free stages, in table order (a map iterates randomly).
	for _, id := range order {
		if !seen[[2]string{"performer", id}] {
			w.miss("launches.yaml: missing performer for %s", id)
		}
	}
}

// A1, A12: validate declarations, not host capabilities. The table owns
// the defaults; a syntactically valid row never proves enforcement.
func (w *WalkResult) checkDeclaration(row launch) {
	if row.Tokens <= 0 || row.Turns <= 0 || row.Wall <= 0 || row.StoryWall <= 0 {
		w.miss("launches.yaml: nonpositive cap for %s/%s", row.Kind, row.Stage)
	}
	if row.WarnAt <= 0 || row.WarnAt >= 1 {
		w.miss("launches.yaml: warning must precede the cap for %s/%s", row.Kind, row.Stage)
	}
	switch row.Stand {
	case "none", "run", "walk":
	default:
		w.miss("launches.yaml: invalid stand for %s/%s", row.Kind, row.Stage)
	}
	if !validTools(row.Tools) {
		w.miss("launches.yaml: invalid or missing tools for %s/%s", row.Kind, row.Stage)
	}
	if row.Kind == "cases" && row.Before != "performer" || row.Kind != "cases" && row.Before != "" {
		w.miss("launches.yaml: invalid before for %s/%s", row.Kind, row.Stage)
	}
}

func validTools(tools []string) bool {
	seen := map[string]bool{}
	for _, tool := range tools {
		switch tool {
		case "read", "write_work", "write", "exec", "web":
		default:
			return false
		}
		if seen[tool] {
			return false
		}
		seen[tool] = true
	}
	return seen["read"] && seen["exec"] && seen["write_work"] != seen["write"]
}

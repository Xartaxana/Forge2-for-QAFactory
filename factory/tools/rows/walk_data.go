// card: C3-2, C3-1, A1

package rows

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"factory/tools/local"
)

// Missing cards are different from configured but unreadable contracts.
// Never follow a dangling link and misreport the table as not built.
func optional(r *os.Root, name string, into any) (bool, error) {
	file := "data/" + name + ".yaml"
	info, err := r.Lstat(file)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s: expected a regular file", file)
	}
	data, err := r.ReadFile(file)
	if err == nil {
		err = local.DecodeJSON(data, into)
	}
	if err != nil {
		return false, fmt.Errorf("%s: %w", file, err)
	}
	return true, nil
}

// W1 follows the schema's field-to-tool links. Field values and their
// interpretation belong to the record writer, not to this build check.
type recordField struct {
	Type      json.RawMessage `json:"type"`
	Enum      json.RawMessage `json:"enum"`
	EnumFrom  string          `json:"enum_from"`
	FromStage json.RawMessage `json:"from_stage"`
	Readers   []string        `json:"readers"`
	DefaultOf string          `json:"default_of,omitempty"`
}

type recordSection struct {
	Prefix    string                 `json:"prefix"`
	Fields    map[string]recordField `json:"fields"`
	DefaultOf string                 `json:"default_of,omitempty"`
}

type recordSchema struct {
	Schema    string                   `json:"schema"`
	Header    json.RawMessage          `json:"header"`
	Sections  map[string]recordSection `json:"sections"`
	DefaultOf string                   `json:"default_of,omitempty"`
	Levels    []string                 `json:"levels"`
}

func readSchema(r *os.Root) (recordSchema, error) {
	var schema recordSchema
	built, err := optional(r, "record-schema", &schema)
	if err != nil {
		return schema, fmt.Errorf("record-schema.yaml (C3-1): %w", err)
	}
	if !built || schema.Schema != "record/1" || len(schema.Sections) == 0 {
		return schema, errors.New("record-schema.yaml (C3-1): expected record/1 with sections")
	}
	return schema, nil
}

func (w *WalkResult) walkSchema(r *os.Root, stages []Stage) error {
	schema, err := readSchema(r)
	if err != nil {
		return err
	}
	read := w.fieldReaders(r, schema.Sections)
	later := map[string]bool{}
	for i := len(stages) - 1; i >= 0; i-- {
		w.checkLinks(stages[i], schema, read, later)
	}
	return nil
}

func (w *WalkResult) checkLinks(stage Stage, schema recordSchema, read, later map[string]bool) {
	for _, section := range slices.Concat(stage.Required, stage.Optional) {
		if _, ok := schema.Sections[section]; !ok {
			w.miss("record-schema.yaml: %s leaves unknown section %s", stage.ID, section)
		}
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

func (w *WalkResult) fieldReaders(r *os.Root, sections map[string]recordSection) map[string]bool {
	read := map[string]bool{}
	for section, def := range sections {
		if len(def.Fields) == 0 {
			w.miss("record-schema.yaml: %s has no documented fields", section)
		}
		for field, contract := range def.Fields {
			if len(contract.Readers) == 0 {
				w.miss("record-schema.yaml: %s.%s has no reader", section, field)
			}
			for _, name := range contract.Readers {
				if !readerFile(r, name) {
					w.miss("record-schema.yaml: %s.%s has no production Go reader file for %q", section, field, name)
					continue
				}
				read[section] = true
			}
		}
	}
	return read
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
	var table struct {
		Schema string   `json:"schema"`
		Rows   []launch `json:"rows"`
	}
	built, err := optional(r, "launches", &table)
	if err != nil {
		return fmt.Errorf("launches.yaml (A1): %w", err)
	}
	if !built {
		return errors.New("launches.yaml (A1): required package table is missing")
	}
	if table.Schema != "launches/1" || len(table.Rows) == 0 {
		return errors.New("launches.yaml (A1): expected launches/1 with rows")
	}
	w.checkLaunches(stages, briefs, table.Rows)
	return nil
}

func (w *WalkResult) checkLaunches(stages []Stage, briefs []Assignment, launches []launch) {
	known := map[string]bool{}
	for _, stage := range stages {
		known[stage.ID] = true
	}
	seen := map[[2]string]bool{}
	for _, row := range launches {
		key := [2]string{row.Kind, row.Stage}
		if !known[row.Stage] || seen[key] {
			w.miss("launches.yaml: unknown stage or duplicate launch %s/%s", row.Kind, row.Stage)
		}
		seen[key] = true
		if !row.validPair() {
			w.miss("launches.yaml: invalid launch pair %s/%s", row.Kind, row.Stage)
		}
		w.checkDeclaration(row)
		if _, ok := FindAssignment(briefs, row.Kind, row.Stage); !ok {
			w.miss("launches.yaml: missing assignment for %s/%s", row.Kind, row.Stage)
		}
	}
	for _, s := range stages {
		if !seen[[2]string{"performer", s.ID}] {
			w.miss("launches.yaml: missing performer for %s", s.ID)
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

// A1 distinguishes an assignment fallback from a launchable role. In
// particular, free and agent-led requests do not create a stage launch.
func (row launch) validPair() bool {
	switch row.Kind {
	case "performer", "fix_round":
		return true // the stage itself must also be on the route
	case "critic":
		return row.Stage == "plan" || row.Stage == "tests" || row.Stage == "report"
	case "cases":
		return row.Stage == "tests" || row.Stage == "report"
	case "delivery":
		return row.Stage == "report"
	case "explore":
		return row.Stage == "reds"
	}
	return false
}

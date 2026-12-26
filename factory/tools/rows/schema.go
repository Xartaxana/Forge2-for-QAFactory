// card: C3-1, A27

package rows

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"factory/tools/local"
)

// Field is one record-schema field. Readers are tool names, never code.
type Field struct {
	Type string   `json:"type"`
	Enum []string `json:"enum,omitempty"`
	// An open field's known words, printed to whoever writes it: a list, or the name of a list at the schema's top. Only a
	// critic's `mark` is compared with them, at the write (record.MayWrite).
	Known     []string `json:"known,omitempty"`
	KnownFrom string   `json:"known_from,omitempty"`
	Readers   []string `json:"readers"`
	FromStage string   `json:"from_stage"`
	DefaultOf string   `json:"default_of,omitempty"`
	// Writer "tool" marks a field code writes: a caller's value is refused and no brief offers it. Writer "critic" marks one
	// only a critic's step writes, offered in its brief alone.
	Writer string `json:"writer,omitempty"`
}

// Section is one row family. Writer "tool" marks a section only a tool
// writes, so a caller's row for it is refused (P13: provenance).
type Section struct {
	Prefix    string           `json:"prefix"`
	Writer    string           `json:"writer,omitempty"`
	Fields    map[string]Field `json:"fields"`
	DefaultOf string           `json:"default_of,omitempty"`
}

// Schema is the one reading of record-schema.yaml and empty-outcomes.yaml.
// Empty maps section -> kind -> words and holds no never row, so no empty
// outcome can be allowed for a section that must always have a row.
type Schema struct {
	Schema    string                       `json:"schema"`
	Header    map[string]string            `json:"header"`
	Levels    []string                     `json:"levels"`
	AboutTags []string                     `json:"about_tags"`
	DefaultOf string                       `json:"default_of,omitempty"`
	Sections  map[string]Section           `json:"sections"`
	Empty     map[string]map[string]string `json:"-"`
}

// EmptyOutcome is a kind row {kind, section, words} or a never row
// {section, never: <reason>}. A null element decodes to a zero struct,
// which no branch accepts.
type EmptyOutcome struct {
	Kind      string `json:"kind"`
	Section   string `json:"section"`
	Words     string `json:"words"`
	Never     string `json:"never"`
	DefaultOf string `json:"default_of,omitempty"`
}

var rowPrefix = regexp.MustCompile(`^[A-Z][A-Z0-9]*$`)

// ReadSchema errs toward refusal: any doubt is an error naming the file.
func ReadSchema(root string) (schema *Schema, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	var s Schema
	var outcomes struct {
		Schema string         `json:"schema"`
		Rows   []EmptyOutcome `json:"rows"`
	}
	for _, in := range []struct {
		file string
		into any
	}{{"record-schema", &s}, {"empty-outcomes", &outcomes}} {
		found, err := local.PackageData(r, "data/"+in.file+".yaml", in.into)
		if err == nil && !found {
			err = os.ErrNotExist
		}
		if err != nil {
			return nil, fmt.Errorf("%s.yaml (C3-1): %w", in.file, err)
		}
	}
	routes, err := readRoutes(r)
	if err != nil {
		return nil, err
	}
	if err := s.check(routes); err != nil {
		return nil, fmt.Errorf("record-schema.yaml (C3-1): %w", err)
	}
	if outcomes.Schema != "empty-outcomes/1" {
		return nil, errors.New("empty-outcomes.yaml (C3-1): expected empty-outcomes/1")
	}
	if err := s.bindEmpty(outcomes.Rows, allStages(routes)); err != nil {
		return nil, fmt.Errorf("empty-outcomes.yaml (C3-1): %w", err)
	}
	return &s, nil
}

func (s *Schema) check(routes map[string][]Stage) error {
	if err := s.checkTags(); err != nil {
		return err
	}
	if s.Schema != "record/2" || len(s.Levels) == 0 || len(s.Header) == 0 || len(s.Sections) == 0 {
		return errors.New("expected record/2 with a header, levels and sections")
	}
	stages := map[string]bool{}
	for _, stage := range allStages(routes) {
		stages[stage.ID] = true
	}
	seen := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(s.Sections)) {
		if err := s.checkSection(name, seen, stages); err != nil {
			return err
		}
	}
	return nil
}

// checkTags: the tags a tagged about may carry are factory vocabulary, one
// row of the schema, so no tool keeps its own literal list (L-460PGG).
func (s *Schema) checkTags() error {
	if len(s.AboutTags) == 0 {
		return errors.New("about_tags is absent or empty")
	}
	seen := map[string]bool{}
	for _, tag := range s.AboutTags {
		if strings.TrimSpace(tag) == "" || seen[tag] {
			return fmt.Errorf("about_tags has a blank or repeated tag %q", tag)
		}
		seen[tag] = true
	}
	return nil
}

func (s *Schema) checkSection(name string, seen, stages map[string]bool) error {
	section := s.Sections[name]
	if !identifier.MatchString(name) || !rowPrefix.MatchString(section.Prefix) || seen[section.Prefix] ||
		len(section.Fields) == 0 || section.Writer != "" && section.Writer != "tool" {
		return fmt.Errorf("invalid name, prefix, writer or fields for %s", name)
	}
	seen[section.Prefix] = true
	for _, field := range slices.Sorted(maps.Keys(section.Fields)) {
		def := section.Fields[field]
		if !s.validField(def, stages) {
			return fmt.Errorf("invalid field %s.%s: type, readers, from_stage, known words or writer", name, field)
		}
	}
	return nil
}

func (s *Schema) validField(def Field, stages map[string]bool) bool {
	if !stages[def.FromStage] || len(def.Readers) == 0 || !s.validKnown(def) || !slices.Contains([]string{"", "tool", "critic"}, def.Writer) {
		return false
	}
	kind, section, linked := strings.Cut(def.Type, ":")
	switch kind {
	case "text", "list", "about", "obligation", "path":
		return !linked
	case "ref", "refs":
		return section == "*" || s.Sections[section].Prefix != ""
	}
	return false
}

// validKnown: one source of known words, none blank, and a named list that exists.
func (s *Schema) validKnown(def Field) bool {
	lists := map[string][]string{"levels": s.Levels, "about_tags": s.AboutTags}
	blank := slices.ContainsFunc(def.Known, func(word string) bool { return strings.TrimSpace(word) == "" })
	return !blank && (def.KnownFrom == "" || def.Known == nil && len(lists[def.KnownFrom]) > 0)
}

// bindEmpty fills Empty and demands, for every required section of every
// stage, one declared empty home: a kind row or a never row (F-d).
func (s *Schema) bindEmpty(rows []EmptyOutcome, stages []Stage) error {
	never, err := s.emptyRows(rows)
	if err != nil {
		return err
	}
	return s.checkHomes(stages, never)
}

func (s *Schema) emptyRows(rows []EmptyOutcome) (never map[string]bool, err error) {
	s.Empty = map[string]map[string]string{}
	never = map[string]bool{}
	for _, row := range rows {
		if _, ok := s.Sections[row.Section]; !ok {
			return nil, fmt.Errorf("unknown section %q", row.Section)
		}
		if err := s.addEmpty(row, never); err != nil {
			return nil, err
		}
	}
	for name := range never {
		if len(s.Empty[name]) != 0 {
			return nil, fmt.Errorf("%s has both a never row and an empty row", name)
		}
	}
	return never, nil
}

func (s *Schema) addEmpty(row EmptyOutcome, never map[string]bool) error {
	switch {
	case row.Never != "":
		if strings.TrimSpace(row.Never) == "" || row.Kind != "" || row.Words != "" || never[row.Section] {
			return fmt.Errorf("invalid or repeated never row for %s", row.Section)
		}
		never[row.Section] = true
	case strings.TrimSpace(row.Kind) == "" || row.Kind == "never" || strings.TrimSpace(row.Words) == "" || s.Empty[row.Section][row.Kind] != "":
		return fmt.Errorf("invalid or repeated section/kind %s/%s", row.Section, row.Kind)
	default:
		if s.Empty[row.Section] == nil {
			s.Empty[row.Section] = map[string]string{}
		}
		s.Empty[row.Section][row.Kind] = row.Words
	}
	return nil
}

func (s *Schema) checkHomes(stages []Stage, never map[string]bool) error {
	for _, stage := range stages {
		for _, name := range slices.Concat(stage.Required, stage.Optional) {
			if s.Sections[name].Prefix == "" {
				return fmt.Errorf("missing section %s", name)
			}
		}
		for _, name := range stage.Required {
			if len(s.Empty[name]) == 0 && !never[name] {
				return fmt.Errorf("%s needs one empty outcome or one never row", name)
			}
		}
	}
	return nil
}

// SectionForm is what a brief prints of a section: the fields a caller writes with their types, the closed words of a
// field, the known words of an open one, and the section's empty outcomes. A critic's fields are printed for a critic
// alone, their words as closed, since the writer refuses another. It compares nothing.
func (s *Schema) SectionForm(name string, critic bool) string {
	var out []string
	fields := s.Sections[name].Fields
	for _, field := range slices.Sorted(maps.Keys(fields)) {
		def := fields[field]
		if def.Writer == "tool" || def.Writer == "critic" && !critic {
			continue
		}
		line := "- " + field + ": " + def.Type
		known := def.Known
		if def.KnownFrom != "" {
			known = map[string][]string{"levels": s.Levels, "about_tags": s.AboutTags}[def.KnownFrom]
		}
		switch {
		case def.Type == "about":
			line += ", a row id, a stage's id, or <tag>:<name>, the tag one of: " + strings.Join(s.AboutTags, ", ")
		case def.Type == "obligation":
			line += ", <check id>.<number of the item of its `then`>"
		case len(def.Enum) > 0:
			line += ", one of: " + strings.Join(def.Enum, ", ")
		case def.Writer == "critic" && len(known) > 0:
			line += ", one of: " + strings.Join(known, ", ")
		case len(known) > 0:
			line += ", " + strings.Join(known, ", ") + ", or your own word"
		}
		out = append(out, line)
	}
	for _, kind := range slices.Sorted(maps.Keys(s.Empty[name])) {
		out = append(out, "- with nothing to say: the empty word "+kind+" ("+s.Empty[name][kind]+")")
	}
	return strings.Join(out, "\n")
}

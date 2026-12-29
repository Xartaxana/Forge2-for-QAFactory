// card: L-698CWD

package rows

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
)

// Field is one field of a section of the story's record.
type Field struct {
	Type string `json:"type"`
	Says string `json:"says"`
	// Shown: a stop shows it.
	Shown bool `json:"shown"`
	// Steps narrows who writes it; absent, every step of the section does.
	Steps []string `json:"steps"`
	// OneOf is closed; Known is open: any other word is kept.
	OneOf []string `json:"one_of"`
	Known []string `json:"known"`
	// Writer "tool" refuses a performer: code writes it.
	Writer string `json:"writer"`
}

// Section is one family of rows; Needs lists alternatives, a row holds every field of one.
type Section struct {
	Prefix string   `json:"prefix"`
	Steps  []string `json:"steps"`
	// AddOnly: of Steps, those that add rows here and change only their own.
	AddOnly []string         `json:"add_only"`
	Needs   [][]string       `json:"needs"`
	Fields  map[string]Field `json:"fields"`
}

// Schema is record-schema.yaml.
type Schema struct {
	Schema   string             `json:"schema"`
	Sections map[string]Section `json:"sections"`
}

var capitals = regexp.MustCompile(`^[A-Z]+$`)

// fieldTypes are the types that take no section; "ref" and "refs" take one after a colon, and "refs:*" takes any.
var fieldTypes = []string{"count", "expected", "file", "files", "list", "place", "text"}

// ReadSchema is the one reader of record-schema.yaml.
func ReadSchema(root string) (schema *Schema, err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	var s Schema
	if err := read(r, "record-schema", &s); err != nil {
		return nil, err
	}
	if err := whole("record-schema", s.Schema, len(s.Sections)); err != nil {
		return nil, err
	}
	prefixes := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(s.Sections)) {
		if why := s.sectionProblem(name, prefixes); why != "" {
			return nil, fmt.Errorf("record-schema.yaml (L-698CWD): %s", why)
		}
	}
	return &s, nil
}

// sectionProblem names the place and what is wrong there, or "".
func (s *Schema) sectionProblem(name string, prefixes map[string]bool) string {
	section := s.Sections[name]
	switch {
	case !capitals.MatchString(section.Prefix):
		return fmt.Sprintf("%s: prefix %q is not capital letters", name, section.Prefix)
	case prefixes[section.Prefix]:
		return fmt.Sprintf("%s: repeated prefix %q", name, section.Prefix)
	case len(section.Needs) == 0 || slices.ContainsFunc(section.Needs, func(a []string) bool { return len(a) == 0 }):
		return name + ": needs lists at least one alternative, none empty"
	}
	prefixes[section.Prefix] = true
	for _, field := range slices.Concat(section.Needs...) {
		if _, ok := section.Fields[field]; !ok {
			return fmt.Sprintf("%s: needs names no field %q; known: %s", name, field, names(section.Fields))
		}
	}
	for _, field := range slices.Sorted(maps.Keys(section.Fields)) {
		if why := s.fieldProblem(section.Fields[field]); why != "" {
			return name + "." + field + ": " + why
		}
	}
	return ""
}

func (s *Schema) fieldProblem(f Field) string {
	kind, target, linked := strings.Cut(f.Type, ":")
	ref := linked && (kind == "ref" || kind == "refs")
	switch {
	case !ref && (linked || !slices.Contains(fieldTypes, kind)):
		return fmt.Sprintf("unknown type %q; known: %s, ref:<section>, refs:<section>, refs:*", f.Type, strings.Join(fieldTypes, ", "))
	case ref && f.Type != "refs:*" && s.Sections[target].Fields == nil:
		return fmt.Sprintf("%s names no section; known: %s", f.Type, names(s.Sections))
	}
	return ""
}

func names[V any](m map[string]V) string { return strings.Join(slices.Sorted(maps.Keys(m)), ", ") }

// Form is what the brief of a step prints of the record: for each section the step writes, what a row needs and then a line a
// field. A tool's field and another step's field are not offered.
func (s *Schema) Form(step string) string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(s.Sections)) {
		section := s.Sections[name]
		if !slices.Contains(section.Steps, step) {
			continue
		}
		var needs []string
		for _, fields := range section.Needs {
			needs = append(needs, strings.Join(fields, "+"))
		}
		out = append(out, fmt.Sprintf("%s (%s): %s", name, section.Prefix, strings.Join(needs, ", or ")))
		for _, field := range slices.Sorted(maps.Keys(section.Fields)) {
			if f := section.Fields[field]; f.Writer != "tool" && (f.Steps == nil || slices.Contains(f.Steps, step)) {
				out = append(out, f.line(field))
			}
		}
	}
	return strings.Join(out, "\n")
}

func (f Field) line(name string) string {
	line := "- " + name + ": " + f.Type
	if f.OneOf != nil {
		line += ", one of: " + strings.Join(f.OneOf, ", ")
	}
	if f.Known != nil {
		line += ", known: " + strings.Join(f.Known, ", ") + ", or your own word"
	}
	return line + " -- " + f.Says
}

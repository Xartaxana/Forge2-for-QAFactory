// card: C3-1, A27
package record

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"factory/tools/local"
	"factory/tools/rows"
)

type fieldDef struct {
	Type      string   `json:"type"`
	Enum      []string `json:"enum,omitempty"`
	Readers   []string `json:"readers"`
	FromStage string   `json:"from_stage"`
}

type sectionDef struct {
	Prefix string              `json:"prefix"`
	Fields map[string]fieldDef `json:"fields"`
}

type contract struct {
	Schema    string                `json:"schema"`
	Header    map[string]string     `json:"header"`
	Sections  map[string]sectionDef `json:"sections"`
	DefaultOf string                `json:"default_of,omitempty"`
	Levels    []string              `json:"levels"`
	stages    map[string]rows.Stage
	empty     map[string]map[string]string
}

type emptyTable struct {
	Schema string `json:"schema"`
	Rows   []struct {
		Kind    string `json:"kind"`
		Section string `json:"section"`
		Words   string `json:"words"`
	} `json:"rows"`
}

func readData(root *os.Root, name string, into any) error {
	file := "data/" + name + ".yaml"
	info, err := root.Lstat(file)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("%s: expected a regular package file", file)
	}
	data, err := root.ReadFile(file)
	if err != nil || local.DecodeJSON(data, into) != nil {
		return fmt.Errorf("%s: unreadable package data", file)
	}
	return nil
}

func loadContract(pkg string) (result *contract, err error) {
	plan, err := rows.Load(pkg)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(pkg)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	var rule contract
	var outcomes emptyTable
	if err := readData(root, "record-schema", &rule); err != nil {
		return nil, err
	}
	if err := readData(root, "empty-outcomes", &outcomes); err != nil {
		return nil, err
	}
	if err := rule.bind(plan, outcomes); err != nil {
		return nil, err
	}
	return &rule, nil
}

func (c *contract) bind(plan []rows.Stage, outcomes emptyTable) error {
	if c.Schema != "record/1" || len(c.Levels) == 0 || c.Header["mode"] == "" || outcomes.Schema != "empty-outcomes/1" {
		return errors.New("expected record/1 and empty-outcomes/1")
	}
	c.stages = map[string]rows.Stage{}
	c.empty = map[string]map[string]string{}
	for _, stage := range plan {
		c.stages[stage.ID] = stage
	}
	if err := c.checkSections(); err != nil {
		return err
	}
	for _, def := range outcomes.Rows {
		kinds := c.empty[def.Section]
		if kinds == nil || kinds[def.Kind] != "" || !present(def.Kind) || !present(def.Words) {
			return errors.New("empty-outcomes.yaml: invalid or repeated section/kind")
		}
		kinds[def.Kind] = def.Words
	}
	for _, stage := range plan {
		if err := c.checkLeaves(stage); err != nil {
			return err
		}
	}
	return nil
}

func (c contract) checkLeaves(stage rows.Stage) error {
	for _, name := range slices.Concat(stage.Required, stage.Optional) {
		if c.Sections[name].Prefix == "" {
			return fmt.Errorf("record-schema.yaml: missing section %s", name)
		}
		if slices.Contains(stage.Required, name) && len(c.empty[name]) == 0 {
			return fmt.Errorf("empty-outcomes.yaml: missing outcome for %s", name)
		}
	}
	return nil
}

var rowPrefix = regexp.MustCompile(`^[A-Z][A-Z0-9]*$`)

func (c contract) checkSections() error {
	seen := map[string]bool{}
	for name, section := range c.Sections {
		if !rowPrefix.MatchString(section.Prefix) || seen[section.Prefix] || len(section.Fields) == 0 {
			return fmt.Errorf("record-schema.yaml: invalid prefix or fields for %s", name)
		}
		seen[section.Prefix] = true
		c.empty[name] = map[string]string{}
		for field, def := range section.Fields {
			if !c.validField(def) {
				return fmt.Errorf("record-schema.yaml: invalid field %s.%s", name, field)
			}
		}
	}
	return nil
}

func (c contract) validField(def fieldDef) bool {
	if c.stages[def.FromStage].ID == "" || len(def.Readers) == 0 {
		return false
	}
	kind, section, linked := strings.Cut(def.Type, ":")
	switch kind {
	case "text", "list", "rung", "about", "obligation", "path":
		return !linked
	case "ref", "refs":
		return section == "*" || c.Sections[section].Prefix != ""
	}
	return false
}

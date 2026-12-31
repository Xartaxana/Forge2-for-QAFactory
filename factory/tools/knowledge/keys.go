// card: C3-6, A49
package knowledge

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode"

	"factory/tools/local"
)

// Only the installed package supplies defaults and supported fields.
// An observed value is inert text. It never authorizes or invokes a tool.
type keyRule struct {
	Key    string   `json:"key"`
	Absent string   `json:"absent_means"`
	Source string   `json:"source_must_be"`
	Since  int      `json:"since"`
	Fields []string `json:"observed_fields"`
	Only   string   `json:"only_value"` // the one value the key takes, "" for any
}

// keyTable is the file.
type keyTable struct {
	Version int       `json:"version"`
	Keys    []keyRule `json:"keys"`
	// Guidance is printed after the knowledge fence by every printer of it (F-h): data, never a code string.
	Guidance []string `json:"guidance"`
}

type rules map[string]keyRule

func loadRules(s local.Store) (rules, error) {
	_, result, err := loadTable(s)
	return result, err
}

func loadTable(s local.Store) (raw keyTable, result rules, err error) {
	if s.Package == "" {
		return raw, nil, errors.New("missing package for knowledge defaults")
	}
	root, err := os.OpenRoot(s.Package)
	if err != nil {
		return raw, nil, keysDefect(err.Error())
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	found, err := local.PackageData(root, "data/knowledge-keys.yaml", &raw)
	if err != nil {
		// A PackageData error already names the file (rereview5 F2b).
		return raw, nil, local.PackageDefect(err.Error())
	}
	if !found {
		return raw, nil, keysDefect("missing")
	}
	if raw.Version != 1 {
		return raw, nil, keysDefect("not a version 1 key table")
	}
	result = rules{}
	for _, row := range raw.Keys {
		result[row.Key] = row
	}
	return raw, result, nil
}

// keysDefect: the table is digest-pinned package data, so a bad one is a bad release (F4);
// it names the file, so it takes only a text that does not.
func keysDefect(problem string) error {
	return local.PackageDefect("data/knowledge-keys.yaml: " + problem)
}

func (rs rules) lookup(name string) keyRule {
	key, _, _ := strings.Cut(name, ".")
	return rs[key]
}

// A wildcard spans one nonempty variant name, never a nested field.
func matchesField(pattern, field string) bool {
	prefix, suffix, wild := strings.Cut(pattern, "*")
	if !wild {
		return pattern == field
	}
	value, ok := strings.CutPrefix(field, prefix)
	if !ok {
		return false
	}
	value, ok = strings.CutSuffix(value, suffix)
	return ok && value != "" && !strings.Contains(value, ".") && strings.IndexFunc(value, unicode.IsControl) < 0
}

// permits: a row that cites their answer (fromAnswer) waives only the person-source refusal, never the field and value rules
// (F11); it is the one rule of a rights key, for the write and the read alike.
func (r keyRule) permits(name, value string, cited bool) bool {
	if !cited && r.Source != "any" || r.Only != "" && value != r.Only {
		return false
	}
	if len(r.Fields) == 0 {
		return name == r.Key
	}
	_, field, _ := strings.Cut(name, ".")
	for _, allowed := range r.Fields {
		if matchesField(allowed, field) {
			return true
		}
	}
	return false
}

// Answers reads the request record's question and their reply; free sets it (a binary without free leaves nil, and a cited answer
// is then refused at the write). Knowledge cannot import free.
var Answers func(s local.Store, task string, n int) (AnsweredQuestion, error)

// AnsweredQuestion is a question's replies in order; the key and options of an old question file are not read (r7 item 1).
type AnsweredQuestion struct {
	Replies []string
	Open    bool // its request has not ended; false also when that cannot be read
}

func checkKeys(s local.Store, d *document) error {
	var rs rules
	for _, ev := range d.Events {
		if ev.Kind != "set" {
			continue
		}
		if rs == nil {
			var err error
			if rs, err = loadRules(s); err != nil {
				return err
			}
		}
		if err := checkSet(s, d, rs.lookup(ev.Key), ev); err != nil {
			return err
		}
	}
	return nil
}

// checkSet is checkKeys for one set event, split out for go-cognitive: the same permits as the write, with their answer told by its
// source (r7 item 3). A row of a removed or narrowed key is marked to read as text (W-693IMT F3t), never a secret pattern: read as
// a note it would stop masking with no word, so it refuses the file.
func checkSet(s local.Store, d *document, row keyRule, ev event) error {
	switch {
	case row.permits(ev.Key, ev.Value, fromAnswer(ev.Source)):
		return nil
	case secretPatternKey(ev.Key):
		return fileDoor(ev.Seq, fmt.Sprintf("key %s is protected or its value is not allowed", Quoted(s, ev.Key)))
	}
	if d.asText == nil {
		d.asText = map[int]bool{}
	}
	d.asText[ev.Seq] = true
	return nil
}

func inline(s string) string {
	if strings.IndexFunc(s, unicode.IsControl) >= 0 {
		return fmt.Sprintf("%q", s)
	}
	return s
}

func staleTarget(s local.Store, d document, id, scope string) (Entry, error) {
	w := cmp.Or(scope, ScopeProject)
	if e, ok := find(d, func(e Entry) bool {
		return e.ID == id && (scope == "" || where(e) == scope) || e.Key == id && where(e) == w
	}); ok {
		return e, nil
	}
	var levels []string
	for _, e := range live(d) {
		if e.Key == id {
			levels = append(levels, Quoted(s, where(e))) // a stored scope: the view (re-review t-10612LOQ D2)
		}
	}
	if len(levels) != 0 {
		return Entry{}, fmt.Errorf("no live value in this scope, available levels: %s", strings.Join(levels, ", "))
	}
	return Entry{}, fmt.Errorf("no live entry for %q", id)
}

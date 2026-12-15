// card: C3-6, A49
package knowledge

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"sort"
	"strings"
	"unicode"

	"factory/tools/local"
)

// Only the installed package supplies defaults and supported fields.
// An observed value is inert text. It never authorizes or invokes a tool.
type keyRule struct {
	Key     string   `json:"key"`
	Default string   `json:"default"`
	Absent  string   `json:"absent_means"`
	Asked   string   `json:"asked_when"`
	Source  string   `json:"source_must_be"`
	Since   int      `json:"since"`
	Readers []string `json:"readers"`
	Fields  []string `json:"observed_fields"`
	// A value that starts with this prefix is a place and is checked as one (data, not a key-name branch).
	PlacePrefix string `json:"place_prefix"`
}

// keyTable is the file; Pending maps a reader absent from this tree to the
// card that brings it (the walk reports it NotBuilt, never as a finding).
type keyTable struct {
	Version int               `json:"version"`
	Keys    []keyRule         `json:"keys"`
	Pending map[string]string `json:"pending_readers"`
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
		if !row.valid() || result[row.Key].Key != "" {
			return raw, nil, keysDefect("invalid or duplicate key row")
		}
		result[row.Key] = row
	}
	if p := result["ticket_prefix"]; p.Source != "person" || len(p.Default) > 16 {
		return raw, nil, keysDefect("invalid ticket_prefix row")
	}
	for reader, card := range raw.Pending {
		if strings.TrimSpace(card) == "" || strings.TrimSpace(reader) == "" {
			return raw, nil, keysDefect("pending reader " + reader + " needs a card")
		}
	}
	return raw, result, raw.checkGuidance()
}

func (t keyTable) checkGuidance() error {
	for _, line := range t.Guidance {
		if strings.TrimSpace(line) == "" || strings.ContainsAny(line, "\r\n") {
			return keysDefect("a guidance line is blank or holds a line break")
		}
	}
	return nil
}

// keysDefect: the table is digest-pinned package data, so a bad one is a bad release (F4);
// it names the file, so it takes only a text that does not.
func keysDefect(problem string) error {
	return local.PackageDefect("data/knowledge-keys.yaml: " + problem)
}

func (r keyRule) valid() bool {
	if r.Key == "" || r.Default == "" || r.Absent == "" || r.Asked == "" || r.Since != 1 || len(r.Readers) == 0 {
		return false
	}
	return r.Source == "person" || r.Source == "any"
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

// placeValue: a value in the row's place form is a document place, which only the person changes.
func (r keyRule) placeValue(value string) bool {
	return r.PlacePrefix != "" && strings.HasPrefix(value, r.PlacePrefix)
}

func (r keyRule) permits(name, value string) bool {
	if r.placeValue(value) {
		return false
	}
	if r.Source != "any" {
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

func checkKeys(s local.Store, d *document) error {
	var rs rules
	var err error
	for _, ev := range d.Events {
		if ev.Kind != "set" {
			continue
		}
		if rs == nil {
			rs, err = loadRules(s)
			if err != nil {
				return err
			}
		}
		row := rs.lookup(ev.Key)
		if row.Key == "" {
			// One stray key must not take the whole file down (G2 finding 6): skip the event, say so in the context.
			if d.skipped == nil {
				d.skipped = map[int]string{}
			}
			d.skipped[ev.Seq] = ev.Key
			continue
		}
		if !row.permits(ev.Key, ev.Value) {
			return fileDoor(ev.Seq, fmt.Sprintf("key %s is protected or its value is not allowed", inline(ev.Key)))
		}
	}
	d.rules = rs
	return nil
}

// No story selects a project's common rows. An explicitly requested area
// overrides the common observation separately for each field.
func selectValues(d document, key, area string) map[string]Entry {
	result := map[string]Entry{}
	for _, e := range live(d) {
		if e.Key != key && !strings.HasPrefix(e.Key, key+".") {
			continue
		}
		if e.Area == area || e.Area == "" && result[e.Key].Area == "" {
			result[e.Key] = e
		}
	}
	return result
}

func (e Entry) clause() string {
	origin := "source: " + inline(e.Source)
	if e.Area != "" {
		origin += ", area: " + inline(e.Area)
	}
	return inline(e.Text) + " (" + origin + ")"
}

func inline(s string) string {
	if strings.IndexFunc(s, unicode.IsControl) >= 0 {
		return fmt.Sprintf("%q", s)
	}
	return s
}

func renderValue(d document, row keyRule, key, area string) string {
	values := selectValues(d, key, area)
	if len(values) == 0 {
		return fmt.Sprintf("default: %s (absent_means: %s)", row.Default, row.Absent)
	}
	if entry, ok := values[key]; ok {
		return entry.clause()
	}
	var clauses []string
	for k, e := range values {
		clauses = append(clauses, inline(strings.TrimPrefix(k, key+"."))+": "+e.clause())
	}
	sort.Strings(clauses)
	return strings.Join(clauses, "; ")
}

func staleTarget(d document, id, area string) (Entry, error) {
	var levels []string
	for _, e := range live(d) {
		if e.ID == id && (area == "" || e.Area == area) {
			return e, nil
		}
		if e.Key != id {
			continue
		}
		if e.Area == area {
			return e, nil
		}
		if e.Area == "" {
			levels = append(levels, "common")
		} else {
			levels = append(levels, fmt.Sprintf("%q", e.Area))
		}
	}
	if len(levels) != 0 {
		return Entry{}, fmt.Errorf("no live value in this area, available levels: %s", strings.Join(levels, ", "))
	}
	return Entry{}, fmt.Errorf("no live entry for %q", id)
}

// PackageReaders returns each reader a key names or a pending mark lists,
// with the card that will bring it ("" when it is not pending), and the set
// of readers a key names. A schema field may name a reader no key does
// (grounding), so the table lists it in pending_readers; the named set lets
// the walk refuse a mark that no key and no field names any more. It does not
// open a project, read a knowledge value or grant any right.
func PackageReaders(pkg string) (readers map[string]string, named map[string]bool, err error) {
	table, defs, err := loadTable(local.Store{Package: pkg})
	if err != nil {
		return nil, nil, err
	}
	readers, named = map[string]string{}, map[string]bool{}
	for _, entry := range defs {
		for _, reader := range entry.Readers {
			readers[reader], named[reader] = table.Pending[reader], true
		}
	}
	maps.Copy(readers, table.Pending)
	return readers, named, nil
}

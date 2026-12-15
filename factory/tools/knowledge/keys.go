// card: C3-6, A49
package knowledge

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

type rules map[string]keyRule

func loadRules(s local.Store) (rules, error) {
	if s.Package == "" {
		return nil, errors.New("missing package for knowledge defaults")
	}
	data, err := os.ReadFile(filepath.Join(s.Package, "data", "knowledge-keys.yaml"))
	if err != nil {
		return nil, keysDefect(err.Error())
	}
	var raw struct {
		Version int       `json:"version"`
		Keys    []keyRule `json:"keys"`
	}
	if local.DecodeJSON(data, &raw) != nil || raw.Version != 1 {
		return nil, keysDefect("not a version 1 key table")
	}
	result := rules{}
	for _, row := range raw.Keys {
		if !row.valid() || result[row.Key].Key != "" {
			return nil, keysDefect("invalid or duplicate key row")
		}
		result[row.Key] = row
	}
	if p := result["ticket_prefix"]; p.Source != "person" || len(p.Default) > 16 {
		return nil, keysDefect("invalid ticket_prefix row")
	}
	return result, nil
}

// keysDefect: the table is digest-pinned package data, so a bad one is a bad release (F4).
func keysDefect(problem string) error {
	return local.PackageDefect("data/knowledge-keys.yaml: " + problem)
}

func (r keyRule) valid() bool {
	if r.Key == "" || r.Default == "" || r.Absent == "" || r.Asked == "" || r.Since != 1 || len(r.Readers) == 0 {
		return false
	}
	return r.Source == "person" || r.Source == "any" || r.Source == "person_outside_roots"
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

// This check only validates a suggested place. No directory is created
// and no observer receives permission to write there.
func localPlace(place string) bool {
	if !filepath.IsLocal(place) || strings.ContainsAny(place, `\:`) || strings.IndexFunc(place, unicode.IsControl) >= 0 {
		return false
	}
	// E2 of t-10292PGG: the store's own component rule (dots, spaces, device names).
	for _, part := range strings.Split(place, "/") {
		if part != "" && part != "." && local.Component(part) != nil {
			return false
		}
	}
	return true
}

func projectPlace(s local.Store, place string) bool {
	if !localPlace(place) {
		return false
	}
	dir := s.Project
	for _, part := range strings.Split(place, "/") {
		if part == "" || part == "." {
			continue
		}
		dir = filepath.Join(dir, part)
		info, err := os.Lstat(dir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !info.IsDir() {
			return false
		}
	}
	return true
}

func (r keyRule) permits(name, value string, placeOK func(string) bool) bool {
	if r.Source == "person_outside_roots" {
		return name == r.Key && placeOK(value)
	}
	if r.PlacePrefix != "" && strings.HasPrefix(value, r.PlacePrefix) {
		return name == r.Key && placeOK(strings.TrimPrefix(value, r.PlacePrefix))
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
		if !row.permits(ev.Key, ev.Value, localPlace) {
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

func valueClause(s local.Store, row keyRule, entry Entry) string {
	if !row.permits(entry.Key, entry.Text, func(place string) bool { return projectPlace(s, place) }) {
		return "unavailable: project path no longer resolves to ordinary directories; review or mark stale"
	}
	return entry.clause()
}

func renderValue(s local.Store, d document, row keyRule, key, area string) string {
	values := selectValues(d, key, area)
	if len(values) == 0 {
		return fmt.Sprintf("default: %s (absent_means: %s)", row.Default, row.Absent)
	}
	if entry, ok := values[key]; ok {
		return valueClause(s, row, entry)
	}
	var clauses []string
	for k, e := range values {
		clauses = append(clauses, inline(strings.TrimPrefix(k, key+"."))+": "+valueClause(s, row, e))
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

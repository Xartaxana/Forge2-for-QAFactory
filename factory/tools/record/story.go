// card: L-698CWD

// Package record is the one reader and writer of a story's record, free/<id>/record.yaml.
package record

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"factory/tools/rows"
)

// Story is one loaded record.
type Story struct {
	Schema  string `json:"schema"`
	Request string `json:"request"`
	Rows    []Item `json:"rows"`
	SHA256  string `json:"sha256"`

	table *rows.Schema
	at    map[string]int    // id -> place in Rows
	next  map[string]string // id -> the row that replaced it
}

// Item is one stored row. Its section is its id's prefix, so the file does not say it twice.
type Item struct {
	ID       string         `json:"id"`
	Step     string         `json:"step"`
	Fields   map[string]any `json:"fields,omitempty"`
	Checker  int            `json:"checker,omitempty"`
	None     string         `json:"none,omitempty"`
	Replaces string         `json:"replaces,omitempty"`
	Ended    string         `json:"ended,omitempty"`

	section string
}

// Draft is one row a performer writes.
type Draft struct {
	Section string         `json:"section"`
	Fields  map[string]any `json:"fields,omitempty"`
	None    string         `json:"none,omitempty"`
}

// Text is a field that holds one text, or "".
func (row Item) Text(name string) string {
	s, _ := row.Fields[name].(string)
	return s
}

// List is a field's texts; one bare text is a list of one.
func (row Item) List(name string) []string {
	switch v := row.Fields[name].(type) {
	case string:
		return []string{v}
	case []string:
		return slices.Clone(v)
	case []any: // as loaded
		out := make([]string, len(v))
		for i := range v {
			out[i], _ = v[i].(string)
		}
		return out
	}
	return nil
}

// Sections is the schema's sections, by name.
func (d Story) Sections() map[string]rows.Section { return d.table.Sections }

func (d *Story) index(i int) {
	row := &d.Rows[i]
	prefix, _, _ := strings.Cut(row.ID, "-")
	for name, section := range d.table.Sections {
		if section.Prefix == prefix {
			row.section = name
		}
	}
	d.at[row.ID] = i
	if row.Replaces != "" {
		d.next[row.Replaces] = row.ID
	}
}

func (d *Story) add(row Item) {
	d.Rows = append(d.Rows, row)
	d.index(len(d.Rows) - 1)
}

// given counts every row of the section, replaced and ended ones too, so no id is used again.
func (d Story) given(section string) (n int) {
	for _, row := range d.Rows {
		if row.section == section {
			n++
		}
	}
	return n
}

func (d Story) nextID(section string) string {
	return fmt.Sprintf("%s-%d", d.table.Sections[section].Prefix, d.given(section)+1)
}

// Filled is a line per section with rows: how many are live, and the ids given, so that a number missing among them is seen.
func (d Story) Filled() (out []string) {
	for _, name := range slices.Sorted(maps.Keys(d.table.Sections)) {
		if n, prefix := d.given(name), d.table.Sections[name].Prefix; n > 0 {
			out = append(out, fmt.Sprintf("%s %d (%s-1..%s-%d)", name, len(d.Live(name)), prefix, prefix, n))
		}
	}
	return out
}

func (d Story) row(id string) (Item, bool) {
	i, ok := d.at[id]
	if !ok {
		return Item{}, false
	}
	return d.Rows[i], true
}

// Current is the row that stands where id stood: the end of its chain of replacements, which may be ended.
func (d Story) Current(id string) (Item, bool) {
	for d.next[id] != "" {
		id = d.next[id]
	}
	return d.row(id)
}

// Seen is ids and, for each chain of replacements among them, the row that stands now when it reads as the last of them in
// that chain did: the version the person saw, not the one before the last change.
func (d Story) Seen(ids []string) []string {
	last, out := map[string]string{}, slices.Clone(ids)
	for _, id := range ids {
		if now, ok := d.Current(id); ok && (last[now.ID] == "" || d.at[id] > d.at[last[now.ID]]) {
			last[now.ID] = id
		}
	}
	for now, id := range last {
		if d.reads(id) == d.reads(now) {
			out = append(out, now)
		}
	}
	return out
}

// reads is what a person reads in a row: its shown words as a stop prints them. The ids it names are left out, so another
// source for the same words is no change, but that it rests on an assumption is kept.
func (d Story) reads(id string) string {
	row, _ := d.row(id)
	out := d.shown(row, false)
	if row.Fields["assumption"] != nil {
		out = append(out, "assumption")
	}
	return strings.Join(out, "\n")
}

func (d Story) live(row Item) bool { return row.Ended == "" && d.next[row.ID] == "" }

// Live is the rows of a section neither replaced nor ended; "" is every section. A none row leaves with the first data row
// of its section, a checker's with his own first one: his word that he found nothing is no word on another's findings.
func (d Story) Live(section string) []Item {
	var out []Item
	for _, row := range d.Rows {
		if d.live(row) && (section == "" || section == row.section) && (row.None == "" || !slices.ContainsFunc(d.Rows, func(o Item) bool {
			return o.section == row.section && o.None == "" && d.live(o) && (row.Checker == 0 || o.Checker == row.Checker)
		})) {
			out = append(out, row)
		}
	}
	return out
}

// Since is a line per section of the live rows at place n and after; rows are only appended, so a count taken earlier is a
// true border, where a time is not: rows hold none. Under it the rows ended meanwhile, those not in `ended`, the ids of the
// rows that were ended at that border; nil: they were not kept, and none is named.
func (d Story) Since(n int, ended []string) (out []string) {
	for _, name := range slices.Sorted(maps.Keys(d.table.Sections)) {
		var ids []string
		for _, row := range d.Live(name) {
			switch {
			case d.at[row.ID] < n:
			case row.Replaces != "":
				ids = append(ids, row.ID+" (for "+row.Replaces+")")
			default:
				ids = append(ids, row.ID)
			}
		}
		if ids != nil {
			out = append(out, name+": "+strings.Join(ids, ", "))
		}
		if gone := d.endedSince(name, ended); gone != nil {
			out = append(out, name+", ended: "+strings.Join(gone, ", "))
		}
	}
	return out
}

// endedSince is each row of a section that is ended and not in `ended`, with why; a replaced row is no ended one.
func (d Story) endedSince(section string, ended []string) (out []string) {
	if ended == nil {
		return nil
	}
	for _, row := range d.Rows {
		if row.section == section && row.Ended != "" && d.next[row.ID] == "" && !slices.Contains(ended, row.ID) {
			out = append(out, row.ID+" ("+flat(row.Ended)+")")
		}
	}
	return out
}

// Line is a row as a stop shows it: the id and the fields the schema marks shown, on one line.
func (d Story) Line(row Item) string {
	return flat(strings.Join(append([]string{row.ID}, d.shown(row, true)...), "; "))
}

// shown is a row's shown fields as printed, in the order of names; refs: with those that name other rows.
func (d Story) shown(row Item, refs bool) (parts []string) {
	if row.None != "" {
		parts = append(parts, "none: "+row.None)
	}
	fields := d.table.Sections[row.section].Fields
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		f, v := fields[name], row.Fields[name]
		if !f.Shown || v == nil || !refs && strings.HasPrefix(f.Type, "ref") {
			continue
		}
		if list := row.List(name); list != nil {
			v = strings.Join(list, " | ")
		}
		parts = append(parts, fmt.Sprintf("%s: %v", name, v))
	}
	return parts
}

// card: L-698CWD

package record

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"factory/tools/local"
)

// Writer is the step in flight, and at the check which checker.
type Writer struct {
	Step    string
	Checker int
}

// Change is the fields a revise changes; null removes one.
type Change struct {
	ID     string         `json:"id"`
	Fields map[string]any `json:"fields"`
}

// Moved is one replacement and the live rows that named the old id.
type Moved struct {
	Old, New string
	NamedBy  []string
}

// Add writes the whole batch or nothing; a row may name earlier rows of the batch by the ids they get.
func Add(s local.Store, id string, w Writer, batch []Draft) ([]string, error) {
	var ids []string
	saved, err := edit(s, id, func(d *Story) (string, error) {
		if len(batch) == 0 {
			return "", errors.New("no rows; write one, or a row with none and why")
		}
		var bad []error
		for i, draft := range batch {
			row := Item{ID: d.nextID(draft.Section), Step: w.Step, Checker: w.Checker, None: strings.TrimSpace(draft.None), section: draft.Section}
			if err := d.judge(s, w, &row, draft.Fields); err != nil {
				bad = append(bad, fmt.Errorf("row %d: %w", i+1, err))
			}
			// A bad row keeps its id too, so it shifts no id a later row of the batch names.
			d.add(row)
			ids = append(ids, row.ID)
		}
		return strings.Join(ids, " "), errors.Join(bad...)
	})
	if !saved {
		ids = nil
	}
	return ids, err
}

// Revise replaces each row by one with the changed fields; the rest is carried over and not judged again.
func Revise(s local.Store, id string, w Writer, changes []Change) ([]Moved, error) {
	var moved []Moved
	saved, err := edit(s, id, func(d *Story) (string, error) {
		var bad []error
		var done []string
		for i, change := range changes {
			now, err := d.replace(s, w, change)
			if err != nil {
				bad = append(bad, fmt.Errorf("row %d: %w", i+1, err))
				continue
			}
			moved = append(moved, Moved{Old: change.ID, New: now})
			done = append(done, now)
		}
		if len(bad) == 0 {
			bad = d.unproven()
		}
		for i := range moved {
			moved[i].NamedBy = d.namedBy(moved[i].Old)
		}
		return strings.Join(done, " "), errors.Join(bad...)
	})
	if !saved {
		moved = nil
	}
	return moved, err
}

// replace adds the row that stands in place of change.ID and returns its id.
func (d *Story) replace(s local.Store, w Writer, change Change) (string, error) {
	row, err := d.own(w, change.ID)
	if err != nil {
		return "", err
	}
	row.ID, row.Step, row.Checker, row.Replaces = d.nextID(row.section), w.Step, w.Checker, change.ID
	row.Fields = maps.Clone(row.Fields)
	err = d.judge(s, w, &row, change.Fields)
	d.add(row)
	return row.ID, err
}

// unproven names the live results that a correction has left without their proof.
func (d Story) unproven() (bad []error) {
	for _, result := range d.Live("results") {
		if err := d.proof(result); err != nil {
			bad = append(bad, fmt.Errorf("%s would no longer hold: %w", result.ID, err))
		}
	}
	return bad
}

// Stale ends rows with a reason, and with them what was proven by them. An ended row stays as it was ended.
func Stale(s local.Store, id string, w Writer, ids []string, why string) (ended, namedBy []string, err error) {
	saved, err := edit(s, id, func(d *Story) (string, error) {
		if strings.TrimSpace(why) == "" || s.Check(why) != nil {
			return "", errors.New("give a reason, with no secret in it")
		}
		var bad []error
		for _, one := range ids {
			if row, ok := d.row(one); ok && row.Ended != "" {
				continue
			}
			if _, err := d.own(w, one); err != nil {
				bad = append(bad, err)
				continue
			}
			d.Rows[d.at[one]].Ended = why
			ended = append(ended, one)
		}
		if len(bad) == 0 {
			ended = d.cascade(ended)
			namedBy = d.namedBy(ended...)
		}
		return strings.Join(ended, " "), errors.Join(bad...)
	})
	if !saved {
		return nil, nil, err
	}
	return ended, namedBy, err
}

// own is the live row id, when this writer may change it.
func (d Story) own(w Writer, id string) (Item, error) {
	row, ok := d.row(id)
	now, _ := d.Current(id)
	switch {
	case !ok:
		return row, fmt.Errorf("%s: no such row; name a live one (factory record load)", id)
	case now.Ended != "":
		return row, fmt.Errorf("%s: %s was ended; add a new row", id, now.ID)
	case now.ID != id:
		return row, fmt.Errorf("%s was replaced; name %s", id, now.ID)
	case row.section != "findings" || row.Step == w.Step && row.Checker == w.Checker:
		return row, d.mayWrite(row.section, w)
	case row.Checker > 0:
		return row, fmt.Errorf("%s is the checker's; answer it in a row with answers", id)
	}
	return row, fmt.Errorf("%s is the finding of %s; say yours in a findings row of your own", id, row.Step)
}

// cascade ends, until nothing more falls, the evidence of an ended run, the links to an ended test and the results that
// the proof rule no longer holds.
func (d *Story) cascade(ended []string) []string {
	for before := -1; before != len(ended); {
		before = len(ended)
		for _, row := range d.Live("") {
			if why := d.orphaned(row); why != nil {
				d.Rows[d.at[row.ID]].Ended = why.Error()
				ended = append(ended, row.ID)
			}
		}
	}
	return ended
}

func (d Story) orphaned(row Item) error {
	field := map[string]string{"evidence": "run", "links": "test"}[row.section]
	if on, ok := d.Current(row.Text(field)); ok && on.Ended != "" {
		return fmt.Errorf("%s was ended", on.ID)
	}
	return d.proof(row)
}

// namedBy is the live rows that name one of ids, directly or through a row it replaced.
func (d Story) namedBy(ids ...string) []string {
	var out []string
	for _, row := range d.Live("") {
		if slices.ContainsFunc(d.cited(row), func(ref string) bool {
			for ; ref != ""; ref = d.next[ref] {
				if slices.Contains(ids, ref) {
					return true
				}
			}
			return false
		}) {
			out = append(out, row.ID)
		}
	}
	return out
}

// cited is every row a row names, by any type of reference; an expected result names its check.
func (d Story) cited(row Item) []string {
	var out []string
	for name, field := range d.table.Sections[row.section].Fields {
		kind, _, _ := strings.Cut(field.Type, ":")
		if kind != "ref" && kind != "refs" && kind != "expected" {
			continue
		}
		for _, ref := range row.List(name) {
			id, _, _ := strings.Cut(ref, ".")
			out = append(out, id)
		}
	}
	return out
}

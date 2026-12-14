// card: C3-1, A27
package record

import (
	"errors"
	"fmt"
	"slices"
)

func (f storyFile) validate(d Story) error {
	if err := f.checkHeader(d); err != nil {
		return err
	}
	v := validation{s: f.s, doc: &d, seen: index(nil)}
	for i, row := range d.Rows {
		if err := v.checkItem(row, i+1); err != nil {
			return fmt.Errorf("record row %d: %w", i+1, err)
		}
		v.seen.note(row)
	}
	_, err := d.liveSet(v.seen)
	return err
}

const localAuthor = "local:performer"

func (v validation) nextID(section string) string {
	return fmt.Sprintf("%s-%d", v.doc.rules.Sections[section].Prefix, v.seen.count[section]+1)
}

func (v validation) checkItem(row Item, seq int) error {
	if row.Seq != seq || row.ID != v.nextID(row.Section) {
		return errors.New("invalid id or seq")
	}
	if row.By != localAuthor || row.Group != "" || row.ObtainedBy != "agent_word" {
		return errors.New("unverified writer, group or provenance")
	}
	if v.doc.Stages[row.Stage].State == "" {
		return errors.New("missing or unknown row stage")
	}
	if row.State != "live" || row.Why != "" {
		if row.State != "stale" || !present(row.Why) || v.s.Check(row.Why) != nil {
			return errors.New("invalid lifecycle or stale reason")
		}
	}
	if err := v.body(row); err != nil {
		return err
	}
	if err := v.checkLinks(row); err != nil {
		return err
	}
	return checkDigest(row)
}

func (v validation) checkLinks(row Item) error {
	if id := row.Supersedes; id != "" {
		if v.seen.byID[id].Section != row.Section || v.seen.replaced[id] != "" || slices.Contains(row.From, id) {
			return errors.New("supersedes: expected the previous row of this section")
		}
	}
	if ref := derived(row); ref != "" && !slices.Contains(row.From, ref) {
		return errors.New("missing derivation from requirement or check")
	}
	return nil
}

// These constraints apply to the live set, not to the append-only history.
// Apply them to each input row too, even if another row has already failed.
type liveSet struct {
	empty        map[[2]string]bool
	expectations map[string]bool
}

func (l liveSet) admit(row Item) error {
	key := [2]string{row.Stage, row.Section}
	if wasEmpty, had := l.empty[key]; had && (wasEmpty || row.Empty != "") {
		return fmt.Errorf("%s: revise the empty outcome or stale the existing rows first", row.ID)
	}
	if req := row.Text("requirement"); row.Section == "expectations" && req != "" {
		if l.expectations[req] {
			return fmt.Errorf("%s: revise the live expectation for %s", row.ID, req)
		}
		l.expectations[req] = true
	}
	l.empty[key] = row.Empty != ""
	return nil
}

func (d Story) liveSet(seen rowIndex) (liveSet, error) {
	set := liveSet{map[[2]string]bool{}, map[string]bool{}}
	for _, row := range d.Rows {
		if row.State != "live" || seen.replaced[row.ID] != "" {
			continue
		}
		for _, ref := range row.From {
			if !seen.ref(ref, "*", true) {
				return set, fmt.Errorf("%s: from names a stale or superseded row", row.ID)
			}
		}
		if err := set.admit(row); err != nil {
			return set, err
		}
	}
	return set, nil
}

func derived(row Item) string {
	switch row.Section {
	case "expectations":
		return row.Text("requirement")
	case "cases":
		if ids := row.List("checks"); len(ids) != 0 {
			return ids[0]
		}
	}
	return ""
}

// Since every reference is backward, one forward pass suffices even for a
// long chain. Never follow supersedes or stale a travelling critic finding.
func (d Story) cascade(seen rowIndex, roots map[string]bool, includeRoots bool, why string) {
	for n := range d.Rows {
		row := &d.Rows[n]
		if row.Section == "critic_findings" || row.State == "stale" {
			continue
		}
		affected := slices.ContainsFunc(row.From, func(id string) bool { return roots[id] })
		if affected || includeRoots && roots[row.ID] {
			roots[row.ID] = true
			row.State, row.Why = "stale", why
			if seen.replaced[row.ID] == "" {
				d.rewind(row.Stage)
			}
		}
	}
}

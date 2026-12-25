// card: C3-1, A27
package record

import (
	"errors"
	"fmt"
	"slices"
)

// a refused row or live set blocks every write, so its refusal names no move but this one
const restoreRecord = "nothing can be recorded until the original record.yaml is restored"

func (f storyFile) validate(d Story) error {
	if err := f.checkHeader(d); err != nil {
		return err
	}
	v := validation{s: f.s, doc: &d, seen: index(nil)}
	for i, row := range d.Rows {
		if err := v.checkItem(row, i+1); err != nil {
			return fmt.Errorf("record row %d: %w; %s", i+1, err, restoreRecord)
		}
		v.seen.note(row)
	}
	if _, err := d.liveSet(v.seen); err != nil {
		return fmt.Errorf("%w; %s", err, restoreRecord)
	}
	return nil
}

func (v validation) nextID(section string) string {
	return fmt.Sprintf("%s-%d", v.doc.rules.Sections[section].Prefix, v.seen.count[section]+1)
}

func (v validation) checkItem(row Item, seq int) error {
	if row.Seq != seq || row.ID != v.nextID(row.Section) {
		return errors.New("invalid id or seq")
	}
	if who := (author{row.By, row.ObtainedBy}); who != performer && who != factoryTool {
		return errors.New("unverified writer or provenance")
	}
	if !v.doc.onRoute(row.Stage) {
		return errors.New("missing or unknown row stage")
	}
	// no writer withdraws or replaces a factory row, so a load that shows one refuses it
	if row.State == "stale" && row.By == factoryTool.by {
		return errFactoryRow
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
	return v.checkWitness(row)
}

// checkWitness judges the stored measure of a row, and for a capture that names its launch, whose output it is.
func (v validation) checkWitness(row Item) error {
	if err := checkDigest(row); err != nil {
		return err
	}
	return v.misnamed(row)
}

func (v validation) checkLinks(row Item) error {
	if id := row.Supersedes; id != "" {
		if v.seen.byID[id].By == factoryTool.by {
			return errFactoryRow
		}
		if v.seen.byID[id].Section != row.Section || v.seen.replaced[id] != "" || slices.Contains(row.From, id) {
			return errors.New("supersedes: expected the previous row of this section")
		}
	}
	if !slices.Equal(v.derivedFrom(row), row.From) {
		return errors.New("missing derivation from source, requirement, check or test")
	}
	return nil
}

// These constraints apply to the live set, not to the append-only history.
// Apply them to each input row too, even if another row has already failed.
type liveSet struct {
	empty        map[[3]string]bool
	expectations map[string]bool
}

func (l liveSet) admit(row Item) error {
	key := [3]string{row.Stage, row.Group, row.Section}
	if wasEmpty, had := l.empty[key]; had && (wasEmpty || row.Empty != "") {
		return fmt.Errorf("%s: revise the empty outcome or stale the existing rows first; if the factory wrote them, leave the empty outcome out for this stage and group", row.ID)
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
	set := liveSet{map[[3]string]bool{}, map[string]bool{}}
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

// Derived edges are identical on admission and reload.
func (v validation) derivedFrom(row Item) []string {
	return includeRefs(row.From, v.primaryRefs(row))
}

// Do not mutate the operator's draft or duplicate explicit dependencies.
func includeRefs(from, refs []string) []string {
	if len(refs) == 0 || len(refs) == 1 && refs[0] == "" {
		return from
	}
	seen := make(map[string]bool, len(from))
	for _, id := range from {
		seen[id] = true
	}
	out := slices.Clip(from)
	for _, id := range refs {
		if id != "" && !seen[id] {
			out = append(out, id)
			seen[id] = true
		}
	}
	return out
}

// A capture rests on its launch and a result on both, so no result outlives its proof.
func (v validation) primaryRefs(row Item) []string {
	switch row.Section {
	case "expectations":
		return []string{row.Text("requirement")}
	case "cases":
		if ids := row.List("checks"); len(ids) != 0 {
			return ids[:1]
		}
	case "evidence":
		return []string{row.Text("run")}
	case "results":
		refs := append(row.List("evidence"), row.Text("run"))
		// a capture that names no run rests on the launch it is tied to
		for _, id := range row.List("evidence") {
			refs = append(refs, v.launchOf(v.seen.byID[id]).ID)
		}
		return refs
	}
	return nil
}

// Since every reference is backward, one forward pass suffices even for a
// long chain. Never follow supersedes.
func (d Story) cascade(roots map[string]bool, includeRoots bool, why string) {
	for n := range d.Rows {
		row := &d.Rows[n]
		if row.State == "stale" {
			continue
		}
		affected := slices.ContainsFunc(row.From, func(id string) bool { return roots[id] })
		if affected || includeRoots && roots[row.ID] {
			roots[row.ID] = true
			row.State, row.Why = "stale", why
		}
	}
}

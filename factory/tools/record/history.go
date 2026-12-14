// card: C3-1, A27
package record

import (
	"errors"
	"fmt"
	"slices"
	"strings"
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
	if !slices.Equal(v.derivedFrom(row), row.From) {
		return errors.New("missing derivation from source, requirement, check or test")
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

// Derived edges are identical on admission and reload. Keep the ordinary
// case's first check, plus every late check regardless of list order.
func (v validation) derivedFrom(row Item) []string {
	refs := []string{v.primaryRef(row)}
	if v.doc.LocalCheckpoints == nil {
		return includeRefs(row.From, refs)
	}
	switch row.Section {
	case "cases", "tests":
		for _, id := range row.List("checks") {
			if v.lateCheck(id) {
				refs = append(refs, id)
			}
		}
	case "links":
		// A shared test goes stale as a whole; even its links to an
		// ordinary check must not point back to a withdrawn test.
		test := v.seen.byID[row.Text("test")]
		if slices.ContainsFunc(test.From, v.lateCheck) {
			refs = append(refs, test.ID)
		}
	}
	return includeRefs(row.From, refs)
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

func (v validation) lateCheck(id string) bool {
	check := v.seen.byID[id]
	return check.Section == "checks" && v.doc.IsLocalLateRequirement(v.seen.byID[check.Text("requirement")])
}

// A test may omit checks and be tied to them only by subsequent links.
// Resolve these while staging this batch, not by rewriting an older test.
// The dependency is on an earlier check, never on a future link.
func (v validation) lateTestLinks(batch []Draft) map[string][]string {
	if v.doc.LocalCheckpoints == nil {
		return nil
	}
	linked := map[string][]string{}
	for _, draft := range batch {
		if draft.Section != "links" {
			continue
		}
		link := Item{Draft: draft}
		if id := v.primaryRef(link); id != "" {
			test := link.Text("test")
			linked[test] = append(linked[test], id)
		}
	}
	return linked
}

func (v validation) primaryRef(row Item) string {
	switch row.Section {
	case "requirements":
		if v.doc.IsLocalLateRequirement(row) {
			return row.Text("source")
		}
	case "checks", "tests":
		if req := v.seen.byID[row.Text("requirement")]; v.doc.IsLocalLateRequirement(req) {
			return req.ID
		}
	case "links", "results":
		id, _, _ := strings.Cut(row.Text("obligation"), ".")
		if v.lateCheck(id) {
			return id
		}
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

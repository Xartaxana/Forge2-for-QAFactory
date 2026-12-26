// card: C3-1, A27
package record

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"factory/tools/local"
)

var (
	errOffRoute   = errors.New("unknown stage; use a stage of this record's route in stages.yaml")
	errFactoryRow = errors.New("a row the factory wrote stays as written; record a finding instead")
)

// author is the pair a row is stamped with: who wrote it and how it was obtained.
type author struct{ by, obtainedBy string }

var (
	performer   = author{"local:performer", "agent_word"}
	factoryTool = author{"factory", "tool"}
)

// Add assigns section-local IDs and a global sequence while holding the same
// lock as every other mutation. Invalid rows are named; none consume an ID.
func Add(s local.Store, story, stage, group string, batch []Draft) ([]string, error) {
	return add(s, story, stage, group, batch, performer)
}

// AddTool is Add for the sections the schema marks writer: tool. No verb reaches it.
func AddTool(s local.Store, story, stage, group string, batch []Draft) ([]string, error) {
	return add(s, story, stage, group, batch, factoryTool)
}

func add(s local.Store, story, stage, group string, batch []Draft, who author) ([]string, error) {
	var ids []string
	err := change(s, story, func(d *Story) error {
		if len(batch) == 0 {
			return errors.New("nothing to add; provide rows or a controlled empty outcome")
		}
		var err error
		ids, err = d.appendBatch(s, stage, group, batch, who)
		return err
	})
	if err != nil && !errors.Is(err, ErrSaved) {
		return nil, err
	}
	return ids, err
}

func (d *Story) appendBatch(s local.Store, stage, group string, batch []Draft, who author) ([]string, error) {
	ids := []string{}
	if !d.onRoute(stage) {
		return nil, errOffRoute
	}
	if who == factoryTool {
		d.staleEmpty(stage, group, batch)
	}
	v := validation{s, d, index(d.Rows), true}
	current, err := d.liveSet(v.seen)
	if err != nil {
		return nil, err
	}
	var problems []error
	for i, draft := range batch {
		id, err := v.append(stage, group, draft, "", current, who)
		if err != nil {
			problems = append(problems, fmt.Errorf("refused: row %d: %w", i+1, err))
		} else {
			ids = append(ids, id)
		}
	}
	return ids, errors.Join(problems...)
}

// staleEmpty ends the live empty markers that a tool's rows answer, in the same locked step.
func (d *Story) staleEmpty(stage, group string, batch []Draft) {
	roots := map[string]bool{}
	for _, draft := range batch {
		for _, row := range d.Live(draft.Section) {
			if row.Empty != "" && row.Stage == stage && row.Group == group {
				roots[row.ID] = true
			}
		}
	}
	d.cascade(roots, true, "the factory wrote a row of this section")
}

func (v validation) append(stage, group string, draft Draft, prior string, current liveSet, who author) (string, error) {
	row := Item{ID: v.nextID(draft.Section), Seq: v.doc.Seq + 1, Draft: draft, Stage: stage, Group: group,
		State: "live", By: who.by, ObtainedBy: who.obtainedBy, Supersedes: prior}
	row.From = v.derivedFrom(row)
	if err := v.body(row); err != nil {
		return "", err
	}
	if err := v.attachDigest(&row); err != nil {
		return "", err
	}
	if err := current.admit(row); err != nil {
		return "", err
	}
	v.doc.Seq = row.Seq
	v.doc.Rows = append(v.doc.Rows, row)
	v.seen.note(row)
	return row.ID, nil
}

// MayWrite says who may write here: a critic's step leaves marked findings alone, and no other step writes or settles a
// mark. id is the row a revise or a stale names, "" for an add; one the record lacks passes, since Revise and Stale refuse
// it in their own words. It takes no lock: a written row's fields never change.
func MayWrite(s local.Store, story, id string, batch []Draft, critic bool) error {
	d, err := Load(s, story)
	if err != nil {
		return err
	}
	row, found := index(d.Rows).byID[id]
	marked := row.Text("mark") != ""
	if !critic {
		return errors.Join(d.criticFields(batch), criticsRow(id, marked))
	}
	known := d.rules.Sections["findings"].Fields["mark"].Known
	other := slices.ContainsFunc(batch, func(draft Draft) bool { return !criticDraft(draft, known) })
	if other || found && (!marked || len(batch) == 0) {
		return fmt.Errorf("a critic changes nothing: write findings rows with no from and a mark of %s; a word of your own goes into text; revise only a row that has a mark, and end a finding by revising its mark, never with stale", strings.Join(known, ", "))
	}
	return nil
}

// criticDraft: a finding with a mark the writer knows. A `from` is refused, or a revise of the row it names would stale the
// finding by the cascade with nobody having read it.
func criticDraft(draft Draft, known []string) bool {
	mark, _ := draft.Fields["mark"].(string)
	return draft.Section == "findings" && slices.Contains(known, mark) && len(draft.From) == 0
}

// criticFields refuses a performer's draft that fills a field a critic's step writes, or rests on a critic's finding: the
// cascade would withdraw it when a critic revises that finding.
func (d Story) criticFields(batch []Draft) error {
	seen := index(d.Rows)
	for _, draft := range batch {
		for _, id := range draft.From {
			if seen.byID[id].Text("mark") != "" {
				return fmt.Errorf("from: %s is a critic's finding, and this row would be withdrawn when a critic settles it; leave it out of from, and say what you did about it in a findings row whose about is %s, or the row that replaced it", id, id)
			}
		}
		for _, field := range slices.Sorted(maps.Keys(draft.Fields)) {
			if d.rules.Sections[draft.Section].Fields[field].Writer == "critic" {
				return fmt.Errorf("%s: a critic's step writes it; leave it out, and say what you did about a critic's finding in a findings row whose about is that finding's id", field)
			}
		}
	}
	return nil
}

func criticsRow(id string, marked bool) error {
	if !marked {
		return nil
	}
	return fmt.Errorf("%s is a critic's finding and a critic settles it; put right what it names, or say why not, in a findings row whose about is %s, or the row that replaced it", id, id)
}

func Revise(s local.Store, story, stage, group, id string, draft Draft) (string, error) {
	var added string
	err := change(s, story, func(d *Story) error {
		seen := index(d.Rows)
		if err := seen.revision(s, id, stage, draft); err != nil {
			return err
		}
		if !d.onRoute(stage) {
			return errOffRoute
		}
		d.cascade(map[string]bool{id: true}, false, "source revised: "+id)
		v := validation{s, d, index(d.Rows), true}
		v.seen.replaced[id] = "pending"
		current, err := d.liveSet(v.seen)
		if err != nil {
			return err
		}
		added, err = v.append(stage, group, draft, id, current, performer)
		return err
	})
	if err != nil && !errors.Is(err, ErrSaved) {
		return "", err
	}
	return added, err
}

func (i rowIndex) revision(s local.Store, id, stage string, draft Draft) error {
	if next := i.replaced[id]; next != "" {
		for i.replaced[next] != "" {
			next = i.replaced[next]
		}
		return fmt.Errorf("revise the live row %s instead", next)
	}
	previous := i.byID[id]
	if previous.By == factoryTool.by {
		return errFactoryRow
	}
	if previous.State != "live" || previous.Section != draft.Section {
		return errors.New("revise a live row in its own section")
	}
	path, _ := draft.Fields["path"].(string)
	if previous.Section == "cases" && previous.Stage != stage && sameFile(s, previous.Text("path"), path) {
		return errors.New("keep the previous case file: save the rework at a new path; if the project's own file was corrected in place, end the old row with factory record stale and add the case as a new row")
	}
	return nil
}

// Stale is idempotent. Explicitly staling an old superseded ID cannot stale
// the replacement. Keep the original reason on an already stale row.
func Stale(s local.Store, story string, ids []string, why string) error {
	return change(s, story, func(d *Story) error {
		if len(ids) == 0 || !present(why) || s.Check(why) != nil {
			return errors.New("name the rows and give a reason without secrets")
		}
		roots := map[string]bool{}
		seen := index(d.Rows)
		for _, id := range ids {
			row, ok := seen.byID[id]
			if !ok {
				return errors.New("stale: name an existing row")
			}
			if row.By == factoryTool.by {
				return errFactoryRow
			}
			roots[id] = true
		}
		d.cascade(roots, true, why)
		return nil
	})
}

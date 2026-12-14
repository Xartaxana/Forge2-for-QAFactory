// card: C3-1, A27
package record

import (
	"errors"
	"fmt"
	"strings"

	"factory/tools/local"
)

// Add assigns section-local IDs and a global sequence while holding the same
// lock as every other mutation. Invalid rows are named; none consume an ID.
func Add(s local.Store, story, stage string, batch []Draft) ([]string, error) {
	var ids []string
	err := change(s, story, func(d *Story) error {
		if len(batch) == 0 {
			return errors.New("nothing to add; provide rows or a controlled empty outcome")
		}
		// On the route, Add can only repair an earlier checkpoint. The
		// repair immediately reopens it, never advances to the next one.
		if d.LocalCheckpoints != nil && !d.rewind(stage) {
			return errors.New("use factory story local advance at the current stage")
		}
		for _, draft := range batch {
			if d.IsLocalLateRequirement(Item{Stage: stage, Draft: draft}) {
				return errors.New("record a new requirement with factory story local advance at the stage that found it")
			}
		}
		var err error
		ids, err = d.appendBatch(s, stage, batch)
		return err
	})
	if err != nil && !errors.Is(err, ErrSaved) {
		return nil, err
	}
	return ids, err
}

func (d *Story) appendBatch(s local.Store, stage string, batch []Draft) ([]string, error) {
	ids := []string{}
	if err := d.enter(stage); err != nil {
		return nil, err
	}
	v := validation{s, d, index(d.Rows), true}
	current, err := d.liveSet(v.seen)
	if err != nil {
		return nil, err
	}
	var problems []error
	linked := v.lateTestLinks(batch)
	for i, draft := range batch {
		if draft.Section == "tests" {
			draft.From = includeRefs(draft.From, linked[v.nextID("tests")])
		}
		id, err := v.append(stage, draft, "", current)
		if err != nil {
			problems = append(problems, fmt.Errorf("refused: row %d: %w", i+1, err))
		} else {
			ids = append(ids, id)
		}
	}
	return ids, errors.Join(problems...)
}

func (v validation) append(stage string, draft Draft, prior string, current liveSet) (string, error) {
	row := Item{ID: v.nextID(draft.Section), Seq: v.doc.Seq + 1, Draft: draft, Stage: stage,
		State: "live", By: localAuthor, ObtainedBy: "agent_word", Supersedes: prior}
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

func Revise(s local.Store, story, stage, id string, draft Draft) (string, error) {
	var added string
	err := change(s, story, func(d *Story) error {
		seen := index(d.Rows)
		if err := seen.revision(id, stage, draft); err != nil {
			return err
		}
		if err := d.editSource(stage, seen.byID[id]); err != nil {
			return err
		}
		d.cascade(seen, map[string]bool{id: true}, false, "source revised: "+id)
		v := validation{s, d, index(d.Rows), true}
		v.seen.replaced[id] = "pending"
		current, err := d.liveSet(v.seen)
		if err != nil {
			return err
		}
		added, err = v.append(stage, draft, id, current)
		return err
	})
	if err != nil && !errors.Is(err, ErrSaved) {
		return "", err
	}
	return added, err
}

func (i rowIndex) revision(id, stage string, draft Draft) error {
	if next := i.replaced[id]; next != "" {
		for i.replaced[next] != "" {
			next = i.replaced[next]
		}
		return fmt.Errorf("revise the live row %s instead", next)
	}
	previous := i.byID[id]
	if previous.State != "live" || previous.Section != draft.Section {
		return errors.New("revise a live row in its own section")
	}
	path, _ := draft.Fields["path"].(string)
	if previous.Section == "cases" && previous.Stage != stage && path != "" && strings.EqualFold(previous.Text("path"), path) {
		return errors.New("keep the previous case file; save the rework at a new path")
	}
	return nil
}

// Stale is idempotent. Explicitly staling an old superseded ID cannot stale
// the replacement. Keep the original reason on an already stale row.
func Stale(s local.Store, story string, ids []string, why string) error {
	return change(s, story, func(d *Story) error {
		if err := d.editable(); err != nil {
			return err
		}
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
			if err := writerDoor(d.Mode, row); err != nil {
				return err
			}
			roots[id] = true
		}
		d.cascade(seen, roots, true, why)
		return nil
	})
}

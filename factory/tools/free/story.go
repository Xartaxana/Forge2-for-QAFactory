// card: C4-1

package free

import (
	"cmp"
	"fmt"
	"slices"

	"factory/tools/knowledge"
	"factory/tools/local"
	storyrecord "factory/tools/record"
)

// storyRecordOf is the leader's one read of a story's record; its refusal names the file and the command that reads it.
func storyRecordOf(s local.Store, rec Record) (storyrecord.Story, error) {
	d, err := storyrecord.Load(s, rec.ID)
	if err != nil {
		err = fmt.Errorf("free: the story's record %s/record.yaml cannot be read, so nothing is handed or gated (%w); see: factory record load --task %s", rec.Rel, err, rec.ID)
	}
	return d, err
}

// openStory is what `next` does for a story before anything is written: an unread record stops there, with no row and no
// brief, then the mirror. A free request has none of it.
func openStory(s local.Store, rec Record, rs []Row) error {
	if flowOf(rs) == "" {
		return nil
	}
	if _, err := storyRecordOf(s, rec); err != nil {
		return err
	}
	return mirror(s, rec)
}

// groupOf is the group a check is planned into, any word kept as written; a check that names none is of the group `all`.
func groupOf(check storyrecord.Item) string { return cmp.Or(check.Text("check_group"), "all") }

// group is one group of a grouped stage: its name, its number (given when first handed) and whether a gate row stands for it.
type group struct {
	name string
	n    int
	led  bool
}

// groupsOf are a stage's groups in the order their names first appear among the live checks; with no check, the one `all`.
// Names decide, not numbers: a name keeps the number a stage_start row gave it.
func (r *runner) groupsOf(stage string) (out []group, err error) {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	d, err := storyRecordOf(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	numbers, gated, last := map[string]int{}, map[int]bool{}, 0
	for _, row := range rs {
		switch {
		case row["stage"] != stage:
		case kindOf(row) == "stage_start":
			numbers[str(row["group_name"])], last = num(row, "group"), max(last, num(row, "group"))
		case kindOf(row) == "gate":
			gated[num(row, "group")] = true
		}
	}
	var names []string
	for _, check := range d.Live("checks") {
		if check.Empty == "" && !slices.Contains(names, groupOf(check)) {
			names = append(names, groupOf(check))
		}
	}
	if len(names) == 0 {
		names = []string{"all"}
	}
	for _, name := range names {
		n, handed := numbers[name]
		if !handed {
			last++
			n = last
		}
		out = append(out, group{name, n, gated[n]})
	}
	return out, nil
}

// owed is the group of a grouped stage to lead: the one a retry names (`want`), else the next no gate row stands for; 0 none.
func (r *runner) owed(st leadStage, want int) (int, string, error) {
	if want > 0 {
		name, err := r.groupName(st, want)
		return want, name, err
	}
	all, err := r.groupsOf(st.ID)
	for _, g := range all {
		if !g.led {
			return g.n, g.name, nil
		}
	}
	return 0, "", err
}

// groupName is the word of a stage's group k by the row that handed it, "" at a stage with no groups; a row with no word is
// refused, since the empty word would read every group's rows.
func (r *runner) groupName(st leadStage, k int) (string, error) {
	if st.GroupsMax == 0 {
		return "", nil
	}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return "", err
	}
	name := str(stepRow(rs, st.ID, k)["group_name"])
	if name == "" {
		return "", fmt.Errorf("free: the rows name no group for group %d of the stage %s, so the step cannot go on; end it: factory free resume --task %s --choice stop", k, st.ID, r.rec.ID)
	}
	return name, nil
}

// named is a story's stage with the group's word in its label, for a text a person reads; a free stage stays as its row says.
func (r *runner) named(st leadStage, group string) leadStage {
	if st.Story != nil {
		st.Label = ledLabel(r.led, st.ID, knowledge.OneLine(r.s, group))
	}
	return st
}

// stepRow is the last stage_start row of a stage and group, nil when none.
func stepRow(rs []Row, stage string, k int) Row {
	for _, row := range slices.Backward(rs) {
		if kindOf(row) == "stage_start" && row["stage"] == stage && num(row, "group") == k {
			return row
		}
	}
	return nil
}

// stepInFlight is the stage_start row a record verb writes into and `exit check` judges: askingStage's step, refused with the
// way on.
func stepInFlight(rs []Row, id string) (Row, error) {
	row, err := askingStage(rs, id)
	if err != nil {
		err = fmt.Errorf("free: no step of the request %s is in flight (state: %s), so no row is written and nothing is checked; go on: factory free next --task %s", id, where(rs), id)
	}
	return row, err
}

// StepOf is the stage and the group's word of the step in flight, and whether it is a critic's: a row with no `critic`
// field is a performer's.
func StepOf(s local.Store, id string) (stage, group string, critic bool, err error) {
	rec, err := lookup(s, id)
	if err != nil {
		return "", "", false, err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return "", "", false, err
	}
	row, err := stepInFlight(rs, id)
	return str(row["stage"]), str(row["group_name"]), num(row, "critic") > 0, err
}

// leadStory hands a story's next step from `from`: at a grouped stage the group `from` names, else the next owed one; none owed,
// or an ungrouped stage passed, the next stage; after the last, the end.
func (r *runner) leadStory(from pos) error {
	for i := from.idx; i < len(r.led); i++ {
		st, k, name := r.led[i], 0, ""
		if st.GroupsMax > 0 {
			var err error
			if k, name, err = r.owed(st, from.group*btoi(i == from.idx)); err != nil {
				return err
			}
			if k == 0 {
				continue
			}
		}
		r.group = name // reset at an ungrouped stage: a stale name must not reach a later brief
		text, err := r.brief(st, k)
		if err != nil {
			return err
		}
		return r.hand(st, k, 1, text, false)
	}
	return r.finish()
}

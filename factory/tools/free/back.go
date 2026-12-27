// card: L-698CWD

// This file is the return after the check: the findings a checker sends back go to the step the row's `back` names, once.
package free

import (
	"slices"
	"strings"

	"factory/tools/knowledge"
)

// checkReturn hands the step that a checker's findings go back to, before row i is handed. The check_return row is written
// once, so nothing is checked twice and no second return starts; a row with no hand-out after it (a cut, a ceiling) is
// handed again.
func (r *runner) checkReturn(i int, rs []Row) error {
	back, err := r.at(r.table[i-1].Back)
	if err != nil {
		return err
	}
	st, from := r.table[back], r.table[i-1].ID
	at := slices.IndexFunc(rs, func(row Row) bool { return kindOf(row) == "check_return" && row["from"] == from })
	if at >= 0 && slices.ContainsFunc(rs[at:], func(row Row) bool { return kindOf(row) == "stage_start" && row["stage"] == st.ID }) {
		return nil
	}
	if at < 0 {
		d, err := r.load()
		if err != nil {
			return err
		}
		var ids, said []string
		for _, f := range d.SendBacks() {
			ids, said = append(ids, f.ID), append(said, f.Text("send_back"))
		}
		if ids == nil {
			return nil
		}
		if err = r.keepReturn(Row{"kind": "check_return", "stage": st.ID, "from": from, "findings": ids}, from, 0, said); err != nil {
			return err
		}
	}
	text, err := r.brief(st, 0)
	if err != nil {
		return err
	}
	return r.hand(st, 0, r.lastPage(st, 0), text, false)
}

// openReturn is the check_return row whose step has not passed its gate since, nil for none.
func openReturn(rs []Row, stage string) Row {
	c := lastKind(rs, "check_return")
	if c < 0 || rs[c]["stage"] != stage || slices.ContainsFunc(rs[c:], func(row Row) bool { return kindOf(row) == "gate" && row["stage"] == stage }) {
		return nil
	}
	return rs[c]
}

// withReturn adds the findings to every brief of the returned step until its gate: the fresh subagent of a gate's return
// would else never hear the checker's words.
func (r *runner) withReturn(rs []Row, stage, text string) (string, error) {
	row := openReturn(rs, stage)
	if row == nil {
		return text, nil
	}
	ids, _ := strs(row["findings"])
	said, _ := strs(row["problems"])
	var lines []string
	for n := range min(len(ids), len(said)) {
		lines = append(lines, "- "+ids[n]+": "+knowledge.OneLine(r.s, said[n]))
	}
	part, err := r.render("part_check_return", "", map[string]string{"findings": strings.Join(lines, "\n"), "task": r.rec.Rel, "task_id": r.rec.ID})
	return strings.TrimRight(text, "\n") + "\n\n" + part, err
}

// afterCheck is the position after the gate of a returned step, past the checker's row; false: this gate ends no return.
func (r *runner) afterCheck(rs []Row) (pos, bool) {
	g := lastKind(rs, "gate")
	c := lastKind(rs[:g], "check_return")
	if c < 0 || rs[c]["stage"] != rs[g]["stage"] {
		return pos{}, false
	}
	i, err := r.at(str(rs[c]["from"]))
	return pos{i + 1, 0}, err == nil
}

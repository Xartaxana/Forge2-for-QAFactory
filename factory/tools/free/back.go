// card: L-698CWD

// This file is the return after the check: the findings a checker sends back go to the step the row's `back` names, once.
package free

import (
	"fmt"
	"strings"

	"factory/tools/knowledge"
	story "factory/tools/record" // the tests of this package have a `record` of their own
)

// checkReturn hands the step that a checker's findings go back to, before row i is handed. The table allows a flow one row with
// checkers, so one `back`: the check_return row is written once, no second return starts, and a row with no hand-out after it
// (a cut, a ceiling) is handed again.
func (r *runner) checkReturn(i int, rs []Row) error {
	c := lastKind(rs, "check_return")
	if c >= 0 && c < lastKind(rs, "stage_start") {
		return nil
	}
	back, err := r.at(r.table[i-1].Back)
	if err != nil {
		return err
	}
	st, from := r.table[back], r.table[i-1].ID
	if c < 0 {
		d, err := story.Load(r.s, r.rec.ID)
		if err != nil {
			return fmt.Errorf("free: %w", err)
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

// returnOpen: the step the check sent findings back to has not passed its gate since; no other step is handed meanwhile.
func returnOpen(rs []Row) bool { return lastKind(rs, "check_return") > lastKind(rs, "gate") }

// withReturn adds the findings to every brief of the returned step until its gate: the fresh subagent of a gate's return
// would else never hear the checker's words.
func (r *runner) withReturn(rs []Row, text string) (string, error) {
	if !returnOpen(rs) {
		return text, nil
	}
	row := rs[lastKind(rs, "check_return")]
	ids, _ := strs(row["findings"])
	said, _ := strs(row["problems"])
	var lines []string
	for n := range min(len(ids), len(said)) {
		lines = append(lines, "- "+ids[n]+": "+knowledge.OneLine(r.s, said[n]))
	}
	part, err := r.render("part_check_return", "", map[string]string{"findings": strings.Join(lines, "\n"), "task": r.rec.Rel, "task_id": r.rec.ID})
	return strings.TrimRight(text, "\n") + "\n\n" + part, err
}

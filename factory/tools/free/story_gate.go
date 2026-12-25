// card: C4-1

package free

import (
	"fmt"
	"slices"
	"strings"

	exitcheck "factory/tools/exit_check"
	"factory/tools/knowledge"
	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
)

// storyExit is what a story's gate finds beside the free form of its stage, if it has one: what the record lacks by the stage's
// story rows, and, at the report, what T4 asks of a story alone.
func (r *runner) storyExit(st leadStage, pred string, k int) (problems []string, err error) {
	r.seen = nil
	_, own, err := r.predicates(st)
	if err != nil {
		return nil, err
	}
	if len(own) > 0 || pred == "" { // no row at all is Check's unknown, never a pass
		if problems, r.seen, err = r.storyProblems(st, own, k); err != nil {
			return nil, err
		}
	}
	if pred == pagescheck.SaveForm {
		name := shown(r.s.Project, r.rec.Dir+"/save.json")
		doc, _ := readObject(r.s.Project, r.rec.Dir, "save.json")
		problems = append(append(problems, noVerdict(doc, name)...), noStoryRow(doc, name)...)
	}
	return problems, nil
}

// storyProblems judges the record by the stage's story rows for the group of the step in flight, in the free gates' form: what
// is missing, then the way out. An unknown is a problem too. The diagnostics come apart: they give no return.
func (r *runner) storyProblems(st leadStage, rules []pagescheck.GateRule, k int) (problems, seen []string, err error) {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return nil, nil, err
	}
	group := str(stepRow(rs, st.ID, k)["group_name"])
	if st.GroupsMax > 0 && group == "" { // the empty word reads every group's rows: only for a stage with no groups
		return nil, nil, fmt.Errorf("free: the rows name no group for group %d of the stage %s, so its gate cannot judge it", k, st.ID)
	}
	d, err := storyRecordOf(r.s, r.rec)
	if err != nil {
		return nil, nil, err
	}
	res := exitcheck.Check(rules, exitcheck.Input{Story: d, Stage: st.ID, Group: group, Package: r.s.Package})
	for _, debt := range res.Debts {
		problems = append(problems, debt.What+wayOut+strings.Join(debt.Doors, "; "))
	}
	for _, u := range res.Unknowns {
		problems = append(problems, u.Rule+": "+u.Why+wayOut+"say in your final message what could not be judged")
	}
	for _, note := range res.Diagnostics {
		seen = append(seen, note.Row+": "+note.What+"; "+note.Door)
	}
	return problems, seen, nil
}

// notLed are the names of a grouped stage's groups with no gate row, each on one line.
func (r *runner) notLed(st leadStage) ([]string, error) {
	if st.GroupsMax == 0 {
		return nil, nil
	}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	d, err := storyRecordOf(r.s, r.rec)
	var names []string
	for _, g := range slices.DeleteFunc(groupsOf(d, rs, st.ID), func(g group) bool { return g.led }) {
		names = append(names, knowledge.OneLine(r.s, g.name))
	}
	return names, err
}

// storyLeft is a story's gate with a problem left after the one return: a dead end, which keeps the group for `retry`.
func (r *runner) storyLeft(st leadStage, k int, problems []string) error {
	if len(problems) == 0 {
		return nil
	}
	why, err := r.render("part_why_gate", "", map[string]string{"problems": strings.Join(problems, "; ")})
	if err != nil {
		return err
	}
	names, err := r.notLed(st)
	if err != nil {
		return err
	}
	if len(names) > 0 {
		row, err := linesRow(r.items, "part_why_gate", 1)
		if err != nil {
			return err
		}
		more, err := rows.RenderBrief(row.Lines[0], map[string]string{"groups": strings.Join(names, ", ")})
		if err != nil {
			return err
		}
		why += more
	}
	return deadEnd(r.s, r.rec, st.freeRow(), why, deadAsk{kind: "part_dead_end"}, k)
}

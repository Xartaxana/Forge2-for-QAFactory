// card: C4-1

package free

import (
	"fmt"
	"io"
	"slices"
	"strings"

	exitcheck "factory/tools/exit_check"
	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	storyrecord "factory/tools/record"
	"factory/tools/rows"
)

// storyExit is what a story's gate finds beside the free form of its stage, if it has one: what the record lacks by the stage's
// story rows, and, at the report, what T4 asks of a story alone. What an earlier group lacks is no form problem: groupDebts.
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
	group, err := r.groupName(st, k)
	if err != nil {
		return nil, nil, err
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

// groupDebts are the lines of groupsLeft at the last led stage: each is given back once, then stands as a debt, and the report
// is taken (W-818CWD, D-129CWD: it replaced seams Q51's refusal, since a step may have no way to meet the line).
func (r *runner) groupDebts(st leadStage) (know []leftover, err error) {
	if st.ID != r.led[len(r.led)-1].ID {
		return nil, nil
	}
	lines, err := r.groupsLeft()
	for _, line := range lines {
		know = append(know, leftover{problem: line, debt: true})
	}
	return know, err
}

// owesReturn: the gate's one return is still to be given. In a story a debt an earlier brief of this stage and group was given
// back for is not given back again after a retry or an answer: sent again, the step is taken.
func (r *runner) owesReturn(st leadStage, k int, form []string, know []leftover) (bool, error) {
	if r.returned || st.Story == nil || len(form) > 0 {
		return !r.returned && len(form)+len(know) > 0, nil
	}
	rs, err := readRows(r.s, r.rec)
	var said []string
	for _, row := range rs[:max(0, lastKind(rs, "stage_start"))] { // a return no brief carried yet is still owed
		if kindOf(row) == "gate_return" && row["stage"] == st.ID && num(row, "group") == k {
			was, _ := strs(row["problems"])
			said = append(said, was...)
		}
	}
	return slices.ContainsFunc(know, func(l leftover) bool { return !slices.Contains(said, l.problem) }), err
}

// groupsLeft is what the last stage's exit asks of every earlier grouped stage, group by group (seams Q51): a later step can
// withdraw a needed row after that group's gate passed, and no gate is run again then. Its step cannot write a row of that
// group, so the line names no command for it, and it warns once (W-818CWD).
func (r *runner) groupsLeft() (problems []string, err error) {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	d, err := storyRecordOf(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	for _, st := range r.led[:len(r.led)-1] {
		if st.GroupsMax == 0 {
			continue
		}
		more, err := r.stageLeft(d, rs, st)
		if err != nil {
			return nil, err
		}
		problems = append(problems, more...)
	}
	return problems, nil
}

// stageLeft is groupsLeft for one grouped stage, by that stage's own story rows.
func (r *runner) stageLeft(d storyrecord.Story, rs []Row, st leadStage) (problems []string, err error) {
	const way = wayOut + "this step cannot write that group's row. Name the group and what it lacks in the answer among what is not proven, and claim nothing in the verdict that rests on it. If nobody led the group and its check no longer holds, withdraw the check (factory record stale) and this line goes. This line gives the report back once; it does not hold the report a second time"
	_, own, err := r.predicates(st)
	if err != nil {
		return nil, err
	}
	for _, name := range groupNames(d, rs, st.ID) {
		d := corrected(d, st.ID, name)
		res := exitcheck.Check(own, exitcheck.Input{Story: d, Stage: st.ID, Group: name, Package: r.s.Package})
		label := r.named(st, name).Label + ": "
		for _, debt := range res.Debts {
			problems = append(problems, label+debt.What+withdrawn(d, st.ID, name, debt.Row)+way)
		}
		for _, u := range res.Unknowns {
			problems = append(problems, label+u.Rule+": "+u.Why+way)
		}
	}
	return problems, nil
}

// corrected is the record with every row that replaces one of the group's, by any later step, read as the group's own; but an
// empty word beside a live row of the group's section keeps its writer: read as the group's, the two would contradict (N1).
func corrected(d storyrecord.Story, stage, group string) storyrecord.Story {
	written := d.Rows
	d.Rows = slices.Clone(written)
	own := map[string]bool{}
	for i := range d.Rows {
		row := &d.Rows[i]
		if own[row.Supersedes] {
			row.Stage, row.Group = stage, group
		}
		own[row.ID] = row.Stage == stage && row.Group == group
	}
	filled := func(x storyrecord.Item) bool { return own[x.ID] && x.Empty == "" }
	for i, row := range written {
		if row.Empty != "" && own[row.ID] && slices.ContainsFunc(d.Live(row.Section), filled) {
			d.Rows[i].Stage, d.Rows[i].Group = row.Stage, row.Group
		}
	}
	return d
}

// groupNames are the words of a grouped stage's groups: any a brief was handed for, whose checks may be withdrawn since, and
// those the live checks plan. Not groupsOf: with no live check it names `all`, a group nobody planned or led.
func groupNames(d storyrecord.Story, rs []Row, stage string) (names []string) {
	for _, row := range rs {
		if name := str(row["group_name"]); kindOf(row) == "stage_start" && row["stage"] == stage && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for _, check := range d.Live("checks") {
		if check.Empty == "" && !slices.Contains(names, groupOf(check)) {
			names = append(names, groupOf(check))
		}
	}
	return names
}

// withdrawn names the stale rows of a stage, group and section, "" with none: the row a later step took.
func withdrawn(d storyrecord.Story, stage, group, section string) string {
	var ids []string
	for _, row := range d.Rows {
		if row.State == "stale" && row.Stage == stage && row.Group == group && row.Section == section {
			ids = append(ids, row.ID)
		}
	}
	if len(ids) == 0 {
		return ""
	}
	return " (withdrawn: " + strings.Join(ids, ", ") + ")"
}

// foundNow is the gate's own run over the stage and group a stage_start or waiting row names, with nothing written.
func foundNow(s local.Store, rec Record, row Row) (r *runner, st leadStage, form []string, know []leftover, err error) {
	if r, err = newRunner(s, rec); err != nil {
		return
	}
	i, err := r.at(str(row["stage"]))
	if err != nil {
		return
	}
	st = r.led[i]
	form, know, err = r.problems(st, num(row, "group"))
	return
}

// ExitCheck prints what the gate of a story's step in flight would name, and writes nothing.
func ExitCheck(s local.Store, id string, out io.Writer) error {
	rec, err := lookup(s, id)
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	if flowOf(rs) == "" {
		return fmt.Errorf("free: %s is a free request, which has no exit check; its gate runs at factory free next --task %s", id, id)
	}
	row, err := stepInFlight(rs, id)
	if err != nil {
		return err
	}
	if _, err = storyRecordOf(s, rec); err != nil { // at every stage, as `next`: the report's own gate opens none
		return err
	}
	r, _, form, know, err := foundNow(s, rec, row)
	if err != nil {
		return err
	}
	return r.sayFound(out, texts(form, know))
}

// sayFound prints the lines a return would hold, each masked and on one line: they quote words of the request's files, and a
// token may stand on the line after its word. A problem left is an error, so the exit code is not 0.
func (r *runner) sayFound(out io.Writer, problems []string) error {
	p := &printer{w: out}
	for _, problem := range problems {
		p.printf("- %s\n", knowledge.OneLine(r.s, problem))
	}
	if len(problems) == 0 {
		p.printf("nothing is missing; end your step\n")
	}
	for i, line := range r.seen {
		r.seen[i] = knowledge.OneLine(r.s, line)
	}
	seen, err := r.seenText()
	if err != nil {
		return err
	}
	if seen != "" {
		p.printf("%s\n", seen)
	}
	if p.err == nil && len(problems) > 0 {
		return fmt.Errorf("free: %d to meet before you end your step", len(problems))
	}
	return p.err
}

// notLed are the names of a grouped stage's groups with no gate row, each on one line.
func (r *runner) notLed(st leadStage) ([]string, error) {
	if st.GroupsMax == 0 {
		return nil, nil
	}
	all, err := r.groupsOf(st.ID)
	var names []string
	for _, g := range all {
		if !g.led {
			names = append(names, knowledge.OneLine(r.s, g.name))
		}
	}
	return names, err
}

// storyLeft is a story's gate with a problem left after the one return: a dead end, which names the group and
// keeps it for `retry`.
func (r *runner) storyLeft(st leadStage, k int, problems []string) error {
	if len(problems) == 0 {
		return nil
	}
	group, err := r.groupName(st, k) // from the rows: a gate taken up after a cut has no r.group
	if err != nil {
		return err
	}
	names, err := r.notLed(st)
	if err != nil {
		return err
	}
	m := &maker{items: r.items}
	why := m.part("part_why_gate", "", map[string]string{"problems": strings.Join(problems, "; ")})
	if len(names) > 0 {
		row, err := linesRow(r.items, "part_why_gate", 1)
		if err != nil {
			return err
		}
		why += m.fill(row.Lines[0], map[string]string{"groups": strings.Join(names, ", ")})
	}
	if m.err != nil {
		return m.err
	}
	return deadEnd(r.s, r.rec, r.named(st, group), why, deadAsk{kind: "part_dead_end"}, k)
}

// targetDoor is the way out of every problem of the targets: the stage's own record rows.
const targetDoor = "the plan named here is the first stage's list; leave one `findings` row of this stage whose `text` is the ```targets block your brief shows (factory record add), or put your own row right (factory record revise)"

// storyBlock is the block of targets a stage itself last left: a later stage that revises the row cannot remove it unseen.
// Among withdrawn rows a block that does not parse is passed over.
func storyBlock(d storyrecord.Story, stage, state string) (v any) {
	replaced := map[string]bool{}
	for _, row := range d.Rows {
		if row.Stage == stage {
			replaced[row.Supersedes] = true
		}
	}
	for _, row := range d.Rows {
		if row.Section != "findings" || row.Stage != stage || row.State != state || replaced[row.ID] || row.Text("mark") != "" { // a critic may quote a block
			continue
		}
		if b, found := journal.NamedBlock([]byte(row.Text("text")), "targets"); found && (b != nil || state == "live") {
			v = b
		}
	}
	return v
}

// storyPlan is the first stage's list in the free plan's form, for the free route's own checks and brief block. A list a later
// stage withdrew still stands for the later stages; the first stage's own gate reads live rows alone.
func (r *runner) storyPlan(d storyrecord.Story, st leadStage) Plan {
	first := r.led[0].ID
	block := storyBlock(d, first, "live")
	if block == nil && st.ID != first {
		block = storyBlock(d, first, "stale")
	}
	p := Plan{Route: "story"}
	p.Targets, p.TargetsSet = readTargets(block)
	return p
}

// targetGate: the first stage owes the list, a form problem; a stage whose own row names the slot `scope` owes the account, a
// leftover that becomes a debt after the one return, as on the free route; any other stage opens no record.
func (r *runner) targetGate(st leadStage) (form []string, know []leftover, err error) {
	row, _ := rows.FindAssignment(r.items, "performer", st.ID)
	first := r.led[0].ID
	account := strings.Contains(row.Text, "%(scope)s")
	if st.ID != first && !account {
		return nil, nil, nil
	}
	d, err := storyRecordOf(r.s, r.rec)
	if err != nil {
		return nil, nil, err
	}
	p := r.storyPlan(d, st)
	if !account {
		for _, problem := range targetProblems(p, true) {
			form = append(form, problem+wayOut+targetDoor)
		}
		return form, nil, nil
	}
	for _, problem := range accountProblems(p, "findings of "+first, storyBlock(d, st.ID, "live"), "findings of "+st.ID, "no ```targets block holding a JSON list") {
		know = append(know, leftover{problem: problem + wayOut + targetDoor, debt: true})
	}
	return nil, know, nil
}

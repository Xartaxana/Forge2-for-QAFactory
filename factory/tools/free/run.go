// card: L-467LOQ (node N4a)

package free

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"factory/tools/collect"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
)

// errStop ends the step: a dead end or a stop has been written.
var errStop = errors.New("free: the request stops here")

type runner struct {
	s        local.Store
	rec      Record
	claim    string
	table    []rows.FreeStage
	items    []rows.Assignment
	index    []string
	plan     *Plan
	onboard  bool   // the request's start row is the onboarding's: no planner ran, `plan` is the route alone (W-653LOQ)
	live     bool   // the request's mode is live and nobody said `without`: every brief ends with part_ask
	answers  []int  // the questions the coming brief delivers (the `answer` field of its stage_start row)
	once     string // the why of a stage that has one run left (a `retry`, 13.8): its failure is a dead end at once
	returned bool   // the stage's one return was already handed back (its pending stage_start row says so)
	out      io.Writer
}

// errHanded ends a `next` step that wrote a brief for the agent.
var errHanded = errors.New("free: a brief was handed on")

func newRunner(s local.Store, rec Record, claimID string) (*runner, error) {
	s.Request = rec.ID // only their answer of this request ends a row of their answer (knowledge.answerRule)
	r := &runner{s: s, rec: rec, claim: claimID}
	rs, err := readRows(s, rec)
	if err != nil {
		return nil, err
	}
	r.live = !unattended(rs)
	if r.table, err = freeTable(s); err != nil {
		return nil, err
	}
	if r.items, err = rows.ReadAssignments(s.Package); err != nil {
		return nil, err
	}
	ix, err := pagescheck.ReadIndex(s.Package)
	if err != nil {
		return nil, err
	}
	for _, p := range ix.Pages {
		r.index = append(r.index, p.ID)
	}
	return r, r.onboardPlan(rs)
}

// onboardPlan gives an onboarding request its plan from the start row itself: the route is the onboarding row's own, read from the
// table, so no planner and no T1 stand before the executor, and no step reads a plan file nobody wrote
// (W-653LOQ: only the executor is called for the onboarding).
func (r *runner) onboardPlan(rs []Row) error {
	if !isOnboarding(rs) {
		return nil
	}
	row := onboardRow(r.table)
	if len(row.RunsOn) != 1 { // the route is the row's only word: a pick among several would be a silent default (F4)
		return local.PackageDefect("the onboarding row of the stages table must name exactly one route in runs_on, and this request is the onboarding")
	}
	// The row's own page is the executor's page, so the saver's path line has its one step as for any route (F1).
	if row.Page == "" { // no page: no path step, the request would never end and nothing would say so (F5)
		return local.PackageDefect("the onboarding row " + row.ID + " of the stages table must name its page, and this request is the onboarding")
	}
	r.onboard, r.plan = true, &Plan{Route: row.RunsOn[0], ExecutorPages: []string{row.Page}}
	return nil
}

// pos is where the stages go on from: a table row and, for a grouped stage, its group.
type pos struct{ idx, group int }

func (r *runner) stages(from pos) error {
	if err := r.planBefore(from); err != nil {
		return err
	}
	for i, st := range r.table {
		if i < from.idx || i == 0 && r.onboard || i > 0 && !slices.Contains(st.RunsOn, r.plan.Route) {
			continue
		}
		if err := r.stageGroups(i, st, from); err != nil {
			return err
		}
	}
	if err := r.saveOnce(); err != nil {
		return err
	}
	return appendRow(r.s, r.rec, Row{"kind": "done", "debts": len(r.debts())}, r.claim)
}

// planBefore is the plan and the doubt saver for a step that starts past T1; the helpers below keep stages under the
// function bound (t-10393LOQ).
func (r *runner) planBefore(from pos) error {
	if from.idx > 0 && r.plan == nil {
		if err := r.readPlan(); err != nil {
			return err
		}
	}
	if from.idx > 0 && !r.onboard { // no planner, no doubt to save
		if err := r.doubtOnce(); err != nil { // a step cut right after T1's gate row, before the doubt saver wrote its row
			return err
		}
	}
	return nil
}

// stageGroups runs table row i: its one stage, or its groups from where the step starts; after T1 the plan is read and
// the doubt saver runs.
func (r *runner) stageGroups(i int, st rows.FreeStage, from pos) error {
	var err error
	if st.GroupsMax == 0 {
		err = r.stage(st, 0)
	}
	for k := max(1, from.group*btoi(i == from.idx)); st.GroupsMax > 0 && k <= len(r.plan.Checks) && err == nil; k++ {
		err = r.stage(st, k) // group k+1 only after group k's gate row
	}
	if err == nil && i == 0 {
		if err = r.readPlan(); err == nil {
			err = r.doubtOnce()
		}
	}
	return err
}

// saveOnce runs the savers unless a `saved` row says they ran. P-NS5: a `saved` row records that the savers ran, so a
// step cut between them and `done` does not write a second path line (the knowledge tool refuses a duplicate
// row, collect does not refuse a second line).
func (r *runner) saveOnce() error {
	rs, err := readRows(r.s, r.rec)
	if err != nil || lastKind(rs, "saved") >= 0 {
		return err
	}
	if err = mayWrite(rs, r.claim, r.rec.ID); err != nil { // a stopped request writes no knowledge row, no collect line (F2)
		return err
	}
	if err = r.save(); err == nil {
		err = appendRow(r.s, r.rec, Row{"kind": "saved"}, r.claim)
	}
	return err
}

// doubtOnce runs the doubt saver once per T1 pass: a `doubted` row after T1's last gate row says it ran, so a step cut
// between the gate row and the saver runs it, and one after it does not write a second entry (P-NS5's sibling).
func (r *runner) doubtOnce() error {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	g := -1
	for i, row := range rs {
		if kindOf(row) == "gate" && row["stage"] == r.table[0].ID {
			g = i
		}
	}
	if g >= 0 && lastKind(rs, "doubted") > g {
		return nil
	}
	if err = mayWrite(rs, r.claim, r.rec.ID); err != nil { // as saveOnce: no collect line after a stop (F2)
		return err
	}
	if r.plan == nil {
		err = r.readPlan()
	}
	if err == nil {
		err = r.doubt()
	}
	if err == nil {
		err = appendRow(r.s, r.rec, Row{"kind": "doubted"}, r.claim)
	}
	return err
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// at is a stage's table row; a stage the table no longer names is an error.
func (r *runner) at(id string) (int, error) {
	if i := slices.IndexFunc(r.table, func(st rows.FreeStage) bool { return st.ID == id }); i >= 0 {
		return i, nil
	}
	return 0, fmt.Errorf("free: the stage %q of the rows is not in the stages table", id)
}

// overGate is a gate row no stage_start followed: the gate's leftovers step runs again for what a cut step did not
// write (T1 form problems -> its dead end, dropped ids, debts, each counted from the rows after the gate row), then the stage after
// the gate starts. A `problems` field that cannot be read runs the gate again (a gate never passes on an unknown).
func (r *runner) overGate(rs []Row) (pos, error) {
	g := lastKind(rs, "gate")
	if g < 0 {
		return pos{}, nil
	}
	i, err := r.at(str(rs[g]["stage"]))
	if err != nil {
		return pos{}, err
	}
	st, k := r.table[i], num(rs[g], "group")
	pred, err := r.predicate(st)
	if err != nil {
		return pos{}, err
	}
	raw, has := rs[g]["problems"]
	form, read := strs(raw) // null and [] are a passed gate; absent, a string or a non-string element are unread
	var know []leftover
	if unread := !read && (!has || raw != nil); unread || pred == pagescheck.PlanForm && len(form) > 0 {
		again, kn, err := r.problems(st, k)
		if err != nil {
			return pos{}, err
		}
		if unread {
			form, know = again, kn
		} else {
			form, know = split(form, kn)
		}
	}
	if err = r.left(st, k, pred, form, know, rs[g+1:]); err != nil {
		return pos{}, err
	}
	return r.afterGate(rs)
}

// split is T1's recorded problems told apart again: the texts of the recomputed knowledge leftovers are knowledge, the rest form.
func split(was []string, know []leftover) (form []string, kept []leftover) {
	for _, l := range know {
		if slices.Contains(was, l.problem) {
			kept = append(kept, l)
		}
	}
	for _, p := range was {
		if !slices.ContainsFunc(kept, func(l leftover) bool { return l.problem == p }) {
			form = append(form, p)
		}
	}
	return form, kept
}

// afterGate is the position after the last gate row: the next group of a checker stage, else the next stage.
func (r *runner) afterGate(rs []Row) (pos, error) {
	g := lastKind(rs, "gate")
	if g < 0 {
		return pos{}, nil
	}
	i, err := r.at(str(rs[g]["stage"]))
	if err != nil {
		return pos{}, err
	}
	if r.table[i].GroupsMax > 0 {
		return pos{i, num(rs[g], "group") + 1}, nil
	}
	return pos{i + 1, 0}, nil
}

// fresh clears a checker's replies before its restart from page 1 (a non-checker has none).
func (r *runner) fresh(k int) error {
	if k == 0 {
		return nil
	}
	return retireSaid(r.s, r.rec, k)
}

// afterDeadEnd reads the choice the claim row carries: `retry` gives the dead stage one fresh launch (its failure ->
// part_why_retry, 13.8); `without` names the dead checker's pages unchecked in its said file and goes on, or at the last stage goes
// past the table to the savers, which keep their answers' rows (L-509LOQ NH).
func (r *runner) afterDeadEnd(rs []Row, de, mine Row) (pos, error) {
	id, k := str(de["stage"]), 0
	for j := len(rs) - 1; j >= 0 && k == 0; j-- { // the dead launch's group is the last one started for the stage
		if kindOf(rs[j]) == "stage_start" && rs[j]["stage"] == id {
			k = num(rs[j], "group")
			break
		}
	}
	i, err := r.at(id)
	if err != nil {
		return pos{}, err
	}
	switch str(mine["choice"]) {
	case "retry":
		r.once = "part_why_retry"
		return pos{i, k}, r.fresh(k)
	case "without":
		return r.goneWithout(i, k)
	}
	return pos{}, errors.New("free: the claim over a dead end names no choice; nothing was launched")
}

// goneWithout names dead checker k's pages unchecked in its said file and goes on with the next group; at the last stage (k < 1, the
// table row whose exit is the save form) it returns the position past the table, so `stages` runs the savers and ends `done`, writing
// no said file and no state row; any other row errs. A helper so afterDeadEnd stays under the function bound (t-10393LOQ).
func (r *runner) goneWithout(i, k int) (pos, error) {
	if err := errors.Join(r.fresh(k), r.readPlan()); err != nil {
		return pos{}, err
	}
	if k < 1 {
		p, err := r.predicate(r.table[i])
		if err == nil && p == pagescheck.SaveForm {
			return pos{len(r.table), 0}, nil
		}
		return pos{}, errors.Join(err, errors.New("free: only a checker or the last stage is gone without")) // a read error is not the verdict
	}
	unchecked, err := r.render("part_unchecked", r.table[len(r.table)-1].ID, nil)
	if err != nil {
		return pos{}, err
	}
	for p := range r.plan.Checks[k-1].Pages {
		if err = writeSaid(r.s, r.rec, r.table, r.plan, k, p+1, unchecked); err != nil {
			return pos{}, err
		}
	}
	return pos{i, k + 1}, nil
}

func (r *runner) readPlan() error {
	if r.onboard {
		return nil // the route is the start row's; plan.json was never written
	}
	pl, problem := readPlan(r.s.Project, r.rec.Dir)
	if problem != "" {
		return fmt.Errorf("free: the plan cannot be read after its gate: %s", problem)
	}
	r.plan = &pl
	return nil
}

func (r *runner) debts() []Row {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return nil // an unreadable rows file counts no debt, as it did before (t-10393LOQ)
	}
	return kindRows(rs, "debt")
}

// brief is the stage's performer row rendered over its slots; k is the checker's number (0: not a checker).
func (r *runner) brief(st rows.FreeStage, k int) (string, error) {
	vals, err := slots(r.s, r.rec, st, r.plan, k)
	if err != nil {
		return "", err
	}
	row, _ := rows.FindAssignment(r.items, "performer", st.ID)
	text, err := rows.RenderBrief(row.Text, vals)
	if err != nil || !r.live {
		return text, err
	}
	ask, err := r.render("part_ask", "", map[string]string{"task_id": r.rec.ID}) // NQ is its one appender: live mode only, both roads (C-14)
	return strings.TrimRight(text, "\n") + "\n\n" + ask, err
}

// predicate is the stage's exit predicate: the free row names a gate-rules rule (T1..T4), the rule its predicate (E10).
func (r *runner) predicate(st rows.FreeStage) (string, error) {
	rules, err := pagescheck.ReadGateRules(r.s.Package)
	if err != nil {
		return "", err
	}
	for _, rule := range rules {
		if rule.ID == st.Exit {
			if _, ok := Gates[rule.Predicate]; ok {
				return rule.Predicate, nil
			}
		}
	}
	return "", fmt.Errorf("free: exit %q of %s names no gate rule with a free gate", st.Exit, st.ID)
}

// problems runs the stage's gate by its exit predicate (E10); T1 also checks the plan's knowledge ids. It passes the record's
// absolute folder: a gate reads it from wherever the process stands, which need not be the project root.
// On a readable plan T1's form problems and its knowledge leftovers are both given, for the one return (F4).
func (r *runner) problems(st rows.FreeStage, k int) (form []string, know []leftover, err error) {
	pred, err := r.predicate(st)
	if err != nil {
		return nil, nil, err
	}
	form = Gates[pred](r.s.Project, r.rec.Dir, k, r.index, r.table)
	if pred == pagescheck.OnboardForm {
		return append(form, r.onboardRefs()...), nil, nil
	}
	if pred != pagescheck.PlanForm {
		return form, nil, nil
	}
	pl, problem := readPlan(r.s.Project, r.rec.Dir)
	if problem != "" {
		return form, nil, nil
	}
	why, err := r.onboardRoute(pl.Route)
	if err != nil {
		return form, nil, err
	}
	if why != "" {
		form = append(form, why)
	}
	// plan.json `learned` is read from the plan alone, so an unreadable store leaves it standing (N3)
	know = learnedLeftovers(r.s.Project, pl, shown(r.s.Project, filepath.Join(r.rec.Dir, "plan.json")))
	idx, live, err := knowledge.Index(r.s)
	if err != nil {
		return form, know, nil // an unreadable store hinders nothing (the brief says so, F8)
	}
	form = append(form, unknownScopes(r.s, pl.Scope)...)
	return form, append(know, droppedKnowledge(pl, live, idx == "")...), nil
}

// unknownScopes are T1's membership problems of the plan's `scope`: a name the store does not know returns to the planner
// in ScopeKnown's words, as a form problem and not a dropped id (N4 item 5). A malformed name is the gate's own problem.
func unknownScopes(s local.Store, scope []string) (out []string) {
	for _, w := range scope {
		if knowledge.ScopeForm(w) != nil {
			continue
		}
		if err := knowledge.ScopeKnown(s, w); err != nil {
			out = append(out, err.Error())
		}
	}
	return out
}

// texts is the problem sentences of both kinds, in one list.
func texts(form []string, know []leftover) []string {
	out := slices.Clone(form)
	for _, l := range know {
		out = append(out, l.problem)
	}
	return out
}

// gate is the stage's gate: problems go back once (giveBack: gate_return, then a new brief), then leftovers are
// handled by the exit's kind: plan_form -> a dead end, a knowledge id -> a dropped row, any other -> a debt row.
func (r *runner) gate(st rows.FreeStage, k int) error {
	pred, err := r.predicate(st)
	if err != nil {
		return err
	}
	form, know, err := r.problems(st, k)
	if err != nil {
		return err
	}
	if all := texts(form, know); len(all) > 0 && !r.returned {
		return r.giveBack(st, k, all)
	}
	if err = r.changes(st, k); err != nil { // after the return, so its writes are seen too (F1 of the plan review)
		return err
	}
	if err := appendRow(r.s, r.rec, Row{"kind": "gate", "stage": st.ID, "group": k, "problems": texts(form, know)}, r.claim); err != nil {
		return err
	}
	return r.left(st, k, pred, form, know, nil)
}

// left handles a gate's leftovers by the exit's kind, skipping those the rows after the gate row (after) already hold: rows are
// written in order, so a count tells how many were written (a later step finishes what a cut one began, none twice).
func (r *runner) left(st rows.FreeStage, k int, pred string, form []string, know []leftover, after []Row) error {
	if pred == pagescheck.PlanForm {
		written := len(kindRows(after, "knowledge_dropped")) + len(kindRows(after, "debt")) // both kinds of `know`, written in its order (N3)
		return r.planLeft(st, pred, form, know[min(len(know), written):])
	}
	for _, p := range form[min(len(form), len(kindRows(after, "debt"))):] {
		if err := r.debt(st, k, p); err != nil {
			return err
		}
	}
	return nil
}

// planLeft is T1's leftovers after its gate row: form problems -> a dead end, else the plan read again and one
// `knowledge_dropped` row per dropped id, one `debt` row per `learned` problem; a helper so gate stays under the function bound (t-10393LOQ).
func (r *runner) planLeft(st rows.FreeStage, pred string, form []string, know []leftover) error {
	if len(form) > 0 {
		kind, slots := "part_why_form", map[string]string{"problems": strings.Join(form, "; ")}
		if r.once != "" {
			kind, slots = r.once, nil // the one launch a retry gave failed the form again (13.8)
		}
		why, err := r.render(kind, "", slots)
		if err != nil {
			return err
		}
		return deadEnd(r.s, r.rec, r.claim, st, why, choicesFor(r.items, pred, st))
	}
	if err := r.readPlan(); err != nil {
		return err
	}
	for _, l := range know {
		row := Row{"kind": "knowledge_dropped", "what": l.what, "problem": l.problem}
		if l.debt {
			row = Row{"kind": "debt", "stage": st.ID, "group": 0, "problem": l.problem, "line": st.Label + ": " + l.problem}
		}
		if err := appendRow(r.s, r.rec, row, r.claim); err != nil {
			return err
		}
	}
	return nil
}

// giveBack is the gate's one return: a second brief with the problems, for a fresh subagent (errHanded).
func (r *runner) giveBack(st rows.FreeStage, k int, all []string) error {
	text, err := r.render("gate_return", "", map[string]string{"problems": strings.Join(all, "\n- ")})
	if err != nil {
		return err
	}
	// the returned text was found only in session transcripts (run n7-20, W-675LOQ): keep it in the rows and for the collector.
	// Once per send, as doubtOnce: a gate_return row after the stage's last stage_start says this return was kept, so a `next`
	// that died between the row and the handed stage_start does not write a second row and file on re-entry.
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	if !returnKept(rs, st.ID, k) {
		if err = appendRow(r.s, r.rec, Row{"kind": "gate_return", "stage": st.ID, "group": k, "problems": all}, r.claim); err != nil {
			return err
		}
		if _, err = collect.Return(r.s, st.ID, k, all); err != nil { // never blocks the request: a save_note row, as doubt does
			if err = r.note("gate_return", "collect refused the entry: "+err.Error()); err != nil {
				return err
			}
		}
	}
	return r.sendBack(st, k, text)
}

// returnKept: a gate_return row of the stage and group stands after the stage's last stage_start.
func returnKept(rs []Row, stage string, k int) bool {
	for i := len(rs) - 1; i >= 0; i-- {
		row := rs[i]
		if row["stage"] != stage || num(row, "group") != k {
			continue
		}
		switch kindOf(row) {
		case "stage_start":
			return false
		case "gate_return":
			return true
		}
	}
	return false
}

func (r *runner) render(kind, stage string, slots map[string]string) (string, error) {
	m := &maker{items: r.items}
	out := m.part(kind, stage, slots)
	return out, m.err
}

// attempt counts the stage_start rows of a stage and group, the coming one included (the frame spec's form).
func attempt(rs []Row, st rows.FreeStage, k int) int {
	return 1 + len(slices.DeleteFunc(kindRows(rs, "stage_start"), func(r Row) bool { return r["stage"] != st.ID || num(r, "group") != k }))
}

// choicesFor is the one computation of a dead end's choices (A 2): retry; without where the stage has a
// part_without row and its exit is neither plan_form nor work_form; stop.
func choicesFor(items []rows.Assignment, pred string, st rows.FreeStage) []string {
	out := []string{"retry"}
	if _, ok := rows.FindAssignment(items, "part_without", st.ID); ok && pred != pagescheck.PlanForm && pred != pagescheck.WorkForm {
		out = append(out, "without")
	}
	return append(out, "stop")
}

// deadEnd is the one dead-end step (ruling 7, N1): the start row's mode says whether a person is
// asked (live: a priced `dead_end` question) or the request stops with its debts (comparison, night: `stopped`).
func deadEnd(s local.Store, rec Record, claimID string, st rows.FreeStage, why string, choices []string) error {
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	if modeOf(rs) != "live" {
		if err = appendRow(s, rec, Row{"kind": "stopped", "stage": st.ID, "why": why}, claimID); err != nil {
			return err
		}
		return errStop
	}
	m := &maker{items: items}
	without := ""
	if slices.Contains(choices, "without") {
		without = m.part("part_without", st.ID, nil)
	}
	question := m.part("part_dead_end", "", map[string]string{"step": st.Label, "why": why, "without": without, "task": rec.Rel, "task_id": rec.ID, "choices": strings.Join(choices, ", ")})
	if m.err != nil {
		return m.err
	}
	if err = appendRow(s, rec, Row{"kind": "dead_end", "stage": st.ID, "why": why, "choices": choices, "question": question}, claimID); err != nil {
		return err
	}
	return errStop
}

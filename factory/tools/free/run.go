// card: L-467LOQ (node N4a)

package free

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"factory/tools/collect"
	"factory/tools/dashboard"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/opened"
	pagescheck "factory/tools/pages_check"
	story "factory/tools/record" // the tests of this package have a `record` of their own
	"factory/tools/rows"
)

// errStop ends the step: a dead end or a stop has been written.
var errStop = errors.New("free: the request stops here")

type runner struct {
	s        local.Store
	rec      Record
	table    []rows.FreeStage
	items    []rows.Assignment
	index    []string
	plan     *Plan
	onboard  bool         // the request's start row is the onboarding's: no planner ran, `plan` is the route alone (W-653LOQ)
	noPlan   bool         // no planner runs: the onboarding, and a flow, whose plan is the record's
	added    []story.Item // a flow's live added_pages rows
	live     bool         // the request's mode is live and nobody said `without`: every brief ends with part_ask
	answers  []int        // the questions the coming brief delivers (the `answer` field of its stage_start row)
	once     string       // the why of a stage that has one run left (a `retry`, 13.8): its failure is a dead end at once
	returned bool         // the stage's one return was already handed back (its pending stage_start row says so)
	cut      bool         // the coming brief is the step in flight handed once more (handCut)
	out      io.Writer

	held map[string]any // the replies the coming brief holds (`replies` of its stage_start row); nil: no field
}

// errHanded ends a `next` step that wrote a brief for the agent.
var errHanded = errors.New("free: a brief was handed on")

func newRunner(s local.Store, rec Record) (*runner, error) {
	s.Request = rec.ID // only their answer of this request ends a row of their answer (knowledge.answerRule)
	r := &runner{s: s, rec: rec}
	rs, err := readRows(s, rec)
	if err != nil {
		return nil, err
	}
	r.live = !unattended(rs)
	table, err := freeTable(s)
	if err != nil {
		return nil, err
	}
	flow := flowOf(rs)
	if r.table = rows.Walk(table, flow); len(r.table) == 0 {
		return nil, fmt.Errorf("free: this request was started as %q, which this version of the package does not have; go on with the version that started it, or end it: factory free resume --task %s --choice stop", flow, rec.ID)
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
	if flow != "" {
		return r, r.storyPlan(flow)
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
	r.onboard, r.noPlan, r.plan = true, true, &Plan{Route: row.RunsOn[0], ExecutorPages: []string{row.Page}}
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
		if err := r.returnDue(i); err != nil {
			return err
		}
		if err := r.stageGroups(i, st, from); err != nil {
			return err
		}
	}
	if err := r.saveOnce(); err != nil {
		return err
	}
	return appendRow(r.s, r.rec, Row{"kind": "done", "debts": len(r.debts())})
}

// returnDue lets a checker's findings go back before row i is handed, when the row before it says where to.
func (r *runner) returnDue(i int) error {
	if i == 0 || r.table[i-1].Back == "" {
		return nil
	}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	return r.checkReturn(i, rs)
}

// planBefore is the plan and the doubt saver for a step that starts past T1; the helpers below keep stages under the
// function bound (t-10393LOQ).
func (r *runner) planBefore(from pos) error {
	if from.idx > 0 && r.plan == nil {
		if err := r.readPlan(); err != nil {
			return err
		}
	}
	if from.idx > 0 && !r.noPlan { // no planner, no doubt to save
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
	if err == nil && i == 0 && !r.noPlan {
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
	if err = mayWrite(rs, r.rec.ID); err != nil { // a stopped request writes no knowledge row, no collect line (F2)
		return err
	}
	if err = r.save(); err == nil {
		err = appendRow(r.s, r.rec, Row{"kind": "saved"})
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
	if err = mayWrite(rs, r.rec.ID); err != nil { // as saveOnce: no collect line after a stop (F2)
		return err
	}
	if r.plan == nil {
		err = r.readPlan()
	}
	if err == nil {
		err = r.doubt()
	}
	if err == nil {
		err = appendRow(r.s, r.rec, Row{"kind": "doubted"})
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
	if r.reopened(rs) { // the checkers are not run again over answers
		return pos{len(r.table) - 1, 0}, nil
	}
	if c := lastKind(rs, "check_return"); c >= 0 && rs[c]["stage"] == rs[g]["stage"] { // past the checkers: nothing is checked twice
		i, err = r.at(str(rs[c]["from"]))
		return pos{i + 1, 0}, err
	}
	if r.table[i].GroupsMax > 0 {
		return pos{i, num(rs[g], "group") + 1}, nil
	}
	return pos{i + 1, 0}, nil
}

func (r *runner) readPlan() error {
	if r.noPlan {
		return nil // the onboarding's route is the start row's and a flow's plan the record's: plan.json was never written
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
	r.held = map[string]any{}
	var vals map[string]string
	var err error
	if st.Flow != "" {
		vals, err = r.flowSlots(st, k)
	} else {
		vals, err = slots(r.s, r.rec, st, r.plan, k, r.held)
	}
	if err != nil {
		return "", err
	}
	row, _ := rows.FindAssignment(r.items, "performer", performerID(st, k))
	text, err := rows.RenderBrief(row.Text, vals)
	if err != nil {
		return text, err
	}
	fault, err := r.render("part_factory", "", map[string]string{"task_id": r.rec.ID})
	if err != nil {
		return "", err
	}
	safety, err := r.render("part_safety", "", map[string]string{"task": r.rec.Rel})
	if err != nil {
		return "", err
	}
	acts, err := r.acts(st)
	if err != nil {
		return "", err
	}
	safety += acts
	text = strings.TrimRight(text, "\n") + "\n\n" + safety + "\n\n" + fault
	if r.live {
		if text, err = r.withAsk(text); err != nil {
			return "", err
		}
	}
	return r.withList(st, text)
}

// withWords adds what the person said at the stops of the request, in the order said: every go_on with words, which binds all
// later steps (L-643XKW), and the last retry of this step with words (W-779IMT).
func (r *runner) withWords(rs []Row, st rows.FreeStage, text string) (string, error) {
	retry := -1
	for i, row := range rs {
		if kindOf(row) == "resumed" && row["choice"] == "retry" && row["stage"] == st.ID && str(row["words"]) != "" {
			retry = i
		}
	}
	for i, row := range rs {
		kind := "part_ceiling_words"
		if i == retry {
			kind = "part_retry_words"
		} else if kindOf(row) != "resumed" || row["choice"] != "go_on" || str(row["words"]) == "" {
			continue
		}
		said, err := r.render(kind, "", map[string]string{"words": str(row["words"])})
		if err != nil {
			return "", err
		}
		text = strings.TrimRight(text, "\n") + "\n\n" + said
	}
	return text, nil
}

// withAsk adds part_ask, its one appender: live mode only (C-14).
func (r *runner) withAsk(text string) (string, error) {
	places, err := testPlaces(r.items, standing(r.s))
	if err != nil {
		return "", err
	}
	ask, err := r.render("part_ask", "", map[string]string{"task_id": r.rec.ID, "places": strings.Join(places, "; ")})
	return strings.TrimRight(text, "\n") + "\n\n" + ask, err
}

// withList is the one home of what a brief says about the list, so a hand-out, a return, a question and a cut all carry it.
func (r *runner) withList(st rows.FreeStage, text string) (string, error) {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return "", err
	}
	if text, err = r.withWords(rs, st, text); err != nil {
		return "", err
	}
	if text, err = r.withReturn(rs, st, text); err != nil {
		return "", err
	}
	kind, handed, err := r.listPart(rs, st.ID, r.answers)
	if err != nil || kind == "" {
		return text, err
	}
	hold(r.held, handed...)
	parts := []string{strings.TrimRight(text, "\n")}
	for _, q := range handed { // their words first: the part calls them "the list" and "the reply"
		words, err := r.partAnswer(q)
		if err != nil {
			return "", err
		}
		parts = append(parts, words)
	}
	part, err := r.render(kind, st.ID, map[string]string{"task": r.rec.Rel})
	return strings.Join(append(parts, part), "\n\n"), err
}

// listPart is the row of what the stage owes the list, "" for nothing: the last stage looks again once answers were taken in;
// another owes it when a reply to a list is in its coming brief (`coming`, the answer numbers) or was in an earlier one, and
// `handed` are those lists. The last stage's brief prints every question with its reply already (brief.go::final).
func (r *runner) listPart(rs []Row, stage string, coming []int) (kind string, handed []Q, err error) {
	if stage == r.table[len(r.table)-1].ID && r.reopened(rs) {
		return "part_final_again", nil, nil
	}
	qs, err := questionsOf(r.s, r.rec, rs)
	handed = slices.DeleteFunc(qs, func(q Q) bool {
		return !q.List || !slices.Contains(coming, q.N) && !slices.ContainsFunc(kindRows(rs, "stage_start"), func(row Row) bool { return row["stage"] == stage && holds(row, "answer", q.N) })
	})
	if len(handed) > 0 {
		kind = "part_answer_list"
	}
	return kind, handed, err
}

// listClosed: the person closed this stage's list (W-733IMT). It has had its last word: no brief goes out over their "close".
func (r *runner) listClosed(stage string) (bool, error) {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return false, err
	}
	qs, err := questionsOf(r.s, r.rec, rs)
	return slices.ContainsFunc(qs, func(q Q) bool { return q.List && q.Stage == stage && q.Carried != "" }), err
}

// reopened: answers were taken in after the last stage had answered (its row stands before a later gate of another stage).
func (r *runner) reopened(rs []Row) bool {
	last, g := r.table[len(r.table)-1].ID, lastKind(rs, "gate")
	return g >= 0 && rs[g]["stage"] != last && slices.ContainsFunc(rs[:g], func(row Row) bool { return kindOf(row) == "stage_start" && row["stage"] == last })
}

// takenProblems: a stage that was handed the person's reply and says nothing of it did not take it in; its record file of the
// first pass stands, so the old verdict would pass the gate. A stage that was not handed the list is not asked.
func (r *runner) takenProblems(st rows.FreeStage, pred string) ([]string, error) {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	kind, _, err := r.listPart(rs, st.ID, nil)
	if err != nil || kind == "" || ownFile[pred] == "" { // a step with no file of its own has its record judged by its asks
		return nil, err
	}
	doc, problem := readObject(r.s.Project, r.rec.Dir, ownFile[pred])
	if problem != "" || len(list(doc["answers"])) > 0 { // an unread file is the gate's own problem
		return nil, nil
	}
	return []string{fmt.Sprintf("`%s` has no `answers`: the person's reply to the request's questions was handed over and nothing says what came of it. Read the list and the reply in `%s/questions/`, take each answer in, then write `answers`",
		shown(r.s.Project, filepath.Join(r.rec.Dir, ownFile[pred])), r.rec.Rel)}, nil
}

// predicate is the stage's exit predicate: the free row names a gate-rules rule (T1..T4), the rule its predicate (E10).
func (r *runner) predicate(st rows.FreeStage) (string, error) {
	rules, err := pagescheck.ReadGateRules(r.s.Package)
	if err != nil {
		return "", err
	}
	for _, rule := range rules {
		if rule.ID == st.Exit {
			if _, ok := Gates[rule.Predicate]; ok || st.Flow != "" { // a story step is judged by its asks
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
	if form, know, err = r.exitProblems(st, pred, k); err != nil {
		return form, know, err
	}
	taken, err := r.takenProblems(st, pred)
	if pred != pagescheck.PlanForm {
		return append(form, taken...), know, err
	}
	closed, cerr := r.listClosed(st.ID)
	if closed { // nor does their "close" end in a dead end
		taken, form = append(form, taken...), nil
	}
	for _, p := range taken { // a debt, never a dead end: a planner that lost the answers is returned once
		know = append(know, leftover{problem: p, debt: true})
	}
	return form, know, errors.Join(err, cerr)
}

// exitProblems are the step's own exit form and then what its row asks of the record, problems' first part.
func (r *runner) exitProblems(st rows.FreeStage, pred string, k int) (form []string, know []leftover, err error) {
	form, know, err = r.formProblems(st, pred, k)
	if err != nil || st.Asks == nil && st.Checkers == nil {
		return form, know, err
	}
	more, err := r.storyAsks(st, k)
	return append(form, more...), know, err
}

// formProblems are the gate's own by its predicate; a predicate with no free gate has none.
func (r *runner) formProblems(st rows.FreeStage, pred string, k int) (form []string, know []leftover, err error) {
	if gate := Gates[pred]; gate != nil {
		form = gate(r.s.Project, r.rec.Dir, k, r.index, r.table)
	}
	if pred == pagescheck.SaveForm {
		scales, serr := dashboard.Scales(r.s.Package)
		return append(form, wordProblems(scales, r.s.Project, r.rec.Dir)...), nil, serr
	}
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
	if err = r.openStop(st, texts(form, know)); err != nil { // before the gate row, or the person's words would be late
		return err
	}
	if pred != pagescheck.PlanForm || len(form) == 0 { // a twice failed plan is a dead end: nothing is asked beside it
		if err = r.openList(st, pred); err != nil {
			return err
		}
		if err = r.changes(st, k); err != nil { // after the return, so its writes are seen too (F1 of the plan review)
			return err
		}
	}
	if err = r.asked(st, k, false); err != nil { // the list, when `changes` asked nothing
		return err
	}
	if err := appendRow(r.s, r.rec, Row{"kind": "gate", "stage": st.ID, "group": k, "problems": texts(form, know)}); err != nil {
		return err
	}
	return r.left(st, k, pred, form, know, nil)
}

// left handles a gate's leftovers by the exit's kind, skipping those the rows after the gate row (after) already hold: rows are
// written in order, so a count tells how many were written (a later step finishes what a cut one began, none twice).
func (r *runner) left(st rows.FreeStage, k int, pred string, form []string, know []leftover, after []Row) error {
	if pred == pagescheck.PlanForm {
		written := len(kindRows(after, "knowledge_dropped")) + len(kindRows(after, "debt")) // both kinds of `know`, written in its order (N3)
		return r.planLeft(st, form, know[min(len(know), written):])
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
func (r *runner) planLeft(st rows.FreeStage, form []string, know []leftover) error {
	if len(form) > 0 {
		kind, slots := "part_why_form", map[string]string{"problems": strings.Join(form, "; ")}
		if r.once != "" {
			kind, slots = r.once, nil // the one run a retry gave failed the form again (13.8)
		}
		why, err := r.render(kind, "", slots)
		if err != nil {
			return err
		}
		return deadEnd(r.s, r.rec, st, why, deadAsk{kind: "part_dead_end"})
	}
	if err := r.readPlan(); err != nil {
		return err
	}
	for _, l := range know {
		row := Row{"kind": "knowledge_dropped", "what": l.what, "problem": l.problem}
		if l.debt {
			row = Row{"kind": "debt", "stage": st.ID, "group": 0, "problem": l.problem, "line": debtLine(st, l.problem)}
		}
		if err := appendRow(r.s, r.rec, row); err != nil {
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
		if err = r.keepReturn(Row{"kind": "gate_return", "stage": st.ID, "group": k}, st.ID, k, all); err != nil {
			return err
		}
	}
	return r.sendBack(st, k, text)
}

// keepReturn writes the row of a return, a gate's or a checker's, and keeps its lines for the collector, whose refusal never
// blocks the request: a save_note row, as doubt does.
func (r *runner) keepReturn(row Row, stage string, k int, lines []string) error {
	row["problems"] = lines
	if err := appendRow(r.s, r.rec, row); err != nil {
		return err
	}
	if _, err := collect.Return(r.s, stage, k, lines); err != nil {
		return r.note(kindOf(row), "collect refused the entry: "+err.Error())
	}
	return nil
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

// deadAsk is what a dead end asks: the row of the question, its slots past the four of every one, and the ceilings reached
// (none for an ordinary dead end).
type deadAsk struct {
	kind    string
	slots   map[string]string
	reached []string
}

// writeDeadEnd writes the dead end's row. A request the factory stops by itself ends in the journal too, by the one ending
// path of a stop (closeEnded), or the listing keeps it `open` with no command left that can close it.
func writeDeadEnd(s local.Store, rec Record, row Row) error {
	if row["kind"] != "stopped" {
		return appendRow(s, rec, row)
	}
	return claimRows(s, rec, "stopped", func(rs []Row) error { return mayWrite(rs, rec.ID) }, row)
}

// deadEnd is the one dead-end step (ruling 7, N1): the start row's mode says whether a person is
// asked (live: a priced `dead_end` question) or the request stops with its debts (comparison, night: `stopped`). A ceiling
// stops in comparison alone: in night, or a mode nobody named, its question waits, so no work is lost.
func deadEnd(s local.Store, rec Record, st rows.FreeStage, why string, as deadAsk) error {
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	row, mode := Row{"kind": "dead_end", "stage": st.ID, "why": why}, modeOf(rs)
	if as.reached != nil {
		row["ceiling"] = as.reached
	}
	if mode == "comparison" || mode != "live" && as.reached == nil {
		row["kind"] = "stopped"
	} else {
		slots := map[string]string{"step": st.Label, "why": why, "task": rec.Rel, "task_id": rec.ID}
		maps.Copy(slots, as.slots)
		m := &maker{items: items}
		row["question"] = m.part(as.kind, "", slots)
		if m.err != nil {
			return m.err
		}
	}
	if err = writeDeadEnd(s, rec, row); err != nil {
		return err
	}
	return errStop
}

// acts is the block of the person's lasting no and yes, "" when there is none. Outside the live mode no part_ask stands in the
// brief, so the file places they denied stand here. What cannot be read whole is said, never passed over.
func (r *runner) acts(st rows.FreeStage) (string, error) {
	kind := "part_acts"
	text, err := knowledge.Acts(r.s) // "" with an error
	if _, skipped, unread := opened.Read(r.s); err != nil || unread != nil || skipped > 0 {
		kind = "part_acts_unread"
	}
	if no := slices.DeleteFunc(standing(r.s), func(o opened.Row) bool { return o.Option != "deny" }); !r.live && len(no) > 0 {
		said, err := testPlaces(r.items, no)
		if err != nil {
			return "", err
		}
		text = strings.TrimSpace(text + "\n- files " + strings.Join(said, "\n- files "))
	}
	last, err := r.lastActs(st)
	if err != nil || text == "" && kind == "part_acts" {
		return last, err
	}
	out, err := r.render(kind, "", map[string]string{"rows": knowledge.Outside(r.s, knowledge.KnowledgeLabel, text)})
	return "\n\n" + strings.TrimRight(out, "\n") + last, err
}

// lastActs is what the last stage of the route looks over once the person has answered anything: what the answers changed so far,
// and what to do with a word nobody stored. A planner that has no plan yet is not known to be the last.
func (r *runner) lastActs(st rows.FreeStage) (string, error) {
	if r.plan == nil || !r.lastOnRoute(st) {
		return "", nil
	}
	qs, err := questionsOf(r.s, r.rec, nil)
	if err != nil || !slices.ContainsFunc(qs, func(q Q) bool { return q.Reply != "" }) {
		return "", err
	}
	var changes strings.Builder
	answerNotes(r.s, r.rec.ID, nil, &printer{w: &changes})
	if changes.Len() == 0 {
		changes.WriteString("nothing")
	}
	out, err := r.render("part_acts_last", "", map[string]string{"task_id": r.rec.ID, "changes": strings.TrimSpace(changes.String())})
	return "\n\n" + strings.TrimRight(out, "\n"), err
}

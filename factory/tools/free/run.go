// card: L-467LOQ (node N4a)

package free

import (
	"cmp"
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
	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
)

// errStop ends the step: a dead end or a stop has been written.
var errStop = errors.New("free: the request stops here")

type runner struct {
	s        local.Store
	rec      Record
	table    []rows.FreeStage // the free table: the free gates and the planner read it
	led      []leadStage      // the table this request is led by (ledTable)
	group    string           // the name of the group the coming brief is for, on a grouped stage of a story
	shown    []string         // the knowledge rows put whole into the coming brief of a story (its stage_start row's `knowledge`)
	seen     []string         // the diagnostics of a story's last gate: shown in the return's brief, owed by nobody
	bugs     []int            // the bug-or-not questions the coming brief delivers (the `bug_answer` field of its stage_start row)
	items    []rows.Assignment
	index    []string
	pages    []pagescheck.Page // the craft index's pages, their ids in index
	plan     *Plan
	onboard  bool   // the request's start row is the onboarding's: no planner ran, `plan` is the route alone (W-653LOQ)
	live     bool   // the request's mode is live and nobody said `without`: every brief ends with part_ask
	answers  []int  // the questions the coming brief delivers (the `answer` field of its stage_start row)
	once     string // the why of a stage that has one run left (a `retry`, 13.8): its failure is a dead end at once
	returned bool   // the stage's one return was already handed back (its pending stage_start row says so)
	cut      bool   // the coming brief is the step in flight handed once more (handCut)
	critic   int    // the coming brief is a critic's, of this round; 0: a performer's
	fix      int    // the coming brief is a performer's fix round of this number; 0: none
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
	if r.table, err = freeTable(s); err != nil {
		return nil, err
	}
	if r.led, err = ledTable(s, rs); err != nil {
		return nil, err
	}
	if len(r.led) == 0 {
		return nil, local.PackageDefect(fmt.Sprintf("stages.yaml names no route %s, the flow the request %s was started with; end it: factory free resume --task %s --choice stop", flowOf(rs), rec.ID, rec.ID))
	}
	if r.items, err = rows.ReadAssignments(s.Package); err != nil {
		return nil, err
	}
	ix, err := pagescheck.ReadIndex(s.Package)
	if err != nil {
		return nil, err
	}
	r.pages = ix.Pages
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
	return r.finish()
}

// finish is the end of either walk: the savers, once, then the `done` row.
func (r *runner) finish() error {
	if err := r.saveOnce(); err != nil {
		return err
	}
	return appendRow(r.s, r.rec, Row{"kind": "done", "debts": len(r.debts())})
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
		err = r.stage(ofFree(st), 0)
	}
	for k := max(1, from.group*btoi(i == from.idx)); st.GroupsMax > 0 && k <= len(r.plan.Checks) && err == nil; k++ {
		err = r.stage(ofFree(st), k) // group k+1 only after group k's gate row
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

// at is a stage's row of the led table; a stage the table no longer names is an error.
func (r *runner) at(id string) (int, error) {
	if i := slices.IndexFunc(r.led, func(st leadStage) bool { return st.ID == id }); i >= 0 {
		return i, nil
	}
	return 0, fmt.Errorf("free: the stage %q of the rows is not in the stages table", id)
}

// overGate is a gate row no stage_start followed: the gate's leftovers step runs again for what a cut step did not
// write (T1 form problems -> its dead end, dropped ids, debts, each counted from the rows after the gate row), then the stage after
// the gate starts. A `problems` field that cannot be read runs the gate again (a gate never passes on an unknown). A `went_on`
// row is computed no second time: its own words are the debts, so words that changed since never become a dead end.
func (r *runner) overGate(rs []Row) (pos, error) {
	g := lastKind(rs, "gate")
	if g < 0 {
		return pos{}, nil
	}
	i, err := r.at(str(rs[g]["stage"]))
	if err != nil {
		return pos{}, err
	}
	st, k := r.led[i], num(rs[g], "group")
	pred, err := r.predicate(st)
	if err != nil {
		return pos{}, err
	}
	raw, has := rs[g]["problems"]
	form, read := strs(raw) // null and [] are a passed gate; absent, a string or a non-string element are unread
	know := wentOn(rs[g])
	if know != nil {
		form = nil
	} else if unread := !read && (!has || raw != nil); unread || (pred == pagescheck.PlanForm || st.Story != nil) && len(form) > 0 {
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
		return pos{len(r.led) - 1, 0}, nil
	}
	if r.led[i].Story != nil && r.led[i].GroupsMax > 0 {
		return pos{i, 0}, nil // leadStory picks the next owed group by name
	}
	if r.led[i].GroupsMax > 0 {
		return pos{i, num(rs[g], "group") + 1}, nil
	}
	return pos{i + 1, 0}, nil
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

// brief is the one brief maker: the stage's text, then what both kinds of request add. k is the group's number (0: none).
func (r *runner) brief(st leadStage, k int) (string, error) {
	r.held = map[string]any{}
	text, err := r.stageText(st, k)
	if err != nil {
		return text, err
	}
	fault, err := r.render("part_factory", "", map[string]string{"task_id": r.rec.ID})
	if err != nil {
		return "", err
	}
	safety, err := r.render("part_safety", "", nil)
	if err != nil {
		return "", err
	}
	text = strings.TrimRight(text, "\n") + "\n\n" + safety + "\n\n" + fault
	if r.live && r.critic == 0 { // a critic asks nobody
		if text, err = r.withAsk(text); err != nil {
			return "", err
		}
	}
	return r.withList(st, text)
}

// stageText is a free stage's performer row rendered over its slots, or a story's storyText.
func (r *runner) stageText(st leadStage, k int) (string, error) {
	if st.Free == nil {
		return r.storyText(st, k)
	}
	vals, err := slots(r.s, r.rec, *st.Free, r.plan, k, r.held)
	if err != nil {
		return "", err
	}
	row, _ := rows.FindAssignment(r.items, "performer", st.ID)
	return rows.RenderBrief(row.Text, vals)
}

// withWords adds what the person said at the stops of the request, in the order said: every go_on with words, which binds all
// later steps (L-643XKW), and the last retry of this step and group with words (W-779IMT).
func (r *runner) withWords(rs []Row, st leadStage, text string) (string, error) {
	retry, err := r.lastRetry(rs, st)
	if err != nil {
		return "", err
	}
	for i, row := range rs {
		kind := "part_ceiling_words"
		if i == retry {
			kind = "part_retry_words"
		} else if kindOf(row) != "resumed" || row["choice"] != "go_on" || str(row["words"]) == "" {
			continue
		}
		said, err := r.shared(kind, map[string]string{"words": str(row["words"])})
		if err != nil {
			return "", err
		}
		text = strings.TrimRight(text, "\n") + "\n\n" + said
	}
	return text, nil
}

// lastRetry is the row of this step's last retry with words, -1 with none. They are for the group whose dead end the
// retry answered (F2 of the step 2 review: they reached the next group's brief as the person's decision); a row with no
// group is for the whole stage.
func (r *runner) lastRetry(rs []Row, st leadStage) (int, error) {
	for i, row := range slices.Backward(rs) {
		if kindOf(row) != "resumed" || row["choice"] != "retry" || row["stage"] != st.ID || str(row["words"]) == "" {
			continue
		}
		if _, grouped := row["group"]; !grouped {
			return i, nil
		}
		name, err := r.groupName(st, num(row, "group"))
		if err != nil || name == r.group {
			return i, err
		}
	}
	return -1, nil
}

// withAsk adds part_ask, its one appender: live mode only (C-14).
func (r *runner) withAsk(text string) (string, error) {
	places, err := testPlaces(r.items, standing(r.s))
	if err != nil {
		return "", err
	}
	ask, err := r.shared("part_ask", map[string]string{"task_id": r.rec.ID, "places": strings.Join(places, "; ")})
	return strings.TrimRight(text, "\n") + "\n\n" + ask, err
}

// withList is the one home of what a brief says about the list, so a hand-out, a return, a question and a cut all carry it.
func (r *runner) withList(st leadStage, text string) (string, error) {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return "", err
	}
	if text, err = r.withWords(rs, st, text); err != nil {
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
	part, err := r.shared(kind, map[string]string{"task": r.rec.Rel})
	return strings.Join(append(parts, part), "\n\n"), err
}

// listPart is the row of what the stage owes the list, "" for nothing: the last stage looks again once answers were taken in;
// another owes it when a reply to a list is in its coming brief (`coming`, the answer numbers) or was in an earlier one, and
// `handed` are those lists. The last stage's brief prints every question with its reply already (brief.go::final).
func (r *runner) listPart(rs []Row, stage string, coming []int) (kind string, handed []Q, err error) {
	if r.critic > 0 { // the replies stand in the record it reads; the performer takes them in
		return "", nil, nil
	}
	if stage == r.led[len(r.led)-1].ID && r.reopened(rs) {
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
	last, g := r.led[len(r.led)-1].ID, lastKind(rs, "gate")
	return g >= 0 && rs[g]["stage"] != last && slices.ContainsFunc(rs[:g], func(row Row) bool { return kindOf(row) == "stage_start" && row["stage"] == last })
}

// takenProblems: a stage that was handed the person's reply and says nothing of it did not take it in; its record file of the
// first pass stands, so the old verdict would pass the gate. A stage that was not handed the list is not asked.
func (r *runner) takenProblems(st leadStage, pred string) ([]string, error) {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	kind, _, err := r.listPart(rs, st.ID, nil)
	if err != nil || kind == "" {
		return nil, err
	}
	doc, problem := readObject(r.s.Project, r.rec.Dir, ownFile[pred])
	if problem != "" || len(list(doc["answers"])) > 0 { // an unread file is the gate's own problem
		return nil, nil
	}
	return []string{fmt.Sprintf("`%s` has no `answers`: the person's reply to the request's questions was handed over and nothing says what came of it. Read the list and the reply in `%s/questions/`, take each answer in, then write `answers`",
		shown(r.s.Project, filepath.Join(r.rec.Dir, ownFile[pred])), r.rec.Rel)}, nil
}

// predicates is the family of the stage's exit in table order, split by predicate and never by the first row: pred is the free
// form among them ("" when none is), own the rows a story's record answers.
func (r *runner) predicates(st leadStage) (pred string, own []pagescheck.GateRule, err error) {
	rules, err := pagescheck.ReadGateRules(r.s.Package)
	if err != nil {
		return "", nil, err
	}
	for _, rule := range pagescheck.Family(rules, st.Gate, "exit") {
		if _, free := Gates[rule.Predicate]; free {
			pred = cmp.Or(pred, rule.Predicate)
		} else {
			own = append(own, rule)
		}
	}
	return pred, own, nil
}

// predicate is the stage's exit predicate: the free row names a gate-rules rule (T1..T4), the rule its predicate (E10). It is
// empty for a story's own rows.
func (r *runner) predicate(st leadStage) (string, error) {
	pred, _, err := r.predicates(st)
	if err == nil && pred == "" && st.Story == nil {
		err = fmt.Errorf("free: exit %q of %s names no gate rule with a free gate", st.Gate, st.ID)
	}
	return pred, err
}

// problems runs the stage's gate by its exit predicate (E10); T1 also checks the plan's knowledge ids. It passes the record's
// absolute folder: a gate reads it from wherever the process stands, which need not be the project root.
// On a readable plan T1's form problems and its knowledge leftovers are both given, for the one return (F4).
func (r *runner) problems(st leadStage, k int) (form []string, know []leftover, err error) {
	pred, err := r.predicate(st)
	if err != nil {
		return nil, nil, err
	}
	if form, know, err = r.exitProblems(st, pred, k); err != nil {
		return form, know, err
	}
	var taken []string
	if pred != "" { // a stage of story rows has no file in which to say what it took
		taken, err = r.takenProblems(st, pred)
	}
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

// exitProblems are the gate's own by its predicate, problems' first part.
func (r *runner) exitProblems(st leadStage, pred string, k int) (form []string, know []leftover, err error) {
	if pred != "" {
		form = Gates[pred](r.s.Project, r.rec.Dir, k, r.index, r.table)
	}
	if st.Story != nil {
		more, err := r.storyExit(st, pred, k)
		if err != nil {
			return nil, nil, err
		}
		form = append(form, more...)
		if more, know, err = r.targetGate(st); err != nil {
			return nil, nil, err
		}
		form = append(form, more...)
		debts, err := r.groupDebts(st)
		if err != nil {
			return nil, nil, err
		}
		know = append(know, debts...)
	}
	if pred == pagescheck.SaveForm {
		scales, serr := dashboard.Scales(r.s.Package)
		return append(form, wordProblems(scales, r.s.Project, r.rec.Dir)...), know, serr
	}
	if pred == pagescheck.OnboardForm {
		return append(form, r.onboardRefs()...), nil, nil
	}
	if pred != pagescheck.PlanForm {
		return form, know, nil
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

// gateRow is the gate's row; `went_on` marks a story's gate that is passed with debts alone, for overGate and the record's exits.
func gateRow(st leadStage, k int, form []string, know []leftover) Row {
	row := Row{"kind": "gate", "stage": st.ID, "group": k, "problems": texts(form, know)}
	if st.Story != nil && len(form) == 0 && len(know) > 0 {
		row["went_on"] = true
	}
	return row
}

// wentOn are the debts a `went_on` gate row holds, in its own words; nil for any other row.
func wentOn(gate Row) (know []leftover) {
	if problems, read := strs(gate["problems"]); read && gate["went_on"] == true {
		for _, problem := range problems {
			know = append(know, leftover{problem: problem, debt: true})
		}
	}
	return know
}

// gate is the stage's gate: problems go back once (giveBack: gate_return, then a new brief), then leftovers are
// handled by left: a story's form problem -> a dead end, its debts (a missed account of its targets, an earlier group's row
// at the report) -> a debt row each; of a free request by the exit's kind: plan_form -> a dead end, a knowledge id -> a
// dropped row, any other -> a debt row.
func (r *runner) gate(st leadStage, k int) error {
	pred, err := r.predicate(st)
	if err != nil {
		return err
	}
	form, know, err := r.problems(st, k)
	if err != nil {
		return err
	}
	owed, err := r.owesReturn(st, k, form, know)
	if err != nil {
		return err
	}
	if owed {
		return r.giveBack(st, k, texts(form, know))
	}
	row, know, err := r.rowAfterCritic(st, k, form, know) // before beforeRow: the list must not go out over an unread report
	if err != nil {
		return err
	}
	// a twice failed plan, and a story with a form problem left, are a dead end: nothing is asked beside it
	if len(form) == 0 || st.Story == nil && pred != pagescheck.PlanForm {
		if err = r.beforeRow(st, k, pred); err != nil {
			return err
		}
	}
	if err = r.asked(st, k); err != nil { // the list, when `changes` asked nothing
		return err
	}
	if err = appendRow(r.s, r.rec, row); err != nil {
		return err
	}
	if st.Story != nil {
		if err = mirror(r.s, r.rec); err != nil {
			return err
		}
	}
	return r.left(st, k, pred, form, know, nil)
}

// beforeRow is what a gate asks before its row: the open list, then the request's exit check.
func (r *runner) beforeRow(st leadStage, k int, pred string) error {
	if err := r.openList(st, pred); err != nil {
		return err
	}
	return r.changes(r.named(st, r.group), k) // after the return, so its writes are seen too (F1 of the plan review)
}

// left handles a gate's leftovers by the exit's kind, skipping those the rows after the gate row (after) already hold: rows are
// written in order, so a count tells how many were written (a later step finishes what a cut one began, none twice).
func (r *runner) left(st leadStage, k int, pred string, form []string, know []leftover, after []Row) error {
	if st.Story != nil { // a form problem is never done; a debt is named and the story goes on, at the report too (W-818CWD)
		if len(form) > 0 {
			return r.storyLeft(st, k, form)
		}
		for _, l := range know[min(len(know), len(kindRows(after, "debt"))):] {
			if err := r.debt(st, k, l.problem); err != nil {
				return err
			}
		}
		return nil
	}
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
func (r *runner) planLeft(st leadStage, form []string, know []leftover) error {
	if len(form) > 0 {
		kind, slots := "part_why_form", map[string]string{"problems": strings.Join(form, "; ")}
		if r.once != "" {
			kind, slots = r.once, nil // the one launch a retry gave failed the form again (13.8)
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
func (r *runner) giveBack(st leadStage, k int, all []string) error {
	text, err := r.render("gate_return", "", map[string]string{"problems": strings.Join(all, "\n- ")})
	if err != nil {
		return err
	}
	seen, err := r.seenText()
	if err != nil {
		return err
	}
	if seen != "" {
		text += "\n\n" + seen
	}
	// the returned text was found only in session transcripts (run n7-20, W-675LOQ): keep it in the rows and for the collector.
	// Once per send, as doubtOnce: a gate_return row after the stage's last stage_start says this return was kept, so a `next`
	// that died between the row and the handed stage_start does not write a second row and file on re-entry.
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	if !returnKept(rs, st.ID, k) {
		if err = appendRow(r.s, r.rec, Row{"kind": "gate_return", "stage": st.ID, "group": k, "problems": all}); err != nil {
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

// seenText is the block of the last gate's diagnostics, "" with none: the return's brief and `exit check` both show it.
func (r *runner) seenText() (string, error) {
	if len(r.seen) == 0 {
		return "", nil
	}
	row, err := linesRow(r.items, "gate_return", 1)
	if err != nil {
		return "", err
	}
	return row.Lines[0] + "\n- " + strings.Join(r.seen, "\n- "), nil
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
func attempt(rs []Row, st leadStage, k int) int {
	return 1 + len(slices.DeleteFunc(kindRows(rs, "stage_start"), func(r Row) bool { return r["stage"] != st.ID || num(r, "group") != k }))
}

// deadAsk is what a dead end asks: the row of the question, its slots past the four of every one, and the ceilings reached
// (none for an ordinary dead end).
type deadAsk struct {
	kind    string
	slots   map[string]string
	reached []string
}

// deadEnd is the one dead-end step (ruling 7, N1): the start row's mode says whether a person is asked (live: a priced
// `dead_end` question) or the request stops with its debts (comparison, night: `stopped`). A ceiling stops in comparison
// alone: in night, or a mode nobody named, its question waits, so no work is lost. `group`, a story's alone, is kept in the
// row for `retry`.
func deadEnd(s local.Store, rec Record, st leadStage, why string, as deadAsk, group ...int) error {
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
	for _, k := range group {
		row["group"] = k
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
	if err = appendRow(s, rec, row); err != nil {
		return err
	}
	return errStop
}

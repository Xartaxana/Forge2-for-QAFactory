// card: L-467LOQ (node N4a)

package free

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"factory/tools/collect"
	hostadapter "factory/tools/host_adapter"
	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
)

// errStop ends the runner with exit 0: a dead end, a road switch or a claim taken over has been written.
var errStop = errors.New("free: the runner stops here")

// dead is a launch counted dead: a Call error (launch is true unless it was the cap) or a launch that returned nothing.
type dead struct {
	launch bool
	text   string
}

func (d *dead) Error() string { return "free: a stage launch ended without a result: " + d.text }

type runner struct {
	s           local.Store
	rec         Record
	claim       string
	table       []rows.FreeStage
	items       []rows.Assignment
	index       []string
	plan        *Plan
	onboard     bool // the request's start row is the onboarding's: no planner ran, `plan` is the route alone (W-653LOQ)
	canResume   bool // the last launch's profile has a resume_argv
	lastSession string
	lastReply   string // the last launch's reply: a profile with no resume_argv hands it back in the answer turn
	live        bool   // the request's mode is live and nobody said `without`: every brief ends with part_ask
	back        bool   // the entry came from `waiting`: the first stage skips its launch and goes to the answer turn
	answers     []int  // the questions the coming launch or brief delivers (the `answer` field of its stage_start row)
	words       string // takeover: the runner's last words, appended to the dead end's why
	once        string // the why of a stage that has one launch left (a `retry`, 13.8): its failure is a dead end at once
	agent       bool   // N4c: `next` drives these same steps, handing each brief to the agent instead of launching it
	returned    bool   // agent: the stage's one return was already handed back (its pending stage_start row says so)
	road        string // agent: `led` or `solo`, the last road row
	out         io.Writer
	cancel      chan struct{} // closed by beats when the claim is lost: the launch in flight is killed (F1)
}

// errHanded ends a `next` step that wrote a brief for the agent; the runner never meets it.
var errHanded = errors.New("free: a brief was handed on")

func newRunner(s local.Store, rec Record, claimID string) (*runner, error) {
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
	if why := rows.TiedPagesProblem(r.table, r.index); why != "" {
		return nil, local.PackageDefect(why)
	}
	return r, r.onboardPlan(rs)
}

// onboardPlan gives an onboarding request its plan from the start row itself: the route is the onboarding row's own, read from the
// table, so no planner and no T1 stand before the executor, and a takeover or a resume never reads a plan file nobody wrote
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

// runStages is the runner (`free run --task <id> --claim <c>`): it goes on only while the last `running`
// row carries its claim (M3). One entry switch keyed on the last state row before its own claim row (13.4):
// none -> the first stage, `running` -> the takeover, `dead_end` -> the choice its claim carries (entry), `waiting` -> the answer turn.
func runStages(s local.Store, id, claimID string) error {
	rec, err := lookup(s, id)
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	if !holds(rs, claimID) {
		return nil
	}
	i := lastKind(rs, "running")
	r, err := newRunner(s, rec, claimID)
	if err != nil {
		return err
	}
	ctx, stop := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	r.cancel = make(chan struct{})
	wg.Go(func() { beats(ctx, s, rec, claimID, r.cancel) })
	from, err := r.entry(rs[:i], rs[i])
	if err == nil {
		err = r.stages(from)
	}
	stop()
	wg.Wait()
	if errors.Is(err, ErrClaimLost) || errors.Is(err, errStop) {
		return nil
	}
	return err
}

// beats writes the claim's beat every Heartbeat until ctx ends (the claim row is the first beat). Only a lost
// claim ends them: a transient error (a lock rename, ErrBusy) that stopped them would let the request read Stale
// while a stage still runs, and a takeover would relaunch that stage beside it.
func beats(ctx context.Context, s local.Store, rec Record, claimID string, lost chan<- struct{}) {
	for t := time.NewTicker(Heartbeat); ; {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if errors.Is(appendRow(s, rec, Row{"kind": "beat"}, claimID), ErrClaimLost) {
				close(lost) // the stage in flight dies with the claim: a stop kills it through Call's kill road
				return
			}
		}
	}
}

// pos is where a runner starts: a table row and, for a grouped stage, its group.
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

// planBefore is the plan and the doubt saver for a runner that starts past T1; the helpers below keep stages under the
// function bound (t-10393LOQ).
func (r *runner) planBefore(from pos) error {
	if from.idx > 0 && r.plan == nil {
		if err := r.readPlan(); err != nil {
			return err
		}
	}
	if from.idx > 0 && !r.onboard { // no planner, no doubt to save
		if err := r.doubtOnce(); err != nil { // a takeover right after T1's gate row, before the doubt saver wrote its row
			return err
		}
	}
	return nil
}

// stageGroups runs table row i: its one stage, or its groups from where the runner starts; after T1 the plan is read and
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
// takeover between them and `done` does not write a second collect path line (the knowledge tool refuses a duplicate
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

// doubtOnce runs the doubt saver once per T1 pass: a `doubted` row after T1's last gate row says it ran, so a takeover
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

// entry is the one switch on the last state row before the runner's own claim row (13.4, M4).
func (r *runner) entry(rs []Row, mine Row) (pos, error) {
	prev := lastKind(rs, stateKinds...)
	switch {
	case prev < 0:
		return pos{}, nil
	case kindOf(rs[prev]) == "running":
		return r.afterClaim(rs, prev)
	case kindOf(rs[prev]) == "dead_end":
		return r.afterDeadEnd(rs, rs[prev], mine)
	case kindOf(rs[prev]) == "waiting":
		return r.afterWaiting(rs[prev])
	}
	return pos{}, fmt.Errorf("free: the entry after a %q row has no move; nothing was launched", kindOf(rs[prev]))
}

// carrier is the claim carrying a person's choice, over a chain of runners that wrote only their claim (F3 (c)); -1 for none.
func carrier(rs []Row, prev int) int {
	for j := prev; j >= 0 && kindOf(rs[j]) == "running"; j = lastKind(rs[:j], stateKinds...) {
		if str(rs[j]["choice"]) != "" {
			return j
		}
	}
	return -1
}

// afterClaim is the entry over a dead runner's claim (F3): a choice nothing has started since is kept, else a takeover.
func (r *runner) afterClaim(rs []Row, prev int) (pos, error) {
	c := carrier(rs, prev)
	if c < 0 {
		return r.takeover(rs)
	}
	st, g, before := lastKind(rs, "stage_start"), lastKind(rs, "gate"), lastKind(rs[:c], stateKinds...)
	switch {
	case st < c && before >= 0 && (kindOf(rs[before]) == "dead_end" || kindOf(rs[before]) == "waiting"):
		return r.entry(rs[:c], rs[c])
	case str(rs[c]["choice"]) == "retry" && st < g && g > c && rs[g]["stage"] == rs[c]["stage"]:
		r.once = "part_why_retry" // only the gate's dead end reads it; a pass of a later stage must keep its relaunch
		p, err := r.takeover(rs)
		r.once = ""
		return p, err
	}
	return r.takeover(rs)
}

// afterWaiting is the `waiting` branch of the entry (13.4, M4): the asking stage's answer turn, never a relaunch and never a death;
// the session, the resume flag, the stage's own reply and the return flag come from the `waiting` row the last runner wrote.
func (r *runner) afterWaiting(w Row) (pos, error) {
	i, err := r.at(str(w["stage"]))
	r.lastSession, r.canResume, r.lastReply, r.returned, r.back = str(w["session"]), w["resume"] == true, str(w["reply"]), w["returned"] == true, true
	if _, kept := w["reply"]; !kept && !r.canResume && err == nil { // park left it out as too long for the rows file (F8): the answer turn says so
		r.lastReply, err = r.render("part_reply_dropped", "", map[string]string{"task": r.rec.Rel})
	}
	return pos{i, num(w, "group")}, err
}

// deaths counts the `dead` rows of a stage and group since its last gate row.
func deaths(rs []Row, stage string, k int) (n int) {
	for i := len(rs) - 1; i >= 0 && !(kindOf(rs[i]) == "gate" && rs[i]["stage"] == stage && num(rs[i], "group") == k); i-- {
		if kindOf(rs[i]) == "dead" && rs[i]["stage"] == stage && num(rs[i], "group") == k {
			n++
		}
	}
	return n
}

// takeover: the stage in flight is a `stage_start` row after the last gate row (13.4, only defined here); its session is
// lost and counted dead. A first death -> a fresh launch; the stage was already the relaunch -> a dead end. No stage in
// flight -> the stage after the last gate row.
func (r *runner) takeover(rs []Row) (pos, error) {
	g, j := lastKind(rs, "gate"), lastKind(rs, "stage_start")
	if j < 0 || j < g {
		return r.overGate(rs) // L-498LOQ: the leftovers of the gate row the dead runner wrote, not only the stage after it
	}
	id, k := str(rs[j]["stage"]), num(rs[j], "group")
	i, err := r.at(id)
	if err != nil {
		return pos{}, err
	}
	// before the dead row, which settles the launch for owed: a refused write leaves it in flight for the next takeover (t-10444LOQ)
	if err = writeOwed(r.s, r.rec, rs); err != nil {
		return pos{}, err
	}
	if err = appendRow(r.s, r.rec, Row{"kind": "dead", "stage": id, "group": k, "error": "the runner stopped while it ran"}, r.claim); err != nil {
		return pos{}, err
	}
	if deaths(rs, id, k) >= 1 {
		if r.words, err = r.runnerWords(); err != nil {
			return pos{}, err
		}
		return pos{}, r.deadAt(r.table[i], "part_why_lost", nil)
	}
	return pos{i, k}, r.fresh(k)
}

// runnerWords is the dead end's tail naming the runner's last words: the runner's own error (a said refusal, a record bound) reaches
// only <record>/runner.log (spawn), so the person's question said only "stopped" (re-review 3 D2). Only the last 4096 bytes are read,
// the last nonblank line is cut at 300 characters, and it passes through the store's redaction like other record text.
func (r *runner) runnerWords() (string, error) {
	file := r.rec.Rel + "/runner.log"
	line, err := logTail(filepath.Join(r.rec.Dir, "runner.log"))
	if err != nil || line == "" { // a log that cannot be read says as much as none
		return r.render("part_why_lost_nolog", "", map[string]string{"file": file})
	}
	line = r.s.RedactText(line) // before the cut: a secret straddling character 300 would reach the cutter half-redacted
	if rs := []rune(line); len(rs) > 300 {
		line = string(rs[:300]) + "..."
	}
	return r.render("part_why_lost_log", "", map[string]string{"file": file, "line": line})
}

// logTail is the last nonblank line of the log's last 4096 bytes ("" for none).
func logTail(path string) (line string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	buf := make([]byte, min(st.Size(), 4096))
	if _, err = f.ReadAt(buf, st.Size()-int64(len(buf))); err != nil {
		return "", err
	}
	for _, l := range slices.Backward(strings.Split(string(buf), "\n")) {
		if line = strings.TrimSpace(l); line != "" {
			break
		}
	}
	return line, nil
}

// overGate is a takeover at a gate row no stage_start followed: the gate's leftovers step runs again for what the dead runner did not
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
	var slots map[string]string
	var err error
	if k > 0 {
		slots, err = CheckSlots(r.s, r.rec, st, r.plan, k)
	} else {
		slots, err = Slots(r.s, r.rec, st, r.plan)
	}
	if err != nil {
		return "", err
	}
	row, _ := rows.FindAssignment(r.items, "performer", st.ID)
	text, err := rows.RenderBrief(row.Text, slots)
	if err != nil || !r.live {
		return text, err
	}
	ask, err := r.render("part_ask", "", map[string]string{"task_id": r.rec.ID}) // NQ is its one appender: live mode only, both roads (C-14)
	return strings.TrimRight(text, "\n") + "\n\n" + ask, err
}

// stage runs one stage (group k) to its gate row; its pages, when it is a checker, one turn each. A launch that dies
// is relaunched fresh once (a checker from page 1, its dead replies set aside); the second death is a dead end.
func (r *runner) stage(st rows.FreeStage, k int) error {
	text, err := r.brief(st, k)
	if err != nil {
		return err
	}
	if r.agent {
		return r.handOut(st, k, text)
	}
	for {
		err := r.pass(st, k, text)
		d := new(dead)
		if !errors.As(err, &d) {
			if err == nil {
				r.once = ""
			}
			return err
		}
		rs, err := readRows(r.s, r.rec)
		if err != nil {
			return err
		}
		if r.once != "" || deaths(rs, st.ID, k) >= 2 {
			return r.deadEnd(st, d)
		}
		if err = r.fresh(k); err != nil {
			return err
		}
	}
}

// pass is one pass of a stage: its launch (none right after a `waiting` row), its answer turns, then its gate; a helper
// so stage stays under the function bound (t-10393LOQ).
func (r *runner) pass(st rows.FreeStage, k int, text string) error {
	var err error
	if r.back { // the runner follows a `waiting` row: the stage's turns are done, its answer is next
		r.back = false
	} else {
		r.returned = false
		var res hostadapter.Result
		if res, err = r.call(st, k, text, ""); err == nil && k > 0 {
			err = r.feed(st, k, text, res)
		}
	}
	if err == nil {
		err = r.asked(st, k)
	}
	if err == nil {
		err = r.gate(st, k) // a dead gate return counts like any launch; the retry's why stays part_why_retry until the gate row
	}
	return err
}

func (r *runner) deadEnd(st rows.FreeStage, d *dead) error {
	kind, slots := "part_why_died", map[string]string{}
	if d.launch {
		kind, slots["error"] = "part_why_launch", d.text
	}
	if r.once != "" {
		kind = r.once // never part_why_died again after a retry (M8)
	}
	return r.deadAt(st, kind, slots)
}

// deadAt is the dead end of a stage whose why is the part_why_ row kind.
func (r *runner) deadAt(st rows.FreeStage, kind string, slots map[string]string) error {
	why, err := r.render(kind, "", slots)
	if err != nil {
		return err
	}
	pred, err := r.predicate(st)
	if err != nil {
		return err
	}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	// part C NQ: the question of a dead end lists the stage's open question numbers; an unreadable questions/ is named,
	// never a refusal: the dead end is the request's way out, and takeover would otherwise fail on every `run` (re-review N1).
	open, err := openNums(r.s, r.rec, rs, st.ID)
	switch words, _ := fault(err); {
	case err != nil:
		why += "; open questions: " + words
	case len(open) > 0:
		why += "; open questions: " + numList(open)
	}
	return deadEnd(r.s, r.rec, r.claim, st, why+r.words, choicesFor(r.items, pred, st))
}

// problems runs the stage's gate by its exit predicate (E10); T1 also checks the plan's knowledge ids.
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

// problems passes the record's absolute folder: a gate reads it from wherever the process stands, and only the
// spawned runner stands in the project root (the in-process runs of the tests, and N4c's `next`, do not).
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
	idx, err := knowledge.Index(r.s)
	if err != nil {
		return form, know, nil // an unreadable store hinders nothing (the brief says so, F8)
	}
	_, live, err := knowledge.ContextWithIDs(r.s)
	if err != nil {
		return form, know, nil
	}
	if known, err := knowledge.Scopes(r.s); err == nil {
		form = append(form, unknownScopes(r.s, pl.Scope, known)...)
	}
	return form, append(know, droppedKnowledge(pl, live, idx == "")...), nil
}

// unknownScopes are T1's membership problems of the plan's `scope`: a name the store does not know returns to the planner
// with the known names, as a form problem and not a dropped id (N4 item 5).
func unknownScopes(s local.Store, scope, known []string) (out []string) {
	shown := make([]string, len(known)) // a stored name is outside text: the one view form, never its raw bytes (N6d)
	for i, k := range known {
		shown[i] = knowledge.Quoted(s, k)
	}
	for _, w := range scope {
		if knowledge.ScopeForm(w) == nil && w != knowledge.ScopeProject && !slices.Contains(known, w) {
			out = append(out, fmt.Sprintf("`scope` names %s, which is not a stand or area of this project (known: %s)", pyq(w), cmp.Or(strings.Join(shown, ", "), "none")))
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

// gate is the stage's gate: problems with a live session go back once (gate_return), then leftovers are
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
	// a return needs a resume: a profile with no resume_argv leaves its problems to their kind (F1); the agent's return is
	// a second brief for a fresh subagent, once per stage (N4c)
	if all := texts(form, know); len(all) > 0 && !r.returned && (r.agent || r.lastSession != "" && r.canResume) {
		if form, know, err = r.giveBack(st, k, all); err != nil {
			return err
		}
	}
	if err = r.changes(st, k); err != nil { // after the return turn, so its writes are seen too (F1 of the plan review)
		return err
	}
	if err := appendRow(r.s, r.rec, Row{"kind": "gate", "stage": st.ID, "group": k, "problems": texts(form, know)}, r.claim); err != nil {
		return err
	}
	return r.left(st, k, pred, form, know, nil)
}

// left handles a gate's leftovers by the exit's kind, skipping those the rows after the gate row (after) already hold: rows are
// written in order, so a count tells how many were written (a takeover finishes what a dead runner began, none twice).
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

// giveBack is the gate's one return: a second brief for the agent's fresh subagent (errHanded), else the problems in the stage's live
// session; its question gets its answer turn, then the gate's problems are read once more.
func (r *runner) giveBack(st rows.FreeStage, k int, all []string) (form []string, know []leftover, err error) {
	text, err := r.render("gate_return", "", map[string]string{"problems": strings.Join(all, "\n- ")})
	if err != nil {
		return nil, nil, err
	}
	// the returned text was found only in session transcripts (run n7-20, W-675LOQ): keep it in the rows and for the collector.
	// Once per send, as doubtOnce: a gate_return row after the stage's last stage_start says this return was kept, so a `next`
	// that died between the row and the handed stage_start (agent road) does not write a second row and file on re-entry.
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return nil, nil, err
	}
	if !returnKept(rs, st.ID, k) {
		if err = appendRow(r.s, r.rec, Row{"kind": "gate_return", "stage": st.ID, "group": k, "problems": all}, r.claim); err != nil {
			return nil, nil, err
		}
		if _, err = collect.Return(r.s, st.ID, k, all); err != nil { // never blocks the request: a save_note row, as doubt does
			if err = r.note("gate_return", "collect refused the entry: "+err.Error()); err != nil {
				return nil, nil, err
			}
		}
	}
	if r.agent {
		return nil, nil, r.sendBack(st, k, text)
	}
	r.returned = true // one return: after a question its answer turn the gate runs once more, its leftovers by predicate
	if _, err = r.call(st, k, text, r.lastSession); err == nil {
		err = r.asked(st, k)
	}
	if err != nil {
		return nil, nil, err
	}
	return r.problems(st, k)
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

// agentRoad is the one rule of the agent's road: the profile's `subagents` word `yes` -> `led` (a fresh subagent per brief),
// any other word (no, or none and unknown) -> `solo`; the word is returned for the notice.
func agentRoad(s local.Store) (road, word string) {
	if word = hostadapter.Subagents(s); word == "yes" {
		return "led", word
	}
	return "solo", word
}

// led is the runner's one switch off `launched` (13.1): one `road` row with the runner's claim, then it stops.
func (r *runner) led(st rows.FreeStage, why string) error {
	road, _ := agentRoad(r.s)
	if err := appendRow(r.s, r.rec, Row{"kind": "road", "road": road, "why": "led by the session from " + st.Label + ": " + why}, r.claim); err != nil {
		return err
	}
	return errStop
}

// call is one launch: the grant is read again, then stage_start, Call, the session row and the journal event.
func (r *runner) call(st rows.FreeStage, k int, stdin, resume string) (hostadapter.Result, error) {
	var res hostadapter.Result
	l, n, wall, err := r.granted(st, k)
	if err != nil {
		return res, err
	}
	r.canResume = len(l.ResumeArgv) > 0
	start := Row{"kind": "stage_start", "stage": st.ID, "group": k, "attempt": n}
	if len(l.Dropped) > 0 {
		start["dropped"] = l.Dropped
	}
	if r.answers != nil {
		start["answer"] = r.answers
	}
	if err = appendRow(r.s, r.rec, start, r.claim); err != nil {
		return res, err
	}
	res, err = l.CallCancel(strings.NewReader(stdin), resume, time.Duration(wall)*time.Second, r.cancel)
	if errors.Is(err, hostadapter.ErrCap) || errors.Is(err, hostadapter.ErrCancelled) || err == nil && res.Session == "" {
		// a launch that ran and left no session spent what the factory cannot read: its own id, never the resumed one's (whose
		// known count would hide it), so Spend says `unknown (k of n known)` (t-10444LOQ)
		if werr := killedLaunch(r.s, r.rec, start, res.DurationS); werr != nil {
			return res, werr
		}
	}
	if err != nil || res.Session == "" && res.Reply == "" {
		return res, r.died(st, k, err)
	}
	r.lastSession, r.lastReply = res.Session, res.Reply
	// the row before its journal event: a reader of the rows (owed) then writes the event from the row, so no window shows a
	// measured launch as unread (t-10444LOQ, re-review seam note)
	sr := Row{"kind": "stage_session", "stage": st.ID, "group": k, "session": res.Session, "duration_s": res.DurationS}
	putTokens(sr, res.Tokens)
	if err = appendRow(r.s, r.rec, sr, r.claim); err != nil || res.Session == "" { // no session: the killed event above counts it (P2)
		return res, err
	}
	return res, sessionEvent(r.s, r.rec, sr)
}

// killedLaunch is the one journal event of a launch killed or lost: the id is its own (`killed:<stage>/<group>/<attempt>` of its
// stage_start row, never a resumed session's), its counts none, so Spend says `unknown (k of n known)`; the same id written twice
// merges in the journal (t-10444LOQ). Callers: call (the launch's own DurationS, the one clock of host_adapter) and writeOwed (0: the duration is unknown, Spend reads none).
func killedLaunch(s local.Store, rec Record, start Row, seconds float64) error {
	at := func(key string) int { // call's row still holds ints, a row read back holds float64s (num reads only those)
		if n, ok := start[key].(int); ok {
			return n
		}
		return num(start, key)
	}
	stage := str(start["stage"])
	return journal.StageSession(s, rec.ID, stage, "killed:"+attemptEnv(stage, at("group"), at("attempt")), seconds, nil)
}

// owed is the one in-flight predicate (t-10444LOQ): which launch of rs may still lack its journal event, and from which row it is
// written. rs are rows no runner can append to any more: the takeover's, read after its own claim, and the ending's, read inside its
// claim's locked step. j is the last stage_start row; one with `brief` is a stage the agent ran (next.go hand), not a factory launch:
// none. The last row after j with j's stage and group and kind stage_session, dead or gate decides: none -> (j, -1), in flight or
// lost, its event is the killed one; stage_session -> (j, c), measured, its event is written again from row c (call appends the row
// before the event); dead or gate -> (-1, -1), settled: that row's writer wrote the event first, or none was owed. ask.go consumed
// is the twin question with other axes (first closing row, brief counts as delivered): kept apart.
func owed(rs []Row) (j, c int) {
	if j = lastKind(rs, "stage_start"); j < 0 || str(rs[j]["brief"]) != "" {
		return -1, -1
	}
	c = -1
	for i := j + 1; i < len(rs); i++ {
		if k := kindOf(rs[i]); (k == "stage_session" || k == "dead" || k == "gate") && rs[i]["stage"] == rs[j]["stage"] && num(rs[i], "group") == num(rs[j], "group") {
			c = i
		}
	}
	if c >= 0 && kindOf(rs[c]) != "stage_session" {
		return -1, -1
	}
	return j, c
}

// writeOwed writes the journal event owed(rs) names through the launch event writers: the stage_session row's own event again (the
// same id merges in Spend) or killedLaunch. An event the journal refuses as input (neither ErrBusy nor ErrUnwritable) never reached
// it from call either: the launch is then written killed, so no ending and no takeover is blocked for good.
func writeOwed(s local.Store, rec Record, rs []Row) error {
	j, c := owed(rs)
	if j < 0 {
		return nil
	}
	if c >= 0 {
		err := sessionEvent(s, rec, rs[c])
		if err == nil || errors.Is(err, local.ErrBusy) || errors.Is(err, journal.ErrUnwritable) {
			return err
		}
	}
	return killedLaunch(s, rec, rs[j], 0)
}

// sessionEvent is the journal event of a measured launch, from its stage_session row (call's own, or one read back).
func sessionEvent(s local.Store, rec Record, row Row) error {
	d, _ := row["duration_s"].(float64)
	return journal.StageSession(s, rec.ID, str(row["stage"]), str(row["session"]), d, rowTokens(row))
}

// putTokens adds the row's `tokens`; absent, not empty, when the result line gave none, so a row read back tells the two apart.
func putTokens(row Row, tokens map[string]int64) {
	if tokens != nil {
		row["tokens"] = tokens
	}
}

// rowTokens is the row's `tokens` as the journal holds them: the row of call holds a map of int64s, one read back a map of
// float64s, so both go through JSON; nil when the row has none, none of them a kind, or it does not read (the event is then written without them).
func rowTokens(row Row) *journal.Tokens {
	raw, ok := row["tokens"]
	if !ok {
		return nil
	}
	b, err := json.Marshal(raw)
	var t journal.Tokens
	if err != nil || json.Unmarshal(b, &t) != nil || t == (journal.Tokens{}) { // no named kind: no tokens, not `{}` (F6)
		return nil
	}
	return &t
}

// granted is the stage's launch as the grant allows it, with the attempt number and the wall; a grant changed since the
// claim, an unconfirmed launch or a tool not granted switches the road (led); a helper so call stays under the function
// bound (t-10393LOQ).
func (r *runner) granted(st rows.FreeStage, k int) (l hostadapter.Launch, n, wall int, err error) {
	launches, err := rows.ReadLaunches(r.s.Package)
	if err != nil {
		return l, 0, 0, err
	}
	lrow, ok := rows.FindLaunch(launches, "performer", st.ID)
	if !ok {
		return l, 0, 0, fmt.Errorf("launches.yaml: no performer row for %s", st.ID)
	}
	wall, tools := lrow.Wall, lrow.Tools
	l, ok, why := hostadapter.Confirmed(r.s)
	g, granted := hostadapter.Grant(r.s)
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return l, 0, 0, err
	}
	// "changed" is decided by the grant file alone (F11): gone, other bytes, or present where none stood at the claim;
	// any other failure of Confirmed (a harness upgrade, a new probe receipt) is named by Confirmed's own reason
	stood := str(rs[lastKind(rs, "running")]["grant_sha256"])
	switch {
	case granted && g.FileSHA256 != stood || !granted && stood != "":
		return l, 0, 0, r.led(st, "the grant changed after this run started")
	case !ok:
		return l, 0, 0, r.led(st, why)
	}
	n = attempt(rs, st, k)
	l.Dir = r.s.Project
	l, err = l.Granted(g, tools, []string{"FACTORY_KIND=performer", "FACTORY_STAGE=" + st.ID, "FACTORY_ATTEMPT=" + attemptEnv(st.ID, k, n)})
	if errors.Is(err, hostadapter.ErrNotGranted) {
		// the first row tool the grant lacks, the one Granted refused
		return l, 0, 0, r.led(st, "tool "+tools[slices.IndexFunc(tools, func(t string) bool { return !slices.Contains(g.Tools, t) })]+" not granted")
	}
	return l, n, wall, err
}

// died records a launch counted dead and returns it as the *dead the stage loop reads.
func (r *runner) died(st rows.FreeStage, k int, err error) error {
	d := &dead{launch: errors.Is(err, hostadapter.ErrHostLaunch) || err != nil && !errors.Is(err, hostadapter.ErrCap), text: "returned nothing"}
	if err != nil {
		d.text = err.Error()
	}
	if err = appendRow(r.s, r.rec, Row{"kind": "dead", "stage": st.ID, "group": k, "error": d.text}, r.claim); err != nil {
		return err
	}
	return d
}

// attemptEnv is the launch's FACTORY_ATTEMPT: the one string `ask` checks a launched stage against (stage/group/attempt).
func attemptEnv(stage string, k, n int) string { return fmt.Sprintf("%s/%d/%d", stage, k, n) }

// attempt counts the launch rows of a stage and group, the coming one included (the frame spec's form), so a relaunch reads it from the rows.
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

// deadEnd is the one dead-end step of every site (ruling 7, N1): the start row's mode says whether a person is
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

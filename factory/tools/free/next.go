// card: L-467LOQ (node N4c)

package free

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"factory/tools/local"
	"factory/tools/rows"
)

// stdin is where `said` reads the reply; tests replace it.
var stdin io.Reader = os.Stdin

// next is the agent-led road (road `led` or `solo`): it gates the stage the agent just had run, runs the same steps the
// runner does (gate, one return, dead end, savers, slots; one driver, `Run`'s), and hands the next brief on in a file
// instead of launching it. It never launches.
func next(s local.Store, a map[string]string, out io.Writer) error {
	rec, err := lookup(s, a["task"])
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	if err = agentLed(s, rs, rec.ID); err != nil {
		return err
	}
	if rs, err = endWaiting(s, rec, rs); err != nil {
		return err
	}
	r, err := newRunner(s, rec, "")
	if err != nil {
		return err
	}
	if err = noFlowFirst(rs, r.items, out); err != nil {
		return err
	}
	r.agent, r.road, r.out = true, lastRoad(rs), out
	switch err = r.lead(rs); {
	case errors.Is(err, errHanded):
		return nil
	case err != nil && !errors.Is(err, errStop):
		return err
	}
	if rs, err = readRows(s, rec); err != nil {
		return err
	}
	if err = view(s, rec, rs, out, nil); err != nil || lastState(rs) != "done" {
		return err
	}
	m := &maker{items: r.items}
	if _, err = fmt.Fprintln(out, m.part("part_done_"+r.road, "", nil)); err != nil {
		return err
	}
	return m.err
}

// noFlowFirst prints the free row's no-flow line (10a) at the first `next`, before its brief: no stage handed yet; a helper
// so next stays under the function bound (t-10393LOQ).
func noFlowFirst(rs []Row, items []rows.Assignment, out io.Writer) error {
	if lastKind(rs, "stage_start") >= 0 {
		return nil
	}
	front, err := freeRow(items)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, front.Lines[rows.FreeLineNoFlow])
	return err
}

// agentLed is the one precondition of the agent's road, `next` and `said` alike: the road is `led` or `solo` and the request
// is running, resumed or waiting for an answer. On `launched` a runner leads (and writes the said file); nothing is written by the person's session.
func agentLed(s local.Store, rs []Row, id string) error {
	switch road := lastRoad(rs); road {
	case "led", "solo":
	case "launched":
		door, err := watchRefusal(s, id)
		return cmp.Or(err, fmt.Errorf("free: a runner leads this request, not you; %s", door))
	default:
		return unknownRoad(road, id)
	}
	if state := lastState(rs); state != "" && !slices.Contains([]string{"running", "resumed", "waiting"}, state) {
		return refusal(state, id)
	}
	return nil
}

// lead takes the request from its rows (a runner's too, C-7): a stage handed and returned is gated, then the stages go on
// from the row after the last gate row, as the runner's takeover does.
func (r *runner) lead(rs []Row) error {
	last, g, j := lastKind(rs, stateKinds...), lastKind(rs, "gate"), lastKind(rs, "stage_start")
	if last >= 0 && kindOf(rs[last]) == "resumed" {
		if str(rs[last]["choice"]) == "retry" && g < last {
			r.once = "part_why_retry" // 13.8: the one launch a retry gives, its next failure
		}
		// the dead end this `resumed` answers is the state row just before it: a `resumed` after a `waiting` answers none, and an
		// older dead end is no reason to read it as one (F3)
		if de := lastKind(rs[:last], stateKinds...); j < last && de >= 0 && kindOf(rs[de]) == "dead_end" { // the stage not handed yet
			from, err := r.afterDeadEnd(rs, rs[de], rs[last])
			if err != nil {
				return err
			}
			return r.stages(from)
		}
	}
	return r.leadOn(rs, g, j)
}

// leadOn is lead past a `resumed` row: the runner's own launch starts again, a stage `next` handed is gated, then the stages
// go on from the row after the last gate row; a helper so lead stays under the function bound (t-10393LOQ).
func (r *runner) leadOn(rs []Row, g, j int) error {
	if j > g && str(rs[j]["brief"]) == "" { // the runner's own launch: its files are no work `next` handed, so the stage starts again
		i, err := r.at(str(rs[j]["stage"])) // its own stage, not the one after the last gate row: a T1 retry after a failing gate relaunches T1 (L-498LOQ)
		from := pos{i, num(rs[j], "group")}
		if err == nil {
			err = r.fresh(from.group)
		}
		if err != nil {
			return err
		}
		return r.stages(from)
	}
	if j > g {
		if err := r.gateHanded(rs[j]); err != nil {
			return err
		}
		var err error
		if rs, err = readRows(r.s, r.rec); err != nil {
			return err
		}
	}
	from, err := r.takeover(rs)
	if err != nil {
		return err
	}
	return r.stages(from)
}

// gateHanded gates the stage `next` handed (its `stage_start` row): the checker's reply first, then the next page or the gate.
func (r *runner) gateHanded(row Row) error {
	i, err := r.at(str(row["stage"]))
	if err != nil {
		return err
	}
	st, k := r.table[i], num(row, "group")
	page := max(1, num(row, "page"))
	r.returned = row["returned"] == true
	if i > 0 {
		if err = r.readPlan(); err != nil {
			return err
		}
	}
	if k > 0 {
		if err = r.needSaid(k, page); err != nil {
			return err
		}
		if page < len(r.plan.Checks[k-1].Pages) {
			return r.handPage(st, k, page+1)
		}
	}
	if err = r.asked(st, k); err != nil {
		return err
	}
	return r.gate(st, k)
}

// hand writes the brief whole to briefs/<n>-<stage id>.md (n the launch count; this is its one writer), records it as the stage
// in flight and prints the road's door: a fresh subagent (led) or the agent itself (solo).
func (r *runner) hand(st rows.FreeStage, k, page int, text string, returned bool) error {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	name := fmt.Sprintf("briefs/%d-%s.md", len(kindRows(rs, "stage_start"))+1, st.ID)
	if err = r.s.Write(r.rec.name+"/"+name, []byte(text)); err != nil {
		return err
	}
	row := Row{"kind": "stage_start", "stage": st.ID, "group": k, "attempt": attempt(rs, st, k), "page": page, "brief": name}
	if returned {
		row["returned"] = true
	}
	if r.answers != nil { // an answer turn: the questions it delivers (asked in ask.go's consumed)
		row["answer"] = r.answers
	}
	if err = appendRow(r.s, r.rec, row, ""); err != nil {
		return err
	}
	door, err := r.render("part_next_"+r.road, "", map[string]string{"brief": r.rec.Rel + "/" + name, "task_id": r.rec.ID})
	if err != nil {
		return err
	}
	if k > 0 && !returned && r.answers == nil { // a return or an answer turn stands at the last page, whose reply is recorded: a second one would replace it
		door += "Before that, give the checker's reply: " + r.saidCommand(k, page) + "\n"
	}
	if _, err = fmt.Fprint(r.out, door); err != nil {
		return err
	}
	return errHanded
}

// handOut hands a stage's first brief; the last stage only when every checker page has its reply (C(a)).
func (r *runner) handOut(st rows.FreeStage, k int, text string) error {
	if st.ID == r.table[len(r.table)-1].ID {
		for n, c := range r.plan.Checks {
			for p := range c.Pages {
				if err := r.needSaid(n+1, p+1); err != nil {
					return err
				}
			}
		}
	}
	return r.hand(st, k, 1, text, false)
}

// sendBack is the gate's one return on the agent's road: the stage's brief and the problems, for a fresh subagent.
func (r *runner) sendBack(st rows.FreeStage, k int, problems string) error {
	text, err := r.brief(st, k)
	if err != nil {
		return err
	}
	return r.hand(st, k, r.lastPage(k), text+"\n\n"+problems, true)
}

// lastPage is the page a stage that is not being fed stands at: checker k's last, else 1.
func (r *runner) lastPage(k int) int {
	if k > 0 {
		return len(r.plan.Checks[k-1].Pages)
	}
	return 1
}

// handPage hands checker k's page p (p > 1): what feed.go gives a launch without resume (pageText).
func (r *runner) handPage(st rows.FreeStage, k, p int) error {
	brief, err := r.brief(st, k)
	if err != nil {
		return err
	}
	text, err := r.pageText(st, k, brief, p)
	if err != nil {
		return err
	}
	return r.hand(st, k, p, text, false)
}

// needSaid refuses while checker n's page p has no block in its said file (saidPages, the one reader).
func (r *runner) needSaid(n, p int) error {
	have, err := saidPages(r.s, r.rec, r.table, r.plan, n)
	if _, ok := have[r.plan.Checks[n-1].Pages[p-1]]; ok || err != nil {
		return err
	}
	return fmt.Errorf("free: checker %d page %d has no reply yet; give it: %s", n, p, r.saidCommand(n, p))
}

// saidCommand is the command that takes checker n's reply to page p, in the print that hands the page and in needSaid's refusal.
func (r *runner) saidCommand(n, p int) string {
	return fmt.Sprintf("factory free said --task %s --checker %d --page %d (the checker's reply on stdin)", r.rec.ID, n, p)
}

// readReply is the person's words on stdin, verbatim: not empty, within the record bound.
func readReply() (string, error) {
	b, err := io.ReadAll(io.LimitReader(stdin, maxRecord+1))
	switch {
	case err != nil:
		return "", err
	case len(b) > maxRecord:
		return "", fmt.Errorf("free: the reply is over %d bytes; give its substance in fewer", maxRecord)
	case strings.TrimSpace(string(b)) == "":
		return "", errors.New("free: the reply is empty; give the words on stdin")
	}
	return string(b), nil
}

// said is one command with two forms: `--question <n>` records their words for a question of any stage on any road
// (saidQuestion); `--checker <n> --page <p>` records one checker page's reply through writeSaid, on the agent's road only.
func said(s local.Store, a map[string]string, out io.Writer) error {
	rec, err := lookup(s, a["task"])
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	if q := a["question"]; q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || a["checker"] != "" || a["page"] != "" {
			return local.Usage("--question <n> stands alone (with --option) and n is a number", Usage)
		}
		return saidQuestion(s, rec, rs, n, a["option"], out)
	}
	if a["option"] != "" {
		return local.Usage("--option answers a question: name --question <n>", Usage)
	}
	n, err1 := strconv.Atoi(a["checker"])
	p, err2 := strconv.Atoi(a["page"])
	if err = errors.Join(err1, err2); err != nil {
		return local.Usage("name --question <n>, or --checker <n> --page <p>", Usage)
	}
	if err = agentLed(s, rs, rec.ID); err != nil {
		return err
	}
	body, err := readReply()
	if err != nil {
		return err
	}
	table, err := freeTable(s)
	if err != nil {
		return err
	}
	pl, problem := readPlan(s.Project, rec.Dir)
	if problem != "" {
		return fmt.Errorf("free: no plan to say it against: %s", problem)
	}
	if err = writeSaid(s, rec, table, &pl, n, p, body); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "recorded: checker %d page %d; continue: factory free next --task %s\n", n, p, rec.ID)
	return err
}

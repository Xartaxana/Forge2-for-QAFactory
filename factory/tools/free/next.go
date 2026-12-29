// card: L-467LOQ (node N4c)

package free

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"

	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/paths"
	"factory/tools/rows"
)

// next gates the stage the agent just had run, takes the same steps a request always takes (gate, one return, dead end,
// savers, slots) and hands the next brief on in a file.
func next(s local.Store, a map[string]string, out io.Writer) error {
	rec, err := lookup(s, a["task"])
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	if err = refuseRunnerLed(s, rec, rs); err != nil {
		return err
	}
	if err = agentLed(rs, rec.ID); err != nil {
		return err
	}
	r, err := newRunner(s, rec) // first: an unread record of a flow refuses before anything is written
	if err != nil {
		return err
	}
	r.out = out
	goOn(s, rec.ID)
	if rs, err = endWaiting(s, rec, rs); err != nil {
		return err
	}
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
	if _, err = fmt.Fprintln(out, m.part("part_done_led", "", nil)); err != nil {
		return err
	}
	return m.err
}

// agentLed is the one state precondition of `next` and `said` alike: the request is running, resumed or waiting for an answer.
func agentLed(rs []Row, id string) error {
	if state := lastState(rs); state != "" && !slices.Contains([]string{"running", "resumed", "waiting"}, state) {
		return refusal(stateRow(rs), id)
	}
	return nil
}

// lead takes the request from its rows: a stage handed and returned is gated, then the stages go on from the row after the
// last gate row.
func (r *runner) lead(rs []Row) error {
	rs = pastCeilings(rs)
	last, g, j := lastKind(rs, stateKinds...), lastKind(rs, "gate"), lastKind(rs, "stage_start")
	if last >= 0 && kindOf(rs[last]) == "resumed" && str(rs[last]["choice"]) == "retry" {
		if g < last {
			r.once = "part_why_retry" // 13.8: the one run a retry gives, its next failure
		}
		// the dead end this `resumed` answers is the state row just before it: a `resumed` after a `waiting` answers none, and an
		// older dead end is no reason to read it as one (F3)
		if de := lastKind(rs[:last], stateKinds...); j < last && de >= 0 && kindOf(rs[de]) == "dead_end" { // the stage not handed yet
			i, err := r.at(str(rs[de]["stage"]))
			if err != nil {
				return err
			}
			return r.stages(pos{i, 0}) // a dead end is the planner's: a stage with no group
		}
	}
	return r.leadOn(rs)
}

// leadOn is lead past a `resumed` row: a stage `next` handed is gated, then the stages go on from the row after the last gate
// row; a helper so lead stays under the function bound (t-10393LOQ).
func (r *runner) leadOn(rs []Row) error {
	if row, ok := inFlight(rs); ok {
		if err := r.gateHanded(row); err != nil {
			return err
		}
		var err error
		if rs, err = readRows(r.s, r.rec); err != nil {
			return err
		}
	}
	from, err := r.overGate(rs)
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
	if r.replyDue(st, k, page) {
		if err = r.needSaid(st, k, page); err != nil {
			return err
		}
		if page < len(r.parts(st, k)) {
			return r.handPage(st, k, page+1)
		}
	}
	if err = r.asked(st, k, st.Stop != nil); err != nil {
		return err
	}
	closed, err := r.listClosed(st.ID) // after `asked`, which carries what they went on without
	if err != nil {
		return err
	}
	r.returned = r.returned || closed
	if err = r.handCut(st, k, row); err != nil { // after `asked`: a step that asked and ended without its file still parks
		return err
	}
	return r.gate(st, k)
}

// handCut hands the step in flight once more when it left no record file: its own brief again, not a new one (a cut answer
// turn's answers count as handed, so a composed brief would lose them), plus part_cut; no return is spent. nil leaves the step
// to its gate: returned or handed again already, a file there (good or bad), or the old brief gone (W-732IMT). The person's
// words said since that brief was written are added (withWords over the rows after its stage_start).
func (r *runner) handCut(st rows.FreeStage, k int, row Row) error {
	if r.returned || row["cut"] == true {
		return nil
	}
	pred, err := r.predicate(st)
	if err != nil {
		return err
	}
	_, found, err := r.rec.read(r.s, strings.Replace(ownFile[pred], "%d", strconv.Itoa(k), 1))
	if found || err != nil || ownFile[pred] == "" {
		return nil
	}
	brief, found, err := r.rec.read(r.s, str(row["brief"]))
	if !found || err != nil {
		return nil
	}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	if brief, err = r.withWords(rs[lastKind(rs, "stage_start")+1:], st, brief); err != nil {
		return err
	}
	cut, err := r.render("part_cut", "", map[string]string{"task": r.rec.Rel})
	if err != nil {
		return err
	}
	r.cut = true
	r.held, _ = row["replies"].(map[string]any) // the old brief's own count, not the answer files as they are now
	return r.hand(st, k, r.lastPage(st, k), brief+"\n\n"+cut, false)
}

// hand writes the brief whole to briefs/<n>-<stage id>.md (n counts the briefs handed; this is its one writer), records it as the stage
// in flight and prints the door: the brief for a fresh subagent, or for the one that did the step this one goes on from.
func (r *runner) hand(st rows.FreeStage, k, page int, text string, returned bool) error {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	say, err := r.ceiling(rs, st)
	if err != nil {
		return err
	}
	if text, err = r.withMidwork(rs, text); err != nil {
		return err
	}
	name := fmt.Sprintf("briefs/%d-%s.md", len(kindRows(rs, "stage_start"))+1, st.ID)
	if err = r.s.Write(r.rec.name+"/"+name, []byte(text)); err != nil {
		return err
	}
	if lastState(rs) == "waiting" { // a step given back at an open stop: it is at work again, so the wait ends and the stop stays open
		if err = claim(r.s, r.rec, stillAt(lastKind(rs, stateKinds...), r.rec.ID), Row{"choice": "handed", "stage": st.ID}); err != nil {
			return err
		}
	}
	if err = appendRow(r.s, r.rec, r.startRow(rs, st, k, page, name, returned)); err != nil {
		return err
	}
	again := returned || r.answers != nil || r.cut || returnOpen(rs)
	door, err := r.door(rs, st, name, page > 1 || again)
	if err != nil {
		return err
	}
	if !again { // a return, an answer turn or a cut step stands at the last page, whose reply is recorded: a second one would replace it
		door += r.replyNote(st, k, page)
	}
	if _, err = fmt.Fprint(r.out, door+say); err != nil {
		return err
	}
	return errHanded
}

// replyNote is the line that asks the chat's agent for the reply to the page being handed; empty where none is due.
func (r *runner) replyNote(st rows.FreeStage, k, page int) string {
	who := map[bool]string{true: "the checker's reply", false: "the reply"}[k > 0]
	if !r.replyDue(st, k, page) {
		return ""
	}
	return "Before that, give " + who + ": " + r.saidCommand(k, page) + "\n"
}

// door prints the way to run the brief: the worker of that stage knows the work when the step goes on from his (a page, a
// return, an answer turn, a cut, the last stage's second look), and a fresh one would read all of it again. A flow's step that
// goes on after another step stood between is a fresh one's: it reads the record, and the old context is paid whole again (D-163CWD).
func (r *runner) door(rs []Row, st rows.FreeStage, name string, same bool) (string, error) {
	kind, slots := "part_next_led", map[string]string{"brief": r.rec.Rel + "/" + name, "task_id": r.rec.ID}
	if (same || r.reopened(rs)) && (st.Flow == "" || rs[lastKind(rs, "stage_start")]["stage"] == st.ID) {
		kind, slots["stage"] = "part_next_same", st.Label
	}
	door, err := r.render(kind, "", slots)
	if err != nil || !r.cut {
		return door, err
	}
	warn, err := r.render("part_cut_door", "", nil) // its worker may be alive: say so before the door, or another chat starts a second one on the same stand
	return warn + door, err
}

// knowledgeCounts are the two counts of the knowledge line (rows handed, rows the store held), taken at the first hand-out
// after the plan's gate and kept on its row: a store read later holds rows the briefs never had, or has lost rows they had.
// nil: not that hand-out, or nothing to say (an empty or unreadable store).
func (r *runner) knowledgeCounts(rs []Row, st rows.FreeStage) []int {
	g := lastKind(rs, "gate")
	if r.noPlan || g < 0 || rs[g]["stage"] != r.table[0].ID || lastKind(rs, "stage_start") > g {
		return nil
	}
	_, held, err := knowledge.Index(r.s) // every live id: the index's text lists the project's rows alone
	if err != nil || len(held) == 0 {
		return nil
	}
	_, shown, _, err := knowledge.Selected(r.s, r.plan.Knowledge, r.plan.Scope)
	if err != nil {
		return nil
	}
	return []int{len(shown), len(held)}
}

// startRow is the stage_start row of the brief being handed.
func (r *runner) startRow(rs []Row, st rows.FreeStage, k, page int, name string, returned bool) Row {
	row := Row{"kind": "stage_start", "stage": st.ID, "group": k, "attempt": attempt(rs, st, k), "page": page, "brief": name}
	if returned {
		row["returned"] = true
	}
	if counts := r.knowledgeCounts(rs, st); counts != nil {
		row["knowledge"] = counts
	}
	if r.cut {
		row["cut"] = true
	}
	if parts := r.parts(st, k); st.Flow != "" && page <= len(parts) {
		row["moment"], row["of"] = parts[page-1].Moment, len(parts)
	}
	if r.held != nil {
		row["replies"] = r.held
	}
	if r.answers != nil { // an answer turn: the questions it delivers (asked in ask.go's consumed)
		row["answer"] = r.answers
	}
	return row
}

// stage renders one stage's brief (group k) and hands it on.
func (r *runner) stage(st rows.FreeStage, k int) error {
	text, err := r.brief(st, k)
	if err != nil {
		return err
	}
	return r.handOut(st, k, text)
}

// handOut hands a stage's first brief (group k); the last stage only when every checker page has its reply (C(a)).
func (r *runner) handOut(st rows.FreeStage, k int, text string) error {
	if st.Flow == "" && st.ID == r.table[len(r.table)-1].ID { // a flow's next part was not handed without the reply
		for n, c := range r.plan.Checks {
			for p := range c.Pages {
				if err := r.needSaid(st, n+1, p+1); err != nil {
					return err
				}
			}
		}
	}
	return r.hand(st, k, 1, text, false)
}

// sendBack is the gate's one return: the stage's brief and the problems, for a fresh subagent.
func (r *runner) sendBack(st rows.FreeStage, k int, problems string) error {
	text, err := r.brief(st, k)
	if err != nil {
		return err
	}
	return r.hand(st, k, r.lastPage(st, k), text+"\n\n"+problems, true)
}

// lastPage is the page a stage stands at once every part was handed: the last of its parts, else 1.
func (r *runner) lastPage(st rows.FreeStage, k int) int {
	if n := len(r.parts(st, k)); n > 0 || k > 0 {
		return n
	}
	return 1
}

// handPage hands checker k's page p (p > 1), composed by pageText.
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

// holds is the one bounds check of a checker's page against the plan as it reads now (needSaid, writeSaid): the plan is a
// file every stage can write, so a page handed out may be gone from it.
func (p *Plan) holds(n, page int) bool {
	return n >= 1 && n <= len(p.Checks) && page >= 1 && page <= len(p.Checks[n-1].Pages)
}

// shrunk is the refusal of a page the plan held at its hand-out and holds no more.
func (r *runner) shrunk(n, p int) error {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	row, _ := inFlight(rs)
	return fmt.Errorf("free: %s/plan.json no longer holds checker %d page %d, whose brief %s/%s is in flight; to go on, give `checks` of plan.json its entry %d with at least %d page(s) again, as at that hand-out, then factory free next --task %s; or end the request: factory free resume --task %s --choice stop", r.rec.Rel, n, p, r.rec.Rel, str(row["brief"]), n, p, r.rec.ID, r.rec.ID)
}

// needSaid refuses while part p of the step, or of checker k, has no block in its said file (saidPages, the one reader).
func (r *runner) needSaid(st rows.FreeStage, k, p int) error {
	of := r.turns(st, k)
	if p > len(of.names) {
		return r.shrunk(k, p)
	}
	have, err := saidPages(r.s, r.rec, r.table, of)
	if _, ok := have[of.names[p-1]]; ok || err != nil {
		return err
	}
	if k == 0 {
		return fmt.Errorf("free: part %d of this step has no reply yet; give it: %s; if its worker is gone and gave no reply, factory free status --task %s names its brief and what to do", p, r.saidCommand(k, p), r.rec.ID)
	}
	return fmt.Errorf("free: checker %d page %d has no reply yet; give it: %s; if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task %s names its brief and what to do", k, p, r.saidCommand(k, p), r.rec.ID)
}

// saidCommand is the command that takes the reply to page p of the step in flight, or of checker n, in the print that hands
// the page and in needSaid's refusal.
func (r *runner) saidCommand(n, p int) string {
	whose, which := "", "the"
	if n > 0 {
		whose, which = fmt.Sprintf(" --checker %d", n), "the checker's"
	}
	return fmt.Sprintf("factory free said --task %s%s --page %d --file %s (first write %s reply word for word to that file with your file-writing tool)", r.rec.ID, whose, p, paths.ReplyFile, which)
}

// readReply is the words in the file they were written to, verbatim or not at all: not empty, within the record bound, no secret.
func readReply(s local.Store, path string) (string, error) {
	text, err := readGivenFile(path, "reply", "give its substance in fewer")
	if err != nil {
		return "", err
	}
	if err = refuseSecret(s, "reply", text); err != nil {
		return "", err
	}
	return text, nil
}

// refuseSecret refuses a text holding a secret, a request as a reply: it names the first line and the way on, never the value.
func refuseSecret(s local.Store, what, text string) error {
	err := s.Check(text)
	if err == nil {
		return nil
	}
	lines := strings.Split(text, "\n")
	at := 1 + sort.Search(len(lines), func(i int) bool { // a value may stand on the line after its name
		e := s.Check(strings.Join(lines[:i+1], "\n"))
		return e != nil && e.Error() == err.Error()
	})
	return fmt.Errorf("free: the %s: %w (first at line %d); nothing was recorded. In that file put plain words in place of the secret and of the name and sign before it, such as `the test user's password, in the team vault` or `the test user's password, in the variable MEMBER_PASSWORD`; where it is no secret, drop the sign after the name, such as `the wrong password was rejected`; where the name or a web address is refused with no such sign, put plain words in place of it too, such as `the AWS secret key variable`. The steps see only the words of this file: a value a step needs must first be put where the project keeps such values, by the person or with their word, and the words name that place; with nobody to ask, the words say that the value is not there; save the file as UTF-8 and give the same command again", what, err, at)
}

// saidFlags are `said`'s flag refusals: words come from --file, a closed answer (--option) is its token and carries none.
func saidFlags(a map[string]string) error {
	switch {
	case a["option"] != "" && a["file"] != "":
		return local.Usage("--option is a closed answer and takes no words: drop --file", Usage)
	case a["option"] == "" && a["file"] == "":
		return local.Usage("name the file that holds the words: --file <file>", Usage)
	case a["option"] != "" && a["question"] == "":
		return local.Usage("--option answers a question: name --question <n>", Usage)
	}
	return nil
}

// said is one command with two forms: `--question <n>` records their words for a question of any stage
// (saidQuestion); `--checker <n> --page <p>` records one checker page's reply through writeSaid, and `--page <p>` alone the
// reply to a part of a flow's step in flight.
func said(s local.Store, a map[string]string, out io.Writer) error {
	rec, err := lookup(s, a["task"])
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	if err = refuseRunnerLed(s, rec, rs); err != nil {
		return err
	}
	if err = saidFlags(a); err != nil {
		return err
	}
	if q := a["question"]; q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || a["checker"] != "" || a["page"] != "" {
			return local.Usage("--question <n> stands alone (with --option) and n is a number", Usage)
		}
		return saidQuestion(s, rec, rs, n, a["option"], a["file"], out)
	}
	return saidPart(s, rec, rs, a, out)
}

// saidPart records the reply to one page: a checker's, or with no --checker that of the part of a flow's step in flight.
func saidPart(s local.Store, rec Record, rs []Row, a map[string]string, out io.Writer) (err error) {
	k := 0
	if a["checker"] != "" {
		k, err = strconv.Atoi(a["checker"])
	}
	p, err2 := strconv.Atoi(a["page"])
	if err = errors.Join(err, err2); err != nil {
		return local.Usage(saidForms, Usage)
	}
	if err = agentLed(rs, rec.ID); err != nil {
		return err
	}
	body, err := readReply(s, a["file"])
	if err != nil {
		return err
	}
	r, err := newRunner(s, rec)
	if err != nil {
		return err
	}
	st, k, err := r.saidStep(rs, a["checker"] != "", k)
	if err != nil {
		return err
	}
	which := fmt.Sprintf("page %d", p)
	if a["checker"] != "" {
		which = fmt.Sprintf("checker %d %s", k, which)
	}
	if err = r.keepPart(rs, st, which, k, p, body); err != nil {
		return err
	}
	goOn(s, rec.ID)
	_, err = fmt.Fprintf(out, "recorded: %s; continue: factory free next --task %s\n", which, rec.ID)
	return err
}

// keepPart writes the reply to part p of the flow's step or checker k, or to a page of the plan's checker k.
func (r *runner) keepPart(rs []Row, st rows.FreeStage, which string, k, p int, body string) error {
	if st.Flow != "" {
		of := r.turns(st, k)
		if p < 1 || p > len(of.names) {
			return fmt.Errorf("free: %s is no part of this step as %s/record.yaml now reads; factory free status --task %s names the step's brief", which, r.rec.Rel, r.rec.ID)
		}
		if err := givenOut(rs, r.rec.ID, st.ID, which, k, p); err != nil {
			return err
		}
		return replyIn(r.s, r.rec, r.table, of, p, body)
	}
	pl, problem := planOf(r.s, r.rec, rs)
	if problem != "" {
		return fmt.Errorf("free: no plan to say it against: %s", problem)
	}
	if err := givenOut(rs, r.rec.ID, st.ID, which, k, p); pl.holds(k, p) && err != nil {
		return err
	}
	return writeSaid(r.s, r.rec, r.table, &pl, k, p, body)
}

// givenOut refuses a reply to a part no brief has given out: `next` would read it as done and go past it.
func givenOut(rs []Row, id, stage, which string, k, p int) error {
	if slices.ContainsFunc(kindRows(rs, "stage_start"), func(row Row) bool {
		return row["stage"] == stage && num(row, "group") == k && max(1, num(row, "page")) == p
	}) {
		return nil
	}
	return fmt.Errorf("free: %s was not handed out yet, so this reply is to another part; factory free status --task %s names the brief in flight", which, id)
}

const saidForms = "name --question <n>, or --checker <n> --page <p>"

// saidStep is the row whose reply is given: the checkers' of the request's walk, or the step in flight, which takes a page
// with no --checker only when it is a flow's and has parts.
func (r *runner) saidStep(rs []Row, checker bool, k int) (st rows.FreeStage, group int, err error) {
	if checker {
		if i := slices.IndexFunc(r.table, func(t rows.FreeStage) bool { return t.GroupsMax > 0 }); i >= 0 {
			st = r.table[i]
		}
		return st, k, nil
	}
	if row, ok := inFlight(rs); ok {
		i, err := r.at(str(row["stage"]))
		if err != nil {
			return st, 0, err
		}
		st, k = r.table[i], num(row, "group")
	}
	if st.Flow == "" || len(r.parts(st, k)) == 0 {
		return st, k, local.Usage(saidForms, Usage)
	}
	return st, k, nil
}

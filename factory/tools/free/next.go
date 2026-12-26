// card: L-467LOQ (node N4c)

package free

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/paths"
	storyrecord "factory/tools/record"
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
	if err = openStory(s, rec, rs); err != nil {
		return err
	}
	goOn(s, rec.ID)
	if rs, err = endWaiting(s, rec, rs); err != nil {
		return err
	}
	r, err := newRunner(s, rec)
	if err != nil {
		return err
	}
	r.out = out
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
			r.once = "part_why_retry" // 13.8: the one launch a retry gives, its next failure
		}
		// the dead end this `resumed` answers is the state row just before it: a `resumed` after a `waiting` answers none, and an
		// older dead end is no reason to read it as one (F3)
		if de := lastKind(rs[:last], stateKinds...); j < last && de >= 0 && kindOf(rs[de]) == "dead_end" { // the stage not handed yet
			i, err := r.at(str(rs[de]["stage"]))
			if err != nil {
				return err
			}
			if r.led[i].Story != nil {
				return r.leadStory(pos{i, num(rs[de], "group")}) // the same group again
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
	if r.led[0].Story != nil {
		return r.leadStory(from)
	}
	return r.stages(from)
}

// gateHanded gates the stage `next` handed (its `stage_start` row): the checker's reply first, then the next page or the gate.
func (r *runner) gateHanded(row Row) error {
	i, err := r.at(str(row["stage"]))
	if err != nil {
		return err
	}
	st, k := r.led[i], num(row, "group")
	page := max(1, num(row, "page"))
	r.returned, r.group = row["returned"] == true, str(row["group_name"])
	if i > 0 && st.Free != nil {
		if err = r.readPlan(); err != nil {
			return err
		}
	}
	if k > 0 && st.Free != nil {
		if err = r.needSaid(k, page); err != nil {
			return err
		}
		if page < len(r.plan.Checks[k-1].Pages) {
			return r.handPage(*st.Free, k, page+1)
		}
	}
	if err = r.asked(st, k); err != nil {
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

// handCut hands the step in flight once more when it left no record file (a story's stage with no file of its own: no live
// row of an executor for its stage and group): its own brief again, not a new one (a cut answer
// turn's answers count as handed, so a composed brief would lose them), plus part_cut; no return is spent. nil leaves the step
// to its gate: returned or handed again already, a file there (good or bad), or the old brief gone (W-732IMT). The person's
// words said since that brief was written are added (withWords over the rows after its stage_start).
func (r *runner) handCut(st leadStage, k int, row Row) error {
	if r.returned || row["cut"] == true || num(row, "critic") > 0 { // a silent critic is criticStep's
		return nil
	}
	pred, err := r.predicate(st)
	if err != nil {
		return err
	}
	if worked, err := r.stepWorked(st, pred, k); worked || err != nil {
		return err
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
	cut, err := r.shared("part_cut", map[string]string{"task": r.rec.Rel})
	if err != nil {
		return err
	}
	r.cut = true
	r.held, _ = row["replies"].(map[string]any) // the old brief's own count, not the answer files as they are now
	r.shown, _ = strs(row["knowledge"])         // the old brief goes out again, with the rows it held
	return r.hand(st, k, r.lastPage(st, k), brief+"\n\n"+cut, false)
}

// stepWorked says whether the step in flight left its work: its record file (one that cannot be read is the gate's to name), or,
// for a stage of story rows, an executor's live row of this stage and group.
func (r *runner) stepWorked(st leadStage, pred string, k int) (bool, error) {
	if pred == "" {
		d, err := storyRecordOf(r.s, r.rec)
		return slices.ContainsFunc(d.Live(""), func(row storyrecord.Item) bool {
			return row.Stage == st.ID && row.Group == r.group && row.By != "factory"
		}), err
	}
	_, found, err := r.rec.read(r.s, strings.Replace(ownFile[pred], "%d", strconv.Itoa(k), 1))
	return found || err != nil, nil
}

// hand writes the brief whole to briefs/<n>-<stage id>.md (n the launch count; this is its one writer), records it as the stage
// in flight and prints the door: the brief for a fresh subagent, or for the one that did the step this one goes on from.
func (r *runner) hand(st leadStage, k, page int, text string, returned bool) error {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	say, err := r.ceiling(rs, r.named(st, r.group), k)
	if err != nil {
		return err
	}
	extra, err := r.startExtra(st)
	if err != nil {
		return err
	}
	name := fmt.Sprintf("briefs/%d-%s.md", len(kindRows(rs, "stage_start"))+1, st.ID)
	if err = r.s.Write(r.rec.name+"/"+name, []byte(text)); err != nil {
		return err
	}
	if err = appendRow(r.s, r.rec, r.startRow(rs, st, k, page, name, returned, extra)); err != nil {
		return err
	}
	door, err := r.doorText(rs, st, k, page, name, returned)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprint(r.out, door+say); err != nil {
		return err
	}
	return errHanded
}

// doorText is what a hand-out prints before the ceiling's line: the door, a cut step's warning before it, a story's own
// words after it, and the checker's reply a free page still owes.
func (r *runner) doorText(rs []Row, st leadStage, k, page int, name string, returned bool) (string, error) {
	again := r.answers != nil || r.cut
	door, err := r.door(rs, st, name, page > 1 || returned || again)
	if err != nil {
		return "", err
	}
	if r.cut { // its worker may be alive: say so before the door, or another chat starts a second one on the same stand
		warn, err := r.shared("part_cut_door", nil)
		if err != nil {
			return "", err
		}
		door = warn + door
	}
	bugs, err := r.bugDoors(st)
	if err != nil {
		return "", err
	}
	door += bugs
	if st.Free != nil && k > 0 && !returned && !again { // a return, an answer turn or a cut step stands at the last page, whose reply is recorded: a second one would replace it
		door += "Before that, give the checker's reply: " + r.saidCommand(k, page) + "\n"
	}
	return door, nil
}

// door prints the way to run the brief: the worker of that stage knows the work when the step goes on from his (a page, a
// return, an answer turn, a cut, the last stage's second look), and a fresh one would read all of it again.
func (r *runner) door(rs []Row, st leadStage, name string, same bool) (string, error) {
	kind, slots := "part_next_led", map[string]string{"brief": r.rec.Rel + "/" + name, "task_id": r.rec.ID}
	// a critic's worker never takes a performer's step, nor the other way
	if (same || r.reopened(rs)) && (num(lastStart(rs, st.ID), "critic") > 0) == (r.critic > 0) {
		kind, slots["stage"] = "part_next_same", r.named(st, r.group).Label
	}
	return r.render(kind, "", slots)
}

// delivered is what a brief delivers beside its answers, under keys of its own.
func (r *runner) delivered() Row {
	if len(r.bugs) == 0 {
		return nil
	}
	return Row{"bug_answer": r.bugs}
}

// startExtra is what a brief's row holds beside startRow's own: a story's row says where the record stood, the group's name
// and the knowledge rows put whole into the brief.
func (r *runner) startExtra(st leadStage) (Row, error) {
	extra := r.delivered()
	if st.Story == nil {
		return extra, nil
	}
	d, err := storyRecordOf(r.s, r.rec)
	if extra == nil {
		extra = Row{}
	}
	extra["seq"], extra["group_name"], extra["knowledge"] = d.Seq, r.group, append([]string{}, r.shown...)
	if r.critic > 0 {
		extra["critic"] = r.critic
	}
	if r.fix > 0 {
		extra["fix"] = r.fix
	}
	return extra, err
}

// bugDoors is what a story's doors print after their own words; a free request prints nothing more.
func (r *runner) bugDoors(st leadStage) (string, error) {
	if st.Story == nil {
		return "", nil
	}
	return bugDoor(r.s, r.rec)
}

// startRow is the stage_start row of the brief being handed. A key of extra that the row has set is a programming error.
func (r *runner) startRow(rs []Row, st leadStage, k, page int, name string, returned bool, extra Row) Row {
	row := Row{"kind": "stage_start", "stage": st.ID, "group": k, "attempt": attempt(rs, st, k), "page": page, "brief": name}
	if returned {
		row["returned"] = true
	}
	if r.cut {
		row["cut"] = true
	}
	if r.held != nil {
		row["replies"] = r.held
	}
	if r.answers != nil { // an answer turn: the questions it delivers (asked in ask.go's consumed)
		row["answer"] = r.answers
	}
	for key, v := range extra {
		if _, set := row[key]; set {
			panic("free: the stage_start row has the key " + key + " already")
		}
		row[key] = v
	}
	return row
}

// stage renders one stage's brief (group k) and hands it on.
func (r *runner) stage(st leadStage, k int) error {
	text, err := r.brief(st, k)
	if err != nil {
		return err
	}
	return r.handOut(st, k, text)
}

// handOut hands a stage's first brief (group k); the last stage only when every checker page has its reply (C(a)).
func (r *runner) handOut(st leadStage, k int, text string) error {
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

// sendBack is the gate's one return: the stage's brief and the problems, for a fresh subagent.
func (r *runner) sendBack(st leadStage, k int, problems string) error {
	text, err := r.brief(st, k)
	if err != nil {
		return err
	}
	return r.hand(st, k, r.lastPage(st, k), text+"\n\n"+problems, true)
}

// lastPage is the page a stage stands at once every page was handed: checker k's last, else 1 (a story's group has one).
func (r *runner) lastPage(st leadStage, k int) int {
	if k > 0 && st.Free != nil {
		return len(r.plan.Checks[k-1].Pages)
	}
	return 1
}

// handPage hands checker k's page p (p > 1), composed by pageText.
func (r *runner) handPage(st rows.FreeStage, k, p int) error {
	brief, err := r.brief(ofFree(st), k)
	if err != nil {
		return err
	}
	text, err := r.pageText(st, k, brief, p)
	if err != nil {
		return err
	}
	return r.hand(ofFree(st), k, p, text, false)
}

// needSaid refuses while checker n's page p has no block in its said file (saidPages, the one reader).
func (r *runner) needSaid(n, p int) error {
	have, err := saidPages(r.s, r.rec, r.table, r.plan, n)
	if _, ok := have[r.plan.Checks[n-1].Pages[p-1]]; ok || err != nil {
		return err
	}
	return fmt.Errorf("free: checker %d page %d has no reply yet; give it: %s; if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task %s names its brief and what to do", n, p, r.saidCommand(n, p), r.rec.ID)
}

// saidCommand is the command that takes checker n's reply to page p, in the print that hands the page and in needSaid's refusal.
func (r *runner) saidCommand(n, p int) string {
	return fmt.Sprintf("factory free said --task %s --checker %d --page %d --file %s (first write the checker's reply word for word to that file with your file-writing tool)", r.rec.ID, n, p, paths.ReplyFile)
}

// readReply is the person's words in the file they were written to, verbatim: not empty, within the record bound.
func readReply(path string) (string, error) {
	return readGivenFile(path, "reply", "give its substance in fewer")
}

// saidFlags are `said`'s flag refusals: words come from --file, a closed answer (--option) is its token and carries none.
func saidFlags(a map[string]string) error {
	switch {
	case a["option"] != "" && a["file"] != "":
		return local.Usage("--option is a closed answer and takes no words: drop --file", Usage)
	case a["option"] == "" && a["file"] == "":
		return local.Usage("name the file that holds the words: --file <file>", Usage)
	case a["option"] != "" && a["question"] == "" && a["asked"] == "":
		return local.Usage("--option answers a question: name --question <n>, or --asked <file> on a request that has ended", Usage)
	}
	return nil
}

// said is one command with three forms: `--question <n>` records their words for a question of any stage
// (saidQuestion); `--checker <n> --page <p>` records one checker page's reply through writeSaid; on an ended request
// `--question <n>` or `--asked <file>` keeps their answer in project knowledge (saidLate).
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
	if a["asked"] != "" || journal.StateClosed(lastState(rs)) && a["checker"] == "" && a["page"] == "" {
		return saidLate(s, rec, rs, a, out)
	}
	if a["question"] != "" {
		n, err := questionArg(a)
		if err != nil {
			return err
		}
		return saidQuestion(s, rec, rs, n, a["option"], a["file"], out)
	}
	return saidPage(s, rec, rs, a, out)
}

// questionArg is the number of --question, which stands alone (with --option).
func questionArg(a map[string]string) (int, error) {
	n, err := strconv.Atoi(a["question"])
	if err != nil || a["checker"] != "" || a["page"] != "" {
		return 0, local.Usage("--question <n> stands alone (with --option) and n is a number", Usage)
	}
	return n, nil
}

// saidPage is `said --checker <n> --page <p>`: one checker page's reply, through writeSaid.
func saidPage(s local.Store, rec Record, rs []Row, a map[string]string, out io.Writer) error {
	n, err1 := strconv.Atoi(a["checker"])
	p, err2 := strconv.Atoi(a["page"])
	err := errors.Join(err1, err2)
	if err != nil {
		return local.Usage("name --question <n>, or --checker <n> --page <p>", Usage)
	}
	if err = agentLed(rs, rec.ID); err != nil {
		return err
	}
	body, err := readReply(a["file"])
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
	goOn(s, rec.ID)
	_, err = fmt.Fprintf(out, "recorded: checker %d page %d; continue: factory free next --task %s\n", n, p, rec.ID)
	return err
}

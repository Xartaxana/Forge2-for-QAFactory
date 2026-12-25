// card: L-467LOQ (node NS)

package free

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"factory/tools/collect"
	"factory/tools/dashboard"
	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
)

// ran tells which exit forms the plan's route runs and by which stage, by the table's rows and their gate rules (E10), never by name.
func (r *runner) ran() (forms map[string]rows.FreeStage, err error) {
	forms = map[string]rows.FreeStage{}
	for i, st := range r.table {
		if i == 0 || !slices.Contains(st.RunsOn, r.plan.Route) {
			continue
		}
		p, err := r.predicate(ofFree(st))
		if err != nil {
			return nil, err
		}
		forms[p] = st
	}
	return forms, nil
}

// note is one `save_note` row: a saver that kept nothing says what and why, never the text it refused.
func (r *runner) note(what, reason string) error {
	return appendRow(r.s, r.rec, noteRow(r.s, what, reason))
}

func noteRow(s local.Store, what, reason string) Row {
	return Row{"kind": "save_note", "what": what, "reason": s.RedactText(reason)}
}

// pathEndFailed is the one wording of a journal that would not take a path end (R3: closeAnswer, pathLine and closeEnded say it alike).
func pathEndFailed(err error) string { return "path end not recorded: " + err.Error() }

// fact is one closing-file knowledge row of any form: a fact {text, source, scope}, a key {key, value, source, scope} or a stale
// {stale, why, source}.
type fact struct {
	text, key, value, source, scope string
	stale, cause                    string         // a stale row's target and its `why`
	need, until                     string         // a fact that is not known yet: its kind and what is done until it is (L-640IMT)
	st                              rows.FreeStage // the stage whose list holds the row (N1); empty for the onboarding's
	list                            int            // the index of the list holding the row: each checker's file is its own list (N1 item 2)
	place                           string         // where a refused row stands: "<file> `<field>` row <m>", m from 1 over the list as written
	why                             string         // why the writing list does not own it: refused with this reason, or no row at all when silent
	silent                          bool
}

// live is the row's text as the store holds it, for the duplicate check: a key row's "<key>: <value>" (r4 F5), which is
// what Set stores for a key no tool reads; a known key's live text is its bare value, so it never matches by mistake.
func (f fact) live() string {
	if f.key != "" {
		return f.key + ": " + f.value
	}
	return f.text
}

// ends says the row is of the stale form alone; a row that mixes forms is the gates' problem and is written as its other form.
func (f fact) ends() bool { return f.stale != "" && f.text == "" && f.key == "" && f.value == "" }

// turn is the row's place in the writer's order: a stale row 0, a key of the project 1, since it can name the stand or area of
// the rest, 2.
func (f fact) turn() int {
	switch {
	case f.ends():
		return 0
	case f.key != "" && f.scope == knowledge.ScopeProject:
		return 1
	}
	return 2
}

// factOf reads row m of a list of any form; the gates checked its shape, the writer refuses what they could not know.
func factOf(v any, place string, m int) fact {
	row := obj(v)
	f := fact{place: fmt.Sprintf("%s row %d", place, m), text: str(row["text"]), key: strings.TrimSpace(str(row["key"])), value: str(row["value"]), source: strings.TrimSpace(str(row["source"])), scope: knowledge.Tidy(str(row["scope"])), stale: strings.TrimSpace(str(row["stale"])), cause: str(row["why"])}
	if f.key == "" && f.value == "" && f.stale == "" { // a mixed row is written in its other form
		f.need, f.until = needOf(row), strings.TrimSpace(str(row["until"]))
	}
	if f.need != "" {
		f.source = "" // nobody answered it, so it claims no answer (owners); writeFact sets the request
	} else if f.until != "" && strings.TrimSpace(f.text) != "" {
		f.text += " Until then: " + f.until
	}
	return f
}

// needOf is a row's kind of need: what it says, else other for a fact row of no source that says what is done until it is known.
func needOf(row map[string]any) string {
	need := strings.TrimSpace(str(row["need"]))
	if need == "" && strings.TrimSpace(str(row["until"])) != "" && strings.TrimSpace(str(row["source"])) == "" && row["key"] == nil && row["value"] == nil && row["stale"] == nil {
		return "other"
	}
	return need
}

// save is the runner's savers after the last gate: what outlives the request is written by code from the stages'
// files, not left to the agent (W-574LOQ duty 7 and 8). The knowledge rows come from the lists in order: plan.json `learned`, work.json `learned` when the
// route ran T2, the checkers' ```learned blocks, save.json `knowledge` when it ran T4; owners gives each row to one list, so a row is written once
// (N1, W-659LOQ); the answer route's one list is plan.json's.
func (r *runner) save() error {
	if r.led[0].Story != nil {
		return r.saveStory()
	}
	forms, err := r.ran()
	if err != nil {
		return err
	}
	if _, onboarded := forms[pagescheck.OnboardForm]; onboarded {
		return r.saveOnboard() // N3: the onboarding route runs neither T2 nor T4
	}
	_, worked := forms[pagescheck.WorkForm]
	_, saved := forms[pagescheck.SaveForm]
	g, err := r.gather(forms)
	if err != nil {
		return err
	}
	if err = r.owners(g.facts, g.lists, g.last); err == nil {
		err = r.knowledge(g.facts)
	}
	if err != nil || !g.read {
		return err
	}
	if !saved && !worked {
		return r.closeAnswer()
	}
	return r.pathLine(g.steps)
}

// gathered is what save collects from the lists: the rows, the lists they came from, the index of the last list, the path steps, and
// whether save.json could be read after its gate.
type gathered struct {
	facts []fact
	lists []rows.FreeStage
	last  int
	steps []collect.Step
	read  bool
}

// add is one list: its rows carry its index and its stage.
func (g *gathered) add(more []fact, st rows.FreeStage) {
	for i := range more {
		more[i].st, more[i].list = st, len(g.lists)
	}
	g.facts, g.lists = append(g.facts, more...), append(g.lists, st)
}

// gather reads the lists in order: the planner's, work.json's when the route ran T2, the checkers', save.json's when it ran T4; a
// helper so save stays under the cognitive bound.
func (r *runner) gather(forms map[string]rows.FreeStage) (g gathered, err error) {
	g.lists = []rows.FreeStage{r.table[0]} // the planner's list, the last one only on the answer route (N3): its rows are written before closeAnswer
	g.facts = r.planFacts(r.table[0])
	g.read = true
	work, worked := forms[pagescheck.WorkForm]
	if worked {
		var more []fact
		if more, g.steps, err = r.workFacts(); err != nil {
			return g, err
		}
		g.add(more, work)
		g.last = len(g.lists) - 1
	}
	if check, checked := forms[pagescheck.CheckForm]; checked {
		for k := range r.plan.Checks {
			g.add(r.checkFacts(k), check)
		}
	}
	if save, saved := forms[pagescheck.SaveForm]; saved {
		var more []fact
		var has bool
		if more, g.steps, g.read, has, err = r.saveFile(); err != nil {
			return g, err
		}
		g.add(more, save)
		if has || !worked {
			g.last = len(g.lists) - 1 // save.json whose `knowledge` is a list (null reads as absent, Lead F5b) is the last list; else work.json's rows stay the last
		}
	}
	return g, nil
}

// planFacts are plan.json `learned`, the first list (index 0); st is the planner's row.
func (r *runner) planFacts(st rows.FreeStage) (facts []fact) {
	for i, l := range r.plan.Learned {
		facts = append(facts, factOf(l, "plan.json `learned`", i+1))
	}
	for i := range facts {
		facts[i].st = st
	}
	return facts
}

// checkFacts are the rows of checker k's ```learned block, one list per checker file in group order. A file that cannot be read or a
// block that is no list gives none: T3 judged what it could, and each row is judged alone by the writer (N3).
func (r *runner) checkFacts(k int) (facts []fact) {
	b, problem := checkFile(r.s.Project, r.rec.Dir, k)
	if v, _ := journal.NamedBlock(b, "learned"); problem == "" && v != nil {
		for i, l := range list(v) {
			facts = append(facts, factOf(l, fmt.Sprintf("checks/%d.md ```learned", k+1), i+1))
		}
	}
	return facts
}

// saveOnboard is the onboarding's saver: its knowledge rows through the one writer, then the marker, then the
// path line. A file that cannot be read after its gate, or a marker that cannot be written, is a note and leaves the request open.
func (r *runner) saveOnboard() error {
	doc, problem := readObject(r.s.Project, r.rec.Dir, "onboard.json")
	if problem != "" {
		return r.note("onboard", "onboard.json cannot be read after its gate, so nothing of it was saved: "+problem)
	}
	if err := r.knowledge(closingFacts(doc, "onboard.json")); err != nil {
		return err
	}
	if err := knowledge.MarkOnboarded(r.s, r.rec.ID); err != nil {
		return r.note("onboard", "the onboarding marker was not written: "+err.Error())
	}
	return r.pathLine(r.planSteps())
}

// saveStory is a story's saver, from save.json alone: its knowledge rows, then the path line over the craft pages of the
// stages led. A file that cannot be read leaves the request open, its note written by saveFile.
func (r *runner) saveStory() error {
	facts, steps, read, _, err := r.saveFile()
	if err != nil || !read {
		return err
	}
	if err = r.knowledge(facts); err != nil {
		return err
	}
	var handed []string
	for _, st := range r.led {
		handed = append(handed, st.Story.Craft...)
	}
	return r.pathOf(steps, handed)
}

// saveFile is save.json's knowledge rows and path steps; read is false when it cannot be read after its gate (its note
// written, the request left open as before), so only work.json's rows are written.
func (r *runner) saveFile() (facts []fact, steps []collect.Step, read, has bool, err error) {
	doc, problem := readObject(r.s.Project, r.rec.Dir, "save.json")
	if problem != "" {
		return nil, nil, false, false, r.note("save", "save.json cannot be read after its gate, so nothing of it was saved: "+problem)
	}
	_, has = doc["knowledge"].([]any) // a null `knowledge` is no list: work.json stays the last list (Lead, review t-10651LOQ F5b)
	return closingFacts(doc, "save.json"), saveSteps(doc), true, has, nil
}

// owners gives each row of a list the one list that writes it, lists told apart by index, never by stage (N1 item 2: the checker
// files are several lists of one stage; review t-10664LOQ finding 1) (N1; W-659LOQ's duplicates: one answer's rows came from two lists, 8 rows
// where 6 were written). An answer row of this request is owned by the first list of the stage that asked it holding a row citing it, else
// the first list holding one; every other row, by the last list, which keeps what lasts. A last-list row it does not own is refused naming
// the owner; an earlier list's unowned row is a candidate, and no row. A stale row of their answer of this request is no answer row:
// it claims no answer and is written from whichever list holds it, so it never cancels the new row (review t-10794IMT finding 1).
func (r *runner) owners(facts []fact, lists []rows.FreeStage, last int) error {
	mine := make([]int, len(facts)) // the question number of this request's answer a row cites, else 0
	cites := false
	for i, f := range facts {
		if task, n, ok := knowledge.Cited(f.source); ok && task == r.rec.ID {
			mine[i], cites = n, true
		}
	}
	owner := map[int]int{}
	if cites { // no row of this request's answers: the questions are not read, so an unreadable one cannot stop a route that has none
		var err error
		if owner, err = r.answerOwners(facts, mine); err != nil {
			return err
		}
	}
	for i, f := range facts {
		own := last
		if mine[i] > 0 {
			own = owner[mine[i]]
		}
		switch {
		case f.list == own || f.ends() && mine[i] > 0:
		case f.list != last:
			facts[i].silent = true
		default:
			facts[i].why = fmt.Sprintf("answer %d already has its rows from %s; they are kept as that stage wrote them", mine[i], lists[owner[mine[i]]].Label)
		}
	}
	return nil
}

// answerOwners reads the questions and makes the two passes of owners: the stage that asked an answer first, then any list holding a row
// that cites it. A helper so owners stays within the nesting bound (review t-10657LOQ R3).
func (r *runner) answerOwners(facts []fact, mine []int) (map[int]int, error) {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	qs, err := questionsOf(r.s, r.rec, rs)
	if err != nil {
		return nil, err
	}
	asked := map[int]string{}
	for _, q := range qs {
		asked[q.N] = q.Stage
	}
	owner := map[int]int{}
	for _, byAsker := range []bool{true, false} {
		for i, f := range facts {
			if _, got := owner[mine[i]]; mine[i] > 0 && !f.ends() && !got && (!byAsker || f.st.ID == asked[mine[i]]) {
				owner[mine[i]] = f.list
			}
		}
	}
	return owner, nil
}

// closingFacts are the knowledge rows of a closing file (save.json or onboard.json), named by its file.
func closingFacts(doc map[string]any, file string) (facts []fact) {
	for i, k := range list(doc["knowledge"]) {
		facts = append(facts, factOf(k, file+" `knowledge`", i+1))
	}
	return facts
}

// planSteps are the plan's own actions as path steps, for the routes with no save.json (work, onboarding).
func (r *runner) planSteps() (steps []collect.Step) {
	for _, a := range r.plan.Actions {
		steps = append(steps, collect.Step{Action: a.ID, Read: a.Pages})
	}
	return steps
}

// workFacts are the work route's path and work.json's learned rows; a helper so save stays under the function bound
// (t-10393LOQ).
func (r *runner) workFacts() (facts []fact, steps []collect.Step, err error) {
	steps = r.planSteps() // the work route has no save.json: its path is the plan's own actions (A 5 item 8)
	doc, problem := readObject(r.s.Project, r.rec.Dir, "work.json")
	if problem != "" {
		if err = r.note("save", "work.json cannot be read after its gate, so its learned rows were not saved: "+problem); err != nil {
			return nil, nil, err
		}
	}
	for i, l := range list(doc["learned"]) {
		facts = append(facts, factOf(l, "work.json `learned`", i+1))
	}
	return facts, steps, nil
}

// story is the ticket of the request's `start` row, which the journal calls the story.
func (r *runner) story() string {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return "" // an unreadable rows file names no story, as it did before (t-10393LOQ)
	}
	return storyOf(rs)
}

// storyOf is the one reader of the story from rows already read (the runner's, and the ending's).
func storyOf(rs []Row) string {
	if i := lastKind(rs, "start"); i >= 0 {
		return str(rs[i]["ticket"])
	}
	return ""
}

// closeEnded closes the journal's request at an ending that no saver reached (a stop; A50 K1): a
// path_end with no file, as closeAnswer writes it, so the requests listing no longer reads the request `open`. It errs toward ended;
// the id PathEnd returns, never a separate Ended read, says whether this call wrote it. A journal that refuses is a note, never a block.
func closeEnded(s local.Store, rec Record, rs []Row) []Row {
	id, err := journal.PathEnd(s, storyOf(rs), "", rec.ID)
	switch {
	case err != nil:
		return []Row{noteRow(s, "path", pathEndFailed(err))}
	case id != "":
		dashboard.EndBuild(s)
		return []Row{noteRow(s, "path", "the request ended before its savers: no path line was written")}
	}
	return nil
}

// closeAnswer closes the answer route's request under its own id: it writes no path line (declared empty, A 5 item 8)
// but a path_end with no file, so the requests listing no longer reads it `open` (P-NS2, F6). A rerun after a cut step
// finds the request ended and writes nothing: journal.PathEnd writes no second end. The other routes close it when their
// path line is written; a request whose save fails before that (a collect refusal, an unreadable save.json, a knowledge
// error) stays open, with its save_note. A path line with no steps closes nothing and notes nothing (F13).
func (r *runner) closeAnswer() error {
	id, err := journal.PathEnd(r.s, r.story(), "", r.rec.ID)
	if err != nil {
		return r.note("path", pathEndFailed(err))
	}
	if id != "" {
		dashboard.EndBuild(r.s)
	}
	return nil
}

// saveSteps are save.json's path rows with their raw action, pages and gap word; "none" is the form's own word for no gap.
func saveSteps(doc map[string]any) (steps []collect.Step) {
	for _, e := range list(doc["path"]) {
		row := obj(e)
		step := collect.Step{Action: str(row["action"])}
		step.Read, _ = strs(row["pages"])
		if gap := str(row["gap"]); !strings.EqualFold(strings.TrimSpace(gap), "none") {
			step.Gap = gap
		}
		steps = append(steps, step)
	}
	return steps
}

// knowledge writes the closing file's rows through the knowledge tool, by: session: stale rows first, so one that names a key ends
// the old value and not the new one of the same file; then key rows, each through `Set`, so a stand named in the
// same file is known to the rows scoped to it; then fact rows through `Add`. The source is the row's own
// (a place or their answer), never one the saver makes up. A refused row is a `knowledge_not_written` row with its reason and
// index, never its text.
func (r *runner) knowledge(facts []fact) error {
	if len(facts) == 0 {
		return nil
	}
	for turn := range 3 {
		for i, f := range facts {
			if f.turn() != turn || f.silent {
				continue
			}
			liveText, err := knowledge.Texts(r.s) // read for each row: a text ended is live no more, one written is
			if err != nil {
				return r.reject(-1, "the knowledge store cannot be read: "+err.Error(), "")
			}
			if err = r.knowledgeRow(i, f, liveText); err != nil {
				return err
			}
		}
	}
	return nil
}

// knowledgeRow refuses fact i with its own reason, or writes it; a helper so knowledge stays under the cognitive bound.
func (r *runner) knowledgeRow(i int, f fact, liveText []string) error {
	if f.why != "" {
		return r.reject(i, f.why, f.place)
	}
	return r.writeFact(i, f, liveText)
}

// writeFact writes fact i, or its `knowledge_not_written` row. A row stored from their answer carries the answer and the
// row's line for the last print (N4 item 8); one that ended a row of their answer carries that row's line too.
func (r *runner) writeFact(i int, f fact, liveText []string) error {
	if f.need != "" {
		f.source = "request " + r.rec.ID
	}
	if reason := r.factReason(f, liveText); reason != "" {
		return r.reject(i, reason, f.place)
	}
	ended, hers, same := r.ending(f)
	if same { // a value they confirm stays; writing it again would read as ending theirs
		return r.reject(i, "the same value is a live row from the person's answer", f.place)
	}
	row, id, err := r.put(f)
	if err != nil {
		return r.reject(i, "the knowledge store refused it: "+err.Error(), f.place)
	}
	row["id"] = id
	if hers || f.ends() { // what the last print names: a row of theirs written over, and any row ended
		row["ended"], row["hers"] = ended, hers
	}
	if !f.ends() && strings.HasPrefix(f.source, "answer:") {
		row["answer"] = f.source
		if row["line"], err = knowledge.Line(r.s, id); err != nil {
			return err
		}
	}
	return appendRow(r.s, r.rec, row)
}

// put writes f through the knowledge tool and returns its `stages.jsonl` row and the id it names.
func (r *runner) put(f fact) (row Row, id string, err error) {
	row = Row{"kind": "knowledge_written"}
	switch {
	case f.ends():
		row, id = Row{"kind": "knowledge_staled", "why": f.cause}, f.stale
		err = knowledge.Stale(r.s, f.stale, f.cause, f.source, "")
	case f.key != "":
		var keyed bool
		if id, keyed, err = knowledge.Set(r.s, f.key, f.value, f.source, f.scope); err == nil && !keyed {
			row["as_text"] = f.key // endNotes says the key was kept as text, no tool reading it (r4 F3)
		}
	default:
		id, err = knowledge.Add(r.s, knowledge.Entry{Text: f.text, Source: f.source, Scope: f.scope, Need: f.need, Until: f.until})
	}
	return row, id, err
}

// ending is what writing f would end: the line of that row ("" when f ends none), whether it cites their answer, and whether f holds
// its very value. The row is a stale row's target, else a key row's slot; a mixed row (a checker's block passes no shape check) is
// written in its other form, so its `stale` is no target.
func (r *runner) ending(f fact) (line string, hers, same bool) {
	var old knowledge.Entry
	switch {
	case f.ends():
		old, line = knowledge.Ending(r.s, f.stale, "", "")
	case f.key != "":
		old, line = knowledge.Ending(r.s, "", f.key, f.scope)
	}
	_, _, hers = knowledge.Cited(old.Source)
	return line, hers, hers && old.Text == f.value
}

// factReason is why a row is not written ("" when it may be): empty, a secret, a duplicate of a live row. Size, their answer
// and the scope's membership are the knowledge tool's refusal (one home).
func (r *runner) factReason(f fact, liveText []string) string {
	text := cmp.Or(f.text, f.value)
	if f.ends() {
		text = f.cause
	}
	switch {
	case strings.TrimSpace(text) == "":
		return "no text"
	case f.source == "":
		return "no source"
	case r.s.Check(text) != nil || r.s.Check(f.key) != nil || r.s.Check(f.source) != nil || r.s.Check(f.scope) != nil || r.s.Check(f.stale) != nil || r.s.Check(f.need) != nil || r.s.Check(f.until) != nil:
		return "a secret or text that is not valid"
	case !f.ends() && knowledge.Holds(r.s, liveText, f.live(), f.scope):
		return "the same text is a live row of the knowledge store"
	}
	return ""
}

// reject writes a `knowledge_not_written` row: its reason and index, and the place of a row that came from a list (never its text).
func (r *runner) reject(row int, reason, place string) error {
	out := Row{"kind": "knowledge_not_written", "reason": r.s.RedactText(reason), "row": row}
	if place != "" {
		out["place"] = place
	}
	return appendRow(r.s, r.rec, out)
}

// pathLine is pathOf for a request with a plan: the pages code handed are the plan's (executor_pages, group pages).
func (r *runner) pathLine(raw []collect.Step) error {
	handed := slices.Clone(r.plan.ExecutorPages)
	for _, c := range r.plan.Checks {
		handed = append(handed, c.Pages...)
	}
	return r.pathOf(raw, handed)
}

// pathOf writes the request's one path line, from the raw steps of either road. Only an index action id
// leaves as itself: any other text (task words, an address, a secret) becomes the fixed "other: not in the index"
// (W-593LOQ). A page is read only when code handed it (`handed`), whatever a step claims (F9).
// Under a real session a rerun of a cut step finds the request ended and writes no second line or end (S4); a printed
// session has no row naming the request, so a rerun there writes a second line (droppable, re-review 2 gap (a)).
// An unreadable journal is not skipped here, so PathEnd's note below names it.
func (r *runner) pathOf(raw []collect.Step, handed []string) error {
	if done, err := journal.Ended(r.s, r.rec.ID); err == nil && done {
		return r.endedFirst()
	}
	ix, err := pagescheck.ReadIndex(r.s.Package)
	if err != nil {
		return r.note("path", "the craft index cannot be read")
	}
	steps := pathSteps(raw, ix, handed)
	if len(steps) == 0 {
		return nil
	}
	story := r.story()
	file, err := collect.Path(r.s, story, steps)
	if err != nil {
		return r.note("path", "collect refused the line: "+err.Error())
	}
	// The saver closes the request with path_end: the only writer of this line (F6).
	id, err := journal.PathEnd(r.s, story, file, r.rec.ID)
	if err != nil {
		return r.note("path", pathEndFailed(err))
	}
	if id != "" {
		dashboard.EndBuild(r.s)
	}
	return nil
}

// endedFirst is the skip of pathLine when the journal holds the end. No line is written here. The note is written only when the
// journal's end carries no path file (a stop, or closeAnswer's end, between a runner's read and write) and the rows hold no ending:
// the window "journal ended, rows not", which errs toward ended (R2). A saver's own file-bearing end (the S4 rerun) writes
// no note (R2').
func (r *runner) endedFirst() error {
	if filed, err := journal.EndedWithFile(r.s, r.rec.ID); err == nil && filed {
		return nil // the saver's own end: a rerun after its line was written (S4), nothing was lost (R2', F1)
	}
	if rs, err := readRows(r.s, r.rec); err == nil && lastKind(rs, "stopped", "done") < 0 {
		return r.note("path", "the journal already ended the request: no path line was written by this run")
	}
	return nil
}

// pathSteps are the raw steps as the path line takes them (pathLine's rule above), then the handed pages no step named as
// one step more; a helper so pathLine stays under the function bound (t-10393LOQ).
func pathSteps(raw []collect.Step, ix pagescheck.Index, handed []string) []collect.Step {
	named := map[string]bool{}
	var steps []collect.Step
	for _, st := range raw {
		step := collect.Step{Action: "other: not in the index", Read: []string{}, Gap: st.Gap}
		if slices.ContainsFunc(ix.Actions, func(a pagescheck.Action) bool { return a.ID == st.Action }) {
			step.Action = st.Action
		}
		for _, pg := range st.Read {
			if slices.Contains(handed, pg) && !slices.Contains(step.Read, pg) {
				step.Read = append(step.Read, pg)
				named[pg] = true
			}
		}
		steps = append(steps, step)
	}
	rest := []string{}
	for _, pg := range handed {
		if !named[pg] && !slices.Contains(rest, pg) {
			rest = append(rest, pg)
		}
	}
	if len(rest) > 0 {
		steps = append(steps, collect.Step{Action: "other: across the request", Read: rest})
	}
	return steps
}

// doubt keeps the planner's unsure route for the builders through collect's writer, which masks and redacts
// again (E9).
func (r *runner) doubt() error {
	d := r.plan.Doubt
	if d == nil {
		return nil
	}
	if _, err := collect.Doubt(r.s, strings.Join(d.Between, " / "), d.Why, d.RequestMasked); err != nil {
		return r.note("doubt", "collect refused the entry: "+err.Error())
	}
	return nil
}

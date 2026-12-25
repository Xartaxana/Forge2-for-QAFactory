// card: L-467LOQ (node N4a)

// Package free runs a free request: its record, the briefs of its stages for the agent that leads it, and their gates.
package free

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/opened"
	"factory/tools/paths"
	storyrecord "factory/tools/record"
	"factory/tools/rows"
)

// Usage is the table of subcommands; a verb outside it is refused with this text.
const Usage = "free start --request-file <file> [--ticket <n>] [--new] [--flow <route word>] | free start --onboard [--request-file <file>] [--new] | free status [--task <id>] | free resume --task <id> --choice <retry|without|go_on|stop> [--file <their words file, with retry or go_on>] | free next --task <id> | free said --task <id> --question <n> (--file <file> | --option <allow|deny|keep|undo>) | free said --task <id> --asked <file with the question's words> (--file <file> | --option <the chosen word>) (a request that has ended) | free said --task <id> --checker <n> --page <p> --file <file> | free ask --task <id> --blocks <what rests on it> --file <question file> [--ban write --glob <test files below the project root>] [--bug] | free ceiling --set <name>=<n|default> [--task <id>]"

// subcommands is the one table: the verb, its flags (name -> takes a value; false is a bare flag), and its action.
var subcommands = map[string]struct {
	flags map[string]bool
	need  []string
	run   func(local.Store, map[string]string, io.Writer) error
}{
	"start":   {map[string]bool{"request-file": true, "ticket": true, "onboard": false, "new": false, "flow": true}, nil, start},
	"status":  {map[string]bool{"task": true}, nil, status},
	"resume":  {map[string]bool{"task": true, "choice": true, "file": true}, []string{"task", "choice"}, resume},
	"next":    {map[string]bool{"task": true}, []string{"task"}, next},
	"said":    {map[string]bool{"task": true, "checker": true, "page": true, "question": true, "option": true, "file": true, "asked": true}, []string{"task"}, said},
	"ask":     {map[string]bool{"task": true, "blocks": true, "file": true, "ban": true, "glob": true, "bug": false}, []string{"task", "blocks", "file"}, ask},
	"ceiling": {map[string]bool{"task": true, "set": true}, []string{"set"}, ceilingSet},
}

// goneError is the refusal of a verb version 1.0.0 shipped: one line naming the command to use now, exit 2 as any shape refusal.
type goneError string

func (e goneError) Error() string { return string(e) }
func (goneError) ExitCode() int   { return 2 }

const goneRunner goneError = "the factory no longer runs stages by itself; go on with the request: factory free next --task <id>"

var gone = map[string]error{"run": goneRunner, "wait": goneRunner}

// parse reads `<verb> --flag value ...`; unknown verbs and flags, repeats and missing values are shape refusals.
func parse(args []string) (verb string, got map[string]string, err error) {
	if len(args) == 0 {
		return "", nil, local.Usage("name a subcommand", Usage)
	}
	if err := gone[args[0]]; err != nil {
		return "", nil, err
	}
	sub, ok := subcommands[args[0]]
	if !ok {
		return "", nil, local.Usage(fmt.Sprintf("%q is not a free subcommand", args[0]), Usage)
	}
	got, rest := local.Options(args[1:], sub.flags, false)
	if rest != nil {
		return "", nil, local.Usage(fmt.Sprintf("bad or missing value near %q", rest[0]), Usage)
	}
	for _, need := range sub.need {
		if got[need] == "" {
			return "", nil, local.Usage("a required flag is missing: --"+need, Usage)
		}
	}
	return args[0], got, nil
}

func CheckArgs(args []string) error { _, _, err := parse(args); return err }

func Run(s local.Store, args []string, out io.Writer) error {
	verb, got, err := parse(args)
	if err != nil {
		return err
	}
	return subcommands[verb].run(s, got, out)
}

// readRequestFile is the person's request: missing, empty and over the record read bound are refused.
func readRequestFile(path string) (string, error) {
	return readGivenFile(path, "request", "shorten it or put the long text in a file of the project and name it")
}

// readGivenFile is local.ReadText under the record read bound, its refusal named as this command's.
func readGivenFile(path, noun, shorten string) (string, error) {
	text, err := local.ReadText(path, maxRecord, noun, shorten)
	if err != nil {
		return "", fmt.Errorf("free: %w", err)
	}
	return text, nil
}

// start records the request and names the `next` door.
func start(s local.Store, a map[string]string, out io.Writer) error {
	text, version, err := startRequest(s, a)
	if err != nil {
		return err
	}
	if err = s.Check(text); err != nil {
		return fmt.Errorf("free: the request: %w", err)
	}
	entry, err := flowEntry(s, a)
	if err != nil {
		return err
	}
	mode, err := modeWord()
	if err != nil {
		return err
	}
	// L-459PGG: the session's ticket (FACTORY_STORY) names the request, as `context` did; an empty or differing marker refuses
	ticket, err := local.SessionTicket("--ticket", a["ticket"])
	if err != nil {
		return err
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	m := &maker{items: items}
	// N3: one lock from the guard through the start row, so two starts never both see a stand free
	as := opening{mode: mode, ticket: ticket, version: version, anyway: a["new"] != "", flow: a["flow"], entry: entry}
	return s.Locked("free-start", func() error { return startLocked(s, out, m, text, as) })
}

// flowEntry is the first stage of the flow `--flow` names, "" without it. The flow's words are the runs_on words of
// stages.yaml; a request that fits none is a free request.
func flowEntry(s local.Store, a map[string]string) (string, error) {
	flow := a["flow"]
	if flow == "" {
		return "", nil
	}
	routes, err := rows.Routes(s.Package)
	if err != nil {
		return "", err
	}
	if len(routes[flow]) == 0 {
		return "", local.Usage(fmt.Sprintf("--flow %q is no flow; the flows: %s; a request that fits none is started without --flow", flow, strings.Join(slices.Sorted(maps.Keys(routes)), ", ")), Usage)
	}
	return routes[flow][0].ID, nil
}

// opening is how a start was asked for: anyway is `--new`, the agent's word that the request is none of the open ones.
type opening struct {
	mode, ticket string
	version      int
	anyway       bool
	flow, entry  string // the flow of --flow and its first stage; both "" for a free request
}

// startLocked is start under the lock: while other requests are unfinished and `--new` was not said, it shows them and
// starts nothing (L-612IMT: a request begun in free words may be one of them); else the record, the front print, the way on
// and, when its term is due, the reminder. A held start spends none: the person may be going on with one of them.
func startLocked(s local.Store, out io.Writer, m *maker, text string, as opening) error {
	days, err := journal.RemindDays(s)
	if err != nil {
		return err
	}
	open, err := openOthers(s, m, time.Duration(days)*24*time.Hour)
	if err != nil {
		return err
	}
	if open.readable > 0 && !as.anyway {
		return sayHeld(out, m, open)
	}
	// nobody is there to be reminded in comparison and night
	remind := as.mode == "live" && days > 0 && !open.reminded && open.readable > 0
	if err = startRecord(s, out, m, text, as, remind); err != nil || !remind {
		return err
	}
	return sayReminder(out, m, open, days)
}

// startRecord makes the request and prints what a start says of it.
func startRecord(s local.Store, out io.Writer, m *maker, text string, as opening, remind bool) error {
	req, err := journal.Start(s, as.ticket)
	if err != nil {
		return err
	}
	rec, err := Open(s, Request{ID: req.ID, Text: text})
	if err != nil {
		return err
	}
	base, err := takeBaseline(s, rec)
	if err != nil {
		return err
	}
	row := Row{"kind": "start", "mode": as.mode, "ticket": req.Ticket}
	if err = makeRecord(s, rec, req.Ticket, as, row); err != nil { // before the start row: see there
		return err
	}
	if as.version > 0 { // the onboarding: the route and T1's route check read onboard; the cap counts only asks of the same onboard_version (W-652LOQ)
		row["onboard"], row["onboard_version"] = true, as.version
	}
	if remind { // the mark stands in the start row that said it: every start reads every row anyway, so no file is added
		row["reminded"] = true
	}
	if err = appendRow(s, rec, row); err != nil {
		return err
	}
	if err = sayFront(s, out, m, rec, req); err != nil {
		return err
	}
	if err = sayNoGit(out, m.items, base); err != nil {
		return err
	}
	return ledContinue(s, rec, out)
}

// makeRecord is a flow's record and the start row's `flow`; a free request has neither. It stands before the start row, so a
// record that cannot be made leaves no request listed as unfinished.
func makeRecord(s local.Store, rec Record, ticket string, as opening, row Row) error {
	if as.flow == "" {
		return nil
	}
	if err := storyrecord.Init(s, rec.ID, ticket, as.flow, as.entry); err != nil {
		return fmt.Errorf("free: the request is not started, its record could not be made: %w", err)
	}
	row["flow"] = as.flow
	return nil
}

// freeRow is the one reader of the free row's printed instructions, checked once for the two lines every print uses.
func freeRow(items []rows.Assignment) (rows.Assignment, error) {
	return linesRow(items, "free", rows.FreeLineUntrusted+1)
}

// sayFront prints what `start` says first: the free row's lines and text, and the ticket.
func sayFront(s local.Store, out io.Writer, m *maker, rec Record, req journal.Request) error {
	front, err := freeRow(m.items)
	if err != nil {
		return err
	}
	p := &printer{w: out}
	p.printf("%s\n", front.Lines[rows.FreeLineRefile])
	p.printf("%s\n", front.Text)
	p.printf("%s", m.part("part_ticket", "", map[string]string{"ticket": req.Ticket, "by": req.TicketBy, "id": req.ID, "rec": rec.Rel}))
	return cmp.Or(p.err, m.err)
}

// status prints one request, or with no --task every unfinished one; it writes nothing.
func status(s local.Store, a map[string]string, out io.Writer) error {
	if err := sayStopped(s, out); err != nil {
		return err
	}
	if a["task"] == "" {
		return listOpen(s, out)
	}
	rec, err := lookup(s, a["task"])
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err = view(s, rec, rs, out, err); err != nil {
		return err
	}
	if err = openedNote(s, out); err != nil {
		return err
	}
	return sayCeilings(s, rec, rs, out)
}

// goOn counts this chat's work for the request on the Cost page (L-615IMT). A journal that cannot take the line stops
// nothing: the work matters more than the count.
func goOn(s local.Store, id string) {
	if err := journal.GoOn(s, id); err != nil {
		fmt.Fprintln(os.Stderr, "free: this chat's spend is not counted on the Cost page:", err)
	}
}

// openedNote is what `free status` says of the opened places (N2): the store it cannot read or the lines it skipped (they open
// nothing), then her answers that hold on the branch read now, one line each, in their order.
func openedNote(s local.Store, out io.Writer) error {
	list, skipped, err := opened.Read(s)
	if err != nil {
		_, err = fmt.Fprintf(out, "%s is not read (%v); it allows no change\n", opened.File, err)
		return err
	}
	if skipped > 0 {
		if _, err := fmt.Fprintf(out, "%s: %d unreadable line(s) ignored; they allow no change\n", opened.File, skipped); err != nil {
			return err
		}
	}
	places := opened.Standing(list, opened.Branch(s.Project))
	if len(places) == 0 {
		return nil
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	said, err := testPlaces(items, places)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "files you answered about (where two cover one file, the later decides):\n%s\n", strings.Join(said, "\n"))
	return err
}

// ledContinue prints the agent's way on, after `start` and after a `resumed` row: part_led_continue.
func ledContinue(s local.Store, rec Record, out io.Writer) error {
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	m := &maker{items: items}
	if _, err = fmt.Fprint(out, m.part("part_led_continue", "", map[string]string{"task_id": rec.ID})); err != nil {
		return err
	}
	return m.err
}

// offeredAt are the choices the row the request stands at offers: a dead end's (deadChoices), a waiting request's `without` and `stop`
// (A 2: their answer goes through `said`, so `retry` is refused naming it).
func offeredAt(row Row, choice, id string) ([]string, error) {
	switch kindOf(row) {
	case "dead_end":
		return deadChoices(row), nil
	case "waiting":
	default: // none, running, resumed: only the stop is a way out of a request nobody has asked a question
		if choice != "stop" {
			return nil, fmt.Errorf("free: the request is not at a dead end or waiting for an answer; only --choice stop ends it now; see factory free status --task %s", id)
		}
		return []string{"stop"}, nil
	}
	if choice == "retry" {
		return nil, fmt.Errorf("free: a waiting request is answered, not retried: factory free said --task %s --question <n> --file %s", id, paths.ReplyFile)
	}
	return []string{"without", "stop"}, nil
}

// resume answers a dead end or a waiting request (Q10, B-1, 13.5; `waiting`: without | stop): the choice must be one the row
// offered. `stop` ends the request at any state that has not ended (L-492LOQ); `retry` and `without` append `resumed` in the one
// check-and-append, and `next` goes on. A request the 1.0.0 runner led takes `stop` alone.
func resume(s local.Store, a map[string]string, out io.Writer) error {
	rec, err := lookup(s, a["task"])
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	i, row := lastKind(rs, stateKinds...), stateRow(rs)
	if journal.StateClosed(kindOf(row)) {
		return refusal(row, rec.ID)
	}
	choice := a["choice"]
	if a["file"] != "" && choice != "retry" && choice != "go_on" {
		return fmt.Errorf("free: --file holds what they want done differently and goes with --choice retry or go_on, where the request's question offers it, not %q; without --file the choice is taken", choice)
	}
	if choice != "stop" {
		if err = refuseRunnerLed(s, rec, rs); err != nil {
			return err
		}
	}
	offered, err := offeredAt(row, choice, rec.ID)
	if err != nil {
		return err
	}
	if !slices.Contains(offered, choice) {
		return fmt.Errorf("free: --choice %q is not offered here; the offered ones are: %s", choice, strings.Join(offered, ", "))
	}
	if choice == "stop" && answerGiven(rs) {
		return closeList(s, rec, rs, a, out) // its `next` counts this chat
	}
	return answerAt(s, rec, i, row, choice, a["file"], out)
}

// closeList is `stop` at the list: the work is finished, so the request closes as done with everything saved, not as cut. The
// list is carried even with a reply recorded, or that reply would start an answer turn over their "stop".
func closeList(s local.Store, rec Record, rs []Row, a map[string]string, out io.Writer) error {
	i := lastKind(rs, stateKinds...)
	stage := str(rs[i]["stage"])
	qs, err := questionsOf(s, rec, rs)
	if err != nil {
		return err
	}
	if unreadByGate(s, rec, rs) { // no gate and no saver runs without it: the close is a plain end
		return answerAt(s, rec, i, rs[i], "stop", "", out)
	}
	before := unattendedFirst(true, "without", stage)
	for _, q := range qs {
		if q.Stage == stage && q.Changes == nil && q.Carried == "" && !consumed(rs, q.N) && !q.aside(rs) {
			before = append(before, carriedRow(rs, stage, q.N))
		}
	}
	if err = claim(s, rec, stillAt(i, rec.ID), Row{"choice": "without", "stage": stage}, before...); err != nil {
		return err
	}
	return next(s, a, out)
}

// unreadByGate: what the request's gate reads cannot be read, a story's record or a free request's plan.
func unreadByGate(s local.Store, rec Record, rs []Row) bool {
	if flowOf(rs) != "" {
		_, err := storyRecordOf(s, rec)
		return err != nil
	}
	_, problem := readPlan(s.Project, rec.Dir)
	return problem != ""
}

// unattendedFirst is the `unattended` row a `without` on a waiting request writes first (ruling 8: from here nobody is asked);
// it goes in the claim's own locked step, so a refused resume leaves none (F6).
func unattendedFirst(waiting bool, choice, stage string) []Row {
	if waiting && choice == "without" {
		return []Row{{"kind": "unattended", "stage": stage}}
	}
	return nil
}

// endRow is the row that ends the request: `stopped` for a stop, which at a state nobody answered (it ran) says so.
func endRow(row Row) Row {
	if kindOf(row) != "dead_end" && kindOf(row) != "waiting" {
		return Row{"why": "the person stopped it while it ran; the stage in flight is stopped and nothing after it is gated or written"}
	}
	return Row{"stage": str(row["stage"]), "why": "the person chose to stop"}
}

// answerAt carries out the choice the state row i offered: resume's second half, a helper so resume stays under the
// function bound (t-10393LOQ). The chat is counted only once the answer is taken, so a refused one writes nothing.
func answerAt(s local.Store, rec Record, i int, row Row, choice, file string, out io.Writer) error {
	stage, again := str(row["stage"]), stillAt(i, rec.ID)
	if choice == "stop" {
		return endRequest(s, rec, row, again, out)
	}
	before := unattendedFirst(kindOf(row) == "waiting", choice, stage)
	resumed := Row{"choice": choice, "stage": stage}
	if k, grouped := row["group"]; grouped && choice == "retry" { // whose words these are (withWords)
		resumed["group"] = k
	}
	if file != "" { // their own words go into the briefs written from here on (withWords)
		words, err := readReply(file)
		if err != nil {
			return err
		}
		resumed["words"] = knowledge.Redacted(s, strings.TrimSpace(words))
	}
	fits := func(rs []Row) error { return cmp.Or(again(rs), wordsFit(rs, resumed)) }
	if err := claim(s, rec, fits, resumed, before...); err != nil {
		return err
	}
	goOn(s, rec.ID)
	return ledContinue(s, rec, out)
}

// wordsFit refuses words that would take more than half of the room left in the record (L-643XKW): a longer record is read by
// no command, `stop` included. A row with no words is never refused.
func wordsFit(rs []Row, row Row) error {
	if str(row["words"]) == "" {
		return nil
	}
	held, err1 := json.Marshal(rs)
	line, err2 := json.Marshal(row)
	if err := cmp.Or(err1, err2); err != nil {
		return err
	}
	if len(held)+2*len(line) > maxRecord {
		return fmt.Errorf("free: these words would take %d bytes, more than half of what is left of the %d the request's record holds, and the rest is kept for the steps to come; put the long text in a file of the project, name that file in the words file and say the substance there in fewer words, or take the choice without --file", len(line), maxRecord)
	}
	return nil
}

// endRequest is answerAt's ending, a stop; a helper so answerAt stays under the cognitive
// bound (CI go-cognitive, Q7 ending closure).
func endRequest(s local.Store, rec Record, row Row, again func([]Row) error, out io.Writer) error {
	// a stop: the request ends here, record paths and debts printed
	end := endRow(row)
	// the one check-and-append: a retry answered at the same instant wrote its `resumed` row, and this ending then refuses (finding 2)
	ending := func(rows []Row) ([]Row, error) {
		if err := again(rows); err != nil {
			return nil, err
		}
		goOn(s, rec.ID)                      // before closeEnded ends the request in the journal, which then takes no mark
		return closeEnded(s, rec, rows), nil // its note is a row of this claim (Q7)
	}
	if err := claimRows(s, rec, "stopped", ending, end); err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	return view(s, rec, rs, out, err)
}

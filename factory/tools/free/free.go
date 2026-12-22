// card: L-467LOQ (node N4a)

// Package free runs a free request: its record, its stages in a background runner, and their gates.
package free

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"factory/tools/dashboard"
	hostadapter "factory/tools/host_adapter"
	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/opened"
	"factory/tools/record"
	"factory/tools/rows"
)

// Usage is the table of subcommands; a verb outside it is refused with this text.
const Usage = "free start --request-file <file> [--ticket <n>] [--mode <mode>] | free start --onboard [--request-file <file>] [--mode <mode>] | free wait --task <id> --cap <1..3600> [--seen <n>] | free status --task <id> | free run --task <id> | free resume --task <id> --choice <retry|without|stop> | free next --task <id> | free said --task <id> --question <n> [--option <allow|keep_closed|keep|undo>] | free said --task <id> --checker <n> --page <p> (the person's words, or the checker's reply, on stdin) | free ask --task <id> --blocks <what rests on it> --file <question file> [--ban write --glob <test files below the project root>]"

// subcommands is the one table: the verb, its flags (name -> takes a value; false is a bare flag), and its action.
var subcommands = map[string]struct {
	flags map[string]bool
	need  []string
	run   func(local.Store, map[string]string, io.Writer) error
}{
	"start":  {map[string]bool{"request-file": true, "ticket": true, "mode": true, "onboard": false}, nil, start},
	"run":    {map[string]bool{"task": true, "claim": true}, []string{"task"}, run},
	"wait":   {map[string]bool{"task": true, "cap": true, "seen": true}, []string{"task", "cap"}, wait},
	"status": {map[string]bool{"task": true}, []string{"task"}, status},
	"resume": {map[string]bool{"task": true, "choice": true}, []string{"task", "choice"}, resume},
	"next":   {map[string]bool{"task": true}, []string{"task"}, next},
	"said":   {map[string]bool{"task": true, "checker": true, "page": true, "question": true, "option": true}, []string{"task"}, said},
	"ask":    {map[string]bool{"task": true, "blocks": true, "file": true, "ban": true, "glob": true}, []string{"task", "blocks", "file"}, ask},
}

// parse reads `<verb> --flag value ...`; unknown verbs and flags, repeats and missing values are shape refusals.
func parse(args []string) (verb string, got map[string]string, err error) {
	if len(args) == 0 {
		return "", nil, local.Usage("name a subcommand", Usage)
	}
	sub, ok := subcommands[args[0]]
	if !ok {
		return "", nil, local.Usage(fmt.Sprintf("%q is not a free subcommand", args[0]), Usage)
	}
	got = map[string]string{}
	for i := 1; i < len(args); {
		width := flagAt(sub.flags, args[i:], got)
		if width == 0 {
			return "", nil, local.Usage(fmt.Sprintf("bad or missing value near %q", args[i]), Usage)
		}
		i += width
	}
	for _, need := range sub.need {
		if got[need] == "" {
			return "", nil, local.Usage("a required flag is missing: --"+need, Usage)
		}
	}
	return args[0], got, nil
}

// flagAt reads the flag at the head of args into got and says how many words it took: 2 with its value, 1 a bare flag (false in
// the table), 0 when it is unknown, repeated or has no value.
func flagAt(flags map[string]bool, args []string, got map[string]string) int {
	name, _ := strings.CutPrefix(args[0], "--")
	takes, known := flags[name]
	switch {
	case !strings.HasPrefix(args[0], "--") || !known || got[name] != "":
		return 0
	case !takes:
		got[name] = "true"
		return 1
	case len(args) < 2 || args[1] == "":
		return 0
	}
	got[name] = args[1]
	return 2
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
func readRequestFile(path string) (text string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("free: the request file %s cannot be read: %v", path, err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	b, err := io.ReadAll(io.LimitReader(f, maxRecord+1))
	switch {
	case err != nil:
		return "", err
	case len(b) > maxRecord:
		return "", fmt.Errorf("free: the request file is over %d bytes; shorten it or put the long text in a file of the project and name it", maxRecord)
	case strings.TrimSpace(string(b)) == "":
		return "", errors.New("free: the request file is empty; write the request in it")
	}
	return string(b), nil
}

// start records the request and, where launch is confirmed, claims it and spawns the runner, returning at once;
// otherwise it writes road `led` (the host has subagents) or `solo` (it has none, or none is confirmed: said plainly) and names the `next` door.
func start(s local.Store, a map[string]string, out io.Writer) error {
	text, version, err := startRequest(s, a)
	if err != nil {
		return err
	}
	if err = s.Check(text); err != nil {
		return fmt.Errorf("free: the request: %w", err)
	}
	mode, err := record.ModeWord(s, a["mode"])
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
	// N3: one lock from the guard through the road row or claim, so two starts never both see a stand free
	return s.Locked("free-start", func() error { return startLocked(s, out, m, text, mode, ticket, version) })
}

// startLocked is start under the lock: the guard on other requests, then the record, the front print and the road; a helper so
// start stays under the function bound (t-10393LOQ).
func startLocked(s local.Store, out io.Writer, m *maker, text, mode, ticket string, version int) error {
	others, err := openOthers(s, m)
	if err != nil {
		return err
	}
	req, err := journal.Start(s, ticket)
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
	row := Row{"kind": "start", "mode": mode, "ticket": req.Ticket}
	if version > 0 { // the onboarding: the runner's route and T1's route check read onboard; the cap counts only asks of the same onboard_version (W-652LOQ)
		row["onboard"], row["onboard_version"] = true, version
	}
	if err = appendRow(s, rec, row, ""); err != nil {
		return err
	}
	if err = sayFront(s, out, m, rec, req); err != nil {
		return err
	}
	if _, err = io.WriteString(out, others); err != nil {
		return err
	}
	if err = sayNoGit(out, m.items, base); err != nil {
		return err
	}
	// here, after every refusal above, so a refused start makes no test launch
	confirmed, reason, err := confirmedOrTried(s, out, m)
	if err != nil {
		return err
	}
	if !confirmed {
		return agentStart(s, out, m, rec, reason)
	}
	return launched(s, out, m, rec)
}

// confirmedOrTried is the road's decision; a test launch repeated now is said in the free row's one line (W-695IMT).
func confirmedOrTried(s local.Store, out io.Writer, m *maker) (bool, string, error) {
	ok, tried, why := hostadapter.ConfirmedOrTried(s)
	if !tried {
		return ok, why, nil
	}
	front, err := freeRow(m.items)
	if err != nil {
		return false, why, err
	}
	line, slots := front.Lines[rows.FreeLineTrialOK], map[string]string{}
	if !ok {
		line, slots["why"] = front.Lines[rows.FreeLineTrialFailed], why
	}
	text, err := rows.RenderBrief(line, slots)
	if err == nil {
		_, err = fmt.Fprintln(out, text)
	}
	return ok, why, err
}

// agentStart is start on a host with no confirmed launch: the road row `led` or `solo`, then the agent's way on; a helper
// so start stays under the function bound (t-10393LOQ); reason is Confirmed's, so a person reading the road row finds the door.
func agentStart(s local.Store, out io.Writer, m *maker, rec Record, reason string) error {
	road, word := agentRoad(s) // W-619LOQ: on `solo` the one agent does each brief itself, told plainly
	why := reason
	if road == "solo" {
		why = map[bool]string{true: "no", false: "unknown"}[word == "no"]
	}
	if err := appendRow(s, rec, Row{"kind": "road", "road": road, "why": why}, ""); err != nil {
		return err
	}
	p := &printer{w: out}
	if road == "solo" {
		p.printf("%s", m.part("part_solo", "", map[string]string{"why": m.part("part_solo_"+why, "", nil)}))
	}
	p.printf("%s", m.part("part_led_continue", "", map[string]string{"task_id": rec.ID}))
	return cmp.Or(p.err, m.err)
}

// freeRow is the one reader of the free row's printed instructions, checked once for every line a print uses.
func freeRow(items []rows.Assignment) (rows.Assignment, error) {
	return linesRow(items, "free", rows.FreeLineTrialFailed+1)
}

// sayFront prints what `start` says before it knows the road: the free row's lines and
// text, the ticket, and the grant ask while no answer stands (C-10); a profile that cannot be read is said, not skipped.
func sayFront(s local.Store, out io.Writer, m *maker, rec Record, req journal.Request) error {
	front, err := freeRow(m.items)
	if err != nil {
		return err
	}
	p := &printer{w: out}
	p.printf("%s\n", front.Lines[rows.FreeLineNoFlow])
	p.printf("%s\n", front.Lines[rows.FreeLineRefile])
	p.printf("%s\n", front.Text)
	p.printf("%s", m.part("part_ticket", "", map[string]string{"ticket": req.Ticket, "by": req.TicketBy, "id": req.ID, "rec": rec.Rel}))
	if ask, err := hostadapter.GrantAsk(s); err != nil {
		p.printf("%s", m.part("part_host_profile", "", map[string]string{"error": s.RedactText(err.Error())}))
	} else {
		p.printf("%s", ask)
	}
	return cmp.Or(p.err, m.err)
}

// launched is the road `launched`: its row, the claim, then the one spawn. The claim is written before the
// spawn, so a runner always finds its own row.
func launched(s local.Store, out io.Writer, m *maker, rec Record) error {
	if err := appendRow(s, rec, Row{"kind": "road", "road": "launched", "why": "launch confirmed"}, ""); err != nil {
		return err
	}
	id, err := claim(s, rec, "running", func(rs []Row) error {
		if lastKind(rs, stateKinds...) >= 0 {
			return errors.New("free: the request already has a state; it is not started again")
		}
		return nil
	}, Row{})
	if err != nil {
		return err
	}
	if err = spawn(s, rec, id); err != nil {
		return err
	}
	if _, err = fmt.Fprint(out, m.part("part_runner_started", "", map[string]string{"rec": rec.Rel})); err != nil {
		return err
	}
	return m.err
}

// spawn is the one spawn of the runner (start, and N4b's run and resume): this executable's `free run`, cwd the
// project root, output to <record>/runner.log, released at once. The spawned runner carries --claim.
func spawn(s local.Store, rec Record, claimID string) (err error) {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	log, err := dashboard.OpenLog(rec.Dir, "runner.log") // the folder was checked by the Store reads of Open and lookup
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, log.Close()) }()
	cmd := exec.Command(exe, "free", "run", "--task", rec.ID, "--claim", claimID)
	cmd.Dir, cmd.Stdout, cmd.Stderr = s.Project, log, log
	if err = cmd.Start(); err != nil {
		return fmt.Errorf("free: the runner could not be started: %w", err)
	}
	return cmd.Process.Release()
}

// run is the spawned runner's entry (--claim), or a person's `run` (none): the one continue command (ruling 5).
// It claims only a stale `running` request on road `launched`; every other state is refused naming its own door.
func run(s local.Store, a map[string]string, out io.Writer) error {
	if a["claim"] != "" {
		return runStages(s, a["task"], a["claim"])
	}
	rec, err := lookup(s, a["task"])
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	can := func(rs []Row) error { return runnable(rs, rec.ID, time.Now(), s, rec) }
	if g, ok := hostadapter.Grant(s); ok && can(rs) == nil && g.FileSHA256 != str(rs[lastKind(rs, "running")]["grant_sha256"]) {
		if _, err = fmt.Fprintf(out, "the grant changed since the last run: tools %s\n", strings.Join(g.Tools, ", ")); err != nil {
			return err
		}
	}
	id, err := claim(s, rec, "running", can, Row{})
	if err != nil {
		return err
	}
	return launch(s, rec, id, out)
}

// launch is the one spawn after a claim, then the door that watches it.
func launch(s local.Store, rec Record, id string, out io.Writer) error {
	if err := spawn(s, rec, id); err != nil {
		return err
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	m := &maker{items: items}
	started := m.part("part_runner_started", "", map[string]string{"rec": rec.Rel})
	watch := watchDoor(m, rec.ID)
	if m.err != nil {
		return m.err
	}
	_, err = fmt.Fprint(out, started, watch)
	return err
}

// wait polls the rows, never writing (ruling 2), until an end, a door or the cap, then prints what status prints. A blocking
// question beyond --seen returns at once, also mid-stage (NQ branch (a)); `waiting` returns at once through view.
func wait(s local.Store, a map[string]string, out io.Writer) error {
	n, seen, err := waitArgs(a)
	if err != nil {
		return err
	}
	rec, err := lookup(s, a["task"])
	if err != nil {
		return err
	}
	for end := time.Now().Add(time.Duration(n) * time.Second); ; time.Sleep(pollEvery) {
		rs, err := readRows(s, rec)
		qs, qerr := questionsOf(s, rec, rs)
		if text := news(s, qs, seen, rec.ID); text != "" && err == nil && qerr == nil && !unattended(rs) {
			_, err = io.WriteString(out, text)
			return err
		}
		if word, door := where(rs, time.Now()); err != nil || qerr != nil || door != "" || word != "running" || !knownRoad(lastRoad(rs)) || !time.Now().Before(end) {
			return view(s, rec, rs, out, errors.Join(err, qerr))
		}
	}
}

// waitArgs are wait's --cap and --seen as numbers; a helper so wait stays under the function bound (t-10393LOQ).
func waitArgs(a map[string]string) (n, seen int, err error) {
	n, err = strconv.Atoi(a["cap"])
	seen, err2 := strconv.Atoi(cmp.Or(a["seen"], "0"))
	if err != nil || n < 1 || n > 3600 || err2 != nil || seen < 0 {
		return 0, 0, local.Usage("--cap is a number of seconds, 1 to 3600; --seen a question number", Usage)
	}
	return n, seen, nil
}

func status(s local.Store, a map[string]string, out io.Writer) error {
	rec, err := lookup(s, a["task"])
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err = view(s, rec, rs, out, err); err != nil {
		return err
	}
	return openedNote(s, out)
}

// openedNote is what `free status` says of the opened places (N2): the store it cannot read or the lines it skipped (they open
// nothing), then each place now open, one line each; the way to close one is the same question with her option keep_closed.
func openedNote(s local.Store, out io.Writer) error {
	list, skipped, err := opened.Read(s)
	if err != nil {
		_, err = fmt.Fprintf(out, "%s is not read (%v); it opens no place\n", opened.File, err)
		return err
	}
	if skipped > 0 {
		if _, err := fmt.Fprintf(out, "%s: %d unreadable line(s) ignored; they open no place\n", opened.File, skipped); err != nil {
			return err
		}
	}
	places := opened.Standing(list)
	if len(places) == 0 {
		return nil
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	row, err := banRow(items)
	if err != nil {
		return err
	}
	for _, r := range places {
		if _, err := fmt.Fprintf(out, "open place: %s on branch %s\n", r.Glob, branchWords(row, r.Branch)); err != nil {
			return err
		}
	}
	return nil
}

// ledContinue prints the agent's way on after a `resumed` row: part_led_continue.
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

// offeredAt are the choices the row the request stands at offers: a dead end's own, a waiting request's `without` and `stop`
// (A 2: their answer goes through `said`, so `retry` is refused naming it).
func offeredAt(row Row, choice, id string) ([]string, error) {
	switch kindOf(row) {
	case "dead_end":
		offered, _ := strs(row["choices"])
		return offered, nil
	case "waiting":
	default: // none, running, resumed: only the stop is a way out of a request nobody has asked a question
		if choice != "stop" {
			return nil, fmt.Errorf("free: the request is not at a dead end or waiting for an answer; only --choice stop ends it now; see factory free status --task %s", id)
		}
		return []string{"stop"}, nil
	}
	if choice == "retry" {
		return nil, fmt.Errorf("free: a waiting request is answered, not retried: factory free said --task %s --question <n>", id)
	}
	return []string{"without", "stop"}, nil
}

// resume answers a dead end or a waiting request (Q10, B-1, 13.5; `waiting`: without | stop): the choice must be one the row offered. `stop` ends the request at
// any state that has not ended (L-492LOQ: also while it runs); on road
// `launched` `retry` and `without` claim and spawn (`without` at the last stage's dead end runs the savers on their answers' rows); on `led` or `solo` they append
// `resumed` in the one check-and-append, and `next` goes on; on a road nobody leads `retry` and `without` are refused naming
// status, and `stop`, which reads no road, still ends the request (re-review R7: every state has a way out).
func resume(s local.Store, a map[string]string, out io.Writer) error {
	rec, err := lookup(s, a["task"])
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	i, row := lastKind(rs, stateKinds...), Row{}
	if i >= 0 {
		row = rs[i]
	}
	if word := kindOf(row); requestEnded(word) {
		return refusal(word, rec.ID)
	}
	choice := a["choice"]
	offered, err := offeredAt(row, choice, rec.ID)
	if err != nil {
		return err
	}
	if !slices.Contains(offered, choice) {
		return fmt.Errorf("free: --choice %q is not offered here; the offered ones are: %s", choice, strings.Join(offered, ", "))
	}
	return answerAt(s, rec, rs, i, row, choice, out)
}

// unattendedFirst is the `unattended` row a `without` on a waiting request writes first (ruling 8: from here nobody is asked);
// it goes in the claim's own locked step, so a refused resume leaves none (F6).
func unattendedFirst(waiting bool, choice, road, stage string) []Row {
	if waiting && choice == "without" && knownRoad(road) {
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
// function bound (t-10393LOQ).
func answerAt(s local.Store, rec Record, rs []Row, i int, row Row, choice string, out io.Writer) (err error) {
	stage, waiting := str(row["stage"]), kindOf(row) == "waiting"
	again := stillAt(i, rec.ID)
	fields, road := Row{"choice": choice, "stage": stage}, lastRoad(rs)
	before := unattendedFirst(waiting, choice, road, stage)
	switch {
	case road == "led" || road == "solo":
		if choice == "stop" {
			break
		}
		if _, err = claim(s, rec, "resumed", again, fields, before...); err != nil {
			return err
		}
		return ledContinue(s, rec, out)
	case road != "launched" && choice != "stop":
		return unknownRoad(road, rec.ID)
	case choice == "retry" || choice == "without":
		id, err := claim(s, rec, "running", again, fields, before...)
		if err != nil {
			return err
		}
		return launch(s, rec, id, out)
	}
	return endRequest(s, rec, row, again, out)
}

// endRequest is answerAt's ending, a stop; a helper so answerAt stays under the cognitive
// bound (CI go-cognitive, Q7 ending closure).
func endRequest(s local.Store, rec Record, row Row, again func([]Row) error, out io.Writer) error {
	// a stop: the request ends here, record paths and debts printed
	end := endRow(row)
	// the one check-and-append: a retry answered at the same instant claimed `running`, and this ending then refuses (finding 2); the
	// launch the ending leaves gets its journal event in the same locked step, on rows no runner can append to any more and before
	// the ending row: the print below counts it, and a refused write refuses the ending whole, to be retried (t-10444LOQ)
	ending := func(rows []Row) ([]Row, error) {
		if err := again(rows); err != nil {
			return nil, err
		}
		if err := writeOwed(s, rec, rows); err != nil {
			return nil, err
		}
		return closeEnded(s, rec, rows), nil // after the owed event, in the same lock order; its note is a row of this claim (Q7)
	}
	if _, err := claimRows(s, rec, "stopped", ending, end); err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	return view(s, rec, rs, out, err)
}

// card: L-467LOQ (node NQ)

package free

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/opened"
	"factory/tools/paths"
	"factory/tools/rows"
)

// Q is one blocking question: questions/<n>.json (written by ask alone) with its replies (questions/<n>.answer.md, written by
// said alone) and the `carried` row that closed it without one.
type Q struct {
	N                   int
	Stage, Blocks, Text string
	Reply, Carried      string
	// Replies are their replies in order. An old question file may hold key and scope fields, and options with no glob: they are
	// ignored (r7 item 1).
	Replies []string
	// Options, Glob and Branch are what `ask --ban` wrote with the question (the code's, never a stage's words): the closed
	// answers `said --option` takes, and the glob and branch the person was shown.
	Options      []string
	Glob, Branch string
	// Changes is what a changes question (the exit check) lists, path -> content hash; nil when the file holds no `changes` object,
	// an empty map for "cannot list" (the exit check, N3). Her answer to it opens no place.
	Changes map[string]string
}

// open: nobody has answered it and nothing carried it (ruling 8).
func (q Q) open() bool { return q.Reply == "" && q.Carried == "" }

func num(r Row, key string) int { f, _ := r[key].(float64); return int(f) }

// questionsOf is the one reader of questions/: every question in number order (the numbers are consecutive, `ask` takes the lowest free one).
func questionsOf(s local.Store, rec Record, rs []Row) (out []Q, err error) {
	for n := 1; ; n++ {
		text, found, err := rec.read(s, fmt.Sprintf("questions/%d.json", n))
		if err != nil {
			return out, named(rec, fmt.Sprintf("questions/%d.json", n), err)
		} else if !found {
			return out, nil
		}
		q, err := readQuestion(s, rec, n, text)
		if err != nil {
			return nil, err
		}
		for _, c := range kindRows(rs, "carried") {
			if num(c, "n") == n {
				q.Carried = str(c["why"])
			}
		}
		out = append(out, q)
	}
}

// readQuestion is questions/<n>.json (its text) with their replies; split out of questionsOf for go-cognitive (a pure split).
func readQuestion(s local.Store, rec Record, n int, text string) (Q, error) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(text), &doc); err != nil {
		return Q{}, fmt.Errorf("free: %s/questions/%d.json is not a JSON object: %v", rec.Rel, n, err)
	}
	reply, _, err := rec.read(s, fmt.Sprintf("questions/%d.answer.md", n))
	if err != nil {
		return Q{}, named(rec, fmt.Sprintf("questions/%d.answer.md", n), err)
	}
	q := Q{N: n, Stage: str(doc["stage"]), Blocks: str(doc["blocks"]), Text: str(doc["text"]), Glob: str(doc["glob"]), Branch: str(doc["branch"])}
	q.Options, _ = strs(doc["options"])
	if m, ok := doc["changes"].(map[string]any); ok {
		q.Changes = map[string]string{}
		for p, h := range m {
			q.Changes[p] = str(h)
		}
	}
	if strings.TrimSpace(reply) != "" {
		q.Reply = strings.TrimRight(reply, "\n")
	}
	for _, part := range replyHead.Split(reply, -1)[1:] { // the text before the first head is no reply
		q.Replies = append(q.Replies, strings.TrimSpace(part))
	}
	return q, nil
}

// named is a failed record read as its file, then the fault words, as questionsOf's JSON error reads: fault drops the name
// (re-review 2 R1), and a bare "work file exceeds read limit" sends nobody to a file.
func named(rec Record, name string, err error) error {
	words, _ := fault(err)
	return fmt.Errorf("free: %s/%s %s", rec.Rel, name, words)
}

// openNums are the numbers of the stage's questions that are still open; an unreadable questions/ is an error, never none (F5).
func openNums(s local.Store, rec Record, rs []Row, stage string) (out []int, err error) {
	qs, err := questionsOf(s, rec, rs)
	for _, q := range qs {
		if q.Stage == stage && q.open() {
			out = append(out, q.N)
		}
	}
	return out, err
}

// consumed: question n's replies reached a live session. An answer turn's stage_start row (its `answer` list) counts once a
// stage_session of the same stage and group follows it before a `dead` row, or at once when it carries the agent's `brief`
// (F2, t-10386LOQ: a turn that died had their words in no session, and the relaunch read them as delivered).
func consumed(rs []Row, n int) bool {
	for i, r := range rs {
		if l, _ := r["answer"].([]any); !slices.Contains(l, any(float64(n))) {
			continue
		} else if str(r["brief"]) != "" {
			return true
		}
		for _, t := range rs[i+1:] {
			if t["stage"] != r["stage"] || num(t, "group") != num(r, "group") || kindOf(t) != "stage_session" && kindOf(t) != "dead" {
				continue
			}
			if kindOf(t) == "dead" {
				break
			}
			return true
		}
	}
	return false
}

// unattended: nobody is asked any more, a mode other than live or the person's `without` (ruling 8); a question is then carried.
func unattended(rs []Row) bool {
	return modeOf(rs) != "live" || lastKind(rs, "unattended") >= 0
}

// numList is question numbers as the prints say them: "1 2".
func numList(ns []int) string { return strings.Trim(fmt.Sprint(ns), "[]") }

// stageWords are words a stage wrote for question n, through the one door of outside text: data, redacted (W1, R2, R7).
func stageWords(s local.Store, n int, text string) string {
	return knowledge.Outside(s, knowledge.DataLabel(fmt.Sprintf("the stage, question %d", n)), text)
}

// askedText is every question with the reply used, or why it was not answered (the said slot and the last print). Their reply
// is their words verbatim but for the secret table read on the view: a secret never reaches a stage that did not ask (the Lead's
// word, round 3; a key split by U+200E included, S2).
func askedText(s local.Store, qs []Q) string {
	var b strings.Builder
	for _, q := range qs {
		fmt.Fprintf(&b, "question %d:\n%s", q.N, stageWords(s, q.N, "what rests on it: "+q.Blocks+"\n"+q.Text))
		fmt.Fprintf(&b, "reply used: %s\n", cmp.Or(knowledge.Redacted(s, q.Reply), "not answered: "+cmp.Or(q.Carried, "no reply yet")))
	}
	return b.String()
}

// news is `wait`'s branch (a): the open questions beyond --seen as one list, verbatim, with the door that answers and the
// next command, which carries the highest number shown (QC10: the caller holds it, no row).
func news(s local.Store, qs []Q, seen int, id string) string {
	var b strings.Builder
	high := seen
	for _, q := range qs {
		if q.open() && q.N > seen {
			fmt.Fprintf(&b, "%d.\n%s", q.N, stageWords(s, q.N, q.Text))
			high = q.N
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return fmt.Sprintf("state: question\n%show to answer: factory free said --task %s --question <n> (the person's words on stdin; a question that itself prints a command with --option is answered with that command)\nnext: factory free wait --task %s --cap 600 --seen %d\n", b.String(), id, id, high)
}

// ask records a question a stage cannot go on without (ruling 1). A launched stage reaches it only for its own stage
// (the one door through the launch boundary, ruling 10); it writes no state row, takes no lock and starts nothing.
func ask(s local.Store, a map[string]string, out io.Writer) error {
	rec, err := lookup(s, a["task"])
	if err != nil {
		return err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	st, err := askingStage(rs, rec.ID)
	if err != nil {
		return err
	}
	if local.LaunchField() != "" && (os.Getenv("FACTORY_KIND") != "performer" || os.Getenv("FACTORY_STAGE") != str(st["stage"]) ||
		os.Getenv("FACTORY_ATTEMPT") != attemptEnv(str(st["stage"]), num(st, "group"), num(st, "attempt"))) {
		return errors.New("free: a launched stage may run only factory free ask for its own stage")
	}
	if strings.TrimSpace(a["blocks"]) == "" {
		return errors.New("free: --blocks names what rests on the answer; say it in a few words")
	}
	text, err := questionFile(s, rec, a["file"])
	if err != nil {
		return err
	}
	text, extra, err := banPart(s, rs, a, text)
	if err != nil {
		return err
	}
	unread, err := questionCap(s, rec, rs, text)
	if err != nil {
		return err
	}
	n, err := writeQuestion(s, rec, st, a["blocks"], text, extra)
	if err != nil {
		return err
	}
	if unattended(rs) {
		_, err = fmt.Fprintln(out, "recorded; unattended: mark what rests on it not done, this question the reason")
	} else {
		_, err = fmt.Fprintf(out, "question %d recorded; go on with what does not rest on it, mark what does, then end\n", n)
	}
	for _, line := range unread { // a default taken is said (RULES Universality)
		_, werr := fmt.Fprintln(out, line)
		err = errors.Join(err, werr)
	}
	return err
}

// numberedQ finds a question's number at a line start: `1.`, `**1.`, `### 1.` or `Q1.`.
var numberedQ = regexp.MustCompile(`(?m)^[ \t]*(?:#{1,6}[ \t]*)?(?:\*\*)?Q?(\d+)\.`)

// numbersIn is the count of distinct question numbers at line starts in a question text (an old file with none counts 0), and
// whether a number repeats (Markdown's `1.` on every line collapses to one and would pass the cap, F5).
func numbersIn(text string) (distinct int, repeats bool) {
	seen := map[string]bool{}
	ms := numberedQ.FindAllStringSubmatch(text, -1)
	for _, m := range ms {
		seen[m[1]] = true
	}
	return len(seen), len(seen) < len(ms)
}

// questionCap holds an onboarding request (its start row says so, whatever stage asks, free_plan included) to one ask that carries
// numbered questions, and the whole onboarding of the project to the onboarding row's `questions_max` over every request of the same
// version (W-651LOQ: run onboard-20261219-4 put 10 questions in one file and a file-count cap let it through; free_plan asked
// uncapped and a new `--onboard` request got 10 more). An ordinary request has no cap. The door is the topic's outcome. It returns
// one sentence per request it could not read (onboardingAsked's `unread`), already worded: print them as they are, never as ids.
func questionCap(s local.Store, rec Record, rs []Row, text string) (unread []string, err error) {
	if !isOnboarding(rs) {
		return nil, nil
	}
	table, err := freeTable(s)
	if err != nil {
		return nil, err
	}
	row := onboardRow(table)
	if row.QuestionsMax == 0 {
		return nil, nil
	}
	had, err := onboardingAsked(s, rec, startVersion(rs))
	if err != nil {
		return nil, err
	}
	door := "leave the rest to first need: give that topic the outcome not_applicable with why first need"
	switch n, repeats := numbersIn(text); {
	case had.here:
		return nil, fmt.Errorf("free: the onboarding asks once, all its questions in one ask, and has asked; %s", door)
	case n == 0:
		return nil, errors.New("free: the question file has no numbered question; start each question's line with its number (1. 2. ...), all in this one ask")
	case repeats:
		return nil, errors.New("free: a question number repeats in the question file; number each question with its own number (1. 2. 3. ...) and its options with letters (a. b. c.)")
	case had.n+n > row.QuestionsMax:
		return nil, fmt.Errorf("free: the onboarding asks at most %d questions in all, over every request and every stage; %d are asked so far and this ask holds %d; keep what any task of the project needs and %s%s", row.QuestionsMax, had.n, n, door, unreadNote(had.unread))
	}
	return had.unread, nil
}

// unreadNote is the cap's unread sentences (unreadLine's) joined for a refusal's end.
func unreadNote(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return "; " + strings.Join(lines, "; ")
}

// writeQuestion creates questions/<n>.json under the lowest free n and returns n; a helper so ask stays under the
// function bound (t-10393LOQ).
func writeQuestion(s local.Store, rec Record, st Row, blocks, text string, extra map[string]any) (int, error) {
	for n := 1; ; n++ {
		fields := map[string]any{"id": n, "stage": st["stage"], "blocks": blocks, "text": text, "at": time.Now().UTC().Format(time.RFC3339)}
		maps.Copy(fields, extra)
		doc, err := json.Marshal(fields)
		if err != nil {
			return 0, err
		}
		if len(doc)+1 > maxRecord { // N4: JSON escapes <, >, & and control bytes six-fold and --blocks is free, so a text within the bound can pass it
			return 0, fmt.Errorf("free: the question is %d bytes as a record, over the %d every reader of questions/ takes; write the question in fewer words", len(doc)+1, maxRecord)
		}
		if err = s.Create(fmt.Sprintf("%s/questions/%d.json", rec.name, n), append(doc, '\n')); errors.Is(err, fs.ErrExist) {
			continue
		} else if err != nil {
			return 0, err
		}
		return n, nil
	}
}

// askingStage is the stage that may ask: the open `stage_start` row, never at an end or a dead end.
func askingStage(rs []Row, id string) (Row, error) {
	if state := lastState(rs); stopsHere(state) {
		return nil, fmt.Errorf("free: the request is %s, so no question can be recorded; a new request: factory free start --request-file <file>", state)
	}
	if j := lastKind(rs, "stage_start"); j >= 0 && j > lastKind(rs, "gate") {
		return rs[j], nil
	}
	return nil, fmt.Errorf("free: no stage is running, so there is no stage to ask for; continue: factory free %s --task %s", continueDoor(rs, "wait --cap 60"), id)
}

// questionFile is the question's text, verbatim: a file of the record, not empty, within the record bound.
func questionFile(s local.Store, rec Record, file string) (string, error) {
	// both sides resolved the same way: a work root behind a link (or a short 8.3 name on Windows) is never "outside" its own file
	// (Windows CI of t-10755IMT: 40 tests red); Canon, not Resolve, for the folder, which exists
	dir, derr := paths.Canon(rec.Dir)
	abs, rerr := paths.Resolve(file)
	rel, in, err := paths.Rel(dir, abs)
	if derr != nil || rerr != nil || err != nil || !in {
		return "", fmt.Errorf("free: --file must be a file inside the request's folder %s", rec.Rel)
	}
	text, found, err := rec.read(s, rel)
	switch words, _ := fault(err); {
	case err != nil:
		return "", fmt.Errorf("free: the question file %s %s", rel, words)
	case !found:
		return "", fmt.Errorf("free: the question file %s is missing; write the question to it first", rel)
	case strings.TrimSpace(text) == "":
		return "", fmt.Errorf("free: the question file %s is empty; write the question to it first", rel)
	}
	return text, nil
}

// questionNumber refuses a question number nobody asked, naming what was asked; split out of saidQuestion for go-cyclo (CI: 16
// over 15), a pure split.
func questionNumber(rec Record, qs []Q, n int) error {
	if n >= 1 && n <= len(qs) {
		return nil
	}
	asked := "none yet"
	if len(qs) > 0 {
		asked = fmt.Sprintf("1..%d", len(qs))
	}
	return fmt.Errorf("free: no question %d was asked (asked: %s); see factory free status --task %s", n, asked, rec.ID)
}

// saidQuestion is `said --question n` (ruling 3): their words appended to the question's answer file, whole by rename, no state row,
// nothing started; then the next step by where the request stands.
func saidQuestion(s local.Store, rec Record, rs []Row, n int, option string, out io.Writer) error {
	qs, err := questionsOf(s, rec, rs)
	if err != nil {
		return err
	}
	if err := questionNumber(rec, qs, n); err != nil {
		return err
	}
	if option != "" {
		err = optionOffered(qs[n-1], option, rec.ID)
	}
	if err == nil && option != "" && qs[n-1].Changes == nil { // the row first: a failed Add leaves the question open, and a retry adds it again (a duplicate is harmless)
		q := qs[n-1]
		err = opened.Add(s, opened.Row{Glob: q.Glob, Branch: q.Branch, Task: rec.ID, Question: n, Option: option, At: time.Now().UTC().Format(time.RFC3339)})
	}
	if err == nil {
		err = saidWrite(s, rec, n, option)
	}
	var open []int
	state := lastState(rs)
	if state == "waiting" && err == nil { // the `waiting` row's stage, not the replied question's (F7)
		open, err = waitingOpen(s, rec, rs)
	}
	switch {
	case err != nil:
	case requestEnded(state):
		_, err = fmt.Fprintln(out, "your words are kept; this request has ended, so no stage reads them; a new request: factory free start --request-file <file>")
	case state == "dead_end":
		_, err = fmt.Fprintf(out, "recorded; factory free resume --task %s --choice retry hands it to the relaunched stage\n", rec.ID)
	case state != "waiting":
		_, err = fmt.Fprintln(out, "recorded; the stage gets it when it ends")
	case len(open) > 0:
		_, err = fmt.Fprintf(out, "recorded; still open: %s\n", numList(open))
	default:
		_, err = fmt.Fprintf(out, "recorded; continue: factory free %s --task %s\n", continueDoor(rs, "run"), rec.ID)
	}
	return err
}

// saidWrite is their words read, checked and appended to question n's answer file; split out of saidQuestion for go-cyclo
// (CI: 17 over 15), a pure split.
func saidWrite(s local.Store, rec Record, n int, option string) error {
	body, err := "option: "+option, error(nil) // a closed answer is its token, never the words on stdin
	if option == "" {
		body, err = readReply()
	}
	if err == nil {
		err = replyProblem(body)
	}
	if err == nil {
		err = writeReply(s, rec, n, body)
	}
	return err
}

// asked is the stage's end, read once under no lock (ruling 4; the runner's and `next`'s one step): a question nobody has
// answered holds the next stage -- carried when nobody is asked (mode, `without`), else a `waiting` row; replies not yet
// delivered make one answer turn, and a question that turn asks goes round again. No timer: each turn needs a reply.
func (r *runner) asked(st rows.FreeStage, k int) error {
	for {
		rs, err := readRows(r.s, r.rec)
		if err != nil {
			return err
		}
		qs, err := questionsOf(r.s, r.rec, rs)
		if err != nil {
			return err
		}
		open, pend := partition(qs, rs, st.ID)
		switch {
		case len(open) > 0 && unattended(rs):
			err = r.carry(st, open)
		case len(open) > 0:
			return r.park(rs, st, k, open)
		case len(pend) == 0:
			return nil
		default:
			if err = r.answerTurn(st, k, pend); r.agent {
				return err
			}
		}
		if err != nil {
			return err
		}
	}
}

// partition splits a stage's questions: those nobody has answered, and those with a reply no live session has had yet.
func partition(qs []Q, rs []Row, stage string) (open, pend []Q) {
	for _, q := range qs {
		switch {
		case q.Stage != stage:
		case q.open():
			open = append(open, q)
		case q.Reply != "" && !consumed(rs, q.N) && q.Changes == nil: // a changes question's answer is no word for a stage
			pend = append(pend, q)
		}
	}
	return open, pend
}

// carry closes each open question with a `carried` row: nobody is asked in this mode.
func (r *runner) carry(st rows.FreeStage, open []Q) error {
	for _, q := range open {
		if err := appendRow(r.s, r.rec, Row{"kind": "carried", "n": q.N, "stage": st.ID, "why": "nobody was asked: unattended"}, r.claim); err != nil {
			return err
		}
	}
	return nil
}

// endWaiting ends a `waiting` whose questions are all replied or carried, when `next` takes the request on (F1: on the agent's
// road no runner claims, so nothing else would): a `resumed` row {choice: answered}, written only while that `waiting` is still
// the last state row. It returns the rows as they stand after.
func endWaiting(s local.Store, rec Record, rs []Row) ([]Row, error) {
	i := lastKind(rs, stateKinds...)
	if i < 0 || kindOf(rs[i]) != "waiting" {
		return rs, nil
	}
	if open, err := waitingOpen(s, rec, rs); err != nil || len(open) > 0 {
		return rs, err
	}
	if _, err := claim(s, rec, "resumed", stillAt(i, rec.ID), Row{"choice": "answered", "stage": str(rs[i]["stage"])}); err != nil {
		return nil, err
	}
	return readRows(s, rec)
}

// park ends the stage's turn at an unanswered question. The runner writes `waiting` (with what the answer turn needs: the
// session, whether it resumes, the stage's own reply when it cannot, the return flag) as its last row and exits 0; `next` writes it once
// and hands the questions to the leading agent, word for word (part_ask_led), then stops without a gate.
func (r *runner) park(rs []Row, st rows.FreeStage, k int, open []Q) error {
	var nums []int
	var list []string
	for _, q := range open {
		nums, list = append(nums, q.N), append(list, fmt.Sprintf("%d. %s", q.N, q.Text))
	}
	row := Row{"kind": "waiting", "stage": st.ID, "group": k, "open": nums, "session": r.lastSession, "resume": r.canResume, "returned": r.returned}
	line, err := json.Marshal(r.lastReply)
	if err != nil {
		return err
	}
	if !r.canResume && len(line)+rowSlack <= r.rec.room(r.s) {
		row["reply"] = r.lastReply // F8: kept out when it would push stages.jsonl over its bound
	}
	if !r.agent {
		if err := appendRow(r.s, r.rec, row, r.claim); err != nil {
			return err
		}
		return errStop
	}
	// the agent's road writes one row per wait: a repeat `next` at the same question hands it again and adds none (F1)
	if i := lastKind(rs, stateKinds...); i < 0 || kindOf(rs[i]) != "waiting" || rs[i]["stage"] != st.ID || num(rs[i], "group") != k {
		if err := appendRow(r.s, r.rec, row, ""); err != nil {
			return err
		}
	}
	text, err := r.render("part_ask_led", "", map[string]string{"stage": st.Label, "questions": strings.Join(list, "\n"), "task_id": r.rec.ID})
	_, werr := fmt.Fprintln(r.out, text)
	return errors.Join(err, werr, errHanded)
}

// partAnswer is question q with their words, as the answer turn hands it to the stage (a row renders it).
func (r *runner) partAnswer(q Q) (string, error) {
	return r.render("part_answer", "", map[string]string{"task_id": r.rec.ID, "n": strconv.Itoa(q.N), "question": q.Text, "reply": q.Reply})
}

// answerTurn gives the stage their words: its last session resumed with part_answer per question; a profile that cannot resume gets a
// fresh launch with the brief, the stage's own reply, then the answers. On the agent's road the same text is a brief file for the
// agent (the record files stand for the stage's reply, part_answer says so); the next `next` gates.
func (r *runner) answerTurn(st rows.FreeStage, k int, pend []Q) error {
	var parts []string
	r.answers = nil
	for _, q := range pend {
		text, err := r.partAnswer(q)
		if err != nil {
			return err
		}
		parts, r.answers = append(parts, text), append(r.answers, q.N)
	}
	defer func() { r.answers = nil }()
	text, err := r.brief(st, k)
	if err != nil {
		return err
	}
	body := strings.Join(parts, "\n\n")
	if r.agent {
		return r.hand(st, k, r.lastPage(k), text+"\n\n"+body, r.returned)
	}
	resume := r.lastSession
	if !r.canResume || resume == "" {
		resume, body = "", text+"\n\n"+r.lastReply+"\n\n"+body
	}
	_, err = r.call(st, k, body, resume)
	return err
}

// Lines of the ban_question row by name: the text of each option (the closed answers `said --option` takes), then the words code
// slots in so that no wording lives in code.
const (
	banLineAllow = iota
	banLineKeepClosed
	banLineNone
	banLineMore
	banLineNoRepo
)

var banOptions = []string{banLineAllow: "allow", banLineKeepClosed: "keep_closed"}

// linesRow is the row of kind with its n lines present: code slots them in by number, so a row that is short of one is refused.
func linesRow(items []rows.Assignment, kind string, n int) (rows.Assignment, error) {
	row, ok := rows.FindAssignment(items, kind, "")
	if !ok || len(row.Lines) < n {
		return row, fmt.Errorf("assignments.yaml (C3-2): the %s row needs its %d lines", kind, n)
	}
	return row, nil
}

func banRow(items []rows.Assignment) (rows.Assignment, error) {
	return linesRow(items, "ban_question", banLineNoRepo+1)
}

// banPart is `ask --ban write --glob <glob>` (N2): the question file's text with what the code adds (the glob, the branch it is
// opened on, how many files match now and the first ones, the cost of each option) and the fields that make its answers
// closed. Without --ban it returns the text as it is, and --glob alone is refused.
func banPart(s local.Store, rs []Row, a map[string]string, text string) (string, map[string]any, error) {
	if a["ban"] == "" {
		if a["glob"] != "" {
			return "", nil, errors.New("free: --glob belongs to --ban write")
		}
		return text, nil, nil
	}
	switch glob := a["glob"]; {
	case a["ban"] != "write" || glob == "":
		return "", nil, errors.New("free: --ban takes write, with --glob <the test files to open, below the project root>")
	case unattended(rs):
		return "", nil, errors.New("free: nobody is asked in this mode, so no place can be opened; keep the patch under the work root")
	default:
		if err := opened.Refuse(glob); err != nil {
			return "", nil, fmt.Errorf("free: %w", err)
		}
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return "", nil, err
	}
	row, err := banRow(items)
	if err != nil {
		return "", nil, err
	}
	found, err := opened.Count(s.Project, a["glob"])
	if err != nil {
		return "", nil, err
	}
	branch := opened.Branch(s.Project)
	if branch == opened.Unknown {
		return "", nil, errors.New("free: the repository's HEAD here cannot be read, so no branch can be opened; keep the patch under the work root")
	}
	count := fmt.Sprintf("%d", found.N)
	if found.More {
		count += row.Lines[banLineMore]
	}
	m := &maker{items: items}
	slots := map[string]string{"glob": a["glob"], "branch": branchWords(row, branch), "count": count, "first": cmp.Or(strings.Join(found.First, ", "), row.Lines[banLineNone]),
		"task_id": a["task"], banOptions[banLineAllow]: row.Lines[banLineAllow], banOptions[banLineKeepClosed]: row.Lines[banLineKeepClosed]}
	return text + "\n\n" + m.part("ban_question", "", slots), map[string]any{"options": banOptions, "glob": a["glob"], "branch": branch}, m.err
}

// branchWords is a branch as a person is shown it: the row's words for a place with no repository, never the sentinel.
func branchWords(row rows.Assignment, branch string) string {
	if branch == opened.None {
		return row.Lines[banLineNoRepo]
	}
	return branch
}

// optionOffered refuses an option the question did not offer (a question with no glob and branch offers none, whatever an old
// file holds), and a second answer to an option question (her first stands, her new words go the plain way).
func optionOffered(q Q, option, id string) error {
	switch {
	case q.Changes == nil && (q.Glob == "" || q.Branch == "") || !slices.Contains(q.Options, option):
		return fmt.Errorf("free: question %d offers no option %q (offered: %s); give their words on stdin without --option", q.N, option, cmp.Or(strings.Join(q.Options, ", "), "none"))
	case !q.open():
		return fmt.Errorf("free: question %d is answered already and its first answer stands; pass her new words with factory free said --task %s --question %d (her words on stdin) and the stage asks again", q.N, id, q.N)
	}
	return nil
}

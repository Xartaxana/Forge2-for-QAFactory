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
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/paths"
	"factory/tools/rows"
)

// Q is one blocking question: questions/<n>.json (written by ask alone) with its replies (questions/<n>.answer.md, written by
// said alone) and the `carried` row that closed it without one.
type Q struct {
	N                   int
	Stage, Blocks, Text string
	Reply, Carried      string
	// Key, Scope, Options: the knowledge key the question asks and the answers it offers (spec N2); Replies are her replies in order.
	Key, Scope string
	Options    []string
	Replies    []string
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

// readQuestion is questions/<n>.json (its text) with her replies; split out of questionsOf for go-cognitive (a pure split).
func readQuestion(s local.Store, rec Record, n int, text string) (Q, error) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(text), &doc); err != nil {
		return Q{}, fmt.Errorf("free: %s/questions/%d.json is not a JSON object: %v", rec.Rel, n, err)
	}
	reply, _, err := rec.read(s, fmt.Sprintf("questions/%d.answer.md", n))
	if err != nil {
		return Q{}, named(rec, fmt.Sprintf("questions/%d.answer.md", n), err)
	}
	q := Q{N: n, Stage: str(doc["stage"]), Blocks: str(doc["blocks"]), Text: str(doc["text"])}
	if strings.TrimSpace(reply) != "" {
		q.Reply = strings.TrimRight(reply, "\n")
	}
	q.Key, q.Scope = str(doc["key"]), str(doc["scope"])
	opts, _ := doc["options"].([]any)
	for _, o := range opts {
		q.Options = append(q.Options, str(o))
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
// (F2, t-10386LOQ: a turn that died had her words in no session, and the relaunch read them as delivered).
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

// askedText is every question with the reply used word for word, or why it was not answered (the said slot and the last print).
func askedText(qs []Q) string {
	var b strings.Builder
	for _, q := range qs {
		fmt.Fprintf(&b, "question %d (what rests on it: %s): %s\n", q.N, q.Blocks, q.Text)
		fmt.Fprintf(&b, "reply used: %s\n", cmp.Or(q.Reply, "not answered: "+cmp.Or(q.Carried, "no reply yet")))
	}
	return b.String()
}

// news is `wait`'s branch (a): the open questions beyond --seen as one list, verbatim, with the door that answers and the
// next command, which carries the highest number shown (QC10: the caller holds it, no row).
func news(qs []Q, seen int, id string) string {
	var b strings.Builder
	high := seen
	for _, q := range qs {
		if q.open() && q.N > seen {
			fmt.Fprintf(&b, "%d. %s\n", q.N, q.Text)
			high = q.N
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return fmt.Sprintf("state: question\n%show to answer: factory free said --task %s --question <n> (her words on stdin)\nnext: factory free wait --task %s --cap 600 --seen %d\n", b.String(), id, id, high)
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
	keyed, notes, err := keyedFields(s, rec, a)
	if err != nil {
		return err
	}
	n, err := writeQuestion(s, rec, st, a["blocks"], text, keyed)
	if err != nil {
		return err
	}
	if unattended(rs) {
		_, err = fmt.Fprintln(out, "recorded; unattended: mark what rests on it not done, this question the reason")
	} else {
		_, err = fmt.Fprintf(out, "question %d recorded; go on with what does not rest on it, mark what does, then end\n", n)
	}
	for _, note := range notes {
		if err == nil {
			_, err = fmt.Fprintln(out, note)
		}
	}
	return err
}

// keyedFields checks --key, --options and --scope and returns what the question file adds (omitted when no key). Each refusal names
// its door; the option rule is knowledge.CheckOptions, the one home of it. A keyed question is recorded only when every offered
// option would be stored (spec r4, knowledge.AnswerProblem). notes are what the question still goes ahead with: the slot already
// holds her answer, the store is unreadable (F4).
func keyedFields(s local.Store, rec Record, a map[string]string) (extra map[string]any, notes []string, err error) {
	key, scope := a["key"], cmp.Or(a["scope"], knowledge.ScopeProject)
	if key == "" {
		if a["options"] != "" || a["scope"] != "" {
			return nil, nil, errors.New("free: --options and --scope belong to a question that names a knowledge key: add --key <key>; --scope names where her keyed answer acts, and for a fact offer the scopes as options in the question text")
		}
		return nil, nil, nil
	}
	if err = knowledge.ScopeForm(scope); err != nil {
		return nil, nil, fmt.Errorf("free: --scope: %w; --scope takes project, stand:<name> or area:<name>, or leave it off for project", err)
	}
	info, known := knowledge.KeyInfo(s, key, scope)
	if known != nil && !errors.As(known, new(knowledge.StoreError)) {
		return nil, nil, fmt.Errorf("free: --key %v", known)
	}
	// spec r4 item 3: a key is set only by a reply equal to an offered option, so a question that offers none could never set it
	if a["options"] == "" {
		return nil, nil, errors.New("free: a question that names a key offers her the answers: --options '<JSON list of 1 to 10 strings>'")
	}
	options, err := optionsOf(s, a["options"])
	if err != nil {
		return nil, nil, err
	}
	// an unreadable store is AnswerProblem's StoreError as it was KeyInfo's, so its verdict alone decides
	// spec r5 item 1: the answer as the write will see it, the real task id and the number writeQuestion takes now
	a1 := knowledge.Answer{Key: key, Scope: scope, Task: rec.ID, N: nextQuestion(s, rec), Options: options}
	known = storedOrRefused(knowledge.AnswerProblem(s, a1), scope)
	if store := (knowledge.StoreError{}); errors.As(known, &store) { // F4: an unreadable store is a note, the question goes ahead
		notes = append(notes, fmt.Sprintf("note: project knowledge unavailable (%s); her answer may not set %s", store.Why, key))
	} else if known != nil {
		return nil, nil, known
	}
	extra = map[string]any{"key": key, "scope": scope, "options": options}
	if info.Answered != "" {
		notes = append(notes, fmt.Sprintf("note: %s already holds her answer %s at %s; asked again", key, info.Answered, scope))
	}
	return extra, notes, nil
}

// storedOrRefused is AnswerProblem's verdict as ask's refusal: an unknown stand or area keeps knownScope's door and adds the one
// that needs no stored key (spec r4 item 3); an unreadable store passes through, a note of keyedFields.
func storedOrRefused(err error, scope string) error {
	switch {
	case err == nil || errors.As(err, new(knowledge.StoreError)):
		return err
	case errors.As(err, new(knowledge.ScopeUnknown)):
		return fmt.Errorf("free: --scope: %w; or ask it without --key: her words then serve this request, and a lasting row waits until %s is known", err, scope)
	}
	return fmt.Errorf("free: %w", err)
}

// optionsOf is --options read and checked, every problem at once; split out of keyedFields for go-cognitive (a pure split).
func optionsOf(s local.Store, raw string) (options []string, err error) {
	if err = json.Unmarshal([]byte(raw), &options); err != nil {
		err = errors.New("--options is a JSON list of strings, for example '[\"true\",\"false\"]'")
	}
	for _, o := range options {
		if e := s.Check(o); e != nil {
			err = errors.Join(err, e)
		} else if replyProblem(o) != nil { // spec r5 item 2: said takes an option verbatim only past its own guard
			err = errors.Join(err, fmt.Errorf("option %s reads as the answer file's separator; word it otherwise", o))
		}
	}
	if err = errors.Join(err, knowledge.CheckOptions(options)); err != nil {
		return nil, fmt.Errorf("free: %w", err)
	}
	return options, nil
}

// nextQuestion is the n writeQuestion takes now, its lowest free one: her answer's source names it, and at the store's bound a
// digit counts (spec r5 item 1). A read error stops the walk there (a folder it cannot read would never end it); the write that
// follows meets the same error or takes a later n, at worst one digit longer than checked.
func nextQuestion(s local.Store, rec Record) int {
	for n := 1; ; n++ {
		if _, found, err := rec.read(s, fmt.Sprintf("questions/%d.json", n)); err != nil || !found {
			return n
		}
	}
}

// writeQuestion creates questions/<n>.json under the lowest free n and returns n; a helper so ask stays under the
// function bound (t-10393LOQ).
func writeQuestion(s local.Store, rec Record, st Row, blocks, text string, extra map[string]any) (int, error) {
	for n := 1; ; n++ {
		fields := map[string]any{"id": n, "stage": st["stage"], "blocks": blocks, "text": text, "at": time.Now().UTC().Format(time.RFC3339)}
		maps.Copy(fields, extra) // key, options, scope: only on a question that names a key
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
	abs, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	rel, in, err := paths.Rel(rec.Dir, abs)
	if err != nil || !in {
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

// saidQuestion is `said --question n` (ruling 3): her words appended to the question's answer file, whole by rename, no state row,
// nothing started; then the next step by where the request stands.
func saidQuestion(s local.Store, rec Record, rs []Row, n int, out io.Writer) error {
	qs, err := questionsOf(s, rec, rs)
	if err != nil {
		return err
	}
	if n < 1 || n > len(qs) {
		asked := "none yet"
		if len(qs) > 0 {
			asked = fmt.Sprintf("1..%d", len(qs))
		}
		return fmt.Errorf("free: no question %d was asked (asked: %s); see factory free status --task %s", n, asked, rec.ID)
	}
	err = saidWrite(s, rec, qs[n-1], n, out)
	var open []int
	state := lastState(rs)
	if state == "waiting" && err == nil { // the `waiting` row's stage, not the replied question's (F7)
		open, err = waitingOpen(s, rec, rs)
	}
	switch {
	case err != nil:
	case requestEnded(state):
		_, err = fmt.Fprintln(out, "your words are kept; this request has ended, so no stage reads them (a key they set is above); a new request: factory free start --request-file <file>")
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

// saidWrite is her words read, checked and appended to question n's answer file, then the line of its key; split out of
// saidQuestion for go-cyclo (CI: 17 over 15), a pure split.
func saidWrite(s local.Store, rec Record, q Q, n int, out io.Writer) error {
	body, err := readReply()
	if err == nil {
		err = replyProblem(body)
	}
	if err == nil {
		err = writeReply(s, rec, n, body)
	}
	if err == nil && q.Key != "" {
		_, err = fmt.Fprintln(out, answerKey(s, rec, q, body))
	}
	return err
}

// answerKey sets the question's key from her reply when it is one of the offered options (the one writer, knowledge.SetAnswer) and
// says what happened and the next move; it never fails, her words are already recorded (spec N2 3). The store judges the rest.
func answerKey(s local.Store, rec Record, q Q, body string) string {
	scope, value := cmp.Or(q.Scope, knowledge.ScopeProject), strings.TrimSpace(body)
	if len(q.Options) == 0 {
		return fmt.Sprintf("%s is set by a reply equal to an offered option and none was offered; the asking stage gets her words", q.Key)
	}
	if !slices.Contains(q.Options, value) {
		return fmt.Sprintf("her words are none of the answers that set %s (%s), so it stays as it was; to set it, answer again with one of them: factory free said --task %s --question %d", q.Key, strings.Join(q.Options, " | "), rec.ID, q.N)
	}
	id, err := knowledge.SetAnswer(s, knowledge.Answer{Key: q.Key, Scope: scope, Task: rec.ID, N: q.N, Options: q.Options, Reply: body})
	if err != nil { // spec r5 item 3 (re-review 4 F4): the reason, as the answer turn gives it
		return fmt.Sprintf("her answer could not set %s at %s (%s), so it stays as it was; the asking stage gets her words", q.Key, scope, writeReason(s, err))
	}
	return fmt.Sprintf("her answer sets %s = %s (%s) as %s", q.Key, value, scope, id)
}

// writeReason is a refused write's reason for `said` and the answer turn alike: up to its first "; ", since the door after it is
// the operator's or the closing file's, and redacted, since a reason may quote a value (spec r5 items 3, 4).
func writeReason(s local.Store, err error) string {
	why, _, _ := strings.Cut(err.Error(), "; ")
	return s.RedactText(why)
}

// keyOutcome is answerKey's outcome as one line for the stage's part_answer, read back from the store: "" when the question names no
// key, so the stage knows whether her answer set it and what to do when it did not (F2 3). Each miss has its own true line:
// a re-ask helps only the plain miss (re-review N1: no options, an unknown outcome, a refusal, a later answer in the slot).
func (r *runner) keyOutcome(q Q) string {
	if q.Key == "" {
		return ""
	} else if len(q.Options) == 0 {
		return fmt.Sprintf("%s offered no options, so her words set nothing.\n", q.Key)
	}
	scope := cmp.Or(q.Scope, knowledge.ScopeProject)
	info, err := knowledge.KeyInfo(r.s, q.Key, scope)
	switch {
	case err != nil:
		return fmt.Sprintf("Whether her answer set %s is not known (%v).\n", q.Key, err)
	case info.Source == fmt.Sprintf("answer:%s/%d", r.rec.ID, q.N):
		return fmt.Sprintf("Her answer set %s = %s (%s).\n", q.Key, info.Value, scope)
	case info.Source != "":
		return fmt.Sprintf("%s now holds %s from %s.\n", q.Key, info.Value, info.Source)
	}
	// spec r5 item 4: the re-ask door only when a re-asked question would be stored now, judged by the write's own dry run
	err = knowledge.AnswerProblem(r.s, knowledge.Answer{Key: q.Key, Scope: scope, Task: r.rec.ID, N: q.N, Options: q.Options})
	switch {
	case errors.As(err, new(knowledge.StoreError)):
		return fmt.Sprintf("Whether her answer set %s is not known (%v).\n", q.Key, err)
	case err != nil:
		return fmt.Sprintf("Her answer could not set %s (%s).\n", q.Key, writeReason(r.s, err))
	}
	return fmt.Sprintf("Her words did not set %s (it stays as it was); to set it, ask again with the options [%s] written out for her, or leave it.\n", q.Key, strings.Join(q.Options, " | "))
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
		case q.Reply != "" && !consumed(rs, q.N):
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

// partAnswer is question q with her words and the key's outcome, as the answer turn hands it to the stage (re-review N1: a row renders it).
func (r *runner) partAnswer(q Q) (string, error) {
	return r.render("part_answer", "", map[string]string{"n": strconv.Itoa(q.N), "question": q.Text, "reply": q.Reply, "task_id": r.rec.ID, "outcome": r.keyOutcome(q)})
}

// answerTurn gives the stage her words: its last session resumed with part_answer per question; a profile that cannot resume gets a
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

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
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/opened"
	pagescheck "factory/tools/pages_check"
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
	// List: the open questions of a finished stage, asked as one before the request closes (W-733IMT).
	List bool
	// Stop: what a finished step left, shown for the person's look (stop.go); Shown are the ids their consent holds for.
	Stop  bool
	Shown []string
}

// open: nobody has answered it and nothing carried it (ruling 8).
func (q Q) open() bool { return q.Reply == "" && q.Carried == "" }

func num(r Row, key string) int { f, _ := r[key].(float64); return int(f) }

// holds: the row's list of question numbers under key has n.
func holds(r Row, key string, n int) bool {
	l, _ := r[key].([]any)
	return slices.Contains(l, any(float64(n)))
}

// questionsOf is the one reader of questions/: every question in number order (the numbers are consecutive, `ask` takes the lowest free one).
func questionsOf(s local.Store, rec Record, rs []Row) (out []Q, err error) {
	last, err := lastNumber(rec, rs) // before the reading: a question asked meanwhile is no gap
	if err != nil {
		return nil, named(rec, "questions", err)
	}
	if out, err = numbered(s, rec, rs); err == nil && len(out) < last {
		return nil, torn(rec, rs, len(out)+1, errors.New("is missing, and a later question, or a reply, a list or a wait of this one, is still there"))
	}
	return out, err
}

// numbered reads the question files from the first to the one whose next number is not there.
func numbered(s local.Store, rec Record, rs []Row) (out []Q, err error) {
	for n := 1; ; n++ {
		text, found, err := rec.read(s, fmt.Sprintf("questions/%d.json", n))
		if err != nil {
			return out, named(rec, fmt.Sprintf("questions/%d.json", n), err)
		} else if !found {
			return out, nil
		}
		q, err := readQuestion(s, rec, rs, n, text)
		if err != nil {
			return nil, err
		}
		for _, c := range kindRows(rs, "carried") {
			if num(c, "n") == n {
				q.Carried = str(c["why"])
			}
		}
		if err = stageKnown(s, rec, rs, q); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
}

// lastNumber is the highest number a file of questions/ bears or a wait names, 0 with none: a question file lost up to it
// would hide each later reply, and its number would give a new question an old answer. A file of another kind is the project's.
func lastNumber(rec Record, rs []Row) (last int, err error) {
	files, err := os.ReadDir(filepath.Join(rec.Dir, "questions"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) { // no folder: nothing was asked
		return 0, err
	}
	for _, f := range files {
		number, kind, _ := strings.Cut(f.Name(), ".")
		if n, err := strconv.Atoi(number); err == nil && slices.Contains([]string{"json", "answer.md", "txt"}, kind) {
			last = max(last, n)
		}
	}
	for _, r := range kindRows(rs, "waiting") {
		for _, n := range list(r["open"]) {
			number, _ := n.(float64)
			last = max(last, int(number))
		}
	}
	return last, nil
}

// torn is a question file nobody can answer. A request that has ended has no way on, and a citation (AnswerOf, no rows) cannot tell
// whether it has, so there the cause stands alone. It never says "delete it": the numbers are consecutive, so every later question
// would vanish with this one.
func torn(rec Record, rs []Row, n int, why error) error {
	err := fmt.Errorf("free: %s/questions/%d.json %w", rec.Rel, n, why)
	if len(rs) == 0 || journal.StateClosed(lastState(rs)) {
		return err
	}
	return fmt.Errorf("%w; write that question into the file again (`stage`, `blocks`, `text`), or end the request: factory free resume --task %s --choice stop", err, rec.ID)
}

// stageKnown refuses an open question whose stage the package's table does not hold: no wait would ever hold it. An answered or
// carried one, and one of an ended request, reads as it stands, so a stage renamed since breaks no history.
func stageKnown(s local.Store, rec Record, rs []Row, q Q) error {
	if len(rs) == 0 || journal.StateClosed(lastState(rs)) || !q.open() {
		return nil
	}
	table, err := freeTable(s)
	if err != nil {
		return err
	}
	var ids []string
	for _, st := range table {
		if st.ID == q.Stage {
			return nil
		}
		ids = append(ids, st.ID)
	}
	return torn(rec, rs, q.N, fmt.Errorf("names the stage %q, which is none of %s", q.Stage, strings.Join(ids, ", ")))
}

// readQuestion is questions/<n>.json (its text) with their replies; split out of questionsOf for go-cognitive (a pure split).
func readQuestion(s local.Store, rec Record, rs []Row, n int, text string) (Q, error) {
	var doc map[string]any
	err := json.Unmarshal([]byte(text), &doc)
	if err == nil && str(doc["stage"]) == "" { // `null` and `{}` read as a question of no stage, which no wait would ever hold
		err = errors.New("it names no `stage`")
	}
	if err != nil {
		return Q{}, torn(rec, rs, n, fmt.Errorf("is not a JSON object of a question (%w)", err))
	}
	reply, _, err := rec.read(s, fmt.Sprintf("questions/%d.answer.md", n))
	if err != nil {
		return Q{}, named(rec, fmt.Sprintf("questions/%d.answer.md", n), err)
	}
	q := Q{N: n, Stage: str(doc["stage"]), Blocks: str(doc["blocks"]), Text: str(doc["text"]), Glob: str(doc["glob"]), Branch: str(doc["branch"]), List: doc["list"] == true}
	q.Options, _ = strs(doc["options"])
	q.Stop = doc["stop"] == true
	q.Shown, _ = strs(doc["shown"])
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

// consumed: q's replies were handed on, in the `answer` list of a stage_start row that carries its `brief`; words said
// after that brief go back too. A reply to the final list does not: the report's author has it (START.md).
func consumed(rs []Row, q Q) bool {
	return (q.List || taken(q, rs) == q.count()) &&
		slices.ContainsFunc(rs, func(r Row) bool { return str(r["brief"]) != "" && holds(r, "answer", q.N) })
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

// askedText is every question with their words, taken in or not, or why it was not answered (the said slot and the last print). Their reply
// is their words verbatim but for the secret table read on the view: a secret never reaches a stage that did not ask (the Lead's
// word, round 3; a key split by U+200E included, S2).
func askedText(s local.Store, qs []Q, rs []Row) string {
	var b strings.Builder
	last := lastKind(rs, stateKinds...)
	for _, q := range qs {
		state := "closed: do not ask it again" // said before the text, which still ends "answer with one word" (live check cut-3)
		switch {
		case journal.StateClosed(lastState(rs)): // no stage reads an answer any more (review t-10910IMT F8)
		case q.open():
			state = "open"
		case q.Reply != "" && q.wordsOnly() && last >= 0 && kindOf(rs[last]) == "waiting" && holds(rs[last], "open", q.N): // the request stands at this very question
			state = "answered in words, no option chosen: show the offered words once more"
		}
		fmt.Fprintf(&b, "question %d, %s\n%s", q.N, state, stageWords(s, q.N, "what rests on it: "+q.Blocks+"\n"+q.askedAs()))
		b.WriteString(replyPart(s, q, rs))
	}
	return b.String()
}

// count is how many replies a brief that holds q's answer file holds.
func (q Q) count() int { return max(1, len(q.Replies)) }

// hold counts into held the replies of qs as a brief is composed with them: the `replies` of its stage_start row.
func hold(held map[string]any, qs ...Q) {
	for _, q := range qs {
		if n := strconv.Itoa(q.N); q.Reply != "" {
			was, _ := held[n].(int)
			held[n] = max(was, q.count())
		}
	}
}

// taken is how many of q's replies the briefs held: the most a brief's row says. A record with a brief whose row has no
// `replies` (written before the field) prints as before: all, none if carried.
func taken(q Q, rs []Row) (k int) {
	for _, r := range rs {
		if str(r["brief"]) == "" {
			continue
		}
		if _, said := r["replies"]; !said && q.Carried != "" {
			return 0
		} else if !said {
			return q.count()
		}
		held, _ := r["replies"].(map[string]any)
		k = max(k, num(held, strconv.Itoa(q.N)))
	}
	return min(k, q.count())
}

// replyPart is what askedText prints of their words: "reply used" only of a reply that was used (D-136CWD). The answer file
// is redacted once, whole, and then cut: the second half of a key split over two replies would show if redacted alone.
func replyPart(s local.Store, q Q, rs []Row) string {
	reply, k := knowledge.Redacted(s, q.Reply), taken(q, rs)
	if q.Reply == "" {
		return "reply used: not answered: " + cmp.Or(q.Carried, "no reply yet") + "\n"
	}
	used := func(i int) bool { // a brief held reply i+1, or it is an option code acted on
		return i < k || (q.Glob != "" || q.Changes != nil || q.Stop) && i < len(q.Replies) && isOption(q.Replies[i])
	}
	rest := "their words, not taken in: "
	if !journal.StateClosed(lastState(rs)) && q.Carried == "" && q.Changes == nil && !consumed(rs, q) && !q.passed() && !q.behind(rs) { // partition's condition, and a gate still to come
		rest = "their words, waiting for their stage: "
	}
	if late(q, rs) && !journal.StateClosed(lastState(rs)) {
		rest = "their words, said after that step had passed: "
	}
	return replyRuns(reply, q.count(), used, rest)
}

// replyRuns cuts the redacted answer file at its reply heads into runs of replies of one kind and names each run.
func replyRuns(reply string, n int, used func(int) bool, rest string) (out string) {
	from := 0
	for i := range n {
		if i+1 < n && used(i+1) == used(i) {
			continue
		}
		part := reply[from:]
		if i+1 < n {
			at := strings.Index(part, fmt.Sprintf("\n### reply %d\n", i+2))
			if at < 0 { // a mask swallowed the head line
				return rest + reply + "\n"
			}
			part, from = strings.TrimRight(part[:at], "\r\n"), from+at+1
		}
		if used(i) {
			out += "reply used: " + part + "\n"
		} else {
			out += rest + part + "\n"
		}
	}
	return out
}

// ask records a question a stage cannot go on without (ruling 1); it writes no state row, takes no lock and starts nothing.
func ask(s local.Store, a map[string]string, out io.Writer) error {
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
	st, err := askingStage(rs, rec.ID)
	if err != nil {
		return err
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
	glob, _ := extra["glob"].(string)
	unread, err := questionCap(s, rec, rs, text, glob)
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
// uncapped and a new `--onboard` request got 10 more). A ban question (it has a glob) is one of the cap, needs no number and
// is not the one ask (W-711IMT). An ordinary request has no cap. The door is the topic's outcome. It returns
// one sentence per request it could not read (onboardingAsked's `unread`), already worded: print them as they are, never as ids.
func questionCap(s local.Store, rec Record, rs []Row, text, glob string) (unread []string, err error) {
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
	n, repeats := numbersIn(text)
	if glob != "" { // a ban question is one question and holds no number (banPart)
		n = 1
	}
	switch {
	case glob == "" && had.here:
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

// openList asks the stage's `questions_open` as one question, once per stage (a planner's list must not silence the final's),
// when no later stage runs on the route: the person answers before the request closes (W-733IMT).
func (r *runner) openList(st rows.FreeStage, pred string) error {
	rs, err := readRows(r.s, r.rec)
	if err != nil || r.onboard || unattended(rs) || !r.lastOnRoute(st) {
		return err
	}
	qs, err := questionsOf(r.s, r.rec, rs)
	if err != nil || slices.ContainsFunc(qs, func(q Q) bool { return q.List && q.Stage == st.ID }) {
		return err
	}
	text := r.openEntries(pred)
	if text == "" {
		return nil
	}
	_, err = writeQuestion(r.s, r.rec, Row{"stage": st.ID}, st.Label, r.s.RedactText(text), map[string]any{"list": true})
	return err
}

// lastOnRoute: no later table row runs on the plan's route; a plan that does not read says no.
func (r *runner) lastOnRoute(st rows.FreeStage) bool {
	if r.plan == nil && r.readPlan() != nil {
		return false
	}
	i, err := r.at(st.ID)
	return err == nil && !slices.ContainsFunc(r.table[i+1:], func(t rows.FreeStage) bool { return slices.Contains(t.RunsOn, r.plan.Route) })
}

// openEntries numbers the entries of `questions_open` in the stage's record file, each on one line: a line inside an entry
// could otherwise read as a command to the leading agent (`For the agent only:`).
func (r *runner) openEntries(pred string) string {
	doc, _ := readObject(r.s.Project, r.rec.Dir, ownFile[pred])
	var out []string
	for _, e := range list(doc["questions_open"]) {
		if m, _ := e.(map[string]any); m["asked"] == true { // put to the person before the report: open, not asked twice
			continue
		}
		if text := knowledge.OneLine(r.s, journal.Question(e)); text != "" {
			out = append(out, fmt.Sprintf("%d. %s", len(out)+1, text))
		}
	}
	return strings.Join(out, "\n")
}

// askingStage is the stage that may ask and write a story's record: the open `stage_start` row, never at an end or a dead end.
func askingStage(rs []Row, id string) (Row, error) {
	if row := stateRow(rs); stopsHere(kindOf(row)) { // a step cut at a ceiling may still have its worker: the person's choice is its way on
		return nil, refusal(row, id)
	}
	if row, ok := inFlight(rs); ok {
		return row, nil
	}
	return nil, fmt.Errorf("free: no stage is running, so nothing can be asked or recorded for one; continue: factory free next --task %s", id)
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
func saidQuestion(s local.Store, rec Record, rs []Row, n int, option, file string, out io.Writer) error {
	qs, err := questionsOf(s, rec, rs)
	if err != nil {
		return err
	}
	if err := questionNumber(rec, qs, n); err != nil {
		return err
	}
	if err := askedAgain(qs, qs[n-1]); err != nil {
		return err
	}
	if option == "" {
		option = offeredWord(s, qs[n-1], file, rec.ID)
	}
	if option != "" {
		err = optionOffered(qs[n-1], option, rec.ID)
	}
	if err != nil {
		return err
	}
	word := where(rs)
	err = saidWrite(s, rec, qs[n-1], option, file, journal.StateClosed(word)) // an ended request opens nothing: their words are kept alone
	if err == nil {
		goOn(s, rec.ID) // after the write: a refused `said` counts no chat
	}
	var open []int
	state := lastState(rs)
	if state == "waiting" && err == nil { // the `waiting` row's stage, not the replied question's (F7)
		open, err = waitingOpen(s, rec, rs)
	}
	if err != nil {
		return err
	}
	if err := wordsNote(out, qs[n-1], option, rec.ID, word); err != nil { // before the next step, so nobody goes on without the option
		return err
	}
	return saidOn(s, rec, rs, qs[n-1], open, out)
}

// saidOn prints `said`'s way on; where a keep-or-undo question holds words only, its note is that way and no "continue" is.
func saidOn(s local.Store, rec Record, rs []Row, q Q, open []int, out io.Writer) error {
	if len(open) == 0 {
		held, ok, err := wordsHeld(s, rec, rs)
		if err != nil || ok && held.N == q.N { // the note of question n is printed already
			return err
		}
		if ok {
			return wordsNote(out, held, "", rec.ID, "waiting")
		}
	}
	if sent, err := saidNow(s, rec, rs, q.N, out); sent || err != nil {
		return err
	}
	_, err := fmt.Fprintln(out, saidNext(stateRow(rs), open, answerGiven(rs), q, q.behind(rs), rec.ID))
	return err
}

// saidNow prints, for words the step at work has not had, the text to send its worker (the owner's word, 29.12.2026); false: there is none.
func saidNow(s local.Store, rec Record, rs []Row, n int, out io.Writer) (bool, error) {
	state := lastState(rs)
	if _, ok := stepOut(rs); !ok || state == "waiting" || stopsHere(state) { // nobody is at work
		return false, nil
	}
	qs, err := questionsOf(s, rec, rs) // read again: their words are in the file now
	if err != nil || !late(qs[n-1], rs) {
		return false, err
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return false, err
	}
	part, err := midwork(s, items, rec, qs[n-1])
	if err != nil {
		return false, err
	}
	_, err = fmt.Fprintf(out, "recorded. Send the text below to the subagent at work now, if your harness can; when you do this step yourself, take it in now. factory free next hands it over before the step is closed.\n\n%s\n", part)
	return true, err
}

// wordsHeld is a keep-or-undo question the standing wait holds that has words and no option: `next` asks it again, so
// neither `said` nor `status` says the answers are in.
func wordsHeld(s local.Store, rec Record, rs []Row) (Q, bool, error) {
	i := lastKind(rs, stateKinds...)
	if i < 0 || kindOf(rs[i]) != "waiting" {
		return Q{}, false, nil
	}
	qs, err := questionsOf(s, rec, rs)
	k := slices.IndexFunc(qs, func(q Q) bool {
		return q.Changes != nil && q.Reply != "" && q.wordsOnly() && holds(rs[i], "open", q.N)
	})
	if err != nil || k < 0 {
		return Q{}, false, err
	}
	return qs[k], true, nil
}

// openPlace writes their option on a permission to the permission log, once: the last row of this question decides. When it holds
// this very answer (the write of the answer file failed after it), an allow is not added again, and a later answer for the same
// place stands: the old word sent again would overturn their newer one.
func openPlace(s local.Store, task string, q Q, option string) error {
	log, _, err := opened.Read(s)
	if err != nil {
		return fmt.Errorf("free: .light-factory/%s cannot be read (%w), so no place is opened or closed; mend that file and say it again, or, once the request waits, factory free resume --task %s --choice without", opened.File, err, task)
	}
	mine := len(log) - 1
	for mine >= 0 && (log[mine].Task != task || log[mine].Question != q.N) {
		mine--
	}
	if mine < 0 || log[mine].Option != option || option == "deny" && mine < len(log)-1 { // a deny can only close, so it is said again
		return opened.Add(s, opened.Row{Glob: q.Glob, Branch: q.Branch, Task: task, Question: q.N, Option: option, At: time.Now().UTC().Format(time.RFC3339)})
	}
	for _, r := range slices.Backward(log[mine+1:]) {
		if r.Glob == q.Glob && (r.Branch == q.Branch || r.Branch == opened.Any || q.Branch == opened.Any) {
			return fmt.Errorf("free: their later answer for %s stands (%s, question %d of request %s), so this %s adds nothing; to change that place they answer a new question about it; their words on this one: factory free said --task %s --question %d --file %s", q.Glob, r.Option, r.Question, r.Task, option, task, q.N, paths.ReplyFile)
		}
	}
	return nil
}

// listNext is the way on once replies to the list are recorded: "the rest later" must not be run past.
func listNext(id string) string {
	return "recorded; when they said the rest comes later, wait for it; else: factory free next --task " + id
}

// saidNext is what said's caller does next, by where the request stands.
func saidNext(row Row, open []int, list bool, q Q, late bool, id string) string {
	state := kindOf(row)
	switch {
	case isCeilingStop(row):
		return fmt.Sprintf("recorded; the request stands at its ceiling and waits for the person's choice: factory free status --task %s shows the question; after go_on the next brief carries these words", id)
	case journal.StateClosed(state):
		return "your words are kept; this request has ended, so no stage reads them; a new request: factory free start --request-file <file>"
	case state == "dead_end":
		return fmt.Sprintf("recorded; factory free resume --task %s --choice retry hands it to the stage when it runs again", id)
	case late && state != "waiting":
		return "recorded; the step that asked is passed: every brief from the next on carries these words"
	case state != "waiting" && q.Stop:
		return "recorded; when the step ends, words go to it, and an agreement holds for what was shown"
	case state != "waiting":
		return "recorded; the stage gets it when it ends, unless the question is of the final list and was answered before"
	case len(open) > 0:
		return "recorded; still open: " + numList(open)
	case list:
		return listNext(id)
	default:
		return "recorded; continue: factory free next --task " + id
	}
}

// offeredWord is the option their file holds when it holds one offered word and nothing else (case, blanks and a final period
// aside) and the question may still take it; else "", and the reply stays words. Run story-1b: a `keep` passed by --file
// settled nothing and the same question came again (L-606IMT).
func offeredWord(s local.Store, q Q, file, id string) string {
	body, err := readReply(s, file)
	if err != nil {
		return "" // saidWrite reads it again and refuses
	}
	word := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(body), "."))
	for _, o := range q.Options {
		if strings.EqualFold(word, o) && optionOffered(q, o, id) == nil {
			return o
		}
	}
	return ""
}

// wordsOnly: a question with offered words, not carried, that no reply chose one of: words settle nothing there.
func (q Q) wordsOnly() bool {
	return (q.Glob != "" || q.Changes != nil) && q.Carried == "" && !slices.ContainsFunc(q.Replies, isOption)
}

// wordsNote says, after words to a question with options and none chosen yet, that they settle nothing, and the way to her option.
// On an ended request no command to give an option is printed: a permission is said to be untouched, a change to stay.
func wordsNote(out io.Writer, q Q, option, id, word string) error {
	var note string
	ended := journal.StateClosed(word)
	switch {
	case ended && q.Glob != "":
		note = "nothing was opened or closed by these words; the answers that hold now: factory free status --task " + id + "; an allow is taken back by deleting its lines in .light-factory/opened.jsonl"
	case ended && q.Changes != nil:
		note = "the changed files stay as they are"
	case ended || option != "" || !q.wordsOnly():
		return nil
	default:
		note = fmt.Sprintf("words settle nothing: show them the offered words (%s) once more, never choose for them, then: factory free said --task %s --question %d --option <the word>", strings.Join(q.Options, ", "), id, q.N)
		if q.Changes != nil {
			note += "; then factory free next --task " + id
		}
		if q.Changes != nil && word == "waiting" {
			note += "; if they choose none: factory free resume --task " + id + " --choice without"
		}
	}
	_, err := fmt.Fprintln(out, note)
	return err
}

// saidWrite is their words read, checked and appended to question n's answer file; split out of saidQuestion for go-cyclo
// (CI: 17 over 15), a pure split. A permission's row is written once the answer is known to fit and before the file, so a
// failed Add leaves the question open.
func saidWrite(s local.Store, rec Record, q Q, option, file string, ended bool) error {
	body, err := "option: "+option, error(nil) // a closed answer is its token, never words from a file
	if ended {
		body = option // nothing acts on it any more, so it is kept as words, never under the mark of an answer code acted on
	}
	if option == "" {
		body, err = readReply(s, file)
		if err == nil && (q.Glob != "" || q.Changes != nil || q.Stop) && isOption(strings.TrimSpace(body)) { // it would read as an option code acted on
			err = errors.New("free: these words begin with `option: `, the answer file's mark of a chosen option; pass an offered word with --option <the word>, or reword the beginning and say it again")
		}
	}
	if err == nil {
		err = replyProblem(body)
	}
	if err == nil {
		err = writeReply(s, rec, q.N, body, func() error {
			if option == "" || q.Glob == "" || ended { // a permission alone is logged
				return nil
			}
			return openPlace(s, rec.ID, q, option)
		})
	}
	return err
}

// asked is the stage's end, read once under no lock (ruling 4): a question nobody has answered holds the next stage -- carried
// when nobody is asked (mode, `without`), else a `waiting` row; replies not yet delivered make one answer turn, and a question
// that turn asks goes round again. No timer: each turn needs a reply. A step with a stop is asked before its form is judged
// (first): there an open question waits for the gate, which parks the step once, with the stop beside it.
func (r *runner) asked(st rows.FreeStage, k int, first bool) error {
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
		case len(open) > 0 && first:
			return nil
		case len(open) > 0 && unattended(rs):
			err = r.carry(rs, st, open)
		case len(open) > 0:
			return r.park(rs, st, k, open)
		case len(pend) == 0:
			return nil
		default:
			return r.answerTurn(st, k, pend)
		}
		if err != nil {
			return err
		}
	}
}

// late: words said to a question whose step has passed, which no brief held yet (the owner's word, 29.12.2026). A permission and a keep-or-undo
// question take offered words alone; a record with a row of an older package does not say what its briefs held.
func late(q Q, rs []Row) bool {
	if q.Glob != "" || q.Changes != nil || !q.behind(rs) ||
		slices.ContainsFunc(kindRows(rs, "stage_start"), func(r Row) bool { return r["replies"] == nil }) {
		return false
	}
	return slices.ContainsFunc(q.Replies[min(taken(q, rs), len(q.Replies)):], func(reply string) bool { return !(q.Stop && isOption(reply)) }) // only a stop offers one
}

// midwork is what a step at work is told of words said to a question of a step already passed.
func midwork(s local.Store, items []rows.Assignment, rec Record, q Q) (string, error) {
	table, err := freeTable(s)
	if err != nil {
		return "", err
	}
	m, n := &maker{items: items}, strconv.Itoa(q.N)
	lasting := m.part("part_lasting", "", map[string]string{"task_id": rec.ID, "n": n})
	text := m.part("part_said_midwork", "", map[string]string{"n": n, "stage": stageLabel(table, q.Stage), "reply": knowledge.Redacted(s, q.Reply), "task": rec.Rel, "lasting": lasting})
	return text, m.err
}

// withMidwork ends the brief of a step that goes on with what the person said since its last one: its worker reads only the file's end.
func (r *runner) withMidwork(rs []Row, text string) (string, error) {
	if _, ok := inFlight(rs); !ok || r.held == nil { // a new step's worker reads its brief whole
		return text, nil
	}
	qs, err := questionsOf(r.s, r.rec, rs)
	if err != nil {
		return "", err
	}
	for _, q := range qs {
		if slices.Contains(r.answers, q.N) || !late(q, rs) {
			continue
		}
		part, err := midwork(r.s, r.items, r.rec, q)
		if err != nil {
			return "", err
		}
		text += "\n\n" + part
		hold(r.held, q)
	}
	return text, nil
}

// partition splits a stage's questions: those nobody has answered, and those with a reply no live session has had yet.
func partition(qs []Q, rs []Row, stage string) (open, pend []Q) {
	closed := slices.ContainsFunc(qs, func(q Q) bool { return q.List && q.Stage == stage && q.Carried != "" }) // no brief goes out over their "close"
	for _, q := range qs {
		switch {
		case !closed && late(q, rs):
			pend = append(pend, q)
		case q.Stage != stage:
		case q.open():
			open = append(open, q)
		// a changes question's answer is no word for a stage, nor is consent at a stop; a carried one was closed by the person
		case q.Reply != "" && q.Carried == "" && !consumed(rs, q) && q.Changes == nil && !q.passed():
			pend = append(pend, q)
		}
	}
	return open, pend
}

// carry closes each open question with a `carried` row: nobody is asked in this mode.
func (r *runner) carry(rs []Row, st rows.FreeStage, open []Q) error {
	for _, q := range open {
		if err := appendRow(r.s, r.rec, carriedRow(rs, st.ID, q.N)); err != nil {
			return err
		}
	}
	return nil
}

// carriedRow closes question n; one a `waiting` row showed the person was not "asked of nobody".
func carriedRow(rs []Row, stage string, n int) Row {
	why := "nobody was asked: unattended"
	if slices.ContainsFunc(kindRows(rs, "waiting"), func(w Row) bool { return holds(w, "open", n) }) {
		why = "the person went on without an answer"
	}
	return Row{"kind": "carried", "n": n, "stage": stage, "why": why}
}

// endWaiting ends a `waiting` whose questions are all replied or carried, when `next` takes the request on (F1: nothing else
// would): a `resumed` row {choice: answered}, written only while that `waiting` is still
// the last state row. It returns the rows as they stand after.
func endWaiting(s local.Store, rec Record, rs []Row) ([]Row, error) {
	i := lastKind(rs, stateKinds...)
	if i < 0 || kindOf(rs[i]) != "waiting" {
		return rs, nil
	}
	if open, err := waitingOpen(s, rec, rs); err != nil || len(open) > 0 {
		return rs, err
	}
	if err := claim(s, rec, stillAt(i, rec.ID), Row{"choice": "answered", "stage": str(rs[i]["stage"])}); err != nil {
		return nil, err
	}
	return readRows(s, rec)
}

// park ends the stage's turn at an unanswered question: it writes `waiting` once, hands the questions to the leading agent word
// for word (part_ask_led), then stops without a gate.
func (r *runner) park(rs []Row, st rows.FreeStage, k int, open []Q) error {
	var nums []int
	for _, q := range open {
		nums = append(nums, q.N)
	}
	at := slices.IndexFunc(open, func(q Q) bool { return q.List })
	// one row per wait: a repeat `next` at the same question hands it again and adds none (F1)
	if i := lastKind(rs, stateKinds...); i < 0 || kindOf(rs[i]) != "waiting" || rs[i]["stage"] != st.ID || num(rs[i], "group") != k {
		row := Row{"kind": "waiting", "stage": st.ID, "group": k, "open": nums}
		if at >= 0 {
			row["list"] = true
		}
		if err := appendRow(r.s, r.rec, row); err != nil {
			return err
		}
	}
	text, err := r.askText(st, open, at)
	_, werr := fmt.Fprintln(r.out, text)
	return errors.Join(err, werr, errHanded)
}

// askText is the print of a wait: the stage's questions, or with the list at `at` the whole answer and then the list, any
// other open question named by its own number so it is not taken for an item of the list.
func (r *runner) askText(st rows.FreeStage, open []Q, at int) (string, error) {
	if at < 0 {
		var all []string
		for _, q := range open {
			all = append(all, fmt.Sprintf("%d. %s", q.N, knowledge.Redacted(r.s, q.Text)))
		}
		return r.render("part_ask_led", "", map[string]string{"stage": st.Label, "questions": strings.Join(all, "\n"), "task_id": r.rec.ID})
	}
	row, err := linesRow(r.items, "part_ask_list", 1)
	if err != nil {
		return "", err
	}
	var others []string
	for _, q := range slices.Delete(slices.Clone(open), at, at+1) {
		head, err := rows.RenderBrief(row.Lines[0], map[string]string{"n": strconv.Itoa(q.N)})
		if err != nil {
			return "", err
		}
		others = append(others, head+"\n"+knowledge.Redacted(r.s, q.Text))
	}
	how, err := r.render("part_done_led", "", nil)
	if err != nil {
		return "", err
	}
	return r.render("part_ask_list", "", map[string]string{"task_id": r.rec.ID, "n": strconv.Itoa(open[at].N), "list": open[at].Text,
		"questions": strings.Join(others, "\n"), "how": how})
}

// partAnswer is question q with their words, as the answer turn hands it to the stage (a row renders it). Words to a permission
// open nothing, so the stage is told to ask again (review t-10912IMT F7: the permission was lost without a word).
func (r *runner) partAnswer(q Q) (string, error) {
	n := strconv.Itoa(q.N)
	lasting, err := r.render("part_lasting", "", map[string]string{"task_id": r.rec.ID, "n": n})
	if err != nil {
		return "", err
	}
	text, err := r.render("part_answer", "", map[string]string{"task_id": r.rec.ID, "n": n, "question": q.askedAs(), "reply": q.Reply, "lasting": lasting})
	if err != nil || q.Glob == "" || !q.wordsOnly() {
		return text, err
	}
	words, err := r.render("part_answer_words", "", map[string]string{"n": n, "options": strings.Join(q.Options, ", ")})
	return text + "\n" + words, err
}

// answerTurn gives the stage their words: a brief file with the answers for the agent (the record files stand for the stage's
// reply, part_answer says so); the next `next` gates. A reply to the list goes to the stage that did the work (W-733IMT).
func (r *runner) answerTurn(st rows.FreeStage, k int, pend []Q) error {
	st, err := r.takerOf(st, pend)
	if err != nil {
		return err
	}
	var parts []string
	for _, q := range pend {
		r.answers = append(r.answers, q.N)
		if q.List {
			continue // the brief holds it (withList), as every later brief of this turn does
		}
		var text string
		if q.Stage != st.ID { // partAnswer speaks of a question the stage asked itself
			text, err = midwork(r.s, r.items, r.rec, q)
		} else {
			text, err = r.partAnswer(q)
		}
		if err != nil {
			return err
		}
		parts = append(parts, text)
	}
	text, err := r.brief(st, k)
	if err != nil {
		return err
	}
	hold(r.held, pend...)
	return r.hand(st, k, r.lastPage(st, k), strings.Join(append([]string{text}, parts...), "\n\n"), r.returned)
}

// takerOf is the stage an answer turn goes to: for a reply to the list (its new turn has its own one return) a flow's step
// that a row's `back` names, else the route's work stage; else st. A route with no work stage and a planner with no plan read
// yet keep st.
func (r *runner) takerOf(st rows.FreeStage, pend []Q) (rows.FreeStage, error) {
	if !slices.ContainsFunc(pend, func(q Q) bool { return q.List }) {
		return st, nil
	}
	r.returned = false // the same stage on a route that ends with its work: the first pass's return is not this turn's
	if i := slices.IndexFunc(r.table, func(t rows.FreeStage) bool { return t.Back != "" }); i >= 0 {
		b, err := r.at(r.table[i].Back)
		return r.table[b], err
	}
	if r.plan == nil {
		return st, nil
	}
	forms, err := r.ran()
	if w, ok := forms[pagescheck.WorkForm]; ok {
		st = w
	}
	return st, err
}

// Lines of the ban_question row by name: the text of each option (the closed answers `said --option` takes), then the words code
// slots in so that no wording lives in code.
const (
	banLineAllow = iota
	banLineDeny
	banLineNone
	banLineMore
	banLineNoRepo
	banLineAny
	banLineBranch
)

var banOptions = []string{banLineAllow: "allow", banLineDeny: "deny"}

// linesRow is the row of kind with its n lines present: code slots them in by number, so a row that is short of one is refused.
func linesRow(items []rows.Assignment, kind string, n int) (rows.Assignment, error) {
	row, ok := rows.FindAssignment(items, kind, "")
	if !ok || len(row.Lines) < n {
		return row, fmt.Errorf("assignments.yaml (C3-2): the %s row needs its %d lines", kind, n)
	}
	return row, nil
}

func banRow(items []rows.Assignment) (rows.Assignment, error) {
	return linesRow(items, "ban_question", banLineBranch+1)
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
		return "", nil, errors.New("free: --ban takes write, with --glob <the files to change, below the project root>")
	case unattended(rs):
		return "", nil, errors.New("free: nobody is asked in this mode, so no change can be allowed; keep the patch under the work folder")
	case numberedQ.MatchString(text): // her one word would answer this place and lose the rest (walk of 23.12.2026)
		return "", nil, errors.New("free: the file of a permission holds no line that starts with a number: the permission itself needs none, and numbered questions go into a file of their own, asked with the same command without --ban and --glob")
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
		return "", nil, errors.New("free: the repository's HEAD here cannot be read, so no change can be allowed on a branch; keep the patch under the work folder")
	}
	if isOnboarding(rs) {
		branch = opened.Any // asked once: her answer at onboarding holds in later requests, whatever their branch
	}
	count := fmt.Sprintf("%d", found.N)
	if found.More {
		count += row.Lines[banLineMore]
	}
	m := &maker{items: items}
	slots := map[string]string{"glob": a["glob"], "branch": branchWords(row, branch), "count": count, "first": cmp.Or(strings.Join(found.First, ", "), row.Lines[banLineNone]),
		"task_id": a["task"], banOptions[banLineAllow]: row.Lines[banLineAllow], banOptions[banLineDeny]: row.Lines[banLineDeny]}
	return text + "\n\n" + m.part("ban_question", "", slots), map[string]any{"options": banOptions, "glob": a["glob"], "branch": branch}, m.err
}

// branchWords is where an answer holds, as a person is shown it: the row's words, never a sentinel.
func branchWords(row rows.Assignment, branch string) string {
	switch branch {
	case opened.None:
		return row.Lines[banLineNoRepo]
	case opened.Any:
		return row.Lines[banLineAny]
	}
	return row.Lines[banLineBranch] + branch
}

// isOption: a reply that is a chosen option, not words.
func isOption(reply string) bool { return strings.HasPrefix(reply, "option: ") }

// optionOffered refuses an option the question did not offer (a question with no glob and branch offers none, whatever an old
// file holds), and a second option (her first stands, her new words go the plain way).
// A question answered in words takes her option after them: words settle nothing, so nothing is overruled (L-606IMT).
func optionOffered(q Q, option, id string) error {
	switch {
	case q.Changes == nil && !q.Stop && (q.Glob == "" || q.Branch == "") || !slices.Contains(q.Options, option):
		return fmt.Errorf("free: question %d offers no option %q (offered: %s); give their words with --file %s, without --option", q.N, option, cmp.Or(strings.Join(q.Options, ", "), "none"), paths.ReplyFile)
	case !q.open() && !q.Stop && (q.Carried != "" || slices.ContainsFunc(q.Replies, isOption)): // at a stop the last reply decides
		return fmt.Errorf("free: question %d is answered already and its first answer stands; pass their new words with factory free said --task %s --question %d --file %s; an allow is taken back by deleting its lines in .light-factory/opened.jsonl", q.N, id, q.N, paths.ReplyFile)
	}
	return nil
}

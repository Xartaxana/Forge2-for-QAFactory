// card: C4-1

package free

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/paths"
	storyrecord "factory/tools/record"
	"factory/tools/rows"
)

// mirror adds to the record what the request's files hold and it lacks. The files stay the first copy, so the next run takes up
// what this one could not write: `ask` says so and goes on, `next` and the gate stop.
func mirror(s local.Store, rec Record) error {
	// one mirror at a time: two `ask` calls of parallel workers would each see the row the other is writing as missing
	return s.Locked("free-"+rec.ID+"-mirror", func() error { return mirrorRows(s, rec) })
}

// rowsAndQuestions is a request's rows and its questions read over them.
func rowsAndQuestions(s local.Store, rec Record) ([]Row, []Q, error) {
	rs, err := readRows(s, rec)
	if err != nil {
		return nil, nil, err
	}
	qs, err := questionsOf(s, rec, rs)
	return rs, qs, err
}

// recordable is words from outside as the story's record can hold them, masked: with no secret in them they stay as written. A
// token on the line after its word shows only when the lines are joined, and the joined form is then the one kept.
func recordable(s local.Store, text string) string {
	kept := knowledge.Redacted(s, strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), string(rune(0)), "")) // no JSON text of a record holds a NUL
	if one := knowledge.OneLine(s, kept); one != strings.Join(strings.Fields(kept), " ") {
		kept = one
	}
	// the record judges its whole text at each write, so words it refuses would stop every later `next`; the second item stands
	// for the rows that follow, where an open `password:` or its quote would find its end. It judges each field alone too, and
	// that refusal is no ErrSecret, so `add` has no second call for it
	row, err := json.Marshal([]string{kept, "'"})
	if err != nil || s.Check(kept) != nil || s.Check(string(row)) != nil || text != "" && strings.TrimSpace(kept) == "" {
		words, err := bugWords(s)
		if err != nil {
			return err.Error() // whoever writes the record has read the row before
		}
		return words[bugNotHeld]
	}
	return kept
}

// Lines of the part_bug_words row by name. The last two are what a row holds in place of words the record refuses: no
// apostrophe there, it could end a quote an earlier row left open.
const (
	bugAsked = iota
	bugReplyHow
	bugUnanswered
	bugUsed
	bugNotYet
	bugNotTaken
	bugNotHeld
	bugNotHeldExit
	bugLineCount
)

// bugWords are the lines of the part_bug_words row.
func bugWords(s local.Store) ([]string, error) {
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return nil, err
	}
	row, err := linesRow(items, "part_bug_words", bugLineCount)
	return row.Lines, err
}

// mirroring is one run of mirror: the request's rows and the record as they stood when it began, and the lines of bugWords.
type mirroring struct {
	s     local.Store
	rec   Record
	rs    []Row
	d     storyrecord.Story
	words []string
}

func mirrorRows(s local.Store, rec Record) error {
	words, err := bugWords(s)
	if err != nil {
		return err
	}
	rs, qs, err := rowsAndQuestions(s, rec)
	if err != nil {
		return err
	}
	d, err := storyRecordOf(s, rec)
	if err != nil {
		return err
	}
	m := mirroring{s, rec, rs, d, words}
	for _, q := range qs {
		if err := m.question(q); err != nil {
			return err
		}
	}
	return m.exits()
}

// sentenceOf is the fixed sentence of a section's rows: it names the place where their words stand.
func (m mirroring) sentenceOf(section string) string {
	if section == "exits" {
		return m.words[bugNotHeldExit]
	}
	return m.words[bugNotHeld]
}

// recordables is the texts of a section's field through recordable, the blank ones left out.
func (m mirroring) recordables(section string, texts []string) (out []string) {
	for _, text := range texts {
		if strings.TrimSpace(text) == "" {
			continue
		}
		if text = recordable(m.s, text); text == m.words[bugNotHeld] {
			text = m.sentenceOf(section)
		}
		out = append(out, text)
	}
	return out
}

// withoutWords puts the fixed sentence in place of every field of a row that holds words from outside.
func (m mirroring) withoutWords(section string, fields map[string]any) {
	sentence := m.sentenceOf(section)
	for _, key := range []string{"blocks", "text", "options", "reply", "option", "why", "problems"} {
		switch fields[key].(type) {
		case string:
			fields[key] = sentence
		case []string:
			fields[key] = []string{sentence}
		}
	}
}

// add writes one row of the factory's, masked; a blank field and an empty list are left out, since the record refuses both.
// Two honest texts side by side can read as one secret, which no check of a text alone sees: a row refused so goes in without its
// words. Any other error (a file fault, a busy record) is returned: the words stay for the next run.
func (m mirroring) add(stage, group, section string, fields map[string]any) (string, error) {
	for key, v := range fields {
		list, isList := v.([]string)
		if !isList {
			list = []string{str(v)}
		}
		switch masked := m.recordables(section, list); {
		case len(masked) == 0:
			delete(fields, key)
		case isList:
			fields[key] = masked
		default:
			fields[key] = masked[0]
		}
	}
	row := []storyrecord.Draft{{Section: section, Fields: fields}}
	ids, err := storyrecord.AddTool(m.s, m.rec.ID, stage, group, row)
	if errors.Is(err, local.ErrSecret) {
		m.withoutWords(section, fields)
		ids, err = storyrecord.AddTool(m.s, m.rec.ID, stage, group, row)
	}
	if err != nil {
		return "", err
	}
	return ids[0], nil
}

// question adds q's row when the record has none, then a row per reply and per carry past those it holds, matched in order.
func (m mirroring) question(q Q) error {
	id, replied, carried := m.held(q.N)
	if id == "" {
		form := "question"
		if q.Bug {
			form = "bug"
		}
		var err error
		id, err = m.add(q.Stage, str(lastStart(m.rs, q.Stage)["group_name"]), "questions",
			map[string]any{"n": strconv.Itoa(q.N), "form": form, "blocks": q.Blocks, "text": q.Text, "options": q.Options})
		if err != nil {
			return err
		}
	}
	var rows []map[string]any
	replies := slices.DeleteFunc(slices.Clone(q.Replies), func(reply string) bool { return reply == "" })
	for _, reply := range replies[min(replied, len(replies)):] {
		field, words := "reply", reply
		if option, chosen := strings.CutPrefix(reply, "option: "); chosen && slices.Contains(q.Options, option) { // else their own words
			field, words = "option", option
		}
		rows = append(rows, map[string]any{"answers": id, field: words})
	}
	carries := slices.DeleteFunc(kindRows(m.rs, "carried"), func(c Row) bool { return num(c, "n") != q.N })
	for _, c := range carries[min(carried, len(carries)):] {
		rows = append(rows, map[string]any{"answers": id, "why": str(c["why"])})
	}
	at := lastStart(m.rs, "")
	for _, fields := range rows {
		if _, err := m.add(str(at["stage"]), str(at["group_name"]), "questions", fields); err != nil {
			return err
		}
	}
	return nil
}

// held is the id of question n's row, "" when there is none, and how many reply rows and carry rows answer it.
func (m mirroring) held(n int) (id string, replied, carried int) {
	for _, row := range m.d.Live("questions") {
		switch {
		case row.Text("n") == strconv.Itoa(n):
			id = row.ID
		case id == "" || row.Text("answers") != id:
		case row.Text("why") != "":
			carried++
		default:
			replied++
		}
	}
	return id, replied, carried
}

// exits adds an `exits` row per `gate` row past those the record holds, matched in order.
func (m mirroring) exits() error {
	have, returns := len(m.d.Live("exits")), map[string]int{}
	for _, row := range m.rs {
		at := fmt.Sprint(str(row["stage"]), "/", num(row, "group"))
		switch kindOf(row) {
		case "gate_return":
			returns[at]++
		case "gate":
			if have--; have < 0 {
				if err := m.exit(row, returns[at]); err != nil {
					return err
				}
			}
			returns[at] = 0
		}
	}
	return nil
}

func (m mirroring) exit(gate Row, returns int) error {
	stage := str(gate["stage"])
	raw, has := gate["problems"]
	problems, read := strs(raw)
	verdict := "stopped"
	if has && (raw == nil || read && len(problems) == 0) { // as overGate reads it: an unread `problems` is never a pass
		verdict = "met"
	} else if gate["went_on"] == true {
		verdict = "went_on"
	}
	group := str(stepRow(m.rs, stage, num(gate, "group"))["group_name"])
	_, err := m.add(stage, group, "exits", map[string]any{"verdict": verdict, "problems": problems, "returns": strconv.Itoa(returns), "rounds": strconv.Itoa(num(gate, "rounds")), "critic": cmp.Or(str(gate["critic"]), "none")})
	return err
}

// lastStart is the last stage_start row, of one stage when it is named; nil when there is none.
func lastStart(rs []Row, stage string) Row {
	for _, row := range slices.Backward(rs) {
		if kindOf(row) == "stage_start" && (stage == "" || row["stage"] == stage) {
			return row
		}
	}
	return nil
}

// aside: a bug-or-not question holds no work; in night, where nobody answers, it is carried as any other.
func (q Q) aside(rs []Row) bool { return q.Bug && modeOf(rs) != "night" }

// bugsGiven is how many replies to bug-or-not question n the briefs delivered: `bug_answer` holds n once per reply.
func bugsGiven(rs []Row, n int) (given int) {
	for _, row := range rs {
		if numbers, _ := row["bug_answer"].([]any); str(row["brief"]) != "" {
			for _, v := range numbers {
				given += btoi(v == any(float64(n)))
			}
		}
	}
	return given
}

// bugEnd is the replies to a bug-or-not question, each with whether a brief delivered it, or still may. The print it goes into
// has no error to return, so a broken row says so there.
func bugEnd(s local.Store, q Q, rs []Row) string {
	words, err := bugWords(s)
	if err != nil {
		return err.Error() + "\n"
	}
	var out strings.Builder
	given, left := bugsGiven(rs, q.N), words[bugNotYet]
	if journal.StateClosed(lastState(rs)) {
		left = words[bugNotTaken]
	}
	for i, reply := range q.Replies {
		used := words[bugUsed]
		if i >= given {
			used = left
		}
		fmt.Fprintf(&out, "%s: %s\n", used, recordable(s, reply))
	}
	return out.String()
}

// bugDoor names the open bug-or-not questions after a door.
func bugDoor(s local.Store, rec Record) (string, error) {
	words, err := bugWords(s)
	if err != nil {
		return "", err
	}
	rs, qs, err := rowsAndQuestions(s, rec)
	var m maker
	var out strings.Builder
	for _, q := range qs {
		if !q.aside(rs) || !q.open() {
			continue
		}
		how := m.fill(words[bugReplyHow], map[string]string{"file": paths.ReplyFile, "task_id": rec.ID, "n": strconv.Itoa(q.N)})
		fmt.Fprintf(&out, "%s\n%d. %s\n%s\n", words[bugAsked], q.N, recordable(s, q.Text), how)
	}
	return out.String(), errors.Join(err, m.err)
}

// bugReplies is the text of the brief's `open_bug` slot: the replies to bug-or-not questions no brief has delivered, whose
// numbers it keeps in r.bugs, and at the last stage the questions still open.
func (r *runner) bugReplies(st leadStage) (string, error) {
	words, err := bugWords(r.s)
	if err != nil {
		return "", err
	}
	rs, qs, err := rowsAndQuestions(r.s, r.rec)
	if err != nil {
		return "", err
	}
	r.bugs = nil
	var m maker
	var parts []string
	for _, q := range qs {
		switch owed := len(q.Replies) - bugsGiven(rs, q.N); {
		case !q.aside(rs):
		case q.open() && r.lastOnRoute(st):
			parts = append(parts, m.fill(words[bugUnanswered], map[string]string{"n": strconv.Itoa(q.N)})+"\n"+recordable(r.s, q.Text))
		case q.Carried == "" && owed > 0:
			q.Text, q.Reply = recordable(r.s, q.Text), recordable(r.s, q.Reply) // this stage did not ask: no secret reaches it
			text, err := r.partAnswer(q)
			if err != nil {
				return "", err
			}
			parts, r.bugs = append(parts, text), append(r.bugs, slices.Repeat([]int{q.N}, owed)...)
		}
	}
	if len(parts) == 0 || m.err != nil {
		return "", m.err
	}
	return "\n" + strings.Join(parts, "\n\n") + "\n", nil
}

// card: C4-1

package free

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/paths"
	storyrecord "factory/tools/record"
)

// errNotMirrored marks a mirror that failed and has said so: `ask` goes on over it, `next` and the gate stop.
var errNotMirrored = errors.New("free: the story's record is not up to date")

// mirror adds to the record what the request's files hold and it lacks, one printed line to out when it cannot. The files stay
// the first copy, so the next run takes up what this one could not write.
func mirror(s local.Store, rec Record, out io.Writer) error {
	// one mirror at a time: two `ask` calls of parallel workers would each see the row the other is writing as missing
	err := s.Locked("free-"+rec.ID+"-mirror", func() error { return mirrorRows(s, rec) })
	if err == nil {
		return nil
	}
	_, werr := fmt.Fprintf(out, "the story's record lacks rows of this request for now (%s); the next factory free next adds them\n", knowledge.OneLine(s, err.Error()))
	if werr != nil {
		return errors.Join(err, werr)
	}
	return fmt.Errorf("%w: %w", errNotMirrored, err)
}

// mirroring is one run of mirror: the request's rows and the record as they stood when it began.
type mirroring struct {
	s   local.Store
	rec Record
	rs  []Row
	d   storyrecord.Story
}

func mirrorRows(s local.Store, rec Record) error {
	rs, err := readRows(s, rec)
	if err != nil {
		return err
	}
	qs, err := questionsOf(s, rec, rs)
	if err != nil {
		return err
	}
	d, err := storyRecordOf(s, rec)
	if err != nil {
		return err
	}
	m := mirroring{s, rec, rs, d}
	for _, q := range qs {
		if err := m.question(q); err != nil {
			return err
		}
	}
	return m.exits()
}

// add writes one row of the factory's, masked; a blank field and an empty list are left out, since the record refuses both.
func (m mirroring) add(stage, group, section string, fields map[string]any) (string, error) {
	for key, v := range fields {
		var masked []string
		list, isList := v.([]string)
		if !isList {
			list = []string{str(v)}
		}
		for _, text := range list {
			if strings.TrimSpace(text) != "" {
				masked = append(masked, knowledge.Redacted(m.s, text))
			}
		}
		switch {
		case len(masked) == 0:
			delete(fields, key)
		case isList:
			fields[key] = masked
		default:
			fields[key] = masked[0]
		}
	}
	ids, err := storyrecord.AddTool(m.s, m.rec.ID, stage, group, []storyrecord.Draft{{Section: section, Fields: fields}})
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
		if option, chosen := strings.CutPrefix(reply, "option: "); chosen {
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
	}
	group := str(stepRow(m.rs, stage, num(gate, "group"))["group_name"])
	_, err := m.add(stage, group, "exits", map[string]any{"verdict": verdict, "problems": problems, "returns": strconv.Itoa(returns), "rounds": "0", "critic": "none"})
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

// bugDoor names the open bug-or-not questions after a door.
func bugDoor(s local.Store, rec Record) (string, error) {
	rs, err := readRows(s, rec)
	if err != nil {
		return "", err
	}
	qs, err := questionsOf(s, rec, rs)
	var out strings.Builder
	for _, q := range qs {
		if !q.aside(rs) || !q.open() {
			continue
		}
		fmt.Fprintf(&out, "Asked about something seen on the product, nothing waits for this; go on. Show them:\n%d. %s\nTheir reply, if one comes: write it word for word to %s, then: factory free said --task %s --question %d --file %s\n",
			q.N, knowledge.Redacted(s, q.Text), paths.ReplyFile, rec.ID, q.N, paths.ReplyFile)
	}
	return out.String(), err
}

// bugReplies is the text of the brief's `open_bug` slot: the replies to bug-or-not questions no brief has delivered, whose
// numbers it keeps in r.bugs, and at the last stage the questions still open.
func (r *runner) bugReplies(st leadStage) (string, error) {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return "", err
	}
	qs, err := questionsOf(r.s, r.rec, rs)
	if err != nil {
		return "", err
	}
	r.bugs = nil
	var parts []string
	for _, q := range qs {
		switch {
		case !q.aside(rs):
		case q.open() && r.lastOnRoute(st):
			parts = append(parts, fmt.Sprintf("Question %d, asked, not answered:\n%s", q.N, knowledge.Redacted(r.s, q.Text)))
		case q.Reply != "" && q.Carried == "" && !consumed(rs, q.N):
			text, err := r.partAnswer(q)
			if err != nil {
				return "", err
			}
			parts, r.bugs = append(parts, text), append(r.bugs, q.N)
		}
	}
	if len(parts) == 0 {
		return "", nil
	}
	return "\n" + strings.Join(parts, "\n\n") + "\n", nil
}

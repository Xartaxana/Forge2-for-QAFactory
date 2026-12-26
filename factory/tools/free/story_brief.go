// card: C4-1

package free

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	storyrecord "factory/tools/record"
	"factory/tools/rows"
)

// Lines of the part_story row by name: the words code slots in.
const (
	storyRecordLine = iota
	storyPageLine
	storyGroupLine
	storyRequiredHead
	storyOptionalHead
	storyNothingLine
	storyLineCount
)

// judged is the stage as its critic reads it: the whole record, findings alone to leave, its critic row for a gate.
func judged(st leadStage) leadStage {
	s := *st.Story
	s.Reads, s.Required, s.Optional = []string{"*"}, []string{"findings"}, []string{}
	st.Story, st.Gate = &s, st.Critic
	return st
}

// storyText is the brief of a story's stage: the stage's performer row, the shared part_story and the language row; with
// r.critic above 0, its critic row and part_critic. The ask, the factory's fault row and the list follow in brief, as for a
// free request.
func (r *runner) storyText(st leadStage, k int) (string, error) {
	kind, part := "performer", "part_story"
	if r.critic > 0 {
		kind, part, st = "critic", "part_critic", judged(st)
	}
	row, ok := rows.FindAssignment(r.items, kind, st.ID)
	if !ok {
		return "", local.PackageDefect("assignments.yaml has no " + kind + " row for the stage " + st.ID)
	}
	slots, err := r.storySlots(st, k)
	if err != nil {
		return "", err
	}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return "", err
	}
	if r.critic > 0 { // a critic takes no reply out of the performer's next brief
		delete(slots, "open_bug")
		r.bugs = nil
	}
	m := &maker{items: r.items}
	text := m.fill(row.Text, r.storyOwn(m, st, row.Text)) + "\n\n" + m.part(part, "", slots) + "\n\n" + m.part("part_language", "", nil)
	if r.critic > 0 {
		return text, m.err
	}
	travels, err := r.travels(m)
	if err != nil {
		return "", err
	}
	text += travels
	if modeOf(rs) != "night" { // the flag it names asks nothing of anyone in night, where the question is carried as any other
		text += "\n\n" + m.part("part_ask_bug", "", map[string]string{"task_id": r.rec.ID})
	}
	return text, m.err
}

// travels tells a performer of the findings still open, by their ids; "" with none.
func (r *runner) travels(m *maker) (string, error) {
	d, err := storyRecordOf(r.s, r.rec)
	found := unsettled(d)
	if err != nil || len(found) == 0 {
		return "", err
	}
	return "\n\n" + m.part("part_travels", "", map[string]string{"ids": idsOf(found), "task_id": r.rec.ID}), nil
}

// storyOwn fills the slots of a stage's own row: only those its text names, for a slot nothing takes is refused.
func (r *runner) storyOwn(m *maker, st leadStage, text string) map[string]string {
	task := map[string]string{"task": r.rec.Rel}
	fillers := map[string]func() string{
		"task":       func() string { return r.rec.Rel },
		"groups_max": func() string { return strconv.Itoa(r.groupsMax()) },
		"runs":       func() string { return m.runsPart(r.rec.Rel, r.led) },
		"proof":      func() string { return m.part("part_proof", "", task) },
		"save_form":  func() string { return m.saveForm("part_save_story", r.rec) },

		"targets_rule": func() string { return m.part("part_targets", "", nil) },
		"scope":        func() string { return r.storyScope(m, st) },
		"test_page":    func() string { return r.table[0].TestPage },
		"view_page":    func() string { return r.table[0].ViewPage },
	}
	own := map[string]string{}
	for name, filler := range fillers {
		if strings.Contains(text, "%("+name+")s") {
			own[name] = filler()
		}
	}
	return own
}

// storyScope is the block of the first stage's list, "" for a story that has none.
func (r *runner) storyScope(m *maker, st leadStage) string {
	d, err := storyRecordOf(r.s, r.rec)
	if err != nil {
		m.err = errors.Join(m.err, err)
		return ""
	}
	p := r.storyPlan(d, st)
	if len(p.Targets) == 0 {
		return ""
	}
	return strings.TrimRight(m.scopeBlock(p.Targets, st.ID, r.rec.Rel, r.led, nil), "\n")
}

// groupsMax is the route's grouped row's; a route with no grouped stage has one group.
func (r *runner) groupsMax() int {
	n := 1
	for _, st := range r.led {
		n = max(n, st.GroupsMax)
	}
	return n
}

// storySlots fills part_story; a slot with nothing to say is empty, never absent.
func (r *runner) storySlots(st leadStage, k int) (map[string]string, error) {
	line, err := linesRow(r.items, "part_story", storyLineCount)
	if err != nil {
		return nil, err
	}
	d, err := storyRecordOf(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	request, err := r.rec.request(r.s)
	if err != nil {
		return nil, err
	}
	f := &fill{maker: &maker{items: r.items}, s: r.s, rec: r.rec, id: st.ID}
	know, _, shown, err := f.knowledge(rolePlanner, false)
	if err != nil {
		return nil, err
	}
	r.shown = shown
	out := map[string]string{"request": request, "task": r.rec.Rel, "task_id": r.rec.ID, "knowledge": know,
		"record": r.recordCommands(f.maker, line, st, d)}
	var errs [5]error
	out["group"], errs[4] = groupSlot(f.maker, line, st, k, r.group, d)
	out["leaves"], errs[0] = r.leaves(f.maker, line, st)
	out["exit"], errs[1] = r.exitText(st)
	out["pages"], errs[2] = r.pageLines(f, line, st)
	out["open_bug"], errs[3] = r.bugReplies(st)
	return out, errors.Join(f.err, errors.Join(errs[:]...))
}

// recordCommands is, per section the stage reads, the command that prints it and its number of live rows, never the rows; for a
// stage that reads none, the line that says so.
func (r *runner) recordCommands(m *maker, line rows.Assignment, st leadStage, d storyrecord.Story) string {
	count := map[string]int{}
	for _, row := range d.Live("") {
		count[row.Section]++
	}
	sections := st.Story.Reads
	if len(sections) == 0 {
		return line.Lines[storyNothingLine]
	}
	if slices.Contains(sections, "*") {
		sections = slices.Sorted(maps.Keys(count))
	}
	var out []string
	for _, name := range sections {
		out = append(out, m.fill(line.Lines[storyRecordLine], map[string]string{"task_id": r.rec.ID, "section": name, "n": strconv.Itoa(count[name])}))
	}
	return strings.Join(out, "\n")
}

// groupSlot is the group of a grouped stage (k above 0) and the ids of its checks, `none` when it has none. The name is the caller's: the brief is made before the stage_start row that would hold it.
func groupSlot(m *maker, line rows.Assignment, st leadStage, k int, name string, d storyrecord.Story) (string, error) {
	if k == 0 {
		return "", nil
	}
	if name == "" {
		return "", fmt.Errorf("free: no group name for group %d of the stage %s, so no brief is made", k, st.ID)
	}
	var ids []string
	for _, c := range d.Live("checks") {
		if c.Empty == "" && groupOf(c) == name {
			ids = append(ids, c.ID)
		}
	}
	return "\n" + m.fill(line.Lines[storyGroupLine], map[string]string{"group": name, "checks": cmp.Or(strings.Join(ids, ", "), "none")}) + "\n", nil
}

// leaves is the form of every section the stage leaves, the required ones first. A tool's section is not offered: a
// performer's row for it is refused.
func (r *runner) leaves(m *maker, line rows.Assignment, st leadStage) (string, error) {
	schema, err := rows.ReadSchema(r.s.Package)
	if err != nil {
		return "", err
	}
	var out []string
	for i, names := range [][]string{st.Story.Required, st.Story.Optional} {
		for _, name := range names {
			if schema.Sections[name].Writer == "tool" {
				continue
			}
			head := m.fill(line.Lines[storyRequiredHead+i], map[string]string{"section": name})
			out = append(out, head+"\n"+schema.SectionForm(name, r.critic > 0))
		}
	}
	return strings.Join(out, "\n\n"), nil
}

// exitText is the text of the stage's gate rows: what each owes and the way to meet it.
func (r *runner) exitText(st leadStage) (string, error) {
	rules, err := pagescheck.ReadGateRules(r.s.Package)
	if err != nil {
		return "", err
	}
	when := "exit"
	if r.critic > 0 {
		when = "critic"
	}
	var out []string
	for _, rule := range pagescheck.Family(rules, st.Gate, when) {
		out = append(out, rule.Debt+" "+rule.Door)
	}
	return strings.Join(out, "\n"), nil
}

// pageLines is, per craft id of the stage, the page's copy in the request's folder and what it gives.
func (r *runner) pageLines(f *fill, line rows.Assignment, st leadStage) (string, error) {
	titles := map[string]string{}
	for _, p := range r.pages {
		titles[p.ID] = p.Title
	}
	var out []string
	for _, id := range st.Story.Craft {
		text, err := f.page(id)
		if err != nil {
			return "", err
		}
		out = append(out, f.fill(line.Lines[storyPageLine], map[string]string{"path": r.rec.Rel + "/pages/" + id + ".md", "title": titles[id], "gives": pagescheck.OutcomeParagraph(text)}))
	}
	return strings.Join(out, "\n"), nil
}

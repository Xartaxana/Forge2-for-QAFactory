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
	storyLineCount
)

// storyText is the brief of a story's stage: the stage's performer row, the shared part_story and the language row. The
// ask, the factory's fault row and the list follow in brief, as for a free request.
func (r *runner) storyText(st leadStage, k int) (string, error) {
	row, ok := rows.FindAssignment(r.items, "performer", st.ID)
	if !ok {
		return "", local.PackageDefect("assignments.yaml has no performer row for the stage " + st.ID)
	}
	slots, err := r.storySlots(st, k)
	if err != nil {
		return "", err
	}
	var own map[string]string
	if strings.Contains(row.Text, "%(groups_max)s") {
		own = map[string]string{"groups_max": strconv.Itoa(r.groupsMax())}
	}
	m := &maker{items: r.items}
	text := m.fill(row.Text, own) + "\n\n" + m.part("part_story", "", slots) + "\n\n" + m.part("part_language", "", nil)
	return text, m.err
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
	d, err := storyrecord.Load(r.s, r.rec.ID)
	if err != nil {
		return nil, fmt.Errorf("free: the story's record cannot be read, so no brief is made (%w); see: factory record load --task %s", err, r.rec.ID)
	}
	request, found, err := r.rec.read(r.s, "request.md")
	if err != nil || !found {
		return nil, fmt.Errorf("brief: request.md of %s: %v", r.rec.Rel, cmpErr(err, "is missing"))
	}
	f := &fill{maker: &maker{items: r.items}, s: r.s, rec: r.rec, id: st.ID}
	// shown, the rows put whole into the brief, goes into the stage_start row once the walk hands it
	know, _, _, err := f.knowledge(rolePlanner, false)
	if err != nil {
		return nil, err
	}
	out := map[string]string{"request": request, "task": r.rec.Rel, "task_id": r.rec.ID, "knowledge": know,
		"record": r.recordCommands(f.maker, line, st, d)}
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	out["group"] = groupSlot(f.maker, line, st, k, rs, d)
	var errs [4]error
	out["leaves"], errs[0] = r.leaves(f.maker, line, st)
	out["exit"], errs[1] = r.exitText(st)
	out["pages"], errs[2] = r.pageLines(f.maker, line, st)
	out["open_bug"], errs[3] = r.bugReplies(st)
	return out, errors.Join(f.err, errors.Join(errs[:]...))
}

// recordCommands is, per section the stage reads, the command that prints it and its number of live rows, never the rows.
func (r *runner) recordCommands(m *maker, line rows.Assignment, st leadStage, d storyrecord.Story) string {
	count := map[string]int{}
	for _, row := range d.Live("") {
		count[row.Section]++
	}
	sections := st.Story.Reads
	if slices.Contains(sections, "*") {
		sections = slices.Sorted(maps.Keys(count))
	}
	var out []string
	for _, name := range sections {
		out = append(out, m.fill(line.Lines[storyRecordLine], map[string]string{"task_id": r.rec.ID, "section": name, "n": strconv.Itoa(count[name])}))
	}
	return strings.Join(out, "\n")
}

// groupSlot is the group of a grouped stage and the ids of its checks. The name is the one the stage_start row of this
// stage and group number holds; a check with no check_group is of the group `all`.
func groupSlot(m *maker, line rows.Assignment, st leadStage, k int, rs []Row, d storyrecord.Story) string {
	name := ""
	for _, row := range kindRows(rs, "stage_start") {
		if st.GroupsMax > 0 && row["stage"] == st.ID && num(row, "group") == k {
			name = str(row["group_name"])
		}
	}
	if name == "" {
		return ""
	}
	var ids []string
	for _, c := range d.Live("checks") {
		if c.Empty == "" && cmp.Or(c.Text("check_group"), "all") == name {
			ids = append(ids, c.ID)
		}
	}
	return "\n" + m.fill(line.Lines[storyGroupLine], map[string]string{"group": name, "checks": strings.Join(ids, ", ")}) + "\n"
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
			out = append(out, head+"\n"+schema.SectionForm(name))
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
	var out []string
	for _, rule := range pagescheck.Family(rules, st.Gate, "exit") {
		out = append(out, rule.Debt+" "+rule.Door)
	}
	if len(out) == 0 {
		return "", local.PackageDefect("gate-rules.yaml has no exit row " + st.Gate + " of the stage " + st.ID)
	}
	return strings.Join(out, "\n"), nil
}

// pageLines is, per craft id of the stage, the page's copy in the request's folder and what it gives.
func (r *runner) pageLines(m *maker, line rows.Assignment, st leadStage) (string, error) {
	ix, err := pagescheck.ReadIndex(r.s.Package)
	if err != nil {
		return "", err
	}
	titles := map[string]string{}
	for _, p := range ix.Pages {
		titles[p.ID] = p.Title
	}
	f := &fill{s: r.s, rec: r.rec}
	var out []string
	for _, id := range st.Story.Craft {
		text, err := f.page(id)
		if err != nil {
			return "", err
		}
		out = append(out, m.fill(line.Lines[storyPageLine], map[string]string{"path": r.rec.Rel + "/pages/" + id + ".md", "title": titles[id], "gives": pagescheck.OutcomeParagraph(text)}))
	}
	return strings.Join(out, "\n"), nil
}

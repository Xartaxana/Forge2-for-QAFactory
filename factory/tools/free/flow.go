// card: L-698CWD

// This file is the walk of a request started by a flow: what stands in place of the planner's Plan, the parts a step is
// handed in turns, and the slots of a step's brief.
package free

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"factory/tools/local"
	story "factory/tools/record" // the tests of this package have a `record` of their own
	"factory/tools/rows"
)

// flowOf is the flow the request was started by, "" for a free request.
func flowOf(rs []Row) string {
	if i := lastKind(rs, "start"); i >= 0 {
		return str(rs[i]["flow"])
	}
	return ""
}

// loadStory is the request's record, or why it cannot be read and the two ways on. An unread record is never an empty one.
func loadStory(s local.Store, rec Record) (story.Story, string) {
	d, err := story.Load(s, rec.ID)
	if err != nil {
		return d, fmt.Sprintf("the story's record cannot be read (%v); see: factory record load --task %s; to end the request: factory free resume --task %s --choice stop", err, rec.ID, rec.ID)
	}
	return d, ""
}

// planOf is the one reader of what the request planned: plan.json, or for a flow the rows of the table and the record.
func planOf(s local.Store, rec Record, rs []Row) (Plan, string) {
	flow := flowOf(rs)
	if flow == "" {
		return readPlan(s.Project, rec.Dir)
	}
	table, err := freeTable(s)
	if err != nil {
		return Plan{}, err.Error()
	}
	d, problem := loadStory(s, rec)
	if problem != "" {
		return Plan{}, problem
	}
	return flowPlan(flow, rows.Walk(table, flow), d), ""
}

// flowPlan fills the Plan a flow has no planner for. A flow tests the product, and its results go where the record says.
func flowPlan(flow string, walk []rows.FreeStage, d story.Story) Plan {
	pl := Plan{Route: flow, TestsProduct: true, Targets: storyTargets(d), TargetsSet: true}
	added := d.Live("added_pages")
	for _, st := range walk {
		if st.Checkers == nil {
			pl.ExecutorPages = withPages(pl.ExecutorPages, portions(st, 0, added))
		}
		for k := range st.Checkers {
			pl.Checks = append(pl.Checks, Check{Pages: withPages(nil, portions(st, k+1, added))})
		}
	}
	for _, row := range d.Live("delivery") {
		if p := row.Text("path"); p != "" {
			pl.Outputs = append(pl.Outputs, p)
		}
	}
	return pl
}

// withPages adds the pages of parts that out does not hold yet.
func withPages(out []string, parts []rows.Portion) []string {
	for _, p := range parts {
		for _, pg := range p.Pages {
			if !slices.Contains(out, pg) {
				out = append(out, pg)
			}
		}
	}
	return out
}

// portions is what flow row st, or its checker k, is handed in turns: the row's core, with the pages the plan added to it in
// the first part. A page added for a checker the row does not have goes to the first.
func portions(st rows.FreeStage, k int, added []story.Item) []rows.Portion {
	core := st.Core
	if k > 0 && k <= len(st.Checkers) {
		core = st.Checkers[k-1].Core
	}
	if len(core) == 0 {
		return nil
	}
	core = slices.Clone(core)
	core[0].Pages = slices.Clone(core[0].Pages)
	for _, row := range added {
		n, _ := row.Fields["checker"].(float64)
		if int(n) < 1 || int(n) > len(st.Checkers) {
			n = 1
		}
		pg := row.Text("page")
		if row.None == "" && row.Text("step") == st.ID && (st.Checkers == nil || int(n) == k) && !slices.Contains(withPages(nil, core), pg) {
			core[0].Pages = append(core[0].Pages, pg)
		}
	}
	return core
}

// storyPlan gives a flow's request its plan from the record, as onboardPlan gives the onboarding its own: no planner runs.
func (r *runner) storyPlan(flow string) error {
	d, problem := loadStory(r.s, r.rec)
	if problem != "" {
		return errors.New("free: " + problem)
	}
	pl := flowPlan(flow, r.table, d)
	r.noPlan, r.plan, r.added = true, &pl, d.Live("added_pages")
	return nil
}

// parts is the one reader of what a step is handed in turns: a flow row's portions, or a free checker's pages, one a part and
// named by the page. Any other stage has none.
func (r *runner) parts(st rows.FreeStage, k int) (out []rows.Portion) {
	if st.Flow != "" {
		return portions(st, k, r.added)
	}
	if k < 1 || r.plan == nil || k > len(r.plan.Checks) {
		return nil
	}
	for _, pg := range r.plan.Checks[k-1].Pages {
		out = append(out, rows.Portion{Moment: pg, Pages: []string{pg}})
	}
	return out
}

// replyDue: the reply to this part is asked for. A free checker owes one a page; a flow's step owes none for its last part,
// since nobody reads it.
func (r *runner) replyDue(st rows.FreeStage, k, page int) bool {
	return page < len(r.parts(st, k)) || k > 0 && st.Flow == ""
}

// turns is where the replies of one step or checker stand, and the names of its parts in order.
type turns struct {
	file  string
	k     int
	names []string
}

func (r *runner) turns(st rows.FreeStage, k int) turns {
	of := turns{file: saidFile(k), k: k}
	if k == 0 {
		of.file = "checks/" + st.ID + ".said.md"
	}
	for _, p := range r.parts(st, k) {
		of.names = append(of.names, p.Moment)
	}
	return of
}

// performerID is the performer row of a brief: a flow's checkers have each their own text, under the checker's id.
func performerID(st rows.FreeStage, k int) string {
	if st.Flow != "" && k > 0 {
		return st.Checkers[k-1].ID
	}
	return st.ID
}

// flowSlots fills the slots of a flow row's brief; what the performer reads of the record he loads himself.
func (r *runner) flowSlots(st rows.FreeStage, k int) (map[string]string, error) {
	row, found := rows.FindAssignment(r.items, "performer", performerID(st, k))
	if !found {
		return nil, fmt.Errorf("brief: no performer row for %s", performerID(st, k))
	}
	request, err := requestText(r.s, r.rec)
	if err != nil {
		return nil, err
	}
	schema, err := rows.ReadSchema(r.s.Package)
	if err != nil {
		return nil, err
	}
	f := &fill{maker: &maker{items: r.items}, s: r.s, rec: r.rec, id: st.ID, plan: r.plan, held: []map[string]any{r.held}}
	know, _, err := f.knowledge(roleExecutor, false)
	if err != nil {
		return nil, err
	}
	said, err := f.questions()
	if err != nil {
		return nil, err
	}
	core, err := r.core(f, st, k)
	if err != nil {
		return nil, err
	}
	f.out = map[string]string{"request": request, "task": r.rec.Rel, "task_id": r.rec.ID, "language": f.part("part_language", "", nil), "knowledge": know,
		"minutes": strconv.Itoa(rows.STAGE_MINUTES), "core": core, "form": schema.Form(st.ID), "said": said, "targets": targetLines(r.plan.Targets), "id": "", "checker": ""}
	if k > 0 {
		f.out["id"], f.out["checker"] = strconv.Itoa(k), st.Checkers[k-1].Label
	}
	f.shared(row.Text)
	return onlyNamed(row.Text, f.out), f.err
}

// onlyNamed drops the slots a row does not name; one it names and nobody fills is rows.RenderBrief's error.
func onlyNamed(text string, slots map[string]string) map[string]string {
	for name := range slots {
		if !strings.Contains(text, "%("+name+")") {
			delete(slots, name)
		}
	}
	return slots
}

// core is the pages of a brief: the first part's whole, and once parts were handed their files' names alone, since the
// worker that lives has read them and a fresh one opens them.
func (r *runner) core(f *fill, st rows.FreeStage, k int) (string, error) {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return "", err
	}
	seen := 0
	for _, row := range kindRows(rs, "stage_start") {
		if row["stage"] == st.ID && num(row, "group") == k {
			seen = max(seen, num(row, "page"))
		}
	}
	parts := r.parts(st, k)
	if seen == 0 {
		blocks, err := f.pageBlocks(parts[0].Pages)
		return strings.Join(blocks, "\n\n"), err
	}
	var names []string
	for _, pg := range withPages(nil, parts[:min(seen, len(parts))]) {
		names = append(names, "`"+r.rec.Rel+"/pages/"+pg+".md`")
	}
	return strings.Join(names, "\n"), nil
}

// card: L-430PKP (task t-10656LOQ, node N4 PAGE of the dashboard free cut, C4-6, L-10)

package dashboard

import (
	"cmp"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"factory/tools/knowledge"
	"factory/tools/local"
)

// folder is the one place the dashboard writes (`dashboard.place`); every file it makes is inside it.
const folder = "dashboard"

// config is data/dashboard.yaml: the view rows, the limits, the currency signs and the labels by language (JSON syntax).
type config struct {
	Rows   []struct{ ID string }        `json:"rows"`
	Limits map[string]int64             `json:"limits"`
	Signs  map[string]string            `json:"signs"`
	Labels map[string]map[string]string `json:"labels"`
}

// readLimits are the limit keys this page reads: a missing one is refused, never a silent 0 (every gap would count as waiting).
var readLimits = []string{"active_gap_s", "human_wait_cap_s"}

func loadConfig(pkg string) (config, error) {
	var c config
	root, err := os.OpenRoot(filepath.Join(pkg, "data"))
	if err != nil {
		return c, err
	}
	found, err := local.PackageData(root, "dashboard.yaml", &c)
	err = errors.Join(err, root.Close())
	if err == nil && !found {
		err = errors.New("dashboard.yaml is absent from the package")
	}
	for _, k := range readLimits {
		if err == nil && c.Limits[k] <= 0 {
			err = fmt.Errorf("limit %s is missing or not positive", k)
		}
	}
	return c, err
}

// folderState is the one look at the dashboard folder, for place and Build alike: a link or a file where the folder belongs is
// refused (a read through os.Root follows a linked folder, review t-10659LOQ F11).
func folderState(s local.Store) (exists bool, err error) {
	info, err := os.Lstat(filepath.Join(s.Work, folder))
	switch {
	case err == nil && !info.IsDir():
		return false, fmt.Errorf("%s is a link or not a folder", folder)
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	}
	return false, err
}

// place makes the folder's own `.gitignore` `*` in the same move as the folder, whatever the project's VCS: the project folder
// can sit below a git top level, and the page holds money (review t-10659LOQ F2). The folder is the one place the dashboard writes;
// a `.gitignore` the person deleted from an existing folder stays deleted.
func place(s local.Store) error {
	if exists, err := folderState(s); err != nil || exists {
		return err
	}
	return s.Create(folder+"/.gitignore", []byte("*\n"))
}

// text is the label table of the page.
type text map[string]string

func (t text) f(key string, a ...any) string {
	f, ok := t[key]
	if !ok {
		return key // a missing label shows its key: visible, never blank
	}
	if len(a) == 0 {
		return f
	}
	return fmt.Sprintf(f, a...)
}

type tbl struct {
	Title string
	Head  []string
	Rows  []trow
}
type trow struct {
	Cells []string
	Sub   bool
	Wide  bool // one cell across the whole row (the tail sub-line)
}
type view struct {
	ID, Title string
	Notes     []string
	Tables    []tbl
}

// Page is what the template renders.
type Page struct {
	Title, Built string
	Refresh      string // the button's label
	RefreshOff   string // the line a snapshot shows where a refresh cannot run (opened as a file, or the fetch failed)
	Notes        []string
	Views        []view
}

// builder holds one build's inputs.
type builder struct {
	t      text
	c      config
	cap    Captured
	loaded Loaded
	spans  map[string]interval // each request's active interval by rowKey
	// members is the set every view groups (rows, then unmeasured units); the maps are what a unit's keys read.
	members  []member
	spanIDs  map[string]bool
	launched map[string]bool
	stagesOf map[string][]string // session|request -> the launch's stages
}

// Build captures and renders the page; now is its `built` time. A page is built from what is readable: every gap is a named
// word on it, never a refusal. A folder that is a link or not a folder is refused here, whoever calls (review t-10659LOQ F11).
func Build(s local.Store, now time.Time) ([]byte, error) {
	if _, err := folderState(s); err != nil {
		return nil, err
	}
	c, err := loadConfig(s.Package)
	if err != nil {
		return nil, fmt.Errorf("package data dashboard.yaml: %w", err)
	}
	b := &builder{c: c, t: text(c.Labels["en"])}
	notes := b.language(s)
	b.loaded = Load(filepath.Join(s.Package, "data", "rates.yaml"), filepath.Join(s.Work, folder, "rates.yaml"))
	b.cap = Capture(s, b.loaded.Rates, "")
	b.index()
	b.timelines()
	build := map[string]func() view{
		"summary": b.summary, "by_ticket": b.byTicket, "by_agent_launch": b.byAgent, "by_model": b.byModel, "by_day": b.byDay,
		"token_composition": b.composition, "top_tools": b.topTools, "human_wait": b.wait, "warnings": b.warnings,
	}
	p := Page{Title: b.t.f("page"), Built: b.t.f("built") + " " + now.UTC().Format(time.RFC3339), Notes: notes,
		Refresh: b.t.f("refresh"), RefreshOff: b.t.f("refresh_off", s.RedactText(shownPlace(s)))}
	for _, r := range c.Rows {
		fn, ok := build[r.ID]
		if !ok {
			return nil, fmt.Errorf("package data dashboard.yaml: view %q has no builder", r.ID)
		}
		v := fn()
		v.ID, v.Title = r.ID, b.t.f("title_"+r.ID)
		p.Views = append(p.Views, v)
	}
	var out strings.Builder
	if err := pageTemplate.Execute(&out, p); err != nil {
		return nil, err
	}
	return []byte(out.String()), nil
}

// shownPlace is the page's place as a person reads it: relative to the project root, slash-separated (RULES Delivery). cmd.go::page prints
// the same text and builds it the same way (it cannot call this one: outside this card's owns, see the hand-back).
func shownPlace(s local.Store) string {
	where := filepath.Join(s.Work, folder, "index.html")
	if rel, err := filepath.Rel(s.Project, where); err == nil {
		where = rel
	}
	return filepath.ToSlash(where)
}

// language reads doc_language through knowledge.Value: the page holds English labels only, so a set other value and an unset
// key are each named in one line (axis 10), `en` none. An unset key names the row's own absent_means.
func (b *builder) language(s local.Store) []string {
	v, set, absent, err := knowledge.Value(s, "doc_language")
	switch {
	case err != nil:
		return []string{b.t.f("lang_unread", s.RedactText(err.Error()))}
	case !set:
		return []string{b.t.f("lang_absent", absent)}
	case v != "en":
		return []string{b.t.f("lang_other", s.RedactText(v))}
	}
	return nil
}

// ---- number words

func money(t Total, signs map[string]string, tt text) string {
	var parts []string
	for _, cur := range slices.Sorted(maps.Keys(t.Money)) {
		sign := cur + " "
		if sg, ok := signs[strings.ToLower(cur)]; ok { // a data key is lower case (local.DecodeJSON)
			sign = sg
		}
		lo, hi := t.Money[cur][0], t.Money[cur][1]
		if lo.Cmp(hi) == 0 {
			parts = append(parts, sign+Amount(lo))
		} else {
			parts = append(parts, sign+Amount(lo)+" to "+sign+Amount(hi))
		}
	}
	var why []string
	for _, w := range t.Why {
		why = addOnce(why, w)
	}
	switch {
	case len(parts) == 0 && len(why) > 0:
		return tt.f("unmeasured", strings.Join(why, "; "))
	case len(parts) == 0:
		return tt.f("none")
	case len(why) > 0:
		return strings.Join(parts, ", ") + " (" + tt.f("incomplete", strings.Join(why, "; ")) + ")"
	}
	return strings.Join(parts, ", ")
}

// ---- the set every view groups

// unknownKey is the group of a unit whose key a view cannot know; noTicket is the request key of a row outside every request.
const (
	unknownKey = "unknown"
	noTicket   = ""
)

// member is one element of the set every view groups: a measured row, or (row nil) an unmeasured unit with its request,
// session and stage as known. An unmeasured unit is never a side list joined to the rows by a matcher: a view grouped by a key
// the unit has no match on would forget it (reviews t-10659LOQ F1, t-10662LOQ R1; ruling L-532LOQ 1).
type member struct {
	row  *Row
	unit Unmeasured
}

func (m member) session() string {
	if m.row != nil {
		return m.row.Session
	}
	return m.unit.Session
}

// group is the members under one key: the measured rows and the lines of the units. A unit with no row at all (an unfound
// session, a killed launch, an absent child file) marks every sum it is a member of: an unknown is never a known 0 (AR-27, AR-28).
type group struct {
	rows []Row
	why  []string
}

// with is the union of two groups (a ticket of several requests, the sums of a whole grouping): a unit in both is one line.
func (g group) with(o group) group {
	g.rows = slices.Concat(g.rows, o.rows)
	for _, w := range o.why {
		g.why = addOnce(g.why, w)
	}
	return g
}

// unitsOnly is a group that holds no measured row and at least one unit: its count and time are unknown, never 0 and 0s.
func (g group) unitsOnly() bool { return len(g.rows) == 0 && len(g.why) > 0 }

// groups is the one builder of every table: each member goes under each key key gives it (a row of two Task calls is two uses);
// a unit with no key goes under unknownKey of that view, a row with none is outside the view (ruling L-532LOQ 1, 2).
func groups(members []member, key func(member) []string) map[string]group {
	out := map[string]group{}
	for _, m := range members {
		keys := key(m)
		if m.row == nil && len(keys) == 0 {
			keys = []string{unknownKey}
		}
		for _, k := range keys {
			g := out[k]
			if m.row != nil {
				g.rows = append(g.rows, *m.row)
			} else {
				g.why = addOnce(g.why, m.unit.Line())
			}
			out[k] = g
		}
	}
	return out
}

// merged is the union of every group of a view: the sums a grouping adds up to (P18 a).
func merged(by map[string]group) (all group) {
	for _, k := range slices.Sorted(maps.Keys(by)) {
		all = all.with(by[k])
	}
	return all
}

// index makes the member set, rows first, and the facts the keys of a unit read: the requests with a span, the launched
// sessions and the stages of each launch by session and request.
func (b *builder) index() {
	b.spanIDs, b.launched, b.stagesOf = map[string]bool{}, map[string]bool{}, map[string][]string{}
	for _, sp := range b.cap.Spans {
		b.spanIDs[sp.Journal.ID] = true
	}
	for _, st := range b.cap.Stages {
		b.launched[st.Session] = true
		b.stagesOf[st.Session+"|"+st.Request] = addOnce(b.stagesOf[st.Session+"|"+st.Request], st.Stage)
	}
	rows := b.cap.Rows()
	for i := range rows {
		b.members = append(b.members, member{row: &rows[i]})
	}
	for _, u := range b.cap.Unmeasured {
		b.members = append(b.members, member{unit: u})
	}
}

// whole is the group of the page's own sums: every member.
func (b *builder) whole() group {
	return groups(b.members, func(member) []string { return []string{"all"} })["all"]
}

// request is the ticket-view key of a request id: a request with no span is `no ticket`, as the capture labels its rows.
func (b *builder) request(id string) string {
	if b.spanIDs[id] {
		return id
	}
	return noTicket
}

// ticketKeys: a row's request; a unit's request, else the requests its session started and `no ticket` (a caller session's
// rows outside a span are no-ticket rows); else unknown.
func (b *builder) ticketKeys(m member) []string {
	if m.row != nil {
		return []string{m.row.Request}
	}
	if m.unit.Request != "" {
		return []string{b.request(m.unit.Request)}
	}
	var keys []string
	if started := b.cap.Started[m.unit.Session]; len(started) > 0 {
		for _, id := range started {
			keys = addOnce(keys, b.request(id))
		}
		keys = addOnce(keys, noTicket)
	}
	return keys
}

// agentKeys: a row's agent; a unit's, the chain kind its rows would carry, set by its producer (P18 a: each main chain, child
// file and launch; re-review t-10678LOQ F1), else unknown.
func agentKeys(m member) []string {
	if m.row != nil {
		return []string{m.row.Agent}
	}
	if m.unit.Agent != "" {
		return []string{m.unit.Agent}
	}
	return nil
}

// launchKeys: the launch row of a row; of a unit, the launch of its session and request at its stage, every stage of that
// launch when its stage is not known; a stage no launch row names is unknown.
func (b *builder) launchKeys(m member) []string {
	if m.row != nil {
		return []string{launchKey(m.row.Request, m.row.Stage, m.row.Session)}
	}
	var keys []string
	for _, stage := range b.stagesOf[m.unit.Session+"|"+m.unit.Request] {
		if m.unit.Stage == "" || m.unit.Stage == stage {
			keys = append(keys, launchKey(m.unit.Request, stage, m.unit.Session))
		}
	}
	return keys
}

func launchKey(request, stage, session string) string { return request + "|" + stage + "|" + session }

// rowKeys is the key of a view a unit cannot know (model, day, tool): a unit goes under unknown.
func rowKeys(of func(Row) []string) func(member) []string {
	return func(m member) []string {
		if m.row == nil {
			return nil
		}
		return of(*m.row)
	}
}

func sessionKeys(m member) []string {
	if s := m.session(); s != "" {
		return []string{s}
	}
	return nil
}

func (b *builder) total(g group) Total {
	t := Money(g.rows)
	t.Why = append(t.Why, g.why...)
	return t
}

func (b *builder) price(g group) string {
	if b.loaded.Why != "" {
		return b.t.f("unmeasured", b.loaded.Why)
	}
	return money(b.total(g), b.c.Signs, b.t)
}

func (b *builder) tokens(g group) string {
	sum, unknown := SumTokens(g.rows)
	var parts []string
	if !g.unitsOnly() { // no row and an unmeasured part is not a known 0
		for _, k := range kinds {
			if !slices.Contains(unknown, k) {
				parts = append(parts, fmt.Sprintf("%s %d", k, sum[k]))
			}
		}
	}
	if len(unknown) > 0 {
		parts = append(parts, b.t.f("tokens_unknown", strings.Join(unknown, ", ")))
	}
	if len(g.why) > 0 {
		parts = append(parts, b.t.f("tokens_unknown", strings.Join(g.why, "; ")))
	}
	return strings.Join(parts, ", ")
}

// complete is the word of one row's completeness: every part of its sums measured, or not.
func (b *builder) complete(g group) string {
	_, unknown := SumTokens(g.rows)
	if len(g.why) > 0 || len(unknown) > 0 || len(Money(g.rows).Why) > 0 || b.loaded.Why != "" {
		return b.t.f("not_complete")
	}
	return b.t.f("complete")
}

// interval is the stretch of active time one request adds.
type interval struct{ from, to time.Time }

func rowKey(r Row) string { return r.File + "|" + r.Req.At + "|" + r.Req.Key }

type timed struct {
	row Row
	at  time.Time
}

// timelines gives each request its active interval on its own file's timeline: the gap to the previous model request of the
// same file (record times other than requests reach the page in N4b: re-review t-10662LOQ R6), capped at active_gap_s, so a
// gap over the cap adds the cap (1b section 2 TIME; review t-10659LOQ F3). A file's first request adds nothing; a request
// with no parsable time has no interval.
func (b *builder) timelines() {
	byFile := map[string][]timed{}
	for _, r := range b.cap.Rows() {
		if at, ok := parse(r.Req.At); ok {
			byFile[r.File] = append(byFile[r.File], timed{r, at})
		}
	}
	limit := time.Duration(b.c.Limits["active_gap_s"]) * time.Second
	b.spans = map[string]interval{}
	for _, rows := range byFile {
		// by the parsed time, never the text: `09Z` sorts after `09.500Z` as text, and an offset misorders by hours (R5)
		slices.SortStableFunc(rows, func(x, y timed) int { return x.at.Compare(y.at) })
		for i, r := range rows {
			from := r.at
			if i > 0 {
				from = r.at.Add(-min(r.at.Sub(rows[i-1].at), limit))
			}
			b.spans[rowKey(r.row)] = interval{from, r.at}
		}
	}
}

// active is the union of the rows' intervals: a ticket's time is the union over its rows, so overlapping files count once.
func (b *builder) active(rows []Row) time.Duration {
	var all []interval
	for _, r := range rows {
		if iv, ok := b.spans[rowKey(r)]; ok {
			all = append(all, iv)
		}
	}
	slices.SortFunc(all, func(x, y interval) int { return x.from.Compare(y.from) })
	var total time.Duration
	var end time.Time
	for _, iv := range all {
		from := iv.from
		if from.Before(end) {
			from = end
		}
		if iv.to.After(from) {
			total += iv.to.Sub(from)
		}
		if iv.to.After(end) {
			end = iv.to
		}
	}
	return total
}

func dur(d time.Duration) string { return d.Round(time.Second).String() }

// count is a group's number of model requests: unknown for a group of units alone, by the rule tokens follows (ruling L-532LOQ 3).
func (b *builder) count(g group) string {
	if g.unitsOnly() {
		return b.t.f("unknown")
	}
	return b.partly(fmt.Sprint(len(g.rows)), g)
}

// partly is one rule for a figure with an unknown share, in count and active time alike: the figure plus every share it lacks
// named, `<figure> (unknown: <line>)`; with no figure the names alone (re-review t-10678LOQ F3: a unit beside a figure is named
// as an untimed request is; the card: an unmeasured part marks every sum it belongs to).
func (b *builder) partly(figure string, g group, gaps ...string) string {
	if len(g.why) > 0 {
		gaps = append(slices.Clone(gaps), b.t.f("tokens_unknown", strings.Join(g.why, "; ")))
	}
	switch {
	case len(gaps) == 0:
		return figure
	case figure == "":
		return strings.Join(gaps, "; ")
	}
	return figure + " (" + strings.Join(gaps, "; ") + ")"
}

// activeCell is a group's active time, unknown for a group of units alone (ruling L-532LOQ 3); a request with no parsable time
// has no interval, so its share is named, never a silent 0s: alone the name, beside timed requests the figure plus the name.
func (b *builder) activeCell(g group) string {
	if g.unitsOnly() {
		return b.t.f("unknown")
	}
	untimed := 0
	for _, r := range g.rows {
		if _, ok := b.spans[rowKey(r)]; !ok {
			untimed++
		}
	}
	if untimed == 0 {
		return b.partly(dur(b.active(g.rows)), g)
	}
	figure := ""
	if untimed < len(g.rows) {
		figure = dur(b.active(g.rows))
	}
	return b.partly(figure, g, b.t.f("untimed", untimed))
}

// cells is one measure line: model requests, active time, tokens, price and completeness of a group.
func (b *builder) cells(label string, g group) []string {
	return []string{label, b.count(g), b.activeCell(g), b.tokens(g), b.price(g), b.complete(g)}
}

func (b *builder) head(first string) []string {
	return []string{b.t.f(first), b.t.f("col_requests"), b.t.f("col_active"), b.t.f("col_tokens"), b.t.f("col_price"), b.t.f("col_complete")}
}

// ---- views

func (b *builder) summary() view {
	all := b.whole()
	t := tbl{Head: []string{b.t.f("col_measure"), b.t.f("col_value")}}
	add := func(k, v string) { t.Rows = append(t.Rows, trow{Cells: []string{b.t.f(k), v}}) }
	add("sum_requests", fmt.Sprint(len(b.cap.Spans)))
	add("sum_rows", b.count(all))
	add("sum_active", b.activeCell(all))
	add("col_waiting", b.t.f("wait_why"))
	add("sum_tokens", b.tokens(all))
	add("sum_price", b.price(all))
	add("sum_tariff", b.tariff(all))
	// P18 (a): request rows + no ticket = by agent = by session.
	ways := []struct {
		key string
		g   group
	}{{"sum_by_ticket", merged(groups(b.members, b.ticketKeys))}, {"sum_by_agent", merged(groups(b.members, agentKeys))},
		{"sum_by_session", merged(groups(b.members, sessionKeys))}}
	same := true
	for _, x := range ways {
		add(x.key, fmt.Sprintf("%s, %s", b.count(x.g), b.price(x.g)))
		same = same && len(x.g.rows) == len(all.rows) && b.price(x.g) == b.price(all)
	}
	verdict := b.t.f("differ")
	switch {
	case b.complete(all) != b.t.f("complete"):
		verdict = b.t.f("not_compared") // a sum with an unknown part is never said to agree
	case same:
		verdict = b.t.f("agree")
	}
	add("sum_same", verdict)
	return view{Tables: []tbl{t}}
}

// tariff names the dates of the rate rows behind a price, and what the price is.
func (b *builder) tariff(g group) string {
	if b.loaded.Why != "" {
		return b.t.f("unmeasured", b.loaded.Why)
	}
	dates := b.total(g).Dates
	if len(dates) == 0 {
		return b.t.f("none")
	}
	return b.t.f("tariff", strings.Join(dates, ", "))
}

func (b *builder) byTicket() view {
	t := tbl{Head: append([]string{b.t.f("col_ticket"), b.t.f("col_state")}, b.head("col_request")[1:]...)}
	by := groups(b.members, b.ticketKeys)
	line := func(first, state string, g group, sub bool) {
		t.Rows = append(t.Rows, trow{Cells: append([]string{first, state}, b.cells("", g)[1:]...), Sub: sub})
	}
	var order []string
	spans := map[string][]*Span{}
	for _, sp := range b.cap.Spans {
		if _, ok := spans[sp.Journal.Ticket]; !ok {
			order = append(order, sp.Journal.Ticket)
		}
		spans[sp.Journal.Ticket] = append(spans[sp.Journal.Ticket], sp)
	}
	for _, ticket := range order {
		var all group
		for _, sp := range spans[ticket] {
			all = all.with(by[sp.Journal.ID])
		}
		line(ticket, "", all, false)
		for _, sp := range spans[ticket] {
			g := by[sp.Journal.ID]
			line(sp.Journal.ID, sp.End, g, true)
			if tail := (group{tailOf(g.rows), g.why}); len(tail.rows) > 0 {
				t.Rows = append(t.Rows, trow{Cells: []string{b.t.f("tail", len(tail.rows), b.tokens(tail), b.price(tail))}, Sub: true, Wide: true})
			}
		}
	}
	line(b.t.f("no_ticket"), "", by[noTicket], false)
	if g, ok := by[unknownKey]; ok {
		line(b.t.f("unknown"), "", g, false)
	}
	return view{Tables: []tbl{t}}
}

func tailOf(rows []Row) (tail []Row) {
	for _, r := range rows {
		if r.Tail {
			tail = append(tail, r)
		}
	}
	return tail
}

func (b *builder) byAgent() view {
	return view{Tables: []tbl{b.grouped(b.t.f("tbl_agents"), "col_agent", b.members, agentKeys), b.launches()}}
}

// launches is the launch table: the members of the launched sessions by launch, a launch row per journal stage, and the units
// whose launch is not known under unknown; a caller session is not a launch.
func (b *builder) launches() tbl {
	t := tbl{Title: b.t.f("tbl_launches"), Head: []string{b.t.f("col_request"), b.t.f("col_stage"), b.t.f("col_session"),
		b.t.f("col_requests"), b.t.f("col_tokens"), b.t.f("col_price"), b.t.f("col_duration"), b.t.f("col_second_sum")}}
	var launched []member
	for _, m := range b.members {
		if b.launched[m.session()] {
			launched = append(launched, m)
		}
	}
	by := groups(launched, b.launchKeys)
	row := func(request, stage, session, duration, second string, g group) {
		tokens, price := b.tokens(g), b.price(g)
		if len(g.rows) == 0 && len(g.why) == 0 {
			tokens, price = "", ""
		}
		t.Rows = append(t.Rows, trow{Cells: []string{request, stage, session, b.count(g), tokens, price, duration, second}})
	}
	for _, st := range b.cap.Stages {
		row(st.Request, st.Stage, st.Session, fmt.Sprintf("%.0f s", st.DurationS), b.second(st.Session, st.Request),
			by[launchKey(st.Request, st.Stage, st.Session)])
	}
	if g, ok := by[unknownKey]; ok {
		row(b.t.f("unknown"), "", "", "", "", g)
	}
	return t
}

// second is the second sum of a launched session's request (capture's Recon).
func (b *builder) second(session, request string) (verdict string) {
	for _, r := range b.cap.Recon {
		if r.Session == session && r.Request == request {
			verdict = r.Verdict
		}
	}
	return verdict
}

// grouped is one table of a view by one key over the given members, keys in order: agents, model and day.
func (b *builder) grouped(title, col string, members []member, key func(member) []string) tbl {
	t := tbl{Title: title, Head: b.head(col)}
	by := groups(members, key)
	for _, k := range slices.Sorted(maps.Keys(by)) {
		t.Rows = append(t.Rows, trow{Cells: b.cells(k, by[k])})
	}
	return t
}

func (b *builder) byModel() view {
	return view{Tables: []tbl{b.grouped("", "col_model", b.members, rowKeys(func(r Row) []string { return []string{cmp.Or(r.Req.Model, unknownKey)} }))}}
}
func (b *builder) byDay() view {
	return view{Tables: []tbl{b.grouped("", "col_day", b.members, rowKeys(func(r Row) []string { return []string{dayOf(r.Req.At)} }))}}
}

// incomplete is the note of a view whose figures leave units out of reach (composition, top tools): every unit's line.
func (b *builder) incomplete(all group) []string {
	if len(all.why) == 0 {
		return nil
	}
	return []string{b.t.f("incomplete", strings.Join(all.why, "; "))}
}

func (b *builder) composition() view {
	all := b.whole()
	sum, unknown := SumTokens(all.rows)
	t := tbl{Head: []string{b.t.f("col_kind"), b.t.f("col_count")}}
	for _, k := range kinds {
		n := fmt.Sprint(sum[k])
		if all.unitsOnly() { // no row and an unmeasured part is not a known 0, by the rule tokens follows (re-review t-10678LOQ F2)
			n = b.t.f("unknown")
		}
		if slices.Contains(unknown, k) {
			n += " (" + b.t.f("tokens_unknown", k) + ")"
		}
		t.Rows = append(t.Rows, trow{Cells: []string{k, n}})
	}
	t.Rows = append(t.Rows, trow{Cells: []string{b.t.f("hot_share"), b.hotShare(all, sum, unknown)}})
	return view{Notes: b.incomplete(all), Tables: []tbl{t}}
}

// hotShare is the cache_read share of the prompt tokens (price.go promptKinds); any unknown part makes it unknown.
func (b *builder) hotShare(g group, sum map[string]int64, unknown []string) string {
	var gap []string
	for _, k := range promptKinds {
		if slices.Contains(unknown, k) {
			gap = append(gap, k)
		}
	}
	gap = append(gap, g.why...)
	prompt := promptTokens(sum)
	switch {
	case len(gap) > 0:
		return b.t.f("tokens_unknown", strings.Join(gap, "; "))
	case prompt == 0:
		return b.t.f("none")
	}
	tenths := sum["cache_read"] * 1000 / prompt
	return fmt.Sprintf("%d.%d%%", tenths/10, tenths%10)
}

// topTools is the ten most used tools; the units' tools are not known, so their group stays below the ten as unknown and the
// view carries the composition's note (ruling L-532LOQ 2).
func (b *builder) topTools() view {
	by := groups(b.members, rowKeys(func(r Row) []string { return r.Req.Tools }))
	unknown, hasUnknown := by[unknownKey]
	delete(by, unknownKey)
	uses := func(name string) int { return len(by[name].rows) }
	names := slices.Collect(maps.Keys(by))
	sort.Slice(names, func(i, j int) bool {
		return uses(names[i]) > uses(names[j]) || uses(names[i]) == uses(names[j]) && names[i] < names[j]
	})
	t := tbl{Head: []string{b.t.f("col_tool"), b.t.f("col_uses")}}
	for _, name := range names[:min(len(names), 10)] {
		t.Rows = append(t.Rows, trow{Cells: []string{name, b.count(by[name])}})
	}
	if hasUnknown {
		t.Rows = append(t.Rows, trow{Cells: []string{b.t.f("unknown"), b.count(unknown)}})
	}
	return view{Notes: b.incomplete(b.whole()), Tables: []tbl{t}}
}

// wait is the view of the person's waiting: not measured, in one named word. The capture reads the person's message times but
// hands none to the page yet, so no model-idle gap is passed off as waiting for her (1b section 2: a form with no human flag
// reads `human wait: unmeasured`; review t-10659LOQ F4).
func (b *builder) wait() view {
	t := tbl{Head: []string{b.t.f("col_measure"), b.t.f("col_value")}}
	t.Rows = append(t.Rows, trow{Cells: []string{b.t.f("col_waiting"), b.t.f("wait_why")}})
	return view{Notes: []string{b.t.f("wait_note", b.c.Limits["human_wait_cap_s"])}, Tables: []tbl{t}}
}

func (b *builder) warnings() view {
	t := tbl{Head: []string{b.t.f("col_what")}}
	add := func(s string) { t.Rows = append(t.Rows, trow{Cells: []string{s}}) }
	for _, w := range b.cap.Warnings {
		add(w)
	}
	if b.loaded.Why != "" {
		add(b.t.f("rates_none", b.loaded.Why))
	}
	for _, n := range b.loaded.Notes {
		add(n)
	}
	for _, line := range b.whole().why {
		add(line)
	}
	for _, m := range b.cap.Unmatched {
		add(b.t.f("journal_unmatched", m.Request, m.End))
	}
	if len(t.Rows) == 0 {
		add(b.t.f("unmeasured_none"))
	}
	return view{Tables: []tbl{t}}
}

var pageTemplate = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>{{.Title}}</title>
<style>
body{font:15px/1.45 system-ui,sans-serif;margin:0 auto;max-width:1120px;padding:16px;color:#1d2330;background:#fafbfc}
h1{font-size:1.5em;margin:0 0 4px}h2{font-size:1.15em;margin:28px 0 8px;border-bottom:1px solid #d8dde6;padding-bottom:4px}
nav{margin:10px 0}nav a{margin-right:12px;color:#2552a8}.built,.note{color:#5a6372;margin:2px 0}
.wrap{overflow-x:auto}table{border-collapse:collapse;width:100%}
th,td{text-align:left;padding:5px 8px;border-bottom:1px solid #e3e7ee;vertical-align:top;overflow-wrap:break-word}
th{background:#eef1f6;font-weight:600}tr.sub td:first-child{padding-left:24px}tr.sub{color:#3b4352}
@media(max-width:600px){body{padding:10px;font-size:14px}nav a{display:inline-block;margin:2px 10px 2px 0}}
</style></head><body>
<header><h1>{{.Title}}</h1><p class="built">{{.Built}}</p>{{range .Notes}}<p class="note">{{.}}</p>{{end}}</header>
<nav>{{range .Views}}<a href="#{{.ID}}">{{.Title}}</a>{{end}}</nav>
{{range .Views}}<section id="{{.ID}}"><h2>{{.Title}}</h2>{{range .Notes}}<p class="note">{{.}}</p>{{end}}
{{range .Tables}}{{$n := len .Head}}{{if .Title}}<h3>{{.Title}}</h3>{{end}}<div class="wrap"><table><thead><tr>{{range .Head}}<th>{{.}}</th>{{end}}</tr></thead><tbody>
{{range .Rows}}<tr{{if .Sub}} class="sub"{{end}}>{{if .Wide}}<td colspan="{{$n}}">{{index .Cells 0}}</td>{{else}}{{range .Cells}}<td>{{.}}</td>{{end}}{{end}}</tr>
{{end}}</tbody></table></div>{{end}}</section>
{{end}}<p id="refresh-note" class="note">{{.RefreshOff}}</p><button id="refresh" disabled>{{.Refresh}}</button>
</body></html>
`))

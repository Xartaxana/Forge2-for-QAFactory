// card: t-10656LOQ (node N4 PAGE of the dashboard free cut, C4-6, L-10)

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
	defer root.Close()
	found, err := local.PackageData(root, "dashboard.yaml", &c)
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
	b.timelines()
	build := map[string]func() view{
		"summary": b.summary, "by_ticket": b.byTicket, "by_agent_launch": b.byAgent, "by_model": b.byModel, "by_day": b.byDay,
		"token_composition": b.composition, "top_tools": b.topTools, "human_wait": b.wait, "warnings": b.warnings,
	}
	p := Page{Title: b.t.f("page"), Built: b.t.f("built") + " " + now.UTC().Format(time.RFC3339), Notes: notes}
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

// group is a set of rows and the unmeasured units that belong to it. A unit with no row at all (an unfound session, a killed
// launch, an absent child file) still marks every sum it belongs to: an unknown is never a known 0 (AR-27, AR-28; review
// t-10659LOQ F1).
type group struct {
	rows []Row
	why  []string
}

// joins is true when the unmeasured unit u belongs to a sum over the given requests and sessions: a unit of a request belongs
// to that request's sums; a unit with no request (a caller's session, a child whose spawn time is not known) belongs to the
// sums of its session's rows and of the requests that session started.
func (b *builder) joins(u Unmeasured, reqs, sessions map[string]bool) bool {
	if u.Request != "" {
		return reqs[u.Request]
	}
	return sessions[u.Session] || slices.ContainsFunc(b.cap.Started[u.Session], func(r string) bool { return reqs[r] })
}

// in is rows plus the unmeasured units of the named requests and of the rows' sessions.
func (b *builder) in(rows []Row, requests ...string) group {
	reqs, sessions := map[string]bool{}, map[string]bool{}
	for _, id := range requests {
		reqs[id] = true
	}
	for _, r := range rows {
		reqs[r.Request], sessions[r.Session] = true, true
	}
	g := group{rows: rows}
	for _, u := range b.cap.Unmeasured {
		if b.joins(u, reqs, sessions) {
			g.why = addOnce(g.why, u.Line())
		}
	}
	return g
}

// every is rows plus every unmeasured unit: the sums of the whole page.
func (b *builder) every(rows []Row) group {
	g := group{rows: rows}
	for _, u := range b.cap.Unmeasured {
		g.why = addOnce(g.why, u.Line())
	}
	return g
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
	if len(g.rows) > 0 || len(g.why) == 0 { // no row and an unmeasured part is not a known 0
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

// timelines gives each request its active interval on its own file's timeline: the gap to the previous record of the same
// file, capped at active_gap_s, so a gap over the cap adds the cap (1b section 2 TIME; review t-10659LOQ F3). A file's first
// record adds nothing.
func (b *builder) timelines() {
	byFile := map[string][]Row{}
	for _, r := range b.cap.Rows() {
		if _, ok := parse(r.Req.At); ok {
			byFile[r.File] = append(byFile[r.File], r)
		}
	}
	limit := time.Duration(b.c.Limits["active_gap_s"]) * time.Second
	b.spans = map[string]interval{}
	for _, rows := range byFile {
		slices.SortStableFunc(rows, func(x, y Row) int { return cmp.Compare(x.Req.At, y.Req.At) })
		var prev time.Time
		for i, r := range rows {
			at, _ := parse(r.Req.At)
			from := at
			if i > 0 {
				from = at.Add(-min(at.Sub(prev), limit))
			}
			b.spans[rowKey(r)], prev = interval{from, at}, at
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

// cells is one measure line: model requests, active time, tokens, price and completeness of a group.
func (b *builder) cells(label string, g group) []string {
	return []string{label, fmt.Sprint(len(g.rows)), dur(b.active(g.rows)), b.tokens(g), b.price(g), b.complete(g)}
}

func (b *builder) head(first string) []string {
	return []string{b.t.f(first), b.t.f("col_requests"), b.t.f("col_active"), b.t.f("col_tokens"), b.t.f("col_price"), b.t.f("col_complete")}
}

// ---- views

func (b *builder) summary() view {
	all := b.every(b.cap.Rows())
	t := tbl{Head: []string{b.t.f("col_measure"), b.t.f("col_value")}}
	add := func(k, v string) { t.Rows = append(t.Rows, trow{Cells: []string{b.t.f(k), v}}) }
	add("sum_requests", fmt.Sprint(len(b.cap.Spans)))
	add("sum_rows", fmt.Sprint(len(all.rows)))
	add("sum_active", dur(b.active(all.rows)))
	add("col_waiting", b.t.f("wait_why"))
	add("sum_tokens", b.tokens(all))
	add("sum_price", b.price(all))
	add("sum_tariff", b.tariff(all))
	// P18 (a): request rows + no ticket = by agent = by session.
	groups := []struct {
		key string
		g   group
	}{{"sum_by_ticket", all}, {"sum_by_agent", b.every(flat(b.cap.By(true)))}, {"sum_by_session", b.every(flat(b.cap.By(false)))}}
	same := true
	for _, x := range groups {
		add(x.key, fmt.Sprintf("%d, %s", len(x.g.rows), b.price(x.g)))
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

func flat(m map[string][]Row) (out []Row) {
	for _, k := range slices.Sorted(maps.Keys(m)) {
		out = append(out, m[k]...)
	}
	return out
}

func (b *builder) byTicket() view {
	t := tbl{Head: append([]string{b.t.f("col_ticket"), b.t.f("col_state")}, b.head("col_request")[1:]...)}
	var order []string
	spans := map[string][]*Span{}
	for _, sp := range b.cap.Spans {
		if _, ok := spans[sp.Journal.Ticket]; !ok {
			order = append(order, sp.Journal.Ticket)
		}
		spans[sp.Journal.Ticket] = append(spans[sp.Journal.Ticket], sp)
	}
	for _, ticket := range order {
		var all []Row
		var ids []string
		for _, sp := range spans[ticket] {
			all = append(all, sp.Rows...)
			ids = append(ids, sp.Journal.ID)
		}
		t.Rows = append(t.Rows, trow{Cells: append([]string{ticket, ""}, b.cells("", b.in(all, ids...))[1:]...)})
		for _, sp := range spans[ticket] {
			id := sp.Journal.ID
			t.Rows = append(t.Rows, trow{Cells: append([]string{id, sp.End}, b.cells("", b.in(sp.Rows, id))[1:]...), Sub: true})
			if tail := b.in(tailOf(sp.Rows), id); len(tail.rows) > 0 {
				t.Rows = append(t.Rows, trow{Cells: []string{b.t.f("tail", len(tail.rows), b.tokens(tail), b.price(tail))}, Sub: true, Wide: true})
			}
		}
	}
	t.Rows = append(t.Rows, trow{Cells: append([]string{b.t.f("no_ticket"), ""}, b.cells("", b.in(b.cap.NoTicket))[1:]...)})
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
	agents := tbl{Title: b.t.f("tbl_agents"), Head: b.head("col_agent")}
	by := b.cap.By(true)
	for _, k := range slices.Sorted(maps.Keys(by)) {
		agents.Rows = append(agents.Rows, trow{Cells: b.cells(k, b.in(by[k]))})
	}
	launches := tbl{Title: b.t.f("tbl_launches"), Head: []string{b.t.f("col_request"), b.t.f("col_stage"), b.t.f("col_session"),
		b.t.f("col_requests"), b.t.f("col_tokens"), b.t.f("col_price"), b.t.f("col_duration"), b.t.f("col_second_sum")}}
	for _, st := range b.cap.Stages {
		g := group{}
		for _, r := range b.cap.Rows() {
			if r.Session == st.Session && r.Stage == st.Stage && r.Request == st.Request {
				g.rows = append(g.rows, r)
			}
		}
		for _, u := range b.cap.Unmeasured { // a child's unit has no stage of its own: it belongs to its session's launch
			if u.Session == st.Session && u.Request == st.Request && (u.Stage == "" || u.Stage == st.Stage) {
				g.why = addOnce(g.why, u.Line())
			}
		}
		tokens, price, second := b.tokens(g), b.price(g), ""
		if len(g.rows) == 0 && len(g.why) == 0 {
			tokens, price = "", ""
		}
		for _, r := range b.cap.Recon {
			if r.Session == st.Session && r.Request == st.Request {
				second = r.Verdict
			}
		}
		launches.Rows = append(launches.Rows, trow{Cells: []string{st.Request, st.Stage, st.Session, fmt.Sprint(len(g.rows)), tokens, price,
			fmt.Sprintf("%.0f s", st.DurationS), second}})
	}
	return view{Tables: []tbl{agents, launches}}
}

// grouped is one table over the rows by a key: model and day views.
func (b *builder) grouped(col string, key func(Row) string) view {
	t := tbl{Head: b.head(col)}
	by := map[string][]Row{}
	for _, r := range b.cap.Rows() {
		by[key(r)] = append(by[key(r)], r)
	}
	for _, k := range slices.Sorted(maps.Keys(by)) {
		t.Rows = append(t.Rows, trow{Cells: b.cells(k, b.in(by[k]))})
	}
	return view{Tables: []tbl{t}}
}

func (b *builder) byModel() view {
	return b.grouped("col_model", func(r Row) string { return cmp.Or(r.Req.Model, "unknown") })
}
func (b *builder) byDay() view {
	return b.grouped("col_day", func(r Row) string { return dayOf(r.Req.At) })
}

func (b *builder) composition() view {
	all := b.every(b.cap.Rows())
	sum, unknown := SumTokens(all.rows)
	t := tbl{Head: []string{b.t.f("col_kind"), b.t.f("col_count")}}
	for _, k := range kinds {
		n := fmt.Sprint(sum[k])
		if slices.Contains(unknown, k) {
			n += " (" + b.t.f("tokens_unknown", k) + ")"
		}
		t.Rows = append(t.Rows, trow{Cells: []string{k, n}})
	}
	t.Rows = append(t.Rows, trow{Cells: []string{b.t.f("hot_share"), b.hotShare(all, sum, unknown)}})
	v := view{Tables: []tbl{t}}
	if len(all.why) > 0 {
		v.Notes = []string{b.t.f("incomplete", strings.Join(all.why, "; "))}
	}
	return v
}

// hotShare is the cache_read share of the prompt tokens (in, cache_read, both writes); any unknown part makes it unknown.
func (b *builder) hotShare(g group, sum map[string]int64, unknown []string) string {
	var gap []string
	for _, k := range []string{"in", "cache_read", "cache_write", "cache_write_1h"} {
		if slices.Contains(unknown, k) {
			gap = append(gap, k)
		}
	}
	gap = append(gap, g.why...)
	prompt := sum["in"] + sum["cache_read"] + sum["cache_write"] + sum["cache_write_1h"]
	switch {
	case len(gap) > 0:
		return b.t.f("tokens_unknown", strings.Join(gap, "; "))
	case prompt == 0:
		return b.t.f("none")
	}
	tenths := sum["cache_read"] * 1000 / prompt
	return fmt.Sprintf("%d.%d%%", tenths/10, tenths%10)
}

func (b *builder) topTools() view {
	uses := map[string]int{}
	for _, r := range b.cap.Rows() {
		for _, name := range r.Req.Tools {
			uses[name]++
		}
	}
	names := slices.Collect(maps.Keys(uses))
	sort.Slice(names, func(i, j int) bool {
		return uses[names[i]] > uses[names[j]] || uses[names[i]] == uses[names[j]] && names[i] < names[j]
	})
	t := tbl{Head: []string{b.t.f("col_tool"), b.t.f("col_uses")}}
	for _, name := range names[:min(len(names), 10)] {
		t.Rows = append(t.Rows, trow{Cells: []string{name, fmt.Sprint(uses[name])}})
	}
	return view{Tables: []tbl{t}}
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
	for _, u := range b.cap.Unmeasured {
		add(u.Line())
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
{{end}}</body></html>
`))

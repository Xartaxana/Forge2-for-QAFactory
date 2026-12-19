// card: t-10656LOQ (node N4 PAGE of the dashboard free cut, C4-6, L-10)

package dashboard

import (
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

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
)

// folder is the one place the dashboard writes (`dashboard.place`); every file it makes is inside it.
const folder = "dashboard"

// config is data/dashboard.yaml: the view rows, the limits, the currency signs and the labels by language (JSON syntax).
type config struct {
	Rows      []struct{ ID string }        `json:"rows"`
	Limits    map[string]int64             `json:"limits"`
	VCSMarker string                       `json:"vcs_marker"`
	Signs     map[string]string            `json:"signs"`
	Labels    map[string]map[string]string `json:"labels"`
}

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
	return c, err
}

// place makes the folder's own `.gitignore` once, with the folder: the one creator of both. A folder that is a link or not a
// folder is refused (the work root's os.Root walk does the same for every write); a deleted `.gitignore` of an existing folder
// stays deleted (the person's choice); a project with no VCS marker gets nothing written for it.
func place(s local.Store, c config) error {
	info, err := os.Lstat(filepath.Join(s.Work, folder))
	switch {
	case err == nil && !info.IsDir():
		return fmt.Errorf("%s is a link or not a folder", folder)
	case err == nil:
		return nil
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	if _, err := os.Lstat(filepath.Join(s.Project, c.VCSMarker)); err != nil {
		return nil // no VCS found: the page's own write makes the folder, nothing else is written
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
	acc    journal.Account
	loaded Loaded
}

// Build captures and renders the page; now is its `built` time. A page is built from what is readable: every gap is a named
// word on it, never a refusal.
func Build(s local.Store, now time.Time) ([]byte, error) {
	c, err := loadConfig(s.Package)
	if err != nil {
		return nil, fmt.Errorf("package data dashboard.yaml: %w", err)
	}
	b := &builder{c: c}
	en := c.Labels["en"]
	b.t = text(en)
	notes := b.language(s)
	b.loaded = Load(filepath.Join(s.Package, "data", "rates.yaml"), filepath.Join(s.Work, folder, "rates.yaml"))
	b.cap = Capture(s, b.loaded.Rates, "")
	if b.acc, err = journal.Accounting(s); err != nil {
		b.acc = journal.Account{}
	}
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
// key are each named in one line (axis 10), `en` none.
func (b *builder) language(s local.Store) []string {
	v, set, err := knowledge.Value(s, "doc_language")
	switch {
	case err != nil:
		return []string{b.t.f("lang_unread", s.RedactText(err.Error()))}
	case !set:
		return []string{b.t.f("lang_absent")}
	case v != "en":
		return []string{b.t.f("lang_other", v)}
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
			parts = append(parts, sign+lo.FloatString(4))
		} else {
			parts = append(parts, sign+lo.FloatString(4)+" to "+sign+hi.FloatString(4))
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

func (b *builder) price(rows []Row) string {
	if b.loaded.Why != "" {
		return b.t.f("unmeasured", b.loaded.Why)
	}
	return money(Money(rows), b.c.Signs, b.t)
}

func (b *builder) tokens(rows []Row) string {
	sum, unknown := SumTokens(rows)
	var parts []string
	for _, k := range kinds {
		if !slices.Contains(unknown, k) {
			parts = append(parts, fmt.Sprintf("%s %d", k, sum[k]))
		}
	}
	if len(unknown) > 0 {
		parts = append(parts, b.t.f("tokens_unknown", strings.Join(unknown, ", ")))
	}
	return strings.Join(parts, ", ")
}

// gaps splits the time between consecutive model requests of one file's timeline: up to active_gap_s is active, longer is
// waiting, each counted up to human_wait_cap_s. The capture hands over no message times of the person (draft-b N4, `human wait`).
func (b *builder) gaps(rows []Row) (active, waiting time.Duration, n int) {
	by := map[string][]time.Time{}
	for _, r := range rows {
		if at, ok := parse(r.Req.At); ok {
			k := r.Session + "|" + r.Agent
			by[k] = append(by[k], at)
		}
	}
	gap, ceiling := time.Duration(b.c.Limits["active_gap_s"])*time.Second, time.Duration(b.c.Limits["human_wait_cap_s"])*time.Second
	for _, times := range by {
		slices.SortFunc(times, func(x, y time.Time) int { return x.Compare(y) })
		for i := 1; i < len(times); i++ {
			switch g := times[i].Sub(times[i-1]); {
			case g <= gap:
				active += g
			default:
				waiting += min(g, ceiling)
				n++
			}
		}
	}
	return active, waiting, n
}

func dur(d time.Duration) string { return d.Round(time.Second).String() }

// summaryRow is one measure line: model requests, active time, tokens, price of a row set.
func (b *builder) cells(label string, rows []Row) []string {
	active, _, _ := b.gaps(rows)
	return []string{label, fmt.Sprint(len(rows)), dur(active), b.tokens(rows), b.price(rows)}
}

func (b *builder) head(first string) []string {
	return []string{b.t.f(first), b.t.f("col_requests"), b.t.f("col_active"), b.t.f("col_tokens"), b.t.f("col_price")}
}

// ---- views

func (b *builder) summary() view {
	all := b.cap.Rows()
	active, waiting, _ := b.gaps(all)
	t := tbl{Head: []string{b.t.f("col_measure"), b.t.f("col_value")}}
	add := func(k, v string) { t.Rows = append(t.Rows, trow{Cells: []string{b.t.f(k), v}}) }
	add("sum_requests", fmt.Sprint(len(b.cap.Spans)))
	add("sum_rows", fmt.Sprint(len(all)))
	add("sum_active", dur(active))
	add("col_waiting", dur(waiting))
	add("sum_tokens", b.tokens(all))
	add("sum_price", b.price(all))
	// P18 (a): request rows + no ticket = by agent = by session.
	groups := []struct {
		key  string
		rows []Row
	}{{"sum_by_ticket", all}, {"sum_by_agent", flat(b.cap.By(true))}, {"sum_by_session", flat(b.cap.By(false))}}
	same := true
	for _, g := range groups {
		add(g.key, fmt.Sprintf("%d, %s", len(g.rows), b.price(g.rows)))
		same = same && len(g.rows) == len(all) && b.price(g.rows) == b.price(all)
	}
	verdict := b.t.f("differ")
	switch {
	case len(Money(all).Why) > 0 || b.loaded.Why != "":
		verdict = b.t.f("not_compared") // a sum with an unknown part is never said to agree
	case same:
		verdict = b.t.f("agree")
	}
	add("sum_same", verdict)
	return view{Tables: []tbl{t}}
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
		for _, sp := range spans[ticket] {
			all = append(all, sp.Rows...)
		}
		t.Rows = append(t.Rows, trow{Cells: append([]string{ticket, ""}, b.cells("", all)[1:]...)})
		for _, sp := range spans[ticket] {
			t.Rows = append(t.Rows, trow{Cells: append([]string{sp.Journal.ID, sp.End}, b.cells("", sp.Rows)[1:]...), Sub: true})
			if tail := tailOf(sp.Rows); len(tail) > 0 {
				t.Rows = append(t.Rows, trow{Cells: []string{b.t.f("tail", len(tail), b.tokens(tail), b.price(tail))}, Sub: true})
			}
		}
	}
	t.Rows = append(t.Rows, trow{Cells: append([]string{b.t.f("no_ticket"), ""}, b.cells("", b.cap.NoTicket)[1:]...)})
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
		agents.Rows = append(agents.Rows, trow{Cells: b.cells(k, by[k])})
	}
	launches := tbl{Title: b.t.f("tbl_launches"), Head: []string{b.t.f("col_request"), b.t.f("col_stage"), b.t.f("col_session"),
		b.t.f("col_requests"), b.t.f("col_tokens"), b.t.f("col_price"), b.t.f("col_duration"), b.t.f("col_second_sum")}}
	for _, st := range b.acc.Stages {
		var rows []Row
		for _, r := range b.cap.Rows() {
			if r.Session == st.Session && r.Stage == st.Stage && r.Request == st.Request {
				rows = append(rows, r)
			}
		}
		tokens, price, second := b.tokens(rows), b.price(rows), ""
		if len(rows) == 0 {
			tokens, price = "", ""
		}
		for _, u := range b.cap.Unmeasured {
			if u.Session == st.Session && u.Request == st.Request && u.Stage == st.Stage {
				tokens, price = b.t.f("unmeasured", u.Why), ""
			}
		}
		for _, r := range b.cap.Recon {
			if r.Session == st.Session && r.Request == st.Request {
				second = r.Verdict
			}
		}
		launches.Rows = append(launches.Rows, trow{Cells: []string{st.Request, st.Stage, st.Session, fmt.Sprint(len(rows)), tokens, price,
			fmt.Sprintf("%.0f s", st.DurationS), second}})
	}
	return view{Tables: []tbl{agents, launches}}
}

// group is one table over the rows by a key: model and day views.
func (b *builder) group(col string, key func(Row) string) view {
	t := tbl{Head: b.head(col)}
	by := map[string][]Row{}
	for _, r := range b.cap.Rows() {
		by[key(r)] = append(by[key(r)], r)
	}
	for _, k := range slices.Sorted(maps.Keys(by)) {
		t.Rows = append(t.Rows, trow{Cells: b.cells(k, by[k])})
	}
	return view{Tables: []tbl{t}}
}

func (b *builder) byModel() view {
	return b.group("col_model", func(r Row) string { return cmpOr(r.Req.Model, "unknown") })
}
func (b *builder) byDay() view {
	return b.group("col_day", func(r Row) string { return dayOf(r.Req.At) })
}

func cmpOr(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func (b *builder) composition() view {
	sum, unknown := SumTokens(b.cap.Rows())
	t := tbl{Head: []string{b.t.f("col_kind"), b.t.f("col_count")}}
	for _, k := range kinds {
		n := fmt.Sprint(sum[k])
		if slices.Contains(unknown, k) {
			n += " (" + b.t.f("tokens_unknown", k) + ")"
		}
		t.Rows = append(t.Rows, trow{Cells: []string{k, n}})
	}
	return view{Tables: []tbl{t}}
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

func (b *builder) wait() view {
	t := tbl{Head: []string{b.t.f("col_request"), b.t.f("col_gaps"), b.t.f("col_waiting")}}
	for _, sp := range b.cap.Spans {
		_, waiting, n := b.gaps(sp.Rows)
		t.Rows = append(t.Rows, trow{Cells: []string{sp.Journal.ID, fmt.Sprint(n), dur(waiting)}})
	}
	_, waiting, n := b.gaps(b.cap.NoTicket)
	t.Rows = append(t.Rows, trow{Cells: []string{b.t.f("no_ticket"), fmt.Sprint(n), dur(waiting)}})
	return view{Notes: []string{b.t.f("wait_note", b.c.Limits["active_gap_s"], b.c.Limits["human_wait_cap_s"])}, Tables: []tbl{t}}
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
		add(strings.TrimSpace(fmt.Sprintf("%s %s %s: %s", u.Request, u.Stage, u.Session, u.Why)))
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
.wrap{overflow-x:auto}table{border-collapse:collapse;width:100%;min-width:520px}
th,td{text-align:left;padding:5px 8px;border-bottom:1px solid #e3e7ee;vertical-align:top;overflow-wrap:break-word}
th{background:#eef1f6;font-weight:600}tr.sub td:first-child{padding-left:24px}tr.sub{color:#3b4352}
@media(max-width:600px){body{padding:10px;font-size:14px}nav a{display:inline-block;margin:2px 10px 2px 0}}
</style></head><body>
<header><h1>{{.Title}}</h1><p class="built">{{.Built}}</p>{{range .Notes}}<p class="note">{{.}}</p>{{end}}</header>
<nav>{{range .Views}}<a href="#{{.ID}}">{{.Title}}</a>{{end}}</nav>
{{range .Views}}<section id="{{.ID}}"><h2>{{.Title}}</h2>{{range .Notes}}<p class="note">{{.}}</p>{{end}}
{{range .Tables}}{{if .Title}}<h3>{{.Title}}</h3>{{end}}<div class="wrap"><table><thead><tr>{{range .Head}}<th>{{.}}</th>{{end}}</tr></thead><tbody>
{{range .Rows}}<tr{{if .Sub}} class="sub"{{end}}>{{range .Cells}}<td>{{.}}</td>{{end}}</tr>
{{end}}</tbody></table></div>{{end}}</section>
{{end}}</body></html>
`))

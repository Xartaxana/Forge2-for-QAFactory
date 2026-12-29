// card: L-430PKP (task t-10656LOQ, node N4 PAGE of the dashboard free cut, C4-6, L-10)

package dashboard

import (
	"cmp"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"factory/tools/local"
)

// folder is the one place the dashboard writes (`dashboard.place`); every file it makes is inside it.
const folder = "dashboard"

// config is data/dashboard.yaml: the view rows, the limits, the currency signs and the labels by language (JSON syntax).
type config struct {
	Rows   []struct{ ID string }        `json:"rows"`
	Limits map[string]int64             `json:"limits"`
	Signs  map[string]string            `json:"signs"`
	Scales map[string]scale             `json:"scales"`
	Labels map[string]map[string]string `json:"labels"`
}

// scale is the common order of a word a project says in its own way; DefaultOf names the answer that may say otherwise.
type scale struct {
	Words     []string `json:"words"`
	DefaultOf string   `json:"default_of"`
}

// readLimits are the limit keys this page reads: a missing one is refused, never a silent 0 (every gap would count as waiting).
var readLimits = []string{"active_gap_s", "shown_closed", "trend_weeks"}

// Scales is the words of each common scale of data/dashboard.yaml, the one home `free`'s form check reads too.
func Scales(pkg string) (map[string][]string, error) {
	c, err := loadConfig(pkg)
	out := map[string][]string{}
	for kind, s := range c.Scales {
		out[kind] = s.Words
	}
	return out, err
}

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

// cell is what a table cell and a card value show, and the hover title that holds the exact value. One value per figure keeps its
// one source (the cards, the summary and the tables repeat the same cell) and the compare sites exact with `==`: two cells that show
// alike but differ exactly differ in Title. Two fields, never one string with a separator: data text (a model id, a file name) may
// hold any byte, and a separator inside the text could be forged by it (review t-10731LOQ F1; owner W-677LOQ, W-678LOQ, W-679LOQ).
// The rest is how the text is marked, each at most one: Square a severity's class (square and coloured text), Tone a text
// colour or `whole` (an id never broken at its hyphen), Pill a framed word, ID a test's name shown over the text on hover.
type cell struct{ Show, Title, Square, Tone, Pill, ID string }

func plain(s string) cell { return cell{Show: s} }

func fig(shown, title string) cell {
	if title == shown {
		title = ""
	}
	return cell{Show: shown, Title: title}
}

// behind is a cell behind a prefix, keeping its hover title.
func behind(prefix string, c cell) cell { return cell{Show: prefix + c.Show, Title: c.Title} }

func plains(ss ...string) []cell {
	cs := make([]cell, len(ss))
	for i, s := range ss {
		cs[i] = plain(s)
	}
	return cs
}

// shownAmount is a list price for the eye: 2 decimals half up, `0.00` for zero, and `<` before the 0.01 of a non-zero price under
// half a cent (a price that is not 0 is never shown as 0).
func shownAmount(sign string, r *big.Rat) string {
	n := new(big.Rat).Mul(r, big.NewRat(100, 1))
	n.Add(n, big.NewRat(1, 2))
	cents := new(big.Int).Div(n.Num(), n.Denom())
	if cents.Sign() == 0 && r.Sign() != 0 {
		return "<" + sign + "0.01"
	}
	h, l := new(big.Int).DivMod(cents, big.NewInt(100), new(big.Int))
	return fmt.Sprintf("%s%d.%02d", sign, h, l.Int64())
}

// tok is a token count for the eye: under 1000 as is, then k with one decimal, from 1M as M with two (6.26M), from 999,995,000 as B
// with two (1.00B). A count that rounds to 1000.0k (999950 up) is shown as 1.00M, one that rounds to 1000.00M as 1.00B, never
// `1000.0k` or `1000.00M` (review t-10731LOQ F3, the Lead's ruling).
func tok(n int64) string {
	if k := (n + 50) / 100; n >= 1000 && k < 10000 {
		return fmt.Sprintf("%d.%dk", k/10, k%10)
	} else if n >= 999995000 {
		b := (n + 5000000) / 10000000
		return fmt.Sprintf("%d.%02dB", b/100, b%100)
	} else if n >= 1000 {
		m := (n + 5000) / 10000
		return fmt.Sprintf("%d.%02dM", m/100, m%100)
	}
	return fmt.Sprint(n)
}

type tbl struct {
	Title string
	Notes []string
	Head  []string
	Rows  []trow
	Folds []fold
}

// fold is a titled part that opens and closes, with a table inside; the summary is its name, total and coloured counts.
type fold struct {
	Name, Total, Title string
	Counts             []cell
	Open               bool
	Head               []string
	Rows               []trow
	Notes              []string
	Bare               bool // the name alone is the summary: no dash, total or counts
}
type trow struct {
	Cells []cell
	Sub   bool
	Price int  // the 1-based index of the list price cell, 0 none: the old page's amber `money` colour
	Wide  bool // one cell across the whole row (the tail sub-line)
	Total bool // a Sum or check row of the stage table
}
type tab struct {
	Label    string
	Name, ID string // a request's own tab: its heading and the note line under it
	Cards    []card
	Notes    []string
	Trends   *trendBlock
	Pyramid  *pyramid // the traffic light and the pyramid, drawn together
	Glance   string   // the Factory tab: the heading of its small panels, one a block
	Blocks   []block
	Tables   []tbl
}
type view struct {
	ID, Title string
	Notes     []string
	Tables    []tbl
	Tabs      []tab  // a view of tabs (by_request, testing): radios, labels and panels, no script
	Donut     *donut // the token composition's ring, drawn beside its table only over a known, non-zero total
	Trends    *trendBlock
}

// donut is the inline SVG ring: Arcs are each kind's share of the known total, Centre the table's own hot-share string.
type donut struct {
	Label, Centre, Sub string // Sub is a small second line under the centre
	Arcs               []arc
}
type arc struct{ Class, Kind, Len, Rest, Offset string }

func (r trow) IsPrice(i int) bool { return r.Price == i+1 }

// markPrice marks the list price cell of every row of a view's tables and of its tabs' tables, found by the column's own head
// (review t-10719LOQ: the by_request stage tables rendered white beside amber prices elsewhere).
func markPrice(v view, head string) {
	tables := slices.Clone(v.Tables)
	for _, t := range v.Tabs {
		tables = append(tables, t.Tables...)
	}
	for _, t := range tables {
		if i := slices.Index(t.Head, head); i >= 0 {
			for j := range t.Rows {
				if !t.Rows[j].Wide {
					t.Rows[j].Price = i + 1
				}
			}
		}
	}
}

// card is one summary card: a label and the strings of the cells it repeats (one source, never a second computation).
type card struct {
	Label  string
	Values []cell
	Class  string // a0..a4: the colour of the top border
	Long   bool   // the first value is too long for the big type (a price with its unmeasured units): it is set small
}

// Page is what the template renders.
type Page struct {
	Title, Built string
	RefreshNote  string // the one plain line under the built time: how to refresh the page
	Views        []view
	Cards        []card
	Testing      view      // the Testing tab's own view; Views are the Cost tab's
	Tabs         [4]string // Testing, Cost, Factory, Archive
	Factory      view
	Archived     string // how many requests are not counted here, "" for none
	Archive      archiveTab
}

// builder holds one build's inputs.
type builder struct {
	s   local.Store
	t   text
	c   config
	cap Captured // what every view reads: the whole capture less the archived requests
	// captured is the whole capture, gone the archived ids, since the start of counted work under no request (cutArchived).
	captured Captured
	gone     map[string]bool
	since    time.Time
	own      []string // the page's own warnings: they stand first
	loaded   Loaded
	spans    map[string]interval // each request's active interval by rowKey
	// members is the set every view groups (rows, then unmeasured units); the maps are what a unit's keys read.
	members []member
	spanIDs map[string]bool
	cardOf  map[string]cell // the summary cells the cards repeat: spend, tokens_inout, tokens_total, wait
	differ  bool            // the summary's three groupings differ
	tickets []card          // one card per ticket, from its by-ticket line
	plans   map[string]jsonFile
	trend   *trendSet
}

// longValue is the length in runes above which a card's first value is set in the small type (review t-10708LOQ F5).
const longValue = 24

// rateList is the one reading of the rates: the package list with the person's correction; corrected is false when the
// folder that holds the correction cannot be used, and the list then stands alone.
func rateList(s local.Store) (l Loaded, corrected bool) {
	correction := filepath.Join(s.Work, folder, "rates.yaml")
	_, err := folderState(s)
	if err != nil {
		correction = ""
	}
	return Load(filepath.Join(s.Package, "data", "rates.yaml"), correction), err == nil
}

// Build captures and renders the page; now is its `built` time. A page is built from what is readable: every gap is a named
// word on it, never a refusal. A folder that is a link or not a folder is refused here, whoever calls (review t-10659LOQ F11).
// weeks are the finished weeks of Cost it counted, for whoever places the page to keep.
func Build(s local.Store, now time.Time) (page []byte, weeks map[string]costWeek, err error) {
	if _, err := folderState(s); err != nil {
		return nil, nil, err
	}
	c, err := loadConfig(s.Package)
	if err != nil {
		return nil, nil, fmt.Errorf("package data dashboard.yaml: %w", err)
	}
	b := &builder{s: s, c: c, t: text(c.Labels["en"]), cardOf: map[string]cell{}}
	b.loaded, _ = rateList(s)
	b.captured = Capture(s, b.loaded.Rates)
	b.cutArchived()
	if line := buildError(s); line != "" {
		b.own = append(b.own, line)
	}
	b.index()
	b.timelines()
	b.trend = b.trends(now)
	views := map[string]func() view{
		"trends": func() view { return view{Trends: b.trend.cost} }, "summary": b.summary, "by_request": b.byRequest, "by_ticket": b.byTicket, "by_model": b.byModel, "by_day": b.byDay,
		"token_composition": b.composition, "top_tools": b.topTools, "human_wait": b.wait, "warnings": b.warnings,
	}
	p := Page{Title: b.t.f("page"), Built: b.t.f("built") + " " + now.UTC().Format(time.RFC3339),
		RefreshNote: b.t.f("refresh_note"),
		Tabs:        [4]string{b.t.f("tab_testing"), b.t.f("tab_cost"), b.t.f("tab_factory"), b.t.f("tab_archive")}}
	built := map[string]bool{}
	for _, r := range c.Rows {
		fn, ok := views[r.ID]
		if !ok {
			return nil, nil, fmt.Errorf("package data dashboard.yaml: view %q has no builder", r.ID)
		}
		v := fn()
		built[r.ID] = true
		v.ID, v.Title = r.ID, b.t.f("title_"+r.ID)
		markPrice(v, b.t.f("col_price"))
		p.Views = append(p.Views, v)
	}
	// the cards repeat cells these two views fill as a side effect (cardOf, tickets): a page whose view rows leave one out still
	// runs it once, its view discarded (re-review t-10707LOQ N1: the spend card was `$` of nothing, the ticket cards absent)
	for _, id := range []string{"summary", "by_ticket"} {
		if !built[id] {
			views[id]()
		}
	}
	p.Cards = slices.Concat([]card{b.requestsCard(), {Label: b.t.f("card_spend"), Values: []cell{b.cardOf["spend"]}}}, b.tickets,
		[]card{{Label: b.t.f("card_tokens"), Values: []cell{b.cardOf["tokens_total"], b.cardOf["tokens_inout"]}},
			{Label: b.t.f("card_wait"), Values: []cell{b.cardOf["wait"]}}})
	for i := range p.Cards {
		p.Cards[i].Class = fmt.Sprintf("a%d", i%5) // the old page's top border by card index, the five palette colours cycling
		// CSS cannot measure a string: a long first value (an unmeasured unit's line after the price) is set in the small type here
		p.Cards[i].Long = utf8.RuneCountInString(p.Cards[i].Values[0].Show) > longValue
	}
	p.Testing = b.testing()
	p.Factory = b.factoryPage()
	p.Archive = b.archiveTab()
	if n := len(b.captured.Spans) - len(b.cap.Spans); n > 0 {
		p.Archived = b.t.f("in_archive", n)
	}
	var out strings.Builder
	if err := pageTemplate.Execute(&out, p); err != nil {
		return nil, nil, err
	}
	return []byte(out.String()), b.trend.whole, nil
}

// buildError is the one line of a non-empty build-error.txt (a cut or failed end build, or one that did not keep its weeks); absent, empty or unreadable shows nothing
// (review t-10704LOQ F3). A good end build leaves the file empty.
func buildError(s local.Store) string {
	b, err := s.ReadBounded(folder+"/build-error.txt", 4096)
	if errors.Is(err, local.ErrReadLimit) {
		return "dashboard: end build failed: build-error.txt is over 4096 bytes; the previous page is kept"
	}
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// ShownPlace is the page's place as a person reads it: relative to the project root, slash-separated (RULES Delivery). cmd.go::page
// and `free status` print it through this function.
func ShownPlace(s local.Store) string {
	where := filepath.Join(s.Work, folder, "index.html")
	if rel, err := filepath.Rel(s.Project, where); err == nil {
		where = rel
	}
	return filepath.ToSlash(where)
}

// ---- number words

// signOf is the mark before an amount: the data's sign (its keys are lower case: local.DecodeJSON), else the currency's code.
func signOf(signs map[string]string, cur string) string {
	if s, ok := signs[strings.ToLower(cur)]; ok || cur == "" {
		return s
	}
	return cur + " "
}

func money(t Total, signs map[string]string, tt text) cell {
	var parts, exact []string
	for _, cur := range slices.Sorted(maps.Keys(t.Money)) {
		sign := signOf(signs, cur)
		lo, hi := t.Money[cur][0], t.Money[cur][1]
		show, whole := shownAmount(sign, lo), sign+Amount(lo)
		if to := shownAmount(sign, hi); to != show { // a small range may round to one amount: the title keeps both ends
			show += " to " + to
		}
		if lo.Cmp(hi) != 0 {
			whole += " to " + sign + Amount(hi)
		}
		parts, exact = append(parts, show), append(exact, whole)
	}
	var why []string
	for _, w := range t.Why {
		why = addOnce(why, w)
	}
	switch {
	case len(parts) == 0 && len(why) > 0:
		return plain(tt.f("unmeasured", strings.Join(why, "; ")))
	case len(parts) == 0:
		return plain(tt.f("none"))
	case len(why) > 0:
		return fig(strings.Join(parts, ", ")+" ("+tt.f("incomplete", strings.Join(why, "; "))+")", strings.Join(exact, ", "))
	}
	return fig(strings.Join(parts, ", "), strings.Join(exact, ", "))
}

// ---- the set every view groups

// unknownKey is the group of a unit whose key a view cannot know; noTicket is the request key of a row outside every request.
const (
	unknownKey = "unknown"
	noTicket   = ""
)

// member is one element of the set every view groups: a measured row, or (row nil) an unmeasured unit with its request,
// and session as known. An unmeasured unit is never a side list joined to the rows by a matcher: a view grouped by a key
// the unit has no match on would forget it (reviews t-10659LOQ F1, t-10662LOQ R1; ruling L-532LOQ 1).
//
// The wait view's own members (built for it only) are a wait or a heard file; they are never in b.members.
type member struct {
	row   *Row
	unit  Unmeasured
	wait  *Wait
	heard *Heard
}

func (m member) session() string {
	if m.row != nil {
		return m.row.Session
	}
	return m.unit.Session
}

// group is the members under one key: the measured rows and the lines of the units. A unit with no row at all (an unfound
// session, an absent child file) marks every sum it is a member of: an unknown is never a known 0 (AR-27, AR-28).
type group struct {
	rows  []Row
	why   []string
	waits []Wait
	heard []Heard
}

// with is the union of two groups (a ticket of several requests, the sums of a whole grouping): a unit in both is one line.
func (g group) with(o group) group {
	g.rows, g.waits, g.heard = slices.Concat(g.rows, o.rows), slices.Concat(g.waits, o.waits), slices.Concat(g.heard, o.heard)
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
		isUnit := m.row == nil && m.wait == nil && m.heard == nil
		if isUnit && len(keys) == 0 {
			keys = []string{unknownKey}
		}
		for _, k := range keys {
			g := out[k]
			switch {
			case m.row != nil:
				g.rows = append(g.rows, *m.row)
			case m.wait != nil:
				g.waits = append(g.waits, *m.wait)
			case m.heard != nil:
				g.heard = append(g.heard, *m.heard)
			default:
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

// index makes the member set, rows first, and the requests with a span, which the keys of a unit read.
func (b *builder) index() {
	b.spanIDs = map[string]bool{}
	for _, sp := range b.cap.Spans {
		b.spanIDs[sp.Journal.ID] = true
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
// file; re-review t-10678LOQ F1), else unknown.
func agentKeys(m member) []string {
	if m.row != nil {
		return []string{m.row.Agent}
	}
	if m.unit.Agent != "" {
		return []string{m.unit.Agent}
	}
	return nil
}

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

func (b *builder) price(g group) cell {
	if b.loaded.Why != "" {
		return plain(b.t.f("unmeasured", b.loaded.Why))
	}
	return money(b.total(g), b.c.Signs, b.t)
}

// inOut is the one list of kinds every token cell shows but the composition panel: in and out only (owner W-680LOQ, W-671LOQ).
var inOut = []string{"in", "out"}

func (b *builder) tokens(g group) cell { return b.tokensOf(g, inOut) }

// tokensOf prints the counts of the kinds ks and names the unmeasured ones among them, in the order SumTokens lists them (the
// summary row and the Tokens card read the same words in the same order; the card asks for in and out only, owner W-671LOQ).
// A kind or a unit not measured is a word, never a 0.
func (b *builder) tokensOf(g group, ks []string) cell {
	sum, all := SumTokens(g.rows)
	var parts, exact, unknown []string
	for _, k := range all {
		if slices.Contains(ks, k) {
			unknown = append(unknown, k)
		}
	}
	if !g.unitsOnly() { // no row and an unmeasured part is not a known 0
		for _, k := range ks {
			if !slices.Contains(unknown, k) {
				parts, exact = append(parts, fmt.Sprintf("%s %s", k, tok(sum[k]))), append(exact, fmt.Sprintf("%s %d", k, sum[k]))
			}
		}
	}
	title := strings.Join(exact, ", ")
	if title == strings.Join(parts, ", ") { // nothing abbreviated: no title, and the unknown words are not part of the exact count
		title = ""
	}
	if len(unknown) > 0 {
		parts = append(parts, b.t.f("tokens_unknown", strings.Join(unknown, ", ")))
	}
	if len(g.why) > 0 {
		parts = append(parts, b.t.f("tokens_unknown", strings.Join(g.why, "; ")))
	}
	return fig(strings.Join(parts, ", "), title)
}

// tokenTotal is the one total of a group's tokens, the cell the Tokens card repeats: a known sum of every kind is a bare number;
// a kind or a unit not measured says so beside the sum of what is known, units alone are `unknown` (AR-27: never a bare number).
func (b *builder) tokenTotal(g group) cell {
	if g.unitsOnly() {
		return plain(b.t.f("unknown"))
	}
	sum, unknown := SumTokens(g.rows)
	var n int64
	for _, k := range kinds {
		n += sum[k]
	}
	var why []string
	if len(unknown) > 0 {
		why = append(why, strings.Join(unknown, ", "))
	}
	why = append(why, g.why...)
	if len(why) == 0 {
		return fig(tok(n), fmt.Sprint(n))
	}
	return fig(b.t.f("tokens_incomplete", tok(n), strings.Join(why, "; ")), fmt.Sprint(n))
}

// missing is what keeps one row's sums from being whole: an unmeasured unit's line, the token kinds not measured, the money's
// gaps and a rate list not loaded; none is a complete row.
func (b *builder) missing(g group) (why []string) {
	_, unknown := SumTokens(g.rows)
	why = append(why, g.why...)
	if len(unknown) > 0 {
		why = append(why, b.t.f("missing_tokens", strings.Join(unknown, ", ")))
	}
	for _, w := range Money(g.rows).Why {
		why = addOnce(why, w)
	}
	if b.loaded.Why != "" {
		why = append(why, b.t.f("missing_rates", b.loaded.Why))
	}
	return why
}

// complete is the cell of one row's completeness: a check when every part of its sums is measured, else a cross whose hover
// title names what is missing.
func (b *builder) complete(g group) cell { return b.done(b.missing(g)) }

func (b *builder) done(why []string) cell {
	if len(why) > 0 {
		return fig(b.t.f("not_complete"), strings.Join(why, "; "))
	}
	return plain(b.t.f("complete"))
}

// interval is the stretch of active time one request adds.
type interval struct{ from, to time.Time }

func rowKey(r Row) string { return r.File + "|" + r.Req.At + "|" + r.Req.Key }

// timelines gives each request its active interval on its own file's timeline: from the latest record of the file strictly
// before it (Row.Prev: model requests' first and last records, person messages and tool calls, Q1 (a), re-review t-10662LOQ R6), capped at active_gap_s,
// so a gap over the cap adds the cap (1b section 2 TIME; review t-10659LOQ F3). A request with no earlier record adds nothing;
// one with no parsable time has no interval. Capture sorted the records by parsed time, never the text (R5).
func (b *builder) timelines() {
	limit := time.Duration(b.c.Limits["active_gap_s"]) * time.Second
	b.spans = map[string]interval{}
	for _, r := range b.cap.Rows() {
		at, ok := parse(r.Req.At)
		if !ok {
			continue
		}
		from, to := at, at
		if prev, ok := parse(r.Prev); ok {
			from = at.Add(-min(at.Sub(prev), limit))
		}
		// The interval runs on to the request's last record: the model keeps writing one answer over them, never a wait
		// (L-555LOQ). An End that does not parse or is not later leaves the first record's time. The timeline holds each
		// request's last record too, so a later request's Prev is at or after it and the intervals of one file do not overlap.
		to, _ = lastAt(r.Req)
		b.spans[rowKey(r)] = interval{from, to}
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
// Records of its files with no time (a person message, a tool call) may have bounded an interval: named with their count.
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
	var gaps []string
	if untimed > 0 {
		gaps = append(gaps, b.t.f("untimed", untimed))
	}
	if k := max(0, b.untimedIn(g.rows, nil, nil)-untimed); k > 0 {
		gaps = append(gaps, b.t.f("untimed_records", k))
	}
	figure := ""
	if untimed < len(g.rows) || len(g.rows) == 0 {
		figure = dur(b.active(g.rows))
	}
	return b.partly(figure, g, gaps...)
}

// untimedIn is the records with no time of the distinct files of the rows, waits and heard files (Captured.Untimed).
func (b *builder) untimedIn(rows []Row, waits []Wait, heard []Heard) (k int) {
	var files []string
	for _, r := range rows {
		files = addOnce(files, r.File)
	}
	for _, w := range waits {
		files = addOnce(files, w.File)
	}
	for _, h := range heard {
		files = addOnce(files, h.File)
	}
	for _, f := range files {
		k += b.cap.Untimed[f]
	}
	return k
}

// cells is one measure line: model requests, active time, tokens, price and completeness of a group.
func (b *builder) cells(label string, g group) []cell {
	return []cell{plain(label), plain(b.count(g)), plain(b.activeCell(g)), b.tokens(g), b.price(g), b.complete(g)}
}

func (b *builder) head(first string) []string {
	return []string{b.t.f(first), b.t.f("col_requests"), b.t.f("col_active"), b.t.f("col_tokens"), b.t.f("col_price"), b.t.f("col_complete")}
}

// ---- views

func (b *builder) summary() view {
	all := b.whole()
	t := tbl{Head: []string{b.t.f("col_measure"), b.t.f("col_value")}}
	add := func(k string, v cell) { t.Rows = append(t.Rows, trow{Cells: []cell{plain(b.t.f(k)), v}}) }
	add("sum_requests", plain(fmt.Sprint(len(b.cap.Spans))))
	add("sum_rows", plain(b.count(all)))
	add("sum_active", plain(b.activeCell(all)))
	waiting := b.waitCells(b.waitWhole())[1]
	add("col_waiting", waiting)
	add("sum_tokens_total", b.tokenTotal(all))
	add("sum_tokens", b.tokens(all))
	add("sum_price", b.price(all))
	add("sum_tariff", plain(b.tariff(all)))
	// P18 (a): request rows + no ticket = by agent = by session.
	ways := []struct {
		key string
		g   group
	}{{"sum_by_ticket", merged(groups(b.members, b.ticketKeys))}, {"sum_by_agent", merged(groups(b.members, agentKeys))},
		{"sum_by_session", merged(groups(b.members, sessionKeys))}}
	verdict := "agree"
	for _, x := range ways {
		add(x.key, fig(fmt.Sprintf("%s, %s", b.count(x.g), b.price(x.g).Show), b.price(x.g).Title))
		if len(x.g.rows) != len(all.rows) || b.price(x.g) != b.price(all) {
			verdict = "differ"
		}
	}
	if len(b.missing(all)) > 0 {
		verdict = "not_compared" // a sum with an unknown part is never said to agree
	}
	b.differ = verdict == "differ" // Warnings, built after, says so first
	add("sum_same", plain(b.t.f(verdict)))
	b.cardOf["spend"], b.cardOf["tokens_inout"], b.cardOf["tokens_total"], b.cardOf["wait"] = b.price(all), b.tokensOf(all, inOut), b.tokenTotal(all), waiting
	return view{Tables: []tbl{t}}
}

// stageRow is one row of a stage table: a stage name over all its hand-outs.
type stageRow struct {
	name   string
	handed int
	g      group
	time   time.Duration // the sum of the windows that have an end
	noEnd  []int         // the 1-based numbers, among this row's hand-outs, of those with no end
}

// add counts one hand-out: its time when it has an end, else its number.
func (r *stageRow) add(w Window) {
	r.handed++
	if w.To.IsZero() {
		r.noEnd = append(r.noEnd, r.handed)
		return
	}
	r.time += w.To.Sub(w.From)
}

// stageTimeCell is the sum of the ended windows; a window with no end is named, and a row with none ended shows no figure
// (never 0s: the stage still runs or was dropped, its time is not known).
func (b *builder) stageTimeCell(d time.Duration, noEnd []int, handed int) string {
	if len(noEnd) == 0 {
		return dur(d)
	}
	nums := make([]string, len(noEnd))
	for i, n := range noEnd {
		nums[i] = fmt.Sprint(n)
	}
	key := "window_open"
	if len(nums) > 1 {
		key = "windows_open"
	}
	why := b.t.f(key, strings.Join(nums, ", "), handed)
	if len(noEnd) >= handed {
		return b.t.f("tokens_unknown", why)
	}
	return b.t.f("tokens_incomplete", dur(d), why)
}

// stageRows is the one walk of every tab: a row per stage name in the order of its first hand-out over the requests given, and
// the rest, what no window holds (the chat's own work, and every unit). A unit of a request has no time, so it marks each of
// that request's stage rows as well: a stage of a harness with no transcript reads unknown, never 0.
func (b *builder) stageRows(spans []*Span, members []member) (rows []*stageRow, rest group) {
	rest, lost := b.outside(members)
	named := func(name string) *stageRow {
		i := slices.IndexFunc(rows, func(r *stageRow) bool { return r.name == name })
		if i < 0 {
			rows, i = append(rows, &stageRow{name: name}), len(rows)
		}
		return rows[i]
	}
	for _, sp := range spans {
		for _, w := range sp.Windows {
			named(w.Stage).add(w)
		}
		for _, name := range stageNames(sp) {
			g := group{why: slices.Concat(lost[sp.Journal.ID], lost[sp.Journal.ID+"/"+name])}
			for _, row := range sp.Rows {
				if row.Stage == name {
					g.rows = append(g.rows, row)
				}
			}
			r := named(name)
			r.g = r.g.with(g)
		}
	}
	return rows, rest
}

// outside is what no window holds, and the lines of each request's units; those of a unit lost to one stage stand under
// `<request>/<stage>` and mark that stage alone.
func (b *builder) outside(members []member) (rest group, lost map[string][]string) {
	lost = map[string][]string{}
	for _, m := range members {
		switch {
		case m.row == nil && m.unit.Stage != "":
			lost[m.unit.Request+"/"+m.unit.Stage] = []string{m.unit.Line()}
		case m.row == nil:
			rest.why = addOnce(rest.why, m.unit.Line())
			for _, id := range b.ticketKeys(m) {
				lost[id] = append(lost[id], m.unit.Line())
			}
		case m.row.Stage == "":
			rest.rows = append(rest.rows, *m.row)
		}
	}
	return rest, lost
}

// unreadable says some request's stage record was not read: a count of stages or their time over these is not known.
func unreadable(spans []*Span) bool {
	return slices.ContainsFunc(spans, func(sp *Span) bool { return sp.Unreadable != nil })
}

// stageNames are the stages a request was handed, each once, in the order of the first hand-out.
func stageNames(sp *Span) (names []string) {
	for _, w := range sp.Windows {
		names = addOnce(names, w.Stage)
	}
	return names
}

// subagents is the number of subagent files among a group's rows, unknown for units alone.
func (b *builder) subagents(g group) string {
	if g.unitsOnly() {
		return b.t.f("unknown")
	}
	var files []string
	for _, r := range g.rows {
		if r.Agent == "subagent" {
			files = addOnce(files, r.File)
		}
	}
	return b.partly(fmt.Sprint(len(files)), g)
}

// canon orders a group's rows and lines, so two unions of the same members compare by figure and not by the order they were added.
func canon(g group) group {
	g.rows = slices.Clone(g.rows)
	slices.SortStableFunc(g.rows, func(x, y Row) int { return cmp.Compare(rowKey(x), rowKey(y)) })
	g.why = slices.Sorted(slices.Values(g.why))
	return g
}

// stageTable is one tab's table: the stage rows, `general chat` when the rest holds a member, the Sum (the union of the rows
// above) and the check against the tab's own total (the Summary's figures for All, the By ticket request group for a request).
// A sum with an unknown part is never said to agree (the Summary's rule).
func (b *builder) stageTable(spans []*Span, members []member, expect group) tbl {
	rows, rest := b.stageRows(spans, members)
	t := tbl{Head: []string{b.t.f("col_stage"), b.t.f("col_handed"), b.t.f("col_agents"), b.t.f("col_requests"), b.t.f("col_tokens"), b.t.f("col_active"),
		b.t.f("col_stage_time"), b.t.f("col_price"), b.t.f("col_complete")}}
	line := func(name, handed, agents string, g group, stageTime string, total bool) {
		t.Rows = append(t.Rows, trow{Total: total, Cells: []cell{plain(name), plain(handed), plain(agents), plain(b.count(g)), b.tokenTotal(g), plain(b.activeCell(g)), plain(stageTime), b.price(g), b.complete(g)}})
	}
	var all group
	handed, spent := 0, time.Duration(0)
	var noEnd []int // numbered over the rows in table order
	for _, r := range rows {
		for _, n := range r.noEnd {
			noEnd = append(noEnd, handed+n)
		}
		all, handed, spent = all.with(r.g), handed+r.handed, spent+r.time
		line(r.name, fmt.Sprint(r.handed), b.subagents(r.g), r.g, b.stageTimeCell(r.time, r.noEnd, r.handed), false)
	}
	if len(rest.rows) > 0 || len(rest.why) > 0 {
		all = all.with(rest)
		line(b.t.f("outside_stages"), "", "", rest, "", false) // general chat is no stage: no stage time
	}
	times, spentCell := fmt.Sprint(handed), b.stageTimeCell(spent, noEnd, handed)
	if unreadable(spans) {
		times, spentCell = b.t.f("unknown"), b.t.f("unknown")
	}
	line(b.t.f("stage_sum"), times, b.subagents(all), all, spentCell, true)
	verdict, a, e := b.t.f("differ"), canon(all), canon(expect)
	switch {
	case len(b.missing(a)) > 0 || len(b.missing(e)) > 0:
		verdict = b.t.f("not_compared")
	case b.tokenTotal(a) == b.tokenTotal(e) && b.price(a) == b.price(e):
		verdict = b.t.f("agree")
	}
	t.Rows = append(t.Rows, trow{Total: true, Cells: plains(b.t.f("stage_check"), "", "", "", "", "", "", "", verdict)})
	return t
}

// byRequest is one table of stages with a tab per free request over it; the first tab, All, walks every request and adds the
// members of none, so its Sum is the Summary's.
func (b *builder) byRequest() view {
	inRequest := map[string][]member{}
	for _, m := range b.members {
		for _, k := range b.ticketKeys(m) {
			inRequest[k] = append(inRequest[k], m)
		}
	}
	ticket := groups(b.members, b.ticketKeys)
	tabs := []tab{{Label: b.t.f("tab_all"), Tables: []tbl{b.stageTable(b.cap.Spans, b.members, b.whole())}}}
	for _, sp := range slices.Backward(b.cap.Spans) {
		id := sp.Journal.ID
		tabs = append(tabs, tab{Label: sp.Journal.Ticket + " \u00b7 " + id, Tables: []tbl{b.stageTable([]*Span{sp}, inRequest[id], ticket[id])}})
	}
	return view{Tabs: tabs}
}

// requestsCard is the number of free requests and, under it, the stages they were handed (the view list is a data row: the
// card must not depend on it); no request is "0".
func (b *builder) requestsCard() card {
	c := card{Label: b.t.f("card_requests"), Values: plains(fmt.Sprint(len(b.cap.Spans)))}
	if len(b.cap.Spans) > 0 {
		stages := 0
		for _, sp := range b.cap.Spans {
			stages += len(stageNames(sp))
		}
		value := b.t.f("requests_stages", stages)
		if unreadable(b.cap.Spans) {
			value = b.t.f("unknown")
		}
		c.Values = append(c.Values, plain(value))
	}
	return c
}

// tariff names the dates of the rate rows behind a price, and what the price is: `none` for a group with no member at all,
// `unknown` for members and no rate row behind them (units alone, or rows none of which was priced), never `none` (AR-28).
func (b *builder) tariff(g group) string {
	if b.loaded.Why != "" {
		return b.t.f("unmeasured", b.loaded.Why)
	}
	dates := b.total(g).Dates
	switch {
	case len(dates) > 0:
	case len(g.rows) == 0 && len(g.why) == 0:
		return b.t.f("none")
	default:
		return b.t.f("unknown")
	}
	return b.t.f("tariff", strings.Join(dates, ", "))
}

// walkTickets is the one loop of the ticket tables (by ticket, waiting): each ticket in journal order with the union of its
// requests, then each request's own line, then `no ticket` and, when it holds a member, `unknown`.
func (b *builder) walkTickets(by map[string]group, ticket func(name string, g group), request func(sp *Span, g group), rest func(name string, g group)) {
	var order []string
	spans := map[string][]*Span{}
	for _, sp := range b.cap.Spans {
		if _, ok := spans[sp.Journal.Ticket]; !ok {
			order = append(order, sp.Journal.Ticket)
		}
		spans[sp.Journal.Ticket] = append(spans[sp.Journal.Ticket], sp)
	}
	for _, name := range order {
		var all group
		for _, sp := range spans[name] {
			all = all.with(by[sp.Journal.ID])
		}
		ticket(name, all)
		for _, sp := range spans[name] {
			request(sp, by[sp.Journal.ID])
		}
	}
	outside := b.t.f("no_ticket")
	if !b.since.IsZero() {
		outside = b.t.f("no_ticket_since", b.since.UTC().Format("2006-01-02"))
	}
	rest(outside, by[noTicket])
	if g, ok := by[unknownKey]; ok {
		rest(b.t.f("unknown"), g)
	}
}

func (b *builder) byTicket() view {
	t := tbl{Head: append([]string{b.t.f("col_ticket"), b.t.f("col_state")}, b.head("col_request")[1:]...)}
	line := func(first, state string, g group, sub bool) []cell {
		cells := b.cells("", g)
		t.Rows = append(t.Rows, trow{Cells: append(plains(first, state), cells[1:]...), Sub: sub})
		return cells
	}
	b.walkTickets(groups(b.members, b.ticketKeys),
		func(name string, g group) {
			part := b.partNote(name)
			c := line(name+part, "", g, false)
			// price, active time, complete: the line's own cells, each under its column's label (review t-10700LOQ F5)
			b.tickets = append(b.tickets, card{Label: b.t.f("card_ticket", name) + part, Values: []cell{
				c[4], behind(b.t.f("col_active")+": ", c[2]), behind(b.t.f("col_complete")+": ", c[5])}})
		},
		func(sp *Span, g group) {
			line(sp.Journal.ID, sp.End, g, true)
			if tail := (group{rows: tailOf(g.rows), why: g.why}); len(tail.rows) > 0 {
				t.Rows = append(t.Rows, trow{Cells: []cell{fig(b.t.f("tail", len(tail.rows), b.tokens(tail).Show, b.price(tail).Show),
					strings.Join(slices.DeleteFunc([]string{b.price(tail).Title, b.tokens(tail).Title}, func(s string) bool { return s == "" }), "; "))}, Sub: true, Wide: true})
			}
		},
		func(name string, g group) { line(name, "", g, false) })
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
	total, whole := wholeTotal(all, sum, unknown)
	for _, k := range kinds {
		n, title := tok(sum[k]), fmt.Sprint(sum[k])
		if n == title {
			title = "" // nothing abbreviated: the hover would repeat the cell
		}
		if all.unitsOnly() { // no row and an unmeasured part is not a known 0, by the rule tokens follows (re-review t-10678LOQ F2)
			n, title = b.t.f("unknown"), ""
		} else if whole { // a share needs a whole total, the ring's own rule (wholeTotal)
			n += " \u2014 " + pct(tenths(sum[k], total)) + "%" // the old page's form: `input \u2014 1.72M \u2014 70.0%`
		}
		if slices.Contains(unknown, k) {
			n += " (" + b.t.f("tokens_unknown", k) + ")"
		}
		t.Rows = append(t.Rows, trow{Cells: []cell{plain(k), fig(n, title)}})
	}
	hot := b.hotShare(all, sum, unknown)
	t.Rows = append(t.Rows, trow{Cells: plains(b.t.f("hot_share"), hot)})
	return view{Notes: b.incomplete(all), Tables: []tbl{t}, Donut: b.ring(all, sum, unknown, hot)}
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
	return pct(tenths(sum["cache_read"], prompt)) + "%"
}

// tenths is the one share rule of the page, the hot share and the ring's arcs alike: part of whole in tenths of a percent,
// rounded half up. Truncation would show 6.6 for 6.67 and make the five arcs sum to 99.8.
func tenths(part, whole int64) int64 { return (part*2000/whole + 1) / 2 }

func pct(t int64) string { return fmt.Sprintf("%d.%d", t/10, t%10) }

// wholeTotal is the one rule of a share: the sum of every kind, and whether it is a whole total (no kind not known, no unit in the
// group, not 0). The composition's shares and the ring's arcs both read it, so the table never shows shares beside a ring that
// draws nothing (review t-10731LOQ F2).
func wholeTotal(all group, sum map[string]int64, unknown []string) (total int64, whole bool) {
	for _, k := range kinds {
		total += sum[k]
	}
	return total, len(unknown) == 0 && len(all.why) == 0 && total > 0
}

// ring draws the kinds' shares over a complete, non-zero total: a kind not known, a unit in the group or a total of 0 draws
// nothing (AR-27: no ring over a part that is not there).
func (b *builder) ring(all group, sum map[string]int64, unknown []string, centre string) *donut {
	total, whole := wholeTotal(all, sum, unknown)
	if !whole {
		return nil
	}
	d := &donut{Label: b.t.f("donut_label"), Centre: centre}
	var done int64
	for i, k := range kinds {
		done = d.add(fmt.Sprintf("a%d", i), k, sum[k], total, done)
	}
	return d
}

// add puts a part's arc after the done tenths of a percent and returns where the next one starts.
func (d *donut) add(class, legend string, part, total, done int64) int64 {
	t := tenths(part, total)
	d.Arcs = append(d.Arcs, arc{class, legend, pct(t), pct(1000 - t), "-" + pct(done)})
	return done + t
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
		t.Rows = append(t.Rows, trow{Cells: plains(name, b.count(by[name]))})
	}
	if hasUnknown {
		t.Rows = append(t.Rows, trow{Cells: plains(b.t.f("unknown"), b.count(unknown))})
	}
	return view{Notes: b.incomplete(b.whole()), Tables: []tbl{t}}
}

// waitMembers is the set of the wait view, built for it only: each wait, each heard file and each unmeasured caller unit (an
// unfound session, a person split not known, a main file not read whole).
func (b *builder) waitMembers() []member {
	var ms []member
	for i := range b.cap.Waits {
		ms = append(ms, member{wait: &b.cap.Waits[i]})
	}
	for i := range b.cap.Heard {
		ms = append(ms, member{heard: &b.cap.Heard[i]})
	}
	for _, u := range b.cap.Unmeasured {
		if u.Agent == "caller" {
			ms = append(ms, member{unit: u})
		}
	}
	return ms
}

// waitKeys: a wait goes under its request; a heard file and a caller unit as a caller unit does (ticketKeys with request "").
func (b *builder) waitKeys(m member) []string {
	switch {
	case m.wait != nil:
		return []string{b.request(m.wait.Request)}
	case m.heard != nil:
		return b.ticketKeys(member{unit: Unmeasured{Session: m.heard.Session}})
	}
	return b.ticketKeys(m)
}

func (b *builder) waitWhole() group {
	return groups(b.waitMembers(), func(member) []string { return []string{"all"} })["all"]
}

// waitCells are Waits, Waiting time and Complete of one group. No wait and no heard file (units alone) is unknown in both
// figures, never 0 (AR-27, AR-28); a figure carries the lines of its units and the count of its files' untimed records; a group
// with no member reads none.
func (b *builder) waitCells(g group) []cell {
	if len(g.waits) == 0 && len(g.heard) == 0 {
		if len(g.why) == 0 {
			return plains(b.t.f("none"), b.t.f("none"), b.t.f("none"))
		}
		return []cell{plain(b.partly("", g)), plain(b.partly("", g)), b.done(g.why)}
	}
	var total time.Duration
	for _, w := range g.waits {
		from, _ := parse(w.From)
		to, _ := parse(w.To)
		total += to.Sub(from)
	}
	var gaps []string
	k := b.untimedIn(nil, g.waits, g.heard)
	if k > 0 {
		gaps = append(gaps, b.t.f("untimed_records", k))
	}
	return []cell{plain(b.partly(fmt.Sprint(len(g.waits)), g, gaps...)), plain(b.partly(dur(total), g, gaps...)), b.done(append(slices.Clone(gaps), g.why...))}
}

// wait is the person's waiting by ticket: a gap that ends at the person's message, whole: a night shows as
// its hours, and no request's active time holds it (W-731IMT).
func (b *builder) wait() view {
	t := tbl{Head: []string{b.t.f("col_ticket"), b.t.f("col_waits"), b.t.f("col_waiting_time"), b.t.f("col_complete")}}
	line := func(first string, g group, sub bool) {
		t.Rows = append(t.Rows, trow{Cells: append(plains(first), b.waitCells(g)...), Sub: sub})
	}
	b.walkTickets(groups(b.waitMembers(), b.waitKeys),
		func(name string, g group) { line(name+b.partNote(name), g, false) },
		func(sp *Span, g group) { line(sp.Journal.ID, g, true) },
		func(name string, g group) { line(name, g, false) })
	return view{Notes: []string{b.t.f("wait_note")}, Tables: []tbl{t}}
}

func (b *builder) warnings() view {
	var lines []string // sums that differ first, then the page's own lines, then the rest
	if b.differ {
		lines = append(lines, b.t.f("groupings_differ"))
	}
	lines = append(lines, b.own...)
	if b.loaded.Why != "" {
		lines = append(lines, b.t.f("rates_none", b.loaded.Why))
	}
	lines = slices.Concat(lines, b.loaded.Notes, b.cap.Journal, b.cap.Warnings, b.whole().why)
	for _, m := range b.cap.Unmatched {
		lines = append(lines, b.t.f("journal_unmatched", m.Request, m.End))
	}
	if b.loaded.Why == "" { // with no rate list its own line stands above, and every model would repeat it
		for _, w := range b.total(b.whole()).Why {
			lines = addOnce(lines, w)
		}
	}
	if len(lines) == 0 {
		lines = []string{b.t.f("unmeasured_none")}
	}
	t := tbl{Head: []string{b.t.f("col_what")}, Notes: b.rest(nil, len(lines))}
	for _, line := range lines[:min(len(lines), linesShown)] {
		t.Rows = append(t.Rows, trow{Cells: plains(line)})
	}
	return view{Tables: []tbl{t}}
}

// The palette is the old dashboard's dark one (old map Q5); each text and background pair is at least 4.5:1 (WCAG), measured
// in the hand-back of t-10697LOQ. Tabs are radio inputs and labels, the ring inline SVG: the CSP allows no script.
var pageTemplate = template.Must(template.New("page").Parse(`{{define "value"}}{{if .Square}}<span class="sev {{.Square}}"><i class="sq"></i>{{.Show}}</span>{{else if .Pill}}<span class="pill {{.Pill}}">{{.Show}}</span>{{else if .Tone}}<span class="{{.Tone}}">{{.Show}}</span>{{else if .ID}}<span class="case"><span class="t">{{.Show}}</span><span class="id">{{.ID}}</span></span>{{else}}{{.Show}}{{end}}{{end}}{{define "table"}}{{$n := len .Head}}<div class="wrap"><table><thead><tr>{{range .Head}}<th>{{.}}</th>{{end}}</tr></thead><tbody>
{{range .Rows}}<tr{{if .Sub}} class="sub"{{else if .Total}} class="total"{{end}}>{{if .Wide}}<td colspan="{{$n}}"{{with (index .Cells 0).Title}} title="{{.}}"{{end}}>{{(index .Cells 0).Show}}</td>{{else}}{{$r := .}}{{range $i, $c := .Cells}}<td{{if $r.IsPrice $i}} class="money"{{end}}{{with $c.Title}} title="{{.}}"{{end}}>{{template "value" $c}}</td>{{end}}{{end}}</tr>
{{end}}</tbody></table></div>{{end}}{{define "cards"}}<div class="cards">{{range .}}<div class="card {{.Class}}{{if .Long}} long{{end}}"><p class="k">{{.Label}}</p>{{range .Values}}<p class="v"{{with .Title}} title="{{.}}"{{end}}>{{template "value" .}}</p>{{end}}</div>{{end}}</div>{{end}}{{define "donut"}}<div class="donutbox"><svg class="donut" viewBox="0 0 42 42" role="img" aria-label="{{.Label}}"><g transform="rotate(-90 21 21)">{{range .Arcs}}<circle class="{{.Class}}" cx="21" cy="21" r="15.9155" pathLength="100" stroke-dasharray="{{.Len}} {{.Rest}}" stroke-dashoffset="{{.Offset}}"/>{{end}}</g><text x="21" y="22.5" text-anchor="middle">{{.Centre}}</text>{{with .Sub}}<text class="sub" x="21" y="27" text-anchor="middle">{{.}}</text>{{end}}</svg>
<ul class="legend">{{range .Arcs}}<li class="{{.Class}}"><i></i>{{.Kind}}</li>{{end}}</ul></div>{{end}}{{define "parts"}}{{range .}}{{if .Title}}<h3>{{.Title}}</h3>{{end}}{{range .Notes}}<p class="note">{{.}}</p>{{end}}{{if .Head}}{{template "table" .}}{{end}}{{range .Folds}}<details class="lvl"{{if .Open}} open{{end}}><summary{{with .Title}} title="{{.}}"{{end}}>{{.Name}}{{if not .Bare}} — {{with .Total}}{{.}}: {{end}}{{range $i, $c := .Counts}}{{if $i}} · {{end}}{{template "value" $c}}{{end}}{{end}}</summary>{{if .Rows}}{{template "table" .}}{{end}}{{range .Notes}}<p class="note">{{.}}</p>{{end}}</details>{{end}}{{end}}{{end}}{{define "light"}}<svg width="110" height="110" role="img" aria-label="{{.Light}}">{{range .Ring}}{{if .Len}}<circle class="{{.Tone}}" r="47.0" cx="55" cy="55" fill="none" stroke="currentColor" stroke-width="16" stroke-dasharray="{{.Len}} {{.Rest}}" stroke-dashoffset="{{.Offset}}"/>{{end}}{{end}}<text x="55" y="53" text-anchor="middle" fill="#e6e6e6" font-size="22" font-weight="700">{{.Total}}</text><text x="55" y="71" text-anchor="middle" fill="#b6bec8" font-size="11">{{.Unit}}</text></svg><div class="wleg">{{range $i, $r := .Ring}}{{if $i}} &middot; {{end}}<span class="{{.Tone}}">&#9679; {{.Legend}}</span>{{end}}</div>{{end}}{{define "pyramid"}}<svg width="340" height="{{.Height}}" role="img" aria-label="{{.Title}}"><path d="{{.Outline}}" stroke="#3a4150" stroke-dasharray="4 4" fill="none"/>{{range .Tiers}}<g><title>{{.Name}}</title>{{$size := .Size}}{{range .Lines}}<text x="2" y="{{.Y}}" fill="#b6bec8" font-size="{{$size}}">{{.Text}}</text>{{end}}{{range .Segs}}<rect class="{{.Tone}}" x="{{.X}}" y="{{.Y}}" width="{{.W}}" height="22" rx="5" fill="currentColor"/>{{if .Count}}<text x="{{.Mid}}" y="{{.Base}}" text-anchor="middle" fill="#0e1013" font-size="12" font-weight="700">{{.Count}}</text>{{end}}{{end}}</g>{{end}}</svg>{{end}}{{define "trends"}}{{with .}}<figure class="trends">{{with .Title}}<h3>{{.}}</h3>{{end}}<p class="note">{{.Note}}</p><div class="tr">{{range .Cards}}<div class="tc"><p class="tk">{{.Label}}</p><p class="tbig" title="{{.Title}}">{{.Figure}}</p>{{with .Sub}}<p class="tsm">{{.}}</p>{{end}}{{with .From}}<p class="tsm">{{.}}</p>{{end}}<svg class="ch" viewBox="0 0 520 132" role="img" aria-label="{{.Label}}">{{range .Grid}}<line x1="52" x2="520" y1="{{.Y}}" y2="{{.Y}}"/><text x="46" y="{{.Y}}" dy="3" text-anchor="end">{{.Text}}</text>{{end}}{{range .Slots}}{{with .Line}}<line class="ln {{.Class}}{{if .Dashed}} dashed{{end}}" x1="{{.X1}}" y1="{{.Y1}}" x2="{{.X2}}" y2="{{.Y2}}"/>{{end}}{{end}}{{range .Slots}}<g{{if .Now}} class="now"{{end}}><title>{{.Title}}</title><rect class="hit" x="{{.X}}" y="8" width="{{.W}}" height="104"/>{{$s := .}}{{range .Bars}}<rect class="b {{.Class}}" x="{{$s.X}}" y="{{.Y}}" width="{{$s.W}}" height="{{.H}}"/>{{end}}{{with .Point}}<circle class="pt {{.Class}}{{if .Hollow}} hollow{{end}}" cx="{{$s.Mid}}" cy="{{.Y}}" r="3.5"/>{{end}}{{with .Dash}}<rect class="dash" x="{{$s.X}}" y="{{.Y}}" width="{{$s.W}}" height="{{.H}}"/>{{end}}</g>{{with .Date}}<text x="{{$s.Mid}}" y="128" text-anchor="middle">{{.}}</text>{{end}}{{end}}</svg>{{with .Legend}}<p class="tsm">{{range .}}<span class="key {{.Square}}"><i></i>{{.Show}}</span>{{end}}</p>{{end}}{{with .Under}}<p class="note">{{.}}</p>{{end}}</div>{{end}}</div></figure>{{end}}{{end}}{{define "tabs"}}<div class="rq">{{$id := .ID}}{{range $i, $t := .Tabs}}<input type="radio" class="tin" name="{{$id}}" id="{{$id}}-{{$i}}"{{if eq $i 0}} checked{{end}}><label for="{{$id}}-{{$i}}">{{$t.Label}}</label><div class="panel">{{with $t.Name}}<h3>{{.}}</h3><p class="note">{{$t.ID}}</p>{{end}}{{with $t.Cards}}{{template "cards" .}}{{end}}{{range $t.Notes}}<p class="note">{{.}}</p>{{end}}{{template "trends" $t.Trends}}{{with $t.Pyramid}}<div class="wcards mini"><div class="wcard"><h3>{{.Light}}</h3>{{template "light" .}}</div><div class="wcard"><h3>{{.Title}}</h3>{{template "pyramid" .}}</div></div>{{end}}{{with $t.Blocks}}<h3>{{$t.Glance}}</h3><div class="wcards mini glance">{{range .}}<div class="wcard"><h3>{{.Name}}</h3>{{with .Ring}}{{template "donut" .}}{{else}}<p class="note">{{.Empty}}</p>{{end}}</div>{{end}}</div>{{range .}}<div class="blk {{.Class}}"><h2>{{.Title}}</h2>{{range .Notes}}<p class="note">{{.}}</p>{{end}}{{with .Cards}}{{template "cards" .}}{{end}}{{template "trends" .Trends}}{{template "parts" .Tables}}</div>{{end}}{{end}}{{template "parts" $t.Tables}}</div>{{end}}</div>{{end}}<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>{{.Title}}</title>
<style>
body{font:14px/1.5 -apple-system,'Segoe UI',Arial,sans-serif;margin:0 auto;max-width:1160px;padding:26px;color:#e6e9ef;background:#101216}
:root{color-scheme:dark}
h1{font-size:21px;margin:0 0 2px}h2{font-size:12px;text-transform:uppercase;letter-spacing:.08em;color:#8b929c;margin:4px 0 10px}
h3{font-size:13px;margin:16px 0 6px;color:#c9ced6}
nav{margin:10px 0}nav a{margin-right:12px;color:#2297F6}.built,.note{color:#8b929c;margin:2px 0}.built{font-size:12px}
section{background:#14171c;border:1px solid #262a31;border-radius:12px;padding:16px 18px;margin:14px 0;overflow-x:auto}
.wrap{overflow-x:auto}table{border-collapse:collapse;margin:6px 0;width:100%}
th,td{text-align:left;padding:5px 12px;border-bottom:1px solid #262a31;vertical-align:top;overflow-wrap:break-word;font-size:12.5px;font-variant-numeric:tabular-nums}
th{color:#8b929c;font-size:10.5px;text-transform:uppercase;letter-spacing:.06em;border-bottom-color:#363b44}
tr.sub td:first-child{padding-left:28px}tr.sub{color:#c7cdd9}.money{color:#FDB022}
.tin{position:absolute;opacity:0}.pills{display:flex;flex-wrap:wrap;gap:6px;margin:16px 0 4px}
.pills label,.rq label{padding:7px 18px;border-radius:999px;background:#14171c;border:1px solid #262a31;color:#8b929c;font-size:13px;cursor:pointer}
.panel{display:none}
.rq{display:flex;flex-wrap:wrap;gap:6px;margin:8px 0 4px}.rq label{order:0}.rq .panel{order:1;flex:0 0 100%}
.rq .tin:checked+label{border-color:#2297F6;color:#e6e9ef}.rq .tin:checked+label+.panel{display:block}
.rq .tin:focus-visible+label{outline:2px solid #2dd4a0;outline-offset:2px}
.rq td:first-child{font-weight:600;color:#e6e9ef}tr.total td{font-weight:700;color:#e6e9ef}tr.total td.money{color:#FDB022}
#t-testing:checked~.p-testing,#t-cost:checked~.p-cost,#t-factory:checked~.p-factory,#t-archive:checked~.p-archive{display:block}
#t-testing:checked~.pills [for=t-testing],#t-cost:checked~.pills [for=t-cost],#t-factory:checked~.pills [for=t-factory],#t-archive:checked~.pills [for=t-archive]{border-color:#2297F6;color:#e6e9ef}
#t-testing:focus-visible~.pills [for=t-testing],#t-cost:focus-visible~.pills [for=t-cost],#t-factory:focus-visible~.pills [for=t-factory],#t-archive:focus-visible~.pills [for=t-archive]{outline:2px solid #2dd4a0;outline-offset:2px}
.cards{display:flex;flex-wrap:wrap;gap:12px;margin:14px 0}
.card{display:flex;flex-direction:column;background:#14171c;border:1px solid #262a31;border-top:3px solid var(--c);border-radius:10px;padding:12px 16px;min-width:168px;max-width:100%;box-sizing:border-box}
.card p{margin:0;overflow-wrap:anywhere}.card .k{order:2;font-size:10px;text-transform:uppercase;letter-spacing:.08em;color:#8b929c;margin-top:2px}
.card .v{order:3;font-size:11px;color:#98a1ab}.card .k+.v{order:1;font-size:24px;font-weight:700;color:#e6e9ef;font-variant-numeric:tabular-nums}
.card.long .k+.v{font-size:11px;font-weight:400;color:#e6e9ef}
.p-testing .card,.p-factory .card{width:172px;padding:12px}.p-testing .card .k+.v,.p-factory .card .k+.v{line-height:1.2}
.p-testing td[title],.p-factory td[title],.p-factory td:last-child{overflow-wrap:anywhere}
.beside{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start}.beside .wrap{flex:1 1 300px}
.donutbox{flex:0 1 220px;text-align:center}.donut{width:200px;max-width:100%;fill:none}.donut circle{stroke-width:6;stroke:var(--c)}
.donut text{fill:#e6e9ef;font-size:5px;stroke:none}.legend{list-style:none;padding:0;margin:6px 0;text-align:left}
.legend i{display:inline-block;width:12px;height:12px;border-radius:2px;margin-right:6px;background:var(--c)}
.wcards.mini{display:flex;flex-wrap:wrap;align-items:stretch;margin:8px 0 4px;gap:10px}
.wcards.mini .wcard{background:#14171c;border:1px solid #262b33;border-radius:10px;padding:10px 14px;flex:0 1 auto;min-width:0;overflow:hidden}.wcard h3{margin:0 0 10px;font-size:13.5px;color:#e6e6e6}
.wleg{margin-top:8px;font-size:12px;color:#aab3bd}.ok{color:#2dd4a0}.warn{color:#F9303C}.skip{color:#FDB022}
details.lvl{margin:8px 0}details.lvl summary{cursor:pointer;background:#14171c;border:1px solid #262b33;border-radius:8px;padding:8px 12px;color:#c8cdd4;font-size:13px}details.lvl summary:hover{border-color:#3a4150}
details.lvl>*:not(summary){margin-left:20px;margin-right:4px}details.lvl[open]{border-left:2px solid #23272f;border-radius:0 0 0 8px;padding-bottom:8px}
details.lvl .wrap{overflow:visible}details.lvl table{margin:6px 0 12px}details.lvl td[title]{cursor:help;white-space:nowrap;text-decoration:underline dotted #3a4150}
.pill{white-space:nowrap;display:inline-block;padding:1px 8px;border-radius:9px;font-size:11px;border:1px solid #363b44}
.p-ok{color:#2dd4a0;border-color:#2dd4a0}.p-bug{color:#F9303C;border-color:#F9303C}.p-env{color:#FDB022;border-color:#FDB022}.p-grey{color:#98a1ab}
.case{position:relative;display:block;cursor:help}.case .t{color:#e6e6e6}
.case .id{display:none;position:absolute;left:0;top:100%;z-index:9;width:max-content;max-width:min(560px,80vw);padding:6px 9px;background:#1c2027;border:1px solid #3a4150;border-radius:6px;box-shadow:0 6px 18px rgba(0,0,0,.5);font:11px/1.35 Consolas,monospace;color:#c9ced6;white-space:normal;word-break:break-all}.case:hover .id{display:block}
.whole{white-space:nowrap}.sev{color:var(--c);display:inline-block;position:relative;padding-left:16px}.sq{position:absolute;left:0;top:.3em;width:10px;height:10px;border-radius:2px;background:currentColor}
@media(max-width:760px){details.lvl>*:not(summary){margin-left:0}.lvl{min-width:0;overflow-x:auto}details.lvl .wrap{overflow-x:auto}}
.trends{margin:14px 0}.tr{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px;margin:6px 0}
.tc{border:1px solid #262b33;border-radius:12px;padding:14px 16px}.tc p{margin:0}.tk{color:#b6bec8;font-size:12px}.tbig{font-size:24px;font-weight:700;color:#fff;overflow-wrap:anywhere}.tsm{color:#8f98a3;font-size:12px}
.ch{width:100%;height:auto;margin:6px 0}.ch line{stroke:#262a31}.ch text{fill:#8b929c;font-size:10px}.ch .hit{fill:transparent}.ch .b{fill:var(--c)}.ch .ln,.ch .pt{stroke:var(--c);stroke-width:2;fill:var(--c)}.ch .ln.dashed{stroke-dasharray:4 3;opacity:.7}.ch .pt.hollow{fill:#14171c}.ch .now{opacity:.45}.ch .dash{fill:none;stroke:#c9ced6;stroke-dasharray:3 3}
.key{margin-right:10px}.key i{display:inline-block;width:9px;height:9px;border-radius:2px;margin-right:4px;background:var(--c)}
@media(max-width:760px){.tr{grid-template-columns:minmax(0,1fr)}}
.a0{--c:#2297F6}.a1{--c:#2dd4a0}.a2{--c:#FDB022}.a3{--c:#F9303C}.a4{--c:#C084FC}
.s0{--c:#F9303C}.s1{--c:#FF7A1A}.s2{--c:#FDB022}.s3{--c:#2297F6}.s4{--c:#98a1ab}
.wcards.mini.glance .wcard{flex:1 1 240px}.blk .card{flex:1 1 150px;width:auto;min-width:0}.donut text.sub{font-size:3px}.kw{color:var(--c)}.blk details.lvl td[title]{white-space:normal}
.blk{border:1px solid #262a31;border-left:4px solid var(--c);border-radius:14px;padding:12px 18px;margin:14px 0;background:color-mix(in srgb,var(--c) 5%,transparent)}
@media(max-width:700px){body{padding:12px}section{padding:12px}nav a{display:inline-block;margin:2px 10px 2px 0}.card{flex:1 1 140px;min-width:0}}
</style></head><body>
<header><h1>{{.Title}}</h1><p class="built">{{.Built}}</p><p class="note">{{.RefreshNote}}</p>{{with .Archived}}<p class="note">{{.}}</p>{{end}}</header>
<div class="tabs"><input type="radio" class="tin" name="tab" id="t-testing" checked><input type="radio" class="tin" name="tab" id="t-cost"><input type="radio" class="tin" name="tab" id="t-factory"><input type="radio" class="tin" name="tab" id="t-archive">
<div class="pills"><label for="t-testing">{{index .Tabs 0}}</label><label for="t-cost">{{index .Tabs 1}}</label><label for="t-factory">{{index .Tabs 2}}</label><label for="t-archive">{{index .Tabs 3}}</label></div>
<div class="panel p-testing"><section id="{{.Testing.ID}}">{{template "tabs" .Testing}}</section></div>
<div class="panel p-cost">
{{template "cards" .Cards}}
<nav>{{range .Views}}<a href="#{{.ID}}">{{.Title}}</a>{{end}}</nav>
{{range .Views}}<section id="{{.ID}}"><h2>{{.Title}}</h2>{{range .Notes}}<p class="note">{{.}}</p>{{end}}
{{template "trends" .Trends}}{{if .Donut}}<div class="beside">{{end}}{{template "parts" .Tables}}{{if .Tabs}}{{template "tabs" .}}{{end}}{{with .Donut}}{{template "donut" .}}</div>{{end}}</section>
{{end}}</div>
<div class="panel p-factory"><section id="{{.Factory.ID}}">{{template "tabs" .Factory}}</section></div>
<div class="panel p-archive"><section id="archive">{{with .Archive}}{{with .Empty}}<p class="note">{{.}}</p>{{end}}{{range .Blocks}}<details class="lvl"{{if .Open}} open{{end}}><summary>{{.Name}}</summary>{{template "table" .}}</details>{{end}}<p class="note">{{.How}}</p>{{end}}</section></div></div>
</body></html>
`))

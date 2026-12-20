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

	"factory/tools/journal"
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

// cell is what a table cell and a card value show, and the hover title that holds the exact value. One value per figure keeps its
// one source (the cards, the summary and the tables repeat the same cell) and the compare sites exact with `==`: two cells that show
// alike but differ exactly differ in Title. Two fields, never one string with a separator: data text (a model id, a file name) may
// hold any byte, and a separator inside the text could be forged by it (review t-10731LOQ F1; owner W-677LOQ, W-678LOQ, W-679LOQ).
type cell struct{ Show, Title string }

func plain(s string) cell { return cell{Show: s} }

func fig(shown, title string) cell {
	if title == shown {
		title = ""
	}
	return cell{shown, title}
}

// behind is a cell behind a prefix, keeping its hover title.
func behind(prefix string, c cell) cell { return cell{prefix + c.Show, c.Title} }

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
	Head  []string
	Rows  []trow
}
type trow struct {
	Cells []cell
	Sub   bool
	Price int  // the 1-based index of the list price cell, 0 none: the old page's amber `money` colour
	Wide  bool // one cell across the whole row (the tail sub-line)
	Total bool // a Sum or check row of the stage table
}
type tab struct {
	Label string
	Table tbl
}
type view struct {
	ID, Title string
	Notes     []string
	Tables    []tbl
	Tabs      []tab  // a view of one table per tab (by_request): radios, labels and panels, no script
	Donut     *donut // the token composition's ring, drawn beside its table only over a known, non-zero total
}

// donut is the inline SVG ring: Arcs are each kind's share of the known total, Centre the table's own hot-share string.
type donut struct {
	Label, Centre string
	Arcs          []arc
}
type arc struct{ Class, Kind, Len, Rest, Offset string }

func (r trow) IsPrice(i int) bool { return r.Price == i+1 }

// markPrice marks the list price cell of every row of a view's tables and of its tabs' tables, found by the column's own head
// (review t-10719LOQ: the by_request stage tables rendered white beside amber prices elsewhere).
func markPrice(v view, head string) {
	tables := slices.Clone(v.Tables)
	for _, t := range v.Tabs {
		tables = append(tables, t.Table)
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
	Refresh      string // the button's label
	RefreshOff   string // the line a snapshot shows where a refresh cannot run (opened as a file, or the fetch failed)
	Notes        []string
	Views        []view
	Cards        []card
	Tabs         [3]string // Testing, Cost, Factory
	PhTesting    string
	PhFactory    string
}

// builder holds one build's inputs.
type builder struct {
	t      text
	c      config
	cap    Captured
	loaded Loaded
	spans  map[string]interval // each request's active interval by rowKey
	// members is the set every view groups (rows, then unmeasured units); the maps are what a unit's keys read.
	members    []member
	spanIDs    map[string]bool
	stagesOf   map[string][]journal.Stage // session|request -> its launches, one per request, stage, session and At
	launchList []journal.Stage            // every launch once, in the journal's order
	cardOf     map[string]cell            // the summary cells the cards repeat: spend, tokens_inout, tokens_total, wait, same
	tickets    []card                     // one card per ticket, from its by-ticket line
}

// longValue is the length in runes above which a card's first value is set in the small type (review t-10708LOQ F5).
const longValue = 24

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
	b := &builder{c: c, t: text(c.Labels["en"]), cardOf: map[string]cell{}}
	notes := b.language(s)
	b.loaded = Load(filepath.Join(s.Package, "data", "rates.yaml"), filepath.Join(s.Work, folder, "rates.yaml"))
	b.cap = Capture(s, b.loaded.Rates, "")
	if line := buildError(s); line != "" {
		b.cap.Warnings = append(b.cap.Warnings, line)
	}
	b.index()
	b.timelines()
	build := map[string]func() view{
		"summary": b.summary, "by_request": b.byRequest, "by_ticket": b.byTicket, "by_model": b.byModel, "by_day": b.byDay,
		"token_composition": b.composition, "top_tools": b.topTools, "human_wait": b.wait, "warnings": b.warnings,
	}
	p := Page{Title: b.t.f("page"), Built: b.t.f("built") + " " + now.UTC().Format(time.RFC3339), Notes: notes,
		Refresh: b.t.f("refresh"), RefreshOff: b.t.offLine(s),
		Tabs: [3]string{b.t.f("tab_testing"), b.t.f("tab_cost"), b.t.f("tab_factory")}, PhTesting: b.t.f("placeholder_testing"), PhFactory: b.t.f("placeholder_factory")}
	built := map[string]bool{}
	for _, r := range c.Rows {
		fn, ok := build[r.ID]
		if !ok {
			return nil, fmt.Errorf("package data dashboard.yaml: view %q has no builder", r.ID)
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
			build[id]()
		}
	}
	p.Cards = slices.Concat([]card{b.requestsCard(), {Label: b.t.f("card_spend"), Values: []cell{b.cardOf["spend"]}}}, b.tickets,
		[]card{{Label: b.t.f("card_tokens"), Values: []cell{b.cardOf["tokens_total"], b.cardOf["tokens_inout"]}},
			{Label: b.t.f("card_wait"), Values: []cell{b.cardOf["wait"]}}, {Label: b.t.f("card_same"), Values: []cell{b.cardOf["same"]}}})
	for i := range p.Cards {
		p.Cards[i].Class = fmt.Sprintf("a%d", i%5) // the old page's top border by card index, the five palette colours cycling
		// CSS cannot measure a string: a long first value (an unmeasured unit's line after the price) is set in the small type here
		p.Cards[i].Long = utf8.RuneCountInString(p.Cards[i].Values[0].Show) > longValue
	}
	var out strings.Builder
	if err := pageTemplate.Execute(&out, p); err != nil {
		return nil, err
	}
	return []byte(out.String()), nil
}

// buildError is the one line of a non-empty build-error.txt (a cut or failed end build); absent, empty or unreadable shows nothing
// (review t-10704LOQ F3). pageEnd empties the file before its build, so a good end build leaves no old line.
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

// shownPlace is the page's place as a person reads it: relative to the project root, slash-separated (RULES Delivery). cmd.go::page prints
// it through this function, and text.offLine (serve.go) builds the off line from it.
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

func money(t Total, signs map[string]string, tt text) cell {
	var parts, exact []string
	for _, cur := range slices.Sorted(maps.Keys(t.Money)) {
		sign := cur + " "
		if sg, ok := signs[strings.ToLower(cur)]; ok { // a data key is lower case (local.DecodeJSON)
			sign = sg
		}
		lo, hi := t.Money[cur][0], t.Money[cur][1]
		if lo.Cmp(hi) == 0 {
			parts, exact = append(parts, shownAmount(sign, lo)), append(exact, sign+Amount(lo))
		} else {
			parts = append(parts, shownAmount(sign, lo)+" to "+shownAmount(sign, hi))
			exact = append(exact, sign+Amount(lo)+" to "+sign+Amount(hi))
		}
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
// session and stage as known. An unmeasured unit is never a side list joined to the rows by a matcher: a view grouped by a key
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
	switch {
	case m.row != nil:
		return m.row.Session
	}
	return m.unit.Session
}

// group is the members under one key: the measured rows and the lines of the units. A unit with no row at all (an unfound
// session, a killed launch, an absent child file) marks every sum it is a member of: an unknown is never a known 0 (AR-27, AR-28).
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

// index makes the member set, rows first, and the facts the keys of a unit read: the requests with a span and the stages of each launch by session and request.
func (b *builder) index() {
	b.spanIDs, b.stagesOf = map[string]bool{}, map[string][]journal.Stage{}
	for _, sp := range b.cap.Spans {
		b.spanIDs[sp.Journal.ID] = true
	}
	seen := map[string]bool{}
	for _, st := range b.cap.Stages {
		k := keyOf(st)
		if seen[k] { // two events at one At are one launch
			continue
		}
		seen[k] = true
		b.launchList = append(b.launchList, st)
		b.stagesOf[st.Session+"|"+st.Request] = append(b.stagesOf[st.Session+"|"+st.Request], st)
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
		if m.row.Stage == "" { // a launch's request with no time: the stage is not known (F8)
			return []string{unknownKey}
		}
		return []string{launchKey(m.row.Request, m.row.Stage, m.row.Session, m.row.LaunchAt)}
	}
	var keys []string
	for _, st := range b.stagesOf[m.unit.Session+"|"+m.unit.Request] {
		if m.unit.Stage == "" || m.unit.Stage == st.Stage {
			keys = append(keys, keyOf(st))
		}
	}
	return keys
}

// launchKey names one launch: its request, stage, session and the At of its journal event. Without the At every event of one
// stage in one resumed session read the same group and each launch row repeated the session's sum (n7-20: three free_check rows
// of $0.826244 each). A zero At (a row after the last launch) keeps its own key.
func launchKey(request, stage, session string, at time.Time) string {
	k := request + "|" + stage + "|" + session + "|"
	if !at.IsZero() {
		k += at.UTC().Format(time.RFC3339Nano)
	}
	return k
}

func keyOf(st journal.Stage) string { return launchKey(st.Request, st.Stage, st.Session, st.At) }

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
	same := true
	for _, x := range ways {
		add(x.key, fig(fmt.Sprintf("%s, %s", b.count(x.g), b.price(x.g).Show), b.price(x.g).Title))
		same = same && len(x.g.rows) == len(all.rows) && b.price(x.g) == b.price(all)
	}
	verdict := b.t.f("differ")
	switch {
	case len(b.missing(all)) > 0:
		verdict = b.t.f("not_compared") // a sum with an unknown part is never said to agree
	case same:
		verdict = b.t.f("agree")
	}
	add("sum_same", plain(verdict))
	b.cardOf["spend"], b.cardOf["tokens_inout"], b.cardOf["tokens_total"], b.cardOf["wait"], b.cardOf["same"] = b.price(all), b.tokensOf(all, inOut), b.tokenTotal(all), waiting, plain(verdict)
	return view{Tables: []tbl{t}}
}

// run is one stage run of a request: a stage in one session, with the launches (journal stage events) it was started by.
type run struct {
	stage, session string
	launches       []journal.Stage
}

// runsWhere is the stage runs of the launches that pass keep, in the order of their first launch.
func (b *builder) runsWhere(keep func(journal.Stage) bool) []*run {
	var runs []*run
	for _, st := range b.launchList {
		if !keep(st) {
			continue
		}
		i := slices.IndexFunc(runs, func(r *run) bool { return r.stage == st.Stage && r.session == st.Session })
		if i < 0 {
			runs = append(runs, &run{stage: st.Stage, session: st.Session})
			i = len(runs) - 1
		}
		runs[i].launches = append(runs[i].launches, st)
	}
	return runs
}

// runsOf is the stage runs of a request.
func (b *builder) runsOf(id string) []*run {
	return b.runsWhere(func(st journal.Stage) bool { return st.Request == id })
}

// stageRow is one row of a stage table: a stage NAME over all its launches, with one sub-row per session that ran it.
type stageRow struct {
	name     string
	launches int
	g        group
	second   []string    // the distinct second-sum verdicts of its launches
	harness  float64     // the sum of the launches' duration_s (the journal's own list, not the captured rows)
	noTime   []int       // the 1-based numbers, among this row's launches, of those with no duration_s
	subs     []*stageRow // the sessions of the stage in first-launch order, each named by its session
}

// harnessCell is a launch time in the Active time's format. duration_s is omitted from the journal when 0 (AR-27) and a launch of
// the factory's own clock is never 0 s, so a launch with none is old data: the known sum is shown with the incomplete form naming
// those launches (`launch 3 of 11 has no time`), never 0s for a launch that has no time (L-556LOQ).
func (b *builder) harnessCell(secs float64, noTime []int, launches int) string {
	figure := dur(time.Duration(secs * float64(time.Second)))
	if len(noTime) == 0 {
		return figure
	}
	nums := make([]string, len(noTime))
	for i, n := range noTime {
		nums[i] = fmt.Sprint(n)
	}
	key := "launch_no_time"
	if len(nums) > 1 {
		key = "launches_no_time"
	}
	why := b.t.f(key, strings.Join(nums, ", "), launches)
	if len(noTime) >= launches { // no launch has a time: no figure, the page's unknown text names them (review t-10736LOQ F1)
		return b.t.f("tokens_unknown", why)
	}
	return b.t.f("tokens_incomplete", figure, why)
}

// named is the row of that name in the list, appended when it is not there yet.
func named(list *[]*stageRow, name string) *stageRow {
	i := slices.IndexFunc(*list, func(x *stageRow) bool { return x.name == name })
	if i < 0 {
		*list = append(*list, &stageRow{name: name})
		i = len(*list) - 1
	}
	return (*list)[i]
}

// add counts one launch into the row (kept apart so the walk in stageRows stays within the nesting cap).
func (r *stageRow) add(g group, v string, secs float64) {
	r.launches++
	r.harness += secs
	if secs <= 0 {
		r.noTime = append(r.noTime, r.launches)
	}
	r.g = r.g.with(g)
	if v != "" {
		r.second = addOnce(r.second, v)
	}
}

// stageRows is the one walk of every tab: a row per stage name in the order of its first launch over the runs given (a stage run
// twice is one row, its launches summed by `group.with`, no second arithmetic) and the group no launch holds (the main chat's own
// requests, a row with no time or after the last launch; on All also the members of no request). Only what index() read is used.
func (b *builder) stageRows(runs []*run, members []member) (rows []*stageRow, rest group) {
	by := groups(members, b.launchKeys)
	for _, r := range runs {
		row := named(&rows, r.stage)
		for _, st := range r.launches {
			g, v := by[keyOf(st)], b.second(st.Session, st.Request)
			delete(by, keyOf(st))
			row.add(g, v, st.DurationS)
			named(&row.subs, r.session).add(g, v, st.DurationS)
		}
	}
	return rows, merged(by)
}

// canon orders a group's rows and lines, so two unions of the same members compare by figure and not by the order they were added.
func canon(g group) group {
	g.rows = slices.Clone(g.rows)
	slices.SortStableFunc(g.rows, func(x, y Row) int { return cmp.Compare(rowKey(x), rowKey(y)) })
	g.why = slices.Sorted(slices.Values(g.why))
	return g
}

// stageTable is one tab's table: the stage rows (on a request tab a stage of several sessions with a sub-row per session),
// `general chat` when the rest holds a member, the Sum (the union of the rows above, not of the sub-rows) and the check against the
// tab's own total (the Summary's figures for All, the By ticket request group for a request). A sum with an unknown part is never
// said to agree (the Summary's rule).
func (b *builder) stageTable(rows []*stageRow, rest, expect group, subRows bool) tbl {
	t := tbl{Head: []string{b.t.f("col_stage"), b.t.f("col_agents"), b.t.f("col_launches"), b.t.f("col_requests"), b.t.f("col_tokens"), b.t.f("col_active"),
		b.t.f("col_harness"), b.t.f("col_price"), b.t.f("col_second_sum"), b.t.f("col_complete")}}
	line := func(name, agents, launches string, g group, second []string, harness string, sub, total bool) {
		t.Rows = append(t.Rows, trow{Sub: sub, Total: total, Cells: []cell{plain(name), plain(agents), plain(launches), plain(b.count(g)), b.tokenTotal(g), plain(b.activeCell(g)), plain(harness), b.price(g),
			plain(strings.Join(second, "; ")), b.complete(g)}})
	}
	var all group
	launches, secs := 0, 0.0
	var noTime []int // numbered over the rows in table order
	sessions := map[string]bool{}
	for _, r := range rows {
		for _, n := range r.noTime {
			noTime = append(noTime, launches+n)
		}
		all, launches, secs = all.with(r.g), launches+r.launches, secs+r.harness
		line(r.name, fmt.Sprint(len(r.subs)), fmt.Sprint(r.launches), r.g, r.second, b.harnessCell(r.harness, r.noTime, r.launches), false, false)
		for i, s := range r.subs {
			sessions[s.name] = true
			if subRows && len(r.subs) > 1 {
				rn := []rune(s.name) // 8 characters, not bytes: a multibyte id is not cut mid-rune
				line(b.t.f("agent_sub", i+1, string(rn[:min(8, len(rn))])), "", fmt.Sprint(s.launches), s.g, s.second, b.harnessCell(s.harness, s.noTime, s.launches), true, false)
			}
		}
	}
	if len(rest.rows) > 0 || len(rest.why) > 0 {
		all = all.with(rest)
		line(b.t.f("outside_stages"), "", "", rest, nil, "", false, false) // the main chat has no launch: no harness time
	}
	line(b.t.f("stage_sum"), fmt.Sprint(len(sessions)), fmt.Sprint(launches), all, nil, b.harnessCell(secs, noTime, launches), false, true)
	verdict, a, e := b.t.f("differ"), canon(all), canon(expect)
	switch {
	case len(b.missing(a)) > 0 || len(b.missing(e)) > 0:
		verdict = b.t.f("not_compared")
	case b.tokenTotal(a) == b.tokenTotal(e) && b.price(a) == b.price(e):
		verdict = b.t.f("agree")
	}
	t.Rows = append(t.Rows, trow{Total: true, Cells: plains(b.t.f("stage_check"), "", "", "", "", "", "", "", "", verdict)})
	return t
}

// byRequest is one table of stages with a tab per free request over it; the first tab, All, walks every launch of every request in
// the order of its first launch and adds the members of no launch, so its Sum is the Summary's.
func (b *builder) byRequest() view {
	inRequest := map[string][]member{}
	for _, m := range b.members {
		for _, k := range b.ticketKeys(m) {
			inRequest[k] = append(inRequest[k], m)
		}
	}
	ticket := groups(b.members, b.ticketKeys)
	rows, rest := b.stageRows(b.runsWhere(func(journal.Stage) bool { return true }), b.members)
	tabs := []tab{{Label: b.t.f("tab_all"), Table: b.stageTable(rows, rest, b.whole(), false)}}
	for _, sp := range b.cap.Spans {
		id := sp.Journal.ID
		rows, rest := b.stageRows(b.runsOf(id), inRequest[id])
		tabs = append(tabs, tab{Label: sp.Journal.Ticket + " \u00b7 " + id, Table: b.stageTable(rows, rest, ticket[id], true)})
	}
	return view{Tabs: tabs}
}

// requestsCard is the number of free requests and, under it, their stage runs and launches, from the same runsOf the by_request
// view uses (the view list is a data row: the card must not depend on it); no request is "0".
func (b *builder) requestsCard() card {
	c := card{Label: b.t.f("card_requests"), Values: plains(fmt.Sprint(len(b.cap.Spans)))}
	if len(b.cap.Spans) > 0 {
		stages, launches := 0, 0
		for _, sp := range b.cap.Spans {
			runs := b.runsOf(sp.Journal.ID)
			stages += len(runs)
			for _, r := range runs {
				launches += len(r.launches)
			}
		}
		c.Values = append(c.Values, plain(b.t.f("requests_stages", stages, launches)))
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
	rest(b.t.f("no_ticket"), by[noTicket])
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
			c := line(name, "", g, false)
			// price, active time, complete: the line's own cells, each under its column's label (review t-10700LOQ F5)
			b.tickets = append(b.tickets, card{Label: b.t.f("card_ticket", name), Values: []cell{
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
		part := tenths(sum[k], total)
		d.Arcs = append(d.Arcs, arc{fmt.Sprintf("a%d", i), k, pct(part), pct(1000 - part), "-" + pct(done)})
		done += part
	}
	return d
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
	limit := time.Duration(b.c.Limits["human_wait_cap_s"]) * time.Second
	var total time.Duration
	for _, w := range g.waits {
		from, _ := parse(w.From)
		to, _ := parse(w.To)
		total += min(to.Sub(from), limit)
	}
	var gaps []string
	k := b.untimedIn(nil, g.waits, g.heard)
	if k > 0 {
		gaps = append(gaps, b.t.f("untimed_records", k))
	}
	return []cell{plain(b.partly(fmt.Sprint(len(g.waits)), g, gaps...)), plain(b.partly(dur(total), g, gaps...)), b.done(append(slices.Clone(gaps), g.why...))}
}

// wait is the person's waiting by ticket: a gap that ends at the person's message, capped (1b section 2 TIME; review t-10659LOQ F4).
func (b *builder) wait() view {
	t := tbl{Head: []string{b.t.f("col_ticket"), b.t.f("col_waits"), b.t.f("col_waiting_time"), b.t.f("col_complete")}}
	line := func(first string, g group, sub bool) {
		t.Rows = append(t.Rows, trow{Cells: append(plains(first), b.waitCells(g)...), Sub: sub})
	}
	b.walkTickets(groups(b.waitMembers(), b.waitKeys),
		func(name string, g group) { line(name, g, false) },
		func(sp *Span, g group) { line(sp.Journal.ID, g, true) },
		func(name string, g group) { line(name, g, false) })
	return view{Notes: []string{b.t.f("wait_note", b.c.Limits["human_wait_cap_s"])}, Tables: []tbl{t}}
}

func (b *builder) warnings() view {
	t := tbl{Head: []string{b.t.f("col_what")}}
	add := func(s string) { t.Rows = append(t.Rows, trow{Cells: plains(s)}) }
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

// The palette is the old dashboard's dark one (old map Q5); each text and background pair is at least 4.5:1 (WCAG), measured
// in the hand-back of t-10697LOQ. Tabs are radio inputs and labels, the ring inline SVG: the CSP allows no script.
var pageTemplate = template.Must(template.New("page").Parse(`{{define "table"}}{{$n := len .Head}}<div class="wrap"><table><thead><tr>{{range .Head}}<th>{{.}}</th>{{end}}</tr></thead><tbody>
{{range .Rows}}<tr{{if .Sub}} class="sub"{{else if .Total}} class="total"{{end}}>{{if .Wide}}<td colspan="{{$n}}"{{with (index .Cells 0).Title}} title="{{.}}"{{end}}>{{(index .Cells 0).Show}}</td>{{else}}{{$r := .}}{{range $i, $c := .Cells}}<td{{if $r.IsPrice $i}} class="money"{{end}}{{with $c.Title}} title="{{.}}"{{end}}>{{$c.Show}}</td>{{end}}{{end}}</tr>
{{end}}</tbody></table></div>{{end}}<!doctype html>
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
tr.sub td:first-child{padding-left:28px}.rq tr.sub td:first-child{font-weight:400}tr.sub{color:#c7cdd9}.money{color:#FDB022}
.tin{position:absolute;opacity:0}.pills{display:flex;flex-wrap:wrap;gap:6px;margin:16px 0 4px}
.pills label,.rq label{padding:7px 18px;border-radius:999px;background:#14171c;border:1px solid #262a31;color:#8b929c;font-size:13px;cursor:pointer}
.panel{display:none}
.rq{display:flex;flex-wrap:wrap;gap:6px;margin:8px 0 4px}.rq label{order:0}.rq .panel{order:1;flex:0 0 100%}
.rq .tin:checked+label{border-color:#2297F6;color:#e6e9ef}.rq .tin:checked+label+.panel{display:block}
.rq .tin:focus-visible+label{outline:2px solid #2dd4a0;outline-offset:2px}
.rq td:first-child{font-weight:600;color:#e6e9ef}tr.total td{font-weight:700;color:#e6e9ef}tr.total td.money{color:#FDB022}
#t-testing:checked~.p-testing,#t-cost:checked~.p-cost,#t-factory:checked~.p-factory{display:block}
#t-testing:checked~.pills [for=t-testing],#t-cost:checked~.pills [for=t-cost],#t-factory:checked~.pills [for=t-factory]{border-color:#2297F6;color:#e6e9ef}
#t-testing:focus-visible~.pills [for=t-testing],#t-cost:focus-visible~.pills [for=t-cost],#t-factory:focus-visible~.pills [for=t-factory]{outline:2px solid #2dd4a0;outline-offset:2px}
.cards{display:flex;flex-wrap:wrap;gap:12px;margin:14px 0}
.card{display:flex;flex-direction:column;background:#14171c;border:1px solid #262a31;border-top:3px solid var(--c);border-radius:10px;padding:12px 16px;min-width:168px;max-width:100%;box-sizing:border-box}
.card p{margin:0;overflow-wrap:anywhere}.card .k{order:2;font-size:10px;text-transform:uppercase;letter-spacing:.08em;color:#8b929c;margin-top:2px}
.card .v{order:3;font-size:11px;color:#98a1ab}.card .k+.v{order:1;font-size:24px;font-weight:700;color:#e6e9ef;font-variant-numeric:tabular-nums}
.card.long .k+.v{font-size:11px;font-weight:400;color:#e6e9ef}
.beside{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start}.beside .wrap{flex:1 1 300px}
.donutbox{flex:0 1 220px;text-align:center}.donut{width:200px;max-width:100%;fill:none}.donut circle{stroke-width:6;stroke:var(--c)}
.donut text{fill:#e6e9ef;font-size:5px;stroke:none}.legend{list-style:none;padding:0;margin:6px 0;text-align:left}
.legend i{display:inline-block;width:12px;height:12px;border-radius:2px;margin-right:6px;background:var(--c)}
.a0{--c:#2297F6}.a1{--c:#2dd4a0}.a2{--c:#FDB022}.a3{--c:#F9303C}.a4{--c:#C084FC}
button:disabled{background:#14171c;color:#8b929c;border:1px solid #262a31;padding:6px 14px;border-radius:6px}
@media(max-width:700px){body{padding:12px}section{padding:12px}nav a{display:inline-block;margin:2px 10px 2px 0}.card{flex:1 1 140px;min-width:0}}
</style></head><body>
<header><h1>{{.Title}}</h1><p class="built">{{.Built}}</p>{{range .Notes}}<p class="note">{{.}}</p>{{end}}</header>
<div class="tabs"><input type="radio" class="tin" name="tab" id="t-testing"><input type="radio" class="tin" name="tab" id="t-cost" checked><input type="radio" class="tin" name="tab" id="t-factory">
<div class="pills"><label for="t-testing">{{index .Tabs 0}}</label><label for="t-cost">{{index .Tabs 1}}</label><label for="t-factory">{{index .Tabs 2}}</label></div>
<div class="panel p-testing"><p class="note">{{.PhTesting}}</p></div>
<div class="panel p-cost">
<div class="cards">{{range .Cards}}<div class="card {{.Class}}{{if .Long}} long{{end}}"><p class="k">{{.Label}}</p>{{range .Values}}<p class="v"{{with .Title}} title="{{.}}"{{end}}>{{.Show}}</p>{{end}}</div>{{end}}</div>
<nav>{{range .Views}}<a href="#{{.ID}}">{{.Title}}</a>{{end}}</nav>
{{range .Views}}<section id="{{.ID}}"><h2>{{.Title}}</h2>{{range .Notes}}<p class="note">{{.}}</p>{{end}}
{{if .Donut}}<div class="beside">{{end}}{{range .Tables}}{{if .Title}}<h3>{{.Title}}</h3>{{end}}{{template "table" .}}{{end}}{{if .Tabs}}<div class="rq">{{range $i, $t := .Tabs}}<input type="radio" class="tin" name="rq" id="rq-{{$i}}"{{if eq $i 0}} checked{{end}}><label for="rq-{{$i}}">{{$t.Label}}</label><div class="panel">{{template "table" $t.Table}}</div>{{end}}</div>{{end}}{{with .Donut}}<div class="donutbox"><svg class="donut" viewBox="0 0 42 42" role="img" aria-label="{{.Label}}"><g transform="rotate(-90 21 21)">{{range .Arcs}}<circle class="{{.Class}}" cx="21" cy="21" r="15.9155" pathLength="100" stroke-dasharray="{{.Len}} {{.Rest}}" stroke-dashoffset="{{.Offset}}"/>{{end}}</g><text x="21" y="22.5" text-anchor="middle">{{.Centre}}</text></svg>
<ul class="legend">{{range .Arcs}}<li class="{{.Class}}"><i></i>{{.Kind}}</li>{{end}}</ul></div></div>{{end}}</section>
{{end}}</div>
<div class="panel p-factory"><p class="note">{{.PhFactory}}</p></div></div>
<p id="refresh-note" class="note">{{.RefreshOff}}</p><button id="refresh" disabled>{{.Refresh}}</button>
</body></html>
`))

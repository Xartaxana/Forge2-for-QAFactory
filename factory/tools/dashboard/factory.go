// card: L-609IMT (task t-10932IMT)

// The Factory tab: what the requests' own records say the factory sent back, let through, could not keep, where it stopped
// and which agents ran long (spec 20261224-factory-page). It decides nothing and writes nothing.

package dashboard

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"factory/tools/journal"
)

// The kinds of a problem, in the order of the cards and the ring.
const (
	kindReturned = iota
	kindGap
	kindKept
	kindStopped
	kindAgain
	kindCount
)

// problemKinds are each kind's label key, ring colour and card colour.
var problemKinds = [kindCount]struct{ key, ring, card string }{
	{"returned", "a2", "a2"}, {"gap", "a3", "a3"}, {"kept", "a4", "a2"}, {"stopped", "s1", "a3"}, {"again", "a0", "a2"}}

const (
	marathonTurns = 80  // a subagent over this many model requests is a marathon (the old MARATHON_TURNS)
	linesShown    = 200 // rows of the line-by-line table
)

// problem is one line: text is redacted once, here; reason is that of a returned one.
type problem struct {
	kind                         int
	request, stage, text, reason string
	at                           time.Time
}

// found is what records say: the problems, the hand-ins sent back and all of them, and the requests not read whole.
type found struct {
	lines                   []problem
	returns, handins, blind int
}

func (f *found) add(o found) {
	f.lines = append(f.lines, o.lines...)
	f.returns, f.handins, f.blind = f.returns+o.returns, f.handins+o.handins, f.blind+o.blind
}

// gates is what a record's gate rows settle: the last row of a stage and group, and the texts its gates and its dropped
// knowledge hold, each keyed by stage, group and text.
type gates struct {
	last          map[string]int
	held, dropped map[string]bool
}

func gateKey(r map[string]any) string { return fmt.Sprint(r["stage"], "/", r["group"]) }

// listed is a `problems` value: none for null or missing, one for any value that is no list.
func listed(v any) []any {
	switch l := v.(type) {
	case nil:
		return nil
	case []any:
		return l
	}
	return []any{v}
}

func readGates(rs []map[string]any) gates {
	g := gates{map[string]int{}, map[string]bool{}, map[string]bool{}}
	last := "" // the key of the gate row before
	for i, r := range rs {
		switch r["kind"] {
		case "gate":
			last = gateKey(r)
			g.last[last] = i
			for _, p := range listed(r["problems"]) {
				g.held[fmt.Sprint(last, p)] = true
			}
		case "knowledge_dropped":
			g.dropped[fmt.Sprint(last, r["problem"])] = true
		}
	}
	return g
}

// stoppedAfter: the request stopped at the gate's stage before a new hand-out, so the gate let nothing through. A stop with
// no stage is at the stage handed out last.
func stoppedAfter(after []map[string]any, stage any, started string) bool {
	for _, r := range after {
		switch r["kind"] {
		case "stage_start":
			return false
		case "dead_end", "stopped":
			if s, _ := r["stage"].(string); cmp.Or(s, started) == stage {
				return true
			}
		}
	}
	return false
}

// walk is one record read row by row, with what a later row takes from an earlier one.
type walk struct {
	rs                    []map[string]any
	g                     gates
	started, gated, state string // the stage last handed out, that of the last gate row, the last state row
}

// handIn is what a hand-in's row, or a debt, says: its kind and its problems.
func (w *walk) handIn(i int) (kind int, texts []any) {
	r := w.rs[i]
	key := gateKey(r)
	switch r["kind"] {
	case "gate_return":
		return kindReturned, listed(r["problems"])
	case "debt":
		if !w.g.held[fmt.Sprint(key, r["problem"])] {
			texts = []any{r["problem"]}
		}
	case "gate":
		if w.g.last[key] != i || stoppedAfter(w.rs[i+1:], r["stage"], w.started) {
			break
		}
		for _, p := range listed(r["problems"]) {
			if !w.g.dropped[fmt.Sprint(key, p)] {
				texts = append(texts, p)
			}
		}
	}
	return kindGap, texts
}

// row is what one row adds: the kind, the stage it stands under and its texts. A row of no problem has no text.
func (b *builder) row(w *walk, i int) (kind int, stage string, texts []any) {
	r := w.rs[i]
	stage, _ = r["stage"].(string)
	saved := b.t.f("after_stages")
	switch r["kind"] {
	case "gate", "gate_return", "debt":
		kind, texts = w.handIn(i)
	case "knowledge_dropped":
		return kindKept, w.gated, []any{r["problem"]}
	case "knowledge_not_written":
		text := b.full(r["reason"])
		if place, _ := r["place"].(string); place != "" {
			text += " (" + b.full(place) + ")"
		}
		return kindKept, saved, []any{text}
	case "save_note":
		if r["what"] != "path" || i+1 == len(w.rs) || w.rs[i+1]["kind"] != "stopped" { // else part of the stop
			return kindKept, saved, []any{b.full(r["what"]) + ": " + b.full(r["reason"])}
		}
	case "dead_end", "stopped":
		if r["kind"] == "dead_end" || w.state != "dead_end" { // else the same stop
			return kindStopped, cmp.Or(stage, w.started), []any{r["why"]}
		}
	case "stage_start":
		if r["cut"] == true {
			return kindAgain, stage, []any{stage}
		}
	}
	return kind, stage, texts
}

// passed keeps what the rows after this one read of it, and counts the hand-ins.
func (w *walk) passed(r map[string]any, f *found) {
	name, _ := r["kind"].(string)
	stage, _ := r["stage"].(string)
	switch name {
	case "gate_return":
		f.returns, f.handins = f.returns+1, f.handins+1
	case "gate":
		f.handins, w.gated = f.handins+1, stage
	case "stage_start":
		w.started = stage
	}
	if slices.Contains(journal.StateKinds, name) {
		w.state = name
	}
}

// unread: the record is missing, unreadable or torn. A record read whole whose times are wrong is not.
func unread(sp *Span) bool { return sp.Torn > 0 || sp.Record == nil && sp.Unreadable != nil }

// found reads one request's record.
func (b *builder) found(sp *Span) (f found) {
	if unread(sp) {
		f.blind = 1
	}
	w := &walk{rs: sp.Record, g: readGates(sp.Record)}
	for i, r := range w.rs {
		kind, stage, texts := b.row(w, i)
		text, _ := r["at"].(string)
		at, _ := parse(text)
		for _, v := range texts {
			l := problem{kind: kind, request: sp.Journal.ID, stage: cmp.Or(stage, b.t.f("unknown")), text: b.full(v), at: at}
			if kind == kindReturned {
				l.reason = reason(l.text)
			}
			f.lines = append(f.lines, l)
		}
		w.passed(r, &f)
	}
	return f
}

// factoryPage is the Factory view: a tab for all requests, then one a request, newest first.
func (b *builder) factoryPage() view {
	all := tab{Label: b.t.f("tab_all"), Notes: slices.Clone(b.cap.Journal)}
	if len(b.cap.Spans) == 0 && len(all.Notes) > 0 { // no readable journal: a count of 0 would not be a known 0
		return view{ID: "factory", Tabs: []tab{all}}
	}
	lost := groups(b.members, b.ticketKeys)
	var total found
	var tabs []tab
	for _, sp := range slices.Backward(b.cap.Spans) {
		f := b.found(sp)
		t := b.factoryTab(sp)
		if f.blind > 0 {
			why := sp.Unreadable.Error()
			t.Notes, all.Notes = []string{why}, append(all.Notes, b.t.f("not_whole", sp.Journal.ID, why))
		}
		b.fill(&t, f, sp.Rows, lost[sp.Journal.ID].why, false)
		tabs = append(tabs, t)
		total.add(f)
	}
	b.fill(&all, total, b.cap.Rows(), b.whole().why, true)
	return view{ID: "factory", Tabs: append([]tab{all}, tabs...)}
}

// factoryTab is one request's empty tab; a request whose start row says it set the project up is named so.
func (b *builder) factoryTab(sp *Span) tab {
	if slices.ContainsFunc(sp.Record, func(r map[string]any) bool { return r["kind"] == "start" && r["onboard"] == true }) {
		return b.requestNamed(sp.Journal, b.t.f("project_setup"))
	}
	return b.requestNamed(sp.Journal, b.name(b.plan(sp.Journal.ID)))
}

// fill puts the cards, the ring and the two tables into a tab; rows and why are the model requests and unmeasured lines of
// the tab, onAll says it is the All tab.
func (b *builder) fill(t *tab, f found, rows []Row, why []string, onAll bool) {
	slices.SortStableFunc(f.lines, func(x, y problem) int { return y.at.Compare(x.at) }) // newest first, no time last
	var n [kindCount]int
	for _, l := range f.lines {
		n[l.kind]++
	}
	t.Ring = b.kindRing(n)
	n[kindReturned] = f.returns // the card counts hand-ins, the ring problems
	for kind := range problemKinds {
		c := b.kindCard(kind, n[kind], f.blind > 0)
		if kind == kindReturned && f.handins > 0 {
			c.Values = append(c.Values, plain(b.t.f("of_handins", f.returns, f.handins)))
		}
		if onAll && f.blind > 0 {
			c.Values = append(c.Values, plain(b.t.f("unknown_for", f.blind)))
		}
		t.Cards = append(t.Cards, c)
	}
	t.Cards = append(t.Cards, b.marathons(rows, why))
	empty := "none_recorded"
	switch {
	case len(f.lines) > 0:
	case f.blind > 0 && !onAll:
		empty = "unknown"
	default:
		empty = "no_problems"
	}
	t.Tables = []tbl{b.reasons(f.lines, b.t.f(empty)), b.byLine(f.lines, b.t.f(empty), onAll)}
}

// kindCard is one kind's count: green for a known none; with a record not read a none is unknown.
func (b *builder) kindCard(kind, n int, blind bool) card {
	k := problemKinds[kind]
	c := card{Label: b.t.f("f_" + k.key), Values: plains(fmt.Sprint(n)), Class: k.card}
	switch {
	case n > 0:
	case blind:
		c.Values, c.Class = plains(b.t.f("unknown")), "a2"
	default:
		c.Class = "a1"
	}
	return c
}

// marathons is the card of the long subagents, counted by session file.
func (b *builder) marathons(rows []Row, why []string) card {
	files := map[string][]Row{}
	for _, r := range rows {
		if r.Agent == "subagent" {
			files[r.File] = append(files[r.File], r)
		}
	}
	c := card{Label: b.t.f("f_marathon"), Values: plains(b.t.f("not_measured")), Class: "a2"}
	if len(files) == 0 {
		return c
	}
	n := 0
	var long []Row
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if len(files[name]) > marathonTurns {
			n++
		}
		if len(files[name]) > len(long) {
			long = files[name]
		}
	}
	switch {
	case n > 0:
		c.Class = "a3"
	case len(why) == 0:
		c.Class = "a1"
	}
	price := b.price(group{rows: long})
	figure := b.say(b.partly(fmt.Sprint(n), group{why: why}))
	c.Values = []cell{figure, {Show: b.t.f("longest", b.mainStage(long), len(long), price.Show), Title: price.Title}}
	c.Long = utf8.RuneCountInString(figure.Show) > longValue
	return c
}

// mainStage is the stage that holds most of the rows, the first of them on a tie.
func (b *builder) mainStage(rows []Row) (name string) {
	n := map[string]int{}
	for _, r := range rows {
		n[r.Stage]++
	}
	best := 0
	for _, r := range rows {
		if n[r.Stage] > best {
			name, best = r.Stage, n[r.Stage]
		}
	}
	return cmp.Or(name, b.t.f("outside_stages"))
}

// kindRing is the ring of the problems by kind with each count in its legend; no problem draws none.
func (b *builder) kindRing(n [kindCount]int) *donut {
	total := 0
	for _, k := range n {
		total += k
	}
	if total == 0 {
		return nil
	}
	d := &donut{Label: b.t.f("part_kinds"), Centre: fmt.Sprint(total)}
	var done int64
	for i, k := range problemKinds {
		if n[i] > 0 {
			done = d.add(k.ring, fmt.Sprintf("%s %d", b.t.f("kind_"+k.key), n[i]), int64(n[i]), int64(total), done)
		}
	}
	return d
}

// particular is what a returned problem names that differs from one time to the next: backticks, quotes, `found:` and
// `answer:` values, paths, file names and numbers. A quote inside a word is an apostrophe and opens none.
var particular = regexp.MustCompile("`[^`]*`" + `|"[^"]*"|\B'.*?'\B|(?:found|answer):[^\s()]*[^\s().,;:]` +
	`|[^\s\x60'"()]*[/\\](?:[^\s\x60'"()]*[^\s\x60'"().,;:])?|[\w-]+\.[A-Za-z]{2,5}\b|\b\d+(?:\.\d+)*\b`)

// fieldWord is a backticked word that is a field of a record: it tells reasons apart and stays.
var fieldWord = regexp.MustCompile("^`[a-z0-9_]+`$")

// reason is a returned problem with what is particular taken out and its way out dropped.
func reason(text string) string {
	if i := strings.LastIndex(text, "; way out:"); i >= 0 {
		text = text[:i]
	}
	return particular.ReplaceAllStringFunc(text, func(s string) string {
		switch {
		case fieldWord.MatchString(s):
			return s
		case strings.HasPrefix(s, "found:"), strings.HasPrefix(s, "answer:"):
			key, _, _ := strings.Cut(s, ":")
			return key + ":\u2026"
		}
		return "\u2026"
	})
}

// clock is a row's time to the minute; a row with no time is "unknown".
func (b *builder) clock(at time.Time) cell {
	if at.IsZero() {
		return plain(b.t.f("unknown"))
	}
	return plain(at.UTC().Format("2006-01-02 15:04"))
}

// sent is one reason work was returned for; text is its newest full original.
type sent struct {
	reason, text string
	times        int
	requests     []string
	last         time.Time
}

// reasons is why work was returned: equal reasons one row, most frequent first, then the latest. The lines come newest first.
func (b *builder) reasons(lines []problem, empty string) tbl {
	var all []*sent
	for _, l := range lines {
		if l.kind != kindReturned {
			continue
		}
		i := slices.IndexFunc(all, func(x *sent) bool { return x.reason == l.reason })
		if i < 0 {
			i, all = len(all), append(all, &sent{reason: l.reason, text: l.text, last: l.at})
		}
		all[i].times++
		all[i].requests = addOnce(all[i].requests, l.request)
	}
	slices.SortStableFunc(all, func(x, y *sent) int { return cmp.Or(y.times-x.times, y.last.Compare(x.last)) })
	var rows []trow
	for _, x := range all {
		rows = append(rows, trow{Cells: []cell{{Show: short(x.reason, cellRunes), Title: x.text}, plain(fmt.Sprint(x.times)),
			plain(fmt.Sprint(len(x.requests))), b.clock(x.last)}})
	}
	return b.part("part_reasons", empty, rows, "col_reason", "col_times", "col_in_requests", "col_last")
}

// byLine is every problem, newest first; the request stands on the All tab only.
func (b *builder) byLine(lines []problem, empty string, onAll bool) tbl {
	head := []string{"col_when", "col_stage", "col_happened", "col_problem"}
	if onAll {
		head = slices.Insert(head, 1, "col_request")
	}
	var rows []trow
	for _, l := range lines[:min(len(lines), linesShown)] {
		cells := []cell{b.clock(l.at), plain(l.stage), plain(b.t.f("kind_" + problemKinds[l.kind].key)), cut(l.text)}
		if onAll {
			cells = slices.Insert(cells, 1, cell{Show: l.request, Tone: "whole"})
		}
		rows = append(rows, trow{Cells: cells})
	}
	t := b.part("part_lines", empty, rows, head...)
	if more := len(lines) - linesShown; more > 0 {
		t.Notes = append(t.Notes, b.t.f("more", more))
	}
	return t
}

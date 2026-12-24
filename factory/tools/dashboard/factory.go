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
	linesShown    = 200 // rows of a table
)

// problem is one line: text is redacted once, here; reason is that of a returned one.
type problem struct {
	kind                         int
	request, stage, text, reason string
	at                           time.Time
}

// found is what records say: the problems, the times of the hand-ins sent back and of all of them, and the requests not
// read whole.
type found struct {
	lines            []problem
	returns, handins []time.Time
	blind            int
}

func (f *found) add(o found) {
	f.lines = append(f.lines, o.lines...)
	f.returns, f.handins, f.blind = append(f.returns, o.returns...), append(f.handins, o.handins...), f.blind+o.blind
}

// before is the last row of the kinds among rs, an empty one for none.
func before(rs []map[string]any, kinds ...string) map[string]any {
	for _, r := range slices.Backward(rs) {
		if kind, _ := r["kind"].(string); slices.Contains(kinds, kind) {
			return r
		}
	}
	return nil
}

// listed is a `problems` value: none for null or missing, one for any value that is no list.
func listed(v any) []any {
	l, ok := v.([]any)
	if !ok && v != nil {
		return []any{v}
	}
	return l
}

// stopStage is the stage a stop stands under: its own, else the one handed out last.
func stopStage(rs []map[string]any, i int) string {
	stage, _ := rs[i]["stage"].(string)
	started, _ := before(rs[:i], "stage_start")["stage"].(string)
	return cmp.Or(stage, started)
}

// overruled: the gate row i lets nothing through: its stage and group was gated again, or stopped before a new hand-out.
func overruled(rs []map[string]any, i int) bool {
	handed := false
	for j := i + 1; j < len(rs); j++ {
		switch kind := rs[j]["kind"]; {
		case kind == "stage_start":
			handed = true
		case kind == "gate" && sameGate(rs[i], rs[j]):
			return true
		case (kind == "dead_end" || kind == "stopped") && !handed && stopStage(rs, j) == rs[i]["stage"]:
			return true
		}
	}
	return false
}

func sameGate(x, y map[string]any) bool {
	return x != nil && fmt.Sprint(x["stage"], "/", x["group"]) == fmt.Sprint(y["stage"], "/", y["group"])
}

// holds: a gate row of r's stage and group holds the text; with dropped, a `knowledge_dropped` row after such a gate does.
func holds(rs []map[string]any, r map[string]any, text any, dropped bool) bool {
	for i, x := range rs {
		var in []any
		switch {
		case x["kind"] == "gate" && !dropped && sameGate(x, r):
			in = listed(x["problems"])
		case x["kind"] == "knowledge_dropped" && dropped && sameGate(before(rs[:i], "gate"), r):
			in = []any{x["problem"]}
		}
		if slices.ContainsFunc(in, func(p any) bool { return fmt.Sprint(p) == fmt.Sprint(text) }) {
			return true
		}
	}
	return false
}

// row is what one row adds: the kind, the stage it stands under and its texts. A row of no problem has no text.
func (b *builder) row(rs []map[string]any, i int) (kind int, stage string, texts []any) {
	r := rs[i]
	stage, _ = r["stage"].(string)
	switch r["kind"] {
	case "gate_return":
		return kindReturned, stage, listed(r["problems"])
	case "gate":
		if !overruled(rs, i) {
			return kindGap, stage, slices.DeleteFunc(slices.Clone(listed(r["problems"])), func(p any) bool { return holds(rs, r, p, true) })
		}
	case "debt":
		if !holds(rs, r, r["problem"], false) {
			return kindGap, stage, []any{r["problem"]}
		}
	case "knowledge_dropped", "knowledge_not_written", "save_note":
		return b.kept(rs, i)
	case "dead_end", "stopped":
		if r["kind"] == "dead_end" || before(rs[:i], journal.StateKinds...)["kind"] != "dead_end" { // else the same stop
			return kindStopped, stopStage(rs, i), []any{r["why"]}
		}
	case "stage_start":
		if r["cut"] == true {
			return kindAgain, stage, []any{stage}
		}
	}
	return 0, "", nil
}

// kept is what a row that something was not kept adds, as row says.
func (b *builder) kept(rs []map[string]any, i int) (kind int, stage string, texts []any) {
	r, saved := rs[i], b.t.f("after_stages")
	switch r["kind"] {
	case "knowledge_dropped":
		stage, _ = before(rs[:i], "gate")["stage"].(string)
		return kindKept, stage, []any{r["problem"]}
	case "knowledge_not_written":
		text := b.full(r["reason"])
		if place, _ := r["place"].(string); place != "" {
			text += " (" + b.full(place) + ")"
		}
		return kindKept, saved, []any{text}
	}
	if r["what"] == "path" && i+1 < len(rs) && rs[i+1]["kind"] == "stopped" { // part of the stop
		return 0, "", nil
	}
	return kindKept, saved, []any{b.full(r["what"]) + ": " + b.full(r["reason"])}
}

// unread: the record is missing, unreadable or torn. A record read whole whose times are wrong is not.
func unread(sp *Span) bool { return sp.Torn > 0 || sp.Failed != nil }

// found reads one request's record.
func (b *builder) found(sp *Span) (f found) {
	if unread(sp) {
		f.blind = 1
	}
	for i, r := range sp.Record {
		text, _ := r["at"].(string)
		at, _ := parse(text)
		switch r["kind"] {
		case "gate_return":
			f.returns, f.handins = append(f.returns, at), append(f.handins, at)
		case "gate":
			f.handins = append(f.handins, at)
		}
		kind, stage, texts := b.row(sp.Record, i)
		for _, v := range texts {
			l := problem{kind: kind, request: sp.Journal.ID, stage: cmp.Or(stage, b.t.f("unknown")), text: b.full(v), at: at}
			if kind == kindReturned {
				l.reason = reason(l.text)
			}
			f.lines = append(f.lines, l)
		}
	}
	return f
}

// factoryPage is the Factory view: a tab for all requests, then one a request, newest first.
func (b *builder) factoryPage() view {
	all := tab{Label: b.t.f("tab_all"), Notes: slices.Clone(b.cap.Journal)}
	if b.noJournal() {
		return view{ID: "factory", Tabs: []tab{all}}
	}
	all.Trends = b.trend.factory
	lost := groups(b.members, b.ticketKeys)
	var total found
	var tabs []tab
	var blind []string // the requests not read whole, named on All
	for _, sp := range slices.Backward(b.cap.Spans) {
		f := b.found(sp)
		t := b.factoryTab(sp)
		if f.blind > 0 {
			why := sp.Unreadable.Error()
			t.Notes, blind = []string{why}, append(blind, b.t.f("not_whole", sp.Journal.ID, why))
		}
		b.fill(&t, f, sp.Rows, lost[sp.Journal.ID].why, false)
		tabs = append(tabs, t)
		total.add(f)
	}
	all.Notes = append(all.Notes, b.rest(blind[:min(len(blind), linesShown)], len(blind))...)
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
	t.Ring = b.kindRing(n, len(f.lines))
	n[kindReturned] = len(f.returns) // the card counts hand-ins, the ring problems
	for kind := range problemKinds {
		c := b.kindCard(kind, n[kind], f.blind > 0)
		if kind == kindReturned && len(f.handins) > 0 {
			c.Values = append(c.Values, plain(b.t.f("of_handins", len(f.returns), len(f.handins))))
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
	t.Tables = []tbl{b.reasons(f.lines, b.t.f(empty), onAll), b.byLine(f.lines, b.t.f(empty), onAll)}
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
	maps.DeleteFunc(files, func(_ string, rs []Row) bool { // the person's own agents of the same chat are not the factory's
		return !slices.ContainsFunc(rs, func(r Row) bool { return r.Stage != "" })
	})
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
func (b *builder) kindRing(n [kindCount]int, total int) *donut {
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

// sent is one reason work was returned for, with its newest line.
type sent struct {
	problem
	times    int
	requests []string
}

// reasons is why work was returned: equal reasons one row, most frequent first, then the latest. The lines come newest first.
func (b *builder) reasons(lines []problem, empty string, onAll bool) tbl {
	head := []string{"col_reason", "col_times", "col_last"}
	if onAll {
		head = slices.Insert(head, 2, "col_in_requests")
	}
	var all []*sent
	for _, l := range lines {
		if l.kind != kindReturned {
			continue
		}
		i := slices.IndexFunc(all, func(x *sent) bool { return x.reason == l.reason })
		if i < 0 {
			i, all = len(all), append(all, &sent{problem: l})
		}
		all[i].times++
		all[i].requests = addOnce(all[i].requests, l.request)
	}
	slices.SortStableFunc(all, func(x, y *sent) int { return cmp.Or(y.times-x.times, y.at.Compare(x.at)) })
	var rows []trow
	for _, x := range all[:min(len(all), linesShown)] {
		cells := []cell{{Show: short(x.reason, cellRunes), Title: x.text}, plain(fmt.Sprint(x.times)), b.clock(x.at)}
		if onAll {
			cells = slices.Insert(cells, 2, plain(fmt.Sprint(len(x.requests))))
		}
		rows = append(rows, trow{Cells: cells})
	}
	t := b.part("part_reasons", empty, rows, head...)
	t.Notes = b.rest(t.Notes, len(all))
	return t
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
	t.Notes = b.rest(t.Notes, len(lines))
	return t
}

// rest adds to notes how many of n rows are left out.
func (b *builder) rest(notes []string, n int) []string {
	if n > linesShown {
		notes = append(notes, b.t.f("more", n-linesShown))
	}
	return notes
}

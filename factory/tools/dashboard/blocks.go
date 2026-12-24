// card: L-640IMT (task t-10972IMT)

// The three blocks of the Factory view (spec 20261224-factory-blocks): the findings and the needs from their two stores,
// the quality of the work from the requests' records, and one ring of each on top.

package dashboard

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"factory/tools/collect"
	"factory/tools/knowledge"
	"factory/tools/local"
)

// hue is a kind of a ring: its word and its colour. The last of a list takes every word the list does not know.
type hue struct{ key, class string }

var (
	findingHues = []hue{{"broken", "a3"}, {"poor_result", "s1"}, {"no_page", "a2"}, {"missing", "a0"}, {"other", "s4"}}
	needHues    = []hue{{"environment", "a4"}, {"knowledge", "a2"}, {"documents", "a0"}, {"other", "s4"}}
)

// hoverRunes bounds the whole text in a hover.
const hoverRunes = 2000

// block is one of the three: Name and Empty are its small panel's, Empty standing where no ring is drawn.
type block struct {
	Class, Name, Title, Empty string
	Ring                      *donut
	Notes                     []string
	Cards                     []card
	Trends                    *trendBlock
	Tables                    []tbl
}

// blockOf makes a block with the ring of n[i] parts of hs[i]. With the panel's word `unknown` the title holds no count.
func (b *builder) blockOf(key, class, empty string, hs []hue, n []int) block {
	total := 0
	for _, x := range n {
		total += x
	}
	bl := block{Class: class, Name: b.t.f("panel_" + key), Title: b.t.f("block_" + key), Empty: empty}
	bl.Ring = b.ringOf(bl.Name, b.t.f("centre_"+key), hs, n, total)
	if empty != b.t.f("unknown") {
		bl.Title += ": " + b.t.f("count_"+key, total)
	}
	return bl
}

// unreadBlock is the block of a store that cannot be read: named, its count unknown, never nothing. Not `why`: a file in
// a folder's place reads as absent there.
func (b *builder) unreadBlock(key, class string, err error) block {
	bl := b.blockOf(key, class, b.t.f("unknown"), nil, nil)
	bl.Notes = []string{b.t.f("cannot_read", b.s.RedactText(local.Cause(err)))}
	return bl
}

// ringOf is the one ring of the blocks, each part in the legend with its count; no part draws none.
func (b *builder) ringOf(label, unit string, hs []hue, n []int, total int) *donut {
	if total == 0 {
		return nil
	}
	d := &donut{Label: label, Centre: fmt.Sprint(total), Sub: unit}
	var done int64
	for i, h := range hs {
		if n[i] > 0 {
			done = d.add(h.class, fmt.Sprintf("%s %d", b.t.f("kind_"+h.key), n[i]), int64(n[i]), int64(total), done)
		}
	}
	return d
}

// hueOf is the place of a word in a list of kinds, the last one for a word the list does not know.
func hueOf(hs []hue, word string) int {
	i := slices.IndexFunc(hs, func(h hue) bool { return strings.EqualFold(h.key, strings.TrimSpace(word)) })
	if i < 0 {
		return len(hs) - 1
	}
	return i
}

// kindWord is a row's kind in its colour; an unfamiliar word is shown as written.
func (b *builder) kindWord(hs []hue, word string) cell {
	h := hs[hueOf(hs, word)]
	c := plain(b.t.f("kind_" + h.key))
	if w := strings.TrimSpace(word); w != "" && !strings.EqualFold(w, h.key) {
		c = b.held(w)
	}
	c.Tone = "kw " + h.class
	return c
}

// held is a store's text as a cell: cut, with no more than hoverRunes of it in the hover.
func (b *builder) held(text string) cell { return cut(short(b.full(text), hoverRunes-3)) }

// dayAge is the day of a time and its age in whole weeks at the build; a time that cannot be read is unknown in both.
func (b *builder) dayAge(at time.Time) []cell {
	day, age := b.t.f("unknown"), b.t.f("unknown")
	if !at.IsZero() {
		day, age = at.UTC().Format(dayForm), b.t.f("weeks_old", max(0, int(b.trend.now.Sub(at)/(7*24*time.Hour))))
	}
	return []cell{{Show: day, Tone: "whole"}, {Show: age, Tone: "whole"}}
}

// archivedNote stands on the blocks of the stores, which the archive does not cut.
func (b *builder) archivedNote() []string {
	if len(b.gone) == 0 {
		return nil
	}
	return []string{b.t.f("archived_here")}
}

// ---- block 1

// fault is one row of block 1: the findings of one kind and text met on one version. The embedded finding, its number n,
// its time and its request's name are the newest one's.
type fault struct {
	collect.Found
	n    int
	at   time.Time
	name string
	ids  []string
}

// faults joins the findings of a request ("" all) into rows, newest first, split into this version's and the older ones,
// and names the files that did not read. A number is the file's place among all, so it does not move between builds.
func (b *builder) faults(all []collect.Found, request string) (open, older []*fault, unread []string) {
	seen := map[[3]string]*fault{}
	var rows []*fault
	for i, f := range slices.Backward(all) {
		if f.Err != nil {
			unread = append(unread, f.File+": "+local.Cause(f.Err))
			continue
		}
		if request != "" && f.Task != request {
			continue
		}
		at, _ := parse(f.At)
		key := [3]string{f.Version, f.Kind, strings.Join(strings.Fields(f.Text), " ")}
		r := seen[key]
		if r == nil {
			r = &fault{}
			seen[key], rows = r, append(rows, r)
		}
		name, id := b.asked(f.Task)
		if r.n == 0 || at.After(r.at) {
			r.Found, r.n, r.at, r.name = f, i+1, at, name
		}
		r.ids = addOnce(r.ids, id)
	}
	slices.SortStableFunc(rows, func(x, y *fault) int { return y.at.Compare(x.at) })
	for _, r := range rows {
		if r.Version == b.s.Version {
			open = append(open, r)
		} else {
			older = append(older, r)
		}
	}
	return open, older, unread
}

// asked is a finding's request as its cell names it, the ticket the whole capture knows, and as the hover does, with the id.
func (b *builder) asked(task string) (name, whole string) {
	if task == "" {
		return b.t.f("no_request"), b.t.f("no_request")
	}
	for _, sp := range b.captured.Spans {
		if sp.Journal.ID == task {
			ticket := b.full(sp.Journal.Ticket)
			return ticket, ticket + " " + task
		}
	}
	return b.full(task), b.full(task)
}

func (b *builder) faultTable(empty string, rows []*fault) tbl {
	var out []trow
	for _, r := range rows[:min(len(rows), linesShown)] {
		req := r.name
		if len(r.ids) > 1 {
			req = b.t.f("and_more", r.name, len(r.ids)-1)
		}
		cells := []cell{{Show: fmt.Sprintf("F-%d", r.n), Title: r.File, Tone: "whole"}, b.held(r.Text), b.kindWord(findingHues, r.Kind), fig(req, strings.Join(r.ids, ", "))}
		out = append(out, trow{Cells: append(cells, b.dayAge(r.at)...)})
	}
	t := b.part("", empty, out, "col_id", "col_what", "col_kind", "col_request", "col_created", "col_age")
	t.Notes = b.rest(t.Notes, len(rows))
	return t
}

// findingsBlock is block 1 of a tab, from the one reading of the findings. A file that did not read may be anybody's, so it
// is named on every tab, and with no open row beside it the count is unknown, never none.
func (b *builder) findingsBlock(all []collect.Found, err error, request string) block {
	if err != nil {
		return b.unreadBlock("findings", "a0", err)
	}
	open, older, unread := b.faults(all, request)
	empty := b.t.f("nothing_to_fix")
	switch {
	case len(open) == 0 && len(unread) > 0:
		empty = b.t.f("unknown")
	case len(open) == 0 && len(older) > 0:
		empty = b.t.f("none_this_version", len(older))
	}
	n := make([]int, len(findingHues))
	for _, r := range open {
		n[hueOf(findingHues, r.Kind)]++
	}
	bl := b.blockOf("findings", "a0", empty, findingHues, n)
	switch {
	case len(unread) == 1:
		bl.Notes = []string{b.t.f("unread_one", b.reasonsOf(unread))}
	case len(unread) > 1:
		bl.Notes = []string{b.t.f("unread_many", len(unread), b.reasonsOf(unread))}
	}
	if request == "" { // a request's tab shows its own alone
		bl.Notes = append(bl.Notes, b.archivedNote()...)
	}
	t := b.faultTable(empty, open)
	if len(older) > 0 {
		in := b.faultTable("", older)
		t.Folds = []fold{{Name: b.t.f("older_versions", len(older)), Bare: true, Head: in.Head, Rows: in.Rows, Notes: in.Notes}}
	}
	bl.Tables = []tbl{t}
	return bl
}

// ---- block 2

func (b *builder) needsBlock() block {
	needs, err := knowledge.Needs(b.s)
	if err != nil {
		return b.unreadBlock("needs", "a4", err)
	}
	slices.Reverse(needs) // of one time the later written stands first
	slices.SortStableFunc(needs, func(x, y knowledge.Entry) int {
		a, _ := parse(x.At)
		c, _ := parse(y.At)
		return c.Compare(a)
	})
	n := make([]int, len(needHues))
	var rows []trow
	for i, e := range needs {
		n[hueOf(needHues, e.Need)]++
		if i < linesShown {
			at, _ := parse(e.At)
			since := b.dayAge(at)
			rows = append(rows, trow{Cells: append([]cell{{Show: e.ID, Tone: "whole"}, b.held(e.Text), b.kindWord(needHues, e.Need), b.held(e.Until)}, since...)})
		}
	}
	bl := b.blockOf("needs", "a4", b.t.f("nothing_missing"), needHues, n)
	bl.Notes = append([]string{b.t.f("need_how")}, b.archivedNote()...)
	t := b.part("", bl.Empty, rows, "col_id", "col_what", "col_kind", "col_until", "col_since", "col_age")
	t.Notes = b.rest(t.Notes, len(needs))
	bl.Tables = []tbl{t}
	return bl
}

// ---- block 3

// quality is block 3 of a tab: the cards, the ring and the two tables; rows and why are the model requests and unmeasured
// lines of the tab, onAll says it is the All tab.
func (b *builder) quality(f found, rows []Row, why []string, onAll bool) block {
	slices.SortStableFunc(f.lines, func(x, y problem) int { return y.at.Compare(x.at) }) // newest first, no time last
	var n [kindCount]int
	for _, l := range f.lines {
		n[l.kind]++
	}
	empty, instead := "no_problems", "no_problems"
	switch {
	case len(f.lines) > 0:
		instead = "none_recorded"
	case f.blind > 0:
		empty, instead = "unknown", "unknown"
	}
	bl := b.blockOf("quality", "a1", b.t.f(empty), problemHues, n[:])
	bl.Notes = []string{b.t.f("quality_note")}
	reasons := n[kindReturned]
	n[kindReturned] = len(f.returns) // the card counts hand-ins, the ring the reasons
	for kind := range problemHues {
		c := b.kindCard(kind, n[kind], f.blind > 0)
		if kind == kindReturned && len(f.handins) > 0 {
			c.Values = append(c.Values, plain(b.t.f("of_reasons", len(f.handins), reasons)))
		}
		if onAll && f.blind > 0 {
			c.Values = append(c.Values, plain(b.t.f("unknown_for", f.blind)))
		}
		bl.Cards = append(bl.Cards, c)
	}
	bl.Cards = append(bl.Cards, b.marathons(rows, why))
	bl.Tables = []tbl{b.reasons(f.lines, b.t.f(instead), onAll), b.byLine(f.lines, b.t.f(instead), onAll)}
	return bl
}

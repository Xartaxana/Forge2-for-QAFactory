// card: L-440AMX (task t-10957IMT; spec 20261224-dashboard-trends)

// The trends: six cards by week over the whole capture, the archive included, and weeks.json, which keeps the finished
// weeks of the two Cost cards past the harness's session files.

package dashboard

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"math/big"
	"slices"
	"strings"
	"time"

	"factory/tools/journal"
	"factory/tools/local"
)

const (
	weeksFile = folder + "/weeks.json"
	// the drawing: the plot between the axis words and the dates
	chartWidth, chartLeft, chartTop, chartBase = 520.0, 52.0, 8.0, 112.0
	whyShown                                   = 3 // reasons a hover names before it counts the rest
	dayForm                                    = "2006-01-02"
)

// trendBlock is the block a tab or a view places; a nil one places nothing.
type trendBlock struct {
	Title, Note string
	Cards       []trendCard
}

type trendCard struct {
	Label, Figure, Title, Sub, From, Under string
	Legend                                 []cell
	Grid                                   []gridLine
	Slots                                  []slot
}

type gridLine struct {
	Y    float64
	Text string
}

// slot is one week of a chart: its hover text, its bar from the bottom up or its point on a line with the piece from the week
// before, the dashed outline of an incomplete one and, under every second week, its date.
type slot struct {
	X, W, Mid float64
	Title     string
	Now       bool
	Bars      []bar
	Dash      *bar
	Point     *dot
	Line      *piece
	Date      string
}

// dot is a week's point, at the slot's Mid; hollow: the week is current or incomplete.
type dot struct {
	Y      float64
	Class  string
	Hollow bool
}

type piece struct {
	X1, Y1, X2, Y2 float64
	Class          string
	Dashed         bool
}

type bar struct {
	Y, H  float64
	Class string
}

// seg is one part of a week's bar; point is a week's value, nil bar: no data.
type seg struct {
	v     float64
	class string
}

type point struct {
	bar  []seg
	text string
	tail []string // more words of the hover
	why  []string // why the week is incomplete
	from int      // the requests a count is from
}

// series is one card to draw: what it is called, its axis, and the value of a week.
type series struct {
	label, under string
	share, count bool
	bars         bool   // stacked bars, else a line
	sign         string // of a money axis
	legend       []cell
	at           func(week time.Time) point
}

// trendSet is one build's trends: the three blocks and the finished whole weeks of Cost this build counted.
type trendSet struct {
	b                      *builder
	now, current           time.Time
	lost                   int // times after now or none
	testing, cost, factory *trendBlock
	whole                  map[string]costWeek
}

// weekOf is the Monday, UTC, that begins the week of t.
func weekOf(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return day.AddDate(0, 0, -(int(day.Weekday())+6)%7)
}

func weekKey(w time.Time) string { return w.Format(dayForm) }

// week is the week a time counts in; no time, or one after now, counts in none and is counted for the one warning.
func (t *trendSet) week(at time.Time) (string, bool) {
	k, ok := t.past(at)
	if !ok {
		t.lost++
	}
	return k, ok
}

// past is the week of a time that is there and not after now, without counting it.
func (t *trendSet) past(at time.Time) (string, bool) {
	if at.IsZero() || at.After(t.now) {
		return "", false
	}
	return weekKey(weekOf(at)), true
}

// life is the weeks of a request, from its start to the last row of its record (else its end in the journal).
func (t *trendSet) life(sp *Span) (weeks []string) {
	if sp == nil {
		return nil
	}
	from, to := sp.Started, sp.EndAt
	for _, r := range slices.Backward(sp.Record) {
		text, _ := r["at"].(string)
		if at, ok := parse(text); ok {
			to = at
			break
		}
	}
	if from.IsZero() {
		from = to
	}
	if from.IsZero() || from.After(t.now) {
		return nil
	}
	if to.Before(from) {
		to = from
	}
	if to.After(t.now) {
		to = t.now
	}
	for w := weekOf(from); !w.After(to); w = w.AddDate(0, 0, 7) {
		weeks = append(weeks, weekKey(w))
	}
	return weeks
}

// trends builds the three blocks from the whole capture; it runs before the warnings are built.
func (b *builder) trends(now time.Time) *trendSet {
	t := &trendSet{b: b, now: now, current: weekOf(now), whole: map[string]costWeek{}}
	note := b.t.f("trends_note", b.c.Limits["trend_weeks"])
	t.testing = &trendBlock{Title: b.t.f("title_trends"), Note: note, Cards: t.testingCards()}
	t.cost = &trendBlock{Note: note, Cards: t.costCards()}
	t.factory = &trendBlock{Title: b.t.f("title_trends"), Note: note, Cards: t.factoryCards()}
	if t.lost > 0 {
		b.own = append(b.own, b.t.f("trends_times", t.lost))
	}
	return t
}

// ---- Testing

type testedWeek struct {
	requests, launched int
	bugs               [5]int // the severity steps and `other`
	first              tally
	bugsLost, rateLost []string
}

// inWeek is the entry of a week, made empty when there is none.
func inWeek[T any](weeks map[string]*T, k string) *T {
	if weeks[k] == nil {
		weeks[k] = new(T)
	}
	return weeks[k]
}

// endedTested are the closed requests that tested the product, oldest end first; one whose plan cannot be read marks
// its week, since whether it tested is not known.
func (t *trendSet) endedTested(weeks map[string]*testedWeek) (done []dated) {
	b := t.b
	for _, sp := range b.captured.Spans {
		ok, end := closed(sp)
		if !ok {
			continue
		}
		switch plan, how := b.tested(sp.Journal.ID); {
		case how == testedProduct:
			done = append(done, dated{sp, end})
		case how == noReadablePlan && !errors.Is(plan.err, fs.ErrNotExist):
			if k, ok := t.week(end); ok {
				why := sp.Journal.ID + ": " + b.why(plan.err)
				w := inWeek(weeks, k)
				w.bugsLost, w.rateLost = append(w.bugsLost, why), append(w.rateLost, why)
			}
		}
	}
	slices.SortStableFunc(done, func(x, y dated) int { return x.at.Compare(y.at) }) // oldest first: the first finder gives the week
	return done
}

// testingCards are the bugs and the first-attempt pass rate of the closed requests that tested the product, by their end.
func (t *trendSet) testingCards() []trendCard {
	b := t.b
	weeks := map[string]*testedWeek{}
	var bugs bugList
	ended := map[string]string{}
	for _, d := range t.endedTested(weeks) {
		id := d.sp.Journal.ID
		defects, instead, found := b.list(b.read(id, "save.json"), "defects")
		bugs.add(b, id, defects, found)
		k, ok := t.week(d.at)
		if !ok {
			continue
		}
		ended[id] = k
		w := inWeek(weeks, k)
		w.requests++
		if !found {
			w.bugsLost = append(w.bugsLost, id+": "+instead)
		}
		t.launched(w, id)
	}
	for _, x := range bugs.bugs {
		if k := ended[x.requests[0]]; k != "" {
			for _, r := range x.rows {
				inWeek(weeks, k).bugs[min(b.graveness(r.d), 4)]++
			}
		}
	}
	of := func(k time.Time) testedWeek { return *inWeek(weeks, weekKey(k)) }
	return []trendCard{t.draw(t.bugSeries(of)), t.draw(t.rateSeries(of))}
}

// launched adds a request's launches to its week; a file that is not there is no record of launches and marks nothing.
func (t *trendSet) launched(w *testedWeek, id string) {
	first, _, _, lines, err := t.b.launches(id)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return
	case err != nil:
		w.rateLost = append(w.rateLost, id+": "+t.b.why(err))
		return
	case first.lines < lines:
		w.rateLost = append(w.rateLost, id+t.b.t.f("not_counted", lines-first.lines, lines))
	}
	w.launched++
	w.first.a, w.first.b = w.first.a+first.a, w.first.b+first.b
}

// bugSeries stacks a week's bugs by the severity steps and `other`.
func (t *trendSet) bugSeries(of func(time.Time) testedWeek) series {
	b := t.b
	names := append(slices.Clone(b.c.Scales["severity"].Words), b.t.f("step_other"))
	s := series{label: b.t.f("tr_bugs"), count: true, bars: true}
	for i, name := range names {
		s.legend = append(s.legend, cell{Show: name, Square: square(i)})
	}
	s.at = func(k time.Time) point {
		w := of(k)
		p := point{why: w.bugsLost, from: w.requests}
		n := 0
		var parts []seg
		for i, c := range w.bugs {
			n += c
			parts = append(parts, seg{float64(c), square(i)})
			if c > 0 {
				p.tail = append(p.tail, fmt.Sprintf("%s %d", names[i], c))
			}
		}
		if w.requests > 0 && (n > 0 || len(p.why) == 0) {
			p.bar, p.text = parts, fmt.Sprint(n)
		}
		return p
	}
	return s
}

// rateSeries is 100 * first_passed / first of the launches that count.
func (t *trendSet) rateSeries(of func(time.Time) testedWeek) series {
	b := t.b
	return series{label: b.t.f("card_first"), share: true, at: func(k time.Time) point {
		w := of(k)
		p := point{why: w.rateLost}
		if w.launched < w.requests {
			p.tail = []string{b.t.f("trends_launched", w.launched, w.requests)}
		}
		if w.first.b > 0 {
			p.bar = []seg{{100 * float64(w.first.a) / float64(w.first.b), "a0"}}
			p.text = percent(w.first.a, w.first.b)
			p.tail = append(p.tail, b.t.f("rate_of", w.first.a, w.first.b))
		}
		return p
	}}
}

// ---- Cost

// costWeek is a week of the Cost cards as counted and as weeks.json keeps it, amounts in exact fractions: Money lower and
// upper over all rows, Caller and Led the upper ends of the orchestrator's and of all rows of the N of M requests counted.
type costWeek struct {
	Requests int                    `json:"model_requests"`
	Day      string                 `json:"day"`
	Money    map[string][2]*big.Rat `json:"money"`
	Caller   map[string][2]*big.Rat `json:"caller"`
	Led      map[string][2]*big.Rat `json:"of_requests"`
	N        int                    `json:"n"`
	M        int                    `json:"m"`
}

// costRows are one week's rows: all of them.
type costRows struct {
	all  []Row
	why  []string
	gone []string // requests with an unmeasured part here
}

// readWeeks is weeks.json; why says it cannot be used. No file is no kept week.
func readWeeks(s local.Store) (kept map[string]costWeek, why string) {
	data, err := s.ReadBounded(weeksFile, journal.MaxRecord)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return map[string]costWeek{}, ""
	case err != nil:
		return nil, local.Cause(err)
	}
	if err = json.Unmarshal(data, &kept); err != nil || kept == nil {
		return nil, "not JSON of weeks"
	}
	for _, w := range kept {
		for _, m := range slices.Concat(slices.Collect(maps.Values(w.Money)), slices.Collect(maps.Values(w.Caller)), slices.Collect(maps.Values(w.Led))) {
			if m[0] == nil || m[1] == nil {
				return nil, "an amount is missing"
			}
		}
	}
	return kept, ""
}

// keepWeeks puts the weeks a placed page counted into weeks.json; the caller holds the lock of the page. A week kept with
// more model requests stays, and a file that cannot be used is not written over.
func keepWeeks(s local.Store, counted map[string]costWeek) error {
	kept, why := readWeeks(s)
	if why != "" || len(counted) == 0 {
		return nil
	}
	for k, w := range counted {
		if old, ok := kept[k]; !ok || w.Requests >= old.Requests {
			kept[k] = w
		}
	}
	out, err := json.MarshalIndent(kept, "", " ")
	if err != nil {
		return err
	}
	return s.Write(weeksFile, append(out, '\n'))
}

// costByWeek is the rows of the whole capture by the week of their time; a week of the window with none is there, empty.
func (t *trendSet) costByWeek() map[string]*costRows {
	weeks := map[string]*costRows{}
	for _, week := range t.window() {
		inWeek(weeks, weekKey(week))
	}
	for _, r := range t.b.captured.Rows() {
		at, _ := parse(r.Req.At)
		k, ok := t.week(at)
		if !ok {
			continue
		}
		w := inWeek(weeks, k)
		w.all = append(w.all, r)
	}
	return weeks
}

// unmeasured marks the weeks of each request an unmeasured line may belong to; a line of no request is returned.
func (t *trendSet) unmeasured(weeks map[string]*costRows) (nowhere []string) {
	spans := map[string]*Span{}
	for _, sp := range t.b.captured.Spans {
		spans[sp.Journal.ID] = sp
	}
	for _, u := range t.b.captured.Unmeasured {
		ids := []string{u.Request}
		if u.Request == "" {
			ids = t.b.captured.Started[u.Session]
		}
		marked := false
		for _, id := range ids {
			for _, k := range t.life(spans[id]) {
				w := inWeek(weeks, k)
				w.why, w.gone, marked = addOnce(w.why, u.Line()), addOnce(w.gone, id), true
			}
		}
		if !marked {
			nowhere = addOnce(nowhere, u.Line())
		}
	}
	return nowhere
}

// count is one week's figures and whether they are whole: no unmeasured line and every row priced with no gap.
func (w *costRows) count(day string) (c costWeek, whole bool) {
	gap := func(r Row) bool { return r.Part.From == nil || len(r.Part.Why) > 0 }
	of := map[string][]Row{}
	for _, id := range w.gone { // a request whose every row is gone is still one of the m
		of[id] = nil
	}
	for _, r := range w.all {
		if r.Request != "" {
			of[r.Request] = append(of[r.Request], r)
		}
	}
	var led, caller []Row
	for id, rows := range of {
		if slices.Contains(w.gone, id) || slices.ContainsFunc(rows, gap) {
			continue
		}
		c.N++
		for _, r := range rows {
			led = append(led, r)
			if r.Agent == "caller" {
				caller = append(caller, r)
			}
		}
	}
	c.Requests, c.Day, c.M, c.Money, c.Led, c.Caller = len(w.all), day, len(of), Money(w.all).Money, Money(led).Money, Money(caller).Money
	return c, len(w.why) == 0 && !slices.ContainsFunc(w.all, gap)
}

// shownWeek is a week as the cards show it: the counted one, or the kept one (costWeeks says which).
type shownWeek struct {
	costWeek
	why  []string
	tail []string
}

func (t *trendSet) costWeeks() (shown map[string]shownWeek, nowhere []string) {
	b := t.b
	kept, damaged := readWeeks(b.s)
	if damaged != "" {
		b.own = append(b.own, b.t.f("weeks_damaged", b.s.RedactText(damaged)))
	}
	weeks := t.costByWeek()
	nowhere = t.unmeasured(weeks)
	shown = map[string]shownWeek{}
	for k, w := range weeks {
		c, whole := w.count(t.now.UTC().Format(dayForm))
		why := w.why
		for _, gap := range Money(w.all).Why {
			why = addOnce(why, gap)
		}
		shown[k] = shownWeek{costWeek: c, why: why}
		// an empty week is whole when the journal was read and every unmeasured line has its week; kept, a later loss marks nothing in it
		if whole && k < weekKey(t.current) && (c.Requests > 0 || len(nowhere)+len(b.captured.Journal) == 0) {
			t.whole[k] = c
		}
	}
	for k, old := range kept {
		// as many model requests and the counted week marked: something of it is lost, the kept one was whole
		if n := shown[k].Requests; old.Requests > n || old.Requests == n && len(shown[k].why) > 0 {
			shown[k] = shownWeek{costWeek: old, tail: []string{b.t.f("kept_from", old.Day)}}
		}
	}
	return shown, nowhere
}

// costCards are the spend, one card a currency of the weeks on show, and the orchestrator's share.
func (t *trendSet) costCards() (cards []trendCard) {
	b := t.b
	shown, nowhere := t.costWeeks()
	var under string
	if len(nowhere) > 0 {
		under = b.t.f("trends_nowhere", b.reasonsOf(nowhere))
	}
	of := func(k time.Time) shownWeek { return shown[weekKey(k)] }
	currencies := map[string]bool{}
	for _, k := range t.window() {
		for cur := range of(k).Money {
			currencies[cur] = true
		}
	}
	names := slices.Sorted(maps.Keys(currencies))
	if len(names) == 0 {
		names = []string{""}
	}
	for _, cur := range names {
		cards = append(cards, t.draw(t.spend(of, cur, under)))
	}
	return append(cards, t.draw(series{label: b.t.f("tr_orchestrator"), share: true, under: under, at: func(k time.Time) point { return t.share(of(k)) }}))
}

func (t *trendSet) spend(of func(time.Time) shownWeek, cur, under string) series {
	b := t.b
	s := series{label: b.t.f("tr_spend"), sign: signOf(b.c.Signs, cur), under: under}
	s.at = func(k time.Time) point {
		w := of(k)
		p := point{why: w.why, tail: w.tail}
		m, ok := w.Money[cur]
		if !ok {
			if cur == "" || w.Requests == 0 || len(w.why) > 0 {
				return p
			}
			m = [2]*big.Rat{new(big.Rat), new(big.Rat)}
		}
		hi, _ := m[1].Float64()
		p.bar = []seg{{hi, "a0"}}
		p.text = money(Total{Money: map[string][2]*big.Rat{cur: m}}, b.c.Signs, b.t).Show
		return p
	}
	return s
}

// share is the orchestrator's part of a week's spend on requests.
func (t *trendSet) share(w shownWeek) point {
	b := t.b
	p := point{why: w.why, tail: slices.Clone(w.tail)}
	if w.N < w.M {
		p.tail = append(p.tail, b.t.f("trends_over", w.N, w.M))
	}
	if len(w.Led) > 1 {
		p.tail = append(p.tail, b.t.f("two_currencies"))
		return p
	}
	for cur, all := range w.Led {
		whole, part := all[1], new(big.Rat)
		if a, ok := w.Caller[cur]; ok {
			part = a[1]
		}
		if whole.Sign() == 0 {
			continue
		}
		if b.captured.NoSubagents && part.Cmp(whole) == 0 { // a week kept from another harness may hold less than all
			p.tail = append(p.tail, b.t.f("no_subagents"))
		}
		of, _ := new(big.Rat).Quo(part, whole).Float64()
		p.bar = []seg{{100 * of, "a0"}}
		p.text = percent(int64(of*1e9), 1e9) + ", " + shownAmount(signOf(b.c.Signs, cur), part)
	}
	return p
}

// ---- Factory

type factoryWeek struct {
	handins, returns, gaps int
	requests               []string // those with a record row
	why                    []string
}

// recorded adds one request's record: its rows by their times, its weeks marked when it was not read whole, and what
// found says of it.
func (t *trendSet) recorded(weeks map[string]*factoryWeek, sp *Span) {
	b, id := t.b, sp.Journal.ID
	for _, r := range sp.Record {
		text, _ := r["at"].(string)
		when, _ := parse(text)
		if k, ok := t.week(when); ok {
			inWeek(weeks, k).requests = addOnce(inWeek(weeks, k).requests, id)
		}
	}
	if unread(sp) {
		for _, k := range t.life(sp) {
			inWeek(weeks, k).why = append(inWeek(weeks, k).why, b.t.f("not_whole", id, sp.Unreadable.Error()))
		}
	}
	in := func(when time.Time, add func(*factoryWeek)) {
		if k, ok := t.past(when); ok { // the rows' own times are counted above, once
			add(inWeek(weeks, k))
		}
	}
	f := b.found(sp)
	for _, when := range f.handins {
		in(when, func(w *factoryWeek) { w.handins++ })
	}
	for _, when := range f.returns {
		in(when, func(w *factoryWeek) { w.returns++ })
	}
	for _, l := range f.lines {
		if l.kind == kindGap {
			in(l.at, func(w *factoryWeek) { w.gaps++ })
		}
	}
}

// factoryCards are the share of hand-ins returned and the count let through with something missing, by the rows' times.
func (t *trendSet) factoryCards() []trendCard {
	b, weeks := t.b, map[string]*factoryWeek{}
	for _, sp := range b.captured.Spans {
		t.recorded(weeks, sp)
	}
	of := func(k time.Time) factoryWeek { return *inWeek(weeks, weekKey(k)) }
	returned := series{label: b.t.f("tr_returned"), share: true, at: func(k time.Time) point {
		w := of(k)
		p := point{why: w.why}
		if w.handins > 0 {
			p.bar = []seg{{100 * float64(w.returns) / float64(w.handins), "a0"}}
			p.text = percent(int64(w.returns), int64(w.handins))
			p.tail = []string{b.t.f("of_handins", w.returns, w.handins)}
		}
		return p
	}}
	gaps := series{label: b.t.f("f_gap"), count: true, at: func(k time.Time) point {
		w := of(k)
		p := point{why: w.why, from: len(w.requests)}
		if len(w.requests) > 0 && (w.gaps > 0 || len(w.why) == 0) {
			p.bar, p.text = []seg{{float64(w.gaps), "a3"}}, fmt.Sprint(w.gaps)
		}
		return p
	}}
	return []trendCard{t.draw(returned), t.draw(gaps)}
}

// ---- the drawing

// window is the weeks on show, oldest first; the last is the current one.
func (t *trendSet) window() (weeks []time.Time) {
	for i := t.b.c.Limits["trend_weeks"] - 1; i >= 0; i-- {
		weeks = append(weeks, t.current.AddDate(0, 0, -7*int(i)))
	}
	return weeks
}

// top is the even top of an axis that starts at 0: 2, 4, 6, 10, 20... for a count; money goes below 1 too.
func top(most float64, count bool) float64 {
	unit := 1.0
	if !count && most > 0 {
		unit = math.Pow(10, math.Floor(math.Log10(most)))
	}
	for ; ; unit *= 10 {
		for _, c := range []float64{2, 4, 6, 10} {
			if c*unit >= most {
				return c * unit
			}
		}
	}
}

func (s series) axis(v float64) string {
	n := strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.10f", v), "0"), ".")
	if s.share {
		return n + "%"
	}
	return s.sign + n
}

// at is a week's value with its words.
func (t *trendSet) at(s series, k time.Time) point {
	p := s.at(k)
	if p.bar == nil {
		p.text = t.b.t.f("no_data")
	}
	return p
}

// draw is the one chart of every card.
func (t *trendSet) draw(s series) trendCard {
	b := t.b
	weeks := t.window()
	var points []point
	most, held := 0.0, false
	for _, k := range weeks {
		p := t.at(s, k)
		points = append(points, p)
		sum := 0.0
		for _, g := range p.bar {
			sum += g.v
		}
		most, held = max(most, sum), held || p.bar != nil
	}
	high := 100.0
	if !s.share {
		high = top(most, s.count)
	}
	c := trendCard{Label: s.label, Under: s.under, Legend: s.legend}
	for _, part := range []float64{0, 0.5, 1} {
		c.Grid = append(c.Grid, gridLine{chartBase - part*(chartBase-chartTop), s.axis(part * high)})
	}
	width := (chartWidth - chartLeft) / float64(len(weeks))
	for i, k := range weeks {
		sl := b.slot(points[i], k, high, s.bars, i == len(weeks)-1)
		sl.X, sl.W, sl.Mid = chartLeft+float64(i)*width+width*0.2, width*0.6, chartLeft+(float64(i)+0.5)*width
		if i > 0 && !s.bars {
			sl.Line = join(c.Slots[i-1], sl)
		}
		if (len(weeks)-1-i)%2 == 0 {
			sl.Date = k.Format("2 Jan")
		}
		c.Slots = append(c.Slots, sl)
	}
	t.figure(&c, s, held)
	return c
}

// figure is the large value, of the last full week, and the words under it.
func (t *trendSet) figure(c *trendCard, s series, held bool) {
	b := t.b
	if !held {
		c.Figure = b.t.f("no_data_yet")
		return
	}
	last := t.current.AddDate(0, 0, -7)
	p := t.at(s, last)
	c.Figure, c.Title = p.text, b.hover(p, last, false)
	c.Sub = b.t.f("trends_week", last.Format("2 Jan"), t.at(s, last.AddDate(0, 0, -7)).text)
	if s.count && p.bar != nil {
		c.From = b.t.f("from_requests", p.from)
	}
}

func (b *builder) reasonsOf(why []string) string {
	text := strings.Join(why[:min(len(why), whyShown)], "; ")
	if len(why) > whyShown {
		text += "; " + b.t.f("more", len(why)-whyShown)
	}
	return b.s.RedactText(text)
}

// hover is every number of a week in words, so that it is read without the picture.
func (b *builder) hover(p point, week time.Time, current bool) string {
	words := append([]string{b.t.f("week_of", week.Format("2 Jan")) + ": " + p.text}, p.tail...)
	if current {
		words = append(words, b.t.f("so_far"))
	}
	if len(p.why) > 0 {
		words = append(words, b.t.f("incomplete", b.reasonsOf(p.why)))
	}
	return strings.Join(words, "; ")
}

// slot is one week's drawing: a bar, a part that is not 0 at least 1 high, or a point on a line; a known 0 of the bars is a
// point on the base too. An incomplete week has a dashed outline of its bar or a hollow point, and a dashed frame over the
// whole plot when nothing of it is known.
func (b *builder) slot(p point, week time.Time, high float64, bars, current bool) slot {
	sl := slot{Title: b.hover(p, week, current), Now: current}
	y, sum := chartBase, 0.0
	for _, g := range p.bar {
		sum += g.v
		if bars && g.v > 0 {
			h := max(1, g.v/high*(chartBase-chartTop))
			y -= h
			sl.Bars = append(sl.Bars, bar{y, h, g.class})
		}
	}
	if p.bar != nil && (!bars || sum == 0) { // the last part's colour: a line has one, the bars' last is the grey of `other`
		sl.Point = &dot{chartBase - sum/high*(chartBase-chartTop), p.bar[len(p.bar)-1].class, current || len(p.why) > 0}
	}
	if len(p.why) > 0 && (bars || p.bar == nil) {
		if p.bar == nil {
			y = chartTop
		}
		sl.Dash = &bar{Y: min(y, chartBase-6), H: chartBase - min(y, chartBase-6)}
	}
	return sl
}

// join is the piece of a line from the week before; a week with no value breaks the line.
func join(a, b slot) *piece {
	if a.Point == nil || b.Point == nil {
		return nil
	}
	return &piece{a.Mid, a.Point.Y, b.Mid, b.Point.Y, b.Point.Class, a.Point.Hollow || b.Point.Hollow}
}

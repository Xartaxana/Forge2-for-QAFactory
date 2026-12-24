// card: L-440AMX (task t-10957IMT; spec 20261224-dashboard-trends)

// The trends: six bar cards by week over the whole capture, the archive included, and weeks.json, which keeps the finished
// weeks of the two Cost cards past the harness's session files.

package dashboard

import (
	"bytes"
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
	// weeksMark parts the page from the weeks it was built with in one build's bytes: html/template lets no NUL into a page.
	weeksMark = "\x00"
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

// slot is one week of a chart: its hover text, its bar from the bottom up, the dashed outline of an incomplete one and,
// under every second week, its date.
type slot struct {
	X, W, Mid float64
	Title     string
	Now       bool
	Bars      []bar
	Dash      *bar
	Date      string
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
	if at.IsZero() || at.After(t.now) {
		t.lost++
		return "", false
	}
	return weekKey(weekOf(at)), true
}

// life is the weeks of a request, from its start to the last row of its record (else its end in the journal).
func (t *trendSet) life(sp *Span) (weeks []string) {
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

// testedWeeks are the weeks of the two Testing cards, by week key.
type testedWeeks map[string]*testedWeek

func (w testedWeeks) at(k string) *testedWeek {
	if w[k] == nil {
		w[k] = &testedWeek{}
	}
	return w[k]
}

// endedTested are the closed requests that tested the product, oldest end first; one whose plan cannot be read marks
// its week, since whether it tested is not known.
func (t *trendSet) endedTested(weeks testedWeeks) (done []dated) {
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
				w := weeks.at(k)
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
	weeks := testedWeeks{}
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
		w := weeks.at(k)
		w.requests++
		if !found {
			w.bugsLost = append(w.bugsLost, id+": "+instead)
		}
		t.launched(w, id)
	}
	for _, x := range bugs.bugs {
		if k := ended[x.requests[0]]; k != "" {
			for _, r := range x.rows {
				weeks.at(k).bugs[min(b.graveness(r.d), 4)]++
			}
		}
	}
	of := func(k time.Time) testedWeek {
		if w := weeks[weekKey(k)]; w != nil {
			return *w
		}
		return testedWeek{}
	}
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
	s := series{label: b.t.f("tr_bugs"), count: true}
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

// costWeek is a week of the Cost cards as counted and as weeks.json keeps it, amounts in exact decimals: Money lower and
// upper over all rows, Caller and Led the upper ends of the orchestrator's and of all rows of the N of M requests counted.
type costWeek struct {
	Requests int                  `json:"model_requests"`
	Day      string               `json:"day"`
	Money    map[string][2]string `json:"money"`
	Caller   map[string]string    `json:"caller"`
	Led      map[string]string    `json:"of_requests"`
	N        int                  `json:"n"`
	M        int                  `json:"m"`
}

// costRows are one week's rows: all of them, and those of each request.
type costRows struct {
	all  []Row
	of   map[string][]Row
	why  []string
	gone map[string]bool // requests with an unmeasured part here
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
		amounts := slices.Concat(slices.Collect(maps.Values(w.Caller)), slices.Collect(maps.Values(w.Led)))
		for _, m := range w.Money {
			amounts = append(amounts, m[0], m[1])
		}
		if slices.ContainsFunc(amounts, func(a string) bool { return rat(a) == nil }) {
			return nil, "an amount is no number"
		}
	}
	return kept, ""
}

func rat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil
	}
	return r
}

// keepWeeks puts the weeks a placed page counted into weeks.json; the caller holds the lock of the page. A week kept with
// more model requests stays, and a file that cannot be used is not written over.
func keepWeeks(s local.Store, data []byte) error {
	var counted map[string]costWeek
	if len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, &counted); err != nil {
		return err
	}
	kept, why := readWeeks(s)
	if why != "" {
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

// costByWeek is the rows of the whole capture by the week of their time.
func (t *trendSet) costByWeek() map[string]*costRows {
	weeks := map[string]*costRows{}
	for _, r := range t.b.captured.Rows() {
		at, _ := parse(r.Req.At)
		k, ok := t.week(at)
		if !ok {
			continue
		}
		w := rowsOf(weeks, k)
		w.all = append(w.all, r)
		if r.Request != "" {
			w.of[r.Request] = append(w.of[r.Request], r)
		}
	}
	return weeks
}

func rowsOf(weeks map[string]*costRows, k string) *costRows {
	if weeks[k] == nil {
		weeks[k] = &costRows{of: map[string][]Row{}, gone: map[string]bool{}}
	}
	return weeks[k]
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
			if sp := spans[id]; sp != nil {
				for _, k := range t.life(sp) {
					w := rowsOf(weeks, k)
					w.why, w.gone[id], marked = addOnce(w.why, u.Line()), true, true
				}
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
	c = costWeek{Requests: len(w.all), Day: day, Money: map[string][2]string{}, Caller: map[string]string{}, Led: map[string]string{}, M: len(w.of)}
	for cur, m := range Money(w.all).Money {
		c.Money[cur] = [2]string{Amount(m[0]), Amount(m[1])}
	}
	var led, caller []Row
	for _, id := range slices.Sorted(maps.Keys(w.of)) {
		if w.gone[id] || slices.ContainsFunc(w.of[id], gap) {
			continue
		}
		c.N++
		for _, r := range w.of[id] {
			led = append(led, r)
			if r.Agent == "caller" {
				caller = append(caller, r)
			}
		}
	}
	for cur, m := range Money(led).Money {
		c.Led[cur] = Amount(m[1])
	}
	for cur, m := range Money(caller).Money {
		c.Caller[cur] = Amount(m[1])
	}
	return c, len(w.why) == 0 && !slices.ContainsFunc(w.all, gap)
}

// shownWeek is a week as the cards show it: the counted one, or the kept one when it held more model requests.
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
		if whole && k < weekKey(t.current) {
			t.whole[k] = c
		}
	}
	for k, old := range kept {
		if old.Requests > shown[k].Requests {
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

func (b *builder) sign(cur string) string {
	if s, ok := b.c.Signs[strings.ToLower(cur)]; ok { // a data key is lower case
		return s
	}
	return cur + " "
}

func (t *trendSet) spend(of func(time.Time) shownWeek, cur, under string) series {
	b := t.b
	s := series{label: b.t.f("tr_spend"), sign: b.sign(cur), under: under}
	if cur == "" {
		s.sign = ""
	}
	s.at = func(k time.Time) point {
		w := of(k)
		p := point{why: w.why, tail: w.tail}
		m, ok := w.Money[cur]
		if !ok {
			if cur == "" || w.Requests == 0 || len(w.why) > 0 {
				return p
			}
			m = [2]string{"0", "0"}
		}
		hi, _ := rat(m[1]).Float64()
		p.bar = []seg{{hi, "a0"}}
		p.text = money(Total{Money: map[string][2]*big.Rat{cur: {rat(m[0]), rat(m[1])}}}, b.c.Signs, b.t).Show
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
	if b.captured.NoSubagents && len(w.Led) > 0 {
		p.tail = append(p.tail, b.t.f("no_subagents"))
	}
	if len(w.Led) > 1 {
		p.tail = append(p.tail, b.t.f("two_currencies"))
		return p
	}
	for cur, all := range w.Led {
		whole, part := rat(all), new(big.Rat)
		if a := rat(w.Caller[cur]); a != nil {
			part = a
		}
		if whole.Sign() == 0 {
			continue
		}
		of, _ := new(big.Rat).Quo(part, whole).Float64()
		const scale = 1_000_000_000
		n := int64(of * scale)
		if part.Cmp(whole) < 0 { // never 100 % of a part that is not all, nor 0 % of one that is not nothing
			n = min(n, scale-1)
		}
		if part.Sign() > 0 {
			n = max(n, 1)
		}
		p.bar = []seg{{100 * of, "a0"}}
		p.text = percent(n, scale) + ", " + shownAmount(b.sign(cur), part)
	}
	return p
}

// ---- Factory

type factoryWeek struct {
	handins, returns, gaps int
	requests               map[string]bool // those with a record row
	why                    []string
}

// factoryWeeks are the weeks of the two Factory cards, by week key.
type factoryWeeks map[string]*factoryWeek

func (w factoryWeeks) at(k string) *factoryWeek {
	if w[k] == nil {
		w[k] = &factoryWeek{requests: map[string]bool{}}
	}
	return w[k]
}

// recorded adds one request's record: its rows by their times, its weeks marked when it was not read whole, and what
// found says of it.
func (t *trendSet) recorded(weeks factoryWeeks, sp *Span) {
	b, id := t.b, sp.Journal.ID
	for _, r := range sp.Record {
		text, _ := r["at"].(string)
		when, _ := parse(text)
		if k, ok := t.week(when); ok {
			weeks.at(k).requests[id] = true
		}
	}
	if unread(sp) {
		for _, k := range t.life(sp) {
			weeks.at(k).why = append(weeks.at(k).why, b.t.f("not_whole", id, sp.Unreadable.Error()))
		}
	}
	in := func(when time.Time, add func(*factoryWeek)) {
		if !when.IsZero() && !when.After(t.now) {
			add(weeks.at(weekKey(weekOf(when))))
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
	weeks := factoryWeeks{}
	for _, sp := range t.b.captured.Spans {
		t.recorded(weeks, sp)
	}
	return t.drawFactory(weeks)
}

func (t *trendSet) drawFactory(weeks map[string]*factoryWeek) []trendCard {
	b := t.b
	of := func(k time.Time) factoryWeek {
		if w := weeks[weekKey(k)]; w != nil {
			return *w
		}
		return factoryWeek{}
	}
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

// draw is the one chart of every card.
func (t *trendSet) draw(s series) trendCard {
	b := t.b
	weeks := t.window()
	var points []point
	most, held := 0.0, false
	for _, k := range weeks {
		p := s.at(k)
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
		sl := b.slot(points[i], k, high, i == len(weeks)-1)
		sl.X, sl.W, sl.Mid = chartLeft+float64(i)*width+width*0.2, width*0.6, chartLeft+(float64(i)+0.5)*width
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
	words := func(p point) string {
		if p.bar == nil {
			return b.t.f("no_data")
		}
		return p.text
	}
	p := s.at(last)
	c.Figure, c.Title = words(p), b.hover(p, last, false)
	c.Sub = b.t.f("trends_week", last.Format("2 Jan"), words(s.at(last.AddDate(0, 0, -7))))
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
	value := p.text
	if p.bar == nil {
		value = b.t.f("no_data")
	}
	words := append([]string{b.t.f("week_of", week.Format("2 Jan")) + ": " + value}, p.tail...)
	if current {
		words = append(words, b.t.f("so_far"))
	}
	if len(p.why) > 0 {
		words = append(words, b.t.f("incomplete", b.reasonsOf(p.why)))
	}
	return strings.Join(words, "; ")
}

// slot is one week's bar: a part that is not 0 is at least 1 high; an incomplete week has a dashed outline, over the whole
// plot when nothing of it is known.
func (b *builder) slot(p point, week time.Time, high float64, current bool) slot {
	sl := slot{Title: b.hover(p, week, current), Now: current}
	y := chartBase
	for _, g := range p.bar {
		if g.v > 0 {
			h := max(1, g.v/high*(chartBase-chartTop))
			y -= h
			sl.Bars = append(sl.Bars, bar{y, h, g.class})
		}
	}
	if len(p.why) > 0 {
		if p.bar == nil {
			y = chartTop
		}
		sl.Dash = &bar{Y: min(y, chartBase-6), H: chartBase - min(y, chartBase-6)}
	}
	return sl
}

// framed is one build's bytes: the page and, after weeksMark, the weeks to keep should this page be the one placed.
func (t *trendSet) framed(page []byte) ([]byte, error) {
	if len(t.whole) == 0 {
		return page, nil
	}
	data, err := json.Marshal(t.whole)
	return slices.Concat(page, []byte(weeksMark), data), err
}

func unframed(out []byte) (page, weeks []byte) {
	page, weeks, _ = bytes.Cut(out, []byte(weeksMark))
	return page, weeks
}

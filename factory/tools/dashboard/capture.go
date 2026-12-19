// card: t-10619LOQ (node N2 CAPTURE of the dashboard free cut, C4-6)

package dashboard

import (
	"fmt"
	"math/big"
	"slices"
	"sort"
	"strings"
	"time"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/journal"
	"factory/tools/local"
)

// Row is one model request of one file with the label the capture gave it. Request "" is `no ticket`.
type Row struct {
	Request string
	Session string // the journal's session value of the unit the file belongs to
	Agent   string // caller, launch or subagent
	Stage   string // a launched session's stage at the row's time, else ""
	Tail    bool   // REACH-FORWARD: the request ended earlier in this user turn
	Req     hostadapter.Request
	Part    Part
}

// Span is one free request: its current ticket and every row labelled to it, the tail after its end apart.
type Span struct {
	Journal journal.Request
	Rows    []Row
	End     string // `ended <at>`, `end unknown: no session id` or `open, until <t>`
}

// Unmeasured names one launch or session the capture could not read, never counted as 0.
type Unmeasured struct{ Request, Session, Stage, Why string }

// Captured is one build of the capture.
type Captured struct {
	Spans      []*Span
	NoTicket   []Row
	Unmeasured []Unmeasured
	Warnings   []string
	Recon      []Recon
}

// Recon is the second sum of one launched session: the launch's own counts against the transcript's.
type Recon struct{ Session, Request, Verdict string }

type unit struct {
	session string
	first   time.Time
	marks   []journal.Mark
	stages  []journal.Stage
	printed bool
}

var kindsOrder = []string{"in", "out", "cache_read", "cache_write", "cache_write_1h"}

// Capture reads the request journal through journal.Accounting and each session it names through hostadapter; usage is the
// profile's source of a launch's counts: "" or "result" (a result line), "transcript" (not independent) or `unknown: <tried>`.
func Capture(s local.Store, rates []Rate, usage string) Captured {
	var res Captured
	acc, err := journal.Accounting(s)
	if err != nil {
		res.Warnings = append(res.Warnings, "request journal unreadable: "+err.Error())
		return res
	}
	if acc.Absent {
		res.Warnings = append(res.Warnings, "no request journal")
		return res
	}
	if len(acc.Invalid) > 0 {
		res.Warnings = append(res.Warnings, fmt.Sprintf("invalid journal lines %v skipped: their figures are unmeasured", acc.Invalid))
	}
	c := &capture{res: &res, acc: acc, rates: rates, usage: usage, spans: map[string]*Span{}, seen: map[string]bool{}}
	for _, r := range acc.Requests {
		sp := &Span{Journal: r}
		res.Spans = append(res.Spans, sp)
		c.spans[r.ID] = sp
	}
	units := c.units()
	for _, u := range units {
		c.unit(s, u)
	}
	for _, sp := range res.Spans {
		sp.End = c.end(sp)
	}
	return res
}

type capture struct {
	res   *Captured
	acc   journal.Account
	rates []Rate
	usage string
	spans map[string]*Span
	seen  map[string]bool // request keys already counted: a resumed copy repeats them (1b N1 d)
}

// units groups the journal's sessions in the order they first appear; a printed id is one unit per found file.
func (c *capture) units() []*unit {
	by := map[string]*unit{}
	var order []*unit
	get := func(session string, at time.Time) *unit {
		u := by[session]
		if u == nil {
			u = &unit{session: session, first: at, printed: strings.HasPrefix(session, "printed:")}
			by[session] = u
			order = append(order, u)
		}
		return u
	}
	for _, m := range c.acc.Marks {
		u := get(m.Session, m.At)
		u.marks = append(u.marks, m)
	}
	for _, st := range c.acc.Stages {
		u := get(st.Session, st.At)
		u.stages = append(u.stages, st)
	}
	sort.SliceStable(order, func(i, j int) bool { return order[i].first.Before(order[j].first) })
	return order
}

func (c *capture) unit(s local.Store, u *unit) {
	if len(u.stages) > 0 && len(u.marks) == 0 {
		c.stageUnit(s, u)
		return
	}
	if u.printed && len(u.marks) > 0 && u.marks[0].Kind != "free_start" {
		return // a printed end names no request (journal.safeEnd): it is read as `end unknown`, not as a bound
	}
	c.callerUnit(s, u)
}

// files reads a session's main file and children; why is the named unknown when no file was read.
func (c *capture) files(s local.Store, session string) (hostadapter.Found, map[string]hostadapter.Read, string) {
	f := hostadapter.Transcripts(s, session)
	if f.Why != "" {
		return f, nil, f.Why
	}
	reads := map[string]hostadapter.Read{}
	paths := []string{f.Main}
	for _, ch := range f.Children {
		if ch.Why == "" {
			paths = append(paths, ch.Path)
		}
	}
	for _, p := range paths {
		r, err := hostadapter.ReadTranscript(p, f.Form)
		if err != nil || r.Unmeasured != "" {
			c.res.Warnings = append(c.res.Warnings, fmt.Sprintf("%s: unmeasured: %v%s", session, err, r.Unmeasured))
			continue
		}
		if w := r.Incomplete(); w != "" {
			c.res.Warnings = append(c.res.Warnings, session+": "+w)
		}
		reads[p] = r
	}
	return f, reads, ""
}

func parse(at string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339Nano, at)
	return t, err == nil
}

// bound is a journal mark on a caller's own timeline.
type bound struct {
	at      time.Time
	request string
	start   bool
}

// label is the request of a model request at t on one caller's timeline: the last bound at or before t when a start;
// REACH-FORWARD when it is an end and no person spoke since (the tail); else REACH-BACK to a start of the same user turn; else none.
func label(t time.Time, bounds []bound, humans []time.Time) (request string, tail bool) {
	spoke := func(a, b time.Time) bool {
		return slices.ContainsFunc(humans, func(h time.Time) bool { return h.After(a) && !h.After(b) })
	}
	last := -1
	for i, b := range bounds {
		if !b.at.After(t) {
			last = i
		}
	}
	if last >= 0 && bounds[last].start {
		return bounds[last].request, false
	}
	if last >= 0 && !spoke(bounds[last].at, t) {
		return bounds[last].request, true
	}
	if next := last + 1; next < len(bounds) && bounds[next].start && !spoke(t, bounds[next].at) {
		return bounds[next].request, false
	}
	return "", false
}

func (c *capture) callerUnit(s local.Store, u *unit) {
	f, reads, why := c.files(s, u.session)
	if why != "" {
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Session: u.session, Why: why})
		return
	}
	var bounds []bound
	for _, m := range u.marks {
		if m.Kind == "free_start" || c.spans[m.Request] != nil {
			bounds = append(bounds, bound{m.At, m.Request, m.Kind == "free_start"})
		}
	}
	sort.SliceStable(bounds, func(i, j int) bool { return bounds[i].at.Before(bounds[j].at) })
	var humans []time.Time
	for _, h := range reads[f.Main].Humans {
		if t, ok := parse(h); ok {
			humans = append(humans, t)
		}
	}
	lab := func(at string) labelled {
		t, ok := parse(at)
		if !ok {
			return labelled{}
		}
		req, tail := label(t, bounds, humans)
		return labelled{req, "", tail && req != ""}
	}
	c.rows(u, "caller", reads[f.Main], func(r hostadapter.Request) labelled { return lab(r.At) })
	c.children(u, f, reads, lab)
}

type labelled struct {
	request, stage string
	tail           bool
}

// children reads the subagent files by depth: a child takes the label of its parent's tool call time on the main timeline;
// a nested child takes its parent child's label (1b), so a bound written inside a subagent never moves the parent's.
func (c *capture) children(u *unit, f hostadapter.Found, reads map[string]hostadapter.Read, at func(string) labelled) {
	kids := slices.Clone(f.Children)
	sort.SliceStable(kids, func(i, j int) bool { return kids[i].Depth < kids[j].Depth })
	got := map[string]labelled{}
	for _, ch := range kids {
		if ch.Why != "" {
			c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Session: u.session, Why: "child: unmeasured: " + ch.Why})
			continue
		}
		var l labelled
		found := false
		for p, r := range reads {
			t, ok := r.ToolAt[ch.ToolUseID]
			if !ok || p == ch.Path {
				continue
			}
			if p == f.Main {
				l, found = at(t), true
			} else if pl, ok := got[p]; ok {
				l, found = pl, true
			}
		}
		if !found {
			c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Session: u.session, Why: "child: unmeasured: spawn not found"})
			continue
		}
		got[ch.Path] = l
		c.rows(u, "subagent", reads[ch.Path], func(hostadapter.Request) labelled { return l })
	}
}

func (c *capture) stageUnit(s local.Store, u *unit) {
	req := u.stages[0].Request
	for _, st := range u.stages {
		if st.Request != req {
			c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Request: req, Session: u.session, Why: "ambiguous: 2 requests"})
			return
		}
	}
	if strings.HasPrefix(u.session, "killed:") {
		st := u.stages[0]
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{req, u.session, st.Stage, fmt.Sprintf("launch killed, session not named (%.0f s)", st.DurationS)})
		return
	}
	stages := slices.Clone(u.stages)
	sort.SliceStable(stages, func(i, j int) bool { return stages[i].At.Before(stages[j].At) })
	stageAt := func(at string) labelled {
		t, ok := parse(at)
		if !ok {
			return labelled{}
		}
		for _, st := range stages {
			if !st.At.Before(t) {
				return labelled{req, st.Stage, false}
			}
		}
		return labelled{req, "stage open, until " + stages[len(stages)-1].At.UTC().Format(time.RFC3339), false}
	}
	f, reads, why := c.files(s, u.session)
	if why != "" {
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Request: req, Session: u.session, Why: why})
		return
	}
	c.rows(u, "launch", reads[f.Main], func(r hostadapter.Request) labelled { return stageAt(r.At) })
	c.children(u, f, reads, stageAt)
	c.recon(u, stages, f, reads)
}

// rows labels one file's requests; a key counted before is a copy of history, skipped and named.
func (c *capture) rows(u *unit, agent string, r hostadapter.Read, lab func(hostadapter.Request) labelled) {
	copied := 0
	for _, q := range r.Requests {
		if q.Key != "" && c.seen[q.Key] {
			copied++
			continue
		}
		c.seen[q.Key] = true
		l := lab(q)
		row := Row{Request: l.request, Session: u.session, Agent: agent, Stage: l.stage, Tail: l.tail, Req: q}
		row.Part = Price(c.rates, priceRequest(q), dayOf(q.At))
		if sp := c.spans[l.request]; sp != nil {
			sp.Rows = append(sp.Rows, row)
		} else {
			row.Request = ""
			c.res.NoTicket = append(c.res.NoTicket, row)
		}
	}
	if copied > 0 {
		c.res.Warnings = append(c.res.Warnings, fmt.Sprintf("%s: copied history: %d", u.session, copied))
	}
}

func dayOf(at string) string { return at[:min(10, len(at))] }

// priceRequest hands the price reader the counts the transcript knew; a kind not known stays absent (never 0).
func priceRequest(q hostadapter.Request) Request {
	r := Request{Model: q.Model, Speed: q.Speed, Tokens: Tokens{}}
	for _, k := range kindsOrder {
		if n := q.Tokens[k]; n.OK {
			r.Tokens[k] = n.N
		}
	}
	if n := q.Tokens["cache_write_total"]; n.OK {
		r.CacheWriteTotal = &n.N
	}
	for _, n := range q.Server {
		if n.OK {
			r.ServerTools += n.N
		}
	}
	r.Incomplete = strings.TrimPrefix(q.Incomplete, "incomplete: ")
	return r
}

func (c *capture) end(sp *Span) string {
	id := sp.Journal.ID
	until := time.Time{}
	printed := false
	for _, m := range c.acc.Marks {
		switch {
		case m.Kind == "path_end" && m.Request == id:
			return "ended " + m.At.UTC().Format(time.RFC3339)
		case m.Kind == "free_start" && m.Request == id:
			printed = strings.HasPrefix(m.Session, "printed:")
			until = laterOf(until, m.At)
		}
	}
	if printed {
		return "end unknown: no session id"
	}
	for _, r := range sp.Rows {
		if t, ok := parse(r.Req.At); ok {
			until = laterOf(until, t)
		}
	}
	return "open, until " + until.UTC().Format(time.RFC3339)
}

func laterOf(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// SumTokens adds the known counts of rows by kind; a kind some row does not know is listed in unknown, never added as 0.
func SumTokens(rows []Row) (sum map[string]int64, unknown []string) {
	sum = map[string]int64{}
	for _, r := range rows {
		for _, k := range kindsOrder {
			if n := r.Req.Tokens[k]; n.OK {
				sum[k] += n.N
			} else if !slices.Contains(unknown, k) && !(k == "cache_write" || k == "cache_write_1h") {
				unknown = append(unknown, k)
			}
		}
	}
	return sum, unknown
}

// Rows is every counted row: the requests' and `no ticket`.
func (r Captured) Rows() []Row {
	var all []Row
	for _, sp := range r.Spans {
		all = append(all, sp.Rows...)
	}
	return append(all, r.NoTicket...)
}

// By groups every row by agent (agent=true) or by session; the page shows both next to the request rows (P18 a).
func (r Captured) By(agent bool) map[string][]Row {
	out := map[string][]Row{}
	for _, row := range r.Rows() {
		key := row.Session
		if agent {
			key = row.Agent
		}
		out[key] = append(out[key], row)
	}
	return out
}

// Money is the SUM RULE over rows' parts.
func Money(rows []Row) Total {
	parts := make([]Part, len(rows))
	for i, r := range rows {
		parts[i] = r.Part
	}
	return Sum(parts)
}

// recon is the second sum (Q2, 1b P18 b): the launch's own counts against the transcript's, each verdict a named word.
func (c *capture) recon(u *unit, stages []journal.Stage, f hostadapter.Found, reads map[string]hostadapter.Read) {
	v := c.verdict(u, stages, f, reads)
	c.res.Recon = append(c.res.Recon, Recon{u.session, stages[0].Request, v})
}

// notMeasured is the verdict while the second sum cannot be made, else "".
func (c *capture) notMeasured(stages []journal.Stage) string {
	switch {
	case c.usage == "transcript":
		return "second sum: not independent"
	case strings.HasPrefix(c.usage, "unknown:"):
		return "second sum: not measured:" + strings.TrimPrefix(c.usage, "unknown:")
	case len(stages) > 1:
		return "second sum: not measured: resumed session"
	case stages[0].Tokens == nil:
		return "second sum: not measured"
	}
	return ""
}

// sums are the transcript's known counts of the whole session, of its children apart, its models and its day.
func sums(f hostadapter.Found, reads map[string]hostadapter.Read) (whole, kids map[string]int64, models map[string]bool, day string) {
	whole, kids, models = map[string]int64{}, map[string]int64{}, map[string]bool{}
	for p, r := range reads {
		for _, q := range r.Requests {
			models[q.Model], day = true, dayOf(q.At)
			for _, k := range kindsOrder {
				if n := q.Tokens[k]; n.OK {
					whole[k] += n.N
					if p != f.Main {
						kids[k] += n.N
					}
				}
			}
		}
	}
	return whole, kids, models, day
}

func (c *capture) verdict(u *unit, stages []journal.Stage, f hostadapter.Found, reads map[string]hostadapter.Read) string {
	if v := c.notMeasured(stages); v != "" {
		return v
	}
	ev := eventCounts(stages[0].Tokens)
	whole, kids, models, day := sums(f, reads)
	var diff []string
	childGap := true
	for _, k := range kindsOrder {
		if _, ok := ev[k]; ok && ev[k] != whole[k] {
			diff = append(diff, fmt.Sprintf("%s from %d to %d", k, ev[k], whole[k]))
			childGap = childGap && whole[k]-ev[k] == kids[k]
		}
	}
	if len(diff) == 0 {
		return "second sum: agree"
	}
	out := "second sum: differs: " + strings.Join(diff, ", ") + "; money " + c.money(models, day, ev, whole)
	if childGap {
		out += "; the gap equals the children's sum"
	}
	return out
}

func (c *capture) money(models map[string]bool, day string, ev, whole map[string]int64) string {
	if len(models) != 1 {
		return "not measured: models mixed"
	}
	var model string
	for m := range models {
		model = m
	}
	price := func(t map[string]int64) string {
		p := Price(c.rates, Request{Model: model, Tokens: Tokens(t)}, day)
		if p.From == nil || len(p.Why) > 0 {
			return "unmeasured"
		}
		return p.Currency + " " + strings.TrimRight(strings.TrimRight(new(big.Rat).Set(p.From).FloatString(8), "0"), ".")
	}
	return "from " + price(ev) + " to " + price(whole)
}

// eventCounts are the kinds a launch's result line gave; an absent kind stays absent.
func eventCounts(t *journal.Tokens) map[string]int64 {
	ev := map[string]int64{}
	for k, p := range map[string]*int64{"in": t.In, "out": t.Out, "cache_read": t.CacheRead, "cache_write": t.CacheWrite, "cache_write_1h": t.CacheWrite1h} {
		if p != nil {
			ev[k] = *p
		}
	}
	return ev
}

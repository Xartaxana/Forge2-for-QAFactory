// card: L-430PKP (task t-10619LOQ, node N2 CAPTURE of the dashboard free cut, C4-6)

package dashboard

import (
	"cmp"
	"fmt"
	"maps"
	"path/filepath"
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
	File    string // the transcript file the request was read from: the timeline its active time is measured on
	Stage   string // a launched session's stage at the row's time, else ""
	// LaunchAt is the At of the journal stage event the row falls into (zero: untimed, or after the last launch). A resumed session
	// holds several events of one stage: without it every one of them read the same group and repeated the session's sum (n7-20).
	LaunchAt time.Time
	Tail     bool // REACH-FORWARD: the request ended earlier in this user turn
	Req      hostadapter.Request
	Part     Part
	Prev     string // the time text of the latest record of the same file strictly before this request ("" when none): its active interval starts there
}

// Span is one free request: its current ticket and every row labelled to it, the tail after its end apart.
type Span struct {
	Journal journal.Request
	Rows    []Row
	End     string // `ended <at>`, `end unknown: no session id` or `open, until <t>`
}

// Unmeasured names one launch or session the capture could not read, never counted as 0. Agent is the chain kind its rows
// would carry (rows' agent: caller, subagent, launch), set where it is made: the sum by agent it belongs to (re-review t-10678LOQ F1).
type Unmeasured struct{ Request, Session, Stage, Why, Agent string }

// Line is the one line of an unmeasured unit, shown in the warnings and in the word of every sum it belongs to.
func (u Unmeasured) Line() string {
	return strings.Join(strings.Fields(u.Request+" "+u.Stage+" "+u.Session), " ") + ": " + u.Why
}

// Captured is one build of the capture.
type Captured struct {
	Spans      []*Span
	NoTicket   []Row
	Unmeasured []Unmeasured
	Warnings   []string
	Recon      []Recon
	Stages     []journal.Stage     // the journal's launches, read once for the page
	Started    map[string][]string // session -> the requests it started: an unmeasured session has no row to say which sums it joins
	Unmatched  []journal.Mark      // path_end events naming no started request
	Waits      []Wait              // the person's gaps, from caller main files only
	Heard      []Heard             // the caller main files read whole by a form that names the person split: a file with no wait says 0 only from these
	Untimed    map[string]int      // file -> records with no usable time (requests, person messages, tool calls); an id-less call counts one
}

// Wait is one gap that ends at a person's message: from the latest earlier record of the file, labelled by it (Q2 (a)). Request
// "" is `no ticket`. From and To are time texts.
type Wait struct{ Request, Session, File, From, To string }

// Heard is a caller main file whose person messages were all read (no unread line, a form that names the split).
type Heard struct{ Session, File string }

// Recon is the second sum of one launched session: the launch's own counts against the transcript's.
type Recon struct{ Session, Request, Verdict string }

type unit struct {
	session string
	first   time.Time
	marks   []journal.Mark
	stages  []journal.Stage
	printed bool
}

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
	res.Unmatched, res.Stages = acc.Unmatched, acc.Stages
	res.Started, res.Untimed = map[string][]string{}, map[string]int{}
	c := &capture{res: &res, acc: acc, rates: rates, usage: usage, spans: map[string]*Span{}, seen: map[string]bool{}, said: map[string]bool{}}
	for _, r := range acc.Requests {
		sp := &Span{Journal: r}
		res.Spans = append(res.Spans, sp)
		c.spans[r.ID] = sp
	}
	units := c.units()
	heads := c.callers(s, units)
	for _, u := range units {
		c.unit(s, u, heads)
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
	said  map[string]bool // person-message time texts of the files read so far: a resumed copy repeats them (1b DEDUPE)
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
		c.started(m.Session, m)
	}
	for _, st := range c.acc.Stages {
		u := get(st.Session, st.At)
		u.stages = append(u.stages, st)
	}
	sort.SliceStable(order, func(i, j int) bool { return order[i].first.Before(order[j].first) })
	return order
}

// isCaller is true for a unit whose own timeline the journal marks bound: not a launch, and not a printed end (which names no
// request: journal.safeEnd; it is read as `end unknown`, not as a bound).
func isCaller(u *unit) bool {
	if len(u.stages) > 0 && len(u.marks) == 0 {
		return false
	}
	return !(u.printed && len(u.marks) > 0 && u.marks[0].Kind != "free_start")
}

// callers finds each caller unit's main file and joins the units that share one: two requests printed by one harness session
// are one timeline, never two (a second unit would read every key of it as copied history, N2 F2).
func (c *capture) callers(s local.Store, units []*unit) map[*unit]hostadapter.Found {
	heads, byMain := map[*unit]hostadapter.Found{}, map[string]*unit{}
	for _, u := range units {
		if !isCaller(u) {
			continue
		}
		f := hostadapter.Transcripts(s, u.session)
		if f.Why != "" {
			c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Session: u.session, Why: f.Why, Agent: "caller"})
			continue
		}
		if head := byMain[f.Main]; head != nil {
			head.marks = append(head.marks, u.marks...)
			for _, m := range u.marks {
				c.started(head.session, m)
			}
			continue
		}
		byMain[f.Main], heads[u] = u, f
	}
	return heads
}

// started notes a free request begun in a session (AR-27, AR-28: an unfound session still belongs to that request's sums).
func (c *capture) started(session string, m journal.Mark) {
	if m.Kind == "free_start" {
		c.res.Started[session] = addOnce(c.res.Started[session], m.Request)
	}
}

func (c *capture) unit(s local.Store, u *unit, heads map[*unit]hostadapter.Found) {
	if len(u.stages) > 0 && len(u.marks) == 0 {
		c.stageUnit(s, u)
		return
	}
	if f, ok := heads[u]; ok {
		c.callerUnit(u, f)
	}
}

// read reads a found session's main file and children; absent are the ids of the spawns no child file answers (F3). A child
// file with no readable meta is named by its own Why and may answer any of them: that many are dropped and the rest lose their
// id ("": which spawn, hence its time and request, is not known). bad is each file not read whole by path with its word
// (`incomplete: <n> unread lines` or `unmeasured: <why>`): the caller makes it an Unmeasured where the file's label is known,
// so every sum the file belongs to carries it (AR-27, AR-28), never a warning line alone.
func (c *capture) read(f hostadapter.Found) (reads map[string]hostadapter.Read, absent []string, bad map[string]string) {
	reads, bad = map[string]hostadapter.Read{}, map[string]string{}
	paths := []string{f.Main}
	for _, ch := range f.Children {
		if ch.Why == "" {
			paths = append(paths, ch.Path)
		}
	}
	owed := map[string]bool{}
	for _, p := range paths {
		r, why, ok := readOne(p, f.Form)
		if why != "" {
			bad[p] = why
		}
		if !ok { // an unread line still leaves the file read: its other lines count
			continue
		}
		reads[p] = r
		for _, id := range r.Spawns {
			owed[id] = true
		}
	}
	nameless := 0
	for _, ch := range f.Children {
		if ch.Why != "" {
			nameless++
		}
		delete(owed, ch.ToolUseID)
	}
	absent = slices.Sorted(maps.Keys(owed))
	if nameless > 0 {
		absent = make([]string, max(0, len(absent)-nameless))
	}
	return reads, absent, bad
}

// readOne is one file's read and the word of what it could not read whole ("" when it did).
// read is false when the file's lines cannot be used at all; an incomplete file is read, its unread lines named.
func readOne(path string, form hostadapter.Form) (r hostadapter.Read, why string, read bool) {
	r, err := hostadapter.ReadTranscript(path, form)
	switch {
	case err != nil:
		return r, "unmeasured: " + err.Error(), false
	case r.Unmeasured != "":
		return r, r.Unmeasured, false
	}
	why = r.Incomplete()
	return r, why, true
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

// splitUnit names a row the person split rests on that the profile lacks: the split is not known (N2b 3, F2).
func (c *capture) splitUnit(u *unit, f hostadapter.Found) []string {
	split := f.Form.AbsentPerson()
	for i, r := range split {
		split[i] = hostadapter.Absent(r)
	}
	if len(split) > 0 {
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{"", u.session, "", "person split: not measured: " + strings.Join(split, ", "), "caller"})
	}
	return split
}

func (c *capture) callerUnit(u *unit, f hostadapter.Found) {
	reads, absent, bad := c.read(f)
	if why := bad[f.Main]; why != "" { // a caller main: request "" (Started keys it to its requests and `no ticket`)
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Session: u.session, Why: why, Agent: "caller"})
	}
	var bounds []bound
	for _, m := range u.marks {
		if m.Kind == "free_start" || c.spans[m.Request] != nil {
			bounds = append(bounds, bound{m.At, m.Request, m.Kind == "free_start"})
		}
	}
	sort.SliceStable(bounds, func(i, j int) bool { return bounds[i].at.Before(bounds[j].at) })
	split := c.splitUnit(u, f)
	var humans []time.Time
	for _, h := range reads[f.Main].Humans {
		if t, ok := parse(h); ok {
			humans = append(humans, t)
		}
	}
	lab := func(at string) labelled {
		t, ok := parse(at)
		if !ok {
			return labelled{untimed: true}
		}
		req, tail := label(t, bounds, humans)
		return labelled{request: req, tail: tail && req != ""}
	}
	main, ok := reads[f.Main]
	c.rows(u, "caller", f.Main, main, func(r hostadapter.Request) labelled { return lab(r.At) })
	if ok && len(split) == 0 { // a form that does not name the split yields no wait and no heard file (item 1 (d))
		c.waits(u, f.Main, main, lab)
	}
	c.children(u, f, reads, absent, bad, "", lab)
}

// waits hands the person's gaps of one caller main file: each message that parses and has an earlier record ends one, labelled
// as the record it starts from (Q2 (a)). A message whose time text stood as a person's message in a file read before is a
// copy of history, not counted (1b DEDUPE). A file read whole is Heard: it says 0 waits only from there.
func (c *capture) waits(u *unit, file string, r hostadapter.Read, lab func(string) labelled) {
	tl, _ := records(r)
	for _, h := range r.Humans {
		t, ok := parse(h)
		if !ok || c.said[h] {
			continue
		}
		if from, ok := tl.before(t); ok {
			c.res.Waits = append(c.res.Waits, Wait{lab(from).request, u.session, file, from, h})
		}
	}
	for _, h := range r.Humans {
		c.said[h] = true
	}
	if r.Unread == 0 {
		c.res.Heard = append(c.res.Heard, Heard{u.session, file})
	}
}

// labelled is a label: its request, a launch's stage and the REACH-FORWARD tail; untimed is a time that did not parse (a caller
// leaves the row under `no ticket`, a launch keeps the request and the stage is unknown).
type labelled struct {
	request, stage string
	launchAt       time.Time
	tail, untimed  bool
}

// record is one record of a file with a usable time: its time and the text it was read as.
type record struct {
	at   time.Time
	text string
}

// timeline is the records of one file by parsed time (Q1 (a)).
type timeline []record

// records are the model requests' first and last records (counted or copied), the person messages and the tool calls of one file, but not the id-less
// calls (key "": their time bounds nothing); untimed is how many entries have no usable time, an id-less call counting one
// whatever its time (an entry counted twice when it is both a request and a call: over, never under).
func records(r hostadapter.Read) (tl timeline, untimed int) {
	add := func(text string, bounds bool) {
		if t, ok := parse(text); ok && bounds {
			tl = append(tl, record{t, text})
		} else if !ok || !bounds {
			untimed++
		}
	}
	for _, q := range r.Requests {
		add(q.At, true)
		// The request's last record is on the timeline too, so a later request's Prev is at or after it and no two requests'
		// intervals overlap in one file (review t-10736LOQ F4); it is the same request, so it never counts as untimed.
		at, _ := parse(q.At)
		if t, ok := lastAt(q); ok && t.After(at) {
			tl = append(tl, record{t, q.End})
		}
	}
	for _, h := range r.Humans {
		add(h, true)
	}
	for id, at := range r.ToolAt {
		add(at, id != "")
	}
	sort.SliceStable(tl, func(i, j int) bool { return tl[i].at.Before(tl[j].at) })
	return tl, untimed
}

// before is the latest record strictly before t: records at t itself never bound it (a request's own tool call shares its time).
func (tl timeline) before(t time.Time) (text string, ok bool) {
	i := sort.Search(len(tl), func(i int) bool { return !tl[i].at.Before(t) })
	if i == 0 {
		return "", false
	}
	return tl[i-1].text, true
}

// noSpawnTools is the word of a profile with no spawn_tools row: a spawn with no child file cannot be told apart, so the
// children's cost is not known whole; `[]` is the profile's own word that the harness spawns nothing (re-review t-10638LOQ N1).
var noSpawnTools = hostadapter.Absent("spawn_tools")

// children reads the subagent files by depth: a child takes the label of its parent's tool call time on the main timeline;
// a nested child takes its parent child's label (1b), so a bound written inside a subagent never moves the parent's. Every
// child cost it cannot read is an Unmeasured row on the request of its spawn's time, or on whole (the launch's request, ""
// for a caller) when that time is not known (N5). A child file not read whole is one more such row, `child <file base>: <why>`
// (its name keeps two children's lines apart), and a spawn with no time is a warning: its rows go under `no ticket` (a caller)
// or the launch's request with the stage unknown.
func (c *capture) children(u *unit, f hostadapter.Found, reads map[string]hostadapter.Read, absent []string, bad map[string]string, whole string, at func(string) labelled) {
	named := func(l labelled, why string) {
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{cmp.Or(l.request, whole), u.session, l.stage, why, "subagent"})
	}
	if f.Form.SpawnTools == nil {
		named(labelled{}, "child cost: not measured: "+noSpawnTools)
	}
	got := map[string]labelled{}
	spawned := func(id, self string) (labelled, bool) { return spawnLabel(f, reads, got, at, id, self) }
	kids := slices.Clone(f.Children)
	sort.SliceStable(kids, func(i, j int) bool { return kids[i].Depth < kids[j].Depth })
	for _, ch := range kids {
		if ch.Why != "" {
			named(labelled{}, "child: unmeasured: "+ch.Why)
			continue
		}
		l, found := spawned(ch.ToolUseID, ch.Path)
		if !found {
			named(labelled{}, "child: unmeasured: spawn not found")
			continue
		}
		got[ch.Path] = l
		base := filepath.Base(ch.Path)
		c.spawnNote(u.session, base, whole == "", l)
		if why := bad[ch.Path]; why != "" {
			named(l, "child "+base+": "+why)
		}
		c.rows(u, "subagent", ch.Path, reads[ch.Path], func(hostadapter.Request) labelled { return l })
	}
	for _, id := range absent {
		var l labelled
		if id != "" {
			l, _ = spawned(id, "")
		}
		named(l, "child: unmeasured: file absent")
	}
}

// spawnNote says where a child's rows went when its spawn call has no time.
func (c *capture) spawnNote(session, base string, caller bool, l labelled) {
	if !l.untimed {
		return
	}
	after := "stage unknown"
	if caller {
		after = "counted under no ticket"
	}
	c.res.Warnings = addOnce(c.res.Warnings, fmt.Sprintf("%s: child %s: spawn time unknown: %s", session, base, after))
}

// spawnLabel is the label of the call id's spawn: a call in the main file takes the label of its time on the main timeline, a
// call in an already labelled child (got) that child's label; self's own file is not asked.
func spawnLabel(f hostadapter.Found, reads map[string]hostadapter.Read, got map[string]labelled, at func(string) labelled, id, self string) (l labelled, found bool) {
	for p, r := range reads {
		t, ok := r.ToolAt[id]
		if !ok || p == self {
			continue
		}
		if p == f.Main {
			l, found = at(t), true
		} else if pl, ok := got[p]; ok {
			pl.untimed = false // the parent child's own spawn time was named when it was read
			l, found = pl, true
		}
	}
	return l, found
}

func (c *capture) stageUnit(s local.Store, u *unit) {
	req := u.stages[0].Request
	requests := map[string]bool{}
	for _, st := range u.stages {
		requests[st.Request] = true
	}
	if len(requests) > 1 {
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Request: req, Session: u.session, Why: fmt.Sprintf("ambiguous: %d requests", len(requests)), Agent: "launch"})
		return
	}
	if strings.HasPrefix(u.session, "killed:") {
		st := u.stages[0]
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{req, u.session, st.Stage, fmt.Sprintf("launch killed, session not named (%.0f s)", st.DurationS), "launch"})
		return
	}
	stages := slices.Clone(u.stages)
	sort.SliceStable(stages, func(i, j int) bool { return stages[i].At.Before(stages[j].At) })
	stageAt := func(at string) labelled {
		t, ok := parse(at)
		if !ok { // the request is known, the stage is not: the row stays on the launch, its launch row is `unknown` (F8)
			return labelled{request: req, untimed: true}
		}
		for _, st := range stages {
			if !st.At.Before(t) {
				return labelled{request: req, stage: st.Stage, launchAt: st.At}
			}
		}
		return labelled{request: req, stage: "stage open, until " + stages[len(stages)-1].At.UTC().Format(time.RFC3339)}
	}
	f := hostadapter.Transcripts(s, u.session)
	if f.Why != "" {
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Request: req, Session: u.session, Why: f.Why, Agent: "launch"})
		return
	}
	reads, absent, bad := c.read(f)
	if why := bad[f.Main]; why != "" {
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Request: req, Session: u.session, Why: why, Agent: "launch"})
	}
	c.rows(u, "launch", f.Main, reads[f.Main], func(r hostadapter.Request) labelled { return stageAt(r.At) })
	c.children(u, f, reads, absent, bad, req, stageAt)
	c.recon(u, stages, f, reads, len(absent))
}

// rows labels one file's requests; a key counted before is a copy of history, skipped and named.
func (c *capture) rows(u *unit, agent, file string, r hostadapter.Read, lab func(hostadapter.Request) labelled) {
	copied, unstaged := 0, 0
	tl, none := records(r)
	c.res.Untimed[file] = none
	for _, q := range r.Requests {
		if q.Key != "" && c.seen[q.Key] {
			copied++
			continue
		}
		c.seen[q.Key] = true
		l := lab(q)
		row := Row{Request: l.request, Session: u.session, Agent: agent, File: file, Stage: l.stage, LaunchAt: l.launchAt, Tail: l.tail, Req: q}
		if t, ok := parse(q.At); ok {
			row.Prev, _ = tl.before(t)
		}
		if l.untimed && agent == "launch" {
			unstaged++
		}
		row.Part = c.priced(q)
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
	if unstaged > 0 {
		c.res.Warnings = append(c.res.Warnings, fmt.Sprintf("%s: stage unknown: %d requests with no time", u.session, unstaged))
	}
}

// priced is a request's part; page.go prints a missing date under "unmeasured" (a "" day reads as no limit in pick: the newest tariff).
func (c *capture) priced(q hostadapter.Request) Part {
	if day := dayOf(q.At); validDay(day) {
		return Price(c.rates, priceRequest(q), day)
	}
	return Part{Why: []string{"no date"}}
}

func dayOf(at string) string { return at[:min(10, len(at))] }

// priceRequest hands the price reader the counts the transcript knew; a kind not known stays absent (never 0).
func priceRequest(q hostadapter.Request) Request {
	r := Request{Model: q.Model, Speed: q.Speed, Tokens: Tokens{}}
	for _, k := range kinds {
		if n := q.Tokens[k]; n.OK {
			r.Tokens[k] = n.N
		}
	}
	if n := q.Tokens["cache_write_total"]; n.OK {
		r.CacheWriteTotal = &n.N
	}
	r.ServerTools, r.Incomplete = serverUses(q)
	return r
}

// serverUses is the one read of a request's server-tool uses and its price gaps, for a row's price and the second sum's money
// alike: a count that is not a number is a named gap, never added as 0 (re-review t-10638LOQ N2: a string count gave a known
// price where the known count gave `unmeasured`).
func serverUses(q hostadapter.Request) (uses int64, gaps string) {
	var why []string
	if w := strings.TrimPrefix(q.Incomplete, "incomplete: "); w != "" {
		why = append(why, w)
	}
	why = append(why, q.Gaps...)
	for _, name := range slices.Sorted(maps.Keys(q.Server)) {
		if n := q.Server[name]; n.OK {
			uses += n.N
		} else {
			why = append(why, "server tool uses unknown: "+name)
		}
	}
	return uses, strings.Join(why, ", ")
}

func (c *capture) end(sp *Span) string {
	id := sp.Journal.ID
	if t, ok := c.acc.Ends[id]; ok {
		return "ended " + t.UTC().Format(time.RFC3339)
	}
	until := time.Time{}
	printed := false
	for _, m := range c.acc.Marks {
		if m.Kind == "free_start" && m.Request == id {
			printed = strings.HasPrefix(m.Session, "printed:")
			until = laterOf(until, m.At)
		}
	}
	if printed {
		return "end unknown: no session id"
	}
	for _, r := range sp.Rows {
		if t, ok := lastAt(r.Req); ok { // the last record, not the first: the request's answer runs to it (review t-10736LOQ F4)
			until = laterOf(until, t)
		}
	}
	return "open, until " + until.UTC().Format(time.RFC3339)
}

// lastAt is the time of the request's last record: End where it parses and is later than At, else At (ok false when At has no time).
func lastAt(q hostadapter.Request) (time.Time, bool) {
	at, ok := parse(q.At)
	if end, eok := parse(q.End); ok && eok && end.After(at) {
		return end, true
	}
	return at, ok
}

func laterOf(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// SumTokens adds the known counts of rows by kind; a kind some row does not know is listed in unknown (every kind, the writes
// too), never added as 0.
func SumTokens(rows []Row) (sum map[string]int64, unknown []string) {
	sum = map[string]int64{}
	for _, r := range rows {
		addKinds(sum, &unknown, r.Req)
	}
	return sum, unknown
}

// addKinds is the one adding rule of the counts of a request: a known kind joins sum, an unknown one is named once.
func addKinds(sum map[string]int64, unknown *[]string, q hostadapter.Request) {
	for _, k := range kinds {
		if n := q.Tokens[k]; n.OK {
			sum[k] += n.N
		} else {
			*unknown = addOnce(*unknown, k)
		}
	}
}

func addOnce(list []string, s string) []string {
	if slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

// Rows is every counted row: the requests' and `no ticket`.
func (r Captured) Rows() []Row {
	var all []Row
	for _, sp := range r.Spans {
		all = append(all, sp.Rows...)
	}
	return append(all, r.NoTicket...)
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
func (c *capture) recon(u *unit, stages []journal.Stage, f hostadapter.Found, reads map[string]hostadapter.Read, absent int) {
	v := c.verdict(stages, f, reads, absent)
	c.res.Recon = append(c.res.Recon, Recon{u.session, stages[0].Request, v})
}

// notMeasured is the verdict while the second sum cannot be made, else "". A usage source nobody named is not a source that
// is independent (F4).
func (c *capture) notMeasured(stages []journal.Stage) string {
	switch {
	case c.usage == "transcript":
		return "not independent"
	case strings.HasPrefix(c.usage, "unknown:"):
		return "not measured:" + strings.TrimPrefix(c.usage, "unknown:")
	case c.usage != "" && c.usage != "result":
		return "not measured: usage source " + c.usage
	}
	return noCounts(stages)
}

// noCounts is the verdict of a session with a launch that gave no counts, else "": a sum with a part unknown is no figure
// (AR-27, AR-28). One launch keeps its plain word.
func noCounts(stages []journal.Stage) string {
	for i, st := range stages {
		switch {
		case st.Tokens != nil:
		case len(stages) == 1:
			return "not measured"
		default:
			return fmt.Sprintf("not measured: launch %d of %d gave no counts", i+1, len(stages))
		}
	}
	return ""
}

// tally is the transcript's side of the second sum: the known counts of the whole session and of its children apart, and every
// part not known, named in unknown (a kind some request lacks, lines or files not read, a spawn with no file): a sum with an
// unknown part is no figure to compare (AR-27, AR-28).
type tally struct {
	whole, kids map[string]int64
	unknown     []string
	models      map[string]bool
	days        []string
	incomplete  string
	server      int64
	reqs        []hostadapter.Request // each priced alone: a prompt tier is a request's, never a sum's (review t-10725LOQ F1)
}

func tallyOf(f hostadapter.Found, reads map[string]hostadapter.Read, absent int) tally {
	t := tally{whole: map[string]int64{}, kids: map[string]int64{}, models: map[string]bool{}}
	unread := 0
	for _, p := range slices.Sorted(maps.Keys(reads)) {
		r := reads[p]
		unread += r.Unread
		for _, q := range r.Requests {
			t.add(q, p != f.Main)
		}
	}
	if unread > 0 {
		t.unknown = append(t.unknown, fmt.Sprintf("unread lines: %d", unread))
	}
	if _, ok := reads[f.Main]; !ok {
		t.unknown = append(t.unknown, "main file not read")
	}
	for _, ch := range f.Children {
		if _, ok := reads[ch.Path]; ch.Why != "" {
			t.unknown = addOnce(t.unknown, "child: "+ch.Why)
		} else if !ok {
			t.unknown = addOnce(t.unknown, "child file not read")
		}
	}
	if absent > 0 {
		t.unknown = append(t.unknown, "child: file absent")
	}
	if f.Form.SpawnTools == nil {
		t.unknown = append(t.unknown, noSpawnTools)
	}
	return t
}

// add joins one request to the tally; child is true for a subagent file's request.
func (t *tally) add(q hostadapter.Request, child bool) {
	t.models[q.Model] = true
	t.reqs = append(t.reqs, q)
	t.days = append(t.days, dayOf(q.At))
	uses, gaps := serverUses(q)
	t.server += uses
	t.incomplete = cmp.Or(t.incomplete, gaps)
	addKinds(t.whole, &t.unknown, q)
	if child {
		addKinds(t.kids, new([]string), q)
	}
}

// unknownCompared are the unknown parts that touch the comparison: a kind the launch gave, and every other part.
func unknownCompared(unknown []string, ev map[string]int64) (out []string) {
	for _, u := range unknown {
		if _, given := ev[u]; given || !slices.Contains(kinds, u) {
			out = append(out, u)
		}
	}
	return out
}

func (c *capture) verdict(stages []journal.Stage, f hostadapter.Found, reads map[string]hostadapter.Read, absent int) string {
	if v := c.notMeasured(stages); v != "" {
		return v
	}
	toks := make([]*journal.Tokens, len(stages))
	for i, st := range stages {
		toks[i] = st.Tokens
	}
	ev, lacked, unscoped := journal.SumLaunches(toks)
	if unscoped > 0 { // the profile does not say a resumed launch's usage is its own requests: a sum would be a guess
		return fmt.Sprintf("not measured: usage scope of launch %d of %d unknown", unscoped, len(stages))
	}
	t := tallyOf(f, reads, absent)
	if nm := unknownCompared(t.unknown, ev); len(nm) > 0 {
		return "not measured: " + strings.Join(nm, ", ")
	}
	diff, childGap := kindDiffs(t, ev)
	out := "agree"
	if len(diff) > 0 {
		out = "differs: " + strings.Join(diff, ", ") + "; money " + c.money(t, ev, len(stages))
		if childGap {
			out += "; the gap equals the children's sum"
		}
	}
	if skipped := skippedKinds(lacked, len(stages)); len(skipped) > 0 {
		out += "; not compared: " + strings.Join(skipped, ", ")
	}
	return out
}

// kindDiffs are the kinds whose launch sum differs from the transcript's, and whether every gap equals the children's sum.
func kindDiffs(t tally, ev map[string]int64) (diff []string, childGap bool) {
	childGap = true
	for _, k := range kinds {
		if _, ok := ev[k]; ok && ev[k] != t.whole[k] {
			diff = append(diff, fmt.Sprintf("%s from %d to %d", k, ev[k], t.whole[k]))
			childGap = childGap && t.whole[k]-ev[k] == t.kids[k]
		}
	}
	return diff, childGap
}

// skippedKinds: a kind some launch of a resumed session gave none of is not compared, and says so (one launch: as before).
func skippedKinds(lacked map[string]int, n int) (skipped []string) {
	for _, k := range kinds {
		if i := lacked[k]; i > 0 && n > 1 {
			skipped = append(skipped, fmt.Sprintf("%s (launch %d of %d gave none)", k, i, n))
		}
	}
	return skipped
}

// show is one priced side of the comparison: its single currency and amount, else unmeasured.
func show(parts ...Part) string {
	sum := Sum(parts)
	if len(sum.Why) > 0 || len(sum.Money) != 1 {
		return "unmeasured"
	}
	for cur, m := range sum.Money {
		return cur + " " + Amount(m[0])
	}
	return "unmeasured"
}

// promptTierGuess: a sum of requests, from several launches or from one launch's result line (Lead ruling E2 over E5), whose prompt is over the model's prompt_over.
func (c *capture) promptTierGuess(t tally, ev map[string]int64, launches int, model string) bool {
	if launches > 1 || len(t.reqs) > 1 {
		for _, r := range c.rates {
			if r.Model == model && r.PromptOver > 0 && promptTokens(ev) > r.PromptOver {
				return true
			}
		}
	}
	return false
}

// money prices the launches' summed counts (ev) against the transcript's requests, each priced alone and added. A launch side summed
// of several requests (several launches, or one launch of several) has no per-request prompt: at or under the model's lowest prompt_over it is exact, over it no tier is guessed
// (AR-27). A one-request launch is priced as before.
func (c *capture) money(t tally, ev map[string]int64, launches int) string {
	if len(t.models) == 0 { // a file read with no usage record has no model to price by (re-review t-10638LOQ N3)
		return "unmeasured: no model"
	}
	if len(t.models) > 1 {
		return "not measured: models mixed"
	}
	day := slices.Min(t.days)
	if !validDay(day) {
		return "unmeasured: no date"
	}
	model := slices.Collect(maps.Keys(t.models))[0]
	if c.promptTierGuess(t, ev, launches, model) {
		return "unmeasured: prompt tier of a summed session"
	}
	whole := make([]Part, len(t.reqs))
	for i, q := range t.reqs {
		whole[i] = Price(c.rates, priceRequest(q), day)
	}
	from := Price(c.rates, Request{Model: model, Tokens: Tokens(ev), Incomplete: t.incomplete, ServerTools: t.server}, day)
	return "from " + show(from) + " to " + show(whole...)
}

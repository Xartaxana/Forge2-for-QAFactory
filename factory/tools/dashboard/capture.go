// card: L-430PKP (task t-10619LOQ, node N2 CAPTURE of the dashboard free cut, C4-6)

package dashboard

import (
	"errors"
	"fmt"
	"io/fs"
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
	Agent   string // caller or subagent
	File    string // the transcript file the request was read from: the timeline its active time is measured on
	Stage   string // the stage whose window of the request's own record holds the row's time, else "" (general chat)
	Tail    bool   // REACH-FORWARD: the request ended earlier in this user turn
	Req     hostadapter.Request
	Part    Part
	Prev    string // the time text of the latest record of the same file strictly before this request ("" when none): its active interval starts there
}

// Window is one hand-out of a stage: from its stage_start to the request's next row that ends it (zero To: none, the stage
// still runs or was dropped).
type Window struct {
	Stage    string
	From, To time.Time
}

// Span is one free request: its current ticket, every row labelled to it, the tail after its end apart, and its stage windows.
type Span struct {
	Journal journal.Request
	Rows    []Row
	Windows []Window
	// Record is the rows of the stage record and Torn the 1-based line that stopped its reading (0: none): the Factory tab
	// reads them here, the record is read once.
	Record []map[string]any
	Torn   int
	Failed error // why the record could not be read at all, a missing file too
	// Unreadable is why the stage record was not read: then how many stages there were, and their time, is unknown.
	Unreadable error
	End        string // `ended <at>`, `end unknown: no session id` or `open, until <t>`
	// Started is the time of the request's free_start; JournalEnd says the journal holds its end, at EndAt.
	Started, EndAt time.Time
	JournalEnd     bool
}

// Unmeasured names one session or file the capture could not read, never counted as 0. Agent is the chain kind its rows
// would carry (rows' agent: caller, subagent), set where it is made: the sum by agent it belongs to (re-review t-10678LOQ F1).
// Stage is the one stage it is lost to, "" for any.
// Broken says a file may hold work of the session that was not read: found and not read whole, or not told from another.
type Unmeasured struct {
	Request, Session, Why, Agent, Stage string
	Broken                              bool
}

// Line is the one line of an unmeasured unit, shown in the warnings and in the word of every sum it belongs to.
func (u Unmeasured) Line() string {
	return strings.Join(strings.Fields(u.Request+" "+u.Session), " ") + ": " + u.Why
}

// Captured is one build of the capture.
type Captured struct {
	Spans      []*Span
	NoTicket   []Row
	Unmeasured []Unmeasured
	Warnings   []string
	Journal    []string            // the warnings on the request journal itself: they stand on every page that lists requests
	JournalErr error               // why the request journal was not read at all
	Partial    bool                // some of its lines were not read: requests may be missing
	Started    map[string][]string // session -> the requests it started or went on with: an unmeasured session has no row to say which sums it joins
	Unmatched  []journal.Mark      // path_end events naming no started request
	Waits      []Wait              // the person's gaps, from caller main files only
	Heard      []Heard             // the caller main files read whole by a form that names the person split: a file with no wait says 0 only from these
	Untimed    map[string]int      // file -> records with no usable time (requests, person messages, tool calls); an id-less call counts one
	// NoSubagents: the harness's profile says it starts none (`spawn_tools: []`), so all spend is the caller's
	NoSubagents bool
}

// Wait is one gap that ends at a person's message: from the latest earlier record of the file, labelled by it (Q2 (a)). Request
// "" is `no ticket`. From and To are time texts.
type Wait struct{ Request, Session, File, From, To string }

// Heard is a caller main file whose person messages were all read (no unread line, a form that names the split).
type Heard struct{ Session, File string }

type unit struct {
	session string
	first   time.Time
	marks   []journal.Mark
	printed bool
}

// Capture reads the request journal through journal.Accounting, each session it names through hostadapter and each request's
// own stage record.
func Capture(s local.Store, rates []Rate) Captured {
	var res Captured
	acc, err := journal.Accounting(s)
	if err != nil {
		res.Journal = append(res.Journal, "request journal unreadable: "+err.Error())
		res.JournalErr = err
		return res
	}
	if acc.Absent {
		res.Journal = append(res.Journal, "no request journal")
		return res
	}
	if len(acc.Invalid) > 0 {
		res.Journal = append(res.Journal, fmt.Sprintf("invalid journal lines %v skipped: their figures are unmeasured", acc.Invalid))
		res.Partial = true
	}
	res.Unmatched = acc.Unmatched
	res.Started, res.Untimed = map[string][]string{}, map[string]int{}
	c := &capture{res: &res, acc: acc, rates: rates, spans: map[string]*Span{}, seen: map[string]bool{}, said: map[string]bool{}}
	res.Spans = spansOf(acc)
	for _, sp := range res.Spans {
		c.spans[sp.Journal.ID] = sp
	}
	units := c.units()
	heads := c.callers(s, units)
	for _, u := range units {
		if f, ok := heads[u]; ok {
			c.callerUnit(u, f)
		}
	}
	for _, sp := range res.Spans {
		sp.End = c.end(sp)
		c.stages(s, sp)
	}
	return res
}

// spansOf are the journal's requests in its order with their journal times; no record is read yet.
func spansOf(acc journal.Account) (spans []*Span) {
	started := map[string]time.Time{}
	for _, m := range acc.Marks {
		if m.Kind == "free_start" {
			started[m.Request] = m.At
		}
	}
	for _, r := range acc.Requests {
		end, ok := acc.Ends[r.ID]
		spans = append(spans, &Span{Journal: r, Started: started[r.ID], EndAt: end, JournalEnd: ok})
	}
	return spans
}

type capture struct {
	res   *Captured
	acc   journal.Account
	rates []Rate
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
	sort.SliceStable(order, func(i, j int) bool { return order[i].first.Before(order[j].first) })
	return order
}

// isCaller is true for a unit whose own timeline the journal marks bound: not a printed end (which names no request:
// journal.safeEnd; it is read as `end unknown`, not as a bound).
func isCaller(u *unit) bool { return !u.printed || u.marks[0].Starts() }

// callers finds each caller unit's main file and joins the units that share one: two requests printed by one harness session
// are one timeline, never two (a second unit would read every key of it as copied history, N2 F2).
func (c *capture) callers(s local.Store, units []*unit) map[*unit]hostadapter.Found {
	heads, byMain := map[*unit]hostadapter.Found{}, map[string]*unit{}
	listed := hostadapter.Listing{}
	for _, u := range units {
		if !isCaller(u) {
			continue
		}
		f := hostadapter.Transcripts(s, u.session, listed)
		if f.Why != "" {
			c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Session: u.session, Why: f.Why, Agent: "caller", Broken: f.Met})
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

// started notes a free request begun or gone on with in a session (AR-27, AR-28: an unfound session still belongs to that request's sums).
func (c *capture) started(session string, m journal.Mark) {
	if m.Starts() {
		c.res.Started[session] = addOnce(c.res.Started[session], m.Request)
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
		if ch.Nameless() {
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

// closeAtEnds puts the request's end after each start it falls behind: a unit sees only its own marks, so work after another
// chat's end stayed with the ended request (L-615IMT, review t-10910IMT F1). bounds come in time order and stay so.
func (c *capture) closeAtEnds(bounds []bound) (out []bound) {
	for i, b := range bounds {
		out = append(out, b)
		end, ok := c.acc.Ends[b.request]
		if b.start && ok && !end.Before(b.at) && (i+1 == len(bounds) || end.Before(bounds[i+1].at)) {
			out = append(out, bound{end, b.request, false})
		}
	}
	return out
}

// splitUnit names a row the person split rests on that the profile lacks: the split is not known (N2b 3, F2).
func (c *capture) splitUnit(u *unit, f hostadapter.Found) []string {
	split := f.Form.AbsentPerson()
	for i, r := range split {
		split[i] = hostadapter.Absent(r)
	}
	if len(split) > 0 {
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Session: u.session, Why: "person split: not measured: " + strings.Join(split, ", "), Agent: "caller"})
	}
	return split
}

func (c *capture) callerUnit(u *unit, f hostadapter.Found) {
	reads, absent, bad := c.read(f)
	if why := bad[f.Main]; why != "" { // a caller main: request "" (Started keys it to its requests and `no ticket`)
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Session: u.session, Why: why, Agent: "caller", Broken: true})
	}
	var bounds []bound
	for _, m := range u.marks {
		if m.Starts() || c.spans[m.Request] != nil {
			bounds = append(bounds, bound{m.At, m.Request, m.Starts()})
		}
	}
	sort.SliceStable(bounds, func(i, j int) bool { return bounds[i].at.Before(bounds[j].at) })
	bounds = c.closeAtEnds(bounds)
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
	c.children(u, f, reads, absent, bad, lab)
	if note := f.Form.PriceNote; note != "" && len(main.Requests) > 0 { // what the form does not record and the price assumes
		c.res.Warnings = addOnce(c.res.Warnings, note)
	}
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

// labelled is a label: its request and the REACH-FORWARD tail; untimed is a time that did not parse (the row goes under
// `no ticket`).
type labelled struct {
	request       string
	tail, untimed bool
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
// child cost it cannot read is an Unmeasured row on the request of its spawn's time, "" when that time is not known (N5). A
// child file not read whole is one more such row, `child <file base>: <why>` (its name keeps two children's lines apart), and
// spawns with no time are one warning of the session: their rows go under `no ticket`.
func (c *capture) children(u *unit, f hostadapter.Found, reads map[string]hostadapter.Read, absent []string, bad map[string]string, at func(string) labelled) {
	named := func(l labelled, why string) {
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Request: l.request, Session: u.session, Why: why, Agent: "subagent"})
	}
	if f.Form.SpawnTools == nil {
		named(labelled{}, "child cost: not measured: "+noSpawnTools)
	}
	c.res.NoSubagents = f.Form.SpawnTools != nil && len(f.Form.SpawnTools) == 0
	got := map[string]labelled{}
	spawned := func(id, self string) (labelled, bool) { return spawnLabel(f, reads, got, at, id, self) }
	kids := slices.Clone(f.Children)
	sort.SliceStable(kids, func(i, j int) bool { return kids[i].Depth < kids[j].Depth })
	for _, ch := range kids {
		if ch.Why != "" {
			named(labelled{}, "child: unmeasured: "+ch.Why)
			continue
		}
		if ch.ToolUseID == "" {
			c.byOwnTime(u, ch.Path, reads[ch.Path], bad[ch.Path], at, named)
			continue
		}
		l, found := spawned(ch.ToolUseID, ch.Path)
		if !found {
			named(labelled{}, "child: unmeasured: spawn not found")
			continue
		}
		got[ch.Path] = l
		if why := bad[ch.Path]; why != "" {
			named(l, "child "+filepath.Base(ch.Path)+": "+why)
		}
		c.rows(u, "subagent", ch.Path, reads[ch.Path], func(hostadapter.Request) labelled { return l })
	}
	c.untimedNote(u.session, got)
	for _, id := range absent {
		var l labelled
		if id != "" {
			l, _ = spawned(id, "")
		}
		named(l, "child: unmeasured: file absent")
	}
}

// byOwnTime labels a child found by `root`, which names no spawn call and may be given work again: each row by its own
// time on the main timeline, its not-read word by its first request's ("" with none, so every request carries it).
func (c *capture) byOwnTime(u *unit, file string, r hostadapter.Read, bad string, at func(string) labelled, named func(labelled, string)) {
	if bad != "" {
		var l labelled
		if len(r.Requests) > 0 {
			l = at(r.Requests[0].At)
		}
		named(l, "child "+filepath.Base(file)+": "+bad)
	}
	c.rows(u, "subagent", file, r, func(q hostadapter.Request) labelled { return at(q.At) })
}

// untimedNote says once for the session how many children went under `no ticket` because their spawn call has no time.
func (c *capture) untimedNote(session string, got map[string]labelled) {
	n := 0
	for _, l := range got {
		if l.untimed {
			n++
		}
	}
	if n > 0 {
		c.res.Warnings = append(c.res.Warnings, fmt.Sprintf("%s: subagents with no launch time, counted under no ticket: %d", session, n))
	}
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

// rows labels one file's requests; a key counted before is a copy of history, skipped and named.
func (c *capture) rows(u *unit, agent, file string, r hostadapter.Read, lab func(hostadapter.Request) labelled) {
	copied := 0
	tl, none := records(r)
	c.res.Untimed[file] = none
	for _, q := range r.Requests {
		if q.Key != "" && c.seen[q.Key] {
			copied++
			continue
		}
		c.seen[q.Key] = true
		l := lab(q)
		row := Row{Request: l.request, Session: u.session, Agent: agent, File: file, Tail: l.tail, Req: q}
		if t, ok := parse(q.At); ok {
			row.Prev, _ = tl.before(t)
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

// serverUses is a request's server-tool uses and its price gaps: a count that is not a number is a named gap, never added as 0 (re-review t-10638LOQ N2: a string count gave a known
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
		if m.Starts() && m.Request == id {
			printed = printed || strings.HasPrefix(m.Session, "printed:") // an end from that start names no request: never "open"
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

// stageEnds are the row kinds that end a hand-out.
var stageEnds = []string{"gate", "gate_return", "waiting", "stage_start", "done", "stopped", "dead_end"}

// stages reads the request's own record and gives each of its rows the stage whose window holds the row's time. A record
// that is gone or cannot be read is named on the page, its rows stay general chat: never an error of the page.
func (c *capture) stages(s local.Store, sp *Span) {
	w, launched, err := windows(s, sp)
	lost := func(why, stage string) {
		c.res.Unmeasured = append(c.res.Unmeasured, Unmeasured{Request: sp.Journal.ID, Why: why, Agent: "subagent", Stage: stage})
	}
	if launched {
		lost("launches of version 1.0.0 are not read", "")
	}
	if err != nil {
		sp.Unreadable = err
		c.res.Warnings = append(c.res.Warnings, unreadableLine(sp))
		return
	}
	sp.Windows = w
	for i := range sp.Rows {
		if at, ok := parse(sp.Rows[i].Req.At); ok {
			sp.Rows[i].Stage = stageAt(w, at)
		}
	}
	// Nothing found is not a known 0. A stage worked in two sessions shows what was found: a known limit, a row is labelled by
	// its session's journal marks before any window is asked.
	if slices.ContainsFunc(c.res.Unmeasured, func(u Unmeasured) bool {
		return u.Request == sp.Journal.ID || u.Request == "" && slices.Contains(c.res.Started[u.Session], sp.Journal.ID)
	}) {
		return // named already
	}
	for _, name := range stageNames(sp) {
		if !slices.ContainsFunc(sp.Rows, func(r Row) bool { return r.Stage == name }) {
			lost("no model request found in the hand-outs of "+name, name)
		}
	}
}

// unreadableLine is the warning of a request whose stage record was not read.
func unreadableLine(sp *Span) string {
	return sp.Journal.ID + ": stage record unreadable: " + sp.Unreadable.Error()
}

// readRecord takes the rows of a request's record; what was not read stays on the span.
func (sp *Span) readRecord(s local.Store) {
	sp.Record, sp.Torn, sp.Failed = journal.StageRows(s, sp.Journal.ID)
}

// windows are the hand-outs of a request's record; launched says it is a record of version 1.0.0, which holds launches.
// The span takes the rows read, whatever the windows then say of them.
func windows(s local.Store, sp *Span) (out []Window, launched bool, err error) {
	sp.readRecord(s)
	rs, bad, err := sp.Record, sp.Torn, sp.Failed
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, false, errors.New("free/" + sp.Journal.ID + "/" + journal.RowsFile + " is missing")
	case err != nil:
		return nil, false, errors.New(s.RedactText(local.Cause(err)))
	}
	launched = slices.ContainsFunc(rs, func(r map[string]any) bool { return r["kind"] == "stage_session" })
	if bad > 0 {
		return nil, launched, fmt.Errorf("line %d is not a JSON object", bad)
	}
	running := false   // the last window has no end yet
	var last time.Time // of the window row before
	for _, r := range rs {
		kind, _ := r["kind"].(string)
		if !slices.Contains(stageEnds, kind) {
			continue
		}
		text, _ := r["at"].(string)
		at, ok := parse(text)
		name, _ := r["stage"].(string)
		if !ok || kind == "stage_start" && name == "" {
			return nil, launched, fmt.Errorf("a %s row with no time or no stage", kind)
		}
		if at.Before(last) {
			return nil, launched, errors.New("rows out of time order")
		}
		last = at
		if running {
			out[len(out)-1].To, running = at, false
		}
		if kind == "stage_start" {
			out, running = append(out, Window{Stage: name, From: at}), true
		}
	}
	return out, launched, nil
}

// stageAt is the stage of the window holding t, "" for none: from the hand-out, up to but not at the row that ended it.
func stageAt(ws []Window, t time.Time) string {
	for _, w := range ws {
		if !t.Before(w.From) && (w.To.IsZero() || t.Before(w.To)) {
			return w.Stage
		}
	}
	return ""
}

// SumTokens adds the known counts of rows by kind; a kind some row does not know is listed in unknown (every kind, the writes
// too), never added as 0.
func SumTokens(rows []Row) (sum map[string]int64, unknown []string) {
	sum = map[string]int64{}
	for _, r := range rows {
		for _, k := range kinds {
			if n := r.Req.Tokens[k]; n.OK {
				sum[k] += n.N
			} else {
				unknown = addOnce(unknown, k)
			}
		}
	}
	return sum, unknown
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

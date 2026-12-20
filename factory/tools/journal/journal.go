// card: C4-6

// Package journal records local free requests and their ticket assignments.
package journal

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"factory/tools/local"
)

const journalPath = "requests/journal.jsonl"

// ErrUnwritable means the request journal could not be written.
var ErrUnwritable = errors.New("request journal unwritable")

// Request is a free request's current ticket.
type Request struct{ ID, Ticket, TicketBy string }

// Ticket describes a ticket with a request filed under it.
type Ticket struct{ ID, About, Date string }

type event struct {
	Kind     string    `json:"kind"`
	At       time.Time `json:"at"`
	Session  string    `json:"session"`
	Request  string    `json:"request,omitempty"`
	Ticket   string    `json:"ticket,omitempty"`
	TicketBy string    `json:"ticket_by,omitempty"`
	About    string    `json:"about,omitempty"`
	End      string    `json:"end,omitempty"`
	Story    *string   `json:"story,omitempty"`
	PathFile string    `json:"path_file,omitempty"`
	Stage    string    `json:"stage,omitempty"`
	Cost     string    `json:"cost,omitempty"`
	Duration float64   `json:"duration_s,omitempty"`
	Tokens   *Tokens   `json:"tokens,omitempty"`
}

// Tokens is a launch's counts from its result line; a kind the host did not report is nil (absent), never 0.
type Tokens struct {
	In           *int64 `json:"in,omitempty"`
	Out          *int64 `json:"out,omitempty"`
	CacheRead    *int64 `json:"cache_read,omitempty"`
	CacheWrite   *int64 `json:"cache_write,omitempty"`
	CacheWrite1h *int64 `json:"cache_write_1h,omitempty"`
}

// MaxTokens bounds a stored count (10^12): a larger one is no count, so the line holding it is skipped; host_adapter reads
// its transcript counts by the same bound.
const MaxTokens = 1_000_000_000_000

func (t *Tokens) valid() bool {
	if t == nil {
		return true
	}
	if *t == (Tokens{}) { // `tokens:{}` says nothing; a launch with no counts carries no `tokens` (F6)
		return false
	}
	for _, n := range []*int64{t.In, t.Out, t.CacheRead, t.CacheWrite, t.CacheWrite1h} {
		if n != nil && (*n < 0 || *n > MaxTokens) {
			return false
		}
	}
	return true
}

func randomID(prefix string, events []event) (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	id := prefix + hex.EncodeToString(b[:])
	for _, prior := range events {
		if prior.ID() == id {
			return "", invalid("refused: id already in use, run the command again")
		}
	}
	return id, nil
}

// Any of the five launch fields (g2 finding 3: FACTORY_KIND alone let a launched session file and start).
func launch() bool { return local.LaunchField() != "" }
func session(s local.Store, id string) string {
	if s.Session != "" {
		return s.Session
	}
	return "printed:" + id
}
func now() time.Time { return time.Now().UTC() }

func read(s local.Store) ([]event, error) {
	events, _, err := readReport(s, reportBroken)
	return events, err
}

// readReport is the one reading of the journal: report gets each invalid line's number; absent says the file is not there.
func readReport(s local.Store, report func(int)) (events []event, absent bool, err error) {
	b, err := s.Read(journalPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, true, nil
	}
	if err != nil {
		return nil, false, err
	}
	seen := map[string]bool{}
	return parseLines(b, report, func(e event) bool {
		if !safeEvent(s, e) {
			return false
		}
		if e.Kind == "free_refile" {
			return seen[e.Request]
		}
		if e.Kind == "stage_session" { // many per request, so the one-id-one-event rule does not apply
			return true
		}
		id := e.ID()
		if seen[id] {
			return false
		}
		seen[id] = true
		return true
	}), false, nil
}

func reportBroken(line int) {
	if _, err := fmt.Fprintf(os.Stderr, "request journal: invalid line %d skipped\n", line); err != nil {
		return
	}
}

func parseLines(b []byte, report func(int), valid func(event) bool) []event {
	var result []event
	lines := strings.Split(string(b), "\n")
	for i, line := range lines {
		if i == len(lines)-1 && line == "" {
			continue
		}
		var e event
		if local.DecodeJSON([]byte(line), &e) != nil || !valid(e) {
			report(i + 1)
			continue
		}
		result = append(result, e)
	}
	return result
}

func (e event) ID() string {
	if e.Kind == "path_end" {
		return e.End
	}
	return e.Request
}

func validID(id, prefix string) bool {
	if len(id) != 10 || !strings.HasPrefix(id, prefix) {
		return false
	}
	for _, c := range id[2:] {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func safeText(s local.Store, value string, max int) bool {
	return len(value) <= max && utf8.ValidString(value) && strings.IndexFunc(value, unicode.IsControl) < 0 && s.Check(value) == nil
}

func safeSession(s local.Store, e event) bool {
	if !safeText(s, e.Session, 256) || e.Session == "" || e.Session == "unknown" {
		return false
	}
	return !strings.HasPrefix(e.Session, "printed:") || e.Session == "printed:"+e.ID()
}

func safeEvent(s local.Store, e event) bool {
	if e.At.IsZero() || !safeSession(s, e) {
		return false
	}
	switch e.Kind {
	case "free_start":
		return safeFiling(s, e) && e.About == "" && (e.TicketBy == "named" || e.TicketBy == "assigned")
	case "free_refile":
		return safeFiling(s, e) && e.TicketBy == "" && safeText(s, e.About, 200)
	case "path_end":
		return safeEnd(s, e)
	case "stage_session":
		return safeStageSession(s, e)
	}
	return false
}

func safeStageSession(s local.Store, e event) bool {
	return validID(e.Request, "r-") && e.Stage != "" && safeText(s, e.Stage, 64) && (e.Cost == "" || validCost(e.Cost)) &&
		e.Tokens.valid() && e.Duration >= 0 && !math.IsInf(e.Duration, 0) && !math.IsNaN(e.Duration) &&
		e.Ticket == "" && e.TicketBy == "" && e.About == "" && e.End == "" && e.Story == nil && e.PathFile == ""
}

// validCost reads an OLD line's cost (the field is never written now, W-658LOQ option b): `unknown` or digits with one optional fraction; big.Rat alone would also take "1/2" and "1e3".
func validCost(c string) bool {
	if c == "unknown" {
		return true
	}
	whole, frac, dot := strings.Cut(c, ".")
	digits := func(v string) bool { return v != "" && strings.Trim(v, "0123456789") == "" }
	return len(c) <= 32 && digits(whole) && (!dot || digits(frac))
}

// StageSession records one stage session of a request with its token counts and no money (L-516LOQ, W-658LOQ option b: the record
// files keep tokens, the page prices them); tokens is nil when the launch's result line gave none (a killed launch, a profile with
// no usage row), which Spend reads as unknown, never 0.
func StageSession(s local.Store, request, stage, session string, durationS float64, tokens *Tokens) error {
	return locked(s, func() error {
		return appendEvent(s, event{Kind: "stage_session", At: now(), Session: session, Request: request, Stage: stage, Duration: durationS, Tokens: tokens})
	})
}

// TokenKinds are the kinds Spend sums, in the order a price reads them (dashboard's `kinds`, joined by a test).
var TokenKinds = []string{"in", "out", "cache_read", "cache_write", "cache_write_1h"}

// Used is a request's token sums from its stage_session events. Sum holds a kind only when every session reported it: one part
// unknown makes the sum unknown, never the known part alone. Known counts the sessions with any count; an old line's `cost` is read
// by nobody here.
type Used struct {
	Sessions, Known int
	Sum             map[string]int64
}

// Spend reads the request's stage_session events: per session each kind's largest count (a resumed session's result line is read as
// a running total, as its cost was; `estimate, not verified`, N8), summed over the sessions. A launch whose counts lack a kind (or
// are absent) leaves that kind unknown for its whole session, never the other launch's figure (review t-10670LOQ F1, AR-27/AR-28).
// No sessions at all is unknown.
func Spend(s local.Store, request string) (Used, error) {
	events, err := read(s)
	if err != nil {
		return Used{}, err
	}
	best, lacks := bestCounts(events, request)
	u := Used{Sessions: len(best), Sum: map[string]int64{}}
	for _, m := range best {
		if len(m) > 0 {
			u.Known++
		}
	}
	for _, k := range TokenKinds {
		if total, all := sumKind(best, lacks, k); all {
			u.Sum[k] = total
		}
	}
	return u, nil
}

// bestCounts is Spend's first pass: per session each kind's largest count, and the kinds some launch gave none of.
func bestCounts(events []event, request string) (best map[string]map[string]int64, lacks map[string]map[string]bool) {
	best = map[string]map[string]int64{} // session -> kind -> largest count
	lacks = map[string]map[string]bool{} // session -> kind -> some launch gave none
	for _, e := range events {
		if e.Kind != "stage_session" || e.Request != request {
			continue
		}
		if best[e.Session] == nil {
			best[e.Session], lacks[e.Session] = map[string]int64{}, map[string]bool{}
		}
		got := e.Tokens.byKind()
		for _, k := range TokenKinds {
			if v, ok := got[k]; !ok {
				lacks[e.Session][k] = true
			} else if cur, seen := best[e.Session][k]; !seen || v > cur {
				best[e.Session][k] = v
			}
		}
	}
	return best, lacks
}

// sumKind is one kind's total over the sessions; all is false when any session lacks it (no session at all is unknown).
func sumKind(best map[string]map[string]int64, lacks map[string]map[string]bool, k string) (total int64, all bool) {
	all = len(best) > 0
	for sess, m := range best {
		v, ok := m[k]
		total, all = total+v, all && ok && !lacks[sess][k]
	}
	return total, all
}

// byKind is the counts the host reported, by TokenKinds' names; a nil Tokens and an absent kind give nothing.
func (t *Tokens) byKind() map[string]int64 {
	m := map[string]int64{}
	if t == nil {
		return m
	}
	for k, p := range map[string]*int64{"in": t.In, "out": t.Out, "cache_read": t.CacheRead, "cache_write": t.CacheWrite, "cache_write_1h": t.CacheWrite1h} {
		if p != nil {
			m[k] = *p
		}
	}
	return m
}

// String is the status line's text: `unknown` with no session, `unknown (k of n known)` while a session has no count (a killed
// launch), else each kind's sum or `unknown`.
func (u Used) String() string {
	switch {
	case u.Sessions == 0:
		return "unknown"
	case u.Known < u.Sessions:
		return fmt.Sprintf("unknown (%d of %d known)", u.Known, u.Sessions)
	}
	parts := make([]string, 0, len(TokenKinds))
	for _, k := range TokenKinds {
		if v, ok := u.Sum[k]; ok {
			parts = append(parts, fmt.Sprintf("%s %d", k, v))
		} else {
			parts = append(parts, k+" unknown")
		}
	}
	return strings.Join(parts, ", ")
}

// keepBest is the one max rule: a session's largest known cost (a resumed session reports a running total), nil while none.
func keepBest(best map[string]*big.Rat, e event) {
	if _, ok := best[e.Session]; !ok {
		best[e.Session] = nil
	}
	if r, ok := new(big.Rat).SetString(e.Cost); ok && (best[e.Session] == nil || r.Cmp(best[e.Session]) > 0) {
		best[e.Session] = r
	}
}

func safeFiling(s local.Store, e event) bool {
	return validID(e.Request, "r-") && safeTicket(s, e.Ticket) && e.End == "" && e.Story == nil && e.PathFile == ""
}

// safeEnd: a path_end names its path file, except the answer route's, which has no path line and only closes its open
// request (P-NS2, F6): an empty file is accepted in that form alone, with a real request id.
func safeEnd(s local.Store, e event) bool {
	if !validID(e.End, "e-") || e.Ticket != "" || e.TicketBy != "" || e.About != "" || !safeText(s, e.PathFile, 4096) {
		return false
	}
	if e.PathFile == "" && (!validID(e.Request, "r-") || strings.HasPrefix(e.Session, "printed:")) {
		return false
	}
	if strings.HasPrefix(e.Session, "printed:") {
		return e.Request == "unknown: no session id"
	}
	return validID(e.Request, "r-") || e.Request == "none"
}

func safeTicket(s local.Store, id string) bool { return ValidTicket(id) == nil && s.Check(id) == nil }

func appendEvent(s local.Store, e event) error {
	if strings.HasPrefix(s.Session, "printed:") || !safeEvent(s, e) {
		return invalid("refused: check the session identity and event fields before recording")
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if e.Kind == "path_end" && e.Story == nil {
		b = append(b[:len(b)-1], []byte(",\"story\":null}")...)
	}
	if err = s.Append(journalPath, append(b, '\n')); err != nil {
		return unwritable(err)
	}
	return nil
}

// unwritable keeps the sentinel for errors.Is and names the move (AR-9).
func unwritable(cause error) error {
	return fmt.Errorf("%w: %v; check that requests in the work root is a writable folder, then rerun", ErrUnwritable, cause)
}

func locked(s local.Store, fn func() error) error {
	committed := false
	err := s.Locked("requests/journal", func() error {
		changeErr := fn()
		committed = changeErr == nil
		return changeErr
	})
	if err != nil && committed {
		fmt.Fprintln(os.Stderr, "journal operation completed; could not clean up the lock")
		return nil
	}
	if err == nil || errors.Is(err, local.ErrBusy) {
		return err
	}
	var ce *inputError
	if errors.As(err, &ce) || errors.Is(err, ErrUnwritable) {
		return err
	}
	return unwritable(err)
}

type inputError struct{ message string }

func (e *inputError) Error() string { return e.message }
func invalid(message string) error  { return &inputError{message} }
func check(s local.Store, value string) error {
	if err := s.Check(value); err != nil {
		return invalid("refused: sensitive input; remove the secret and retry")
	}
	return nil
}

// Start records a free request, allocating its ticket under the journal lock.
func Start(s local.Store, named string) (Request, error) {
	var result Request
	if launch() {
		return result, invalid("refused: start outside the launch")
	}
	err := locked(s, func() error {
		events, err := read(s)
		if err != nil {
			return err
		}
		id, err := randomID("r-", events)
		if err != nil {
			return err
		}
		ticket, by := named, "named"
		if ticket == "" {
			ticket, err = nextTicket(s, events)
			by = "assigned"
		} else {
			ticket, err = resolve(s, events, ticket)
		}
		if err != nil {
			return err
		}
		if err = check(s, ticket); err != nil {
			return err
		}
		e := event{Kind: "free_start", At: now(), Session: session(s, id), Request: id, Ticket: ticket, TicketBy: by}
		if err = appendEvent(s, e); err != nil {
			return err
		}
		result = Request{id, ticket, by}
		return nil
	})
	return result, err
}

func current(events []event, id string) (Request, bool) {
	if r := projectRequests(events).requests[id]; r != nil {
		return r.Request, true
	}
	return Request{}, false
}

// PathEnd records a path end and returns its printed id. A launch writes nothing. request is the request the caller
// ends when it holds the id (free save, F4: another request may be open in the same session by then); empty, the
// session's open request is ended (collect's CLI). A printed session ignores the id: its row can only say
// "unknown: no session id" (safeEnd), so a file is still recorded and a closing form writes nothing (F11).
func PathEnd(s local.Store, story, pathFile, request string) (string, error) {
	if launch() {
		return "", nil
	}
	var id string
	err := locked(s, func() error {
		events, err := read(s)
		if err != nil {
			return err
		}
		id, err = randomID("e-", events)
		if err != nil {
			return err
		}
		sess := session(s, id)
		target := request
		if target == "" || strings.HasPrefix(sess, "printed:") {
			target = openRequest(events, sess)
		}
		e := event{Kind: "path_end", At: now(), Session: sess, End: id, Request: target, PathFile: pathFile}
		if pathFile == "" && (!validID(e.Request, "r-") || ended(events, e.Request)) {
			id = "" // the closing form with no file: no request, or it was closed already; never a second row
			return nil
		}
		value, err := pathStory(s, events, story)
		if err != nil {
			return err
		}
		e.Story = value
		return appendEvent(s, e)
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

// Ended tells whether request already has its path_end, so a takeover rerun of free save writes no second path file
// or end (S4). Under a printed session no row names the request, so it reads false there.
func Ended(s local.Store, request string) (bool, error) {
	events, err := read(s)
	return err == nil && ended(events, request), err
}

// EndedWithFile tells whether request's end carries a path file: a saver's own end does, a stop's or closeAnswer's does not
// (R2', t-10561LOQ F1), so a takeover rerun after the saver wrote its line is told from an ending that no saver reached.
func EndedWithFile(s local.Store, request string) (bool, error) {
	events, err := read(s)
	return err == nil && slices.ContainsFunc(events, func(e event) bool {
		return e.Kind == "path_end" && e.Request == request && e.PathFile != ""
	}), err
}

func ended(events []event, request string) bool {
	return slices.ContainsFunc(events, func(e event) bool { return e.Kind == "path_end" && e.Request == request })
}

func pathStory(s local.Store, events []event, story string) (*string, error) {
	if story == "" {
		return nil, nil
	}
	value, err := resolve(s, events, story)
	if err != nil {
		value = "refused: " + err.Error()
	}
	if err = check(s, value); err != nil {
		return nil, err
	}
	return &value, nil
}

func openRequest(events []event, sess string) string {
	if strings.HasPrefix(sess, "printed:") {
		return "unknown: no session id"
	}
	if id := projectRequests(events).open[sess]; id != "" {
		return id
	}
	return "none"
}

// Mark is a free_start or a path_end of the journal, in line order.
type Mark struct {
	Kind, Session, Request, End, PathFile string
	At                                    time.Time
}

// Stage is one stage_session event: its session, stage, end time (`At`), harness cost and the launch's own token counts.
type Stage struct {
	Request, Stage, Session, Cost string
	At                            time.Time
	DurationS                     float64
	Tokens                        *Tokens
}

// Account is the journal read once for the dashboard (L-440AMX): per request its current ticket (last wins, as `current`
// reads it), the start and end marks, the stage sessions with each session's best cost (`keepBest`), the path_ends that
// name no request, and the invalid lines. Only this reader hands the journal to another package.
type Account struct {
	Absent    bool                           // no journal file
	Requests  []Request                      // by first start
	Marks     []Mark                         // free_start and path_end events
	Stages    []Stage                        // stage_session events
	Best      map[string]map[string]*big.Rat // request -> session -> best cost; nil value: no known cost
	Unmatched []Mark                         // path_end naming no started request (`none`, `unknown: no session id`)
	Ends      map[string]time.Time           // request -> the time of its first path_end, as `ended` reads one
	Invalid   []int                          // line numbers skipped
}

// Accounting reads the journal once on its own projection; an invalid line is named by number, never printed.
func Accounting(s local.Store) (Account, error) {
	a := Account{Best: map[string]map[string]*big.Rat{}, Ends: map[string]time.Time{}}
	events, absent, err := readReport(s, func(n int) { a.Invalid = append(a.Invalid, n) })
	if err != nil {
		return Account{}, err
	}
	a.Absent = absent
	h := projectRequests(events)
	for _, e := range events {
		m := Mark{e.Kind, e.Session, e.Request, e.End, e.PathFile, e.At}
		switch e.Kind {
		case "free_start":
			a.Requests = append(a.Requests, h.requests[e.Request].Request)
			a.Marks = append(a.Marks, m)
		case "path_end":
			a.Marks = append(a.Marks, m)
			if h.requests[e.Request] == nil {
				a.Unmatched = append(a.Unmatched, m)
			} else if _, ok := a.Ends[e.Request]; !ok {
				a.Ends[e.Request] = e.At
			}
		case "stage_session":
			a.Stages = append(a.Stages, Stage{e.Request, e.Stage, e.Session, e.Cost, e.At, e.Duration, e.Tokens})
			if a.Best[e.Request] == nil {
				a.Best[e.Request] = map[string]*big.Rat{}
			}
			keepBest(a.Best[e.Request], e)
		}
	}
	return a, nil
}

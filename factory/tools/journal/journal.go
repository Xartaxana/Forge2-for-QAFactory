// card: C4-6

// Package journal records local free requests and their ticket assignments.
package journal

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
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
	Remind   string    `json:"remind,omitempty"` // the person's term of the reminder: days, or `never`
}

// MaxTokens bounds a token count (10^12): a larger one is no count; host_adapter reads its transcript counts by it.
const MaxTokens = 1_000_000_000_000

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
		switch e.Kind {
		case "free_refile", "free_on": // lines about a request already started
			return seen[e.Request]
		case "remind": // no id: every one is read and the last holds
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
		var old struct{ Kind string }
		if json.Unmarshal([]byte(line), &old) == nil && old.Kind == "stage_session" {
			continue // a 1.0.0 record's launch line: nobody reads it now, and it is not an invalid line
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

// ValidRequest says id has the form of a request id the factory writes.
func ValidRequest(id string) bool { return validID(id, "r-") }

func safeText(s local.Store, value string, max int) bool {
	return len(value) <= max && utf8.ValidString(value) && strings.IndexFunc(value, unicode.IsControl) < 0 && s.Check(value) == nil
}

func safeSession(s local.Store, e event) bool {
	if !safeText(s, e.Session, 256) || e.Session == "" || e.Session == "unknown" {
		return false
	}
	return !strings.HasPrefix(e.Session, "printed:") || e.Session == "printed:"+e.ID()
}

// safeHead checks what every kind of line shares; only a `remind` line carries the person's term.
func safeHead(s local.Store, e event) bool {
	return !e.At.IsZero() && safeSession(s, e) && (e.Kind == "remind" || e.Remind == "")
}

func safeEvent(s local.Store, e event) bool {
	if !safeHead(s, e) {
		return false
	}
	switch e.Kind {
	case "remind":
		return safeRemind(e)
	case "free_start":
		return safeFiling(s, e) && e.About == "" && (e.TicketBy == "named" || e.TicketBy == "assigned")
	case "free_refile":
		return safeFiling(s, e) && e.TicketBy == "" && safeText(s, e.About, 200)
	case "free_on":
		return validID(e.Request, "r-") && bare(e)
	case "path_end":
		return safeEnd(s, e)
	}
	return false
}

// The reminder of unfinished requests: the default term and the longest one.
const (
	remindDays    = 7
	maxRemindDays = 3650
)

// termDays reads a term as it is stored: `never` is 0, else a whole number of days in the bounds.
func termDays(term string) (int, bool) {
	if term == "never" {
		return 0, true
	}
	n, err := strconv.Atoi(term)
	return n, err == nil && n >= 1 && n <= maxRemindDays && strconv.Itoa(n) == term
}

func safeRemind(e event) bool {
	_, ok := termDays(e.Remind)
	return ok && e.Request == "" && bare(e)
}

// bare is true for a line with no filing and no end field.
func bare(e event) bool {
	return e.Ticket+e.TicketBy+e.About+e.End+e.PathFile == "" && e.Story == nil
}

// RemindDays is the person's term of the reminder: the last `remind` event's, 0 for never, the default when there is none.
func RemindDays(s local.Store) (int, error) {
	events, err := read(s)
	days := remindDays
	for _, e := range events {
		if e.Kind == "remind" {
			days, _ = termDays(e.Remind)
		}
	}
	return days, err
}

// TokenKinds is the one list of token kinds, in the order a price reads them: dashboard's `kinds` is this slice, host_adapter's kinds extend it.
var TokenKinds = []string{"in", "out", "cache_read", "cache_write", "cache_write_1h"}

// RowsFile is the name of a request's stage record inside free/<id>/, MaxRecord the bound of every record file read.
const (
	RowsFile  = "stages.jsonl"
	MaxRecord = 1 << 20
)

// StageRows is the one reader of a request's stage record, for the free road and the dashboard: err is the bounded read's own;
// bad is the 1-based number of the first line that is not a JSON object (0: none), and then rows are the ones before it.
func StageRows(s local.Store, id string) (rows []map[string]any, bad int, err error) {
	b, err := s.ReadBounded("free/"+id+"/"+RowsFile, MaxRecord)
	if err != nil {
		return nil, 0, err
	}
	for i, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var r map[string]any
		if json.Unmarshal([]byte(line), &r) != nil || r == nil {
			return rows, i + 1, nil
		}
		rows = append(rows, r)
	}
	return rows, 0, nil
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

// GoOn records that this session goes on with request, so the dashboard counts the session's work for it (L-615IMT: a request
// taken up by another chat showed none of that chat's spend). It writes nothing, with no error, for a session with no id, a
// request the journal does not hold or has ended, and a session whose last mark already names the request.
func GoOn(s local.Store, request string) error {
	if s.Session == "" || strings.HasPrefix(s.Session, "printed:") {
		return nil
	}
	return locked(s, func() error {
		events, _, err := readReport(s, func(int) {}) // silent: every `next` comes here
		if err != nil {
			return err
		}
		if _, held := current(events, request); !held || ended(events, request) || lastMarked(events, s.Session) == request {
			return nil
		}
		return appendEvent(s, event{Kind: "free_on", At: now(), Session: s.Session, Request: request})
	})
}

// lastMarked is the request of the session's last start, go-on or end, "" for none.
func lastMarked(events []event, session string) string {
	for _, e := range slices.Backward(events) {
		if e.Session == session && (e.Kind == "path_end" || Mark{Kind: e.Kind}.Starts()) {
			return e.Request
		}
	}
	return ""
}

// PathEnd records a path end and returns its printed id. request is the request the caller
// ends (free save, F4: another request may be open in the same session by then); safeEnd refuses an empty one. A
// printed session ignores the id: its row can only say "unknown: no session id", so a file is still recorded and a
// closing form writes nothing (F11).
func PathEnd(s local.Store, story, pathFile, request string) (string, error) {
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
		if strings.HasPrefix(sess, "printed:") {
			target = "unknown: no session id"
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

// Ended tells whether request already has its path_end, so a rerun of a cut free save writes no second path file
// or end (S4). Under a printed session no row names the request, so it reads false there.
func Ended(s local.Store, request string) (bool, error) {
	events, err := read(s)
	return err == nil && ended(events, request), err
}

// EndedWithFile tells whether request's end carries a path file: a saver's own end does, a stop's or closeAnswer's does not
// (R2', t-10561LOQ F1), so a rerun after the saver wrote its line is told from an ending that no saver reached.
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

// Mark is a free_start, a free_on or a path_end of the journal, in line order.
type Mark struct {
	Kind, Session, Request, End, PathFile string
	At                                    time.Time
}

// Starts says the mark begins the request's work in its session: the one list of those kinds, for GoOn and the dashboard.
func (m Mark) Starts() bool { return m.Kind == "free_start" || m.Kind == "free_on" }

// Account is the journal read once for the dashboard (L-440AMX): per request its current ticket (last wins, as `current`
// reads it), the start and end marks, the path_ends that
// name no request, and the invalid lines. Only this reader hands the journal to another package.
type Account struct {
	Absent    bool                 // no journal file
	Requests  []Request            // by first start
	Marks     []Mark               // free_start, free_on and path_end events
	Unmatched []Mark               // path_end naming no started request (`none`, `unknown: no session id`)
	Ends      map[string]time.Time // request -> the time of its first path_end, as `ended` reads one
	Invalid   []int                // line numbers skipped
}

// Accounting reads the journal once on its own projection; an invalid line is named by number, never printed.
func Accounting(s local.Store) (Account, error) {
	a := Account{Ends: map[string]time.Time{}}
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
		case "free_on":
			a.Marks = append(a.Marks, m)
		case "path_end":
			a.Marks = append(a.Marks, m)
			if h.requests[e.Request] == nil {
				a.Unmatched = append(a.Unmatched, m)
			} else if _, ok := a.Ends[e.Request]; !ok {
				a.Ends[e.Request] = e.At
			}
		}
	}
	return a, nil
}

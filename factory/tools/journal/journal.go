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

// Any of the five launch fields, as context does (g2 finding 3: FACTORY_KIND alone let
// a launched session file and start while context refused it).
func launch() bool { return local.LaunchField() != "" }
func session(s local.Store, id string) string {
	if s.Session != "" {
		return s.Session
	}
	return "printed:" + id
}
func now() time.Time { return time.Now().UTC() }

func read(s local.Store) ([]event, error) {
	b, err := s.Read(journalPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	return parseLines(b, reportBroken, func(e event) bool {
		if !safeEvent(s, e) {
			return false
		}
		if e.Kind == "free_refile" {
			return seen[e.Request]
		}
		id := e.ID()
		if seen[id] {
			return false
		}
		seen[id] = true
		return true
	}), nil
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
	}
	return false
}

func safeFiling(s local.Store, e event) bool {
	return validID(e.Request, "r-") && safeTicket(s, e.Ticket) && e.End == "" && e.Story == nil && e.PathFile == ""
}

func safeEnd(s local.Store, e event) bool {
	if !validID(e.End, "e-") || e.Ticket != "" || e.TicketBy != "" || e.About != "" || e.PathFile == "" || !safeText(s, e.PathFile, 4096) {
		return false
	}
	if strings.HasPrefix(e.Session, "printed:") {
		return e.Request == "unknown: no session id"
	}
	return validID(e.Request, "r-") || e.Request == "none"
}

func safeTicket(s local.Store, id string) bool { return validTicket(id) == nil && s.Check(id) == nil }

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

// ReadRequest reads a request without adding an event.
func ReadRequest(s local.Store, id string) (Request, error) {
	events, err := read(s)
	if err != nil {
		return Request{}, err
	}
	request, ok := current(events, id)
	if !ok {
		return Request{}, invalid("refused: request not found; use the id printed by factory context --free")
	}
	return request, nil
}

func current(events []event, id string) (Request, bool) {
	if r := projectRequests(events).requests[id]; r != nil {
		return r.Request, true
	}
	return Request{}, false
}

// PathEnd records a path end and returns its printed id. A launch writes nothing.
func PathEnd(s local.Store, story, pathFile string) (string, error) {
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
		e := event{Kind: "path_end", At: now(), Session: sess, End: id, Request: openRequest(events, sess), PathFile: pathFile}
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

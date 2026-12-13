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
type Ticket struct{ ID, About string }

type event struct {
	Kind     string  `json:"kind"`
	At       string  `json:"at"`
	Session  string  `json:"session"`
	Request  string  `json:"request,omitempty"`
	Ticket   string  `json:"ticket,omitempty"`
	TicketBy string  `json:"ticket_by,omitempty"`
	About    string  `json:"about,omitempty"`
	End      string  `json:"end,omitempty"`
	Story    *string `json:"story,omitempty"`
	PathFile string  `json:"path_file,omitempty"`
}

func randomID(prefix string) (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(b[:]), nil
}

func launch() bool { _, ok := os.LookupEnv("FACTORY_KIND"); return ok }
func session(s local.Store, id string) string {
	if s.Session != "" {
		return s.Session
	}
	return "printed:" + id
}
func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func read(s local.Store) ([]event, error) {
	b, err := s.Read(journalPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return parseLines(b, reportBroken, func(e event) bool { return safeEvent(s, e) }), nil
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
		if !utf8.ValidString(line) || json.Unmarshal([]byte(line), &e) != nil || !valid(e) {
			report(i + 1)
			continue
		}
		result = append(result, e)
	}
	return result
}

func requestID(id string) bool {
	if len(id) != 10 || !strings.HasPrefix(id, "r-") {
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

func safeEvent(s local.Store, e event) bool {
	if _, err := time.Parse(time.RFC3339Nano, e.At); err != nil {
		return false
	}
	if !safeText(s, e.Session, 256) || e.Session == "" {
		return false
	}
	switch e.Kind {
	case "free_start":
		return safeStart(s, e)
	case "free_refile":
		return requestID(e.Request) && safeTicket(s, e.Ticket) && safeText(s, e.About, 200)
	case "path_end":
		return safeEnd(s, e)
	}
	return false
}

func safeStart(s local.Store, e event) bool {
	return requestID(e.Request) && safeTicket(s, e.Ticket) && (e.TicketBy == "named" || e.TicketBy == "assigned")
}

func safeEnd(s local.Store, e event) bool {
	return (requestID(e.Request) || e.Request == "none" || e.Request == "unknown: no session id") && safeText(s, e.PathFile, 4096)
}

func safeTicket(s local.Store, id string) bool { return validTicket(id) == nil && s.Check(id) == nil }

func appendEvent(s local.Store, e event) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if e.Kind == "path_end" && e.Story == nil {
		b = append(b[:len(b)-1], []byte(",\"story\":null}")...)
	}
	if err = s.Append(journalPath, append(b, '\n')); err != nil {
		return fmt.Errorf("%w: %v", ErrUnwritable, err)
	}
	return nil
}

func locked(s local.Store, fn func() error) error {
	err := s.Locked("requests/journal", fn)
	if err == nil || errors.Is(err, local.ErrBusy) {
		return err
	}
	var ce *inputError
	if errors.As(err, &ce) || errors.Is(err, ErrUnwritable) {
		return err
	}
	return fmt.Errorf("%w: %v", ErrUnwritable, err)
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
	id, err := randomID("r-")
	if err != nil {
		return result, err
	}
	err = locked(s, func() error {
		events, err := read(s)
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
		sess := session(s, id)
		if err = check(s, sess); err != nil {
			return err
		}
		e := event{Kind: "free_start", At: now(), Session: sess, Request: id, Ticket: ticket, TicketBy: by}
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
	var r Request
	found := false
	for _, e := range events {
		if e.Request != id {
			continue
		}
		if e.Kind == "free_start" {
			r = Request{id, e.Ticket, e.TicketBy}
			found = true
		}
		if e.Kind == "free_refile" && found {
			r.Ticket = e.Ticket
		}
	}
	return r, found
}

// PathEnd records a path end and returns its printed id. A launch writes nothing.
func PathEnd(s local.Store, story, pathFile string) (string, error) {
	if launch() {
		return "", nil
	}
	id, err := randomID("e-")
	if err != nil {
		return "", err
	}
	err = locked(s, func() error {
		events, err := read(s)
		if err != nil {
			return err
		}
		sess := session(s, id)
		for _, v := range []string{sess, pathFile} {
			if err = check(s, v); err != nil {
				return err
			}
		}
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
	id := "none"
	for _, e := range events {
		if e.Session != sess {
			continue
		}
		switch e.Kind {
		case "free_start":
			id = e.Request
		case "path_end":
			if e.Request == id {
				id = "none"
			}
		}
	}
	return id
}

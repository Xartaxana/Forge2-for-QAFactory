// card: C4-6

package journal

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"factory/tools/local"
)

func refile(s local.Store, id, to, about string, hasTo, hasAbout bool) (Request, error) {
	var result Request
	if launch() {
		return result, invalid("refused: the session that leads the request files it outside the launch")
	}
	if !hasTo && !hasAbout {
		return result, invalid("refused: name --to <ticket> or --about <words>")
	}
	if hasAbout && (!utf8.ValidString(about) || len(about) > 200 || strings.IndexFunc(about, unicode.IsControl) >= 0) {
		return result, invalid("refused: about needs a few words, at most 200 bytes")
	}
	if err := check(s, about); err != nil {
		return result, err
	}
	err := locked(s, func() error {
		var err error
		result, err = refileLocked(s, id, to, about, hasTo, hasAbout)
		return err
	})
	return result, err
}

func refileLocked(s local.Store, id, to, about string, hasTo, hasAbout bool) (Request, error) {
	events, err := read(s)
	if err != nil {
		return Request{}, err
	}
	r, ok := current(events, id)
	if !ok {
		return r, invalid("refused: request not found; use the id printed by factory context --free; factory journal tickets --ticket <t> lists requests")
	}
	old := r.Ticket
	if hasTo {
		r.Ticket, err = resolve(s, events, to)
		if err != nil {
			return r, err
		}
		if err = check(s, r.Ticket); err != nil {
			return r, err
		}
	}
	if hasTo && !hasAbout && old == r.Ticket {
		return r, nil
	}
	sess := session(s, id)
	if err = check(s, sess); err != nil {
		return r, err
	}
	err = appendEvent(s, event{Kind: "free_refile", At: now(), Session: sess, Request: id, Ticket: r.Ticket, About: about})
	return r, err
}

type ticketState struct {
	ticket, about string
	order         int
}

func projectRequests(events []event) map[string]ticketState {
	requests := map[string]ticketState{}
	for i, e := range events {
		switch e.Kind {
		case "free_start":
			requests[e.Request] = ticketState{ticket: e.Ticket, order: i}
		case "free_refile":
			v, ok := requests[e.Request]
			if !ok {
				continue
			}
			v.ticket = e.Ticket
			if e.About != "" {
				v.about = e.About
			}
			v.order = i
			requests[e.Request] = v
		}
	}
	return requests
}

// OpenTickets returns journal-only tickets that currently hold requests.
func OpenTickets(s local.Store) ([]Ticket, error) {
	events, err := read(s)
	if err != nil {
		return nil, err
	}
	requests := projectRequests(events)
	latest := map[string]ticketState{}
	for _, v := range requests {
		old, ok := latest[v.ticket]
		if !ok || v.order > old.order {
			latest[v.ticket] = v
		}
	}

	names, err := held(s, nil)
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		if _, ok := latest[name]; !ok {
			latest[name] = ticketState{ticket: name, about: "unknown", order: -1}
		}
	}
	var states []ticketState
	for _, v := range latest {
		states = append(states, v)
	}
	sort.Slice(states, func(i, j int) bool {
		if states[i].order == states[j].order {
			return states[i].ticket < states[j].ticket
		}
		return states[i].order > states[j].order
	})
	result := make([]Ticket, 0, len(states))
	for _, v := range states {
		result = append(result, Ticket{v.ticket, v.about})
	}
	return result, nil
}

func options(args []string, allowed map[string]bool) (map[string]string, error) {
	result := map[string]string{}
	for i := 0; i < len(args); i++ {
		key := args[i]
		if !allowed[key] || i+1 >= len(args) {
			return nil, invalid("refused: use the named options with values")
		}
		if _, ok := result[key]; ok {
			return nil, invalid("refused: use each option once")
		}
		i++
		result[key] = args[i]
	}
	return result, nil
}

// Run handles journal tickets and refile.
func Run(s local.Store, args []string, out io.Writer) error {
	if len(args) == 0 {
		return invalid("refused: choose tickets or refile")
	}
	switch args[0] {
	case "refile":
		return runRefile(s, args[1:], out)
	case "tickets":
		return runTickets(s, args[1:], out)
	default:
		return invalid("refused: choose tickets or refile")
	}
}

func runRefile(s local.Store, args []string, out io.Writer) error {
	opts, err := options(args, map[string]bool{"--request": true, "--to": true, "--about": true})
	if err != nil {
		return err
	}
	to, hasTo := opts["--to"]
	about, hasAbout := opts["--about"]
	r, err := refile(s, opts["--request"], to, about, hasTo, hasAbout)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "request %s filed under %s\n", r.ID, r.Ticket)
	return err
}

func runTickets(s local.Store, args []string, out io.Writer) error {
	opts, err := options(args, map[string]bool{"--ticket": true})
	if err != nil {
		return err
	}
	if ticket, ok := opts["--ticket"]; ok {
		return printRequests(s, ticket, out)
	}
	tickets, err := OpenTickets(s)
	if err != nil {
		return err
	}
	for _, t := range tickets {
		about := t.About
		if about == "" {
			about = "no words recorded"
		}
		if _, err = fmt.Fprintf(out, "%s: %s\n", t.ID, about); err != nil {
			return err
		}
	}
	return nil
}

func printRequests(s local.Store, ticket string, out io.Writer) error {
	events, err := read(s)
	if err != nil {
		return err
	}
	ticket, err = resolve(s, events, ticket)
	if err != nil {
		return err
	}
	for _, e := range events {
		if e.Kind != "free_start" {
			continue
		}
		r, ok := current(events, e.Request)
		if !ok || r.Ticket != ticket {
			continue
		}
		status := "ended"
		if strings.HasPrefix(e.Session, "printed:") {
			status = "unknown"
		} else if openRequest(events, e.Session) == e.Request {
			status = "open"
		}
		if _, err = fmt.Fprintf(out, "%s %s %s\n", e.Request, e.At, status); err != nil {
			return err
		}
	}
	return nil
}

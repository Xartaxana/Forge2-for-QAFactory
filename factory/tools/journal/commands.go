// card: C4-6

package journal

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"factory/tools/local"
)

func refile(s local.Store, id, to, about string, hasTo, hasAbout bool) (Request, error) {
	var result Request
	if hasAbout && strings.TrimSpace(about) == "" {
		return result, invalid("refused: --about needs a few words; name them or leave --about out")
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

func (r *Request) move(ticket string) {
	if ticket != r.Ticket {
		r.Ticket, r.TicketBy = ticket, "named"
	}
}

func refileLocked(s local.Store, id, to, about string, hasTo, hasAbout bool) (Request, error) {
	events, err := read(s)
	if err != nil {
		return Request{}, err
	}
	r, ok := current(events, id)
	if !ok {
		return r, invalid("refused: request not found; factory journal tickets lists the tickets, and factory journal tickets --ticket <t> lists their requests")
	}
	old := r.Ticket
	if hasTo {
		target, err := resolve(s, events, to)
		if err != nil {
			return r, err
		}
		if err = check(s, target); err != nil {
			return r, err
		}
		r.move(target)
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

type activity struct {
	at   time.Time
	line int
}

func (a activity) newer(b activity) bool {
	return a.at.After(b.at) || a.at.Equal(b.at) && a.line > b.line
}

type requestState struct {
	Request
	last      activity
	about     string
	aboutLine int
}

type history struct {
	requests map[string]*requestState
	open     map[string]string
}

// Project one snapshot. Filing and session changes follow line order, even
// when a clock moved backwards. Times only rank the resulting tickets.
func projectRequests(events []event) history {
	h := history{requests: map[string]*requestState{}, open: map[string]string{}}
	for i, e := range events {
		v := h.apply(e, i+1)
		if v == nil {
			continue
		}
		stamp := activity{e.At.UTC(), i + 1}
		if stamp.newer(v.last) {
			v.last = stamp
		}
	}
	return h
}

func (h history) apply(e event, line int) *requestState {
	v := h.requests[e.Request]
	switch e.Kind {
	case "free_start":
		v = &requestState{Request: Request{e.Request, e.Ticket, e.TicketBy}}
		h.requests[e.Request] = v
		h.open[e.Session] = e.Request
	case "free_refile":
		if v == nil {
			return nil
		}
		v.move(e.Ticket)
		if e.About != "" {
			v.about, v.aboutLine = e.About, line
		}
	case "path_end":
		// the entry that holds the id closes whatever session writes the end: a retry or a stop runs under another session than the
		// start's, and the listing read such a request `open` for good (R1, Q7); "none" and "unknown: ..." match no entry
		closed := false
		for sess, id := range h.open {
			if id == e.Request {
				delete(h.open, sess)
				closed = true
			}
		}
		if !closed {
			return nil
		}
	}
	return v
}

type ticketState struct {
	Ticket
	last      activity
	aboutLine int
}

func (h history) tickets() map[string]ticketState {
	latest := map[string]ticketState{}
	for _, r := range h.requests {
		v := latest[r.Ticket]
		if r.last.newer(v.last) {
			v.ID, v.Date, v.last = r.Ticket, r.last.at.Format(time.DateOnly), r.last
		}
		if r.aboutLine > v.aboutLine {
			v.About, v.aboutLine = r.about, r.aboutLine
		}
		latest[r.Ticket] = v
	}
	return latest
}

// OpenTickets returns currently filed requests grouped by their last ticket.
// A story can contribute a goal but no date until its journal is available.
func OpenTickets(s local.Store) ([]Ticket, error) {
	events, err := read(s)
	if err != nil {
		return nil, err
	}
	latest := projectRequests(events).tickets()

	names, err := held(s, nil)
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		mergeStory(s, name, latest)
	}
	var states []ticketState
	for _, v := range latest {
		states = append(states, v)
	}
	sort.Slice(states, func(i, j int) bool {
		if states[i].last == states[j].last {
			return states[i].ID < states[j].ID
		}
		return states[i].last.newer(states[j].last)
	})
	result := make([]Ticket, 0, len(states))
	for _, v := range states {
		result = append(result, v.Ticket)
	}
	return result, nil
}

// Requests are the requests filed in the journal with their current tickets, newest activity first: the one request list
// for readers that need every request of the project (free start's guard, N3).
func Requests(s local.Store) ([]Request, error) {
	events, err := read(s)
	if err != nil {
		return nil, err
	}
	var all []*requestState
	for _, v := range projectRequests(events).requests {
		all = append(all, v)
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].last.newer(all[j].last)
	})
	list := make([]Request, len(all))
	for i, v := range all {
		list[i] = v.Request
	}
	return list, nil
}

func mergeStory(s local.Store, name string, latest map[string]ticketState) {
	state, filed := latest[name]
	if !filed {
		state.Ticket = Ticket{ID: name, Date: "unknown", About: "unknown"}
	}
	if s.TicketDetails != nil {
		goal, err := s.TicketDetails(s, name)
		if !filed && err != nil {
			return
		}
		if err == nil && (goal != "" || !filed) {
			state.About = goal
		}
	}
	latest[name] = state
}

// String preserves the whole ticket and date under the 100-byte list cap.
func (t Ticket) String() string {
	about := t.About
	if about == "" {
		about = "no words recorded"
	}
	line := fmt.Sprintf("%s %s: %s", t.ID, t.Date, about)
	if len(line) <= 100 {
		return line
	}
	line = line[:97]
	for !utf8.ValidString(line) {
		line = line[:len(line)-1]
	}
	return line + "..."
}

// Usage is the command's form, read by cmd's table and every shape refusal.
const Usage = "journal tickets [--ticket <t>] | refile --request <id> (--to <ticket> | --about <words>) | remind --days <n or never> --file <file with the person's words>"

// allowed lists each subcommand's options: the one shape table of this tool.
var allowed = map[string][]string{"tickets": {"--ticket"}, "refile": {"--request", "--to", "--about"}, "remind": {"--days", "--file"}}

// parseArgs is the one parser of the arguments, read by CheckArgs and Run. A
// shape error is the call's fault (exit 2); inputError stays for state and data.
func parseArgs(args []string) (sub string, opts map[string]string, err error) {
	if len(args) == 0 || allowed[args[0]] == nil {
		return "", nil, local.Usage("choose tickets, refile or remind", Usage)
	}
	sub, opts = args[0], map[string]string{}
	for i := 1; i < len(args); i += 2 {
		if !slices.Contains(allowed[sub], args[i]) || i+1 >= len(args) {
			return "", nil, local.Usage("use the named options with values", Usage)
		}
		if _, dup := opts[args[i]]; dup {
			return "", nil, local.Usage("use each option once", Usage)
		}
		opts[args[i]] = args[i+1]
	}
	switch sub {
	case "tickets":
		return sub, opts, nil
	case "remind":
		return sub, opts, checkRemind(opts)
	}
	_, hasTo := opts["--to"]
	_, hasAbout := opts["--about"]
	switch {
	case opts["--request"] == "":
		return "", nil, local.Usage("name --request <id>", Usage)
	case !hasTo && !hasAbout:
		return "", nil, local.Usage("name --to <ticket> or --about <words>", Usage)
	}
	return sub, opts, nil
}

func checkRemind(opts map[string]string) error {
	if _, ok := termDays(opts["--days"]); !ok {
		return local.Usage(fmt.Sprintf("--days takes a whole number of days from 1 to %d, or never", maxRemindDays), Usage)
	}
	if opts["--file"] == "" {
		return local.Usage("name --file <file with the person's words>", Usage)
	}
	return nil
}

// runRemind records the person's term. What their words mean as a number is the agent's reading, never the code's: the
// words are kept beside the number.
func runRemind(s local.Store, opts map[string]string, out io.Writer) error {
	words, err := local.ReadText(opts["--file"], maxWords, "words", "keep only the person's words about the reminder")
	if err != nil {
		return invalid("refused: " + err.Error())
	}
	if !utf8.ValidString(words) {
		return invalid("refused: the words file is not UTF-8")
	}
	if err = check(s, words); err != nil {
		return err
	}
	term := opts["--days"]
	err = locked(s, func() error {
		return appendEvent(s, event{Kind: "remind", At: now(), Session: session(s, ""), Remind: term, Words: words})
	})
	if err != nil {
		return err
	}
	said := "off"
	if term != "never" {
		said = "at most once in " + term + " days"
	}
	_, err = fmt.Fprintln(out, "reminders of unfinished requests: "+said)
	return err
}

// CheckArgs refuses a mistyped argument list with no store, stdin or file.
func CheckArgs(args []string) error {
	_, _, err := parseArgs(args)
	return err
}

// Run handles journal tickets, refile and remind.
func Run(s local.Store, args []string, out io.Writer) error {
	sub, opts, err := parseArgs(args)
	if err != nil {
		return err
	}
	switch sub {
	case "refile":
		return runRefile(s, opts, out)
	case "remind":
		return runRemind(s, opts, out)
	}
	return runTickets(s, opts, out)
}

func runRefile(s local.Store, opts map[string]string, out io.Writer) error {
	to, hasTo := opts["--to"]
	about, hasAbout := opts["--about"]
	r, err := refile(s, opts["--request"], to, about, hasTo, hasAbout)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "request %s filed under %s\n", r.ID, r.Ticket)
	return err
}

func runTickets(s local.Store, opts map[string]string, out io.Writer) error {
	if ticket, ok := opts["--ticket"]; ok {
		return printRequests(s, ticket, out)
	}
	tickets, err := OpenTickets(s)
	if err != nil {
		return err
	}
	for _, t := range tickets {
		if _, err = fmt.Fprintln(out, t.String()); err != nil {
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
	h := projectRequests(events)
	for _, e := range events {
		if e.Kind != "free_start" {
			continue
		}
		r := h.requests[e.Request]
		if r.Ticket != ticket {
			continue
		}
		status := "ended"
		if strings.HasPrefix(e.Session, "printed:") {
			status = "unknown"
		} else if h.open[e.Session] == e.Request {
			status = "open"
		}
		line := fmt.Sprintf("%s %s %s", e.Request, e.At.UTC().Format(time.RFC3339Nano), status)
		if r.about != "" {
			line += " " + r.about
		}
		if _, err = fmt.Fprintln(out, line); err != nil {
			return err
		}
	}
	return nil
}

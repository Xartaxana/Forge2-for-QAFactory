// card: L-638IMT (task t-10944IMT)

// The archive of the page (spec 20261224-dashboard-archive): which requests are shown, the person's word on one, and the
// Archive tab. It is about the page only: no request's record is touched.

package dashboard

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"time"

	"factory/tools/journal"
	"factory/tools/local"
)

// The person's two words, as archive.json keeps them by request id, and that file with the name of its lock.
const (
	wordArchive = "archive"
	wordShow    = "show"
	wordsFile   = folder + "/archive.json"
	wordsLock   = folder + "/archive"
)

// How a request stands to the testing of the product; the first three index the Testing view's counts of the others.
const (
	didNotTest = iota
	setProjectUp
	noReadablePlan
	testedProduct
)

// tested is the one rule of "tested the product", with the plan it read.
func (b *builder) tested(id string) (jsonFile, int) {
	plan := b.plan(id)
	_, err := b.s.ReadBounded("free/"+id+"/onboard.json", journal.MaxRecord)
	switch {
	case !errors.Is(err, fs.ErrNotExist):
		return plan, setProjectUp
	case plan.err != nil:
		return plan, noReadablePlan
	case plan.doc["tests_product"] != true:
		return plan, didNotTest
	}
	return plan, testedProduct
}

// closed is the one rule of "closed, and when": the last state row says so; of a record not read whole, whose last row is
// unknown, the journal's end alone. The time is the last row's, else the journal's end; zero when neither is usable.
func closed(sp *Span) (bool, time.Time) {
	done := sp.JournalEnd
	if !unread(sp) {
		word, _ := before(sp.Record, journal.StateKinds...)["kind"].(string)
		done = journal.StateClosed(word)
	}
	if !done {
		return false, time.Time{}
	}
	if n := len(sp.Record); n > 0 {
		text, _ := sp.Record[n-1]["at"].(string)
		if at, ok := parse(text); ok {
			return true, at
		}
	}
	return true, sp.EndAt
}

// dated is a closed request with its time.
type dated struct {
	sp *Span
	at time.Time
}

// latestFirst takes requests in journal order: the latest closed first, of one time the later in the journal, no time last.
func latestFirst(d []dated) {
	slices.Reverse(d)
	slices.SortStableFunc(d, func(x, y dated) int { return y.at.Compare(x.at) })
}

// archived is the one split: the person's word, else open is shown and the latest closed of each group are.
// A request shown by word takes no place; one archived by word keeps its own, so sending it away brings no other back.
func (b *builder) archived(spans []*Span, words map[string]any) map[string]bool {
	out := map[string]bool{}
	var groups [2][]dated // closed: tested the product, and the rest
	for _, sp := range spans {
		word := words[sp.Journal.ID]
		if word == wordArchive {
			out[sp.Journal.ID] = true
		}
		ok, at := closed(sp)
		if !ok || word == wordShow {
			continue
		}
		g := 0
		if _, how := b.tested(sp.Journal.ID); how == testedProduct {
			g = 1
		}
		groups[g] = append(groups[g], dated{sp, at})
	}
	for _, g := range groups {
		latestFirst(g)
		for _, d := range g[min(len(g), int(b.c.Limits["shown_closed"])):] {
			out[d.sp.Journal.ID] = true
		}
	}
	return out
}

// readWords is archive.json; why says it cannot be used, and then there are no words. No file is no word.
func (b *builder) readWords() (words map[string]any, why string) {
	f := b.object(wordsFile)
	switch {
	case errors.Is(f.err, fs.ErrNotExist):
		return map[string]any{}, ""
	case f.err != nil:
		return nil, local.Cause(f.err)
	}
	return f.doc, ""
}

// passedOver names the keys that are no request and the words that are neither of the two.
func passedOver(words map[string]any, spans []*Span) (out []string) {
	for _, id := range slices.Sorted(maps.Keys(words)) {
		known := slices.ContainsFunc(spans, func(sp *Span) bool { return sp.Journal.ID == id })
		if word := words[id]; len(spans) > 0 && !known || word != wordArchive && word != wordShow {
			out = append(out, fmt.Sprintf("%s: %v", id, word))
		}
	}
	return out
}

// cutArchived takes the archived requests out of a copy of the capture before any view is built; the whole one stays in captured.
func (b *builder) cutArchived() {
	words, why := b.readWords()
	if why != "" {
		b.own = append(b.own, b.t.f("archive_damaged", b.s.RedactText(why)))
	}
	if over := passedOver(words, b.captured.Spans); len(over) > 0 {
		b.own = append(b.own, b.s.RedactText(b.t.f("archive_passed_over", strings.Join(over, ", "))))
	}
	b.gone = b.archived(b.captured.Spans, words)
	b.cap, b.since = shownPart(b.captured, b.gone)
}

// shownPart is the capture without the archived requests, and the time from which work under no request is counted (zero:
// all of it). With nothing archived nothing is cut.
func shownPart(all Captured, gone map[string]bool) (out Captured, since time.Time) {
	out = all
	if len(gone) == 0 {
		return out, since
	}
	var unreadables []string
	out.Spans, since, unreadables = shownSpans(all.Spans, gone)
	early := func(text string) bool {
		at, ok := parse(text)
		return ok && !since.IsZero() && at.Before(since)
	}
	out.NoTicket = slices.DeleteFunc(slices.Clone(all.NoTicket), func(r Row) bool { return early(r.Req.At) })
	// a session that started archived requests only, with no counted row of "no ticket" left
	theirs := func(session string) bool {
		ids := all.Started[session]
		return len(ids) > 0 && !slices.ContainsFunc(ids, func(id string) bool { return !gone[id] }) &&
			!slices.ContainsFunc(out.NoTicket, func(r Row) bool { return r.Session == session })
	}
	out.Waits = slices.DeleteFunc(slices.Clone(all.Waits), func(w Wait) bool { return gone[w.Request] || w.Request == "" && early(w.From) })
	out.Heard = slices.DeleteFunc(slices.Clone(all.Heard), func(h Heard) bool { return all.Untimed[h.File] == 0 && theirs(h.Session) })
	out.Unmeasured = slices.DeleteFunc(slices.Clone(all.Unmeasured), func(u Unmeasured) bool {
		return gone[u.Request] || u.Request == "" && !u.Broken && theirs(u.Session)
	})
	out.Warnings = slices.DeleteFunc(slices.Clone(all.Warnings), func(w string) bool { return slices.Contains(unreadables, w) })
	return out, since
}

// shownSpans are the requests not archived, the earliest start among them, and the warning lines of the archived ones' records.
func shownSpans(all []*Span, gone map[string]bool) (shown []*Span, since time.Time, unreadables []string) {
	for _, sp := range all {
		switch {
		case !gone[sp.Journal.ID]:
			if len(shown) == 0 || sp.Started.Before(since) {
				since = sp.Started
			}
			shown = append(shown, sp)
		case sp.Unreadable != nil:
			unreadables = append(unreadables, unreadableLine(sp))
		}
	}
	return shown, since, unreadables
}

// partNote ends the row and the card of a ticket that has requests in the archive too.
func (b *builder) partNote(ticket string) string {
	if slices.ContainsFunc(b.captured.Spans, func(sp *Span) bool { return b.gone[sp.Journal.ID] && sp.Journal.Ticket == ticket }) {
		return " " + b.t.f("part_archived")
	}
	return ""
}

// archiveTab is the names of the archived requests, under one block a month of closing.
type archiveTab struct {
	Empty, How string
	Blocks     []fold
}

func (b *builder) archiveTab() archiveTab {
	a := archiveTab{How: b.t.f("archive_how")}
	var open, done, unknown []dated
	for _, sp := range b.captured.Spans {
		if !b.gone[sp.Journal.ID] {
			continue
		}
		switch ok, at := closed(sp); {
		case !ok:
			open = append(open, dated{sp: sp})
		case at.IsZero():
			unknown = append(unknown, dated{sp: sp})
		default:
			done = append(done, dated{sp, at.UTC()})
		}
	}
	latestFirst(open)
	latestFirst(done)
	latestFirst(unknown)
	if len(open) > 0 {
		a.Blocks = append(a.Blocks, b.block(b.t.f("not_closed", len(open)), open))
	}
	month := func(d dated) string { return d.at.Format("January 2006") }
	for len(done) > 0 {
		n := 1
		for n < len(done) && month(done[n]) == month(done[0]) {
			n++
		}
		a.Blocks = append(a.Blocks, b.block(fmt.Sprintf("%s: %d", month(done[0]), n), done[:n]))
		done = done[n:]
	}
	if len(unknown) > 0 {
		a.Blocks = append(a.Blocks, b.block(b.t.f("date_unknown"), unknown))
	}
	if b.noJournal() {
		a.Empty = strings.Join(b.captured.Journal, " ")
	} else if len(a.Blocks) == 0 {
		a.Empty = b.t.f("archive_empty")
	} else {
		a.Blocks[0].Open = true
	}
	return a
}

// block is one titled part of the list: ticket, short name, id and the day it closed.
func (b *builder) block(name string, d []dated) fold {
	f := fold{Name: name}
	for _, x := range d {
		day := ""
		if !x.at.IsZero() {
			day = x.at.Format("2 Jan")
		}
		r := x.sp.Journal
		f.Rows = append(f.Rows, trow{Cells: []cell{b.say(r.Ticket), cut(b.factoryTab(x.sp).Name), {Show: r.ID, Tone: "whole"}, plain(day)}})
	}
	return f
}

// named are the request ids the arguments stand for: an id is itself, else a ticket stands for every request filed under it.
func named(s local.Store, spans []*Span, args []string) (ids []string, err error) {
	for _, arg := range args {
		ticket, found := "", slices.ContainsFunc(spans, func(sp *Span) bool { return sp.Journal.ID == arg })
		if found {
			ids = addOnce(ids, arg)
			continue
		}
		if ticket, err = journal.ResolveTicket(s, arg); err != nil {
			return nil, local.Usage(fmt.Sprintf("%q: %v", arg, err), Usage)
		}
		for _, sp := range spans {
			if sp.Journal.Ticket == ticket {
				ids, found = addOnce(ids, sp.Journal.ID), true
			}
		}
		if !found {
			return nil, local.Usage(fmt.Sprintf("no request or ticket %q", arg), Usage)
		}
	}
	return ids, nil
}

// keepWords puts the word on each request named; one the rules alone would say the same of gets no entry, so that a
// mistake taken back pins nothing. The caller holds the lock. said names them, and each other request that moved with them.
func (b *builder) keepWords(word string, args []string) (said string, err error) {
	words, why := b.readWords()
	if why != "" {
		return "", fmt.Errorf("dashboard: %s cannot be used (%s) and is not written over; mend or delete it", wordsFile, b.s.RedactText(why))
	}
	acc, err := journal.Accounting(b.s)
	if err != nil {
		return "", fmt.Errorf("dashboard: request journal unreadable: %s", b.s.RedactText(err.Error()))
	}
	spans := spansOf(acc)
	ids, err := named(b.s, spans, args)
	if err != nil {
		return "", err
	}
	for _, sp := range spans {
		sp.readRecord(b.s)
	}
	was := b.archived(spans, words)
	// twice: an entry dropped for one request takes a place, and may push out another one named before it
	for range 2 {
		for _, id := range ids {
			delete(words, id)
			if b.archived(spans, words)[id] != (word == wordArchive) {
				words[id] = word
			}
		}
	}
	data, err := json.MarshalIndent(words, "", "  ")
	if err != nil {
		return "", err
	}
	return b.movedLine(spans, ids, was, b.archived(spans, words)), b.s.Write(wordsFile, append(data, '\n'))
}

// movedLine is the ids named, then the others that are in the archive now and were not; the rules bring none back.
func (b *builder) movedLine(spans []*Span, ids []string, was, is map[string]bool) string {
	line := strings.Join(ids, ", ")
	var others []string
	for _, sp := range spans {
		if id := sp.Journal.ID; is[id] && !was[id] && !slices.Contains(ids, id) {
			others = append(others, id)
		}
	}
	if len(others) > 0 {
		line += "; " + b.t.f("also_archived", strings.Join(others, ", "))
	}
	return line
}

// move is `dashboard archive` and `dashboard show`: the word is kept under the lock, the page built with no lock held.
func move(s local.Store, word string, args []string, now time.Time, out io.Writer) error {
	c, err := loadConfig(s.Package)
	if err != nil {
		return fmt.Errorf("package data dashboard.yaml: %w", err)
	}
	if err = place(s); err != nil {
		return fmt.Errorf("dashboard: nothing is written: %s", s.RedactText(local.Cause(err)))
	}
	b := &builder{s: s, c: c, t: text(c.Labels["en"])}
	var said string
	if err = s.Locked(wordsLock, func() (err error) {
		said, err = b.keepWords(word, args)
		return err
	}); err != nil {
		return err
	}
	unkept, err := placePage(s, now)
	if err != nil {
		return fmt.Errorf("dashboard: the choice is kept; the page is not built: %s", s.RedactText(local.Cause(err)))
	}
	_, err = fmt.Fprintf(out, "dashboard: %s: %s; built %s\n", b.t.f("moved_"+word), said, ShownPlace(s))
	return errors.Join(err, sayUnkept(s, unkept, out))
}

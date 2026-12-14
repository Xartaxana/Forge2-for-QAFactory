// card: C4-6

package dashboard

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/local"
)

type bucket struct {
	requests, counted int
	total             int64
	parts             [5]int64
	splitUnknown, gap bool
	charges           []Quote
	intervals         []span
}

func (b *bucket) missing(reason string) {
	b.gap = true
	b.charges = append(b.charges, Quote{Reason: reason})
}

func (b *bucket) add(u hostadapter.Usage, q Quote, interval span) {
	b.requests++
	if u.Incomplete != "" {
		b.gap = true
	}
	b.charges = append(b.charges, q)
	if !interval.start.IsZero() {
		b.intervals = append(b.intervals, interval)
	}
	lo, hi, why := requestTokens(u.Counts)
	if why != "" {
		b.gap = true
		return
	}
	b.counted++
	if lo != hi {
		b.splitUnknown = true
	}
	for i, n := range lo {
		b.parts[i] += n
		b.total += n
	}
}

type summary struct {
	Label, Detail, Tokens, Time, Price string
	Requests                           int
}

func (b *bucket) summary(name string) summary {
	tokens := "unmeasured"
	if b.counted > 0 {
		tokens = strconv.FormatInt(b.total, 10)
		if b.gap {
			tokens = "known part: " + tokens
		}
	}
	return summary{Label: name, Tokens: tokens, Time: active(b.intervals), Price: SummarizePrice(b.charges), Requests: b.requests}
}

type groups map[string]*bucket

func (g groups) row(label string) *bucket {
	if g[label] == nil {
		g[label] = &bucket{}
	}
	return g[label]
}

func (g groups) table() []summary {
	var rows []summary
	for _, label := range slices.Sorted(maps.Keys(g)) {
		rows = append(rows, g[label].summary(label))
	}
	return rows
}

type ledger struct {
	all                                        bucket
	arms, runs, stages, sessions, models, days groups
	rates                                      []Rate
	sources                                    map[string]bool
}

func (l *ledger) collect(s local.Store, src *source) {
	work := src.run + " / free request"
	if src.arm == "factory" {
		work = src.run + " / " + fallback(src.stage, "stage unmeasured")
	}
	targets := []*bucket{&l.all, l.arms.row(src.arm), l.runs.row(src.run + " / " + src.arm), l.stages.row(work), l.sessions.row(src.id + " / " + src.run)}
	if src.gap != "" {
		for _, row := range targets {
			row.missing(src.gap)
		}
	}
	var last time.Time
	for _, u := range src.usage.Requests {
		p := span{}
		if !last.IsZero() {
			p = span{last, u.At}
			if u.At.Sub(last) > 120*time.Second {
				p.start = u.At.Add(-120 * time.Second)
			}
		}
		last = u.At
		q := Price(l.rates, u.Model, u.Speed, u.Counts, u.Incomplete, u.ServerToolCalls)
		if q.Source != "" {
			l.sources[q.TariffDate+" · "+s.Redact(q.Source)] = true
		}
		q.Reason = s.Redact(strings.TrimPrefix(q.Reason, "incomplete: "))
		for _, row := range targets {
			row.add(u, q, p)
		}
		l.models.row(fallback(s.Redact(u.Model), "unknown")).add(u, q, p)
		l.days.row(u.At.UTC().Format(time.DateOnly)).add(u, q, p)
	}
}

func fallback(value, other string) string {
	if value == "" {
		return other
	}
	return value
}

type section struct {
	Title, Heading string
	Rows           []summary
}

type snapshot struct {
	Ticket, Built, Refresh, Share string
	Totals                        summary
	Arms, Parts                   []summary
	Tables                        []section
	Sources, Warnings             []string
	Partial                       bool
}

func (b *bucket) composition() ([]summary, string) {
	if b.gap || b.counted == 0 {
		return nil, ""
	}
	var rows []summary
	for i, name := range []string{"Input", "Output", "Cache read", "Cache write · 5m", "Cache write · 1h"} {
		amount := strconv.FormatInt(b.parts[i], 10)
		if b.splitUnknown && i >= 3 {
			amount = "split unknown"
		}
		rows = append(rows, summary{Label: name, Tokens: amount})
	}
	if b.total == 0 {
		return rows, ""
	}
	return rows, fmt.Sprintf("%.1f", 100*float64(b.parts[2])/float64(b.total))
}

func build(s local.Store, c *capture, name string) snapshot {
	v := snapshot{Ticket: fallback(c.ticket, "No ticket selected"), Built: time.Now().UTC().Format("02 Jan 2006 · 15:04 UTC"), Warnings: c.warnings(), Refresh: "factory dashboard page"}
	if name != "" {
		v.Refresh += " --input " + name
	}
	rates, err := LoadRates(s.Package)
	if err != nil {
		v.Warnings = append(v.Warnings, "No rate list. Prices are unmeasured; token counts remain available.")
	}
	l := ledger{arms: groups{}, runs: groups{}, stages: groups{}, sessions: groups{}, models: groups{}, days: groups{}, rates: rates, sources: map[string]bool{}}
	runs := map[string]map[string]bool{}
	for _, arm := range armNames {
		runs[arm] = map[string]bool{}
	}
	for _, src := range c.sources {
		runs[src.arm][src.run] = true
		l.collect(s, src)
	}
	for _, arm := range armNames {
		card := l.arms.row(arm).summary(arm)
		card.Detail = fmt.Sprintf("%d runs listed", len(runs[arm]))
		if len(runs[arm]) == 1 {
			card.Detail = "1 run listed"
		}
		if len(runs[arm]) == 0 {
			card.Detail = "No runs listed"
			card.Price = "unmeasured"
		}
		v.Arms = append(v.Arms, card)
	}
	v.Totals = l.all.summary(c.ticket)
	v.Sources = slices.Sorted(maps.Keys(l.sources))
	v.Parts, v.Share = l.all.composition()
	v.Partial = l.all.gap
	v.Tables = []section{
		{"By run", "Run / arm", l.runs.table()},
		{"By request or stage", "Run / declared work", l.stages.table()},
		{"By agent session", "Session / run", l.sessions.table()},
		{"By model", "Model", l.models.table()},
		{"By day", "Date · UTC", l.days.table()},
	}
	return v
}

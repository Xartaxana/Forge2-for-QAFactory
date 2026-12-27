// card: L-379JGZ

// The numbers of each free request for the pack (spec collect-phase4 3): the page's own counting, nothing priced twice.

package dashboard

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"factory/tools/collect"
	"factory/tools/local"
	freerows "factory/tools/rows"
)

// Requests counts every free request in journal order, archived ones too; note is not empty when the person's rate
// correction could not be used. A list that cannot be counted is an error, never an empty one.
func Requests(s local.Store) ([]collect.RequestRow, string, error) {
	loaded, corrected := rateList(s)
	b := &builder{s: s, loaded: loaded}
	b.captured = Capture(s, loaded.Rates)
	if err := b.captured.JournalErr; err != nil {
		return nil, "", err
	}
	if b.captured.Partial && len(b.captured.Spans) == 0 {
		return nil, "", errors.New("journal lines unreadable and no request read")
	}
	b.cap = b.captured
	b.index()
	table, err := freerows.FreeStagesIn(s.Package)
	if err != nil {
		return nil, "", fmt.Errorf("free-stages.yaml: %s", local.Cause(err))
	}
	by := groups(b.members, b.ticketKeys)
	uncorrected, note := !corrected || len(loaded.Notes) > 0, ""
	if uncorrected && loaded.Why == "" { // with no list there is no price the note could speak of
		note = "rate correction unread"
	}
	var out []collect.RequestRow
	for _, sp := range b.cap.Spans {
		out = append(out, b.requestRow(sp, by[sp.Journal.ID], table, uncorrected))
	}
	return out, note, nil
}

// requestRow is one request's numbers: its group g is the By ticket one, so the price is the page's.
func (b *builder) requestRow(sp *Span, g group, table []freerows.FreeStage, uncorrected bool) collect.RequestRow {
	row := collect.RequestRow{Request: sp.Journal.ID, Route: b.route(sp, table), Returns: len(b.found(sp).returns)}
	stages, _ := b.stageRows([]*Span{sp}, nil)
	open := false
	for _, r := range stages {
		name := r.name
		if !slices.ContainsFunc(table, func(s freerows.FreeStage) bool { return s.ID == name }) {
			name = "other"
		}
		open = open || len(r.noEnd) > 0
		row.Stages = append(row.Stages, collect.StageTime{Stage: name, Handed: r.handed, Seconds: int64(r.time.Round(time.Second) / time.Second), Open: len(r.noEnd)})
	}
	money := b.total(g).Money
	for _, c := range slices.Sorted(maps.Keys(money)) {
		row.Price = append(row.Price, collect.Money{Currency: c, From: Amount(money[c][0]), To: Amount(money[c][1])})
	}
	row.Gaps = b.requestGaps(sp, g, uncorrected && len(row.Price) > 0, open)
	return row
}

// requestGaps names what keeps a row from being whole, in the list's order.
func (b *builder) requestGaps(sp *Span, g group, uncorrected, open bool) (out []string) {
	for _, gap := range []struct {
		word string
		held bool
	}{
		{collect.GapNoRates, b.loaded.Why != ""},
		{collect.GapRatesUncorrected, uncorrected},
		{collect.GapUnmeasured, len(g.why) > 0},
		{collect.GapPriceIncomplete, b.loaded.Why == "" && slices.ContainsFunc(g.rows, func(r Row) bool { return len(r.Part.Why) > 0 })},
		{collect.GapRecordUnread, sp.Unreadable != nil || unread(sp)},
		{collect.GapStageOpen, open},
		{collect.GapJournalPartly, b.cap.Partial},
	} {
		if gap.held {
			out = append(out, gap.word)
		}
	}
	return out
}

// route is a flow's own word when the table has it, else other; of a free request the plan's route word when the first stage
// runs on it; with no plan read, an onboarding request has the word of the onboarding stage when there is one.
func (b *builder) route(sp *Span, table []freerows.FreeStage) string {
	if flow := flowOf(sp); flow != "" {
		if slices.Contains(freerows.Flows(table), flow) {
			return flow
		}
		return "other"
	}
	if plan := b.plan(sp.Journal.ID); plan.err == nil {
		word, ok := plan.doc["route"].(string)
		switch {
		case !ok:
			return "unknown"
		case slices.Contains(table[0].RunsOn, word):
			return word
		}
		return "other"
	}
	var words []string
	for _, stage := range table {
		if stage.Onboarding && onboarding(sp) {
			words = append(words, stage.RunsOn...)
		}
	}
	if len(words) == 1 {
		return words[0]
	}
	return "unknown"
}

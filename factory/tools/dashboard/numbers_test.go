// card: L-379JGZ

package dashboard

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/testpkg"
)

// requestJournal is the journal's place under the work root.
var requestJournal = filepath.Join("requests", "journal.jsonl")

// storeWrite and storeRemove change one file of a made store: the package's own under data, else the work root's.
func storeWrite(t *testing.T, name, data string) func(local.Store) {
	return func(s local.Store) {
		p := filepath.Join(s.Package, name)
		if !strings.HasPrefix(name, "data") {
			p = filepath.Join(s.Work, name)
		}
		testpkg.Must(t, os.MkdirAll(filepath.Dir(p), 0o700))
		testWrite(t, p, data)
	}
}

func storeRemove(t *testing.T, name string) func(local.Store) {
	return func(s local.Store) { testpkg.Must(t, os.RemoveAll(filepath.Join(s.Work, name))) }
}

// planFile, writeStages and journalLines write over the one request's plan, its stage record and the journal.
func planFile(t *testing.T, doc string) func(local.Store) {
	return storeWrite(t, "free/r-00000001/plan.json", doc)
}

func writeStages(t *testing.T, rows ...string) func(local.Store) {
	return storeWrite(t, "free/r-00000001/stages.jsonl", strings.Join(rows, "\n")+"\n")
}

func journalLines(t *testing.T, l ...string) func(local.Store) {
	return storeWrite(t, requestJournal, strings.Join(l, "\n")+"\n")
}

// Expected from: spec collect-phase4 edges E3 to E9, E11, E12 (W-850CWD, never a second pricing), counted by hand: each model
// request costs 0.000055 (the `model` fixture at rates 1 to 5), free_plan has two hand-outs of 2s, free_execute one of 2s.
func TestRequestNumbers(t *testing.T) {
	const plan, stages, usd = "work_checked", "[{free_plan 2 4 0} {free_execute 1 2 0}]", "[{USD 0.000165 0.000165}]"
	record := []string{at("10:00:00", "start", ""), at("10:00:01", "stage_start", "free_plan"), at("10:00:03", "gate_return", "free_plan"),
		at("10:00:04", "stage_start", "free_plan"), at("10:00:06", "gate", "free_plan"), at("10:00:07", "stage_start", "free_execute"), at("10:00:09", "gate", "free_execute")}
	calls := []string{human("10:00:00"), model("c1", "10:00:02", ""), model("c2", "10:00:05", ""), model("c3", "10:00:08", "")}
	other := strings.Replace(model("c4", "10:00:08", ""), `"model":"m1"`, `"model":"m2"`, 1)
	list := ""
	for m, currency := range map[string]string{"m1": "USD", "m2": "EUR"} {
		list += `- {"model": "` + m + `", "in": 1, "out": 2, "cache_read": 3, "cache_write": 4, "cache_write_1h": 5, "currency": "` + currency + `", "tariff_date": "2026-12-01"}` + "\n"
	}
	onboard := append([]string{line(map[string]any{"kind": "start", "onboard": true})}, record[1:]...)
	row := func(route, stages string, returns int, price string, gaps ...string) string {
		return fmt.Sprintf("%s %s %d %s %v", route, stages, returns, price, gaps)
	}
	whole := row(plan, stages, 1, usd)
	// Story road, part A sections 2, 9 and 10 (A5): the start row's flow is the route, a check_return is a return, no plan is written.
	table, err := os.ReadFile("../../data/free-stages.yaml")
	testpkg.Must(t, err)
	trip := storeWrite(t, "data/free-stages.yaml", strings.NewReplacer(`"rows": [`, `"flows":["trip"],"rows": [`,
		`"T4"}`, `"T4"},{"id":"go","label":"x","runs_on":["trip"],"exit":"T4","core":[{"moment":"m","pages":["p"]}]}`).Replace(string(table)))
	story := append(append([]string{line(map[string]any{"kind": "start", "flow": "trip"})}, record[1:]...),
		line(map[string]any{"kind": "check_return", "at": stamp("10:00:10"), "stage": "free_execute", "problems": []string{"sent back by the check"}}))
	asStory := []func(local.Store){writeStages(t, story...), storeRemove(t, "free/r-00000001/plan.json")}
	started := start("10:00:00", "C", "r-00000001", "QA-1", "named")
	for name, c := range map[string]struct {
		want  string
		calls []string
		do    []func(local.Store)
	}{
		"whole":                   {want: whole},
		"two currencies":          {want: row(plan, stages, 1, "[{EUR 0.000055 0.000055} {USD 0.000165 0.000165}]"), calls: append(slices.Clone(calls), other)},
		"unpriced part":           {want: row(plan, stages, 1, usd, "price_incomplete"), calls: []string{calls[0], calls[1], calls[2], served("c3", "10:00:08")}},
		"child not found":         {want: row(plan, stages, 1, usd, "unmeasured"), calls: []string{calls[0], model("c1", "10:00:02", "tuA"), calls[2], calls[3]}},
		"no transcript":           {want: row(plan, stages, 1, "[]", "unmeasured"), calls: []string{}},
		"rates absent":            {want: row(plan, stages, 1, "[]", "no_rates"), do: []func(local.Store){func(s local.Store) { testpkg.Must(t, os.Remove(filepath.Join(s.Package, "data", "rates.yaml"))) }}},
		"rates broken":            {want: row(plan, stages, 1, "[]", "no_rates"), do: []func(local.Store){storeWrite(t, "data/rates.yaml", "- {")}},
		"correction broken":       {want: row(plan, stages, 1, usd, "rates_uncorrected") + " noted", do: []func(local.Store){storeWrite(t, "dashboard/rates.yaml", "- {")}},
		"folder a file":           {want: row(plan, stages, 1, usd, "rates_uncorrected") + " noted", do: []func(local.Store){storeWrite(t, "dashboard", "x")}},
		"folder a file, no rates": {want: row(plan, stages, 1, "[]", "no_rates"), do: []func(local.Store){storeWrite(t, "dashboard", "x"), storeWrite(t, "data/rates.yaml", "- {")}},
		// W-850CWD's range: c3 names only its 9 written tokens, 36 at the 5-minute rate 4 and 45 at the hour rate 5.
		"write split unknown": {want: row(plan, stages, 1, "[{USD 0.00016 0.000169}]"), calls: []string{calls[0], calls[1], calls[2], totalOnly("c3", "10:00:08")}},
		"record missing":      {want: row(plan, "[]", 0, usd, "stage_record_unread"), do: []func(local.Store){storeRemove(t, "free/r-00000001/stages.jsonl")}},
		"record torn":         {want: row(plan, "[]", 1, usd, "stage_record_unread"), do: []func(local.Store){writeStages(t, append(slices.Clone(record), "{torn")...)}},
		"record disordered":   {want: row(plan, "[]", 1, usd, "stage_record_unread"), do: []func(local.Store){writeStages(t, append(slices.Clone(record), record[1])...)}},
		"stage open":          {want: row(plan, "[{free_plan 2 4 0} {free_execute 1 0 1}]", 1, usd, "stage_open"), do: []func(local.Store){writeStages(t, record[:6]...)}},
		"three returns":       {want: row(plan, stages, 3, usd), do: []func(local.Store){writeStages(t, append(slices.Clone(record), at("10:00:10", "gate_return", "free_execute"), at("10:00:11", "gate_return", "free_execute"))...)}},
		"stage unknown":       {want: row(plan, "[{free_plan 2 4 0} {other 1 2 0}]", 1, usd), do: []func(local.Store){writeStages(t, append(slices.Clone(record[:5]), at("10:00:07", "stage_start", "acme"), at("10:00:09", "gate", "acme"))...)}},
		"route outside":       {want: row("other", stages, 1, usd), do: []func(local.Store){planFile(t, `{"route":"acme_checkout"}`)}},
		"plan, no route":      {want: row("unknown", stages, 1, usd), do: []func(local.Store){planFile(t, `{}`)}},
		"no plan":             {want: row("unknown", stages, 1, usd), do: []func(local.Store){storeRemove(t, "free/r-00000001/plan.json")}},
		"onboarding plan":     {want: whole, do: []func(local.Store){writeStages(t, onboard...)}},
		"onboarding":          {want: row("onboard", stages, 1, usd), do: []func(local.Store){writeStages(t, onboard...), storeRemove(t, "free/r-00000001/plan.json")}},
		"story":               {want: row("trip", stages, 2, usd), do: append(slices.Clone(asStory), trip)},
		"story, flow unknown": {want: row("other", stages, 2, usd), do: asStory},
		"no journal":          {want: "", do: []func(local.Store){storeRemove(t, requestJournal)}},
		"journal a folder":    {want: "error", do: []func(local.Store){storeRemove(t, requestJournal), storeWrite(t, filepath.Join(requestJournal, "x"), "x")}},
		"one line invalid":    {want: row(plan, stages, 1, usd, "journal_partly_read"), do: []func(local.Store){journalLines(t, started, "junk")}},
		"all lines invalid":   {want: "error journal lines unreadable and no request read", do: []func(local.Store){journalLines(t, "junk")}},
		"no stage table": {want: "error free-stages.yaml", do: []func(local.Store){func(s local.Store) {
			testpkg.Must(t, os.Remove(filepath.Join(s.Package, "data", "free-stages.yaml")))
		}}},
	} {
		if c.calls == nil {
			c.calls = calls
		}
		files := map[string][]string{"C.jsonl": c.calls}
		if len(c.calls) == 0 {
			files = nil
		}
		s := inProject(t, world(t, []string{started, end("10:00:30", "C", "r-00000001", "e-00000001")}, files))
		s.Package = t.TempDir()
		testpkg.Must(t, os.CopyFS(filepath.Join(s.Package, "data"), os.DirFS("../../data")))
		for _, do := range append([]func(local.Store){storeWrite(t, "data/rates.yaml", list), planFile(t, `{"route":"work_checked"}`), writeStages(t, record...)}, c.do...) {
			do(s)
		}
		rows, note, err := Requests(s)
		got := ""
		for _, r := range rows {
			got += row(r.Route, fmt.Sprint(r.Stages), r.Returns, fmt.Sprint(r.Price), r.Gaps...)
		}
		if note != "" {
			got += " noted"
		}
		if err != nil {
			got = "error " + err.Error()
		}
		if strings.HasPrefix(c.want, "error") && strings.HasPrefix(got, c.want) {
			continue
		}
		if got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
		if name == "whole" && !strings.Contains(section(t, rawPage(t, s), "by_ticket"), `title="$0.000165"`) {
			t.Error("the page does not show the pack's sum")
		}
		if name == "story" {
			html := rawPage(t, s)
			if !strings.Contains(section(t, html, "testing"), "QA-1 \u00b7 not recorded</label>") || !strings.Contains(section(t, html, "factory"), "sent back by the check") {
				t.Error("a story is not on the Testing page, or its return is not on the Factory page")
			}
		}
	}
}

// card: L-440AMX (task t-10957IMT; spec 20261224-dashboard-trends)

package dashboard

import (
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"factory/tools/local"
	"factory/tools/testpkg"
)

// on is a record of the fixtures' day moved to another day.
func on(day, rec string) string { return strings.ReplaceAll(rec, "2026-12-19", day) }

// priceRows is a rate row a model, `model currency rate 1h-rate`, per million tokens of every kind.
func priceRows(t *testing.T, s local.Store, models ...string) {
	t.Helper()
	var out strings.Builder
	for _, m := range models {
		f := strings.Fields(m)
		out.WriteString(`- {"model": "` + f[0] + `", "in": ` + f[2] + `, "out": ` + f[2] + `, "cache_read": ` + f[2] + `, "cache_write": ` + f[2] +
			`, "cache_write_1h": ` + f[3] + `, "currency": "` + f[1] + `", "tariff_date": "2025-01-01", "source": "s", "basis": "project"}` + "\n")
	}
	testpkg.Must(t, os.MkdirAll(filepath.Join(s.Work, folder), 0o700))
	testWrite(t, filepath.Join(s.Work, folder, "rates.yaml"), out.String())
}

const older, newer = "2026-11-24", "2026-12-08" // weeks of 23 Nov and 7 Dec; 30 Nov between them is empty

// madeWorld is two tested requests, one a week; a model request of 15 tokens costs $1.50. The first has a subagent.
func madeWorld(t *testing.T) local.Store {
	t.Helper()
	s := inProject(t, world(t, []string{on(older, start("10:00:00", "A", rid(1), "QA-1", "named")), on(older, end("10:00:30", "A", rid(1), "e-00000001")),
		on(newer, start("10:00:00", "B", rid(2), "QA-2", "named")), on(newer, end("10:00:30", "B", rid(2), "e-00000002"))},
		map[string][]string{"A.jsonl": {on(older, human("09:59:59")), on(older, model("a1", "10:00:02", "tu1")), on(older, model("a2", "10:00:05", ""))},
			"A/subagents/agent-a.jsonl": {on(older, model("s1", "10:00:03", ""))}, "A/subagents/agent-a.meta.json": {`{"toolUseId":"tu1","spawnDepth":1}`},
			"B.jsonl": {on(newer, human("09:59:59")), on(newer, model("b1", "10:00:02", ""))}}))
	priceRows(t, s, "m1 USD 100000 100000")
	stageRecord(t, s, rid(1), on(older, at("10:00:10", "gate_return", "do")), on(older, `{"at":"2026-12-19T10:00:11Z","kind":"gate","stage":"do","problems":["g"]}`), on(older, at("10:00:20", "done", "")))
	stageRecord(t, s, rid(2), on(newer, `{"at":"2026-12-19T10:00:11Z","kind":"gate","stage":"do","problems":[]}`), on(newer, at("10:00:20", "done", "")))
	for i, files := range [][2]string{
		{`[{"file":"out/1.md","severity":"` + gravestWord(t) + `"},{"file":"out/2.md","severity":"urgent"}]`, `{"ran":10,"first":10,"first_passed":8}`},
		{`[{"file":"out/1.md","severity":"low"},{"file":"out/3.md","severity":"medium"}]`, `{"ran":4,"first":4,"first_passed":4}`}} {
		put(t, s, rid(i+1), "plan.json", `{"tests_product":true}`)
		put(t, s, rid(i+1), "save.json", `{"defects":`+files[0]+`}`)
		put(t, s, rid(i+1), "runs.jsonl", files[1]+"\n")
	}
	return s
}

// gravestWord is the first word of the shipped severity scale.
func gravestWord(t *testing.T) string {
	t.Helper()
	return testpkg.Ok(loadConfig("../.."))(t).Scales["severity"].Words[0]
}

func put(t *testing.T, s local.Store, id, name, data string) {
	t.Helper()
	testWrite(t, filepath.Join(s.Work, "free", id, name), data)
}

// chart is the card of a label on a page: its large figure, the words under it and the hover of each week that holds a
// value or says something more than `no data`.
func chart(t *testing.T, html, label string) (figure string, under string, weeks []string) {
	t.Helper()
	m := regexp.MustCompile(`(?s)<p class="tk">` + regexp.QuoteMeta(label) + `</p><p class="tbig"(?: title="[^"]*")?>([^<]*)</p>(.*?)</svg>`).FindStringSubmatch(html)
	if m == nil {
		t.Fatalf("no card %q", label)
	}
	var subs []string
	for _, p := range regexp.MustCompile(`<p class="tsm">([^<]*)</p>`).FindAllStringSubmatch(m[2], -1) {
		subs = append(subs, p[1])
	}
	for _, x := range regexp.MustCompile(`<title>([^<]*)</title>`).FindAllStringSubmatch(m[2], -1) {
		if !regexp.MustCompile(`^week of \d+ \w+: no data(; so far)?$`).MatchString(x[1]) {
			weeks = append(weeks, strings.ReplaceAll(x[1], "week of ", ""))
		}
	}
	return m[1], strings.Join(subs, " / "), weeks
}

func wantChart(t *testing.T, html, label, figure, under string, weeks ...string) {
	t.Helper()
	f, u, w := chart(t, html, label)
	if f != figure || u != under || !slices.Equal(w, weeks) {
		t.Errorf("%s: %q / %q\n%q\nwant %q / %q\n%q", label, f, u, w, figure, under, weeks)
	}
}

// Expected from spec section 1, the table, hand counts of madeWorld: the bug of out/1.md found again stays in its first
// week, the files are gone and count; 3 rows of $1.50 then 1, the caller's 2 of 3; one return of 2 hand-ins and one gap,
// then none of 1; the sums are those of By day. Each of the six cards stands where section 1 puts it.
func TestTrendsCards(t *testing.T) {
	s := madeWorld(t)
	html := rawPage(t, s)
	testing1, factory := section(t, html, "testing"), section(t, html, "factory")
	cost := section(t, html, "trends")
	wantChart(t, testing1, "Bugs found per week", "1", "week of 7 Dec; the week before: no data / requests counted: 1",
		"23 Nov: 2; "+gravestWord(t)+" 1; other 1", "7 Dec: 1; medium 1")
	wantChart(t, testing1, "First-attempt pass rate", "100 %", "week of 7 Dec; the week before: no data", "23 Nov: 80 %; 8 of 10 tests", "7 Dec: 100 %; 4 of 4 tests")
	wantChart(t, cost, "Spend per week", "$1.50", "week of 7 Dec; the week before: no data", "23 Nov: $4.50", "7 Dec: $1.50")
	wantChart(t, cost, "Orchestrator", "100 %, $1.50", "week of 7 Dec; the week before: no data", "23 Nov: 66.67 %, $3.00", "7 Dec: 100 %, $1.50")
	wantChart(t, factory, "Hand-ins returned for rework", "0 %", "week of 7 Dec; the week before: no data", "23 Nov: 50 %; 1 of 2 hand-ins", "7 Dec: 0 %; 0 of 1 hand-ins")
	wantChart(t, factory, "Let through with something missing", "0", "week of 7 Dec; the week before: no data / requests counted: 1", "23 Nov: 1", "7 Dec: 0")
	for _, day := range []string{"<td>2026-11-24</td><td>3</td>", "<td>$4.50</td>", "<td>2026-12-08</td><td>1</td>", "<td>$1.50</td>"} {
		if !strings.Contains(section(t, buildPage(t, s), "by_day"), day) {
			t.Errorf("By day lacks %q", day)
		}
	}
	all := strings.SplitN(factory, `<input type="radio"`, 3)[1]
	if i, j := strings.Index(all, `<figure class="trends">`), strings.Index(all, "Why work was returned"); i < strings.Index(all, `<div class="cards">`) || j < i {
		t.Error("the Factory trends do not stand between the cards and the tables")
	}
	if strings.Count(html, `<figure class="trends">`) != 3 || strings.Count(html, "<g class=\"now\">") != 6 || strings.Contains(section(t, html, "archive"), "trends") {
		t.Errorf("three blocks with a pale current week each, none in the Archive")
	}
	// the Factory cards are the sums of the weeks above: 1 of 2 and 0 of 1 hand-ins, 1 and 0 let through
	cards := section(t, buildPage(t, s), "factory")
	for _, want := range []string{"of 3 hand-ins, for 0 reasons", `<p class="k">Let through with something missing</p><p class="v">1</p>`} {
		if !strings.Contains(cards, want) {
			t.Errorf("the Factory cards lack %q", want)
		}
	}
	// section 2: a request in the archive, or shown again, changes no value
	for _, word := range []string{"archive", "show"} {
		testpkg.Must(t, Run(s, []string{word, rid(1)}, io.Discard))
		moved := rawPage(t, s)
		for _, id := range []string{"testing", "trends", "factory"} {
			of := regexp.MustCompile(`(?s)<figure class="trends">.*?</figure>`)
			if a, b := of.FindString(section(t, html, id)), of.FindString(section(t, moved, id)); a != b {
				t.Errorf("%s: %s changed a trend", id, word)
			}
		}
	}
}

// Expected from section 2, Old weeks of Cost stay, and the Edges: a finished whole week is kept when the page is placed; a
// lost session shows the kept one, a lost subagent file never makes the orchestrator 100 %, a corrected rate reaches a
// kept week, a damaged file is named and left, a week with fewer requests never replaces a kept one.
func TestTrendsKeptWeeks(t *testing.T) {
	s := madeWorld(t)
	file := filepath.Join(s.Work, folder, "weeks.json")
	sessions := sessionsDir()
	testpkg.Must(t, Run(s, []string{"page", "--end"}, io.Discard)) // the other writer of the page
	kept := string(testpkg.Ok(os.ReadFile(file))(t))
	if !strings.Contains(kept, `"2026-11-23"`) || !strings.Contains(kept, `"2026-12-07"`) || !strings.Contains(kept, `"2026-12-14"`) { // the last one known empty
		t.Fatalf("the finished weeks: %s", kept)
	}
	rawPage(t, s) // counted again on the fixtures' day
	child := filepath.Join(sessions, "A", "subagents", "agent-a.jsonl")
	lines := testpkg.Ok(os.ReadFile(child))(t)
	testpkg.Must(t, os.Remove(child))
	testpkg.Must(t, os.Rename(file, file+".away"))
	lost := rawPage(t, s)
	if got := string(testpkg.Ok(os.ReadFile(file))(t)); strings.Contains(got, `"2026-11-23"`) {
		t.Errorf("a week missing a child file is kept as whole: %s", got)
	}
	if _, counted, err := Build(s, time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)); err != nil || slices.Contains(slices.Collect(maps.Keys(counted)), "2026-12-07") {
		t.Errorf("the current week is kept: %v %v", counted, err)
	}
	_, _, weeks := chart(t, section(t, lost, "trends"), "Orchestrator")
	if len(weeks) != 2 || !strings.HasPrefix(weeks[0], "23 Nov: no data; over 0 of 1 requests; incomplete: r-00000001 A: child: unmeasured") {
		t.Errorf("a lost subagent file: %q", weeks)
	}
	_, _, weeks = chart(t, section(t, lost, "trends"), "Spend per week")
	if len(weeks) != 2 || !strings.HasPrefix(weeks[0], "23 Nov: $3.00; incomplete: ") || !strings.Contains(lost, `class="dash"`) {
		t.Errorf("an incomplete week: %q", weeks)
	}
	testpkg.Must(t, os.Rename(file+".away", file))
	html := rawPage(t, s) // the weeks.json of the lost page is replaced by the full one
	_, _, weeks = chart(t, section(t, html, "trends"), "Spend per week")
	if !slices.Equal(weeks, []string{"23 Nov: $4.50; kept from 2026-12-19", "7 Dec: $1.50"}) {
		t.Errorf("a lost child, kept: %q", weeks)
	}
	testWrite(t, child, string(lines))
	testpkg.Must(t, os.Remove(filepath.Join(sessions, "B.jsonl")))
	wantChart(t, section(t, rawPage(t, s), "trends"), "Spend per week", "$1.50", "week of 7 Dec; the week before: no data", "23 Nov: $4.50", "7 Dec: $1.50; kept from 2026-12-19")
	testpkg.Must(t, os.Rename(file, file+".away"))
	gone := section(t, rawPage(t, s), "trends")
	_, _, weeks = chart(t, gone, "Spend per week")
	_, _, led := chart(t, gone, "Orchestrator")
	if len(weeks) != 2 || !strings.HasPrefix(weeks[1], "7 Dec: no data; incomplete: B: ") || !strings.HasPrefix(led[1], "7 Dec: no data; over 0 of 1 requests; incomplete: B: ") {
		t.Errorf("a lost session with no kept week: %q %q", weeks, led)
	}
	testpkg.Must(t, os.Rename(file+".away", file))
	priceRows(t, s, "m1 USD 200000 200000")
	wantChart(t, section(t, rawPage(t, s), "trends"), "Spend per week", "$1.50", "week of 7 Dec; the week before: no data", "23 Nov: $9.00", "7 Dec: $1.50; kept from 2026-12-19")
	testWrite(t, file, `{"2026-12-07":{"money":{"USD":["x","1"]}}}`)
	damaged := rawPage(t, s)
	if got := string(testpkg.Ok(os.ReadFile(file))(t)); !strings.Contains(section(t, damaged, "warnings"), "weeks.json cannot be used") || !strings.Contains(got, `"x"`) {
		t.Errorf("a damaged weeks.json: %s", got)
	}
	testpkg.Must(t, keepWeeks(s, map[string]costWeek{"2026-12-07": {Requests: 9}}))
	testWrite(t, file, `{"2026-12-07":{"model_requests":9}}`)
	testpkg.Must(t, keepWeeks(s, map[string]costWeek{"2026-12-07": {Requests: 8}, "2026-11-30": {Requests: 1}}))
	if got := string(testpkg.Ok(os.ReadFile(file))(t)); !strings.Contains(got, `"model_requests": 9`) || !strings.Contains(got, `"2026-11-30"`) {
		t.Errorf("two builds at once: %s", got)
	}
}

// Expected from section 2, the kept week at equal counts, and section 1: rid(1) goes on to 15 Dec, so rid(2) ends first and is
// the first finder of out/1.md; with rid(1)'s session lost, the week of 7 Dec holds as many model requests, marked, so the
// kept one is shown at its own rate; with none kept, m counts the lost request in each week of its life.
func TestTrendsLostSession(t *testing.T) {
	s := madeWorld(t)
	stageRecord(t, s, rid(1), on("2026-12-15", at("10:00:20", "done", "")))
	file := filepath.Join(s.Work, folder, "weeks.json")
	wantChart(t, section(t, rawPage(t, s), "testing"), "Bugs found per week", "2", "week of 7 Dec; the week before: no data / requests counted: 1",
		"7 Dec: 2; medium 1; low 1", "14 Dec: 1; other 1; so far")
	testpkg.Must(t, os.Remove(filepath.Join(sessionsDir(), "A.jsonl")))
	priceRows(t, s, "m1 USD 200000 200000")
	_, _, weeks := chart(t, section(t, rawPage(t, s), "trends"), "Spend per week")
	if !slices.Contains(weeks, "7 Dec: $1.50; kept from 2026-12-19") || !slices.Contains(weeks, "30 Nov: no data; kept from 2026-12-19") {
		t.Errorf("equal counts, the counted week marked: %q", weeks)
	}
	testpkg.Must(t, os.Remove(file))
	_, _, weeks = chart(t, section(t, rawPage(t, s), "trends"), "Orchestrator")
	if len(weeks) != 4 || !strings.HasPrefix(weeks[0], "23 Nov: no data; over 0 of 1 requests; incomplete: ") ||
		!strings.HasPrefix(weeks[2], "7 Dec: 100 %, $3.00; over 1 of 2 requests; incomplete: ") {
		t.Errorf("m with a lost session over weeks: %q", weeks)
	}
}

// Expected from section 2: a week with no row is a known empty one only when nothing of it can be missing. World: the journal
// cannot be read; a lost session of a request that starts after the build's day, so its line has no week.
func TestTrendsUnknownEmpty(t *testing.T) {
	for name, lose := range map[string]func(s local.Store){
		"no journal": func(s local.Store) { testWrite(t, filepath.Join(s.Work, "requests", "journal.jsonl"), "{{{\n") },
		"no week": func(s local.Store) {
			f := testpkg.Ok(os.OpenFile(filepath.Join(s.Work, "requests", "journal.jsonl"), os.O_APPEND|os.O_WRONLY, 0))(t)
			_, err := f.WriteString(on("2027-01-05", start("10:00:00", "C", rid(3), "QA-3", "named")) + "\n")
			testpkg.Must(t, errors.Join(err, f.Close()))
		},
	} {
		s := madeWorld(t)
		lose(s)
		_, weeks, err := Build(s, built)
		testpkg.Must(t, err)
		if _, there := weeks["2026-11-30"]; there {
			t.Errorf("%s: an unknown week is kept as empty", name)
		}
	}
}

// Expected from section 2: weeks.json is written after the page; its fault costs no page and is said in words of its own,
// by `page` and `show` on their output and by the end build on the next page; a page that cannot be written is still "not built".
func TestTrendsUnkept(t *testing.T) {
	s := madeWorld(t)
	old := writeWeeks
	t.Cleanup(func() { writeWeeks = old })
	writeWeeks = func(local.Store, map[string]costWeek) error { return errors.New("held") }
	var out strings.Builder
	testpkg.Must(t, page(s, built, &out))
	if !strings.Contains(out.String(), "dashboard: built ") || !strings.Contains(out.String(), "weeks.json was not written: held") {
		t.Errorf("page: %q", out.String())
	}
	testpkg.Must(t, pageEnd(s, built, io.Discard))
	testpkg.Must(t, pageEnd(s, built, io.Discard)) // the page of an end build shows what the one before left
	if got := section(t, string(testpkg.Ok(os.ReadFile(filepath.Join(s.Work, folder, "index.html")))(t)), "warnings"); !strings.Contains(got, "weeks.json was not written: held") {
		t.Errorf("the second end build: %s", got)
	}
	if got := section(t, rawPage(t, s), "warnings"); !strings.Contains(got, "an earlier end build placed its page; weeks.json was not written: held") || strings.Contains(got, "failed") {
		t.Errorf("the end build: %s", got)
	}
	out.Reset()
	testpkg.Must(t, Run(s, []string{"show", rid(1)}, &out)) // the third caller of the one place
	if !strings.Contains(out.String(), "weeks.json was not written: held") {
		t.Errorf("show: %q", out.String())
	}
	writeWeeks = old
	testpkg.Must(t, pageEnd(s, built, io.Discard))
	if line := buildError(s); line != "" {
		t.Errorf("the weeks are written, the line stays: %q", line)
	}
	testpkg.Must(t, os.Remove(filepath.Join(s.Work, folder, "weeks.json")))
	index := filepath.Join(s.Work, folder, "index.html")
	testpkg.Must(t, os.Remove(index))
	testpkg.Must(t, os.Mkdir(index, 0o700))
	err := page(s, built, io.Discard)
	if _, miss := os.Stat(filepath.Join(s.Work, folder, "weeks.json")); err == nil || !strings.Contains(err.Error(), "not built") || !errors.Is(miss, os.ErrNotExist) {
		t.Errorf("no page: %v, weeks.json %v", err, miss)
	}
}

// Expected from section 3: a filled point for a whole week, a hollow one for the current or an incomplete one, a dashed piece
// when either end is hollow, no piece over a week with no value, a dashed frame with no known part, a known 0 on the base,
// no area; the bugs stay bars, never joined.
func TestTrendsDrawing(t *testing.T) {
	row := func(day, key, m string) string {
		return on(day, strings.Replace(model(key, "10:00:01", ""), `"model":"m1"`, `"model":"`+m+`"`, 1))
	}
	s := inProject(t, world(t, []string{on("2026-10-26", start("10:00:00", "A", rid(1), "QA-1", "named"))}, map[string][]string{"A.jsonl": {
		row("2026-10-27", "frame", "m3"), row("2026-11-03", "zero", "m0"), row("2026-11-10", "a", "m1"), row("2026-11-24", "b", "m1"),
		row("2026-12-01", "c", "m1"), row("2026-12-08", "d", "m1"), row("2026-12-01", "e", "m3"), row("2026-12-15", "f", "m1")}}))
	priceRows(t, s, "m0 USD 0 0", "m1 USD 100000 100000")
	card := func(html, label string) string {
		return regexp.MustCompile(`(?s)<p class="tk">` + label + `</p>.*?</svg>`).FindString(html)
	}
	spend := card(section(t, rawPage(t, s), "trends"), "Spend per week")
	for mark, n := range map[string]int{`class="ln a0"`: 1, `class="ln a0 dashed"`: 3, `class="pt a0"`: 4, `class="pt a0 hollow"`: 2,
		`cy="112"`: 1, `class="dash"`: 1, `class="b `: 0, `<poly`: 0, `<path`: 0} {
		if got := strings.Count(spend, mark); got != n {
			t.Errorf("%s: %d, want %d", mark, got, n)
		}
	}
	s = madeWorld(t) // two weeks of no bugs side by side
	stageRecord(t, s, rid(1), on("2026-12-01", at("10:00:20", "done", "")))
	put(t, s, rid(1), "save.json", `{"defects":[]}`)
	put(t, s, rid(2), "save.json", `{"defects":[]}`)
	bugs := card(section(t, rawPage(t, s), "testing"), "Bugs found per week")
	if len(regexp.MustCompile(`class="pt s4" cx="[^"]*" cy="112"`).FindAllString(bugs, -1)) != 2 || strings.Contains(bugs, `class="ln`) {
		t.Errorf("bugs: bars, a known 0 a point: %s", bugs)
	}
}

// Expected from the Edges: no request; a time after now counts in no week and is one warning; the turn of the year is one
// week; a week of 12 before the current one is off the page; a range is drawn by its upper end; two currencies give no
// share; a week with no priced row is empty and marked; a part a thousand times smaller is still drawn.
func TestTrendsEdges(t *testing.T) {
	none := inProject(t, world(t, nil, nil))
	if err := os.Remove(filepath.Join(none.Work, "requests", "journal.jsonl")); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	empty := rawPage(t, none)
	for label, id := range map[string]string{"Spend per week": "trends", "Orchestrator": "trends", "Bugs found per week": "testing", "Hand-ins returned for rework": "factory"} {
		if f, _, weeks := chart(t, section(t, empty, id), label); f != "no data yet" || weeks != nil {
			t.Errorf("no request, %s: %q %q", label, f, weeks)
		}
	}
	other := func(rec, name string) string { return strings.Replace(rec, `"model":"m1"`, `"model":"`+name+`"`, 1) }
	s := inProject(t, world(t, []string{on("2026-09-21", start("10:00:00", "A", rid(1), "QA-1", "named"))}, map[string][]string{"A.jsonl": {
		on("2026-09-22", model("out", "10:00:01", "")),
		on("2026-09-29", model("first", "10:00:01", "")),
		on("2026-12-30", totalOnly("range", "10:00:01")), on("2027-01-02", model("same", "10:00:01", "")),
		on("2026-11-24", model("usd", "10:00:01", "")), on("2026-11-24", other(model("eur", "10:00:02", ""), "m2")),
		on("2026-12-08", other(model("none", "10:00:01", ""), "m3")),
		on("2026-12-15", other(model("small", "10:00:01", ""), "m4")),
		on("2027-02-01", model("late", "10:00:01", "")), on("2025-11-25", model("year", "10:00:01", ""))}})) // a year before
	priceRows(t, s, "m1 USD 100000 200000", "m2 EUR 100000 100000", "m4 USD 100 100")
	out, _, err := Build(s, time.Date(2027, 1, 9, 12, 0, 0, 0, time.UTC))
	testpkg.Must(t, err)
	html := string(out)
	cost := section(t, html, "trends")
	_, _, weeks := chart(t, cost, "Spend per week") // EUR, then USD
	if len(weeks) < 2 || !slices.ContainsFunc(weeks, func(w string) bool { return strings.HasPrefix(w, "23 Nov: €") || strings.HasPrefix(w, "23 Nov: EUR") }) {
		t.Errorf("the euro card: %q", weeks)
	}
	usd := cost[strings.LastIndex(cost, `<p class="tk">Spend per week</p>`):]
	_, _, weeks = chart(t, usd, "Spend per week")
	all := strings.Join(weeks, "|")
	for _, want := range []string{"28 Dec: $3.50 to $4.40", "14 Dec: <$0.01", "7 Dec: no data; incomplete: "} {
		if !strings.Contains(strings.ReplaceAll(all, "&lt;", "<"), want) {
			t.Errorf("the dollar card lacks %q: %q", want, weeks)
		}
	}
	if strings.Contains(all, "Sep") {
		t.Errorf("a week before the twelve shown: %q", weeks)
	}
	_, _, share := chart(t, cost, "Orchestrator")
	if !slices.ContainsFunc(share, func(w string) bool { return w == "23 Nov: no data; two currencies: no share" }) {
		t.Errorf("two currencies: %q", share)
	}
	if !regexp.MustCompile(`class="pt a0[^"]*" cx="[^"]*" cy="111\.9`).MatchString(usd) {
		t.Error("a week far smaller than the largest is not drawn")
	}
	if !strings.Contains(section(t, html, "warnings"), "Trends: 1 times after now or missing count in no week.") {
		t.Error("the time after now is not named")
	}
}

// Expected from section 2, Incomplete, and section 1, Orchestrator: a record not read whole marks its weeks on the
// Factory cards, a launches file that cannot be read marks the pass rate, no record of launches marks nothing; a line of
// no request is said under the Cost cards; a harness that starts no subagents says so.
func TestTrendsMarks(t *testing.T) {
	s := madeWorld(t)
	stageRecord(t, s, rid(1), on(older, at("10:00:20", "done", "")), "{")
	testpkg.Must(t, os.Remove(filepath.Join(s.Work, "free", rid(1), "runs.jsonl")))
	testpkg.Must(t, os.Remove(filepath.Join(s.Work, "free", rid(2), "runs.jsonl")))
	testpkg.Must(t, os.Mkdir(filepath.Join(s.Work, "free", rid(2), "runs.jsonl"), 0o700))
	html := rawPage(t, s)
	_, _, weeks := chart(t, section(t, html, "factory"), "Let through with something missing")
	if len(weeks) != 2 || !strings.HasPrefix(weeks[0], "23 Nov: no data; incomplete: r-00000001: not read whole") {
		t.Errorf("a torn record: %q", weeks)
	}
	_, _, weeks = chart(t, section(t, html, "testing"), "First-attempt pass rate")
	if len(weeks) != 2 || weeks[0] != "23 Nov: no data; 0 of 1 requests recorded launches" ||
		!strings.HasPrefix(weeks[1], "7 Dec: no data; 0 of 1 requests recorded launches; incomplete: r-00000002: cannot be read") {
		t.Errorf("launches: %q", weeks)
	}
	s = madeWorld(t)
	s.Package = noSubagents(t)
	_, _, weeks = chart(t, section(t, rawPage(t, s), "trends"), "Orchestrator")
	if len(weeks) != 2 || strings.Contains(weeks[0], "subagents") || !strings.HasSuffix(weeks[1], "this harness starts no subagents: all of it is the orchestrator&#39;s") {
		t.Errorf("no subagents: %q", weeks)
	}
	s = inProject(t, world(t, []string{start("10:00:00", "A", rid(1), "QA-1", "named"), end("10:00:30", "Z", rid(1), "e-00000001")}, nil))
	if got := section(t, rawPage(t, s), "trends"); !strings.Contains(got, "Unmeasured, in no week: Z: session not found") {
		t.Errorf("a line of no request: %s", got)
	}
}

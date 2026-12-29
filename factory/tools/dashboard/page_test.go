// card: L-430PKP (task t-10656LOQ, node N4 PAGE; tests of the page, its place and its language line)

package dashboard

import (
	"errors"
	"io"
	"io/fs"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/local"
	"factory/tools/testpkg"
)

var built = time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)

// rich is a model request of model m calling tool: the two spellings a page must show as text.
func rich(key, hms, m, tool string) string {
	return strings.Replace(model(key, hms, "tu"+key), `"model":"m1"`, `"model":`+line(m), 1) + "\n" +
		strings.Replace(strings.Replace(model(key+"x", hms, "tu"+key), `"model":"m1"`, `"model":`+line(m), 1), `"name":"Task"`, `"name":`+line(tool), 1)
}

// pageWorld is a work root with one finished request (a tool named as a script tag, a model id with a quote) and a project
// correction row pricing m1, so the page holds a currency sign.
func pageWorld(t *testing.T, extra ...string) local.Store {
	t.Helper()
	j := append([]string{start("10:00:01", "C", "r-00000001", "QA-1", "named")}, extra...)
	j = append(j, end("10:00:30", "C", "r-00000001", "e-00000001"))
	return inProject(t, world(t, j, map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", ""),
		strings.Replace(model("c2", "10:00:05", ""), `"name":"Task"`, `"name":"x"`, 1), rich("c3", "10:00:09", `m"1`, "<script>x</script>"), model("c4", "10:20:00", "")}}))
}

// inProject moves a world's work root to `.light-factory` of a fresh project folder (the knowledge reader holds the work root to
// the project's own).
func inProject(t *testing.T, s local.Store) local.Store {
	t.Helper()
	s.Project = t.TempDir()
	work := filepath.Join(s.Project, ".light-factory")
	if err := os.Rename(s.Work, work); err != nil {
		t.Fatal(err)
	}
	s.Work = work
	if err := os.Mkdir(filepath.Join(s.Project, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	return s
}

func buildPage(t *testing.T, s local.Store) string {
	t.Helper()
	return titled.ReplaceAllString(rawPage(t, s), "")
}

// rawPage keeps the hover titles; buildPage drops them so the other tests spell a bare <td>.
func rawPage(t *testing.T, s local.Store) string {
	t.Helper()
	var out strings.Builder
	if err := page(s, built, &out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(s.Work, folder, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), ` class="money"`, "") // the amber price cell is TestPageStages'; the hover title is TestPageFigures'
}

var titled = regexp.MustCompile(` title="[^"]*"`)

// sessionsDir is where world puts the transcripts; noSubagents is a package whose host profile starts none.
func sessionsDir() string { return filepath.Join(os.Getenv("HOME"), ".claude", "projects", "p") }

func noSubagents(t *testing.T) string {
	return testpkg.Profile(t, "claude-code", func(m map[string]any) {
		m["transcript"].(map[string]any)["form"].(map[string]any)["spawn_tools"] = []any{}
	})
}

// section is one view's html.
func section(t *testing.T, html, id string) string {
	t.Helper()
	m := regexp.MustCompile(`(?s)<section id="` + id + `">.*?</section>`).FindString(html)
	if m == "" {
		t.Fatalf("view %s absent", id)
	}
	return m
}

// Expected from: draft-b N4 test 1: every view of the shipped rows with its own figure, hand counts of the fixture (5 requests
// of 1 in, 2 out, 3 cache_read, 4 + 5 writes: in 5, out 10, cache_read 15, cache_write 20, cache_write_1h 25; 3 priced at
// 0.000055 = $0.000165, the 2 of model m"1 have no rate; the file's gaps, each from the latest earlier record (R6): the person
// message at :00 starts c1's 2 s, then 3 + 4 + the 1191 s one capped at active_gap_s 120 = 129 s = 2m9s; hot share 15 of 65 = 23.1%); tool and model text escaped, no foreign src or href, no wait guessed from idle time (F4);
// a figure beside a unit names the unit's line (re-review t-10678LOQ F3), the absent child's under QA-1 and D's under caller.
func TestPageViews(t *testing.T) {
	s := pageWorld(t, start("10:00:40", "D", "r-00000002", "QA-2", "named")) // D: a session with no transcript (F1)
	if err := os.MkdirAll(filepath.Join(s.Work, folder), 0o700); err != nil {
		t.Fatal(err)
	}
	testWrite(t, filepath.Join(s.Work, folder, "rates.yaml"), `- {"model": "m1", "in": 1, "out": 2, "cache_read": 3, "cache_write": 4, "cache_write_1h": 5, "currency": "USD", "tariff_date": "2026-12-01", "source": "s", "basis": "project"}`+"\n")
	html := buildPage(t, s)
	c, err := loadConfig("../..")
	if err != nil || len(c.Rows) != 10 {
		t.Fatalf("shipped rows: %d %v", len(c.Rows), err)
	}
	figures := map[string][]string{
		"trends":            {"By week, the last 12 weeks, over the whole project, the archive included.", `<p class="tk">Spend per week</p>`},
		"summary":           {"<td>Model requests</td><td>5 (unknown: ", "<td>2m9s (unknown: ", "in 5, out 10", "unknown: D: session not found", "&lt;$0.01 (incomplete:", "2026-12-01 (reference list price", "not compared", "<td>Waiting</td><td>0s (unknown: D: session not found)</td>"},
		"by_request":        {`<label for="by_request-2">QA-1 · r-00000001</label>`, "<td>general chat</td>", "r-00000001 C: child: unmeasured: file absent"},
		"by_ticket":         {"<td>QA-1</td><td></td><td>5 (unknown: r-00000001 C: child: unmeasured: file absent)</td><td>2m9s (unknown: r-00000001 C: child: unmeasured: file absent)</td>", `colspan="7">tail after end: 1 model requests`, "<td>QA-2</td><td></td><td>unknown</td><td>unknown</td><td>unknown: D: session not found</td><td>unmeasured: D: session not found</td><td>❌</td>", "r-00000001 C: child: unmeasured: file absent"},
		"by_model":          {"<td>m1</td><td>3</td>", "m&#34;1</td><td>2</td>", "&lt;$0.01"},
		"by_day":            {"<td>2026-12-19</td><td>5</td><td>2m9s</td>"},
		"token_composition": {"<td>out</td><td>10</td>", "<td>cache_write_1h</td><td>25</td>", "unknown: D: session not found"},
		"top_tools":         {"<td>Task</td><td>1</td>", "&lt;script&gt;x&lt;/script&gt;</td><td>1</td>"},
		"human_wait":        {"<td>QA-1</td><td>0</td><td>0s</td><td>✅</td>", "<td>QA-2</td><td>unknown: D: session not found</td><td>unknown: D: session not found</td><td>❌</td>", "Idle time between model requests is not shown as waiting"},
		"warnings":          {"D: session not found"},
	}
	for _, r := range c.Rows {
		sec := section(t, html, r.ID)
		for _, want := range figures[r.ID] {
			if !strings.Contains(sec, want) {
				t.Errorf("view %s lacks %q", r.ID, want)
			}
		}
		if len(figures[r.ID]) == 0 {
			t.Errorf("view %s has no figure in this test", r.ID)
		}
	}
	for _, bad := range []string{"<script>", `m"1`, "$0.0000<"} {
		if strings.Contains(html, bad) {
			t.Errorf("page holds %q", bad)
		}
	}
	if strings.Contains(html, "agree") && !strings.Contains(html, "not compared") || !strings.Contains(html, "m&#34;1") {
		t.Error("a sum with an unknown part said agree, or a model id was not escaped to text")
	}
	if regexp.MustCompile(`(src|href)="[^#]`).MatchString(html) || regexp.MustCompile(`https?:`).MatchString(html) {
		t.Error("a src or href leaves the page")
	}
	if raw := regexp.MustCompile(`>(col|title|sum|tbl)_`).FindString(html); raw != "" {
		t.Errorf("a label shows as its key: %s", raw)
	}
}

// overlap is a caller C whose c1 spawns a present child file; the child's requests (03 s, 07 s) overlap the caller's (02, 06, 10 s).
var overlap = map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", "tuA"), model("c2", "10:00:06", ""), model("c3", "10:00:10", "")},
	"C/subagents/agent-a.jsonl": {model("a1", "10:00:03", ""), model("a2", "10:00:07", "")}, "C/subagents/agent-a.meta.json": {`{"toolUseId":"tuA","spawnDepth":1}`}}

// pricedWorld is a work root with request r-00000001 (QA-1) of caller C, the files given and a project row pricing m1 at 0.01
// per million each kind: every part measured unless the files or the extra journal lines leave one out.
func pricedWorld(t *testing.T, files map[string][]string, extra ...string) local.Store {
	t.Helper()
	return ratedWorld(t, append([]string{start("10:00:01", "C", "r-00000001", "QA-1", "named"), end("10:00:30", "C", "r-00000001", "e-00000001")}, extra...), files)
}

// ratedWorld is a work root of the journal and files given, with the project row pricing m1 at 0.01 per million each kind.
func ratedWorld(t *testing.T, journal []string, files map[string][]string) local.Store {
	t.Helper()
	s := inProject(t, world(t, journal, files))
	if err := os.MkdirAll(filepath.Join(s.Work, folder), 0o700); err != nil {
		t.Fatal(err)
	}
	testWrite(t, filepath.Join(s.Work, folder, "rates.yaml"), `- {"model": "m1", "in": 0.01, "out": 0.01, "cache_read": 0.01, "cache_write": 0.01, "cache_write_1h": 0.01, "currency": "USD", "tariff_date": "2026-12-01", "source": "s", "basis": "project"}`+"\n")
	return s
}

// Expected from: the money battery (a known value of any magnitude) and the hot-cache share, on a world with every part measured:
// a rate of 0.01 per million prices 5 requests of 15 tokens at 5 x 15 x 0.01 / 10^6 = 0.00000075, a known sum that never reads
// $0.0000 (F7); the share is cache_read 3 of in 1 + cache_read 3 + writes 9 = 13, 23.1% (F5, F6: 15 of 65 = 23.08 rounds half up by `tenths`).
func TestPageKnownSmallSum(t *testing.T) {
	html := buildPage(t, pricedWorld(t, overlap))
	if !strings.Contains(html, "<td>&lt;$0.01</td>") || !strings.Contains(section(t, html, "token_composition"), "23.1%") || !strings.Contains(html, "<td>agree</td>") {
		t.Error("a complete world: the small sum, the hot share or the agree verdict is wrong")
	}
}

// Expected from: re-review t-10678LOQ F1-F4 and the Lead's rulings on them, over its witness worlds A-E. A row whose group holds
// a unit carries the unit's line, a cell `unknown` (a group of units alone, ruling L-532LOQ 3), its view's note (composition,
// top tools: ruling L-532LOQ 2) or, the summary's agreement row, `not compared`; every other row carries none of them. Which rows hold the unit is traced by hand from P18 (a)
// "sum by agent", each main chain and each child file, and AR-27/28 (an unread part marks every sum it belongs to):
// every sum of the page, the unit's ticket and request, its agent (the chain kind its rows would carry), and the
// unknown row of the views it has no key in. E has no unit: no row is marked.
func TestEveryViewMarksUnfound(t *testing.T) {
	c, err := loadConfig("../..")
	if err != nil {
		t.Fatal(err)
	}
	caller := []string{start("10:00:01", "C", "r-00000001", "QA-1", "named"), end("10:00:30", "C", "r-00000001", "e-00000001")}
	absent := maps.Clone(overlap) // c2 spawns tuB, whose child file is absent
	absent["C.jsonl"] = []string{human("10:00:00"), model("c1", "10:00:02", "tuA"), model("c2", "10:00:06", "tuB"), model("c3", "10:00:10", "")}
	sums := map[string][]string{"summary": {"^(Model requests|Active time|Tokens|List price|Requests and no ticket|By agent|By session|The three groupings) "},
		"by_model": {"^unknown "}, "by_day": {"^unknown "}, "token_composition": {"."}, "top_tools": {"^unknown "}, "warnings": {"."}}
	cardRe := regexp.MustCompile(`(?s)<div class="card a\d( long)?"><p class="k">([^<]*)</p>(.*?)</div>`)
	for _, w := range []struct {
		name, marker string
		journal      []string
		files        map[string][]string
		rows         map[string][]string
	}{
		{"A absent child", "r-00000001 C: child: unmeasured: file absent", caller, absent,
			map[string][]string{"by_ticket": {"^QA-1 ", "^r-00000001 "}, "by_request": {"^general chat ", "^Sum ", "^The rows add up "}}},
		{"D units only", "D: session not found", []string{start("10:00:01", "D", "r-00000002", "QA-2", "named")}, map[string][]string{"x.jsonl": {human("10:00:00")}},
			map[string][]string{"by_ticket": {"^QA-2 ", "^r-00000002 ", "^no ticket "}, "by_request": {"^general chat ", "^Sum ", "^The rows add up "},
				"summary": {"^Tariff date ", "^Waiting "}, "human_wait": {"^QA-2 ", "^r-00000002 ", "^no ticket "}}},
		{"E no unit", "", caller, map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", ""), model("c2", "10:00:05", "")}}, nil},
	} {
		html := buildPage(t, ratedWorld(t, w.journal, w.files))
		for _, v := range c.Rows {
			sec := section(t, html, v.ID)
			noted := w.marker != "" && regexp.MustCompile(`<p class="note">[^<]*`+regexp.QuoteMeta(w.marker)).MatchString(sec)
			if w.marker != "" && regexp.MustCompile(`<td>[^<]*[0-9]`).MatchString(sec) && !strings.Contains(sec, w.marker) && !strings.Contains(sec, "<td>unknown</td>") && !strings.Contains(sec, "not compared") && (v.ID != "human_wait" || w.name[0] == 'D') { // A: a child holds no person, the wait view reads 0 unmarked // a view with figures and no marker at all (re-review t-10682LOQ T1)
				t.Errorf("%s: view %s shows figures and no marker", w.name, v.ID)
			}
			for _, tr := range regexp.MustCompile(`<tr[^>]*>(<td.*)</tr>`).FindAllStringSubmatch(sec, -1) {
				text := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(strings.ReplaceAll(tr[1], "</td>", " | "), "")
				holds := w.marker != "" && slices.ContainsFunc(append(slices.Clone(sums[v.ID]), w.rows[v.ID]...), func(p string) bool { return regexp.MustCompile(p).MatchString(text) })
				lined := w.marker != "" && strings.Contains(text, w.marker)
				unknown := strings.Contains(tr[1], "<td>unknown</td>") || strings.Contains(text, "not compared") // the verdict's word
				if holds && !lined && !unknown && !noted || !holds && (lined || unknown || strings.Contains(text, "❌")) {
					t.Errorf("%s: view %s: row holds the unit %v, marked %v %v %v: %s", w.name, v.ID, holds, lined, unknown, noted, text)
				}
			}
		}
		for _, cd := range cardRe.FindAllStringSubmatch(html[strings.Index(html, `class="panel p-cost"`):strings.Index(html, `class="panel p-factory"`)], -1) { // a Cost card repeats a cell: it holds the unit's line wherever the cell does
			if w.name[0] == 'A' && cd[2] == "Spend" && cd[1] == "" { // the price with its unmeasured unit line is long: set small (review t-10708LOQ F5)
				t.Errorf("A: the spend card has no long class: %s", cd[3])
			}
			if cd[2] == "Requests" { // counts of requests and stages: no sum, so no unit line
				continue
			}
			holds := w.marker != "" && !(cd[2] == "Waiting for the person" && w.name[0] != 'D')
			marked := strings.Contains(cd[3], w.marker) || strings.Contains(cd[3], "not compared")
			if holds != (marked && w.marker != "") || !holds && strings.Contains(cd[3], "❌") {
				t.Errorf("%s: card %s holds the unit %v, marked %v: %s", w.name, cd[2], holds, marked, cd[3])
			}
		}
		if w.name[0] == 'D' && !strings.Contains(section(t, html, "token_composition"), "<td>in</td><td>unknown</td>") { // F2
			t.Errorf("D: composition of units alone shows a known figure: %s", section(t, html, "token_composition"))
		}
	}
}

// Expected from: the F3 ruling ("a ticket's time is the union over its rows", re-review t-10662LOQ R2) and R5 (sort by the
// parsed time), with active_gap_s 120: the caller's gaps 4 + 4 s cover the child's 03-07 s, so QA-1 is 8s, never 12s; c3 at
// :02 then c2 and c4 at :02.500 three minutes after c1: 120 s capped, plus 0.5 s, plus 0 for the equal time = 120.5 s and c1's
// 2 s from the person message = 122.5 s, 2m3s (half away; the text order inverts c3's interval); the untimed c5 is a record of
// the file QA-1 shares: named on QA-1 (`records with no time`, k = 1) but not on the no-ticket row that holds it (k = 1 - 1); c5's time does not parse: it sorts nowhere, labels no request (no ticket) and
// its time is named, never 0s (RULES Measurement and money: an unknown is never a fact), beside the 2m1s of the whole page.
func TestPageTime(t *testing.T) {
	order := map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", ""), model("c2", "10:03:02.500", ""),
		model("c3", "10:03:02", ""), model("c4", "10:03:02.500", ""), model("c5", "bad", "")}}
	for _, tc := range []struct {
		files map[string][]string
		want  []string
	}{{overlap, []string{"<td>QA-1</td><td></td><td>5</td><td>10s</td>", "<td>no ticket</td><td></td><td>0</td><td>0s</td>"}}, {order, []string{"<td>QA-1</td><td></td><td>4</td><td>2m3s (unknown: 1 records with no time)</td>",
		"<td>no ticket</td><td></td><td>1</td><td>unknown: 1 requests with no time</td>", "<td>Active time</td><td>2m3s (unknown: 1 requests with no time)</td>"}}} {
		html := buildPage(t, pricedWorld(t, tc.files))
		for _, want := range tc.want {
			if !strings.Contains(html, want) {
				t.Errorf("want %s in %s", want, section(t, html, "by_ticket"))
			}
		}
	}
}

// Expected from: the dashboard.yaml limits the page reads: a package with no active_gap_s is refused, never a 0 that counts
// every gap (F9b).
func TestLoadConfigLimit(t *testing.T) {
	pkg := t.TempDir()
	if err := os.Mkdir(filepath.Join(pkg, "data"), 0o700); err != nil {
		t.Fatal(err)
	}
	testWrite(t, filepath.Join(pkg, "data", "dashboard.yaml"), `{"rows": [], "limits": {}}`)
	if _, err := loadConfig(pkg); err == nil || !strings.Contains(err.Error(), "active_gap_s") {
		t.Errorf("a missing limit: %v", err)
	}
}

func testWrite(t *testing.T, p, data string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Expected from: draft-b N4 test 1 and success 7: after the command no file outside <work_root>/dashboard/ is created or
// changed, so the key-and-sign grep finds nothing in what changed; the page holds a hit (control); one .gitignore whatever the VCS, a deleted
// one stays deleted. The two journal files that already hold `cost` are L-516LOQ's and are unchanged here.
func TestPagePlace(t *testing.T) {
	s := pageWorld(t)
	before := testpkg.Snapshot(t, s.Project, s.Work)
	html := buildPage(t, s)
	buildPage(t, s)
	money := regexp.MustCompile(`(?i)cost|price|usd|\$`)
	changed := 0
	for p, data := range testpkg.Snapshot(t, s.Project, s.Work) {
		if old, ok := before[p]; ok && old == data {
			continue
		}
		if rel, err := filepath.Rel(s.Work, p); err != nil || !strings.HasPrefix(filepath.ToSlash(rel), folder+"/") {
			changed++
			t.Errorf("changed outside the folder: %s", p)
		}
	}
	if changed != 0 || !money.MatchString(html) {
		t.Errorf("changed %d; the control grep over the page finds nothing", changed)
	}
	ignore := filepath.Join(s.Work, folder, ".gitignore")
	if b, err := os.ReadFile(ignore); err != nil || string(b) != "*\n" {
		t.Fatalf("gitignore: %q %v", b, err)
	}
	if err := os.Remove(ignore); err != nil {
		t.Fatal(err)
	}
	buildPage(t, s)
	if _, err := os.Lstat(ignore); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a deleted .gitignore was made again: %v", err)
	}
	other := pageWorld(t) // a project with no .git here (it may sit below a git top level): the page still ignores itself (F2)
	if err := os.Remove(filepath.Join(other.Project, ".git")); err != nil {
		t.Fatal(err)
	}
	buildPage(t, other)
	if b, err := os.ReadFile(filepath.Join(other.Work, folder, ".gitignore")); err != nil || string(b) != "*\n" {
		t.Errorf("no .gitignore beside the page of a project with no .git: %q %v", b, err)
	}
}

// Expected from: draft-b N4 edges: a folder the page cannot use is `dashboard: not built: <why>` with the door, and a
// linked folder is refused with nothing written through it.
func TestPageNotBuilt(t *testing.T) {
	for _, kind := range []string{"file", "link"} {
		s := pageWorld(t)
		target := t.TempDir()
		p := filepath.Join(s.Work, folder)
		if kind == "file" {
			testWrite(t, p, "x")
		} else if !testpkg.Symlink(t, target, p) {
			t.Skip("no link")
		}
		err := page(s, built, &strings.Builder{})
		if err == nil || !strings.HasPrefix(err.Error(), "dashboard: not built: ") || !strings.HasSuffix(err.Error(), "if the dashboard folder is in the way, free it") {
			t.Errorf("%s: %v", kind, err)
		}
		if _, _, err := Build(s, built); err == nil { // a caller that skips place (F11)
			t.Errorf("%s: Build read through the folder", kind)
		}
		if left, err := os.ReadDir(target); err != nil || len(left) != 0 {
			t.Errorf("%s: a file was written through the link", kind)
		}
	}
	if err := CheckArgs([]string{"page"}); err != nil {
		t.Errorf("CheckArgs refuses the verb page: %v", err)
	}
}

// Expected from: battery empty or absent input: no journal at all is a page with the warning, never a refusal.
func TestPageNoJournal(t *testing.T) {
	s := pageWorld(t)
	if err := os.Remove(filepath.Join(s.Work, "requests", "journal.jsonl")); err != nil {
		t.Fatal(err)
	}
	has(t, buildPage(t, s), "warnings", "no request journal")
}

// TestPageRefreshNote: the static page prints the one plain line under the built time, carries no button and no script, so the meta
// policy stays whole (W-691IMT; review t-10692LOQ F1).
func TestPageRefreshNote(t *testing.T) {
	html := buildPage(t, pageWorld(t))
	for _, want := range []string{
		`</p><p class="note">To refresh this page, run factory dashboard page in the project folder and reload it; it is also rebuilt when a request ends.</p>`,
		`content="default-src 'none'; style-src 'unsafe-inline'"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("snapshot lacks %q", want)
		}
	}
	for _, bad := range []string{"<script", "<button", "dashboard serve"} {
		if strings.Contains(html, bad) {
			t.Errorf("the snapshot holds %q", bad)
		}
	}
}

// has fails for each want a view's section lacks; row spells the cells of one table row.
func has(t *testing.T, html, view string, wants ...string) {
	t.Helper()
	sec := section(t, html, view)
	for _, w := range wants {
		if !strings.Contains(sec, w) {
			t.Errorf("view %s lacks %q in %s", view, w, sec)
		}
	}
}

func row(cells ...string) string { return "<td>" + strings.Join(cells, "</td><td>") + "</td>" }

// Expected from 1b TIME, R6, Q2 (a), by hand over world W: a wait runs from the latest earlier record to the person's message,
// whole (W-731IMT: 1800, 1801 and 8 h), labelled by the record it starts from: QA-1 1800 + 1801 + the tail's
// 300 (c6 after the end) = 3901 s, QA-2 28800 s, page 32701 s. Active QA-1 2 + 2 + 6 + 120 + 120 (AT and BEYOND active_gap_s) + 2 =
// 252 s, QA-2 2 s from the person message (the first person message has no earlier record: no wait).
func TestPageWait(t *testing.T) {
	j := []string{start("10:00:01", "C", "r-00000001", "QA-1", "named"), end("11:04:13", "C", "r-00000001", "e-00000001"), start("11:09:15", "C", "r-00000002", "QA-2", "named")}
	c := []string{human("10:00:00"), model("c1", "10:00:02", ""), human("10:30:02"), model("c2", "10:30:04", ""), human("11:00:05"), model("c3", "11:00:11", ""),
		model("c4", "11:02:11", ""), model("c5", "11:04:12", ""), model("c6", "11:04:14", ""), human("11:09:14"), model("c7", "11:09:16", ""), human("19:09:16")}
	html := buildPage(t, ratedWorld(t, j, map[string][]string{"C.jsonl": c}))
	has(t, html, "human_wait", row("QA-1", "3", "1h5m1s", "✅"), row("QA-2", "1", "8h0m0s", "✅"))
	has(t, html, "summary", row("Waiting", "9h5m1s"))
	has(t, html, "by_ticket", row("QA-1", "", "6", "4m12s"), row("QA-2", "", "1", "2s"))
}

// Expected from 1b TIME and AR-27: a form that does not name the person split gives no wait and no heard file, the wait cells
// say why; a form that names it and a file of requests only give 0 waits (read whole), the first request adding 0 s.
func TestPageSplit(t *testing.T) {
	j := []string{start("10:00:01", "C", "r-00000001", "QA-1", "named")}
	s := ratedWorld(t, j, map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", ""), human("10:20:00")}})
	s.Package = testpkg.Profile(t, "claude-code", func(m map[string]any) { delete(m["transcript"].(map[string]any)["form"].(map[string]any), "human") })
	why := "unknown: C: person split: not measured: profile names no human"
	has(t, buildPage(t, s), "human_wait", row("QA-1", why, why, "❌"))
	html := buildPage(t, ratedWorld(t, j, map[string][]string{"C.jsonl": {model("c1", "10:00:02", ""), model("c2", "10:00:05", "")}}))
	has(t, html, "human_wait", row("QA-1", "0", "0s", "✅"))
	has(t, html, "by_ticket", row("QA-1", "", "2", "3s"))
}

// Expected from t-10682LOQ Q1 and AR-28: members and no rate row behind them is `unknown`, a group with no member `none`, a
// missing rate list `unmeasured`; units alone make the wait, the tariff and the QA-2 card say so.
func TestPageTariffUnits(t *testing.T) {
	d := ratedWorld(t, []string{start("10:00:01", "D", "r-00000002", "QA-2", "named")}, map[string][]string{"x.jsonl": {human("10:00:00")}})
	html := buildPage(t, d)
	has(t, html, "summary", row("Tariff date", "unknown"), row("Waiting", "unknown: D: session not found"))
	has(t, html, "human_wait", row("r-00000002", "unknown: D: session not found", "unknown: D: session not found", "❌"), row("no ticket", "unknown: D: session not found", "unknown: D: session not found", "❌"))
	if !strings.Contains(html, `<p class="k">QA-2 list price</p><p class="v">unmeasured: D: session not found</p>`) {
		t.Error("the QA-2 card does not hold D's line")
	}
	empty := ratedWorld(t, []string{start("10:00:01", "D", "r-00000002", "QA-2", "named")}, nil)
	if err := os.WriteFile(filepath.Join(empty.Work, "requests", "journal.jsonl"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	has(t, buildPage(t, empty), "summary", row("Tariff date", "none"), row("Waiting", "none"))
	zz := strings.Replace(model("c1", "10:00:02", ""), `"model":"m1"`, `"model":"zz"`, 1) // a model no rate row names
	has(t, buildPage(t, ratedWorld(t, []string{start("10:00:01", "C", "r-00000001", "QA-1", "named")}, map[string][]string{"C.jsonl": {zz}})), "summary", row("Tariff date", "unknown"))
	noRates := pricedWorld(t, overlap)
	noRates.Package = testpkg.Package(t)
	for _, p := range []string{filepath.Join(noRates.Package, "data", "rates.yaml"), filepath.Join(noRates.Work, folder, "rates.yaml")} {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
	}
	html = buildPage(t, noRates)
	has(t, html, "summary", row("Tariff date", "unmeasured: no rate list: absent"))
	if !strings.Contains(html, "<svg") || !strings.Contains(html, `<p class="k">Spend</p><p class="v">unmeasured: no rate list`) {
		t.Error("no rate list: the spend card or the ring (tokens are known) is wrong")
	}
}

// Expected from spec 20261229 B3, edges 9 and 12: a model with no rate is named once however many its requests; a world
// priced whole still says nothing is unmeasured.
func TestWarningsNameTheRateGap(t *testing.T) {
	zz := func(id, hms string) string {
		return strings.Replace(model(id, hms, ""), `"model":"m1"`, `"model":"zz"`, 1)
	}
	s := ratedWorld(t, []string{start("10:00:01", "C", "r-00000001", "QA-1", "named")}, map[string][]string{"C.jsonl": {zz("c1", "10:00:02"), zz("c2", "10:00:05")}})
	sec := section(t, buildPage(t, s), "warnings")
	if strings.Count(sec, "no rate for zz") != 1 || strings.Contains(sec, "Nothing unmeasured.") {
		t.Error(sec)
	}
	has(t, buildPage(t, pricedWorld(t, overlap)), "warnings", "Nothing unmeasured.")
}

// Expected from 1b READ and AR-27 (the F1 class): a file with an unread line, or not read at all (a form with no usage row), is
// one unit of its chain, so every sum it belongs to is incomplete and the wait names it (not read whole: no heard file); the
// warnings view holds the line once. A BOM or a non-UTF-8 line is read the same way (decodeRecord).
func TestPageUnread(t *testing.T) {
	c := []string{human("10:00:00"), model("c1", "10:00:02", "tuA"), "{not json", model("c2", "10:00:06", ""), model("c3", "10:00:10", "")}
	files := map[string][]string{"C.jsonl": c, "C/subagents/agent-a.jsonl": overlap["C/subagents/agent-a.jsonl"], "C/subagents/agent-a.meta.json": overlap["C/subagents/agent-a.meta.json"]}
	for name, edit := range map[string]func(map[string]any){"an unread line": nil, "no usage form": func(f map[string]any) { delete(f, "usage") }} {
		s := pricedWorld(t, files)
		line := "C: incomplete: 1 unread lines"
		if edit != nil {
			s.Package = testpkg.Profile(t, "claude-code", func(m map[string]any) { edit(m["transcript"].(map[string]any)["form"].(map[string]any)) })
			line = "C: unmeasured: no usage form: "
		}
		html := buildPage(t, s)
		for _, v := range []string{"by_ticket", "by_model", "by_day", "by_request"} {
			has(t, html, v, line)
		}
		if edit == nil { // the file with the unread line stays read: C's three requests and the child's two still count
			has(t, html, "by_ticket", row("QA-1", "", "5 (unknown: "+line+")"))
		}
		has(t, html, "summary", "not compared")
		has(t, html, "human_wait", row("QA-1", "unknown: "+line, "unknown: "+line, "❌"))
		if n := strings.Count(section(t, html, "warnings"), line); n != 1 {
			t.Errorf("%s: the warnings view holds the line %d times", name, n)
		}
	}
}

// Expected from F3, F4, F8 and the battery (broken input): a record with no time is named, never 0: a person message and an
// id-carrying call give `2 records with no time` on active and wait cells; the count reaches the wait cells beside timed records;
// a spawn call with no time counts its child's rows under `no ticket` and says so.
func TestPageUntimed(t *testing.T) {
	j := []string{start("10:00:01", "C", "r-00000001", "QA-1", "named")}
	html := buildPage(t, ratedWorld(t, j, map[string][]string{"C.jsonl": {untime(human("10:00:00")), model("c1", "10:00:02", ""), untime(call("t1", "x")), model("c2", "10:00:05", "")}}))
	has(t, html, "by_ticket", row("QA-1", "", "2", "3s (unknown: 2 records with no time)"))
	has(t, html, "human_wait", row("QA-1", "0 (unknown: 2 records with no time)", "0s (unknown: 2 records with no time)", "❌"))
	html = buildPage(t, ratedWorld(t, j, map[string][]string{"C.jsonl": {model("c1", "10:00:02", ""), untime(human("10:01:00")), model("c2", "10:05:00", "")}}))
	has(t, html, "human_wait", row("QA-1", "0 (unknown: 1 records with no time)", "0s (unknown: 1 records with no time)", "❌"))
	kid := map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", ""), untime(call("tuA", "x"))}, "C/subagents/agent-a.jsonl": {model("a1", "10:00:03", "")}, "C/subagents/agent-a.meta.json": {`{"toolUseId":"tuA","spawnDepth":1}`}}
	kid["C/subagents/agent-b.jsonl"], kid["C/subagents/agent-b.meta.json"] = []string{model("b1", "10:00:04", "")}, kid["C/subagents/agent-a.meta.json"]
	kid["C.jsonl"], kid["C/subagents/agent-t.jsonl"] = append(kid["C.jsonl"], model("c2", "10:00:05", "tuT")), []string{model("t1", "10:00:06", "")}
	kid["C/subagents/agent-t.meta.json"] = []string{`{"toolUseId":"tuT","spawnDepth":1}`} // its launch has a time: not in the count
	html = buildPage(t, ratedWorld(t, j, kid))
	has(t, html, "by_ticket", row("no ticket", "", "2"))
	has(t, html, "warnings", "C: subagents with no launch time, counted under no ticket: 2")
}

// Expected from 1b DEDUPE and TIME: a child's first user record bounds only its own file (QA-1 active [00, 10] = 10 s, no wait
// from a child), and a resumed copy repeating C's person messages adds no wait (the page says C's 600 s alone, not 1200 s).
func TestPageTwoFiles(t *testing.T) {
	kid := maps.Clone(overlap)
	kid["C/subagents/agent-a.jsonl"] = []string{human("10:00:02.500"), model("a1", "10:00:03", ""), model("a2", "10:00:07", "")}
	html := buildPage(t, pricedWorld(t, kid))
	has(t, html, "by_ticket", row("QA-1", "", "5", "10s"))
	has(t, html, "human_wait", row("QA-1", "0", "0s", "✅"))
	c := []string{human("10:00:00"), model("c1", "10:00:02", ""), human("10:10:02"), model("c2", "10:10:04", "")}
	j := []string{start("10:00:01", "C", "r-00000001", "QA-1", "named"), start("10:20:00", "R", "r-00000002", "QA-2", "named")}
	has(t, buildPage(t, ratedWorld(t, j, map[string][]string{"C.jsonl": c, "R.jsonl": c})), "summary", row("Waiting", "10m0s"))
}

// Expected from RULES Text shown to a person: each card is the string of the cell it repeats, on world pricedWorld(overlap)
// (hand counts: 5 requests of 15 tokens at 0.01 per million = &lt;$0.01, active 10 s).
func TestPageCards(t *testing.T) {
	html := buildPage(t, pricedWorld(t, overlap))
	for _, want := range []string{`<p class="k">Spend</p><p class="v">&lt;$0.01</p>`, `<p class="k">QA-1 list price</p><p class="v">&lt;$0.01</p><p class="v">Active time: 10s</p><p class="v">Data: ✅</p>`,
		`<p class="k">Tokens</p><p class="v">75</p><p class="v">in 5, out 10</p>`, `<p class="k">Waiting for the person</p><p class="v">0s</p>`} {
		if !strings.Contains(html, want) {
			t.Errorf("card lacks %s", want)
		}
	}
	has(t, html, "summary", row("List price", "&lt;$0.01"), row("Waiting", "0s"), row("The three groupings of model requests", "agree"))
}

// Expected from 1b N4 and F6, by hand: kinds 5, 10, 15, 20, 25 of 75 are 6.7, 13.3, 20.0, 26.7, 33.3 (round half up to a tenth,
// summing to 100.0); the centre is the table's own hot share (15 of 65 = 23.08 -> 23.1%). A unit in the group draws no ring.
func TestPageDonut(t *testing.T) {
	html := buildPage(t, pricedWorld(t, overlap))
	has(t, html, "token_composition", `stroke-dasharray="6.7 93.3"`, `stroke-dasharray="13.3 86.7"`, `stroke-dasharray="20.0 80.0"`, `stroke-dasharray="26.7 73.3"`,
		`stroke-dasharray="33.3 66.7"`, `stroke-dashoffset="-20.0"`, ">23.1%</text>")
	if strings.Contains(section(t, buildPage(t, pageWorld(t, start("10:00:40", "D", "r-00000002", "QA-2", "named"))), "token_composition"), "<svg") {
		t.Error("a ring over a group with a unit")
	}
}

// Expected from 1b N4 (CSS-only tabs, no script, no outside load): Testing, Cost, Factory in that order; spec 20261223-testing-page N1: Testing checked,
// its placeholder gone; spec 20261224-factory-page: the Factory placeholder gone too, its All tab checked; the CSP is TestPageRefreshOff's.
func TestPageTabs(t *testing.T) {
	html := buildPage(t, pricedWorld(t, overlap))
	order := regexp.MustCompile(`<label for="t-testing">Testing</label><label for="t-cost">Cost</label><label for="t-factory">Factory</label><label for="t-archive">Archive</label>`)
	if !order.MatchString(html) || strings.Count(html, `name="tab"`) != 4 || !strings.Contains(html, `id="t-testing" checked`) || strings.Count(html, " checked") != 4 { // the others are the All tabs of Testing, of the stage table and of Factory
		t.Error("tabs: four radios in the order Testing, Cost, Factory, Archive with Testing checked")
	}
	if strings.Contains(html, "Factory figures come in phase 3.") || !strings.Contains(html, `<section id="factory">`) {
		t.Error("the Factory placeholder stays, or its view is absent")
	}
	if strings.Contains(html, "<script") || regexp.MustCompile(`(src|href)="[^#]`).MatchString(html) ||
		!strings.Contains(html, `content="default-src 'none'; style-src 'unsafe-inline'"`) {
		t.Error("a script or an outside load, or the CSP changed")
	}
}

// cellsWithTitles is the rows of a view as their cells with each hover title kept: `title|shown`.
func cellsWithTitles(t *testing.T, html, view string) (rows [][]string) {
	t.Helper()
	for _, tr := range regexp.MustCompile(`<tr[^>]*>(<td.*?)</tr>`).FindAllStringSubmatch(section(t, html, view), -1) {
		var cs []string
		for _, m := range regexp.MustCompile(`<td([^>]*)>(.*?)</td>`).FindAllStringSubmatch(tr[1], -1) {
			cs = append(cs, regexp.MustCompile(`title="([^"]*)"`).FindStringSubmatch(m[1] + ` title=""`)[1]+"|"+m[2])
		}
		rows = append(rows, cs)
	}
	return rows
}

// cellsOf is cellsWithTitles with the titles cut: the rows of a view as their cell texts. One row regex and one loop serve both.
func cellsOf(t *testing.T, html, view string) (rows [][]string) {
	t.Helper()
	for _, r := range cellsWithTitles(t, html, view) {
		cs := make([]string, len(r))
		for i, c := range r {
			cs[i] = c[strings.Index(c, "|")+1:] // the title holds no "|" before the shown text's own
		}
		rows = append(rows, cs)
	}
	return rows
}

// Expected from spec 20261223-page-on-one-road items 1-3, by hand (a harness with a transcript): r-1 is handed plan at :04 (ends
// :08), check at :10 (ends :20) and plan again at :30 (no end). c1 at :02 is general chat; c2 at :05 is plan; its subagent's a1
// at :12 is check, its a2 at :25 ran past the gate: general chat; c3 at :31 is plan. Each request is 15 tokens. A second request
// of the same session has its own record: its c4 at :01:05 is build, never r-1's open plan window.
func TestPageStages(t *testing.T) {
	j := []string{start("10:00:01", "C", "r-00000001", "QA-1", "named"), start("10:01:00", "C", "r-00000002", "A&B", "named")}
	f := map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", ""), model("c2", "10:00:05", "tuA"), model("c3", "10:00:31", ""), model("c4", "10:01:05", "")},
		"C/subagents/agent-a.jsonl": {model("a1", "10:00:12", ""), model("a2", "10:00:25", "")}, "C/subagents/agent-a.meta.json": {`{"toolUseId":"tuA","spawnDepth":1}`}}
	w := ratedWorld(t, j, f)
	stageRecord(t, w, "r-00000001", at("10:00:04", "stage_start", "plan"), at("10:00:08", "gate", "plan"), at("10:00:10", "stage_start", "check"),
		at("10:00:20", "gate_return", "check"), at("10:00:30", "stage_start", "plan"))
	stageRecord(t, w, "r-00000002", at("10:01:01", "stage_start", "build"), at("10:01:08", "done", ""))
	raw := rawPage(t, w)
	html := titled.ReplaceAllString(raw, "")
	var got []string
	for _, r := range cellsOf(t, html, "by_request") {
		got = append(got, strings.Join([]string{r[0], r[1], r[2], r[3], r[4], r[6], r[8]}, "|"))
	}
	qa1 := []string{"plan|2|0|2|30|4s (incomplete: hand-out 2 of 2 has no end)|✅", "check|1|1|1|15|10s|✅", "general chat|||2|30||✅"}
	sum := "|✅"
	want := slices.Concat(qa1[:2], []string{"build|1|0|1|15|7s|✅", qa1[2], "Sum|4|1|6|90|21s (incomplete: hand-out 2 of 4 has no end)" + sum, "The rows add up to the total||||||agree"},
		[]string{"build|1|0|1|15|7s|✅", "Sum|1|0|1|15|7s|✅", "The rows add up to the total||||||agree"}, // spec 20261224-dashboard-archive: newest first
		qa1, []string{"Sum|3|1|5|75|14s (incomplete: hand-out 2 of 3 has no end)" + sum, "The rows add up to the total||||||agree"})
	if g, w := strings.Join(got, "\n"), strings.Join(want, "\n"); g != w {
		t.Errorf("by_request:\n%s\nwant:\n%s", g, w)
	}
	has(t, html, "by_request", `<label for="by_request-1">A&amp;B · r-00000002</label>`, `<label for="by_request-2">QA-1 · r-00000001</label>`)
	if !strings.Contains(html, `<p class="k">Requests</p><p class="v">2</p><p class="v">3 stages</p>`) {
		t.Error("the Requests card")
	}
	// markPrice reaches the tabs: by_request's Sum row (class total) carries the amber cell (review t-10719LOQ)
	if err := page(w, built, io.Discard); err != nil {
		t.Fatal(err)
	}
	amber := testpkg.Ok(os.ReadFile(filepath.Join(w.Work, folder, "index.html")))(t)
	if !regexp.MustCompile(`<tr class="total">(<td>[^<]*</td>)*<td class="money"`).Match(amber) {
		t.Error("the by_request Sum price cell is not amber")
	}
}

// Expected from spec item 3 (a harness with no transcript): the stage shows its stage time and hand-outs, and unknown for the
// rest; a stage with no ended window has no time and says so.
func TestPageStagesNoTranscript(t *testing.T) {
	s := ratedWorld(t, []string{start("10:00:01", "D", "r-00000002", "QA-2", "named")}, nil)
	stageRecord(t, s, "r-00000002", at("10:00:10", "stage_start", "plan"), at("10:00:40", "gate", "plan"), at("10:00:41", "stage_start", "check"))
	rows := cellsOf(t, buildPage(t, s), "by_request")
	why, open := "D: session not found", "unknown: hand-out 1 of 1 has no end"
	for i, want := range [][]string{{"plan", "1", "unknown", "unknown", "unknown", "unknown", "30s", "unmeasured: " + why, "❌"},
		{"check", "1", "unknown", "unknown", "unknown", "unknown", open, "unmeasured: " + why, "❌"}} {
		if !slices.Equal(rows[i], want) {
			t.Errorf("row %d: %q, want %q", i, rows[i], want)
		}
	}
	if err := os.RemoveAll(filepath.Join(s.Work, "free")); err != nil {
		t.Fatal(err)
	}
	html := buildPage(t, s)
	has(t, html, "warnings", "r-00000002: stage record unreadable: free/r-00000002/stages.jsonl is missing")
	if sum := cellsOf(t, html, "by_request")[1]; sum[1] != "unknown" || sum[6] != "unknown" || !strings.Contains(html, `<p class="v">1</p><p class="v">unknown</p>`) {
		t.Errorf("an unreadable record reads as a known 0: %q", sum)
	}
}

// Expected from the rulings F1, F2 and F5 of fix round 1: a stage with no request found, and a record of version 1.0.0, are
// unknown with their reason; the Sum's subagent count names what it lacks. Review t-10840IMT R1: a stage found beside one not
// found keeps its clean figures.
func TestPageStagesNeverAKnownZero(t *testing.T) {
	s := ratedWorld(t, []string{start("10:00:01", "C", "r-00000001", "QA-1", "named"), start("10:01:00", "C", "r-00000002", "QA-2", "named")},
		map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", "")}})
	stageRecord(t, s, "r-00000001", at("10:00:01", "stage_start", "execute"), at("10:00:05", "stage_start", "plan"), at("10:00:20", "gate", "plan"))
	stageRecord(t, s, "r-00000002", at("10:01:10", "stage_start", "check"), at("10:01:15", "stage_session", "check"), at("10:01:20", "gate", "check"))
	html := buildPage(t, s)
	if strings.Contains(html, "Nothing unmeasured.") {
		t.Error("the page says nothing is unmeasured beside a stage with nothing found")
	}
	rows := cellsOf(t, html, "by_request")
	if rows[0][0] != "execute" || rows[0][3] != "1" || slices.ContainsFunc(rows[0], func(c string) bool { return strings.Contains(c, "unknown") }) {
		t.Errorf("a stage with its work found: %q", rows[0])
	}
	rows = rows[1:]
	for i, why := range []string{"r-00000001: no model request found in the hand-outs of plan", "r-00000002: launches of version 1.0.0 are not read"} {
		if rows[i][3] != "unknown" || rows[i][7] != "unmeasured: "+why {
			t.Errorf("row %d: %q, want unknown, %q", i, rows[i], why)
		}
	}
	if !strings.HasPrefix(rows[3][2], "0 (unknown: ") {
		t.Errorf("the Sum's subagents: %q", rows[3][2])
	}
}

// Expected from owner W-671LOQ: the Tokens card's second value is in and out only; an unmeasured kind or unit keeps its word.
func TestTokensInOut(t *testing.T) {
	b := &builder{t: text{"tokens_unknown": "unknown: %s", "unknown": "unknown"}}
	req := func(c map[string]hostadapter.Count) group {
		return group{rows: []Row{{Req: hostadapter.Request{Tokens: c}}}}
	}
	full := map[string]hostadapter.Count{"in": {N: 7, OK: true}, "out": {N: 9, OK: true}, "cache_read": {N: 100, OK: true}, "cache_write": {N: 5, OK: true}, "cache_write_1h": {N: 6, OK: true}}
	if got := b.tokensOf(req(full), []string{"in", "out"}); got.Show != "in 7, out 9" {
		t.Errorf("card second value %q, want %q", got, "in 7, out 9")
	}
	// cache_read unmeasured: the cache kinds stay off the card, no word for them (owner W-671LOQ; kills a filter that lets them in)
	cr := maps.Clone(full)
	cr["cache_read"] = hostadapter.Count{}
	if got := b.tokensOf(req(cr), []string{"in", "out"}); got.Show != "in 7, out 9" {
		t.Errorf("unmeasured cache_read: %q, want %q", got, "in 7, out 9")
	}
	if got := b.tokensOf(req(cr), kinds); !strings.Contains(got.Show, "cache_read") {
		t.Errorf("summary tokens %q do not name cache_read", got)
	}
	delete(full, "out")
	if got := b.tokensOf(req(full), []string{"in", "out"}); got.Show != "in 7, unknown: out" {
		t.Errorf("unmeasured out: %q, want %q", got, "in 7, unknown: out")
	}
	if got := b.tokensOf(group{why: []string{"D: session not found"}}, []string{"in", "out"}); got.Show != "unknown: D: session not found" {
		t.Errorf("units only: %q", got)
	}
}

// Expected from review t-10708LOQ F4: the view list is a data row; with no by_request row the Requests card still counts its
// stages (2: plan, check; plan handed twice) from the request's record.
func TestRequestsCardWithoutView(t *testing.T) {
	s := ratedWorld(t, []string{start("10:00:01", "C", "r-00000001", "QA-1", "named")}, map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", "")}})
	stageRecord(t, s, "r-00000001", at("10:00:10", "stage_start", "plan"), at("10:00:20", "stage_start", "plan"), at("10:00:30", "stage_start", "check"))
	raw, err := os.ReadFile("../../data/dashboard.yaml")
	if err != nil {
		t.Fatal(err)
	}
	pkg := t.TempDir()
	if err := os.CopyFS(filepath.Join(pkg, "data"), os.DirFS("../../data")); err != nil { // the rest of the package data: rates, host profiles
		t.Fatal(err)
	}
	cut := string(raw)
	for _, id := range []string{"by_request", "summary", "by_ticket"} { // N1: the spend and ticket cards read the summary and by_ticket side effects
		next := strings.Replace(cut, `    {"id": "`+id+`"},`+"\n", "", 1)
		if next == cut {
			t.Fatal(id + " row not found in dashboard.yaml")
		}
		cut = next
	}
	if err := os.WriteFile(filepath.Join(pkg, "data", "dashboard.yaml"), []byte(cut), 0o600); err != nil {
		t.Fatal(err)
	}
	s.Package = pkg
	html := buildPage(t, s)
	if strings.Contains(html, `id="by_request"`) || !strings.Contains(html, `<p class="v">2 stages</p>`) {
		t.Error("the Requests card depends on the by_request view")
	}
	if !regexp.MustCompile(`<p class="k">Spend</p><p class="v"( title="[^"]*")?>(&lt;)?\$`).MatchString(html) || !strings.Contains(html, "QA-1 list price") {
		t.Error("the spend or ticket card depends on the summary or by_ticket view")
	}
}

// Expected from card L-555LOQ, by hand, active_gap_s 120: one request written as 3 records at :02, :22, :42 after the person's message
// at :00 adds the 2 s lead and the 40 s of its own writing = 42s (the old first-record clock gave 2s); the next request (after the end: no ticket) adds 2s, and the
// 60 s wait before it, under active_gap_s, is never active (L-610IMT).
func TestActiveRunsToLastRecord(t *testing.T) {
	html := buildPage(t, pricedWorld(t, map[string][]string{"C.jsonl": {human("10:00:00"), model("a", "10:00:02", ""), model("a", "10:00:22", ""), model("a", "10:00:42", ""), human("10:01:42"), model("b", "10:01:44", "")}}))
	has(t, html, "by_ticket", "<td>QA-1</td><td></td><td>1</td><td>42s</td>", "<td>no ticket</td><td></td><td>1</td><td>2s</td>")
	// review t-10737LOQ W1: the answer comes 1m0s after the request's last record (10:00:42), not 1m40s after its first (10:00:02).
	has(t, html, "human_wait", row("QA-1", "1", "1m0s", "✅"))
}

// Expected from spec item 4: the person's waiting note names no gender; read from the shipped data file.
func TestWaitNoteNeutral(t *testing.T) {
	c, err := loadConfig("../..")
	if note := c.Labels["en"]["wait_note"]; err != nil || note == "" || regexp.MustCompile(`(?i)\b(her|she|his|he)\b`).MatchString(note) {
		t.Errorf("wait note: %q %v", note, err)
	}
}

// Expected from t-10720LOQ F3 and T5: a unit of a session that started no request is in All only and the check says not
// compared; with no request the tab All stands alone and a card of 0.
func TestStageTabs(t *testing.T) {
	lone := ratedWorld(t, []string{start("10:00:01", "C", "r-00000001", "QA-1", "named"), end("10:00:30", "C", "r-00000001", "e-00000001"), end("10:00:40", "X", "r-00000001", "e-00000002")},
		map[string][]string{"C.jsonl": {human("10:00:00"), model("a", "10:00:05", "")}})
	r := cellsOf(t, buildPage(t, lone), "by_request") // All: general chat, Sum, check; QA-1: general chat, Sum, check
	if !strings.Contains(r[0][3], "X: session not found") || strings.Contains(r[3][3], "X: session not found") || !strings.Contains(r[2][8], "not compared") {
		t.Errorf("the unit that started no request is in All only, and the check says not compared: %v", r)
	}
	none := ratedWorld(t, []string{start("10:00:01", "D", "r-00000002", "QA-2", "named")}, nil)
	if err := os.WriteFile(filepath.Join(none.Work, "requests", "journal.jsonl"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	html := buildPage(t, none)
	if r := cellsOf(t, html, "by_request"); strings.Count(section(t, html, "by_request"), `type="radio"`) != 1 || len(r) != 2 || r[0][0] != "Sum" || r[1][8] != "agree" {
		t.Errorf("no request: %v", r)
	}
	if !strings.Contains(html, `<p class="k">Requests</p><p class="v">0</p></div>`) {
		t.Error("no request: the card is not 0")
	}
}

// Expected from the owner's words W-677LOQ (list price 2 decimals), W-678LOQ (tokens as 2.45M, 860.0k, 60.0k; the composition as
// `input — 1.72M — 70.0%`) and W-679LOQ (column `Data`, a green check or a red cross whose hover names what is missing). The
// boundary rows are by hand: 999999 rounds to 1000.0k, so from 999950 up the count is M (1.00M).
func TestFigureWords(t *testing.T) {
	for _, c := range []struct{ got, want string }{{shownAmount("$", big.NewRat(25248388, 10000000)), "$2.52"}, {shownAmount("$", big.NewRat(4, 1000)), "<$0.01"},
		{shownAmount("$", big.NewRat(5, 1000)), "$0.01"}, {shownAmount("$", new(big.Rat)), "$0.00"},
		{tok(228), "228"}, {tok(999), "999"}, {tok(1000), "1.0k"}, {tok(75398), "75.4k"}, {tok(999949), "999.9k"}, {tok(999999), "1.00M"}, {tok(6261043), "6.26M"},
		{shownAmount("$", big.NewRat(15, 1000)), "$0.02"}, {shownAmount("$", big.NewRat(2675, 1000)), "$2.68"},
		// review t-10731LOQ F3 (the Lead's ruling): from 999,995,000 the count is B with two decimals, never 1000.00M
		{tok(999994999), "999.99M"}, {tok(999995000), "1.00B"}, {tok(1000000000000), "1000.00B"}} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

// The hover titles of the world pricedWorld(overlap): 5 requests of 15 tokens at 0.01 per million = $0.00000075 exact, 75 tokens in
// all (in 5, out 10, cache_read 15, cache_write 20, cache_write_1h 25), shares 6.7 13.3 20.0 26.7 33.3 of 75 (hand counts of TestPageDonut).
func TestPageFigures(t *testing.T) {
	html := rawPage(t, pricedWorld(t, overlap))
	for _, want := range []string{`title="$0.00000075">&lt;$0.01</`, `<td>out</td><td>10 — 13.3%</td>`, `<td>cache_write_1h</td><td>25 — 33.3%</td>`, `<th>Data</th>`, `>✅</td>`} {
		if !strings.Contains(html, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	// a world with an absent child file: the cross's hover names the unit's line
	if !regexp.MustCompile(`<td title="[^"]*file absent[^"]*">❌</td>`).MatchString(rawPage(t, pageWorld(t))) {
		t.Error("an incomplete row has no cross with its reason in the hover title")
	}
}

// A model id and a tool name are data text and may hold any byte, 0x1f included (`\u001f` is legal JSON): the page shows them whole,
// moves nothing of them into a hover title and writes no 0x1f of its own into any attribute (review t-10731LOQ F1; Measurement and money: an
// unknown's reason line is never cut). Before the cell struct a 0x1f in the text split the cell at it.
func TestPageDataWithSeparatorByte(t *testing.T) {
	sep := string(rune(0x1f))
	model, tool := "mA"+sep+"HIDDEN", "tool"+sep+"T"
	j := []string{start("10:00:01", "C", "r-00000001", "QA-1", "named"), end("10:00:30", "C", "r-00000001", "e-00000001")}
	html := rawPage(t, ratedWorld(t, j, map[string][]string{"C.jsonl": {human("10:00:00"), rich("c1", "10:00:02", model, tool)}}))
	for _, want := range []string{"<td>" + model + "</td>", "<td>" + tool + "</td>", "no rate for " + model} {
		if !strings.Contains(html, want) {
			t.Errorf("page lacks %q whole", want)
		}
	}
	if strings.Contains(html, `title="HIDDEN`) || strings.Contains(html, `title="T"`) {
		t.Error("the tail of a name moved into a hover title")
	}
	// html/template writes a data byte 0x1f as it is, in an attribute too; what must not happen is a 0x1f the data did not hold
	if strings.Count(html, sep) != strings.Count(html, model)+strings.Count(html, tool) {
		t.Error("a 0x1f in the page that is not inside a model id or a tool name")
	}
}

// One large usage line (cache_read 6261031, so 6261043 in all with in 1, out 2, cache_write 4 and 5): the page shows 6.26M with the
// exact count in the hover, on Tokens total and on the composition (review t-10731LOQ F4b). Every other page world is 15 tokens.
func TestPageLargeTokens(t *testing.T) {
	big := strings.Replace(model("c1", "10:00:02", ""), `"cache_read_input_tokens":3`, `"cache_read_input_tokens":6261031`, 1)
	j := []string{start("10:00:01", "C", "r-00000001", "QA-1", "named"), end("10:00:30", "C", "r-00000001", "e-00000001")}
	html := rawPage(t, ratedWorld(t, j, map[string][]string{"C.jsonl": {human("10:00:00"), big}}))
	for _, want := range []string{`title="6261043">6.26M</td>`, `<td>cache_read</td><td title="6261031">6.26M — 100.0%</td>`} {
		if !strings.Contains(html, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}

// Every token cell but the composition panel shows in and out only (owner W-680LOQ): a row with cache counts, measured or not,
// prints no cache word through tokens(); kills a tokens() that asks for all five kinds again.
func TestTokensCellInOutOnly(t *testing.T) {
	b := &builder{t: text{"tokens_unknown": "unknown: %s", "unknown": "unknown"}}
	g := group{rows: []Row{{Req: hostadapter.Request{Tokens: map[string]hostadapter.Count{"in": {N: 7, OK: true}, "out": {N: 9, OK: true}, "cache_read": {N: 100, OK: true}, "cache_write": {}}}}}}
	if got := b.tokens(g); got.Show != "in 7, out 9" || strings.Contains(got.Show, "cache") {
		t.Errorf("tokens cell %q, want %q", got.Show, "in 7, out 9")
	}
}

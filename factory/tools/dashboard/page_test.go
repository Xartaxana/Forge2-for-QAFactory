// card: L-430PKP (task t-10656LOQ, node N4 PAGE; tests of the page, its place and its language line)

package dashboard

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"factory/tools/local"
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
	var out strings.Builder
	if err := page(s, built, &out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(s.Work, folder, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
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
// 0.000055 = $0.000165, the 2 of model m"1 have no rate; the file's gaps 3 + 4 + the 1191 s one capped at active_gap_s 120 =
// 2m7s; hot share 15 of 65 = 23.0%); tool and model text escaped, no foreign src or href, no wait guessed from idle time (F4);
// a figure beside a unit names the unit's line (re-review t-10678LOQ F3), the absent child's under QA-1 and D's under caller.
func TestPageViews(t *testing.T) {
	s := pageWorld(t, start("10:00:40", "D", "r-00000002", "QA-2", "named")) // D: a session with no transcript (F1)
	if err := os.MkdirAll(filepath.Join(s.Work, folder), 0o700); err != nil {
		t.Fatal(err)
	}
	testWrite(t, filepath.Join(s.Work, folder, "rates.yaml"), `- {"model": "m1", "in": 1, "out": 2, "cache_read": 3, "cache_write": 4, "cache_write_1h": 5, "currency": "USD", "tariff_date": "2026-12-01", "source": "s", "basis": "project"}`+"\n")
	html := buildPage(t, s)
	c, err := loadConfig("../..")
	if err != nil || len(c.Rows) != 9 {
		t.Fatalf("shipped rows: %d %v", len(c.Rows), err)
	}
	figures := map[string][]string{
		"summary":           {"<td>Model requests</td><td>5 (unknown: ", "<td>2m7s (unknown: ", "in 5, out 10, cache_read 15", "unknown: D: session not found", "$0.000165 (incomplete:", "2026-12-01 (reference list price", "not compared", "unmeasured: the page holds no message times"},
		"by_ticket":         {"<td>QA-1</td><td></td><td>5 (unknown: r-00000001 C: child: unmeasured: file absent)</td><td>2m7s (unknown: r-00000001 C: child: unmeasured: file absent)</td>", `colspan="7">tail after end: 1 model requests`, "<td>QA-2</td><td></td><td>unknown</td><td>unknown</td><td>unknown: D: session not found</td><td>unmeasured: D: session not found</td><td>incomplete</td>", "r-00000001 C: child: unmeasured: file absent"},
		"by_agent_launch":   {"<td>caller</td><td>5 (unknown: D: session not found)</td><td>2m7s (unknown: D: session not found)</td>"},
		"by_model":          {"<td>m1</td><td>3</td>", "m&#34;1</td><td>2</td>", "$0.000165"},
		"by_day":            {"<td>2026-12-19</td><td>5</td><td>2m7s</td>"},
		"token_composition": {"<td>out</td><td>10</td>", "<td>cache_write_1h</td><td>25</td>", "unknown: D: session not found"},
		"top_tools":         {"<td>Task</td><td>1</td>", "&lt;script&gt;x&lt;/script&gt;</td><td>1</td>"},
		"human_wait":        {"unmeasured: the page holds no message times of the person", "Idle time between model requests is not shown as waiting"},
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
	for _, bad := range []string{"<script>", `m"1`, "$0.0000<", "Waiting</td><td>0"} {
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
// $0.0000 (F7); the share is cache_read 3 of in 1 + cache_read 3 + writes 9 = 13, 23.0% (F5).
func TestPageKnownSmallSum(t *testing.T) {
	html := buildPage(t, pricedWorld(t, overlap))
	if !strings.Contains(html, "<td>$0.00000075</td>") || !strings.Contains(section(t, html, "token_composition"), "23.0%") || !strings.Contains(html, "<td>agree</td>") {
		t.Error("a complete world: the small sum, the hot share or the agree verdict is wrong")
	}
}

// Expected from: re-review t-10678LOQ F1-F4 and the Lead's rulings on them, over its witness worlds A-E. A row whose group holds
// a unit carries the unit's line, a cell `unknown` (a group of units alone, ruling L-532LOQ 3), its view's note (composition,
// top tools: ruling L-532LOQ 2) or, the summary's agreement row, `not compared`; every other row carries none of them. Which rows hold the unit is traced by hand from P18 (a)
// "sum by agent (each main chain + each child file + each launch)" and AR-27/28 (an unread part marks every sum it belongs to):
// every sum of the page, the unit's ticket and request, its agent (the chain kind its rows would carry), its launch, and the
// unknown row of the views it has no key in. E has no unit: no row is marked.
func TestEveryViewMarksUnfound(t *testing.T) {
	c, err := loadConfig("../..")
	if err != nil {
		t.Fatal(err)
	}
	caller := []string{start("10:00:01", "C", "r-00000001", "QA-1", "named"), end("10:00:30", "C", "r-00000001", "e-00000001")}
	launched := map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", "")}, "L1x.jsonl": {model("l1", "10:00:05", "")}}
	absent := maps.Clone(overlap) // c2 spawns tuB, whose child file is absent
	absent["C.jsonl"] = []string{human("10:00:00"), model("c1", "10:00:02", "tuA"), model("c2", "10:00:06", "tuB"), model("c3", "10:00:10", "")}
	sums := map[string][]string{"summary": {"^(Model requests|Active time|Tokens|List price|Requests and no ticket|By agent|By session|The three groupings) "},
		"by_model": {"^unknown "}, "by_day": {"^unknown "}, "token_composition": {"."}, "top_tools": {"^unknown "}, "warnings": {"."}}
	for _, w := range []struct {
		name, marker string
		journal      []string
		files        map[string][]string
		rows         map[string][]string
	}{
		{"A absent child", "r-00000001 C: child: unmeasured: file absent", caller, absent,
			map[string][]string{"by_ticket": {"^QA-1 ", "^r-00000001 "}, "by_agent_launch": {"^subagent "}}},
		{"B killed launch", "launch killed", append(slices.Clone(caller), stage("10:00:08", "L1x", "r-00000001", "plan", nil), stage("10:00:20", "killed:build/g1/1", "r-00000001", "build", nil)), launched,
			map[string][]string{"by_ticket": {"^QA-1 ", "^r-00000001 "}, "by_agent_launch": {"^launch ", "^r-00000001 \\| build "}}},
		{"C launch with no transcript", "r-00000001 L2x: session not found", append(slices.Clone(caller), stage("10:00:08", "L1x", "r-00000001", "plan", nil), stage("10:00:09", "L2x", "r-00000001", "plan", nil)), launched,
			map[string][]string{"by_ticket": {"^QA-1 ", "^r-00000001 "}, "by_agent_launch": {"^launch ", "^r-00000001 \\| plan \\| L2x "}}},
		{"D units only", "D: session not found", []string{start("10:00:01", "D", "r-00000002", "QA-2", "named")}, map[string][]string{"x.jsonl": {human("10:00:00")}},
			map[string][]string{"by_ticket": {"^QA-2 ", "^r-00000002 ", "^no ticket "}, "by_agent_launch": {"^caller "}}},
		{"E no unit", "", caller, map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", ""), model("c2", "10:00:05", "")}}, nil},
	} {
		html := buildPage(t, ratedWorld(t, w.journal, w.files))
		for _, v := range c.Rows {
			sec := section(t, html, v.ID)
			noted := w.marker != "" && regexp.MustCompile(`<p class="note">[^<]*`+regexp.QuoteMeta(w.marker)).MatchString(sec)
			if w.marker != "" && regexp.MustCompile(`<td>[^<]*[0-9]`).MatchString(sec) && !strings.Contains(sec, w.marker) && !strings.Contains(sec, "<td>unknown</td>") && !strings.Contains(sec, "not compared") { // a view with figures and no marker at all (re-review t-10682LOQ T1)
				t.Errorf("%s: view %s shows figures and no marker", w.name, v.ID)
			}
			for _, tr := range regexp.MustCompile(`<tr[^>]*>(<td.*)</tr>`).FindAllStringSubmatch(sec, -1) {
				text := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(strings.ReplaceAll(tr[1], "</td>", " | "), "")
				holds := w.marker != "" && slices.ContainsFunc(append(slices.Clone(sums[v.ID]), w.rows[v.ID]...), func(p string) bool { return regexp.MustCompile(p).MatchString(text) })
				lined := w.marker != "" && strings.Contains(text, w.marker)
				unknown := strings.Contains(tr[1], "<td>unknown</td>") || strings.Contains(text, "not compared") // the verdict's word
				if holds && !lined && !unknown && !noted || !holds && (lined || unknown || strings.Contains(text, "incomplete")) {
					t.Errorf("%s: view %s: row holds the unit %v, marked %v %v %v: %s", w.name, v.ID, holds, lined, unknown, noted, text)
				}
			}
		}
		if w.name[0] == 'D' && !strings.Contains(section(t, html, "token_composition"), "<td>in</td><td>unknown</td>") { // F2
			t.Errorf("D: composition of units alone shows a known figure: %s", section(t, html, "token_composition"))
		}
	}
}

// Expected from: the F3 ruling ("a ticket's time is the union over its rows", re-review t-10662LOQ R2) and R5 (sort by the
// parsed time), with active_gap_s 120: the caller's gaps 4 + 4 s cover the child's 03-07 s, so QA-1 is 8s, never 12s; c3 at
// :02 then c2 and c4 at :02.500 three minutes after c1: 120 s capped, plus 0.5 s, plus 0 for the equal time = 120.5 s, 2m1s
// (the text order inverts c3's interval: 2m0s); c5's time does not parse: it sorts nowhere, labels no request (no ticket) and
// its time is named, never 0s (RULES Measurement and money: an unknown is never a fact), beside the 2m1s of the whole page.
func TestPageTime(t *testing.T) {
	order := map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", ""), model("c2", "10:03:02.500", ""),
		model("c3", "10:03:02", ""), model("c4", "10:03:02.500", ""), model("c5", "bad", "")}}
	for _, tc := range []struct {
		files map[string][]string
		want  []string
	}{{overlap, []string{"<td>QA-1</td><td></td><td>5</td><td>8s</td>"}}, {order, []string{"<td>QA-1</td><td></td><td>4</td><td>2m1s</td>",
		"<td>no ticket</td><td></td><td>1</td><td>unknown: 1 requests with no time</td>", "<td>Active time</td><td>2m1s (unknown: 1 requests with no time)</td>"}}} {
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
	testWrite(t, filepath.Join(pkg, "data", "dashboard.yaml"), `{"rows": [], "limits": {"human_wait_cap_s": 1800}}`)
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

// snapshot is every file under the roots by path with its bytes.
func snapshot(t *testing.T, roots ...string) map[string]string {
	t.Helper()
	m := map[string]string{}
	for _, root := range roots {
		if err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				b, rerr := os.ReadFile(p)
				m[p], err = string(b), rerr
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	return m
}

// Expected from: draft-b N4 test 1 and success 7: after the command no file outside <work_root>/dashboard/ is created or
// changed, so the key-and-sign grep finds nothing in what changed; the page holds a hit (control); one .gitignore whatever the VCS, a deleted
// one stays deleted. The two journal files that already hold `cost` are L-516LOQ's and are unchanged here.
func TestPagePlace(t *testing.T) {
	s := pageWorld(t)
	before := snapshot(t, s.Project, s.Work)
	html := buildPage(t, s)
	buildPage(t, s)
	money := regexp.MustCompile(`(?i)cost|price|usd|\$`)
	changed := 0
	for p, data := range snapshot(t, s.Project, s.Work) {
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
		} else if err := os.Symlink(target, p); err != nil {
			t.Skip(err)
		}
		err := page(s, built, &strings.Builder{})
		if err == nil || !strings.HasPrefix(err.Error(), "dashboard: not built: ") || !strings.Contains(err.Error(), "free the folder or set `work_root`") {
			t.Errorf("%s: %v", kind, err)
		}
		if _, err := Build(s, built); err == nil { // a caller that skips place (F11)
			t.Errorf("%s: Build read through the folder", kind)
		}
		if left, err := os.ReadDir(target); err != nil || len(left) != 0 {
			t.Errorf("%s: a file was written through the link", kind)
		}
	}
	if err := CheckArgs([]string{"page", "--end"}); err == nil || CheckArgs([]string{"page"}) != nil {
		t.Error("CheckArgs takes the verb page alone")
	}
}

// Expected from: draft-b N4 test 2 (axis 10): ru -> English and one line naming it; en -> no line; absent -> English and the
// row's own absent_means (the shipped key table says "English, printed").
func TestPageLanguage(t *testing.T) {
	for _, tc := range []struct{ value, want string }{{"ru", "doc_language is ru"}, {"en", ""}, {"", "doc_language is not set: English, printed"}} {
		s := pageWorld(t)
		if tc.value != "" {
			testWrite(t, filepath.Join(s.Work, "knowledge.yaml"), `{"version":1,"events":[{"kind":"set","seq":1,"key":"doc_language","value":"`+tc.value+`","by":"person","source":"answer:T1/1"}]}`)
		}
		html := buildPage(t, s)
		if has := strings.Contains(html, "doc_language"); has != (tc.want != "") || !strings.Contains(html, tc.want) {
			t.Errorf("%q: language line %v, want %q", tc.value, has, tc.want)
		}
	}
}

// Expected from: battery empty or absent input: no journal at all is a page with the warning, never a refusal.
func TestPageNoJournal(t *testing.T) {
	s := pageWorld(t)
	if err := os.Remove(filepath.Join(s.Work, "requests", "journal.jsonl")); err != nil {
		t.Fatal(err)
	}
	if html := buildPage(t, s); !strings.Contains(html, "no request journal") {
		t.Error("the page does not name the absent journal")
	}
}

// TestPageRefreshOff: the snapshot opened as a file shows the off line with the place as cmd.go::page prints it and a disabled button,
// and holds no script, so the meta policy stays whole (review t-10692LOQ F1; 1b N5: "the snapshot opened as a file -> the line shown").
func TestPageRefreshOff(t *testing.T) {
	html := buildPage(t, pageWorld(t))
	for _, want := range []string{
		`<p id="refresh-note" class="note">Refresh is off here. On the computer holding .light-factory/dashboard/index.html, run `,
		`<button id="refresh" disabled>Refresh</button>`,
		`default-src &#39;none&#39;`,
	} {
		if want == `default-src &#39;none&#39;` {
			want = `content="default-src 'none'; style-src 'unsafe-inline'"`
		}
		if !strings.Contains(html, want) {
			t.Errorf("snapshot lacks %q", want)
		}
	}
	if strings.Contains(html, "<script") {
		t.Error("the snapshot holds a script")
	}
}

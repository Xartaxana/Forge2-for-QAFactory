// card: L-608IMT (task t-10900IMT)

package dashboard

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/secret_rows"
)

const (
	reqA   = "r-00000001"
	reqB   = "r-00000002"
	tested = `{"tests_product":true,"checks":[{},{}],"targets":[{"name":"t1","weight":"main"}]}`
)

// whole is an id of the All table, never broken at its hyphen.
func whole(id string) string { return `<span class="whole">` + id + `</span>` }

// recordWorld is a project of requests A (LOCAL-1) and, when its files are given, B (LOCAL-2, newer); a file name that starts
// with `/` is the project's, any other the request's.
func recordWorld(t *testing.T, files ...map[string]string) local.Store {
	t.Helper()
	j := []string{start("10:00:01", "C", reqA, "LOCAL-1", "assigned"), start("10:01:00", "C", reqB, "LOCAL-2", "assigned")}[:len(files)]
	s := inProject(t, world(t, j, nil))
	for i, m := range files {
		for name, data := range m {
			p := filepath.Join(s.Work, "free", []string{reqA, reqB}[i], name)
			if rest, ok := strings.CutPrefix(name, "/"); ok {
				p = filepath.Join(s.Project, rest)
			}
			if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
				t.Fatal(err)
			}
			testWrite(t, p, data)
		}
	}
	return s
}

// defects is a save.json list: each word is `n:finder`, the file out/n.md and the title `<tag><n>`.
func defects(tag string, words ...string) string {
	out := make([]string, len(words))
	for i, w := range words {
		n, by, _ := strings.Cut(w, ":")
		out[i] = fmt.Sprintf(`{"title":"%s%s","file":"out/%s.md","found_by":"%s","confirmed":"repeated"}`, tag, n, n, by)
	}
	return `{"defects":[` + strings.Join(out, ",") + `]}`
}

// mark is a severity cell: the square and the word in the colour of its step.
func mark(step int, word string) string {
	return fmt.Sprintf(`<span class="sev s%d"><i class="sq"></i>%s</span>`, step, word)
}

// Expected from spec 20261223-testing-page Tests, by the shapes of the two runs: one request's bugs are found by 2 and 6;
// two requests with different tickets hold 6 bugs, a shared file's finder is the checker of the older one and its title the
// newer one's, and a file that is gone is one line.
func TestTestingRunShapes(t *testing.T) {
	two := map[string]string{"plan.json": tested,
		"save.json": defects("B", "1:executor", "2:executor", "3:check:1", "4:check:1", "5:check:1", "6:check:1", "7:check:1", "8:check:2")}
	for i := 1; i <= 8; i++ {
		two["/out/"+strconv.Itoa(i)+".md"] = "bug"
	}
	var by [2]int
	for _, r := range cellsOf(t, buildPage(t, recordWorld(t, two)), "testing") {
		if len(r) == 5 && strings.HasPrefix(r[1], "B") { // a bug of the request's own tab
			by[map[bool]int{true: 0, false: 1}[r[3] == "executor"]]++
		}
	}
	if by != [2]int{2, 6} {
		t.Errorf("bugs found by executor and checkers %v", by)
	}

	s := recordWorld(t,
		map[string]string{"plan.json": tested, "save.json": defects("A", "1:executor", "2:executor", "3:executor", "4:check:1", "5:check:1", "6:check:1"),
			"/out/2.md": "", "/out/3.md": "", "/out/4.md": "", "/out/5.md": "", "/out/6.md": "", "/out/7.md": ""},
		map[string]string{"plan.json": tested, "save.json": defects("B", "7:executor", "2:executor", "3:executor", "4:executor", "5:executor", "6:executor")})
	html := buildPage(t, s)
	no := mark(4, "not recorded")
	has(t, html, "testing", `<p class="k">Bugs of these requests</p><p class="v">6</p>`, "1 more: the file is gone",
		row("not recorded", "B4", no, "checker 1", "repeated", reqB+", "+reqA), row("not recorded", "B7", no, "executor", "repeated", reqB),
		`<label for="testing-1">LOCAL-2 · not recorded</label>`)
	if strings.Contains(html, "may repeat") || strings.Index(html, row(whole(reqB), whole("LOCAL-2"))) > strings.Index(html, row(whole(reqA), whole("LOCAL-1"))) {
		t.Error("a note on rows that all join, or the requests are not newest first")
	}
}

// Expected from spec 20261223-testing-page, the rules and Edges, one row per class of record.
func TestTestingRecords(t *testing.T) {
	state := func(kind string) string {
		return at("10:00:02", "running", "") + "\n" + at("10:00:03", kind, "") + "\n" + at("10:00:04", "gate", "")
	}
	full := `{"verdict":{"word":"not ready","why":"two tests fail"},"defects":[{"id":"BUG-1","title":"small","severity":"Low","scale":"low"},
		{"id":"BUG-2","title":"grave","severity":"S1","scale":"critical","file":"out/b.md"},{"title":"cyr","severity":"\u0442\u044f\u0436"},
		{"title":"cyr2","severity":"\u0441\u0440","scale":"medium"},{"title":"again","severity":"low","scale":"low"},{"title":"odd","severity":"critical","scale":5}],
		"tests":[{"level":"component","passed":2,"failed":0,"not_run":0,"list":[{"what":"adds up","result":"passed","why":null}]},
		{"level":"e2e and api","origin":"new","passed":1,"failed":1,"not_run":1,"run":"out/e.txt","list":[{"what":"books","test":"b_test::book","result":"failed","why":"BUG-2"},{"what":"pays","result":"Not run","why":"environment"}]},
		{"level":"api","passed":4,"failed":1,"not_run":0,"list":[{"what":"refuses","result":"flaky"},7]},
		{"level":"e2e and api","origin":"existing","passed":3,"failed":0,"not_run":0,"run":"out/x.txt"}],
		"questions_open":["plain?",{"title":"which login","text":"long","waits_for":"your word","number":4},{"title":"no whole number","number":1.5},{"text":"no name"}]}`
	named := "Checkout of the shop page with a very long name"
	pill := func(class, word string) string { return `<span class="pill ` + class + `">` + word + `</span>` }
	for _, c := range []struct {
		name  string
		files map[string]string
		want  []string
		not   []string
	}{
		{"did not test", map[string]string{"plan.json": `{"tests_product":false}`}, []string{"Not listed here: did not test the product: 1.", "none of these requests tested the product"}, []string{"testing-1"}},
		{"onboarding", map[string]string{"onboard.json": `{}`}, []string{"Not listed here: set up the project: 1."}, nil},
		{"no plan", map[string]string{"plan.json": `{`}, []string{"Not listed here: no readable plan: 1."}, nil},
		{"running, a plan and no more", map[string]string{"plan.json": tested}, []string{row("not recorded", whole(reqA), whole("LOCAL-1"), "open", "not recorded"), `<h3>not recorded</h3><p class="note">` + reqA + `</p>`,
			`<p class="k">Bugs of these requests</p><p class="v">not recorded</p><p class="v">unknown for requests: 1</p>`}, []string{"<svg width=", "cannot be read", "none recorded", "no bugs"}},
		{"an old record", map[string]string{"plan.json": `{"tests_product":true,"goal":"the goal"}`, "stages.jsonl": state("done"), "request.md": "check the login page",
			"save.json": `{"answer":"out/report.md","defects":[{"title":"d","severity":"low to medium"}],"not_checked":[{"what":"mail"}],"tests":[{"level":"api","passed":3,"failed":0,"not_run":0}],"questions_open":["why?"]}`},
			[]string{row("the goal", whole(reqA), whole("LOCAL-1"), "finished", "no verdict recorded", "1", "3", "0", "0", "1"), mark(2, "low to medium"),
				`<details class="lvl"><summary>api — 3: <span class="ok">3 passed</span></summary>`, `<p class="note">3 more passed, not listed</p>`, row("1", "why?", "not recorded")},
			[]string{"check the login page", "out/report.md", "mail"}},
		{"no bug, no question", map[string]string{"plan.json": tested, "save.json": `{"defects":[],"questions_open":[]}`},
			[]string{`<p class="v">no bugs</p>`, `<summary>Bugs of this request — no bugs</summary>`, `<h3>Questions open</h3><p class="note">none recorded</p>`}, nil},
		{"the second form", map[string]string{"plan.json": `{"tests_product":true,"title":"` + named + `","goal":"g"}`, "stages.jsonl": state("waiting"), "save.json": full},
			[]string{row(named, whole(reqA), whole("LOCAL-1"), "waits for you", "not ready", "6", "10", "2", "1", "4"), `<p class="k">Current pass rate</p><p class="v">76.92 %</p><p class="v">10 of 13 tests</p>`, `<label for="testing-1">LOCAL-1 · Checkout of the shop page with a very lo...</label>`, "<h3>" + named + "</h3>",
				`<p class="v">not ready</p><p class="v">` + mark(0, "S1 1"), mark(2, "\u0441\u0440 1"), mark(3, "Low 2"), mark(4, "\u0442\u044f\u0436 1") + "</p></div>",
				row("BUG-2", "grave", mark(0, "S1")), mark(0, "critical"), "<h3>Test traffic light</h3>", "<h3>Test pyramid</h3>",
				`<details class="lvl" open><summary>e2e and api — 6: <span class="ok">4 passed</span> · <span class="warn">1 failed</span> · <span class="skip">1 not run</span></summary>`,
				"4 more passed, not listed", "3 more, not listed", "1 more passed, not listed", `<details class="lvl"><summary>component — 2:`,
				row(`<span class="case"><span class="t">books</span><span class="id">b_test::book</span></span>`, "new", pill("p-bug", "failed"), "BUG-2"), row("pays", "new", pill("p-env", "Not run"), "environment"),
				row("adds up", "not recorded", pill("p-ok", "passed"), ""), row("refuses", "not recorded", pill("p-grey", "flaky"), "not recorded"), row("7", "not recorded", pill("p-grey", "not recorded")),
				row("1", "plain?", "not recorded"), row("4", "which login", "your word"), row("3", "no whole number", "not recorded"), row("4", "no name", "not recorded")},
			[]string{"two tests fail", "Not checked", "What was checked"}},
		{"a count nobody recorded", map[string]string{"plan.json": tested, "stages.jsonl": state("stopped"), "save.json": `{"tests":[{"level":"web","passed":4,"failed":null,"not_run":-1},{"level":"web","passed":1,"failed":1,"not_run":1,"list":"x"}]}`},
			[]string{"<td>stopped</td>", `<p class="k">Current pass rate</p><p class="v">not recorded</p>`, "<td>5</td><td>not recorded</td><td>not recorded</td>", `<details class="lvl" open><summary>web — not recorded:`, `<span class="warn">1 failed, the rest not recorded</span>`, "cannot be read: list is not a list"}, []string{"<svg width=", "not listed"}},
		{"all counts 0", map[string]string{"plan.json": tested, "save.json": `{"tests":[{"level":"api","passed":0,"failed":0,"not_run":0}]}`}, []string{"<td>0</td><td>0</td><td>0</td>"}, []string{"<svg width="}},
		{"1 beside 50000 is drawn, a long level name in two cut lines", map[string]string{"plan.json": tested, "save.json": `{"tests":[{"level":"` + strings.Repeat("y", 80) + `","passed":50000,"failed":0,"not_run":0},{"level":"ui","passed":0,"failed":1,"not_run":0}]}`},
			[]string{`<p class="v">99.99 %</p>`, `stroke-dasharray="3.54 291.77"`, `width="28.0"`, `width="210.0"`, ">50000</text>", ">" + strings.Repeat("y", 18) + "...</text>", "<title>" + strings.Repeat("y", 80) + "</title>", `<details class="lvl" open><summary>ui`}, nil},
		{"a word inside a word, a scale of no step, one word of two steps, an empty tier", map[string]string{"plan.json": tested, "save.json": `{"defects":[{"severity":"slow page"},{"severity":"not critical"},{"severity":"critical","scale":"S1"},
			{"severity":"high","scale":"critical"},{"severity":"High","scale":"low"}],"tests":[{"level":"web","passed":1,"failed":0,"not_run":0},{"level":"community","passed":1,"failed":0,"not_run":0},{"level":"api","passed":0,"failed":0,"not_run":0}]}`},
			[]string{mark(0, "not critical 1") + `</p><p class="v">` + mark(0, "critical 1"), mark(3, "High 1"), mark(4, "slow page 1"), `not listed</p></details><details class="lvl"><summary>community`}, []string{"<title>api</title>"}},
		{"a list against its counts, blank questions, a segment too narrow for three digits", map[string]string{"plan.json": tested, "save.json": `{"questions_open":["",{"title":" ","text":"real text"}],
			"tests":[{"level":"web","passed":1200,"failed":101,"not_run":0,"list":[]},{"level":"api","passed":10,"failed":1,"not_run":0,"list":[{"result":"failed"},{"result":"failed"},"x"]}]}`},
			[]string{`<p class="k">Current pass rate</p><p class="v">not recorded</p>`, "the list and the counts differ", "10 more passed, not listed", row("1", "real text", "not recorded"), `<p class="k">Questions open</p><p class="v">1</p>`}, []string{">101</text>"}},
		{"one passed of very many", map[string]string{"plan.json": tested, "save.json": `{"tests":[{"level":"ui","passed":1,"failed":99999,"not_run":0}]}`}, []string{`<p class="v">0.01 %</p><p class="v">1 of 100000 tests</p>`}, nil},
		{"every bug file gone", map[string]string{"plan.json": tested, "save.json": `{"defects":[{"file":"out/gone.md"}]}`}, []string{`<summary>Bugs of these requests — 0</summary>`}, nil},
		{"a folder is not a gone file", map[string]string{"plan.json": tested, "/out/d/keep": "", "save.json": `{"defects":[{"title":"dir","file":"out/d"}]}`},
			[]string{`<p class="k">Bugs of these requests</p><p class="v">1</p>`}, []string{"the file is gone"}},
		{"text is data", map[string]string{"plan.json": `{"tests_product":true,"title":"<script>SECRET"}`, "save.json": `{"verdict":{"word":"<script>\"SECRET\"","why":"SECRET"},"questions_open":"one",
			"tests":[{"level":"<script>SECRET","passed":1,"failed":0,"not_run":0,"list":[{"what":"<script>","why":"SECRET","test":"SECRET","result":"SECRET"}]}]}`},
			[]string{"&lt;script&gt;&#34;[x]&#34;", "<title>&lt;script&gt;[x]</title>", "cannot be read: questions_open is not a list"}, []string{"<script>", "SECRET"}},
		{"save null", map[string]string{"plan.json": tested, "save.json": `null`}, []string{"cannot be read: not an object"}, nil},
		{"save over the bound", map[string]string{"plan.json": tested, "save.json": strings.Repeat(" ", 1<<20) + "{}"}, []string{"exceeds read limit"}, nil},
		{"a bug file of the request's own", map[string]string{"plan.json": tested, "evidence.md": "", "save.json": `{"defects":[{"title":"own","file":".light-factory/free/` + reqA + `/evidence.md"}]}`},
			[]string{`<p class="k">Bugs of these requests</p><p class="v">1</p>`, "may repeat"}, nil},
	} {
		s := recordWorld(t, c.files)
		s.Redact = func(x string) string { return strings.ReplaceAll(x, "SECRET", "[x]") }
		html := buildPage(t, s)
		sec := section(t, html, "testing")
		for _, w := range c.want {
			if !strings.Contains(sec, w) {
				t.Errorf("%s: lacks %q in %s", c.name, w, sec)
			}
		}
		for _, w := range c.not {
			if strings.Contains(sec, w) {
				t.Errorf("%s: holds %q", c.name, w)
			}
		}
	}
}

// Expected from the spec's cell rule: a cell is cut at 200 characters and holds the whole text in its title; three defects in
// one file named again by a second request are three rows, not six.
func TestTestingCellsAndJoin(t *testing.T) {
	wide := string(rune(0x44f))
	long := strings.Repeat(wide, 201)
	three := `{"defects":[{"title":"` + long + `","file":"shop.py","found_by":"executor"},{"title":"b","file":"shop.py"},{"title":"c","file":"shop.py"}]}`
	s := recordWorld(t, map[string]string{"plan.json": tested, "save.json": three, "/shop.py": ""}, map[string]string{"plan.json": tested, "save.json": three})
	html := rawPage(t, s)
	has(t, html, "testing", `<td title="`+long+`">`+strings.Repeat(wide, 200)+"...</td>", `<p class="k">Bugs of these requests</p><p class="v">3</p>`, `<td title="shop.py">not recorded</td>`)
}

// Expected from review findings 4 and 5 and the spec's join: a place with its anchor is one bug in any spelling of its path;
// finding 2: a list nobody read is counted, never taken as empty.
func TestTestingJoinKey(t *testing.T) {
	s := recordWorld(t, map[string]string{"plan.json": tested, "/out/r.md": "", "/out/x.md": ""},
		map[string]string{"plan.json": tested, "save.json": `{"defects":[{"title":"new","file":"out/r.md#2"},{"file":"out/x.md"}]}`})
	testWrite(t, filepath.Join(s.Work, "free", reqA, "save.json"), `{"defects":[{"file":"out/r.md#1"},{"file":"out/r.md#2","found_by":"check:2"},{"file":"out/r.md#3"},{"file":"`+
		filepath.ToSlash(s.Project)+`/out/../out/x.md"}]}`)
	has(t, buildPage(t, s), "testing", `<p class="k">Bugs of these requests</p><p class="v">4</p>`,
		row("not recorded", "new", mark(4, "not recorded"), "checker 2", "not recorded", reqB+", "+reqA))
	testWrite(t, filepath.Join(s.Work, "free", reqB, "save.json"), `{`)
	has(t, buildPage(t, s), "testing", `<p class="v">4</p><p class="v">`+mark(4, "not recorded 4")+`</p><p class="v">unknown for requests: 1</p>`)
}

// Expected from re-review t-10903IMT A1: what the shipped table masks on a line stays masked when the page makes one line of the
// text, whatever ends its lines or hides in its header name; the request's words and a record's text alike.
func TestTestingOneLineSecrets(t *testing.T) {
	pkg, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	redact, err := secretrows.Load(pkg)
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"lone CR":               "Check login\rAuthorization: Basic dXNlcjpwYXNz\rplease",
		"line separator":        "Check login" + string(rune(0x2028)) + "Authorization: Basic dXNlcjpwYXNz" + string(rune(0x2028)) + "please",
		"mark inside the name":  "Check login\ncoo" + string(rune(0x200e)) + "kie: sid=dXNlcjpwYXNz; a=b\nplease",
		"token on its own line": "Check login\nBearer\ndXNlcjpwYXNzdXNlcjpwYXNz\nplease",
	} {
		why, err := json.Marshal(text)
		if err != nil {
			t.Fatal(err)
		}
		s := recordWorld(t, map[string]string{"plan.json": tested, "request.md": text, "save.json": `{"verdict":{"word":"ready","why":` + string(why) + `},"questions_open":[{"q":"a<b","cookie":"sid=dXNlcjpwYXNz"}]}`})
		s.Redact = redact
		if sec := section(t, rawPage(t, s), "testing"); strings.Contains(sec, "dXNlcjpwYXNz") || !strings.Contains(sec, "a&lt;b") || strings.Count(sec, "Check login") < 2 {
			t.Errorf("%s: %s", name, sec)
		}
	}
}

// Expected from re-review t-10905IMT 2: an honest text whose first line is a header's name stays readable.
func TestTestingHonestHeaderName(t *testing.T) {
	s := recordWorld(t, map[string]string{"plan.json": tested, "save.json": `{"questions_open":["Set-Cookie:\nSameSite=Lax is missing on /login; is that wanted?"]}`})
	pkg, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if s.Redact, err = secretrows.Load(pkg); err != nil {
		t.Fatal(err)
	}
	has(t, buildPage(t, s), "testing", "Set-Cookie: SameSite=Lax is missing on /login; is that wanted?")
}

// Expected from re-review t-10903IMT A3: with no final record a broken work.json says so, the plan's older questions do not stand in for it.
func TestTestingQuestionsOfTheLastFile(t *testing.T) {
	plan := `{"tests_product":true,"questions_open":["older one"]}`
	has(t, buildPage(t, recordWorld(t, map[string]string{"plan.json": plan})), "testing", "older one")
	s := recordWorld(t, map[string]string{"plan.json": plan, "work.json": "{"})
	has(t, buildPage(t, s), "testing", `<p class="v">cannot be read: not JSON</p>`)
	if strings.Contains(section(t, buildPage(t, s), "testing"), "older one") {
		t.Error("the plan's question stands in for a broken work.json")
	}
}

// Expected from review finding 1: a journal warning stands on the All tab, with no request and beside requests; a warning on the
// cost figures does not (re-review t-10903IMT A2).
func TestTestingJournalWarning(t *testing.T) {
	absent := inProject(t, world(t, nil, nil))
	if err := os.Remove(filepath.Join(absent.Work, "requests", "journal.jsonl")); err != nil {
		t.Fatal(err)
	}
	has(t, buildPage(t, absent), "testing", `<p class="note">no request journal</p>`)
	has(t, buildPage(t, inProject(t, world(t, []string{"{", start("10:00:01", "C", reqA, "LOCAL-1", "assigned")}, nil))), "testing", `<p class="note">invalid journal lines`)
	shared := []string{human("10:00:00"), model("c1", "10:00:02", "")}
	html := buildPage(t, inProject(t, world(t, []string{start("10:00:01", "C", reqA, "LOCAL-1", "assigned"), start("10:00:01", "D", reqB, "LOCAL-2", "assigned")},
		map[string][]string{"C.jsonl": shared, "D.jsonl": shared})))
	has(t, html, "warnings", "copied history: 1")
	if strings.Contains(section(t, html, "testing"), "copied history") {
		t.Error("a cost warning stands on the Testing tab")
	}
}

// Expected from spec 20261224-run-metrics R1, R2 and Edges: the three cards of the launches, in the old order.
func TestTestingRunMetrics(t *testing.T) {
	line := func(purpose string, ran, first, passed, again int, both string) string {
		return fmt.Sprintf(`{"on_purpose":%s,"ran":%d,"first":%d,"first_passed":%d,"again":%d,"both":%s}`+"\n", purpose, ran, first, passed, again, both)
	}
	shown := func(label string, values ...string) string {
		return `<p class="k">` + label + `</p><p class="v">` + strings.Join(values, `</p><p class="v">`) + "</p></div>"
	}
	none := []string{shown("First-attempt pass rate", "not recorded"), shown("Duplicate execution", "not recorded"), shown("Flaky evidence rate", "not recorded")}
	const skipped = ", 2 of 4 launches not counted"
	for name, c := range map[string]struct {
		runs string
		want []string
	}{
		"a repeat on purpose, one name twice": {line("false", 10, 10, 8, 0, `[]`) + line("false", 10, 2, 1, 3, `[" a::x "]`) + line("true", 5, 0, 0, 5, `["a::x","b::y"]`),
			[]string{shown("First-attempt pass rate", "75 %", "9 of 12 tests") + `<div class="card a0">` + shown("Current pass rate", "not recorded") + `<div class="card a0">` +
				shown("Duplicate execution", "12 %", "3 of 25 test runs") + `<div class="card a0">` + shown("Flaky evidence rate", "16.67 %", "2 of 12 tests")}},
		"torn, impossible and unknown": {line("false", 4, 4, 4, 0, `[]`) + `{"ran":4,"fi` + "\n" + line("false", 3, 2, 3, 1, `[]`) + line("false", 2, 0, 0, 3, `null`),
			[]string{shown("First-attempt pass rate", "100 %", "4 of 4 tests"+skipped), shown("Duplicate execution", "14.29 %", "1 of 7 test runs"+skipped),
				shown("Flaky evidence rate", "0 %", "0 of 6 tests"+skipped)}},
		"a later stage knows no first": {"\ufeff" + line("false", 10, 10, 9, 0, `[]`) + `{"on_purpose":true,"ran":10,"first":null,"first_passed":null,"again":10,"both":["a::x"]}`,
			[]string{shown("First-attempt pass rate", "90 %", "9 of 10 tests, 1 of 2 launches not counted"), shown("Flaky evidence rate", "10 %", "1 of 10 tests, 1 of 2 launches not counted")}},
		"a purpose nobody said, more first than ran": {line("null", 10, 10, 9, 10, `[]`) + line("false", 2, 3, 3, 0, `[]`),
			[]string{shown("First-attempt pass rate", "90 %", "9 of 10 tests, 1 of 2 launches not counted"), shown("Duplicate execution", "0 %", "0 of 2 test runs, 1 of 2 launches not counted")}},
		"more names than tests":   {line("false", 1, 1, 1, 0, `["a","b"]`), []string{shown("Flaky evidence rate", "not recorded")}},
		"no file":                 {"", none},
		"a divisor of 0":          {line("false", 0, 0, 0, 0, `[]`), none},
		"its text is never shown": {line(`"<script>SECRET"`, 1, 1, 1, 0, `["<script>SECRET"]`), []string{shown("Flaky evidence rate", "100 %", "1 of 1 tests")}},
	} {
		files := map[string]string{"plan.json": tested}
		if c.runs != "" {
			files["runs.jsonl"] = c.runs
		}
		sec := section(t, buildPage(t, recordWorld(t, files)), "testing")
		for _, w := range c.want {
			if !strings.Contains(sec, w) {
				t.Errorf("%s: lacks %q in %s", name, w, sec)
			}
		}
		if strings.Contains(sec, "<script>") || strings.Contains(sec, "SECRET") {
			t.Errorf("%s: shows the file's text", name)
		}
	}
}

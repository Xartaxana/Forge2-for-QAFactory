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

// account is the targets list of a tester over t1..t7.
func account(looks ...int) string {
	out := make([]string, len(looks))
	for i, n := range looks {
		out[i] = fmt.Sprintf(`{"target":"t%d","looks":%d,"not_looked":"%s"}`, i+1, n, map[bool]string{true: "covered before"}[n == 0])
	}
	return "[" + strings.Join(out, ",") + "]"
}

// Expected from spec 20261223-testing-page Tests, by the shapes of the two runs: one request's looks are 34, 13 and 8 and its
// bugs are found by 2 and 6; two requests with different tickets hold 6 bugs, a shared file's finder is the checker of the
// older one and its title the newer one's, and a file that is gone is one line.
func TestTestingRunShapes(t *testing.T) {
	two := map[string]string{"plan.json": `{"tests_product":true,"checks":[{},{}],"targets":[{"name":"t1","weight":"main"},{"name":"t2","weight":"main"},{"name":"t3","weight":"main"},{"name":"t4","weight":"main"},{"name":"t5","weight":"ordinary"},{"name":"t6","weight":"ordinary"},{"name":"t7","weight":"ordinary"}]}`,
		"work.json":   `{"targets":` + account(6, 10, 4, 5, 4, 3, 2) + `}`,
		"checks/1.md": "```targets\n" + account(2, 2, 2, 1, 3, 2, 1) + "\n```\n", "checks/2.md": "```targets\n" + account(1, 0, 0, 2, 1, 3, 1) + "\n```\n",
		"save.json": defects("B", "1:executor", "2:executor", "3:check:1", "4:check:1", "5:check:1", "6:check:1", "7:check:1", "8:check:2")}
	for i := 1; i <= 8; i++ {
		two["/out/"+strconv.Itoa(i)+".md"] = "bug"
	}
	var sums [3]int
	var by [2]int
	for _, r := range cellsOf(t, buildPage(t, recordWorld(t, two)), "testing") {
		if len(r) == 5 && strings.HasPrefix(r[0], "t") && len(r[0]) == 2 { // target, weight, three testers
			for i := range sums {
				n, err := strconv.Atoi(r[2+i])
				if err != nil && r[2+i] != "-" {
					t.Error(err)
				}
				sums[i] += n
			}
		}
		if len(r) == 5 && strings.HasPrefix(r[0], "B") { // a bug of the request's own tab
			by[map[bool]int{true: 0, false: 1}[r[2] == "executor"]]++
		}
	}
	if sums != [3]int{34, 13, 8} || by != [2]int{2, 6} {
		t.Errorf("looks %v, bugs found by executor and checkers %v", sums, by)
	}

	s := recordWorld(t,
		map[string]string{"plan.json": tested, "save.json": defects("A", "1:executor", "2:executor", "3:executor", "4:check:1", "5:check:1", "6:check:1"),
			"/out/2.md": "", "/out/3.md": "", "/out/4.md": "", "/out/5.md": "", "/out/6.md": "", "/out/7.md": ""},
		map[string]string{"plan.json": tested, "save.json": defects("B", "7:executor", "2:executor", "3:executor", "4:executor", "5:executor", "6:executor")})
	html := buildPage(t, s)
	has(t, html, "testing", `<p class="k">Bugs of the project</p><p class="v">6</p>`, "1 more: the file is gone",
		row("B4", "not recorded", "checker 1", "repeated", reqB+", "+reqA, "out/4.md"), row("B7", "not recorded", "executor", "repeated", reqB, "out/7.md"),
		`<label for="testing-1">LOCAL-2 · `+reqB+`</label>`)
	if strings.Contains(html, "may repeat") || strings.Index(html, row(reqB, "LOCAL-2")) > strings.Index(html, row(reqA, "LOCAL-1")) {
		t.Error("a note on rows that all join, or the requests are not newest first")
	}
}

// Expected from spec 20261223-testing-page, the rules and Edges, one row per class of record.
func TestTestingRecords(t *testing.T) {
	long := strings.Repeat("x", 201)
	state := func(kind string) string {
		return at("10:00:02", "running", "") + "\n" + at("10:00:03", kind, "") + "\n" + at("10:00:04", "gate", "")
	}
	full := `{"verdict":{"word":"not ready","why":"two tests fail"},"tests":[{"level":"api","origin":"new","passed":3,"failed":1,"not_run":0,"run":"out/run.txt"},{"level":"API","origin":"existing","passed":2,"failed":0,"not_run":0}],"not_checked":[{"what":"mail","why":"no stand","waits_for":"environment"}],"defects":[{"title":"d","severity":"high","found_by":"check:2","file":"../x.md"}],"questions_open":["` + long + `"]}`
	for _, c := range []struct {
		name  string
		files map[string]string
		want  []string
		not   []string
	}{
		{"did not test", map[string]string{"plan.json": `{"tests_product":false}`}, []string{"Not listed here: did not test the product: 1.", "no request has tested the product yet"}, []string{"testing-1"}},
		{"onboarding", map[string]string{"onboard.json": `{}`}, []string{"Not listed here: set up the project: 1."}, nil},
		{"no plan", map[string]string{"plan.json": `{`}, []string{"Not listed here: no readable plan: 1."}, nil},
		{"running, a plan and no more", map[string]string{"plan.json": tested}, []string{row("not recorded", reqA, "LOCAL-1", "open", "not recorded"), "checker 2: not recorded", row("t1", "main", "-", "-", "-"),
			`<p class="k">Bugs of the project</p><p class="v">not recorded</p><p class="v">unknown for requests: 1</p>`}, []string{"<svg", "cannot be read", "none recorded"}},
		{"an old record", map[string]string{"plan.json": tested, "stages.jsonl": state("done"), "request.md": "check the login page", "save.json": `{"answer":"out/report.md","defects":[],"questions_open":[]}`},
			[]string{`<p class="note">What was asked: check the login page</p>`, row("check the login page", reqA, "LOCAL-1", "finished", "no verdict asked or recorded", "none recorded", "not recorded", "not recorded", "not recorded", "none recorded"), "not recorded; see the answer: out/report.md"}, nil},
		{"the new fields", map[string]string{"plan.json": tested, "stages.jsonl": state("waiting"), "save.json": full, "checks/1.md": "no block"},
			[]string{row(reqA, "LOCAL-1", "waits for you", "not ready", "1", "5", "1", "0", "1"), `<p class="k">Verdict</p><p class="v">not ready</p><p class="v">two tests fail</p>`, `<p class="k">Questions open</p><p class="v">1</p>`, row("api", "new", "3", "1", "0", "out/run.txt"), row("API", "existing", "2", "0", "0", "not recorded"),
				"passed 5</li>", "failed 1</li>", "not run 0</li>", "api: passed 3, failed 1, not run 0", `style="width:100.0%"`, `style="width:50.0%"`, row("mail", "no stand", "environment"),
				row("d", "high", "checker 2", "not recorded", "../x.md"), "may repeat", "<p>" + long, "checker 1: cannot be read: no list of what was looked at"}, nil},
		{"a count nobody recorded", map[string]string{"plan.json": tested, "stages.jsonl": state("stopped"), "save.json": `{"tests":[{"level":"web","passed":4,"failed":null,"not_run":-1},{"level":"web","passed":1,"failed":1,"not_run":1}]}`},
			[]string{"<td>stopped</td>", "<td>5</td><td>not recorded</td><td>not recorded</td>", row("web", "not recorded", "4", "not recorded", "-1", "not recorded")}, []string{"<svg"}},
		{"all counts 0", map[string]string{"plan.json": tested, "save.json": `{"tests":[{"level":"api","passed":0,"failed":0,"not_run":0}]}`}, []string{"<td>0</td><td>0</td><td>0</td>"}, []string{"<svg"}},
		{"looks and added targets", map[string]string{"plan.json": `{"tests_product":true,"targets":[{"name":"t1"},{"name":"t2"},{"name":"t3"},{"name":"t4"}]}`,
			"work.json": `{"targets":[{"target":" T1 ","looks":1.5},{"target":"t2","looks":"3","not_looked":"later"},{"target":"t3","looks":1,"looks":null},{"target":"t4","not_looked":"stand down"},{"target":"t4","looks":9},{"target":"new one","looks":2}]}`},
			[]string{row("t1", "not recorded", "1.5"), row("t2", "not recorded", "-"), "executor: later", row("t3", "not recorded", "-"), row("t4", "not recorded", "9"), row("new one", "added", "2")}, nil},
		{"a broken plan list is said beside the rows", map[string]string{"plan.json": `{"tests_product":true,"targets":"x","checks":"y"}`, "work.json": `{"targets":[{"target":"t9","looks":2}]}`},
			[]string{"cannot be read: targets is not a list", "cannot be read: checks is not a list", row("t9", "added", "2")}, nil},
		{"a small share is drawn", map[string]string{"plan.json": tested, "save.json": `{"tests":[{"level":"api","passed":10000,"failed":2,"not_run":0},{"level":"ui","passed":0,"failed":1,"not_run":0}]}`},
			[]string{`stroke-dasharray="1.0 99.0"`, `style="width:1.0%"`, `;min-width:3px`, `</i></div><p class="level">api:`}, nil},
		{"a folder is not a gone file", map[string]string{"plan.json": tested, "/out/d/keep": "", "save.json": `{"defects":[{"title":"dir","file":"out/d"}]}`},
			[]string{`<p class="k">Bugs of the project</p><p class="v">1</p>`}, []string{"the file is gone"}},
		{"no targets", map[string]string{"plan.json": `{"tests_product":true}`, "work.json": `{"targets":[]}`}, []string{"no targets recorded"}, nil},
		{"text is data", map[string]string{"plan.json": tested, "save.json": `{"verdict":{"word":"<script>\"SECRET\"","why":"\u043e\u043a"},"questions_open":"one"}`},
			[]string{"&lt;script&gt;&#34;[x]&#34;", string([]rune{0x43e, 0x43a}), "cannot be read: questions_open is not a list"}, []string{"<script>", "SECRET"}},
		{"save null", map[string]string{"plan.json": tested, "save.json": `null`}, []string{"cannot be read: not an object"}, nil},
		{"save over the bound", map[string]string{"plan.json": tested, "save.json": strings.Repeat(" ", 1<<20) + "{}"}, []string{"exceeds read limit"}, nil},
		{"a bug file of the request's own", map[string]string{"plan.json": tested, "evidence.md": "", "save.json": `{"defects":[{"title":"own","file":".light-factory/free/` + reqA + `/evidence.md"}]}`},
			[]string{`<p class="k">Bugs of the project</p><p class="v">1</p>`, "may repeat"}, nil},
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
	has(t, html, "testing", `<td title="`+long+`">`+strings.Repeat(wide, 200)+"...</td>", `<p class="k">Bugs of the project</p><p class="v">3</p>`)
}

// Expected from review findings 4 and 5 and the spec's join: a place with its anchor is one bug in any spelling of its path;
// finding 2: a list nobody read is counted, never taken as empty.
func TestTestingJoinKey(t *testing.T) {
	s := recordWorld(t, map[string]string{"plan.json": tested, "/out/r.md": "", "/out/x.md": ""},
		map[string]string{"plan.json": tested, "save.json": `{"defects":[{"title":"new","file":"out/r.md#2"},{"file":"out/x.md"}]}`})
	testWrite(t, filepath.Join(s.Work, "free", reqA, "save.json"), `{"defects":[{"file":"out/r.md#1"},{"file":"out/r.md#2","found_by":"check:2"},{"file":"out/r.md#3"},{"file":"`+
		filepath.ToSlash(s.Project)+`/out/../out/x.md"}]}`)
	has(t, buildPage(t, s), "testing", `<p class="k">Bugs of the project</p><p class="v">4</p></div>`,
		row("new", "not recorded", "checker 2", "not recorded", reqB+", "+reqA, "out/r.md#2"))
	testWrite(t, filepath.Join(s.Work, "free", reqB, "save.json"), `{`)
	has(t, buildPage(t, s), "testing", `<p class="v">4</p><p class="v">unknown for requests: 1</p>`)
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

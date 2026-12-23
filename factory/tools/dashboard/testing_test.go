// card: L-608IMT (task t-10900IMT)

package dashboard

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"factory/tools/local"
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
		{"did not test", map[string]string{"plan.json": `{"tests_product":false}`}, []string{"1 requests did not test the product, 0 set up", "no request has tested the product yet"}, []string{"testing-1"}},
		{"onboarding", map[string]string{"onboard.json": `{}`}, []string{"0 requests did not test the product, 1 set up the project, 0 have no plan"}, nil},
		{"no plan", map[string]string{"plan.json": `{`}, []string{"1 have no plan that can be read"}, nil},
		{"running, a plan and no more", map[string]string{"plan.json": tested}, []string{row(reqA, "LOCAL-1", "open", "cannot be read: the file is missing"), "checker 2: cannot be read: the file is missing", row("t1", "main", "-", "-", "-")}, []string{"<svg"}},
		{"an old record", map[string]string{"plan.json": tested, "stages.jsonl": state("done"), "save.json": `{"answer":"out/report.md","defects":[],"questions_open":[]}`},
			[]string{row(reqA, "LOCAL-1", "finished", "no verdict asked or recorded", "none recorded", "not recorded", "not recorded", "not recorded", "none recorded"), "not recorded; see the answer: out/report.md"}, nil},
		{"the new fields", map[string]string{"plan.json": tested, "stages.jsonl": state("waiting"), "save.json": full, "checks/1.md": "no block"},
			[]string{row(reqA, "LOCAL-1", "waits for you", "not ready", "1", "5", "1", "0", "1"), "two tests fail", row("api", "new", "3", "1", "0", "out/run.txt"), row("API", "existing", "2", "0", "0", "not recorded"),
				"passed 5</li>", "failed 1</li>", "not run 0</li>", "api: passed 3, failed 1, not run 0", `style="width:100.0%"`, `style="width:50.0%"`, row("mail", "no stand", "environment"),
				row("d", "high", "checker 2", "not recorded", "../x.md"), "may repeat", `<p class="note">` + long, "checker 1: cannot be read: no list of what was looked at"}, nil},
		{"a count nobody recorded", map[string]string{"plan.json": tested, "stages.jsonl": state("stopped"), "save.json": `{"tests":[{"level":"web","passed":4,"failed":null,"not_run":-1}]}`},
			[]string{"<td>stopped</td>", "<td>4</td><td>not recorded</td><td>not recorded</td>", row("web", "not recorded", "4", "not recorded", "-1", "not recorded")}, []string{"<svg"}},
		{"all counts 0", map[string]string{"plan.json": tested, "save.json": `{"tests":[{"level":"api","passed":0,"failed":0,"not_run":0}]}`}, []string{"<td>0</td><td>0</td><td>0</td>"}, []string{"<svg"}},
		{"looks and added targets", map[string]string{"plan.json": `{"tests_product":true,"targets":[{"name":"t1"},{"name":"t2"},{"name":"t3"}]}`,
			"work.json": `{"targets":[{"target":" T1 ","looks":1.5},{"target":"t2","looks":"3","not_looked":"later"},{"target":"t3","looks":1,"looks":null},{"target":"new one","looks":2}]}`},
			[]string{row("t1", "not recorded", "1.5"), row("t2", "not recorded", "-"), "executor: later", row("t3", "not recorded", "-"), row("new one", "added", "2")}, nil},
		{"no targets", map[string]string{"plan.json": `{"tests_product":true}`, "work.json": `{"targets":[]}`}, []string{"no targets recorded"}, nil},
		{"text is data", map[string]string{"plan.json": tested, "save.json": `{"verdict":{"word":"<script>\"SECRET\"","why":"\u043e\u043a"},"questions_open":"one"}`},
			[]string{"&lt;script&gt;&#34;[x]&#34;", string([]rune{0x43e, 0x43a}), "cannot be read: questions_open is not a list"}, []string{"<script>", "SECRET"}},
		{"save null", map[string]string{"plan.json": tested, "save.json": `null`}, []string{"cannot be read: not an object"}, nil},
		{"save a list", map[string]string{"plan.json": tested, "save.json": `[]`}, []string{"cannot be read: not an object"}, nil},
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

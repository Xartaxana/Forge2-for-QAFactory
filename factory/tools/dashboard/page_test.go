// card: t-10656LOQ (node N4 PAGE; tests of the page, its place and its language line)

package dashboard

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"factory/tools/local"
)

const built = "2026-12-19T12:00:00Z"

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
	s := world(t, j, map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", ""),
		strings.Replace(model("c2", "10:00:05", ""), `"name":"Task"`, `"name":"x"`, 1), rich("c3", "10:00:09", `m"1`, "<script>x</script>"), model("c4", "10:20:00", "")}})
	s.Project = t.TempDir()
	work := filepath.Join(s.Project, ".light-factory") // the knowledge reader holds the work root to the project's own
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
	at, _ := time.Parse(time.RFC3339, built)
	var out strings.Builder
	if err := page(s, at, &out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(s.Work, folder, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Expected from: draft-b N4 test 1: every view of the shipped rows, tool and model text escaped, no foreign src or href, the
// currency sign, and a sum with an unknown part never "agree".
func TestPageViews(t *testing.T) {
	s := pageWorld(t)
	if err := os.MkdirAll(filepath.Join(s.Work, folder), 0o700); err != nil {
		t.Fatal(err)
	}
	testWrite(t, filepath.Join(s.Work, folder, "rates.yaml"), `- {"model": "m1", "in": 1, "out": 2, "cache_read": 3, "cache_write": 4, "cache_write_1h": 5, "currency": "USD", "tariff_date": "2026-12-01", "source": "s", "basis": "project"}`+"\n")
	html := buildPage(t, s)
	c, err := loadConfig("../..")
	if err != nil || len(c.Rows) != 9 {
		t.Fatalf("shipped rows: %d %v", len(c.Rows), err)
	}
	for _, r := range c.Rows {
		if !strings.Contains(html, `id="`+r.ID+`"`) {
			t.Errorf("view %s absent", r.ID)
		}
	}
	for _, want := range []string{"&lt;script&gt;x&lt;/script&gt;", "$0.", "built " + built, "not compared"} {
		if !strings.Contains(html, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(html, "<script>") || strings.Contains(html, `m"1`) || !strings.Contains(html, "m&#34;1") {
		t.Error("a tool name or a model id was not escaped to text")
	}
	if regexp.MustCompile(`(src|href)="[^#]`).MatchString(html) || regexp.MustCompile(`https?:`).MatchString(html) {
		t.Error("a src or href leaves the page")
	}
	if raw := regexp.MustCompile(`>(col|title|sum|tbl)_`).FindString(html); raw != "" {
		t.Errorf("a label shows as its key: %s", raw)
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
// changed, so the key-and-sign grep finds nothing in what changed; the page holds a hit (control); one .gitignore, a deleted one
// stays deleted. The two journal files that already hold `cost` are L-516LOQ's and are unchanged here.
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
		if rel, _ := filepath.Rel(s.Work, p); !strings.HasPrefix(filepath.ToSlash(rel), folder+"/") {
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
	other := pageWorld(t) // no VCS marker: nothing is written for it
	if err := os.Remove(filepath.Join(other.Project, ".git")); err != nil {
		t.Fatal(err)
	}
	buildPage(t, other)
	if _, err := os.Lstat(filepath.Join(other.Work, folder, ".gitignore")); err == nil {
		t.Error("a .gitignore for a project with no VCS")
	}
}

// Expected from: draft-b N4 edges: a folder the page cannot use is `dashboard: not built: <why>` with the door, and a
// linked folder is refused with nothing written through it.
func TestPageNotBuilt(t *testing.T) {
	at, _ := time.Parse(time.RFC3339, built)
	for _, kind := range []string{"file", "link"} {
		s := pageWorld(t)
		target := t.TempDir()
		p := filepath.Join(s.Work, folder)
		if kind == "file" {
			testWrite(t, p, "x")
		} else if err := os.Symlink(target, p); err != nil {
			t.Skip(err)
		}
		err := page(s, at, &strings.Builder{})
		if err == nil || !strings.HasPrefix(err.Error(), "dashboard: not built: ") || !strings.Contains(err.Error(), "free the folder or set `work_root`") {
			t.Errorf("%s: %v", kind, err)
		}
		if left, _ := os.ReadDir(target); len(left) != 0 {
			t.Errorf("%s: a file was written through the link", kind)
		}
	}
	if err := CheckArgs([]string{"page", "--end"}); err == nil || CheckArgs([]string{"page"}) != nil {
		t.Error("CheckArgs takes the verb page alone")
	}
}

// Expected from: draft-b N4 test 2 (axis 10): ru -> English and one line naming it; en -> no line; absent -> English and the
// row's own absent_means, read from the shipped key table.
func TestPageLanguage(t *testing.T) {
	keys, err := os.ReadFile("../../data/knowledge-keys.yaml")
	if err != nil {
		t.Fatal(err)
	}
	means := regexp.MustCompile(`"key":"doc_language"[^}]*"absent_means":"([^"]*)"`).FindSubmatch(keys)
	for _, tc := range []struct{ value, want string }{{"ru", "doc_language is ru"}, {"en", ""}, {"", "doc_language is not set: " + string(means[1])}} {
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

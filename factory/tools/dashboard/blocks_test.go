// card: L-640IMT (task t-10972IMT; spec 20261224-factory-blocks)

package dashboard

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/testpkg"
)

// findingFile is the n-th file of collect/findings; row is `kind,text,task,version,day`, a row without it is torn.
func findingFile(t *testing.T, s local.Store, n int, row string) {
	t.Helper()
	data := "{torn"
	if f := strings.Split(row, ","); len(f) == 5 {
		data = line(map[string]any{"kind": f[0], "text": f[1], "task": f[2], "factory_version": f[3], "at": f[4] + "T10:00:00Z"})
	}
	testpkg.Must(t, os.MkdirAll(filepath.Join(s.Work, "collect", "findings"), 0o700))
	testWrite(t, filepath.Join(s.Work, "collect", "findings", fmt.Sprintf("20261201T000000Z-%d.json", n)), data)
}

// rowsOf is the table rows of one block of a panel, the cells joined, hover titles dropped.
func rowsOf(panel, class string) (out []string) {
	_, rest, _ := strings.Cut(panel, `<div class="blk `+class+`">`)
	rest, _, _ = strings.Cut(rest, `<div class="blk `)
	for _, tr := range regexp.MustCompile(`<tr><td.*</tr>`).FindAllString(rest, -1) {
		out = append(out, regexp.MustCompile(`<[^>]+>`).ReplaceAllString(strings.ReplaceAll(tr, "</td><td", "</td>|<td"), ""))
	}
	return out
}

// says checks that each word stands in the text, and each word after a `!` does not.
func says(t *testing.T, name, text string, words ...string) {
	t.Helper()
	for _, w := range words {
		if bare, not := strings.CutPrefix(w, "!"); strings.Contains(text, bare) == not {
			t.Errorf("%s: %q", name, w)
		}
	}
}

// Expected from the spec, sections 1, 2, 4, 5 and test lines 5 to 8, counted by hand: of six files on this version two are
// one text of two requests (one row, the newest's number and day) and one is that text of another kind, so 3 rows; an older
// one stands in the fold; the build is on 2026-12-19, so 2026-12-01 is 2 weeks old; a return of two problems is 1 hand-in
// and 2 reasons; an archived request leaves its finding and need, with its ticket, and no case.
func TestBlockPage(t *testing.T) {
	s := recordWorld(t, map[string]string{"stages.jsonl": rows(`gate_return,"stage":"p","problems":["a","b"]`, "done")}, map[string]string{})
	s.Version = "v2"
	for n, row := range []string{
		"broken,the  brief breaks," + reqA + ",v2,2026-12-01",
		"broken,the brief breaks," + reqB + ",v2,2026-12-10",
		"missing,the brief breaks,,v2,2026-12-09",
		"odd smell,a new thing," + reqB + ",v2,never",
		"broken,an old fault," + reqA + ",v1,2026-12-02",
		"torn",
	} {
		findingFile(t, s, n+1, row)
	}
	testpkg.Ok(knowledge.Add(s, knowledge.Entry{Text: "no account", Need: "environment", Source: "request " + reqA}))(t)
	html := buildPage(t, s)
	all := panel(t, html, 0)
	want := []string{"F-2|the brief breaks|broken|LOCAL-2 and 1 more|2026-12-10|1 wk",
		"F-3|the brief breaks|missing tool, file or access|outside a request|2026-12-09|1 wk",
		"F-4|a new thing|odd smell|LOCAL-2|unknown|unknown", "F-5|an old fault|broken|LOCAL-1|2026-12-02|2 wk"}
	if got := rowsOf(all, "a0"); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("findings:\n%s", strings.Join(got, "\n"))
	}
	says(t, "All", all, "Findings about the factory: 3 to fix", "1 met on other versions of the factory: may be fixed since</summary>",
		"1 file cannot be read: 20261201T000000Z-6.json: ", "<li class=\"s4\"><i></i>other 1</li>", "What the factory still needs from the project: 1 open",
		"<li class=\"a4\"><i></i>environment and access 1</li>", "<p class=\"v\">all hand-ins: 1, reasons: 2</p>", "!Archived requests")
	if got := rowsOf(all, "a4"); len(got) != 1 || !strings.HasPrefix(got[0], "KN-1|no account|environment and access|not recorded|") {
		t.Errorf("needs: %q", got)
	}
	newer, older := panel(t, html, 1), panel(t, html, 2) // tabs are newest first: LOCAL-2, then LOCAL-1
	says(t, "LOCAL-2", newer, "Findings about the factory: 2 to fix", "Quality of the work: 0 recorded", "!still needs", "!an old fault", "!met on other")
	says(t, "LOCAL-1", older, "Findings about the factory: 1 to fix", "an old fault", "!a new thing", "!still needs")
	if n, m := strings.Count(all, `<div class="blk `), strings.Count(older, `<div class="blk `); n != 3 || m != 2 {
		t.Errorf("blocks %d and %d", n, m)
	}

	testpkg.Must(t, Run(s, []string{"archive", reqA}, io.Discard))
	html = buildPage(t, s)
	all = panel(t, html, 0)
	says(t, "LOCAL-2 beside an archived request", panel(t, html, 1), "to fix", "!Archived requests are counted")
	says(t, "archived", all, "Quality of the work: 0 recorded", "Findings about the factory: 3 to fix", "LOCAL-2 and 1 more", "<td>LOCAL-1</td>",
		"1 open", "Archived requests are counted here.")

	s.Version = "v3" // nothing was met on it
	says(t, "another version", panel(t, buildPage(t, s), 0), "4 met on other versions", `<p class="note">unknown</p>`, "!None met on this version", "!Nothing to fix is recorded")
}

// Expected from section 4, "What cannot be read", and section 2: an unreadable store is named and unknown, never nothing;
// no journal leaves blocks 1 and 2; with older rows alone the block says none was met on this version.
func TestBlockUnreadable(t *testing.T) {
	s := recordWorld(t)
	s.Version = "v2"
	findingFile(t, s, 1, "broken,an old fault,"+reqA+",v1,2026-12-02")
	p := panel(t, buildPage(t, s), 0)
	says(t, "no journal", p, "None met on this version; 1 on other versions, below", "<td>"+reqA+"</td>", "Nothing is missing",
		"invalid journal lines", "Quality of the work</h2>")
	testpkg.Must(t, os.RemoveAll(filepath.Join(s.Work, "collect", "findings")))
	testWrite(t, filepath.Join(s.Work, "collect", "findings"), "a file in the folder's place")
	testWrite(t, filepath.Join(s.Work, "knowledge.yaml"), "[")
	p = panel(t, buildPage(t, s), 0)
	says(t, "unreadable", p, "Findings about the factory</h2><p class=\"note\">cannot be read: ",
		"needs from the project</h2><p class=\"note\">cannot be read: ", "!Nothing is missing", "!Nothing to fix", "<p class=\"note\">unknown</p>")
}

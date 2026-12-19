// card: L-467LOQ (node NS)

package free

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/testpkg"
)

const secret = "sk-live-0123456789abcdef0123456789abcdef01234567"

// saver is a runner standing after the last gate: the record holds the given plan.json, save.json, work.json.
func saver(t *testing.T, plan string, files map[string]string) (*runner, local.Store) {
	t.Helper()
	s, _ := host(t, "happy")
	re := regexp.MustCompile(`sk-live-[0-9a-f]{40}`)
	s.Redact = func(x string) string { return re.ReplaceAllString(x, "[redacted]") }
	s.Session = "saver-session" // a real session: a request closes only under one (a printed one cannot record its end)
	rec, id := setup(t, s, "live")
	files["plan.json"] = plan
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(rec.Dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	pl, problem := readPlan(s.Project, rec.Dir)
	if problem != "" {
		t.Fatal(problem)
	}
	r := &runner{s: s, rec: rec, claim: id, table: shipped(t), plan: &pl}
	return r, s
}

const checked = `{"goal":"g","route":"work_checked","route_why":"w","actions":[{"id":"a"}],"risks":["r"],"checks":[{"pages":["levels"]},{"pages":["report"]}],"executor_pages":["deep-look"]}`

func rowsOf(t *testing.T, r *runner, kind string) (out []Row) {
	t.Helper()
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rs {
		if kindOf(row) == kind {
			out = append(out, row)
		}
	}
	return out
}

// Expected from: part B NS tests (adversarial rows) and part C NS: credential, 10 KB paste, no source, a live row's
// text, an area the project lacks -> not written, a `knowledge_not_written` row each (reason and row index), no secret in
// stages.jsonl; a decision with a found: source, an area that exists, no area -> written, a `knowledge_written` row each.
func TestKnowledgeSavedOrRefused(t *testing.T) {
	save := `{"answer":"final message","path":[],"knowledge":[
	 {"text":"token ` + secret + `","source":"seen"},
	 {"text":"` + strings.Repeat("p", 10000) + `","source":"seen"},
	 {"text":"no source here","source":""},
	 {"text":"staging is slow","source":"seen"},
	 {"text":"shop needs a cart","source":"seen","area":"shop"},
	 {"text":"web needs a token","source":"run 4","area":"web"},
	 {"text":"decision: use staging","source":"ticket QA-1"}]}`
	r, s := saver(t, checked, map[string]string{"save.json": save})
	// two rows of the old form by hand: the area field is read for old rows only, so it is the way an area is known here.
	old := func(n int, text, extra string) string {
		return fmt.Sprintf(`{"kind":"entry","seq":%d,"entry":{"id":"KN-%d","seq":%d,"text":%q,"source":"found:x","by":"session","applies":"all","scope":"project"%s}}`, n, n, n, text, extra)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte(`{"version":1,"events":[`+old(1, "staging is slow", "")+","+old(2, "web has a login", `,"area":"web"`)+`]}`), 0600))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	var bad []string
	for _, row := range rowsOf(t, r, "knowledge_not_written") {
		bad = append(bad, str(row["reason"])[:6]+"@"+string(rune('0'+int(row["row"].(float64)))))
	}
	if want := []string{"a secr@0", "text o@1", "no sou@2", "the sa@3", "shop i@4"}; !slices.Equal(bad, want) {
		t.Errorf("not written %v, want %v", bad, want)
	}
	if got := rowsOf(t, r, "knowledge_written"); len(got) != 2 {
		t.Errorf("written rows %v", got)
	}
	b := testpkg.Ok(os.ReadFile(filepath.Join(r.rec.Dir, "stages.jsonl")))(t)
	rows := testpkg.Ok(knowledge.Rows(s))(t)
	if strings.Contains(string(b), "sk-live") || strings.Contains(rows, "sk-live") || !strings.Contains(rows, "(area:web) web needs a token") || !strings.Contains(rows, "decision: use staging") {
		t.Errorf("rows file %q store %q", b, rows)
	}
	if st := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "knowledge.yaml")))(t); !strings.Contains(string(st), `"found:ticket QA-1"`) {
		t.Errorf("stored source: %s", st)
	}
}

// Expected from: part B NS tests "route work -> work.learned saved, source found:executor report, task <id>; answer -> no
// knowledge, no path line".
func TestWorkLearnedAndAnswerRoute(t *testing.T) {
	r, s := saver(t, `{"goal":"g","route":"work","route_why":"w","actions":[{"id":"a"}],"risks":["r"],"executor_pages":["report"]}`, map[string]string{"work.json": `{"done":[],"learned":["the stand is slow","token ` + secret + `"]}`})
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	rows := testpkg.Ok(knowledge.Rows(s))(t)
	if len(rowsOf(t, r, "knowledge_written")) != 1 || len(rowsOf(t, r, "knowledge_not_written")) != 1 || !strings.Contains(rows, "KN-1: the stand is slow") {
		t.Errorf("learned: %q", rows)
	}
	if b := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "knowledge.yaml")))(t); !strings.Contains(string(b), "found:executor report, task "+r.rec.ID) {
		t.Errorf("source: %s", b)
	}
	// Expected from: part B NS "work: one path line from the plan's actions": one file, the handed page on "across".
	files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "paths", "*.json")))(t)
	if b := testpkg.Ok(os.ReadFile(strings.Join(files, "")))(t); len(files) != 1 || !strings.Contains(string(b), `{"action":"other: across the request","read":["report"]}`) {
		t.Errorf("work route path files %v %s", files, b)
	}
	// Expected from: re-review t-10387LOQ S4: a takeover rerun of the work route writes no second path file or path_end.
	err := r.save()
	again := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "paths", "*.json")))(t)
	if j := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "requests", "journal.jsonl")))(t); err != nil || len(again) != 1 || strings.Count(string(j), `"path_end"`) != 1 {
		t.Errorf("work route rerun: %v, path files %v\n%s", err, again, j)
	}
	r, s = saver(t, `{"goal":"g","route":"answer","route_why":"w"}`, map[string]string{"save.json": `{"answer":"x","knowledge":[{"text":"a fact","source":"s"}],"path":[{"action":"a"}]}`})
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.Work, "knowledge.yaml")); err == nil || len(rowsOf(t, r, "knowledge_written")) != 0 {
		t.Error("answer route saved knowledge")
	}
	if _, err := os.Stat(filepath.Join(s.Work, "collect")); err == nil {
		t.Error("answer route wrote a path line")
	}
	// Expected from: review t-10383LOQ F6 and P-NS2: the answer route closes its request with one path_end, no file; a
	// save run again (a takeover after save) writes no second one.
	journalOf := func() string {
		j := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "requests", "journal.jsonl")))(t)
		return string(j)
	}
	first, notes := journalOf(), len(rowsOf(t, r, "save_note"))
	if err := r.save(); err != nil || strings.Count(first, `"path_end"`) != 1 || strings.Contains(first, "path_file") || journalOf() != first {
		t.Errorf("answer route end: %v\n%s\n%s", err, first, journalOf())
	}
	if n := len(rowsOf(t, r, "save_note")); n != notes {
		t.Errorf("the rerun wrote %d save_note rows more (F5)", n-notes)
	}
}

// Expected from: review t-10387LOQ F4 and P-NS2: a request ends under its own id; a second request started in the same
// session while the first one's save runs is not the one it closes.
func TestAnswerSaveClosesItsOwnRequest(t *testing.T) {
	r, s := saver(t, `{"goal":"g","route":"answer","route_why":"w"}`, map[string]string{"save.json": `{"answer":"x","knowledge":[],"path":[]}`})
	other, err := journal.Start(s, "QA-1")
	if err != nil {
		t.Fatal(err)
	}
	if err = r.save(); err != nil {
		t.Fatal(err)
	}
	j := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "requests", "journal.jsonl")))(t)
	closes := 0
	for _, line := range strings.Split(string(j), "\n") {
		if strings.Contains(line, `"path_end"`) && strings.Contains(line, `"request":"`+r.rec.ID+`"`) {
			closes++
		}
	}
	if closes != 1 || strings.Count(string(j), `"path_end"`) != 1 {
		t.Errorf("want one end, naming %s:\n%s", r.rec.ID, j)
	}
	var out bytes.Buffer
	if err = journal.Run(s, []string{"tickets", "--ticket", "QA-1"}, &out); err != nil || !strings.Contains(out.String(), other.ID+" ") || !strings.Contains(out.String(), " open") {
		t.Errorf("the second request is not open: %v\n%s", err, out.String())
	}
}

// Expected from: part B NS tests ruling 1 and `read`/gap rows: a task word, an address, a secret or an id outside the
// index as an action -> `other: not in the index`; read only pages code handed; gap "none" -> empty, unknown -> empty and named.
func TestPathLine(t *testing.T) {
	ix := testpkg.Ok(pagescheck.ReadIndex(pkgRoot))(t)
	id := ix.Actions[0].ID
	save := `{"answer":"x","knowledge":[],"path":[
	 {"action":"token ` + secret + `","pages":["levels","not-handed"]},
	 {"action":"log in as anna@acme.io on staging.acme.io","gap":"none","note":"anna@acme.io"},
	 {"action":"ghost","gap":"weird"},
	 {"action":"` + id + `","pages":["report"],"gap":"partial"}]}`
	r, s := saver(t, checked, map[string]string{"save.json": save})
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "paths", "*.json")))(t)
	if len(files) != 1 {
		t.Fatalf("path files %v", files)
	}
	b := testpkg.Ok(os.ReadFile(files[0]))(t)
	want := `"steps":[{"action":"other: not in the index","read":["levels"]},{"action":"other: not in the index","read":[]},{"action":"other: not in the index","read":[]},{"action":"` + id + `","read":["report"],"gap":"partial"},{"action":"other: across the request","read":["deep-look"]}]`
	if !strings.Contains(string(b), want) || regexp.MustCompile(`sk-live|anna|acme|note`).Match(b) {
		t.Errorf("line %s\nwant %s", b, want)
	}
	if n := rowsOf(t, r, "save_note"); len(n) != 1 || !strings.Contains(str(n[0]["reason"]), "step 2") {
		t.Errorf("unknown gap not named: %v", n)
	}
	if j := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "requests", "journal.jsonl")))(t); !strings.Contains(string(j), `"path_end"`) || !strings.Contains(string(j), "collect/paths/") {
		t.Errorf("the written line did not close the request: %s", j)
	}
}

// Expected from: review t-10383LOQ F6, F8, F5: a journal that cannot be read -> the line stays, one `save_note` "path end
// not recorded", no error; a store that cannot be read -> the reason carries the store's door; a save.json that cannot
// be read after its gate -> one `save_note` naming it.
func TestSaverNamesWhatItCouldNotDo(t *testing.T) {
	save := `{"answer":"x","knowledge":[{"text":"a fact","source":"s"}],"path":[]}`
	r, s := saver(t, checked, map[string]string{"save.json": save})
	if err := os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}
	j := filepath.Join(s.Work, "requests", "journal.jsonl")
	if err := os.Remove(j); err != nil || os.Mkdir(j, 0o700) != nil {
		t.Fatal("journal fixture", err)
	}
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	if n := rowsOf(t, r, "save_note"); len(n) != 1 || !strings.Contains(str(n[0]["reason"]), "path end not recorded") {
		t.Errorf("path end: %v", n)
	}
	if n := rowsOf(t, r, "knowledge_not_written"); len(n) != 1 || !strings.Contains(str(n[0]["reason"]), "move knowledge.yaml aside") {
		t.Errorf("store door: %v", n)
	}
	files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "paths", "*.json")))(t)
	if len(files) != 1 {
		t.Errorf("path files %v", files)
	}
	r, _ = saver(t, checked, map[string]string{"save.json": "not json"})
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	if n := rowsOf(t, r, "save_note"); len(n) != 1 || !strings.Contains(str(n[0]["reason"]), "save.json") {
		t.Errorf("unreadable save.json: %v", n)
	}
	// Expected from review t-10383LOQ N2 (F5): an unreadable work.json -> one `save_note` naming it, the line still written.
	r, s = saver(t, `{"goal":"g","route":"work","route_why":"w","actions":[{"id":"a"}],"risks":["r"],"executor_pages":["report"]}`, map[string]string{"work.json": "not json"})
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	files = testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "paths", "*.json")))(t)
	if n := rowsOf(t, r, "save_note"); len(n) != 1 || !strings.Contains(str(n[0]["reason"]), "work.json") || len(files) != 1 {
		t.Errorf("unreadable work.json: %v, path files %v", n, files)
	}
}

// Expected from: part B NS (Doubt) and E9: the plan's route_doubt reaches collect's doubt entry, masked again by code.
func TestDoubtMaskedAgain(t *testing.T) {
	plan := `{"goal":"g","route":"work","route_why":"w","route_doubt":{"between":["work","answer"],"why":"unsure","request_masked":"mail anna@acme.io"}}`
	r, s := saver(t, plan, map[string]string{})
	if err := r.doubt(); err != nil {
		t.Fatal(err)
	}
	files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "doubt", "*.json")))(t)
	if len(files) != 1 {
		t.Fatalf("doubt files %v", files)
	}
	if b := testpkg.Ok(os.ReadFile(files[0]))(t); strings.Contains(string(b), "anna") || !strings.Contains(string(b), `"between":"work / answer"`) {
		t.Errorf("%s", b)
	}
}

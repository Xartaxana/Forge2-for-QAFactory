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
	"sync/atomic"
	"testing"
	"time"

	"factory/tools/collect"
	"factory/tools/dashboard"
	"factory/tools/journal"
	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/rows"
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
	rec := setup(t, s, "live")
	readme(t, s)
	files["plan.json"] = plan
	if _, given := files["work.json"]; !given {
		files["work.json"] = `{"done":[]}` // T2 passed before the saver on every route that ran the executor
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(rec.Dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	pl, problem := readPlan(s.Project, rec.Dir)
	if problem != "" {
		t.Fatal(problem)
	}
	r := testpkg.Ok(newRunner(s, rec))(t) // the one constructor: it names the request whose answers may end their rows
	r.plan = &pl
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

// Expected from: part B NS tests (adversarial rows) and part C NS: credential, 10 KB paste, no source, a live row's text, a
// scope the project lacks -> written at project, the place in its text (spec of 24.12.2026 3a); the other three -> not written, a
// `knowledge_not_written` row each (reason and row index), no secret in stages.jsonl;
// a decision with a source that is a place, a scope that exists, project -> written, a `knowledge_written` row each (N4: the
// row carries its own scope and source, the saver adds neither).
func TestKnowledgeSavedOrRefused(t *testing.T) {
	t.Parallel()
	save := `{"answer":"final message","path":[],"knowledge":[
	 {"text":"token ` + secret + `","source":"found:README.md","scope":"project"},
	 {"text":"` + strings.Repeat("p", 10000) + `","source":"found:README.md","scope":"project"},
	 {"text":"no source here","source":"","scope":"project"},
	 {"text":"staging is slow","source":"found:README.md","scope":"project"},
	 {"text":"shop needs a cart","source":"found:README.md","scope":"area:shop"},
	 {"text":"web needs a token","source":"found:README.md","scope":"area:web"},
	 {"text":"decision: use staging","source":"found:README.md","scope":"project"}]}`
	r, s := saver(t, checked, map[string]string{"save.json": save})
	// two rows by hand: a note, and their answer to key areas, which is how an area is known.
	old := func(n int, text, extra string) string {
		return fmt.Sprintf(`{"kind":"entry","seq":%d,"entry":{"id":"KN-%d","seq":%d,"text":%q,"source":"found:x","by":"session","applies":"all","scope":"project"%s}}`, n, n, n, text, extra)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte(`{"version":1,"events":[`+old(1, "staging is slow", "")+","+`{"kind":"set","seq":2,"key":"areas","value":"web","source":"answer:T1/1","by":"session"}`+`]}`), 0600))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	bad := map[int]string{}
	for _, row := range rowsOf(t, r, "knowledge_not_written") {
		bad[int(row["row"].(float64))] = str(row["reason"])
	}
	for i, want := range map[int]string{0: "a secret", 1: "text is over 2000", 2: "no source", 3: "the same text"} {
		if !strings.Contains(bad[i], want) {
			t.Errorf("row %d: reason %q, want %q", i, bad[i], want)
		}
	}
	if got := rowsOf(t, r, "knowledge_written"); len(bad) != 4 || len(got) != 3 {
		t.Errorf("not written %v, written rows %v", bad, got)
	}
	b := testpkg.Ok(os.ReadFile(filepath.Join(r.rec.Dir, "stages.jsonl")))(t)
	rows := testpkg.Ok(knowledge.Rows(s))(t)
	if strings.Contains(string(b), "sk-live") || strings.Contains(rows, "sk-live") || !strings.Contains(rows, "decision: use staging") || !strings.Contains(rows, "area shop: shop needs a cart") {
		t.Errorf("rows file %q store %q", b, rows)
	}
	if st := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "knowledge.yaml")))(t); !strings.Contains(string(st), `"source": "found:README.md"`) || strings.Contains(string(st), "found:found:") {
		t.Errorf("stored source: %s", st)
	}
}

// answered makes question 1 of the saver's request with their reply: the answer a closing-file row cites as answer:<id>/1.
func answered(t *testing.T, s local.Store, r *runner, reply string) {
	askedBy(t, s, r, "free_plan", 1, reply)
}

// askedBy makes question n of the request, asked by the stage with this id, with their reply (the file's `stage` is what N1 reads).
func askedBy(t *testing.T, s local.Store, r *runner, stage string, n int, reply string) {
	t.Helper()
	testpkg.Must(t, appendRow(s, r.rec, Row{"kind": "stage_start", "stage": stage, "group": 0, "attempt": 1, "brief": "b.md"}))
	file := filepath.Join(r.rec.Dir, "q.md")
	testpkg.Must(t, os.WriteFile(file, []byte("May the tests read the logs?"), 0o600))
	if _, err := say(t, s, "ask", "--task", r.rec.ID, "--blocks", "x", "--file", file); err != nil {
		t.Fatal(err)
	}
	saidQ(t, s, r.rec, n, reply)
}

// later makes the next save of the same rows a later one, not the rerun of a cut step, which leaves a place with its row alone.
func later(t *testing.T, r *runner) {
	t.Helper()
	rows := regexp.MustCompile(`,"place":"[^"]*"`).ReplaceAllString(readText(t, r.rec), "")
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, rowsFile), []byte(rows), 0o600))
}

// Expected from: spec N1 test 1 (W-659LOQ: one answer's rows came from two lists, the base wrote 8 where 6 belong): q1 asked by the
// WorkForm stage, q2 by the CheckForm stage, q3 by the PlanForm stage. work.json: A (answer 1), B (another rule of 1), D (answer 3),
// F (found); save.json: A' (A reworded), F' (F reworded), C (answer 2), G (found) -> A, B, D, F', C, G written; A' refused naming the
// WorkForm stage's label; F no row.
func TestOneWriterPerRow(t *testing.T) {
	r, s := saver(t, checked, map[string]string{})
	id := map[string]rows.FreeStage{}
	for _, st := range r.table {
		p, err := r.predicate(st)
		testpkg.Must(t, err)
		id[p] = st
	}
	for n, form := range []string{pagescheck.WorkForm, pagescheck.CheckForm, pagescheck.PlanForm} {
		askedBy(t, s, r, id[form].ID, n+1, "yes")
	}
	row := func(text, source string) string {
		return fmt.Sprintf(`{"text":%q,"source":%q,"scope":"project"}`, text, source)
	}
	ans := func(n int) string { return fmt.Sprintf("answer:%s/%d", r.rec.ID, n) }
	work := row("A the logs may be read", ans(1)) + "," + row("B the stand may be reset", ans(1)) + "," + row("D reports go to ops", ans(3)) + "," + row("F the readme lists the stands", "found:README.md")
	save := row("A2 reading the logs is allowed", ans(1)) + "," + row("F2 stands are listed in the readme", "found:README.md") + "," + row("C tickets are in the tracker", ans(2)) + "," + row("G builds run nightly", "found:README.md")
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "work.json"), []byte(`{"done":[],"learned":[`+work+`]}`), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(`{"answer":"x","path":[],"knowledge":[`+save+`]}`), 0o600))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	stored := testpkg.Ok(knowledge.Rows(s))(t)
	for _, want := range []string{"A the", "B the", "D reports", "F2 stands", "C tickets", "G builds"} {
		if !strings.Contains(stored, want) {
			t.Errorf("%q not stored: %s", want, stored)
		}
	}
	bad := rowsOf(t, r, "knowledge_not_written")
	if len(rowsOf(t, r, "knowledge_written")) != 6 || strings.Contains(stored, "F the readme") || len(bad) != 1 || !strings.Contains(str(bad[0]["reason"]), "answer 1 already has its rows from "+id[pagescheck.WorkForm].Label) {
		t.Errorf("written %d, refused %v, store %s", len(rowsOf(t, r, "knowledge_written")), bad, stored)
	}
}

// Expected from: part B N4 test TestAnsweredFactSaved as written (r4 F1): on the checked route, work.json learned citing
// answer 1 -> knowledge_written; answer 9 -> knowledge_not_written "no question 9"; save.json repeating the executor's row ->
// refused: answer 1 already has its rows from the executor's list (N1: one writer per row).
func TestAnsweredFactSaved(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{})
	answered(t, s, r, "yes, on the local stand")
	row := func(n int) string {
		return fmt.Sprintf(`{"text":"the local stand may be reset %d","source":"answer:%s/%d","scope":"project"}`, n, r.rec.ID, n)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "work.json"), []byte(`{"done":[],"learned":[`+row(1)+`,`+row(9)+`]}`), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(`{"answer":"final message","path":[],"knowledge":[`+row(1)+`]}`), 0o600))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	bad := rowsOf(t, r, "knowledge_not_written")
	if len(rowsOf(t, r, "knowledge_written")) != 1 || len(bad) != 2 || !strings.Contains(str(bad[0]["reason"]), "no question 9") || !strings.Contains(str(bad[1]["reason"]), "already has its rows from") {
		t.Errorf("written %v, refused %v", rowsOf(t, r, "knowledge_written"), bad)
	}
}

// Expected from: review t-10651LOQ F5a and F2, spec N1 edge "another request's answer": a save.json row citing another request's
// answer is not this request's owner conflict (written, though this request's answer 1 is the executor's); a source whose number
// overflows an int is refused like n 0.
func TestOtherRequestAndOverflowSources(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{})
	other := setup(t, s, "live")
	askedBy(t, s, &runner{rec: other}, "free_plan", 1, "yes")
	askedBy(t, s, r, r.table[1].ID, 1, "yes")
	row := func(text, source string) string {
		return fmt.Sprintf(`{"text":%q,"source":%q,"scope":"project"}`, text, source)
	}
	mine := "answer:" + r.rec.ID + "/1"
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "work.json"), []byte(`{"done":[],"learned":[`+row("W mine", mine)+`]}`), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(`{"answer":"x","path":[],"knowledge":[`+row("O theirs", "answer:"+other.ID+"/1")+","+row("V huge", "answer:"+r.rec.ID+"/99999999999999999999999")+`]}`), 0o600))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	stored := testpkg.Ok(knowledge.Rows(s))(t)
	bad := rowsOf(t, r, "knowledge_not_written")
	if !strings.Contains(stored, "O theirs") || strings.Contains(stored, "V huge") || len(bad) != 1 || strings.Contains(str(bad[0]["reason"]), "9223372036854775807") {
		t.Errorf("store %s, refused %v", stored, bad)
	}
}

// Expected from: review t-10651LOQ F4a: the answer route reads no question file, so an unreadable one does not stop its saver.
func TestAnswerRouteIgnoresQuestions(t *testing.T) {
	t.Parallel()
	r, _ := saver(t, `{"goal":"g","route":"answer","route_why":"w"}`, map[string]string{"save.json": `{"answer":"x","knowledge":[],"path":[]}`})
	testpkg.Must(t, os.MkdirAll(filepath.Join(r.rec.Dir, "questions"), 0o700))
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "questions", "1.json"), []byte("{"), 0o600))
	if err := r.save(); err != nil {
		t.Errorf("the saver stopped on a question file: %v", err)
	}
}

// Expected from: review t-10651LOQ F5b (battery "a key null") and the Lead's ruling: save.json with `knowledge: null` is read as
// without the key, so work.json stays the last list and its found row is written, not dropped silently.
func TestNullKnowledgeReadAsAbsent(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{"work.json": `{"done":[],"learned":[{"text":"W kept","source":"found:README.md","scope":"project"}]}`, "save.json": `{"answer":"x","path":[],"knowledge":null}`})
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	if stored := testpkg.Ok(knowledge.Rows(s))(t); !strings.Contains(stored, "W kept") {
		t.Errorf("store %s", stored)
	}
}

// Expected from the draft's K1 row 5: the index shows a key row, so a plan naming it drops nothing; an id that is not live is named as before.
func TestKeyRowIDIsLive(t *testing.T) {
	t.Parallel()
	r, s := saver(t, strings.Replace(checked, `"risks"`, `"knowledge":["KN-1","KN-99"],"risks"`, 1), map[string]string{})
	testpkg.Must(t, knowledge.Run(s, []string{"set", "commands.test", "--value", "make", "--source", "found:README.md"}, &strings.Builder{}))
	_, know, err := r.problems(r.table[0], 0)
	if err != nil || len(know) != 1 || know[0].problem != "`knowledge` names 'KN-99', which is not a row of the knowledge index" {
		t.Errorf("%v %v", know, err)
	}
}

// Expected from: part B N4 test TestKeyRowsFirst and edges: a stand named in the same file is known to the rows scoped to it
// (key first); a person key with their answer as its source is stored and named in the last print; the same with a found
// source is refused with the ask door and the store stays as it was; item 8's print line.
func TestKeyRowsFirst(t *testing.T) {
	t.Parallel()
	key := func(k, v string) string {
		return `{"key":"` + k + `","value":"` + v + `","source":"found:README.md","scope":"project"}`
	}
	both := `{"answer":"final message","path":[],"knowledge":[{"text":"local resets nightly","source":"found:README.md","scope":"stand:local"},` + key("stand.name", "local") + `,` + key("deploy.cmd", "make deploy") + `,` + key("deploy.env", "staging") + `]}`
	r, s := saver(t, checked, map[string]string{"save.json": both})
	// r4 F5: the store holds the unknown key's row as Set stores it, "deploy.cmd: make deploy"
	testpkg.Must(t, knowledge.Run(s, []string{"set", "deploy.cmd", "--value", "make deploy", "--source", "found:README.md"}, &strings.Builder{}))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	w, bad := rowsOf(t, r, "knowledge_written"), rowsOf(t, r, "knowledge_not_written")
	if len(w) != 3 || str(w[0]["id"]) != "KN-2" || len(bad) != 1 || bad[0]["row"] != 2.0 || !strings.Contains(str(bad[0]["reason"]), "the same text") {
		t.Errorf("key row first, live key text refused: %v %v", w, bad)
	}
	var end strings.Builder // r4 F3: the unknown key is named as kept as text
	endNotes(s, testpkg.Ok(readRows(s, r.rec))(t), &printer{w: &end})
	if !strings.Contains(end.String(), "kept as text, so no factory tool reads it: deploy.env\n") || strings.Contains(end.String(), "reads it: stand.name") {
		t.Errorf("end print: %q", end.String())
	}
	r, s = saver(t, checked, map[string]string{})
	answered(t, s, r, "yes")
	person := func(source string) string {
		return `{"answer":"final message","path":[],"knowledge":[{"key":"areas","value":"web, admin","source":"` + source + `","scope":"project"}]}`
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(person("found:README.md")), 0o600))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	if bad := rowsOf(t, r, "knowledge_not_written"); len(bad) != 1 || !strings.Contains(str(bad[0]["reason"]), "factory free ask") || len(testpkg.Ok(knowledge.Texts(s))(t)) != 0 {
		t.Errorf("found source for a person key: %v", bad)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(person("answer:"+r.rec.ID+"/1")), 0o600))
	later(t, r)
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	w = rowsOf(t, r, "knowledge_written")
	if len(w) != 1 || str(w[0]["answer"]) != "answer:"+r.rec.ID+"/1" || !strings.Contains(str(w[0]["line"]), "web, admin") {
		t.Fatalf("answered person key: %v", w)
	}
	var out strings.Builder
	endNotes(s, testpkg.Ok(readRows(s, r.rec))(t), &printer{w: &out})
	if !strings.Contains(out.String(), "kept from your answer 1 -- say so in any request if this is not what you meant:\n```text\n"+knowledge.DataLabel("a knowledge row")+"\nareas: web, admin\n```\n") {
		t.Errorf("end print: %q", out.String())
	}
}

// Expected from the draft's K1 rows 3 and 4 and rulings 3 and 5: a stale row ends its row and the end print names it, before the key rows are written (the Lead on Q1 of fix round 1), so one
// that names a key with no old value ends nothing;
// a row citing their answer is ended or replaced only by their answer of this request, and the print then says so (W-646LOQ).
func TestStaleRows(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{})
	answered(t, s, r, "no more")
	other := setup(t, s, "live") // review t-10794IMT finding 5: another request's answered question, which exists and still is not theirs of this one
	askedBy(t, s, &runner{rec: other}, "free_plan", 1, "yes")
	old := `{"kind":"entry","seq":%d,"entry":{"id":"KN-%d","seq":%d,"text":%q,"source":%q,"by":"session","applies":"all","scope":"project"}}`
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte(`{"version":1,"events":[`+fmt.Sprintf(old, 1, 1, 1, "slow", "found:x")+","+fmt.Sprintf(old, 2, 2, 2, "never push", "answer:r-old/1")+","+fmt.Sprintf(old, 3, 3, 3, "no deploys", "answer:r-old/1")+`,{"kind":"set","seq":4,"key":"commands.test","value":"make","source":"answer:r-old/1","by":"session","scope":"project"},{"kind":"set","seq":5,"key":"stand.name","value":"local","source":"found:x","by":"session","scope":"project"},{"kind":"set","seq":6,"key":"commands.test","value":"make","source":"answer:r-old/1","by":"session","scope":"stand:local"}]}`), 0600))
	stale := func(id, source string) string {
		return `{"stale":"` + id + `","why":"moved","source":"` + source + `"}`
	}
	now := "answer:" + r.rec.ID + "/1"
	save := `{"answer":"final message","path":[],"knowledge":[` + stale("commands.build", "found:README.md") + `,` + stale("KN-1", "found:README.md") + `,` + stale("KN-2", "found:README.md") + `,` + stale("KN-2", "answer:r-old/1") + `,` + stale("KN-3", now) + `,{"key":"commands.test","value":"go","source":"answer:` + other.ID + `/1","scope":"project"},{"key":"commands.build","value":"b","source":"found:README.md","scope":"project"},{"key":"commands.test","value":"make","source":"` + now + `","scope":"stand:local"},{"key":"commands.test","value":"npm test","source":"` + now + `","scope":"project"}]}`
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(save), 0o600))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	var why []string
	for _, row := range rowsOf(t, r, "knowledge_not_written") {
		why = append(why, str(row["reason"]))
	}
	if got := strings.Join(why, "|"); len(why) != 5 || !strings.Contains(got, "no live entry") || !strings.Contains(got, "only a new answer of theirs") || !strings.Contains(got, "no answer to cite") || !strings.Contains(got, "the same value is a live row") {
		t.Errorf("refused: %q", got)
	}
	if live := testpkg.Ok(knowledge.Texts(s))(t); strings.Join(live, ",") != "never push,local,make,b,npm test" {
		t.Errorf("live: %v", live)
	}
	var out strings.Builder
	endNotes(s, testpkg.Ok(readRows(s, r.rec))(t), &printer{w: &out})
	if got := out.String(); !strings.Contains(got, "no longer kept (moved):\n```text\n"+knowledge.DataLabel("a knowledge row")+"\nslow\n") || strings.Count(got, "it was from your earlier answer") != 2 || !strings.Contains(got, "\nno deploys\n") || !strings.Contains(got, "\ncommands.test: make\n") {
		t.Errorf("end print: %q", got)
	}
}

// Expected from: review t-10794IMT finding 1 and the round's edge: the new row and the stale row of one answer, from any two stages in
// either order, end with the old row gone and the new one live.
func TestNewRowAndStaleRowOfOneAnswer(t *testing.T) {
	t.Parallel()
	for _, at := range [][2]string{{"work", "save"}, {"save", "work"}, {"work", "check"}, {"check", "work"}, {"check", "save"}, {"save", "check"}} {
		r, s := saver(t, checked, map[string]string{})
		answered(t, s, r, "yes, push")
		testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte(`{"version":1,"events":[{"kind":"entry","seq":1,"entry":{"id":"KN-1","seq":1,"text":"never push","source":"answer:r-old/1","by":"session","applies":"all","scope":"project"}}]}`), 0o600))
		list := map[string]string{at[0]: answerRow(r, "may push", 1), at[1]: `{"stale":"KN-1","why":"moved","source":"answer:` + r.rec.ID + `/1"}`}
		testpkg.Must(t, os.MkdirAll(filepath.Join(r.rec.Dir, "checks"), 0o700))
		for name, text := range map[string]string{"work.json": `{"done":[],"learned":[` + list["work"] + `]}`, "save.json": `{"answer":"x","path":[],"knowledge":[` + list["save"] + `]}`, "checks/1.md": "x\n```learned\n[" + list["check"] + "]\n```\n```targets\n[]\n```\n"} {
			testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, name), []byte(text), 0o600))
		}
		testpkg.Must(t, r.save())
		if live := testpkg.Ok(knowledge.Texts(s))(t); strings.Join(live, ",") != "may push" {
			t.Errorf("new row in %s, stale row in %s: live %v, refused %v", at[0], at[1], live, rowsOf(t, r, "knowledge_not_written"))
		}
	}
}

// Expected from: the Lead's ruling on question Q1 of fix round 1: a stale row that names a key, beside the key's new value from the same
// answer, ends the old value only. Red-before: key rows written first, live is empty.
func TestStaleKeyNameEndsTheOldValue(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{})
	answered(t, s, r, "make")
	src := `"source":"answer:` + r.rec.ID + `/1"`
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte(`{"version":1,"events":[{"kind":"set","seq":1,"key":"commands.test","value":"old","source":"answer:r-old/1","by":"session","scope":"project"}]}`), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(`{"answer":"x","path":[],"knowledge":[{"key":"commands.test","value":"make",`+src+`,"scope":"project"},{"stale":"commands.test","why":"moved",`+src+`}]}`), 0o600))
	testpkg.Must(t, r.save())
	if live := testpkg.Ok(knowledge.Texts(s))(t); strings.Join(live, ",") != "make" || len(rowsOf(t, r, "knowledge_not_written")) != 0 {
		t.Errorf("live %v, refused %v", live, rowsOf(t, r, "knowledge_not_written"))
	}
	testpkg.Must(t, r.save()) // a step cut before `saved` runs the savers again: a place with its row is left alone
	if live := testpkg.Ok(knowledge.Texts(s))(t); strings.Join(live, ",") != "make" || len(rowsOf(t, r, "knowledge_written")) != 1 || len(rowsOf(t, r, "knowledge_staled")) != 1 || len(rowsOf(t, r, "knowledge_not_written")) != 0 {
		t.Errorf("a second run: live %v, rows %v", live, rowsOf(t, r, "knowledge_written"))
	}
}

// Expected from: review t-10799IMT findings 11 and 15: a text ended and written again in a narrower scope stays, in that scope; a stale
// row of an earlier list that cites no answer of this request is a candidate, never written by itself.
func TestEndedTextInItsNewScope(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{})
	answered(t, s, r, "only on local")
	src := `"source":"answer:` + r.rec.ID + `/1"`
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte(`{"version":1,"events":[{"kind":"entry","seq":1,"entry":{"id":"KN-1","seq":1,"text":"never push","source":"answer:r-old/1","by":"session","applies":"all","scope":"project"}},{"kind":"set","seq":2,"key":"stand.name","value":"local","source":"found:x","by":"session","scope":"project"},{"kind":"entry","seq":3,"entry":{"id":"KN-3","seq":3,"text":"slow","source":"found:x","by":"session","applies":"all","scope":"project"}}]}`), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "work.json"), []byte(`{"done":[],"learned":[{"stale":"KN-3","why":"w","source":"found:README.md"}]}`), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(`{"answer":"x","path":[],"knowledge":[{"stale":"KN-1","why":"only there",`+src+`},{"text":"never push",`+src+`,"scope":"stand:local"}]}`), 0o600))
	testpkg.Must(t, r.save())
	if live := testpkg.Ok(knowledge.Texts(s))(t); strings.Join(live, ",") != "local,slow,never push" || len(rowsOf(t, r, "knowledge_not_written")) != 0 {
		t.Errorf("live %v, refused %v", live, rowsOf(t, r, "knowledge_not_written"))
	}
}

// Expected from: part B N4 test TestOwnReportRefused: the agent's own report is no source, on either closing file; a place of the project is.
func TestOwnReportRefused(t *testing.T) {
	t.Parallel()
	r, s := saver(t, `{"goal":"g","route":"work","route_why":"w","actions":[{"id":"a"}],"risks":["r"],"executor_pages":["report"]}`, map[string]string{})
	own := "found:" + filepath.ToSlash(filepath.Join(r.rec.Rel, "work.json"))
	learned := func(source string) string {
		return `{"done":[],"learned":[{"text":"a way","source":"` + source + `","scope":"project"}]}`
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "work.json"), []byte(learned(own)), 0o600))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.Work, "knowledge.yaml")); err == nil || len(rowsOf(t, r, "knowledge_not_written")) != 1 {
		t.Errorf("own report stored: %v", rowsOf(t, r, "knowledge_not_written"))
	}
	r, s = saver(t, checked, map[string]string{"save.json": `{"answer":"final message","path":[],"knowledge":[{"text":"a way","source":"found:.light-factory/x","scope":"project"},{"text":"another way","source":"found:README.md","scope":"project"}]}`})
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	if len(rowsOf(t, r, "knowledge_not_written")) != 1 || len(rowsOf(t, r, "knowledge_written")) != 1 || strings.Contains(testpkg.Ok(knowledge.Rows(s))(t), "a way\n") {
		t.Errorf("save.json: refused %v", rowsOf(t, r, "knowledge_not_written"))
	}
}

// Expected from: part B r4 F8: an absolute found: place inside the root is stored relative, its suffix kept; a sibling
// repository's place stays as written.
func TestAbsoluteSourceStoredRelative(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{"save.json": `{"answer":"final message","path":[]}`})
	answered(t, s, r, "yes")
	sibling := filepath.ToSlash(filepath.Join(filepath.Dir(s.Project), "MyBooks", "README.md"))
	testpkg.Must(t, os.MkdirAll(filepath.Dir(sibling), 0o700))
	testpkg.Must(t, os.WriteFile(sibling, []byte("x"), 0o600))
	inside := filepath.ToSlash(filepath.Join(s.Project, "README.md")) + "#top"
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "work.json"), []byte(`{"done":[],"learned":[{"text":"in","source":"found:`+inside+`","scope":"project"},{"text":"out","source":"found:`+sibling+`","scope":"project"},{"text":"their yes","source":"answer:`+r.rec.ID+`/1","scope":"project"}]}`), 0o600))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	if b := string(testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "knowledge.yaml")))(t)); !strings.Contains(b, "their yes") || !strings.Contains(b, `"source": "found:README.md#top"`) || !strings.Contains(b, `"source": "found:`+sibling+`"`) {
		t.Errorf("stored sources: %s", b)
	}
}

// Expected from: part B NS tests "route work -> work.learned saved, source found:executor report, task <id>; answer -> no
// knowledge, no path line".
func TestWorkLearnedAndAnswerRoute(t *testing.T) {
	t.Parallel()
	r, s := saver(t, `{"goal":"g","route":"work","route_why":"w","actions":[{"id":"a"}],"risks":["r"],"executor_pages":["report"]}`, map[string]string{"work.json": `{"done":[],"learned":[{"text":"the stand is slow","source":"found:README.md","scope":"project"},{"text":"token ` + secret + `","source":"found:README.md","scope":"project"}]}`})
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	rows := testpkg.Ok(knowledge.Rows(s))(t)
	if len(rowsOf(t, r, "knowledge_written")) != 1 || len(rowsOf(t, r, "knowledge_not_written")) != 1 || !strings.Contains(rows, "KN-1: the stand is slow") {
		t.Errorf("learned: %q", rows)
	}
	if b := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "knowledge.yaml")))(t); !strings.Contains(string(b), `"source": "found:README.md"`) {
		t.Errorf("source: %s", b)
	}
	// Expected from: part B NS "work: one path line from the plan's actions": one file, the handed page on "across".
	files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "paths", "*.json")))(t)
	if b := testpkg.Ok(os.ReadFile(strings.Join(files, "")))(t); len(files) != 1 || !strings.Contains(string(b), `{"action":"other: across the request","read":["report"]}`) {
		t.Errorf("work route path files %v %s", files, b)
	}
	// Expected from: re-review t-10387LOQ S4: a rerun of a cut step on the work route writes no second path file or path_end.
	notes := len(rowsOf(t, r, "save_note"))
	err := r.save()
	again := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "paths", "*.json")))(t)
	if n := len(rowsOf(t, r, "save_note")); n != notes { // Expected from R2' (Q7, F1): the saver's own file-bearing end is no ending before the savers
		t.Errorf("the work route rerun wrote %d save_note rows more", n-notes)
	}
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
	// save run again (a step cut after save) writes no second one.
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
	t.Parallel()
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
// index as an action -> `other: not in the index`; read only pages code handed; gap "none" -> empty; the spec of 24.12.2026 3a: an unfamiliar word is kept, redacted, 40 characters.
func TestPathLine(t *testing.T) {
	t.Parallel()
	ix := testpkg.Ok(pagescheck.ReadIndex(pkgRoot))(t)
	id := ix.Actions[0].ID
	save := `{"answer":"x","knowledge":[],"path":[
	 {"action":"token ` + secret + `","pages":["levels","not-handed"]},
	 {"action":"log in as anna@acme.io on staging.acme.io","gap":"none","note":"anna@acme.io"},
	 {"action":"ghost","gap":"Weird  sk-live-0123456789012345678901234567890123456789 aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
	 {"action":"` + id + `","pages":["report"],"gap":"partial"}]}`
	r, s := saver(t, checked, map[string]string{"save.json": save})
	testpkg.Must(t, appendRow(s, r.rec, Row{"kind": "start", "mode": "live", "ticket": "QA-1"}))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "paths", "*.json")))(t)
	if len(files) != 1 {
		t.Fatalf("path files %v", files)
	}
	b := testpkg.Ok(os.ReadFile(files[0]))(t)
	want := `"steps":[{"action":"other: not in the index","read":["levels"]},{"action":"other: not in the index","read":[]},{"action":"other: not in the index","read":[],"gap":"Weird [redacted] aaaaaaaaaaaaaaaaaaaaaaa"},{"action":"` + id + `","read":["report"],"gap":"partial"},{"action":"other: across the request","read":["deep-look"]}]`
	if !strings.Contains(string(b), want) || regexp.MustCompile(`sk-live|anna|acme|note`).Match(b) {
		t.Errorf("line %s\nwant %s", b, want)
	}
	if n := rowsOf(t, r, "save_note"); len(n) != 0 {
		t.Errorf("an unfamiliar gap is no fault: %v", n)
	}
	if j := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "requests", "journal.jsonl")))(t); !strings.Contains(string(j), `"path_end"`) || !strings.Contains(string(j), "collect/paths/") {
		t.Errorf("the written line did not close the request: %s", j)
	}
	// Review t-10789IMT finding 3: the request's ticket reaches the line and its end.
	story, j := `"story":"QA-1"`, testpkg.Ok(os.ReadFile(filepath.Join(s.Work, "requests", "journal.jsonl")))(t)
	if !strings.Contains(string(b), story) || !strings.Contains(string(j), story) {
		t.Errorf("ticket lost: line %s journal %s", b, j)
	}
}

// Expected from: review t-10383LOQ F6, F8, F5: a journal that cannot be read -> the line stays, one `save_note` "path end
// not recorded", no error; a store that cannot be read -> the reason carries the store's door; a save.json that cannot
// be read after its gate -> one `save_note` naming it.
func TestSaverNamesWhatItCouldNotDo(t *testing.T) {
	t.Parallel()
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
	// Review t-10789IMT finding 3: a held journal lock leaves a note carrying the lock's own door.
	r, s = saver(t, checked, map[string]string{"save.json": `{"answer":"x","knowledge":[],"path":[]}`})
	r.s.Wait = time.Millisecond
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "requests", "journal.lock"), nil, 0o600))
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	if n := rowsOf(t, r, "save_note"); len(n) != 1 || !strings.Contains(str(n[0]["reason"]), "delete ") {
		t.Errorf("busy journal: %v", n)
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
	// Expected from A50 K2 (draft Q8): collect refuses the line -> one `save_note` path "collect refused the line"; the
	// request ends (spec 20261229-factory-defects-a N2, sibling), the knowledge rows written before it kept. A regular file where the paths place should be is unwritable
	// even for root (chmod is ignored by root), so no permission bits are used.
	save = `{"answer":"x","knowledge":[{"text":"staging is slow","source":"found:README.md","scope":"project"}],"path":[]}`
	r, s = saver(t, checked, map[string]string{"save.json": save})
	if err := os.MkdirAll(filepath.Join(s.Work, "collect"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Work, "collect", "paths"), []byte("not a place"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	if n := rowsOf(t, r, "save_note"); len(n) != 1 || !strings.Contains(str(n[0]["reason"]), "collect refused the line") {
		t.Errorf("collect refusal: %v", n)
	}
	if k := rowsOf(t, r, "knowledge_written"); len(k) != 1 {
		t.Errorf("knowledge written before the refusal: %v", k)
	}
	if jr, err := os.ReadFile(filepath.Join(s.Work, "requests", "journal.jsonl")); err != nil || !strings.Contains(string(jr), `"path_end"`) {
		t.Errorf("a refused line left the request open: %s", jr)
	}
}

// Expected from: spec 20261229-factory-defects-a N2, edges 7 and 8: the request ends in the journal too, with its one note.
func TestUnreadableClosingFileEndsTheRequest(t *testing.T) {
	t.Parallel()
	for plan, files := range map[string]map[string]string{checked: {"save.json": "not json"}, onboardPlan: {}, onboardPlan + " ": {"onboard.json": "{}", "../../knowledge.yaml": "not json"}} {
		r, s := saver(t, plan, files)
		testpkg.Must(t, r.save())
		if done, err := journal.Ended(s, r.rec.ID); err != nil || !done || len(rowsOf(t, r, "save_note")) != 1 {
			t.Errorf("%s: ended %v, %v, notes %v", plan, done, err, rowsOf(t, r, "save_note"))
		}
	}
}

// Expected from: part B NS (Doubt) and E9: the plan's route_doubt reaches collect's doubt entry, masked again by code.
func TestDoubtMaskedAgain(t *testing.T) {
	t.Parallel()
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

// answerRow is one closing-file row citing their answer n of the saver's request.
func answerRow(r *runner, text string, n int) string {
	return fmt.Sprintf(`{"text":%q,"source":"answer:%s/%d","scope":"project"}`, text, r.rec.ID, n)
}

// formStage is the stage of the runner's table whose exit is the given form, by the gate rules and never by name (AR-1); the last one
// wins, as the savers take it. It returns the stage, not only its id, because a test reads its Label too.
func formStage(t *testing.T, r *runner, form string) rows.FreeStage {
	t.Helper()
	var out rows.FreeStage
	for _, st := range r.table[1:] {
		if p, err := r.predicate(st); err == nil && p == form {
			out = st
		}
	}
	if out.ID == "" {
		t.Fatalf("no stage exits by %s", form)
	}
	return out
}

// Expected from: spec N3 test 1 (L-509LOQ): q3 asked by the CheckForm stage, checker 1's ```learned block and save.json cite 3 -> the
// checker's row written, the final's refused naming the checker's label. Red-before: on N1's base the block is unread and the final's row is written.
func TestCheckerAnswerRowOwned(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{})
	check := formStage(t, r, pagescheck.CheckForm)
	for n := 1; n <= 3; n++ {
		askedBy(t, s, r, map[bool]string{true: check.ID, false: "free_plan"}[n == 3], n, "yes")
	}
	testpkg.Must(t, os.MkdirAll(filepath.Join(r.rec.Dir, "checks"), 0o700))
	block := "found nothing\n```learned\n[" + answerRow(r, "C ops reads the reports", 3) + "]\n```\n```targets\n[]\n```\n"
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "checks", "1.md"), []byte(block), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(`{"answer":"x","path":[],"knowledge":[`+answerRow(r, "F2 ops reads reports", 3)+`]}`), 0o600))
	testpkg.Must(t, r.save())
	bad := rowsOf(t, r, "knowledge_not_written")
	if stored := testpkg.Ok(knowledge.Rows(s))(t); !strings.Contains(stored, "C ops") || strings.Contains(stored, "F2 ops") || len(bad) != 1 || !strings.Contains(str(bad[0]["reason"]), "answer 3 already has its rows from "+check.Label) {
		t.Errorf("refused %v, store %s", bad, stored)
	}
}

// Expected from: spec N3 test 5 (route answer): plan.json `learned` citing the planner's answer is written before closeAnswer; today it is lost.
func TestAnswerRoutePlanLearnedWritten(t *testing.T) {
	t.Parallel()
	r, s := saver(t, `{"goal":"g","route":"answer","route_why":"w"}`, map[string]string{})
	answered(t, s, r, "yes")
	r.plan.Learned = []any{map[string]any{"text": "P logs may be read", "source": "answer:" + r.rec.ID + "/1", "scope": "project"}}
	testpkg.Must(t, r.save())
	if stored := testpkg.Ok(knowledge.Rows(s))(t); !strings.Contains(stored, "P logs") || len(rowsOf(t, r, "knowledge_written")) != 1 {
		t.Errorf("plan learned not written: %s", stored)
	}
}

// checkerWorld is the saver of the checked route with checker files 1 and 2 holding one ```learned row each (texts by group), q2 asked by
// the CheckForm stage and q1 by the planner, and an empty save.json list; texts[k] is checker k+1's row, "" for none.
func checkerWorld(t *testing.T, texts ...string) (*runner, local.Store) {
	r, s := saver(t, checked, map[string]string{"save.json": `{"answer":"x","path":[],"knowledge":[]}`})
	check := formStage(t, r, pagescheck.CheckForm)
	askedBy(t, s, r, "free_plan", 1, "yes")
	askedBy(t, s, r, check.ID, 2, "yes")
	testpkg.Must(t, os.MkdirAll(filepath.Join(r.rec.Dir, "checks"), 0o700))
	for k, text := range texts {
		if text != "" {
			block := "x\n```learned\n[" + answerRow(r, text, 2) + "]\n```\n```targets\n[]\n```\n"
			testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "checks", fmt.Sprintf("%d.md", k+1)), []byte(block), 0o600))
		}
	}
	return r, s
}

// Expected from: spec N3 edge "checker groups 1 and 2 both cite a checker's answer -> group 1's list" and review t-10664LOQ finding 1.
// Red-before: one stage id for both files wrote both rows (written rows 2).
func TestTwoCheckerGroupsOneAnswer(t *testing.T) {
	t.Parallel()
	r, s := checkerWorld(t, "G1 ops reads the reports", "G2 ops reads the reports daily")
	testpkg.Must(t, r.save())
	if stored := testpkg.Ok(knowledge.Rows(s))(t); !strings.Contains(stored, "G1 ops") || strings.Contains(stored, "G2 ops") || len(rowsOf(t, r, "knowledge_written")) != 1 {
		t.Errorf("stored %s", stored)
	}
}

// Expected from: review t-10664LOQ finding 2: the planner asked q1 and wrote no `learned` row; the executor and checker 1 cite 1 -> the
// executor's row is written, the checker's is not (the fallback pass goes in list order). Red-before: a mutant putting the checkers before
// work.json survived the rows above.
func TestFallbackOwnerIsTheFirstList(t *testing.T) {
	t.Parallel()
	r, s := checkerWorld(t, "", "")
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "work.json"), []byte(`{"done":[],"learned":[`+answerRow(r, "E ops reads the reports", 1)+`]}`), 0o600))
	block := "x\n```learned\n[" + answerRow(r, "C1 ops reads reports often", 1) + "]\n```\n```targets\n[]\n```\n"
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "checks", "1.md"), []byte(block), 0o600))
	testpkg.Must(t, r.save())
	if stored := testpkg.Ok(knowledge.Rows(s))(t); !strings.Contains(stored, "E ops") || strings.Contains(stored, "C1 ops") {
		t.Errorf("stored %s", stored)
	}
}

// builds counts the end builds a saver started; a test binary run as `dashboard page --end` would run its tests, so none starts.
var builds atomic.Int32

func init() {
	dashboard.Start = func(local.Store) error { builds.Add(1); return nil }
}

// Expected from: draft-b N6 test 5: each of the three save.go PathEnd sites starts one build when it wrote the end, none when
// PathEnd wrote nothing (a rerun, a request already ended).
func TestEndedRequestStartsOneBuild(t *testing.T) { // not parallel: builds is one for the whole process
	var r *runner
	for name, step := range map[string]func() error{
		"pathLine": func() error {
			return r.pathLine([]collect.Step{{Action: "other: across the request", Read: []string{"report"}}})
		},
		"closeAnswer": func() error { return r.closeAnswer() },
		"closeEnded":  func() error { rs, err := readRows(r.s, r.rec); closeEnded(r.s, r.rec, rs); return err },
	} {
		r, _ = saver(t, `{"goal":"g","route":"work","route_why":"w","actions":[{"id":"a"}],"risks":["r"],"executor_pages":["report"]}`, map[string]string{"work.json": `{"done":[]}`, "save.json": `{"answer":"x","path":[]}`})
		builds.Store(0)
		testpkg.Must(t, step())
		first := builds.Load()
		testpkg.Must(t, step())
		if first != 1 || builds.Load() != 1 {
			t.Errorf("%s: %d builds after the first end, %d after the repeat", name, first, builds.Load())
		}
	}
}

// Expected from: the spec of 24.12.2026 (factory blocks), sections 3, 3a and 8 test 3.
func TestNeedSaved(t *testing.T) {
	t.Parallel()
	save := `{"answer":"x","path":[],"knowledge":[
	 {"need":"environment","text":"carried need","source":"answer:nobody/9"},
	 {"text":"the basket is slow","source":"found:README.md","scope":"area:basket"},
	 {"need":"other","text":"the mobile address","scope":"stand:phone"},
	 {"text":"the bug form","until":"plain text","scope":"project"},
 {"text":"the stand is down","until":"use local","source":"page:wiki","scope":" Project"},
 {"key":"commands.run","value":"npm start","source":"page:wiki","scope":"Stand:phone"},
 {"key":"commands.run","value":"run tv","source":"page:wiki","scope":"stand:tv"},
 {"key":"stand.variants.tv.address","value":"http://tv","source":"page:wiki","scope":"project"},
	 {"need":"knowledge","text":"which export is meant","scope":"request"}]}`
	r, s := saver(t, checked, map[string]string{"save.json": save, "work.json": `{"done":[],"learned":[{"need":"access","text":"only in work"}]}`})
	testpkg.Must(t, r.save())
	got := testpkg.Ok(knowledge.Rows(s))(t)
	for _, want := range []string{"(not known yet) carried need (request " + r.rec.ID + ")", "area basket: the basket is slow (", "(not known yet) stand phone: the mobile address (", "(not known yet) the bug form Until then: plain text",
		"the stand is down Until then: use local (page:wiki)", "stand phone: commands.run: npm start (page:wiki)"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}
	if strings.Contains(got, "only in work") || strings.Contains(got, "which export") {
		t.Errorf("an earlier list's need or one of this request alone was written: %s", got)
	}
	_, _, err := knowledge.Set(s, "stand.name", "phone", "found:README.md", "project")
	testpkg.Must(t, err)
	later(t, r)
	testpkg.Must(t, r.save())
	texts := testpkg.Ok(knowledge.Texts(s))(t)
	if strings.Count(strings.Join(texts, "|"), "the mobile address") != 1 {
		t.Errorf("a second copy once the stand is known: %q", texts)
	}
	for stand, want := range map[string]string{"stand:phone": "npm start", "stand:tv": "run tv"} { // known since, and named below it in one list
		if e, _ := knowledge.Ending(s, "", "commands.run", stand); e.Text != want {
			t.Errorf("a key met before its stand: %+v", e)
		}
	}
	if again := testpkg.Ok(knowledge.Rows(s))(t); strings.Contains(again, "stand phone: ") {
		t.Errorf("a copy stays at project: %s", again)
	}
	later(t, r)
	testpkg.Must(t, r.save())
	if again := testpkg.Ok(knowledge.Texts(s))(t); len(again) != len(texts) {
		t.Errorf("the same rows were written twice: %q", again)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "onboard.json"), []byte(`{"topics":[],"knowledge":[{"need":"documents","text":"the report form"}]}`), 0o600))
	testpkg.Must(t, r.saveOnboard())
	if got = testpkg.Ok(knowledge.Rows(s))(t); !strings.Contains(got, "the report form (request "+r.rec.ID+")") {
		t.Errorf("onboarding need: %s", got)
	}
	if len(knowledgeRowProblems(s.Project, []any{map[string]any{"need": "other", "text": "t"}}, "f", "knowledge")) != 0 ||
		len(knowledgeRowProblems(s.Project, []any{map[string]any{"need": "other", "stale": "KN-1", "why": "w", "source": "found:README.md"}}, "f", "knowledge")) == 0 {
		t.Error("the gate on a need row and a mixed one")
	}
	long := map[string]any{"text": strings.Repeat("t", 1400), "until": strings.Repeat("u", 800), "source": "found:README.md", "scope": "project"}
	if len(knowledgeRowProblems(s.Project, []any{long}, "f", "knowledge")) != 1 || factOf(map[string]any{"until": "u", "source": "found:x"}, "", 1).text != "" {
		t.Error("the text as stored, with its until")
	}
	for _, words := range []string{"zz words", ""} {
		testpkg.Must(t, appendRow(s, r.rec, Row{"kind": "resumed", "choice": "retry", "stage": r.table[0].ID, "words": words}))
	}
	planner, next := testpkg.Ok(r.brief(r.table[0], 0))(t), testpkg.Ok(r.brief(r.table[1], 0))(t)
	if !strings.Contains(planner, "zz words") || !strings.Contains(planner, "put what they change into the plan") || strings.Contains(next, "zz words") {
		t.Errorf("their words: %s\n---\n%s", planner, next)
	}
}

// know runs the command line, which has no request; refused says it must fail.
func know(t *testing.T, s local.Store, refused bool, args ...string) string {
	t.Helper()
	s.Request = ""
	var b strings.Builder
	if err := knowledge.Run(s, args, &b); (err != nil) != refused {
		t.Errorf("%v: %v", args, err)
	}
	return b.String()
}

// Expected from: A39 spec N1 test 2 (A, D; walks 1, 2, 4, 6, 10; W7): each word is in the store at once and `status` names it once,
// whoever ended the row; a row of the saver is printed once; a store that cannot be read is said.
func TestLastingWordsWalk(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{})
	sib := &runner{rec: setup(t, s, "live")}
	src := func(rec Record, n int) string { return fmt.Sprintf("answer:%s/%d", rec.ID, n) }
	step := func(live string, kept, ended int) {
		t.Helper()
		out := testpkg.Ok(say(t, s, "status", "--task", r.rec.ID))(t)
		got := strings.Join(testpkg.Ok(knowledge.Texts(s))(t), ",")
		if k, e := strings.Count(out, "kept from your answer"), strings.Count(out, "no longer kept"); got != live || k != kept || e != ended {
			t.Errorf("live %q kept %d ended %d, want %q %d %d\n%s", got, k, e, live, kept, ended, out)
		}
	}
	no := func(name, value, source string) {
		know(t, s, false, "set", "denied."+name, "--value", value, "--source", source)
	}
	lift := func(id, source string) { know(t, s, false, "stale", id, "--why", "they lifted it", "--source", source) }
	askedBy(t, s, r, "free_plan", 1, "never restart")
	no("restart", "no1", src(r.rec, 1))
	step("no1", 1, 0)
	askedBy(t, s, r, "free_plan", 2, "from now on you may")
	lift("KN-1", src(r.rec, 2))
	step("", 1, 1)
	askedBy(t, s, r, "free_plan", 3, "no, never again")
	no("restart", "no2", src(r.rec, 1)) // walk 2: heard late, cites the first answer
	no("again", "no3", src(r.rec, 3))
	step("no2,no3", 3, 1)
	askedBy(t, s, sib, "free_plan", 1, "lifted for good")
	lift("KN-4", src(sib.rec, 1))
	step("no2", 3, 2)
	if out := testpkg.Ok(say(t, s, "status", "--task", r.rec.ID))(t); !strings.Contains(out, "your answer 1 in request "+sib.rec.ID) {
		t.Errorf("another request's end: %s", out)
	}
	know(t, s, false, "add", "--text", "says hello", "--source", src(r.rec, 1))
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(`{"answer":"x","path":[],"knowledge":[{"stale":"KN-6","why":"l","source":"`+src(r.rec, 2)+`"},{"text":"say hi","source":"`+src(r.rec, 2)+`","scope":"project"}]}`), 0o600))
	testpkg.Must(t, r.save())
	testpkg.Ok(say(t, s, "resume", "--task", r.rec.ID, "--choice", "stop"))(t)
	step("no2,say hi", 5, 3)
	know(t, s, true, "stale", "KN-3", "--why", "after the end", "--source", src(r.rec, 2))
	no("after", "no4", src(r.rec, 3))
	step("no2,say hi,no4", 6, 3)
	testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte("{broken"), 0o600))
	if out := testpkg.Ok(say(t, s, "status", "--task", r.rec.ID))(t); !strings.Contains(out, "what was kept from your answers cannot be shown") {
		t.Errorf("a broken store: %s", out)
	}
}

// Expected from: A39 spec N1 test 4 (invariant F, L2): no list stores a lasting no or yes, or ends one.
func TestListKeepsNoLastingWord(t *testing.T) {
	t.Parallel()
	r, s := saver(t, checked, map[string]string{})
	answered(t, s, r, "never restart")
	now := "answer:" + r.rec.ID + "/1"
	know(t, s, false, "set", "denied.restart", "--value", "restart", "--source", now)
	testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(`{"answer":"x","path":[],"knowledge":[{"stale":"KN-1","why":"l","source":"`+now+`"},{"key":"Denied.z","value":"z","source":"`+now+`","scope":"project"}]}`), 0o600))
	testpkg.Must(t, r.save())
	refused := rowsOf(t, r, "knowledge_not_written")
	if live := testpkg.Ok(knowledge.Texts(s))(t); strings.Join(live, ",") != "restart" || len(refused) != 2 {
		t.Fatalf("live %v, refused %v", live, refused)
	}
	for _, row := range refused {
		holdsAll(t, str(row["reason"]), []string{"factory knowledge set", "factory knowledge stale"})
	}
	for _, row := range []map[string]any{{"key": "allowed.x", "value": "v"}, {"stale": "denied.x", "why": "w"}} {
		if got := rowFormProblems(row); !slices.Equal(got, []string{lastingDoor}) {
			t.Errorf("%v: %q", row, got)
		}
	}
}

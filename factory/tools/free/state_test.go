// card: L-467LOQ (node N4a)

package free

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"factory/tools/journal"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/testpkg"
)

// Expected from: part B N4a tests (M3, N3, rulings 5 and 6): a takeover claim makes the old claim's appendRow
// lose with no row; only the last claim's beats keep it fresh; two claims at once leave one `running` row;
// two writers of 100 rows leave 200 whole lines; the said file holds its blocks in page order.
func TestClaimsAndRows(t *testing.T) {
	s := fixture(t, "")
	s.Wait = time.Minute
	rec := Record{ID: "t1", name: "free/t1"}
	a, err := claim(s, rec, "running", nil, Row{})
	if err != nil {
		t.Fatal(err)
	}
	if rs := testpkg.Ok(readRows(s, rec))(t); Stale(rs, time.Now()) || !Stale(rs, time.Now().Add(4*Heartbeat)) {
		t.Error("the claim row is the first beat: fresh now, stale after 3 beats")
	}
	b, err := claim(s, rec, "running", nil, Row{})
	if err != nil || a == b {
		t.Fatalf("takeover: %q %q %v", a, b, err)
	}
	if err = appendRow(s, rec, Row{"kind": "gate"}, a); !errors.Is(err, ErrClaimLost) {
		t.Errorf("old claim's row: %v", err)
	}
	if err = appendRow(s, rec, Row{"kind": "gate"}, ""); err != nil {
		t.Errorf("claim \"\" is never checked: %v", err)
	}
	testpkg.Must(t, writeRow(s, rec, Row{"kind": "beat", "claim": a})) // a late beat of the lost runner
	rs := testpkg.Ok(readRows(s, rec))(t)
	if len(rs) != 4 || Stale(rs, time.Now()) || !Stale(rs, time.Now().Add(4*Heartbeat)) {
		t.Errorf("the lost claim's beat kept the new claim fresh: %d rows", len(rs))
	}
	if _, err = claim(s, rec, "running", func([]Row) error { return errors.New("no") }, Row{}); err == nil {
		t.Error("a failing pre appended a row")
	}
	if _, err = claim(s, rec, "beat", nil, Row{}); err == nil {
		t.Error("claim of another kind")
	}
	// two claims at once on an empty request: one wins
	fresh := Record{ID: "t2", name: "free/t2"}
	var wg sync.WaitGroup
	var won int
	var mu sync.Mutex
	for range 2 {
		wg.Go(func() {
			_, err := claim(s, fresh, "running", func(rs []Row) error {
				if lastKind(rs, stateKinds...) >= 0 {
					return errors.New("taken")
				}
				return nil
			}, Row{})
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				won++
			}
		})
	}
	wg.Wait()
	if won != 1 {
		t.Errorf("claims won: %d", won)
	}
	many := Record{ID: "t3", name: "free/t3"}
	for range 2 {
		wg.Go(func() {
			for range 100 {
				if err := appendRow(s, many, Row{"kind": "beat"}, ""); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	if rs, err := readRows(s, many); err != nil || len(rs) != 200 {
		t.Errorf("rows: %d %v", len(rs), err)
	}
}

// Expected from: the NB golden record (rows/testdata/briefs/record/checks/1.said.md), the file R1's golden test pins:
// the replies in page order, the block header per page, "(no reply)" for none.
func TestWriteSaid(t *testing.T) {
	s := fixture(t, "")
	rec, plan := sealed(t, s)
	want, err := os.ReadFile("../rows/testdata/briefs/record/checks/1.said.md")
	if err != nil {
		t.Fatal(err)
	}
	table := shipped(t)
	testpkg.Must(t, os.Remove(rec.Dir+"/checks/1.said.md"))
	testpkg.Must(t, os.Remove(rec.Dir+"/checks/2.said.md"))
	for _, c := range []struct {
		page  int
		reply string
	}{{2, "nothing new"}, {1, "Found a missing label on the form."}} { // out of order: the file keeps page order
		if err := writeSaid(s, rec, table, plan, 1, c.page, c.reply); err != nil {
			t.Fatal(err)
		}
	}
	if got := testpkg.Ok(os.ReadFile(rec.Dir + "/checks/1.said.md"))(t); string(got) != string(want) {
		t.Errorf("said file:\n%s", got)
	}
	if err := writeSaid(s, rec, table, plan, 2, 2, " "); err != nil {
		t.Fatal(err)
	}
	if got := testpkg.Ok(os.ReadFile(rec.Dir + "/checks/2.said.md"))(t); string(got) != "### Checker 2 after page errors\n\n(no reply)\n" {
		t.Errorf("no reply: %q", got)
	}
}

// Expected from: part B N4a tests ruling 6, N2: appendRow called while a goroutine is inside claim returns after it,
// within 1 s; writeSaid takes no lock and returns within 1 s while claim is still inside.
func TestWritersAroundClaim(t *testing.T) {
	s := fixture(t, "")
	s.Wait = time.Minute
	rec, plan := sealed(t, s)
	in, release, claimed := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		_, err := claim(s, rec, "running", func([]Row) error { close(in); <-release; return nil }, Row{})
		claimed <- err
	}()
	table := shipped(t) // read here: its t.Fatal must not run on a goroutine the test does not own
	<-in
	appended, said := make(chan error, 1), make(chan error, 1)
	go func() { appended <- appendRow(s, rec, Row{"kind": "gate"}, "") }()
	go func() { said <- writeSaid(s, rec, table, plan, 1, 1, "x") }()
	select {
	case err := <-said:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(time.Second):
		t.Error("writeSaid waited for claim")
	}
	select {
	case err := <-appended:
		t.Errorf("appendRow ran while claim was inside: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	close(release)
	testpkg.Must(t, <-claimed)
	select {
	case err := <-appended:
		if rs := testpkg.Ok(readRows(s, rec))(t); err != nil || !slices.Equal(kinds(rs), []string{"running", "gate"}) {
			t.Errorf("rows after claim: %v %v", kinds(rs), err)
		}
	case <-time.After(time.Second):
		t.Error("appendRow did not return after claim")
	}
}

// Expected from: ruling 6 and RULES (a stopped beat reads Stale): an error that is not a lost claim (the rows lock busy)
// does not end the beats; the next tick writes one (F5).
func TestBeatsSurviveABusyLock(t *testing.T) {
	s := fixture(t, "")
	s.Wait = 20 * time.Millisecond
	defer func(h time.Duration) { Heartbeat = h }(Heartbeat)
	Heartbeat = 30 * time.Millisecond
	rec := Record{ID: "t1", name: "free/t1"}
	id := testpkg.Ok(claim(s, rec, "running", nil, Row{}))(t)
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { beats(ctx, s, rec, id, make(chan struct{})); close(done) }()
	testpkg.Must(t, s.Locked(rec.lock(), func() error { time.Sleep(400 * time.Millisecond); return nil })) // every tick meanwhile is ErrBusy
	time.Sleep(300 * time.Millisecond)
	stop()
	<-done
	if rs := testpkg.Ok(readRows(s, rec))(t); count(rs, "beat") == 0 {
		t.Errorf("no beat after the lock was free: %v", kinds(rs))
	}
}

// Expected from: part_said_header as data (assignments.yaml) and F6: the file is found by the rendered header, so a
// reworded row still keeps page 1's block when page 2 is written.
func TestSaidBlocksFollowTheHeaderRow(t *testing.T) {
	s, _ := host(t, "happy")
	file := s.Package + "/data/assignments.yaml"
	b := testpkg.Ok(os.ReadFile(file))(t)
	if !strings.Contains(string(b), "### Checker %(id)s after page") {
		t.Fatal("the header row moved")
	}
	testpkg.Must(t, os.WriteFile(file, []byte(strings.Replace(string(b), "### Checker %(id)s after page", "### Checker %(id)s, after page", 1)), 0o600))
	rec, plan := sealed(t, s)
	for page, reply := range []string{"first", "second"} {
		if err := writeSaid(s, rec, shipped(t), plan, 1, page+1, reply); err != nil {
			t.Fatal(err)
		}
	}
	if got := testpkg.Ok(os.ReadFile(rec.Dir + "/checks/1.said.md"))(t); strings.Count(string(got), ", after page") != 2 || !strings.Contains(string(got), "first") || !strings.Contains(string(got), "second") {
		t.Errorf("said file:\n%s", got)
	}
}

// Expected from: re-review F9 rest (one name builder for Open and lookup, with Open's refusals): an id that names
// another folder, and a work root outside the project, are refused by `run` in the words `start` uses.
func TestLookupRefusesLikeOpen(t *testing.T) {
	s := fixture(t, "")
	testpkg.Must(t, os.MkdirAll(s.Work+"/free/x/y", 0o755))
	testpkg.Must(t, os.WriteFile(s.Work+"/free/x/y/stages.jsonl", []byte("{\"kind\":\"start\"}\n"), 0o600))
	out := s
	out.Work = t.TempDir()
	for _, c := range []struct {
		s  local.Store
		id string
	}{{s, "x/y"}, {s, "../x"}, {out, "r1"}} {
		_, lerr := lookup(c.s, c.id)
		_, oerr := Open(c.s, Request{ID: c.id, Text: "x"})
		if lerr == nil || oerr == nil || lerr.Error() != oerr.Error() {
			t.Errorf("id %q: lookup %v; Open %v", c.id, lerr, oerr)
		}
	}
	// part B Common (every new read states broken): a stages.jsonl line that is not a JSON object is refused by its
	// line number, never skipped (a skip would make a later stage read fewer rows)
	testpkg.Must(t, os.WriteFile(s.Work+"/free/x/stages.jsonl", []byte("{\"kind\":\"start\"}\n{\"kind\":\n"), 0o600))
	if rs, err := readRows(s, Record{ID: "x", name: "free/x"}); err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("broken line: %v %v", rs, err)
	}
	// part B Common (every new read states oversized): whole rows past the 1 MiB record bound are refused, not cut
	testpkg.Must(t, os.WriteFile(s.Work+"/free/x/stages.jsonl", []byte(strings.Repeat("{\"kind\":\"beat\"}\n", maxRecord/16+1)), 0o600))
	if rs, err := readRows(s, Record{ID: "x", name: "free/x"}); err == nil {
		t.Errorf("oversized rows file: %d rows read", len(rs))
	}
}

// Expected from: verdict t-10428LOQ (checker half) and W-632LOQ and spec 20261217-whole-scope-look r2 (F5, test 6): with no save.json to answer, the end print says what the
// executor did not do and the targets it did not look at, as it wrote them; with save.json the final stage judged, so neither is printed.
func TestEndPrintLeftOnlyWithoutSave(t *testing.T) {
	s, _ := host(t, "happy")
	rec, _ := drive(t, s, "live")
	save := filepath.Join(rec.Dir, "save.json")
	if err := os.Remove(save); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "work.json"), []byte(`{"not_done":[{"what":"w","why":"y"}],"targets":[{"target":"t","looks":0,"not_looked":"r"}]}`), 0o600))
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "checks", "1.md"), []byte("f\n```targets\n[{\"target\":\"t\",\"looks\":0,\"not_looked\":\"q\"}]\n```\n"), 0o600))
	out := testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t)
	if !strings.Contains(out, "not done: w -- y\n") || !strings.Contains(out, "not looked by the executor: t -- r\n") || !strings.Contains(out, "not looked by checker 1: t -- q\n") {
		t.Errorf("no save.json:\n%s", out)
	}
	testpkg.Must(t, os.WriteFile(save, []byte(`{"answer":"final message","path":[]}`), 0o600))
	if out = testpkg.Ok(say(t, s, "status", "--task", rec.ID))(t); strings.Contains(out, "not done:") || strings.Contains(out, "not looked by") {
		t.Errorf("save.json present:\n%s", out)
	}
}

// Expected from: spec 20261218 tests 4 and 5 (L-492LOQ): a claim holds only while its own `running` row is the last state row;
// no writer appends after `stopped` or `done`, every other state still takes an unclaimed row.
func TestClaimEndsAtAnyStateRow(t *testing.T) {
	s := fixture(t, "")
	for i, c := range []struct {
		kind  string
		after bool // an unclaimed row passes after it
	}{{"stopped", false}, {"done", false}, {"dead_end", true}, {"waiting", true}, {"resumed", true}} {
		rec := Record{ID: "t" + string(rune('a'+i)), name: "free/t" + string(rune('a'+i))}
		a := testpkg.Ok(claim(s, rec, "running", nil, Row{}))(t)
		testpkg.Must(t, appendRow(s, rec, Row{"kind": "gate"}, a)) // a gate row after the claim leaves it held
		testpkg.Must(t, writeRow(s, rec, Row{"kind": c.kind, "claim": a}))
		if err := appendRow(s, rec, Row{"kind": "gate"}, a); !errors.Is(err, ErrClaimLost) {
			t.Errorf("%s: its own claim after it: %v", c.kind, err)
		}
		err := appendRow(s, rec, Row{"kind": "stage_start"}, "")
		if c.after != (err == nil) || !c.after && !strings.Contains(err.Error(), "has ended") {
			t.Errorf("%s: an unclaimed row: %v", c.kind, err)
		}
	}
}

// Expected from: owner's word W-649LOQ (the factory says in chat what was done to existing tests and cases): the end print's
// `existing` lines from save.json, else work.json; a present field never prints nothing, an absent one prints nothing.
func TestExistingNotes(t *testing.T) {
	head := "existing tests and test cases changed (tell the person in your chat message, not in the report; a text test case in most detail):\n"
	two := `{"existing":[{"what":"login_test.go TestLogin","where":"app repo","action":"extended","how":"adds a locked-account case"},{"what":"TC-7 Reset","where":"TMS","action":"deleted","how":""}]}`
	cases := []struct{ name, save, work, want string }{
		{"save two entries", two, `{"existing":[{"what":"ignored"}]}`, head + "- extended: login_test.go TestLogin (app repo) -- adds a locked-account case\n- deleted: TC-7 Reset (TMS)\n"},
		{"save without the field reads work", `{"answer":"a"}`, `{"existing":[{"what":"a_test.go TestA","where":"repo","action":"changed","how":"new data"}]}`, head + "- changed: a_test.go TestA (repo) -- new data\n"},
		{"empty list", `{"existing":[]}`, ``, "existing tests and test cases: none changed\n"},
		{"not a list", `{"existing":"none"}`, ``, "existing tests and test cases: `existing` of save.json is not a list\n"},
		{"work not a list", ``, `{"existing":{}}`, "existing tests and test cases: `existing` of work.json is not a list\n"},
		{"entry is a number", `{"existing":[5]}`, ``, head + "- entry 1 is not readable\n"},
		{"no field anywhere", `{"answer":"a"}`, `{"done":[]}`, ""},
	}
	for _, c := range cases {
		files := map[string]string{"work.json": c.work}
		if c.work == "" {
			delete(files, "work.json")
		}
		r, s := saver(t, checked, files)
		var save map[string]any
		if c.save != "" {
			testpkg.Must(t, os.WriteFile(filepath.Join(r.rec.Dir, "save.json"), []byte(c.save), 0o600))
			save, _ = readObject(s.Project, r.rec.Dir, "save.json")
		}
		var out strings.Builder
		existingNotes(s, r.rec, save, &printer{w: &out})
		if out.String() != c.want {
			t.Errorf("%s: got %q, want %q", c.name, out.String(), c.want)
		}
	}
}

// Expected from: spec NH test 2 (W-659LOQ): finalGone is true when the last claim is a `without` right after a `dead_end` of the SaveForm stage (S, a
// checker is C). Red-before: r3's predicate (the claim's stage, the last `stage_start`) is true on (b) and (g).
func TestFinalGonePredicate(t *testing.T) {
	s := fixture(t, "")
	r := &runner{s: s, table: shipped(t)}
	S, C := formStage(t, r, pagescheck.SaveForm).ID, formStage(t, r, pagescheck.CheckForm).ID
	k := func(kind, stage, choice string) Row { return Row{"kind": kind, "stage": stage, "choice": choice} }
	a := []Row{k("dead_end", S, ""), k("running", S, "without")}
	b := []Row{k("stage_start", S, ""), k("waiting", S, ""), k("unattended", S, ""), k("running", S, "without"), k("carried", S, ""), k("gate", S, "")}
	for _, c := range []struct {
		name string
		rs   []Row
		want bool
	}{
		{"a", a, true}, {"b", b, false}, {"c", append(slices.Clone(a), k("running", "", "")), true},
		{"d", []Row{k("dead_end", S, ""), k("running", S, "retry"), k("stage_start", S, ""), k("dead_end", S, ""), k("running", S, "without")}, true},
		{"e", append(slices.Clone(b), a...), true}, {"f", []Row{k("dead_end", S, ""), k("resumed", S, "without")}, true},
		{"g", []Row{k("waiting", S, ""), k("resumed", S, "without")}, false}, {"h", []Row{k("dead_end", C, ""), k("running", C, "without")}, false},
		{"i", []Row{k("dead_end", S, ""), k("running", S, "retry")}, false}, {"j", append(slices.Clone(a), k("saved", "", ""), k("done", "", "")), true},
	} {
		if got, err := finalGone(s, c.rs); err != nil || got != c.want {
			t.Errorf("(%s) = %v, %v, want %v", c.name, got, err, c.want)
		}
	}
	// a table that cannot be read is an error, never "not gone" (axis 1; re-review t-10668LOQ finding 1, mutant M2)
	bad := s
	bad.Package = filepath.Join(t.TempDir(), "no-package")
	if got, err := finalGone(bad, a); err == nil || got {
		t.Errorf("missing package: finalGone = %v, %v, want an error", got, err)
	}
}

// Expected from: NM test (draft-b section 4, W-658LOQ option b): `free status` prices the tokens at the list price through the dashboard's
// price; no list is `unmeasured: no rate list`, a part unknown or a model not recorded is `unmeasured`, never 0 or a partial figure.
func TestPriceLine(t *testing.T) {
	list := `{"rows": [{"model": "m-1", "in": 2, "out": 10, "cache_read": 0.1, "cache_write": 2.5, "cache_write_1h": 4, "currency": "USD", "tariff_date": "2026-12-01", "source": "test", "basis": "list_price"}]}`
	full := journal.Used{Sessions: 1, Known: 1, Sum: map[string]int64{"in": 1_000_000, "out": 500_000, "cache_read": 0, "cache_write": 0, "cache_write_1h": 0}}
	dir := t.TempDir()
	s := local.Store{Package: dir}
	if got := priceLine(s, full, "m-1"); !strings.HasPrefix(got, "price: unmeasured: no rate list") {
		t.Errorf("no list: %q", got)
	}
	testpkg.Must(t, os.MkdirAll(filepath.Join(dir, "data"), 0o755))
	testpkg.Must(t, os.WriteFile(filepath.Join(dir, "data", "rates.yaml"), []byte(list), 0o644))
	for name, c := range map[string]struct {
		used  journal.Used
		model string
		want  string
	}{
		"priced":         {full, "m-1", "price: 7.000000 USD (list price of 2026-12-01)"}, // 1 M in x 2 + 0.5 M out x 10
		"no model":       {full, "", "price: unmeasured: model not recorded"},
		"a model no row": {full, "m-2", "price: unmeasured: no rate for m-2"},
		"killed launch":  {journal.Used{Sessions: 2, Known: 1, Sum: map[string]int64{}}, "m-1", "price: unmeasured: a launch has no token counts"},
		"a kind unknown": {journal.Used{Sessions: 1, Known: 1, Sum: map[string]int64{"in": 5}}, "m-1", "price: incomplete: out unknown; cache_read unknown; cache_write unknown"},
	} {
		if got := priceLine(s, c.used, c.model); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

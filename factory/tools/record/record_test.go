// card: L-698CWD

package record

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"factory/tools/local"
)

type f = map[string]any

var (
	plan   = Writer{Step: "story_plan"}
	tester = Writer{Step: "story_test"}
	second = Writer{Step: "story_check", Checker: 2}
)

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func row(section string, fields f) Draft { return Draft{Section: section, Fields: fields} }

func must(t *testing.T, s local.Store, w Writer, batch ...Draft) []string {
	t.Helper()
	ids, err := Add(s, "r-1", w, batch)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func refused(t *testing.T, err error, words ...string) {
	t.Helper()
	for _, word := range words {
		if err == nil || !strings.Contains(err.Error(), word) {
			t.Fatalf("got %v, want a refusal holding %q", err, word)
		}
	}
}

func loaded(t *testing.T, s local.Store) Story {
	t.Helper()
	d, err := Load(s, "r-1")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// story is a record with CHK-1 of two expected results, TST-1, an empty run RUN-1, a cut one RUN-2 and a finished one RUN-3.
func story(t *testing.T) local.Store {
	t.Helper()
	project := t.TempDir()
	if err := os.Mkdir(filepath.Join(project, ".light-factory"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"empty.log": "", "cut.log": "half", "full.log": "all"} {
		put(t, filepath.Join(project, name), text)
	}
	s := local.Store{Package: "../..", Project: project, Work: filepath.Join(project, ".light-factory"), Redact: func(raw string) string {
		return strings.ReplaceAll(raw, "private-value", "masked")
	}}
	if err := Init(s, "r-1"); err != nil {
		t.Fatal(err)
	}
	must(t, s, plan,
		row("sources", f{"what": "ticket", "where": "T-1", "read": "api"}),
		row("requirements", f{"text": "a total", "sources": "SRC-1"}),
		row("checks", f{"requirements": []any{"REQ-1"}, "what": "add two", "then": []any{"sum", "count"}, "level": "wide", "mode": "auto", "mode_why": "."}))
	run := func(output, ended string) Draft {
		return row("runs", f{"command": "go", "output": output, "ended": ended, "stand": "s", "build": "b"})
	}
	must(t, s, tester, row("tests", f{"name": "t", "files": "full.log", "origin": "new"}),
		run("empty.log", "finished"), run("cut.log", "cut"), run("full.log", "finished"))
	return s
}

func result(word string, more f) Draft {
	fields := f{"expected": "CHK-1.1", "result": word}
	for k, v := range more {
		fields[k] = v
	}
	return row("results", fields)
}

// expected from: part B section 4 (all or nothing, the types of section 3) and section 8.
func TestBadRows(t *testing.T) {
	s := story(t)
	before := len(loaded(t, s).Rows)
	link := func(expected string) Draft { return row("links", f{"expected": expected, "why": "."}) }
	_, err := Add(s, "r-1", tester, []Draft{link("CHK-1.1"), link("CHK-1.9"), link("CHK-1.2")})
	refused(t, err, "row 2: expected", "CHK-1.9")
	for _, c := range []struct {
		bad   Draft
		words string
	}{
		{link("CHK-1.0"), "expected"},
		{link("CHK-1.01"), "expected"},
		{link("CHK-1"), "expected"},
		{row("links", f{"expected": "CHK-1.1", "test": "TST-1"}), "needs expected+test+assert"},
		{row("findings", f{"about": "CHK-1", "looks": "x"}), "looks"},
		{row("findings", f{"about": "CHK-1", "looks": 0.5}), "looks"},
		{row("findings", f{"text": "x", "send_back": "y"}), "send_back"},
		{row("findings", f{"text": "a private-value"}), "text: mask the secret value"},
		{row("evidence", f{"files": "../out.log", "shows": "x", "run": "RUN-3"}), "files"},
		{row("evidence", f{"files": filepath.Join(t.TempDir(), "out.log"), "shows": "x", "run": "RUN-3"}), "copy it under the request's folder"},
		{row("bugs", f{"title": "t", "file": "../bug.md", "rests_on": "REQ-1", "severity": "low", "proof": "RUN-3"}), "copy it under the request's folder"},
		{row("evidence", f{"files": "none.log", "shows": "x", "run": "RUN-3"}), "no file"},
		{row("evidence", f{"files": "empty.log", "shows": "x", "run": "RUN-1"}), "empty.log is empty"},
		{row("runs", f{"sha256": "x"}), "sha256"},
		{row("sorces", nil), "known: added_pages"},
		{result("not run", nil), "why"},
	} {
		_, err := Add(s, "r-1", tester, []Draft{c.bad})
		refused(t, err, "row 1: ", c.words)
	}
	_, err = Add(s, "r-1", tester, []Draft{link("CHK-1.1"), link("CHK-2.1"), link("CHK-3.1")})
	refused(t, err, "row 2", "row 3")
	if got := len(loaded(t, s).Rows); got != before {
		t.Fatalf("a refused batch wrote %d rows", got-before)
	}
}

// expected from: part B section 4, the proof rule, and section 11 N2.
func TestProof(t *testing.T) {
	s := story(t)
	must(t, s, tester,
		row("evidence", f{"files": "full.log", "shows": "other run's", "run": "RUN-3"}),
		row("evidence", f{"files": "cut.log", "shows": "the part", "run": "RUN-2"}),
		row("evidence", f{"files": "full.log", "shows": "by hand", "stand": "s", "build": "b"}), Draft{Section: "evidence", None: "."})
	for _, c := range []struct {
		row   Draft
		words string // "" passes
	}{
		{result("passed", nil), "needs run or evidence"},
		{result("failed", nil), "needs run or evidence"},
		{result("passed", f{"run": "RUN-9"}), "run: RUN-9"},
		{result("passed", f{"evidence": "EVD-4"}), "evidence: EVD-4"}, // a none row is no proof
		{result("passed", f{"run": "RUN-1"}), "output is empty"},
		{result("passed", f{"run": "RUN-2"}), `passed on RUN-2, which ended "cut"`},
		{result("passed", f{"run": "RUN-2", "evidence": "EVD-1"}), `ended "cut"`},
		{result("passed", f{"run": "RUN-2", "evidence": "EVD-2"}), ""},
		{result("passed", f{"run": "RUN-2", "evidence": "EVD-3"}), ""},
		{result("passed", f{"run": "RUN-3"}), ""},
		{result("passed", f{"evidence": "EVD-3"}), ""},
		{result("failed", f{"run": "RUN-2"}), ""},
		{result("unknown", f{"why": "."}), ""},
	} {
		_, err := Add(s, "r-1", tester, []Draft{c.row})
		if c.words == "" && err != nil {
			t.Fatal(c.row.Fields, err)
		} else if c.words != "" {
			refused(t, err, c.words)
		}
	}
	// A correction that unproves a result is refused by the result's name.
	_, err := Revise(s, "r-1", tester, []Change{{ID: "RUN-3", Fields: f{"ended": "cut"}}})
	refused(t, err, "RES-3")

	// Ending a run ends its evidence and the results on it, and says who else names them.
	must(t, s, tester, row("findings", f{"about": "RUN-2", "text": "slow"}))
	ended, named, err := Stale(s, "r-1", tester, []string{"RUN-2"}, "wrong stand")
	if got := strings.Join(ended, " "); err != nil || got != "RUN-2 EVD-2 RES-1 RES-2 RES-5" {
		t.Fatal(got, err)
	}
	if got := strings.Join(named, " "); got != "FND-1" {
		t.Fatal(got)
	}
	_, err = Add(s, "r-1", tester, []Draft{result("passed", f{"run": "RUN-2"})})
	refused(t, err, "run: RUN-2")

	// A file another live run holds with other bytes.
	put(t, filepath.Join(s.Project, "full.log"), "again")
	_, err = Add(s, "r-1", tester, []Draft{row("runs", f{"command": "go", "output": "full.log", "ended": "finished", "stand": "s", "build": "b"})})
	refused(t, err, "RUN-3 keeps this file")

	// Its own output, saved again, is no other run's; the result goes though its evidence was replaced after it.
	for _, c := range []Change{{ID: "RUN-3", Fields: f{"output": "full.log"}}, {ID: "EVD-1", Fields: f{"shows": "all"}}} {
		if _, err := Revise(s, "r-1", tester, []Change{c}); err != nil {
			t.Fatal(err)
		}
	}
	must(t, s, tester, result("failed", f{"evidence": "EVD-1"}))
	if _, err := Revise(s, "r-1", tester, []Change{{ID: "EVD-5", Fields: f{"shows": "more"}}}); err != nil {
		t.Fatal(err)
	}
	ended, _, err = Stale(s, "r-1", tester, []string{"RUN-4"}, "wrong stand")
	if got := strings.Join(ended, " "); err != nil || got != "RUN-4 RES-3 EVD-6 RES-7" {
		t.Fatal(got, err)
	}
}

// expected from: part B section 4, a reference follows the replacement; a revise keeps the rest.
func TestReplaced(t *testing.T) {
	s := story(t)
	revise := func(id string, fields f) Story {
		t.Helper()
		if _, err := Revise(s, "r-1", plan, []Change{{ID: id, Fields: fields}}); err != nil {
			t.Fatal(err)
		}
		return loaded(t, s)
	}
	check := func(d Story, one, two string) {
		t.Helper()
		for from, want := range map[string]string{"CHK-1.1": one, "CHK-1.2": two} {
			if got, ok := d.resolve(from); ok != (want != "") || ok && got != want {
				t.Fatalf("%s resolves to %q %v, want %q", from, got, ok, want)
			}
		}
	}
	check(revise("CHK-1", f{"level": "narrow", "risk": "money"}), "CHK-2.1", "CHK-2.2")
	check(revise("CHK-2", f{"then": []any{"sum", "count", "more"}}), "CHK-3.1", "CHK-3.2")
	d := revise("CHK-3", f{"risk": nil})
	check(d, "CHK-4.1", "CHK-4.2")
	must(t, s, tester, row("links", f{"expected": "CHK-1.1", "why": "."}), row("cases", f{"checks": "CHK-1", "why": "."}))
	now, ok := d.Current("CHK-1")
	if !ok || now.ID != "CHK-4" || now.Text("level") != "narrow" || now.Text("what") != "add two" || now.Fields["risk"] != nil {
		t.Fatalf("%+v", now)
	}
	if got := len(d.Live("checks")); got != 1 {
		t.Fatal(got)
	}
	check(revise("CHK-4", f{"then": []any{"sum", "number"}}), "CHK-5.1", "")
	check(revise("CHK-5", f{"then": []any{"count"}}), "", "")
	_, err := Revise(s, "r-1", plan, []Change{{ID: "CHK-1"}})
	refused(t, err, "CHK-6")
	_, err = Add(s, "r-1", tester, []Draft{row("links", f{"expected": "CHK-1.1", "why": "."})})
	refused(t, err, "CHK-1.1 names no expected result")

	s = story(t)
	check(revise("CHK-1", f{"what": "add three"}), "", "")
	moved, err := Revise(s, "r-1", plan, []Change{{ID: "REQ-1", Fields: f{"text": "a sum"}}})
	if err != nil || moved[0].New != "REQ-2" || strings.Join(moved[0].NamedBy, " ") != "CHK-2" {
		t.Fatal(moved, err)
	}
}

// expected from: part B section 4 (who may write) and section 6 (Line: the id and the shown fields).
func TestWritersAndLine(t *testing.T) {
	s := story(t)
	must(t, s, second, row("findings", f{"text": "one\ntwo", "send_back": "redo", "about": "CHK-1"}))
	for _, w := range []Writer{tester, {Step: "story_check", Checker: 1}} {
		_, err := Revise(s, "r-1", w, []Change{{ID: "FND-1", Fields: f{"text": "x"}}})
		refused(t, err, "FND-1 is a finding of story_check")
		_, _, err = Stale(s, "r-1", w, []string{"FND-1"}, "x")
		refused(t, err, "FND-1 is a finding of story_check")
	}
	_, _, err := Stale(s, "r-1", tester, []string{"REQ-1"}, "private-value")
	refused(t, err, "reason")
	must(t, s, plan, Draft{Section: "requirements", None: "no source"})
	d := loaded(t, s)
	found := d.Live("findings")[0]
	if got := d.Line(found); got != "FND-1; text: one two" {
		t.Fatalf("%q", got)
	}
	// A data row of the section takes a none row away; a checker's stays beside another's findings and shows its reason.
	if got := d.Live("requirements"); len(got) != 1 || got[0].ID != "REQ-1" {
		t.Fatal(got)
	}
	must(t, s, Writer{Step: "story_check", Checker: 1}, Draft{Section: "findings", None: "all holds"})
	d = loaded(t, s)
	if got := d.Live("findings"); len(got) != 2 || d.Line(got[1]) != "FND-2; none: all holds" {
		t.Fatal(got)
	}
}

// expected from: forge/specs/20261229-story-fixes-e-fix-round-spec.md E1 (a change is one when a person reads other words)
// and E5 (what was added and what was ended since a border, with the reason; a replaced row is no ended one).
func TestSeenAndSince(t *testing.T) {
	s := story(t)
	for _, step := range []struct {
		id     string
		fields f
		same   bool
	}{
		{"REQ-1", f{"sources": []any{"SRC-1"}}, true},
		{"REQ-2", f{"text": "a sum"}, false},
		{"CHK-1", f{"then": []any{"sum", "count", "count"}}, false},
		{"CHK-2", f{"then": []any{"sum", "count count"}}, false},
	} {
		moved, err := Revise(s, "r-1", plan, []Change{{ID: step.id, Fields: step.fields}})
		if err != nil {
			t.Fatal(err)
		}
		if got := slices.Contains(loaded(t, s).Seen([]string{step.id}), moved[0].New); got != step.same {
			t.Fatalf("%s to %v reads the same: %v", step.id, step.fields, got)
		}
	}

	stale := func(id, why string) {
		t.Helper()
		if _, _, err := Stale(s, "r-1", tester, []string{id}, why); err != nil {
			t.Fatal(err)
		}
	}
	stale("RUN-1", "before the border")
	border := len(loaded(t, s).Rows)
	must(t, s, tester, row("tests", f{"name": "u", "files": "full.log", "origin": "new"}))
	if _, err := Revise(s, "r-1", tester, []Change{{ID: "TST-2", Fields: f{"name": "v"}}}); err != nil {
		t.Fatal(err)
	}
	stale("TST-1", "joined\ninto TST-3")
	// TST-3 stands exactly at border+1: the first row asked for is in
	for _, now := range []struct {
		ended []string
		want  string
	}{
		{[]string{"RUN-1"}, "tests: TST-3 (for TST-2)|tests, ended: TST-1 (joined into TST-3)"},
		{[]string{}, "runs, ended: RUN-1 (before the border)|tests: TST-3 (for TST-2)|tests, ended: TST-1 (joined into TST-3)"},
		{nil, "tests: TST-3 (for TST-2)"},
	} {
		if got := strings.Join(loaded(t, s).Since(border+1, now.ended, now.ended != nil), "|"); got != now.want {
			t.Fatalf("%v: %q, want %q", now.ended, got, now.want)
		}
	}
}

// expected from: part B 5.2: the report step adds a bug and its red, corrects its own row, and changes no other step's.
func TestReportOnlyAdds(t *testing.T) {
	s, report := story(t), Writer{Step: "story_report"}
	bug := row("bugs", f{"title": "t", "file": "full.log", "rests_on": "REQ-1", "severity": "low", "proof": "RUN-3"})
	must(t, s, tester, bug)
	must(t, s, report, bug, row("reds", f{"expected": "CHK-1.1", "cause": "product", "bugs": []any{"BUG-2"}}))
	_, err := Revise(s, "r-1", report, []Change{{ID: "BUG-2", Fields: f{"title": "u"}}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = Revise(s, "r-1", report, []Change{{ID: "BUG-1", Fields: f{"title": "u"}}})
	refused(t, err, "BUG-1 is a row of story_test", "only adds here")
	_, _, err = Stale(s, "r-1", report, []string{"BUG-1"}, "x")
	refused(t, err, "only adds here")
	// a requirement the person added when the testing was over (the live check of 30.12.2026) comes whole, by hand and with no test
	src := must(t, s, report, row("sources", f{"what": "w", "where": "question 4", "read": "whole"}))[0]
	req := must(t, s, report, row("requirements", f{"text": "late", "sources": src}))[0]
	chk := must(t, s, report, row("checks", f{"requirements": req, "what": "w", "then": []any{"seen"}, "level": "e2e", "mode": "manual", "mode_why": "by hand"}))[0]
	evd := must(t, s, report, row("evidence", f{"files": "full.log", "shows": "x", "stand": "a", "build": "b"}),
		row("links", f{"expected": chk + ".1", "why": "after the testing"}), row("cases", f{"checks": chk, "why": "after the testing"}))[0]
	must(t, s, report, row("results", f{"expected": chk + ".1", "result": "passed", "evidence": evd}))
	_, err = Revise(s, "r-1", report, []Change{{ID: "REQ-1", Fields: f{"text": "weaker"}}})
	refused(t, err, "only adds here")
	_, err = Add(s, "r-1", report, []Draft{row("tests", f{"name": "n", "files": "full.log", "origin": "new"})})
	refused(t, err, "tests")
}

// expected from: part B sections 4 and 6 (Init, Load, one lock, one rename, the 8 MiB bound).
func TestStorage(t *testing.T) {
	s := story(t)
	refused(t, Init(s, "r-1"), "exists")
	refused(t, Init(s, ".."), "refused")
	if err := Init(s, "r-2"); err != nil {
		t.Fatal(err)
	}
	theirs, err := os.ReadFile(filepath.Join(s.Work, "free", "r-1", "record.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(s.Work, "free", "r-2", "record.yaml"), string(theirs))
	_, err = Load(s, "r-2")
	refused(t, err, "restore it") // another request's record

	var group sync.WaitGroup
	ids := make([]string, 2)
	for i := range ids {
		group.Go(func() {
			got, err := Add(s, "r-1", tester, []Draft{{Section: "assumptions", None: "."}})
			if err != nil {
				t.Error(err)
				return
			}
			ids[i] = got[0]
		})
	}
	group.Wait()
	if ids[0] == ids[1] || len(loaded(t, s).Live("assumptions")) != 2 {
		t.Fatal(ids)
	}

	file := filepath.Join(s.Work, "free", "r-1", "record.yaml")
	put(t, file+".cut.tmp", "{")
	old, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	loaded(t, s)
	_, err = Add(s, "r-1", tester, []Draft{{Section: "assumptions", None: strings.Repeat("long words ", 800_000)}})
	refused(t, err, "8 MiB")
	put(t, file, strings.Replace(string(old), "ticket", "tickeT", 1))
	_, err = Load(s, "r-1")
	refused(t, err, "was changed outside factory record; restore it")
}

// expected from: the story rework's spec, C3.1, C5.1, D3.1 and edges E1 to E4, E9, E12.
func TestTiedAndBlocked(t *testing.T) {
	s := story(t) // CHK-1: REQ-1, "sum" and "count"
	must(t, s, plan, row("requirements", f{"text": "a tax", "sources": "SRC-1"}))
	check := func(more f) Draft {
		fields := f{"requirements": []any{"REQ-1", "REQ-2"}, "what": "w", "then": []any{"a", "b"}, "level": "wide", "mode": "auto", "mode_why": "."}
		maps.Copy(fields, more)
		return row("checks", fields)
	}
	for _, c := range []struct {
		row   Draft
		words string // "" passes
	}{
		{check(f{"mode_why": nil}), "level+mode+mode_why"},
		{check(nil), "proves: 0 entries for the 2 of then; write one for each, the ids of REQ-1, REQ-2"},
		{check(f{"proves": []any{"REQ-1"}}), "proves: 1 entries for the 2 of then"},
		{check(f{"proves": []any{"REQ-1, REQ-9", "REQ-2"}}), `"REQ-9" is no requirement of this check`},
		{check(f{"proves": []any{"REQ-1,", "REQ-2"}}), `"" is no requirement of this check`},
		{check(f{"proves": []any{"REQ-1", "REQ-1"}}), "no expected result proves REQ-2"},
		{check(f{"proves": []any{[]any{"REQ-1", "REQ-2"}, "REQ-2"}}), `each entry one text; for each of`},
		{check(f{"requirements": "REQ-1", "proves": []any{"REQ-2", "REQ-1"}}), `"REQ-2" is no requirement`},
		{check(f{"proves": []any{"REQ-1,REQ-2", "REQ-2"}}), ""},
		{row("requirements", f{"text": "x"}), "needs text+sources, or text+assumption"},
		{row("requirements", f{"text": "x", "assumption": "ASM-7"}), "assumption: ASM-7"},
		{result("blocked", f{"run": "RUN-3"}), "blocked_by: blocked needs it"},
		{result("passed", f{"run": "RUN-3", "blocked_by": "CHK-1.2"}), "only blocked takes it"},
		{result("blocked", f{"blocked_by": "CHK-1.2"}), "blocked needs run or evidence"},
		{result("blocked", f{"run": "RUN-1", "blocked_by": "CHK-1.2"}), "output is empty"},
		{result("blocked", f{"run": "RUN-2", "blocked_by": "CHK-1.2"}), ""},
	} {
		_, err := Add(s, "r-1", plan, []Draft{c.row})
		if c.row.Section == "results" {
			_, err = Add(s, "r-1", tester, []Draft{c.row})
		}
		if c.words == "" && err != nil {
			t.Fatal(c.row.Fields, err)
		} else if c.words != "" {
			refused(t, err, c.words)
		}
	}
	// A revise that lengthens then alone is asked for proves; a requirement replaced since passes; proves alone frees nothing.
	revise := func(id string, fields f) error {
		_, err := Revise(s, "r-1", plan, []Change{{ID: id, Fields: fields}})
		return err
	}
	refused(t, revise("CHK-2", f{"then": []any{"a", "b", "c"}}), "proves: 2 entries for the 3 of then")
	refused(t, revise("CHK-2", f{"then": []any{"b", "a"}}), "proves: then changed")
	refused(t, revise("CHK-2", f{"mode": "manual"}), "mode_why: mode changed")
	refused(t, revise("CHK-2", f{"mode": "manual", "not_checked": "."}), "mode_why: mode changed")
	for _, err := range []error{revise("REQ-1", f{"text": "a sum"}), revise("CHK-2", f{"level": "narrow", "mode": "auto"})} {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(t, s, tester, result("passed", f{"run": "RUN-3", "expected": "CHK-3.1"}))
	if err := revise("CHK-3", f{"proves": []any{"REQ-3", "REQ-2"}, "mode": "manual", "mode_why": "."}); err != nil {
		t.Fatal(err)
	}
	must(t, s, plan, row("checks", f{"requirements": "REQ-1", "not_checked": ".", "mode": "manual"}))
	if got := loaded(t, s).Outcomes()["CHK-4.1"]; len(got) != 1 {
		t.Fatal(got)
	}
}

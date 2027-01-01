// card: L-698CWD

package record

import (
	"cmp"
	"fmt"
	"math/rand"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// expected from: part B section 6 (the trace line, `-` where nothing stands) and section 4 (a settled fail stays named).
func TestTrace(t *testing.T) {
	s := story(t)
	traced := func(want ...string) {
		t.Helper()
		if got := strings.Join(loaded(t, s).Trace(), "\n"); got != strings.Join(want, "\n") {
			t.Fatalf("got\n%s\nwant\n%s", got, strings.Join(want, "\n"))
		}
	}
	traced("REQ-1 CHK-1.1 auto - - - - -", "REQ-1 CHK-1.2 auto - - - - -")
	must(t, s, tester,
		result("passed", f{"run": "RUN-3"}), result("failed", f{"run": "RUN-3"}), result("failed", f{"run": "RUN-3", "why": "again"}),
		row("links", f{"expected": "CHK-1.2", "test": "TST-1", "assert": "x == 2"}),
		row("bugs", f{"title": "t", "file": "full.log", "rests_on": "REQ-1", "severity": "low", "proof": "RUN-3"}),
		row("reds", f{"expected": "CHK-1.1", "cause": "product", "bugs": "BUG-1"}))
	traced("REQ-1 CHK-1.1 auto failed RES-2,RES-3 - - BUG-1", "REQ-1 CHK-1.2 auto - - LNK-1 TST-1 -")
	stale := func(id string) {
		t.Helper()
		if _, _, err := Stale(s, "r-1", plan, []string{id}, "dropped"); err != nil {
			t.Fatal(err)
		}
	}
	// Each writer is told of his own rows that name an ended one.
	stale("REQ-1")
	if d := loaded(t, s); fmt.Sprint(d.Dangling(plan)) != "[CHK-1 names REQ-1]" || len(d.Dangling(second)) != 0 {
		t.Fatal(d.Dangling(plan), d.Dangling(second))
	}
	stale("CHK-1") // no line of its own any more; its fails keep its name
	traced("was failed: CHK-1.1 RES-2", "was failed: CHK-1.1 RES-3")
}

// expected from: the other vendor's reading of the story (28.12.2026): a check stands on a requirement's old words until it is held
// against the new ones; a change that leaves the words as they were asks for nothing.
func TestOutdated(t *testing.T) {
	s := story(t)
	says := func(want string) {
		t.Helper()
		if got := fmt.Sprint(loaded(t, s).Outdated()); got != want {
			t.Fatalf("got %s want %s", got, want)
		}
	}
	revise := func(id string, fields f) {
		t.Helper()
		if _, err := Revise(s, "r-1", plan, []Change{{ID: id, Fields: fields}}); err != nil {
			t.Fatal(err)
		}
	}
	says("[]")
	revise("REQ-1", f{"sources": "SRC-1"})
	says("[]")
	revise("REQ-2", f{"text": "other words"})
	says("[CHK-1 names REQ-1, which REQ-3 says in other words]")
	revise("CHK-1", f{"requirements": []any{"REQ-3"}})
	says("[]")
}

// expected from: part B section 4 (several results: its rules and its case table) and section 11, N3. Over random sequences of
// the doors the trace is, whole, what an own count of the rows says.
func TestNoPassHidesAFail(t *testing.T) {
	random := rand.New(rand.NewSource(20261227))
	for range 12 {
		s, check := story(t), 1
		stands := map[string]string{"CHK-1.1": "CHK-1.1", "CHK-1.2": "CHK-1.2"} // each name ever given -> its name now, "" when freed
		for range 14 {
			place := func(k int) string { return fmt.Sprintf("CHK-%d.%d", check, k) }
			fields := f{"result": []string{"passed", "passed", "failed", "unknown", "not run"}[random.Intn(5)], "run": "RUN-3", "why": "."}
			if random.Intn(4) > 0 { // else a correction keeps the names its row has, freed ones too
				fields["expected"] = [][]any{{place(1)}, {place(2)}, {place(1), place(2)}}[random.Intn(3)]
			}
			id := fmt.Sprintf("RES-%d", 1+random.Intn(8)) // one that is ended, replaced or not there is refused, and changes nothing
			var err error
			switch door := random.Intn(10); {
			case door < 2:
				freed, old := random.Intn(4)%3, []string{place(1), place(2)} // none, the first, both
				text := []any{fmt.Sprint(random.Int()), "count"}
				_, err = Revise(s, "r-1", plan, []Change{{ID: fmt.Sprintf("CHK-%d", check), Fields: []f{{"level": "any"}, {"then": text}, {"what": text[0]}}[freed]}})
				check++
				for name, now := range stands {
					if k := slices.Index(old, now); k >= freed {
						stands[name] = place(k + 1)
					} else {
						stands[name] = ""
					}
				}
				stands[place(1)], stands[place(2)] = place(1), place(2)
			case door < 4:
				_, _, err = Stale(s, "r-1", tester, []string{id}, "why")
			case door < 7 || fields["expected"] == nil:
				_, err = Revise(s, "r-1", tester, []Change{{ID: id, Fields: fields}})
			default:
				must(t, s, tester, row("results", fields))
			}
			if err != nil {
				continue
			}
			d := loaded(t, s)
			words, want := map[string][]string{}, []string{}
			for _, row := range d.Rows {
				for _, name := range row.List("expected") {
					if d.live(row) {
						words[stands[name]] = append(words[stands[name]], row.Text("result"))
					}
				}
			}
			for k := 1; k <= 2; k++ {
				said := words[place(k)]
				word := append(slices.DeleteFunc(slices.Clone(said), func(w string) bool { return w == "passed" }), append(said, "-")[0])[0]
				if slices.Contains(said, "failed") {
					word = "failed"
				}
				want = append(want, "REQ-1 "+place(k)+" auto "+word)
			}
			for _, row := range d.Rows {
				for _, name := range row.List("expected") {
					if now := stands[name]; row.Text("result") == "failed" && (now == "" || !slices.Contains(words[now], "failed")) {
						want = append(want, "was failed: "+cmp.Or(now, name)+" "+row.ID)
					}
				}
			}
			if got := d.Trace(); !slices.EqualFunc(got, want, strings.HasPrefix) {
				t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		}
	}
}

// expected from: part B section 6 (SendBacks; Account: one entry a target, in the free account's form).
func TestAccountAndSendBacks(t *testing.T) {
	s := story(t)
	must(t, s, plan, row("targets", f{"name": "cart", "weight": "main"}), row("targets", f{"name": "mail", "weight": "ordinary"}))
	must(t, s, tester,
		row("findings", f{"about": []any{"TGT-1", "TGT-2"}, "looks": 2.0}),
		row("findings", f{"about": "TGT-2", "not_looked": "no stand"}))
	must(t, s, second, row("findings", f{"text": "x", "send_back": "redo"}), row("findings", f{"text": "remark"}))
	d := loaded(t, s)
	want := "[map[looks:2 not_looked: target:cart] map[looks:<nil> not_looked:no stand target:mail]]"
	if got := fmt.Sprint(d.Account("story_test", 0)); got != want {
		t.Fatal(got)
	}
	if got := d.Account("story_check", 2); len(got) != 0 {
		t.Fatal(got)
	}
	if got := d.SendBacks(); len(got) != 1 || got[0].ID != "FND-3" {
		t.Fatal(got)
	}
}

// expected from: the story rework's spec, C3.1 to C3.3 (a word, the first that fits; the counts; both origins) and edges E5 to E8.
func TestChain(t *testing.T) {
	s := story(t) // REQ-1, CHK-1 of "sum" and "count"
	req := func(text string) Draft { return row("requirements", f{"text": text, "sources": "SRC-1"}) }
	check := func(reqs, then, mode string) Draft {
		return row("checks", f{"requirements": strings.Fields(reqs), "what": "w", "then": then, "level": "wide", "mode": mode, "mode_why": "."})
	}
	on := func(expected, word string, more f) Draft {
		more["expected"] = expected
		return result(word, more)
	}
	must(t, s, plan, row("assumptions", f{"text": "one at a time", "why": "."}),
		row("requirements", f{"text": "both", "sources": "SRC-1", "assumption": "ASM-1"}), // REQ-2
		req("skipped"), req("stopped"), req("stand"), req("partly"), row("requirements", f{"text": "assumed", "assumption": "ASM-1"}))
	if _, err := Revise(s, "r-1", plan, []Change{{ID: "CHK-1", Fields: f{"requirements": []any{"REQ-1", "REQ-2"},
		"then": []any{"sum", "count", "kept"}, "proves": []any{"REQ-1", "REQ-2", "REQ-1, REQ-2"}}}}); err != nil {
		t.Fatal(err)
	}
	must(t, s, plan, row("checks", f{"requirements": "REQ-3", "not_checked": "no way in"}), check("REQ-4", "behind", "auto"),
		check("REQ-5", "up", "auto"), check("REQ-6", "one", "auto"), row("checks", f{"requirements": "REQ-6", "not_checked": "no mail"}),
		check("REQ-7", "seen", "person"), row("checks", f{"requirements": []any{"REQ-1", "REQ-4"}, "not_checked": "no time"}))
	must(t, s, tester,
		on("CHK-2.1", "failed", f{"run": "RUN-3"}), on("CHK-2.2", "passed", f{"run": "RUN-3"}), on("CHK-2.3", "passed", f{"run": "RUN-3"}),
		on("CHK-4.1", "not run", f{"why": "no stand yet"}), on("CHK-4.1", "blocked", f{"run": "RUN-3", "blocked_by": "CHK-2.1"}), on("CHK-5.1", "failed", f{"run": "RUN-3"}),
		on("CHK-6.1", "passed", f{"run": "RUN-3"}), on("CHK-8.1", "not run", f{"why": "no phone"}),
		row("bugs", f{"title": "total is wrong", "file": "full.log", "rests_on": "REQ-1", "severity": "low", "proof": "RUN-3"}),
		row("reds", f{"expected": "CHK-2.1", "cause": "product", "bugs": "BUG-1"}),
		row("reds", f{"expected": "CHK-5.1", "cause": "environment", "why": "disk full"}),
		row("cases", f{"checks": "CHK-2", "path": "full.log", "name": "3"}), row("cases", f{"checks": "CHK-4", "why": "no steps"}),
		row("links", f{"expected": "CHK-2.1", "test": "TST-1", "assert": "x == 2"}), row("links", f{"expected": "CHK-4.1", "why": "no hook"}))
	want := `7 requirements: 1 hold (1 of them on an assumption), 1 broken, 1 blocked, 3 not proven, 1 not checked; 2 are assumptions
- no case: no steps
- a total | from: T-1 | broken, 1 of 2 expected results hold
  - sum | failed, total is wrong | case: full.log, 3 | evidence: t, x == 2; full.log
  - kept | passed | case: full.log, 3 | evidence: full.log
  - not checked: no time
- both | from: T-1; assumption: one at a time | holds, 2 of 2 expected results hold
  - count | passed | case: full.log, 3 | evidence: full.log
  - kept | passed | case: full.log, 3 | evidence: full.log
- skipped | from: T-1 | not checked, 0 of 0 expected results hold: no way in
- stopped | from: T-1 | blocked, 0 of 1 expected results hold
  - behind | blocked, total is wrong | case: none | evidence: no hook; full.log
  - not checked: no time
- stand | from: T-1 | not proven, 0 of 1 expected results hold: red of cause environment: disk full
  - up | failed, red of cause environment: disk full | case: - | evidence: full.log
- partly | from: T-1 | not proven, 1 of 1 expected results hold: no mail
  - one | passed | case: - | evidence: full.log
- assumed | assumption: one at a time | not proven, 0 of 1 expected results hold: no phone
  - seen | not run, no phone | case: - | evidence: none`
	d := loaded(t, s)
	if got := strings.Join(d.Chain(), "\n"); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if got := d.Trace()[0]; !strings.HasPrefix(got, "REQ-1 CHK-2.1 ") {
		t.Fatal(got)
	}
	// A record written before proves: every result of a check proves all of its requirements. A failed one with no red
	// and one with no result are not proven, and an ended bug breaks nothing.
	for _, row := range d.Rows {
		delete(row.Fields, "proves")
	}
	if got := d.Trace()[0]; !strings.HasPrefix(got, "REQ-1,REQ-2 CHK-2.1 ") {
		t.Fatal(got)
	}
	if got := d.Chain()[2]; got != "- a total | from: T-1 | broken, 2 of 3 expected results hold" {
		t.Fatal(got)
	}
	if _, _, err := Stale(s, "r-1", tester, []string{"BUG-1", "RED-2", "RES-8"}, "gone"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Stale(s, "r-1", tester, []string{"RED-1"}, "gone"); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(loaded(t, s).Chain(), "\n")
	for _, line := range []string{"0 broken", "| not proven, 1 of 2 expected results hold: failed with no cause recorded",
		"  - behind | blocked, failed with no cause recorded | ",
		"- assumed | assumption: one at a time | not proven, 0 of 1 expected results hold: no result"} {
		if !strings.Contains(got, line) {
			t.Fatalf("no %q in\n%s", line, got)
		}
	}
	s = story(t) // a record that says it has no requirement: zero counts and the reason
	if _, _, err := Stale(s, "r-1", plan, []string{"REQ-1"}, "gone"); err != nil {
		t.Fatal(err)
	}
	must(t, s, plan, Draft{Section: "requirements", None: "no source"}, row("checks", f{"requirements": "REQ-2", "not_checked": "no stand"}))
	none := "0 requirements: 0 hold (0 of them on an assumption), 0 broken, 0 blocked, 0 not proven, 0 not checked; 0 are assumptions\n- none: no source" +
		"\n- of no requirement above, not counted:\n  - sum | no result | case: - | evidence: none\n  - count | no result | case: - | evidence: none\n  - not checked: no stand"
	if got := strings.Join(loaded(t, s).Chain(), "\n"); got != none {
		t.Fatal(got)
	}
	// What shows a result: a run's test, else its files, three at most; a fail by hand keeps its pictures beside a linked
	// test; evidence of another run leaves the result's own run to be shown.
	for _, c := range []struct {
		word string
		more f
		link bool
		want string
	}{
		{"passed", f{"run": "RUN-3"}, true, "t, x == 2; full.log"}, // the run may have been another thing than the linked test
		{"failed", f{"evidence": "EVD-1"}, true, "by hand; cut.log, full.log"},
		{"passed", f{"evidence": "EVD-1"}, false, "by hand; cut.log, full.log"},
		{"passed", f{"run": "RUN-3", "evidence": "EVD-2"}, false, "by hand; cut.log, full.log"},
		{"passed", f{"evidence": "EVD-3"}, false, "by hand; a.log, b.log, c.log, and 1 more"},
	} {
		s = story(t)
		for _, name := range []string{"a.log", "b.log", "c.log", "d.log"} {
			put(t, filepath.Join(s.Project, name), name)
		}
		must(t, s, plan, check("REQ-1", "look", "manual"))
		must(t, s, tester, row("evidence", f{"files": []any{"cut.log", "full.log"}, "shows": "x", "stand": "s", "build": "b"}),
			row("evidence", f{"files": "cut.log", "shows": "x", "stand": "s", "build": "b", "run": "RUN-1"}),
			row("evidence", f{"files": []any{"a.log", "b.log", "c.log", "d.log"}, "shows": "x", "stand": "s", "build": "b"}),
			on("CHK-2.1", c.word, c.more))
		if c.link {
			must(t, s, tester, row("links", f{"expected": "CHK-2.1", "test": "TST-1", "assert": "x == 2"}))
		}
		if got = strings.Join(loaded(t, s).Chain(), "\n"); !strings.HasSuffix(got, "| evidence: "+c.want) {
			t.Fatal(got)
		}
	}
}

// expected from: the spec of the story's four places (31.12.2026), 1a and E1 to E3: a reason why there is no case is said
// once, and a line carries the number of its own reason.
func TestChainNoCase(t *testing.T) {
	why := func(check, text string) Draft { return row("cases", f{"checks": check, "why": text}) }
	file := row("cases", f{"checks": "CHK-1", "path": "full.log", "name": "3", "why": "no steps"})
	for _, c := range []struct {
		cases             []Draft
		head, first, kept string
	}{
		{[]Draft{file}, "", "full.log, 3", "-"},
		{[]Draft{why("CHK-3", "prints no line"), why("CHK-2", "a form\n  keeps\n\nnone"), why("CHK-1", "no steps"), why("CHK-2", "no  steps"), file},
			"- no case, reason 1: a form keeps none\n- no case, reason 2: no steps\n", "none, reason 2; full.log, 3", "none, reason 1; none, reason 2"},
	} {
		s := story(t)
		must(t, s, plan, row("checks", f{"requirements": "REQ-1", "what": "w", "then": "kept", "level": "wide", "mode": "manual", "mode_why": "."}),
			row("checks", f{"requirements": "REQ-1", "not_checked": "no way in"}))
		must(t, s, tester, c.cases...)
		want := "1 requirements: 0 hold (0 of them on an assumption), 0 broken, 0 blocked, 1 not proven, 0 not checked; 0 are assumptions\n" + c.head +
			"- a total | from: T-1 | not proven, 0 of 3 expected results hold: no result; no way in"
		for _, line := range [][2]string{{"sum", c.first}, {"count", c.first}, {"kept", c.kept}} {
			want += "\n  - " + line[0] + " | no result | case: " + line[1] + " | evidence: none"
		}
		if got := strings.Join(loaded(t, s).Chain(), "\n"); got != want {
			t.Fatalf("got\n%s\nwant\n%s", got, want)
		}
	}
}

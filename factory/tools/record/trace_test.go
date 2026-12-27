// card: L-698CWD

package record

import (
	"fmt"
	"strings"
	"testing"
)

// expected from: part B section 4 (the last result counts, a corrected one in its old place; an ended last one leaves the
// result open) and section 6 (the trace line, `-` where nothing stands).
func TestTrace(t *testing.T) {
	s := story(t)
	traced := func(want ...string) {
		t.Helper()
		if got := strings.Join(loaded(t, s).Trace(), "\n"); got != strings.Join(want, "\n") {
			t.Fatalf("got\n%s", got)
		}
	}
	traced("REQ-1 CHK-1.1 auto - - - - -", "REQ-1 CHK-1.2 auto - - - - -")
	must(t, s, tester,
		result("passed", f{"run": "RUN-3"}), result("failed", f{"run": "RUN-3"}),
		row("links", f{"expected": "CHK-1.2", "test": "TST-1", "assert": "a:1"}),
		row("bugs", f{"title": "t", "file": "full.log", "rests_on": "REQ-1", "severity": "low", "proof": "RUN-3"}),
		row("reds", f{"expected": "CHK-1.1", "cause": "product", "bugs": "BUG-1"}))
	traced("REQ-1 CHK-1.1 auto failed RES-2 - - BUG-1", "REQ-1 CHK-1.2 auto - - LNK-1 TST-1 -")
	for _, c := range []struct{ id, word, counts string }{
		{"RES-1", "passed", "failed RES-2"}, // an older pass put right
		{"RES-2", "passed", "passed RES-4"}, // the last one itself, both ways
		{"RES-4", "failed", "failed RES-5"},
	} {
		if _, err := Revise(s, "r-1", tester, []Change{{ID: c.id, Fields: f{"result": c.word}}}); err != nil {
			t.Fatal(err)
		}
		traced("REQ-1 CHK-1.1 auto "+c.counts+" - - BUG-1", "REQ-1 CHK-1.2 auto - - LNK-1 TST-1 -")
	}
	if _, _, err := Stale(s, "r-1", tester, []string{"RES-5"}, "wrong stand"); err != nil {
		t.Fatal(err)
	}
	traced("REQ-1 CHK-1.1 auto - - - - BUG-1", "REQ-1 CHK-1.2 auto - - LNK-1 TST-1 -")
	// A correction that names fewer results opens the rest; the pass before it stays behind.
	must(t, s, tester, result("passed", f{"run": "RUN-3"}), result("failed", f{"run": "RUN-3", "expected": []any{"CHK-1.1", "CHK-1.2"}}))
	if _, err := Revise(s, "r-1", tester, []Change{{ID: "RES-7", Fields: f{"expected": "CHK-1.2"}}}); err != nil {
		t.Fatal(err)
	}
	traced("REQ-1 CHK-1.1 auto - - - - BUG-1", "REQ-1 CHK-1.2 auto failed RES-8 LNK-1 TST-1 -")
	// A reworded check frees its results; its replacement's places are new ones.
	if _, err := Revise(s, "r-1", plan, []Change{{ID: "CHK-1", Fields: f{"what": "add three"}}}); err != nil {
		t.Fatal(err)
	}
	traced("REQ-1 CHK-2.1 auto - - - - -", "REQ-1 CHK-2.2 auto - - - - -")
	// Each writer is told of his own rows that name an ended one.
	if _, _, err := Stale(s, "r-1", plan, []string{"REQ-1"}, "dropped"); err != nil {
		t.Fatal(err)
	}
	if d := loaded(t, s); fmt.Sprint(d.Dangling(plan)) != "[CHK-2 names REQ-1]" || len(d.Dangling(second)) != 0 {
		t.Fatal(d.Dangling(plan), d.Dangling(second))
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

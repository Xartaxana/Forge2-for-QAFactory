// card: L-698CWD

package record

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

// expected from: part B section 4 (its case table: no order decides, a settled fail stays named) and section 6 (the trace
// line, `-` where nothing stands).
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
	step := func(_ any, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	revise := func(id string, fields f) ([]Moved, error) {
		return Revise(s, "r-1", tester, []Change{{ID: id, Fields: fields}})
	}
	// One failure of several is put right: a new pass for the one, the row revised to name the rest.
	must(t, s, tester, result("failed", f{"run": "RUN-3", "expected": []any{"CHK-1.1", "CHK-1.2"}}), result("passed", f{"run": "RUN-3"}))
	step(revise("RES-3", f{"expected": "CHK-1.2"}))
	step(revise("RES-2", f{"result": "passed"}))
	traced("REQ-1 CHK-1.1 auto passed RES-1,RES-4,RES-6 - - BUG-1", "REQ-1 CHK-1.2 auto failed RES-5 LNK-1 TST-1 -",
		"was failed: CHK-1.1 RES-2", "was failed: CHK-1.1 RES-3")
	// A pass beside a `not run` leaves it open; the only row ended leaves nothing.
	must(t, s, tester, result("not run", f{"why": "no stand"}))
	if _, _, err := Stale(s, "r-1", tester, []string{"RES-5"}, "wrong stand"); err != nil {
		t.Fatal(err)
	}
	traced("REQ-1 CHK-1.1 auto not run RES-7 - - BUG-1", "REQ-1 CHK-1.2 auto - - LNK-1 TST-1 -",
		"was failed: CHK-1.1 RES-2", "was failed: CHK-1.1 RES-3", "was failed: CHK-1.2 RES-3", "was failed: CHK-1.2 RES-5")
	// A reworded check frees its results; its replacement's places are new ones, and the fails keep the old name.
	step(Revise(s, "r-1", plan, []Change{{ID: "CHK-1", Fields: f{"what": "add three"}}}))
	traced("REQ-1 CHK-2.1 auto - - - - -", "REQ-1 CHK-2.2 auto - - - - -",
		"was failed: CHK-1.1 RES-2", "was failed: CHK-1.1 RES-3", "was failed: CHK-1.2 RES-3", "was failed: CHK-1.2 RES-5")
	// Each writer is told of his own rows that name an ended one.
	if _, _, err := Stale(s, "r-1", plan, []string{"REQ-1"}, "dropped"); err != nil {
		t.Fatal(err)
	}
	if d := loaded(t, s); fmt.Sprint(d.Dangling(plan)) != "[CHK-2 names REQ-1]" || len(d.Dangling(second)) != 0 {
		t.Fatal(d.Dangling(plan), d.Dangling(second))
	}
}

// expected from: part B section 11, N3: over random sequences of the doors, never passed beside a standing fail, always passed
// when every standing row says so, and every failed row is in a result failed now or in a `was failed` line.
func TestNoPassHidesAFail(t *testing.T) {
	random, mixed := rand.New(rand.NewSource(20261227)), 0
	for range 12 {
		s, check := story(t), 1
		for range 14 {
			place := func(k int) string { return fmt.Sprintf("CHK-%d.%d", check, k) }
			expected := [][]any{{place(1)}, {place(2)}, {place(1), place(2)}}[random.Intn(3)]
			fields := f{"expected": expected, "run": "RUN-3", "why": "."}
			word := []string{"passed", "passed", "failed", "unknown"}[random.Intn(4)]
			id := fmt.Sprintf("RES-%d", 1+random.Intn(8)) // one that is ended, replaced or not there is refused, and changes nothing
			switch random.Intn(9) {
			case 0:
				if _, err := Revise(s, "r-1", plan, []Change{{ID: fmt.Sprintf("CHK-%d", check), Fields: f{"what": fmt.Sprint(random.Int())}}}); err != nil {
					t.Fatal(err)
				}
				check++
			case 1, 2:
				_, _, _ = Stale(s, "r-1", tester, []string{id}, "why")
			case 3, 4, 5:
				fields["result"] = word
				_, _ = Revise(s, "r-1", tester, []Change{{ID: id, Fields: fields}})
			default:
				must(t, s, tester, result(word, fields))
			}
			d := loaded(t, s)
			trace, replaced := strings.Join(d.Trace(), "\n")+"\n", map[string]bool{}
			for _, row := range d.Rows {
				replaced[row.Replaces] = true
			}
			for k := 1; k <= check*2; k++ {
				name, words := fmt.Sprintf("CHK-%d.%d", (k+1)/2, 2-k%2), map[string]bool{}
				var fails []string
				for _, row := range d.Rows {
					if row.section == "results" && slices.Contains(row.List("expected"), name) {
						if row.Ended == "" && !replaced[row.ID] && k > check*2-2 {
							words[row.Text("result")] = true
						}
						if row.Text("result") == "failed" {
							fails = append(fails, row.ID)
						}
					}
				}
				if len(words) > 1 && words["failed"] {
					mixed++
				}
				failed, passed := strings.Contains(trace, " "+name+" auto failed "), strings.Contains(trace, " "+name+" auto passed ")
				if failed != words["failed"] || passed != (len(words) == 1 && words["passed"]) {
					t.Fatalf("%s: standing %v, trace\n%s", name, words, trace)
				}
				for _, id := range fails {
					if failed == strings.Contains(trace, "was failed: "+name+" "+id+"\n") {
						t.Fatalf("%s: %s, trace\n%s", name, id, trace)
					}
				}
			}
		}
	}
	if mixed < 20 {
		t.Fatalf("only %d fails stood beside another word: the sequences prove little", mixed)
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

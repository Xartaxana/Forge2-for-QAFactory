// card: L-698CWD

package record

import (
	"cmp"
	"fmt"
	"math/rand"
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

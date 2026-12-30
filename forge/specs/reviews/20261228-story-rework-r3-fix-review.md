# Re-review: the fixes of node R3 (t-11436CWD, 28.12.2026)

fix diff `2270ce27a..500a02b8d`: fit_with_fixes -- F1 to F5 are in and work; `--chain` drops one more reason (my first patch missed it too), and three small ones
blocking: 0; four fixes for this round, all before merge; G1 to G3 are in the patch below

## Findings

**G1. `--chain` still drops a `not_checked` reason.** `trace.go:322`, `:333` (`word`), `:259` (`Chain`). A requirement with a failed result (with a bug) and a `not_checked` row "NOMAIL" prints:

```text
- a total | from: T-1 | broken, 0 of 2 expected results hold
  - sum | not run, w | case: - | -
  - count | failed, BUGT | case: - | -
```

"NOMAIL" is nowhere; the same under `blocked`, and in the block of no requirement above. T5.4 has the report give each `not_checked` its reason. Class of F3(b) and F4. Fix: a line `  - not checked: <why>` there; `not proven` and `not checked` keep it in the head (C3.3).

**G2. The gate's sentence claims too much.** `story_gate.go:178`: "a row added beside it changes nothing" (my patch's words). Run: a failed row beside it makes the result `failed`; a second blocked row with a failing blocker gives `Behind` = CHK-2.1; both lift the ask. Fix: "a pass added beside it", as in `story_test`.

**G3. Two leftovers.** The comment of `onRun` (`fields.go:312`) omits blocked, as the first verdict said. No test holds F3(a): a mutant that drops the cause of a blocker with no bug survives. Fix: the comment, a line in `TestChain`.

**G4.** The commit has no `docs:` line. Fix: this round's commit carries `docs: none -- docs/story.md gets its sentences in node R1`. Those sentences, read in R1's tree, stay true.

## Edges

- **K1: holds.**
  - F1: fixed, a reorder alone is refused
  - F2: fixed, all 25 ordered pairs of words run: failed, blocked, the first other, the pass
  - F3: fixed as its line says; the rest is G1
  - F4: fixed for expected results; the rest is G1
  - F5: fixed, `Line` calls `flat`
- **K2: holds.** Run on three checks (two requirements; one with `proves`; one without):
  - `then` alone, same length: refused, refused, passes; longer or shorter: the same, by the count
  - `then` with `proves`, two requirements: passes; `proves` null: refused, passes, passes
  - `proves` alone, two requirements: passes; `level` alone: all pass
  - `then` taken out, later put back alone: refused; add: passes
- **K3: holds but for G1, G2.** `once` merges only equal texts. `reasons` gives no empty text: the proof rule asks `why`. Readers of `Outcomes`: `settled` and `askReds` see the same failed ones; `Trace`, `Chain`, `askResults` and `Behind` now see a blocked one behind an earlier `not run`, as F2 wants.

## Standing questions

- spec fit (Q1), silent points (Q2): fit but for G1; seams (Q3): additive; completeness (Q4): G1
- tests (Q5): fit but for G3
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `Outcomes()`, `Behind(`, `ByExpected(`
- CODE QUALITY (Q7): none found; line ends (Q8): LF; ratchets (Q9): none raised
- architecture (Q10): `VARIETY`: no block on an unknown value; judgment (Q11): fit; one road (Q12): fit
- `project differs:`, `free agent:`, harness: unchanged; otherwise: the case dropped is G1
- class completeness: surface "a reason the record holds and the print drops", walked under each word and in the last block

## Probe

`mutate_once.py --root`, clean clone, control green:
- `then` case made false: `outcome: killed`
- blocked over not run dropped: `outcome: killed`
- causes only for the result itself: `outcome: survived` (G3)

replacement texts: G1 to G3 re-read and run; not re-read: none. Traced: G1's cases, `not_checked` beside a pass and alone, a plain pass. With the patch: `tools/record`, BlockedGate, StoryAsks ok; staticcheck, cyclomatic, cognitive, dead 0 findings; the new rows are red on the old code. `tools/rows`, `cmd/factory` ran ok on an earlier form of the patch.

## Trail

Read: the fix diff, `trace.go`, `fields.go`, `edit.go`, `story_gate.go`, the first verdict, the spec's C and T5.4. Runs in the scratchpad, `t-11436CWD-1`; the worktree is clean. Not run: `tools/free` whole. No CI run attached.

## The patch

```diff
diff --git a/factory/tools/free/story_gate.go b/factory/tools/free/story_gate.go
index 9ea2a6c75..cd721f23b 100644
--- a/factory/tools/free/story_gate.go
+++ b/factory/tools/free/story_gate.go
@@ -176,5 +176,5 @@ func askResults(in askIn) []string {
 	})
 	return append(line("", ids, " have no result: name them in a results row, or as not run with why"), line("", stuck,
-		" is blocked by a result that does not fail: run it again, or say what stops it; correct its results row with factory record revise, for a row added beside it changes nothing")...)
+		" is blocked by a result that does not fail: run it again, or say what stops it; correct its results row with factory record revise, for a pass added beside it changes nothing")...)
 }
 
diff --git a/factory/tools/record/fields.go b/factory/tools/record/fields.go
index 94c849942..2b720aa9b 100644
--- a/factory/tools/record/fields.go
+++ b/factory/tools/record/fields.go
@@ -310,5 +310,5 @@ func (d Story) proof(row Item) error {
 }
 
-// onRun judges a passed or failed result that names a run.
+// onRun judges a passed, failed or blocked result that names a run.
 func (d Story) onRun(word, id string, shown []Item) error {
 	run, _ := d.Current(id)
diff --git a/factory/tools/record/trace.go b/factory/tools/record/trace.go
index 31bff617d..c8e9116ab 100644
--- a/factory/tools/record/trace.go
+++ b/factory/tools/record/trace.go
@@ -257,11 +257,17 @@ func (d Story) Chain() []string {
 		}
 	}
-	var rest []string // proves none of the requirements above: they were ended, or a none row stood in their place
+	above := func(refs []string) bool {
+		return slices.ContainsFunc(d.Live("requirements"), func(req Item) bool { return req.None == "" && d.names(refs, req.ID) })
+	}
+	var rest []string // of none of the requirements above: they were ended, or a none row stood in their place
 	for _, e := range d.Expected() {
 		check, _ := d.row(e.Check)
-		if !slices.ContainsFunc(d.Live("requirements"), func(req Item) bool { return req.None == "" && d.names(proven(check, e.K), req.ID) }) {
+		if !above(proven(check, e.K)) {
 			rest = append(rest, "  - "+flat(c.expected(e, check)))
 		}
 	}
+	for _, why := range d.unchecked(func(refs []string) bool { return !above(refs) }) {
+		rest = append(rest, "  - not checked: "+flat(why))
+	}
 	if len(rest) > 0 {
 		body = append(append(body, "- of no requirement above, not counted:"), rest...)
@@ -272,4 +278,14 @@ func (d Story) Chain() []string {
 }
 
+// unchecked is why something was not checked, each once, of the checks whose requirements are asked for.
+func (d Story) unchecked(asked func(requirements []string) bool) (out []string) {
+	for _, check := range d.Live("checks") {
+		if why := check.Text("not_checked"); why != "" && asked(check.List("requirements")) {
+			out = append(out, why)
+		}
+	}
+	return once(out)
+}
+
 // requirement is the word of one requirement and its lines.
 func (c chain) requirement(req Item) (string, []string) {
@@ -294,10 +310,5 @@ func (c chain) requirement(req Item) (string, []string) {
 		from = append(from, "assumption: "+strings.Join(text, ", "))
 	}
-	var unchecked []string
-	for _, check := range c.d.Live("checks") {
-		if why := check.Text("not_checked"); why != "" && c.d.names(check.List("requirements"), req.ID) {
-			unchecked = append(unchecked, why)
-		}
-	}
+	unchecked := c.d.unchecked(func(refs []string) bool { return c.d.names(refs, req.ID) })
 	word, why := c.word(mine, unchecked)
 	head := fmt.Sprintf("%s | %s | %s, %d of %d expected results hold", req.Text("text"), cmp.Or(strings.Join(from, "; "), "-"),
@@ -306,4 +317,9 @@ func (c chain) requirement(req Item) (string, []string) {
 		head += ": " + strings.Join(once(why), "; ")
 	}
+	if word == "broken" || word == "blocked" { // their head gives no reason, so what was not checked gets lines
+		for _, text := range unchecked {
+			under = append(under, "  - not checked: "+flat(text))
+		}
+	}
 	return word, append([]string{"- " + flat(head)}, under...)
 }
diff --git a/factory/tools/record/trace_test.go b/factory/tools/record/trace_test.go
index c93592e90..3b67c44e4 100644
--- a/factory/tools/record/trace_test.go
+++ b/factory/tools/record/trace_test.go
@@ -154,5 +154,5 @@ func TestChain(t *testing.T) {
 	must(t, s, plan, row("checks", f{"requirements": "REQ-3", "not_checked": "no way in"}), check("REQ-4", "behind", "auto"),
 		check("REQ-5", "up", "auto"), check("REQ-6", "one", "auto"), row("checks", f{"requirements": "REQ-6", "not_checked": "no mail"}),
-		check("REQ-7", "seen", "person"))
+		check("REQ-7", "seen", "person"), row("checks", f{"requirements": []any{"REQ-1", "REQ-4"}, "not_checked": "no time"}))
 	must(t, s, tester,
 		on("CHK-2.1", "failed", f{"run": "RUN-3"}), on("CHK-2.2", "passed", f{"run": "RUN-3"}), on("CHK-2.3", "passed", f{"run": "RUN-3"}),
@@ -168,4 +168,5 @@ func TestChain(t *testing.T) {
   - sum | failed, total is wrong | case: full.log, 3 | t, x == 2
   - kept | passed | case: full.log, 3 | -
+  - not checked: no time
 - both | from: T-1; assumption: one at a time | holds, 2 of 2 expected results hold
   - count | passed | case: full.log, 3 | -
@@ -174,4 +175,5 @@ func TestChain(t *testing.T) {
 - stopped | from: T-1 | blocked, 0 of 1 expected results hold
   - behind | blocked, total is wrong | case: no steps | no hook
+  - not checked: no time
 - stand | from: T-1 | not proven, 0 of 1 expected results hold: red of cause environment: disk full
   - up | failed, red of cause environment: disk full | case: - | -
@@ -206,4 +208,5 @@ func TestChain(t *testing.T) {
 	got := strings.Join(loaded(t, s).Chain(), "\n")
 	for _, line := range []string{"0 broken", "| not proven, 1 of 2 expected results hold: failed with no cause recorded",
+		"  - behind | blocked, failed with no cause recorded | ",
 		"- assumed | assumption: one at a time | not proven, 0 of 1 expected results hold: no result"} {
 		if !strings.Contains(got, line) {
@@ -215,7 +218,7 @@ func TestChain(t *testing.T) {
 		t.Fatal(err)
 	}
-	must(t, s, plan, Draft{Section: "requirements", None: "no source"})
+	must(t, s, plan, Draft{Section: "requirements", None: "no source"}, row("checks", f{"requirements": "REQ-2", "not_checked": "no stand"}))
 	none := "0 requirements: 0 hold, 0 broken, 0 blocked, 0 not proven, 0 not checked; 0 are assumptions\n- none: no source" +
-		"\n- of no requirement above, not counted:\n  - sum | no result | case: - | -\n  - count | no result | case: - | -"
+		"\n- of no requirement above, not counted:\n  - sum | no result | case: - | -\n  - count | no result | case: - | -\n  - not checked: no stand"
 	if got := strings.Join(loaded(t, s).Chain(), "\n"); got != none {
 		t.Fatal(got)
```

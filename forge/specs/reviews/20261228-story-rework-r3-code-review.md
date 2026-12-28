# Diff gate: node R3 of the story's rework, the tie, the word, the print (t-11430CWD, 28.12.2026)

node R3, `e00e2ece0..2270ce27a`: fit_with_fixes -- the code does what C3.1 to C3.3, C5.1, C5.2, D3.1, D4.1 and D12.2 say; four places where the spec is silent or wrong let a requirement get a false word or drop something in silence
failure_class: spec (F1 to F4: the builder followed the text; F5 is the builder's)
blocking: 0; five fixes for this round, one tried patch at the end holds them all

## Findings

**F1. A revise of `then` that keeps its length leaves the old `proves`, and a broken requirement prints as `holds`.** `fields.go:60`, `judge`. Not blocking (it takes a slip of the writer, and the critic's question 4 reads the tie later), but it is the worst direction of error, so first in the round. Run on a copy: CHK with `then` ["total shown", "tax shown"], `proves` ["REQ-1", "REQ-2"]; revise `then` alone to ["tax shown", "total shown"]: accepted. "tax shown" fails with a bug, "total shown" passes:

```text
- a total | from: T-1 | broken, 0 of 1 expected results hold
  - tax shown | failed, B | case: - | -
- a tax | from: T-1 | holds, 1 of 1 expected results hold
  - total shown | passed | case: - | -
```

Dropping the first entry and adding one at the end does the same. The spec is wrong here: C3.1 asks again only when the length changes, while section 1 says a tie is "never guessed", and section 6 knows of "a text moved to another place". Fix: a revise that changes `then` of a check with `proves` writes `proves` in the same call. Price: a pure rewording asks for it too. Code cannot tell a reworded entry from a moved one, so that is the safe side.

**F2. An earlier `not run` hides a later `blocked`.** `trace.go:34`, `Outcomes`. Not blocking. RES-1 `not run`, "no stand yet"; RES-2 `blocked` by a failed one with a bug. Print: "not proven ...: no stand yet", a reason no longer true, and the bug is not named; the same two rows in the other order print "blocked, B". The gate does not ask when the blocker later passes. The comment "No order decides" is untrue for this pair. C5.1's "Outcomes stays" is where the spec is wrong. Fix: failed, then blocked, then the rest. This is the order C3.3 already gives the words; it changes a line the spec says stays, so the Lead rules it. The ask also says "run it again" first, and a tester who does so and adds a pass gets the same ask back; the patch adds "a row added beside it changes nothing".

**F3. `--chain` drops reasons.** `trace.go:355`, `expected`. Not blocking. (a) A result blocked by one whose red has no bug (cause environment, "disk full") prints a bare `blocked`: no bug, no cause. (b) In a requirement called `broken` or `blocked`, a `not run` with why "no phone" and an `unknown` with why "two readings" print bare, for only the head of `not proven` holds reasons. T5.4 has the report give each of these its reason, from a print it copies whole. (c) `slices.Compact` removes only neighbours: "w1; w2; w1; w2". Fix: one function `reasons`, used by the word and by the line.

**F4. Expected results that no printed requirement takes vanish.** `trace.go:244`, `Chain`. Not blocking. A record with a `none` requirement and a check on it that fails with a bug prints "0 requirements ... - none: no source tells", nothing of the bug. When a later step adds a data requirement, the `none` row goes as well, `Dangling` is empty and no gate asks; `--trace` shows the fail, `--chain` never does. The same holds for a requirement ended while its check stands, until the ask `refs` is met. Against "never dropped" (RULES, Every choice has an otherwise). The spec ruled only that a `none` row prints its reason. Fix: a last block, "of no requirement above, not counted:".

**F5. A second copy of one helper.** `trace.go:208`, `flat`, was taken out of `Trace`, but `story.go:164`, `Line`, keeps the same expression. Not blocking. Fix: `Line` calls `flat`. `factory/tools/record/story.go` is outside the node's owns, so the Lead widens them.

## Edges

- **K1: holds but for F1.** Run: 0 entries, too few, a stranger, an empty id after a comma, a list in the list, nothing proves REQ-2, `requirements` alone widened or narrowed, a replaced requirement (passes), an ended one (`refs` names the check; narrowing `requirements` alone is refused and says which ids to write; with `proves` null it passes). Every refusal says what to write. `not_checked` beside `then`: every requirement of the check becomes `not proven`, the safe side. `proves` with no `then`: judging it on the day `then` comes is right (run: refused then, by name); until then nobody reads it.
- **K2: holds but for F1, F2, F4.** Run: failed with a live bug, with an ended bug, with no red, with an environment red; blocked, not run, unknown, no result, `not_checked` alone and beside passes; person and manual. No mix but F1's gives a false `holds`. `broken` comes only from a live bug on an expected result tied to that requirement; an old check of two requirements with no `proves` breaks both, as the spec accepts.
- **K3: holds but for F2.** `askReds` and `settled` ask only for failed; `askLinks` asks a link of a blocked one, as C5 wants. Two choices of the builder stand. One failed blocker of several is enough: the way is closed while any of them fails. A blocked one behind a blocked one prints the bugs of the end of the chain: right. `save.json` has no word `blocked` (`passed | failed | not run`): it counts tests, and a test that falls on the way did fail; T5.5 (R2) words that. No code reads that list by the words of results.
- **A pass beside a blocked one, as a tester meets it.** Bug fixed, second run passes: the gate gives the row back and `revise` with `blocked_by` null lifts it. A way round found while the bug lives: the gate is quiet and `--chain` says blocked. I would not add an ask: a pass in one browser and a block in another are both true, and an ask there could not be lifted honestly. The closing text of `story_test` already says "a pass added beside it changes nothing". The choice stands.
- **K4: holds.** `Behind` against a plain closure on 200,000 random graphs of 8 nodes (loops, itself, several blockers, passed, none): 0 mismatches, every walk ended. The ask is lifted by the words printed, `result` with `blocked_by` null; when only `result` is changed the refusal says to set `blocked_by` to null.
- **K5: holds.** A record written by the code of `e00e2ece0` (one check of two requirements) loads; `--trace` and the list of sections are byte-equal. A one-requirement check, a result and a requirement revise as before; the two-requirement check is asked for `proves` on any revise, as section 6 rules. The new gate row can speak only of a word an old record cannot hold.
- **K6: holds.** `--chain` goes through the same `masked` call as `--trace` (read, not run with a secret). Line breaks fold; a line of 2,000 characters stays one line. A text that holds ` | ` shifts the cells by eye; no code reads them and `Line` prints lists so already: no fix. 81 requirements, 200 expected results, 615 rows, each result blocked by the next: 87 ms; all walks of `Behind` 15 ms.
- **K7: little can go.** 279 added nonblank lines of program code (25 of them comments), 192 of tests, against about 160: the estimate was low, for case, assert, origin and reasons are four small readers. `chain` reuses `Outcomes`, `ByExpected`, `Current`. The nested-list refusal in `value` (4 lines, beyond the spec) earns its place: without it the likeliest slip in `proves` is answered "an empty text". No test row repeats another. The patch adds 32 nonblank lines to the package.
- **K8:** Refusals and doors: kept. Contracts: producers named by the schema, readers present. Every state has a way out: `blocked` has one. Counts from one source: `Chain`. Otherwise: F4. `project differs:` the project's form of the list wins, the code prints a default (spec, section 1): true of the diff. `free agent:` no worse; nothing reaches a free request. Harness: no profile read.

## Standing questions

- spec fit (Q1): fit; silent points (Q2): F1 to F4; seams (Q3): additive, `Expectation` gained `K`, all users compile
- tests (Q5): fit -- three mutants killed; expected values come from the spec's table; the rows for F1, F2 and F4 are in the patch
- DUPLICATION AND CONSISTENCY (Q6): F5; otherwise none found: grepped `Fields(local.ModelView` (2 hits, the pair of F5), `Outcomes()`, `"results"`, `not run` over `factory/`
- CODE QUALITY (Q7): no function over 60 lines in the program; `onRun`'s comment "a passed or failed result" now also covers blocked (a word, with F2)
- line ends (Q8): LF by `.gitattributes`, kept; ratchets (Q9): none raised in the diff
- architecture (Q10): the commit names its invariants, and they are the ones touched; VARIETY: no block on an unknown value, `mode` and `cause` take any word
- judgment (Q11): code counts, the tester ties, the critic judges the tie; fit
- one road (Q12): fit, no language, product or runner in the diff
- otherwise: a mode of its own (asks a link), a cause of its own (printed as it is), a result outside the five (`unknown` with why); the case dropped is F4
- docs: `none` with R1 named; `README.md`, block Commands, lacks `--chain` until R1 makes it anew, as section 4 says
- class completeness: surface "what one row says against what several rows say" -- walked for `then` with `proves`, for results of two words in both orders, for requirements replaced, ended, none; neighbours `settled`, `Dangling`, `askLinks`, `askReds` need no change
- not attached to the dispatch: the builder's `similar:` and `friction:` lines, a CI run of a pull request; the ratchets are taken from the Lead's `ci.py --local exit 0`

## Spot-checks and probe

probe: control green, then 3 mutants by `mutate_once.py --root` on a clean clone, all `outcome: killed`:
- `fields.go`, `if !proved[id]` made false: TestTiedAndBlocked, "want a refusal holding no expected result proves REQ-2"
- `trace.go`, `len(why)+len(unchecked) > 0` made `len(why) > 0`: TestChain
- `story_gate.go`, the `Behind` condition made false: TestBlockedGate, "want CHK-3.4 given back"

replacement texts: F1 to F5 (the patch) re-read and run; not re-read: none. Inputs traced to the end: a reorder without and with `proves`, a lengthened `then`, both orders of `not run` and `blocked`, an environment blocker, mixed reasons, `none` alone and with a data requirement, an ended requirement, a pass beside a blocked one, a plain pass. With the patch: `tools/record` ok; `tools/free` ok for BlockedGate, StoryAsks, StoryStep, ShippedStoryWalk and Stop; `tools/rows` and `cmd/factory` ok (run before the last test rows were added; the program code is the same). `git apply --check` on 2270ce27a: applies.

## Trail

Read: the spec whole, D12.2 of part three, the head of the plan review, `factory/RULES.md`, the critic's section of `ROLES.md`; the diff whole; `trace.go`, `fields.go`, `edit.go`, `story.go`, `story_gate.go` whole; `record_cli.go` to `recordLoad`; `assignments.yaml` by search. Run, all in copies under the session scratchpad, `t-11430CWD-*`: the packages `record`, `rows`, `pages_check`, `cmd/factory`; the narrow tests of `free`; my cases, the random graphs, the old package's record. The worktree was not written; its status is empty. Not run: `tools/free` whole, staticcheck on the patch.

## The patch (F1 to F5, with test rows)

```diff
diff --git a/factory/tools/free/story_gate.go b/factory/tools/free/story_gate.go
index 1abb841..9ea2a6c 100644
--- a/factory/tools/free/story_gate.go
+++ b/factory/tools/free/story_gate.go
@@ -177,3 +177,3 @@ func askResults(in askIn) []string {
 	return append(line("", ids, " have no result: name them in a results row, or as not run with why"), line("", stuck,
-		" is blocked by a result that does not fail: run it again, or say what stops it; correct that results row with factory record revise")...)
+		" is blocked by a result that does not fail: run it again, or say what stops it; correct its results row with factory record revise, for a row added beside it changes nothing")...)
 }
diff --git a/factory/tools/record/fields.go b/factory/tools/record/fields.go
index 80a9cf3..724c744 100644
--- a/factory/tools/record/fields.go
+++ b/factory/tools/record/fields.go
@@ -62,2 +62,5 @@ func (d Story) judge(s local.Store, w Writer, row *Item, changed map[string]any)
 	}
+	if _, again := changed["proves"]; changed["then"] != nil && row.Fields["proves"] != nil && !again {
+		return errors.New("proves: then changed; write proves beside it, one entry for each of then in its new order")
+	}
 	if row.section == "runs" && changed["output"] != nil {
diff --git a/factory/tools/record/record_test.go b/factory/tools/record/record_test.go
index a8ef8e8..ec71500 100644
--- a/factory/tools/record/record_test.go
+++ b/factory/tools/record/record_test.go
@@ -368,2 +368,3 @@ func TestTiedAndBlocked(t *testing.T) {
 	refused(t, revise("CHK-2", f{"then": []any{"a", "b", "c"}}), "proves: 2 entries for the 3 of then")
+	refused(t, revise("CHK-2", f{"then": []any{"b", "a"}}), "proves: then changed")
 	for _, err := range []error{revise("REQ-1", f{"text": "a sum"}), revise("CHK-2", f{"level": "narrow"})} {
diff --git a/factory/tools/record/story.go b/factory/tools/record/story.go
index 48b1dcd..a1faf0b 100644
--- a/factory/tools/record/story.go
+++ b/factory/tools/record/story.go
@@ -11,3 +11,2 @@ import (
 
-	"factory/tools/local"
 	"factory/tools/rows"
@@ -163,3 +162,3 @@ func (d Story) Line(row Item) string {
 	}
-	return strings.Join(strings.Fields(local.ModelView(strings.Join(parts, "; "))), " ")
+	return flat(strings.Join(parts, "; "))
 }
diff --git a/factory/tools/record/trace.go b/factory/tools/record/trace.go
index ab69581..31bff61 100644
--- a/factory/tools/record/trace.go
+++ b/factory/tools/record/trace.go
@@ -31,4 +31,4 @@ func (d Story) Expected() (out []Expectation) {
 
-// Outcomes is the standing rows that decide each expected result, all of one word: the failed ones, else those of the first
-// word that is not passed, else the passes. No order decides, so a pass beside a standing fail changes nothing (D-156CWD).
+// Outcomes is the standing rows that decide each expected result, all of one word: the failed ones, else the blocked, else
+// those of the first word that is not passed, else the passes. A pass beside a standing fail changes nothing (D-156CWD).
 func (d Story) Outcomes() map[string][]Item {
@@ -38,3 +38,3 @@ func (d Story) Outcomes() map[string][]Item {
 		for _, row := range rows {
-			if got := row.Text("result"); got == "failed" || word == "passed" {
+			if got := row.Text("result"); got == "failed" || word == "passed" || got == "blocked" && word != "failed" {
 				word = got
@@ -258,2 +258,12 @@ func (d Story) Chain() []string {
 	}
+	var rest []string // proves none of the requirements above: they were ended, or a none row stood in their place
+	for _, e := range d.Expected() {
+		check, _ := d.row(e.Check)
+		if !slices.ContainsFunc(d.Live("requirements"), func(req Item) bool { return req.None == "" && d.names(proven(check, e.K), req.ID) }) {
+			rest = append(rest, "  - "+flat(c.expected(e, check)))
+		}
+	}
+	if len(rest) > 0 {
+		body = append(append(body, "- of no requirement above, not counted:"), rest...)
+	}
 	first := fmt.Sprintf("%d requirements: %d hold, %d broken, %d blocked, %d not proven, %d not checked; %d are assumptions",
@@ -295,3 +305,3 @@ func (c chain) requirement(req Item) (string, []string) {
 	if len(why) > 0 {
-		head += ": " + strings.Join(slices.Compact(why), "; ")
+		head += ": " + strings.Join(once(why), "; ")
 	}
@@ -312,10 +322,6 @@ func (c chain) word(mine []Expectation, unchecked []string) (string, []string) {
 			return "broken", nil
-		case Failed(rows):
-			why = append(why, c.causes(e.ID)...)
 		case rows[0].Text("result") == "blocked":
 			blocked = true
-		case rows[0].Text("result") != "passed":
-			for _, row := range rows {
-				why = append(why, row.Text("why"))
-			}
+		default:
+			why = append(why, c.reasons(e.ID)...)
 		}
@@ -342,2 +348,37 @@ func (c chain) bugs(expected string) []string {
 
+// reasons is why an expected result does not hold: for a failed one, and for each that stops a blocked one, its bugs, else
+// the cause of the red; for any other the tester's words. A pass has none.
+func (c chain) reasons(expected string) (out []string) {
+	rows, failed := c.outcomes[expected], []string{expected}
+	switch {
+	case len(rows) == 0 || rows[0].Text("result") == "passed":
+		return nil
+	case rows[0].Text("result") == "blocked":
+		failed = c.d.Behind(c.outcomes, expected)
+	case !Failed(rows):
+		for _, row := range rows {
+			out = append(out, row.Text("why"))
+		}
+		return once(out)
+	}
+	for _, e := range failed {
+		if titles := c.bugs(e); len(titles) > 0 {
+			out = append(out, titles...)
+		} else {
+			out = append(out, c.causes(e)...)
+		}
+	}
+	return once(out)
+}
+
+// once is texts, each once, in their order.
+func once(texts []string) (out []string) {
+	for _, text := range texts {
+		if !slices.Contains(out, text) {
+			out = append(out, text)
+		}
+	}
+	return out
+}
+
 // causes is why a red with no bug is one.
@@ -353,5 +394,5 @@ func (c chain) causes(expected string) (out []string) {
 
-// expected is the line of one expected result: what it says, its outcome with the bugs, its case and its assert.
+// expected is the line of one expected result: what it says, its outcome with the reasons, its case and its assert.
 func (c chain) expected(e Expectation, check Item) string {
-	outcome, titles := "no result", []string(nil)
+	outcome := "no result"
 	if rows := c.outcomes[e.ID]; len(rows) > 0 {
@@ -359,12 +400,3 @@ func (c chain) expected(e Expectation, check Item) string {
 	}
-	switch outcome {
-	case "failed":
-		titles = c.bugs(e.ID)
-	case "blocked":
-		for _, failed := range c.d.Behind(c.outcomes, e.ID) {
-			titles = append(titles, c.bugs(failed)...)
-		}
-		titles = slices.Compact(titles)
-	}
-	return fmt.Sprintf("%s | %s | case: %s | %s", check.List("then")[e.K], strings.Join(append([]string{outcome}, titles...), ", "),
+	return fmt.Sprintf("%s | %s | case: %s | %s", check.List("then")[e.K], strings.Join(append([]string{outcome}, c.reasons(e.ID)...), ", "),
 		c.cased(check.ID), c.asserted(e.ID, check.Text("mode")))
diff --git a/factory/tools/record/trace_test.go b/factory/tools/record/trace_test.go
index 2de45e0..c93592e 100644
--- a/factory/tools/record/trace_test.go
+++ b/factory/tools/record/trace_test.go
@@ -158,3 +158,3 @@ func TestChain(t *testing.T) {
 		on("CHK-2.1", "failed", f{"run": "RUN-3"}), on("CHK-2.2", "passed", f{"run": "RUN-3"}), on("CHK-2.3", "passed", f{"run": "RUN-3"}),
-		on("CHK-4.1", "blocked", f{"run": "RUN-3", "blocked_by": "CHK-2.1"}), on("CHK-5.1", "failed", f{"run": "RUN-3"}),
+		on("CHK-4.1", "not run", f{"why": "no stand yet"}), on("CHK-4.1", "blocked", f{"run": "RUN-3", "blocked_by": "CHK-2.1"}), on("CHK-5.1", "failed", f{"run": "RUN-3"}),
 		on("CHK-6.1", "passed", f{"run": "RUN-3"}), on("CHK-8.1", "not run", f{"why": "no phone"}),
@@ -176,3 +176,3 @@ func TestChain(t *testing.T) {
 - stand | from: T-1 | not proven, 0 of 1 expected results hold: red of cause environment: disk full
-  - up | failed | case: - | -
+  - up | failed, red of cause environment: disk full | case: - | -
 - partly | from: T-1 | not proven, 1 of 1 expected results hold: no mail
@@ -180,3 +180,3 @@ func TestChain(t *testing.T) {
 - assumed | assumption: one at a time | not proven, 0 of 1 expected results hold: no phone
-  - seen | not run | case: - | by hand`
+  - seen | not run, no phone | case: - | by hand`
 	d := loaded(t, s)
@@ -199,3 +199,3 @@ func TestChain(t *testing.T) {
 	}
-	if _, _, err := Stale(s, "r-1", tester, []string{"BUG-1", "RED-2", "RES-7"}, "gone"); err != nil {
+	if _, _, err := Stale(s, "r-1", tester, []string{"BUG-1", "RED-2", "RES-8"}, "gone"); err != nil {
 		t.Fatal(err)
@@ -217,3 +217,4 @@ func TestChain(t *testing.T) {
 	must(t, s, plan, Draft{Section: "requirements", None: "no source"})
-	none := "0 requirements: 0 hold, 0 broken, 0 blocked, 0 not proven, 0 not checked; 0 are assumptions\n- none: no source"
+	none := "0 requirements: 0 hold, 0 broken, 0 blocked, 0 not proven, 0 not checked; 0 are assumptions\n- none: no source" +
+		"\n- of no requirement above, not counted:\n  - sum | no result | case: - | -\n  - count | no result | case: - | -"
 	if got := strings.Join(loaded(t, s).Chain(), "\n"); got != none {
```

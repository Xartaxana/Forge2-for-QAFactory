# Re-review: run metrics and the page's four small findings (t-10914IMT)

`git diff 5d29c854 278ee452`, read and run at `feca6542`.

verdict: fit_with_fixes -- 0 blocking, 3 small fixes before merge (A, B, C)

part_runs (question 1): fit_with_fixes -- the misread of `first` is ruled out; one guess is left (C)
runRates, slot, not-run case (question 2): fit_with_fixes -- counts and returns are right; A
briefs with an empty slot (question 3): fit_with_fixes -- doer and last stage read well; B
tests: fit_with_fixes -- one mutant killed, two invalid; a row for A is owed
one road: fit -- one row and one condition for three stages
factory node: fit -- the harness answer stands in R1
VARIETY: fit -- an unknown result word costs one return, then a debt
DUPLICATION AND CONSISTENCY: fit_with_fixes -- two readers of the result word now differ (A)
CODE QUALITY: fit -- none found in the diff's functions
RATCHET: fit -- `assignments.yaml` 61261 to 61754 bytes, the new wording; `wc -c` agrees
class completeness: walked case, trim, null, absent list, synonyms, slot on and off

## The first verdict's findings

1. fixed: `part_runs`, `runRates`, test row.
2. fixed: the sentence on the runner's own repeats.
3. fixed: the row, `runRates`, spec R1.
4. fixed: `on_purpose` replaces `by` and `why`.
5. fixed as I prescribed, but hangs where the slot is empty: B.
6, 7. fixed: `part_runs`.
8. fixed: slot in `brief.go`, "Not done" in the spec.
9. fixed: the row with 3 `first` of 2 `ran`.

## The page's fourth verdict

1. fixed: `twoLevels` and its message.
2. fixed at the gate, not on the page: A.
3. fixed: `gates.go`, test row, item 20.
4. fixed: `title` twice and `waits_for`.

## Findings of the fix diff

**A. Fix before merge. The gate now accepts a word the page does not know** (`factory/tools/dashboard/testing.go:396`, `addTest`). The gate lowers and trims `result`; the page compares it exactly. Before, "Failed" was returned.
Input: passed 3, failed 1, not_run 1, list `Failed`, `Not run`. Not returned; the page shows both grey and "3 more, not listed" instead of "3 more passed, not listed".
Fix: `strings.ToLower(result.Show)` in that `slices.Index`, and one test row.

**B. Fix before merge. The checker's last line names a file the brief does not explain** (`factory/data/assignments.yaml`, `free_check`). With `tests_product` false the rendered brief has no "## Runs" but still says "and your lines in `<task>/runs.jsonl`". The spec asks such a request for no line.
Fix: "and, where this brief has a part Runs, your lines in ...".

**C. Fix before merge. `run` may name a file that a later launch overwrote** (`part_runs`). Doer: 10 tests to `out.txt`, a fix, one test to `out.txt`; both lines name it. The checker runs all 10, sees one name there and writes `first: 9`: the rate becomes n of 19 for 10 tests.
Fix: `"run": "<the file with this launch's output, kept apart for each launch, or null>"`.

## Edges

- `first`: "tests older than the request included" rules out the 0 for 17.
- Plan amended: each step reads the plan again. Turned true after the doer, his launches would have no lines and the checker's would count as first; I did not look for a road that does this.
- Lines of the earlier brief (`why`, no `on_purpose`): Duplicate "not recorded", the other two count (by reading).
- Not-run, driven: absent list, null count, one entry for four tests: not returned. `not_run` or `skipped` as the word: returned, the message names the right one. No correct record is returned.

## Probe

`mutate_once.py` on the named tree, clean before and after, controls green:
- slot condition without `TestsProduct`: `outcome: killed`
- not-run case off: `outcome: invalid` (did not compile)
- `okPurpose` dropped: `outcome: invalid` (same)

Cap of three used. By reading, the rows `not_run 5, list []` and "a purpose nobody said" would catch the last two.

## Seam

The branch is not on origin, so no CI run: open a PR before the merge.

## Trail

Read: both verdicts, both specs, the diff; `testing.go`, `brief.go`, `gates.go`, `run.go`, `RULES.md` in part; `assignments.yaml` rows.
Run: `TestWordProblems`, `TestFragmentSlots`, `TestTestingRunMetrics`, `./tools/rows`: ok. `universality.py`: `[]`. Scratch tests on a `git archive` copy in my folder: six rendered briefs, nine records, three pages.
Slip: one `ls` of `mybooks-runs`, against the dispatch; nothing opened.
Not checked: the live run, `tools/free` whole.

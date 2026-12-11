# Re-review: regression page fix round 1 (t-10089PKP, critic t-10096PKP)

overall: fit_with_fixes -- the blocker F1 is closed and F2 to F8 landed as written; two non-blocking fixes: S1 went past the Lead's sentence (N2), and my own F1 replacement left the help-label example one line short (N1).

Scope: the fix diff `git -C /home/user/wt/t-10089PKP diff 71420a1..878aa1d` only (regression.md, requirements.md, the fix report), judged against the findings of forge/specs/reviews/20261211-regression-rewrite-review.md. The Lead's rulings are not findings here: F1 takes the first replacement, F9 is out of this round, and the S1 wording comes from the fix dispatch's edges.

## Per finding

- F1: fixed -- the "Order the list by risk" bullet is the first replacement, verbatim. "always on it" is gone (0 hits). No new rule. A neighbour my replacement missed is N1.
- F2: fixed -- the first Examples paragraph is the replacement, verbatim. The export job now appears once, as found by reading the configuration. The places run High, High, Medium, Medium. No new rule.
- F3: fixed -- "why it may break;" is now "how it may suffer from this change;". No new rule.
- F4: fixed -- "Work in this order" is the replacement, verbatim. The no-regression sentence is gone from this bullet. Outcome and the last Craft bullet still say it, so nothing is lost. Step 4 now starts with "Last". No new rule.
- F5: fixed -- the Outcome sentence is the replacement, verbatim. No new rule.
- F6: fixed -- the bullet is the replacement, verbatim. "high priority" replaces "that matters", and the note to the page's author is gone. No new rule.
- F7: fixed -- the bullet is the replacement, verbatim. Test cases are named by id, and the flaky test is tied back to "not coverage". No new rule.
- F8: fixed -- "older app versions" is removed from the impact bullet. The schema bullet is the replacement, verbatim. No new rule.
- S1: changed beyond -- the dispatch edge asked for "the first check that the bug stays fixed, and confirming a fix is not regression". The diff adds a third clause, "it is a separate check, and regression is the places the change may break". That clause defines regression a second time, on a page other than regression.md (N2). The rest of the sentence follows the Lead's wording, and "best regression check" is gone (0 hits).
- F9: not in this round (Lead's ruling). The fix report says so, and its new `similar:` line now lists all six pages the grep hits.

## Verdict lines

- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N2 is a second definition of regression in requirements.md. Searched with `grep -n -i regression factory/craft/*.md`. The other hits (automate, report, check-selection, questions) did not change.
- CODE QUALITY: none found: a text-only diff with no code.
- one road: fit -- no project, language or case branch was added. The list form is still a default.
- factory node: fit -- the node's answers are in its first report (forge/specs/reports/20261211-regression-rewrite-report.md: `project differs: n/a`, `free agent: no`). This round opens no new node.
- VARIETY: fit -- an uncovered or unreachable place is still listed, never blocked and never dropped in silence.
- class completeness: walked every Craft bullet and both Examples against F1's key-flow rule (N1). Walked the regression hits on the sibling pages for S1 (N2). Checked that no line outside F1 to F8 and S1 changed: the diff touches only those lines.
- probe: none -- docs-only diff, no new behaviour to mutate.

## Findings

N1 (fix before merge; does not block) factory/craft/regression.md, Examples, the "No regression" paragraph. The F1 bullet now says "a key flow it cannot reach is named in one line with why". The help-label example names no key flow. Input: a small story like the help-label one. Agent A copies the example and writes only "No regression". Agent B follows the bullet and adds a line on the key flows. This is the F1 class on the same story, and my F1 replacement did not walk this neighbour. The fix is an example of the existing rule, not a new rule. Replacement:
"No regression, with its reason: "Change: a label text on the help page. Nothing reads it, no other page, job or consumer uses that label, and no data or contract changes. The key business flows (permit purchase, renewal, payment) do not reach the help page. No regression.""

N2 (fix before merge; does not block) factory/craft/requirements.md, the "Linked bugs" bullet. The clause "it is a separate check, and regression is the places the change may break" goes past the dispatch edge. It defines regression again, outside regression.md. If one copy is edited, the two can drift apart, and a rule should stand once. Replacement, which is exactly the Lead's edge:
"- Linked bugs: a story often quietly fixes a bug; that bug's steps are the first check that the bug stays fixed. Confirming a fix is not regression."

## Seam and class notes

- requirements.md: only the "Linked bugs" line changed. Nothing was reordered, and the other regression hit (line "Deleted code") is unchanged and does not clash.
- Path: the header's owns names /home/user/wt/t-10096PKP/...; the Lead's message names the main-checkout path. This verdict is written at the main-checkout path, as the message says.

## Spot-checks

- Each replacement text in the first review (F1, F2, F4, F6, F7, F8 schema) is a verbatim substring of the head page. Checked with a Python substring check: all six True. F3 and F5 were read in the diff.
- Encoding: `file` reports ASCII for regression.md, requirements.md and the fix report. `grep -c $'\r'` gives 0 for both pages, so the line ends are LF, as before.
- Negative claims and their positive controls: "always on it" 0 hits and "best regression check" 0 hits. The same grep shape finds "always weighed" and "first check" at the head.
- The witness is a substring check (see the first review), so its PASS does not judge meaning.

## Witness

`python3 /tmp/claude-0/s/677096537136/scratchpad/regr-1/witness.py /home/user/wt/t-10089PKP` -> `PASS`

## Trail

- Read the dispatch header rr-regr.txt lines 1-16, the first review in full, and the fix dispatch f-regr.txt lines 1-20 (S1 edge).
- `git -C /home/user/wt/t-10089PKP diff 71420a1..878aa1d`: full diff read (3 files, 26+/10-). `status --porcelain`: empty. HEAD is 878aa1d.
- Ran the substring check of the review's replacement texts against the page: 6 of 6 True.
- `file` and a CR count on both pages. `grep -n -i regression factory/craft/requirements.md`: lines Linked bugs and Deleted code.
- `grep -n -i "help page|key business|key flow" factory/craft/*.md`: the F1 bullet, the help-label example, and check-selection (no clash).
- Read the factory node answers in the first builder report.
- Ran the witness (above).

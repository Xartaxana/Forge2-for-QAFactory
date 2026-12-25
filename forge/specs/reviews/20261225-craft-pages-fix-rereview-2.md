reviewed:fe1ae58a re-review: ACCEPT -- 0 blocking, 0 not blocking; findings 1 and 2 of t-11021JHC fixed, word for word
failure_class: n/a -- no blocker

# Re-review 2: the Lead's fix of findings 1 and 2 of the craft pages re-review (t-11025JHC)

Scope: `git diff a711e4d4 fe1ae58a` (2 files, 2 insertions, 2 deletions), against findings 1 and 2 of `forge/specs/reviews/20261225-craft-pages-fix-rereview.md` and their replacement texts; the two pages read whole. L = line of the page at fe1ae58a. The fix was applied by the Lead, so this is the independent check of it.

## Verdict lines

- finding 1 (performance L40, the average line): fixed -- the replacement sentence stands at the end of the bullet, byte for byte the verdict's (206 bytes, 1 occurrence); the list of line kinds is no longer closed, and the verdict's scenario now ends in "not measured, too few runs", not a false pass.
- finding 2 (accessibility L69, the keys): fixed -- "Press the keys above too; assert focus and effect." byte for byte the verdict's (50 bytes, 1 occurrence); "above" resolves to the keyboard bullet L53, which names Space for a checkbox and leaves the keys open per kind.
- performance: fit
- accessibility: fit
- text differs from the verdict: no -- both added texts compared programmatically with the backticked replacement lines of the verdict; the diff touches nothing else.
- size: fit -- before generation (page minus the generated block from "Where your work has a critic" to "## Examples", which `factory/data/craft-pages.yaml` generates: the shared head and the page's own critic criteria): performance 14,736, accessibility 14,928; both under 15,000. The earlier verdict's cut kept some bytes mine drops (14,805 / 14,997 by its count); under the cap by either count. Whole files 16,505 and 16,604, as the earlier verdicts allowed (the brief's cap is "before generation").
- class completeness: the class "a closed list of kinds that bends an unnamed case into the nearest one" walked in the two touched bullets: L40 (median, percentile, every run, and now "a line of another kind" -- open); L69 ("the keys above" points at L53's open list "any other key its kind takes"; `include()` and "incomplete" are no lists of kinds). No instance left. Neighbours on the page read for a break: performance L38, L39, L45, L83, L88, L111, L114; accessibility L46, L53, L77, L126. None broken.
- one road: fit -- no sentence makes a tool, language or project a condition.
- factory node: n/a -- a text-only fix of two sentences on shipped craft pages; no node, mechanism or form.
- variety: fit -- an unlisted line kind now has its road (judged on its value, or not measured with few runs); an unlisted control kind takes the keys its kind takes.
- otherwise: fit -- cases tried below in Spot-checks: average with an outlier, average all one side, average with many runs, throughput (higher is better), a total over the runs, failed runs inside an average, a checkbox, a radio group, a slider, a dialog, a custom widget, "above" read as L46.
- duplication and consistency: fit -- none found: grepped "average", "every run", "successful", "above", "Space", "Enter" on the two pages; the new sentence agrees with L111 (an average is given beside the median, never alone) and L25.
- code quality, tests: n/a -- text only; `go test ./tools/pages_check/` run after this file was written, output in the hand-back.
- probe: none -- text pages, no new code behaviour.

## Findings

None.

## Seam and class notes

- The L40 bullet now holds four sentences, inside the brief's one to four; no generated block or index row is touched.
- Both pages: 0 CRLF, 0 non-ASCII bytes at a711e4d4 and fe1ae58a alike.
- Residual of the one-road class: none.

## Spot-checks

- F1, the verdict's scenario (line "60 s on average", runs 41, 44, 43, 45, 140): four runs below, one above, a handful on both sides -> "not measured, too few runs". Before the fix the agent wrote "held, median 44 s"; now no pass is possible. Safe side.
- F1, all five runs 41-45 against an average line of 60: all on one side -> judged on the average, 43.6 s, held. Correct: a mean of values all under a line is under it.
- F1, 30 runs, 29 at 40 s and one at 700 s, line 60 s average: not a handful -> judged on the average, 62 s, broken. Correct; the median (40 s) would have passed it, so the sentence now closes the false pass at volume too.
- F1, a line where higher is better (at least 100 requests per second on average): "both sides of the line" is symmetric, the rule reads the same; the load itself still waits for the word (L73).
- F1, a sum over runs ("ten imports together under 10 min"): "that value over all the runs" is the sum; held or broken on it. Agrees with the earlier ruling on totals.
- F1, failed runs inside an average: "all the runs" beside "one successful run" in the sentence before could be read to count failures, but L45 ("Before reading a time, check that the run succeeded") and L114 ("failed actions counted among the times, is a finding") on the same page bar it. No finding.
- F2, a checkbox: L53 names Space; the test presses Space and asserts the tick. A radio group and a slider: arrows (named in L53). A dialog's Escape, a custom widget's own keys: "any other key its kind takes". "Above" read as L46 (Tab only): a weaker test, never a false bug or a false pass.
- F2, "Enter" in L53's list read as for every control: the parenthetical "(Space ticks a checkbox)" and "any other key its kind takes" make the keys per kind; this is L53, not the changed sentence, and the earlier verdict's scenario (Enter on a checkbox) no longer follows from L69.
- Negative searches with positive controls of the same shape: "above" on accessibility matched only L69 (the control: the same grep over `factory/craft/` matched 20+ lines on other pages); the replacement strings were counted by a script that found each exactly once.

## Trail

- Read: the fix diff whole; the earlier verdict `20261225-craft-pages-fix-rereview.md` whole; `factory/craft/performance.md` and `factory/craft/accessibility.md` whole at fe1ae58a; `factory/tools/pages_check/selfcheck.go` (lines 1-60, the section and block readers); the brief's size lines (grep "15,000|before generation": lines with "never over 15,000" and "wc -c P at most 15000").
- `git status --porcelain` in t-11020CWD: empty; HEAD fe1ae58af075daf6160f13ecd4bd5231aeaab5c8; the working files are byte-equal to fe1ae58a (cmp).
- `git diff --stat a711e4d4 fe1ae58a`: 2 files changed, 2 insertions(+), 2 deletions(-).
- Sizes (python over `git show <rev>:<page>` copies in scratchpad t-11025JHC-1): a711e4d4 accessibility 16603/14927, performance 16298/14529; fe1ae58a accessibility 16604/14928, performance 16505/14736; crlf 0, nonascii 0 on all four.
- Replacement check (python, backticked lines of the earlier verdict counted in the pages): performance 1 (206 bytes), accessibility 1 (50 bytes).
- `grep` "self_check_open|Where your work has a critic" and "an average alone|a clean scan is told as a part": the block's text lives in `factory/data/craft-pages.yaml`, so the whole critic block is generated.
- Nothing written but this file; the scratch copies are in the session scratchpad.

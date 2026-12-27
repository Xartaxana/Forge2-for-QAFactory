# Plan review: several results (t-11210JHC)

the rule: fit -- no order of the verbs hides a standing fail
the trace's last cell: blocker -- R1
the tester's texts, the table: blocker -- R2
the measured number: fit_with_fixes -- R3
the report's counting: fit_with_fixes -- R4
failure_class: spec
class completeness: outcome words, checks and runs ended, readers
one road, node answers, duplication, quality: fit -- none found, text only
otherwise, VARIETY: blocker -- R2 (b)
tests: fit_with_fixes -- R1
probe: none -- plan gate
replacement texts: R1-R4 re-read; not re-read: none

## Findings

**R1. Blocks. B section 4, section 6 (`load --trace`), N3.** Needed (`load` shows live rows only), not enough: RES-1 failed CHK-1.1, the check's `what` gains a blank, CHK-2.1 passes: the trace reads `passed`, last cell `-`, against N3's test line. Smaller and whole: lines at the end, no cell.

- Section 4: "What was settled stays visible: after the expected results the trace prints a line for each one that a `failed` row, live or not, names and that is failed no more, or stands no more (check reworded or ended; then by the row's name for it): `was failed: CHK-7.2 RES-9`."
- N3: "every `failed` row is in a result failed now or in a `was failed` line, a reworded check included".
- C, question 5: "The lines `was failed`: has each a cause in `reds`, not the product's, gone, and is it shown? Where the check was reworded or ended: which source asked for it?"

**R2. Blocks. Table row 2; C, `first_bug`, the return.**
(a) "Until the cause is known" lets a known, unrepaired race become `passed`; the tester's page `red-analysis` forbids it, "a later green included".
(b) `not run`, later a pass beside it: stays `not run`; gate silent, the texts speak of `failed` only.

- Row 2: "failed until the cause is known, not the product's and gone (the stand is up again); then corrected or ended, the cause in `reds`. Still there, or not found (`unclear`): it stays"
- New row: "`not run` or `unknown`, then a pass beside it | open by its word until that row is corrected or ended"
- `first_bug`, from "a failed result" to "stays": "a result that is no longer true is corrected, or ended with why; a pass added beside it changes nothing. A failed one goes only when its cause is known, not the product's and gone, and the check was run again; the cause stands in `reds`. Else it stays: with its bug, or as `unclear`."
- The return, the added clause: "; a result that is no longer true is corrected, or ended with why; a failed one only when its cause is known, not the product's and gone, with that cause in `reds`."

**R3. Before merge. B, "Measured".** The script follows no reworded check; "after their repeats" has no source. Text: "0 of 154 and 0 of 127 under one id (reworded checks are not followed); none ended with two standing rows."

**R4. Before merge. C 2.6.** An `unclear` fail stands, the latest run is green: no test counts as failed. After "whatever its runner prints.": "So does a test whose own failed result still stands, though its latest run is green."

## Cases

All nine give the table's outcome. The other edges: no obstacle. The four siblings: right.

## Trail

- Scratch clone of d44fa1893, real verbs, 400 random sequences: hidden standing fails 0; failed rows not shown: 636 by the cell, 0 by R1's lines. Control: package tests ok.
- `fail_then_pass.py`: as stated. Grep: the retraction and stages only.

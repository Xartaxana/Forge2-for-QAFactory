verdict: fit_with_fixes

# t-11118NCK re-review: fix diff df63dc3c..8ddc20d2

Blocking: 0. Fixes: 1 (J1, one word of a test row). The diff is what H1 and H2 prescribe and nothing else, both are closed, and the code keeps M6 as stated.

retro.py destructive counter, fix round of r3: fit_with_fixes -- J1.

## The r3 findings

- H1: fixed, `retro.py:94-96` (`PAIR`, `WORDS`, `INWORD`, `PIECE`), `::blocks`, `::programs`. Its five forms, counts on 82e9cc1e / df63dc3c / 8ddc20d2: each 1 / 0 / 1.
- H2: fixed, `test_destructive_story_of_write`, the `tok12` call, total 13. The r3 probe 1 (directory printed unhidden) survived then and is killed now.
- Equality: `retro.py` and the test file are byte-equal (`cmp`) to the r3 critic's corrected clone. The constants, `blocks`, the lines of `programs` and both test rows stand in the spec's 3.1, 3.2 item 6 and 3.5 word for word. The only other change is the cost cell, 994 -> 996.

## Verdict lines (fix diff only)

- Q1 fit to the spec: fit -- no input found that breaks M6 as stated outside a residual, and no count below 82e9cc1e outside one.
- Q2 silent points: fit -- the builder chose nothing; the tie order is the spec's (`INWORD`, `PIECE`, whole).
- Q3 seams: fit -- `blocks` has one caller, `programs`; `shown_words` still uses `PIECE`, so a one-pair word ends the shown line, which errs to hiding. `foreign_write.py` is untouched.
- Q4 class completeness: fit -- brace class walked: flat, two, three and four deep, two pairs in one word, one pair with a space, an empty block, a pair as an option's value, under a wrapper, inside `iex` and `powershell -Command`.
- Q5 tests: fit_with_fixes -- J1. One row and one call added, both data at the door, no duplicate, none to cut; test file 157 nonblank lines (cap 170). Red before (builder): `1 failed, 37 passed`, on the assertion `1 == 4`.
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: grepped `PIECE`, `INWORD`, `blocks(fw` over `forge/**/*.py`: one definition each, all in `retro.py`.
- Q7 CODE QUALITY: fit -- none found: `blocks` and `programs` stay under 20 lines and shallow; no dead branch, both readings are needed (r3's mutants, probe 3).
- Q8 hygiene: n/a -- no package file.
- Q9 ratchets: fit -- no baseline row in the diff. Cost cell 996, measured 996 nonblank lines.
- Q10 architecture and VARIETY: fit -- one reader of shell; no AR-n producer or reader is touched; nothing is stopped or handed to a person on an unknown value.
- Q11 role judgment in code: fit -- none added.
- Q12 one road: fit -- the fork is the existing `ps` flag from the tool's name; no project name, no exclusion that stays.
- Factory node: n/a -- nothing under `factory/`.
- otherwise: fit -- the new choice is block or operand for a one-pair word. Tried a segment that holds both: `if ($x) {ls} else {ri "{90-1}" -r}` is 1; `if ($x) {ls} ri "{90-1}" -r` is 0 (see the notes). An unclosed brace and a pair four deep fall to the named residual.
- class completeness: axis 1 (one reader of shell) holds; walked nesting, quoting, glued words, one-word blocks, a statement after a block, a temp path beside a pair, magnitude.
- CI: owed -- the branch is not on origin (351 refs listed, main among them, this one absent) and has no run.

## Findings

**J1 (fix in this round, does not block). The third level of `PAIR` has no killing row.** `forge/tests/test_retro_destructive.py:95`, code `retro.py:94`. The spec promises three deep: section 1 names only "more than three pairs deep" as a residual. The row's `"a{b{c}}"` is two deep. With `PAIR` cut to two levels, `%{ri "{{{a}}}" -r}` would be lost and the table stays green (probe 1, survived). The code is right today (that form is 1), and a flat `PAIR` is killed, so the line does have a killing row; its stated bound does not. Hence no block.

Change in that row, and in the same row of the spec's 3.5: `\"a{b{c}}\"` becomes `\"a{b{c{d}}}\"`. The count stays 4, no line is added.

replacement texts: J1 re-read and run; not re-read: none. With the changed row: `38 passed`; `PAIR` two deep: `1 failed, 37 passed` (`3 == 4`); flat `PAIR`: `1 failed, 37 passed` (`3 == 4`).

## Seam and class notes (no findings)

- `if ($x) {ls} ri "{90-1}" -r` is 0 on all three heads: the segment needs one pair as a block and the other as an operand. M6 as stated gives 0, and the cause is the one section 1 names, "one reading stands for the whole segment". It is not below 82e9cc1e.
- What still falls below 82e9cc1e, each inside a named residual: a brace that does not close in its word (`%{ri 'a{b' -r}`); a pair four deep; a statement on the same line after a block glued to its word (`gci | %{ls} ri b -r`).
- `ri -r -Filter "{a}" /tmp/t9/x`: 0 / 1 / 0. The 1 on df63dc3c was a false finding: the only operand is a temp path.
- Time: hard inputs for the new expressions, 39,000 characters each, take at most 0.07 s. The worst form I found, `iex iex iex %` before 3,000 blocks (39,000 characters), takes 3.31 s, and 3.35 s on df63dc3c: quadratic, bounded, not from this diff.

PowerShell is absent here; that a statement may follow a block on its line is my knowledge of its grammar: estimate, not verified.

## Spot-checks

- DoD command on 8ddc20d2: `163 passed, 293 deselected in 28.15s`.
- The r3 generator with a new seed (1234), 36,000 forms: with no lone brace 0 below 82e9cc1e; with one, 309 of 12,000; 0 below df63dc3c in all three pools.
- My own generator (one-word blocks, pairs of 1 to 3 levels, temp operands, a statement after a block), 30,000 forms: 0 below df63dc3c. Below 82e9cc1e: 0 of 15,000 without a statement after a block, 68 of 15,000 with one; the 22 shortest were printed, and all are the glued-block residual.
- Secrets: the Lead's 40 forms, 0 shown (positive control: 13 are shown on 82e9cc1e). Of the r3 critic's forms one shows the word, `powershell -Command "ri b -r" -Token SEKRET`, the residual r3 named.

## Probes

`mutate_once.py --root <own clone of 8ddc20d2>`, control green each time, tree clean and sha256 equal before and after:
1. `PAIR` two levels deep (T1): `outcome: survived` (J1)
2. `where` printed unhidden (T2; r3 probe 1): `outcome: killed`
3. `PIECE` without its lookahead (T1; r3 probe 3): `outcome: killed`, `3 == 4`

Before these, three calls returned `outcome: invalid`: `--test` was given without `::name`, so the runner refused before any mutant ran. The two mutants under J1 are the check of its replacement row, by script in a second clone, restored by byte copy, `cmp` equal. The other mutants of r3 (`PIECE` alone, `INWORD` alone, the two in the other order, no `\w\w:/`) ran on files equal to 8ddc20d2 byte for byte and were not repeated.

## Trail

Read: the fix diff; the r3 verdict; the spec's Revision r3, section 1, 3.1, 3.2 items 6 to 9, 3.5; `retro.py` 380-612; `blocks`' predecessor on 82e9cc1e; the r3 critic's `lib.py`, `fz.py`, `a.py`, `fix.diff`; the Lead's `probe.py`.

Runs, in `/tmp/claude-0/s/250294773223/scratchpad/t-11118NCK-critic-5`: clones `c` and `fix` (8ddc20d2), `r` (`retro.py` of df63dc3c), `old` (of 82e9cc1e), `d` (J1's row); `h.py` (hand forms), `fz.py 1234`, `fz2.py 5 15000` (my generator), `a.py`, `tm.py` and `tm2.py` (time), the Lead's `probe.py old fix`.

The builder's worktree was only read (`git status --porcelain` empty at the end); no git state was changed in the main checkout.

questions: none

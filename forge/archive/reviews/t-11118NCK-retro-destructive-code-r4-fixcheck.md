# t-11118NCK: the fix round of the r4 code verdict, checked by the acceptor

Verdict: `forge/specs/reviews/t-11118NCK-retro-destructive-code-r4.md` (fit_with_fixes, reviewed head 8ddc20d2).
Fix diff: `git diff 8ddc20d2 fdad9272` on `w/t-11118NCK`: one file, `forge/tests/test_retro_destructive.py`, 1 line added, 1 removed.
Border: 0. No function, branch, state or write path is added; the diff is one operand of one test row. The base 8ddc20d2 is an ancestor of fdad9272. The acceptor (the Architect's model) is above the builder's tier.

- J1: fixed, `forge/tests/test_retro_destructive.py`, the T1 row of H1: the nested operand is three pairs deep; the count stays 4.

- Q1 fit to the spec: fit -- the row equals the row of section 3.5 of the spec.
- Q2 silent points: fit -- nothing chosen; the text is the verdict's.
- Q3 seams: fit -- no code changed.
- Q4 class completeness: fit -- the bound has one row; one level deeper is a named residual.
- Q5 tests: fit -- the row now kills a `PAIR` cut to two levels (run below); no row added.
- Q6 duplication: fit -- no new row.
- Q7 code quality: n/a -- no code.
- Q8 hygiene: n/a -- no package file.
- Q9 ratchets: fit -- the cost cell counts `retro.py`, unchanged (996).
- Q10 architecture: n/a -- no code.
- Q11 role judgment in code: n/a.
- Q12 one road: n/a.

Runs, in the acceptor's own clone (`scratchpad/L-677NCK-4/r`, `retro.py` byte-equal to the branch, the test file copied from fdad9272):
- `python -B -m pytest forge/tests/test_retro_destructive.py -q -p no:cacheprovider`: `38 passed`.
- the same with `PAIR` cut to two levels (script, rolled back by a byte copy, `cmp` equal): `1 failed, 37 passed`, the failing test is the changed row.
- the builder's DoD run on fdad9272: `163 passed, 293 deselected in 29.85s`; the acceptor's witness run is stored in the journal's `accept` line.

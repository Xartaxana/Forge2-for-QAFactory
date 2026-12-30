# Last round of the other-vendor command, checked by the Lead (t-11134VTL attempt 3, L-681YTF)

fixes checked by Lead: `forge/archive/reviews/20261227-other-vendor-command-fix-review.md` (critic t-11143VTL,
`fit_with_fixes`, 0 blocking), border 0. Base: the reviewed head 542831b9 (the `reviewed:` token of that dispatch);
fix commit f59d0afa on `w/t-11134VTL`; 542831b9 is an ancestor of it. The acceptor is above the builder's tier.

Border, counted on `git diff 542831b9 f59d0afa`:
- The diff of the two code files, `index` lines removed, equals the patch of the verdict's appendix byte for byte
  (`diff` of the two texts prints nothing).
- `forge/tools/other_vendor.py`: 4 lines added, 3 removed, in `write_part` and `session`. No new function, no new
  branch (a count of added lines holding `def`, `if`, `elif`, `else:`, `for`, `while`, `try:` or `except` gives 0),
  no new state. The write path is the one `replace` already was: the first part now goes through it after an
  exclusive empty create.
- `forge/tests/test_other_vendor.py`: one new test of two rows and `capfd` in one test. Test rows are not counted.
- `forge/mechanisms.json`: one word.

Per fix:
- N1 fixed: `write_part`, the file is created empty with `xb` and filled by `replace`.
- N2 fixed: `test_a_write_cut_short_leaves_no_half_answer` (two rows); `capfd` in `test_real_sessions` reads the
  adapter's stderr line.
- N3 fixed: `session`, the price line with `session_files` is published before the kept answer is written.
- N4 fixed: the spec's Exits line, its Exit 5 item and the first-part line (the Lead, c4c35f7e); the mechanism row's
  "about 300 nonblank lines" (the builder, f59d0afa).

By the standing questions:
- Q1 fit to the spec: the three changes are the three lines the spec gained at c4c35f7e, each as written.
- Q2 silent points: one, named by the builder: an answer with no `harness.session_file` gives `session_files: [null]`
  on exit 5. The adapter always names that file on success (`codex_arm.py::document`); the Lead then reads `null` as
  "look in the home". Left as it is.
- Q3 seams: the three files of the node, nothing else.
- Q4 class: N1 is the first-part sibling of the whole-file replace of the first verdict's F1; with it every write of
  the verdict file goes through `replace`. No other writer of that file exists.
- Q5 tests: the new test fails on 542831b9 (`2 failed`, the critic's run); that it kills the two surviving mutants
  is read, not run. 323 test lines to 363 code lines.
- Q6 duplication: none added.
- Q7 code quality: no function grows past 30 lines; `session` complexity 14 of 20.
- Q8 hygiene: LF, no file under `factory/`.
- Q9 ratchets: none raised. CI has not run on this branch (no pull request: the branch is cut from a local main that
  holds other sessions' unpushed commits), so the `tests` job, `crap` and the 10 s of a new test file are owed there.
- Q10 architecture, variety: a write that fails keeps the earlier file whole and the answer named; no unknown passes.
- Q11 role judgment in code: none.
- Q12 one road: unchanged.

Witness of the round (the builder, after its last edit): `python -B -m pytest forge/tests/test_other_vendor.py -q -p
no:cacheprovider -rs` -> `51 passed in 28.63s`, none skipped. The acceptance's own run is in the `accept` line.

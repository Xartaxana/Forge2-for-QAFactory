# Fix round checked inside the border: the board stays true (t-11225CWD, 27.12.2026)

Checked by the Architect (session ca8be048), above the builder's tier. Verdict: `forge/specs/reviews/20261227-board-freshness-code-review.md`
(critic t-11230CWD, `fit_with_fixes`, reviewed head bc12b6255). Fix commit: 78705a11c on `w/t-11225CWD`.
Fix diff `git diff bc12b6255 78705a11c`: 5 files, 10 lines added, 3 removed. Border 0: no new function, branch, state or
write path; one docstring sentence, one table row and five lines of tests, three data texts, one rule line.

## One line a fix

- N1 fixed: `forge/tools/worklist.py`, module docstring, the line of `--probe-action`: the verdict's words, nothing else.
- N2 fixed: `forge/tests/test_worklist.py::test_named_and_left`, the row "taken and freed", word for word.
- N2 fixed: `forge/tests/test_worklist.py::test_named_and_left_in_a_repo_and_names_it`, the five lines, word for word.
- N3 fixed: `forge/mechanisms.json`, row `forge/tools/worklist.py`, `cost`: 58 flags.
- N4 fixed: the same row's `origin` and row K26 of `forge/calibration.md`: W-880CWD beside the date.
- The line of `forge/TESTING.md` fixed: the verdict's line, citing t-11225CWD, in the list of layer-3 functions.

## The standing questions over the fix diff

- Q1 fit to the spec: fit; R5 of the spec holds the same corrected words.
- Q2 silent points: none new; the diff decides nothing.
- Q3 seams: untouched; no line of code changed.
- Q4 class completeness: the number 49 and the bare date stand nowhere else in the five files (grep: one hit each of the new forms, none of "49 flags").
- Q5 tests: two rows added for the two surviving mutants; 35 passed. The mutants were not run again against them: not verified.
- Q6 duplication: none; the row reuses the table's own helpers.
- Q7 code quality: n/a, no code line.
- Q8 line ends: no carriage return in the five committed files (counted by bytes of `git show`).
- Q9 ratchets: none raised; `forge/budgets.json` not in the diff; `size_ratchet.py` exit 0.
- Q10 architecture: unchanged.
- Q11 role judgment in code: unchanged.
- Q12 one road: unchanged.

## Trail

- Read: the whole fix diff; the verdict's Findings.
- Run in the worktree: the narrow test of the dispatch (35 passed, stored by the accept line); `size_ratchet.py`;
  greps of the three data texts; the byte count of carriage returns; the commit message for Cyrillic (none) and its
  `axis 1:` and `tier:` lines.

# L-95 nodes N1 to N3, fix round 1: the Lead's check inside the border (02.12.2026)

Base: the reviewed head c44af02 (verdict `forge/specs/reviews/t-9185-code-held-nodes.md`, N1 to N3 fit_with_fixes); the fix builders started at 50f7135, the same code plus the verdict file and three spec lines. Fix diffs: `git diff 50f7135 98d23f3` (N1, t-9182), `git diff 50f7135 503e3a5` (N2, t-9183), `git diff 50f7135 bba7657` (N3, t-9184).
Border 0 in all three: no new function, branch, state or write path in product code. N1 changes two docstring words of forge/tools/dispatch.py::wide; N2 and N3 touch test files only. N4 (t-9185) holds a logic fix and is outside the border: it goes back to the critic and is not judged here.

## Per fix
- N1-a fixed: forge/tests/test_dispatch_paths.py::test_wide_warning, the first row expects the whole warning line, the verdict's words; forge/tools/dispatch.py::wide's docstring says `L-95 item 1:`.
- N1-b fixed: the directory and no-path rows are one row with two spans; the `::` and three-file rows are one row; 7 rows for the 7 spec rows, both reasons kept.
- N2-a fixed: forge/tests/test_start_tools.py::test_calibration_no_journal_and_render goes through `sst.compose` on a root with no journal folder, the verdict's words; the verdict's `estimate, not verified` held (compose ran on the empty root).
- N2-b fixed: the comment of test_calibration_line is the verdict's `# expected from:` line.
- N3-a fixed: forge/tests/test_token_tools.py, the rename row is a rename into the owns and expects the old path listed, the verdict's row.
- N3-b fixed: the first row is merged into the row with origin/main ahead of local main (now the one row on the accept road) and deleted.
- N3, the Lead's ruling on the verdict's answer (h): only that row runs `journal.main --event accept`; the other rows call `journal.owns_line` in process. The node's target fell from 116 s to 10 s (the builder's run: 8 passed in 9.84 s).

## The critic's standing questions on the fix diffs
- seams and readers: no product symbol changed; the tests' helpers `owns_repo` and `cal_line` are read only by their own rows.
- architecture: nothing moved; one accept road and one in-process road for the owns line, as the verdict proposed.
- variety: the no-journal case now reaches the code through compose; the git-failure row still says `not judged`.
- one road: no branch on a language, project or case.
- duplication: the two N1 merges and the N3 merge remove repeated rows; none added.
- code quality: the first row of test_wide_warning is one long line (the whole warning text); it is the pinned value.
- tests, killing power: N2-a proved by the Lead on a scratch copy (compose passing True for `found`: `test_calibration_no_journal_and_render` 1 failed in 0.65s); N3-a proved by the builder on a scratch copy (`--no-renames` dropped: 1 failed, `nothing beyond the owns`); N1-a pins the words a mutant would drop.
- tests, source of the expected value: the spec's 2.1, 2.2 and 2.3 lines, named in each table's `expected from:` comment.
- tests, a row per behaviour: N1 7 rows, N2 8, N3 5 (accept road, owned directory and ` (new)`, rename into the owns, no prepare line, git failure).
- class completeness: the same weakness (a row that cannot fail for its reason) was looked for by the critic's four probes, one per node; no other found.
- judgment in code: none.
- hygiene: no owner-word id in a comment or docstring; no text with a backslash written through a shell.

## Named, not fixed here
- forge/TESTING.md rule 5 (no more test lines than code lines), by `git diff --numstat origin/main...HEAD` on the converged branch after this round: N1 21 test lines against 20 code lines, N2 33 against 32, N3 52 against 33. N3's excess is the helper that builds a real git repository (24 lines); two N3 rows are reported as not written, as the rule says: `owns written as a string` and `no branch`. Decided by the Lead until the owner's word: the five remaining N3 rows stay, because the alternative (no real repository) loses the check of `--no-renames` and of the three-dot base that the verdict asked for; it is on the owner's list.
- The N2 fix builder did not run the mutant its dispatch named; the Lead ran it (above). The N1 fix builder did not run `refs.py check`; the Lead runs it on the converged branch.

## N4 (t-9185), three rounds
- Round 1 (0f83778): N4-a is a logic fix (a JSON `null` file and a file deleted at HEAD are judged as such), N4-b one git world. Outside the border: it went to the critic, not to the Lead.
- Round 2 (d3c05bc, one tier up after the second reject): the test rows 3 and 10 of spec 2.4, dropped by the first fix builder, restored in place.
- Re-review (`forge/specs/reviews/t-9185-code-held-nodes-r2.md`, head d3c05bc): fit_with_fixes, one finding N4-c, no logic; N4-a and N4-b answered as done; the fix diff holds nothing beyond the prescribed fixes.
- Round 3 (e85d20d), checked by the Lead inside the border, base 8f38c6a: `git diff --numstat 8f38c6a..e85d20d` prints `1 1 forge/tests/test_budgets.py`; border 0 (no product file touched).
- N4-c fixed: forge/tests/test_budgets.py::test_mechanism_rows, the row `(0, 0, 0, "mechanism rows: 0 of")` on the existing last line, the verdict's words.
- Standing questions on that diff: no symbol, seam or reader changed; one row for one behaviour (spec 2.4 row 8, second half: no file at either rev and no new item is exit 0 with the count line); the expected value is the spec's; killing power proved by the builder on a scratch copy (the verdict's mutant `gone = g_now is None` in size_ratchet.py::owed: 1 failed, `mechanism::forge/mechanisms.json deleted at HEAD`); no duplication, no judgment in code, no owner-word id in a comment.
- Rule 5 for N4, by `git diff --numstat origin/main...HEAD` on the converged branch: 30 added test lines (forge/tests/test_budgets.py) against 40 added code lines (forge/tools/size_ratchet.py); inside the rule.
- Count: three fix rounds of the card's ceiling of four; the third reject was converging.

## Witness
The narrow target of each task in its own tree: stored by the four accept lines.

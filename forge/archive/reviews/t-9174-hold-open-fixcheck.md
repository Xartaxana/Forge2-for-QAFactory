# t-9174 fix round 2: the Lead's check inside the border (02.12.2026)

Base: the reviewed head 5fb3b35 (verdict `forge/specs/reviews/t-9174-hold-open-r2.md`, fit_with_fixes, findings N1 and N2). Fix diff: `git diff 5fb3b35 86c31e5`, two files, forge/tools/dispatch.py 5 lines changed (net 0), forge/tests/test_dispatch_paths.py 2 lines.
Border 0: no new function, branch, state or write path. One condition gained an operand (`or why == "git exit 1"`), one call lost an argument, one tuple label and two docstrings changed.

## Per fix
- N1 (i) fixed: forge/tools/dispatch.py::in_main docstring, the verdict's words.
- N1 (ii) fixed: forge/tools/dispatch.py::held_by docstring, the verdict's words.
- N1 (iii) fixed: held_by passes `("closed", closed)`; judge_held reads the label only as `== "open"`.
- N2 fixed: in_main's first git call has no `ok=(0, 1)`; an absent ref (`git exit 1`) and a root with no repository read as free, any other failure is the reason text. The row `{"branch": "broken-ref"}` was red before the code (no note) and is green after.

## The critic's standing questions on the fix diff
- seams and readers: the readers of the `held:` line (three rows of forge/tests/test_token_tools.py) key on `(open)`, untouched by this diff.
- architecture: one reader of the branch state (in_main); no second one added.
- variety: an unreadable ref is now said as an unknown; no unknown stops a stage.
- one road: no branch on a language, project or case.
- duplication: the reason text is built in in_main only, as before.
- code quality: in_main keeps its shape, 8 statements; the condition line is long but single.
- tests, killing power: the new row fails without the fix (the builder saw 1 failed, 23 passed).
- tests, source of the expected value: the second verdict's N2, named in the row's comment by its meaning.
- tests, a row per behaviour: absent ref (the `{}` row), merged, ahead, trunk, broken ref: one row each, no duplicate.
- class completeness: the other `ok=(0, 1)` callers in forge/tools: none (the builder's search, with its control).
- judgment in code: none moved; the note informs, the Lead decides.
- hygiene: CRLF kept; no owner-word id in a comment or docstring; no text with a backslash added.

## Left for the convergence commit (the Lead's own paths)
- forge/specs/20261126-forge2-light-factory-spec-part9.md, item (e), still says that a closed task not in main holds a path; both verdicts name it. It is a spec file outside the node's owns.

## Witness
`python -B -m pytest forge/tests/test_dispatch_paths.py -q` in the task's tree: stored by the accept line.

# t-10927EVD: re-review of bd623bad against H1 and H2 of t-10926EVD

Reviewed: `git show bd623bad` in /home/user/wt/L-634EVD, clean before and after.

## Verdict lines

- **whole fix diff: fit_with_fixes** -- nothing blocks the merge; one new small fix (H3)
- H1 (hand line beside the hook's line): fit -- closed, does not block
- H2 (refused reject on a cut journal): fit -- closed, does not block
- order of `vet_reject` in `judge`: fit -- only the refused reject changes
- tests: fit -- 70 passed; each finding has its rows; no duplicate row; H3 needs one more row
- class completeness: axis 1 walked: hook and hand line in both orders, handles known, new and absent, the same role and another role between
- DUPLICATION AND CONSISTENCY: none found: read `scan`, `states`, `last_close` and `open_rejects` beside the new `open_dispatch`; none keeps handles
- CODE QUALITY: one finding, H3 (the docstring says more than the code does)
- one road, VARIETY: fit -- nothing new is refused
- factory node: n/a -- nothing under `factory/`
- architecture: fit -- `journal.py` stays the one writer; no AR-n named, none found broken
- probe: none -- the dispatch asks for no probe

## Finding

**H3. Does not block; fix before merge. `forge/tools/journal.py:759`, `repeat_line`.**
Surface: how the second line of one launch is recognised.

Input: `role:builder handle:a`, then `role:designer handle:b`, then `role:builder handle:a` again, with no close between. Output: the hint. The docstring promises silence for "a known handle", and 2a015603 was silent when the last open line had the same handle and another role. The role test now applies to known handles too; it is needed only for a line with no handle.

The real journal has no such case: 26 known-handle lines, none with another role last.

Fix:

```python
    new = set(HANDLE.findall(note))
    twice = new <= handles if new else handles and ROLE_NOTE.match(note).group(1) == role
```

Add the row `(["B:a", "D:b"], "B:a", False)`. Tried in a scratch copy: the row fails on bd623bad and passes with the fix, the other rows of that test still pass, and the journal replay stays at 20.

## Edges

All seven rows of the edge table give the result of its "with H1" column. The row "A, B, then A again" holds when A and B have the same role; H3 is the other case.

## Order in `judge`

I ran `judge` of 2a015603 and of bd623bad on the same entries, whole and cut:

| line | change |
|---|---|
| accept | none |
| dispatch | none |
| late reject, written | none |
| tooling reject | none |
| refused second reject, cut journal | the warning now comes before the refusal |

## Trail

- `python -B -m pytest forge/tests/test_journal_dispatch.py -q -p no:cacheprovider` in /home/user/wt/L-634EVD -> `70 passed in 9.02s`
- Replay of the real journal, read only: 20 hints, all with a new handle. "34 of them" in `forge/mechanisms.json` agrees: 26 known-handle lines plus the 8 hand lines of the previous verdict.
- The scratch copy holds only `forge/`, so 5 rows of `test_accept_scans_the_task_branch_for_secrets` fail there, the same 5 with and without the H3 fix.
- Scripts and copies: /tmp/claude-0/s/687701159048/scratchpad/t-10927EVD-1 (`chk.py`, `kr.py`, `ord.py`, `base`, `fix`). No line was written to the real journal.
- Not checked: CI of bd623bad, Windows, complexity (the Lead's numbers were taken as given).

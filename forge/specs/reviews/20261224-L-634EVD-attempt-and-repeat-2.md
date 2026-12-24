# t-10926EVD: re-review of 2a015603 against G1 and G2 of t-10925EVD

Reviewed: `git show 2a015603` in /home/user/wt/L-634EVD, clean before and after.

## Verdict lines

- **whole fix diff: fit_with_fixes** -- nothing blocks; two small fixes for this round (H1, H2)
- G1 (one launch written twice): fit_with_fixes -- closed when the second line has the same handle; still open when the hand line has no handle (H1)
- G2 (reject on a cut journal): fit_with_fixes -- closed for a reject that is written; a refused reject is still silent (H2)
- tests: fit -- 101 passed; each finding has its row; no duplicate row; H1 needs one more row
- class completeness: axis 1 walked: the hook line and the hand line, in both orders, with and without a handle
- DUPLICATION AND CONSISTENCY: none found: read `scan`, `ROLE_NOTE`, `dispatch_note` and the new `HANDLE` in `journal.py`
- CODE QUALITY: none found: complexity re-measured: 18 and 18, limit 20
- one road, VARIETY: fit -- both roads go through `judge`; nothing new is refused
- factory node: n/a -- nothing under `factory/`
- architecture: fit -- `journal.py` stays the one writer; no AR-n named, none found broken
- probe: none -- the dispatch asks for no probe

## Findings

**H1. Does not block; fix before merge. `forge/tools/journal.py:752`, `repeat_line`.**
Surface: how the second line of one launch is recognised.

Input: the hook writes `role:builder handle:ab12`, then the Lead writes `role:builder node: x` by hand. Output: the hint, which again tells the Lead to write a reject of work nobody returned.

My first verdict missed this: I read the remaining 28 hints as real repeats. Replaying the journal, 8 of those 28 are a hand line with no handle, 0 to 8 s after the hook's line. The other 20 carry a new handle, and the shortest gap is 138 s.

Fix: also print nothing when the new line has no handle, the open line has one, and the role is the same. A real second launch still gets the hint on the hook's own line. On a host without the hook neither line has a handle, so the hint stays.

In the same edit, keep the handles of all open dispatches, not only the last. Now A, B, then A again prints the hint. No such case is in the journal.

Tried in a scratch copy: 20 hints remain, all with a new handle; the two DoD files pass (101). The body tried:

```python
            live = (m.group(1), (live[1] if live else []) + o["note"].split()) if m and m.group(1) != "critic" else live
    new = HANDLE.search(note)
    same = live and (new[0] in live[1] if new else note.split()[0] in live[1] and any(map(HANDLE.match, live[1])))
    return REPEAT_LINE % (a.task, live[0], a.task) if live and not same else ""
```

Complexity of this form is 20 by `crap_ratchet.function_rows`, exactly at the limit, so any uncovered line would turn the `crap` job red. Moving the `same` test into a small function of its own avoids that.

Add one row: an open line with a handle, then a hand line of the same role with none, no hint. In `forge/mechanisms.json` "26 of them one launch written twice" becomes 34 of the 54.

**H2. Does not block; fix before merge. `forge/tools/journal.py:784`, `judge`.**
Surface: an unreadable journal line. `vet_reject` runs before the warning is printed, so a refusal leaves first.

Input: a reject, then a cut-off `escalated` line, then a reject with note `n`. Output: "a second non-tooling reject ... nothing written", exit 2, with no word that a line could not be read. The lost line is what would have reset the count. A refused dispatch does print the warning.

Fix: move `vet_reject(a, entries)` below the `print`. Tried in the same copy: the warning is printed, then the refusal.

## Edges

| edge | now | with H1 |
|---|---|---|
| same handle again | no hint | no hint |
| hook line, then hand line with no handle | hint (wrong) | no hint |
| hand line with no handle, then the hook line | hint | hint |
| new handle is a prefix of the old one, or the reverse | hint (right) | hint |
| A, B, then A again | hint (wrong) | no hint |
| A, critic, then A again | no hint | no hint |
| `handle:a,` against `handle:a` | hint | hint |

Third row: the two journal cases of this order are 640 s and 1594 s apart, so they are not one launch. No fix asked for it or for the comma.

## Trail

- `python -B -m pytest forge/tests/test_dispatch_line.py forge/tests/test_journal_dispatch.py -q -p no:cacheprovider` in /home/user/wt/L-634EVD -> `101 passed in 13.55s`
- Replay of the real journal, read only: 28 hints on `role:` lines (18 new handle after a handle, 2 new handle after none, 8 no handle after a handle); same-handle lines are silent, which is the positive control.
- Scripts and the tried copy: /tmp/claude-0/s/687701159048/scratchpad/t-10926EVD-1 (`chk.py`, `cnt.py`, `g2.py`, `p.py`, `fix`). No line was written to the real journal.
- Not checked: CI of 2a015603, Windows.

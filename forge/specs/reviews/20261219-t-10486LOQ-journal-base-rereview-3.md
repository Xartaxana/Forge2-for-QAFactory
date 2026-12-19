# Re-review 3 (t-10515LOQ): L-445PGG fix round 4, w/t-10486LOQ 91a9f169..56b1ec3e

L-445PGG own tip without a named ref (F1 of re-review-2): fit -- cut_point (journal.py:530-537) now returns the own-tip reason in two cases: when the creation subject's ref ends in `/w/<task>`, as before, or when the creation sha equals one `rev-parse --verify -q refs/remotes/origin/w/<task>`. The check is equality only, with no ancestry test. A missing remote ref gives rc 1 and empty stdout, which matches no sha, so the card's case is unchanged (walk W-d). The `Created from HEAD` and `Created from <sha>` shapes both fall back to origin/main with the own-tip reason (row 5; walk W-a). This matches brief r4 edge F1 as written.
tests (Q5): fit -- the diff adds one row, `own tip via HEAD`, to the existing four-row table. That table is still one world per row and one parametrised table. Its expected value is the shared OWN_TIP constant, sourced from brief r4 edge F1. It duplicates no row: the named `own tip` row creates the branch by `git branch w/t-1 refs/remotes/origin/w/t-1`, a different subject and a different branch of the code. The `<sha>` shape takes the same code path as the HEAD row, so it needs no row. I checked the red-before (builder: 1 failed on 91a9f169) by trace. On the old code, `Created from HEAD` does not end in `/w/t-1`, merge-base says the tip contains itself, so the cut point is the tip and the line reads `no changed path`. The `startswith("owns check against origin/main (...")` assert therefore fails, so the red-before is a real red, not one at import.
DUPLICATION AND CONSISTENCY: fit -- none found. I grepped `rev-parse", "--verify` over forge/tools: the new call at journal.py:535 goes through the one runner, git_rc, like its neighbour journal.py:551. A grep of `Created from|endswith\("/w/"` over forge/tools and forge/hooks finds only cut_point (positive control: the grep hits journal.py:528/533). The diff touches no tokenizer, refusal-text builder or path resolver.
CODE QUALITY: fit -- cut_point is 28 lines (journal.py:517-544) with at most 1 nesting level, and it has no dead branch. `own` holds either a ref name or None, and the message reads it. The `why` from the rev-parse call is dropped on purpose: see VARIETY.
VARIETY: fit -- an unknown creation subject still falls back to origin/main and says why. A failure of the new rev-parse (git_rc returns None: a timeout, or an exit other than 0 or 1) reads as "no remote tip" and moves on to the existing merge-base call. That call goes to the same git in the same tree and has its own `cannot say` exit, and the whole result is only a warning line, so no stage stops on it.
one road: fit -- no language, project or case branch. cut_point has one reader, changed().
factory node: n/a -- forge/tools/journal.py is a forge tool, not a factory node.
AR-n naming: fit -- commit 56b1ec3e names AR-9 (the accept owns check seam). This closes the AR-n note of re-review-2.
seams: fit -- the change is local to cut_point. Its return shape (sha, why) and its one reader are unchanged.
ratchets: none raised or added in the diff.
hygiene: fit -- the file has no CRLF before or after the diff (grep -c of `\r` is 0 on both files and on the 91a9f169 copy of journal.py).
class completeness: I walked the creation-subject surface after the fix in scratch repos built with the test's own cut_repo. W-a `Created from <sha>` on the own tip: caught. W-b HEAD shape, then a new commit and a move of origin/w/t-1: this reads as a real cut point at the old tip and lists only fix2.py. The named shape (W-b2) still goes to origin/main and also lists piece.py. Both outputs are loud, not silent: equality ends once the remote moves, and the line then lists the round's own commits. W-c card case, where w/t-1 was pushed empty at its creation from the piece: equality holds, so it falls back to origin/main with the own-tip reason and lists piece.py. That is loud, and no forge tool pushes a task branch at creation (grep `push` over forge/tools and forge/hooks: no git push call). W-d card case with no remote ref: unchanged. The remote is hard-coded as `origin`, the same as origin/main throughout journal.py. No finding is left in this class.
probe: none -- forge/tools/mutate_once.py is Go-only on this branch (its docstring: "Run one manual Go mutant", L-154), so there is no Python runner with `--root`.

## Findings
none.

## Seam and class notes
- Equality is a snapshot of refs/remotes/origin/w/<task> at accept time. If that remote ref has moved past the creation sha, a HEAD/sha recreation counts as cut at the old tip (W-b). The line it gives is truthful and not silent, and it is the choice the spec made ("equality only"). This is not a finding.

## Spot-checks
- Builder's red-before (1 failed on 91a9f169): consistent by trace (see tests line). I did not re-run it: that is the builder's layer.
- "a missing remote ref changes nothing": verified. In walk W-d the card case keeps `owns check against its cut point 7d7486467: nothing beyond the owns`, and the unchanged row 1 passes.
- "Created from <sha> read, not walked" (builder): I walked it as W-a, and it is caught.

## Trail
- Read: brief c16; re-review-2 lines F1, AR-n, class completeness (main checkout forge/specs/reviews/20261219-t-10486LOQ-journal-base-rereview-2.md); `git diff 91a9f169..56b1ec3e` (2 files, +15/-7); commit message of 56b1ec3e; journal.py:209-221 (git_rc) and :500-560 (cut_point, changed); test_journal_dispatch.py:1-90.
- `git status --porcelain` in /home/user/wt/t-10486LOQ: empty.
- Control: `python -B -m pytest forge/tests/test_journal_dispatch.py -q -k 'cut or reflog or owns'` -> `6 passed, 2 deselected in 2.22s`.
- Walks: scratchpad t-10515LOQ-1/walk.py, which imports journal and cut_repo from the review tree and builds its repos under the scratchpad. Output:
  - `sha | branch: Created from 3b8a71b6... | w/t-1 was created from its own tip refs/remotes/origin/w/t-1, not cut | owns check against origin/main (...): ... piece.py`
  - `push | branch: Created from HEAD | cut | owns check against its cut point 3b8a71b6c: ... fix2.py, logs/journal/o.jsonl`
  - `pushnamed | branch: Created from refs/remotes/origin/w/t-1 | ...own tip... | owns check against origin/main (...): ... fix2.py, logs/journal/o.jsonl, piece.py`
  - `empty | branch: Created from HEAD | ...own tip... | owns check against origin/main (...): ... logs/journal/o.jsonl, piece.py`
  - `card | branch: Created from HEAD | cut | owns check against its cut point 7d7486467: nothing beyond the owns`
  - (o.jsonl in these lists comes from my walk's `add -A`, not from the code.)
- Greps: `rev-parse", "--verify` over forge/tools/*.py (7 hits; journal.py:535 and :551 both use git_rc/git_text); `Created from|endswith("/w/"` over forge/tools and forge/hooks (journal.py only); `push` over forge/tools and forge/hooks (20 lines, none of them a git push of a task branch); `\r` count 0 in both files and in 91a9f169:journal.py.

# The local default base is the merge base (L-654BVV)

Drafted by the coordinator of tools round 3 (an Architect session, 25.12.2026) below the designer threshold of its
logic (one value changes in two places); `dispatch_skipped` is journaled for the file count. A spec that changes the
meaning of a base: read by a critic as a plan before the builder.

## 1. The defect and its measurement

A base check compares the head with a base commit: "did this branch lose a work-list entry, grow a ratchet, drop a
built CI row". Off Actions, when no base is given, the base is the TIP of `origin/main` as last fetched
(`forge/tools/ci.py::default_base`), and the pre-push `ci` step passes that same tip as `--base`
(`forge/hooks/git/pre-push::push_base`). For a branch behind `main` the range tip..head then holds main's newer
commits backwards: main's progress reads as the branch's loss.

Measured on real data, one command each, in a detached worktree at 10403a39 (two merges behind the tip 1a9a0474,
no change of its own):

- `python -B forge/tools/ci.py --local --only worklist --head HEAD`: `base: 1a9a0474... (origin/main as last fetched;
  no --base given)`, `red: L-620IQC: history lost an entry of the base's`, the door line, `FAIL worklist (exit 1)`.
- the same with `--base $(git merge-base origin/main HEAD)`: `ok   worklist`.

The tip is wrong in the other direction too: where main raised a counted value from 5 to 7 and the branch from 5 to 6
with no raise line, tip (7) against head (6) reads green. The tip compares two unmerged trees; it is neither "what
this branch changed" nor "what main becomes after the merge".

## 2. The change

The default base of a local run, and the base the pre-push `ci` step passes, become the merge base of `origin/main`
(as last fetched) and the judged head: the range holds the branch's own commits and nothing else.

Invariant: the base a local run resolves by itself is an ancestor of the judged head, or the tip when git names no
merge base. Direction of error: a local base check may read green where the merged result would be red (two branches
whose sums cross a ceiling, the same new id on both sides); it never reads red for a change the branch did not make.
The strict judgment stays where it is exact: CI on a pull request runs on the merge commit against the pull request's
base, and `all-green` is required on `main`. Nothing on Actions changes, and nothing changes for a base a caller names.

### N1. Builder card

owns: `forge/tools/ci.py`, `forge/hooks/git/pre-push`, `forge/tests/test_ratchets.py`, `forge/tests/test_hooks.py`

Step 1, `forge/tools/ci.py`: a new function beside `default_base`:

```python
def branch_base(tip, head=None, root=None):
    """The merge base of tip and head (HEAD when none): what a branch changed is judged from where it left the base
    (L-654BVV: against the tip, a branch behind main read main's newer entries as its own losses). The tip itself when
    git names no merge base (unrelated histories, a shallow clone, a head that is no commit): today's value."""
    return out_of(git("merge-base", tip, head or "HEAD", root=root)) or tip
```

`default_base(root=None, head=None)`: after the tip `sha` resolves, `base = branch_base(sha, head, root)`. When
`base == sha` the note stays byte for byte as today. Otherwise the note is
`"base: %s (merge-base of the head and origin/main as last fetched, %s; no --base given)" % (base, sha)`.
`base_for` passes `a.head`. The unresolved branch and the Actions branch are untouched.

Step 2, `forge/hooks/git/pre-push`: `push_base(root, head=None)` returns
`HIO.tool_module("ci").branch_base(<the peeled tip>, head, root)`, still None when the ref does not resolve.
`step_ci` calls it with no head for the clean checkout (ci.py judges that checkout's HEAD) and, on the dirty road,
once per pushed sha, `push_base(root, sha)`, inside the loop. The docstring of `push_base` says so in one line.

Step 3: `ratchets.base_of` is not edited: it calls `default_base(root)` and gets the merge base with that root's HEAD.

Not touched: `resolve_base`, `BASE_DOOR` (it stays true for a base a caller names), `DEFAULT_REF`, the workflow,
`forge/ci-jobs.json`, every tool that reads `ratchets.base_of`.

## 3. Readers

`default_base` is read by `ci.py::base_for` and `ratchets.py::base_of`; `base_of` by `carry.py` (2), `landing.py`,
`refs.py` (2), `rule_cuts.py`, `size_ratchet.py`, `suppress_ratchet.py`, `measure/tools/price.py`
(`git grep -n "default_base\|base_of(" origin/main -- forge/ measure/`, 21 hits with tests). Each compares the head
with the base it is given; none needs the tip as such. `landing.py::judge` takes its own merge base of the base and
the head, which is the same commit after the change. `push_base` is read by `step_ci` only.

## 4. Edges

| # | edge | behaviour | invariant |
|---|---|---|---|
| E1 | head is the tip | base = tip, the old note | nothing changes on an up-to-date checkout |
| E2 | head is ahead of the tip (the common branch) | merge base = tip, the old note | as today |
| E3 | head has diverged or is behind with its own commits | base = merge base, the new note names both shas | only the branch's commits are judged |
| E4 | head is an ancestor of the tip (an old checkout, no own commit) | base = head, an empty range, the checks read no change | a tree that changed nothing is not red |
| E5 | no merge base (unrelated histories, a shallow clone) | base = tip, the old note | no new world: today's verdict |
| E6 | `DEFAULT_REF` does not resolve | `(None, "base: none -- ...")` as today | a base is never invented |
| E7 | on Actions | `(None, None)` as today | the workflow passes its own base |
| E8 | `--base` or `FORGE_BASE` given | used as given, behind or not; the door line still explains a red | a named base is the caller's |
| E9 | `--head X` given to ci.py | the merge base of the tip and X | the judged head, not the checkout's |
| E10 | pre-push, clean checkout | `--base` = merge base of the tip and HEAD | the push is judged as the local run is |
| E11 | pre-push, dirty main checkout, two pushed shas | each sha gets its own merge base | one base per judged head |
| E12 | pre-push, the ref does not resolve | None, no `--base`, as today | as today |
| E13 | main was merged into the branch | merge base = tip | as today |

## 5. Tests (strongest first; forge/TESTING.md item 5 holds: whole rows top-down to the count)

- T1 `test_ratchets.py`, a row of `test_ci_default_base` or a test beside it (the defect row, red before): in
  `ci_repo`, `DEFAULT_REF` is a commit `c2` that is NOT an ancestor of HEAD and whose merge base with HEAD is `c1`;
  the job receives `FORGE_BASE == c1` and the output holds the new note with both shas. (E3)
- T2 `test_ratchets.py`: `ci.branch_base` returns the tip for a head that is no commit and for unrelated histories
  (E5), and the head itself when the head is an ancestor of the tip (E4).
- T3 `test_hooks.py`, beside the existing pre-push ci tests: a push from a branch behind the tip passes `--base`
  equal to the merge base (read from the child's argv or from a job that prints `FORGE_BASE`). (E10)
- The existing rows of `test_default_base`, `test_ci_default_base`, `test_ci_check_and_matrix_default` stay green
  unedited: their `DEFAULT_REF` is an ancestor of HEAD (E2), the note is byte-equal.

## 6. DoD

1. `python -B -m pytest -q -p no:cacheprovider forge/tests/test_ratchets.py -k "default_base or branch_base or ci_"` green
2. `python -B -m pytest -q -p no:cacheprovider forge/tests/test_hooks.py -k "pre_push"` green
3. In a detached scratch worktree two merges behind `origin/main` with the branch's `ci.py` copied in:
   `python -B forge/tools/ci.py --local --only worklist --head HEAD` exits 0 and prints the new note (the measurement
   of section 1, now green)
4. `python -B forge/tools/ci.py --local --head HEAD` exit 0 after the commit

## 7. Not proven, residuals

- The owner's Windows computer: git's `merge-base` behaves the same there; not run.
- A local run no longer sees a clash between the branch and main's newer commits. It never saw it reliably; CI on
  the merge commit does. The door line's advice (merge the base in) still holds for a named base.

## 8. Order

`forge/tools/ci.py` and `forge/tests/test_ratchets.py` are edited by card t-11043BVV (pull request 228), and
`forge/hooks/git/pre-push` and `forge/tests/test_hooks.py` by card t-11044BVV: N1 starts after both are accepted,
in a worktree cut from `origin/main`, in other functions of those files (`default_base`, `base_for`, `push_base`,
`step_ci`).

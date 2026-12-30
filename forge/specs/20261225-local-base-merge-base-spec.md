# The local default base is the merge base (L-654BVV)

Drafted by the coordinator of tools round 3 (an Architect session, 25.12.2026) below the designer threshold of its
logic; `dispatch_skipped` is journaled for the file count. A spec that changes the meaning of a base: read by a
critic as a plan before the builder. Revision 2: the plan review t-11046BVV (`blocker`, failure_class spec, one
blocking finding F1; `forge/specs/reviews/20261225-local-base-plan-review.md`) is applied, F1 to F9, with the critic's
replacement texts; the critic built F1 and F3 and ran them green, and says no redesign is needed.

## 1. The defect and its measurement

A base check compares the head with a base commit: "did this branch lose a work-list entry, grow a ratchet, drop a
built CI row". Off Actions, when no base is given, the base is the TIP of `origin/main` as last fetched
(`forge/tools/ci.py::default_base`), and the pre-push `ci` step passes that same tip as `--base`
(`forge/hooks/git/pre-push::push_base`). For a branch behind `main` the range tip..head then holds main's newer
commits backwards: main's progress reads as the branch's loss.

Measured on real data, in a detached worktree at 10403a39 (two merges behind the tip 1a9a0474, no change of its own):

- `python -B forge/tools/ci.py --local --only worklist --head HEAD`: `base: 1a9a0474... (origin/main as last fetched;
  no --base given)`, `red: L-620IQC: history lost an entry of the base's`, the door line, `FAIL worklist (exit 1)`.
- the same with `--base $(git merge-base origin/main HEAD)`: `ok   worklist`.

The plan review reproduced it and widened it: the eight base jobs on 18 real origin branches behind the tip are red
against the tip on all 18 and green against the merge base on all 18.

The tip was not chosen on purpose: the L-461WAS draft lists it under small choices of no design weight, and its
ruling R6 accepted the false red with "merge origin/main" as the remedy.

## 2. The change

The default base of a local run, and the base the pre-push `ci` step passes, become the merge base of `origin/main`
(as last fetched) and the judged head: the range holds the branch's own commits; where the histories crossed (several
merge bases) git names one of them, and the range may also hold commits main already has, whose own raise lines are in
it too.

Invariant: the base a local run resolves by itself is an ancestor of the judged head, or the tip when git names no
merge base. Direction of error: a local base check may read green where the merged result would be red (two branches
whose sums cross a ceiling, the same new id on both sides); it never reads red for a change the branch did not make,
except where git names no merge base (E5), or `--head` names a commit other than the checkout, whose tree the jobs
read (as today). The strict judgment stays where it is exact: CI on a pull request runs on the merge commit against
the pull request's base, and `all-green` is required on `main`. Nothing on Actions changes, and nothing changes for a
base a caller names.

### N1. Builder card

owns: `forge/tools/ci.py`, `forge/tools/ratchets.py`, `forge/tools/landing.py`, `forge/hooks/git/pre-push`,
`forge/tests/test_ratchets.py`, `forge/tests/test_hooks.py`, `forge/tests/test_landing.py`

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
`base_for` passes `a.head`. The unresolved branch and the Actions branch are untouched. The module docstring, the
`DEFAULT_REF` comment and the `default_base` docstring say: the merge base of origin/main and the head.

The door line names both cases, since it is printed on the default and pre-push roads too, where the base is now an
ancestor of the head:

```python
BASE_DOOR = ("door: against a base this branch does not hold (a --base you named, a pull request's), merge the base in (git fetch origin, "
             "then git merge origin/main), then push; a finding against a base the branch holds, or one that stays after the merge, is real")
```

Tests compare with the constant, not its text: test_ratchets, test_refs, test_carry, test_landing and test_score stay
green unedited (run by the plan review).

Step 2, `forge/hooks/git/pre-push`: `push_base(root, head=None)` returns
`HIO.tool_module("ci").branch_base(<the peeled tip>, head, root)`, still None when the ref does not resolve (`peel`
returns None there without raising: test it before the call). `step_ci` calls it with no head for the clean checkout
(ci.py judges that checkout's HEAD) and, on the dirty road, once per pushed sha, `push_base(root, sha)`, inside the
loop. The docstring of `push_base` says so in one line.

Step 3: `ratchets.base_of(root, arg, head=None)` passes `head` to `default_base(root, head)`; `landing.py::judge`
calls `ratchets.base_of(root, base, head)`, since it judges its own `--head`. The other callers judge the root's HEAD
or its working tree and stay as they are. (F1 of the plan review: without this, `landing.py --head X` in a checkout
older than X's fork point goes from green to a false red.)

Not touched: `resolve_base`, `DEFAULT_REF`'s value, the workflow, `forge/ci-jobs.json`, every other tool that reads
`ratchets.base_of`.

## 3. Readers

`default_base` is read by `ci.py::base_for` and `ratchets.py::base_of`; `base_of` by `ratchets.py::judge` (the shared
driver of the ratchets), `carry.py` (2), `landing.py`, `refs.py` (2), `rule_cuts.py`, `size_ratchet.py`,
`suppress_ratchet.py`, `measure/tools/price.py`
(`git grep -n "default_base\|base_of(" origin/main -- forge/ measure/`). Each compares the head with the base it is
given; none needs the tip as such (one line per reader in the plan review). `landing.py::judge` takes its own merge
base of the base and its `--head`; it is the same commit once `base_of` receives that head (Step 3). `push_base` is
read by `step_ci` only.

## 4. Edges

| # | edge | behaviour | invariant |
|---|---|---|---|
| E1 | head is the tip | base = tip, the old note | nothing changes on an up-to-date checkout |
| E2 | head is ahead of the tip (the common branch) | merge base = tip, the old note | as today |
| E3 | head has diverged or is behind with its own commits | base = merge base, the new note names both shas | the branch's commits are judged, not main's newer ones |
| E4 | head is an ancestor of the tip (an old checkout, no own commit) | base = head, an empty range, the checks read no change | a tree that changed nothing is not red (uncommitted changes are still judged by the tree jobs) |
| E5 | no merge base (unrelated histories, a shallow clone) | base = tip, the old note | no new world: today's verdict |
| E6 | `DEFAULT_REF` does not resolve | `(None, "base: none -- ...")` as today | a base is never invented |
| E7 | on Actions | `(None, None)` as today | the workflow passes its own base |
| E8 | `--base` given, or `FORGE_BASE` given to a tool run by itself | used as given, behind or not; the door line explains a red | a named base is the caller's |
| E9 | `--head X` given to ci.py or landing.py | the merge base of the tip and X | the base follows the named head; tree jobs still read the checkout |
| E10 | pre-push, clean checkout | `--base` = merge base of the tip and HEAD | the push is judged as the local run is |
| E11 | pre-push, dirty main checkout, two pushed shas | each sha gets its own merge base | one base per judged head |
| E12 | pre-push, the ref does not resolve | None, no `--base`, as today | as today |
| E13 | main was merged into the branch | merge base = tip | as today |

## 5. Tests (strongest first)

forge/TESTING.md item 5 holds: the plan review's build of Steps 1 to 3 with the new door is 22 added code lines, so
the branch carries at most that many test lines plus the docstring lines the builder adds. Whole rows, top-down, to
the count; a row that does not fit is reported `tests not written: <row> -- over budget`, never squeezed in. Use the
existing fixtures (`repo`, `ci_repo`, the pre-push helpers) and write compactly.

- T1 `test_ratchets.py`, red before: `d` is made by `git commit-tree <c1>^{tree} -p <c1>` (HEAD does not move) and is
  `DEFAULT_REF`. `ci.py` with no `--head` gives the job `FORGE_BASE == c1`; with `--head c0` it gives `c0`; the
  output holds the new note with both shas. (E3, E4, E9)
- T3 `test_hooks.py`: two branches cut from different commits of main, both behind the tip, `b1` checked out. A clean
  push of `b1` gives the job `b1`'s merge base; a push of both from a dirty main checkout gives each job its own.
  (E10, E11)
- T4 `test_landing.py`: main holds a merge that lost a file, the root's HEAD stands before it, the head is cut from
  the tip with one own commit; `--head <that head>` with no base is exit 0. (Step 3; green on the old code, it guards
  the new one)
- T2 `test_ratchets.py`, through `ratchets.base_of`: `DEFAULT_REF` is a commit with no parent, made the same way; the
  base is that commit and the note is the old one. (E5)
- The existing rows of `test_default_base`, `test_ci_default_base`, `test_ci_check_and_matrix_default` and
  `test_pre_push_ci_without_origin_main_runs_with_no_base` stay green unedited.

T1 and T2 were run as written on the plan review's build: 3 rows green; on the old code both T1 rows fail.

## 6. DoD

1. `python -B -m pytest -q -p no:cacheprovider forge/tests/test_ratchets.py -k "default_base or branch_base or ci_"` green
2. `python -B -m pytest -q -p no:cacheprovider forge/tests/test_hooks.py -k "pre_push"` green
3. `python -B -m pytest -q -p no:cacheprovider forge/tests/test_landing.py forge/tests/test_refs.py -k "landing or base or door"` green
4. In a detached scratch worktree two merges behind `origin/main` with the branch's `ci.py` copied in:
   `python -B forge/tools/ci.py --local --only worklist --head HEAD` exits 0 and prints the new note
5. `git diff --numstat origin/main...HEAD`: test lines at most code lines
6. `python -B forge/tools/ci.py --local --head HEAD` exit 0 after the commit

## 7. Not proven, residuals

- The owner's Windows computer: git's `merge-base` behaves the same there; not run.
- A local run no longer sees a clash between the branch and main's newer commits. It never saw it reliably; CI on
  the merge commit does. The door line names both cases (Step 1).
- A pull request run is not repeated when main moves later, so a late clash shows first on main's own push run; and
  the landing and secrets jobs read the pull request's head, not the merge commit. Neither is made worse here.
- Dropped knowingly (siblings the plan review named): `dispatch.py::CI_LINE` says "against origin/main", which stays
  true of the default base (the merge base with it), a pinned text with no behaviour; and pre-push on a clean checkout
  judges HEAD, not a pushed sha that differs from it: so today, a rare road (sessions push the branch they stand on),
  and CI judges the pushed head.

## 8. Order

`forge/tools/ci.py` and `forge/tests/test_ratchets.py` are also edited by card t-11043BVV (pull request 228), and
`forge/hooks/git/pre-push` and `forge/tests/test_hooks.py` by card t-11044BVV (pull request 234), both accepted and
not on `main`. N1 is cut from `origin/main` and edits other functions of those files (`default_base`, `base_for`,
`BASE_DOOR`, `push_base`, `step_ci`); whichever lands second merges `main` in.

# Re-review t-10894IQC: board queue digest (L-620IQC), fix diff 9297ad25..885446af

VERDICT: fit -- blocking: 0; fixes: 0

- F1 (stale publish): fixed -- group `board-data-${{ github.ref }}`, checkout `ref: main`, message from `git rev-parse HEAD`
- F2 (mechanism row): fixed -- `cost` and `skip` say what the finding asked; the row's other five fields and the other 144 rows are equal to 9297ad25
- F3 (unknown read as absent): fixed -- by run: 128 and 1 end the step with that code and the branch keeps its commit; 0 and 2 work as before
- tests: fit -- each of the two new assertions fails on the old workflow text, each for its own line; F3 has no test row, see note 1
- fit to the spec: fit -- items 2, 3 and 4 as corrected say what the code does
- VARIETY / architecture: fit -- the unknown exit code no longer passes (AR-27/AR-28 as the first verdict named them); the red run leaves the last good file
- one road: fit -- the diff adds no language, project or case name to a shared mechanism
- factory node: fit -- not applicable, no file under `factory/` changes
- DUPLICATION AND CONSISTENCY: none found: `ls-remote` and `concurrency:` grepped in `.github/workflows`, one hit each, both in board-data.yml
- CODE QUALITY: none found: read the 22-line step; no dead branch, no unread result, `GITHUB_SHA` no longer used
- class completeness: axes walked: ls-remote exit (0, 2, 1, 128, a really unreachable origin), branch state (absent, same tree, changed tree), ref and run order (manual run on another ref, re-run of an old run, two pushes); neighbours: the other rows of forge/mechanisms.json, the other workflows
- probe: none -- the new behaviour is in a workflow file, and `mutate_once.py` takes only .py targets under forge/tools, forge/hooks, measure/tools (first verdict's Trail). The old step text run in the same harness is the control, not a claimed kill

## Findings

None.

## The four questions

**1. Exactly F1, F2, F3?** Yes. Three files, 15 insertions, 4 deletions; every hunk belongs to a finding or to its test. In the row, `id`, `protects`, `origin`, `pays`, `detector` are the same, `cost` and `skip` changed, key order kept.

**2. F3 by run.** The step's text was taken from the committed YAML and run with `bash -e` against a local bare origin.

| ls-remote | branch before | step exit | branch after |
|---|---|---|---|
| real 2 | absent | 0 | new commit, no parent, one file `queue.json` |
| shim 128 | absent | 128 | absent |
| real 0 | same tree | 0, `unchanged` | same commit |
| shim 128 | same tree | 128 | same commit |
| shim 1 | same tree | 1 | same commit |
| shim 128 | changed tree | 128 | same commit |
| real 0 | changed tree | 0 | new commit, `rev-list --count` 1 |
| origin moved away, no shim | not reachable | 128 | not read |

Control: the old step with shim 128 and the same tree exits 0 and replaces the commit, so the harness shows the defect. `set -eu` does not end the step early: `|| rc=$?` is a tested list, and `rc=0` stands before it.

**3. New defects?** None found. This part is reasoned from GitHub's documented behaviour, not run on Actions.
- `ref: main` with the guard: the job runs only for `refs/heads/main`, so the checked-out branch and the event's ref are the same branch. A push run may take a commit newer than its event; that is the purpose.
- Message: `HEAD` after the checkout is the commit whose store was read, so the message is now true where `$GITHUB_SHA` could be wrong. Nothing in the repo reads the message.
- Two pushes to main share one group: the second cancels the first and starts after it has ended. Whether the first was stopped before or after its own push, the second publishes the newest main.
- A re-run of an old run cancels a running main run, then publishes the newest main itself: nothing is lost. A manual run on another ref has its own group and its job is skipped.

**4. Assertions and spec.** On the old workflow text the test file gives `1 failed, 2 passed`. The first new assertion stops the test, so the second was evaluated apart: both patterns are absent from the old text. Spec item 2 (group, `ref: main`, exit codes, message), item 3 (`cost`, `skip`) and item 4 (the two lines) match the code.

## Seam and class notes

1. No test runs the step, so F3 is guarded only by the runs above and the builder's. The spec's item 4 asks for a text joint only; not a finding.
2. The commit message names no AR invariant. The builder's report was not in this dispatch, so whether it names one was not checked.
3. The spec's corrections are not committed on this branch; they must land with it, or the committed spec contradicts the code.

## Trail

Read: the first verdict and the spec (main checkout), the fix diff, the whole workflow and test file at 885446af, the commit message.

- `git diff --stat 9297ad25 885446af` -> `3 files changed, 15 insertions(+), 4 deletions(-)`; added lines with CR: 0
- Row comparison by script: 145 rows on both sides, `other rows equal True`
- Step runs: the table above; scratch `/tmp/claude-0/s/059455044461/scratchpad/t-10894IQC-rereview` (`new.sh`, `old.sh`, `shim/git`, clone `c`, origin `o.git`); the origin's main stayed 885446af
- Old workflow text in the scratch clone: `1 failed, 2 passed in 0.42s`; the new text there before it: `3 passed in 0.40s`
- `python -B -m pytest forge/tests/test_board_digest.py -q -p no:cacheprovider` in /home/user/wt/t-10894IQC -> `3 passed in 0.36s`
- Worktree after all runs: `git status --porcelain` empty, HEAD 885446af
- Not checked: the CI run of the branch, any run on Actions

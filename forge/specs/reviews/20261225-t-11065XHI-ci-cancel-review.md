# t-11065XHI: critic on "cancel a superseded run" (L-661XHI), base 0d7203f0, head 7e62b15e

verdict: fit_with_fixes -- 0 blocking, 3 fixes. No reading found in which `all-green` is green wrongly, a push to main is cancelled or a push to main waits.

- .github/workflows/ci.yml: fit_with_fixes -- the block is the statement's, verbatim; the header comment claims more than the block does (F1)
- forge/tests/test_ratchets.py: fit -- comment only; the places it now names exist (`list` outputs, `matrix` `if`, `all-green` env, the `ci.py matrix` step, BASE/HEAD, `--only`)
- forge/specs/20261225-ci-speed-lead-decisions.md (the two sections given): fit_with_fixes -- one state not measured (F2), the cost line is one sample (F3)

Edges
- E1: fit -- a push, a tag and a run by hand evaluate to `ci-run-<run id>` and flag false: no other run can share the group. The three workflows' group names do not meet (`ci-pr-`, `ci-run-`, `board-data-`; release.yml has none). By reading; no non-PR run under this block exists yet (the probe branches do not hold it).
- E2: fit -- the key is the PR number, one per pull request.
- E3: fit -- live: cancelled matrix gives `all-green` `failure` (run 51741599570). An older run cancelled in its `list` job gives the same (50946099912). A run cancelled after every matrix job had passed kept `all-green` `success` (51678980414): a true green, on its own head. State not measured: a run cancelled while `pending` (F2).
- E4: fit_with_fixes
  - fork: `pull_request` runs in the base repository, so the number is present and unique; the fork's own edit of ci.yml could change the group or `all-green` itself, which was so before this diff (estimate, not verified).
  - reopened on the same head: a run still going is cancelled and leaves a red `all-green` on that head; the new run waits for it to end, so its `all-green` is the later one. Which of two same-named checks protection reads is an estimate, not verified (the latest); the possible error is red, not green.
  - re-run of an older run: it enters the same group and cancels the newest head's run, whose `all-green` turns red (estimate from GitHub's text "any workflow already running with that key"). Never green wrongly; the door is to re-run the newest head (F1).
- E5: fit -- with no `pull_request` object the first operand is false, `format(...pull_request.number)` is not used, the group is `ci-run-<id>`, the flag is false. On `pull_request` the middle operand is a non-empty string, so `&& ||` cannot fall through.

Standing questions
- Q1 spec fit: fit -- I2, I3, I4 hold on the parsed file (all but `concurrency` equals the base). I1 holds.
- Q2 silent points: fit -- the builder asked about the test instead of choosing.
- Q3 seams: fit -- one additive block between `on:` and `jobs:`, nothing reordered.
- Q4 class completeness: walked: event kinds (push, tag, by hand, PR, fork, reopened, re-run), run state at the cancel (list going, matrix going, `all-green` going, pending), number of runs in the group (2, 3), order of arrival, group names across workflows. Neighbour: release.yml runs on pull requests with no block; outside this card, named only.
- Q5 tests: fit -- no test; the ruling follows forge/TESTING.md items 1 and 5 (a workflow file is not tool code; 0 code lines). Killing power rests on the builder's witness and the live run. The witness is described in the decisions file, not pasted; I reproduced its positive half.
- DUPLICATION AND CONSISTENCY (Q6): none found: `concurrency` grepped over .github, forge, factory: board-data.yml is the one other block, a different key for a different job.
- CODE QUALITY (Q7): none found: no code; two expressions, both read.
- Q8 hygiene: fit -- LF before and after (0 CR in both), no Cyrillic seen in the diff or the commit texts.
- Q9 ratchets: none raised.
- Q10 architecture: fit -- frame section 1: AR-27/28 (an unknown never passes) is the one that bears on it and it holds: the producer (`needs.*.result`) and the reader (`all-green`) are unchanged. No commit names an AR; none is changed.
- VARIETY: fit -- an event kind not named goes to a group of its own and is never cancelled.
- Q11 judgment in code: none.
- Q12 one road: fit -- no project, language or harness name; the fork is by event kind, a data fact.
- factory node: n/a -- forge CI, nothing of the factory package changes.
- otherwise: fit_with_fixes -- cases tried: a trigger added later (own group, safe); a third push while the second waits (F2); runs arriving out of order and a re-run of an older head (F1).
- exclusions that stay: none. similar / friction: no builder report was given to me; not checked.
- probe: none -- no test covers the block by the ruling, so any mutant would survive; config only.

## Findings

F1. .github/workflows/ci.yml, header lines "A newer head ... nothing cancels it" -- fix, not blocking the merge.
The comment says the newer head cancels the older. The block says something else: the run that enters the group last cancels the other, whichever head it carries. Input: head B's run is going, somebody re-runs the run of head A. Result: B's run is cancelled and B's `all-green` is red with no defect in B. GitHub's own page adds that order in a group follows the time each run began to wait, "ordering is not guaranteed", so two pushes seconds apart can end the same way. The pull request then stays red, or without a verdict, until B is re-run, and nothing tells the reader that. Replace the two comment lines by:

```
# A new run of a pull request cancels its older run still going (L-661XHI): re-run only the newest head, a re-run of an
# older head cancels the newer run. The key is the PR number, not the head ref: two PRs can share a ref. Every other run
# has a group of its own, so no later run cancels it.
```

F2. Decisions file, "Card 2 measured" -- fix in this round, not blocking.
Not measured: a run cancelled while `pending`, which is what a third push within the wait does to the second run. If GitHub left its jobs as `skipped`, `all-green` would read as passed on that head, against I3. I expect no job and no check at all, so the required check is simply absent (estimate, not verified). It could matter only if that head is the pull request's head, i.e. together with the disorder of F1. Measure it: on a draft pull request holding this block, push three empty commits, the third while the second run is `pending`; read `actions/runs/<second>/jobs` and `commits/<second sha>/check-runs`; add the row. If `all-green` shows `skipped` or `success` there, this verdict becomes `blocker`.

F3. Decisions file, "Cost seen: the newer run starts 28 s later" -- fix, not blocking.
28 s is one sample with free runners. The newer run waits until the older run's `all-green` has itself found a runner, and the task measured queue waits of up to 344 s. So under load the wait can grow to a queue wait plus a few seconds, against the card's goal; the runners freed by the cancel work the other way. Say so beside the number, and count the `pending` time in the before and after of a run's wall time (from the push, not from the first job).

replacement texts: F1 re-read; not re-read: none. Traced: the file with it parses to the same YAML; the word check of `test_ci_setup_steps_in_workflow` finds no job id in it (control: the word `suite` added is found).

## Seam and class notes
- forge/calibration.md K3 reads a CI attempt above 1 as a kept flaky test. A re-run after F1's case will show there; its conclusion `cancelled` tells it apart. No change needed.
- K12 takes the longest run; a cancelled run is shorter, so the reading is not spoiled.

## Spot-checks
- "the older run is red, not skipped": reproduced, run 51741599570: suite, go-windows, go-race `cancelled`, nine `success`, `all-green` `failure` 06:46:30Z to 06:46:33Z.
- "none carried over to the newer head": reproduced, check-runs of 7e62b15e are only its own.
- "one required check, all-green, enforcement everyone": reproduced from `branches/main`.
- Verdict lines of `all-green` walked over every result of list, matrix and three counts: with a non-zero count, green only when both are `success`. Count `0` is green whatever the matrix says: as before the diff.
- Line citations of ci.yml moved by the six new lines: grep outside forge/specs finds them in forge/archive only (records, not live); the live one was in test_ratchets.py and is fixed.
- The CI run of 7e62b15e (51742005144) was still going at my last read: 8 jobs `success`, suite, go-windows, go-race and install-smoke-windows not ended. Its `all-green` must be read before acceptance.

## Trail
- `git diff 0d7203f0..7e62b15e` whole (2 files, +8 -2), both commit messages, ci.yml whole, head of board-data.yml and release.yml, calibration K3 and K12, TESTING.md items 1 to 8 (first lines), frame spec section 1 AR lines.
- `yaml.safe_load` of both versions: `rest equal to base: True`, `always()`, `block verbatim: True`.
- `pytest forge/tests/test_ratchets.py -k "ci_setup_steps or matrix_output or ci_check"`: `11 passed, 241 deselected in 0.30s`.
- `gh api .../actions/runs?status=cancelled` with the jobs of the 30 newest: `all-green` is `failure` in each one whose matrix or list was cancelled and where the job is listed; `success` only in 51678980414, all of whose jobs passed.
- GitHub docs source (github/docs, main): actions-group-concurrency.md (pending replaced, ordering not guaranteed), workflow-cancellation.md (`always()` jobs go on).
- `git status --porcelain` of the worktree: empty before and after.

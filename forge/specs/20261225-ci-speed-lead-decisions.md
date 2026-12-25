# CI speed: decisions of the cloud coordinator, 25.12.2026

Session 342d3ce6 (cloud, the Architect's model on a Lead's track). The owner asked on 25.12.2026 why the check `ci / suite`
runs so long and whether it can be made faster. Goal: a pull request waits less for CI, with no check removed or weakened.
Cards: L-660XHI (measure), L-661XHI (cancel a superseded run), L-662XHI (the tests row faster).
Every item below marked `decided` is a reversible technical decision of this session, until the Architect's or the owner's word.

## Card 2 statement (L-661XHI): cancel a superseded run

File: `.github/workflows/ci.yml`. One top-level block, placed between the `on:` block and `jobs:`, exactly:

```yaml
concurrency:
  group: ${{ github.event_name == 'pull_request' && format('ci-pr-{0}', github.event.pull_request.number) || format('ci-run-{0}', github.run_id) }}
  cancel-in-progress: ${{ github.event_name == 'pull_request' }}
```

Invariants:
- I1. Two runs share a group only when both are `pull_request` runs of the same pull request. Every other run (a push to
  main, to release, a tag, a run started by hand) has a group of its own, named by its run id, so nothing ever cancels it
  and it never waits for another run.
- I2. `cancel-in-progress` is true for `pull_request` events only.
- I3. The job `all-green` is not changed: it keeps `if: always()` and its three lines of verdict. A cancelled run is red
  there (`the matrix is cancelled`), never green and never skipped: a skipped required check would read as passed.
- I4. No job, step, trigger or permission is added, removed or reordered.

decided: the key is the pull request number, not the head ref the task named. Two pull requests can share one head ref
(a branch opened against `main` and against an integration branch); keyed by the head ref, their two runs of one push
would cancel each other and one pull request would be left with a cancelled required check. The number is one per pull
request and gives what was asked: a newer head of the same pull request cancels the run of the older head.

The header comment of the file gains one or two lines saying this. The comment must not hold, as a separate word, any
job id or group name of `forge/ci-jobs.json` (for example the plural of "test", "size", "words", "suite"):
`forge/tests/test_ratchets.py::test_ci_setup_steps_in_workflow` refuses the file then.

Test (one, in `forge/tests/test_ratchets.py` beside `test_ci_setup_steps_in_workflow`): the file parsed as YAML holds a
top-level `concurrency` mapping whose `group` and `cancel-in-progress` equal the two strings above character for
character, and `jobs.all-green.if` is `always()`. The expected strings come from this statement.

decided (t-11065XHI, the builder's question): no test is added. The statement's test line was this session's defect:
`forge/TESTING.md` items 1 and 5 give config no test and a branch no more test lines than code lines (0 here). The card's
key check is the builder's witness on the parsed file (the block equals the statement, `all-green` keeps `always()`, each
of the three changed on a copy turns it red) and the live run below.

### Card 2 measured: what a cancelled run shows (pull request 266, 25.12.2026)

Carrier: `gh api repos/Xartaxana/Forge2-for-QAFactory/actions/runs/51741599570` and `.../jobs`, `.../commits/<sha>/check-runs`.
The first head 82e7b086 was pushed, its run 51741599570 started 06:43:00Z; the second head 7e62b15e was pushed at
06:46:06Z while four jobs of the first run still ran.

| what | read |
|---|---|
| the older run 51741599570 | `completed`, conclusion `cancelled`, 06:46:34Z, 28 s after the newer push |
| its jobs still running (`suite`, `go-windows`, `go-race`) | conclusion `cancelled`; `suite` ended 06:46:22Z, 16 s after the push |
| its jobs already ended (nine) | `success`, unchanged |
| its job `all-green` | ran 06:46:30Z to 06:46:33Z, conclusion `failure`: a cancelled run is red, not skipped |
| check runs on the older head 82e7b086 | `all-green` `failure`, `suite` `cancelled` |
| the newer run 51742005144 | status `pending` from 06:46:06Z until the older run ended, its first job queued 06:46:34Z |
| check runs on the newer head 7e62b15e | only its own run's; none carried over from the older head |

Branch protection of `main` (`gh api .../branches/main`, field `protection`): one required check, `all-green`,
enforcement `everyone`. It is read on the head commit of the pull request, so the red `all-green` of the older head
does not block and does not pass anything: the pull request waits for the `all-green` of the newer run.
Cost seen: the newer run starts 28 s later (it waits in its group until the older run has ended, `all-green` included);
a red mark stays on the superseded commit.

### Card 2, after the critic (verdict `forge/specs/reviews/20261225-t-11065XHI-ci-cancel-review.md`, fit_with_fixes)

F1 (the header comment said "a newer head cancels the older"; the block says "the run that enters the group last cancels
the other"): fix round 1 of t-11065XHI, the comment replaced by the verdict's three lines. Read as a rule for sessions:
re-run only the newest head of a pull request; a re-run of an older head's run cancels the newer run.

F2, measured on the throwaway pull request 267 (closed unmerged), three heads pushed in a row:

| what | read |
|---|---|
| run 51742795806 of the first head 26839943 | cancelled while ten jobs ran: each `cancelled`, `all-green` `failure` |
| run 51742976340 of the second head 6186dc5f, cancelled while `pending` | `completed`, `cancelled`; `jobs` total_count 0; `commits/6186dc5f/check-runs` total_count 0 |
| run 51743041187 of the third head | created 06:54:12Z, started after the first run ended 06:54:20Z |

A run cancelled before it started leaves no job and no check on its head: the required check is absent there, neither
passed nor skipped. I3 holds in this state too.

F3: the wait of the newer run is one sample each: 28 s (pull request 266) and 8 s (267, counted from the third run's
creation; the first run's `all-green` waited 19 s for a runner). The newer run waits until the older run's `all-green`
has itself found a runner and ended, so under a full queue the wait can grow to a queue wait plus a few seconds; the
runners the cancel frees work the other way. The before and after of a run's wall time are counted from the push.

Not done in card 2: `.github/workflows/release.yml` also runs on every pull request and has no such block; it is outside
the paths this task names.

## Card 1 (L-660XHI): what the measurement says

Probes: throwaway branches `w/ci-speed-probe-*`, each the one matrix entry of the tests and CRAP rows, started by hand
(`workflow_dispatch`) on main 0d7203f0, runner `ubuntu-latest` with 4 cores (`nproc` in the probe: 4; the repository is
public). Carrier of every number: the job log, `gh api repos/Xartaxana/Forge2-for-QAFactory/actions/jobs/<job id>/logs`.

The serial run (probe a2, job 159954603287, `--durations=0`): `3712 passed, 35 subtests passed in 274.37s`.

Shown durations: 1761 lines, sum 265.2 s (pytest hides those under 0.005 s); the run's own total is 274.37 s.

| the slowest | seconds | share of 274.4 s |
|---|---|---|
| 1 | 8.3 | 3% |
| 5 | 23.2 | 8% |
| 10 | 37.7 | 14% |
| 20 | 56.8 | 21% |
| 40 | 79.5 | 29% |
| 100 | 117.9 | 43% |
| 200 | 157.3 | 57% |

| # | s | phase | test | running sum |
|---|---|---|---|---|
| 1 | 8.30 | call | `test_start_cloud.py::test_cloud_start_script` | 8.3 |
| 2 | 3.94 | call | `test_hooks.py::test_pre_push_dirty_main_judges_a_clean_head` | 12.2 |
| 3 | 3.89 | call | `test_ratchets.py::test_ci_real_feed` | 16.1 |
| 4 | 3.59 | call | `test_hooks.py::test_pre_push_range` | 19.7 |
| 5 | 3.51 | call | `test_chat_gateway.py::test_idle_exit_waits_for_the_request_in_flight` | 23.2 |
| 6 | 3.49 | call | `test_hooks.py::test_pre_push_ci_base_is_each_heads_merge_base` | 26.7 |
| 7 | 3.07 | call | `test_factory_build.py::BuildStory::test_release_and_host_story` | 29.8 |
| 8 | 2.95 | call | `test_factory_build.py::BuildStory::test_package_refusals` | 32.7 |
| 9 | 2.53 | call | `test_chat_gateway.py::test_ready_stop_idle` | 35.3 |
| 10 | 2.44 | call | `test_token_tools.py::test_prepare_then_dispatch_flow` | 37.7 |
| 11 | 2.31 | call | `test_codex_arm.py::test_cap_ends_the_process_tree` | 40.0 |
| 12 | 2.31 | call | `test_archive.py::test_spawned_child_holds_no_pipe_and_outlives_its_parent` | 42.3 |
| 13 | 2.24 | call | `test_codex_arm.py::test_launch_scores_only_the_ids_of_the_records_and_the_reroute[ok-None]` | 44.6 |
| 14 | 2.10 | call | `test_start_tools.py::test_driver_text_unknowns_and_refusal` | 46.7 |
| 15 | 1.91 | call | `test_hooks.py::test_session_start_crash_and_cap` | 48.6 |
| 16 | 1.80 | call | `test_hooks.py::test_run_steps_order_code_and_names` | 50.4 |
| 17 | 1.67 | call | `test_chat_gateway.py::test_a_client_that_left_costs_no_repeat` | 52.1 |
| 18 | 1.65 | call | `test_token_tools.py::test_retro_check_sum_missing` | 53.7 |
| 19 | 1.57 | call | `test_seeded.py::test_launch_through_arm[verdict-judge-None-measured-missed-unmeasured: unsure...` | 55.3 |
| 20 | 1.55 | call | `test_seeded.py::test_launch_through_arm[priced-judge-body:import price; price.RATES = RATE_FI...` | 56.8 |
| 21 | 1.52 | call | `test_serve.py::test_do_post_gates_and_change` | 58.3 |
| 22 | 1.52 | call | `test_seeded.py::test_launch_through_arm[nested-judge-body:print('refused: x'); sys.exit(2)-me...` | 59.9 |
| 23 | 1.51 | call | `test_hooks.py::test_budget_cut_edges` | 61.4 |
| 24 | 1.51 | call | `test_factory_build.py::BuildStory::test_windows_names_from_row_keys` | 62.9 |
| 25 | 1.36 | call | `test_token_tools.py::test_prepare_never_demotes_a_live_task_and_reject_frees_the_area` | 64.2 |
| 26 | 1.12 | call | `test_token_tools.py::test_accept_witness[evs8-run_8-0-words8]` | 65.4 |
| 27 | 1.12 | call | `test_hooks.py::test_stuck_stdout_ends_the_hook_at_once` | 66.5 |
| 28 | 1.11 | call | `test_hooks.py::test_pre_push_ci_gets_origin_main_as_base[True]` | 67.6 |
| 29 | 1.10 | call | `test_hooks.py::test_pre_push_ci_without_origin_main_runs_with_no_base` | 68.7 |
| 30 | 1.10 | call | `test_hooks.py::test_pre_push_ci_gets_origin_main_as_base[False]` | 69.8 |
| 31 | 1.04 | call | `test_token_tools.py::test_retro_refusals_sum` | 70.8 |
| 32 | 1.04 | call | `test_seeded.py::test_launch_through_arm[verdict-fail-None-measured-unmeasured-unmeasured-unme...` | 71.9 |
| 33 | 1.01 | call | `test_chat_gateway.py::test_error_table[item3-want3]` | 72.9 |
| 34 | 1.00 | call | `test_tree_tools.py::test_pathological_pattern_ends_within_the_cap` | 73.9 |
| 35 | 1.00 | call | `test_factory_build.py::BuildStory::test_build_requires_new_output` | 74.9 |
| 36 | 0.99 | call | `test_codex_arm.py::test_version_line` | 75.9 |
| 37 | 0.94 | call | `test_hooks.py::test_coordinator_reminder_once_and_reset` | 76.8 |
| 38 | 0.93 | call | `test_hooks.py::test_session_start_work_list_line[print('other words')-work list: unknown -- o...` | 77.7 |
| 39 | 0.90 | call | `test_hooks.py::test_session_start_work_list_line[print('work list: 2 open, architect: 1')-wor...` | 78.6 |
| 40 | 0.90 | call | `test_hooks.py::test_session_start_work_list_line[import sys; sys.stderr.write('boom'); sys.ex...` | 79.5 |

| # | file | s | share | running sum |
|---|---|---|---|---|
| 1 | `test_hooks.py` | 68.5 | 26% | 68.5 |
| 2 | `test_token_tools.py` | 47.9 | 18% | 116.4 |
| 3 | `test_start_tools.py` | 17.6 | 7% | 134.1 |
| 4 | `test_seeded.py` | 16.2 | 6% | 150.3 |
| 5 | `test_chat_gateway.py` | 13.6 | 5% | 163.9 |
| 6 | `test_codex_arm.py` | 12.8 | 5% | 176.7 |
| 7 | `test_factory_build.py` | 10.6 | 4% | 187.4 |
| 8 | `test_score.py` | 8.8 | 3% | 196.2 |
| 9 | `test_start_cloud.py` | 8.7 | 3% | 204.9 |
| 10 | `test_dispatch_line.py` | 8.1 | 3% | 213.0 |
| 11 | `test_dispatch_paths.py` | 7.1 | 3% | 220.0 |
| 12 | `test_landing.py` | 5.8 | 2% | 225.9 |

Files with a shown duration: 38.

Reading: no few tests carry the row. The slowest test is 3% of it, the slowest forty 29%; the time is spread over about
1,700 tests that each start child processes. Repairing slow tests gives little. Two files carry 44% of it, so shards by
file would be uneven (one shard is at least `test_hooks.py`, 68 s) and need artifacts to bring coverage back into one
`cov.json`. The cores are the cheap means: the runner has four and the row uses one.

Rows of the tests row under each variant (seconds are the row's `ok`/`FAIL` line of `ci.py`):

| probe | command tail | job | row, s | result |
|---|---|---|---|---|
| a | serial | 159951194553 | 251.4 | green but for the probe's own artefact |
| a2 | serial | 159954603287 | 275.0 | green |
| reference | serial (run 51739148106, measured by the Architect) | 159945852550 | 367.8 | green |
| b | `-n 4` | 159951213929 | 105.7 | green but for the probe's own artefact |
| c | `-n 4 --dist loadfile` | 159951223141 | 109.7 | green but for the probe's own artefact |
| d1 | `-n 4 --dist loadfile` | 159954567356 | 109.6 | 3 failed |
| d2 | `-n 4 --dist loadfile` | 159954613907 | 88.1 | green |
| d3 | `-n 4 --dist loadfile` | 159954626737 | 132.1 | 2 failed |
| e1 | `-n 4` | 159954768427 | 132.8 | green |
| e2 | `-n 4` | 159954805511 | 107.8 | green |
| f1 | `-n 8 --dist loadfile` | 159954707854 | 148.4 | green |
| g1 | `-n auto --dist loadfile` | run 51742662445 | not read | failed (the same tests) |
| g2 | `-n auto --dist loadfile` | run 51742669277 | 135.1 | 1 failed |

(The probe's own artefact: probes a, b, c wrote a matrix entry's name into `ci.yml`, which
`test_ci_setup_steps_in_workflow` refuses; the later probes do not.)

- Four workers: 88 to 133 s against 251 to 368 s serial, about 2.5 times faster. Eight workers on four cores: not faster.
- The CRAP list (1858 lines, `<function> complexity N crap X coverage Y%`) of the green serial run a2 and of each green
  parallel run d2, e1, e2, f1 is the same byte for byte (`cmp`; sha256 of the list begins ebf20bcd). Coverage of the
  workers reaches the one `cov.json` with no change of the feed: the coverage settings already measure child processes
  (`patch = subprocess`) and the feed's `after` already combines.
- Three tests fail only when run beside others, in 4 of 10 parallel runs; none other failed in any run:

| test | seen in | cause |
|---|---|---|
| `test_hooks.py::test_scan_one_process_for_odd_blobs` | d1, d3, g1 | the scanner (`forge/hooks/secret_scan.py::blobs`) writes a blob id to `git cat-file --batch`; outside a repository git ends at once, and when it ends before the write the refusal reads `git failed: [Errno 32] Broken pipe` in place of git's own `not a git repository`. A race in the tool; both are refusals, the text differs |
| `test_trap_scan.py::test_snapshot` | d1, g1 | the test compares every file of a work tree, `.git` included, before and after; the test's own `git commit` starts git's background maintenance, whose `.git/objects/maintenance.lock` is in one listing and not in the other |
| `test_start_cloud.py::test_repos_line_everywhere_cloud_block_on_the_cloud_only_unknown_in_a_linked_worktree` | d1, d3, g2 | `session_start.py` counts its 30 s start budget from the module global `T0`; `test_start_tools.py` calls `sst.run()` and leaves `T0` set, so a later test of the same process that calls `sst.compose()` more than 25 s afterwards gets `not collected: start budget`. In a serial run the leaking file comes after this one; a worker may run them the other way round |

## Card 3 (L-662XHI): what was chosen

decided: the tests row runs over the runner's cores with the worker plugin: `pytest-xdist==3.9.0` in
`forge/ci-requirements.txt`, and the row's command ends `-n auto --dist loadfile`.
- `auto`, not `4`: the worker count follows the runner's cores (4 today); eight on four cores was slower, and a
  two-core runner would get two.
- `loadfile`, not the default: a file's tests stay in one process in the file's order, as in the serial run; what differs
  from the serial run is only which files share a process. Speed was the same in both forms.
- The command is changed in the row itself, not in the feed: the row is the one statement of what runs. The row stays
  `local: false`; the local door does not change.
- Not chosen: shards by file as matrix entries (uneven, and coverage would travel between jobs as artifacts); repair of
  slow tests (the slowest forty are 29%).

The three tests above are repaired first (the task: a test that fails only beside others is a defect of the test and is
fixed, never retried or excluded). Two repairs are in test files. The third is in the scanner itself.

decided, and outside the paths the task named: the scanner's race is repaired in `forge/hooks/secret_scan.py`, a pull
request of its own, read by a critic. The test only shows the race; a repair in the test would have to accept the
wrong text. The Architect may refuse that pull request; the pull request of the worker plugin then waits, because the
row would be red about once in four runs.

### Statement 3a (tests only): `forge/tests/test_trap_scan.py`, `test_start_cloud.py`, `test_start_tools.py`

- T1. The repositories `test_trap_scan.py` creates start no background git work: right after each is created its own
  config gets `maintenance.auto=false` and `gc.auto=0` (repository config, so that it also holds for the git commands
  the tool under test starts there). Invariant: `tree()` reads the same bytes at any moment between two foreground
  commands. The comparison stays whole: no path is left out of `tree()`.
- T2. `test_start_tools.py`: the test that calls `sst.run(...)` sets `sst.T0` through `monkeypatch` before the call, so
  the value is restored when the test ends. Invariant: no test leaves `sst.T0` changed.
- T3. `test_start_cloud.py::world` sets `sst.T0` to `None` through `monkeypatch`: the file's expectations do not depend
  on what an earlier test of the process left. Tests whose subject is the spent budget are untouched.
- Red before: T1 by a lock file present in one listing only (a file `.git/objects/maintenance.lock` written by the
  probe between the two listings does not count: show instead that with the config a `git commit` starts no
  maintenance, e.g. `GIT_TRACE=1` of one commit names no `maintenance` child); T3 by setting `sst.T0` to a value 1000 s
  old before the test body: red without the fix, green with it; T2 by reading `sst.T0` after the test: `None`.
- Class sweep, an enumeration with a verdict per neighbour: (a) tests that compare the bytes or the listing of a
  `.git` folder after a commit; (b) tests that call `sst.run`, `sst.compose` or `sst.body` and neither set nor restore
  `sst.T0`; (c) other module globals of a tool that a test sets without `monkeypatch`. A neighbour outside the owns is
  reported, not edited.

### Statement 3b (the scanner): `forge/hooks/secret_scan.py::blob_answer`, `::blobs`

Model of the other program: `git cat-file --batch` reads ids from its input and answers on its output; when it cannot
start its work (no repository) it writes one `fatal:` line to its error stream and ends without reading. The write of
an id to a process that has ended raises `BrokenPipeError`; whether git has ended by then is a race.
Invariant: when git ends before or while an id is written, the refusal is the same as when it ends after: `Cannot`
with `git cat-file failed: <git's own words>`; never a clean result, never the bare `Broken pipe` text when git said
why. Error direction: refuse. Git's words are read only after git has ended (wait for it), so they are whole.
The exit of the `with` block must not replace that refusal by a second `BrokenPipeError` from the close of the input.
Test row (in `test_hooks.py::test_scan_one_process_for_odd_blobs` or beside it): a child that writes a line to its
error stream and ends at once, the `Popen` stand-in waiting for it to end before it returns; expected `Cannot` matching
that line. Red before the fix (the row fails with `Broken pipe`), green after. The existing rows stay as they are.

### Statement 3c (the worker plugin): `forge/ci-requirements.txt`, `forge/ci-jobs.json`, `forge/mechanisms.json`

- `forge/ci-requirements.txt` gains the line `pytest-xdist==3.9.0`.
- The command of the row `tests` becomes `python -B -m pytest forge/tests -q -p no:cacheprovider -n auto --dist loadfile`.
  Nothing else in the list changes: the feed of the row `crap`, `local: false`, the group.
- The row `ci:tests` of `forge/mechanisms.json`: its `cost` names the new command and the measured seconds (this file's
  table); no new row (no new job, tool or hook; the plugin is a pinned line of the one requirements file).
- Edges: the CRAP list of the pull request's run equals a serial run's on the same tree; a missing plugin is an error of
  pytest (`unrecognized arguments: -n`), red, never a silent serial run.

### Card 3, what the builders handed back (before the critic)

| task | branch, commit | what changed | the builder's witness |
|---|---|---|---|
| t-11066XHI (3a) | `w/t-11066XHI` c07ae34f | 4 lines in three test files | T3: with `sst.T0` 1000 s old, 1 failed before and 4 passed after; T2: tests that leave `sst.T0` set, 2 before and 0 after; T1: `GIT_TRACE=1` of one commit names `maintenance run` 4 times before and 0 after; the DoD command 124 passed in both file orders; `ci.py --local --head HEAD` exit 0 |
| t-11067XHI (3b) | `w/t-11067XHI` f40c79cf | `blob_answer`: the write of the id survives a broken pipe, git is ended by `communicate()` before its words are read; 5 test lines | the new row red before (`git failed: [Errno 32] Broken pipe`) and green after; `pytest forge/tests/test_hooks.py -k 'scan or secret or pre_push'` 56 passed; the non-repository case 200 times gives git's own words each time; without `communicate()` 2 of 200 gave `Broken pipe`; `ci.py --local --head HEAD` exit 0 |
| t-11068XHI (3c) | `w/t-11068XHI` 9b25617b | the three lines of Statement 3c | `pytest forge/tests/test_ratchets.py forge/tests/test_budgets.py` 392 passed; `ci.py matrix` byte-equal to the base; `ci.py --local --head HEAD` exit 0; the new command was not run locally (the full set never runs on this machine) |

Not proved by a run, named by the builders: the `EINVAL` arm of `blob_answer` (Windows reports a broken pipe so; no
Windows here); the failure of T1 itself was not reproduced on this host's git 2.43 (the trace shows its cause gone).
The three branches are merged in `w/t-11068XHI` (2ad7cf47), which pull request 269 carries.

### Card 3 on CI: eight repeated runs of the merged head, and a fourth test

Branch `w/ci-speed-probe-v` (throwaway): 2ad7cf47 plus the matrix cut to the one entry; eight `workflow_dispatch` runs
started together, 25.12.2026 (carrier: `gh api repos/<owner>/<repo>/actions/runs/<id>/jobs` and the job's log).

| run | job of the tests row, s | tests row, s | result |
|---|---|---|---|
| 51744778925 | 113 | 86.2 | green |
| 51744783707 | 155 | 130.1 | green |
| 51744788555 | 117 | 89.2 | green |
| 51744793250 | 156 | 127.8 | green |
| 51744797925 | 116 | 94.5 | green |
| 51744802536 | 145 | 117.7 | 1 failed: `test_worklist.py::test_check_base_red[removed]` |
| 51744807388 | 156 | 131.0 | green |
| 51744812114 | 119 | 88.2 | green |

- The three repaired tests did not fail in any of the eight runs.
- A fourth test failed once, by the cause of T1: `shutil.copytree` of a repository the test had just committed in met
  `.git/objects/maintenance.lock` of git's detached maintenance (git 2.56.1 on the runner). The earlier ten parallel
  runs did not show it. The dispatcher's defect: Statement 3a's sweep named tests that compare a `.git` folder, not
  tests that copy one; the class is every repository a test makes. Task t-11066XHI returned (cause spec).
- Statement 3d (same task, fix round): a new `forge/tests/conftest.py` sets, once at import, `maintenance.auto=false`
  and `gc.auto=0` for every git child of the test process through the inherited environment (`GIT_CONFIG_COUNT` and its
  pairs; a count already there is kept and extended). The two per-repository lines of T1 leave `test_trap_scan.py` if a
  trace shows the environment covers them. Not chosen: the same setting in `ci.yml` or `ci.py` (a narrow local run on a
  newer git would stay exposed).
- The CRAP list (1858 lines) is byte-equal in the seven green runs, in the run of pull request 269 (parallel) and in the
  run of pull request 268 (serial, the same scanner code): sha256 begins 5da11cc3. Against main it differs in one line,
  the changed function: `forge/hooks/secret_scan.py::blob_answer` complexity 8 to 11, coverage 100.0% to 93.3% (the
  arm that re-raises an error other than a broken pipe is not run; the `crap` row is green, limit 20).
- New in a parallel run's log, no failure: 8 `DeprecationWarning` lines in two tests of `test_archive.py`
  (`forge/tools/archive.py::pmap` forks a process pool inside a worker that has threads) and one `CoverageWarning: No
  data was collected` (the controller process of the workers runs no test itself).

Before and after (25.12.2026):

| | job of the tests row | tests row | whole run, creation to end |
|---|---|---|---|
| before: the Architect's three runs | 333 to 393 s | 310 to 372 s (step) | 437, 555, 894 s |
| before: pull request 266, run 51743505962 (serial) | 331 s | 305.7 s | 373 s |
| before: pull request 268, run 51744090423 (serial) | 400 s | 363.5 s | 469 s |
| after: pull request 269, run 51744726228 | 158 s | 132.1 s | 363 s |
| after: seven green repeated runs | 113 to 156 s | 86.2 to 131.0 s | one entry only, not comparable |
| after: pull request 269 on its last reviewed head, run 51746634984 | 114 s | 86.4 s | 321 s |
| after: eight green runs of the second series | 109 to 140 s | 86.5 to 113.6 s | one entry only, not comparable |

The whole run is no longer set by the tests row: in run 51744726228 the longest jobs were `go-windows` 330 s and
`go-race` 237 s, then the tests row's job 158 s. A further gain in the wall time lies in those two rows, not in this
one (not done: outside this task's three cards).

### Card 3, the critic's verdict and the fix rounds

Verdict `forge/specs/reviews/20261225-t-11067XHI-ci-parallel-review.md` on 2ad7cf47: fit_with_fixes, 0 blocking.

| finding | what was done |
|---|---|
| F1: four more fixtures commit and then copy `.git` (`test_codex_arm.py::template`, `test_dispatch_checks.py::tpl`, `test_worklist.py::git_template`, `test_dispatch_paths.py::repo`) | the class is closed in one place, not per fixture: Statement 3d, `forge/tests/conftest.py` (t-11066XHI, f25d3c15); a second critic reads it (new logic, not the verdict's own fix) |
| F2: `test_factory_build.py::BuildStory.setUp` copies the live `forge/hooks` with `__pycache__`, which the workers write (`-B` does not reach them) | t-11068XHI, b038ddf5: the one argument `ignore=shutil.ignore_patterns("__pycache__")`; the fix diff holds nothing else (border 0) |
| F3: the arm of `blob_answer` that re-raises another `OSError`, and its `EINVAL` arm, have no test row | written in the accept note of t-11067XHI: `tests not written: another OSError at the write, and EINVAL -- over budget`; the critic's stub run of both arms is the witness |
| F4: merge commit 2ad7cf47 says "two reviewed branches" before any review | said in the text of pull request 269; no history rewrite |

The fix round of t-11066XHI (f25d3c15), the builder's witness:
- `conftest.py`, 9 lines: at import the next two free `GIT_CONFIG_KEY_n`/`GIT_CONFIG_VALUE_n` pairs and the count plus two;
  the two T1 lines left `test_trap_scan.py`, which equals main's again.
- Trace (a `git` shim on PATH that sets the trace itself, so children with a scrubbed environment are seen too): lines
  holding `maintenance`, whole file, base against after: `test_worklist.py` 126 to 0 (282 passed), `test_trap_scan.py`
  74 to 0 (40 passed). The DoD rows: 88 passed before and after.
- Count unset gives 2; count 1 gives 3 with the new keys at indexes 1 and 2; count `x` stays, no key set. An empty count
  is left untouched too (git reads it as 0: the setting is then off).
- Not reached by the environment, because the caller drops `GIT_*`: `test_budgets.py`, `test_carry.py`,
  `test_rule_cuts.py`, `test_ratchets.py` (two places), `test_hooks.py` (three places), `test_quality_ratchets.py`
  (`env={}`); tools `_io.genv`, `journal.git_rc`, `trap_scan.git`. By the builder's search none of these tests copies or
  compares a `.git` folder and none of these tools commits, merges or fetches. So the invariant that holds is narrower
  than Statement 3d wrote it: no test reads, copies or compares a `.git` folder while a maintenance its own commit
  started can still change it.
  also not reached: the receiving side of a push to a local repository (git unsets GIT_CONFIG_COUNT for it; no test
  pushes) and test_landing.py's row with its own count (landing.py only reads).
- `ci.py --local` on the fix branch alone is red in `refs`: the card line of the new file names L-662XHI, a record that
  lives on the session branch. Rule (COORDINATOR, Small merges): a work-list change travels in its work's pull request.
  decided: the session's records are merged into `w/t-11068XHI`, so pull request 269 carries code and records together;
  `w/t-11066XHI` stays local at f25d3c15 (its commit travels in 269).
- `forge/TESTING.md` item 5 on the merged branch: more test lines than code lines (the card repairs tests and adds test
  configuration; the one new test row is the scanner's, 5 lines against 8 code lines).

The re-review `forge/specs/reviews/20261225-t-11066XHI-conftest-rereview.md` on f25d3c15: fit_with_fixes, 0 blocking.
All five fixtures (the four of F1 and `test_check_base_red`) commit with the inherited environment; a worker imports
`conftest.py` again and adds the pairs twice, git takes the last value, harmless; trace: 27 commits start 0 maintenance
runs with the file and 27 without.

| finding | what was done |
|---|---|
| F1: an empty `GIT_CONFIG_COUNT` leaves the setting off silently | fix round of t-11066XHI: the count is read as `os.environ.get("GIT_CONFIG_COUNT") or "0"` |
| F2: the list "not reached by the environment" misses two places | the line `also not reached` above, in the critic's words |
| F3: Go test helpers (`factory/tools/changes/changes_test.go::sh`, `factory/tools/free/run_test.go::tracked`) commit in temporary repositories without the setting | dropped, see below |

Second series, eight runs of 5762f92e (main 00af7efe merged in, `conftest.py` in place), branch `w/ci-speed-probe-v`:

| run | job of the tests row, s | tests row passed in, s | result |
|---|---|---|---|
| 51746669780 | 130 | 104.4 | green |
| 51746674161 | 114 | 86.5 | green |
| 51746678619 | 113 | 90.5 | green |
| 51746683139 | 136 | 108.7 | green |
| 51746687869 | 140 | 113.6 | green |
| 51746692837 | 109 | 88.2 | green |
| 51746698279 | 131 | 103.5 | green |
| 51746703129 | 135 | 106.9 | green |

Eight of eight green, `3716 passed` in each; the CRAP list is byte-equal in the eight and in the run of pull request
269 on the same head (run 51746634984): sha256 begins 5c7bda48 (not the 5da11cc3 above: main moved between).
Run 51746634984 of pull request 269: the job of the tests row 114 s, the row 86.4 s, the whole run 321 s from creation
to end; longest jobs `go-windows` 289 s, `go-race` 253 s, `install-smoke-windows` 130 s.

dropped, knowingly:
- the `fork` warning of `forge/tools/archive.py::pmap` under workers: the forked child runs the pool's loop and `pack`
  and takes no lock a thread of the worker holds; no run of 27 hung; a hang is bounded by the job's limit; another start
  method would change how the coverage of `pack` is collected, and the CRAP numbers must not change here. The critic's
  view: give it a node (try a `spawn` context, measure coverage and Windows first). Left to the Architect.
- F3 of the re-review, the Go test helpers: a risk by reading only (a lock made while the test's temporary folder is
  removed), not reproduced, no such failure of a Go row was given; the files are under `factory/`, outside this task's
  paths, and the Go rows are not changed by this card.
- `session_start.py::run` rebinds five globals through `apply_limits`: equal to the defaults today (the critic checked
  `forge/limits.json` against `_io.py::DEFAULTS` key by key); no change.

## The end state (25.12.2026)

| pull request | branch, head | what | state |
|---|---|---|---|
| 266 | `w/t-11065XHI` 72a0d5e4 | card 2: a new run of a pull request cancels its older run | green, accepted, ready |
| 268 | `w/t-11067XHI` f40c79cf | the scanner's refusal no longer depends on a race (outside the task's paths) | green, accepted, ready |
| 269 | `w/t-11068XHI` | card 3: the tests row over the runner's cores, four tests repaired, the scanner's commit of 268, and this session's records | accepted; its last run is read after the last push |

Order for landing: 266 and 268 in any order, then 269 (it holds 268's commit; if 268 is refused, 269 waits: the row
would be red about once in four runs). None is merged by this session. Before landing, `origin/main` is merged into 269
locally once more: it carries `forge/worklist.yaml`, which GitHub cannot merge.

The border walk of the two one-line fixes (b038ddf5 on F2 of the first verdict, a4db5f9a on F1 of the re-review), by
the critic's standing questions: each diff is the verdict's own line and nothing else; no new function, branch, state
or write path; no test row changed in what it checks; the form of the F2 line is the one four test files already use
(no second form); no ratchet row added or raised; no file of another node touched; `fixed: forge/tests/
test_factory_build.py::BuildStory.setUp`, `fixed: forge/tests/conftest.py`.

### Not done, and why

- The whole run's wall time is now set by `go-windows` (289 to 343 s) and `go-race` (237 to 255 s), not by the tests row
  (109 to 158 s). Those rows were outside the three cards. A next card, if wanted: measure what `go-windows` spends
  (setup against tests) before any change.
- `release.yml` has no `concurrency` block: not asked, and a release is never cancelled.
- Shards by file and the repair of slow tests: the measurement did not support them (Card 1).
- No test for `ci.yml` or for `conftest.py`: configuration (`forge/TESTING.md` items 1 and 5).

### Decided by the session, each reversible (for the Architect to confirm or overturn)

1. The `concurrency` key is the pull request number, not the head ref (two pull requests can share a ref).
2. `all-green` stays `if: always()`: a cancelled run is red on its old head, never green or skipped.
3. `-n auto --dist loadfile` stands in the row's own command, not in the feed.
4. The scanner's race is repaired in `forge/hooks/secret_scan.py`, outside the task's named paths, as pull request 268.
5. The git setting for test repositories stands in one `forge/tests/conftest.py`, not in each fixture (the first
   critic's fix was per fixture) and not in `ci.yml`.
6. The session's records travel in pull request 269, not in a pull request of their own (`refs` needs the record
   L-662XHI beside the file that names it).
7. Dropped knowingly: the `fork` warning of `archive.py::pmap` under workers (the first critic would give it a node),
   the Go test helpers of the re-review's F3, `apply_limits`. Reasons above.

## Left for the holder of the repository

- Ten throwaway branches stay on the remote: `w/ci-speed-probe-a`, `-b`, `-c`, `-a2`, `-d`, `-e`, `-f`, `-g`, `-h`, `-v`.
  This host may not delete a remote branch (`git push --delete` and the API both refuse, by the host's design); they hold
  nothing to merge and can be deleted. Pull request 267 (the probe of a run cancelled while pending) is closed unmerged.
- `w/t-11066XHI` on the remote stands at its first commit c07ae34f: alone it is red in `refs` (the record it names lives
  in 269), so its later commits were pushed only inside `w/t-11068XHI`. It has no pull request and can be deleted.
- A rule the cancel block adds for sessions: re-run only the newest head of a pull request (a re-run of an older head
  cancels the newer run).

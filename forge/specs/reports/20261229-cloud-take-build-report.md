# Build report: `worklist.py take` (t-11496ZSB)

Branch `w/t-11496ZSB` from 89b94ef09, not pushed: f4b5861c9 (the verb), a813d2535 (time limit), b601dafea (one `noqa` dropped).

## Items

- N1 verb `take` (spec 3.1 to 3.3): DONE, `forge/tools/worklist.py`.
- CLOUD.md (3.4): DONE, `forge/CLOUD.md`.
- Tests 3.5, rows 1 to 5: DONE, `forge/tests/test_worklist.py`. Tests not written: none.

## dispatch check

1. Claims. `save` goes through `words.replace_file`: holds. The `role:` line of CLOUD.md is in main: holds. Two tests replace `wl.git` without `timeout`: holds. Spec 3.1 and 3.2, "why falls back to stdout when stderr is empty" lets a refused push carry the CI text: **false**. Measured in a scratch repo with a refusing pre-push: stdout `red: from-hook`, stderr `error: failed to push some refs`. M1 and M2: not rechecked.
2. Fit. Conflict: 3.1 against edge 10; built to edge 10, `git()` gives both streams. Settled: 3.4's text drops `records: none`, edge 9 keeps it, so the page keeps it. A list origin never held is untracked, so `git add` comes before the commit (edge 11). The spec's "(another host: ...)" is not printed (it would break the command on copying). The tree's list is saved in `take_all` under the lock, so a held file is a refusal, not a traceback.
3. Outside owns: none.
4. Mechanism line: not printed. Paths: `forge/tools/worklist.py` (MECHANISM, MECH), `forge/CLOUD.md` (MECHANISM), all three commits.

## Deviations

As in answer 2. Also: `worktree remove` has the 1800 s limit (a 30 s default could cut the removal of a whole checkout). From a linked worktree the refusal comes after the fetch and the temporary tree are made; both are harmless and the tree is removed.

## Verification

    pytest -k take (after the last edit)   11 passed, 346 deselected in 73.31s
    whole file, two halves (before the two one-line commits)
                                           42 passed, 315 deselected in 310.28s
                                           315 passed, 42 deselected in 173.49s
    ci.py --local --head HEAD              ci exit 0; lint, suppress, worklist, refs, words, rule-cuts, carry ok; "not judged here: crap"
    git diff --numstat origin/main...HEAD  2 2 CLOUD.md; 139 0 test_worklist.py; 195 6 worklist.py
    take --help                            read: ids, --name "required; ... at most 100 characters", --back

The first `ci.py` run was red on `suppress` (a fifth `noqa`); b601dafea fixes it.

Step 5 removed (`mutate_once.py`): `test_take_leaves_out` killed (`assert (0, ...) == (2, 'nothing taken', ...)`). `test_take_story` alone survived, as it holds no record step 5 refuses. The pair of the DoD is red.

Complexity (`crap_ratchet.py --local --list`, limit 20): take_problem 8; cloud_mark 7; cmd_take 7; take_one 6; take_all.run 6; take_road 6; unread_paths 6; option_help 5; tree_problems 5; git 4; take_lines 4; put 3; merged_one 2; must 2; take_all 1; build_parser 1.

## CLOUD.md cuts

Four `rule-to-code: ... -- forge/tools/worklist.py` lines in f4b5861c9; `cuts: 4 fragments, 0 ids gone, 4 covered`. The landing and the role line stay as text in the page.

## Unproven

No run against a real origin with the hooks on: the pre-push of the temporary tree, the time of the call, the printed `gh` command. No test for a linked worktree or offline (edges 6, 7). A held file (edge 13) has no `take` row. CRAP with coverage is judged on CI only.

## Other

similar: `grep -rnE '"worktree", "add"' forge/tools forge/hooks` -> worklist.py, hooks/git/pre-push `ci_clean`; differs: that one judges a pushed sha, is a hook with its own git wrapper. History walk (`reversed(...history`) -> `cloud_mark` only; run-or-refuse (`def must|run_git|git_or`) -> `must` only. Positive control: each pattern hits its own new line. The three-way merge, the judges, the lock and `trim_lines` are reused.

friction: `take`: before/after not measured: never run on a real origin; by the old text one `set` per record, a commit and a landing by hand, now one call.

carry: skipped -- a new verb. New config keys: none. Processes left: none. My scratch folder is deleted.

Read beyond `given`: words.py, ci.py, trim.py, journal.py, rule_cuts.py, the two git hooks, TESTING.md, ROLES.md.

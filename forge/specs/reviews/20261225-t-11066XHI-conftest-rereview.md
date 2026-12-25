# t-11066XHI: re-review of the fix round "one git setting for every test repository" (L-662XHI), c07ae34f..f25d3c15

verdict: fit_with_fixes -- 0 blocking, 3 fixes. The setting reaches every commit of the five fixtures in question, in the first process and in a child that imports the file again. All four fixtures of the first verdict's F1 are closed.

- forge/tests/conftest.py: fit_with_fixes -- does what Statement 3d says; one empty value switches it off silently (F1)
- forge/tests/test_trap_scan.py: fit -- equal to main's; its commits are covered by the environment
- the builder's witness in forge/specs/20261225-ci-speed-lead-decisions.md: fit_with_fixes -- the claim holds; the list of what is not reached misses two places (F2)
- probe: none -- the runner refuses this target (`--target must be a .py file under forge/tools, forge/hooks, forge/board, measure/tools`, three attempts, all `invalid`). The with/without pair below stands in its place.

## Findings

F1. Not blocking; one token, this round. **forge/tests/conftest.py, `_count`: an empty `GIT_CONFIG_COUNT` leaves the setting off, and nothing says so.**
- Input -> output: `GIT_CONFIG_COUNT=""` -> `git config --get maintenance.auto` exits 1 with no text. The comment on the next line ("git names a bogus count itself") is untrue for this value; it is true for `x` and `-1` (exit 128, "bogus count", "too many entries").
- Fix: `_count = os.environ.get("GIT_CONFIG_COUNT") or "0"`
- No known caller sets it empty, so this is a tidy-up, not a live defect.

F2. Not blocking; text only. **The decisions file's list "Not reached by the environment" misses two places.**
- A push to a repository on the same disk: git itself unsets `GIT_CONFIG_COUNT` for the receiving side, which then ran `git gc --auto` (trace below). No test in forge/tests pushes today.
- `test_landing.py::test_local_config_cannot_break_the_kept_side_judgment` sets its own count of 1, which replaces this one. `landing.py` only reads there, so nothing starts.
- Fix, one line in that list: `also not reached: the receiving side of a push to a local repository (git unsets GIT_CONFIG_COUNT for it; no test pushes) and test_landing.py's row with its own count (landing.py only reads)`

F3. Not blocking; a proposed node, outside this task's files. **Go tests commit in temporary repositories with no such setting.**
- Places: factory/tools/changes/changes_test.go::sh (with `repo`), factory/tools/free/run_test.go::tracked.
- They copy no `.git`, but the test's temporary folder is removed at its end. A lock made during that removal would fail the test. By reading only: not reproduced, and no such failure was given to me.
- Proposed node: id to be given by the coordinator; owner: a builder of the factory's Go tests. Content: `maintenance.auto=false` on the commits in those two helpers, after one check on git 2.56.1 that the failure can happen.

## The five questions

1. **E1, E2: yes.**
   - When: conftest.py runs at import, before pytest collects. xdist starts workers later through execnet's `Popen(args, ...)` without an `env`, so they inherit it. The worker side is by reading; xdist is not installed here.
   - Imported twice: the count goes 2 to 4 (1 to 3 to 5 with a pair already there). Git takes the last value, `false` and `0` both times. Harmless.
   - A count already there is kept: with count 1 or 2, the foreign `user.name` still answers. `x` is left untouched.
   - Empty-count edge worth one more token: **yes** (F1).
2. **E6: yes for all five.** None of these commits passes an `env`. Trace of `git commit` calls against `git maintenance` calls, with conftest.py and without it:

   | tests | commits | maintenance, with | maintenance, without |
   |---|---|---|---|
   | test_codex_arm.py (`template`) | 2 | 0 | 2 |
   | test_dispatch_checks.py (`tpl`) | 1 | 0 | 1 |
   | test_dispatch_paths.py (`repo`, `made`) | 18 | 0 | 18 |
   | test_worklist.py `check_base_red` (`git_template`, `repo`) | 2 | 0 | 2 |
   | test_trap_scan.py `snapshot` | 4 | 0 | 4 |

3. **E4: covered.** The fixture's `git` and `arm.squash` (through `arm.git`, `env=None`) inherit. `trap_scan.git` drops `GIT_*`, but only reads (`diff`, `ls-files`, `log`). `tree()` is unchanged (E5).
4. **The claim is right.** I checked all six test files, not three.
   - The search for a copy or whole-tree read of a repository gives 0 in test_budgets, test_carry, test_rule_cuts, test_ratchets, test_hooks and test_quality_ratchets. The same search finds 2 in test_worklist, 1 in test_trap_scan, 2 in test_dispatch_paths (positive control).
   - Nearest cases, read: test_hooks.py appends to `.git/config` and swaps `.git/index`, files maintenance does not lock; its one `copytree`, its six `copy` calls and test_budgets.py's `copytree` take live source files, never a `.git`.
   - The tools `_io.genv`, `journal.git_rc` and `trap_scan.git` run reads only; no commit, merge or fetch found at their callers.
5. **Nothing changes (E3).**
   - test_landing.py: its own count wins, the row judges the same three keys.
   - test_score.py `arm_env`: takes a literal dictionary; `env_dropped` lists only the three token names.
   - test_irreversible.py: `GIT_*` is part of its replay key, and is constant within a process.
   - `48 passed` for test_landing.py and test_irreversible.py, `1 passed` for test_score.py `env_drop`.

## Standing questions

- Q1 spec fit: fit -- Statement 3d as written; E2's empty count is F1.
- Q2 silent points: fit_with_fixes -- the empty count (F1).
- Q3 seams: fit -- a new file and two lines removed; no other conftest.py in the repository.
- class completeness (Q4): walked: count forms (unset, empty, 0, 1, 2, word, leading space, negative), process (first, child), how git starts (inherited, scrubbed, own count, receiving side of a push), language (Python, Go). Open: F1, F3. A count with a leading space also stays untouched; git accepts it. Not worth code.
- Tests (Q5): fit -- test configuration, no door, so no row is owed. The trace pair shows the effect would be seen failing.
- DUPLICATION AND CONSISTENCY (Q6): none found: `GIT_CONFIG` and `maintenance` grepped over the Python, Go, shell and workflow files; no second setter of this pair.
- CODE QUALITY (Q7): none found: 9 lines, nesting 2. The one untrue comment is F1.
- Q8 hygiene: fit -- 0 CR, no Cyrillic.
- Q9 ratchets: none raised.
- Architecture (Q10): fit -- the commit says "not a mechanism"; no AR-n touched. VARIETY: fit -- an unknown count stops no stage; the silent case is F1.
- Role judgment in code (Q11): none.
- One road (Q12): fit -- one setting for all tests instead of one per fixture.
- Factory node: not one; nothing under `factory/` changes.
- otherwise: count unset, 0, 1, 2 -> set; `x`, `-1` -> git refuses by name; empty -> off silently (F1); a git too old for `GIT_CONFIG_COUNT` ignores it and runs as before.
- `similar:` / `friction:` lines: none in what I was given; not checked.
- replacement texts: F1, F2 re-read; not re-read: none. F1's line was run on unset, empty, 0, 1 (foreign pair kept) and `x`: 2, 2, 2, 3, `x`.

## Trail

Read: the whole diff; the two named sections of the decisions file; the first verdict; the five fixtures; the scrubbing places of the six test files; `arm.git`, `arm.squash`, `trap_scan.git`, `_io.genv`; the callers of `journal.git_rc` and `git_text`; execnet `gateway_io.py` and xdist `remote.py` (unpacked by the first critic).

Control in /home/user/wt/t-11066XHI, clean before and after: `9 passed, 313 deselected in 1.73s` (`check_base_red or snapshot`).

Trace runs in a scratch clone at f25d3c15; conftest.py was moved out and back, sha256 begins 176842f5 in both trees after. Passed counts were the same in both arms: 50, 50, 164, 6, 3.

Host limits: git 2.43 here, where maintenance runs in the foreground. The forge repository's own config has `gc.auto=0`, so I read both keys again in a scratch repository without it: unset before the import, `false` and `0` after.

Local push, with both settings in the environment:
```
run_command: unset GIT_CONFIG_COUNT GIT_CONFIG_PARAMETERS GIT_PREFIX; 'git-receive-pack '\''../r.git'\'''
run_command: git gc --auto --quiet
```

CI: pull request 269, run 51746634984 on 5762f92e, which holds this conftest.py byte for byte. Job `suite` (git 2.56.1): `3716 passed, 8 warnings, 35 subtests passed in 85.64s`, `ok   tests  86.4 s`, `ok   crap  0.9 s`. When I read it, `go-windows` and `go-race` were still running; the other jobs were green.

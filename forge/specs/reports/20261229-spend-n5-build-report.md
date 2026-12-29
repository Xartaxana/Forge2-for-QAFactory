# t-11584ZSB, N5: the close and the start (L-739ZSB)

Commit `e5fc09bae` on `w/t-11584ZSB`, worktree `C:/QAFactory/forge2-wt/t-11584ZSB`.

## dispatch check: no question; two silent edges named, two pages outside owns

1. Claims: all hold. `spend_share.at_session_start` drops its root (`del root`). The `.git` check was `archive_note`'s own. The branch holds N1 to N4. `test_cloud_start_script` was red before the edit. Mechanism paths are two, as said.
2. Parts: fit. Edges 1 to 5 and 7 are settled by the spec or the code. Silent, neither needing a decision:
   - Edge 6: the longest spend line is 200 characters (`spend_share.py`), so with its newline it adds 201 bytes, not 200; a non-ASCII home path or git words add more. `spend_share.py` is a non-goal, `fit()` counts bytes and `arch` is still never cut. No clip added.
   - Edge 8: the skill says "in the background" and names no other road. A foreground run cut by the host is repeated by the next send and told by the start line (edge 4). The spec's text stands.
3. Outside owns: two sentences, under `Needed from integration`.
4. Mechanism: the dispatch's line is not printed (it names two paths). Touched: `.claude/skills/session-handoff/SKILL.md (MECHANISM)`, `forge/hooks/session_start.py (MECHANISM, MECH)`, both in `e5fc09bae`.

## Items

- 1, DONE: the skill's section 5 runs `spend_share.py` after the archive; `close.md` row 5 has the clause. Files: `SKILL.md`, `forge/docs/close.md`.
- 2, DONE: `tool_note(root, tool, label)`, `archive_note` calls it, `run()` joins both lines, the docstring names the line. File: `forge/hooks/session_start.py`.
- 3, DONE: one sentence in `forge/docs/session.md`.
- Tests, DONE: `forge/tests/test_start_tools.py`, 13 added and 10 removed lines, most reworded in place.

## Effect, check, unproven

Effect: at a start in the main checkout with a setting, an old or missing send prints a `spend:` line beside the archive's; a broken `spend_share` prints `spend: not started: <why>`.
Least refuting check: `test_archive_started_only_without_root` and the `spend_share` row of `test_archive_note`.
Unproven: no live start and no live close was run; no test joins the real `spend_share.at_session_start` to the hook. With no setting the hook now also imports `spend_share` and its three modules; the time was not measured. That a session follows the skill's new line is a rule only.

## Verification (after the last edit)

Red before the code: `7 failed, 71 deselected` (`-k "archive_note or started_only"`, no attribute `tool_note`).

DoD run, `python -B -m pytest forge/tests/test_start_tools.py forge/tests/test_start_cloud.py -q -p no:cacheprovider`:

```text
FAILED forge/tests/test_start_cloud.py::test_cloud_start_script - AssertionEr...
1 failed, 81 passed in 145.16s (0:02:25)
```

The same single red as before the change (`1 failed, 80 passed`).

`python -B forge/tools/ci.py --local --head HEAD`: exit 0, 16 `ok` rows, `not judged here: crap`; the `local: false` rows were not run.

Complexity (`crap_ratchet.py --local --list`): `tool_note` 3, `archive_note` 1, `run` 5.

Ceilings (`size_ratchet.py`, exit 0; this diff touches no file they count): `rules_worker` 49997 of 50000, `rules_coordinator` 63071 of 63187, `boot_page` 6068 of 6104.

Branch test budget (`git diff --numstat origin/main...HEAD`): tests 785 added lines, code in `forge/tools` and `forge/hooks` 1017 (json not counted).

## Needed from integration

Both sentences are false once the close sends; neither file is in owns.

- `forge/docs/spend-devices.md`: replace `Counts are sent when you run this command.` with `Counts are sent when this command runs: by your hand, from the board's button, and at the close of a session.`
- `forge/docs/spend.md`: replace `It runs only when you ask.` with `This command runs only when you ask; with [a repository named for the token counts](spend-devices.md), the close of a session counts too.`

## Lines

docs: forge/docs/close.md, forge/docs/session.md -- the close sends the counts; the start names an old send
carry: L-739ZSB -- none
similar: `grep -n "not started:\|at_session_start" forge/hooks/*.py forge/tools/*.py` -> `archive_note`, `archive.at_session_start`, `spend_share.at_session_start`, `pre_compact.py:31`; each: `archive_note` changed too (reuses `tool_note`); the two `at_session_start` reused; `pre_compact.py` differs (starts a subprocess, not a module's start line).
friction: session-handoff: before/after one more call per close (`spend_share.py`, background), no new refusal; exit 3 does not stop the close.
New config keys: none. Deviations from the plan: none. Tests not written: none. Running processes left: none.
Read beyond given: `test_start_cloud.py`, `_io.py`, `forge/TESTING.md`, `forge/project/ROLES.md`, `spend-devices.md`, `spend.md`, `budgets.json`.

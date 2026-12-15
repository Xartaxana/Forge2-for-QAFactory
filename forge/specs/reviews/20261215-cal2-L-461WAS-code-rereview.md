# Code re-review: L-461WAS part C fix round (builder t-10343WAS), critic t-10350WAS

Reviewed: the fix diff c0a585cc..ca63e50d (sha256 f2bf80fb... is identical to scratchpad/t-10343WAS-fix.diff), judged against the first verdict t-10348WAS (forge/specs/reviews/20261215-cal2-L-461WAS-code-review.md).

verdict: blocker -- 1 blocking finding (R1: test lines 119 against code lines 115, TESTING item 5); failure_class: capability. F1-F4 are fixed. No logic beyond the prescriptions.

## Verdict lines

- F1 (monkeypatch.undo): fixed -- test_ratchets.py:652 sets DEFAULT_REF back to the real text (equal to ci.py:30); clean_env stays in force. Control on the old tree (git archive c0a585cc) with `FORGE_BASE=<HEAD~1> GITHUB_ACTIONS=true`: `1 failed` on test_default_base_unresolved. New tree: green
- F2 (env_door unscoped): fixed -- envs collects the leading ENVWORD words of every `seg` event; env_door joins the flags by exact name. Measured with dispatch.envs: `VAR=1 ... --opt FORGE_CI_LOCAL=1` and `MY_FORGE_BASE=1 ...` -> `when it has one`; `FORGE_BASE=x FORGE_CI_LOCAL=1 ...` -> `(--base, ci.py --local, crap_ratchet.py --local)`; a prefix on the second segment (`a && FORGE_BASE=x b`) -> `(--base)`; `echo "FORGE_BASE=1"` -> no warning. The added T17 row is the one prescribed
- F3 (crap --local unkilled): fixed -- test_crap_local_door (test_ratchets.py:166-171) goes through main; the duplicated line in test_clean_inputs is gone; test_ci_default_base row 3 was cut as the verdict named
- F4 (suppress zeros): fixed -- suppress_ratchet.py:78 `.strip("0")` is true exactly when base_of (ratchets.py:145-146) would take the value: for empty, all-zeros, and arg-zeros-with-env, both pick the default road
- beyond the prescription: none -- 4 files, 18+/9-, each hunk maps to F1-F4
- tests (Q5): blocker -- R1 (volume). Killing power is traced below. There is no duplicate row except those named in R1
- test lines vs code lines: blocker -- `git diff --numstat 3db2d1c4 ca63e50d`: tests 13+15+91 = 119, code 4+67+9+16+16+3 = 115, over by 4 (R1)
- DUPLICATION AND CONSISTENCY: none found -- grepped `environ.get("FORGE_BASE")` over forge/tools, forge/hooks and measure (ratchets.py:145 and suppress:78 only, the F4 pair the first verdict accepted); `env_prefix|env_door` (one caller each, dispatch.py:471-473). envs walks foreign_write().events twice (env_prefix, then the name set). Both use ENVWORD, so the walks agree. Folding them would delete env_prefix, which goes beyond F2's prescribed set (dispatch edge), so this is not a finding
- CODE QUALITY: fit -- env_door is 1 line; the envs comprehension nests 2 deep
- one road / VARIETY: fit -- an unknown leading variable gets `when it has one`, and nothing is refused
- class completeness: walked (a) `monkeypatch.undo` over forge/tests: only test_hooks.py:1824 is left, and it calls no base_of after it (as in the first verdict); (b) both env doors: argument, longer name, two prefixes, second segment, quoted; (c) every reader of a given base's zero rule (ratchets.py:145, suppress:78); (d) each new row under CI's tests-job env
- probe: none -- no runner with `--root` exists (tool: none yet). Killing power was traced by reading

## Findings

R1 (blocks merge; TESTING item 5; tests). The branch carries 4 more test lines than code lines. Cut these four, weakest first. Each one's behaviour stays checked by the named row:

1. forge/tests/test_dispatch_paths.py:363 `("VAR=1 python -B x.py", "when it has one"),`. The F2 row at :364 dominates it: env_door sees the same name set {VAR}, so every mutant this row kills, :364 kills too.
2. forge/tests/test_ratchets.py:636 `(None, "@c2", None, "@c2", ""), (None, None, "@c2", "@c2", ""),`. This line checks base_of's given-base road, which is base code with no change. test_budgets.py::test_raises already checks that road through both FORGE_BASE and `--base` (its `env` column), and 14 `"--base"` calls in test_ratchets.py check it too.
3. forge/tests/test_ratchets.py:520 `(LOCAL, ["--local"], "0", 0, [SKIP], ["FAIL"]),  # the flag beats env 0`. Row :519 (`--local`, env unset) kills a dropped flag. This row only kills an implementation where the env overrides the flag, which ci.local_run's `bool(flag) or ...` (ci.py:183) cannot become by one edit.
4. forge/tests/test_quality_ratchets.py:111-113. Drop the `()` case of the loop: call `run("suppress", tmp_path, "--update", "--record", "W-388")` once and keep the assert (net -1 line). The `()` case goes through ratchets.entry -> ratchets.py:553 drift_line. test_ratchets.py:233 already kills a mutant there. A mutant in drift_line's own text is still killed by the `--update --record` call (suppress_ratchet.py:76).

After the cut: 115 test lines against 115 code lines. Rerun the DoD set both ways.

## Seam and class notes

- None new. The sibling-owned seams from the first verdict (carry late, refs legacy) are unchanged by this round. The one-road residual (journal.py, session_start.py spell origin/main) still waits for the Lead's node, as the first verdict proposed.

## Spot-checks

- F3 killing power by trace: with the mutant crap_ratchet.py:223 `default_road(root)`, local is False and FORGE_CI_LOCAL is deleted, so ci.skipped_here returns False. tests_command then returns `forge/tests` and run_coverage runs. The output lacks `tests row is local: false`, so the assert fails: killed.
- F1's new line keeps GITHUB_ACTIONS deleted for the second call, because no undo runs any more.
- Mechanical layer: the builder's tails were not attached. The dispatch asked for the DoD run, so the control below is mine.

## Trail

Read: first verdict (whole); fix diff (whole); dispatch.py:440-480; ratchets.py:135-160, 545-556; crap_ratchet.py:155-230; ci.py:30, 165-190; suppress_ratchet.py:70-110; test diffs 3db2d1c4..ca63e50d (whole); test_budgets.py:138-147; TESTING.md item 5.

Commands (worktree `git status --porcelain` empty before and after):
- `git diff c0a585cc ca63e50d | sha256sum` = the carried file's sha256 (f2bf80fb...)
- DoD set `python -B -m pytest forge/tests/test_ratchets.py forge/tests/test_quality_ratchets.py forge/tests/test_dispatch_paths.py -q -p no:cacheprovider`: `349 passed in 7.27s`. With `FORGE_BASE=$(git rev-parse HEAD~1) GITHUB_ACTIONS=true`: `349 passed in 6.00s`
- old tree (git archive c0a585cc into scratchpad/t-10350WAS-1/old), same env, `-k default_base_unresolved`: `1 failed, 201 deselected`
- `python -B -c` over dispatch.envs on the five inputs above
- greps: `monkeypatch.undo` (1 hit), `environ.get("FORGE_BASE")` (2), `env_prefix|env_door` (1 caller), `"--base"` in test_ratchets (14), and the row line numbers

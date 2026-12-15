# L-461WAS code re-review 2 (t-10351WAS): R1 cut round ca63e50d..e5ee258d

verdict: fit -- 0 blocking findings. The diff makes exactly the four cuts R1 named. Test lines added are now 115, equal to code lines added (115). No cut row was the only killer of a mutant of F1-F4 or of the base diff.

## Verdict lines

- R1 cut 1 (test_dispatch_paths.py, `("VAR=1 python -B x.py", "when it has one")`): fit -- the line is removed, nothing else in the hunk changed. Kept row `VAR=1 python -B x.py --opt FORGE_BASE=1` gives env_door the same name set {VAR} through the takewhile(ENVWORD) walk. I traced the single-edit mutants against both rows:
  - `in` flipped to `not in` in env_door: both rows get all flags, so both kill it.
  - `or None` dropped: both rows give the same falsy result.
  - takewhile dropped (every word of the segment counted): only the kept row kills it, because it carries `FORGE_BASE=1` as an argument.
  - text of the `when it has one` door mutated: both rows kill it.
  The kept row dominates.
- R1 cut 2 (test_ratchets.py test_default_base, the line with `(None, "@c2", None, "@c2", "")` and `(None, None, "@c2", "@c2", "")`): fit -- removed. With a given value, base_of never enters the base-diff branch (ci.default_base and the note). That branch's mutants are killed by kept rows:
  - `return sha` changed to `return None`: killed by the `@c1` rows.
  - the note print dropped: killed by the `shown` column.
  - `set(value) == {"0"}` dropped: killed by the `"0" * 40` row.
  - `not value or` dropped: killed by the env-empty and unset rows, which go to rev-parse and Refuse.
  The given-base road is base code. A mutant forcing the default road even when a base is given is killed by test_budgets.py::test_raises rows `(2, 1, 1, ...)` (FORGE_BASE) and `(2, 1, 0, ...)` (`--base`). size_ratchet.py:224 reaches ratchets.base_of. In the test repo the default road gives no `new:` line, so the assertion `code 1` fails there.
- R1 cut 3 (test_ratchets.py test_ci_local_false, `(LOCAL, ["--local"], "0", 0, [SKIP], ["FAIL"])`): fit -- removed. I traced the one-edit mutants of `bool(flag) or os.environ.get("FORGE_CI_LOCAL") == "1"` (ci.py local_run):
  - `or` changed to `and`: killed by the kept `--local`/env-unset row and by the `--only t`/env-1 row.
  - `bool(flag) or` dropped: killed by the `--local`/env-unset row.
  - `== "1"` changed to `!= "1"`: killed by the env-0/no-flag row.
  No single edit lets env 0 override the flag. The kept `--local` row asserts a superset of the cut row's `has` and `hasnt`.
- R1 cut 4 (test_quality_ratchets.py test_suppress_python_drift_names_remedy): fit -- the loop is replaced by one `run("suppress", tmp_path, "--update", "--record", "W-388")` call with the same assert (2 added, 3 removed).
  - The dropped `()` case reached ratchets.judge, which calls drift_line(drift, mod.__file__).
  - test_ratchets.py test_clean_inputs, row `{"python": "3.0"}` (exit 3, `... py -3.0 -B forge/tools/lint_ratchet.py (Windows)`), goes through that judge call. So it kills these mutants there: the old text restored, and a wrong tool file passed.
  - The `(elsewhere)` half of drift_line and the update_with_record call site are still killed by the kept call.
- beyond the four cuts: none -- `git diff ca63e50d..e5ee258d` is byte-identical to the given diff. Its numstat is test_dispatch_paths 0/1, test_quality_ratchets 2/3, test_ratchets 0/2. Every hunk is one R1 item, and no product file is touched.
- test lines vs code lines (TESTING item 5): fit -- `git diff --numstat 3db2d1c4..e5ee258d` gives tests 12+14+89 = 115 and code 4+67+9+16+16+3 = 115, so 115 <= 115.
- tests (Q5): fit -- this round adds no row. Each removed row's behaviour is still checked: cut 1 by test_dispatch_paths.py test_env_prefix_door row 3, cut 2 by test_budgets.py test_raises env rows, cut 3 by test_ratchets.py test_ci_local_false `--local`/env-unset row, cut 4 by test_ratchets.py test_clean_inputs python-3.0 row plus the kept call.
- DUPLICATION AND CONSISTENCY: none found -- this diff deletes rows only, so no second implementation was added. I grepped `drift_line|not judged here` over forge/tests and `base_of` over forge/tools.
- CODE QUALITY: fit -- no code changed. The test edit leaves no dead loop variable.
- one road / VARIETY: fit -- not touched (test rows only).
- class completeness: walked each cut row against its kept dominator, the mutants of the base-diff branch it reached, and the other callers of the same door (size_ratchet base_of; the judge versus update_with_record drift_line sites). No sibling is left.
- hygiene: the commit message has 0 Cyrillic characters (python `re` count, positive control 3 on a Cyrillic string). The diff has no CR line endings, and neither do the base files.
- probe: none -- no runner with `--root` exists (tool: none yet; the dispatch's non-goal). I traced killing power by reading.

## Findings

None.

## Seam and class notes

- Information, not a finding of this round: `base 3db2d1c4 is origin/main: no`. origin/main is d7ed7de3, and `git merge-base HEAD origin/main` is 5680c908. The Lead's merge step owns the rebase or the conflict check.

## Spot-checks

- Cut line identities match R1's file:line quotes. Hunk offsets: test_dispatch_paths 363, test_ratchets 520 and 636, test_quality_ratchets 111-113.
- test_budgets.py test_raises carries the env column (`if env: monkeypatch.setenv("FORGE_BASE", ref)`, otherwise `--base`). Rows (2,1,1) and (2,1,0) assert `new: forge/budgets.json::factory_code`.
- test_ratchets.py has 14 `"--base"` occurrences (grep -c). This matches the first verdict's figure.

## Trail

- Read: the given diff; rereview.md R1 and its verdict lines; base diff 3db2d1c4..e5ee258d for dispatch.py, ratchets.py and suppress_ratchet.py; ci.py local_run (lines 181-193); test_dispatch_paths.py 355-375; test_ratchets.py 222-240, 505-535, 620-665; test_budgets.py 118-146.
- `git status --porcelain` in the worktree: empty before and after the runs.
- `git diff ca63e50d..e5ee258d | diff - <given diff>`: SAME.
- DoD test set in the worktree: `345 passed in 6.74s`.
- With `FORGE_BASE=$(git rev-parse HEAD~1) GITHUB_ACTIONS=true`: `345 passed in 6.64s`.

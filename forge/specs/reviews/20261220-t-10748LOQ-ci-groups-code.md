# Code review t-10748LOQ: CI groups, cards N1-N3 (L-443PGG)

critic: t-10748LOQ; tree /home/user/wt/merge-ci-groups at d67802f3 (read only); diff 0a8700c9..d67802f3; spec forge/specs/20261220-ci-groups-draft.md r1.

## Verdict lines

- N1 (ci.py, ci-jobs.json, ci.yml, test_ratchets.py, TESTING.md): fit_with_fixes -- sections 3, 4, 5 built as written; I3, I7, I8 hold by trace and by the run below; F1 (not blocking).
- N2 (dispatch.py, ratchets.py, two dispatch test files): fit -- ci_named goes through ci.expand, nothing is refused, CI_LINE and drift_line say pull request; the docstring change "every change" -> "any change" (basis_changed) keeps its meaning.
- N3 (mechanisms.json, session_start.py, critic.md): fit -- section 10 rows: 26 grouped ci:<id> costs, 57 "every pull request and every push to main" values, kept git-push rows only (pre-push, remote.json, ci.py skip); WHERE and hooks warning keep "do not run here".
- Lead d67802f3 (ci.py cost 319): fit -- `grep -c . forge/tools/ci.py` = 319.
- Tests: fit_with_fixes -- one row per behaviour, no duplicate rows, expected values from the N1/N2 cards; budget +98 test lines vs +101 code lines (numstat), rule 5 holds; F1 is a gap in killing power (by trace, not run).
- DUPLICATION AND CONSISTENCY: fit -- expand is the one expander (run_all and dispatch.py::ci_named); entries replaces the old include comprehension; tree_changes is a second `git status --porcelain` reader beside forge/tools/ratchets.py:474 and forge/hooks/_io.py:45, justified: I4 keeps ci.py runnable alone, so it cannot import ratchets.
- CODE QUALITY: fit -- no new function over 60 lines or 3 levels (run_all about 40 lines, depth 3 as before); note, not a finding: in run_all `or not ids` and the `else only` of the refusal are unreachable by trace (a known word always maps to at least one built row), kept as section 4's fail-closed guard on the under-run side.
- ONE ROAD: fit -- a row reaches an entry only through `group` (absent: its own id, entry_of) and its setup only through `setup` (absent: both); no code branch names a language. Exclusion that stays: `SETUP = ("go", "pip")` in forge/tools/ci.py names the allowed items of a data key (spec section 3), and ci.yml names `matrix.go`, `matrix.pip`; forge/tools/universality.py scans factory/ roots only, so it never sees ci.py: the carrier is this spec's section 3.
- FACTORY NODE: not a factory node -- forge CI layout; spec section 1 says `project differs / free agent: not applicable`, nothing under factory/ is touched.
- VARIETY: fit -- an unknown `setup` item or bad `group` is exit 2 naming the row and the allowed set or ID_RE (AR-9), the same shape as the existing unsupported-runner refusal; no silent default (absent setup over-provisions).
- ARCHITECTURE: fit_with_fixes -- AR-9 and AR-20 named in spec section 1 but in no commit message of the range (F2); twins walked: matrix (list step writes include/base) -> matrix job reads matrix.id/go/pip/runner and base; resolve_base -> base_for -> matrix/check/run_all.
- Ratchets: none raised -- no file under forge/baselines or forge/budgets.json in the diff.
- Mechanical layer: request (F3).
- class completeness: walked -- every `--only` reader (Grep `--only` over forge/hooks, forge/tools, forge/*.md, .claude, CLAUDE.md, measure/tools, factory/tools: only dispatch.py besides ci.py; pre-push passes none) and every trigger text the brief lists (mechanisms.json, session_start.py, critic.md, CI_LINE, drift_line, TESTING.md, ci.yml header) are changed; COORDINATOR.md, builder.md, BOOT.md, calibration.md, remote.json hold no trigger statement (Grep below). No parser of `ok   `/`FAIL` lines outside ci.py (Grep; control 2 hits in ci.py).
- probe: none -- the dispatch names the tree read only ("do not edit, commit or check out anything there"); mutate_once.py writes the target for the run.

## Findings

F1 (tests, not blocking; spec gap). forge/tools/ci.py:138 `parent = commit_of(...) if sha and on_actions() else ""`: the `sha and` guard carries I8's "a call with no merge-base keeps no base". Traced over the six T4 rows of test_ci_matrix_first_parent: rows 1-3 have a merge-base equal to the head, row 4 is off Actions, row 5 a given base, row 6 returns at line 137; no row has an empty merge-base, so a mutant dropping `sha and` survives every row (by trace, not run). Failure it would let through: a workflow_dispatch of an orphan branch (no history shared with origin/main) on Actions gets `<head>^1` as base where I8 keeps none. The spec's T4 list omits this row, so this is a spec gap; fix (optional): one T4 row with an unrelated root as head -> "".

F2 (architecture, not blocking). Spec section 1 names AR-9 and AR-20; `git log --format=%B 0a8700c9..d67802f3 | grep AR-` gives 0 hits. No reader is starved. Fix: the squash commit or PR text names "AR-9 (new refusals name row and allowed set), AR-20 (no ratchet raised)".

F3 (mechanical layer, request, not a code defect). N1 DoD asks `test_hooks.py -k "pre_push_ci or pre_push_run_ci or dirty_main"` (5 tests: collect-only lists test_pre_push_run_ci_sets_local_flag, test_pre_push_dirty_main_judges_a_clean_head, test_pre_push_ci_gets_origin_main_as_base[False|True], test_pre_push_ci_without_origin_main_runs_with_no_base); the attached runs select 3 of them (`-k "where or hooks_text or pre_push_ci"`, 8 collected). The `ci.py --local --only quick-a --head HEAD` tail is also not attached (the integration ran ten named rows). By trace I5 holds (only None: every built row, tree_changes only on Actions, lines gain a seconds suffix), but the Lead attaches both tails before accept.

## Seam and class notes

- secrets: the change does not alter its judgement. Command and fill unchanged; on Actions the base differs only on I8 events (a zero `before` with merge-base == head: today exit 3 red, now `<head>^1..<head>`, where secret_scan's L-526LOQ skip of commits on a remote ref may leave nothing to scan, the commit having been judged by its PR run); off Actions resolve_base never reaches the new branch (on_actions false) and default_base is untouched. secret_scan reads blobs by `git cat-file`, not the working tree, so sharing a checkout in quick-a does not reach it. The local red is the origin/main..HEAD range of a non-squash tree.
- Setup per entry (ci.py matrix, run here): 12 entries, go true on all, pip false on install-smoke, quick-b, go-cover, go-crap4go, quick-c, go-staticcheck, go-race, go-windows, install-smoke-windows. Members of pip-false entries run go_checks.py, install_smoke.py, factory_build.py; their imports reach ratchets/ci/words/journal only (Grep of non-stdlib imports: no pytest, coverage, pyflakes, vulture, yaml; positive control crap_ratchet.py:159 `import coverage`, measure/tools/arm.py:596 `import yaml`). No setup:[] row calls `go` (Grep; control mutate_once.py:23). price.py has no yaml import and sits in quick-a (pip true) anyway.
- Group failure: run_all prints `FAIL <id> (exit n)  <s> s`, on Actions `::error title=<id>::`, then `failed: ...` and exit 1 (T2 rows); an unknown or empty word refuses before any row runs.
- all-green: no hunk in its job; `needs: [list, matrix]` and `needs.matrix.result` cover every strategy entry as before.
- on: block equals section 5. Fork PRs run on `pull_request` as before; a branch with no PR or a conflicting PR has no run, which R3 and the three texts name (draft PR, merge main in, dispatch second).
- resolve_base on a push to main: `before` is a commit in the fetch-depth-0 clone -> line 131 returns it, the new branch is not reached (I8).
- R1 (branch protection on the 26 retired job names) stays the owner's check before merge, spec section 9 Lead.

## Spot-checks

- I7: ci-jobs.json old vs new, rows compared without group/setup: 35 = 35 rows, same id order, 0 rows differ (python compare below).
- I1: test_ci_setup_steps_in_workflow green in my run; ci.yml header names `go`, `pip` only as flags.
- `ci.py matrix` count 12 reproduces the integration claim.
- Hygiene: CR count 0 -> 0 in all 12 files; Cyrillic 0 in the changed package files and the range's commit messages (control: 73 in the spec file).
- Base: merge-base(36a49bab = origin/main in the main checkout, d67802f3) = 36a49bab: the branch holds origin/main.

## Trail

Read: spec whole; `git diff 0a8700c9 d67802f3` for every file (mechanisms.json as --word-diff); ci.yml whole; ci.py resolve_base, helpers (commit_of, on_actions, default_base, base_for), run_all..check; dispatch.py ci_named, ci_lines, ci_only_lines; secret_scan.py def lines; COORDINATOR.md line on the CI canon.
Commands (output verbatim, trimmed):
- `git status --porcelain` -> empty (before and after).
- `python -B forge/tools/ci.py matrix` -> `12` and the 12 entries above.
- control re-run: `pytest -q forge/tests/test_ratchets.py -k "ci_run_all or ci_group_refused or ci_matrix_first_parent or ci_matrix_groups or ci_real_list or ci_setup_steps or ci_tree_change or ci_every_built"` -> `37 passed, 189 deselected in 0.54s`.
- `pytest --collect-only test_hooks.py -k "pre_push_ci or pre_push_run_ci or dirty_main"` -> `5/351 tests collected`; `-k "where or hooks_text or pre_push_ci"` -> `8/351`.
- `grep -cE 'every push and (pull request|PR)' forge/mechanisms.json` -> 0; `every push(?! to main...)` -> lines 31, 38, 42 (pre-push, remote.json, ci.py); `every pull request and every push to main` -> 57.
- `grep -c . forge/tools/ci.py` -> 319; ci-jobs.json 35 rows, 34 built.
- `git diff --numstat` -> ci.py 93/16, dispatch.py 8/6, test_ratchets 89/3, test_dispatch_checks 6/0, test_dispatch_paths 3/1.
- Greps with controls as named above: `--only` readers; trigger texts (`CI (runs|judges|run)...|on every push|every change`, hits CI_LINE, drift_line); `"ok   |FAIL \(` parsers; `--porcelain` helpers; `actions/runs|event=push` readers (no tool reads runs by event).

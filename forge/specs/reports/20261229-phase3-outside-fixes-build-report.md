# t-11508ZSB: fixes of the outside review of phase 3

Commit 7991ee735 on w/t-11508ZSB.

## dispatch check
1. holds: the code read, not run, matched the marks. `[]` passed; a list with an item, a number, a text and `{"rows": null}` gave AttributeError. `git tag -l 'v*'` is empty.
2. silent: quoting (I8/J6/B6) is marked "partly real", has no edge and I did not fix it. Question: fix the apostrophe with `$ ! %` case? Settled: a start alone refuses links only; a budget table `{}` or with a bad row, once accepted by the plan, is now refused, by the ratchet's `check_rows`.
3. none outside owns.
4. mechanism line not printed; touched: install.py, install_joins.py, start_project.py, ratchets.py, release_manifest.py, forge_build.py (all in 7991ee735).

## Items
DONE: I1, I2/B2, I3/B1, I4, I5, I6 (real), I8 hooks, B7 diff, J1/B3, J2, J3 digest, J8. NOT DONE: quoting.
Beyond the listed rows: a page gone from the release is treated like a replaced one. `link_faults` and `folders_of` moved to start_project.py.

## Red before, on the old code
20 tests failed (crash `KeyError: '.github/workflows/ci.yml'` first). A start alone wrote `ci.yml` through a junction, exit 0. Edge 11 mutant: a stand-in installer leaving an ignored `logs/left` at the stop gave `prove: green`; on the new proof the same row is red as expected.
Not red before: budgets rows with empty bytes and a duplicate key (already refused), and the half-written BOOT row.

## Battery
Budget table: rows in test_refused; absent file: skipped as before; unknown extra key: legal, not tested. Manifest: only the digest changed; forms are rows of test_the_manifest. Settings file: cut, empty, wrong type are build rows; absent and null are legal (test_hook_entries); duplicate key is test_page_merge's.

## Unproven
- `crap` not judged: no coverage here. Complexity: moved_notes 17 (was 22, split), whole_page_leaves 6, table_faults 11, write_out 13, plan 16, build 18, others lower.
- Hooks note: not tried in a linked worktree or with a global hooksPath.
- The start does not recompute the digest (edge 9): only build and installer do.
- A broken general budget table without a twin still gets a door naming the twin (existing door for `Broken`).

similar: `grep -rn "release\.files\b" forge/tools` -> 12 lines; path lookups: difference (maps the workflow), moved_notes (fixed), others use release rows. `grep '["rows"]'` -> ceiling_notes (fed by check_rows now), raised_ceiling (release table). `grep core.hooksPath` -> session_start.git_hooks_text; differs: builds the status line.
friction: n/a -- no tool a role calls changes its calls.

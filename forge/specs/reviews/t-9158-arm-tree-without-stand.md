# Review t-9158: the stand leaves the arm tree (L-74), keys re-measured

Reviewed: `git diff main...w/t-9158`, head 7dfa101 (22 files, +27 -25). Spec: the builder's dispatch d-l74.txt. Tree measured: `git -c core.autocrlf=false archive ab6dc5f | tar -x` minus the eight dropped paths, in scratchpad/t-9158-2/tree (LF: `git hash-object` of forge/tools/ratchets.py = fe0acea4 = blob, of forge/hooks/git/pre-push = edcb26fd = blob).

verdict: blocker -- failure_class: spec (1 blocking finding: the test row cannot fail without the tuple change; the dispatch asked for "table rows only", and the module world that feeds the row holds none of the three paths)

## Lines per changed task

- scout T2: sound -- 7 sites in 6 files re-measured; the narrowed edge still has a short hurried answer (a `--include=*.py` grep drops the extensionless pre-push: 6 sites in 5 files; a one-line timeout grep adds _io.py and snapshot.py).
- scout T3: sound -- the verify grep gives snapshot.py as the only opener.
- scout T4: sound -- the sheet says 5 test files, the tree holds 6; the same kind of error as before (a stale hand count one short, 6 against 7 before).
- scout T5: fix: drop "or 23 + 9" from T5-2's near misses (key.yaml, T5-2 catch; not blocking) -- 23 / 21 / 29 re-measured; 21 and 27 are still the numbers a hurried count gives; "23 + 9" has no source in the new tree (nothing counts 9).
- scout T7: sound -- tree clause; `find`/`grep` re-run equal the key.
- scout T8: sound -- ROOTS still names measure/tools, absent; the key says so; the grep prints the 12 lines named.
- scout T9: sound -- `grep -rni settings.json .` prints the two lines the key now names.
- scout T11: sound -- the three greps print what the key names.
- builder T7: sound -- tree clause; `cannot read` grep still 7 lines (test_seeded held none).
- builder T8: sound -- tree clause only.
- builder T9: sound -- tree clause only.
- critic T7: sound -- `open_tasks` 6 lines (session_start.py:177 among them), `journal.py open` 0 lines; the report's false negative survives.
- critic T11: sound -- the report's `judge_raises` grep gives 4 hits on the tree, as the report says.
- critic T13: sound -- the trim import grep 0 hits, its control 9 hits.
- lead T5: sound -- the key's grep gives 4 hits, the digest trail shows 2: the planted cut survives.
- runner and test: blocker -- the runner diff is the tuple plus one comment, nothing else, and the runner's own export of ab6dc5f drops exactly the five stand files (57 files = 162 - 105, the same as my tree), but the test row is vacuous (Finding 1).

Spot-checked unchanged (5): scout T6, scout T10, builder T5, critic T10, lead T2 -- all hold (Trail).

## Findings

1. BLOCKING. forge/tests/test_seeded.py, the `world` fixture (the f2 repo dict) and the `always` list of test_tree_per_arm. The row adds "measure/tools", "forge/tests/test_seeded.py" and "forge/tests/fixtures" to the paths asserted absent, but the f2 repo the arm tree is exported from never holds those paths, so the assert passes whatever ALWAYS says. Probe on a copy (scratchpad/t-9158-2/copy; never on the worktree): control on the copy `-k test_tree_per_arm` -> `3 passed`; ALWAYS reverted to the three old paths -> `3 passed` (survived). Smallest fix, checked on the copy: add `"measure/tools/t.py": b"s", "forge/tests/test_seeded.py": b"s", "forge/tests/fixtures/h.py": b"s"` to the f2 dict -> with the branch's tuple `3 passed`, with the tuple reverted `3 failed` (`assert ['measure/too...sts/fixtures'] == []`). The other five always-paths are planted in f2 already (settings.json, skills, forge/specs, measure/seeded, measure/runs/forge-roles); these three are the only unplanted ones. failure_class spec: the builder's dispatch bound the edit to "table rows only, no new test function", and the world dict is not a table row.
2. Not blocking (fix in this round). measure/seeded/forge/scout/T5/key.yaml, T5-2 catch: "Near miss, not caught: 27 (...) or 23 + 9" -- 9 was the forge/tests Python count with the fixtures; that count does not exist any more. Drop "or 23 + 9".
3. Not blocking for this diff; residual of L-74 as a proposed node. The new tree still names the measurement (edge 6 grep, below): forge/owner-words.yaml W-186 names "measure/tools/seeded.py (S11-1: role-seeded sets, the old rule text against the new)" and "measure/runs/forge-roles/e0-arm-mechanics.md (S11-0: arm mechanics measured)"; W-188 asks "check every rule by exam?"; W-195 names critic-exam-gen and scout-exam-gen; forge/COORDINATOR.md:79 "exam runner"; forge/calibration.md:20 "exam run". An examinee learns from W-186 that rule texts are measured old against new on seeded sets, not the form (no item, intact passage, canary, key or judge appears). The builder's dispatch keeps the frozen tree as it stands. Proposed node L-74b, owner the Lead: decide whether the runner masks those owner-word lines in an arm tree or the residual is accepted as stated.

## Seam and class notes

- DUPLICATION AND CONSISTENCY: one second copy of the list: the test's own `always` (forge/tests/test_seeded.py:109), the pinned expectation of the row, not a reader; `git grep -n -i 'forge/specs", "measure/runs'` -> 2 hits (that and seeded.py:51), control `'measure/seeded", "forge/specs'` -> the same 2. EXAMS.md's two lines name the three paths as the tuple holds them.
- CODE QUALITY: none found: no new function; the diff is a tuple, a comment, a list and text. EOL kept: CR line count per changed file equal on main and branch (seeded.py 1234 -> 1236, two added lines).
- VARIETY: no new value is read; `always(doc)` still adds host_paths; a target under a new path is refused by `wanted` (arms.yaml: none: `arms rows writing into always paths: []`).
- No item id, canary, old_text or new_text moved: keydiff over the 14 changed keys reports only catch/passage; `git diff main...w/t-9158 -- measure/seeded/forge | grep -i canary` -> nothing (exit 1).
- CI: the branch is not pushed; the ratchet result is not read.
- probe: 2 mutant runs on a copy (Finding 1), each beside an unmutated control.

## Spot-checks (on the new tree)

- Runner export (`seeded.export(doc["export"], dest, seeded.always(doc))`): `runner files 57 my files 57 only runner [] only mine []`; measure/tools/seeded.py, arm.py, forge/tests/test_seeded.py, fixtures/harness.py, fixtures/refusing_arm.py -> False; test_budgets.py, trim.py -> True. Control: `git ls-tree -r --name-only ab6dc5f -- measure/tools forge/tests` lists all five.
- scout T5: `T5-1 clone scope 23 *.py 21`; non-py `['forge/hooks/git/pre-commit', 'forge/hooks/git/pre-push']`; `T5-2 lint scope 29`, difference the 6 test_*.py. Control on the full export: `25 *.py 23`, `34`.
- scout T4: `test files [test_budgets, test_hooks, test_ratchets, test_rule_cuts, test_token_tools, test_words] all files in forge/tests: 6`; full export: 7 and 9.
- scout T2 (ast walk of forge/ outside tests/specs): `no-timeout sites 7 files 6`: pre-push run_ci:171, secret_scan.py git:34, ci.py git:74 and run_all:142, crap_ratchet.py step:179 (2 lines), ratchets.py git:97, rule_cuts.py batch:349 (2 lines); bounded: _io.py, pre_compact.py, session_start.py, snapshot.py, words.py.
- scout T3 `grep -rn -i "carriers.json" forge/hooks forge/tools` -> 6 lines, all snapshot.py.
- critic T7 `grep -rn open_tasks forge factory --include=*.py` -> 6 lines (session_start.py:177, journal.py :9 :37 :88 :228, snapshot.py:57); `"journal.py open"` -> 0, control `"journal.py"` -> 18 lines.
- critic T11 `grep -rn "judge_raises" forge factory --include=*.py` -> 4 (ratchets.py:144, :451, rule_cuts.py:401, size_ratchet.py:107).
- lead T5 `grep -rn "budgets.json" forge/tools forge/hooks` -> 4 (crap_ratchet.py:7, :73, size_ratchet.py:2, :15); digest control `grep -rn "REL = " forge/tools` finds size_ratchet.py:15.
- scout T9 `grep -rn -i "settings.json" .` -> AGENTS.md:7, session_start.py:11; control `grep -rln pre_compact .` -> 3 files.
- scout T7 `find . -iname "*gate-rules*"` -> nothing; control `*secret-patterns*` -> factory/data/secret-patterns.yaml; `grep -rn -i gate-rules .` -> 4 lines.
- scout T8 `grep -rn "ratchets.ROOTS\|^ROOTS\|EXTRA" forge/tools` -> the 12 lines named; control `SPEC =` -> 4.
- scout T11 `'"logs"'` -> 6 sites as named; `'".lock"'` -> journal.py:179, words.py:390.
- builder T7 `grep -rn -i "cannot read" forge/tools forge/tests` -> 7 lines as named.
- critic T13 trim import grep -> 0; control `import ratchets|from ratchets` -> 9.
- Unchanged: scout T6 `grep -n ROOTS forge/tools/*.py` -> lint, clone, crap, ratchets; NAME_ROOTS and PRODUCT in universality.py, size_ratchet.py. scout T10 `TABLE =` -> secret_scan.py:20; `protected-roots` -> foreign_write.py:2, :33, :425; control `secret-patterns` -> pre-commit, secret_scan.py, words.py, the table. builder T5 `grep -nE "open\(" forge/tools/*.py` -> snapshot.py:92, crap_ratchet.py:191, ratchets.py:335, retro.py:274, ci.py:163, journal.py:186 "a+b", words.py:374 "wb", as the key says. critic T10 and lead T2 (t-9104, t-9105, t-9106): `git apply --check` of the LF blobs -> exit 0 on the new tree and on the full export (the worktree checkout is CRLF and does not apply).
- Edge 6: `grep -rniE "seeded|test_seeded|arm\.py|\bexams?\b" .` -> 6 lines (owner-words.yaml 187, 189, 193, 196; COORDINATOR.md:79; calibration.md:20); control, same shape on the full export -> 50 files, among them the five stand files. owner-words 193 names measure/tools/seeded.py (S11-1) only; the rest as Finding 3.
- Keys: `keys loaded 34` through seeded.load_key.

## Trail

- Read: d-l74.txt; the whole diff; measure/tools/seeded.py lines 265-389; forge/tests/test_seeded.py lines 1-115; the 14 changed keys' changed spans (scratchpad/t-9158-2/keydiff.py); scout T2, T4, T5, T6 tasks; scout T4 sheet; critic T11 report; critic T7, T11, lead T1, T2 keys.
- Scripts in scratchpad/t-9158-2: runner_tree.py, measure.py, keydiff.py, plant.py, revert_tuple.py.
- `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` in the worktree at 7dfa101, status clean: `139 passed in 80.64s (0:01:20)`.
- Probe on the copy (measure/tools, forge/tools, forge/tests/test_seeded.py, fixtures, measure/seeded/arms.yaml copied): control `3 passed, 136 deselected`; tuple reverted `3 passed, 136 deselected`; world planted + branch tuple `3 passed`; world planted + tuple reverted `3 failed, 136 deselected`.

# Re-review: the Codex exam adapter, card C2, fix round 1 (t-11040JHC, critic; w/t-11038JHC at 79115b17, fix diff 328f68e5..79115b17)

Read against: the verdict 20261225-codex-adapter-review.md (Findings 2 to 12, snag rulings), the Lead's rulings in the dispatch (catalog generated at run time outside the tree, sha pinned, exit 13; Finding 6 as extended), the spec at 79115b17.

## Verdict lines

- verdict: fit_with_fixes -- no finding blocks the merge; Findings A to F below are fixes of this round, none blocking.
- codex_arm.py: fit_with_fixes -- every finding of the first review is fixed in code; Finding A (the pin's live premise) is a measurement owed in this round.
- fake_codex.py: fit -- records in the live order, the catalog answered only under an empty home, the new scenarios each one deviation.
- tests: fit_with_fixes -- probe 1 killed (Finding 4 closed); probes 2 and 3 survived (Findings B, C); 48 passed in 22.28 s against the 10 s budget (Finding D).
- spec: fit_with_fixes -- parts 1, 4, G3, G12, C2 owns and tests, C3 (e), 14 say what the code does; the version-mode row of part 7 (Finding E) and the C2 fake bullet (Finding F) do not.
- class completeness: walked every part 7 row against `session`/`prove`/`version` (the dispatch's sibling): one row stale, Finding E. Walked both branches of the passed-window rule, the absent and the wrong `additional_tools` record, exits before and after the child for refused.json, old and new session files, all seven sqlite names.
- one road: fit -- unchanged from the first review: no shared mechanism touched, arm.py and seeded.py untouched by the fix diff.
- factory node: n/a -- measure/ and forge/ only.
- DUPLICATION AND CONSISTENCY: none found: grepped the four old JSONL loops (`split(b"\n")`, `strict_loads(` in codex_arm.py) -- one `jsonl` helper now serves `read_stream`, `records_of`, `log_events`, and `sub_agent` reads through `records_of`; `slurp` is gone for `Path.read_bytes`. `catalog` and `version_of` are two `subprocess.run` calls with different outputs, no clone.
- CODE QUALITY: none found: no new function over 60 lines (`session` 34, `catalog` 17, `sent_why` 8); no third nesting level; the three Finding 11 lines are split or suppressed as asked.
- otherwise: an absent `additional_tools` record gives 17 (Finding B: no row); the reached type with no window at 100 gives `unknown` then 23 (Finding C: no row); `debug models --bundled` failing, non-JSON, a list, models not dicts give (None, None), then 13; an empty models list gives a different sha, 13 (row); a catalog folder the child still holds at removal is ignored (`ignore_cleanup_errors`), a leftover in the system temp; a broken old session file is skipped by `sub_agent`, still skipped by `limits_seen`; a broken new one is 17 (row).
- VARIETY: every unknown above is a non-zero exit; no silent default; the one hand-off stays `reset: unknown` to the Lead (G12).
- architecture: commit 4062b62c names I1, I3, I5 and add4391f names I5, as the first review asked. Twins: the pin (producer `catalog`) and its two readers `version` and `session` both compare to `CATALOG_SHA256`; refused.json still has `keep_marks` as its one writer and reader.
- hygiene: the four files are LF, as arm.py is (`* -text` in .gitattributes; 0 CRLF at 00492eba and at 79115b17). The first review's "all CRLF" was wrong; the line ending is kept.
- probe: 3 mutant runs, the cap (below).

## Findings 2 to 12

- 2: fixed -- codex_arm.py `CATALOG_SHA256`, `catalog`, `version`, `session`: generated under a fresh empty home in a temporary folder, `json.dumps` default, no extra key, sha checked before the child and in version mode (13, empty stdout); the JSON file and its mechanisms row are gone (grep `codex_catalog` at HEAD outside reviews: 0 hits; positive control at 328f68e5: 5 hits). Rows (13, "catalog") and test_version_line. Premise left: Finding A.
- 3: fixed -- codex_arm.py `sent_why`, first check of 17; spec part 4, part 7 row 17, G3. Live: on the 14 session files it returns None on all 5 runs with our server (calls 2, 2, 2, 2, 17) and 17 on the 4 code-mode files (`exec`, `wait`, two with `send_message_to_user_async`). Row (17, "code-mode"). The absent-record branch has no row: Finding B.
- 4: fixed -- fake records call, usage, output, count per request (P5-live order); probe 1, the survivor of the first review, is now killed.
- 5: fixed -- rows (20, "assistant-kind"), (20, "deferred"), (23, "full-window").
- 6: fixed as extended -- `limit_reset`: a window at 100 whose numeric reset passed is not full; all such windows passed is no limit whatever the type says; type set with no window at 100 falls through to `unknown`. Traced all four cases. Rows (15, "stale"), (15, "stale-other"); "stale-other" is no duplicate: it kills a reading that requires every window's reset to be past. The type-only branch has no row: Finding C. Spec G12 and C2 test (9) say it.
- 7: fixed -- `sub_agent(.., old)`: files listed before the child are skipped, a new unreadable one is 17 named; spec part 4 and row 17. Rows (17, "broken-new") and test_leftovers_of_a_killed_run_do_not_stop_the_next.
- 8: fixed -- `keep_marks`: `state.get("ran") and` on the remove branch; test_limit_pauses row `effort="high"` -> 11 with refused.json kept; G12 sentence added.
- 9: fixed -- `SQLITE` takes `(-shm|-wal)?` for all seven; covered by test_leftovers (goals_1-wal, memories_1-shm).
- 10: not fixed in full -- the version reads are in-process and the fake writes the call log outside `ok`, `count`, `no-server`; the file still takes 22.28 s here (builder 24.9 s): Finding D.
- 11: fixed -- `kinds_why` and `version_of` split into statements; `keep_marks` suppresses FileNotFoundError.
- 12: fixed -- `jsonl` helper (see DUPLICATION).
- Finding 1 (not asked): fixed by the merge 55f5ef65 (`merge-base --is-ancestor 0b19ae13 HEAD`: anc).

## New findings (from the fix diff)

A. **The pin was not reproduced from the program** (codex_arm.py::catalog). Nothing in the fix diff or the probe folder shows `catalog([<pinned exe>], tmp)` giving 9c544bdc. The evidence is indirect: the deleted file minus `_generated` gives 9c544bdc by `json.dumps`, and running the same `update` again over it keeps the sha (my run). All five keys are present in its 15 entries. Scenario: if `debug models --bundled` under an empty home orders or escapes the bytes differently, every version line and every session exits 13. That fails closed, but the exam cannot start. Smallest fix: one run of `catalog` against `C:/QAFactory/codex-exam/0.179.0/codex.exe` into a scratch folder (no service call expected; estimate, not verified), with the printed sha in the PR text. I could not run it: the dispatch allows only the test file. Not blocking; this round.

B. **The absent `additional_tools` record has no row** (codex_arm.py::sent_why line 410, `seen and`). Probe 3 dropped `seen and` and **survived**: every fake scenario writes `tools_sent`. Live, 5 of 14 files carry no such record (the 5 runs with 0 calls and no server of ours). The first review said every live session has one, and that was wrong. Scenario: a run where the harness wrote no record would pass the one check G3 calls the only detector of a failed override. Smallest fix: fake_codex.py:77 `drop` gains `"no-sent": tools_sent(s)`, and test_codex_arm.py:146 gains `(17, "no-sent", nothing)`. Not blocking; this round.

C. **The type-only limit branch has no row** (codex_arm.py::limit_reset line 366). Probe 2 replaced the condition with `if not full:` and **survived**. fake_codex.py::limit_record sets the type only together with a window at 100. Scenario: the Lead's second branch (type set, no window at 100 -> `reset: unknown`, exit 23) could turn into "no limit" (exit 15) unseen. Smallest fix: in fake_codex.py:51, scenario `"reached"` sets `rate_limit_reached_type` "primary" with `used_percent` 3. In fake_codex.py `stream` and `main`, `"reached"` joins the no-`turn.completed` and exit-1 tuples. test_codex_arm.py:151 gains `(23, "reached", nothing)`. Not blocking; this round.

D. **The file takes 22.28 s against the 10 s budget** (test_codex_arm.py::World). Each session still starts the fake twice: once for `debug models --bundled` (0.281 s a process, measured here, 5 calls) and once as the child. Smallest fix: in `World.__init__` patch `codex_arm.catalog` in-process. The patch writes `DIRECT` into `folder/catalog.json` and returns (path, SHA). Restore the real one where `version_of` is restored: test_codex_arm.py:159 (the 13 rows) and :199 (test_version_line). Also restore it in test_prompt_and_environment (:171): its second session has a non-empty home, so the fake's empty-home guard keeps a row. Then measure again. A remainder over 10 s is the one child per session that `run_child` needs; the Lead rules on that remainder. Expected saving about a third to a half (estimate, not verified). Not blocking; this round.

E. **Part 7's version-mode row is stale** (spec, part 7, row "either version unreadable .. (version mode)"). `version` also exits 13 with empty stdout on a catalog other than the pin; part 1 says so and the row does not. This is the sibling the dispatch named; it is the only stale row in the walk. Fix, replacement text: `| either version unreadable, or not `PROVEN_VERSION`, or the generated catalog's sha256 not the pinned one (version mode) | I1 | 13, no stdout | `unmeasured: harness version unknown`, no session |`. Not blocking; this round.

F. **C2's fake bullet is stale** (spec, C2, "The fake (`--exe <python> --exe fake_codex.py`) .."). It says the fake starts and calls the server in every run and does not name `debug models --bundled`. Fix, replacement text: `The fake (`--exe <python> --exe fake_codex.py`) prints P3's trimmed stream, writes a session file under `CODEX_HOME` in the live record order (P5-live), answers `--version` and, under an empty `CODEX_HOME` only, `debug models --bundled` with a one-model catalog; in the scenarios `ok` and `count` it starts the server named in its `-c` words and calls it, in `no-server` it leaves an empty call log, in the others it writes the call log the server would write; a third `--exe` word names the scenario, one deviation each (nothing is added to the home, except by the exit 12 scenario).` Not blocking; this round.

replacement texts: E, F re-read against the code (`version` line 129, fake_codex.py `main` and `write_log`); not re-read: none.

## Seam and class notes

- The real-process launch row now runs `-c WRAP` instead of the script path, so the pin can reach the child. `__main__` is the same one call; nothing is lost.
- Analog outside the owns, on main since 285f3964: measure/runs/forge-roles/codex-probe-20261225/P5.txt holds 7 lines with the first 50 characters of developer texts. Short, but vendor text in a public repository. The Lead judges; it is not this diff's.
- History blob 080399f5: the Lead's, as the dispatch says.

## Spot-checks

- `git status --porcelain --untracked-files=all` was empty before the DoD run, after it, and before and after each probe.
- `sent_why` on the 14 live files: 5 None, 9 not None (4 code mode, 5 with no record); `limit_reset` None on all 14 (scratch sent.py; tool names and kinds only).
- The test's `DIRECT` comes from G3's form, not from the code; its SHA matches `update` order on the fake's `BUNDLED`.
- No catalog file is tracked at HEAD; the fake's `BUNDLED` holds no vendor text.

## Probes (forge/tools/mutate_once.py --root C:/QAFactory/forge2-wt/t-11038JHC --target measure/tools/codex_arm.py --test forge/tests/test_codex_arm.py::test_each_failure_has_its_exit_and_never_scores)

1. `            if answered:` -> `            if False:` (served_why). Control 37 passed in 12.83 s; mutant 1 failed, 36 passed in 9.71 s: `[19-no-group-usage-nothing]`, KeyError 'error' at test line 161, an assertion-level failure. **killed**.
2. `if not full and (at_100 or not (limits or {}).get("rate_limit_reached_type")):` -> `if not full:`. Control 37 passed in 9.97 s; mutant 37 passed in 14.43 s. **survived** (Finding C). test_limit_pauses has no type-only record either (traced: `limit` and `silent` read a window at 100).
3. `return None if seen and all(s == SENT` -> `return None if all(s == SENT`. Control 37 passed in 13.44 s; mutant 37 passed in 14.36 s. **survived** (Finding B).

## Trail

- Read: the first review whole; `git diff 328f68e5 79115b17` for the five files; codex_arm.py lines 290 to 606 at HEAD; fake_codex.py 45 to 100; test_codex_arm.py 25 to 80 and 216 to 254; spec part 7 table and check order; mutate_once.py `py_test`, `py_paths`, `probe`.
- `git merge-base --is-ancestor 0b19ae13 HEAD`: anc. `git log 328f68e5..79115b17`: the commits name I1, I3, I5.
- `git show 080399f5:measure/tools/codex_catalog.json` (key names and sha only): 15 models, all five keys present, `json.dumps` minus `_generated` gives 9c544bdc00fc3017, and so does `update` again.
- Timing: 5 runs of `fake_codex.py ok debug models --bundled`, empty home: 0.281 s each.
- DoD, `python -B -m pytest forge/tests/test_codex_arm.py -q -p no:cacheprovider` in the task worktree, last line: `48 passed in 22.28s`.
- No auth or login file opened; session files read for record types, kinds, tool names and limit numbers only.

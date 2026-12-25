# Review: the Codex exam adapter, card C2 (t-11039JHC, critic; reviewed w/t-11038JHC at 00492eba, diff against 75be63c1)

Spec read: `forge/specs/20261224-codex-exam-adapter-spec.md` at origin/main a75b13c8 (r3: parts 0 to 7, C2, G1 to G13, the fix-round lines). The branch's own copy is r2 (Finding 1).

## Verdict lines

- codex_arm.py: blocker -- Findings 2 and 3 block (failure_class: spec, because G3 asked for the extra first key and G3's detection of a failed override does not hold live). Findings 6 to 9 and 11 are fixes before merge.
- tree_tools.py as the adapter starts it: fit -- argv `[sys.executable, -B, tree_tools.py, --root <cwd>, --log <home>/calls/<hex>.jsonl]` is byte-equal in form to the P5-live line 11 command. The server resolves the root itself. The log lies outside the tree, so neither Read nor git status sees it, and it matches HOME_FILES.
- fake_codex.py: fit_with_fixes -- its record order is not the live order (Finding 4). It writes no assistant or developer kind outside the allowed ones (Finding 5).
- tests: fit_with_fixes -- probe 1 survived (Finding 4). Two G4 refusals have no row (Finding 5). The file runs 70.4 s against the 10 s budget (Finding 10).
- class completeness: walked the part 7 exits in order, the G12 mark life cycle, the home list against the live home, record types and kinds against all 14 live session files, and the group bounds against the live order. Neighbours on the same surfaces are Findings 5, 7 and 9.
- one road: fit -- I6 holds: seeded.py and arm.py are not touched, and the harness is reached only by the `launch` data row. Codex names stand only in its own adapter, as part 0 and I6 allow. There is no shared mechanism with a per-harness branch.
- factory node: n/a -- the diff is measure/ tooling, not factory/. forge/tools/universality.py scans factory/ only (its docstring), so `project differs:`, `free agent:` and the harness answer are not owed.
- DUPLICATION AND CONSISTENCY: Finding 12.
- CODE QUALITY: Finding 11. No function is over 60 lines and nothing nests 3 deep. The largest are `session` at 29 lines and `prove` at 25.
- otherwise: these unknown inputs were tried. An unknown stream item reaches 16. An unknown record type reaches 17. A new home name reaches 12. A missing `resets_at` gives `unknown`, then 23 until the Lead acts. A string reset in paused.json reaches 10. A reroute with no second id reaches 16. An unknown `rate_limit_reached_type` value gives `unknown`. A home path with a non-BMP character makes a surrogate `\u` pair that TOML refuses, so the `-c` is refused (Codex then exits non-zero, 15; estimate, not run). A stale limit window is wrong (Finding 6). A broken foreign session file is wrong (Finding 7).
- VARIETY: axis 8 (harness) is held by the row and `SWITCHES`. Every unknown value is a non-zero exit. The one hand-off is `reset: unknown` to the Lead, a role tier, by G12 and D-100CWD.
- architecture: I1 to I5 and I7 are touched. The twins were walked with positive controls:
  - The tree_tools log (producer) and `log_events`/`tools_why` (reader): live, 2 calls in the log = 2 in the session.
  - The session file (Codex) and `read_session`/the proofs: all 14 live files pass.
  - paused.json: `write_pause` writes it and `paused()` reads it. The C4 summarise copy will also read it (not built).
  - refused.json: `keep_marks` is its only writer and reader.
  - The commits name none of I1 to I7. That is a finding: the fix commit names them.
- probe: 3 mutant runs, the cap (below).

## Findings

1. **The branch base holds spec r2.** 75be63c1 does not contain 0b19ae13: `git merge-base --is-ancestor` says notanc. Its spec has no G lines, while the code follows r3. Scenario: the fix round edits G3 and part 1 on r2 text, and the merge conflicts or drops r3. Smallest fix: merge origin/main into w/t-11038JHC before the spec edit. Fix before merge.

2. **The committed catalog's bytes were never run live** (codex_arm.py::CATALOG, measure/tools/codex_catalog.json). The committed file has sha256 0ee7571f… and carries an extra top key `_generated` (G3: "says so in its first key"). Without that key, compact `json.dumps` gives 9c544bdc00fc30177de41a5391cb77da5ed08b1d1ac360dff7ed4067ad90b7ac. That is exactly the catalog P5-live line 6 ran. Whether 0.179.0 accepts an unknown top key is unmeasured.
   - Scenario: the harness refuses the key or falls back to the service catalog. With a refusal every run exits 15. With a fallback the run is in code mode, which Finding 3 shows can score.
   - Fix, inside the move to run-time generation: write `json.dumps(transform(bundled))` with default separators and no extra key. Pin the full sha above as a constant. A mismatch exits 13.
   - G3 loses "says so in its first key".
   - Blocks.

3. **No per-run check of the tools sent** (codex_arm.py::tools_why). Every live session has the harness's own `response_item additional_tools` record. In live session L1 it names namespace `functions` (the three resource tools) and `mcp__files` (Read, Glob, Grep); in the bare session L2 it names only `functions` (exec, wait). G3 says a failed override shows as the developer kind `tools.deferred_namespaces` (exit 20), but that claim rests on the fake's run (P5 t2). The live code-mode runs L2, L4, L6 and L8 wrote only the two allowed developer kinds. `kinds_why` returns None on all 14 live files (my run, Trail).
   - Scenario: the override is not honoured, and the model answers with no call. Then tools_why counts 0 = 0, the run exits 0, and it is scored under exec/wait tools and the service's base text.
   - Fix: require the `additional_tools` namespaces to equal {functions: EXTRA, mcp__files: OURS}, else 17. Add one fake scenario. Add a part 4 proof line and correct the G3 sentence in the same PR.
   - Blocks (failure_class spec).

4. **The middle call-group rule is untested** (test_codex_arm.py, the 19 rows; fake_codex.py::records). Probe 1 removed `if answered: return ...` in `served_why` and it **survived**. The only scenario writes one two-call group (call, call, usage, output, output), while the live order is call, usage, output per request (Trail). Scenario: a usage record lost after the first of two groups scores. Fix: write the fake records in the live order, and add a row that drops the first group's usage and expects 19. Fix before merge.

5. **Two G4 refusals have no row** (fake_codex.py lines 38 to 43). An assistant kind list other than `['unknown']` and a developer kind outside R3 (`tools.deferred_namespaces`, G3's own detector) are never written by the fake. A mutant of either branch of `kinds_why` would survive; this was not probed, because the cap was reached. Fix: two 20 rows, and a 23 row whose window is at 100 with `rate_limit_reached_type` None (probe 2). Fix before merge.

6. **A passed limit window is read as a limit** (codex_arm.py::limit_reset; snag 6).
   - Scenario: a limit hit, the reset passed, then a run fails with no `token_count` of its own. The older file then gives 23, and paused.json is written with a past reset. The next launch calls the service again. refused.json never arises, so D-100CWD's two-refusal stop is defeated. C4 also counts the outage as `paused: limit`, so G11's outage gate misses it.
   - Fix: a window whose numeric `resets_at` <= now is not full. `rate_limit_reached_type` alone, with every numeric `resets_at` past, is no limit.
   - Fix before merge. The spec is silent here, so the Lead rules.

7. **A broken other session file ends every run with exit 1** (codex_arm.py::sub_agent; snag 12). Scenario: a run killed at the cap leaves a half first line. Every later run then raises ValueError, exits 1, and stays so until that file is removed. Fix: list the session files before `run_child` and scan only the new ones. A new one that cannot be read is 17 and named. This also stops reading all history on every run. Fix before merge.

8. **Exits before the child remove refused.json** (codex_arm.py::keep_marks; snag 9). Scenario: an exit 15, then an exit 13 (no service call), then an exit 15 gives no pause. Fix: `elif state.get("ran") and os.path.exists(refused)`. Fix before merge, Lead rules.

9. **goals_1 and memories_1 sqlite side files** (codex_arm.py::SQLITE; snag 11). These are the same class as the other five DBs, whose `-shm`/`-wal` files come and go (P5-live). Scenario: a killed run leaves `goals_1.sqlite-wal` and every later run exits 12. Fix: `(-shm|-wal)?` for all seven. This is a data row, so the Lead rules.

10. **Test time is 70.4 s here** (builder: 94 to 106 s) against TESTING.md's 10 s. About 55 sessions each start 5 or more python processes: the version read twice, the fake, the server, and one tool child per call. Fix:
    - The fake writes the call log itself except in `ok`, `count` and `no-server`; the server is test_tree_tools' own.
    - `codex_arm.version_of` is patched in-process except in the 13 rows and test_version_line.
    - test_success_line_and_collect is folded into the launch `ok` row: read `raw.txt` from its out folder. That saves one session and about 6 lines.
    - Then measure again.
    - Fix before merge.

11. **Code quality, fix before merge.**
    - codex_arm.py::kinds_why, line 383: a conditional expression inside `if` (`found != ["unknown"] if role == "assistant" else not all(..)`) is correct but reads as a comparison. Split it into two statements.
    - codex_arm.py::version_of, line 98: `x or None if rc == 0 else None` reads the same way. Split it.
    - codex_arm.py::keep_marks, line 504: `os.remove(paused.json)` raises FileNotFoundError if the Lead removed the file during the run. That turns an exit-0 document into exit 1. Use `contextlib.suppress(FileNotFoundError)`.

12. **Duplication.** Four in-file JSONL loops do the same work: `read_stream` (lines 250 to 255), `records_of` (272), `sub_agent` (356) and `log_events` (419). Use one `jsonl(data)` helper, saving about 5 lines. Existing readers that are rightly not reused:
    - measure/tools/seeded.py::read_jsonl reads text mode and raises seeded's Refuse; seeded is frozen during the exam.
    - arm.py::child_env drops exact names from the spec's `unset`, not prefixes.
    - arm.py::run_cmd has no timeout, which `version_of` needs.
    - Reused correctly: `arm.strict_loads` and `arm.sha`.

## Snag rulings (proposals; the Lead decides)

1. Empty stdout with exit 0 is 16, and with non-zero it is 15: keep. Row 16 is otherwise dead, and G12 still reads the limit (`not stream["done"]`).
2. Every non-reroute error item is 15: keep (error direction).
3. An empty config.toml passes: keep. An empty table still yields its key and gives 12; the home digest changes the version line.
4. `--no-subagents`: keep. It is in every live command (P3, P5-live line 11). Part 1's child argv gains it in this round's spec edit.
5. `rate_limit_reached_type` with no full window gives `unknown`: keep (safe; the Lead reads).
6. A stale reset: fix, Finding 6.
7. "Newest other file that holds rate_limits": keep, with Finding 6.
8. Call-group bounds: **closed by measurement**. The live order is call, usage, output for each request in L1 and L3 (Trail). `served_why` passes all 14 live files, including the 17-call P12 file. Only the test is missing (Finding 4).
9. refused.json and early exits: fix, Finding 8.
10. `harness.limits` holds primary and secondary only: keep. G9 names the two windows; the rest is account data.
11. sqlite side files: Finding 9.
12. A broken foreign file: Finding 7.
13. Catalog: ruled; Finding 2 and the touch list below.
14. Test time: not accepted as is, Finding 10.

## The move to a run-time catalog: every place it touches

The session cannot see the version line, because arm.py keeps it in the fingerprint. So "refused when the generated sha differs from the version line's" can only work this way: the pinned constant `CATALOG_SHA256` = 9c544bdc…b7ac is in codex_arm.py, and so it is covered by the `adapter` digest. The version line prints `catalog <sha12>` of the generated bytes, and version mode exits 13 with empty stdout when they differ from the pin. The session checks the same pin at 13's position.

- **Code.**
  - codex_arm.py line 25 (`CATALOG`): goes.
  - Line 107 (`version`): the adapter digest drops the catalog, and the version line gains the catalog field.
  - Line 131 (`child_argv`): takes the generated path.
  - New: `catalog(exe, env)`, which runs `<exe> debug models --bundled`, transforms it and compares its sha with the pin.
  - The generated file goes to a per-session temp path outside both the tree and the home, removed after the run. In the home, `home_why` gives 12 on the new name. In the tree, Read reaches it and git status gives 24. So no .gitignore row is needed.
  - Delete measure/tools/codex_catalog.json.
- **Tests.**
  - fake_codex.py answers `debug models --bundled` with a tiny catalog.
  - The tests patch `CATALOG_SHA256` to that catalog's sha; otherwise every fake run is 13.
  - test_version_line's regex gains `catalog`.
  - A 13 row for a mismatch.
- **mechanisms.json.** The `measure/tools/codex_catalog.json` row goes. The codex_arm row's cost changes.
- **Spec.**
  - Part 1: the version bullet (the digest list, and the line form `| catalog <sha12>`) and the child argv (the path, and `--no-subagents`).
  - Part 7: row 13 and the check order.
  - G3: the sentences "C2 writes it… keeps it in the adapter's folder", "first key" and "adapter digest covers it".
  - C2: owns, Constants (the pin, P5-live line 6) and test (6).
  - C3 (e): EXAMS.md item 5, the digests.
  - Part 14: the readers (mechanisms row).
  - Records stay as written: lead-rulings R2 and answers.md.
- **Premise for the fix round to measure** (owner's computer, no service call expected; estimate, not verified): under a scratch CODEX_HOME, `debug models --bundled` writes nothing there, and its transform gives 9c544bdc… on two calls.

## Size audit (460 nonblank lines against an estimate of 230)

The estimate predates r3. r3 added the following, by my count of the code:
- G12 marks: about 45 lines (`paused`, `limits_seen`, `last_limits`, `limit_reset`, `write_pause`, `keep_marks`).
- The reroute: about 10.
- The home patterns: about 12.
- Code-mode switches: about 5.

Dead or duplicate weight:
- The JSONL helper (Finding 12): about 5 lines.
- `slurp` can become `Path.read_bytes`: 3.
- `sub_agent`'s own reader: 2.

Total about 10 lines. There is no dead branch: the `bad-reroute` and `users == 0` branches are reachable and safe. The catalog generation adds about 15 lines and removes the 1636-line JSON file.

Tests:
- test_success_line_and_collect overlaps the launch `ok` row: about 6 lines and one session.
- There are no duplicate rows. The paired 10, 12, 18 and 24 rows each reach a different branch: prompt read against blank task, directory list against file list, count against doubled, dirty after against before.

## Spot-checks

- `home_why` on the live home C:/QAFactory/codex-exam-home returns None. It reads names only and the home has no config.toml. models_cache.json is allowed (G4).
- `tool_records`, `kinds_why`, `effort_why("medium")`, `served_why` and `limit_reset` all pass on the 14 live session files. Tool counts are 2 for L1, L3, L5 and L7, 17 for P12, and 0 for the bare files.
- `resets_at` is an int in epoch seconds: it was 12193 s ahead of now for primary in L7, so the `> time.time()` comparison is valid.
- The part 7 order in `session`/`prove` is 10, 11, 12, paused, 13, 14, 23, 15, 16, 18, 17, 20, 21, 24, 19, 22, as written.
- The cap test shows the grandchild's beat stops after `taskkill /T`.
- Child env and argv match P5-live lines 4 and 11. The `-c` order differs, but there are no duplicate keys, so order has no effect.

## Probes (forge/tools/mutate_once.py --root C:/QAFactory/forge2-wt/t-11038JHC; status empty before and after each)

1. `served_why`: `if answered:` changed to `if False:`. Test: test_each_failure_has_its_exit_and_never_scores. Control: 29 passed in 31.62 s. Mutant: 29 passed in 37.13 s. **survived** (Finding 4).
2. `limit_reset`: `>= 100` changed to `> 100`. Test: test_limit_pauses_and_two_refusals_pause. Control: 1 passed in 9.48 s. Mutant: TypeError at test line 220 (`'unknown' > float`), after the first run's exit 23. **killed**: an assertion, not an import error. The kill comes through the reset value: exit 23 still held through `rate_limit_reached_type`, so a limit shown by `used_percent` alone has no row (Finding 5, third row).
3. The same mutant rerun once to read its failure line: killed. This was the third run, so the cap is reached.

## Trail

- Read whole:
  - measure/tools/codex_arm.py, forge/tests/test_codex_arm.py and forge/tests/fixtures/fake_codex.py at 00492eba;
  - measure/tools/tree_tools.py and codex-probe-20261225/P5-live.txt;
  - answers.md lines 71 to 193, and lead-rulings.md;
  - the spec, r2 in the worktree and r3 from `git show origin/main:` (G lines, parts 1, 7 and C2).
- Read in part: arm.py (`strict_loads`, `read_strict`, `child_env`, `run_cmd`, `harness_version`), seeded.py::read_jsonl, P1.txt (home lists), the universality.py docstring and mutate_once.py's arguments.
- `python -B -m pytest forge/tests/test_codex_arm.py forge/tests/test_tree_tools.py -q -p no:cacheprovider` (task worktree), last line: `57 passed, 1 skipped in 70.40s (0:01:10)`. The skip is test_tree_tools' file-link row: no right to make a link.
- The live order, from scratchpad t-11039JHC-1/order.py, which prints kinds and types only (no content) for sessions 01a2aaf2-a926 and 01a2aaf2-f7c5:
  `… user user.text, reasoning|configuration_update, [assistant commentary], function_call mcp__files Read, token_usage_record, function_call_output, token_count, function_call mcp__files Read, token_usage_record, function_call_output, token_count, message assistant final_answer, token_usage_record, token_count, task_complete`.
- The adapter's proofs over the 14 live files (scratchpad live_checks.py): `home_why: None`, and on every file `kinds None | effort None | served None | limit None`, `tools 2|17|0 None`.
- Catalog: `sha256sum` of the committed file gives 0ee7571f…; without `_generated`, `json.dumps(d)` gives 9c544bdc00fc3017…, equal to P5-live line 6.
- `git merge-base --is-ancestor 0b19ae13 HEAD` gives notanc.
- CRLF: every new file is all CRLF, as arm.py is.
- No auth or login file was opened. Session files were read for types, kinds, booleans and rate-limit numbers only.

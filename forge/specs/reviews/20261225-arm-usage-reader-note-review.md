# Review: arm.py and the shared usage reading (L-641HJZ, plan gate)

critic t-11023WZE, 25.12.2026. Reviewed: `forge/specs/20261225-arm-usage-reader-note.md` at dd313da5.

**Verdict: fit_with_fixes.** Convergence is right, and N1 leaves the price of every healthy transcript measured here unchanged. Fixes 1 to 4 go into the builder's dispatch before N1 is built; none needs a new design. Blocking findings: 0.

## fixes

1. **A missing class: usage that the five counts do not price** (N1 step 2, no difference row). `session_money` ignores `service_tier`, `inference_geo`, `fallback_credit`, `server_tool_use.web_search_requests` and `iterations`. Measured: 1000 web searches, geo `us`, or an extra `compaction` iteration of 50,000 tokens each give 0.006, the price without them. So the note's rule "never smaller than the real one" does not hold after N1.
   - The repository already guards this twice: `measure/seeded/arms.yaml` `run_expect`, read by `arm.py::dimension_why` on the `collect` road, and `price_neutral` in `factory/data/hosts/claude-code.yaml`, read by the factory's Go reader. The note says that reader was not read.
   - Fix: per usage line, check the `run_expect` rows whose path starts with `usage` through `at_path`, and require every `iterations` item to have type `message`. Otherwise `unmeasured`, naming the field. No second list of values in code.
   - Cost on healthy runs: none seen. 525 of 525 real usage lines hold standard, global, null, 0 and `['message']`. Older harness versions are not measured.
2. **"Counts of one message fall" voids a message that is priced safely** (row 8, N1 step 2). With one key set over all files, a message that grows 50 to 100 in one file and stands again in a second file (E3) meets 50 after 100. Measured: 0.006 today, `unmeasured` under N1. A shorter copy in the second file does the same.
   - Fix: if `grown(old, new)`, replace; else if `grown(new, old)`, keep the old one; else unmeasured (counts that cross, another model or speed). My prototype gives 0.006 in all three cases, never below the larger line. The Go reader's `keep` also takes the larger output.
   - The test row "out 100 then 50" becomes 0.006 (0.0055 today). Replace "same id in two files" with "50 then 100 in both files", which guards more. Add one crossing row: in 1000 out 50, then in 900 out 100, wants U.
   - Not a blocker: no growth was seen in E1, E2 or this session.
3. **Unreadable input still ends in a traceback before `session_money` can say `unmeasured`** (N1 step 4). `run_row` calls `result_of` and `leaks` first, and both catch `ValueError` only. Measured: a deeply nested line raises RecursionError in both, and a `stages.jsonl` cut inside a character raises UnicodeDecodeError. `run.json` is then not written after a paid run.
   - Fix: `doc_of` catches RecursionError too; `tool_inputs` and `result_of` read through `doc_of` (they hold two copies of its try block); read `stages.jsonl` with `errors="replace"`.
4. **F1 is decided as (a), but N1's text is (b).** Write it into step 2: a line of type `assistant` whose model is not `<synthetic>` and which has no usage, including one with no `message`, gives `assistant line with no usage`. Add its test row (0.003 today, wants U), and a row for a torn `stage_session` line in `stages.jsonl` (0.003 today, wants U). Step 4 changes that behaviour and has no row.
5. **Evidence wording.** E2 measured `output` only, so "Equal in E1 and E2" (row 8) holds for the other four counts by E1 alone. E3 is one sentence in its review: it does not say whether the two copies agree. State both limits.

## Probe: the test table, measured

Real `arm.session_money` over a harness home in my scratch folder. "N1" is a scratch prototype of step 2 with F1 (a). Every "Today (by reading)" figure is confirmed.

| Case A | Note: today | Measured today | Want | N1 prototype |
|---|---|---|---|---|
| raw U+2028 | 0.003 | 0.003 | 0.006 | 0.006 |
| torn line | 0.003 | 0.003 | U | U |
| `usage: 5` | 0.003 | 0.003 | U | U |
| no id, r1, two lines | 0.003 | 0.003 | 0.006 | 0.006 |
| out -50 | 0.0045 | 0.0045 | U | U |
| split 0 + 0, total 2000 | 0.006 | 0.006 | U | U |
| no split, total 2000 | U | U | U | U |
| same id, two files | 0.006 | 0.006 | 0.006 | 0.006 |
| out 50 then 100 | 0.006 | 0.006 | 0.006 | 0.006 |
| out 100 then 50 | 0.0055 | 0.0055 | U; 0.006 by fix 2 | U |
| type `user` | 0.006 | 0.006 | U | U |
| `<synthetic>` | 0.003 | 0.003 | 0.003 | 0.003 |
| leak row, raw U+2028 | lost | no path found | found | found when cut at `\n` |

Extra cases, today then N1:
- U+2029 and U+0085: 0.003, then 0.006.
- Assistant line without usage; message is a list; no key at all: 0.003, then U.
- Id is a list; speed 5; deep nesting: traceback, then U (deep nesting only with fix 3).
- Model absent; null count: U, then U.
- CRLF line: 0.006, then 0.006.
- 50 then 100 in both files: 0.006, then U (fix 2).
- Full message, then a shorter copy in a second file: 0.0055, then U (fix 2).

**Row 14 is confirmed.** `str.splitlines()` tears a JSON line at each of the three characters and the usage is lost; `split("\n")` keeps it. None of the real lines holds one, so this has not been seen in real data here.

**Real transcripts.** `both_readers.py`, 8 files, final run: 144 calls; in 282, out 280,045, cache read 20,112,305, 5-minute write 988,086, 1-hour write 280,525. All three readings agree on all five sums. On a frozen copy (132 calls) today's reader, N1 and N1 with fix 2 are equal, with no `why`.

## Difference rows

1. Line type: fit -- 0 real non-assistant lines carry usage; unmeasured is the safe side.
2. Damaged usage or message: fit -- both forms measured, too low today.
3. Torn line: fit -- band's gate would miss a line cut before its usage.
4. Text, bool, float, null: fit -- same result.
5. Negative: fit -- 0.0045 measured, too low today.
6. Absent count: fit -- must not fold to 0.
7. Key: fit -- the fallback can only price too high; the unhashable id is a real traceback.
8. Which line stands: fit_with_fixes -- fix 2.
9. One set over all files: fit -- by E3 a set per file would price repeats twice. "Last stands over all files" prices a repeated id once, from the file whose path sorts last, so a shorter copy there lowers the price today (0.0055); fix 2 closes it.
10. No TTL split: fit -- the Haiku rates agree with `measure/rates.yaml` (1 against 0.625).
11. Split and total disagree: fit -- 0 of 485 real lines disagree.
12. `<synthetic>`: fit.
13. Model or speed: fit -- the traceback is confirmed.
14. Cut: fit -- probed above.

Missing row: fix 1.

## N1 steps

1. Loader: fit -- one road with `factory_build`; `_FB` has no reader outside its function. A refusal after a launch loses nothing, `recount` rebuilds the row.
2. `transcript_calls`: fit_with_fixes -- fixes 1, 2, 4.
3. `session_money`: fit -- the order of checks and the text of a missing session stay.
4. Same defect: fit_with_fixes -- fixes 3, 4. The torn `stage_session` claim is confirmed: whole row `unmeasured: no transcript of session gone`, torn row 0.003.

F1 (a): right. 0 of 485 assistant lines now (the Lead counted 397 earlier). One harness version, 2.1.358; on an older one the error is a void, never a low price.
F2 (a): right. 0 unreadable lines in 8 files, some of them still being written. A line caught half-written is healed by `recount`, and the reason names file and line.

## Other lines

- tests: fit_with_fixes -- 12 rows with hand-computed values, each at the door; changes in fixes 2 and 4. Weakest if the budget binds: `<synthetic>`.
- one road: fit_with_fixes -- fix 1 reads the existing data row instead of a new list.
- duplication and consistency: fit_with_fixes -- the Go reader (`factory/tools/host_adapter/transcript.go`) is a fourth reading, with rules arm.py lacks; `doc_of` is copied twice.
- code quality: fit -- helper and nesting limit are named.
- otherwise: fit_with_fixes -- tried a line form, count form, key form, file cut and usage field that N1 does not name; only the usage field passes silently (fix 1).
- VARIETY: fit -- an unknown makes one price unmeasured and stops no stage.
- factory node: not applicable -- no file under `factory/` changes.
- siblings: fit -- `band.py`, `budget.py` and `usage_line.py` need no change; fix 1 stays in arm.py.
- class completeness: walked type, magnitude, sign, nesting, encoding, line cut, key, repeats in and across files, unpriced dimensions; neighbours `tool_inputs`, `result_of`, `stages.jsonl`.
- probe: none -- plan gate, no new behaviour in the tree; the prototype ran in scratch only.

## Not checked

Paid arms, older harness versions and the owner's kept transcripts are not in this container. The designer's `recount` on a copied arm folder stays the check for past prices.

## Trail

Read: the header; the note; decisions rows 4 to 6; `arm.py` (strict readers, `factory_build`, `leaves` to `compare_cli`, `at_path` to `price_fields`); `usage_line.py` and `price.py` whole; `band.py` `fold` to `scan`; `both_readers.py`, run-1, run-2; `test_recount`; the 20261222 review (findings 6 to 9, notes, spot-checks); grep hits of the 20261224 review; `claude-code.yaml`; `transcript.go` (`keep`, function list); `arms.yaml` `run_expect`; the runbook's void part.

Commands (scripts in `/tmp/claude-0/s/707928842598/scratchpad/t-critic-usage-1`; TS = the session's 8 transcripts):
- `python probe.py TS`: the tables above; last line `real, frozen 8 files: today (132, [258, 268013, 18762449, 901188, 265776])`, and N1 the same five with `why None`.
- `python real.py TS`: `assistant 485, no_usage 0, unreadable 0, raw_ls 0, id_changes 0, split_disagree 0, ids 128`.
- `python extra.py TS`: `tool_inputs deep line: TRACEBACK RecursionError`, `result_of deep line: TRACEBACK RecursionError`, `stages.jsonl cut inside a character: TRACEBACK UnicodeDecodeError`, `('standard', 'global', 'null', 0, "['message']"): 525`.
- `python -B .../usage/both_readers.py . TS`: `difference arm - band: {'in': 0, 'out': 0, 'cache_read': 0, 'cache_write_5m': 0, 'cache_write_1h': 0}`.
- `python -B -m pytest -q forge/tests/test_arm_prepare.py`: `26 passed`.
- grep `transcript_calls|session_money` over `*.py` in `measure` and `forge`: 4 hits, all in arm.py, as the note says.

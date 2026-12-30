# Code review: arm.py reads usage through usage_line (N1, L-641HJZ)

critic t-11030WZE, 25.12.2026. Reviewed: 9217be41 on `w/t-11025WZE`, base 1d5c06ff.

**Verdict: fit_with_fixes.** failure_class: spec. Blocking findings: 0. Every row of the note prices as wanted, and no real transcript changes its price. Fixes 1 and 2 are tracebacks after a paid run, not wrong prices. Finding 3 is a proposed node. Finding 4 is for the branch that lands second.

## Findings

1. **`measure/tools/arm.py:1538` and `:1540`: a `session` that is a list or an object ends in a traceback.** Fix before merge; not a money error.
   - Measured: a `stage_session` row with `["x"]` or `{"x": 1}` gives `TypeError: unhashable type`, before `run.json` is written. `recount` meets the same row again. The old code does the same.
   - Surface: any session id read from a file, so also a segment's `session_id` from the result line.
   - Exact text for line 1538:
     `stems = {f.stem for f in files}`
     `unseen = [s for s in wanted if not isinstance(s, str) or s not in stems]`
     and in line 1540 `% shown(unseen[0], str)`.
   - Tried on a copy: `unmeasured: no transcript of session <list>`; the text of a missing text id is unchanged. Add one test row.
2. **`measure/tools/arm.py:1500` and `:1472`: a changed `usage_line.py` ends in a bare traceback, not a refusal that names the file.** Fix before merge; not a money error.
   - An absent or broken file is refused by name. A renamed `message_use` or `BAD`, or another return form, gives AttributeError, TypeError or ValueError after the run is paid (loader table below).
   - Exact behaviour, after line 1500: if the module lacks `message_use`, `SKIP` or `BAD`, `raise Refuse("forge/hooks/usage_line.py has no <name>; door: make arm.py::transcript_calls read its new form")`.
   - After line 1472: if `got` is neither `BAD` nor `SKIP` and is not a tuple of three, `raise Refuse("forge/hooks/usage_line.py: message_use returned an unknown form; door: make arm.py::line_call read it")`.
   - Tried on a copy together with fix 1: all such variants refuse by name; 308 tests pass.
3. **A usage field nobody listed is still priced silently.** Not a builder fault: A1 names the `run_expect` rows and `iterations`, and both are done. Does not block.
   - Measured: `server_tool_use.code_execution_requests: 9`, or an unknown key `advisor_tokens: 50000`, gives 0.006, as if it were absent. The collect road refuses an unknown usage key (`key_why`).
   - Proposed node N2 (id from the Lead, owner the Lead): the known usage keys as a data row in `measure/seeded/arms.yaml`; an unknown key, or a non-zero server tool counter other than `web_fetch_requests`, makes the price unmeasured. All 877 real lines hold the same 12 keys, so it voids nothing seen here. The cost is a void when the harness adds a field.
4. **`stage_cost.py` on `w/launcher-data-1225` breaks when the branches meet.** Outside this commit; needed by whichever lands second. Measured with the new arm.py in a copy of that branch: 4 of 9 rows of `test_thin_pass.py` fail with a ValueError at `stage_cost.py:75`. It never gives a wrong price. The changes are listed under "stage_cost.py".

## Wanted against measured

Sonnet 5.5 at 2 and 10 USD per million. Good message B = 1000 x 2e-6 + 100 x 10e-6 = 0.003; each row adds case A. U = `unmeasured: ` with the right reason.

| Row | Wanted | Old | New |
|---|---|---|---|
| raw U+2028 | 0.006 | 0.003 | 0.006 |
| torn line | U | 0.003 | U |
| `usage: 5` | U | 0.003 | U |
| no id, r1 on two lines | 0.006 | 0.003 | 0.006 |
| out -50 | U | 0.0045 | U |
| split 0 + 0, total 2000 | U | 0.006 | U |
| no split, total 2000 | U | U | U |
| A2: 50 then 100, in both files | 0.006 | 0.006 | 0.006 |
| 50 then 100 | 0.006 | 0.006 | 0.006 |
| A2: 100 then 50 | 0.006 | 0.0055 | 0.006 |
| A2: 1000/50, then 900/100 | U | 0.0058 | U |
| type `user` with usage | U | 0.006 | U |
| `<synthetic>` | 0.003 | 0.003 | 0.003 |
| A4: assistant, no usage / no message | U | 0.003 | U |
| A4: torn `stage_session` | U | 0.003 | U |
| A1: 1000 searches; geo; tier; credit; compaction | U | 0.006 each | U each |
| A3: deeply nested line | U | traceback | U |
| A3: `stages.jsonl` cut in a character | U | traceback | U |

Extra rows, all as wanted: a cache write of 100,000 for 5 minutes 0.253, for 1 hour 0.403; U+2029, CRLF, blank lines, a bad byte 0.006; NUL padding, a list as message or id, no key, changed model or speed, bad or absent counts, half-written last line: U. Only the two rows of finding 1 differ from wanted.

**Real transcripts.** Frozen copy, 17 files, 877 usage lines, 278 calls: old and new agree on every token sum per model, on the whole price (34.7828318 USD) and on each file alone; `why` is None. Live files: 283 calls, five equal sums.

## Loader variants (copy of the tree)

| `usage_line.py` | Result |
|---|---|
| absent; syntax error | refused, file named |
| `message_use` or `BAD` renamed; 4 values; a dict; `(use, why)`; None for SKIP | traceback (fix 2) |
| key and model swapped; counts already folded | unmeasured |
| SKIP is None; SKIP and BAD as text; key as a tuple | right price |

No variant gave a wrong price.

## Verdict lines

Amendments:
- A1: fit -- rows read from `arms.yaml` through one reader; no second list.
- A2: fit -- larger copy stands, crossing counts void.
- A3: fit -- both tracebacks gone; `tool_inputs` and `result_of` read through `doc_of`.
- A4: fit -- both rows U.
- A5: fit -- wording of the note only; no code owed.

N1 steps:
- Step 1, loader: fit_with_fixes -- fix 2.
- Step 2, `transcript_calls`: fit -- every reason names file and line.
- Step 3, `session_money`: fit -- check order and missing-session text kept.
- Step 4, neighbours: fit_with_fixes -- fix 1.

Deviations:
- `leaves()` iterative: fit -- same strings in the same order on 3000 random values, and on 1058 real strings through `tool_inputs`. Error direction: finds more leaks, never fewer.
- `run_expect_why` shared: fit -- `dimension_why` returns the same text on 62 documents.
- `stage_logs`: fit -- a lost row voids the price.
- `iterations` null unmeasured: fit -- present and not a list, as A1 says; can only void. Not seen in 877 lines.
- `iterations` `[]` priced: fit -- no item breaks A1, and the five counts still stand.
- Absent `run_expect` field unmeasured: fit -- same rule as collect; can only void. All 877 lines carry the four fields. Older harness versions are not measured.
- Snag: fit_with_fixes -- fix 1.

Standing lines:
- Tests: fit_with_fixes -- new rows on the old arm.py: 19 red, all in the run and none at import; the 4 green ones are those the note marks unchanged. Fix 1 adds a row. No row to cut.
- One road: fit -- the values stay a data row; no project or case in the code.
- DUPLICATION AND CONSISTENCY: fit -- `by_path` replaces the old loader instead of adding one. `forge/tools/dispatch.py::hook` is a similar loader, there before, with another refusal. `counts_of` differs from `usage_tokens` on purpose (absent stays unknown).
- CODE QUALITY: fit -- longest new function 18 lines, nesting at most 3; no dead branch.
- otherwise: fit_with_fixes -- tried an unnamed line form, count form, key form, cut, session form (fix 1), reader form (fix 2) and usage field (finding 3).
- VARIETY: fit_with_fixes -- an unknown voids one price and stops no stage, except the tracebacks of fixes 1 and 2.
- Architecture: fit -- AR-27 (an unknown never passes) is touched and served. The commit message does not name it.
- Factory node: not applicable -- nothing under `factory/` changes.
- Ratchets: not measured -- the diff raises no row, but the branch is not on origin and has no CI run. It needs one before landing.
- class completeness: walked type, sign, magnitude, nesting, encoding, line cut, key, repeats in and across files, unpriced fields, reader form; neighbours `tool_inputs`, `result_of`, `stages.jsonl`. `band.py` and `budget.py`: no change needed, `usage_line.py` is untouched.

## Seeded exam

No road changes. `seeded.py` uses `launch --task` and `collect`, and neither reaches `transcript_calls`, `session_money` or `by_path`. It shares `doc_of`, where a deeply nested line now reads as None instead of a traceback, and `dimension_why`, whose text is the same. No fingerprint field hashes `arm.py`. `test_seeded.py`: 372 passed. The exam does start `arm.py` from its checkout for each session, so landing after the exam stays the simple rule.

## stage_cost.py (branch `w/launcher-data-1225`)

Tried on a copy; 8 of 9 rows pass, and the ninth needs the text change below.
- Line 146: a helper `calls_of(path)` does `calls, why = arm.transcript_calls([path])`, raises `Unmeasured(why)` when `why` is set, else returns `calls`. Move the `transcripts = [...]` line inside the `try` of `measured`, and add `arm.Refuse` to its `except` (line 143).
- Line 75: merge with `arm.keep_call(owned[...], key, model, usage)` per call and raise `Unmeasured` on its answer. `.update` lets the last copy stand, so its rows could differ from the whole.
- Lines 87 to 91: use `arm.counts_of(u)`; the check for a missing count is now arm.py's.
- Lines 118 and 129: `split("\n")` instead of `splitlines()`, the same defect as difference row 14 (by reading, not run).
- `test_thin_pass.py:61`: the fixture line needs `"type": "assistant"` and the four fields of `PRICED`; line 119 then expects `damaged usage`.

## Seam and class notes

- `both_readers.py` as it stands stops with an AttributeError on the new return form, as the note foresaw. The DoD run used a copy with one line changed (`calls, why = ...`). On the owner's computer, run the original at a commit before N1.
- `transcript_calls` returns the partial calls beside a `why`: a caller must read `why` first.

## Probe

Runner `mutate_once.py --root <scratch clone>`; its control rows were green.
1. Crossing counts return None: `outcome: killed` (case10).
2. Split check `!=` turned into `<`: `outcome: killed` (case5).
3. `leaves` without `reversed`: `outcome: survived`. Equivalent at arm.py's door: `scan_paths` fills a set and `leaks` sorts it.

## Trail

Read: the header; the note; the plan review; decisions rows 4, 5, 6, 9; the whole diff; `usage_line.py`; `price.py` to `token_why`; `arms.yaml` `run_expect`; the readers and callers in arm.py; `stage_cost.py`; `test_thin_pass.py`; `dispatch.py::hook`; parts of `transcript.go`. Only a summary of the builder's report was given: its `similar:` and `friction:` lines are unchecked.

Scripts in `/tmp/claude-0/s/707928842598/scratchpad/t-critic-n1-1`:
- `python -B money.py <tree>`: new `not as wanted: 2`, old `not as wanted: 32`, with fixes 1 and 2 `not as wanted: 0`.
- `python -B real.py <old|new> frozen <out>`: `files 17 calls 278 why None`, `per transcript equal`.
- `python -B both_new.py new <files>`: `difference arm - band: {'in': 0, 'out': 0, 'cache_read': 0, 'cache_write_5m': 0, 'cache_write_1h': 0}`, on the frozen and the live files.
- `python -B loader.py`, `loader_fix.py`, `neigh.py`, `patch.py`: the tables and trials above.
- DoD: `python -B -m pytest forge/tests/test_arm_prepare.py forge/tests/test_score.py -q -p no:cacheprovider` in the worktree: `308 passed in 28.29s`; `git status --porcelain` empty before and after.

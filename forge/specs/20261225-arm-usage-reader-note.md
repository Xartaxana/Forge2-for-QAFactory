# arm.py and the shared usage reading: converge or not (L-641HJZ)

designer t-11022WZE, 25.12.2026. A decision note, not a spec. No code changed. A critic reads it before any builder.
Memory: transcript usage; third reader -- not available (the archive is absent in the cloud container).

## Verdict

**Converge the per-line reading, keep the money rules.** `measure/tools/arm.py::transcript_calls` takes what a usage line is, what is damaged and the dedup key from `forge/hooks/usage_line.py::message_use`. It does NOT take `usage_tokens` (it folds unknown counts as 0) or band's `fold` (first line stands, one set per file, damage only counted). What arm.py cannot read makes the price `unmeasured: <why>`.

The Lead's leaning is confirmed, with one change: a non-assistant line that carries usage is not skipped silently, it is `unmeasured` (row 1).

## Evidence

- E1, `usage/run-1.txt` (Claude Code 2.1.358): 6 files, 218 usage lines, 55 ids; both readings give the same five sums; 0 ids differ between first and last line; 0 ids in two files. (The brief says 214 and 53; the file is cited.)
- E2, review `20261222-t-10796IMT-arm-code-review.md`, finding 9: 400 real files, 34,646 messages, 26,360 of them on several lines, none differ in output.
- E3, same review, Spot-checks: **162 message ids stand in two files.** So E1's 0 is a property of that sample, not of the harness.
- E4, review `20261224-t-10956HJZ-usage-line.md`: in 379 real lines the TTL split always sums to the top-level write count.

Direction of error: a measured price is never smaller than the real one; an unknown is `unmeasured`, never 0.

## The differences

| # | Class | arm.py today | usage_line / band today | Right for the price, and the error today | Verdict |
|---|---|---|---|---|---|
| 1 | Line type is not `assistant` | priced when it has id and usage | SKIP | Neither. Pricing trusts an unknown form; a silent skip can lower the price. 0 seen in E1 | converge on "not priced"; arm adds: usage present, not synthetic -> unmeasured |
| 2 | Usage is no object, or message is no object | dropped silently: price too low | BAD | BAD | converge; BAD -> unmeasured |
| 3 | Torn line, or no JSON object | dropped silently: price too low | hook silent; band counts it if `"usage"` is in it | A cut line may have lost its usage, which stands after the content, so band's gate is not enough | stays arm's own: any non-blank unreadable line -> unmeasured |
| 4 | Count is text, bool, float or null | unmeasured | BAD | same result | converge |
| 5 | Count is negative | subtracted from the sum: price too low (`price.token_why` sees the sum only) | BAD | BAD | converge |
| 6 | Count is absent | unmeasured | 0 | arm: 0 lowers the price | stays |
| 7 | Dedup key | message id only; no id: dropped, price too low; an unhashable id: traceback | id, then requestId, then uuid | shared key; the uuid fallback can only count a message twice (too high) | converge; no key at all -> unmeasured |
| 8 | Which line of an id stands | last | first | Last: if counts grow while a message is written, the first is too small. Equal in E1 and E2 | stays; arm adds: a count that falls, or another model or speed under one key -> unmeasured |
| 9 | Set of keys | one over all files | one per file | One over all: by E3 a set per file prices repeats twice | stays |
| 10 | Usage with no TTL split | unmeasured | whole write as 5-minute | arm: a 1-hour write costs more (Haiku 5.5 over 100,000: 1 against 0.625), so folding can lower the price | stays, also when the write is 0 (safe to price, not worth a branch) |
| 11 | Split and top-level write disagree (0 + 0 beside 70) | split only: price can be too low | split only | Neither; E4 says it is an anomaly | stays arm's own: disagree -> unmeasured |
| 12 | Model `<synthetic>` | skipped | SKIP | same: the harness wrote it, no API call | converge |
| 13 | Model absent; speed not text | "no rate for None"; a traceback on speed 5 | BAD | BAD | converge |
| 14 | How a file is cut into lines | `str.splitlines()`, which also cuts at U+2028, U+2029 and U+0085; JSON may hold these raw inside a string, so a good line is torn and dropped: price too low | bytes cut at `\n` | `\n` only. By reading the code; the critic probes it | converge on the cut; keep `errors="replace"` (counts survive a bad byte) |

First or last: **last stands.** E1 and E2 cannot separate the two on healthy data; the direction of error does. Last is also today's rule, so no past row changes by it. Older versions stay unknown; the falling-count check covers them without an assumption.

## The one change: node N1

owns: `measure/tools/arm.py`, `forge/tests/test_arm_prepare.py`
otherwise: a line form this node does not name -> `unmeasured`, naming file and line number.
Check class: data, safety for the price. Owner: code.

1. **Load.** Generalise `arm.py::factory_build` into one by-path loader, cached per file, used for `factory_build.py` and `forge/hooks/usage_line.py`. The same `Refuse` text with the file's own name. No `sys.path` entry, no copy of the shared code. If it refuses after a launch, the raw files and `segments.json` are already kept, so `recount` rebuilds the row.
2. **`transcript_calls(files)`** returns `(calls, why)`; `why` is None or the first failure, `<file name>:<line number>: <reason>`. Lines are cut by `split("\n")`; blank ones are passed over. Per line:
   - not a JSON object, RecursionError included -> `unreadable line`;
   - `message_use` is BAD -> `damaged usage`;
   - SKIP -> passed over, unless `message` is an object whose model is not `<synthetic>` and whose usage is not None -> `usage on a line of type <type>` (shown through `shown`);
   - else the five counts, all required as today -> `a usage of <model> lacks a token count`;
   - `cache_creation_input_tokens`, when present, is not the sum of the split -> `cache write total and split disagree`;
   - key None -> `a usage with no id`;
   - key seen before and `grown({(model, speed): old}, {(model, speed): new})` is false -> `counts of one message fall`. `arm.py::grown` exists; a changed model or speed also makes it false;
   - else the new counts replace the old ones.
   Put the per-line part in its own helper, so nesting stays at most 3.
3. **`session_money`**: `why` -> `dict(out, price="unmeasured: " + why)`; else bucket and sum as today. The order of its earlier checks is unchanged, and so is the text of a missing session.
4. **Same defect, same file (row 14):** `tool_inputs` (the leak scan loses a line silently), `result_of` and the `stages.jsonl` read in `session_money` also cut with `splitlines()`: use `split("\n")`. A non-blank `stages.jsonl` line that is no object is read as `{}` today, so a lost `stage_session` row hides a missing transcript: make it `unmeasured: unreadable line in stages.jsonl`.

### Test rows

Fixture: `test_recount`'s `line()` writes no `type`; add `"type": "assistant"`, or its rows turn unmeasured. The expected 0.1095 stays.

New table over `session_money`, Sonnet 5.5 at 2 and 10 USD per million. Each row holds one good message B (in 1000, out 100, other counts 0) = 0.003, plus the case A. `U` = the price starts with `unmeasured: ` and names the reason. Strongest first:

| Case A | Want | Today (by reading) | Expected from |
|---|---|---|---|
| text holds a raw U+2028 (`ensure_ascii=False`), counts as B | 0.006 | 0.003 | row 14 |
| torn line | U | 0.003 | row 3 |
| `usage: 5` | U | 0.003 | row 2 |
| no id, requestId r1, on two lines | 0.006 | 0.003 | row 7 |
| out -50 | U | 0.0045 | row 5 |
| split 0 + 0, top-level write 2000 | U | 0.006 (real 0.011) | row 11 |
| no split, top-level write 2000 | U | U | row 10; a guard against `usage_tokens` |
| same id in two files | 0.006 | 0.006 | row 9, E3 |
| same id, out 50 then 100 | 0.006 | 0.006 | row 8 |
| same id, out 100 then 50 | U | 0.0055 | row 8 |
| type `user`, with usage | U | 0.006 | row 1 |
| `<synthetic>` with counts | 0.003 | 0.003 | row 12 |

Case A has in 1000 and out 100 where the row names no other. One more row for step 4: a tool_use line with a raw U+2028 before a path under a leak root is still reported as a leak.

DoD: `python -B -m pytest -q forge/tests/test_arm_prepare.py` green; every row whose Today differs from Want is red before the change; the critic runs `both_readers.py` logic against the new function on the same six files: five equal sums, no `why`.

## Amendments after the plan review (critic t-11023WZE, `forge/specs/reviews/20261225-arm-usage-reader-note-review.md`)

Written by the Lead, 25.12.2026. Where a line here differs from node N1 or its test rows above, this line stands.

A1 (review fix 1; a missing difference row). A usage the five counts do not price makes the price unmeasured, naming the field. Per usage line that is priced, check every row of `run_expect` in `measure/seeded/arms.yaml` whose path starts with `usage`, through `arm.py::at_path` (the same data row `dimension_why` reads on the collect road; no second list of values in code), and require every item of `iterations`, when the field is present, to have type `message`. Measured by the critic: 525 of 525 real usage lines pass.

A2 (review fix 2; replaces "counts of one message fall" of step 2). For a key seen before: if `grown(old, new)` the new counts replace the old; else if `grown(new, old)` the old counts stay; else (counts that cross, another model or speed) the reason is `counts of one message cross`. Test rows: "out 100 then 50" wants 0.006; the row "same id in two files" becomes "out 50 then 100 in both files", wants 0.006; one new row "in 1000 out 50, then in 900 out 100", wants U.

A3 (review fix 3). `doc_of` catches RecursionError beside ValueError; `tool_inputs` and `result_of` read their lines through `doc_of` (they hold two copies of its try block); `stages.jsonl` is read with `errors="replace"`. A deeply nested line and a `stages.jsonl` cut inside a character then end as unmeasured, never as a traceback before `run.json` is written.

A4 (review fix 4; fork F1 is decided (a), decisions row 5). Step 2 gains: a line of type `assistant` whose model is not `<synthetic>` and which has no usage, a line with no `message` included, gives `assistant line with no usage`. Test rows: that line (0.003 today, wants U); a torn `stage_session` line in `stages.jsonl` (0.003 today, wants U).

A5 (review fix 5; wording of the evidence). E2 measured `output` only, so "equal in E1 and E2" of difference row 8 holds for the other four counts by E1 alone. E3 is one sentence of its review and does not say whether the two copies of an id agree.

## Not proven here

- Older harness versions and real arms. On the owner's computer, after the Lead commits `both_readers.py` beside a run record: `python -B <that path>/both_readers.py C:/QAFactory/forge2-repo <the .jsonl files of one kept arm>`. It calls today's `transcript_calls`, so run it at a commit before N1, or adapt its reader A.
- Past prices. `recount` overwrites `run.json`: copy the arm folder first, then `python -B measure/tools/arm.py recount --prepared <copy>` and compare `money` with the stored row. A new `unmeasured` there is a finding, not a correction to write into the record.
- How often a paid arm meets a torn line: estimate, not verified, rare. The cost is real: `measure/free-path/U3/runbook-win.md` voids a run whose `money.price` is unmeasured. The file and line in the text let the operator look before repeating the run.

## Forks

- **F1. An `assistant` line with no usage, model not synthetic.** Both readers skip it silently, so an API call may go unpriced. (a) unmeasured; (b) skip, as today. Recommended: count such lines in the six transcripts first; 0 found -> (a), one more condition in the SKIP branch and one test row; any found -> (b), with the form recorded. N1 as written is (b).
- **F2. A torn line voids the price.** (a) any unreadable line, as in N1; (b) only one that holds `"usage"`, as band does: fewer false voids, but a cut message is lost silently. Recommended: (a).

Closed by the designer: the uuid fallback is accepted though it can price a message twice; the five counts stay required; the loader refuses instead of returning unmeasured (one road with `factory_build`).

## Readers of the changed functions

Grep `transcript_calls|session_money` over `*.py`: 4 hits, all in `measure/tools/arm.py` (2 definitions, 2 calls). `transcript_calls` <- `session_money` <- `run_row` <- `segment` (launch, answer) and `recount`. The return shape changes for `session_money` alone.
- `forge/tests/test_arm_prepare.py::test_recount` reaches it through `recount`: changes in N1 (fixture). `test_score.py` names neither function; its launch rows reach `session_money` through `run_row`, unchanged.
- `measure/free-path/U3/runbook-win.md` reads `money.price`, `.tokens`, `.roads`: keys unchanged, more reasons for `unmeasured`.
- The scratch `both_readers.py` calls `transcript_calls`: breaks on the new return shape, see above.
- `tool_inputs`, `result_of`: no caller outside arm.py (Grep `arm\.(tool_inputs|result_of|doc_of)`: 2 hits, both `doc_of` in seeded.py, unchanged).
- `usage_line.py`, read by `band.py` and `budget.py`: read only, unchanged.

## Trail

Read: the dispatch header; usage_line.py, price.py, both_readers.py, run-1.txt and the recon whole; arm.py (header, strict readers, factory_build, tool_inputs to transcripts, session_money to recount); band.py to `transcripts`; test_arm_prepare.py around `test_recount`; both reviews (F3 and notes; 20261222 whole); the runbook's reading and void parts. The L-641HJZ record was too long a line to print: taken from the brief.
No shell: nothing was run; "Today" figures are by reading.

similar: `measure/runs/20261222-memory-recall/run_arm.py` and `20261223-memory-recall-hard/run_arm.py` read usage for a peak, records of past runs, left. The factory's Go reader was not read. `band.py` keeps one key set per file, so by E3 it can show a repeated message twice: display only, another session's zone, a finding for the Lead.
friction: the brief's 214 and 53 differ from run-1.txt (218 and 55); its "0 ids in more than one file" is contradicted for real arms by E3.

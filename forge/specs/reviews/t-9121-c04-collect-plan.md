# t-9121 plan review: `arm.py collect`, the part buildable today (draft forge/specs/20261201-c04-collect-draft.md at dcefeb3)

critic: t-9121 (plan gate, money). Read against the brief (scratchpad d-c04-design.txt), D-20, cards C0-4, B4 (+ B12 amend), C2-6, code on main at e554cf61.

## Verdict
draft 20261201-c04-collect-draft.md: blocker -- failure_class: recon -- 2 blocking findings (F1 price-relevant fields of the real output are read by no rule; F2 run.json goes through the lenient reader: traceback, NaN, duplicate key), 5 non-blocking. The empirics hold: token map, two-source price, per-call absence, all 1-hour writes, tariff dates. All the fixes are small and stay inside N1's owns.

## Empirics (read only, 96 out folders of both critic exams under copies_root)
- E1 price re-derived: all 96 raw.txt priced by hand with Fraction arithmetic from the claude-opus-5-5 row (4/20/0.20/5/8, as if it covered 2026-11-26), map in, out, cache_read, cache_write=5m, cache_write_1h=1h: 96/96 equal `total_cost_usd` (largest gap 5.55e-17, float repr). T1-judge-2: 0.0496658 = 0.0496658. T6-old-47: 0.2700546 vs 0.27005460000000003. The sum of `costUSD` over models equals `total_cost_usd` in 96/96. Cache 5m total 0, 1h total 1269607 (100 % 1-hour writes, confirmed). `thinkingTokens` <= `outputTokens` in 96/96, and the exact equality excludes adding them. `cacheCreationInputTokens` = 5m + 1h in 96/96. The draft's map loses no priced token kind and counts none twice.
- E2 money keys (regex cost|usd|price, case-insensitive, at any depth): raw.txt `/total_cost_usd` 96, `/modelUsage/claude-opus-5-5/costUSD` 96, `/modelUsage/claude-opus-5-5/costBasis` 96. run.json: 0. launch.json: 0. Under the draft: `total_cost_usd` is read by rule 6 into `harness_cost.amount` (allow-listed); `costUSD` is skipped by rule 5 and never written; `costBasis` is read by rule 6 as a check and never written. Keys that do not match the regex but bear on money: `usage.service_tier` ('standard' 96), `usage.inference_geo` ('global' 96), `usage.fallback_credit` (None 96), `fast_mode_state` ('off' 96). No rule reads the first two (F1).
- E3 per-call usage: `usage.iterations` has exactly 1 entry in 96/96 while `num_turns` runs from 1 to 21. Top-level `usage` in/out equals the modelUsage totals in 96/96. Where num_turns = 1 (48 runs) the one iteration equals the totals; where num_turns > 1 (48 runs) it does not (it is the last call). The draft's claim (no per-call usage) holds. The largest last-call prompt is 49045 tokens. One model per run in 96/96; costBasis 'list' and provider 'firstParty' in 96/96; webSearchRequests > 0 in 0; status 'measured' in 96/96; every start date is 2026-11-26. raw.txt is at most 13389 bytes and one line in 96/96, so RAW_CAP (16 MiB) holds with a wide margin. All 6 rate rows have tariff_date 2026-12-01 (Read of rates.yaml).

## Edges of the brief
- (1) harness cost source: fit -- rule 6 reads raw.txt, and absent, empty, not JSON or no key gives `unmeasured: <why>`, never 0; F7 (a stale raw.txt) is a hole.
- (2) normalisation: fit_with_fixes -- the map is verified by E1. Unknown, missing, non-int, negative, over-cap and foreign-model cases are covered; F5 (the money-regex skip).
- (3) price.compute call and `at`: fit_with_fixes -- `at` is the run start's UTC date, a missing tariff gives `... at <date>`, and `bucket` is only a tier probe (verified by E3); F1 (pricing dimensions unchecked), F4 (B4's per-model edge not named).
- (4) money allow-list: fit -- `MONEY_KEEP` as data in one place; exact, case-sensitive, top level only; row 5 expected values traced by hand and correct.
- (5) write and second run: fit -- collected.json via .tmp + os.replace, no timestamp, the evidence untouched.
- (6) unmeasured run: fit -- 7(a) is the first line; `unmeasured: run unmeasured` verbatim.
- (7) limits AT/BEYOND: fit_with_fixes -- raw.txt, models and counts each have AT and BEYOND; the run.json cap has no row and the RAW_CAP AT row has no stated outcome (F2).
- (8) error direction: fit_with_fixes -- every unknown in raw.txt ends `unmeasured`; F1 and F2 are the two places where an unknown passes.
- (9) outside-input battery: blocker -- full for raw.txt, thin for run.json (F2).

## Forks (D-20), judged for money safety
- Q1 (a) collected.json + stdout, evidence never rewritten: fit -- the only option keeping INV-4; (b) would re-read its own output.
- Q2 (a) normalise only in collect: fit -- launch rows unchanged, so no reader of runs.jsonl breaks in N1.
- Q3 (a) SHAPES in arm.py keyed by models_key, (b) moves to arms.yaml in N2: fit -- a data row with an `unmeasured` default (one road exit 1); N2 must move the row whole, F1's new keys included.
- Q4 (a) old rows stay unmeasured at 2026-11-26: fit -- the tariff_date is the date the page was read ("the page shows no date"), so back-dating would invent a tariff; the safe way.
- Q5 (a) arm.py produces and seeded copies verbatim: fit -- no second producer; N2's `append(keep=MONEY_KEEP)` stays a copy.
- Q6 (a) harness_cost kept on an unmeasured run as a check: fit, with F7 -- safe only when raw.txt belongs to this launch.

## BOTH WORLDS
Old world (96 out folders, 2 runs.jsonl): collect on an old folder gives harness_cost measured and tokens normalised. The price is `unmeasured: no rate for claude-opus-5-5 at 2026-11-26` (start 2026-11-26 in 96/96, tariff 2026-12-01 in 6/6). F1's fix changes nothing there (standard/global in 96/96). F2's fix changes nothing there: the real run.json files parse, with no NaN and no duplicates (this is the launch's own writer). The repo runs.jsonl rows are not rewritten, and `price.py --run` on them stays `unknown token field inputTokens ...`, unmeasured. New world: launch is unchanged, and collected.json is a new file with no reader until N2.

## Error direction
Mostly right (a wrong price is worse than no price). The two exceptions are F1, where a non-standard tier or geo gets one list-price figure when harness_cost is unmeasured, and F2, where a duplicate `status` key in run.json flips an unmeasured run to priced.

## Readers
Every line of the Lead's list is answered in draft section 4; I agree with each. My own search: `drop_money|collected\.json` over *.py in the repo gives arm.py:45/48 (def, the positive control), arm.py:138 and seeded.py:417: the two callers the draft names; collected.json 0. Blind spots: transitive readers -- seeded imports arm, and arm gains no module-level import (price stays lazy), so none. Built names -- none. A pinned value changed -- none (drop_money's default is unchanged; test_seeded's `"cost" not in` line is untouched in N1). Short stem -- n/a. Prose -- EXAMS.md section 6, which is N2's. `base e554cf61 is origin/main: no` (origin/main 75416953 is a descendant; `git diff --stat e554cf61 75416953 -- measure/ forge/tests/test_score.py forge/tests/test_seeded.py` is empty).

## One road
fit -- the harness form is one data row keyed by the spec's models_key, and an unknown key gives `unmeasured: no usage shape for models_key <k>` (no block, no silent default). No language, project or harness is outside. VARIETY: an unknown value ends in `unmeasured`, never a refusal of the stage and never a hand-off to a person.

## Seams and N2 readiness
N1 leaves `MONEY_KEEP` importable, the row as the last stdout line, exit 2 on refusal and `drop_money(keep=())` unchanged. That is all N2 needs. N1's owns hold neither seeded.py nor test_seeded.py, and no row of test_seeded.py or test_score.py changes meaning. The conflict pairs: K2 vs B4 -- decided (amends line wins); one writer vs append -- Q5; run date vs today's rates -- Q4. A fourth pair is not named (F4).

## Findings
F1 (blocking). Surface: the pricing dimensions of the harness output. Rule 7(f) checks `usage.speed`, but its siblings in the same object, `usage.service_tier` and `usage.inference_geo` (E2: present in 96/96), are read by no rule. Scenario: a run with `service_tier: "priority"` or `"batch"`, or `inference_geo: "us"` (a priced residency multiplier; estimate, not verified against the pricing page), whose costBasis is not "list" (rule 6 then makes harness_cost unmeasured), gets one figure at standard global list rates with `agree: one source`: a wrong price, written. Smallest fix: SHAPES gains a `run_expect` column {`usage.service_tier`: `standard`, `usage.inference_geo`: `global`} (the measured values). An absent or other value -> price `unmeasured: <key> <repr> has no rate row`. Add both as cases of test row 3's table.

F2 (blocking). Surface: the run.json input (edge 9, INV-7, K5). Rule 1 reads run.json with `arm.load_json`, which catches only OSError and ValueError. Measured (scratch m2.py): 100000 `[` -> `RecursionError` escapes, i.e. a traceback; `{"status": "unmeasured: x", "status": "measured", "wall_s": NaN}` loads as `{'status': 'measured', 'wall_s': nan}`. So a duplicate key turns an unmeasured run into a priced one, and NaN is copied by rule 2 into collected.json, which is then not JSON. Test row 6 has no nesting, duplicate, NaN, BOM or over-cap row for run.json. Smallest fix: one strict reader for run.json and raw.txt (size cap, strict UTF-8, `object_pairs_hook=price.one_object`, `parse_constant=price.no_constant` (reuse it, do not write a second), catch RecursionError). On run.json any failure is `refused: run row <p>: <why>`, exit 2. Rows: deep nesting, duplicate `status`, NaN, RAW_CAP AT/BEYOND for run.json. Also state the AT row's outcome for raw.txt: the real-shape doc padded with trailing spaces to exactly RAW_CAP prices as row 1.

F3 (non-blocking, fix this round). Texts a builder cannot satisfy together. 7(d) gives `unmeasured: no run start date (start <repr>)`, but test row 2 expects `unmeasured: no run start date ('x')`. 7(b) says `unmeasured: <its text>`, while model_status already returns `unmeasured: model (...)`, so the result is a double prefix that contradicts the draft's own example. 7(c) `tokens: <first why>` does not say whether the inner `unmeasured: ` is stripped. Key K2 says every row holds `price` with `rate_rows`, but on `agree: no` compute returns `from`/`to` and no `price` (price.py compute, last return). Fix: one text per case, the same in rule and row; K2 reads `price` or `from`/`to`.

F4 (non-blocking, fix this round). An unnamed conflict pair: B4's edge says "a run whose harness used more than one model -> priced per model", while the draft (S11-1's model rule via launch's status, then 7(a)/(b)) never prices a two-model run. Section 1.3 omits it. The draft's way is the safe direction, but it overrides a card silently. Fix: K7 in 1.3 names the pair and the reading taken (S11-1 status + brief edge 6 win; B4's per-model pricing stays inside compute for a measured run). The decision is proposed to the Architect, not taken here.

F5 (non-blocking, fix this round). Surface: unknown usage keys. Rule 5 exempts any key matching MONEY from the unknown-key check. Scenario: a new harness key such as `cacheWriteCostTokens` (a token count whose name matches `cost`) is skipped silently and never flagged; the price is low by its tokens, caught only when harness_cost is measured. Fix: a `money` column naming exactly `costUSD`, `costBasis` (E2: the only two); any other key outside the columns is `unknown usage key`.

F6 (non-blocking, fix this round). A dead branch and an ordering contradiction. Step 3 calls `price.one_object` before 7(e)'s lazy `import price`, so with price.py absent, step 3 fails first, and B4's "price.py not built" window has passed (price.py is built, deps line). Fix: import price at the start of collect_row (still lazy for launch), and drop 7(e), or keep it with a row. Say which.

F7 (non-blocking, fix this round). Surface: evidence of another launch. When `launch` hits an unknown harness version it writes run.json (no `start`, no session) but no raw.txt (arm.py launch/session), so a raw.txt left from an earlier launch into the same `--out` is read as this run's harness_cost and tokens (Q6 keeps them). A later sum double-counts that spend. Fix: run.json without `start` -> the three fields `unmeasured: no harness session`; one row.

## Spot-checks
- The designer's 0.0496658 and the two-source equality: reproduced on 96/96 (E1). 100 % 1-hour writes: reproduced (5m 0). Every tariff dated 2026-12-01: Read rates.yaml, 6/6.
- "Per-call usage not carried": reproduced (E3); positive control: the 48 one-turn runs show the iteration equal to the totals.
- Test row 1's expected values: by hand from price.compute, tol = (2+228+649+5621)/1e6 x 0.5 = 0.00325. 0.0496658 -> agree yes. 0.06 (gap 0.0103) -> agree no. Correct and drawn from the arithmetic, not code output.
- Test row 5: traced by hand; `{"price": 1, "tokens": {"m": {}}}` is right.
- `drop_money` callers: 2 (positive control: the def line, same grep).
- probe: none -- plan gate, no new behaviour in a tree.

similar: price.one_object and price.no_constant exist (F2 reuses both); arm.load_json is the lenient twin to replace for run.json.
friction: D-20 is only in the registry (`words.py show D-20` from the worktree printed `no such record`; it worked from the main checkout).

## Trail
- Read: the dispatch, the brief, the draft whole, D-20 (words.py show, main checkout), arm.py whole, price.py 20-229, seeded.py 378-476, rates.yaml, C0-4 and B4 lines by script, test_score.py defs, scout digest by grep.
- Scripts (scratchpad t-9121-1/m.py, m2.py, run with `python -B -I`): m.py printed `runs 96 max raw bytes 13389`, `money keys run.json {}`, `max |recomputed-total_cost_usd| (5.55e-17, ...T6-old-47...)`, `count 96 exact(<1e-9) 96`, `(num_turns, len(iterations))` all `(n, 1)`. m2.py printed `('service_tier', 'standard'): 96, ('inference_geo', 'global'): 96`, `cache 5m 0 1h 1269607`, `deep: ESCAPES RecursionError`, `dup+NaN: {'status': 'measured', 'wall_s': nan}`.
- git: `merge-base --is-ancestor e554cf61 75416953` -> ancestor; the diff stat on measure/ and the two test files was empty.

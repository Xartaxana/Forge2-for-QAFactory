# Draft t-9121: `arm.py collect`, the part that can be built today (C0-4 as B4 amends it)

designer: this file (draft for Lead acceptance; no dispatch uses it before acceptance). Facts marked `measured` were read by the designer with Read/Grep/Glob (no shell); `estimate` carries the command the Lead runs.

## Revision r1 (verdict forge/specs/reviews/t-9121-c04-collect-plan.md; D-21)
- F1 -> `run_expect` column, checked by 7(e) -> N1 rule 7(e), SHAPES, test row 3
- F2 -> one strict reader `read_doc` -> N1 rules 1, 3, Limits, test rows 3, 6
- F3 -> one text per case -> N1 rule 7(b)(c)(d), keys K2, test row 2
- F4 (D-21) -> K7, models named -> 1.3 K7, N1 rule 7(b), test row 3
- F5 -> `money` column -> N1 rule 5, SHAPES, test row 3
- F6 -> `import price` first; old 7(e) dropped (slot reused by F1) -> N1 rule 1, edges, Small choices
- F7 -> no `start` -> `no harness session` -> N1 rule 3, edges, test row 3
- questions Q7-Q9 of r1, decided by D-23 -> section 5, N1 rule 1, test row 6

## 1. Frame

### 1.1 What exists (measured)
- `measure/tools/arm.py` has `launch` (with `--dry-run`) and `compare`; no `collect` (Lead fact: grep `add_parser|collect`, 2 parsers, collect 0 hits). Header card line: `# card: S11-1 (amends C0-4 ...)`; refs.json holds an allow row for the token S11-1 in arm.py.
- `launch` writes `<out>/raw.txt` (harness stdout whole), `<out>/out.txt`, `<out>/run.json` (the row: run, arm, mode, fingerprint, start, end, wall_s, tokens, status). `tokens` is the harness `modelUsage` dict after `drop_money` (only inside that dict). Measured: run.json of `20261126T231457827266-T1-judge-2` (copies_root) carries `tokens.claude-opus-5-5` = inputTokens [private], outputTokens [private], cacheReadInputTokens [private], cacheCreationInputTokens [private], webSearchRequests 0, contextWindow, maxOutputTokens, thinkingTokens [private], cacheCreationEphemeral5mInputTokens 0, cacheCreationEphemeral1hInputTokens [private], canonicalModel, provider.
- The raw harness output (Read of that run's `out/raw.txt`, one JSON line, measured) also holds `total_cost_usd` [private], `modelUsage.<model>.costUSD` [private] and `costBasis` "list", top-level `usage.speed` "standard", `fast_mode_state` "off", `num_turns`, and `usage.iterations` (a list of per-call usage WITHOUT a model name).
- Per-call usage: NOT carried. Measured on `...T1-new-1/out/raw.txt`: `num_turns` 6, `usage.iterations` holds 1 entry (the last call only). So `price.bucket` cannot be fed per call today.
- Two sources agree on the real row (measured arithmetic, rates of claude-opus-5-5 in measure/rates.yaml: in 4, out 20, cache_read 0.20, cache_write_1h 8 per million): [private]x4 + [private]x20 + [private]x0.20 + [private]x8 = [private] per million = [private] = `total_cost_usd`. The same check on T1-new-1: [private]x4 + [private]x20 + [private]x0.20 + [private]x8 = [private] per million = [private] = its `total_cost_usd`. Hence: `outputTokens` already includes `thinkingTokens` (adding them would overprice), and all cache writes of these runs are 1-hour writes.
- `measure/rates.yaml`: 6 rate rows, every `tariff_date` is 2026-12-01 (Read, measured); claude-haiku-5-5 has a second row with `prompt_over` 100000 (a tiered model).
- `price.py`: `compute(tokens_by_model, harness_cost=None, at=None, path=RATES)` returns `{"price": "unmeasured: <why>"}` or `price | from/to`, `currency`, `rate_rows`, `agree`, optional `label`, `finding`; raises `ratchets.Refuse` on a bad `at` or a malformed rates file; token kinds `in, out, cache_read, cache_write, cache_write_1h`; a count above 10^12 is unmeasured. `bucket(model, speed, prompt_tokens, path)` names the bucket id. No caller outside price.py and its tests (Lead fact).
- `seeded.py` calls only `arm.py launch --task --spec --out` and writes the spec into `<out>/launch.json` first (`call_arm`, measured); `append` passes every runs.jsonl row through `arm.drop_money` (measured); `score_rows` copies `tokens` from the run row.
- copies_root `C:/QAFactory/forge2-copies/seeded` holds the out folders of both critic exams: Glob `forge-roles/critic/*/**/raw.txt` gave the two stamps 20261126T231457827266 and 20261126T231522133667, each out folder with launch.json, out.txt, raw.txt, run.json (measured on T1-judge-2). EXAMS.md section 8 says keep `out/`.
- The repo result folders `measure/runs/forge-roles/critic/20261126` and `20261126-2` hold runs.jsonl rows equal to run.json plus `task` (measured, first rows).

### 1.2 What the cards say
- C0-4 Delivers: `collect` (arm `out/` + run row into the run folder, F21 (a)); No trace: `collect` re-reads source HEAD + status recorded by `prepare`, unequal -> `trace: source changed`; K2 no money key in a run row or collected file.
- B4 amends C0-4: `tokens` per model `<model>: {in, out, cache_read, cache_write}`; harness cost kept as `harness_cost` (with currency; a check field, never the price); the row gains `price` (or `from`/`to`), `currency`, `rate_rows`, `agree` from `price.compute`; K2 -> price with tariff date or `price: unmeasured: <why>`, `harness_cost` or `harness_cost: unmeasured: <why>`. B4 edge: rows collected before B4 lands -> `price: unmeasured: price.py not built`; rows are not rewritten. B4 deps: `collect` calls `compute`.
- B12 amends B4: optional `cache_write_1h`; `bucket` used by C0-4 `collect` when its harness output carries per-call usage; exact model id match.
- C2-6: `score` carries tokens and wall from the arm's run row; B4 amends its "no money key" -> "price from the arm's run row".

### 1.3 Conflicts noticed (reported, not decided)
- K1. B4's token shape names four kinds; the measured runs write 100% of their cache as 1-hour writes, priced at a different rate. B12 added `cache_write_1h` to the rate rows and `compute` reads it, so this draft writes five kinds. Settled by B12, no fork.
- K2. B4's edge says "one writer of run rows: `arm.py`", but `seeded.py::append` writes runs.jsonl today. Fork Q5.
- K3. C2-6's body still says "no money key", but B4's amends line overrides it. The reading rule (amends lines win) settles it, no fork.
- K4. Every rate row is dated 2026-12-01, and every critic exam row started 2026-11-26. Under the brief's edge (3) (the run's date, never today's), every old row prices as unmeasured. Fork Q4.
- K5. The brief's edge (2) shape `{in, out, cache_read, cache_write}` leaves 1-hour writes nowhere. Resolved with K1.
- K6. The card S11-1, named in arm.py's header, has no heading in forge/specs (measured: grep `^### S11-1` gives 0; refs.json calls it a plan-record node). Its thin-node edges are taken from arm.py's docstring.
- K7. B4's edge prices a mixed-model run per model; this draft never prices it (S11-1's model rule, rule 7(a)/(b)). D-21 (the Architect, 01.12.2026): N1 keeps this way -- more than one model, or another model than the row's, -> price unmeasured with the models named (such a run is not scored). B4's per-model price stays owed to the full C0-4 node.

### 1.4 Variety, invariants, owners
- variety: none of axes 1-8 of the frame spec -- this is a forge measuring tool and reads no project. The one variety it meets is the harness output shape. A data row holds it, keyed by the spec's `models_key` value (a capability key, never a harness name; AR-1). An unknown shape -> `unmeasured`. `narrows`: none.
- factory/: not touched, so no line of factory/RULES.md applies.
- Invariants (each rule in section 2 names one):
  - INV-1: a wrong price is never written. Every unknown -> `unmeasured: <why>`, never 0, never a guess, never a partial total.
  - INV-2: a written price can be recomputed from the row's tokens, the run's start date and the named rate rows.
  - INV-3: money keys reach a written row only through the one allow-list.
  - INV-4: `collect` never changes the launch's evidence: run.json, raw.txt and launch.json bytes stay as they were.
  - INV-5: one collected row per out folder; the same inputs give the same bytes.
  - INV-6: the harness figure is a check, never the price.
  - INV-7: outside input never crashes `collect`. It gets a refusal (exit 2) or an `unmeasured` field, never a traceback.
- Owners: every check here serves data (code). Classes: shape (key sets, number forms, sizes), xref (model vs row, cache total vs split, run vs spec, two sources), presence (raw.txt, cost key, rate row). No judgment check; P13 not touched.
- Direction of error (`drop_money` takes a more consequential role: it gains an allow-list, so a money key can now pass): a key wrongly kept is worse than a key wrongly dropped. Keep therefore matches exact names, case-sensitive, at the row's top level only. Adversarial inputs (test row 5): top-level `Price`, `harness_cost ` (trailing space), `price` nested in tokens, `costUSD` nested, top-level `cost_note` -> all dropped.

## 2. The node (card amendment, C0-4 by B4)

### N1 `arm.py collect`: harness cost, per-model tokens, price, for a launch out folder
- amends: C0-4 Delivers `collect` (the part buildable before C0-2/C0-3) and K2 as B4 rewrote it; uses B4's `compute` and B12's `bucket` without changing them.
- Delivers: `measure/tools/arm.py`:
  - CLI `arm.py collect --spec <launch.json> --out <dir>` (the same two flags and the same spec file `launch` takes).
  - Exit codes: 0 means one collected row was written to `<out>/collected.json` and printed as the LAST stdout line, as `launch` prints; 2 means refused, nothing written.
  - A pure function `collect_row(spec, out_dir, rates=None)` returns the row; `rates=None` means price.py's default path. Tests pass a fixture rates file.
  - Data, one place each:
    - `MONEY_KEEP = ("harness_cost", "price", "from", "to", "currency", "rate_rows", "agree")`.
    - `RAW_CAP = 16 * 2**20` (bytes).
    - `MAX_MODELS = 8`.
    - `SHAPES`, one row keyed by `models_key` `"modelUsage"` (table below).
  - `drop_money(value, keep=())`: `keep` applies only to the keys of the top-level dict; below the top every key matching `MONEY` is dropped, as today. With the default `keep=()` the behaviour is unchanged for both current callers, `from_json` and `seeded.append`.
- Algorithm. Each step is written for the builder, with its refusal or `unmeasured` text verbatim; `<p>` = the path.
  1. The first statement of `collect_row` is `import price` (lazy for `launch` and `seeded`, which import arm; price.py is a built dep, so no ImportError branch). ONE strict reader `read_doc(path)` reads launch.json, run.json and raw.txt (INV-7); it starts with its own lazy `import price`. `load_json(path, what)` keeps its name and its two callers (`read_spec`, `fingerprint_of`) and becomes `read_doc` plus `raise Refuse("<what> <path>: <why>")` (D-23, Q9 (a): the spec and a compared run row are outside input too); `read_spec`'s own `must be one JSON object` line goes (the reader says `not one JSON object`). `collect` reads the spec with `read_spec(a.spec)` and run.json with `load_json(<out>/run.json, "run row")`. `read_doc` reads at most `RAW_CAP + 1` bytes and returns the dict or the FIRST why of:
     - absent -> `absent`;
     - 0 bytes or only whitespace -> `empty`;
     - more than `RAW_CAP` bytes -> `over 16777216 bytes`;
     - not strict UTF-8 -> `not UTF-8`;
     - `json.loads(text, object_pairs_hook=ratchets.one_object, parse_constant=ratchets.no_constant)` (both reused, no second copy) raising ValueError or RecursionError -> `not JSON (<type(exc).__name__>)`. This covers a BOM and malformed text (`JSONDecodeError`), a duplicate key, NaN/Infinity and a number over the 4300-digit limit (`ValueError`) and deep nesting (`RecursionError`);
     - not a dict -> `not one JSON object`.
     
     Refusals on run.json, exit 2, nothing written:
     - any why of `read_doc` -> `refused: run row <p>: <why>`, e.g. `refused: run row <p>: not JSON (RecursionError)` (a duplicate `status` can never flip an unmeasured run to priced; NaN never reaches collected.json);
     - `row.get("run") != spec["run"]` -> `refused: run row <p>: run <row run> is not the spec's run <spec run>` (INV-5: a row belongs to its launch).
  2. Copy these keys, when present, verbatim from run.json, in this order: `run, arm, mode, fingerprint, start, end, wall_s, status`. Copy no other run.json key; run.json's `tokens` is not the source (rule 4).
  3. Raw document (edges 1, 9; INV-1, INV-6, INV-7).
     - run.json has no `start` key (launch ran no harness session, e.g. status `unmeasured: harness version unknown`, and wrote no raw.txt) -> why `no harness session`; raw.txt is NOT opened, so a raw.txt left by an earlier launch into the same `--out` is never read as this run's.
     - Otherwise `read_doc(<out>/raw.txt)` (rule 1); its why is prefixed `raw.txt `, e.g. `raw.txt absent`, `raw.txt over 16777216 bytes`, `raw.txt not JSON (RecursionError)`.
     
     On any of these, `tokens`, `harness_cost` and `price` are each `unmeasured: <why>`, the same why in all three, and the row is still written (exit 0); rules 4-7 are skipped.
  4. Shape row: `SHAPES.get(spec["models_key"])`. None -> `tokens: unmeasured: no usage shape for models_key <k>`; `harness_cost` and `price` take the same why. The raw document is the ONE source of both tokens and harness cost (INV-2, INV-6: the price and its check come from one document).
  5. Tokens (edge 2). `models = doc.get(models_key)`:
     - not a dict -> `tokens: unmeasured: no <models_key> object in raw.txt`;
     - more than `MAX_MODELS` keys -> `tokens: unmeasured: <n> models over 8`.
     
     Otherwise, per model `m`, in the raw order, `tokens[m]` is the normalised dict `{in, out, cache_read, cache_write, cache_write_1h}`, or `unmeasured: <why>` for the FIRST failing check in this order:
     - a key of `models[m]` that is in none of the columns `map`, `cache_total`, `info`, `expect`, `zero`, `money` -> `unknown usage key <k> of <m>`. The `money` column lists exactly `costUSD` and `costBasis`; any other key, money-looking or not (e.g. `cacheWriteCostTokens`), is an unknown key;
     - a `map` key missing -> `no <k> for <m>`;
     - a `map` or `cache_total` value that is not an int (bool and float refused, `2.0` included) -> `<k> of <m> is not a whole number`;
     - a negative value -> `<k> of <m> is negative`;
     - a value over 10^12 -> `<k> of <m> is over 1000000000000`;
     - `cache_total` present and not equal to the 5m + 1h sum -> `cache write total <t> of <m> is not 5m <a> + 1h <b>`;
     - `cache_total` present while a split key is missing -> already `no <k> for <m>` (the 5m/1h split is never guessed);
     - an `expect` value that differs -> `<k> of <m> is <v>, expected <e>` (for `canonicalModel` the expected value is `m` itself).
     
     These are token failures. The `money` keys (`costUSD`, `costBasis`) are read only by rule 6 and are never in `tokens`.
  6. Harness cost (edge 1). `doc.get(shape.cost_key)`:
     - absent -> `harness_cost: unmeasured: no total_cost_usd in raw.txt`;
     - not an int or float, a bool, or not finite (1E400 parses to inf) -> `harness_cost: unmeasured: total_cost_usd <repr> is not a finite number`;
     - negative -> `harness_cost: unmeasured: total_cost_usd is negative`;
     - any model's `costBasis`, when present, other than `"list"` -> `harness_cost: unmeasured: cost basis <v> of <m>, not list` (a subscription figure compared with list rates would fake `agree: no`);
     - otherwise `{"amount": <the number as parsed>, "currency": shape.cost_currency}`.
     
     The cost is never 0 by default, and it is read whatever the status (the money was spent).
  7. Price (edges 3, 6, 8; INV-1, INV-2). Runs only when rules 3-4 left `price` unset. The first matching line wins, and its text is the `price` value:
     - (a) `status` absent or not the exact string `measured` -> `unmeasured: run unmeasured`;
     - (b) `model_status(spec, models)` (reused unchanged) is not `measured` -> its text AS IT IS (it starts `unmeasured: `, no second prefix), naming the models sorted, e.g. `unmeasured: model (row claude-opus-5-5, reported claude-haiku-5-5, claude-opus-5-5)` (K7, D-21). A launched mixed run carries that text as `status` (rule 2), so its price is (a)'s text (Q8). Then, still (b): a reported model id that matches rule 9's money pattern (cost|usd|price) -> `unmeasured: model id <m> matches cost|usd|price` (rule 9 would drop its tokens and rate row, leaving a price nobody can recompute: INV-2, code verdict finding 3);
     - (c) `tokens` is a string, or any model's tokens (first in raw order) is a string -> `unmeasured: tokens: <why>`, where `<why>` is that string with its leading `unmeasured: ` stripped, e.g. `unmeasured: tokens: unknown usage key newTokens of claude-opus-5-5`;
     - (d) `start` does not fullmatch `\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z` -> `unmeasured: no run start date (start <repr(start)>)`, e.g. `unmeasured: no run start date (start 'x')`; the same text when `start[:10]` is no calendar date (`2026-02-30`: `price.day` refuses it; code verdict finding 4). Otherwise `at = start[:10]`, the run's UTC date, never today (a missing `start` never reaches here: rule 3);
     - (e) a `run_expect` path of the shape row (table order) whose value differs from the expected one -> `unmeasured: <path> <repr(value)> has no rate row`, e.g. `unmeasured: usage.service_tier 'priority' has no rate row`; the path absent -> `unmeasured: <path> absent`. The comparison is type-exact (`0.0`, `false`, `"0"` are not 0). Tier, residency, credit and fast mode are pricing dimensions no rate row carries; only the measured values price (INV-1);
     - (f) speed = `doc["usage"]["speed"]` (the `speed_path` of the shape); absent or not in `("standard", "fast")` -> `unmeasured: speed <repr> not reported`;
     - (g) per-call usage is absent today (rule from 1.1), so per model: if `price.bucket(m, speed, 10**12, rates) != price.bucket(m, speed, 0, rates)`, the model has prompt tiers -> `unmeasured: no per-call usage for tiered model <m>` (never the base tier: it would underprice long prompts). `bucket` is used ONLY as this probe until a harness output carries per-call usage;
     - (h) a `zero` key (`webSearchRequests`) absent -> `unmeasured: no webSearchRequests for <m>` (an absent count is never 0: code verdict finding 1); above 0 -> `unmeasured: <n> webSearchRequests of <m> have no rate row`;
     - (i) call `price.compute({price.bucket(m, speed, 0, rates): tokens[m] ...}, harness_cost if it is a dict else None, at, rates)`. A `ratchets.Refuse` from `bucket` or `compute` -> `unmeasured: rates refused (<msg>)`. A returned `price` starting with `unmeasured: ` -> that text + ` at <at>` (names the model and the date, e.g. `unmeasured: no rate for claude-opus-5-5 at 2026-11-26`). Otherwise copy every key compute returned (`price` or `from`/`to`, `currency`, `rate_rows`, `agree`, `label`, `finding`) into the row.
  8. `trace: "unchecked: no prepare record (C0-4 prepare owes the source re-read, after C0-2/C0-3)"` is always written. No copy into a measuring project's run folder is made, since none exists: C0-4's full `collect` owes it. The row says nothing else about it.
  9. Write (edge 5; INV-3, INV-5). `row = drop_money(row, keep=MONEY_KEEP)`. The text is `json.dumps(row, indent=1) + "\n"`, with no timestamp in the row. Write it to `<out>/collected.json.tmp`, then `os.replace` onto `<out>/collected.json`; this is the only file `collect` writes; when the write or the replace fails the `.tmp` is removed before the refusal (exit 2 = nothing written; code verdict finding 2). Print `json.dumps(row)` as the last stdout line. Running it twice on unchanged inputs (run.json, raw.txt, launch.json, rates.yaml) gives the same bytes and still one file. A rate row appended later may change the price on a re-collect; this is intended, since `rate_rows` names the row used.
- `SHAPES["modelUsage"]` (the one data row; from the measured raw.txt keys):

| column | keys -> meaning |
|---|---|
| map | inputTokens -> in; outputTokens -> out (includes thinking: measured two-source equality); cacheReadInputTokens -> cache_read; cacheCreationEphemeral5mInputTokens -> cache_write; cacheCreationEphemeral1hInputTokens -> cache_write_1h |
| cache_total | cacheCreationInputTokens (must equal 5m + 1h) |
| zero | webSearchRequests (priced by no rate row: absent or above 0 -> price unmeasured) |
| expect | canonicalModel = the model key; provider = `firstParty` (rate rows are first-party list prices) |
| money (read by rule 6 only, never written) | costUSD, costBasis -- exactly these two (the only money keys in 96/96 real outputs, verdict E2) |
| run_expect (raw paths; rule 7(e)) | `usage.service_tier` = `standard`; `usage.inference_geo` = `global`; `usage.fallback_credit` = null; `fast_mode_state` = `off` (each 96/96, verdict E2); `usage.server_tool_use.web_search_requests` = 0 (96/96 present, code verdict finding 1: the search count's second report, so modelUsage 0 with 3 here is unmeasured). Tier and geo change the bill (geo: estimate, not verified); a credit's effect is unknown (estimate), so only null prices; `usage.speed` stays the priced key (7(f)) and `fast_mode_state` its second report, so fast mode on is unmeasured (Q7) |
| info (read, not priced, not written) | contextWindow, maxOutputTokens, thinkingTokens |
| cost_key, cost_currency | `total_cost_usd`, `USD` |
| speed_path | `usage`, `speed` |

- The collected row: `run, arm, mode, fingerprint, start, end, wall_s, status` (from run.json), `tokens` (`{<model>: {in, out, cache_read, cache_write, cache_write_1h} | "unmeasured: <why>"}` or `"unmeasured: <why>"`), `harness_cost` (`{amount, currency}` or `"unmeasured: <why>"`), `price` (number or `"unmeasured: <why>"`), or `from`/`to`, then `currency`, `rate_rows`, `agree`, `label`, `finding` as compute gives them, then `trace`.
- Limits (edge 7), each with a row AT and BEYOND: raw.txt of exactly `RAW_CAP` bytes (the real-shape doc padded with trailing spaces) prices as test row 1, `RAW_CAP + 1` -> the three fields `unmeasured: raw.txt over 16777216 bytes`; run.json of exactly `RAW_CAP` bytes (the real row padded with trailing spaces) is read and the row written, `RAW_CAP + 1` -> `refused: run row <p>: over 16777216 bytes`, exit 2; 8 models are normalised, 9 -> unmeasured; a count of 10^12 is accepted, 10^12 + 1 -> unmeasured. RAW_CAP is 16 MiB (B12's chunk size); measured by the Lead 01.12.2026: the largest of 96 real raw.txt is 13389 bytes (`python -c "import glob,os;print(max(os.path.getsize(p) for p in glob.glob('C:/QAFactory/forge2-copies/seeded/forge-roles/*/*/*/out/raw.txt')))"`), so the cap holds.
- owns: C:/QAFactory/forge2-repo/measure/tools/arm.py (docstring gains the `collect` usage line and the collected row; the card line stays `# card: S11-1 (amends C0-4 ...)`, so refs.json's allow row stays valid); rows in C:/QAFactory/forge2-repo/forge/tests/test_score.py (C0-4's test file; B4's rows untouched). Not owned: measure/tools/seeded.py, forge/tests/test_seeded.py, measure/tools/price.py, measure/rates.yaml.
- deps: B4 and B12 built (price.py at e554cf6, measured); none on C0-2, C0-3, the t-2126 branch or seeded.py.
- keys: K1 the real-shape fixture prices to [private] USD, `agree: yes`, tariff date named; K2 every written row holds `price` with `rate_rows`, or `from`/`to` with `rate_rows` (compute on `agree: no` returns no `price`), or `price: unmeasured: <why>`, and `harness_cost` or `harness_cost: unmeasured: <why>`; no key matching cost|usd|price outside `MONEY_KEEP` at the top, none below it; K3 run.json, raw.txt and launch.json bytes unchanged by `collect` (sha256 before and after); K4 a second `collect` gives byte-identical collected.json; K5 no input of the battery gives a traceback or an exit other than 0/2.
- edges -> invariant: raw absent, empty, broken, over cap, not UTF-8 -> three `unmeasured` fields, row written (INV-7, INV-1); unknown, missing, non-integer, negative or oversized usage key -> that model's tokens unmeasured, price unmeasured (INV-1); second model reported, or another model -> price `unmeasured: model (...)` naming them (INV-1; S11-1's model rule; K7, D-21); pricing dimension other than measured (tier, geo, credit, fast mode) -> price unmeasured (INV-1); run.json without `start` -> three fields `unmeasured: no harness session`, raw.txt not read (INV-1, INV-6); run start malformed -> price unmeasured, never today's date (INV-2); no rate row covering the date -> `... at <date>` (INV-1, INV-2); tiered model without per-call usage -> unmeasured (INV-1); status not measured -> `unmeasured: run unmeasured` (INV-1); money key outside the list, at any depth -> dropped (INV-3); twice on one folder -> same bytes, one file (INV-5); run.json/spec broken (any `read_doc` why: deep nesting, duplicate key, NaN, BOM, over cap) or of another run -> exit 2, nothing written (INV-4, INV-5, INV-7). B4's `price.py not built` edge has passed (price.py built, deps), so N1 has no such branch.
- test: `forge/tests/test_score.py` rows, strongest first. Fixtures are built in `tmp_path` from Python literals copying the measured raw.txt shape; a fixture rates file comes from the existing `rates(tmp_path, *rows)` helper; no harness is launched.
  1. Real shape: the T1-judge-2 usage and `total_cost_usd` [private], start 2026-11-26, plus a claude-opus-5-5 rate row (4/20/0.20/5/8, tariff 2026-11-01) -> tokens `{in [private], out [private], cache_read [private], cache_write 0, cache_write_1h [private]}`, `price` [private], `agree: yes`, `rate_rows {claude-opus-5-5: 2026-11-01}`, `harness_cost {amount [private], currency USD}`. The same with `total_cost_usd` 0.06 -> `from`/`to`, `agree: no`, a finding. | expected from: the hand arithmetic in 1.1 and the harness's own figure (B4 two sources)
  2. Date: the same fixture against a rate row dated 2026-12-01 -> `price: unmeasured: no rate for claude-opus-5-5 at 2026-11-26`, `harness_cost` kept; start `"x"` -> `unmeasured: no run start date (start 'x')`. | expected from: the brief's edge (3), B4 edge
  3. Unknown battery (one parametrized table: input -> field -> exact text; asserts `not isinstance(value, (int, float))` for every unmeasured field):
     - raw.txt absent, empty, `"   "`, BOM + JSON, bytes `\xff`, `[1]`, `{"a":1,"a":2}`, `NaN`, 100000 `[` brackets (`raw.txt not JSON (RecursionError)`), `RAW_CAP` bytes (prices as row 1) and `RAW_CAP + 1` bytes;
     - run.json without `start` (status `unmeasured: harness version unknown`) with a leftover real raw.txt in the folder -> `tokens`, `harness_cost`, `price` each `unmeasured: no harness session`, exit 0;
     - no `total_cost_usd`, `"0.05"`, `true`, `1E400`, `-1`, `costBasis: "subscription"`;
     - in `modelUsage`: an unknown key `newTokens` (price `unmeasured: tokens: unknown usage key newTokens of claude-opus-5-5`), `cacheWriteCostTokens: 5` (`unknown usage key cacheWriteCostTokens of claude-opus-5-5`), a missing `inputTokens`, `2.0`, `true`, `-1`, 10^12 + 1, a cache total that is not the sum, a missing 1h key, `canonicalModel` other, `provider: "bedrock"`, `webSearchRequests: 1`, `webSearchRequests` absent, a model id `claude-USD-1` (7(b));
     - `usage.service_tier: "priority"` -> `unmeasured: usage.service_tier 'priority' has no rate row`; `usage.service_tier` absent -> `unmeasured: usage.service_tier absent`; `usage.inference_geo: "us"`, `usage.fallback_credit: 1`, `fast_mode_state: "on"` -> the same form; `harness_cost` kept;
     - `usage.speed` absent, `fast` with no fast row, a claude-haiku-5-5 run under rows with `prompt_over`, 8 and 9 models;
     - row model claude-opus-5-5, status `measured`: raw reports it and claude-haiku-5-5 -> `unmeasured: model (row claude-opus-5-5, reported claude-haiku-5-5, claude-opus-5-5)`; raw reports only claude-haiku-5-5 -> `unmeasured: model (row claude-opus-5-5, reported claude-haiku-5-5)`; the first text as `status` (as launch writes it) -> `unmeasured: run unmeasured`;
     - status `unmeasured: harness exit 1`;
     - `models_key` not in `SHAPES`.
     
     | expected from: the brief's edges (1)-(3), (6)-(9); B4 K2; B12 F102 (a); price.py N2
  4. Idempotent and evidence-safe: `collect` twice -> collected.json byte-identical, no `.tmp` left, sha256 of run.json, raw.txt and launch.json unchanged. | expected from: the brief's edge (5); C0-4 No trace (copies kept)
  5. Allow-list: `drop_money({"price": 1, "Price": 2, "harness_cost ": 3, "cost_note": 4, "tokens": {"m": {"price": 5, "costUSD": 6}}}, keep=MONEY_KEEP)` -> `{"price": 1, "tokens": {"m": {}}}`; `drop_money({"harness_cost": 1})` (the default) -> `{}`, so launch and seeded.append are unchanged. | expected from: the brief's edge (4); C0-4 K2 as B4 amends it
  6. Refusals: run.json absent, `[]` (`not one JSON object`), of another run, spec missing `model`; run.json of 100000 `[` (`not JSON (RecursionError)`), a duplicate `status` (`{"status": "unmeasured: x", "status": "measured"}` -> `not JSON (ValueError)`), `"wall_s": NaN` (`not JSON (ValueError)`), BOM + JSON (`not JSON (JSONDecodeError)`), bytes `\xff` (`not UTF-8`), 0 bytes (`empty`), `RAW_CAP + 1` bytes (`over 16777216 bytes`) -> exit 2, the exact `refused: run row <p>: <why>` text, no collected.json. AT: run.json of exactly `RAW_CAP` bytes -> exit 0, the row written. The spec (D-23): launch.json with a duplicate `model` key -> `refused: spec <p>: not JSON (ValueError)`, exit 2, from `collect` and from `launch --dry-run` alike; launch.json `[]` -> `refused: spec <p>: not one JSON object`. | expected from: arm.py's refusal contract (exit 2, no row)
  7. CLI: `main(["collect", "--spec", p, "--out", d])` -> 0, the last stdout line parses to the written row (`seeded.row_of` reads the last line). | expected from: arm.py docstring (one row printed)
  
  Rows 1-3 come first. If the test lines reach the node's code lines before row 7, rows 6-7 fold into one CLI row.

### N2 (named, later): the exam runner calls `collect` (after t-2126 merges)
- Delivers: in `seeded.py::call_arm`, after a `launch` that wrote run.json (not `--dry-run`), call `arm.py collect --spec <same> --out <same>`, and use the collected row as the run row. A refusing or absent `collect` -> the launch row kept, with `price: unmeasured: collect refused (<line>)` (one road: still through arm.py, as I7 wants). `append` passes `keep=arm.MONEY_KEEP`. `score_rows` copies `price`, `agree` and `rate_rows` beside `tokens`. EXAMS.md section 6 "Cost" names price with its tariff date, carrier runs.jsonl fields `price`, `rate_rows`.
- owns: C:/QAFactory/forge2-repo/measure/tools/seeded.py, C:/QAFactory/forge2-repo/forge/tests/test_seeded.py, C:/QAFactory/forge2-repo/measure/seeded/EXAMS.md.
- test: test_seeded.py, the LAUNCH table gains a column `price prefix`. The line `"cost" not in runs.jsonl` becomes: no key matching cost|usd|price outside `MONEY_KEEP`, at any depth. | expected from: B4 amend of C2-6 ("price from the arm's run row")
- deps: N1 accepted; t-2126 merged (the same files). Executor: a builder dispatched by the Lead; the record is opened by the Lead in the work list beside L-6.

## 3. Both worlds: rows launched before `collect`
- The critic exam folders `measure/runs/forge-roles/critic/20261126` and `20261126-2` hold runs.jsonl rows with raw `modelUsage` tokens and no price. Their out folders still exist under copies_root (measured, 1.1).
- What `collect` does with them: run on an old out folder (`--spec <out>/launch.json --out <out>`), it reads the kept raw.txt, so harness_cost is measured and tokens are normalised. The price is `unmeasured: no rate for claude-opus-5-5 at 2026-11-26`, because no rate row is dated on or before 2026-11-26 (K4). It writes `<out>/collected.json` in copies_root only.
- The repo runs.jsonl rows are NOT rewritten (B4 edge: rows are not rewritten; one writer). No backfill node: they stay tokens-only, and `price.py --run <folder>` (a reprint by `--at`) stays their only price road. Fork Q4 decides whether an earlier-dated rate row is added.
- Old rows read by new readers: `price.py::run_report` on today's runs.jsonl -> `unknown token field inputTokens of claude-opus-5-5` (camelCase tokens), i.e. unmeasured, never a wrong figure. Unchanged by N1. After N2, mixed folders (old rows camelCase, new rows normalised) price per row: old rows unmeasured, new rows priced.
- `void: ...` statuses live only in runs.jsonl (seeded sets them after `launch`). `collect` on such an out folder sees `measured` and prices the spend. This is correct (the money was spent), and scoring still reads seeded's status.

## 4. Readers (who else reads each file N1 changes)
Lead's list quoted and answered:
- arm.py -- forge/refs.json: allow row `S11-1` for arm.py; the card line is kept, so unchanged.
- arm.py -- forge/tests/fixtures/refusing_arm.py: a stand-in arm, imports nothing of arm.py (it prints a refusal), so unchanged.
- arm.py -- forge/tests/test_seeded.py: calls launch/compare through seeded. `drop_money`'s default is unchanged, so unchanged in N1; changes in N2.
- arm.py -- measure/runs/forge-roles/e0-arm-mechanics.md: a record of the E0 launch mechanics; history, unchanged.
- arm.py -- measure/seeded/EXAMS.md: unchanged in N1; section 6 changes in N2.
- arm.py -- two scout keys under measure/seeded/forge/scout: exam data naming arm.py as text, unchanged.
- arm.py -- measure/tools/seeded.py: imports `arm.drop_money`, `arm.doc_of`; both are unchanged for its calls (default keep), so unchanged in N1; changes in N2.
- runs.jsonl -- forge/tests/test_score.py: gains N1's rows (this node); B4's `test_run_report` is unchanged.
- runs.jsonl -- forge/tests/test_seeded.py, measure/tools/seeded.py: unchanged in N1 (N1 writes no runs.jsonl); change in N2.
- runs.jsonl -- measure/runs/forge-roles/critic/20261126/result.md: history, unchanged.
- runs.jsonl -- measure/seeded/EXAMS.md: N2.
- runs.jsonl -- measure/tools/price.py: unchanged (see section 3).
- New file `<out>/collected.json` (copies_root, outside every repo): no reader today. N2's seeded reads it through stdout, not the file.
- Blind spots (critic.md readers-search line): Grep `arm\.py|drop_money|run\.json|collected\.json|import arm`, case-insensitive, over `{forge/tools,forge/hooks,factory,.claude}/**`: 0 hits. Positive control with the same tool, glob and flags, pattern `price\.py|journal\.py`: 30 hits in 6 files. So no hook, forge tool, factory file or agent file reads arm.py or its outputs.

## 5. Forks (questions; each node is written on the recommendation)
Decided by D-20 (the Architect, 01.12.2026, until the owner's word): Q1 (a), Q2 (a), Q3 (a) in N1 and (b) joins N2 (the shape row moves to `measure/seeded/arms.yaml` when N2 writes `seeded.py`, so the harness form ends as data in one home), Q4 (a), Q5 (a), Q6 (a).
- Q1. Where the collected row goes (edge 5).
  - (a) `<out>/collected.json` plus stdout; run.json untouched. Recommended: INV-4, the launch evidence stays.
  - (b) rewrite run.json in place: loses the launch row, and a re-collect reads its own output.
  - (c) append to the result runs.jsonl from arm.py: a second writer of seeded's file.
- Q2. Where tokens are normalised.
  - (a) only in `collect`; `launch` unchanged; runs.jsonl gets normalised tokens through N2. Recommended: N1 needs no seeded/test_seeded write.
  - (b) in `launch` now: changes every reader of runs.jsonl tokens in the same round, and those files are on t-2126.
- Q3. Where the harness output shape lives.
  - (a) `SHAPES` in arm.py keyed by `models_key`. Recommended: buildable now; still a data row read by a capability key.
  - (b) fields of the `launch` row in measure/seeded/arms.yaml (cost key, usage map): needs `seeded.py::spec_for` to copy them (N2's files). Cost of (b) later: one row per harness in arms.yaml.
- Q4. Old rows' price (K4).
  - (a) keep `unmeasured: no rate ... at 2026-11-26`; tokens and harness_cost carried. Recommended: edge (3), INV-1.
  - (b) the Lead adds, via `price.py add-rate`, rows with an earlier tariff date, only from a source that dates the tariff on or before 2026-11-26. Then a re-collect prices them; no N1 change.
  - (c) price at the newest row: forbidden by edge (3), listed only to close it.
- Q5. B4's "one writer of run rows: arm.py" vs `seeded.append` (K2).
  - (a) arm.py produces the row (launch/collect print it), seeded copies it verbatim into runs.jsonl; read "writer" as producer. Recommended: no new writer.
  - (b) N2 moves the runs.jsonl append into arm.py (`collect --append <file>`). Cost: arm.py learns the exam folder layout.
- Q6. Harness cost on a run that is not measured.
  - (a) kept, as a check field. Recommended: the spend is real, and B4 keeps the figure for rows collected before B4.
  - (b) `harness_cost: unmeasured: run unmeasured`: hides real spend.

Decided by D-23 (the Architect, 01.12.2026, until the owner's word), the questions r1 raised:
- Q7 (a). `fast_mode_state` other than `off` (F1) -> unmeasured until a measured fast output adds its value to `run_expect`; 96/96 are `off`. Not taken: `on` allowed with speed `fast` (guesses how two unmeasured values pair).
- Q8 (a). 7(a) stays before 7(b): a launched mixed run's price is `unmeasured: run unmeasured` (edge 6 verbatim), its models named by the copied `status`.
- Q9 (a). launch.json and a compared run row go through the strict reader (rule 1, test row 6): a sibling of F2, fixed in the node that owns arm.py. `load_json`'s refusal text changes; no test asserts the old one (Lead: grep `unreadable|must be one JSON` over forge/tests, no row of arm.py; the same grep hits test_hooks.py).

## Small choices closed (no design weight)
- `at` is the UTC date of `start`, the row's own clock: launch writes `Z` times.
- `harness_cost` amount is the parsed JSON number (float), as compute takes it; there is no Decimal re-parse, since compute's tolerance is computed from the rate rows.
- `ratchets.one_object` and `ratchets.no_constant` are reused by `read_doc` (forge/tools/ratchets.py, the one strict form; price.py and arm.py call them).
- run.json fields copied: the closed list in rule 2; `turns`, `project`, `human_count`, `passes` stay owed by C0-4's full node (they need a record or project.yaml).
- The lazy `import price`, first statement of `collect_row`, keeps `launch` and `seeded`'s import of arm free of price.py.
- Atomic write by `.tmp` + `os.replace`.

## Reading trail
- Read whole: the dispatch; forge/specs/recon/t-9120-c04-collect-built-or-owed.md; measure/tools/arm.py; measure/tools/price.py; measure/rates.yaml; forge/refs.json.
- Read in part: seeded.py (Exam, next_dir, read_jsonl, prior_rows, append, record, spec_for, unmeasured, row_of, call_arm); test_seeded.py (exam, LAUNCH, test_launch_through_arm); EXAMS.md sections 6-8; refs.py (key_findings, PathJudge); test_score.py (defs by Grep).
- Cards by Grep with heading context: C0-4 (Delivers, No trace, Run row, keys, edges, test); B4 (amends, Delivers, owns, deps, keys, edges, test); B12 (amends, Delivers, edges, test); C2-6 text by Grep `tokens and wall|no money|without money`.
- Data: run.json, raw.txt (whole) of `critic/20261126T231457827266/...-T1-judge-2/out`; raw.txt of `...-T1-new-1/out` by Grep `total_cost_usd|num_turns|iterations|modelUsage|speed`; first rows of both critic runs.jsonl.
- Greps (positive controls):
  - headings `^### (C0-2|C0-3|C0-4|C0-5|B1|B4|B12|C2-6|C2-7|C4-7|A27|A30|C3-1|C1-6) ` over forge/specs: 14 hits, one each; `^### S11-1`: 0 (control: the same grep finds C0-4);
  - money/drop_money/tokens in test_seeded.py: 1 hit (the `cost` line);
  - copies_root in arms.yaml: `C:/QAFactory/forge2-copies/seeded`, models_key `modelUsage`, text_key `result`;
  - Glob raw.txt under copies_root critic: both stamps present;
  - readers blind spots: as in section 4.
- Designer-added load-bearing facts (measured here): the two-source equality (1.1), the per-call absence (1.1), every tariff_date 2026-12-01, the old out folders present. One estimate: RAW_CAP, with its command.

# Scout digest t-9120: card C0-4 `arm.py collect`, built or owed at e554cf6; do the role exams wait for it

Saved verbatim by the Lead (session 0e4776ae, 01.12.2026) from the scout's final message; accepted by its trail (journal, accept of t-9120).

DIGEST t-9120 (read-only; main checkout at HEAD only; branch w/t-2126 NOT read). C0-4 `arm.py collect` is not built, and I found no step of the exam run that needs it.

Prose.
- `measure/tools/arm.py` has only `launch` (with --dry-run) and `compare`. Its header says "card: S11-1 (amends C0-4)". `prepare`, `answer` and `collect` are absent.
- `launch` writes raw.txt, out.txt and run.json into `--out`.
- `score.py` and `forge/tools/band.py` do not exist.
- `price.py` is built, with `compute(tokens_by_model, harness_cost, at, path)` and `bucket()`. `measure/rates.yaml` has 7 `tariff_date` hits; L-6 history says six official rows were merged in PR 18.
- Nothing calls `price.compute` except `price.py` itself and its tests. test_score.py holds 14 `test_*` rows and every one tests price.py. No test file calls `arm.py collect`.
- L-6 is state `in_work`, P1. Its text says "C0-4 `arm.py collect` (the caller of price.compute, per-model tokens, harness_cost) is not built". Its history says "before the role exams (W-217, W-244)" and "open part: C0-4 arm.py collect ... is not built".
- Gap between L-6 and the code: `launch` already keeps per-model tokens from the harness `modelUsage`, with money keys dropped by `drop_money`. It does not keep `harness_cost` and does not price.

Table 1 (collect and what feeds it)
| item | status | holder | tests | missing |
|---|---|---|---|---|
| `collect` command | absent | would be `arm.py::main` subparser; none exists | none | all. Grep `collect` over measure/, forge/tests, forge/tools, forge/*.md, forge/*.yaml: 5 hits, none in arm.py (clone_ratchet.py::collect and owner-words/worklist text only). The same grep shape does hit clone_ratchet.py, so it works. |
| run row: run, arm, mode, fingerprint, start, end, wall_s, tokens, status | built | `arm.py::launch`, `session`, `fingerprint` | test_seeded.py (LAUNCH table, COMPARE, test_compare) | none |
| run row: project, turns, human_count, passes | absent | none | none | the fields are not written |
| per-model tokens | partly | `arm.py::from_json`, `model_status` | test_seeded.py | no in/out/cache_read/cache_write normalisation. Raw `modelUsage` is kept after the money drop. |
| `price.compute` call and `harness_cost` field (B4) | absent | `price.py::compute` exists but has no caller; would be called from `collect` | test_score.py tests `compute` alone | no `price`, `currency`, `rate_rows`, `agree` fields on the row. `drop_money` throws `harness_cost` away. |
| money-key drop | built | `arm.py::drop_money`, `MONEY` regex | test_seeded.py line 144 ("no money key in a row"); no direct `drop_money` test | `launch` drops money keys only inside the models dict, not on the whole row. B4 changes the rule: keep `harness_cost`. |
| source re-read, `trace: source changed` | absent | none | none | no `prepare` records the source HEAD/status, so no `collect` re-read |
| copy of the out folder into the run folder | absent | none | none | `launch` writes `<out>` under copies_root only |
| B12 additions | absent | `forge/tools/band.py` does not exist (glob `**/{score,band,collect}*.py` found nothing; control glob `**/{price,arm,seeded}*.py` found 3 files) | none | B12 only imports `compute` and `bucket` from price.py; it adds nothing to `collect` |

Table 2 (exam run, `seeded.py run --set <role>`, `measure/seeded/EXAMS.md` section 6)
| step | command / function | reads | writes | needs collect |
|---|---|---|---|---|
| prepare | `seeded.py::run` calls `check_set`, `load_arms`, `load_key`, `preflight`, `fresh`, `build` | arms.yaml, keys, the frozen snapshot | `<copies_root>/<rid>/tree` | no. It does not call `arm.py prepare` either (not built). |
| launch per repetition | `seeded.py::call_arm` runs `arm.py launch --task --spec --out`; `run_once` retries once | spec written to launch.json | out/raw.txt, out.txt, run.json; `runs.jsonl` row | no. `call_arm` calls only `launch`. |
| judge | `seeded.py::ask_judge` / `judge_critic`, via `call_arm` with `judge_command` | out.txt, key | `judges/`, `lot.json` | no |
| score | `seeded.py::score_rows`; `score` command | scores.jsonl, residual.txt | rows with `tokens: run_row.get("tokens", {})` | no. Tokens come straight from the `launch` row. |
| cleanup | manual, EXAMS.md section 8 | the tree | deletes tree; keeps out/ | no |
Cost today: no price anywhere in the exam. EXAMS.md reports tokens only (section 6, "Cost", carrier `runs.jsonl` field `tokens`). C2-6 (part2b) says `score` carries "tokens and wall from the arm's run row; no money key", and `arm.py` absent or refusing gives `unmeasured`. No C2-6 text names `collect`.

exams wait for collect: no -- `seeded.py::call_arm` calls only `arm.py launch`. `score_rows` takes tokens from that row. EXAMS.md reports tokens and wall only, with no price. The only `collect` mentions in the C2 cards (part2b: C2-7 line 84, C0-4 edge line 81) are about creating a run folder for craft-pages, not for role exams.

Amending cards (all five found by heading; quotes are short)
- A27 (part7:21, 46, 145): `arm.py prepare --seed <measure/<project>/seeds/<id>>` applies `patch.diff` to the run's own clone. The fingerprint gains `seed`, and `seeded_head` is recorded but never compared. `compare` skips `seeded_head`. Neither is in arm.py (the fingerprint there has mode, model, harness, launch, tree, task, rules_bundle).
- A30 (part8:87, 93): "C0-4 fingerprint + field `variant` (absent -> `plain`)"; `score.py` gains `variant`. Not built.
- B4 (part4b:90): `tokens` becomes per model `<model>: {in, out, cache_read, cache_write}`. Money rule becomes "the harness-reported cost is kept as `harness_cost`". The row gains `price` (or `from`/`to`), `currency`, `rate_rows`, `agree`, "from `price.compute`". K2 becomes "price with tariff date, or `price: unmeasured: <why>`". Deps (part4b:102): "`collect` calls `compute`; per-model tokens, `harness_cost` kept". B4's Delivers (part4b-4:4): `bucket(model, speed, prompt_tokens)` is used by "C0-4 `collect` when its harness output carries per-call usage".
- B12 (part4b-4:4, 9, 78): B12 does not amend C0-4 directly. Its text reads "tokens x rate row in `arm.py collect` vs the harness's own figure", and says `band.py` imports `compute` and `bucket`. There is no C0-4 change beyond that.
- B1 (part4b:53): C0-4 `project.yaml`: `stand: none` becomes a legal value, "precheck skipped and named in the run row". It does not touch `collect`.

Trail
Files read: the dispatch file; arm.py (whole); price.py lines 172-220; seeded.py lines 425-470, 573-602, 686-697; EXAMS.md lines 1-103; worklist.yaml line 7 (L-6); spec lines C0-4 62-73 (part2); B4 lines 47-53, 90, 101-102 (part4b); B12 lines 4, 78 (part4b-4); A27 lines 21, 46, 140, 145 (part7); A30 lines 87-93 (part8).
Greps:
- `^### (C0-4|A27|A30|B1|B4|B12|C2-6)\b` over forge/specs: 9 hits, including all 6 headings and C2-6.
- `\bcollect\b` over measure/**, forge/tests, forge/tools, forge/*.md, forge/*.yaml: 5 hits, none in arm.py.
- `^def |class |argparse|add_parser` in arm.py: 2 subparsers (launch, compare).
- `import price|price\.compute|harness_cost` over measure, forge/tools, forge/tests, forge/hooks: 71 hits, all in price.py, test_score.py and rates.yaml. journal.py:1 is a comment about the `price.py add-rate` store.
- `id: L-6\b` on worklist.yaml: 0 hits (the field is quoted JSON). `\bL-6\b -i`: found it.
- `collect|score\.py|band` in ci-jobs.json: 0 hits. Control `price|collect -i` on the same file: 1 hit.
- Globs: `**/{score,band,collect}*.py` found none; the control glob found 3 files.
Not done: branch w/t-2126 not read (instructed). I did not read test_seeded.py whole, so a direct `drop_money` row may exist under another name. Part 3 / C3-1 and C0-5 were not read. I did not check whether C0-5 (a measuring run) needs `collect`; I only checked the role exams.

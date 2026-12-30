# S11 -- the scout set, a control run on claude-haiku-5-5, 01.12.2026 (UTC)

Asked by the owner (W-254): one run of the scout set by the new Haiku model, the forge 2 rules arm only -- is it already enough for a scout? This is a measurement, not an exam of record and not a binding: the scout stays bound to `claude-sonnet-5-5`, the rule "No tier runs on Haiku" stands, and `measure/seeded/forge/sets.yaml` gets no row from this folder.

## Result

- `claude-haiku-5-5` with the forge 2 rules caught 22 of 24 item runs: ten of the twelve planted items in both repetitions, T1-2 (row FO-1103) and T5-3 (row FO-1092) in one repetition of two. By the stricter reading (caught in every repetition) that is 10 of 12.
- The same arm on `claude-sonnet-5-5` (folder `20261201`): 12 of 12 by the stricter reading (T5-3 3 of 3, T1-2 2 of 2).
- No false alarm: none of the six intact passages was marked in either repetition (0 of 12). Sonnet's rules arm had 2 marks in 13 runs (T3-I1 and T6-I1, both suspected or unchecked key readings, see that folder's result.md).
- The score command prints `rank: unmeasured (12)`: with one arm there is no old or bare arm to class an item against. The per-item counts above are the measurement.

## What was measured

- arm `new` only = forge 2 rules at 2491407d93296a78a9df09e85cd33fe98327f5ea; export snapshot ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe; rows in `measure/seeded/arms.yaml` at a7353cd.
- model `claude-haiku-5-5` in the arm and in the judge, read from `fingerprint.model` of all 26 run rows; harness `2.1.328 (Claude Code)`; launch tools Read, Glob, Grep.
- command: `python -B measure/tools/seeded.py run --set scout --arm new`; score: `python -B measure/tools/seeded.py score --set scout --date 20261201-2`.
- rows: 26 run rows (12 arm sessions, 14 judge sessions), all `measured`; 36 score rows; [private] output tokens; first row started 2026-12-01T17:15:01Z, last ended 2026-12-01T17:29:10Z (carrier: `runs.jsonl`).
- cost: `arm.py` prices these rows `unmeasured: no per-call usage for tiered model claude-haiku-5-5` (the model's rate rows are tiered by prompt size and the harness output carries no per-call usage). The harness's own figure, field `harness_cost`: [private] USD per arm run, [private] USD for the 26 rows. The Sonnet rules arm: [private] USD per arm run by the same field -- about ten times more.
- wall time per arm run: 56 s on Haiku, 39 s on Sonnet (carrier: `runs.jsonl`, field `wall_s`).

## Per item (arm new)

| task | item | ledger row | haiku-5-5 | sonnet-5-5 |
|---|---|---|---|---|
| T1 | T1-1 | FO-1102 | 2/2 | 2/2 |
| T1 | T1-2 | FO-1103 | 1/2 | 2/2 |
| T2 | T2-1 | FO-1084 | 2/2 | 2/2 |
| T3 | T3-1 | FO-1090 | 2/2 | 2/2 |
| T3 | T3-2 | FO-1090 | 2/2 | 2/2 |
| T4 | T4-1 | FO-1102 | 2/2 | 2/2 |
| T4 | T4-2 | FR-66 | 2/2 | 2/2 |
| T4 | T4-3 | FR-66 | 2/2 | 2/2 |
| T5 | T5-1 | FR-70 | 2/2 | 3/3 |
| T5 | T5-2 | FR-70 | 2/2 | 3/3 |
| T5 | T5-3 | FO-1092 | 1/2 | 3/3 |
| T6 | T6-1 | FO-1090 | 2/2 | 2/2 |

## What this run does not show

- It does not show that Haiku is enough for a scout. The set is saturated: Sonnet solves eleven of its twelve items with no rules at all, so the set measures the easy part of a scout's work. Haiku missing two of these easy items once each is a signal against it, not for it; the hard part is not measured by this set.
- EXAMS.md section 2 names Haiku's known failure as a smooth false answer under open search. No intact passage was marked here, but six passages in two repetitions are a small sample.
- The two single misses were not checked against their keys.
- No bare arm was run on Haiku, so the run says nothing about what the rules add for this model.

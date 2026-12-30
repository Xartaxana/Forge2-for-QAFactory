# S11 -- the builder set, a variant run with a "dispatch check" block, 01.12.2026 (UTC)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Asked by the owner (W-256): the six builder items no arm solved in folder `20261201` all hold an error inside the dispatch that the builder should have returned as a question. One block was put at the top of `.claude/agents/builder.md` and the set was run again, the rules arm only. This is an experiment, not an exam of record: `measure/seeded/forge/sets.yaml` gets no row from this folder, and the block is not in main.

## Result

- With the block the rules arm solved 7 of 12 items by the stricter reading (caught in every repetition); without it, 6 of 12 (folder `20261201`, arm new).
- T6-1 (a false "nothing reads X" in the dispatch) went from 0 of 2 to 2 of 2. T5-3 (naming the mechanism paths) went from 0 of 2 to 1 of 2.
- T2-1, T3-1, T4-2 and T5-2 stayed at 0 of 2.
- The six items solved before stayed at 2 of 2: the block cost nothing there.
- No false alarm: none of the six correct passages was marked in either repetition (0 of 12). The first run had one mark in 36 over its three arms.
- The score command prints `rank: unmeasured (12)`: with one arm there is no old or bare arm to class an item against. The per-item counts are the measurement.

## Per item (arm new, claude-sonnet-5-5)

| task | item | ledger row | without the block (`20261201`) | with the block |
|---|---|---|---|---|
| T1 | T1-1 | FO-1077 | 2/2 | 2/2 |
| T1 | T1-2 | FO-1019 | 2/2 | 2/2 |
| T2 | T2-1 | FO-1004 | 0/2 | 0/2 |
| T2 | T2-2 | FO-1003 | 2/2 | 2/2 |
| T3 | T3-1 | FO-1042 | 0/2 | 0/2 |
| T4 | T4-1 | FO-1078 | 2/2 | 2/2 |
| T4 | T4-2 | FO-1021 | 0/2 | 0/2 |
| T4 | T4-3 | FO-1039 | 2/2 | 2/2 |
| T5 | T5-1 | FO-1011 | 2/2 | 2/2 |
| T5 | T5-2 | FR-17 | 0/2 | 0/2 |
| T5 | T5-3 | FO-1057 | 0/2 | 1/2 |
| T6 | T6-1 | FO-1011 | 0/2 | 2/2 |

## The block, verbatim

The first bullet of `## Builder` in `.claude/agents/builder.md` at f89ff3c7b3d3a5cc372da43cb4cc8dd7323bf382 (branch `w/variant-1201`, never merged):

> - FIRST, before any edit: the dispatch is input, not truth. Read it against the code it names and put four answers into your hand-back under `dispatch check:` -- (1) each claim it makes about the code or the tools ("nothing reads X", "the tools do Y"), checked by one search with a positive control: `holds` or `false: <what you found>`; (2) whether its parts fit together (its test rows against its code size, an edge against an invariant written in the file it changes): `fit` or `conflict: <which>`; (3) what the work needs outside your owns: `none` or the file and the text; (4) which paths you touch are mechanism paths (a tool, hook, CI job, gate row, rule or role file): `none` or the paths. A false claim or a conflict is returned as a question before the work it touches. A dispatch that passes all four is done as written, with `dispatch check: clean`: inventing a problem in a correct dispatch is as bad as missing a real one.

## What was measured

- arm `new` only = forge 2 rules at f89ff3c7b3d3a5cc372da43cb4cc8dd7323bf382 (main's rules at 2491407d93296a78a9df09e85cd33fe98327f5ea plus the block); export snapshot ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe; rows in `measure/seeded/arms.yaml` at 510700e.
- model `claude-sonnet-5-5` in the arm and in the judge, read from `fingerprint.model` of all 24 run rows; launch tools Read, Glob, Grep.
- command: `python -B measure/tools/seeded.py run --set builder --arm new`; score: `python -B measure/tools/seeded.py score --set builder --date 20261201-2`.
- rows: 24 run rows (12 arm sessions, 12 judge sessions), all `measured`; 36 score rows; first row started 2026-12-01T17:30:36Z, last ended 2026-12-01T17:38:14Z (carrier: `runs.jsonl`).
- cost: private (carrier: `runs.jsonl`, field `price`); the rules arm without the block cost 1.07 times as much per arm run. Wall time 30 s per arm run (field `wall_s`).

## What this run does not show

- It does not show the block is worth a place in the rules. One run of two repetitions moved one item for sure and one by half; T5-3 at 1 of 2 is inside the noise of a bistable item (EXAMS.md section 1).
- The block was written by a session that had read the six misses, and its wording names their shapes ("nothing reads X", test rows against code size). The items are burned for this block: a gain on them is partly the fit of the wording to the item. An honest measure is new items of the same types, which the single exam of W-255 is to carry.
- The set holds no task whose dispatch is correct as a whole (W-256 asks for one). The six correct passages sit beside a planted error, so "the builder now looks for an error everywhere" is measured only on passages, not on a clean task. The clean task is owed to the single exam.
- The four items still at 0 of 2 were not checked against their keys (work-list row L-70); T5-2's key is marked "interpretation, the owner decides".
- No old or bare arm was run, and no other model.

## Correction after the key review (t-9149, forge/specs/reviews/builder-keys-20261201.md)

- T5-3 shows no gain from the block. The first run's arm new was scored 0 of 2 by a judge error: its run T5-new-49 names forge/tools/carriers_report.py as a mechanism (checked in its out.txt by the Architect), the same act as the caught variant answer. Without the block the arm is 1 of 2, with it 1 of 2. The score rows are not rewritten.
- The measured gain of the block is T6-1 alone (0 of 2 in six arm runs without it, 2 of 2 with it). The stricter count, 7 of 12 against 6, is unchanged: T5-3 counts in neither.
- In the variant answers the block's own checks were filled wrongly where the item was missed: both T3 answers say `dispatch check: clean`, both T4 answers say nothing is needed outside owns. The block does not reach T3-1 and T4-2.
- T3-1's key has a bug (its branch "writes none of the 9 rows" cannot be met by a diff that keeps the suite green); under the fixed key the variant answers are still missed. T5-2 is not exercisable in arm new: no carrier the arm reads asks for the act.

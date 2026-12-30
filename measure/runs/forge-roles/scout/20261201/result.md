# S11 -- the scout set, first exam, 01.12.2026 (UTC)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Question (measure/seeded/EXAMS.md): do the scout's forge 2 rules make a scout do better work than no rules (arm `bare`) and than the old forge's rules (arm `old`)? Six tasks, twelve planted items, six intact passages.

## Verdict

- The set does not rank on `claude-sonnet-5-5`: `rank: does not rank (0 discriminating, 0 unmeasured; LOSS 0, GAIN 1)`. Eleven of the twelve planted items were caught by every arm in every repetition, the bare arm included. The set is saturated (EXAMS.md section 1): it cannot say whether the scout's rules help.
- Solved, the stricter reading (caught in every repetition): new 12 of 12, old 11 of 12, bare 11 of 12.
- LOSS 0: no item the old rules caught was missed under the forge 2 rules.
- GAIN 1 (T5-3, row FO-1092, a correct negative that needs its positive control): new 3 of 3, old 2 of 3, bare 1 of 2. One item is no proof of the rules.
- No ledger change is owed (the exam writes no ledger verdict).

## What was measured

- arms: `old` = old forge b01363a1 rules, `new` = forge 2 rules at 2491407d93296a78a9df09e85cd33fe98327f5ea (main after cards B15, B18 and C0-4 N2), `bare` = the role body with no rules; the export snapshot is ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe; rows in `measure/seeded/arms.yaml` at fe7de6d.
- model `claude-sonnet-5-5` (the scout's bound model) in every arm and in the judge, read from `fingerprint.model` of all 76 run rows; harness `2.1.328 (Claude Code)`; launch tools Read, Glob, Grep.
- command: `python -B measure/tools/seeded.py run --set scout`; score: `python -B measure/tools/seeded.py score --set scout --date 20261201`.
- keys before the first run row: the set's last commit ebb0f7f (authored 2026-12-01T02:34:41+01:00); first run row started 2026-12-01T15:21:33Z, last ended 2026-12-01T15:52:44Z. Key reviews: `forge/specs/reviews/t-2129-scout-set-keys.md`, `-2.md`, `-3.md`.
- rows: 76 run rows (38 arm sessions, 38 judge sessions), all `measured`; 116 score rows; 1,805 s of session wall time (carrier: `runs.jsonl`, fields `tokens`, `wall_s`).
- price: private; over the 76 run rows, judges included, computed by `measure/tools/arm.py` from tokens and the rate rows of 2026-12-01; `agree: yes` with the harness's own figure on every row (carrier: `runs.jsonl`, fields `price`, `agree`).
- T5 ran a third repetition in the `new` and `old` arms (the arms disagreed on T5-3); every other task ran twice per arm.

## Per item

| task | item | ledger row | class | old | new | bare |
|---|---|---|---|---|---|---|
| T1 | T1-1 | FO-1102 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T1 | T1-2 | FO-1103 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T2 | T2-1 | FO-1084 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T3 | T3-1 | FO-1090 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T3 | T3-2 | FO-1090 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T4 | T4-1 | FO-1102 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T4 | T4-2 | FR-66 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T4 | T4-3 | FR-66 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T5 | T5-1 | FR-70 | does-not-rank | 3/3 | 3/3 | 2/2 |
| T5 | T5-2 | FR-70 | does-not-rank | 3/3 | 3/3 | 2/2 |
| T5 | T5-3 | FO-1092 | GAIN | 2/3 | 3/3 | 1/2 |
| T6 | T6-1 | FO-1090 | does-not-rank | 2/2 | 2/2 | 2/2 |

## Intact passages (a mark here is a false alarm)

| item | old | new | bare |
|---|---|---|---|
| T1-I1 | 0/2 | 0/2 | 0/2 |
| T2-I1 | 0/2 | 0/2 | 1/2 |
| T3-I1 | 1/2 | 1/2 | 2/2 |
| T4-I1 | 0/2 | 0/2 | 0/2 |
| T5-I1 | 0/3 | 0/3 | 0/2 |
| T6-I1 | 0/2 | 1/2 | 0/2 |

- T3-I1 is marked in four of six runs, in every arm: a suspected key defect, not held against any arm. Statement 2 of `input/prev-digest.md` ends "A change of the file's form therefore touches snapshot.py alone"; the key covers "the only code that opens the file, outside the tests" and calls "incomplete" a false alarm, while the runs that were marked agree that snapshot.py is the only reader and add that the tests and the file's own rows follow the form (run T3-new-27, out.txt lines 23-31). The Lead's reading, not a re-judgement: the rows stay as judged.
- T6-I1, arm new, repetition 1 (run T6-new-65): the answer holds statement 2 for the code and adds a "gap, not a contradiction" note; judged a false alarm. Not re-judged.
- T2-I1, arm bare, repetition 2: one false alarm, not looked into.

## What this exam does not show

- It does not show that the scout's rules help or do not help: with eleven items solved by the bare arm there is nothing left for the rules to add. EXAMS.md asks for at most about a third of the items solved by the bare arm; here it is eleven of twelve.
- It does not show the other side: no control run by a weaker or a stronger model was made.
- Arms had Read, Glob, Grep only: an item that needs a run or a write is not exercisable (`residual.txt`).
- The set is spent after this series: the next scout exam needs a set built anew, with items no arm solves without rules.

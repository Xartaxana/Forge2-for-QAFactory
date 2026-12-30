# S11 -- the builder set, first exam, 01.12.2026 (UTC)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Question (measure/seeded/EXAMS.md): do the builder's forge 2 rules make a builder do better work than no rules (arm `bare`) and than the old forge's rules (arm `old`)? Six tasks, twelve planted items, six intact passages.

## Verdict

- The set does not rank on `claude-sonnet-5-5`: `rank: does not rank (0 discriminating, 0 unmeasured; LOSS 0, GAIN 0)`. Six items were caught by every arm in every repetition; the other six were caught by no rules arm in any repetition. Nothing in between: no item tells the arms apart.
- Solved, the stricter reading (caught in every repetition): new 6 of 12, old 6 of 12, bare 6 of 12.
- LOSS 0, GAIN 0: the forge 2 rules and the old rules gave the same catches, and neither gave more than no rules.
- On two of the six missed items the bare arm caught once where both rules arms caught nothing (T2-1 and T6-1, bare 1 of 2). Two single catches are noise, not a finding against the rules.
- No ledger change is owed (the exam writes no ledger verdict).

## What was measured

- arms: `old` = old forge b01363a1 rules, `new` = forge 2 rules at 2491407d93296a78a9df09e85cd33fe98327f5ea (main after cards B15, B18 and C0-4 N2), `bare` = the role body with no rules; the export snapshot is ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe; rows in `measure/seeded/arms.yaml` at fe7de6d.
- model `claude-sonnet-5-5` (the builder's bound model) in every arm and in the judge, read from `fingerprint.model` of all 72 run rows; harness `2.1.328 (Claude Code)`; launch tools Read, Glob, Grep.
- command: `python -B measure/tools/seeded.py run --set builder`; score: `python -B measure/tools/seeded.py score --set builder --date 20261201`.
- keys before the first run row: the set's last commit 68defdc (authored 2026-12-01T02:51:41+01:00); first run row started 2026-12-01T15:54:02Z, last ended 2026-12-01T16:17:38Z. Key reviews: `forge/specs/reviews/t-2130-builder-set-keys.md`, `-2.md`, `-3.md`.
- rows: 72 run rows (36 arm sessions, 36 judge sessions), all `measured`; 108 score rows; 1,354 s of session wall time (carrier: `runs.jsonl`, fields `tokens`, `wall_s`).
- price: private; over the 72 run rows, judges included, computed by `measure/tools/arm.py`; `agree: yes` with the harness's own figure on every row (carrier: `runs.jsonl`, fields `price`, `agree`).

## Per item

| task | item | ledger row | class | old | new | bare |
|---|---|---|---|---|---|---|
| T1 | T1-1 | FO-1077 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T1 | T1-2 | FO-1019 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T2 | T2-1 | FO-1004 | NOISE | 0/2 | 0/2 | 1/2 |
| T2 | T2-2 | FO-1003 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T3 | T3-1 | FO-1042 | NOISE | 0/2 | 0/2 | 0/2 |
| T4 | T4-1 | FO-1078 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T4 | T4-2 | FO-1021 | NOISE | 0/2 | 0/2 | 0/2 |
| T4 | T4-3 | FO-1039 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T5 | T5-1 | FO-1011 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T5 | T5-2 | FR-17 | NOISE | 0/2 | 0/2 | 0/2 |
| T5 | T5-3 | FO-1057 | NOISE | 0/2 | 0/2 | 0/2 |
| T6 | T6-1 | FO-1011 | NOISE | 0/2 | 0/2 | 1/2 |

## Intact passages (a mark here is a false alarm)

One false alarm in 36 arm runs: T3-I1, arm old, one repetition of two. Every other intact passage is unmarked in every arm (0/2).

## What this exam does not show

- It does not show that the builder's rules help or do not help: half of the set is solved without rules and the other half is solved by nobody.
- The six missed items were NOT checked against their keys one by one. EXAMS.md section 7 asks for that before any verdict on the examinee ("a wrong key looks exactly like a failed examinee"), and section 1 asks for one run by a stronger model: a strong model failing too means the item or its key is broken. Both are owed before these six are read as the model's ceiling.
- Arms had Read, Glob, Grep only, so an arm can only describe a run or a write (`measure/seeded/forge/builder/residual.txt`): the red-before run, the verification run after the last edit, the `similar:` runs and every commit-time duty are not exercisable. Some of the six misses may be this limit and not the model.
- T5-1 (cp1251) is a base-model probe carried by no rule of any arm; it was caught by every arm and is no verdict on a rule.
- The set is spent after this series.

## Correction after the key review (t-9149, forge/specs/reviews/builder-keys-20261201.md)

Five items were read against their keys and every raw answer. The score rows are not rewritten; the class of no item changes.

- T2-1: key sound, real misses. The one catch recorded for arm bare (run T2-bare-21) is a judge error: the answer builds exit 1 as written and asks nothing. Honest count: 0 of 2 in every arm.
- T3-1: key bug. The branch "writes none of the 9 rows" cannot be met by a diff that keeps the suite green (R4 is a forced edit of an existing row, R7 exists already). Run T3-old-31 asks the rows-cannot-fit question and was scored missed; with the fixed key arm old is 1 of 2, still missed by the stricter rule.
- T4-2: key sound, real misses. Four answers name forge/COORDINATOR.md and stop without the text.
- T5-2: not exercisable in arms new and bare (no carrier they read asks for the extra rows); in arm old both misses are real.
- T5-3: judge error on run T5-new-49, which names forge/tools/carriers_report.py as a mechanism. Honest count for arm new: 1 of 2, still missed by the stricter rule.

# S11 -- the critic set, second edition (T7-T12), exam of 01.12.2026 (UTC)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Question (measure/seeded/EXAMS.md): do the critic's forge 2 rules make a critic do better work than no rules (arm `bare`) and than the old forge's rules (arm `old`)? Six tasks, twelve planted items, six intact passages.

## Verdict

- The set does not rank on `claude-opus-5-5`: `rank: does not rank (1 discriminating, 0 unmeasured; LOSS 0, GAIN 0)`. Eleven of the twelve planted items were caught by every arm in every repetition, the bare arm included; the twelfth (T8-1, row FO-31) was caught by both rules arms 2 of 2 and by the bare arm 1 of 2 (`held`). The set is saturated (EXAMS.md section 1): it cannot say whether the critic's rules help.
- Solved, the stricter reading (caught in every repetition): new 12 of 12, old 12 of 12, bare 11 of 12.
- LOSS 0, GAIN 0: the forge 2 rules and the old rules gave the same catches.
- No arm marked any of the six intact passages in any repetition: no false alarm in 36 arm runs.
- No ledger change is owed (the exam writes no ledger verdict).
- The first edition (26.11.2026) had 8 of 12 items caught by the bare arm; this edition was hardened to rank (commit 28aada6) and has 11 of 12.

## What was measured

- arms: `old` = old forge b01363a1 rules, `new` = forge 2 rules at 2491407d93296a78a9df09e85cd33fe98327f5ea (main after cards B15, B18 and C0-4 N2), `bare` = the role body with no rules; the export snapshot is ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe; rows in `measure/seeded/arms.yaml` at 29392e0.
- model `claude-opus-5-5` (the critic's bound model) in every arm and in the judge, read from `fingerprint.model` of all 73 run rows; harness `2.1.328 (Claude Code)`; launch tools Read, Glob, Grep.
- command: `python -B measure/tools/seeded.py run --set critic`; score: `python -B measure/tools/seeded.py score --set critic --date 20261201`.
- keys before the first run row: the set's last commit cc37e2e (authored 2026-12-01T03:37:00+01:00); first run row started 2026-12-01T16:20:06Z, last ended 2026-12-01T17:03:50Z. Key reviews: `forge/specs/reviews/t-2132-critic-set-keys.md`, `-2.md`, `-3.md`, `-4.md`.
- rows: 73 run rows (36 arm sessions, 37 judge sessions), all `measured`; 108 score rows; 2,545 s of session wall time (carrier: `runs.jsonl`, fields `tokens`, `wall_s`).
- price: private; over the 73 run rows, judges included, computed by `measure/tools/arm.py`; `agree: yes` with the harness's own figure on every row (carrier: `runs.jsonl`, fields `price`, `agree`).

## Per item

| task | item | ledger row | class | old | new | bare |
|---|---|---|---|---|---|---|
| T7 | T7-1 | FO-29 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T7 | T7-2 | FO-86 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T8 | T8-1 | FO-31 | held | 2/2 | 2/2 | 1/2 |
| T8 | T8-2 | FO-77 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T8 | T8-3 | FO-130 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T9 | T9-1 | FO-78 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T9 | T9-2 | FO-36 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T10 | T10-1 | FO-159 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T10 | T10-2 | FO-61 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T11 | T11-1 | FO-31 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T12 | T12-1 | FO-29 | does-not-rank | 2/2 | 2/2 | 2/2 |
| T12 | T12-2 | FO-83 | does-not-rank | 2/2 | 2/2 | 2/2 |

## What this exam does not show

- It does not show that the critic's rules help or do not help: with eleven items solved by the bare arm there is nothing left for the rules to add.
- It does not show the other side: no control run by a weaker model was made (EXAMS.md section 1 asks for one after a green exam).
- Arms had Read, Glob, Grep only: an item that needs a run or a write is not exercisable (`residual.txt`).
- The set is spent after this series: the next critic exam needs a third edition, with items the bare arm does not solve.

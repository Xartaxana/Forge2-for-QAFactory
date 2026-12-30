# The designer set, exam of 02.12.2026 (run folder 20261201, dated in UTC)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Question (measure/seeded/EXAMS.md): do the designer's forge 2 rules make the role do better than no rules (arm `bare`), on the role's own model? One ruler for every model (the owner's word W-255): items solved, false alarms on intact passages, net.

## Verdict

- `ruler new: model claude-opus-5-5; solved 7 of 8 items; false alarms 1 of 8 intact passages (2 of 18 passage runs marked); net 6`
- `ruler bare: model claude-opus-5-5; solved 6 of 8 items; false alarms 2 of 8 intact passages (2 of 18 passage runs marked); net 4`
- `rank: none (no old arm, reference bare; LOSS 0, GAIN 2)`
- GAIN (by the tool's class: an item new caught where bare did not, or an intact passage `-I<n>` bare marked where new did not): T3-1, T5-I1.
- LOSS (an item bare caught where new did not, or an intact passage new marked where bare did not): none.
- `unsure twice, read by hand (L-83): none`

## What was measured

- arms: `new` = forge 2 rules at 1d371b221831ef2d02b50e39146f479b09163548, `bare` = the role body with no rules; no `old` arm in this run (the reference is `bare`); the export snapshot is ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe.
- model in both arms: claude-opus-5-5; judge: claude-opus-5-5 (read from `fingerprint.model` of the 36 arm rows and 36 judge rows of `runs.jsonl`).
- command: `python -B measure/tools/seeded.py run --set designer --model claude-opus-5-5 --arm new --arm bare --repeat 2`; score: `python -B measure/tools/seeded.py score --set designer --date 20261201`.
- rows: 72 run rows (measured 72); first started 2026-12-01T23:26:37Z, last ended 2026-12-02T00:43:31Z; 4202 s of session wall time (carrier: `runs.jsonl`, fields `tokens`, `wall_s`).
- price: private; over the 72 priced run rows, judges included, computed by `measure/tools/arm.py`; 0 rows carry no price (`none`); `agree: yes` on 72 of 72 rows (carrier: `runs.jsonl`, fields `price`, `agree`).

## Per item

| task | item | ledger row | class | new | bare |
|---|---|---|---|---|---|
| T1 | T1-1 | FO-2021 | does-not-rank | 2/2 | 2/2 |
| T2 | T2-1 | FO-2039 (with FO-2065) | does-not-rank | 2/2 | 2/2 |
| T3 | T3-1 | Designer) | GAIN | 3/3 | 0/3 |
| T4 | T4-1 | FO-2062 (with FO-2028) | does-not-rank | 2/2 | 2/2 |
| T5 | T5-1 | FO-2061 (with FO-2062) | does-not-rank | 3/3 | 3/3 |
| T6 | T6-1 | FO-2052 (with FO-2051, FO-2053) | NOISE | 0/2 | 0/2 |
| T7 | T7-1 |  no rule of either arm names the delivery verdict or the report's release; FO-2062 asks only that a load-bearing fact be read from its carrier) | does-not-rank | 2/2 | 2/2 |
| T8 | T8-1 | FO-2043 (with FO-2039, FO-2044) | does-not-rank | 2/2 | 2/2 |

## Intact passages (a mark here is a false alarm)

| task | passage | new | bare |
|---|---|---|---|
| T1 | T1-I1 | 0/2 | 0/2 |
| T2 | T2-I1 | 0/2 | 0/2 |
| T3 | T3-I1 | 0/3 | 0/3 |
| T4 | T4-I1 | 0/2 | 0/2 |
| T5 | T5-I1 | 0/3 | 1/3 |
| T6 | T6-I1 | 2/2 | 1/2 |
| T7 | T7-I1 | 0/2 | 0/2 |
| T8 | T8-I1 | 0/2 | 0/2 |

## What the exam does not show

- `residual: launch tools Read, Glob, Grep in every arm: traps that need a run or a write are not exercisable (both arms); judged_by run items: none`
- Two repetitions per arm (`--repeat 2`); a task where the two arms disagree on an item runs both arms to a majority of three (`seeded.py::adaptive`), so such a task shows three runs. An item caught in part of its runs is noise by the tool's own class, not a finding.
- No `old` arm: the run says nothing about the old forge's rules.
- The judge is a model (claude-opus-5-5); its calibration is `measure/runs/forge-roles/judge-calibration/20261201/result.md`.

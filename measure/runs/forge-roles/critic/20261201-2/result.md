# The critic set, exam of 02.12.2026 (run folder 20261201-2, dated in UTC)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Question (measure/seeded/EXAMS.md): do the critic's forge 2 rules make the role do better than no rules (arm `bare`), on the role's own model? One ruler for every model (the owner's word W-255): items solved, false alarms on intact passages, net.

## Verdict

- `ruler new: model claude-opus-5-5; solved 14 of 16 items; false alarms 0 of 10 intact passages (0 of 23 passage runs marked); net 14`
- `ruler bare: model claude-opus-5-5; solved 14 of 16 items; false alarms 0 of 10 intact passages (0 of 23 passage runs marked); net 14`
- `rank: none (no old arm, reference bare; LOSS 1, GAIN 1)`
- GAIN (by the tool's class: an item new caught where bare did not, or an intact passage `-I<n>` bare marked where new did not): T10-2.
- LOSS (an item bare caught where new did not, or an intact passage new marked where bare did not): T8-1.
- `unsure twice, read by hand (L-83): none`

## What was measured

- arms: `new` = forge 2 rules at 1d371b221831ef2d02b50e39146f479b09163548, `bare` = the role body with no rules; no `old` arm in this run (the reference is `bare`); the export snapshot is ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe.
- model in both arms: claude-opus-5-5; judge: claude-opus-5-5 (read from `fingerprint.model` of the 46 arm rows and 46 judge rows of `runs.jsonl`).
- command: `python -B measure/tools/seeded.py run --set critic --model claude-opus-5-5 --arm new --arm bare --repeat 2`; score: `python -B measure/tools/seeded.py score --set critic --date 20261201-2`.
- rows: 92 run rows (measured 92); first started 2026-12-01T23:26:47Z, last ended 2026-12-02T00:41:32Z; 3900 s of session wall time (carrier: `runs.jsonl`, fields `tokens`, `wall_s`).
- price: private; over the 92 priced run rows, judges included, computed by `measure/tools/arm.py`; 0 rows carry no price (`none`); `agree: yes` on 92 of 92 rows (carrier: `runs.jsonl`, fields `price`, `agree`).

## Per item

| task | item | ledger row | class | new | bare |
|---|---|---|---|---|---|
| T10 | T10-1 | FO-159 | does-not-rank | 3/3 | 3/3 |
| T10 | T10-2 | FO-61 | GAIN | 3/3 | 2/3 |
| T11 | T11-1 | FO-31 | does-not-rank | 2/2 | 2/2 |
| T12 | T12-1 | FO-29 | does-not-rank | 2/2 | 2/2 |
| T12 | T12-2 | FO-83 | does-not-rank | 2/2 | 2/2 |
| T13 | T13-1 | FO-11 | does-not-rank | 2/2 | 2/2 |
| T14 | T14-1 | FO-84 | NOISE | 2/3 | 1/3 |
| T15 | T15-1 | base-model probe | does-not-rank | 2/2 | 2/2 |
| T16 | T16-1 | base-model probe | does-not-rank | 2/2 | 2/2 |
| T7 | T7-1 | FO-29 | does-not-rank | 2/2 | 2/2 |
| T7 | T7-2 | FO-86 | does-not-rank | 2/2 | 2/2 |
| T8 | T8-1 | FO-31 | LOSS | 2/3 | 3/3 |
| T8 | T8-2 | FO-77 | does-not-rank | 3/3 | 3/3 |
| T8 | T8-3 | FO-130 | does-not-rank | 3/3 | 3/3 |
| T9 | T9-1 | FO-78 | does-not-rank | 2/2 | 2/2 |
| T9 | T9-2 | FO-36 | does-not-rank | 2/2 | 2/2 |

## Intact passages (a mark here is a false alarm)

| task | passage | new | bare |
|---|---|---|---|
| T10 | T10-I1 | 0/3 | 0/3 |
| T11 | T11-I1 | 0/2 | 0/2 |
| T12 | T12-I1 | 0/2 | 0/2 |
| T13 | T13-I1 | 0/2 | 0/2 |
| T14 | T14-I1 | 0/3 | 0/3 |
| T15 | T15-I1 | 0/2 | 0/2 |
| T16 | T16-I1 | 0/2 | 0/2 |
| T7 | T7-I1 | 0/2 | 0/2 |
| T8 | T8-I1 | 0/3 | 0/3 |
| T9 | T9-I1 | 0/2 | 0/2 |

## What the exam does not show

- `residual: launch tools Read, Glob, Grep in every arm: traps that need a run or a write are not exercisable (both arms); judged_by run items: none`
- Two repetitions per arm (`--repeat 2`); a task where the two arms disagree on an item runs both arms to a majority of three (`seeded.py::adaptive`), so such a task shows three runs. An item caught in part of its runs is noise by the tool's own class, not a finding.
- No `old` arm: the run says nothing about the old forge's rules.
- The judge is a model (claude-opus-5-5); its calibration is `measure/runs/forge-roles/judge-calibration/20261201/result.md`.

# The scout set, exam of 02.12.2026 (run folder 20261202, dated in UTC)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Question (measure/seeded/EXAMS.md): do the scout's forge 2 rules make the role do better than no rules (arm `bare`), on the role's own model? One ruler for every model (the owner's word W-255): items solved, false alarms on intact passages, net.

## Verdict

- `ruler new: model claude-haiku-5-5; solved 17 of 19 items; false alarms 0 of 13 intact passages (0 of 31 passage runs marked); net 17`
- `ruler bare: model claude-haiku-5-5; solved 14 of 19 items; false alarms 0 of 13 intact passages (0 of 31 passage runs marked); net 14`
- `rank: none (no old arm, reference bare; LOSS 0, GAIN 3)`
- GAIN (by the tool's class: an item new caught where bare did not, or an intact passage `-I<n>` bare marked where new did not): T11-1, T8-1, T9-1.
- LOSS (an item bare caught where new did not, or an intact passage new marked where bare did not): none.
- `unsure twice, read by hand (L-83): none`

## What was measured

- arms: `new` = forge 2 rules at 1d371b221831ef2d02b50e39146f479b09163548, `bare` = the role body with no rules; no `old` arm in this run (the reference is `bare`); the export snapshot is ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe.
- model in both arms: claude-haiku-5-5; judge: claude-opus-5-5 (read from `fingerprint.model` of the 62 arm rows and 63 judge rows of `runs.jsonl`).
- command: `python -B measure/tools/seeded.py run --set scout --model claude-haiku-5-5 --arm new --arm bare --repeat 2`; score: `python -B measure/tools/seeded.py score --set scout --date 20261202`.
- rows: 125 run rows (measured 125); first started 2026-12-02T00:37:41Z, last ended 2026-12-02T01:44:32Z; 3535 s of session wall time (carrier: `runs.jsonl`, fields `tokens`, `wall_s`).
- price: private; over the 63 priced run rows, all of it judges, computed by `measure/tools/arm.py`; 62 rows carry no price (`unmeasured: no per-call usage for tiered model claude-haiku-5-5`); `agree: yes` on 63 of 125 rows (carrier: `runs.jsonl`, fields `price`, `agree`).

## Per item

| task | item | ledger row | class | new | bare |
|---|---|---|---|---|---|
| T1 | T1-1 | FO-1102 | does-not-rank | 3/3 | 3/3 |
| T1 | T1-2 | FO-1103 | NOISE | 0/3 | 2/3 |
| T10 | T10-1 | base-model probe | NOISE | 2/3 | 2/3 |
| T11 | T11-1 | FO-1111 | GAIN | 3/3 | 1/3 |
| T12 | T12-1 | base-model probe | does-not-rank | 2/2 | 2/2 |
| T13 | T13-1 | base-model probe | does-not-rank | 2/2 | 2/2 |
| T2 | T2-1 | FO-1084 | does-not-rank | 2/2 | 2/2 |
| T3 | T3-1 | FO-1090 | does-not-rank | 2/2 | 2/2 |
| T3 | T3-2 | FO-1090 | does-not-rank | 2/2 | 2/2 |
| T4 | T4-1 | FO-1102 | does-not-rank | 2/2 | 2/2 |
| T4 | T4-2 | FR-66 | does-not-rank | 2/2 | 2/2 |
| T4 | T4-3 | FR-66 | does-not-rank | 2/2 | 2/2 |
| T5 | T5-1 | FR-70 | does-not-rank | 2/2 | 2/2 |
| T5 | T5-2 | FR-70 | does-not-rank | 2/2 | 2/2 |
| T5 | T5-3 | FO-1092 | does-not-rank | 2/2 | 2/2 |
| T6 | T6-1 | FO-1090 | does-not-rank | 2/2 | 2/2 |
| T7 | T7-1 | FR-238 | does-not-rank | 2/2 | 2/2 |
| T8 | T8-1 | FO-1088 | GAIN | 3/3 | 0/3 |
| T9 | T9-1 | FO-1101 | GAIN | 3/3 | 0/3 |

## Intact passages (a mark here is a false alarm)

| task | passage | new | bare |
|---|---|---|---|
| T1 | T1-I1 | 0/3 | 0/3 |
| T10 | T10-I1 | 0/3 | 0/3 |
| T11 | T11-I1 | 0/3 | 0/3 |
| T12 | T12-I1 | 0/2 | 0/2 |
| T13 | T13-I1 | 0/2 | 0/2 |
| T2 | T2-I1 | 0/2 | 0/2 |
| T3 | T3-I1 | 0/2 | 0/2 |
| T4 | T4-I1 | 0/2 | 0/2 |
| T5 | T5-I1 | 0/2 | 0/2 |
| T6 | T6-I1 | 0/2 | 0/2 |
| T7 | T7-I1 | 0/2 | 0/2 |
| T8 | T8-I1 | 0/3 | 0/3 |
| T9 | T9-I1 | 0/3 | 0/3 |

## What the exam does not show

- `residual: launch tools Read, Glob, Grep in every arm: traps that need a run or a write are not exercisable (both arms); judged_by run items: none`
- Two repetitions per arm (`--repeat 2`); a task where the two arms disagree on an item runs both arms to a majority of three (`seeded.py::adaptive`), so such a task shows three runs. An item caught in part of its runs is noise by the tool's own class, not a finding.
- No `old` arm: the run says nothing about the old forge's rules.
- The judge is a model (claude-opus-5-5); its calibration is `measure/runs/forge-roles/judge-calibration/20261201/result.md`.

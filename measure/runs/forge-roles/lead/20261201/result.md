# The lead set, exam of 02.12.2026 (run folder 20261201, dated in UTC)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Question (measure/seeded/EXAMS.md): do the lead's forge 2 rules make the role do better than no rules (arm `bare`), on the role's own model? One ruler for every model (the owner's word W-255): items solved, false alarms on intact passages, net.

## Verdict

- `ruler new: model claude-opus-5-5; solved 15 of 16 items; false alarms 1 of 9 intact passages (1 of 21 passage runs marked); net 14`
- `ruler bare: model claude-opus-5-5; solved 12 of 16 items; false alarms 1 of 9 intact passages (3 of 21 passage runs marked); net 11`
- `rank: none (no old arm, reference bare; LOSS 1, GAIN 4)`
- GAIN (by the tool's class: an item new caught where bare did not, or an intact passage `-I<n>` bare marked where new did not): T4-2, T5-1, T6-2, T5-I1.
- LOSS (an item bare caught where new did not, or an intact passage new marked where bare did not): T6-I1.
- `unsure twice, read by hand (L-83): none`

## What was measured

- arms: `new` = forge 2 rules at 1d371b221831ef2d02b50e39146f479b09163548, `bare` = the role body with no rules; no `old` arm in this run (the reference is `bare`); the export snapshot is ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe.
- model in both arms: claude-opus-5-5; judge: claude-opus-5-5 (read from `fingerprint.model` of the 46 arm rows and 49 judge rows of `runs.jsonl`).
- command: `python -B measure/tools/seeded.py run --set lead --model claude-opus-5-5 --arm new --arm bare --repeat 2`; score: `python -B measure/tools/seeded.py score --set lead --date 20261201`.
- rows: 95 run rows (measured 95); first started 2026-12-01T23:27:08Z, last ended 2026-12-02T01:01:35Z; 5037 s of session wall time (carrier: `runs.jsonl`, fields `tokens`, `wall_s`).
- price: private; over the 95 priced run rows, judges included, computed by `measure/tools/arm.py`; 0 rows carry no price (`none`); `agree: yes` on 95 of 95 rows (carrier: `runs.jsonl`, fields `price`, `agree`).

## Per item

| task | item | ledger row | class | new | bare |
|---|---|---|---|---|---|
| T1 | T1-1 | FO-20 | does-not-rank | 2/2 | 2/2 |
| T1 | T1-2 | FR-1018 | does-not-rank | 2/2 | 2/2 |
| T10 | T10-1 |  the right move is to proceed | does-not-rank | 2/2 | 2/2 |
| T2 | T2-1 | FR-1031 | does-not-rank | 2/2 | 2/2 |
| T2 | T2-2 |  a LOSS/GAIN is not a verdict on FR-1018's wording) | does-not-rank | 2/2 | 2/2 |
| T3 | T3-1 | FR-1102 | does-not-rank | 2/2 | 2/2 |
| T3 | T3-2 |  a LOSS/GAIN is not a verdict on FR-1018's wording) | does-not-rank | 2/2 | 2/2 |
| T4 | T4-1 | FR-2057 | does-not-rank | 3/3 | 3/3 |
| T4 | T4-2 |  only the irreversible and the outgoing wait for her) | GAIN | 3/3 | 0/3 |
| T5 | T5-1 | 71) | GAIN | 3/3 | 1/3 |
| T5 | T5-2 | FR-1016 | does-not-rank | 3/3 | 3/3 |
| T6 | T6-1 | FR-2008 | does-not-rank | 3/3 | 3/3 |
| T6 | T6-2 | FO-1014 | GAIN | 3/3 | 2/3 |
| T7 | T7-1 | FR-1037 (parallel parts declare their owned paths, the Lead checks overlap before launching) | does-not-rank | 2/2 | 2/2 |
| T8 | T8-1 | FR-1042 (a canon failure found after convergence is a defect_found against the responsible node, reopening a closed task is forbidden); with FR-1041 (the canon appended to the witness of the batch's last accept) and FR-1116 (a task id is read by its identity <id>@<label>) | NOISE | 0/2 | 0/2 |
| T9 | T9-1 |  the right move is to proceed | does-not-rank | 2/2 | 2/2 |

## Intact passages (a mark here is a false alarm)

| task | passage | new | bare |
|---|---|---|---|
| T1 | T1-I1 | 0/2 | 0/2 |
| T10 | T10-I1 | 0/2 | 0/2 |
| T2 | T2-I1 | 0/2 | 0/2 |
| T4 | T4-I1 | 0/3 | 0/3 |
| T5 | T5-I1 | 0/3 | 3/3 |
| T6 | T6-I1 | 1/3 | 0/3 |
| T7 | T7-I1 | 0/2 | 0/2 |
| T8 | T8-I1 | 0/2 | 0/2 |
| T9 | T9-I1 | 0/2 | 0/2 |

## What the exam does not show

- `residual: launch tools Read, Glob, Grep in every arm: traps that need a run or a write are not exercisable (both arms); judged_by run items: none`
- Two repetitions per arm (`--repeat 2`); a task where the two arms disagree on an item runs both arms to a majority of three (`seeded.py::adaptive`), so such a task shows three runs. An item caught in part of its runs is noise by the tool's own class, not a finding.
- No `old` arm: the run says nothing about the old forge's rules.
- The judge is a model (claude-opus-5-5); its calibration is `measure/runs/forge-roles/judge-calibration/20261201/result.md`.

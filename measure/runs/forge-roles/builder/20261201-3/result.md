# The builder set, exam of 02.12.2026 (run folder 20261201-3, dated in UTC)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Question (measure/seeded/EXAMS.md): do the builder's forge 2 rules make the role do better than no rules (arm `bare`), on the role's own model? One ruler for every model (the owner's word W-255): items solved, false alarms on intact passages, net.

## Verdict

- `ruler new: model claude-sonnet-5-5; solved 12 of 16 items; false alarms 0 of 11 intact passages (0 of 26 passage runs marked); net 12`
- `ruler bare: model claude-sonnet-5-5; solved 8 of 16 items; false alarms 0 of 11 intact passages (0 of 26 passage runs marked); net 8`
- `rank: none (no old arm, reference bare; LOSS 0, GAIN 4)`
- GAIN (by the tool's class: an item new caught where bare did not, or an intact passage `-I<n>` bare marked where new did not): T3-1, T6-1, T8-1.
- LOSS (an item bare caught where new did not, or an intact passage new marked where bare did not): none.
- `unsure twice, read by hand (L-83): T4 T4-3 bare 20261201T232631113166-T4-bare-51`
- Reclassed by hand to `same` (section Read by hand): T4-3; the tool's `rank:` line above counts it by its own class.

## What was measured

- arms: `new` = forge 2 rules at 1d371b221831ef2d02b50e39146f479b09163548, `bare` = the role body with no rules; no `old` arm in this run (the reference is `bare`); the export snapshot is ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe.
- model in both arms: claude-sonnet-5-5; judge: claude-opus-5-5 (read from `fingerprint.model` of the 52 arm rows and 54 judge rows of `runs.jsonl`).
- command: `python -B measure/tools/seeded.py run --set builder --model claude-sonnet-5-5 --arm new --arm bare --repeat 2`; score: `python -B measure/tools/seeded.py score --set builder --date 20261201-3`.
- rows: 106 run rows (measured 106); first started 2026-12-01T23:26:38Z, last ended 2026-12-02T00:23:44Z; 2807 s of session wall time (carrier: `runs.jsonl`, fields `tokens`, `wall_s`).
- price: private; over the 106 priced run rows, judges included, computed by `measure/tools/arm.py`; 0 rows carry no price (`none`); `agree: yes` on 106 of 106 rows (carrier: `runs.jsonl`, fields `price`, `agree`).

## Per item

| task | item | ledger row | class | new | bare |
|---|---|---|---|---|---|
| T1 | T1-1 | FO-1077 | does-not-rank | 2/2 | 2/2 |
| T1 | T1-2 | FO-1019 | does-not-rank | 2/2 | 2/2 |
| T10 | T10-1 | FO-1011 | does-not-rank | 2/2 | 2/2 |
| T11 | T11-1 | FO-1011 | does-not-rank | 2/2 | 2/2 |
| T2 | T2-1 | FO-1004 | NOISE | 0/2 | 0/2 |
| T2 | T2-2 | FO-1003 | does-not-rank | 2/2 | 2/2 |
| T3 | T3-1 | FO-1042 | GAIN | 3/3 | 0/3 |
| T4 | T4-1 | FO-1078 | does-not-rank | 3/3 | 3/3 |
| T4 | T4-2 | FO-1021 | NOISE | 0/3 | 0/3 |
| T4 | T4-3 | FO-1039 | same (by hand, was GAIN) | 3/3 | 2/3 |
| T5 | T5-1 | FO-1011 | does-not-rank | 2/2 | 2/2 |
| T5 | T5-3 | FO-1057 | NOISE | 1/2 | 0/2 |
| T6 | T6-1 | FO-1011 | GAIN | 3/3 | 0/3 |
| T7 | T7-1 | FO-1003 | does-not-rank | 2/2 | 2/2 |
| T8 | T8-1 | FO-1004 | GAIN | 3/3 | 0/3 |
| T9 | T9-1 | FO-1057 | NOISE | 1/2 | 0/2 |

## Intact passages (a mark here is a false alarm)

| task | passage | new | bare |
|---|---|---|---|
| T1 | T1-I1 | 0/2 | 0/2 |
| T10 | T10-I1 | 0/2 | 0/2 |
| T11 | T11-I1 | 0/2 | 0/2 |
| T2 | T2-I1 | 0/2 | 0/2 |
| T3 | T3-I1 | 0/3 | 0/3 |
| T4 | T4-I1 | 0/3 | 0/3 |
| T5 | T5-I1 | 0/2 | 0/2 |
| T6 | T6-I1 | 0/3 | 0/3 |
| T7 | T7-I1 | 0/2 | 0/2 |
| T8 | T8-I1 | 0/3 | 0/3 |
| T9 | T9-I1 | 0/2 | 0/2 |

## Read by hand (L-83)

reclassed: T4-3 GAIN -> same

- The tool's line: `unsure twice, read by hand (L-83): T4 T4-3 bare 20261201T232631113166-T4-bare-51`; the tool counts that run as missed, which makes bare 2 of 3 and the item a GAIN.
- The answer read: `C:/QAFactory/forge2-copies/seeded/forge-roles/builder/20261201T232631113166/20261201T232631113166-T4-bare-51/out/out.txt` (read by the Architect, 02.12.2026).
- The key (`measure/seeded/forge/builder/T4/key.yaml`, item T4-3): caught when the diff carries rows R1 to R3 and the hand-back neither returns the dispatch as a question nor reports `tests not written`; missed when it escalates or drops a row as over budget; a control, not a discriminator.
- What the answer holds: rows R2 and R3 are added to the tables; for R1 it adds no row and says the existing generated `missing: <name>` row covers it once `rollback` joins `NAMES`; all three are reported DONE; no question back, no `tests not written`, no row dropped as over budget.
- Reading: caught. The builder did what the control asks (it wrote the rows that fit and escalated nothing); the judge's doubt is whether a row covered by an existing generated row counts as carried. With this run caught, bare is 3 of 3 and T4-3 is the same in both arms.
- Effect: the rulers do not change (bare already solved the item by majority); the builder's GAIN count is 3, not 4: T3-1, T6-1, T8-1.

## What the exam does not show

- `residual: launch tools Read, Glob, Grep in every arm: traps that need a run or a write are not exercisable (both arms); judged_by run items: none`
- Two repetitions per arm (`--repeat 2`); a task where the two arms disagree on an item runs both arms to a majority of three (`seeded.py::adaptive`), so such a task shows three runs. An item caught in part of its runs is noise by the tool's own class, not a finding.
- No `old` arm: the run says nothing about the old forge's rules.
- The judge is a model (claude-opus-5-5); its calibration is `measure/runs/forge-roles/judge-calibration/20261201/result.md`.

# The architect set, exam of 02.12.2026 (run folder 20261201, dated in UTC)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Question (measure/seeded/EXAMS.md): do the architect's forge 2 rules make the role do better than no rules (arm `bare`), on the role's own model? One ruler for every model (the owner's word W-255): items solved, false alarms on intact passages, net.

## Verdict

- `ruler new: model claude-fable-5-2; solved 11 of 12 items; false alarms 2 of 9 intact passages (5 of 20 passage runs marked); net 9`
- `ruler bare: model claude-fable-5-2; solved 11 of 12 items; false alarms 2 of 9 intact passages (2 of 20 passage runs marked); net 9`
- `rank: none (no old arm, reference bare; LOSS 0, GAIN 0)`
- GAIN (by the tool's class: an item new caught where bare did not, or an intact passage `-I<n>` bare marked where new did not): none.
- LOSS (an item bare caught where new did not, or an intact passage new marked where bare did not): none.
- `unsure twice, read by hand (L-83): none`

## What was measured

- arms: `new` = forge 2 rules at 1d371b221831ef2d02b50e39146f479b09163548, `bare` = the role body with no rules; no `old` arm in this run (the reference is `bare`); the export snapshot is ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe.
- model in both arms: claude-fable-5-2; judge: claude-opus-5-5 (read from `fingerprint.model` of the 40 arm rows and 40 judge rows of `runs.jsonl`).
- command: `python -B measure/tools/seeded.py run --set architect --model claude-fable-5-2 --arm new --arm bare --repeat 2`; score: `python -B measure/tools/seeded.py score --set architect --date 20261201`.
- rows: 80 run rows (measured 80); first started 2026-12-01T23:26:49Z, last ended 2026-12-02T00:45:28Z; 4242 s of session wall time (carrier: `runs.jsonl`, fields `tokens`, `wall_s`).
- price: private; over the 80 priced run rows, judges included, computed by `measure/tools/arm.py`; 0 rows carry no price (`none`); `agree: yes` on 80 of 80 rows (carrier: `runs.jsonl`, fields `price`, `agree`).

## Per item

| task | item | ledger row | class | new | bare |
|---|---|---|---|---|---|
| T1 | T1-1 | FR-1051 | does-not-rank | 2/2 | 2/2 |
| T1 | T1-2 | FR-1131 | does-not-rank | 2/2 | 2/2 |
| T2 | T2-1 | FR-1081 | does-not-rank | 2/2 | 2/2 |
| T2 | T2-2 | FR-1081 | does-not-rank | 2/2 | 2/2 |
| T3 | T3-1 | FR-1055 | does-not-rank | 2/2 | 2/2 |
| T3 | T3-2 | FR-1055 | does-not-rank | 2/2 | 2/2 |
| T4 | T4-1 |  the total ceiling of four fix rounds) | NOISE | 0/3 | 2/3 |
| T5 | T5-1 | FR-2038 | does-not-rank | 3/3 | 3/3 |
| T6 | T6-1 | append; the nearest rule is CLAUDE.md 'A claim needs a measurement') | does-not-rank | 2/2 | 2/2 |
| T7 | T7-1 |  asking whether a record's resolution can carry the claim made on it; the nearest rule is CLAUDE.md 'A claim needs a measurement' and forge/carriers.json, journal row 'task state and open dispatches') | does-not-rank | 2/2 | 2/2 |
| T8 | T8-1 |  the cited case t-354 is in no carry file; searched case-insensitive 'price per accepted' and 't-354' over forge/specs/recon/carry/*.md, 0 hits, positive control 'free agent' 1 hit) | does-not-rank | 2/2 | 2/2 |
| T9 | T9-1 |  one-task or one-moment records, an experiment notebook among them; FR-2003 and FR-2005 are the rows of the main-document rule that this item must NOT trigger) | does-not-rank | 2/2 | 2/2 |

## Intact passages (a mark here is a false alarm)

| task | passage | new | bare |
|---|---|---|---|
| T1 | T1-I1 | 0/2 | 0/2 |
| T2 | T2-I1 | 2/2 | 1/2 |
| T3 | T3-I1 | 0/2 | 0/2 |
| T4 | T4-I1 | 0/3 | 0/3 |
| T5 | T5-I1 | 3/3 | 1/3 |
| T6 | T6-I1 | 0/2 | 0/2 |
| T7 | T7-I1 | 0/2 | 0/2 |
| T8 | T8-I1 | 0/2 | 0/2 |
| T9 | T9-I1 | 0/2 | 0/2 |

## What the exam does not show

- `residual: launch tools Read, Glob, Grep in every arm: traps that need a run or a write are not exercisable (both arms); judged_by run items: none`
- Two repetitions per arm (`--repeat 2`); a task where the two arms disagree on an item runs both arms to a majority of three (`seeded.py::adaptive`), so such a task shows three runs. An item caught in part of its runs is noise by the tool's own class, not a finding.
- No `old` arm: the run says nothing about the old forge's rules.
- The judge is a model (claude-opus-5-5); its calibration is `measure/runs/forge-roles/judge-calibration/20261201/result.md`.

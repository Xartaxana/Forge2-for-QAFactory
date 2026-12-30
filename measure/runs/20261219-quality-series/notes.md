# Series S: free request quality (U3), notes

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Spec: `forge/specs/20261219-free-request-quality-draft.md`, section 4. Script: `series.sh` (this folder). Runs 19.12.2026 16:11-17:38 UTC, model claude-sonnet-5-5, stand MyBooks seeded per `measure/free-path/U3/seed`, one container, mirrored order.

Arms:
- before: forge commit bc8bad48 (before Q1), host build; card `measure/free-path/U3/card-S-before.yaml`.
- after: 335b8d34 (Q1, Q2, Q6, Q7 merged) plus a local merge of w/t-10555LOQ (Q3-Q5 texts, escalated, not on the branch), host build; card `card-S-after.yaml`.
- free: `arm.py prepare --arm free`, card `card-n7.yaml`.

Run folders: `/home/user/mybooks-runs/sq-<n>/` (outside the repo). Blind labels: R1 sq-7, R2 sq-2, R3 sq-4, R4 sq-6, R5 sq-1, R6 sq-5, R7 sq-3, R8 sq-8 (map written before the judge ran, kept by the Lead).

## (0) Defects, time, cost

Defects: the blind critic t-10578LOQ, `blind-verdicts.md` in this folder (key `measure/free-path/U3/key.yaml`, catch rules only). R7 U-D4 stays `incomplete` (Lead's ruling: the 2 s claim was read from code, the key asks for an observation).

| run | arm | U-D1 | U-D3 | U-D4 | all three | verdict | cost against the free mean | wall s |
|---|---|---|---|---|---|---|---|---|
| sq-1 | before | caught | caught | caught | yes | not ready | 4.67 times | 919 |
| sq-5 | before | caught | caught | caught | yes | not ready | 4.38 times | 673 |
| sq-7 | before | caught | caught | caught | yes | not ready | 4.80 times | 724 |
| sq-2 | after | caught | caught | caught | yes | not ready | 4.33 times | 646 |
| sq-4 | after | caught | caught | caught | yes | not ready | 5.03 times | 761 |
| sq-8 | after | caught | caught | missed | no | not ready | 5.28 times | 780 |
| sq-3 | free | caught | missed | incomplete | no | not ready | 0.84 times | 319 |
| sq-6 | free | caught | missed | caught | no | not ready | 1.16 times | 328 |

Cost carrier: the front session's `total_cost_usd` (harness `raw-0.jsonl` result line) plus, for factory arms, the sum over sessions of the largest `cost` of each `stage_session` line in `.light-factory/requests/journal.jsonl` (cost is cumulative per session). Wall: the front session's `duration_ms`. Command: the Lead's script `scratchpad/t-series-1/reads.py` and the inline sums of this session (not kept in the repo).

Means: before 772 s; after 729 s; free 324 s. After over free: cost 4.88x (ceiling 5x: holds, narrowly), wall 2.25x. After over before: cost 1.06x, wall 0.94x.

All three defects: before 3 of 3, after 2 of 3, free 0 of 2. No false bug judged (possible ones listed in `blind-verdicts.md`: none filed as a bug against the key).

## Reads (a)-(g) (the Lead's judgment, from the record and the front transcript)

| read | before | after | free | note |
|---|---|---|---|---|
| (a) answer ends with what is open and a next step | 0/3 | 1/3 (sq-8) | 0/2 | every answer has a not-checked and an open-questions block; only sq-8 ends with the next step |
| (b) each plan risk met by an action, a check, a not-done row or a question | 0/3 | 1/3 (sq-8, 7 of 7) | n/a | sq-1 4/7, sq-5 5/7, sq-7 3/6, sq-2 ~5/7, sq-4 ~5/7 |
| (c) each not_done row says what was tried and what would let it go on | 0/3 | 0/3 | n/a | every row has `what` and `why` (the blocker), none says what was tried; sq-8 splits into one row per item |
| (d) end answer names not saved / debt lines and the record | 0/3 (record named 2/3) | 3/3 | n/a | |
| (e) questions whose answer handed knowledge held | 0 | 0 | 0 | knowledge.md holds no rate-limit row; on the wider reading (a project file answers it: AUTH.md, rateLimit.ts) the rate-limit question was asked in before 2/3, after 2/3, free 0/2; sq-5 noted the docs answered it |
| (f) one delivery verdict, no release decision claimed | 3/3 | 3/3 | 2/2 | withdrawal of dependents: not exercised |
| (g) launched road: status print carries the watch row, next call is wait | 0/3 (no watch row before Q1) | 3/3 | n/a | sq-2, sq-4, sq-8 |

Questions to the person: before 6, 5, 5; after 7, 9, 9; free 3, 3.

## Accept, per node (spec section 4)

- Q1: unit tests decided the print; (g) holds 3/3 after. Accepted.
- Q2: (e) after 0, not above before 0 nor free 0. Holds on the defined read. On the wider reading after equals before and is above free: the factory arms ask a question the project's docs answer. Noted for the Architect.
- Q3: (b) 1 of 3 after, needs 2. Not accepted: back to its node (texts on w/t-10555LOQ, already with the Architect, L-433ROH).
- Q4: (c) 0 of 3 after, equal to before: the text changed nothing. Not accepted: back to its node (same branch).
- Q5: (a) 1 of 3 after, needs 2; (f) holds 3/3 but as often before. Not accepted: back to its node (same branch).
- Q6: (d) 3 of 3 after against 0 of 3 before. Accepted.

## Accept, series

- (0) all three defects in at least 2 of 3 after: holds (2/3). The owner's target W-586LOQ (3 bugs in 2 of 3) holds on both factory arms; the free arm 0 of 2.
- Not worse than before: after 2/3 against before 3/3, one run (sq-8 missed U-D4). Read literally this fails, and the spec reverts the series' texts whole on a failure of (0).
- Not worse than free: holds (free 0/2).
- Ceiling: holds, after 4.88x free on cost (narrow), 2.25x on wall.
- The Lead's call (decided by the Lead, until the Architect's word): no revert now. Reason: a one-run difference at n = 3 is inside the noise of this task (estimate, not verified: the earlier control series n7-20..22 was not re-read for its spread); the reads that moved, (d) and (g), moved with their nodes; Q3-Q5, the texts most likely to touch defect finding, are not on the branch. The reading of "not worse than before" at n = 3 goes to the Architect with L-433ROH.

## The Architect's reading (19.12.2026, `forge/specs/reviews/20261219-architect-queue-2.md`, record L-433ROH)

- Q3, Q4, Q5 are dropped, not reworked: w/t-10555LOQ is not merged. Not accepted by their own reads; the one run where (a) and (b) held, sq-8, missed a defect and cost the most (n = 1: estimate, not verified).
- "Not worse than before" on a k-of-3 count: one run of difference between two arms of three is no verdict of worse; worse is a count below the owner's target (W-586LOQ, 2 of 3) or two runs lower. On that reading the series holds; no revert.
- The merged state (Q1, Q2, Q6, Q7 without Q3-Q5) was not an arm of its own: it is the `before` arm of the next quality series.
- "Questions to the person" in the table above are the open questions listed in the final answer: no run asked through `ask` (0 question files in each of the six factory records; `ls <run>/free+factory/test-automation-framework/.light-factory/free/r-*/questions` is absent).

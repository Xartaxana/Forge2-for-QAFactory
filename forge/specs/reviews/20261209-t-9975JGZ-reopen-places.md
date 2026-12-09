# Scout t-9975JGZ: places where a later stage reopens an earlier one (L-213HOU; final message, saved by the Lead 09.12.2026, condensed to its rows)

Spot-verified by the Lead: C4-2's edge "an `open` finding about a row of an exited stage -> shortfall to that stage." (part3b, count 1) and A3's edge "written at `report` -> shortfalls reopen `plan` and `tests`, the report waits" (part4, count 1).

Scope after W-460HOU («нет, это именно про последнюю стадию.»): only the rows that fire FROM `report` are L-213HOU's; the rest are listed and stay as they are.

## Rows that fire from `report` (L-213HOU's scope)
- R2 part3b C4-2 edges: "an `open` finding about a row of an exited stage -> shortfall to that stage." At G6.C a critic finding (the critic writes `open` or `to_report`; code routes). Counter-row part10 A34: a note about an exited stage's row -> no shortfall (`to_report`).
- R4 part4 A3 edges: "written at `report` -> shortfalls reopen `plan` and `tests`, the report waits (G6.3)". A late requirement at report.
- R5 part4 A3 gate G6.4: "`not_requirement` with the row still live -> debt, door `record.py stale <id> --why answer:<qid>`". HER OWN ANSWER at report exit: stays.
- R6 part4-2 G6.2 reading changed: "due `report` (exit column) ... debtor `tests` (N1)"; part3 C3-3 debtor rule "G4.2, G6.2 -> `tests`", "debtor exited -> shortfall". Stale evidence or build at report exit -> a tests shortfall relaunch (code).
- R7 part3 G6.3: "the doors of each open debt or shortfall it names". Report loops back; the shortfalls it names reach plan or tests (R4, R6).
- R11 part3b C4-3 DISAGREEMENT (3) REOPEN, C4-1 HER FREE WORDS, at G6.P: free words classed REOPEN relaunch the earliest target stage. Her words: stay her right.

## Rows outside the scope (stages 1-5; unchanged by W-460HOU)
R1 frame 2a `exited`/`shortfall`/`stale` (base mechanism); R3 A3 after approval -> shortfall to `plan` (stages before report); R8 C4-1 `stopped` resume reopens understanding; R9 `intent changed` at G1.P/G3.P; R10 `partial`; R12 A28 (d) hand to reds; R13 A26 product reopened; R14 A16 (derived: G3.1 re-check at reds exit -> `plan`); R15 A26 stage 5 "never sent back to stage 4" (counter-rule); R16 A28 (d) reds revises a product bug row (edit, not reopen); R17 A37 L6 source change during a wait -> one `critical` question (routing unstated); R18 factory/RULES.md, no reopen rule.

## `critical` in the spec
C4-3 (part3b): "`critical` (why it blocks, tried)", person classes `access`, `requirement_intent`, `money`, `risk`, `outward_write`, `team_agreement`, `taste`, `stop_word`; a `critical` with no class -> `other`; a question, not a stop, never waived. A28 (b) (part8): `questions.yaml` `critical` gains `causes` rows (owner factory|product|person|environment; factory causes `source_unreadable`, `tool_error`, `factory_refusal`, `cut`, `other`). Closest to the owner's criterion: part10 PA-333 L4 "a blocker changing goal, boundary or expected behaviour is a `critical` question (C4-3)" -- it routes a question, not a reopen. questions.yaml and reasons.yaml are not built (Glob, control secret-patterns.yaml found). No reopen row uses `critical` (Grep -i over the 18 parts; control: 9 parts match `critical`).

Not done by the scout: p2, p2b, p4b*, p4-3, p5, p7, p9 searched by pattern only, not read whole.

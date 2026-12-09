# Brief: from the report stage, an earlier stage reopens only on a critical error (L-213HOU; Lead, 09.12.2026)

## The owner's words (verbatim)
- W-459HOU: «Переоткрывать более ранние этапы флоу можно только при критических ошибках. Так как это уже конец работы и начинать заново - дорого». Said about the report-gate critic (C4-2 edges).
- W-460HOU, on the Architect's widening to all stages: «нет, это именно про последнюю стадию.»
- W-461HOU, on the Architect's reading of "critical": «Я вообще не уверенна что там нужен критик, надо будет оценить приносит ли он пользу. Но из почти последнего этапа снова запускать стадии с кейсами будет дорого». The G6.C critic is not removed here (its benefit is measured first, its own record); the rewording must not depend on the critic existing: a reopen from report must hold whoever finds the error (critic, code, performer).

## Scope
The last stage, `report`: its exit rules, its critic gate G6.C, the fix rounds, after_critic, and the delivery after G6.P. From there an earlier stage is reopened only on a critical error; a non-critical finding goes into the report with its mark (`to_report`, "Left to you" or "Not proven") and work goes on.
Not touched: the reopen roads of earlier stages (A3's late requirement at stages 1-5, REOPEN free words and partial/intent changed at G1.P/G3.P/G5.P, shortfalls between stages 2-5). Her own answers at G6.P stay her right and are not narrowed: `intent changed`, `fixes`, `partial`, `is_requirement` / `not_requirement` on a late requirement (A3 G6.4), her free words classed REOPEN at G6.P.

## Rows (scout t-9975JGZ, forge/specs/reviews/20261209-t-9975JGZ-reopen-places.md)
R2 C4-2 edge (part3b) as it fires at G6.C; R4 A3 edge "written at `report` -> shortfalls reopen `plan` and `tests`, the report waits (G6.3)" (part4); R6 G6.2 report-exit debts owed by `tests` (part4-2 "reading changed"; part3 C3-3 debtor rule); R7 G6.3 doors (part3); R11 REOPEN at G6.P (her words: stays; state it once if the new rule would seem to narrow it); R5 A3 G6.4 (her answer: stays).

## "Critical" (the owner's word W-462HOU, 09.12.2026, confirming the Architect's reading: cite W-462HOU; one home, reuse the existing `critical` causes, no new list)
The error changes the story's goal, boundary or expected behaviour, or makes a conclusion of the report false (a requirement shown proven that is not; a bug or red hidden). Closest existing sentence: part10 PA-333 L4 "a blocker changing goal, boundary or expected behaviour is a `critical` question (C4-3)". For a late requirement at report the cheap road is preferred: the requirement and its check are added at the current stage where the stage can do it; `plan` is reopened only if her answer changes the approved plan's intent.

## Forks to return (the Architect decides; do not decide them)
- Who judges "critical" at G6.C. The Architect's lean: the critic marks it, code only routes by the mark; a doubt goes as one `critical` question, never a silent reopen.
- Any place where not reopening would leave a gate rule unmeetable (e.g. G6.2 stale evidence at report exit): name it with options.

## Seams
Fold round 4 drafts not yet applied quote the same parts: forge/specs/drafts/20261209-fold4-H3-draft.md (part4-2, part4-3, A26, A25, A31) and forge/specs/drafts/20261209-fold4-H4-draft.md (A25-A28, A31, A35). Do not quote an Old they quote; name any overlap as a fork. H5 (B11, B14) does not touch these parts.

## Draft form
File forge/specs/drafts/20261209-report-reopen-draft.md, passages `**P4R-k**` `<part>, <card or section>. Old: «...» New: «...»`, each Old unique on HEAD; sections: 1 scope and checks (variety walk, factory/RULES.md headings: expected none), 2 passages, 3 forks with options and a recommendation, 4 small choices closed, 5 trail. At most 40,000 bytes.

## Readers of the touched files
The 18 live spec parts are read by forge/tools/refs.py (forge/refs.json rows) and cross-cite each other; forge/FACTORY.md (the Architect updates it after the apply).

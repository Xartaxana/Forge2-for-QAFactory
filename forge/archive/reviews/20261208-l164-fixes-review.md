# Plan review: L-164JGZ fixes draft (t-9750 F1-F3, D-49HOU)

Critic t-9756JGZ. This is a single plan pass over `forge/specs/20261208-l164-fixes-draft.md` (designer t-9754JGZ) at commit 0876dfb. The Lead has taken Q1 (a) and Q2 (a). The draft and the four target parts are byte-equal between 0876dfb and HEAD 16a5aa6 (`git diff --stat 0876dfb HEAD -- forge/specs/` touches only the landing draft).

## Verdict lines

- apply: fit -- In a dry apply on scratch copies of the four parts at HEAD, every one of the 22 Olds and anchors was found exactly once. After apply, all 22 News are present once. No passage's Old sits inside another passage's Old or New, so "apply order: any" holds. CR bytes: 0. No `### ` line changes.
- F1: fit_with_fixes -- t-9750 asked for the fix on the producer side. LF1 does that ("its pre-send row stays `unknown` with the attempt, no revise ... every re-check revise carries `recheck`"), and RF1i keeps D-47HOU's words. The new K14 case has no killing power (finding 4).
- F2: fit -- LF2 and LF2b close F2 as t-9750 prescribes: "a `retry` launch tells the state of every item it was launched for", plus the RF11c row "refused again -> a new `delivery_blocked` entry, `held`". The deviation from "after an X5 debt" follows D-49HOU's no-relaunch rule (section 0 item 1).
- F3: fit -- LF3-LF3e name the unreadable `host` in all four A29 sentences. K15 gains the empty-`host` row. A walk of part8 for host sentences after apply finds no foreign-lock sentence left without it.
- D-49HOU: blocker -- 9 of its 10 clauses are traced to a passage and a K-row (Spot-checks). The clause "the report keeps naming the write as made without permission, accepted by her afterwards" has no producer run on the G6.P road (finding 1). Its revoked case is prescribed wrong (finding 2).
- RF1m not_sent change (LF4d): fit_with_fixes -- the change is correct and needed. C4-3 K20 `go_on_without` and C4-1 `at_stop` ("an item with none `not_sent`") write `not_sent` exactly where no live `publish` row exists, so the old RF1m text owed a debt for a write never made. The residual (a lying `not_sent`) is named and is no wider than an omitted row. It has no K-row (finding 3).
- no second road for the pass: fit -- the pass uses the existing road. It is a `critical` cause row in `questions.yaml` whose option makes `ask.py` (the one `passes` writer, N6) write the row, as A28 (b)'s factory-cause "pass" does. The existing C4-1 `refused` match rule applies it. X5 has a `passes` door (frame section 3: "Every door includes the person's word, except D1"). The field list is restated (finding 8).
- tests: fit_with_fixes -- findings 2, 3 and 4. probe: none -- spec text on a plan gate; no runner with `--root`.
- siblings: fit_with_fixes -- C3-1 K14, C3-3 and C3-7 are changed. C4-1 `at_stop` and `refused` are changed. C4-5 K6 stays true ("named in the report", and now also asked). C4-8 K1 and K2 stay true ("`unknown` with attempt", "a revise to `confirmed`"). The pass road C4-3 is consistent. The `refused` row is a seam (finding 6).
- one road: fit_with_fixes -- the split between delivery rows and path writes has D-49HOU's own carrier ("a pass over X5 for that delivery row"). The residual on path writes has no node text (finding 7).
- factory node: fit -- the node's `project differs:` and `free agent:` answers are given (section 1). The lines of the touched cards stay true.
- variety: fit -- an unreadable `host` takes the BUSY road and is never defaulted to this host. A write already made is defined by state (`confirmed|unknown|refused`), and `not_sent` owes nothing. No destination syntax is read.
- architecture: fit_with_fixes -- the draft names frame 2a ONE writer, 2c door, RULES Delivery, P13 and Continuity. Walking the twins: `ask.py` -> C4-1 match is fit. `docs_build.py facts` -> the person is starved on the G6.P road (finding 1).
- readers (plan gate): fit -- I re-ran two premises and both reproduce. New names give 0 hits in the parts (control 2). The four pinned phrases give 1 hit each, all in their own part. The readers grep outside `forge/specs/` and `logs/journal/` gives README.md, refs.json, plan.json and owner-words.yaml (RECORDS, not named but harmless). On the base line: HEAD is 16a5aa6 on `ccr-8f3f01ea-yyf9dt`, and no local `origin/main` ref exists (`git rev-parse origin/main` fails).
- duplication and consistency: fit_with_fixes -- finding 8.
- code quality: n/a -- spec text.
- overall: blocker -- 2 blocking findings (1, 2) and 6 fix-before-merge findings (3-8). failure_class: recon (the passage run order of `docs_build.py facts` against the delivery launch was not walked).

class completeness: walked these places.
- Every D-49HOU clause against its passage and K-row.
- Every `delivery` row state at X5 (`confirmed`, `unknown` pre-send, `unknown` + `recheck`, `refused`, `not_sent`).
- Every launch that tells states (first, cut, debt relaunch, `retry`).
- Every A29 foreign-lock sentence.
- Every moment `docs_build.py facts` runs (`open` return, `fix_round`) against the moment the pass is written.
- Each X5 delivery-row sibling named in the dispatch.

## Findings

1 (blocking; LF4j, LF4k, C3-5 K9; C3-5 facts as producer, the person as reader).
- Surface: the moment the report names a passed write.
- `docs_build.py facts` runs at an `open` return and at each `fix_round`, before the critic (C4-1 `open`/`fix_round`; C3-5 deps "N4 facts before the critic"). The G6.P report is approved before the delivery launch. C3-7 says "the approved report claims no state before that launch", and the delivery states reach her through `ask.py` (the `notice`). The delivery launch's return runs only `exit_check.py` (C4-1 `at_stop`). Neither the passes after it nor the `exited` move reruns facts or the performer's document.
- Input: G6.P approved. The delivery launch writes I1 to `gitlab-mr` as `confirmed`, with a live `publish` row only for `jira-qa` (C4-5 K6). X5 debt. She answers `accept`.
- Wrong output: a `passes` row is written and the story moves to `exited`. The words "written without your permission, accepted by you afterwards" appear in no document or message she gets. LF4k fires only in a facts run that never happens after the pass. The same holds for `leave_open`, where the debt "named in the report" has only the stop line. Q2 itself calls G6.P "the only place a delivery launch writes".
- Fix: name the post-answer carrier on the G6.P road. Either a closing `notice` after her answer per row, or a facts and document rewrite with its round. Keep C3-5 for the mid-story case. The choice is the Lead's.

2 (blocking; LF4l C3-5 K9 second half, LF4k "a live `passes` row").
- Input: a mid-story X5 pass over I1's `confirmed` row. She later revokes it through `ask.py` (frame 2a: "revoked by the person's later answer"). The report facts are then written.
- Wrong output: K9 prescribes "listed by its state alone", so the row shows as `confirmed`, that is, as delivered (AR-27). Nothing names it as written without permission. This goes against D-49HOU ("keeps naming the write as made without permission") and LF4k's own "never as delivered clean".
- Fix: key the naming on the write's own fact (any `passes` row over X5 naming the row, revoked kept, or the `outward_unpermitted` entry). For example: revoked -> "written without your permission; your acceptance <id> withdrawn by <id>". K9 should state that output.

3 (fix before merge; LF4d, C4-3 K20 or C3-1 K14).
- The `not_sent` exemption narrows a safety rule and has no K-row. A build that keeps the old RF1m would pass every listed key.
- Fix: K20 `go_on_without` -> "... `not_sent`, `why` that answer; X5 at the delivery launch's return owes no debt on them".

4 (fix before merge; LF1c, C3-1 K14).
- The new case (re-check revise `confirmed` at 50 -> `at` 40) gives `at` 40 even under a reader that treats any `unknown` row as pre-send, since 50 is not `unknown`. It is a near-duplicate of the existing 40/41/42 row (part3 C3-1 K14).
- The only input that discriminates LF1's shape rule is an `unknown` revise that carries `recheck` (C3-7 "check impossible -> stays `unknown`").
- Fix: make the case's re-check "impossible": an `unknown` + `recheck` revise at 50 -> X5 reads `at` 40 -> met.

5 (fix before merge; LF4e, C3-3 table row X5).
- The column header reads "door (besides `passes`; D1 none)". LF4e writes "only her pass" into that column, which contradicts the header.
- Fix: "for a `delivery` row with an attempt none (no later row is live at its `at`; her pass only, C4-1 `refused`)".

6 (fix before merge; LF4b, LF4f against C4-1 `at_stop` and C4-3 `delivery_blocked`).
- Input: I2 to `jira-qa` with no live row of its own (the hook is open through a `gitlab-mr` row), refused by the destination for lack of rights.
- Output: the performer raises `delivery_blocked` Q-7 (`retry|go_on_without|stop`), and `run_stage.py` raises `outward_unpermitted` Q-8 on the same row (`accept|leave_open`). Her `retry` plus `leave_open` has no stated precedence. Q-8's `accept` text, "it stays as written", is false for a `refused` row.
- Fix: state the precedence (for example, the stop wins and `retry` is not offered for a row with an X5 debt). Give a `refused` row its own wording in the text.

7 (fix before merge; Q1 (a), C4-1 K14 last clause).
- A path write already made has the same incurable relaunch-to-`no_move` loop. Its `at` is the journaled seq, so a later row is never live there.
- L-161JGZ's text (`forge/worklist.yaml`) covers only the journal read against D-41, not "cure or D-49HOU's road".
- Proposed node: L-161JGZ's text widened with that question. Owner: lead.

8 (fix before merge; LF4f).
- LF4f restates the `passes` field list (rule, rows, words, speaker, stop, stage, group). C4-3 Delivers already holds that list ("a person's tool-written answer that passes a named debt -> `passes` row (...)").
- It should reuse that list by reference ("one `passes` row as above, rule X5, rows that `delivery` row"), so that the two copies cannot drift.

Header nit (not blocking): the apply line names LF1c, LF4j and LF4k as reading Old 1 after apply. Measured, the ones that do are LF1c, LF3c, LF4f, LF4g and LF4j, while LF4k reads 0. A re-apply check keyed on that line would misfire.

## Seam and class notes

- The fix for findings 1 and 2 belongs to one surface: the naming must survive the G6.P order, a revocation, and `leave_open`. One carrier should serve all three.
- Lead readings to carry: contradictions 2 and 6 (away = `night`; "exits" = the met road). Both are consistent with C4-3 and C4-1.

## Spot-checks

- D-49HOU clauses traced to passages and K-rows:
  - asked once on the existing road: LF4b, LF4f; C4-1 K14, C4-3 K22 (identity cited).
  - plain words (what, where, no live permission): LF4f; K22.
  - pass over X5 with her words: LF4b, LF4f; K22, K14.
  - the stage exits: LF4b; K14 `exited`.
  - never a permission: LF4b, LF4f; K22 `permitted(...)` `none`.
  - never back-dated: LF4b ("`permitted` and X5's `at` stay"); K22.
  - report naming: LF4j, LF4k; K9 -- broken (findings 1, 2).
  - no self-retraction: LF4b, LF4f; K22 "exactly `accept` and `leave_open`".
  - away or comparison: LF4, LF4b; K14 comparison.
  - no relaunch: LF4, LF4b, LF4c, LF4d; K14 "relaunch count unchanged".
- The K20 premise: K20 reads "`go_on_without` -> the three items `not_sent`". `at_stop` reads "an item with none `not_sent`".
- Key numbers are unique after apply: C4-3 K20-K22, C4-1 K10-K14 and C3-5 K1-K9 each appear once.

## Trail

- Read: the draft whole; verdict t-9750 whole; the D-49HOU, D-45HOU, D-47HOU, D-38 and D-41 records; architect queue section L-164JGZ; worklist L-161JGZ and L-164JGZ; the applied C4-1 whole and C4-3 (passes, causes, K20-K22); C3-3 X5 predicate and table header; C3-5 facts timing and keys; C3-7 whole; part8 A28 (a)-(c) and A29 host sentences; frame `refused` row, 2c passes, section 3 head and X5; part7 `docs_build` readers; `dispatch.py` READER_ROOTS and RECORDS.
- Scratch `scratchpad/t-9756JGZ-1`:
  - `parts/` = `git show HEAD:` of the four parts (`cmp` same as the checkout).
  - `dry.py` dry run: 22 lines `old 1 new-present 0`.
  - `--do`, then a second dry run: 22 lines `new-present 1`; Old 1 after apply only for LF1c, LF3c, LF4f, LF4g, LF4j and the three anchors.
  - Containment check: no cross-passage hit.
  - `diff` against HEAD: 12, 12, 2 and 10 changed lines; 0 `###` lines.
- Greps:
  - `outward_unpermitted|written without (your )?permission` over the parts -> 0; with `outward_permission` added -> part3b 2.
  - The four pinned phrases -> 1 each.
  - `docs_build` near deliver/G6/exited -> only `fix_round` and ORDER hits.
- `python -B forge/tools/refs.py check`: output in the hand-back.

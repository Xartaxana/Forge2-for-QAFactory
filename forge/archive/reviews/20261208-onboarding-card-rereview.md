OB-1 draft r2 (t-9778JGZ, plan gate, re-review): blocker -- 2 blocking findings (F16, F17), failure_class: recon

# Re-review of the OB-1 onboarding card draft r2 (t-9794JGZ, critic, 08.12.2026)

Reviewed: the r2 draft read whole at cfa37f6. The draft and the spec parts are unchanged at HEAD 54ccb0e (`git diff --stat cfa37f6 HEAD` prints nothing). Checked against r1 verdict t-9782JGZ and rulings W-403JGZ, W-404JGZ, W-405JGZ, W-408JGZ.

## r1 findings
- F1: fixed -- gate row OB.1, OB-P4 and OB-P16 `cite: ask=always` accept `done` or `not_applicable` naming an answer id; K2 "not now" -> met. Re-traced: `rules` "not now" -> step 3 `not_applicable` naming the answer id -> OB.1 met. Wording residual in F20.
- F2: fixed -- OB-P14 and OB-P15 have `ask.py` write `answer:<story>/<qid>`; OB-P9a refuses an unqualified source with no `FACTORY_STORY`, door "name the story". K4 and K5 carry it. Re-traced: S-5 G3.P "approve, and do not stop here again" -> `stops_waived.G3.P` stored with `answer:S-5/Q-5` -> S-7's `applicable` reads S-5's record, so S-7's Q-5 never matches. Other writers: the C4-4 `caps` raise and the A10 approval move are covered by OB-P13's "every text ... means this form", and a session write gets the refusal with its door.
- F3: fixed -- step 4 reads `knowledge.py list`, which exists in C3-6 CLI (`list [--all]`, live entries only). Re-traced: onboarding-1 `risk` answer entry `applies: plan` -> listed in onboarding-2 -> `done` naming it, not asked again. X7 is scoped to `applicable --stage onboard`.
- F4: fixed by W-404JGZ -- (b) deleted; OB-P10 and the Start bullet cite HP-1, and the HP-1 draft exists.
- F5: fixed -- OB-P17 defines "not onboarded" (no record under `<work_root>/stories/` with header `route: onboarding`; frame 2a header carries `route` and `mode`). "Once" comes from being the only `live` record of route `story`; the line is silent in `comparison|night`; K8 carries it. Gap on the agent-led path: F16.
- F6: fixed -- OB-P13 amends 2g `source`; section 7 names P13, 2c `at_stop`, the C3-6 column and the C4-1 waiver as readers through 2g.
- F7: fixed -- the refusal applies only to route `onboarding`, door "install the package again (A19)", `story` goes on; K1 carries it.
- F8: fixed -- OB-P12: the session's confirming questions are not counted, and the door is in plain words with no nested backticks.
- F9: fixed by W-403JGZ -- section 5 quotes W-398JGZ's "no interim agent-led path is offered to TMNAS" and says why W-403JGZ governs the red-probe case.
- F10: fixed -- steps 1-2 write entries `applies <else>` for over-cap and `unavailable` topics; OB-P19. Order defect in F18.
- F11: fixed -- b14, b15 and b16 dropped, each with a reason; OB-1a stays the Architect's.
- F12: fixed -- dependency note to OB-2, whose draft r0 carries the no-base build (`forge/specs/20261208-onboarding-extras-draft.md`).
- F13: fixed -- OB-P16 extends `knowledge_outcome` with `ids`, `prefix` and `cite` arguments; X7's defaults are kept.
- F14: fixed -- OB-P18 (coverage 1.6), OB-P19 (C2-2 (6)), OB-P20 (C4-11; C3-6 `secret_patterns` row `asked_when: never` agrees), OB-P21; the `keys` column is filled and its readers are named. Stale base measured here: origin/main d19be45e is in HEAD: yes.
- F15: not fixed -- the ratchet line is present, but its count does not reproduce (F17).

## Verdict lines
- passages OB-P1..OB-P21 (24 Olds): fit -- each Old counted once in its part, and none shares a 30-character window with any Old in SF-1, PN-2, HP-1, OB-2 or GK-1 (trail). RD-1 has no draft file.
- W-403JGZ: fit_with_fixes -- F16.
- W-404JGZ: fit.
- W-405JGZ (no road per possible answer): fit_with_fixes -- F19.
- W-408JGZ: fit -- the harness row, the Start bullet and trace 3 name HP-1's one question and "a no leaves the floors" as a dependency only.
- F-OB3 (b) via OB-P17: fit_with_fixes -- F16.
- F-OB8 count: blocker -- F17.
- size: fit -- 39,180 bytes (`wc -c`).
- tests (Q5, plan): fit -- one row per behaviour in existing files; the new rows K4 "no story", K5 and K8 cover F2 and F5. No duplicates, no wording test.
- DUPLICATION AND CONSISTENCY: fit -- OB.1 reuses `knowledge_outcome` (F13). Also checked: the header reader (C3-1) and the source parser (`knowledge.py`, single place).
- CODE QUALITY: none found: plan gate, no code.
- one road (Q12): fit -- harness names live only in data rows; the agent-led road is one rule for every harness. The `route: onboarding` header test is a factory route id, not a project or language.
- factory node: fit -- `project differs:` and `free agent:` are answered.
- VARIETY: fit_with_fixes -- an unknown harness with a red probe reaches the agent-led path, but onboarding there has no stage list and is not recognised later (F16).
- architecture (AR named): fit -- AR-25/16/14/27/28/29/9, P13 and 2e are named, with producer and reader for the source form.
- readers (plan gate): fit -- every line is answered. Stale base answered above.
- ratchet: blocker -- F17. Row named here: `gate_rules` 45 -> 46 (OB.1; reason: W-313 topic outcomes), or 47 if SF-1's G1.5 lands; the raise waits for the owner's word.
- class completeness: siblings walked -- C3-3 `knowledge_outcome` (held), C3-6 first need (held), C2-2 (6) (held), C4-11 residual (held), coverage 1.6 (held), 2g (held), C4-1 waiver (held). Neighbours: C4-4 `caps` raise and A10 approval-move writers (held via 2g). New: the PN-2 agent-led brief (F16) and the SF-1 G1.5 ratchet line (F17).
- probe: none -- plan gate, no code.

## New findings
F16 (blocks). The agent-led onboarding has no carrier. Trace 3, the Start bullet and OB-P10 say that on a red probe "the session follows `onboard`'s page ... calls `exit_check.py` for OB.1". The dependency text, PN-2 r0 (`forge/specs/20261208-agent-path-publish-draft.md`, PN2r C4-1 K6), prints "the route `story`'s stages" for `start --route none`, and C4-1 records the agent-led path as route `none`.

Input: MyPHLY, Copilot, red probe -> `start --story onboarding-1 --route none` -> the brief lists sources..report and no `onboard` -> the session has no stage list for onboarding.

Second output: the onboarding record's header is `route: none`. Later a launch is proven and the first `story` starts -> OB-P17 finds no record with `route: onboarding` -> it shows "this project was not onboarded", which is false. The `onboarding-<n>` numbering also skips that record.

Fix this round: the dependency note names the PN-2 clause OB-1 needs (the `--route none` brief prints the stages of the route the request fits, `onboarding` included, and the record shows which route was followed). OB-P17's test and the numbering then read that same carrier. The sibling is in PN-2's file (fix round r1 under way). The r2 trail's "no PN-2 draft yet" was already stale: PN-2 landed in 93d5e30, which is an ancestor of cfa37f6.

F17 (blocks; F15 not fixed). The `gate_rules` count does not reproduce.
- The ratchet line and F-OB8 say "before 47 = 40 + 6 (G3.5, G4.6, G4.7, G5.4, G5.5, G6.4) + SF-1's G1.5".
- Measured: frame section 3 has 40 rows.
- Part 5 states that the applied set is 40 plus part 4-3's five (G3.5, G4.6, G5.4, G6.4, D4) = 45, "exactly F9's ceiling". Part 4-3 itself lists the "Gate ids G3.5, G4.6, G5.4, G6.4, D4".
- G4.7 appears only as F108 option (c). F108's recommendation is (b) "no new gate row", so G4.7 is not applied.
- G5.5 has 0 hits over every spec part. Control: the same grep finds G4.7.
- D4 is missed.
- So: before 45, after 46, or 47 only if SF-1's unapplied G1.5 lands.
- Option (a) says "the Lead raises it", but part 5 and the dispatch make the raise the owner's word.
- Option (b)'s "the breach stays" is false: there is no breach at 45.

Fix: correct the ratchet line and F-OB8 to these numbers, and make (a) "the owner raises to 46 (47 with G1.5)". Analog: the SF-1 draft adds G1.5 and has no `gate_rules` line (`forge/specs/20261208-stops-free-words-draft.md`; grep `gate_rules` 0 hits, control: the same grep hits OB-2's line).

F18 (fix before merge, not blocking). Step 2 writes, before the batch, an entry "asked at onboarding, question <story>/<qid>". `ask.py ask --batch` writes the question rows (C4-3), so no qid exists yet.

Input: a batch refused by the OB-P12 cap -> the entries already name questions that were never asked -> "the default applies until answered" stands forever, and nothing supersedes it.

Fix: write the entries from the ids the batch returns, or have a refused batch leave none.

F19 (fix before merge, not blocking; W-405JGZ). Step 3's "a rule named -> entries with it" writes a road for one possible answer. Keep only the outcome-row form OB.1 reads (answered -> `done`, deferred -> `not_applicable`, each naming the answer id). The agent records her rule by the usual knowledge tool.

F20 (fix before merge, not blocking). Step 3 says `not_applicable` "naming the answer id", but OB-P16 checks for that id "in `needs`". Write "in `needs`" in step 3, so the page and the predicate agree.

## Seam and class notes
- OB-P10 changes A19 "three starts" -> "four", added at the front. No HP-1 or PN-2 Old touches it.
- OB-P17 sits in C4-3 Modes. SF-1's 55 Olds share no window with it.

## Spot-checks
- Olds: script `olds.py` -> 24 passages, each count 1 in its part; sibling drafts 0. `overlap.py` -> 0 shared windows (SF-1 55, PN-2 29, HP-1 13, OB-2 16, GK-1 16 Olds).
- `knowledge.py list`: part 3 C3-6 CLI `list [--all]`; K5 "a superseded entry not listed".
- Pinned value: `grep -rliE "questions_max|onboarding-topics|onboard_topics|answer:<story>"` outside `specs` -> 0. Control: `secret-patterns`, same shape -> 7 files.
- `FACTORY_STORY` is set only on launches (C4-1 Delivers); `ask.py answer` runs with no launch env (C4-3).

## Trail
- Read: the r2 draft whole; r1 review; owner-words W-398JGZ, W-403JGZ, W-404JGZ, W-405JGZ, W-408JGZ (python yaml); forge/budgets.json; frame 2a header, section 3 X7 row; C3-3 predicate list; C3-6 CLI, `secret_patterns` row; C4-1 Delivers; C4-3 `--batch`, waiver, `accept_always`; C4-4 raise; A5 chat language; A10 (3) approval move; part 5 F108 and its ceiling notes; part 4-3 gate ids; heads of SF-1, PN-2, HP-1, OB-2, GK-1; PN-2 review t-9791JGZ (no onboarding item; control: the "stages" grep hits its W-403JGZ line).
- Commands: `git status --porcelain` (journal and GK-1 draft only, not mine); `git merge-base --is-ancestor origin/main HEAD` -> yes; `git rev-parse --short=8 origin/main` -> d19be45e; awk over frame section 3 -> 40 rows; `grep -n -o -i "new row G"` over the parts -> G4.6, G3.5, G5.4, G6.4, G4.7; `grep G5\.5` -> 0; `wc -c` draft -> 39180; `python -B forge/tools/refs.py check` -> `refs: green`.

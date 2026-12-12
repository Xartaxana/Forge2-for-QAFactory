# Review: stage-task pointer spec r1 (t-10161PKP, critic)

Reviewed: forge/specs/20261211-stage-task-pointer-spec.md (r1, 39727 B) at base b8c9b69c (HEAD now f9dd3cd1; of the reviewed files only the plan changed since: W-523PKP added). Read against the plan's owner answers, rulings R1-R4, P27/P31/P32 and the cards (Trail).

## Verdict lines

- spec as a whole: blocker -- five sibling/contradiction defects in B (findings 1-5); failure_class: recon
- header, r1 changes: fit -- 39727 B
- 1 scope, nodes, invariants: fit_with_fixes -- findings 8, 10
- 2 actions: fit_with_fixes -- finding 11
- A d1: fit -- simulated build: K7 green, witness PASS
- A d2: fit_with_fixes -- findings 7, 9
- A d3: fit_with_fixes -- finding 12
- B spec edits: blocker -- findings 1-6
- E keys: fit_with_fixes -- every key catches its change (Spot-checks); finding 9
- Readers: blocker -- "the `explore` set leaves with its one reader (p6-1)" is false (finding 3)
- Forks/Small choices/Gap map: fit -- pointer measured 2396 B, 36 paths, as stated
- N1: fit_with_fixes -- findings 9, 12
- N2: blocker -- findings 1-6; owns lack part4-3
- N3: fit -- witness.py unchanged, PASS on the simulated tree
- F1 (a): fit. F2 (a): fit_with_fixes -- finding 2, 10. F3 (a): fit -- pointer bytes hold no stage. F4 (a): fit. F5 (a): fit_with_fixes -- finding 7. F6 (a): fit_with_fixes -- finding 5. F7 (a): fit. F8 (a): blocker -- finding 3.
- assignment rows vs W-514PKP: fit_with_fixes -- 15/15 rows say who, what, `Why:`, hand-over and to whom; findings 7, 8
- due lines vs W-519PKP: fit_with_fixes -- printed at start of every launch (p3-6, K16); wrong rule set for explore/delivery (finding 2); W-519PKP not cited (finding 10)
- pointer form vs W-515PKP: fit -- at start only assignment, due lines, pointer; no page whole (p3-1, p3-2, p3-6, b3)
- P32 path with no stage: fit_with_fixes -- pointer bytes are stage-free, its printer shared with the brief; finding 8
- one road (Q12): fit -- three "read on need" roads become one printer; critic set line is one step on every side; no language/project branch
- factory node answers: fit -- `project differs:` and `free agent:` present in 1, c6
- VARIETY: fit_with_fixes -- finding 13
- DUPLICATION AND CONSISTENCY: fit -- one home for rows (assignments.yaml), one printer; none found: grepped `craft_ref|page index|pages whole|craft set whole|stage's page before|plan did not run|its own assignment` over frame parts after simulated edits
- CODE QUALITY: none found: spec gate, no code
- class completeness: walked axis 1 (read-on-need roads), the explore craft set's readers, the critic-opening keys (K15/K16), AR-10's wording, C4-1's constant, kinds of A1 x stages; leftovers are findings 1-5, 7
- probe: none -- plan/spec gate, no code to mutate

## Findings

1. part3 C3-2 K15 vs K16 (blocks). After p3-5, K15 still says "a critic context opens with its own assignment" while K16 says "every context opens with the goal header, its assignment row". A critic test row cannot satisfy both. Add p3-9: OLD ``a critic context opens with its own assignment;`` NEW ``a critic context opens with the goal header, then its own assignment row (K16);``. In p3-8 NEW replace ``a critic context -> its own assignment} (K15)`` by ``a critic context -> the goal header, then its assignment row} (K15)``. E part3: gone `opens with its own assignment;`, present `opens with the goal header, then its own assignment row`.

2. p3-6 due lines for `explore` and `delivery` (blocks). "the stage's DUE LINES -- every rule due at its exit or after its critic" gives the explore launch the reds rows G5.1-G5.4, D1, while its own exit is X1, X3, X4, X5, X7 (part4-3 A36: "rules X1, X3, X4, X5 and X7 at its own exit"); its row says "you write no bug" and C2-1's head line tells it to have in place what the doors name. Input: explore context -> G5.x lines; wrong output: rules it is never judged by. NEW in p3-6: ``prints the DUE LINES of the exit its return is checked at -- the stage row's exit and after_critic rules for a stage, group, relaunch, case author or critic context, the launch row's own exit rules for `explore` (A36) and `delivery` (C4-8) -- by C2-1's How checked generator, its head line once --``; K16 and p3-8 add `explore due lines its own exit rows`.

3. The `explore` craft set has readers left (blocks; Readers claim false). p6-1 withdraws the set, but part3 C3-2 still adds pages to "A26's `explore` row" three times, and part4-3 A36 hands explore "the craft set of the launch row `explore` (C3-2, as A26 sets it)". Each OLD below hits once (grep -c 1). Add part4-3 to N2 owns and:
   - a36-1 part4-3: OLD ``the craft set of the launch row `explore` (C3-2, as A26 sets it), `` NEW ``its assignment row, its due lines and the pointer (C3-2 POINTER), ``
   - p3-10 part3: OLD `` (with A26's `explore` row)`` NEW (empty); OLD ```red-analysis` in `tests` and in A26's `explore` row, where`` NEW ```red-analysis` in `tests`, where``; OLD ```questions-to-person` in `product` and in A26's `explore` row, where`` NEW ```questions-to-person` in `product`, where``; OLD ```manual-pass` in `reds` and in that row, where`` NEW ```manual-pass` in `reds`, where``.
   - E: part3 gone `A26's \`explore\` row`; part4-3 gone `the craft set of the launch row`.
   Seam: R1's page specs write C3-2 cells "against the then-current line"; this text lands first.

4. AR-10 sibling in C3-2 (blocks). f2 rewrites AR-10 to "in the stage's context before work"; C3-2 keeps "so the debt is in the stage's page before work (AR-10)" (grep -c 1). Add p3-11: OLD ``so the debt is in the stage's page before work (AR-10)`` NEW ``so the debt is in the stage's context before work (AR-10)``; E part3 gone `stage's page before work`.

5. C4-1's plain line still points at per-stage pages (blocks; F6 sibling). b2 drops "craft page" and "critic page" from the per-stage brief, yet the constant says "follow these stages, their pages and exit checks yourself" and "the stage's critic page; where it cannot, make a separate pass by that page" (each grep -c 1). Add b4: OLD ``follow these stages, their pages and exit checks yourself`` NEW ``follow these stages, their assignments, the pointer and exit checks yourself``; b5: OLD ``with a fresh context and the stage's critic page; where it cannot, make a separate pass by that page`` NEW ``with a fresh context and the critic's set line; where it cannot, make a separate pass by the pages that line names``. E part3b gone `the stage's critic page`.

6. p3-3 agent-facing word "pointer" (fix before merge, not blocking). The plan-did-not-run line is printed to the agent; "the pages the pointer names" uses a forge term the agent never sees (its head line says "Craft pages: ..."). NEW ``; before you write such a row, read the craft pages listed for choosing checks, deciding a check's level and deciding what to automate"``; E present `read the craft pages listed for choosing checks`.

7. d2 `cases` null row at `report` (fix before merge). A1 (part4) launches `cases` "at `report` for C4-1 `at_stop`'s case door"; by p3-4 that launch takes the null row, which ends "You hand over the cases to your group's automator" -- no automator runs there. Fix: a `cases, report` row worded from C4-1 at_stop, or end the null row ``You hand over the cases to the launch that started yours: your group's automator at the tests stage.``

8. d2 `agent_led` row with no route (fix before merge; P32). C4-1 at HEAD: "none fits -> no `--follows`, no stage list, the request alone", yet the row says "play each stage of the route below in order". NEW ``play each stage listed below in order, by its own assignment, and the critic step as a separate pass; with no stage listed, work the request by the pointer.`` Its "Why:" agrees with W-523PKP; whether C4-1 keeps the no-route branch is t-10160PKP's; this fix holds either way.

9. E checks only the first words of each assignment row (fix before merge). A builder dropping "Why: ..." or the hand-over passes the witness. N1 DoD add: ``a script prints, for each d2 line, its row's `text` byte-equal (15/15)`` -- no key bytes, so the cap holds.

10. W-519PKP not cited (not blocking). The owner confirmed F2 (forge/owner-words.yaml W-519PKP); the spec rests due lines on W-407JGZ and the Lead. p3-6 head: ``POINTER (W-515PKP option (c), due lines W-519PKP; ...)``; F2 line add "owner W-519PKP".

11. Action `hand-regression` (not blocking; R4). "find the regression to hand over with the story" binds a route word; R4 wants actions meaningful off any stage. NEW text ``find the regression to hand over with a change``; E key changes with it.

12. d3 numbers (not blocking). The craft-pages `cost` keeps "carried by every launch that holds the pages" -- after W-515PKP none does; d3 should restate it as "read on action". Measured row sizes 323-557 B (simulated build), not "0.4-0.6 KB": section 1 and Gap map -> "0.3-0.6 KB".

13. VARIETY: no assignment row at launch (not blocking). p3-5 says "else its kind's row with `stage: null`" and stops; until W1 exists a (kind, stage) with neither row is silent. Add to p3-5: ``neither -> the line `assignment: none for <kind> at <stage>` and the launch goes on (never refused; W1 names it at build)``.

## Seam and class notes

Findings 1-5 are siblings of axis 1 and F8, fixable in r2 by the OLD/NEW above. R1's landing order holds: page specs adding ids to existing pages (bug.md `reproduce-report`, stand.md `run-regression`) turn this spec's bug/stand keys red, which N1's reader clause names.

## Spot-checks

- OLD uniqueness: 31 OLD pieces (spans counted per end) each `grep -cF` = 1 line in its part file; negative control (each OLD + `QQZ`) = 0; python `str.count` = 1 each; span ends on one line.
- E catches: at base 0 present keys pass, 0 gone keys absent; simulated tree (all B edits applied, d1 by `json.dumps(indent=2)` -- the file round-trips byte-equal, d2 from the section's lines) -> witness `PASS`.
- K7 on the simulated index: unknown ids none, unnamed actions none, empty none; 15 pages, 20 actions.
- Rows: 15/15 contain `Why:` and `hand`; absent_re passes.

## Trail

- Read: spec, plan, rulings, recon t-10153PKP whole; C2-1, C3-2, C4-1, C4-2, A1, A36, A28 in part; P31, P32; witness.py; owner-words W-519PKP, W-523PKP.
- `git diff --name-only b8c9b69c HEAD`: of the reviewed files only the plan.
- Scripts: scratchpad/t-10161PKP-1/{parse.py, apply.py, data.py}; `python3 -I witness.py tree spec` -> `PASS`; on HEAD -> 69 missing, 24 still there.
- Not done: C4-8 delivery exit read only through recon t-10153PKP (`estimate, not verified`); C4-1 at_stop case door not read whole.

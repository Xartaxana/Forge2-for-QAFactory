# Pre-start gaps: rulings and seams for part 1 and part 2 (08.12.2026)

Both drafts follow this file: forge/specs/20261208-spec-walk-prestart-gaps-draft.md (part 1) and forge/specs/20261208-spec-walk-prestart-gaps-part2-draft.md (part 2). R1-R6 stand in part 1 section 7. The rulings below answer critic t-9694 (forge/specs/reviews/20261208-spec-walk-prestart-gaps-review.md); each is decided by the Lead, the owner may cancel. The applied spec text carries no pointer to this file.

## Rulings

- **R7 (finding 3, one home).** A result or supplied row counts green at a gate only when its build equals the build measured in the attempt it belongs to AND equals the latest build measured on its stand variant in the story. Equal to its attempt but older than the variant's latest: stale, open with both builds named (R3: a new build stales). The clause lives in A9 only; C3-2, C4-4 and the other cards cite A9 and restate nothing. The stated build has one carrier field (`stated_build` on the supplied row); C3-2's applicability words point to it.
- **R8 (finding 4, per variant).** "No build measured anywhere" is read per stand variant: a variant with no build measured in the story keeps A30 (c): its greens are counted and named "build not identified", while another variant's measured build changes nothing for it. One name for that G6.2 state: "build not identified" (finding 12).
- **R9 (findings 2, 5, variant field).** `stand.py probe`, `run_tests.py record`, `evidence.py capture` and `attach`, and a supplied row each carry the variant, filled from the run context. A variant name not declared in key `stand` `variants` is refused by the tool with the declared list; with variants declared, a run with no variant is refused; with none declared the variant is `default`. Key `stand` `variants` gets `since` and `source_must_be` like its sibling fields (finding 14).
- **R10 (finding 6, attempt producer).** The attempt id is produced by the launch code of frame 2f (the conductor, C4-1): `<stage>/<group>/<n>`, n counted by the launch code from earlier launch lines of the same story, stage and group, written on the launch line and passed to the agent's run context; a relaunch gets the next n. `evidence.py` and `run_tests.py record` read it from the run context, never from the role. C4-6's journal reader is not needed for this.
- **R11 (finding 9, resume when identification fails).** On resume the role first tries every other source it has (stand probe, the runner's own output, the project's build files or version endpoint). Still unidentified: nothing is reused, the rows stay open with the unknown build named, and the person is asked at the next stop where one is due (C4-1); in comparison mode or with the person away there is no question: the open rows are rerun or stay open in the report.
- **R12 (finding 1, R5 whole).** An action-only replay never closes a manual obligation as green, whatever a runner form matches in its output and whatever its exit code; R5's passage keys to A25 as a whole, not to one clause of P38.
- **R13 (findings 7, 8, critic results row and "screens").** The critic reads results only through a named command (`run_tests.py` reading or `evidence.py` listing, whichever the card names) and judges the evidence a tool recorded (`evidence.py capture`/`attach`), never what a run "showed"; AR-7 is named. "Screens" is written as "what the product showed (screens, text output, API responses)"; C4-2's `project differs:` says so.

- **R14 (part 2 Q12).** (a): the mutable-resource rule stays in `stand.md`, and `check-selection.md` gets one pointer line to it, so the `plan` performer and its G3.C critic meet it.
- **R15 (part 2 Q13).** (a): an order across checks lives inside one `check_group`; no row field carries an order across groups.
- **R16 (part 2 Q14).** Not taken here: B1/B2 (part4b) judge forge role arms, the exam zone the owner holds (W-375); work-list record L-155, not drafted.

- **R17 (part 2 critic t-9700, finding 1, one home of "late").** The direct-entry clause of "late" goes once into the frame 2a derivation (none while `null`, except on a route whose `plan` stage is unentered: then every requirement or expectation a later stage writes is late); A3, G6.4 and C3-5's "Added after approval" read that derivation and restate nothing (AR-10 named).
- **R18 (finding 4, replay wall).** The replay's wall time is written by the replay tool from its own clock as `wall_s` on A25's `runs` row (A25 owns the field); the agent relaunch wall is A1's launch measure; the report facts compare the two.
- **R19 (finding 6, both-order judging).** One rejudge by fresh critics with the same key; still order-dependent or a control still failing -> `unmeasured`, named, no advantage claimed (the stricter reading of C2-6). No further rejudge.
- **R20 (finding 7, order carrier).** "The order the test plan states" is the order of the checks listed in one `check_group` row: the group's check list reaches the stage-4 group's context as it stands; no other order field (R15).
- **R21 (part 2 r2 Q15, the direct-entry debtor at `reds` and `report`).** (a): every stage after `plan` that may write requirements gets, while `plan` has no `exits` row, the same conditional `expectations`/`checks` leaves and the told-at-entry `context.py` line as `tests` (PQ5, PQ50), with its test rows; drafted in the next round of part 2.

## Seams

- Part 1 owns PG1-PG37 (and PG3a); part 2 owns the passages for Q3-Q11. A gap one part finds in the other's passage is a passage marked "applies after <part> <passage>".
- R9 and R10 add fields that part 2's C2-8 fixture and C4-7 runs read: part 2 cites them by the field names above and defines none of its own.
- The five-projects and L-14 drafts stay frozen at the Architect (L-153, L-152).

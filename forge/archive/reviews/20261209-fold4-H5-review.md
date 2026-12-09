# Review: fold round 4 group H5 (B11 part4b-3, B14 part5), draft r0 with the Lead's section 6 rulings (critic t-9974JGZ, 09.12.2026, node L-203HOU)

Draft: forge/specs/drafts/20261209-fold4-H5-draft.md at 495fac8. Applied tree: scratchpad/h5-lead-2 (it is 495fac8 plus P4H5-1..-9 and nothing else; the specs diff shows only part4b-3, part5, part6, part9).

## Verdict lines
- H5 fold (P4H5-1..-9): blocker -- one rule stands twice after the apply: B19 leaves B14's `amended by:` line but keeps the sentence "B14 rule 3 with C1-5 stays the ONE home of H9's rollback refusal". B14 rule 3 already says that ("this is the one home of the rollback refusal; B19 points here"). Finding 1. failure_class: capability.
- Rules kept once (B11, B14, B12, B15, B18, B19, B21): fit apart from F1. Every removed clause has one home after the apply (spot-checks S1-S4).
- Nothing new: fit -- P4H5-2 and -3 copy the amenders' words exactly; P4H5-1 is a pointer that names subjects and restates no rule.
- Lead's rulings Q1, Q2, Q3, Q5 (a): fit. Q4 (a): fit_with_fixes -- D-4's `open` field is a real home for B14 rule 1 only. Rule 5's lag and Q3's door words have no home (F3).
- one road / VARIETY / factory node: none -- the draft only moves text between forge cards; no language, project or factory path is read (I agree with draft section 1).
- tests: n/a -- a review of spec text.
- probe: none -- a plan/text gate with no new behaviour and no runner with `--root`.
- class completeness: walked every line (amends, Delivers, owns, deps, edges, keys, test, rows, cut line) of the four leaving amenders: B15 off B11; B21 off B11; B18 off B14; B19 off B14. Also walked the neighbours in the same parts: part9 sections 1, 5, 6; part5 section 5; part6 section 5. Siblings: F1 (B19 amends) and F2 (B19 deps) are the same class, a clause naming the target left in a card that leaves its line. The readers in F4 are that class in prose. B18 is clean (S3).

## Findings

**F1 (blocks the merge)** part9, B19 amends, the last sentence. After P4H5-6, B19 leaves B14's line (section 3a). Yet its amends still states the one-home rule, which stands in B14 rule 3 ("C1-5's ONE RULE FOR THE MAIN CHECKOUT (... this is the one home of the rollback refusal; B19 points here)"). The rule then stands twice. This breaks the round 3 Lesson: "one that leaves has no clause naming the target left anywhere (amends, Delivers, deps)". The draft kept the sentence on purpose (section 4: "it cites B14 rule 3's own statement and adds no rule"). A sentence that repeats another card's statement is exactly the restatement class. B19's pointer survives without it: the H9 paragraph ("carried by POINTER at B14 rule 3 with C1-5 ...") stays. The W-253 cut line does not list this sentence among the mentions read with it. Fix: add a passage **P4H5-10** in part9, B19 amends. Old: « B14 rule 3 with C1-5 stays the ONE home of H9's rollback refusal (part 5).» (leading space included; it counts 1 at 495fac8 and 1 in the applied tree, followed by the newline before "- Delivers") New: «». Also update the 3a "Kept in B19" list and section 4's line "B19's "ONE home ..." sentence stays".

**F2 (does not block)** part9, B19 deps. The entry "B14 (rules 3 and 5)" depends on rule 5 only because of the clause that P4H5-3/-6 fold away. After the apply B19 writes nothing in rule 5; rule 5 lists B19's refusals. Rule 3 still holds, for the cut wrapper clause kept under Q2 (a). Fix, a passage **P4H5-11** in part9, B19 deps. Old: «B14 (rules 3 and 5)» (1 in each tree) New: «B14 (rule 3)». Also update the 3a line "deps "B14 (rules 3 and 5)"".

**F3 (does not block the apply; settle at acceptance, No tails)** draft section 6, Q4 (and Q3). D-4's `open` in forge/owner-words.yaml, verbatim: "the amendment of B14 rule 1, B18 (e), the B2 event list and the COORDINATOR line on hooks writing journal lines, drafted by a designer and read by a critic as a plan; executor: Lead (wl-23, wl-8)". That field holds rule 1 by name, with an executor, so it is a real home for rule 1. It is also the only carrier: the wl-23 work-list record L-9 is `done` (08fa16f); no open, in_work or held record names B14; `words.py` has only check/show/resolve/add, so no command lists `open` fields. The field names neither B14 rule 5 nor the code's door words:
- Rule 5 lacks "id-issuing add (worklist.py, words.py)" and "an id given to words.py add". These come from the ids work (W-390, D-43; forge/specs/20261208-parallel-sessions-ids-draft.md), not from D-4.
- Q3's door words "(door: the pre-push line names it)" in `session_start.py::REFUSED` stand in no card.

Q4's "(B14 rule 1 named there)" covers half of "rules 1 and 5", and Q3's "for the Lead (with Q4)" inherits the gap. Fix in section 6, Old: «that rewrite is D-4's open item (B14 rule 1 named there).» New: «rule 1 is D-4's open item (named there, executor Lead); rule 5's two phrases (from the W-390/D-43 ids work) and Q3's door words go to one work-list record written by the Lead through `worklist.py add` at this acceptance (owner: Lead).» I propose the node; the Lead opens it.

**F4 (does not block; the Lead's reader pass, as in rounds 2-3)** Draft 3c lists these readers, but section 6 gives them no ruling and no executor. After the apply, part9 states that it changes B14 lines it no longer changes:
- part9 section 5. Old: «; B14 (rule 3 wrapper clause, rule 3 push line case FH-6064, rule 5 refused-here line; rule 6 and section 1 unchanged)» New: «; B14 (rule 3 wrapper clause; rule 6 and section 1 unchanged)».
- part9 section 6. Old: «B19 (the wrapper clause in the hook holding B14 rule 3, the refused-here words)» New: «B19 (the wrapper clause in the hook holding B14 rule 3)».
- part9 B21 Delivers. Old: «WORK-LIST RECORDS (B11; nothing built now)» New: «WORK-LIST RECORDS (B11; written: L-23..L-27)». Measured: forge/worklist.yaml lines 24-28 hold L-23..L-27, one per marker; negative control `FH-9999ZZ` gives 0.

Each Old counts 1 in the applied tree. Fix: add a line to section 6 ("3c: reader pass after the apply, Lead") or apply these three as passages.

## Seam and class notes
- HEAD moved during this review (495fac8 -> b704a4f: H3 review, lead pass, part5/part6 A-card edits). All nine Olds count 1 at both commits, so the H5 seam holds on the new HEAD.
- Q2 (a) is consistent with "every rule once". The cut wrapper clause holds no live rule (W-253, D-31) and stands nowhere else. It is the one named exception to the Lesson, and 3a records it. The cut line says it "leaves the card"; removing its text belongs to B19's own cleanup or its move to the archive, not to this fold.

## Spot-checks
- S1 B11 (amenders B12, B14 stay; B15, B21 leave). B11 gains only the P4H5-1 pointer; no B11 sentence is lost (character diff: one insert, +112 B). B12's clause "B11's `marketplace.json` gains the row `cost-band` ..." stays, and B11 Delivers (4) keeps "B12 adds its row" (Q5 (a), round 1 F3 r1). B14's B11 clause is unchanged.
- S2 B15 after the apply. Its amends line no longer names B11. Positive control: the same grep hits B11 on five other B15 lines (ROW FORM `topic`, check list, `late` records, F120 line), all reads of B11's data. The rule stays once: "where: card ids, `L-<n>`" counts 1 over the 18 live parts.
- S3 B21 and B18. B21's amends no longer names B11. Its Delivers holds the records rule; its "(B11's limit; each fits)" and "B11's own road" cite B11 and are not the moved clause. B18 keeps "Not changed: ... B14's id issue and session rules" (B17's "NOT amended" precedent, no rule), (e) "B14 rule 1" (inside D-4's open "B18 (e)"), deps, and carry rows FH-6064/6065. These are citations: clean.
- S4 Key phrases over the 18 live parts (applied tree): "workers lacked unpushed commits" 1 (part5; was 1 in part9); "local-only history, or of a history holding" 1 (part5); "Parallel sessions (the holder" 1 (control at HEAD 0); "the B14 case (pointer" 0; "refused-here words inside" 0; "may cite `L-<n>`" 0; "five records (written by" 0. "FH-6064" 2 (B14 rule 3 plus B18's carry row, which the brief keeps). "push before a worktree launch" 2 (rule 3 plus part5 section 5 index).
- S5 P4H5-3 against the code. `REFUSED` in session_start.py ends with B19's words in the same place, followed by "(door: the pre-push line names it)". Q3 (a) leaves the door out of the card; F3 gives it a home.
- S6 B14 rule 1 lags the code, measured. journal.py `vet_launch` refuses a `dispatch` of a task that is not prepared ("prepare it first (python -B forge/tools/dispatch.py new ...)"). dispatch.py `prepared` issues the id through `journal.issue` and writes `prepare`.

## Trail
- Read: header c9.hdr; round 4 brief (whole); round 1 brief sections "What a fold is" to "Open"; round 2 and round 3 Lessons; the draft (whole); in the applied tree, B11 (part4b-3:33-40), B14 (part5:47-63), B18/B19 (part9:51-84) and B21's B11 lines; B12 amends (part4b-4); D-4 (yaml load, every field); session_start.py:598-606; journal.py:570-600; dispatch.py `prepare`/`issue` lines; words.py subcommands.
- `diff -rq` checkout vs h5-lead-2: only the four parts and one journal differ. `git diff --word-diff=porcelain` on part6 and part9: exactly the six removals P4H5-4..-9. The part5 word diff shows P4H5-2 and -3. A character diff on part4b-3 shows one insert.
- The Olds script (draft from 495fac8): `495fac86 P4H5-1:1 ... P4H5-9:1` and `b704a4fa P4H5-1:1 ... P4H5-9:1`.
- `python -B forge/tools/refs.py check` in h5-lead-2: `refs: green`, exit 0.
- Work-list query of open/in_work/held records for B14|W-390|id-issuing|refused here|rule 5: L-99 and L-158 only, neither about B14. L-158 matching "W-390" is the positive control.
- Fix Olds F1, F2, F4: each counts 1 at 495fac8 (t-9974JGZ-1 archive) and in h5-lead-2.

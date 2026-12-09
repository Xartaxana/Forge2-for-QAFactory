# Gate journal readers draft (L-192JGZ), plan gate -- critic t-9862JGZ (09.12.2026)

Under review: `forge/specs/20261209-gate-journal-readers-draft.md` at 0f5557a (39990 B). Plan gate: no tree, no new code.

## Verdict lines

- draft overall: blocker -- 3 blocking findings (1, 2, 3); each fix is a short Old/New; failure_class: capability
- GJR-1..GJR-5 (frame): blocker -- finding 1 (X7 row reads the "latest `launches` row" while C3-3 reads the latest performer-kind row); finding 3 (frame 2f attempt count stays on journal events)
- GJR-6..GJR-9 (C3-1): fit_with_fixes -- finding 4 (GJR-7 claims more than the body enforces), finding 7 (`kind="performer"` reuses a real A1 kind)
- GJR-10..GJR-16 (C3-3): fit -- every predicate reads `record.launched`; K19 and the test row are sound (but see finding 1, whose fix goes in GJR-5)
- GJR-17..GJR-21 (C3-4): blocker -- finding 2 (the missing log fails closed only "after a launch of the group", and no carrier is named for that)
- GJR-22 (C3-6): fit
- GJR-23..GJR-26 (C4-1): fit -- the row is written before `launch_line`; the busy and unreadable roads are named
- GJR-27..GJR-29 (C4-2): fit -- meets the Q2 (a) edge: `critic.py` writes its row before its launch line (one fix suggested under finding 1)
- GJR-30 (C4-4): fit
- GJR-31..GJR-33 (C4-5): fit_with_fixes -- finding 6 (the journal `observe` event has no reader left), finding 9 (the gap mark that cannot be made has no named residual)
- GJR-34, GJR-35 (A16): fit -- the log absent, unreadable or gap-marked goes to the snapshot road with no condition (this is the form GJR-17 should have)
- GJR-36 (A26): fit
- Head, facts, sections 4-5: fit_with_fixes -- findings 5 and 8
- fork Q1 (a): fit_with_fixes -- the ruling holds once finding 2 is fixed (Q1 edge)
- fork Q2 (a): fit
- fork Q3 / S14: fit -- named in the Head ruling, section 4 S14 and Q3 (non-goal: judged only that it is named); Q3's option (a) text, "with its own node", is out of date against the ruling "S14 joins this node". The fix round rewrites Q3.
- one road (Q12): fit -- one writer (`note_launch`) with two callers, each of which starts launches; one reader (`launched`); the agent-led path is an ordinary condition (no launch, no row), not an exclusion
- factory node (`project differs:` / `free agent:`): fit -- both answers present (section 1)
- VARIETY (Q10): fit_with_fixes -- unknown or absent values take named defaults (X7 default printed, exit 2 on an unreadable record); finding 2 is the one silent hole
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- findings 1 and 2 are two texts of one rule that disagree. I found no second reader or writer: grep `note_launch|launched\(|LCH-|observe-` over the parts and drafts finds only this draft.
- CODE QUALITY: fit_with_fixes -- finding 7
- lightness (W-418JGZ): every new field has a gate reader (kind, agent and role: `launched`; `knowledge_given`: X7). The new log and the gap mark are what the Q1 (a) edge needs. No-reader items: the critic row's `knowledge_given` (finding 1) and the kept journal `observe` event (finding 6).
- probe: none -- plan gate, no new behaviour in a tree
- class completeness: walked the draft's section 4 S1-S14 against re-walk 2 J1-J11. J10 = S1-S4, S10 (applied); J7 pass match = S14 (named). J1, J2, J4, J6 and J8 are launcher moves with no gate effect. J5 (`stand_wait`), J7's second half (A28 `refusal_relaunch_max`) and J9 (X5 `at`, L-161JGZ) are missing from the S-table (finding 8). One fact sibling is unfixed: the attempt id (finding 3).

## Findings

1. **blocks merge: yes. GJR-5 vs GJR-12: two different X7 inputs.** Frame (GJR-5): X7 reads "the `knowledge_given` list of the stage and group's latest `launches` row". C3-3 (GJR-12) and small choice 5: the latest row of kind `performer` (`launched(story, None, "performer", stage, group)`, which excludes critic and conductor rows). Scenario: group A has performer LCH-2 (`[KN-1]`). The performer then runs `knowledge.py add` KN-5. The stage goes to `no_move`, and the conductor launches as LCH-3, with no field (GJR-2). A pass resumes the refused exit (frame 2a `no_move`). By the frame text, X7 sees a row with no field and takes the default, the applicable set at exit. That set includes KN-5, so X7 owes a debt for an entry the performer was never given (against A26 EXIT (2): "a launch never owes for another"). By the C3-3 text, X7 reads LCH-2: `[KN-1]` only. Fix: GJR-5 New: «(the `knowledge_given` list of the stage and group's latest `launches` row, 2a)» -> «(the `knowledge_given` list of the stage and group's latest performer-kind `launches` row, read by `record.launched`, C3-1)». Lightness follow-on (not blocking): after this fix no gate reads a critic row's `knowledge_given`. Drop it in GJR-27 («and the context's `knowledge_given:` ids» out) and in GJR-2 («absent only on a launch with no `context.py` context, the conductor's» -> «absent on a critic's and the conductor's»), and K17's example then names a performer launch.

2. **blocks merge: yes. GJR-17 (also GJR-20, GJR-21): the missing log fails closed only conditionally, against the Q1 (a) edge.** The edge: missing -> snapshot vs now. GJR-17 says "the log absent **after a launch of the group**". (a) It names no carrier for that condition. `world.py` would need either the journal `launch` event, which reopens D-41, or the `launches` row, which makes `world.py` a reader that GJR-2/AR-22 does not list. (b) It names no output for the other branch. Scenario: the journal is unreadable and the builder reads "after a launch" from it. A group whose hook lines were all lost then gets the set from zero lines: `compared`, nothing unreferenced, X3 met over changed files. GJR-34 already writes the unconditional form for A16. Fix: in GJR-17 New «the log absent after a launch of the group, unreadable,» -> «the log absent, unreadable,» (a missing snapshot keeps C3-4's `unknown: no snapshot` edge). In GJR-20 K5 «the log absent after a launch of A» -> «the log absent». In GJR-21 «absent after a launch» -> «absent». Cost: an agent with no tool call errs toward a debt. This is the edge's own direction.

3. **blocks merge: yes (class), unless the Lead names an exit with an executor. Frame 2f attempt n is still a fact computed from the journal.** Section 4 S7 sets aside "attempt n '1 + the earlier `launch` events'" as a launcher move. But `FACTORY_ATTEMPT` lands on `runs` and `evidence` rows, and G6.2 reads it (A9: "an attempt's build on a variant is its latest measured row there"; C3-3 `pending`: "that run's `attempt` and build"). If the journal is absent or unreadable, every relaunch counts n = 1, the attempts merge, and G6.2's "unequal to its attempt's build" compares across launches. Nothing names that silent restart (VARIETY). After this node the record holds one row per launch per stage and group, written before the launch line and in every mode: the same count with no new field. Fix, one new passage, frame 2f. Old: «n = 1 + the earlier `launch` events of the same story, stage and group» (1 hit at HEAD). New: «n = 1 + the earlier `launches` rows of the same story, stage and group (2a, counted before this launch's own row; never the journal, D-41)». Then move S7's attempt item into the "applied" rows.

4. **blocks merge: no. GJR-7: "(a launch's own record row, which no performer can add".** The body refuses only the CLI `add`, `revise` and `stale` (GJR-3). `note_launch` is a library function that a performer's shell can import, as N6 warns about a forged env in that same paragraph. Section 1's residual list names a forged env and a forged journal event, but not this. Fix: «which no performer can add» -> «a performer's `add` of it refused; a direct library call is N6's residual, as a forged env». Add that residual to section 1's Direction of error line.

5. **blocks merge: no. Head premises that do not reproduce.** (a) "Each New keeps its Old's words": 22 of 36 News do not contain their Old (critic's script, trail t1). Order independence holds anyway, because the 36 Olds are pairwise disjoint (t2). (b) "Every Old here is disjoint from every XR Old": GJR-1 and XR1 share `` `exits` `` (spans 15580-15619 and 15612-15646 of the frame), and GJR-14 sits inside XR13. Both orders apply once each (t2), so the edge's aim holds and only the sentence is false. Fix: «Each New keeps its Old's words, so ...» -> «The Olds are pairwise disjoint (critic t-9862JGZ script), so ...». Name GJR-1/XR1 next to the GJR-14 note. (c) f9 "`factory/` holds only `RULES.md`": `git ls-files factory` also lists `factory/data/secret-patterns.yaml`. "No code" still holds.

6. **blocks merge: no (lightness). The journal `observe` event has no reader after the move.** Small choice 9 keeps it for "dashboard, A1 drift, `price.py`". C4-6's dashboard figures read `launch` and `docs_given` fields, not `observe`. `price.py` reads only `launch` events (`journal_launches`). A1's `drift_read_factor` names no `observe` carrier. So the hook writes two stores for one fact, and the second has no reader. That is the same reasoning small choice 2 used to drop `attempt`. Fix: name the reader with its carrier, or drop the `observe` kind (C4-6 kinds, C4-5 `observe.py`, part3 section 4's 2f note).

7. **blocks merge: no. GJR-6: `launched(..., kind)` reuses A1's real kind `performer` to mean "any kind but `critic` and `conductor`".** It also reuses `group=None` as "any", while `group_checks` reads `None` as "the one group". So a caller cannot ask for kind `performer` itself, and a one-group gate at a stage that also has labelled groups matches the other groups' rows. Fix: a token that is not an A1 kind (for example `kind="worker"` defined as the set), and `group` with an explicit "any" sentinel kept apart from the one group.

8. **blocks merge: no. Section 4 is missing three journal readers that re-walk 2 lists.** J5 A29 `stand_wait_s` (`stand_wait` events), J7's second half (A28 `refusal_relaunch_max` over the refusal trail), and J9 (C3-1 `permitted` "the `seq` the hook journaled for a path write", owned by L-161JGZ / X5 draft). Fix: add them to S7 (launcher moves) and a row J9 -> L-161JGZ. Also section 5's blind-spot line "`launches` ... 0 hits outside this draft" is false: `` `launches` `` already names a measurement figure (journal `launch` events) in part7 (THIN pair, DELTAS) and part2b. Answer them: unchanged, another carrier.

9. **blocks merge: no. GJR-18: `note` not written -> gap mark by exclusive create.** When the folder cannot be written, the gap mark fails too: the log stays short with no mark, and the set is fail-open. Fix: name it as a residual (hook verdict `note` naming both failures), or give `world.py snapshot` the creation of the gap-mark-capable folder.

## Seam and class notes

- X5 seam: the carrier form is the same (one library writer, never revised or staled, not required); XR2's row type sits after permission and GJR-2's after reason verdict. The X5 draft is being changed in the working tree (t-9859JGZ). I ran the check against both its HEAD and working copies with the same result, so it must be re-run when XR lands.
- RW2: no overlap with any RW2 Old; all 117 passages (GJR, XR, RW2) apply in forward, reverse and two random orders (t2).
- refs: the 36 passages applied to an exported HEAD give `refs: green`, the same as the base (t3). Every New stays on one line, so the `line_ok` line pins do not move.

## Spot-checks

- Old-once (36): one hit each at HEAD, frame 5 / part3 17 / part3b 11 / part4-2 2 / part6 1. f1 reproduced.
- f2 reproduced: C4-2 "fresh launch via `host_adapter` with the launch env marking a critic launch".
- C4-2 defines no exit code and no busy road, so `launch deferred` (exit 3) is new. GJR-23 carries it into C4-1's chain. Acceptable.
- A26/A36 own-launch scope: explore rows carry `group: explore` (part4-3), so the latest performer-kind row of that group is its own launch. GJR-36 holds.
- Negative "no `observe` reader in measure/": grep `observe` over `measure/tools/*.py` gives 0. Positive control, same shape: `journal` over price.py gives 6 lines.
- D-41: kind `decision`, scope `factory`, by the architect; cited as a decision.

## Trail

- Read: the draft; D-41; frame 2a, 2f, section 3; part3 C3-1, C3-3, C3-4, C3-6, section 4; part3b C4-1, C4-2, C4-4, C4-5, C4-6; part4 A1; part4-2 A9, A16; part4-3 A36; part6 A26; part7; X5 draft XR1, XR2, XR13; re-walk 2 Head, Q7, J1-J11; `forge/refs.json`.
- t1 `scratchpad/t-9862JGZ-1/oldonce.py` (Olds against `git show HEAD:<part>`): 36 lines `old_hits=1 all_parts=1`; 22 lines `new_keeps_old=False`.
- t2 `disjoint.py` / `disjoint2.py` (X5 HEAD copy): `parsed 36 20 61`; `GJR not-once: []` `XR not-once: []` `RW2 not-once: []`; `OVERLAP GJR-1 XR1 frame (15580, 15619) (15612, 15646)`; `OVERLAP GJR-14 XR13 part3 (57032, 57110) (56950, 57110)`; both orders `[True, True]`; trials 0-3 `bad: []`.
- t3 `git archive HEAD` into `scratchpad/t-9862JGZ-1/{base,tree}`, `apply.py tree` -> `applied 36`; `refs.py --root <base|tree> check` -> `refs: green` both.
- `git rev-parse origin/main`: `fatal: Needed a single revision` (no remote ref). The base for the parts is HEAD 0f5557a; the last change to any of them is 4c6d867.

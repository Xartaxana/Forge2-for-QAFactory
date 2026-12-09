# Re-review: tests-row gaps draft r1 (L-181JGZ, L-182JGZ) -- critic t-9845JGZ, plan gate

Reviewed: forge/specs/20261209-tests-row-gaps-draft.md r1 (36134 B, HEAD dca5e434) against verdict forge/specs/reviews/20261209-tests-row-gaps-review.md (t-9843JGZ). Fix diff 45395a12..dca5e434. Lead rulings r1, r2 and TC-2's K10 are not re-opened.

## Verdict lines

- draft r1 (whole): blocker (unfit) -- 2 blocking findings (N1, N2); failure_class: capability (both)
- finding 1 (K10 collision): fixed -- TR12 takes K11 on AC10's New tail, TR13 cites K11; no new defect
- finding 2 (TR5 order): fixed -- "TR5 after TC-2 AC5" in TR5, Head, s9; no new defect
- finding 3 (TR18, frame 2a): fixed -- TR18 dropped, J3/J5 seams, TR19-TR21, TR23; the fix opened N1 (TR21), N3 (TR23), N4 (TR19, TR23)
- finding 4 (group join): fixed -- the join named (TR10, TR22), D1 scope (TR21), K12 CHK-5 (TR8); the fix opened N2
- finding 5 (`accept_target` carrier): fixed -- TR24, TR25, TR14, TR7 agree (default `report`, scalar no default of the doc id); no new defect
- finding 6 (streams): fixed -- C4-1's stream named; C3-1's stream has no card passage (part of N2)
- findings 7, 8, 9, 10: fixed -- `knowledge.py` in TR10; `<id>.md` with no label (TR11, TR12, s1, s4); `product` analog; TR6's K10 cut first
- each Old once in its base: fit -- 24 Olds counted; TR19 other holder TQ-1 TQ21 (L-180JGZ `state: dropped`), TR21 p1a, TR22 prestart part2, TR23 p2a1, TR24 p1b, TR25 p1c (all applied, News in the parts); TR20 in no draft
- one road (Q12): fit -- one join, one doc-id carrier, one D1 road, if N2 is fixed
- VARIETY (Q10): fit_with_fixes -- every unknown has a default (none due -> met; no label -> one group; unset -> `report`); N1 turns "no round row" into a pass
- factory node: fit -- answers per card unchanged
- tests (Q5): fit -- refused-not-no_move (s6, C3-5 K11), K12 group join (TR8, TR9), accept_target {set, unset, scalar only} (TR7, TR25) present
- DUPLICATION AND CONSISTENCY: blocker via N2 (a second check-to-group join in `context.py`) and N1 (`doc_seen`'s "one text" left old)
- CODE QUALITY: none found -- plan gate, no code
- class completeness: walked the D1 text holders (frame 3, C3-3 `doc_seen`), the readers of `check_group` (frame 2a F42: `context.py`, `run_stage.py`; TC-1a TA8, TC-1b J3), the `no_move` row and C4-1 K2, every unapplied Old touching TR5-TR25 spans
- probe: none -- plan gate, no new behaviour in code

## Findings

N1. **TR21 makes "no critic read it" a pass** (blocking; frame 3 D1, frame 2c ORDER; C3-3 `doc_seen`). TR21 narrows the sha clause by occurrence: "for each due document a critic has read (a `critic_findings` round row with its `doc_sha256`) ... (a document no critic read ...: presence only)". Input: group B enters `in_critic` with no manual check (nothing due), a finding sends a fix round, the performer walks CHK-7 by hand and writes `manual_pass_report-B.md` with its row; rounds spent -> `to_report`. Output: B's after_critic D1 finds the owed report present, no round row with its sha -> presence only -> met; G5.P attaches a report no critic read. Today's D1 gives a debt there (no `doc_sha256` to equal). This contradicts the draft's own s1 ("never `met` on a file not hashed at the check"). Sibling in the same chain: C3-3 `doc_seen` declares "frame 3 D1, one text" with the old wording, and no passage edits it -- two texts after apply. Fix: narrow by data -- "each due document whose `when` stage has a critic (C3-2 `critic` not `none`; `understanding` presence only)"; edit `doc_seen`'s text in the same passage set (C3-3 stream); add a K12 row {owed report present, no G4 round reading it -> debt}. TR23 keeps the presence half only, as it already says.

N2. **`record.group_checks` has no home card and `context.py` keeps its own join** (blocking; TR22, TR10, s5, Apply; AR one form per meaning, A22). (a) The function lives only in TR10, TR12, TR22 and s5/s6; no passage edits C3-1 Delivers or keys. Readers there are declared as "Library `permitted(...)`: the one reader of `permissions`", and Apply lists part3 without C3-1. After apply, no card gives its signature, unknown-group return or key, and the `test_record.py` row has no key. (b) TR22 says "the group of a check is read through one function", but s7 leaves `context.py` "through TC-1b's seam", and s5 says TC-1b "may call it". `context.py --group` already gives a group its rows by `check_group` (F42 (a); TC-1a TA8, TC-1b J3 in words). Failure: the two joins diverge on an unlabelled or revised expectation, so A's context holds CHK-5 while `group_checks` owes the report to B -> B is refused for a pass it never saw. Fix: a C3-1 passage (Library `group_checks(story, group)`, live expectation, none -> the one group; a C3-1 key) and `context.py` named as a caller in C3-2's stream (it is already in that stream's owns).

N3. **TR23 names no door to "C3-3's D1 predicate"** (non-blocking; C4-1 `open`, C3-3 Delivers). `exit_check.py` takes only `--when exit|after_critic` over a closed predicate list. Calling after_critic at `open` also runs G4.5, which is unmet before the critic. Without a door the C4-1 builder re-implements presence. Fix: C3-3's stream declares the presence half of D1 as a callable or flag in its Delivers (TR8's stream).

N4. **"never `no_move`" absolute** (non-blocking; TR19, TR23 vs frame 2a `no_move` "repeated refusal", C4-1 K2). After a third identical refusal, K2 sends a story to `no_move`, and TR19 forbids it. Fix: "never `no_move` as a state the data lacks; a repeated refusal as C4-1 K2".

N5. **TR15 vs PATHRES-1 PR-P31 order unnamed** (non-blocking; Head apply order). This seam is new since r0: PR-P31's Old «at G3/G6 the document file at its `delivery` row's `path` and its facts» is a prefix of TR15's Old. Simulated: TR15 then PR-P31 -> 1, 1; PR-P31 first -> TR15 0. Fix: the Head says "TR15 before PATHRES-1 PR-P31" (executor: this draft's next round). TR15 itself was not re-reviewed.

N6. **s9 holder line wrong** (non-blocking; s9 "Olds also in applied drafts"). It says TR19, TR20 are in p1a and TR20 is in TQ21. Measured: TR19 is only in TQ-1 (2 hits), TR20 is in no draft, TR21 is in p1a. No apply risk. Fix the line.

## Seam and class notes

- AC5 -> TR5 and AC10 -> TR12 -> TR13 -> AC11 simulated on a copy of part3: every Old found once, C3-5 holds one `K10 ` and one `K11 `, and the cell reads `delivery, runs, findings, cases`. The reverse order gives Old counts of 0 (a loud failure, not a silent one).
- TR23 vs TC-1a TA10: adjacent. TA10's New ends "nothing to launch -> on return `exit_check --when exit`;", so TR23's Old survives in either order (unnamed in s9, harmless).
- TR20 vs stops-free-words: adjacent at `ask.py`, survives. TR25 vs gate-rules-knowledge: adjacent, survives.
- Key claims: C3-2 K9 is TC-1a's (TA8), so K10/K11 here do not collide. Positive control: the same grep found `C3-2 K9` in TC-1a.

## Spot-checks

- 24 Olds: `olds.py` counts each Old once in its base (TR2 in TA7's New, TR12 in AC10's New). Control: TR1 counted 1 in part3 by the same call.
- Applied holders: `hold.py` and `hold2.py` find each holder's New quoted segment in the parts (True for p1a D1, p2a1, p1c, prestart part2). The p1b row's cells 1-4 equal part3 line `accept_target`, with later cells edited since.
- TQ-1 status: worklist L-180JGZ `state: dropped`, reason "superseded by TC-1".
- `doc_seen` text: part3 C3-3 Delivers, read whole ("frame 3 D1, one text: ...").
- The `context.py` group join: part3 C3-2 (`context.py --story --stage [--group]`), F42 (a) "a typed field + W1 reader (`context.py`, `run_stage.py`)".

## Trail

- Read: the verdict, the draft r1 whole; TC-2 AC5, AC10, AC11, head and s9; frame 2a states, the `check_group` row, D1; part3 C3-1 Delivers head, C3-2 rows and the `context.py` line, C3-3 `doc_seen`, C3-6 header and K1; part3b C4-1 `open`, K2; TC-1a TA10; PATHRES-1 PR-P31; worklist L-180JGZ, L-184JGZ.
- Scripts in /tmp/claude-0/s/162320899550/scratchpad/t-9845JGZ-1: `olds.py`, `hold.py`, `hold2.py`, `rev.py` (other drafts' Olds overlapping TR spans; spurious `x` hits from SF's example ignored), plus inline apply simulations (outputs above).
- DoD: `python -B forge/tools/refs.py check` after writing (output in the hand-back).

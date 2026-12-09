# Re-walk 2 fixes draft (t-9856JGZ, r0 at 0f5557a), plan gate -- critic t-9861JGZ

verdict: blocker -- 1 blocking finding (F1, failure_class: recon), 6 fix-before-apply (F2-F7). Q1 (a)'s reading of D-41 holds. The Lead's rulings Q1-Q5 stand. F1 adds a link to D-51HOU that Q2 lacks; it does not overturn Q2.

## Verdict lines (one per re-walk finding)

- review 1 F1 (SF2, SF6, SF9a, SF11b not applied): fixed outside this draft at 44af5cb. At HEAD "one rule for every question" 1 hit in part3b, `| G1.5 ` 1 hit in the frame, `q-sources.md` 1 hit in part3.
- review 1 F2 (A19 "for no runner only"): fixed -- RW2-26 and RW2-27. Their list matches C4-1 Delivers word for word (no route, host profile, `launch` not PROVED, capability).
- review 2 F1 (A29 claims vs C4-1 `open`): fit_with_fixes. Parts (a) and (b) are fixed by RW2-1, RW2-4 and RW2-5. Part (c) is fixed by RW2-12, and Q1 (a) holds (Spot-checks). Residuals: F1 (D-51HOU), F2 (cut), F3 (twin carrier, 3rd rung), F4 (unknown `kind`).
- review 2 F2 (NO TEST BASE only at the plan stop): fixed -- RW2-21, RW2-22, RW2-23, RW2-25. Q3 (a) stands: a granted root is already her word, and product files are still asked about (RW2-25).
- review 3 F1 (re-check after a cut off the delivery launch): fixed -- RW2-10, RW2-14, RW2-15, RW2-18, RW2-19.
- review 4 N1 (route-`none` receipts and told states): fit_with_fixes -- RW2-11, RW2-16, RW2-18. Open: the no-`--follows` world (F7).
- review 4 N2 ("same bug" content): fixed -- RW2-24. Q4 (a) stands: no code reads the join.
- review 4 N3 (A29 "whole-stand"): fixed -- RW2-3, and the sibling RW2-2.
- apply-coherence F6 / OB re-review F29 (draft passage ids): fit_with_fixes -- RW2-28..RW2-54 fix 34 sites. RF1r and PN1r are missed (F5).
- OB re-review F28 (pinned gate count): fixed -- RW2-9 and RW2-55..RW2-61. The frame holds 42 rows (X 7, G 30, OB 1, D 3, W 1), measured. After apply, parts 5, 6, 7, 8 and 10 say 42/47, and part 9 says "untouched". 50 - 47 = 3 slots, as RW2-57 says.
- edges: every Old found exactly once at HEAD (61/61). Disjoint from XR1-XR20, GJR-1..GJR-36 and also SL-1..SL-33 (the slimming draft): no span overlaps, and every count is unchanged after applying in either order (Trail).
- Q1 (a), the Lead's question: fit -- see Spot-checks. One wording fix is in F6.
- one road: fit -- route `none` takes the delivery launch's receipt step (RW2-11), and A1's ladder applies to every launch kind (RW2-6). No exclusion is added.
- factory node: fit -- section 1 gives `project differs:` / `free agent:` for C4-1, A29, C2-3/A2, C2-5 and A19. None is worse than a free agent.
- VARIETY: fit_with_fixes -- the unknown-`kind` default appears only in section 1 (F4).
- class completeness: fit_with_fixes -- for the D-41 class, J1-J11 omit the facts readers and the attempt count (F6). For the passage-id class, two ids are missed (F5). The pinned-count class is complete: the hits left at part3b C4-12 "ratchet" and part5 Revision are dated history (small choice 4).
- duplication and consistency: fit_with_fixes -- RW2-12 restates A29 and D-51HOU more narrowly than either does (F1, F2). The tokenizer, refusal-text builder and path resolver are n/a (spec text).
- code quality: n/a -- spec passages only.
- tests (Q5, plan reading): fit_with_fixes -- every behaviour passage names an existing row and adds a cell (K17, the K15 cell, relaunch block, agent-led entry). No duplicate rows. Missing: an unknown-`kind` cell (F4) and a break-then-cut cell (F2).
- readers: fit -- `forge/board/plan.json`: no heading or key added (every New is inside one line). `forge/refs.json`: `refs.py --root <copy> check` on a copy with all 61 passages applied gives `refs: green`. `check_coverage.py`: headings unchanged. Pinned value 40/45 grepped on the base: 9 hits, 7 rewritten and 2 dated history. Stale base: `base 0f5557a is origin/main: no` -- origin/main d19be45 is an ancestor, HEAD is 0 behind, and the parts have not changed since 2ec31be.
- probe: none -- plan gate, no code or runner.

## Findings

F1 (blocks the apply; failure_class: recon; RW2-12, RW2-13, RW2-17, Q2). D-51HOU (decision, factory, architect, 09.12.2026) is the home of the counter the draft changes. Its (1) says: "case_returns_max counts AUTHOR LAUNCHES that named the case's chain (journal rows of kind cases whose relaunch block names it) ... A launch takes every open return of each case it names". The draft never cites it: 0 hits for D-51HOU, while the same grep finds D-41 8 times.
- Input: CASE-1's author is killed twice by the host, `case_returns_max` 2. Under D-51HOU the chain is spent and the case goes to G4.C as it stands. Under RW2-13 nothing is counted and the conductor seam opens. The two carriers give two outputs.
- Second gap, same rule. RW2-12 makes the relaunch name "the same cases and returns". A return R2 written during the killed launch is then left out (D-51HOU (1) and (5) say a launch takes every open return), so it costs one more counted launch.
- Fix in RW2-12 New: replace «its block naming the same cases and returns, never counted toward `case_returns_max`» with «its block naming the same cases and every open return of them (D-51HOU (1)), never counted toward `case_returns_max` (a broken launch is the host's, not the author's; amends D-51HOU (1))». Add the same citation to RW2-13 and Q2.
- Whether that amendment needs D-51HOU's owner (the Architect) is the Lead's decision. Q2 (a) itself is not contradicted.

F2 (fix before apply; RW2-12, RW2-13). Surface: the ways a `cases` launch can end.
- A29 says "The claim ends at the launch's return or cut". RW2-12's restatement, «its return or a `claim_broken` ends it», leaves out cut.
- RW2-13 («that returned ... one whose claim broke not») says nothing on whether a cut author launch counts.
- Input: the author is cut at its cap. C4-1 text read alone keeps the claim live, which is the stall of review 2 F1 (c) again, and the count is left to the builder.
- Fix: RW2-12 New «(a live `cases` claim of the group, A29 (a): its return, cut or `claim_broken` ends it;». RW2-13 New adds «, one cut counted (D-51HOU (1); A1's ladder beside it)». The other way is possible too if it is named.

F3 (fix before apply; Q2 carriers).
- (i) Twin carrier. C4-1 edges (part3b, line of `- edges`) still says a break or host timeout «is resumed as after a cut» and gives no repeat bound. Old «is resumed as after a cut: its relaunch first takes the resume check of `stopped`;» New «is resumed as after a cut: its relaunch first takes the resume check of `stopped`, and a repeat on the same work with no return between climbs A1's ladder (A29 (a));». The Old is found once and is disjoint from XR, GJR and SL.
- (ii) RW2-6 reuses the 3rd rung, but A1's `critical` options are about caps ("give N more" / "narrow to <ids>" / "skip ..."), and a break has no N. RW2-6 should say what the question names for breaks: what broke, how many times, and the options.
- (iii) `claim_broken: released` is her own door. Say whether it climbs the ladder; I recommend it does not.
- (iv) Say whether cuts and breaks on the same work share one count.

F4 (fix before apply; VARIETY; RW2-4). Section 1 says "a claim with no or unknown `kind` -> read as performer (counted, blocks)". No passage carries this: 0 hits in part8 and part3b, while the same grep finds it in the draft's section 1. Add to RW2-4 New: «; a claim with no or an unknown `kind` is read as a performer's (counted, the group running)». Add a K17 cell for it.

F5 (fix before apply; F6/F29 class). The t2 patterns miss the form `[A-Z]{2}\d[a-z]`, so "none in other parts" (f4) does not hold.
- part3 C3-1 K14: Old «the write keeps its permission (RF1r)» New «the write keeps its permission (C4-3 revocation)». RF1r is the rewalk-fixes draft's C4-3 revocation passage.
- part3b C4-9 test row: Old «| PN1r, P15;» New «| C4-9 edges, P15;». The c45-door draft says "PN1r rewritten as option (a): a C4-9 edge".
- Both Olds are found once and are disjoint from every draft.

F6 (fix before apply; D-41 class; section 5, Q1, contradiction 1).
- D-41's text speaks of "a fact of the story's state". The draft's "D-41 governs gates and facts" reaches wider than that. Facts items read journal *measurements*: A25 manual `wall_s` "read from the journal" (part5), A30's spend item (part8), A27's finding text (part7). The frame 2f `FACTORY_ATTEMPT` count is also a launcher read.
- None of them is in J1-J11. Add J12-J15, n/a (a measurement, or a launcher's move), and read Q1 as "gates and facts of the story's state".
- J2's carrier is D-51HOU (1); cite it.

F7 (fix before apply; RW2-11, review 4 N1). The no-`--follows` world has no stage list and no report stop (review 1 seam note). RW2-11 still pins `exit_check.py --stage report`. Input: a no-follows story where she opens the tracker at first need (C4-5 door 2). The builder then has to decide whether `exit_check` judges X5 on a stage the story does not have. Name it: either "with no stage list, `--stage report` all the same (X5 over the story's `delivery` rows)", or a door.

## Seam and class notes
- L-192JGZ: GJR-2 adds record `launches` rows, which are never revised, so they carry no liveness. J1 and J2 stay on A29 and the journal, as D-51HOU (1) says. GJR-4 rewrites 2f to "No reader at a gate", which agrees with Q1 (a).
- L-161JGZ: XR20 shares line 28 with RW2-16 and RW2-17, with no overlap. X5's reading of route-`none` rows after RW2-11 belongs to XR.
- D-52HOU slimming (SL-1..SL-33): same lines as RW2-10..RW2-20, no overlap. Cut 1 removes the author relaunch at delivery. RW2-15 names no such relaunch.
- Q6 and Q7 are ruled elsewhere and are not counted here.

## Spot-checks
- Q1 (a), D-41 read with its kind and scope: `decision`, factory, architect. Its text: "From the story record, never from the journal ... The journal line of the skip stays a measurement with no reader at a gate". What supports the reading:
  - D-47HOU paraphrases it: "D-41 holds that a gate reads the record and the journal has no reader at a gate".
  - C4-1 Delivers: `next` "computes each stage/group state from record + journal" (f6, read).
  - Frame 2f: `attempt` n is counted from earlier `launch` events by the launch code.
  - A29 (a): `claim` is a journal event (f5, read).
  - D-51HOU (1) writes the chain count as journal rows.
- Search for the brief's "a mover reads the record": `grep -i "mover[s]? read"` over owner-words, PRINCIPLES, BOOT, RULES and the frame gives 0 hits. Positive control: `grep -i mover` over owner-words gives 1 hit. Frame section 1 holds no journal invariant (2 mentions, both forge `logs/journal/`).
- f1 measured: 42 rows. f3: `gate_rules` ceiling 50. f9: L-192JGZ `"state": "open"`, read from its own record.
- Pinned counts after apply: the regex over all parts finds only part3b:219 and part5:4 (history).

## Trail
- Read: the draft whole; reviews 1-4 whole; apply-coherence F1-F7 heads; OB re-review 2 F17, F28, F29; D-41, D-47HOU, D-51HOU, D-52HOU, W-418JGZ; frame 2f and section 1 (grep); C4-1 lines Delivers, `open`, edges; A29 (a) and section 1 rows; A1 `cut`; A19 install step; the XR, GJR and SL heads; `forge/refs.json` (legacy rows).
- Scripts in /tmp/claude-0/s/162320899550/scratchpad/t-9861JGZ-1/:
  - `oldonce.py`: "passages 61", each `old_hits 1 ... new_hits 0`, "bad 0", no OVERLAP.
  - `disjoint.py`: SAMELINE only (RW2-10/11 with GJR-23/24; RW2-16/17 with XR20 and GJR-25; RW2-18..20 with GJR-26; RW2-54 with GJR-36), "61 20 36", "replace-form 61 56", no count change after apply in either order.
  - `slim.py`: "SL anchors 33", sameline only.
  - `ids.py`: after apply, the leftover forms are RF1r (part3) and PN1r (part3b).
  - `prop.py`: the F3/F5 Olds count 1, no overlap.
- `git archive HEAD` into the scratch `tree/`, the 61 passages applied ("applied 61"), `python -B forge/tools/refs.py --root <tree> check` -> `refs: green`.
- `git diff --stat 2ec31be HEAD` over the parts: none (owner-words only). `git fetch -q origin`: run once, which updated the remote refs only. `git rev-list --count HEAD..origin/main` -> 0.

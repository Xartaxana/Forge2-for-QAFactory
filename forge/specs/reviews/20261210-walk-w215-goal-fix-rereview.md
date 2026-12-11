# Critic re-review: fix round on review t-10051PKP (t-10052PKP, plan gate)

Reviewed: `git diff --word-diff ab810aec..d81a52d5` over part2, part3b, part4 (commit d81a52d touches only these three plus the verdict file). Verdict under fix: `20261210-walk-w215-goal-fix-review.md` findings 1-5. The Lead's choices: 1 by the proposed clause plus the K8 fixture and row item; 2 option (a); 3 as worded; 4 the C0-4 run-row clause taken out whole (fork Q3 now (b)); 5 as proposed.

## Verdict lines
- finding 1 (equal `unknown:` texts sum across harnesses): fixed: part3b C4-6 TURN UNIT gains "a value beginning `unknown:` is never summed across launches either ...: each such launch keeps its own figure and a total names their count"; K8 gains the fixture "two launches of harnesses A and B both `unknown: not in profile` -> two figures, the total naming 2 launches of unknown unit"; the test row item gains "two launches with the same `unknown:` text -> two figures". Fit.
- finding 2 (A1 "never carried" vs the caps body): fixed: part4 A1 axis 8 now reads only "the `turns` cap counts in the active profile's unit, C4-13". But the same line's shared tail "unknown value -> wall cap only" now reads on an unknown `turn_unit` too (finding R1).
- finding 3 (load condition not readable from data): fixed: part3b C4-13 item 2 "A profile with no `turn_unit` at load (one written before the field) loads it as `unknown: not in profile`"; K11 "an assembled profile with no `turn_unit`". Fit.
- finding 4 (C0-4 free-arm unit with no carrier, no key): fixed: part2 C0-4 run row is back to a bare `turns` (`git diff 7fba3f62 d81a52d5 -- part2` is empty: byte-equal to the pre-walk base). No contradiction with frame 2f or C4-6 (Spot-checks). The deferral itself has no carrier but a commit message (finding R2).
- finding 5 (duplicate row item): fixed: part3b C4-13 test row, load `unknown` {`restrict_tools`, `model_rank`, usage}; K11's item stays. Fit.
- added beyond the verdict: the word "known" in K8 ("two launches of one known value sum") and in the row item ("one known value -> summed"). It narrows the old sentence to agree with the new clause; nothing else added. Fit.
- edge, two launches with the same unknown text: fit -- the TURN UNIT clause keeps them apart whether the launches come from one harness or two; K8 and the row item cover the two-harness case.
- edge, a profile with no `turn_unit`: fit_with_fixes -- it loads as `unknown: not in profile` (C4-13 item 2, K11), the `launch` events carry it, and C4-6 never sums it. The A1 turn cap on that profile has two readings (R1).
- edge, each key against its row item: fit -- K8 <-> `turns by turn_unit {...; two launches with the same unknown: text -> two figures}`; K11 <-> `turn_unit {... absent in an older profile -> unknown: not in profile, loads}` (the row item names the same case by absence, which is what the code can see); K15 and K7 are untouched.
- tests (Q5): fit -- one new item for one new key fixture; the duplicate is gone; expected values come from the walk's fixture. Probe answers: none (plan gate).
- one road: fit -- the unit still comes only from the profile row read by key (C4-13); no harness branch is added.
- factory node: fit -- `project differs:` and `free agent:` of C4-6 and C4-13 are untouched and still true.
- VARIETY: fit_with_fixes -- an unknown unit is now its own value per launch, with no block and no hand-off; the cap on an unknown unit is ambiguous (R1).
- duplication and consistency: fit -- the second carrier (`project.yaml` unit) is gone with the C0-4 clause. Grepped `turn_unit|turn unit` over the spec parts at d81a52d5: frame 2f, part3b C4-5/C4-6/C4-13, part4 axis 8 only.
- code quality: none found: plan gate, spec text only.
- class completeness: walked finding 2's line for its other case (an unknown unit under the same shared tail: R1). Walked finding 3's class (the "written before" condition): frame 2f and the C4-6 edge say "an event written before this field" -> `unknown: not recorded`. Not the same defect: `host_adapter` copies the field onto every event by code, so for events "absent" and "written before" are the same set, while a profile is written by a session or by hand. `git grep 'never carried|carried from one unit'` over forge/ finds no leftover (control: `carried` hits 1 line in part4).
- ratchet rows: none touched.
- probe: none -- plan gate, spec text only, no new code.
- failure_class: capability (R1 is a sibling case on the very line finding 2 fixed, and the first verdict missed it too).
- overall: blocker -- 5 of 5 findings fixed (1, 3, 4, 5 fit; 2 fixed with a sibling left); 2 new findings, 1 blocking (R1), 1 non-blocking (R2).

## Findings
R1. **part4 A1 axis 8: on an unknown `turn_unit`, the turn cap has two readings (blocks; a sibling case of finding 2 on the same line).** The line lists `turn_unit` among profile rows whose shared tail is "unknown value -> wall cap only, unrestricted launch said once, rank `unknown`". Input: an older assembled profile with `turn_cap_arg` known and no `turn_unit`, so it loads `unknown: not in profile` (C4-13 item 2); an `explore` launch. Reading 1, axis 8's tail: wall cap only, so no 30-turn watchdog. Reading 2, A1's caps body ("`explore` 600 s ... and a 30-turn watchdog") and the kept parenthetical ("counts in the active profile's unit"): the watchdog applies. Wrong outcome: a builder of `run_stage.py` has to guess. Reading 1 silently drops a cap on every profile written before the field, and that is the open direction. Smallest fix (one of; the Lead's choice): (a) the parenthetical becomes "(the `turns` cap counts in the active profile's unit, C4-13; an unknown unit leaves the cap as set: the unit only labels figures, C4-6)"; or (b) take `turn_unit` out of the cap rows' tail ("`turn_unit` unknown -> a value of its own in the views, C4-6; caps unchanged"). Either way, add an A1 key item "unknown `turn_unit` -> the 30-turn `explore` watchdog still applies" with its row item.
R2. **The Q3(b) deferral is carried only by commit d81a52d's message (not blocking).** "arms run on one harness until phase 9" stands in no spec text, and the notes file still records Q3's recommendation as (a) "before phase 9's second-harness comparison". Today this is safe: the fingerprint holds "harness version line" and `compare` refuses runs of two harnesses, naming the field. But a phase-9 second-harness baseline would put bare `turns` in two units into C0-5 `result.md` with nothing marking them, and no node owes the unit before then. This leaves as a proposed node (the coordinator opens it; the id is given at open): "C0-4 run row `turn_unit` before the first second-harness run", owner the C0-4 card (forge measure), dep of the phase-9 second-harness comparison.

## Seam and class notes
- All edits stay local: clauses appended within their sentences, one clause removed from part4, part2 restored byte-equal to 7fba3f62. Nothing reordered.
- `forge/specs/20261201-c04-collect-draft.md` ("`turns` ... stay owed by C0-4's full node") still agrees with the restored run row.

## Spot-checks
- Finding 4's removal against frame 2f: the INVARIANT is "turn numbers of two harnesses counting different things are never added as one -- `turns` are summed only within one `turn_unit` value". A factory arm's run row sums the launches of one run in one clone. The clone's profile is byte-copied at `prepare` (C0-4) and cannot change inside the run (C4-13 K8: `profile set` and `probe` are refused under `mode: comparison`), so every launch of a run carries one value. A free arm writes no frame 2f events. The bare `turns` therefore never sums two values. No contradiction.
- Against C4-6: the new "never summed across launches" clause covers "every `turns` figure of this card" and binds C4-6 alone. C0-4 summing one run's `unknown:`-unit launches is one harness by the argument above, so the frame allows it. C4-6's "exclude mismatched units from comparisons" (Measurement witness) concerns the dashboard; C0-4 `compare` already refuses across harnesses by the fingerprint. No contradiction.
- Frame 2f vs the C4-6 clause: "summed only within one value" is a necessary condition; C4-6 adds a stricter one for `unknown:`. Stricter, not contrary.
- part2 restore: `grep -c 'wall_s\`, \`turns\`, \`tokens\`'` -> 1 at both 7fba3f62 and d81a52d5; `git diff --stat 7fba3f62 d81a52d5 -- part2` empty (control: the same command on part4 -> 4 lines changed).

## Trail
- Read: the verdict whole; word-diff ab810aec..d81a52d5 over the three parts; commit d81a52d message and stat; frame 2f Event line (turn_unit span); part4 A1 caps row (watchdog span); notes Q3 lines; `git grep 'phase 9'` over the spec parts.
- Commands: `git status --porcelain` (one foreign journal file modified, not touched); `git log ab810aec..d81a52d5`; `git grep -i 'turn_unit|turn unit'`; `git grep 'never carried|carried from one unit'` with control `carried`; `git diff --stat 7fba3f62 d81a52d5` on part2 and part4.
- Needed beyond the manifest: part2, part3b, part4, the frame, and the w215 fix notes (read only).

## DoD output
See the hand-back (run after this last edit).

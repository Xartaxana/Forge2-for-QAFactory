OB-1 draft r3 (t-9778JGZ, the Lead's fix, plan gate, tier re-review t-9800JGZ): fit_with_fixes -- 0 blocking findings, 9 fix-before-merge (F21-F29)

# Second re-review of the OB-1 onboarding card draft r3 (t-9800JGZ, critic, 08.12.2026)

Reviewed: `git diff 189bfc48ac0e c6fa08fdf042 -- forge/specs/20261208-onboarding-card-draft.md`. It is identical to the given `ob1-r3.diff` (`diff` prints nothing). The r3 draft was read whole at c6fa08f against review t-9794JGZ (F15-F20), W-405JGZ, W-409JGZ and the siblings named in the dispatch.

## Verdict lines (r2 findings)
- F15: fixed -- the ratchet line is present and its count reproduces (F17).
- F16: fixed on the OB-1 side. The Start bullet says `start --route none` prints the route the request fits and writes the header `follows: onboarding`. OB-P17 and the `onboarding-<n>` numbering read that header. The dependency note asks PN-2 for both. PN-2 sibling, not an OB-1 defect: PN-2 r1 still prints "the route `story`'s" stages (PN2r, C4-1 K6, `forge/specs/20261208-agent-path-publish-draft.md`) and has no `follows` header. Grep `follows` in that file finds 1 hit, PN2b's unrelated "door follows"; that hit is the positive control. This is for PN-2's fix round. Residuals: F21, F22, F23.
- F17: fixed -- the frame's section 3 has 40 rows (awk listing X1..W1). Part 4-3 says "Gate ids G3.5, G4.6, G5.4, G6.4, D4", and part 5's "Gate rows" line gives 45. So the counts are 46 with OB.1 and 47 with G1.5. `forge/budgets.json` `gate_rules` ceiling is 50 (raised in 6255a5f), and W-409JGZ reads "Поднять до 50 (Рек.)". Ratchet row named: `gate_rules` 45 -> 46 (OB.1; reason: W-313 topic outcomes; carrier W-409JGZ). F-OB8 is closed. The SF-1 analog is fixed too: the stops-free-words draft has a `gate_rules` 50 line. Residual: F28.
- F18: fixed -- the entries are written after the one `--batch`, and a refused batch leaves none. Residual: F24, the premise "the id the batch prints".
- F19: fixed -- the `rules` "nothing more" and "rule named" roads are gone. Step 3 now has one rule: her new instruction is written by the performer through knowledge (W-405JGZ). Residual: F26.
- F20: fixed -- step 3 puts the answer id "in `needs`" for both `done` and `not_applicable`. Neighbour: F25 (step 4).
- card id C4-12: fit. The heading is `### C4-12`. `C4-12` stands in 20 New lines, and `OB-1` in 0 New lines (same grep; the C4-12 count is the positive control). No other `### C4-12` exists in `forge/specs`, and C4-11 is the last placed id. `refs.py check` is green.
- OB-P10 citing C4-13: fit. HP-1's draft heads `### C4-13` ("card id C4-13 (Lead, F10)"), and no HP-1 Old shares a window with OB-P10.

## Verdict lines (gate)
- passages (24 Olds): fit. Each Old counts exactly once in its target part. One 30-character window is shared, between OB-P10 and RF2 of `20261208-rewalk-fixes-draft.md`. RF2 is already applied (6a59291) and its New is part of OB-P10's Old, so this is not a live overlap. 0 windows are shared with the in-flight drafts (SF-1 55, PN-2 39, HP-1 18, OB-2 16, GK-1 19 Olds).
- size: fit -- 39,950 bytes (`wc -c`). There are 50 bytes of headroom, so the fixes below need a cut elsewhere (seam note).
- W-405JGZ: fit.
- W-403JGZ / VARIETY: fit_with_fixes -- F21 and F23. An unknown harness with a red probe now reaches onboarding, and the record is recognised afterwards. But an agent-led *story* never counts toward the not-onboarded line.
- refusals and doors: fit -- r3 adds no refusal, and OB-P12's door is unchanged.
- tests (Q5, plan): fit_with_fixes -- F22. No duplicates and no wording test.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F25 and F27 (page vs predicate; stale restatements). Also checked: the header reader (C3-1, one reader) and the knowledge writer (`knowledge.py`, one writer).
- CODE QUALITY: none found -- plan gate, no code.
- one road (Q12): fit_with_fixes -- F23. "The route the request fits" has no carrier, so code could end up judging the request. The `follows: onboarding` test is a route id read as data.
- factory node: fit -- `project differs:` and `free agent:` are unchanged from r2 (fit there).
- architecture: fit -- the AR list is unchanged. The new header field `follows` is PN-2's producer, and its readers are named in F27.
- readers (plan gate): fit_with_fixes -- F27 (`follows` reader), F28 (pinned value 45/40 in part 5).
- class completeness: walked the F16 surface (the header test of the agent-led record) on both clauses of OB-P17 (F21), the numbering (held), K8 and the test rows (F22), the producer (F23) and the readers line (F27). Walked the F18 surface (an id used before it is minted): the step-2 entries (fixed), the step-1 `asked` row (held: the stage stays `held` until the answer, and the door re-records refused topics), and the printed-id premise (F24). F20 surface: step 4 (F25). C4-12 sweep: card-body local ids (F29). Ratchet: part 5's ceiling sentences (F28).
- probe: none -- plan gate, no code, no runner.

## New findings
F21 (fix before merge; blocks: no) -- draft section 3, OB-P17 New, clause "this is the only `live` record of route `story`". The r3 fix added `follows:` to the onboarding test but not to the story count. Input: MyPHLY on Copilot, red probe, she skips onboarding and asks for story S-1. `start --route none` writes header `route: none`, `follows: story`. At S-1's first `approve` message, OB-P17 sees that no onboarding record exists (true), but S-1 is not "of route `story`", so no line is shown. The same happens for every later agent-led story, so the project is never told (F-OB3 (b)). Fix: "of route `story` (or `follows: story`)".

F22 (fix before merge; blocks: no; Q5) -- draft card, `keys` K8 and `test` row `test_ask.py` {..., onboarded, ...}. The new door behaviour (a `follows: onboarding` record means no line) and F21's agent-led story have no row. "Onboarded" covers only `route: onboarding`. Fix: K8 gains "a `follows: onboarding` record -> none; a first `follows: story` record -> the line". In the test set, extend "onboarded" to {route, follows}. There is no new file.

F23 (fix before merge; blocks: no; one road) -- draft card Start bullet and dependency note, "prints the stages of the route the request fits". C4-1 Delivers takes `start --story <id> --route none --mode <m>`, with no argument that names a route. Either code infers the route from the request words (AR-29: code judging meaning) or the brief cannot print `onboard` (the dispatch's trace step 1). Fix: in the dependency note, name the carrier PN-2 must give, for example "the session names the route it follows (a `routes.yaml` id), and the brief prints that route's stages and writes `follows`". The PN-2 sibling is in PN2r (file above).

F24 (fix before merge; blocks: no) -- draft card, craft step 2, "from the question id the batch prints". No spec text says `ask.py ask --batch` prints the question ids it writes. C4-3 Delivers says only that it "writes the question row and the message". Part 8 prints `answered: <qid>` only for an already-answered question (positive control for the grep). The premise has no carrier. Fix: "from the question rows the batch wrote (`record.py`)", or one clause in OB-P12 that makes `ask.py` print the ids.

F25 (fix before merge; blocks: no; F20 neighbour) -- draft card, craft step 4, "is `done` naming that id". Input: in onboarding-2, the `rules` topic is covered by entry k-12, whose source is `answer:onboarding-1/Q-1`. The performer writes `done`, needs [k-12]. OB-P16's `cite: ask=always` wants "an answer id in `needs`", so the result is the debt "topic rules has no outcome". K2's row expects `answer:onboarding-1/Q-1`. Fix: "`done` with the covering `answer:` source in `needs`".

F26 (fix before merge; blocks: no; seam) -- draft card `deps` ("nodes HP-1, PN-2") and the dependency notes. Step 3 rests on "C3-6 CALLERS, GK-1", but CALLERS exists only in GK-1's draft (`forge/specs/20261208-gate-rules-knowledge-draft.md`). Grep `CALLERS` over `forge/specs` hits 4 files, none of them a base part. GK-1 is in a fix round. Fix: add GK-1 to `deps` and to the dependency notes.

F27 (fix before merge; blocks: no) -- three restatements contradict r3:
- Section 5, F-OB3 (b): "not onboarded = no record with header `route: onboarding`" omits `follows`.
- Section 7: "headers `route`, `mode` through C3-1's reader, unchanged" omits `follows`, which `ask.py` (OB-P17) and the `onboarding-<n>` numbering now read.
- Title line: says "designer draft r2".

F28 (fix before merge; blocks: no; pinned value) -- part 5 pins the old count in three places: the "Gate rows" sentence of Frame invariants touched, F108 (c) and the A24 reason. They say "the frame holds 40 ... 45, exactly F9's ceiling (`gate_rules` 45)" and "a new row ... goes to the owner as a fork". After W-409JGZ and OB-P4 (the frame's 41st row), these are false. OB-1 has no room for a passage. Proposed executor: the Lead, as W-409JGZ's executor ("executor: lead"), in the placement round of OB.1. The decision is the Lead's.

F29 (fix before merge; blocks: no; placement) -- the card body keeps draft-local ids that dangle once placed: F-OB1, F-OB2, F-OB8, OB-P8a, OB-P10, OB-P11, OB-P16, OB-P17. The r3 sweep replaced OB-1 in every New but not these. Fix at placement: cite the amended sections instead (frame 2b, C3-2 stages table, A19, C4-1, C3-3, C4-3 Modes).

## Seam and class notes
- Size: the F21-F27 fixes cost about 600 bytes against 50 of headroom. The r2 revision block (21 lines, superseded by the verdicts above) is the obvious cut. The draft stays one node, so it is not decomposable.
- PN-2 sibling (F16, F23): PN2r prints the `story` route and writes no `follows`. This is for PN-2's fix round, named here with its file. The decision is the Lead's.
- HP-P3 inserts the C4-13 index row after C4-5, and OB-P5 appends C4-12 after C4-8 (the last row). After both land, C4-13 sits before C4-12. That is HP-1's seam, not OB-1's.

## Spot-checks
- The dispatch trace (MyPHLY, Copilot, red probe): the brief prints `onboard`'s stages (dependency; carrier F23). The header is `follows: onboarding` (dependency). A later story finds that header, so no line appears (OB-P17, holds). A refused batch leaves no entry (step 2, holds).
- W-409JGZ: read through its record, kind `word`, scope `factory`, `executed_in: []`. The budgets value of 50 is measured.
- `holds` with a missing id is refused (C4-3 edges), so the step-1 `asked` row exists before the batch. The stage stays `held` until the answer, so OB.1 never sees `asked` without an id at exit. Held; not a finding.

## Trail
- Read: the r3 draft whole (sections 1, 2, 4-8 by `sed`, section 3 in the diff); review t-9794JGZ; owner-words W-405JGZ, W-409JGZ (grep, full record); `forge/budgets.json`; frame section 3 (awk), section 4 C4 rows; part 5 lines with "F9's"; part 4-3 gate ids; part 3b C4-1 `--route none`, C4-3 `--batch`, `holds`; part 8 `answered:`; PN-2 PN2r and `follows`; HP-1 head and HP-P3; GK-1 head and CALLERS; SF-1 and OB-2 `gate_rules` lines; `forge/tools/refs.py` heading pattern.
- `git diff ... | diff - ob1-r3.diff` -> (nothing). `wc -c` draft -> 39950.
- `python3 -B scratchpad/t-9800JGZ-1/olds.py` -> 24 Olds, each count 1; overlap hits 1 (OB-P10 / rewalk-fixes RF2); `git log -- rewalk-fixes-draft.md` -> 6a59291 "Phase-5 re-walk fixes applied to the spec".
- awk frame section 3 rows -> 40 (X1..X7, G1.1..G6.P, D1..D3, W1). `git log -S'"ceiling": 50' -- forge/budgets.json` -> 6255a5f.
- `grep -rln CALLERS forge/specs/` -> OB-1, GK-1, SF-1 drafts, SF-1 rereview; no base part.
- grep `^### C4-1[0-9]` over forge/specs -> C4-10, C4-11 (part3b), C4-12 (OB-1), C4-13 (HP-1).
- `python -B forge/tools/refs.py check` -> `refs: green`.

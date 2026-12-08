OB-1 draft round 4 (t-9778JGZ, the Lead's fix, plan gate, tier re-review t-9806JGZ): fit_with_fixes -- 0 blocking findings, 2 non-blocking (F30, F31)

# Third re-review of the OB-1 onboarding card draft, round 4 (t-9806JGZ, critic, 08.12.2026)

Reviewed: `git diff cdf8bb94dafc 24c09a15519a -- forge/specs/20261208-onboarding-card-draft.md`. It is identical to the given `ob1-r4.diff` (`diff` prints nothing). It was read against review t-9800JGZ (F21-F27), PN-2 r2 (PN2q, PN2r), the GK-1 draft and part 3b C4-3. F28 and F29 belong to the Lead at placement, so they are not judged here. The r3 block now carries the line "F28, F29 at placement (the Lead)".

## Verdict lines (t-9800JGZ findings)
- F21: fixed. OB-P17 New now reads "the only `live` record of route `story` (or `follows: story`)". Trace (dispatch test 1): MyPHLY takes the agent-led path with `follows: story`, and no record has `route: onboarding` or `follows: onboarding`. S-1 is the only such record, so its first `approve` message gains the line. A later story (agent-led or standard) is no longer the only one, so no line appears. An agent-led record started with no `--follows` has no `follows` header. That leaves a standard first story as the only story record, so that story shows the line, which is correct.
- F22: fixed. K8 gains "an onboarding record (`route` or `follows: onboarding`) -> none; a first `follows: story` record -> the line". The `test_ask.py` set gains "onboarded {route, follows}, agent-led story". This extends an existing row set, so there is no new file and no duplicate row.
- F23: fixed. The Start bullet now reads "the session names the route it follows, `start --route none --follows onboarding` prints that route's stages". The route is a `routes.yaml` id passed as data, and the session makes the judgment, so no code infers it (AR-29). Producer: PN2q, "named by `start --route none --follows <route id>` and kept in the record header `follows: <route id>`", plus PN2r "no `--follows`: no stage list". This matches the dispatch's edge. Neighbour: seam note 1.
- F24: fixed. Step 2 now reads "from the question rows the batch wrote (`record.py`)". This has a carrier. C4-3 Delivers says the batch writes "one question row each" as record rows; only `--scope project` writes "no record row". C4-3 itself uses "(`record.py`)" as a reader carrier for the story's `decisions` rows, so the form is established.
- F25: fixed. Step 4 now reads "`done` with the covering `answer:` source in `needs`". Trace (dispatch test 2): in onboarding-2, the `rules` topic is covered by k-12, whose source is `answer:onboarding-1/Q-1`. The performer writes `done` with needs [`answer:onboarding-1/Q-1`]. OB.1 `cite: ask=always` sees an answer id in `needs`, so the result is met. This matches K2's onboarding-2 row. A topic covered only by a `found:` fact falls under the next sentence ("Found facts re-read"), so the qualifier has no orphan case.
- F26: fixed. `deps` now reads "nodes HP-1, PN-2, GK-1". The dependency note gains "C3-6 CALLERS, the performer writing her answer's new instruction (step 3) -- GK-1". GK-1's draft still carries CALLERS (grep `CALLERS` in `20261208-gate-rules-knowledge-draft.md` finds 2 lines; the same grep finds the OB-1 hit, which is the control).
- F27: fixed, with a residual in F30. Section 5 F-OB3 (b) now names `follows: onboarding`. Section 7 adds "header `follows` (PN-2) read by `ask.py` (OB-P17) and the `onboarding-<n>` numbering". The title no longer says "designer draft r2", but it now says r3 for the round-4 text (F30).

## Verdict lines (gate)
- revision r2 block cut: fit. The r2 block opens at 189bfc4 (`git show 189bfc4:<draft>` has `## Revision r2` and title "designer draft r2"), so the pointer holds. No remaining text cites the cut block (grep for `revision r2|seam OB-1c` finds only the pointer heading).
- passages (24 Olds): fit. Each Old still counts exactly once in its target part. Only OB-P17's New changed. Overlap: 1 hit, OB-P10 / RF2 of the rewalk-fixes draft, which is already applied (6a59291) and was known in t-9800JGZ. There are 0 hits with PN-2 r2 (39 Olds), which landed after r3 and edits the same C4-1 bullet as OB-P11. There are also 0 hits with OB-2 (28 Olds after this commit).
- size: fit_with_fixes. The text is under the 40,000 cap, but the stated figure does not reproduce (F31).
- W-403JGZ / VARIETY: fit. An unknown harness with a red probe reaches onboarding through `--follows onboarding`, and an agent-led story is counted (F21). Neither an unknown `follows` value nor an unreadable header blocks a stage or hands work to a person: both give "an unreadable header -> no line", which is never a refusal.
- refusals and doors: fit. Round 4 adds no refusal.
- tests (Q5, plan): fit. The added rows are behaviour at the `ask.py` door, with no pin or wording test. Budget: an existing file and an existing set.
- DUPLICATION AND CONSISTENCY: fit_with_fixes (F30). Also checked: one header reader (C3-1, plus the `follows` readers named in section 7), one question-row reader (`record.py`) and one knowledge writer (`knowledge.py`).
- CODE QUALITY: none found -- plan gate, no code.
- one road (Q12): fit. The route is the session's word carried as a `routes.yaml` id. The story count reads `route` or `follows` alike, so no harness or project has a branch of its own.
- factory node: fit. `project differs:` and `free agent:` are unchanged from r2, where they were fit.
- architecture: fit. The AR list is unchanged. For the `follows` header, the producer is PN2q/PN2r and the readers are OB-P17 and the numbering, both named in section 7 and walked both ways (traces above).
- readers (plan gate): fit. Section 7 answers the `follows` line. The pinned values in part 5 are F28, the Lead's.
- class completeness: I walked each fix's surface to its neighbours in the same artifact:
  - F21/F22: the header test, applied to section 5, section 7, K8, the test set, OB-P17's "once by construction" clause, the edges ("a story while onboarding is held") and trace 3. All are consistent.
  - F23: the dependency note (seam note 1) and the r3 revision line.
  - F24: the r3 revision line "printed ids" (F30).
  - F25: K2 and the gate row's `cite`.
  - F26: `deps` and the notes.
- probe: none -- plan gate, no code, no runner.

## New findings
F30 (non-blocking; can be done at placement): `forge/specs/20261208-onboarding-card-draft.md`, the title and the "Revision r3" block. The round-4 text calls itself "draft r3 by the Lead". The F21-F27 line sits under "Revision r3 (re-review t-9794JGZ ...)". The block's line "F18 -> step 2: entries from the batch's printed ids" now contradicts step 2, which F24 changed to "the question rows the batch wrote (`record.py`)". Effect: a citation of "OB-1 r3" cannot tell c6fa08f from 24c09a1, and the log says step 2 relies on the printed-id premise that t-9800JGZ F24 found had no carrier. Fix: title "r4", a `## Revision r4` heading over the F21-F27 line, and the F18 line amended to "(r4: question rows)". The block is draft-local and is not placed, so the Lead decides whether this is worth a round.

F31 (non-blocking): the dispatch states the size as "38,766 bytes". `wc -c` gives 38797 bytes and Python `len(decode())` gives 38697 characters, so neither reproduces the figure. The cap verdict does not change, with 1,203 bytes of headroom. Fix: restate the size from `wc -c` in the hand-back or the commit text (FR-70: a number carries its carrier).

## Seam and class notes
1. The dependency note still reads "its brief printing the stages of the route the request fits (`onboarding` included)". It does not name `--follows`, while the Start bullet does. This is not a contradiction: PN2q uses the same phrase followed by "named by `start --route none --follows <route id>`". Adding "named by `--follows <route id>`" (about 30 bytes) would make the note match the Start bullet. This is optional and the Lead's call.
2. In PN2r, "no `--follows`: no stage list". An agent-led onboarding session that omits `--follows` writes no `follows` header, and OB-1 cannot see it. That is acceptable, because the Start bullet requires the session to name the route. PN-2 owns the behaviour of an unknown `--follows` id.
3. HP-P3 / OB-P5 index order (C4-13 before C4-12) is unchanged; that seam is HP-1's (t-9800JGZ).

## Spot-checks
- F23 producer: PN2q and PN2r carry `--follows` (grep `--follows` in `20261208-agent-path-publish-draft.md` finds 2 lines; `follows` appears 4 times in the file). PN-2 r2 is 87719fc, an ancestor of cdf8bb9 and later than c6fa08f (`merge-base --is-ancestor`).
- F24 carrier: in part 3b C4-3, "writes the question row and the message (`--scope project`: ... no record row ...)" and "one question row each", plus K17 "three question rows".
- The diff touches only the card in OB-1's owns. The same commit changes `20261208-onboarding-extras-draft.md` (OB-2) and a journal, which are outside this gate.

## Trail
- `git diff cdf8bb94dafc 24c09a15519a -- <draft> | diff - ob1-r4.diff` -> (nothing). `git diff --stat` -> card 45, extras 249, journal 13 lines.
- `wc -c` draft -> 38797. Python bytes/chars/CRLF -> 38797 / 38697 / 0.
- grep on the draft: `request fits` -> 1 line (dependency note). `follows` -> lines in the note, Start, K8, test, OB-P17, trace 3, section 5, section 7. `revision r2|seam OB-1c` -> 1 (the pointer).
- `git show 189bfc4:<draft> | grep 'Revision r2\|designer draft r2'` -> 2 hits.
- PN-2 file: `git log` -> 87719fc. Grep `--follows` -> PN2q, PN2r.
- GK-1 head plus `grep -c CALLERS` -> 2.
- Part 3b C4-3 Delivers line read; `(\`record.py\`)` carrier form found in C4-3.
- `python3 -B scratchpad/t-9800JGZ-1/olds.py` (read-only) -> 24 Olds, each count 1; overlap hits 1 (OB-P10 / rewalk-fixes RF2, applied).
- Draft section 4 traces read.
- `python -B forge/tools/refs.py check` -> see the hand-back.

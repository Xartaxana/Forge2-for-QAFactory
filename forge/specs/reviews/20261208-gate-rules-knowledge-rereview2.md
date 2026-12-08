# Re-review 2: GK-1 r2 by the Lead (t-9789JGZ r2) -- plan gate, tier check, critic t-9809JGZ, 08.12.2026

reviewed: `git diff cdf8bb94dafc 19102e2a1464 -- forge/specs/20261208-gate-rules-knowledge-draft.md`, byte-equal to the given scratchpad/gk1-r2.diff (`diff -q` printed nothing). Draft, SF-1 and spec parts unchanged from 19102e2a to HEAD c4f0af3f; PN-2 moved to r4 (accepted) and was re-checked against GK-P22.
verdict: blocker -- 1 blocking finding (1). failure_class: capability.

## Verdict lines per finding of t-9804JGZ
- NF1: fixed for words at a stop -- GK-P20 carries words riding an option whose move relaunches no performer into the next performer launch's block, next to A37 L6's first-launch block that C4-1 `stopped` already has. G3.P traces green (Spot-checks). N6, words said between launches, is carried by GK-P21 on the same road, but its question/reply form can drop the instruction (finding 1). The last stop has no next launch (finding 2).
- NF2: fixed -- `holds` is the join in GK-P1, P4, P9, P14, P16 and P17 (all six read). Stale wording is left in 1.6 and F-GK3 (finding 3).
- NF3: fixed -- the unknown relaunch is named by its relaunch file's cause `unknown <rule id>` (GK-P14). GK-P17 reads that cause at the return. That file is `context.py --relaunch <file>`'s input (C3-2 CLI), written by `run_stage.py` itself. One nit on magnitude (finding 5).
- NF4: fixed -- "a `pending` one included: no result until a closer the predicate names" agrees with `result_per_obligation` ("a `pending` result (C4-4) is no result", part3).
- NF5: fixed -- K4 now reads "each generated line holds A21's line form, and its head line stands once". A21 (GK-P4) stays the one home.
- class N1: fixed -- GK-P22 adds `knowledge.py` and the common line from GK-P5's one constant to the agent-led brief. Its span is disjoint from PN-2 r4's three Olds on the same C4-1 Delivers line. PN-2 has 0 `knowledge.py` hits, so there is no double carry. Sections 1.3, 1.8 and 7 still give it to PN-2 (finding 3).

## Gate lines
- W-407JGZ: fit -- unchanged from re-review 1. The NF2 and NF3 joins now sit on fields.
- W-405JGZ: blocker -- finding 1 (between-launch words can reach the performer as "yes"). Finding 2 is not blocking.
- each refusal names a usable door: fit -- the `ask` unknown door names `holds` (GK-P9, the GK-P14 cause line, the GK-P4 head line).
- size: fit -- 38,175 bytes (`wc -c`), under 40,000.
- every Old once in its target part: fit -- 22 of 22 have count 1 in their part and 0 in other parts. Draft hits are in applied drafts only: p1a (GK-P1, 0 pairs), p1b, p1c (0 pairs), rewalk (GK-P20: its New, which is in part3b) and p2a1 (GK-P22, a whole-body draft, 0 pairs). The dispatch's list leaves out p1a, which is harmless.
- no overlap with other 20261208 drafts: fit -- at HEAD there are 0 overlapping spans and 21 same-line neighbours, all disjoint. GK-P21's line has none.
- one road (Q12): fit -- GK-P21 uses GK-P20's carrier. GK-P22 prints GK-P5's constant. No code reads her words (GK-P20 "no tool reads their content"), and there is no road per stop or answer.
- factory node: fit -- 1.9 answers `project differs` and `free agent`. The new carriers bring a free agent's direct hearing to each launch.
- VARIETY: fit_with_fixes -- finding 2. With no later launch her words are dropped silently. No stage is stopped, so it is not blocking.
- tests (Q5): fit_with_fixes -- finding 4.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 3 (restatements that now contradict N1, N3 and N6). As for second implementations, none found. Grepped `knowledge\.py|common knowledge line` in PN-2 r4 (0 hits) and `GK-` in PN-2 (0 hits; positive control SF-1: 5). The carry to a launch block exists once (GK-P20); GK-P14's answer line is the relaunch twin.
- CODE QUALITY: none found -- plan gate, no code.
- ratchet rows: none touched.
- base: `base cdf8bb94 is origin/main: no` (origin/main d19be45e is an ancestor, 231 commits behind). Parts are unchanged from cdf8bb94 to HEAD.
- class completeness: walked the carrier's target, the next performer launch. That covers the G6.P delivery launch (green), G6.P with no outward item and the `stop` answer (finding 2), comparison and night (no person: n/a), and the agent-led path (nothing launched, and the agent hears her itself: n/a). Walked the reply form of the session's question (finding 1). Walked the stale restatements of NF1, NF2 and N1 across sections 1, 2, 5 and 7 (finding 3), the rows behind GK-P20 and P22 (finding 4), and two unknowns on one return (finding 5).
- probe: none -- plan gate, no new behaviour in a tree.

## Findings
1 (blocking; GK-P21). "is written by the session as a question it puts (`ask.py ask`, its text naming what she said) and her verbatim reply (`ask.py answer`)" has two readings. In `mode: live`, `ask.py ask` prints its message "for the session to show verbatim; wait measured" (C4-3 Modes). So one reading is that the session shows her a question and stores what she says back to it.
Input: between launches she says "there is also a staging stand at https://stg". The session asks "record for the next stage: staging stand at https://stg?" and she answers "yes". `ask.py answer` stores "yes". GK-P21 sends on what C4-1 `stopped` carries, the answer words "verbatim with that question id". `ask.py` has no read command: only `ask` and `answer` occur across the parts (Grep `ask\.py [a-z_-]*`). The common line asks for "her words verbatim".
Wrong output: the next block holds `yes q-<n>`. The performer writes `yes` or nothing, and the stand never reaches knowledge, so the dispatch's trace 4 fails. In the other reading her chat words are the reply, and the trace is green.
Fix, the Lead's choice: (a) "her words as she said them are the reply (`ask.py answer`) to a question the session puts naming them; nothing is asked back"; or (b) the question quotes her words verbatim and the block carries the question's text with her reply. Either way the confirming-question roads of Live decisions (waiver, revocation, grant) stay as they are.

2 (not blocking, fix this round or a node with an owner; GK-P20, GK-P21). The surface is the carrier's target, "the story's next performer launch", which does not always exist.
Input: at G6.P the report names no outward item, and she answers `approved` plus "staging is at https://stg for the next stories". C4-1 `at_stop` moves approved to `exited` and runs no delivery launch.
Wrong output: her words are dropped silently, while GK-P20 claims "at any stop or question". The `stop` answer at G6.P behaves the same, and so do GK-P21 words said after the story's last launch.
Fix: one clause for the case with no launch left, for example "else one relaunch of the stop's producer with them alone (relaunch block)". The Lead decides.

3 (not blocking, fix with this edit). r2 changed sections 3 and 4 but not the restatements:
- 1.2: "words riding `approved` are SF-1's (N3)", but N3 now says "Executor: this card (GK-P20)".
- 1.3 axis 8 "(N1, PN-2)", 1.8 "C4-1 agent-led brief: changes in PN-2's stream (N1)" and 7 Analogs "PN-2 (N1)", but N1 now says "Executor: this card".
- 1.6 "held only while an open question names its rule" and F-GK3 "no question naming its rule": the join from before NF2.
- 2: "edits cards C2-1, A21, C3-2, C3-3, C3-6, C4-1 and frame 2c" leaves out C4-3 (GK-P21). The witness bullet has no GK-P20.
- 1.8 names no reader for the new read of answers into a launch's block (`run_stage.py`/`context.py`, changes) or for the session reading Live decisions.
- 7 Uniqueness has no count for GK-P20..P22. Measured here: 1 each.

4 (not blocking; Q5). GK-P20 is code behaviour at a door: a launch context holds answers. GK-P22 is a printed line. Neither has a row.
Fix: add to GK-P16 "`approved` with words at G3.P -> the next stage's first context holds them byte-equal with the question id". Extend GK-P8's row, or C4-1 K6, with "the agent-led brief prints the common line byte-equal to the constant". Add both to 1.6 and section 2.

5 (not blocking; GK-P14, GK-P17). Two `ask` unknowns on one return, and the cause names one `<rule id>`. A builder relaunches either once per rule or once for all. Both are bounded, but the choice is open. Fix: "cause `unknown <rule id>[, <rule id>]`: every `ask` unknown with no such question".

## Seam and class notes
- GK-P5 and GK-P12 are byte-stable (no -/+ lines in the diff), as SF-1 needs. SF-1's only edit in the range is its producers line, "the performer that finds it or receives her words (C3-6 CALLERS, GK-1)". It agrees with GK-P20.
- GK-P22 sits beside PN2q ("the applicable caps ...") and PN-2 r4's `--route none` Olds. The spans are disjoint and can be applied in either order.
- GK-P20 is inserted before rewalk's applied "Reuse applicable results ..." sentence, inside the `stopped` bullet whose first-launch block it extends.

## Spot-checks
- Trace 1, `approved` plus a stand at G3.P: green. The session stores her reply (C4-3 Live decisions). The conductor classes it OPTION (SF11b (1)). approved -> `exited` relaunches none. The next stage's first launch block holds her words with the question id (GK-P20, next to A37 L6). The common line (GK-P5) leads to `knowledge.py set stand ... --source answer:<qid>`. CALLERS covers a stage launch.
- Trace 2, an `ask` unknown with a question whose `holds` names the rows: green. GK-P9's ask carries the rows in `holds`. GK-P17 holds them (`held`: rows omitted from the context). The answer releases them to `open`, and the verdict reads `unknown` with the answer id.
- Trace 3, no question: green. One relaunch with cause `unknown <rule>`, not counted toward `refusal_relaunch_max`. At its return the cause matches and there is still no question, so `no_move`.
- Trace 4, her words between launches: depends on the reading (finding 1).
- `holds` is a common field of `questions.yaml` (C4-3 Delivers), and part10 already joins a precondition by it. The pass row has `rule` and `rows` (frame), so `holds` on the `passes` ask fits.
- Negative "no `--holds` flag in the parts" (`grep -c -i -e '--holds'`): 0 hits. Positive control, same shape, `--relaunch`: hits in part3 and part3b. This is not a finding, because `holds` is a field (13 backticked lines in 6 parts) and the CLI flags are not listed there.

## Trail
- Read: re-review t-9804JGZ; the r2 diff; draft sections 1, 2, 4, 5, 6 and 7, and GK-P6, P7, P11, P12; part3b C4-1 Delivers, states, relaunch block, conductor seam, test and keys, C4-3 Delivers, Modes, Live decisions and owns; part3 `result_per_obligation` and the `context.py` CLI; frame `on_unknown` and the pass fields; part8 and part10 `holds`; W-405JGZ, W-407JGZ; PN-2 r4's PN2q and Olds; SF-1's range diff and SF11b.
- `scratchpad/t-9809JGZ-1/olds.py`: `n 22`, each `count_in_part= 1`, `others= {}`. `overlap.py` at HEAD: `overlap 0 sameline 21`. `near.py`: the Olds of other drafts on the three new target lines, all disjoint, with the rewalk News in part3b.
- `git diff --quiet` cdf8bb94..HEAD over parts and RULES: unchanged. Draft, SF-1 and PN-2 compared 19102e2a..HEAD: PN-2 changed (r4), re-checked.
- DoD: `python -B forge/tools/refs.py check` -- output in the hand-back.

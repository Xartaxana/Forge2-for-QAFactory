# Re-review: GK-1 fix round r1 (t-9789JGZ r1) -- plan gate, critic t-9804JGZ, 08.12.2026

reviewed: `git diff 98804fc cdf8bb94dafc -- forge/specs/20261208-gate-rules-knowledge-draft.md`. It is byte-equal to the given scratchpad/gk1-r1.diff (`diff -q` printed nothing). The draft is unchanged at HEAD ec2a9b7f. Spec parts and factory/RULES.md are unchanged between 98804fc and HEAD.
verdict: blocker -- 2 blocking findings (NF1, NF2). failure_class: spec for NF1 (SF-1 was made ready for apply after r1 was written), capability for NF2.

## Verdict lines per finding of t-9796JGZ
- F1: fixed -- `after_critic` lines keep their doors and print `after the critic reads` (GK-P4). The head line says "have in place what its doors name; a door naming `critic.py` is not your move". The D1/G6.1 door now says what must be in place at the return (GK-P18). The tool line runs `--when exit` only (GK-P6). Small choice 8 changed with it. Traced green (Spot-checks).
- F2: fixed as asked -- GK-P12 points at C4-3 OPTIONS or DISAGREEMENT's class move and sets no default. SF-1 DISAGREEMENT is in `deps:`. N3 cuts the environment case. The `approved`-plus-words leg was left to N3 and now has no executor (NF1).
- F3: fixed -- GK-P1 words each door as a move of the party its `when` refuses. K1 has move words for all six frame-2c `when` values. Walked every C3-3 table door, plus G1.5 (SF6) and the G5 rows (RD1, RD2): each holds a listed word. GK-P19 rewords G6.3's door, and r0's "close the debt or shortfall" holds none of the words, so K1 would red it.
- F4: fixed in shape -- GK-P17 adds the C4-1 `open` passage: an `ask` unknown with no question gets one relaunch, then `no_move`. That closes the held-forever state. GK-P16 has the test rows, and F-GK3 records "which". Its question join is unnamed (NF2), and so is its counter carrier (NF3).
- F5: fixed -- GK-P9 points at `result_per_obligation`. One wording nit (NF4).
- F6: fixed -- the door has `--cause <id>`, with `factory_refusal` or `other`, and `--tried` per the cause's ways. It is shown in `mode: live` only (GK-P1, GK-P4). A28 (b)'s own door `--tried "<way>: not possible -- <why>"` makes it usable on first use.
- F7: fixed -- GK-P2 points at A21.
- F8: fixed in the draft as N6. Its executor, SF-1's fix round, is closed (NF1).
- F9: fixed -- "every other writer is as C4-3 and A10 state".
- F10: fixed -- GK-P14 and GK-P15 use `<refusal_relaunch_max>`. Section 2 no longer has the third-refusal row.
- F11: fixed -- 1.8 has the plan.json and refs.json lines; 1.5 names Refusals 2 and One action 1, 4. Stale base, measured here: `base 98804fcd is origin/main: no`. origin/main d19be45e is an ancestor of HEAD, 233 commits behind.
- F12: fixed -- a critic launch reads only and writes a finding (GK-P5, GK-P6, GK-P12, small choice 7). C4-2's writes are unchanged.

## Gate lines
- W-407JGZ: fit -- rules, doors and when each is due stand before work; the relaunch carries the debts verbatim.
- W-405JGZ: blocker -- NF1.
- each refusal names a usable door: blocker -- NF2. The GK-P9 and GK-P14 door for an `ask` unknown omits what makes the question count.
- Lead's rulings F-GK1 (a), F-GK2 (a), F-GK3 (a): fit as drafted, apart from NF2 and NF3.
- size: fit -- 37,595 bytes (`wc -c`).
- every Old once in its target part: fit -- 19 of 19 count 1 in the part, 0 in other parts (Trail).
- no overlap with other 20261208 drafts: fit -- 0 overlapping spans, 13 same-line neighbours with disjoint spans. The hits in p1a, p1b and p1c are whole-body applied drafts with 0 Old/New pairs.
- one road (Q12): fit -- one common line, one writer, no code keyed on a stop or an answer. NF1 is a missing carrier, not a second road.
- factory node: fit -- 1.9 answers `project differs` and `free agent`.
- VARIETY: fit -- axis 13 for comparison and night, and no axis value read by code.
- tests (Q5): fit -- rows at doors only. GK-P16's exit-3 rows test a new input to `held`, not a copy of the `holds` row.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- NF5. Otherwise none found. Grepped for `CALLERS`, `knowledge.py`, `relaunch <n> of`, `result_per_obligation` and `--tried` over the draft and parts 3, 3b and 8.
- CODE QUALITY: none found -- plan gate, no code.
- class completeness: walked the notes' executors (N1 PN-2 is still in its Lead round, N3 and N6 SF-1 is closed, N7 RD-1 applier). Walked the exit-3 joins: question to rule, which is NF2; the relaunch counter, NF3; the pass to refusal reference, which already exists. Walked fixed options whose move relaunches no performer (NF1).
- probe: none -- plan gate, no new behaviour in a tree.

## Findings
NF1 (blocking; N3 (ii), N6, GK-P7 witness). Measured at HEAD ec2a9b7f: the Lead accepted SF-1 "ready for apply after GK-1" (journal 2026-12-08T20:57:51Z, t-9803JGZ). Its SF11b (1) OPTION still reads "her words choose an offered option, run with them verbatim" and names no performer. Its draft has 0 hits for "session", "between launches" or "Live decisions". So both N3 (ii) and N6 point at an executor that is closed.
Input: at G3.P she answers `approved` plus "there is also a staging stand at https://stg". The conductor classes this OPTION. The move is `approved` -> `exited` with no performer relaunched. C4-3 REMARK does not apply, because the words change the stand. The next stage's first launch carries no stop answer. Wrong output: no performer receives her words, nothing is written to knowledge, and the GK-P7 witness fails in the most common case. N6 (words said between launches) is in the same state.
Fix, the Lead's choice: (a) GK-1 r2 takes it. Add one general sentence to the C4-1 relaunch or launch block (GK-P14's bullet): words that ride a fixed option whose move relaunches no performer go verbatim, with their question id, into the block of the story's next performer launch, as A37 L6 does at a resume. N6 becomes one C4-3 Live decisions sentence (SF-1 has no Old there). (b) The Lead opens a node with an id and owner for both. Either way, rewrite N3 (ii) and N6 with a live executor.

NF2 (blocking; GK-P17, GK-P9, GK-P14 cause line, GK-P16). In GK-P17, "held while an open question names that rule" and "with no question naming that rule" join a question to a rule on no field. A question row has `holds` (row ids) and `cause` (C4-3, A28 (b)). It has no rule field. GK-P9 tells the performer to ask "naming the rule and the `why`". GK-P14's cause line says only "ask: `ask.py ask --form critical`". Neither says `holds`.
Input: the performer follows GK-P9 word for word and names G2.1 in the question text, with no `holds`. A builder who joins on `holds` sees no question, relaunches, gets the same text-only ask, and goes to `no_move`. That is the guessing round W-407JGZ forbids. A builder who reads the text has built a phrase check over a role's words (RULES Contracts 2, AR-29).
Fix: "an open question whose `holds` names that rule's rows (C4-3 `holds`)" in GK-P17. GK-P9, the GK-P14 cause line and the GK-P4 head line say the ask carries those rows in `holds`. GK-P16's row says the same.

NF3 (non-blocking; GK-P17). "the same unknown at its return ... -> `no_move`" needs to know that the returning launch was the unknown relaunch for that rule. The frame 2f `launch` event carries `attempt` but no cause. The refusal trail (A28) is written only on `refused`, and exit 3 is not a refusal. With no carrier named, the builder picks. A builder who counts nothing relaunches on every return, an unbounded loop. Fix: name the carrier. One option is the returning attempt's relaunch file, whose cause line names the unknown's rule (GK-P14). The other is a field on its `launch` event.

NF4 (non-blocking; GK-P9). "a result counts as `result_per_obligation` counts it, a `pending` one included" can be read as "a pending result counts". The predicate says a `pending` result is no result until one of its closers. Fix: "(a `pending` one included: no result until a closer the predicate names)".

NF5 (non-blocking; GK-P3). K4 lists the line form's parts again (id, `when`, predicate, `debt`, doors), and A21 (GK-P4) is its home. That makes two copies that can drift (P31). Fix: "each generated line holds A21's line form, and its head line stands once".

## Seam and class notes
- SF-1 (accepted) rests on GK-P12's label `CALLERS` and on its confirming-question sentence: SF11b, SF25, SF35 K10 and section 0 item 4 cite them. GK-1 r2 keeps both byte-stable. NF1 fix (a) edits GK-P14, not GK-P12.
- N1's PN-2 draft has 0 `knowledge.py` hits. Its executor is live (the Lead's round 3 of 4, journal t-9802JGZ), but it closes the same way N3 did unless the Lead carries it.

## Spot-checks
- Refused exit trace: green. The plan stage returns with no X1 row. `exit_check --when exit` gives exit 1, with `what` = X1's `debt` words and doors "the row, an `empty:` row, a named reason" plus, in live mode, `passes` as the `ask.py` call. The step goes `refused` (refusal trail). `run_stage.py` writes the relaunch file with `relaunch 1 of 2` and the debts verbatim (GK-P14), and `context.py --relaunch` prints it whole. The performer runs `record.py add`, exit 0 follows, then `in_critic`. K3 and the GK-P16 rows check it.
- after_critic not chased before the critic: green. The document and its `delivery` row are in place at the return (GK-P18, C3-5). Then `in_critic`, no findings, D1 hashes the shown file and is met, and there is no relaunch (GK-P16 row). G4.5's `critic.py` door "is not your move" (GK-P4).
- G3.P environment, free words: green. "add a staging stand at https://stg" is classed FIXES (SF11b (2)). `plan` is relaunched with the words and question id (GK-P14). The common line (GK-P5) leads to `knowledge.py set stand... --source answer:<qid>` (C3-6 CLI confirmed). G3.P is asked again. With `approved` plus words it fails (NF1).
- A28 (b) `--tried` door and `factory_refusal` ways `relaunch`, `conductor`: confirmed in part8.
- `held` is a C4-1 state ("omit rows named by a question's `holds`"), confirmed in part3b. `no_move` goes to the conductor seam, and K5 asks the person.
- Negative "SF-1 carries N6": 0 hits for `session`. Positive control: the same grep finds "session" in part3b C4-3 Live decisions.

## Trail
- Read: the r1 draft whole; review t-9796JGZ; owner-words W-405JGZ, W-407JGZ, W-409JGZ; part3 C3-3 table, CLI, `result_per_obligation`, C3-5 delivery, C3-6 CLI; part3b C4-1 states, `open`, keys, test, `no_move`, C4-3 OPTIONS, REMARK, `holds`, Live decisions; frame 2c `when`, `door`, `on_unknown`, 2f `launch`; part8 A28 (b); RULES Refusals, Contracts, One action; SF-1 SF11b and section 4; SF-1 rereview3; OB-1 OB-P4; RD-1 RD1, RD2.
- `scratchpad/t-9804JGZ-1/olds.py`: 19 passages parsed; each `count_in_part= 1`, `others= {}`; draft hits only in p1a (P1), p1c (P5, P7, P8, P18), p1b (P12, P13).
- `scratchpad/t-9804JGZ-1/overlap.py`: `overlap 0 sameline 13`; p1a, p1b, p1c `pairs 0`.
- `git rev-parse`: origin/main d19be45e, 98804fcd, HEAD ec2a9b7f; `rev-list --count origin/main..HEAD` 233; `git diff --quiet 98804fc HEAD -- forge/specs/2026112* factory/RULES.md` printed `parts-unchanged-to-HEAD`.
- Journal: `accept` t-9803JGZ 20:57:51Z, note "SF-1 draft ready for apply after GK-1"; t-9802JGZ 20:59:45Z, note "PN-2 ... (round 3 of 4)".
- DoD: `python -B forge/tools/refs.py check` -- output in the hand-back.

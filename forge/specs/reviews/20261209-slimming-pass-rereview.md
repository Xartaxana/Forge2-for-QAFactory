# Re-review: slimming pass draft r1 (critic t-9868JGZ, 09.12.2026)

The draft is `forge/specs/20261209-slimming-pass-draft.md`, read at HEAD 63d35d1c1897. Its content there is the same as e267e99 (`git diff e267e99 63d35d1 --stat` does not list it). The fix diff is 3797069..e267e99. XR landed at edeee64. I judge the fixes only; the cuts stand (D-53HOU).

## Verdict lines

- draft r1: blocker -- 1 blocking finding (N1); failure_class: recon (cut 5's sibling holders for the person's words were not walked)
- F1 (node lines): fixed -- `project differs:` covers encoding, size, changed cases, an unknown build and the package-internal paths. `free agent: no` gives its why and says what the factory keeps over a free agent.
- F2 (holders of cuts 2 and 5): fixed for every holder it names -- frame 2a, C3-5 and C3-7 (cut 2); frame section 1, 2a, 2e, C4-5, C3-6, C4-11, A25 and parts 6 and 7 (cut 5). C3-6 now uses C3-1's form, so there is no second form. Not complete: N1. Two Olds as written need fixing in apply (N3, N4).
- F3 (RULES clause): fixed -- the Old occurs once in factory/RULES.md and is that rule's last clause, so every other clause of "Text shown to a person" stays byte for byte. The old clause held no secret check: its four classes are form-field names, plugin paths, dispatch ids and row ids. So no secret presence check is lost. One scope wording to fix in apply: N2.
- F4 (`unrecorded/`): fixed -- X3 does not see the folder, the G4.2 debt still holds, and no new code reader is added (spot-checks). Leftover spans to fix in apply: N5.
- F5: fixed -- SL-12 New names the asker and RULES, and no longer names a critic.
- F6: fixed -- SL-4 New names "by its item and destination in plain words (never by an internal row id ...)".
- F7: fixed -- the Go premise is gone from section 2, row 5 (grep `Python-shaped|no base`: 0 hits).
- F8: fixed -- (a) C4-8 Delivers Old occurs once in part 3b, and K3 is named. (b) The C3-3 claim is dropped: "the launcher's move is C4-1 `open`'s" occurs once in part 3, as the draft says.
- F9: fixed -- frame F13 (a) and the frame section 3 G6.C row are both named. Each of their Olds occurs once in the frame.
- F10: fixed -- XR is applied, and SL-22's Old occurs once at HEAD (trail t2).
- section 5 cut 1: fit -- apply-ready; the Old occurs once.
- section 5 cut 2: fit_with_fixes -- the frame 2a and C3-5 Olds each occur once and are apply-ready. The C3-7 anchor is a paraphrase, see N6.
- section 5 cut 3: fit -- unchanged from r0.
- section 5 cut 4: fit_with_fixes -- the RULES Old occurs once and the New is complete (N2). F13 (a): the edit is to delete " with code advice" (that phrase occurs once). The G6.C Old occurs once. C4-6's span occurs once. Its note "keeps XR22's Old" is stale now that XR has landed, which does no harm.
- section 5 cut 5, header (one form): fit
- section 5 cut 5, frame section 1: fit -- the start and end markers each occur once.
- section 5 cut 5, frame 2a: fit_with_fixes -- N3 (ruling Л)
- section 5 cut 5, frame 2e and C4-5 edges: fit_with_fixes -- the frame Old occurs once. The C4-5 Old occurs 0 times, see N4. The gate stays whole: a file that is not UTF-8 is unknown for `secrets` and `outward_write` and is refused at the outward exit.
- section 5 cut 5, C4-5 test line: fit -- both spans occur once.
- section 5 cut 5, C3-6: fit -- the anchor occurs once. Delivers, K7, K9, K12, edges and the test line are named with their one form.
- section 5 cut 5, C4-11: fit_with_fixes -- N3. Security is unaffected: C3-6 now refuses such a project row before it can exist.
- section 5 cut 5, A25: fit_with_fixes -- N7
- section 5 cut 5, parts 6 and 7: fit -- each Old occurs once.
- section 5 cut 7: fit -- the C4-1 `open` citation stays, and the draft's applier rebases its own clause.
- section 5 cut 8: fit_with_fixes -- N5
- section 5 closing line: fit
- SL Olds once at HEAD after XR: fit -- 33 of 33 occur once, with no intra-SL overlap. The byte totals reproduce (Olds 9,606 B, News 4,198 B).
- one road: fit -- the fix adds no language, project or case branch.
- factory node: fit -- F1
- VARIETY: fit -- a non-UTF-8 value is refused with a door the performer can take, so it is not a block, and nothing gets a silent default.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N1 (holders that still cite C3-1's removed foreign-bytes rule)
- CODE QUALITY: n/a -- plan gate
- probe: none -- plan gate, no new behaviour code

class completeness: For cut 5 I grepped `.bin|surrogateescape|65536|S11|ruling Л|byte for byte|non-UTF-8` over the frame and every part, which found N1. For cut 2, `report is revised|told after the launch|revises the report|D-49HOU`. For cut 1, `R16`. For cut 4, `shape break|SHAPE ADVICE|code advice`. For cut 8, `bind|.bin|record_batch_max` in part 3, part 3b and the frame, checked against the 33 SL spans (trail t4), which found N5. For F4, I read the readers of `runs/` and the work_root exclusion in C3-4.

## Findings

**N1 (blocks; cut 5, section 5).** Three holders of cut 5 that section 5 does not name. Each says the person's words that are not UTF-8 are kept and never refused. They are written to the record through C3-1, which will refuse them after SL-17:
- part 8 A28 edges: "non-UTF-8 -> kept byte for byte by C3-1's foreign-bytes rule (S11), the message line `not UTF-8 at byte <offset>: kept as is`, never refused (ruling Л)". Its battery says the same: "non-UTF-8 kept byte for byte" (`forge/specs/20261126-forge2-light-factory-spec-part8.md`).
- part 3b C4-3 edges: "non-UTF-8 words -> bytes outside the replaced spans kept". The C4-3 test battery has "on `--words` (... non-UTF-8 ...)". `ask.py` writes these words as answer rows through `record.py`.
- part 7 A27 RECORD WORDS: "a story file or answer of any size or encoding -> kept byte for byte (ruling Л, S11)". The story-file half stays true, because a file is never refused for its bytes.

Failure scenario: after the apply, a builder of A28 has to store a non-UTF-8 `--unsettled` value "by C3-1's foreign-bytes rule", but that rule no longer exists. C3-1 K9 refuses the batch, and the A28 test row contradicts C3-1's test row. Note that the sentence in the C3-6 row ("Verbatim words of the person arrive through the chat and are UTF-8") is scoped to C3-6. Fix: section 5 names these three holders and what each reads after the cut. Whether such words are refused with the door or kept as a file is the Architect's call.

**N2 (fix in apply; cut 4 RULES New).** In "form-field names, plugin paths, dispatch ids and internal row ids left unexplained", the qualifier "left unexplained" can be read as covering all four classes. If it does, an explained plugin path or form-field name is allowed, but the carried source (topic-person-questions TQ-18 "Never in the body") forbids them outright. Only row ids get "explained at first mention" (TQ-19). Fix: "form-field names, plugin paths, dispatch ids, and internal row ids not explained at first mention".

**N3 (fix in apply; frame 2a and C4-11 Olds).** As written, both Olds say "ruling L", and the frame 2a New says "ruling L narrowed". The carriers hold "ruling Л". Each Old occurs 0 times as written and once with Л (trail t3). Fix: write Л in both Olds and in the New, so the frame does not get a second spelling of the ruling.

**N4 (fix in apply; frame 2e and C4-5 edges row).** The row gives one Old for both holders. C4-5 edges reads "content the code could not read (a `.bin`, frame 2a)", which differs from the frame's "Content the code could not read (a `.bin` of 2a)". So that Old occurs 0 times in part 3b. r0 had the C4-5 Old right. Fix: give the C4-5 Old and New separately ("a file that is not UTF-8").

**N5 (fix in apply; cut 8, C4-4).** Three C4-4 spans with `bind` that the row does not list:
- the stored-paths list "(`runs`, `evidence`, `bind.yaml`)";
- "comparison and night -> the same roads, the re-run and `bind` included (ruling Ж)";
- deps "C3-4 (X3 sees an unbound artifact)". After the cut this one is false, because X3 no longer sees it.

Also, the New says "moves the kept output". The paragraph covers both tools, so "the artifact (either tool's)" would keep an `evidence.py` file in a project `evidence_place` from staying behind, where it would be an unreferenced created path for X3. And "the G4.2 debt stays until a new run" is narrower than C4-4's own "until a new run, evidence or reason". Read it as "as for any obligation without a run".

**N6 (fix in apply; cut 2, C3-7).** The anchor "the report is revised after the launch" occurs 0 times. The carrier reads "After her answers the report is revised and given to her by one `notice` (C4-1 `at_stop`)", and that text occurs once. Fix: quote it as the Old.

**N7 (fix in apply; cut 5, A25).** After "over its bytes", the same sentence still says "every byte but the escaped ones" and "the escaped bytes count as unread content", so "escaped" no longer has a definition. Fix: name both spans ("those not UTF-8").

## Spot-checks

- X3 does not see `unrecorded/`. C3-4 `diff` compares only "run output files under `<story>/runs/`", and its touched set is "minus `work_root`". Stories are `<work_root>/stories/<id>/` (frame 2f). So `<story>/unrecorded/` is outside both. Positive control: `runs_unreferenced` matches C3-4 and C4-4.
- Lightness: the agent writes the closing print on the agent path; it is not a code reader. `record --output <path>` takes a path given on its command line. So the folder has one writer and no new reader, and it replaces the `bind.yaml` writer, `bind` and `bind --all`.
- G4.2 still holds: an unrecorded output writes no row, and `record --output` lands `proof: agent_word`, which is not tool evidence (C4-4, W-383).
- F3 premise: in carry topic-person-questions, TQ-18 maps to this clause from HT `forbidden`. FR-256/257 map to the question form and the executor, as D-53HOU says. Positive control: FR-127 maps to its own clause. owner-words has no record for the clause; the grep `form-field` hits only D-53HOU, which is the control. The frame status line says F13 was "taken by the Lead by the recommendation".
- D-52HOU and D-53HOU: both are `decision`, scope factory, by the architect, read whole.
- Revision r1 says only the News of SL-4, 12, 29, 32 and 33 changed, and the diff confirms it.

## Trail

- t1 Read: the fix diff, the r0 verdict, RULES "Text shown to a person" and "Universality", D-52HOU/D-53HOU, C3-4 Delivers, C4-4 "Artifact saved", C3-6 spans, A25, A28 edges, A27, C4-3 edges/test, C4-9 K4, and the draft line for frame 2a.
- t2 `scratchpad/t-9868JGZ-1/oldonce.py` at 63d35d1: `SL passages 33 not-once []` / `control: count of "`not_sent`" in 3b = 11` / `intra overlaps []`. Byte totals: `33 9606 4198`.
- t3 Section 5 Olds counted at HEAD: every Old counts 1 except the C4-5 edges Old (0), the frame 2a Old (0) and the C4-11 Old (0), and the C3-7 anchor (0). With Л: frame 2a `1`, C4-11 `1`. Frame: `ruling L` 0, `ruling Л` 2.
- t4 uncovered-holder scan of part 3, 3b and the frame against the SL spans: the only uncovered hits are those in section 5's rows plus N5's three C4-4 spans. The cut-5 grep over parts 2-10 found A28, A27 and the C4-3 `--words` lines (N1).
- t5 `python -B forge/tools/refs.py check`: see the hand-back.

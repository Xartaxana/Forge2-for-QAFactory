# Plan re-review 2: spec walk L-14 draft r3 (Lead, D-39) -- critic t-9684, 08.12.2026

Reviewed: the fix diff `git diff b7dffca4 fada9b66 -- forge/specs/20261208-spec-walk-l14-draft.md` (r3 at HEAD fada9b6) against verdict t-9675 (`forge/specs/reviews/20261208-spec-walk-l14-rereview.md`, findings 13-15) and D-39 (`forge/owner-words.yaml`; `forge/specs/reviews/20261208-architect-queue.md` section L-151). Passages r3 does not touch are not reviewed. Lines that r3 left alone are marked "outside r3".

## Verdict lines

- r3 as a whole: blocker -- 2 blocking findings (16, 17), both in text r3 wrote (F1-d and the section 1 answers it owes); 3 non-blocking (18 in r3 text; 19, 20 outside r3).
- finding 13 (t-9675): fixed -- L14-5 ("a fixed option ... carries no `executor` field: its executor is the move its card states"), L14-10 K10 (fixed-option clause struck), L14-12 ("every fixed option's executor" struck), F1-b (`executor` optional, role-written only), section 1 check row (struck, but see 18).
- finding 14 (t-9675): fixed -- F1-d (C3-5 facts list "awaiting your word" + test row), section 6 facts row "changes in F1-d"; F1-d's own definition misses a revoked waiver -> finding 16.
- finding 15 (t-9675): fixed -- F2-a names the residual ("outside the lease and outside (c)'s INVARIANT: it rests on the performer's closing and the G4 critic, a named residual"); F2-b imports it by "as in (b)"; no run-row field, as the Lead chose.
- D-39 (1): done as ruled -- L14-5, K10, L14-12, check row, F1-b; r2's "executor the asking stage / the delivering performer / `reds`" stay as card text, as D-39 says.
- D-39 (2): done as ruled -- L14-4 (optional `executor` when role-written), L14-5 (none -> the asking stage, A28 (a)), K10 ("offered, the asking stage relaunched"), L14-12 ("executor missing -> the asking stage"), F1-b, section 1 doors row; the door now reads "or add the missing move"; F3 keeps its fewer-than-two half (section 9 note).
- D-39 (3): done as ruled -- part2b C2-2 (7) at HEAD holds "an option is written only when the asker can say who acts on it (TQ-16, TQ-17, TQ-38; D-39)" (commit 3188d47); section 3 replaced by a pointer line. Section 2 rows 17 and 38 still point at C4-3 -> finding 20.
- F1-d (D-39): done as ruled, with the critic's wording plus "empty when no stop was waived"; Olds found once each in part3 and nowhere else -> but finding 16 (revocation) and 17 (no factory-node answer for C3-5).
- one road: fit -- one carrier of a fixed option's executor (its card's move); one default for a role-written option (the asking stage); no new run-row field.
- factory node (`project differs:` / `free agent:`): blocker -- finding 17 (F1-d's C3-5 is touched, section 1 answers C4-1, C3-1, C4-6, A29 only).
- VARIETY: blocker -- finding 16 (a revoked waiver turns the list empty, read as "no gaps", label "approve").
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 18 (two identical check rows); none else found: `grep -c -i -F` of nine leftover phrases over the draft (below).
- CODE QUALITY: n/a -- plan gate, no code.
- tests: fit -- F1-d adds one `test_docs_build.py` facts row (waived G3.P listed); K10/L14-12 rows match the new behaviour; no duplicate row in L14-12.
- class completeness: walked every sentence of the draft that names `executor`, "no executor", "not offered", "fixed option", "names one" (the D-39 (1), (2) class) -> 19, 20; every reader and state of the key F1-d reads (`stops_waived` set, skip, revoke; its readers column) -> 16; every section 1 answer list against the cards section 5 now touches -> 17; every C3-5 facts passage in the sibling drafts -> seam notes.
- probe: none -- plan gate, no new code behaviour.
- failure_class (16, 17): recon -- C3-6's revocation sentence and the section 1 answer list were not joined to the new F1-d clause.

## Findings

16. BLOCKING (r3 text, F1-d). F1-d defines the list as "the items of each stop with a `waived` row in `stops_waived`". part3 C3-6 `stops_waived` (S1): "Revoked by the person's later word: the stop's row becomes `asked` (C4-3)"; the frame says "A new answer revokes the waiver from the next stop on". Input: G3.P waived by answer q1, stage 3 exits with no approval (frame `at_stop`: "stays unconfirmed"); at G5.P she answers "ask me again before a plan" -> the G3.P row is now `asked`; at G6 `docs_build.py facts` finds no `waived` row -> "awaiting your word" is empty; verdict `yes`, other lists empty -> L14-6 labels "approve", `rows` names no plan item, and her "approve" confirms a plan she never saw as open -- the same output finding 14 blocked. The revocation applies "from the next stop on", so the skipped stop stays unconfirmed, but the list cannot see it. Fix (one clause, the Lead picks): (a) "the items of each stop this story skipped by a waiver (the `run_stage.py` skip journal line, C4-1), a later revocation included"; or (b) "each stop whose row was `waived` when the story reached it (the key's history, C3-6)". Either way section 6 gets a reader row for what `docs_build.py facts` now reads (for (b) also the C3-6 `stops_waived` table row's readers column, which lists `run_stage.py` only, while the `docs_place` row lists `docs_build.py facts`), and the F1-d test row adds "revoked after the skip -> still listed".

17. BLOCKING (r3 text, section 1 against F1-d). Section 5 now edits C3-5 (F1-d), but section 1's `project differs:` lists "C2-2 ... C4-3 ... C4-1 (F1-a), C3-1 (F1-b), C4-6 (F1-c) ... A29" and `free agent:` "C4-1, C3-1, C4-6, A29": no answer for C3-5. The rule (factory node: a missing answer blocks) holds even when the answer is short. Fix: add "C3-5 (F1-d): n/a -- package-internal (a list the frame's `at_stop` row already promises; the report's language stays C3-5's)" and "C3-5 unchanged (a free agent keeps no waived-stop list)", or the Lead's own words.

18. Non-blocking, fix in round (r3 text, section 1 checks table). r3 replaced the struck row with "a question with fewer than two role-written options is refused with its door", which is the next row again ("fewer than two role-written options -> refused with a door (F3)"). D-39 strikes the whole old row (half by (1), half by (2)), so nothing replaces it. Input: a builder or the apply step counts 11 checks where there are 10, and L14-12 has one row ("one option left") for both. Fix: delete the first row.

19. Non-blocking, outside r3 (section 1 Continuity, the D-39 (1) class). "producers -- `class`, `executor`, `change`, `undo`: the asker or the row" still names the row as the producer of `executor`; D-39 (1): a fixed row carries no `executor` field. Fix: "`executor` (role-written only), `change`, `undo`: the asker; `class`: the asker or the row".

20. Non-blocking, outside r3 (section 2, the D-39 (3) class). Row 17 "C4-3 | L14-4, L14-5, L14-6" and row 38 "an answer nobody executes is not offered | C4-3 | L14-5" point at C4-3 passages; by D-39 (3) TQ-17/TQ-38 landed on the `questions` page (part2b C2-2 (7)), and L14-5 no longer refuses an option. Input: whoever marks the ledger rows as carried takes the carrier from this table and records L14-5 for TQ-38. Fix: row 38's target becomes "C2-2 | L14-1 (7), applied 3188d47"; row 17 adds the same.

## Seam and class notes

- L14-5 "and the rows below": in part3b C4-3 the `approve` line (byte 21418) comes before "an install on her side" (byte 21935), so `delivery_blocked` and `prove_by_run` (both inside L14-6's `approve` New) are not "below". They are still covered, by name (`approve`, `bug_or_not`) and by the definition "a row a form or a cause fixes". No finding.
- L14-14 "a dropped option ... printed" still has something it refers to: L14-11 `option factory_does not offered: no undo`. "one option left" (K10, L14-12) reads as a count; no finding.
- Sibling five-projects fix draft (t-9679): P15 edits the same C3-5 facts sentence as F1-d (Old "Goes outward (per result kind, C3-7); Cost (A30);"). The two Olds are disjoint, so they apply in either order. P14, P56 and P57 add project places that wait for "her yes at G6.P", which is not among the four lists L14-6's label reads. That is a seam with L14-6 (outside r3), named for the Lead and not reviewed. No overlap with F2-a: 0 hits for `holder is gone`, `INVARIANT`, `stand_busy`.
- Sibling reference draft (C3-8, A15): it lists C3-5 facts as "unchanged" and edits no A29 text; no overlap.

## Spot-checks

- F1-d Olds: loop over all 18 spec files, `grep -cF` -> part3 `1 1`, every other file `0 0` (the part3 hit is the positive control). This matches the dispatch's "1 and 1".
- F2-a Old at HEAD part8: 1; the A29 (c) INVARIANT sentence: 1, unchanged, so the exception lives in F2-a alone, as the Lead chose.
- D-39 (3) carrier: part2b line with "(7) at least two options" holds "TQ-16, TQ-17, TQ-38; D-39"; `git show --stat 3188d47` -> part2b only, 4+/3-.
- Size: 39,049 bytes (`wc -c`), as stated.
- Revocation premise for 16: part3 C3-6 `stops_waived` line read whole ("Revoked by the person's later word: the stop's row becomes `asked`"); frame `at_stop` row read whole.

## Trail

Read: the r3 diff whole; r3 sections 1, 2 (rows 17, 38, 43), 4 L14-5, L14-6, L14-7, sections 6, 7, 8, 9; verdict t-9675 whole; D-39 row; architect queue L-151 whole; frame lines on P13, axis 9, `at_stop`, keys; part3 C3-2 Stops, C3-5 facts sentence, deps, C3-6 key table rows (`docs_place`, `stops_waived`) and `stops_waived` (S1); part2b C2-2 (7); RULES "has an executor" and Refusals and doors; sibling drafts' C3-5 and A29 lines.
Commands: `git diff --stat b7dffca4 fada9b66` -> 27+/21-; `wc -c` draft -> 39049; per-file `grep -cF` of both F1-d Olds and "awaiting your word" -> part3 1 1 0, part3b 0 0 1 (the `at_stop` row), frame 0 0 1, others 0; `grep -c -i -F` over the draft: "names its executor" 0, "executor of the missing" 0, "no executor" 3 (lines 6, 40, 230: revision, D-39 note, F3 note), "not offered" 3 (6, 84, 133), "fixed option" 4 (5, 15, 114, 150), "the asker or the row" 1 (44), "names one" 2 (95, 111: class sense); sibling `grep -cF` of the F1-d/F2-a anchors -> 0 in both sibling drafts, 2-3 in the L-14 draft (control); `grep -b -o -F` C4-3 order -> 21418 / 21935; `python -B forge/tools/refs.py check` -> `refs: green`.

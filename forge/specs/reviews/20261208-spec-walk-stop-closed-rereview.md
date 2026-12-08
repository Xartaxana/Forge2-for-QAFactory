# Plan re-review: short draft stop_closed r2 (D-41, L-152) -- critic t-9707, 08.12.2026

Reviewed: `git diff 6013319 eb1570c -- forge/specs/20261208-spec-walk-stop-closed-draft.md` (r1 -> r2), against the verdict of critic t-9704 (forge/specs/reviews/20261208-spec-walk-stop-closed-review.md: blocker 1, fixes 2-7, note 8). I also read the spec parts at eb1570c that the changed passages target: frame 2a (`at_stop` row, record header, the AR list), part3 C3-1 (Delivers, Lock, commands) and C3-5, part3b C4-1 (`at_stop`, test). Anchors are passage keys and card ids.

## Verdict lines

1. draft r2 as a whole: fit_with_fixes -- 0 blocking, 7 non-blocking fixes (A-G below), all of them before the apply.
2. item 1 (blocker, waived G5.P): fit -- SC3b adds "every bug draft awaiting G5.P" to the frame `at_stop` list. SC7 now cites "the items the frame 2a `at_stop` row names for its stop" and enumerates nothing. SC8 gains "a waived G5.P with two bug drafts -> both listed". The r1 failure (waived G5.P, two drafts, empty list, "approve") no longer reproduces on the applied text. The duplicate list is gone.
3. item 2 (one writer): fit_with_fixes -- SC4 names `close_stop(story, stage, closed, answer_id)` in C3-1 Delivers. SC5 routes `run_stage.py` through it, and the C3-1 Lock line ("Write = temp file + atomic replace") covers the lock and the atomic write. One part of the asked fix is missing: the writer carries no `state`/`since` (A). SC9 still names C4-1 as "the one writer" (E).
4. item 3 (which moves write): fit_with_fixes -- the decision is right and matches the r1 fix wording. But it lives only in draft section 1, which is not applied. The spec text SC1 keeps the ambiguous wording (C).
5. item 4 (SC3 vs SC2): fit -- SC3 now reads "as on approved (writing `stop_closed: waived` ..., never `answered`)". The `approved_plan_seq` half stays covered by text already in the row ("runs no approval move") and by C4-1 ("a waived G3.P leaves `approved_plan_seq` `null`").
6. item 5 (value outside the enum): fit_with_fixes -- it is refused at write (SC4), named by `check` (SC4) and listed at read (SC7, toward asking, AR-28). But SC7 also keeps "empty when no stage reads `waived`", which contradicts the listing (B). There is no test row for this edge (G).
7. item 6 (base line): fit -- `git log 00dcf4c..eb1570c` over the frame, part3 and part3b lists only 05681c7, which matches the new text.
8. item 7 (readers, variety, AR-n): fit_with_fixes -- (a) check_coverage.py is named, but its parenthetical is wrong (D). (b) The variety line is present: "not touched", the factory's own state. (c) AR-28, AR-13 and P31 are named, but AR-14 is not (F).
9. note 8: fit -- declined with a reason ("C3-2 Stops and the C3-6 note restate the waiver; the record write has one home"). The note was optional, and whether to take it is the Lead's call.
10. Olds at eb1570c: fit -- all 10 (SC1-SC9 and the new SC3b) are found exactly once in their target file and once across all 18 spec parts. A sequential apply in passage order finds each Old once before its own apply, so no New eats a later Old. The SC3b Old also occurs in the p2d draft, which is already applied and accepted (e10ddad), so there is no collision.
11. diff beyond the fixes: fit -- every hunk maps to a revision line 1-7. The one small addition, "an unknown stage refused" in SC4, belongs to the writer's refusal in item 2.
12. tests (SC6, SC8): fit_with_fixes -- the G5.P row is added. There is one row per behaviour, and the writer row (C4-1) and the reader row (C3-5) sit at different doors, so they are not duplicates. The out-of-enum edge has no row (G).
13. one road: fit -- one writer function, one reader, no branch by project, language or case.
14. factory node: fit -- `project differs: n/a -- package-internal` and `free agent:` are unchanged and still hold.
15. VARIETY: fit_with_fixes -- the unknown value has a direction, but one SC7 clause allows the pass direction (B).
16. DUPLICATION AND CONSISTENCY: fit_with_fixes -- the re-enumeration is removed. Two texts name "the one writer" differently (E). I found no second implementation in the passages: I grepped `close_stop`, `stop_closed` and `` `stages` `` in part3, part3b and the frame.
17. CODE QUALITY: n/a -- plan gate, no code.
18. class completeness: I walked the r1 classes again. Stops waivable G1.P/G3.P/G5.P are all covered by the cited row. For the moves into `exited`, the decision exists but is not in the spec text (C). Every text naming the writer: SC1, SC4, SC5, SC9 and section 1 -> E. The state move writer, the r1 class sibling -> A.
19. probe: none -- plan gate, no new code behaviour.

## Findings (all non-blocking, fix before the apply)

A. SC4 / SC5 / SC6 (draft section 2). `close_stop(story, stage, closed, answer_id)` writes the two fields only. SC5 and the SC6 test demand "in the same record write as `exited`". C3-1 delivers no writer for the `stages` state move: a grep for `` `stages` `` in part3 and part3b at eb1570c gives 0 hits, against frame hits for the same pattern. Failure: the C4-1 builder writes `state: exited` some other way, by a direct YAML write (a second writer, against P31 and AR-13/AR-14), and then calls `close_stop`. That makes two writes, and the SC6 test row cannot pass by construction. Fix: in SC4, `close_stop` also sets that stage's `state: exited` and `since`, in one call under the lock and one atomic replace. This is what r1 fix 2 asked for.

B. SC7 New (draft section 2). The passage says "for every stage whose `stages` entry reads `stop_closed: waived`, or a value outside the enum, the items ...; empty when no stage reads `waived`". Input: one entry `stop_closed: wavied` (a hand edit) and no `waived` entry. The first clause lists the items, but the empty clause yields an empty list, and L14-6 then labels "approve". Fix: "empty when no stage reads `waived` or a value outside the enum".

C. SC1 New (draft section 2, frame record header). The spec text still says "written by `run_stage.py` with the move to `exited`; a stage with no stop has neither". The decision "only the move out of `at_stop`; other moves leave the entry" is only in draft section 1, and section 1 is not applied. Failure: the r1 case (a stage-3 re-exit with NO stop clears the entry) is still open to the builder who reads the frame. Fix: SC1 New reads "... written by `run_stage.py` only on the move out of `at_stop` to `exited`; any other move to `exited` leaves them as they are; a stage with no stop asked has neither ...".

D. Section 3, readers row 1. The row says "`forge/board/check_coverage.py` (reads plan.json ids)". This is false. In `verify()`, check_coverage.py globs `*light-factory-spec*.md` and reads `^### <card id>` headings (check_coverage.py:17-18). `grep -c plan.json` on the file gives 0, against 2 for `glob`. The effect "unchanged" still holds. Fix: "(globs `*light-factory-spec*.md`, reads `### <card id>` headings)".

E. SC9 New. The text is "C4-1 (`stop_closed`, `stop_answer`: the one writer)". After SC4, the one writer is `record.close_stop` (C3-1, P31), and C4-1 is its caller. That gives two texts with two different "one writer" claims. Fix: "C4-1 (`stop_closed`, `stop_answer`: set through `record.close_stop`, C3-1)".

F. Draft section 1, "Invariants kept". The frame AR list carries "AR-13, AR-14: `record.py` one reader/writer". The draft names AR-13 for the reader and P31 for the writer. AR-14 is touched but not named. Fix: "P31, AR-14 (one writer ...)".

G. SC8 (and C3-1 test). The new behaviour of item 5 has no row at a door: refusal by `close_stop`, naming by `check`, and listing by facts. Fix: SC8 gains "a `stop_closed` outside the enum -> its items listed". A C3-1 row for the refusal is optional (it is the same edge at the writer door).

## Seam and class notes

- The L-14 r5 seam is unchanged: L14-6 reads the list from `docs_build.py facts`. B is the one place where the r2 text could hand L14-6 an empty list on an unknown value.
- Siblings C3-2 Stops and the C3-6 note: they are untouched by r2. Note 8 was declined with its reason, which sits in the revision block, not in section 4. That is acceptable for a note.
- The frame row's "a root: 2e; a mock base: A7" names no stop. SC7's "for its stop" therefore reaches them only through the G3.P test plan ("Where tests go", F71 (a)), as r1 noted. Nothing is lost today.

## Spot-checks

- Old counts: a script over `git show eb1570c:<part>` for all 18 spec parts gave target 1, all parts 1, New already present 0, for each of SC1-SC9 and SC3b. The sequential apply gave 1 before each apply. A shell `grep -cF` for the SC3b Old gave frame 1, part3 0, part3b 0. The 0s are positive-controlled by the frame's 1, from the same command.
- Base: `git log --oneline 00dcf4c..eb1570c -- <frame, part3, part3b>` -> `05681c7` only. `git diff 6013319 eb1570c -- <frame>` is the 2e heading line only.
- Lock: C3-1 at eb1570c has "Lock (F11 (a)) ... Write = temp file + atomic replace".
- AR: the frame line is "AR-13, AR-14: `record.py` one reader/writer -> another writer."
- CRLF: the draft has 0 CR lines at eb1570c (LF kept).

## Trail

- `git status --porcelain`: unrelated dirty files of the shared tree (a prestart draft, the journal, a snapshot); I changed none of them. `git log --oneline -3` -> eb1570c on top.
- `git diff 6013319 eb1570c -- <draft>` read whole. `git show eb1570c:<draft>` sections 2-4 read.
- Read: the t-9704 verdict whole; the frame `at_stop` row, axis 9 and lines 128/137 (grep), and the AR list; the C3-1 Lock and commands lines (grep); C3-2 Stops, the C3-5 bug-draft row and `empty: no_bugs` (grep `G5\.P`); C4-1 `at_stop` and K9 (grep `approved_plan_seq`); `forge/board/check_coverage.py` (grep).
- Scratch script: /tmp/claude-0/s/162320899550/scratchpad/t-9707-1/olds.py (Old counts and sequential apply).
- `git grep -lF 'proposed tests at G3.P; a root: 2e' eb1570c -- forge/specs/` -> frame, the p2d draft (accepted e10ddad), this draft, and the p2de rereview.
- DoD: `python -B forge/tools/refs.py check` -> `refs: green` (3 "not judged: outside the repository" lines for COORDINATOR.md, plus "legacy rows not judged against a base").

# X5 record reader draft r1 (L-161JGZ, XR1-XR22) -- re-review, critic t-9865JGZ (09.12.2026)

Subject: the fix diff `git diff 0e21454 a249f8ef9e35 -- forge/specs/20261209-x5-record-reader-draft.md` (designer t-9859JGZ). It is read against the first review's F1-F8 (`forge/specs/reviews/20261209-x5-record-reader-review.md`). The draft at a249f8ef is used for context. The parts are at HEAD a249f8ef; frame, part3 and part3b are unchanged since 0e21454.

## Verdict lines

- x5-record-reader-draft r1: fit_with_fixes -- F1-F8 are all fixed, with 0 blocking findings. One new finding from the diff (N1, fix before apply, not blocking) concerns how `permitted` reads an `outside:` string.
- F1 (path form, blocker): fixed -- both sides of the X5 join now come from one converter, `host_adapter.event` through C4-15 `Rel`. The hook event path goes through `note_write`, stored as given. The `observe` path goes through C3-4's touched set (XR2, XR6, XR8, XR12). The trace below holds byte for byte in both cases. A revocation after a write under no granted root now keeps the write (XR13 K18 second case, XR14).
- F2 (a row the hook never allowed): fixed -- `note_write(story, paths)` is called once per event as the hook's last step and is all-or-nothing (XR6, XR15). XR9 has the key "one event of two paths, one held -> nothing written". The landed-or-not residual is named (XR17). "the row records a true moment" is dropped (section 1).
- F3 ("inside the roots"): fixed -- XR2 now reads "a write the roots allow without a permission (A2: ...)" and XR19 "a write the roots allow". This matches A2's text ("when the path is new or the story created it").
- F4 (publication road; the no-env door): fixed -- XR5 names the direct publication call. XR3 and XR7 carry the door with both roads (C4-5 K2).
- F5 (busy-allowed write): fixed -- XR20 now reads "(made past the hook, or allowed while the record was busy, C4-5; C3-3)".
- F6 ("the file reverted"): fixed -- the door is dropped from XR12, XR13, XR17 and XR20. Its only remaining mention is the Q2 fork record, with the r1 note.
- F7 (frame Readers, C4-6 kinds): fixed -- XR21 and XR22 are added, with Apply/owns (C4-6), section 3 and section 5. XR22's test line goes to C4-6's own file `test_dashboard.py` (the card's `test:` line), which is better than the first review's `test_journal`. Having no test line for XR21 (a frame prose list, no door) is right under Q5.
- F8 (`stage: none`): fixed -- XR6, XR2, XR9 and section 7 item 3 use `none: outside a launch`, which is C4-4's form, 2 hits in part3b. The frame Row gives `stage` no value domain, so the literal is consistent with it.
- XR21 Old once at HEAD: fit -- `old@HEAD 1 new@HEAD 0` (frame `- Readers:` line).
- XR22 Old once at HEAD: fit -- `old@HEAD 1 new@HEAD 0` (part3b C4-6 kinds).
- Olds XR1-XR22 at HEAD a249f8ef: fit -- each of the 22 occurs once, every New 0 times. No two Old spans overlap in one part (script output in the Trail).
- no new logic beyond the fixes: fit -- every r1 addition traces to one of F1-F8. Two of them go beyond the first review's literal text:
  - the `outside:` reading rule in XR6, which is the F1 consequence and the subject of N1;
  - `evidence.py replay` in XR21, a reader C3-1 names for `secret_write`.
- size: fit -- 39751 B (`wc -c`), under 40000.
- tests (Q5): fit -- the outside-root case is now in K18/XR14 (C3-3), XR9/XR11 (C3-1) and XR19 (C4-5), each in its card's own file. No duplicate row.
- one road, factory node, VARIETY, duplication: unchanged from the first review (fit). r1 adds no project or host branch and no second converter: section 7 item 10 rejects a re-resolve in `exit_check.py`.
- class completeness: I walked the path-form axis over XR2, XR6, XR8, XR9, XR12, XR13, XR14, XR19, plus section 1 AR-4, section 3 and section 7, and all carry one form. I walked the neighbour XR16/`secrets` hook, which feeds the same `permitted` reader and goes into N1. I walked the L-192JGZ seam: GJR-18's `world.py note` stores "`paths` as `host_adapter` gave them" and GJR-31 calls it, so the string is kept byte for byte, and the X5 S10 row states the same need.
- probe: none -- plan gate, no code.

## Findings

**N1 (XR6, the `permitted` clause; fix before apply, not blocking; introduced by r1).**

XR6 says `permitted` "reads `outside: <resolved>` by its resolved part (her literal entry, F-PR2, holds it)". The surface is the resolver's error string as an input to the one `permissions` reader. C4-15 `Rel` gives the same `outside: <resolved path>` for five causes: "no granted root, another volume, a link out, a loop, an unreadable component". C3-1's own clause in the same sentence says "a path it cannot resolve is held by no entry".

Input: her literal `/w/ci/`, and a hook event `../ci/x/y.yml` where `/w/ci/x` is an unreadable component or part of a loop. `Rel` returns `outside: /w/ci/x/y.yml`. Read by its resolved part, `/w/ci/` holds it, so `note_write` writes a row and the hook allows. Before r1, under C3-1's clause, the result was `none`, a refusal. An unresolvable path turns into a pass, against the card's own error direction.

The harm is small: such a write usually fails, which leaves a row under XR17's named residual. It is still a contradiction inside one card.

The neighbour on the same surface: the sentence scopes the rule to "the allow and ... X5". The `secrets` hook's `secret_write` call (XR16, C4-5 K3) passes the same event string, and the rule as worded does not say whether it covers that call.

Smallest fix, in XR6's New:
- Old «and reads `outside: <resolved>` by its resolved part (her literal entry, F-PR2, holds it)»
- New «and, for any caller, reads `outside: <resolved>` by resolving its resolved part again with her literal entries as granted roots (F-PR2; a part it cannot resolve is held by no entry, as above)»

XR9 gains «an `outside:` event path with an unreadable component under her literal -> `none`, nothing written». Both edits stay inside XR6 and XR9. No new passage is needed.

## Spot-checks

These traces are the Lead's question.

- Under a granted root: the event path `src/a.py` (`Rel` stored form). `note_write` calls `permitted(..., path="src/a.py")` and stores `src/a.py`. `observe` journals the same string (C4-5 Delivers), and per GJR-18 the observe log holds it "as `host_adapter` gave them". The C3-4 touched entry is `src/a.py`. XR12 matches byte for byte, so `at` is the row's `seq`. Then `permitted` at that `seq` returns PRM-1 even after a revocation at 45 (C3-1: "live at `at`").
- Under no granted root: `permissions` entries are not among `Grant`'s literals (C3-6: `work_root`, `repositories`, `docs_place`, `evidence_place`, `lease_place`, `accept_target` `md:`). So `Rel` gives `outside: /w/ci/nightly.yml` on both the pre-tool event and the `observe` event, from the same tool input. `note_write` stores that string as given. X5 joins on it. `permitted(..., path="outside: /w/ci/nightly.yml", at=40)` reads `/w/ci/nightly.yml`, which her literal holds, and PRM-1 is live at 40, so the result is met. That is XR13 K18's second case.
- The trace rests on a premise: C3-4 lists the `outside:` string as the touched entry X5 enumerates (C3-4 "one under no granted root is not X3's"; A2 "under no root -> outward"). This is S10/L-192JGZ's carrier, and the draft states it (f18). It was the first review's premise too.
- C4-6 `test:` is `factory/tests/test_dashboard.py` and C4-6 owns `journal.py` (Read), which matches XR22's stream.

## Trail

- Read: the fix diff whole. The first review whole. part3b C4-5 (Delivers `host_adapter`/`observe`, K2), C4-6 (Delivers kinds, owns, test), C4-15 `Rel` errors and site rows, C4-4 `none: outside a launch`. part3 C3-1 `permitted`, C3-4 `diff`. part4 A2 edges. Frame 2a Row and Readers. The GJR draft head seam, GJR-18 and GJR-31..33.
- `git diff --stat 0e21454 a249f8e -- forge/specs`: 8 files, none of them frame, part3 or part3b.
- Script `scratchpad/t-9865JGZ-1/olds.py` (`git show HEAD:<part>`, HEAD a249f8ef) printed `XR1..XR22 old@HEAD 1 new@HEAD 0` for all 22 passages, then `passages 22`, then `frame overlaps []`, `part3 overlaps []`, `part3b overlaps []`.
- `wc -c` on the draft: 39751.
- Greps on the draft:
  - `revert`: hits only in the r1 header and Q2.
  - `as .permitted. compar`: 1 hit, XR8's `permissions` clause.
  - control `permitted`: 28.

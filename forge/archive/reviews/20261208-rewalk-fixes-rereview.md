# Plan re-pass: re-walk fixes r2 (drafts 1 and 2 at 64fdd0d4)

Critic t-9739. Inputs: `git diff b6f129bc 64fdd0d4` of both drafts; the r1 verdict `forge/specs/reviews/20261208-rewalk-fixes-review.md` (F1-F14, seam notes); Lead rulings of draft-2 sections 3-4 (Q3 RF17, Q4 (a) as RF37, Q5 (a)); the frame and parts at HEAD bfff15e4 (no spec file changed since 64fdd0d4); `factory/RULES.md`. Places are named by card and passage id.

## Verdict lines

- F1: fit -- RF25 puts one `outward_permission` entry per destination in the G6.P batch, so C4-3's asker rule ("nothing is asked that could have been asked before the stop") holds. RF11 and RF11b cite it. The frame's "the X5 permission per write is unchanged" sits in the `stops_waived` clause and stays true.
- F2: blocker -- the road is drafted as ruled (RF17-RF19), but its load-bearing call into `record.permitted` is undefined by RF1i (R1).
- F3: fit -- a `delivery_blocked` entry holds the stage `held`, and `retry` gives one more delivery launch (RF11, RF11b, RF11c). This matches C4-3's existing cause row (executors: the delivering performer, and `run_stage.py` for `stop`).
- F4: fit -- an unreadable `lease_place` takes the BUSY road (RF10, K14). Section 1's axis 7 and error direction follow.
- F5: blocker -- the holder half is closed by A29 (b)'s existing uncheckable-holder road. The lock half stops stand stages with no question, no door and an unreachable release (R2).
- F6: fit_with_fixes -- RF15 and RF16 add the fields, and RF1o names the form and cause row. The test pointer is wrong (R6, does not block).
- F7: fit -- the three `.bin` doors (RF20-RF20c), A12 (RF21, RF21b), A28 (c) (RF22) and C4-3 (RF23, RF24) are changed. After apply, 0 old-door phrases remain (spot-checks).
- F8: fit -- RF1b and RF1o make a `publish` target the `delivery` row's `target`. RF1m names `publish`.
- F9: fit_with_fixes -- `permitted(..., at)` and RF1r close it for a path write. For a revised `delivery` row the `at` lands after the send (R3, does not block).
- F10: fit -- RF4 covers the first launch after a stop's answer, and K12 adds the G3.P case.
- F11: fit -- (a) RF13 adds the `pending` row's own `from`; (b) the question `holds` that row; (c) "it is not `person_confirmed`". RF13b and RF13c mirror it.
- F12: fit_with_fixes -- (a) the `deliver:` line, (b) a debt -> `refused` -> relaunch -> `no_move`, (c) RF26's pre-send row. The asker of the states message after the return is unnamed (R4, does not block).
- F13: fit -- RF31 gives the index its form from C2-1's existing `title`, and RF14 gives the `bug` title.
- F14: fit_with_fixes -- RF37 names the session as asker. It has no test line or K row, and it covers only "between launches" (R5, does not block).
- siblings: fit -- readers of `permissions`: frame 2a/2e/X5, C3-1, C3-3, C3-7, C4-3, C4-5, A2, A10, A12, A35, all changed. The frame's "(a person's permission; never in comparison or night)" in 2e-adjacent prose is generic and stays true. `notice`: C4-3 forms and OPTIONS, C3-5, C4-1, C3-7. `lease_place`: A29, C3-6 `stand`, A10 (3). `FACTORY_KIND`: producer A1 (RF35), reader the A12/C4-5 hook. `.bin` doors: 3 of 3 changed. The one sibling left open is A29's "Other takes" line, part of R2.
- one road: fit -- the `FACTORY_KIND=delivery` branch in the hook is the task's own condition and still reaches `record.permitted`. `notice` and `outward_permission` are data rows. No per-tracker syntax.
- factory node: fit -- A29 `project differs:` changed (RF10f); C4-3 `free agent:` (RF23); C4-5's lines ("refuses only an outward write without the person's row") stay true.
- variety: blocker -- R2: an uncheckable value (another host's lock) blocks the stand stages with only a print.
- apply: fit -- all 93 passages (50 + 43) find their Old or anchor once, in their named card, at HEAD. Both files in order (RF1m first) and in reverse order give byte-identical parts. Neither file breaks an anchor of the other.
- probe: none -- plan gate on spec text, no runner with `--root`.
- overall: blocker -- 2 blocking findings (R1, R2), failure_class: capability.

class completeness: walked the readers of `permitted` (hook, X5, `delivery.permission`) against RF1i's signature; the `delivery` row's revise chain against X5's `at`; every lease road for another host (holder S4, lock L2 tried-path, release, K15); the askers of every message the delivery adds (permission, states, `delivery_blocked`, free words); the old-door phrases over all 18 spec files.

## Findings

R1 (blocking; RF17, RF19 vs RF1i). Surface: the one reader's contract for the hook's call. RF1i defines `permitted(story, action, path=None, target=None, at=None)`. It returns the row "whose `paths` hold the path ... or whose `target` equals the target; else `none`". RF17 has the hook allow a command "while `record.permitted` returns a live `publish` row of the story", and "the hook reads no destination from a command". Input: a delivery launch, live PRM-1 `{publish, target: gitlab-mr}`, an MR create. The hook calls `permitted(story, "publish")` with no target. Output by RF1i: no row's `target` equals `None` -> `none` -> refused. Expected (RF19 K6): allowed and journaled. RF17 also journals "those row ids", but `permitted` returns one id. Fix (blocks): add to RF1i "`action: publish` with no `target` -> the latest live `publish` row of the story, any target (the hook's call in the delivery launch, C4-5)". In RF17, "those row ids" -> "that row id".

R2 (blocking; RF10, RF10d, RF10h K15; A29 LOCKS AND ORDER, "Other takes"). Surface: the uncheckable lock. RF10 never breaks another host's L2 lock by age and prints `stand lock busy: <host>/<pid>; run next again`. The L2 tried-path (unchanged) ends in "then `stand lock busy: <holder>; run next again`, nothing claimed". It journals no `stand_wait` (only S5 (i) does), so `stand_wait_s` never accrues. Input: M1 dies holding `/team/lease/stand-lease.lock` and does not return. Output: every `next` on M2 prints the line. Stand stages never launch, `stand_busy` is never asked, and the line names no door (P13). Her `stand.py release` is listed under "Other takes, each L2 alone", so it must itself take L2 (tried), the very lock it should remove. Expected: the BUSY road, as for an uncheckable holder. Fix (blocks): a foreign-host lock-busy journals `stand_wait` and reaches `stand_busy` after `stand_wait_s` (its "the holder is gone: release" way removes the lock). The printed line names `stand.py release --name <n> --reason "<why>"`. "Other takes" names release as the one take that removes another host's lock. K15 asserts the question and the door. RF10d's second parenthesis reads "the same 60 s break for a lock of this host".

R3 (fix before merge, not blocking; RF1i vs RF26, RF1r). Surface: X5's `at` across a `delivery` revise chain. RF1i sets X5's `at` to "the `delivery` row's own `seq`". C3-1 says "a later outcome for the same item and destination is a `revise` of its row". Input: a send under PRM-3, a hung create -> pre-send `unknown` row (seq 40, RF26); she revokes PRM-3 (seq 41); the re-check finds the item -> revised `confirmed` (seq 42). Output: `permitted(at=42)` -> `none`, an X5 debt for a write made under a live row. That breaks RF1r ("one already made keeps it"). Fix: `at` = the `seq` of the first row of the item's `supersedes` chain (the pre-send row). K14 adds that case.

R4 (fix before merge, not blocking; RF11b, RF27; F14's class). Surface: the asker of the states message. RF11b runs X5 at the return, then "the item states told to the person through `ask.py` in one message". The performer is gone by then. C4-3's cause row says `delivery_blocked` is "asked by the delivering performer". Section 1's producer table has no row for the `notice`. Input: the delivery launch returns, X5 met. Output: no named caller of `ask.py ask --form notice`. Fix: name the asker. Either the delivering performer before its return (X5 then reads what it told), or `run_stage.py` after it. Add it to the producer table.

R5 (fix this round, not blocking; RF37, RF1x). Surface: free-words confirmation. (a) RF37 has no `test:` line. Q4 (a)'s own cost names "a K row", and K18 tests the grant road only and names no asker. (b) "between launches" leaves the in-launch case with no asker, since r2's RF1x dropped "the performer puts one question". Input: during a `tests` launch she writes "you may write ci/nightly.yml". Output: no named asker, no row, and the hook later refuses (errs closed, her word lost). Fix: drop "between launches" (the session is the ingress at any time). Add C4-3 K21: a free-words waiver, revocation or grant -> the session puts one question, and nothing is written before her answer.

R6 (fix before merge, not blocking; draft-2 RF15-RF16 test line). It says "C3-1 K14 (file 1) and C4-3 K19 read them". RF1k's K14 reads no `permits` or `closed` field. Fix: "C4-3 K18 (`permits` copied into the row), K19 (`closed: shown`)".

## Seam and class notes

- Apply order is as both files state: RF1m before RF1i (file 1), nothing in file 2. The applier walks file order, so the Lead runs `--only RF1m --do`, then `--skip RF1m --do`, then file 2.
- Free K numbers confirmed at HEAD: C4-5 K6, A29 K14-K15, C4-3 K18-K20, C4-1 K12. R5's K21 is free.
- R2's residual sits in A29 text outside the passages ("Other takes", the L2 tried-path). It belongs in this fix round (RF10d's neighbour in the same card), not a node.

## Spot-checks

- Anchors: `apply.py` dry run per file gives 50 and 43 lines. All are `old 1`, except RF1m `old 2` in file order (the Lead's dry run, reproduced). `where.py` put each Old in the card its heading names (RF20-RF20c and RF25 checked by `grep -n`: frame 2e, C4-5 edges, part5, C4-3).
- Old phrases after apply (clone c2), with positive controls on HEAD of the same `grep -ciF` shape. "scoped human permission": 0 (HEAD: part4-2 2, part4 1). "permission row from the person": 0 (HEAD: part3b 1, part4 1). "the person's permission naming the file": 0 (HEAD: frame, part3b, part5 1 each). "outward-permission row": 0 (HEAD: part3 1).
- C2-1's index already has `title` (`id`, `file`, `title`, ...), so RF14/RF31 read an existing field.
- Base: `origin/main` exists (d19be45e). Base 64fdd0d4 is origin/main: no. 11 spec files differ, and HEAD is this branch.
- `refs.py check` on the applied clone: `refs: green`.

## Trail

- Read: both drafts whole at 64fdd0d4; the r1 verdict whole. Applied part3b C4-3 forms, OPTIONS, `approve`, Live decisions, `delivery_blocked`; C4-5 lines; part8 A29 head to WORLDS; frame `at_stop`/`held` rows and the `stops_waived` clause; part3 C3-1 `delivery` revise sentence; part2b C2-1 index.
- Clones: scratchpad t-9739-1/c1 (dry runs), c2 (file 1 then file 2, applied), c3 (file 2 then file 1). `diff -r c2/forge/specs c3/forge/specs` -> no output, `SAME`. `git diff --stat` on c2: 9 files, 69 insertions, 69 deletions.
- Scripts: scratchpad t-9739-1/bin/where.py (Old -> part line -> enclosing heading).
- `python -B forge/tools/refs.py check` (main checkout): output in the hand-back.

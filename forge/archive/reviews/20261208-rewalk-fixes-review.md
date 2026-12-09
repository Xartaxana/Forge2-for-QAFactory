# Plan pass: re-walk fixes RF1-RF14 (draft t-9730 at b6f129bc)

Critic t-9733. Inputs: the draft, its brief, V1-V4, the frame and parts 2b, 3, 3b, 4, 4-2, 5, 8, 10 at HEAD 5235e3ff (none of these files changed since b6f129bc), `factory/RULES.md`, `forge/PRINCIPLES.md`, rulings Q1 (a) and Q2 (a), and the sibling list. Places are given as `<file>:<line>` at HEAD.

## Verdict lines

- RF1: blocker -- one section, one writer, one reader, but the hook's publication half has no road to `permitted` (F2). `permits` has no schema carrier (F6). F7, F8, F9 and F14 are fixes.
- RF2: fit -- A19 names the three starts, as V1 F2 asks.
- RF3: fit -- covers every launch end with no return. `claim_broken: record busy` and `reset failed` fire before any launch (part8:69 S7).
- RF4: fit_with_fixes -- closes the resume half of V2 F2. The neighbour it names (a long wait at G3.P or G5.P) stays open (F10).
- RF5: fit -- `not_sent` has a writer (the delivering performer through `record.py`) and readers (C3-7, C4-8 edges, K5).
- RF6: fit -- the W-214 wording matches its `words`, at home in A32 L4.
- RF7: fit -- the W-221 controls and the W-214 set go to C2-6; A33 names C2-6.
- RF8: fit -- `from` is an existing row field, and frame 2a Derived stales its dependents. The RF13 row is outside this reach (F11).
- RF9: fit.
- RF10: blocker -- an unreadable `lease_place` silently opens the guard (F4). A holder on another host reads as gone (F5).
- RF11: blocker -- nothing asks the publication permission (F1). `retry` after `exited` has no move (F3). F12 and Q1's passages are fixes.
- RF12: fit -- the siblings A20 and C2-4 are right.
- RF13: fit_with_fixes -- F11.
- RF14: fit_with_fixes -- on `--route none` the page is reached only through an index with no carrier (F13).
- one road: blocker -- a publication never reaches the one reader (F2). F7 leaves doors naming a form no one writes. F14 names a second asker for free words.
- factory node: blocker -- with F1 the factory publishes nothing after her yes, while a free agent does (V4 F2). The draft's `free agent:` claim for RF11 fails until F1 is fixed.
- variety: blocker -- F4: on an unknown value the lease falls back silently to a local lease that guards nothing. The draft claims "errs toward waiting".
- probe: none -- a plan gate on spec text, no new behaviour code and no runner with `--root`.
- overall: blocker -- 5 blocking findings (F1-F5), failure_class: capability. The passages read permission and delivery rows but miss the roads that produce them at HEAD.

class completeness: walked every permission reader in the parts (grep `permission` -i over 15 files, every hit read); the resume roads (A1 cut, C4-1 `stopped`, A29's five `claim_broken` kinds, host error); the delivery launch end to end (ask, hook, X5, cut, death, retry, message); the lease across roots (unreadable, unset, another host, lock break); `results.from` under RF8 and RF13.

## Findings

F1 (blocking; RF11b, RF1o). Surface: the producer of a `publish` permission. Input: `accept_target` is a tracker, three items, report approved at G6.P. RF11b writes each item "under its live `permissions` row ... an item with none `not_sent`". A row comes only from `allow` on a `permits` question (RF1o). The G6.P batch carries project places and the branch question, but no `permits` (part3b:51). After her answer "nothing is asked that could have been asked before the stop" (part3b:52), and the X5 permission is "unchanged" by G6.P (frame:116). Output: all three items `not_sent` after her yes. The regex `(ask|question)[^.]{0,80}(publish|publication|outward write|outward_write)` -i finds 0 hits in part3b; with `docs_build.py facts` added it finds 1 (the control). Fix (blocks): C4-3's G6.P batch carries one `permits` entry per outward target of the approved report (`action: publish`, `target` = the `delivery` row's `target`). RF11b and frame `at_stop` cite it.

F2 (blocking; RF1s, RF1i). Surface: the hook's input for publications. C4-5 refuses every publication row and every `publish_commands` entry ("refused like a factory publication row", part3b:89). RF1s opens only "that exact path", and no data maps a command to the `target` that `permitted` compares. Input: the delivery launch runs an MR create under a live `PRM` with `action: publish` for that target. Output: refused, so the write half of O2 stays shut. Fix (blocks): C4-5 names the road. Either a publication row field says where its target is read (data; none means refused with the `ask.py ask` door), or the hook passes a publication row inside the delivery launch while a live `publish` row exists, with X5 matching targets at the return. The choice is the Lead's.

F3 (blocking; RF11b). Surface: recovery after delivery. RF11b tells the states "(a `delivery_blocked` entry per `refused` item) and `exited`". The `retry` executor is "the delivering performer" (part3b:51), and `exited` moves only on stale or shortfall (frame:119). Input: an item refused for rights; she fixes the rights and answers `retry`. Output: no move, nothing resent. Fix (blocks): the stage stays `held` while a `delivery_blocked` entry is open (or `retry` starts one more delivery launch). Name it in frame `at_stop` and in C4-1.

F4 (blocking; RF10, RF10h). Surface: an unknown `lease_place`. "A value that is not a readable folder -> `<work_root>`, printed". Input: two roots name `/team/lease`, and it is unreadable for root B for a while. Output: B runs on a local lease during A's walk, the silent default V4 F1 named. Fix (blocks): the BUSY road of A29 (b). Nothing is launched, `stand lease_place unreadable: <value>; run next again` is printed, stages without the stand go on, and `stand_busy` comes after `stand_wait_s`. K14 and the error-direction line follow.

F5 (blocking; RF10). Surface: liveness across machines. A holder is "proven gone" by pid and start time (part8:67-68). L2 breaks "a lock older than 60 s with a dead pid" (part8:69). Neither names a host, yet RF10 lets her word place the lease on a share. Input: A on M1 holds the lease, and B runs `next` on M2. Output: A's pid is absent on M2, so the stand is marked unknown and taken over mid-walk. Fix (blocks): the holder and the lock carry the host. A holder from another host is "cannot be checked" and is kept until her `stand.py release`. The alternative is to limit `lease_place` to a local folder and name that.

F6 (fix before merge; RF1b, RF1h, RF1o). `permits` (written by the performer, read by `ask.py`) is not added to the C3-1 `questions` fields (part3:19) or to the frame 2a question fields (frame:98). W1 walks typed fields (AR-22). The question's form and the row that fixes `allow`/`go_on_without` are unnamed (a fixed option needs "a row a form or a cause fixes", part3b:51). Fix: add the field (readers `ask.py` and the critic), and name the form (`critical`) and its cause row.

F7 (fix before merge; class of RF1s, RF1t). The `.bin` door "the person's permission naming the file" stays at frame:152, part3b:90 and part5:66 (`grep -c` 1 each; the draft has 0). Fix: these doors read as RF1s does. Same class: A12 "scoped human permission" (part4-2:66) gets a `permissions` row. A28 (c) identity (part8:49) names `permits` as the scope. Otherwise a second file's question is "not asked, the answer cited" (part3b:60) while the hook keeps refusing. C4-3's `free agent:` and `third question:` lines name `permissions`.

F8 (fix before merge; RF1b, RF1i, RF1m). `target` is compared by equality, yet RF1b allows "a tracker project" while `delivery.target` holds a target id (part3:197). Input: "JIRA:QA" against `target: jira`. Output: `not_sent` after her `allow`. Fix: for a delivery, `target` is the `delivery` row's `target`, and RF1m names the action `publish`.

F9 (fix before merge; RF1m vs RF1r). X5 asks for a row that is live now. Input: she allows `ci/nightly.yml`, it is written, then she revokes. Output: a debt for a write already made, against RF1r ("not yet made waits") and C4-3 "work done meanwhile keeps its rows". Fix: `permitted` answers as of the write (the row live at the `delivery` row's `seq` or at the hook's allow), and the revocation is named in the report.

F10 (fix this round; RF4). V2 F2: "The same gap opens after a long wait at G3.P or G5.P before `tests`/`reds`". The L6 page is outside those craft sets (part3:46). Input: G3.P answered two days later, REQ-3 changed meanwhile. Output: `tests` is no resume, so its block has no L6 line. Fix: the first launch after a stop's answer carries RF4's line too.

F11 (fix before merge; RF13, RF13b). (a) Input: TS-1 manual and pending, her verdict row R2 has `from: Q-7`, then TS-1 is revised. `supersedes` never propagates stale (frame:99), so R2 stays live and G6.2 counts it. Fix: R2's `from` also carries the pending row's `from`. (b) "A question naming that run's `attempt` and build" has no field, so code would read text (AR-29). Fix: its `holds` names that pending `results` row. (c) `person_confirmed` already means her build confirmation (part4-2:31, part3b:17). Fix: give the verdict another name or state that it is the same fact.

F12 (fix before merge; RF11b). (a) No block line tells the relaunched `report` performer which items to deliver and under which answer. (b) The move on an X5 debt at the return is unstated. (c) The `unknown` row is written after the attempt (part3:203), so a death between send and row leads to a second send. Fix: a block line `deliver: approved by <qid>, items <ids>`; the debt named with its move; an `unknown` row with the attempt written before each send.

F13 (fix this round; class of RF14, sibling C3-2). `--route none` prints "the craft page index" (part3b:7). The phrase has 1 hit across the parts; the control is the same grep finding that line. The index has no carrier, so nothing leads to the `bug` page's verification text by its purpose. Fix: name the index's form (one purpose line per page).

F14 (fix this round; RF1x). "The performer puts one question" names an asker who may not exist when she speaks (at a stop, between launches). The free-words waiver and revocation (part3b:51, :55) name no asker. Fix: RF1x cites that road ("confirmed by one question, as C4-3 confirms a waiver"). Proposed node, owner the Lead: one asker for all three.

## Seam and class notes

- Lead's siblings. A10 (3): `stand.lease_place` joins `docs_place`/`evidence_place` under `person_outside_roots` (part4-2:42), not the `person` group (matching RF10c, RF10g). C3-2: right, and F13 adds route `none`. A20, C2-4: right. Missing from the list: F1's C4-3 clause, F2's C4-5 clause and F7's sites.
- Q1 (a) needs these passages: a C4-3 `notice` row with no options, exempt from "fewer than two moves" (part3b:51); a closed carrier on its question row (else "Open questions" lists it); a K row; and RF11, RF11b and RF5b naming it. Q2 (a): RF10g agrees with RF10c.
- Apply: draft order finds RF1m's Old twice; with RF1m first, all 68 anchors are found once (as the Lead's dry run found). The readers line at part8:203 stays, as the draft notes under similar.

## Spot-checks

- A parser counted each of the 68 Olds and anchors once in its named card at HEAD (68 parsed, 68 `**RF` headings).
- The next K numbers are free: C4-1 K12, C4-2 K9, C4-3 K18, C4-4 K14, C4-8 K5, C3-1 K14, A29 K14.
- `lease_place|not_sent|record.permitted` hit only V4, the brief and the draft (that hit is the control). `PRM` and `permits` give 0 hits in the spec.
- `re-read the sources` occurs once in part10, in A37 L6. W-214 and W-221 match `forge/owner-words.yaml`.

## Trail

- Read: the brief and draft whole; V1 whole; V2 F1-F3; V3 F1-F4; V4 verdicts, findings and notes; frame 2a and 2e; part3 C3-1 extract, C3-3 predicates, C3-6:144-160, C3-7; part3b C4-1 extracts, C4-3 whole, C4-5 extracts; part4-2 A10 (3), A12, A19, A20; part8 A29 head to LOCKS, A28 (c); part10 A37 L6.
- Scripts: `anchors.py`, `where.py` and `cross.py` in scratchpad t-9733-1. `cross.py` printed draft order `[('RF1m', 2)]` and RF1m first `[]`. `git diff --stat b6f129b HEAD -- forge/specs/`: only parallel-sessions drafts changed. There is no `origin/main` ref, so the base check is: no.
- `python -B forge/tools/refs.py check`: output in the hand-back.

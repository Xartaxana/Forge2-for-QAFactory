# Brief: spec fixes from the re-walk of the 27-28.11 scenarios (phase 5, 08.12.2026)

Author: the Lead. Source verdicts (read each finding whole before drafting its passage):
- V1 `forge/specs/reviews/20261208-rewalk-scenarios-1.md` (t-9724, rows 1-7)
- V2 `forge/specs/reviews/20261208-rewalk-scenarios-2.md` (t-9725, rows 8-14)
- V3 `forge/specs/reviews/20261208-rewalk-scenarios-3.md` (t-9726, rows 15-21)
- V4 `forge/specs/reviews/20261208-rewalk-scenarios-4.md` (t-9727, seams, parallel, bug check)

Deliverable: one draft `forge/specs/20261208-rewalk-fixes-draft.md` in the passage form of
`forge/specs/20261208-spec-walk-prestart-gaps-draft.md` (`**RFn** <part>, <card/place>. Old: «...» New: «...»`, or
`Insert after: «...» New: «...»`; the first word of the place is `frame` or `partN`; nothing follows the closing » of a New).
Each Old is unique in its part at HEAD (count it with `grep -cF`). At most 40,000 bytes; past that, hand back `decomposable:`.

## Lead rulings (settled; draft them, do not reopen)

- O3 stays open: V1 F1 holds. Frame 2a lists `passes` and no permission section (`grep -c` below), and C4-3 writes
  a pass only for a refused step. V4's "O3 fit" read the pass half only.
- O2 stays open until RF11: V2 is right that the per-item contract is written (C3-1 `delivery`, C3-7 Receipts,
  C4-8 K1/K2); V4 F2 is right that no launch performs the writes after G6.P.
- O1 and O4 close after this round (V1, V2, V3, V4 agree); not this draft's work.

## Items (each: the smallest passage set the finding names; the finding's own "smallest fix" is the starting point)

1. RF1 (V1 F1, blocking). A `permissions` section: frame 2a Sections and C4-3. Writer: `ask.py` only, from a trusted
   live answer; a row names scope (paths or a named outward action and destination), story, the answer it came from;
   revoked like a pass (history kept). Every reader names that section: X5 / `outward_permitted` (C3-3), C4-5 K2
   `outward_write` door, C3-1 and C3-7 `delivery.permission`, A2 (door, inline tests, edges), A10, A35 branch switch,
   C4-3 revocation line. Matching her words to paths is the role's judgment written into the row, never code reading
   meaning (AR-29).
2. RF2 (V1 F2). A19 Delivers: START.md names the three starts (`start --route story`, `--stage <entry>` with supplied
   material, `--route none` when no route fits).
3. RF3 (V2 F1, blocking). Every launch end with no `cut` event (A29 (a) `claim_broken`, stale claim,
   `run_stage.py release`, host launch error -> `no_move`) relaunches through C4-1's resume check. One clause in A29 (a)
   plus one in C4-1 edges.
4. RF4 (V2 F2, blocking). The C4-1 `stopped` relaunch block re-reads saved requirement sources by A37 L6 (it names
   L6, it does not copy its text).
5. RF5 (V2 F3). An item never sent (no permission, unreachable): C3-1 `delivery` state gains a value for it with its
   reason; C3-7 report line and C4-8 edges name it.
6. RF6 (V3 F1). A home for owner word W-214 (a message shown is shown for the person: readable for long enough;
   the same facts elsewhere do not make it met). Put it where the oracle rule lives (A32 or A33; pick one, name it in
   the other only if needed), cited `W-214`.
7. RF7 (V3 F2). The carrier of "craft acceptance examples" (A33 head): C2-6 gains the seeded sets W-221 asks for
   (clean, wrong parameter, two independent violations, failed prerequisite) and the W-214 example; A33's sentence
   names C2-6.
8. RF8 (V3 F3). A revised test's earlier results stop counting: `runs`/`results` (C4-4) and `probes` (C4-2) name the
   test row they ran (`from`), so frame 2a's Derived staling reaches them; G6.2 counts no result of a superseded test.
9. RF9 (V3 F4). On route `none` (no due stop) an unidentified build that a check depends on is asked at first need
   through `ask.py` (C4-1 keys, resume text; C4-3 "Outside those stops" line).
10. RF10 (V4 F1, blocking). Stand lease across work roots: key `stand` gains `lease_place` (default `<work_root>`;
    a shared place by her word or found practice, 2e); work roots naming one place share one lease; A29's deferring
    bullet is replaced by that rule plus the mixed-runs line V4 F1 quotes.
11. RF11 (V4 F2, blocking). After G6.P approved: one delivery launch of the `report` performer, X5 at its exit over
    the new `delivery` rows, a cut -> relaunch that re-checks `unknown` rows first (C3-7), item states told through
    `ask.py`, then `exited` (frame 2a and C4-1 `at_stop`; C3-7 report line reads the delivered states).
12. RF12 (V4 F3). C3-5 `manual_pass_report` default form gains steps as performed, in order, from a stated start, each
    observation tied to its step (a tool's trace or log linked where one exists).
13. RF13 (V4 F4). C3-3 `result_per_obligation`: a `results` row closing a `pending` also counts when it names a
    trusted live answer (C4-3) bound to that run's `attempt` and build; A25's deferring bullet is replaced.
14. RF14 (V4 F5). C2-5 `bug` page: verifying a filed bug's fix (its text is the state before the fix, the expectation
    from the requirement source; outcomes confirmed / same bug / another defect / not yet possible; a green on a build
    not identified, or with the original failure unestablished, is "not yet possible"; identity asked per A9's opening).

## Out of scope

Exam zone and memory work (W-375); the board rows O1-O4 and plan.json (the Lead sets them); factory/ code; any card
not named above (a sibling found goes into the hand-back as `similar:`, not into the draft).

## Readers of the touched files (`python -B forge/tools/dispatch.py context --all --owns <9 parts>`, HEAD b7dedf4e)

Frame, part2b, part4, part4-2, part8, part10: `forge/board/plan.json`, `forge/refs.json` (2 each); part3, part3b,
part5: `forge/board/plan.json` (1 each). New names: `lease_place` 1 hit (V4 only), a new delivery state 0 hits
(`not_sent` grep, forge/specs factory .claude).

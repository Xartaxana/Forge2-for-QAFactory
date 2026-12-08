# Applied-diff review: re-walk fixes on the spec parts (D-47HOU on L-159JGZ)

Critic t-9750. The diff is `git diff 3495bc4..6a59291` over the spec parts and the two re-walk drafts. Only the S1-S6 surfaces of verdict t-9745 (`forge/specs/reviews/20261208-rewalk-fixes-rereview-2.md`) are judged as now applied, with S1 judged in D-47HOU's words (architect queue section "L-159JGZ reopened"). The apply check is also judged. The D-41 clause of RF1i is work-list record L-161JGZ and is not judged here. The findings are F1-F3.

## Verdict lines

- S1: fit_with_fixes -- the applied RF1i is D-47HOU's text: "`at` the `seq` of the latest pre-send row of its chain at or before it (C3-7 Receipts writes one before each send; a re-check revise writes none and so keeps its send's; a row with no pre-send row before it uses its own `seq`; D-47HOU)". t-9745's input now gives `at` 50 -> `none` -> a debt. The old wording "first row of" is gone from the parts and drafts. One neighbour is open: no data field marks a "pre-send row", so a hung-send revise can be read as one (F1, fail-closed, does not block).
- S2: fit_with_fixes -- RF11b now carries t-9745's wording: "a relaunch tells only the states changed since the last message, an item with an open `delivery_blocked` entry is not asked again". The RF11c row covers the case. A `retry` launch whose item is refused again can read as "unchanged", so it exits without asking her (F2, does not block).
- S3: fit -- RF10 adds "(the answer runs `stand.py release` with the answer id as its reason)". K15 gains "her `stand.py release` from the printed door -> the lock removed first, then L2 taken alone". Both agree with RF10j ("Other takes") and K6 ("her release clears all and marks unknown").
- S4: fit_with_fixes -- RF10d's Old now runs over the old parenthesis. The L2 line reads "(C3-1's form; the 60 s break only for a lock of this host; a lock of another host, or whose `host` cannot be read, is never broken by age, its busy goes the BUSY road: ACROSS WORK ROOTS)". "the same 60 s break" has 0 hits in part8. But four sibling sentences in A29 still name only "another host", and K15 has no unreadable-host row (F3, does not block).
- S5: fit -- the applied C4-5 K6 adds the D-45HOU row. A live `publish` row for `jira-qa` only lets an MR create through in the delivery launch, and its return gives an X5 debt on the `gitlab-mr` `delivery` row, named in the report. This matches RF17's text.
- S6: fit -- draft 1's test line reads "C4-3 K18-K21 (RF1z)". The applied part3b has K21 once.
- tests: fit_with_fixes -- each test is judged against its passage.
  - C3-1 K14 holds both D-47HOU cases (a revocation at 45 between pre-send rows 40 and 50 -> `at` 50 -> `none`; the same inside one launch). It also keeps the 40/41/42 case, which still reads `at` 40 under the new rule.
  - A29 K15 has the CLI-door row back. It has no row for a lock whose `host` cannot be read (F3).
  - C4-5 K6 has the any-destination row.
  - The RF11c row has the relaunch case. It has no case for a `retry` that is refused again (F2).
  - probe: none -- spec text on a plan-like gate; no runner with `--root`.
- apply: fit -- a scratch clone at 3495bc4 took both drafts from 6a59291 and ran the Lead's order (RF1m; file 1 `--skip RF1m`; file 2). Every line read `old 1` (1 + 49 + 46 passages). The nine parts are byte-identical to 6a59291 (`cmp`). A dry run on the applied tree shows every one of the 96 New texts present exactly once (`new-present 1`), so no passage is lost or doubled. RF1m's Old shows 3 hits after apply because later News contain it, which is why it is applied first. There are no CR bytes before or after.
- siblings: fit_with_fixes -- C3-1 permitted readers (RF1i) and C4-5 K6 are consistent. C4-3's revocation line ("`permitted` reads as of the write") stays true. C3-7 Receipts is the producer of the pre-send row and leaves its shape open (F1). For C4-1 `at_stop`, see F2. For A29 LOCKS AND ORDER, see F3.
- one road: fit -- no text this round branches on a project, tracker or language. The host test reads the lock's own field.
- factory node: fit -- the `project differs:` and `free agent:` lines of A29, C3-7 and C4-5 are untouched and stay true.
- variety: fit_with_fixes -- an unreadable lock `host` now has a road in RF10d, but the tried rule and the release take do not name it (F3). An unknown row shape at X5 is F1.
- duplication and consistency: none found: searched the parts and drafts for restatements of X5's `at` ("first row of", "supersedes` chain", "as of the write", "already made keeps", "revoked later"). The only hits are RF1i, RF1m (part3 line 91) and C4-3, and all are consistent.
- code quality: n/a -- spec text, no code.
- overall: fit_with_fixes -- 0 blocking findings, 3 fix-before-merge findings (F1-F3).

class completeness: walked these places.
- Each `delivery` row shape X5 can meet in a chain: the pre-send `unknown`, a hung-send `unknown`, a `recheck` found/absent/impossible, `confirmed`, `refused`, `not_sent`.
- Each launch that puts the states message: the first launch, a cut relaunch, an X5 relaunch, a `retry` launch.
- Each A29 sentence on a foreign lock: ACROSS WORK ROOTS, L2, the tried rule, Other takes, edges, K15.
- The test pointers of RF1k, RF1z, RF10h, RF11c and RF19.

## Findings

F1 (fix before merge, not blocking; C3-7 Receipts as producer, RF1i reader; card C3-1/C3-7).
- Surface: the row shape X5 uses to find "the latest pre-send row".
- C3-7 Receipts writes the pre-send row "`unknown` with the attempt". It also says "sent with no settled answer (a hung create, a timeout) -> `unknown` with the attempt", and it does not say whether that outcome is a revise. A revise of that kind has the same shape (state `unknown`, `attempt`, no `recheck`). No field marks a pre-send row.
- Input: pre-send row seq 40 (PRM-1 live). She revokes PRM-1 at 41. The create times out, and the performer revises the row to `unknown` with the attempt (seq 42). In the relaunch, the re-check finds the MR, giving a `confirmed` revise with `recheck` (seq 50).
- Wrong output: X5 takes 42 as the latest pre-send row -> `none` -> a debt. Each relaunch repeats it until `refusal_relaunch_max` and then `no_move`, for a write made under a live permission. Expected: `at` 40 -> PRM-1 -> met (RF1r; K14's 40/41/42 case).
- The error is fail-closed, so it does not block.
- Fix (producer side, so D-47HOU's RF1i words stay): in C3-7 Receipts, "sent with no settled answer ... -> its pre-send row stays `unknown` with the attempt, no revise". So a pre-send row is an `unknown` row with no `recheck`. RF1k K14 may add "a hung send leaves one `unknown` row".

F2 (fix before merge, not blocking; RF11b, RF11c row; C4-1 `at_stop`).
- Surface: who is told on a later launch.
- Input: I2 is `refused` (no rights), entry Q-7. She answers `retry`, which closes Q-7, and the retry launch is refused again (`refused` -> `refused`).
- Wrong output: if the retry launch counts as "a relaunch", I2's state did not change since the last message. Nothing is told, no entry is open, and "none open -> `exited`" applies, so her `retry` ends with no question. Expected: a new `delivery_blocked` entry for I2.
- Fix: in RF11b, "a relaunch after a cut or an X5 debt tells only ...; a `retry` launch tells every item it was launched for". The RF11c row adds "`retry` refused again -> a new `delivery_blocked` entry, `held`".

F3 (fix before merge, not blocking; A29 LOCKS AND ORDER, ACROSS WORK ROOTS, K15).
- Surface: a foreign or unreadable L2 lock.
- RF10d alone names "or whose `host` cannot be read". The tried rule (RF10i: "a holder of another `host` -> the line names the door ..."), Other takes (RF10j: "removes another host's L2 lock"), the ACROSS WORK ROOTS bullet and the edges ("another host's lock -> the BUSY road") name only another host.
- Input: an L2 file with an empty `host`, seen from M2.
- Wrong output, on the tried rule's literal reading: the plain `stand lock busy: <holder>; run next again`, with no `stand_wait`, no `stand_busy` question and no door, repeating every `next`. `stand.py release` is not said to remove it either. RF10d's specific clause wins on a careful reading, so this does not block.
- Fix: RF10i "a holder of another or unreadable `host`". RF10j "another host's, or an unreadable `host`'s, L2 lock". K15 adds "a lock with no readable `host` -> not broken at 61 s, the door printed, `stand_wait` once".

## Seam and class notes

- F1's fix lands in C3-7 (producer), so RF1i keeps D-47HOU's words. If the Lead prefers a field such as `presend: true`, that is a new C3-1 field and needs its writer and reader named. The Lead decides which.
- Outside S1-S6, for the Architect only, not judged: an X5 debt on an already-made write (S5's row) has `at` fixed at its pre-send seq. So no later answer cures it, and the relaunches end in `no_move`. Whether that is the intended road under D-45HOU is the Architect's to confirm.

## Spot-checks

- The old `at` wording is gone: `grep -o "first row of|supersedes. chain|as of the write|..."` over the parts and drafts gives no "first row of" hit. The same command hits "as of the write" (part3 line 91) and "already made keeps" (part3b line 55), which serves as the positive control.
- The S4 phrase: `grep -ciF "the same 60 s break"` on part8 gives 0, and "the 60 s break only" gives 1 (control).
- Host siblings: in part8, "cannot be read" appears once (RF10d), and "another host"/"another `host`" appears in 4 other sentences.
- CR bytes: 0 in all 11 files at both commits. Control: `printf 'a\r\n' | grep -c $'\r'` gives 1.
- The draft diff touches exactly RF1i, RF1k (S1), RF11b, RF11c (S2), RF10, RF10h (S3), RF10d (S4), RF19 (S5) and the file 1 test line (S6), with no other passage.

## Trail

- Read: verdict t-9745 whole; the architect queue section "L-159JGZ reopened"; the draft diff whole; applied part3 C3-1 lines 23 and 29 and C3-7 whole; part3b C4-1 `at_stop` and test row, C4-3 line 55, C4-5 K6; part8 A29 lines 62-91; RF17 and RF1m.
- Clone `scratchpad/t-9750-1/c1` at 3495bc4 with the drafts from 6a59291:
  - `apply.py draft.md --only RF1m --do` -> `RF1m part3 Old old 1 new-present 0`, `written 1`.
  - `--skip RF1m --do` -> 50 lines, the only non-`old 1` line being `written 8`.
  - `draft-2.md --do` -> 47 lines, the only non-`old 1` line being `written 8`.
  - `cmp` against `git show 6a59291:<part>` -> `SAME` for all 9 parts.
  - Dry run of both drafts on the result -> `66 old 0 new-present 1`, `29 old 1 new-present 1`, `1 old 3 new-present 1` (RF1m).
- `git diff --numstat 3495bc4..6a59291 -- forge/specs`: the parts total +70 -70; the drafts total +9 -9.
- `python -B forge/tools/refs.py check` in the main checkout: the output is in the hand-back.

# Plan re-review 2: re-walk fixes, last round (D-45HOU on L-159JGZ)

Critic t-9745. The fix diff is `git diff 64fdd0d4..e6f87402` of drafts 1 and 2. It is judged against the verdict t-9739 (`forge/specs/reviews/20261208-rewalk-fixes-rereview.md`, R1-R6) and D-45HOU (`forge/owner-words.yaml`; architect queue section L-159JGZ). Only text this round touched is judged. The findings are S1-S6.

## Verdict lines

- R1: fit -- RF1i adds "`action: publish` with no `target` -> the latest live `publish` row of the story, any target". RF17 reads "that row id". RF1k K14 adds the no-target call. The input of t-9739 R1 (live PRM-1 `gitlab-mr`, `permitted(story, "publish")`) now returns PRM-1, as RF19 K6 expects.
- R2: fit_with_fixes -- RF10, RF10d, RF10h K15 and the new RF10i-RF10k cover every point of t-9739 R2: `stand_wait`, `stand_busy`, the printed door, release as the one take, and K15. Two points stay open: the `stand_busy` "release" answer names no act, and K15 lost the CLI-door row (S3). RF10d's fix went into the wrong parenthesis, and a lock with an unreadable `host` has no road (S4). Neither blocks.
- R3: blocker -- the chain-head `at` (RF1i, K14) closes the re-check-found case. It misjudges a re-send after a revocation, which fails open on the one destination judge (S1).
- R4: fit_with_fixes -- RF11, RF11b and the producer table name the delivering performer, before its return. This matches C4-3's `delivery_blocked` cause row ("asked by the delivering performer"). But every relaunch after an X5 debt tells the states again and asks open entries a second time (S2, does not block).
- R5: fit_with_fixes -- RF37 now applies "in a launch or between launches", and K21 is in RF1z. File 1's RF1z test line still says K18-K20 (S6, does not block).
- R6: fit -- the draft-2 RF15-RF16 test line names C4-3 K18 (`permits` copied) and K19 (`closed: shown`). Both rows assert these in the applied RF1z.
- D-45HOU addition: fit_with_fixes -- RF17 says it in words: any live `publish` row opens the hook for any destination in the delivery launch; the hook judges the launch and the story; X5 judges the destination per `delivery` row; a destination with no row is an X5 debt named in the report. No row tests that road (S5, does not block).
- tests: fit_with_fixes, judged against their passages.
  - C3-1 K14 matches RF1i, except the re-send case (S1).
  - A29 K15 matches RF10, RF10i and RF10k. The CLI door row was dropped (S3).
  - C4-3 K21 matches RF37. Its test pointer is missing in file 1 (S6). It is no duplicate of K18: K18's "unprompted words" row names no asker and no in-launch case.
  - C4-5 K6 matches RF17's allow and refuse. It has no row for the any-destination road (S5).
  - probe: none -- plan gate on spec text, no runner with `--root`.
- siblings: fit -- A29's L2 tried rule, "Other takes" and edges are changed (RF10i, RF10j, RF10k). C4-3's `delivery_blocked` cause row is consistent with R4's asker. The producer table in file 1 section 1 gains the states message row. RF5b (C3-7) and RF27 (`notice`) point to C4-1 and stay true.
- one road: fit -- the hook's road keys on the launch kind and the story, never a tracker. The host comparison in RF10i is no project or language branch.
- factory node: fit -- A29's `project differs:` and `free agent:` lines are untouched and stay true. C4-5's "refuses only an outward write without the person's row" bounds its refusals and stays true with RF17.
- variety: fit_with_fixes -- an unreadable lock `host` gets no road (S4).
- apply: fit -- on clone c1 at e6f8740, RF1m was applied first, then file 1 `--skip RF1m`, then file 2. RF1m has 1 line, file 1 the rest 49, file 2 46. Every line reads `old 1`. Clone c2, in reverse order (file 2, RF1m, file 1 rest), is byte-identical. Each new Old falls in its named card. `refs.py check` on c1: green.
- overall: blocker -- 1 blocking finding (S1), failure_class: spec. S1 is t-9739 R3's own fix wording, applied as written.

class completeness: walked these places.
- Every `seq` X5 can take for a `delivery` row: the first send, a hung send, a re-check that found the item, a re-send after a re-check proved it absent, and a `retry` after `delivery_blocked`.
- Every remover of another host's L2: the `stand_busy` answer, the CLI door, the 60 s break. Also the lock's `host` field: this host, another host, unreadable.
- Every launch that puts the states message: the first launch, a cut relaunch, an X5 relaunch, a `retry` launch.
- The test pointers of RF1k, RF1z, RF10h, RF19 and RF37.

## Findings

S1 (blocking; RF1i X5 `at`, RF1k K14; C3-7 Receipts).
- Surface: the `seq` X5 judges a `delivery` write at.
- The rules: RF1i sets X5's `at` to "the `seq` of the first row of the item's `supersedes` chain, the pre-send row". C3-7 (RF26) writes a pre-send `unknown` row "before each send". It also allows, after a re-check proves the item absent, "a new attempt under the item's permission (X5)". C3-1 makes "a later outcome for the same item and destination a `revise` of its row". So a re-send stays in the first send's chain.
- Input: G6.P with I1 -> `gitlab-mr` (PRM-1) and I2 -> `jira-qa` (PRM-2). I1's pre-send row is seq 40, then the create hangs and the launch is cut. She revokes PRM-1 (seq 45). In the relaunch, the re-check proves I1 absent. A new pre-send revise is written (seq 50) and the MR is created. The hook allows it, since PRM-2 is a live `publish` row (RF1i no-target clause, RF17). The `confirmed` revise is seq 52.
- Output: X5 reads `at` 40, finds PRM-1 live and marks the row met.
- Expected: `at` 50 -> `none` -> an X5 debt named in the report. This follows D-45HOU, RF1r ("one already made keeps it", and this write was not yet made at 45) and section 1's check "a permission reads as of the write (RF1i)".
- With D-45HOU, X5 is the only judge of the destination. So an outward write after her revocation passes unseen. The same holds for a `retry` launch after a `delivery_blocked` entry.
- Fix (blocks): in RF1i, `at` becomes "the `seq` of the first row of the chain carrying the write's attempt (the pre-send row of that send, C3-7 Receipts); a `recheck` revise that found the item keeps its send's pre-send row; a row superseding none its own `seq`". RF1k K14 adds a row: "re-check proved absent, a new pre-send row (seq 50) after the revocation (seq 45) -> X5 reads `at` 50 -> `none`, a debt".

S2 (fix before merge, not blocking; RF11b, RF11; C4-1 `at_stop`).
- Surface: who asks the states message, on a relaunch.
- The rule: RF11b makes the message "the delivering performer['s] last act before its return", with X5 run after it, and "an X5 debt there -> `refused` ..., the relaunch naming the item".
- Input: I2 is closed by the destination, so `delivery_blocked` entry Q-7 is open. I3 has an X5 debt.
- Output: the relaunch's last act puts a second message, with a second `delivery_blocked` entry for I2. That is two open questions on one item, and up to `refusal_relaunch_max`+1 messages.
- Fix: in RF11b, "a relaunch tells only the states changed since the last message; an item with an open `delivery_blocked` entry is not asked again". The RF11c row adds that case.

S3 (fix before merge, not blocking; RF10, RF10j, RF10h K15).
- Surface: who removes another host's L2 lock.
- The rules: RF10 lets "her `stand_busy` answer 'the holder is gone: release', or the door the line names" remove the lock. RF10j calls `stand.py release` "the one take that removes another host's L2 lock". A29 (b) names no act for the "release" option, and A29 (b) is untouched.
- Input: a builder implements the answer as (b)'s holder drop under a tried L2.
- Output: the foreign lock is tried, found busy and kept. The line repeats.
- The old K15 row "her `stand.py release` -> holder and lock removed" was replaced by the answer row, so the CLI door has no row now.
- Fix: in RF10, add "(the answer runs `stand.py release` with the answer id as its reason)". K15 adds "her `stand.py release` from the printed door -> the lock removed first, then L2 taken alone".

S4 (fix before merge, not blocking; RF10d, A29 LOCKS AND ORDER).
- Surface: the L2 break rule. t-9739 R2 asked that RF10d's second parenthesis read "the same 60 s break for a lock of this host". The phrase went into the new first parenthesis instead.
- The applied line still ends "(C3-1's form, the same 60 s break)", with no qualifier. C3-1's break is "a lock older than 60 s with a dead pid broken".
- Input: an M1 lock (pid 4242) as seen on M2. Pid 4242 is not running on M2, so the unqualified clause breaks it. The first parenthesis forbids that. The specific clause wins on a careful reading, so this does not block.
- The neighbour on the same surface: a lock whose `host` cannot be read (an empty or torn file) has no road. Read as this host, it takes the break.
- Fix: RF10d's Old extends over " (C3-1's form, the same 60 s break)". New: "(C3-1's form; the 60 s break only for a lock of this host; a lock of another host, or whose `host` cannot be read, is never broken by age, its busy goes the BUSY road: ACROSS WORK ROOTS)".

S5 (fix before merge, not blocking; RF17, RF19 C4-5 K6). The D-45HOU behaviour has no row: any live `publish` row opens the hook for any destination, and X5 then makes a debt for a target with no row. K6 tests only the same target, a revoked row and another launch. Fix: K6 adds "a live `publish` row for `jira-qa` only, an MR create in the delivery launch -> allowed and journaled; at its return an X5 debt on the `gitlab-mr` `delivery` row, named in the report".

S6 (fix before merge, not blocking; file 1, the test line after RF1z). It reads "C4-3 K18-K20 (RF1z)", but this round added K21 to RF1z. Draft 2's RF37 line names K21; file 1's pointer does not. Fix: "C4-3 K18-K21 (RF1z)".

## Seam and class notes

- D-45HOU says "R2 by the critic's wording: only her answer at `stand_busy` removes another host's lock". The Lead also keeps the printed door (`stand.py release`). This follows t-9739 R2's own text, which named the door and release as the take. Both roads are her word ("only her word removes it"). If the Architect meant the answer alone, the door in RF10 and RF10i goes. That reading is the Architect's to confirm; this verdict does not decide it.
- S1's defect is in t-9739 R3's fix wording ("the first row of the item's `supersedes` chain"). It is a residual of the earlier verdict, fixed in this round's text (RF1i). No node is proposed.
- Untouched text, not a finding here: on another host's L2 busy, S2 (claim broken) runs before S3. So a stand-free move is also blocked while such a lock sits. This needs a broken stand claim at the same time, and I do not judge it blocking. It is named for the Architect only if the Lead agrees.

## Spot-checks

- Phrases this round removed, counted with `grep -ciF` over the applied parts on c1. Positive control: the same grep on draft 2 at 64fdd0d4, 1 hit each. Results:
  - "removes it too": 0
  - "<host>/<pid>; run next again": 0
  - "those row ids": 0
  - "between launches, the session": 0
  - "stand lock busy": 3 (control).
- K21 is free: `grep -c K21` gives 0 in part3b at e6f8740 and 1 in c1.
- Card placement: K14 is at part3 line 29 (C3-1, lines 17-36). K21 is at part3b line 59 (C4-3, lines 49-66). RF10i-RF10k are at part8 lines 69 and 86 (A29, lines 62-91).
- Re-send under the item's permission: C3-7 Receipts says "proven absent ... -> a new attempt under the item's permission (X5)", and RF26 says "before each send". This is read on c1, part3 C3-7.

## Trail

- Read: the diff whole; t-9739 whole; D-45HOU (owner-words.yaml row) and the L-159JGZ section. Read on c1: part8 A29 lines 62-91, part3 C3-1 lines 22-29, C3-7 Receipts, part3b C4-1 `at_stop`, C4-3 forms and keys, C4-5 lines.
- Clone c1 (scratchpad t-9745-1): `apply.py draft.md --only RF1m --do` -> `RF1m part3 Old old 1`, `written 1`. `--skip RF1m --do` -> 49 lines, `written 8`. `draft-2.md --do` -> 46 lines, `written 8`. `grep -v " old 1 "` printed only the `written` lines. `git diff --stat`: 9 files, 70 insertions, 70 deletions.
- Clone c2: reverse order, then `diff -r ../c1/forge/specs forge/specs` -> `SAME`.
- `python -B forge/tools/refs.py check` on c1 -> `refs: green`. In the main checkout, the output is in the hand-back.

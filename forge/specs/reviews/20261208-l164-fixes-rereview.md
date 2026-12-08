# Re-review: L-164JGZ fixes draft r1 against verdict t-9756JGZ findings 1-8

Critic t-9759JGZ. Scope: the fix diff `git diff 0876dfb..9e1f0ee -- forge/specs/20261208-l164-fixes-draft.md` (77 insertions, 44 deletions), read against findings 1-8 and the header nit of `forge/specs/reviews/20261208-l164-fixes-review.md`, and against D-49HOU (`forge/owner-words.yaml`, kind `decision`, scope `factory`). Text the diff did not touch is out of scope. The four target parts are byte-equal between 0876dfb and HEAD 9e1f0ee (`git diff --stat 0876dfb HEAD -- forge/specs/` touches only the draft, the landing draft and the review).

## Verdict lines

- apply: fit -- I ran a dry apply on scratch copies (`git show HEAD:`) of the frame, part3, part3b and part8. All 25 Olds and anchors were found exactly once, including the new LF4m, LF4n and LF4o. After a full apply all 25 News are present once. No passage's Old sits inside another passage's Old or New in the same part. CR bytes: 0. No `###` line changed. Changed lines: frame 1, part3 8, part3b 6, part8 5.
- 1: fit -- LF4c gives the G6.P road a post-answer carrier. Once every `outward_unpermitted` entry of that return is answered: the `report` performer revises Goes outward, `docs_build.py facts` is rewritten, the critic re-reads, D1 runs, and one `notice --doc` carries the report to her before the move. Each step is an existing producer: `ask.py ask ... [--doc <id>]` (C4-3), and the `notice` form "such as the delivery states after G6.P". LF4n (C3-5 Order) and LF4o (deps N4) carry the same moment. K14 checks the round row's `doc_sha256`, the notice and both ends. Possible blocker traced and cleared: G6.P may already have spent F8's two rounds. That does not starve the re-read, because part3 C3-5 says "with rounds spent the re-read still runs, findings to the report". So D1 is reachable. Comparison and night modes have no delivery launch (C4-1 `at_stop`: "no outward item (... comparison, night) -> no delivery launch"), so no unasked G6.P case exists. One wording residual: finding A.
- 2: fit -- LF4k keys the mark on the write's own record facts: an `outward_unpermitted` question row, or a `passes` row over X5, live or revoked. "Such a row is never listed by its state alone." K9 (LF4l) gives the revoked output `withdrawn <answer id> by Q-9`, read from C4-3's stale `why` ("revoked: answer <qid>"). The edge holds. Residuals in the same surface: finding B (an id name) and finding C (the gate after a revocation).
- 3: fit -- LF4m adds the K20 clause "X5 at the delivery launch's return owes no debt on them ... so no `outward_unpermitted` question". A build that keeps the old RF1m now fails K20.
- 4: fit -- LF1c's case is now an `unknown` revise with `recheck` at 50, and `at` 40 -> met. A reader that treats every `unknown` row as pre-send reads `at` 50. At 50, PRM-1 (revoked at 41) is not live, so that reader gets a debt instead of met: the case kills that mutant. It is no longer a near-duplicate of the 40/41/42 row (read in scratch part3 C3-1 K14).
- 5: fit -- LF4e's cell now reads "none (no later row is live at its `at`; her pass only, C4-1 `refused`)". That matches the header "door (besides `passes`; D1 none)", read in scratch part3.
- 6: fit -- the precedence is stated in LF4b: no `retry` launch while the row's `outward_unpermitted` entry is open, and `leave_open` wins. After `accept`, a `retry` writes only under a live `publish` row, else `not_sent`, which is the existing C4-1 "an item with none `not_sent`". A `refused` row gets its own text and option wording (LF4f, K22). K14 covers all three ends.
- 7: fit -- section 3 proposes a node with an id and an owner: L-161JGZ widened with the cure-or-D-49HOU question and a test that turns C4-1 K14's last clause into that node's answer, executor lead. Measured in `forge/worklist.yaml`: L-161JGZ is `state: open`, `for: lead`, and its text is not widened yet. That write is the Lead's, through the store's tool.
- 8: fit -- LF4f writes "one `passes` row as above (rule X5, `rows` that `delivery` row)". The C4-3 list sits above it in the same card (part3b line 51: list at offset 10192, insertion at 11880).
- header nit: fit -- the apply line names LF1c, LF3c, LF4f, LF4g, LF4j, LF4n and the anchors of LF4h, LF4i and LF4l as still reading 1 after apply. My second dry run matches exactly. LF4k, LF4m and LF4o read 0.
- D-49HOU: fit -- all ten clauses now have a passage and a K-row. "Report keeps naming ... accepted by her afterwards" is carried by LF4c, LF4j, LF4k, K9 and K14. "Away or comparison" is the stop line (LF4b; small choice 8).
- border: fit -- every hunk maps to findings 1-8, the header nit or the Q1/Q2 marks (section 3). Two new Olds (LF4n, LF4o) and one new K20 Old (LF4m) were added, and nothing outside the findings. No new road: the carrier reuses the existing producers listed under finding 1. Size: 41597 B, over the 40,000 B draft cap. Commit 9e1f0ee names this ("kept whole"). Whether to accept it is the Lead's call, not this verdict's.
- tests: fit_with_fixes -- K9, K14, K20, K22 and the LF1c case each discriminate their claim. No K-row covers finding C. probe: none -- spec text on a plan gate; no runner with `--root` (forge 2: tool none yet).
- overall: fit_with_fixes -- 0 blocking findings, 3 to fix before merge (A, B, C). failure_class: n/a (not a blocker).

class completeness: I walked four things.
- Every end of the new carrier: `accept`, `leave_open`, a cited answer on resume, spent F8 rounds, comparison and night modes, and a `retry` with an open entry.
- Every naming state of LF4k: a live pass, a revoked pass, a replaced pass, an open question, no question.
- What follows a revocation at the gate (finding C).
- The dispatch siblings: C3-5 Order and facts (LF4n, LF4o), C4-3 `notice` (unchanged and consistent: "never a carrier of a choice, a permission or a pass", and the notice carries none) and `approve` (reads facts before the launch, unchanged), and every moment `docs_build.py facts` runs (draft section 5, re-read).

## Findings

A (fix before merge; LF4c "on the `fix_round` road", frame 2a state table).
- Surface: which state the stage is in while the post-launch revision runs.
- LF4c and LF4n say "on the `fix_round` road" and "G6.P is not asked again". The frame 2a `fix_round` row needs "open critic findings, round n (F8)" and ends "-> `at_stop`". The `at_stop` row is where `ask.py` asks the stop.
- Input: a builder of `run_stage.py` reads "fix_round road" as a move to `fix_round`.
- Output: there are no open findings to enter on. After the re-read the row leads back to `at_stop`, which asks G6.P again, against LF4n.
- Fix: name the state. For example: "the steps of a fix round (performer, facts, critic, D1), with no move to `fix_round`; the stage stays where the pass left it (C4-1 `refused`: continues where it was refused)".

B (fix before merge; LF4k).
- LF4k writes `withdrawn <answer id> by <answer id>` and says "the second id read from its stale `why`".
- The stale `why` that C4-3 writes is `revoked: answer <qid>` (part3b C4-3, Read). It holds a question id, as K9's own `by Q-9` shows.
- Input: a builder parses an answer id from the `why`. Output: no answer id is there.
- Fix: `withdrawn <answer id> by <question id>`.

C (fix before merge; LF4b "An answer of the same identity is cited, never asked again", C4-3 revocation; no K-row).
- Surface: the gate after an X5 pass is revoked. This is the neighbour of finding 2's revoked case.
- C4-3 says a revoked pass "lift[s] nothing from then on; the debt shows again at the next exit check that covers it", and "Use only the latest applicable trusted answer".
- Input: a mid-story X5 pass P1 over I1's `confirmed` row (question Q-5). She revokes it by answering Q-9. The next exit check that covers I1 refuses on X5.
- Output: LF4b cites the same identity (Q-5) and asks nothing. The latest answer is the revocation, which is neither `accept` nor `leave_open`. No relaunch is allowed, and LF4b gives a stop only for `leave_open` or comparison/night. So the stage has no move. That breaks the draft's own check: "that door ends in a pass or a named stop, never a silent loop".
- Fix: in LF4b, "a cited answer whose pass was revoked reads as `leave_open` (`stopped: written without permission`); asking again is not offered (once)". Or ask once more, if the Lead reads "once" per pass. Add a K14 clause either way. The choice is the Lead's.

## Seam and class notes

- In comparison or night mode a mid-story X5 debt leaves no question row and no pass. LF4k then lists the row by its state alone, and only the stop line names it. That matches D-49HOU ("named in the report") and small choice 8 ("shown by the stop line"). It is not a finding.
- A replaced pass leaves one live pass and one revoked pass on the same row. LF4k then yields two marks, and both are true. Not a finding.

## Spot-checks

- F8 spent -> the re-read still runs: part3 C3-5 edges, "with rounds spent the re-read still runs, findings to the report". Frame `fix_round` row: "rounds spent -> `to_report`, go on".
- No delivery launch in comparison or night: part3b C4-1 `at_stop`, "no outward item (`md` or a project place only, comparison, night) -> no delivery launch".
- The `notice` form and `--doc` exist at HEAD: part3b C4-3, "`ask.py ask --story <id>|--scope project --form <f> [--doc <id>] --batch <file>`".
- The G6.P approval is not bound to a document hash. Grep `doc_sha256` near `approv` over the parts: 0. Positive control: `doc_sha256` alone hits frame 2c, C4-2 and C3-3 D1. So the revision does not void her approval; D1 binds to the critic's last round instead.
- New names: `unpermitted` (-i) in the parts at HEAD gives 0. After apply, in scratch, it gives 9. Positive control: `outward_permitted` (-i) gives 3.
- The pinned new Olds over `forge/specs`: LF4n and LF4o each hit part3, the draft and the p1a draft. LF4m hits part3b, the draft and the rewalk draft. Every non-part hit is history. This matches the draft's section 5.

## Trail

- Read:
  - the fix diff whole, and the r1 draft whole (byte-equal to 9e1f0ee);
  - verdict t-9756JGZ whole;
  - D-49HOU's record (status and `open` fields);
  - L-161JGZ in `forge/worklist.yaml` (state field);
  - frame 2a `fix_round` and `at_stop` rows, F8 and F60, gate rows G6.1 and D1;
  - part3: C3-1 K14, the C3-3 header and X5 row, C3-5 edges on spent rounds;
  - part3b: C4-1 `at_stop`, C4-3 Delivers (passes list, `notice`, `ask.py ask` synopsis), C4-3 revocation (Read).
- Scratch `/tmp/claude-0/s/162320899550/scratchpad/t-9759JGZ-1`:
  - `parts/` is `git show HEAD:` of the four parts (`cmp` same as the checkout).
  - `dry.py` dry run: 25 lines `old 1 new-present 0`, and no containment line.
  - `--do`, then a second dry run: every New present 1. Old 1 only for LF1c, LF3c, LF4f, LF4g, LF4j, LF4n and the three anchors. `diff` against the checkout: 1, 8, 6 and 5 changed lines; 0 `###` lines; CR count 0 in each file.
- `python -B forge/tools/refs.py check`: output in the hand-back.

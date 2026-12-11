# Re-review 2: craft practice batch D, fix round attempt 3 (t-10116PKP)

Reviewed: w/t-10109PKP at b24d565 (worktree /home/user/wt/t-10109PKP). Fix diff 352fa9d..b24d565 touches bug.md, exploration.md, manual-pass.md, questions.md and red-analysis.md (7+/7-). It is checked against the verdict under fix, forge/specs/reviews/20261211-practice-batch-D-rereview.md (the S1-S5 texts and the manual-pass:26 and bug.md:5 notes), and against the re-spec forge/specs/20261211-craft-practice-edits.md, section "Batch D re-spec after two spec rejects" (S1-S7).

overall: fit_with_fixes -- 0 blocking findings. S1-S7 are all applied word for word. One analog of the same class sits outside the re-spec list (N1, red-analysis.md:22). It does not block. The Lead decides whether to apply it in this round. Proposal, the decision is the Lead's: a mechanical close is enough, with no further critic round.

## Verdict lines

- S1: fixed -- questions.md:15 holds the S1 text word for word ("what a requirement means when the requirements and the other named sources are silent or contradict each other or the code")
- S2: fixed -- exploration.md:12 holds the S2 sentence word for word
- S3: fixed -- exploration.md:26, the last clause of the Good row is word for word the S3 text
- S4: fixed -- red-analysis.md:25 holds the S4 sentence word for word. The next sentence ("an expectation the factory derived itself is no requirement") stays, as the re-spec says
- S5: fixed -- manual-pass.md:14 holds the S5 text word for word
- S6: fixed -- manual-pass.md:26 reads "is confirmed by holding the requirement or other named source it breaks, quoted," as the re-spec says. As a class analog it says the same as the page's governing line: manual-pass.md:14 now names "the requirements and the other named sources", and bug.md:22, which :25 and :26 defer to, says "the expectation it breaks and its source, quoted"
- S7: fixed -- bug.md:5 reads "it names the expectation it breaks and its source" as the re-spec says. As a class analog it agrees with the page's governing line bug.md:22 ("A bug needs an oracle: the expectation it breaks and its source, quoted in their own words"). The summary leaves out "quoted". That is not a contradiction: a summary line points to the rule, and :22 governs
- N1 (does not block; red-analysis.md:22; executor: Lead, same round or dropped with a reason): class analog outside S1-S7, see Findings
- duplication and consistency: none found. The diff uses one phrase for the source, "the other named sources" / "other named source", the same form as questions.md:44 and requirements.md. It adds no second home for the oracle rule. Grepped: "requirements are silent", "requirement it breaks", "silent on", "against the requirement" over factory/craft
- code quality: none found -- the diff holds no code
- tests: fit -- witness H, G and D reran PASS on b24d565. H requires the S1 phrase and checks that "requirements are silent" is gone from four pages and "it names the requirement it breaks" is gone from bug.md. It does not check that the S2-S6 texts are present. My script below checks all seven: 7 True
- class completeness: siblings walked. "requirements are silent" over factory/craft gives 0 hits, against 5 for the replacement phrase (positive control). The neighbour form "requirement it breaks" gives 0 hits. Neighbour axis "against the requirement" / "the requirement says": red-analysis.md:22 is an analog (N1). stand.md:35 is not one: it is an example where the requirement does speak. manual-pass.md:21 is not one either: it widens, as the earlier verdict noted
- one road: fit -- craft text only. No mechanism is reached
- factory node: n/a -- text edits inside existing craft pages. The diff adds no node
- probe: none -- docs-only gate, craft wording, no behaviour to mutate

## Findings

N1 (does not block; red-analysis.md:22, outside the re-spec list; executor: Lead). "Check against the requirement, never against the application code." Use the earlier verdict's input: the story is silent, the product's docs say "more than 4 seats is refused with a message", and the page silently clamps to 4. On that input this line names only the requirement as the thing to check against, while :25 on the same page now names "the requirement or other named source". The sentence's point is "not the code", and :25 governs the outcome, so the defect is weak and does not block. Proposed text, for the Lead to apply or drop: "Check against the requirement or another named source, never against the application code."

## Seam and class notes

- Surface: craft sentences that name a source for an expectation. Neighbours walked: the "silent" form (S1-S5), the "breaks" form (S4, S6, S7) and the "against" form (N1).
- Seams: five pages are edited in place, one line each. No bullet is added or removed and nothing is reordered. Endings stay LF (CR count 0 on all five).

## Spot-checks

- I took the S1-S5 texts from the verdict under fix by regex (each asserted present in the verdict) and the S6-S7 texts from the re-spec, then searched for each in the worktree page: all 7 True.
- Old forms gone: `grep -rniE "requirements are silent" factory/craft` gives 0. Positive control: `grep -rniE "requirements and the other named sources are silent" factory/craft` gives 5.
- Worktree `git status --porcelain`: empty.

## Trail

- Read: the verdict under fix (whole); the re-spec section (S1-S7); `git diff 352fa9d..b24d565` (whole); bug.md:22; manual-pass.md lines matching oracle|named source|expectation; witness.py REQ/GONE for H.
- Ran: `git log --oneline -5` (head b24d565); cmp.py in scratchpad/t-10116PKP-1 (7 True); the two greps above (0 / 5); `grep -rniE "requirement it breaks|requirements? (are|is) silent|silent on"` (6 hits, walked: questions:44, exploration:12, :26, check-selection:99, red-analysis:25, manual-pass:21, none of them a narrowing form); `grep -rniE "against the requirement|requirement (it )?(breaks|violates)|no requirement (says|covers)|the requirement says"` (2 hits: stand.md:35, red-analysis.md:22), with control "against the requirement" on red-analysis.md (1); CR count (0 x5).
- Witness: `python -B /tmp/claude-0/s/677096537136/scratchpad/edits-1/witness.py /home/user/wt/t-10109PKP H` -> `PASS` exit=0; the same with G -> `PASS` exit=0, and with D -> `PASS` exit=0.

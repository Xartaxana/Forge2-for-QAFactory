# Review: two additions to the critic's role text (t-11058BVJ)

reviewed:918d3d67 (against daba31e9, one file, +2 -1)
verdict: fit_with_fixes -- 2 fixes, 0 blocking

- G1 (a ready fix block is played on passing inputs): fit_with_fixes -- the lesson is right and carried; how to play and which inputs are left to a guess (F1).
- G2 (role words read at their stage): fit_with_fixes -- as worded it misses part of its own case (F2).

## Findings

**F1, not blocking, fix in this round. `.claude/agents/critic.md:82`: "played" has no road, and "its new condition" is too narrow.**
- Road: the probe line of the same file (Mechanical layer and probe) allows only `mutate_once.py`, three runs, no overlay by hand. A critic whose dispatch gives no overlay road cannot tell whether "played" means a run or a trace. In the case, overlay was allowed "as dispatched".
- Inputs: in the case the first patch (`corrected`) refused nothing itself. It relabelled rows, and an existing check, `leavesFilled`, then refused the story. A critic looking for inputs the patch's condition "would refuse" can stop too early; the result has to be followed to the end.
- Direction: "passed rightly" leaves out the sibling, a patch that lets through an input the reviewed code refused rightly.
- Trace of it: the first verdict marked F1 "re-read" and its overlay run green, and the missed input showed nowhere. Naming the inputs makes the gap visible to the next reader.
- "one it would refuse or change is corrected" reads as if the input is corrected, not the block.
- Replacement for the added sentence:

> Trace a ready fix block of code (or run it, where the dispatch gives a road) to the end result on one input of each kind its changed lines reach and the reviewed code handled rightly; correct a block that changes such a result, and name the inputs in the verdict.

**F2, not blocking, fix in this round. `.claude/agents/critic.md:86`: existence at the stage is only part of what failed.**
- Of the five step 4 blockers, B1, N1 and M1 are a missing place, file or home. B2 is an order to write `results` rows, a section that exists but that the `product` stage may not write. M2 leaves words in `findings`, which exists, but the next stage is not told to read it. "Each file, field and role it names exists there" passes M2 and can pass B2.
- N1's fix words came from a critic's verdict, and they caused M2. "On a plan gate" alone does not reach them. A ruling's words are already read as a plan (forge/COORDINATOR.md, the line "A spec that changes the meaning of a field").
- "gives a role ... the builder will copy ... as that role meets it": two readers are mixed, the builder who copies and the stage role who reads.
- Replacement for the whole line:

> - On a plan gate, and in your own replacement text, words a role will read as given (a brief, a page line) are read as each stage that gets them: every file, field and role they name exists there, the stage may write what they order, and what they leave for later has a place a later stage reads; a miss is a finding. (case: retro 01ef0c08, three code verdicts in a row blocked on such words)

## Seam and class notes

- Against other lines: no contradiction after F1. G1 extends the re-read duty of its own line and does not repeat it. `factory/RULES.md` ("A stage may not require, to close, an artifact nothing in the factory can produce") is a rule for the factory's design, not a critic's duty, so G2 is no duplicate.
- Second home: none needed. `forge/COORDINATOR.md` Acceptance already sends a fix with a new branch or function to a critic re-review; that re-review is what caught N1.
- Size: rules_worker is 48940 now and 49098 with both replacements, under the DoD's 49100 and the ceiling of 50000. The open `w/r4-rule-texts` adds 207 and `w/free-request-pilot` 159 (branch against merge base); the labels of PR 245 are already inside 48940. All together: 49464.
- class completeness: input direction (pass, refuse), effect in the patch or downstream, source of the words (plan, ruling, own verdict), place missing, not writable, not read; both added lines walked.

## Standing lines

- plan gate, edges: fit_with_fixes -- F1, F2.
- plan gate, premises: fit -- both cases reproduced in their carriers.
- plan gate, readers: fit -- no code reads these sentences; no label, key or heading changed.
- plan gate, forks: none in the plan.
- Q4 class: fit_with_fixes -- F1 direction, F2 write and read.
- Q6 DUPLICATION AND CONSISTENCY: none found: grep "replacement text|as that role meets|stage lacks" over COORDINATOR, designer, builder, `factory/RULES.md` gives 0; positive control, the same grep on critic.md, 2 lines.
- Q7 CODE QUALITY: n/a -- no code.
- tests: fit -- none owed, a role text takes no pin.
- one road: fit -- no language, project or case in either rule; the retro id stands only in the case bracket.
- factory node: n/a -- nothing under `factory/`.
- otherwise: fit_with_fixes -- tried: a dispatch with no overlay road (F1, now a trace); a section that exists but is not writable (F2). A plan with no role words owes nothing.
- VARIETY: fit -- neither line blocks, defaults or asks a person.
- replacement texts: F1, F2 re-read in place in a scratch copy; not re-read: none.
- probe: none -- a plan-kind gate on a role text.

## Spot-checks

- G1's case holds: the code r2 review says "the F1 code, taken word for word from the first verdict, brings one new false refusal (N1)"; its input G is `done` at 10e585d1 and `dead_end` at 78356338.
- G2's case holds: step 4 code, r2 and r3 are each `verdict: blocker`, `failure_class: spec`; r4 is `fit`.
- The builder's claims hold: the diff is the two texts word for word; the size is 48940.

## Trail

- Read: the three given files; critic.md in part (lines 9, 20-91); forge/COORDINATOR.md by grep and its fix-round and spec-change lines whole; the diff.
- The case reviews are not in the main checkout; read from commit aa95e0e1: `20261225-Q51-Q53-code.md`, `-r2.md`, `20261225-step4-code.md`, `-r2`, `-r3`, `-r4` (parts).
- `size_ratchet.py --base 62150f74`: `rules_worker: 48940 bytes (ceiling 50000)`.
- Scratch copy with both replacements: /tmp/claude-0/s/382749249781/scratchpad/t-11058BVJ-1/critic.md. The reviewed worktree is clean.
- Not done: refs, rule_cuts and `ci.py --local` not re-run (builder's output read); the PR list was not read (`gh pr list` gave 403), so the open branches were measured by git.

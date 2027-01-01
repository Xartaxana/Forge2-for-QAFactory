# Review t-11819MOB: `6d835524d`

- pages, story: fit_with_fixes -- whole once named; F2, F3
- pages, free request: fit_with_fixes -- same; a forgotten page shows nowhere: F2
- emulator as knowledge: blocker -- a stand row reaches no story step: F1
- onboarding reply: fit -- no testing hint
- four-run plan: fit_with_fixes -- its gate passes on the unseen row: F1
- failure_class: spec

## Findings

**F1, blocks the merge and the runs.** `onboarding.md`, `stands`: "which ones there are ... read from the stand itself where you can". The page also says "a fact about one stand is scoped to it", so the row becomes `stand:local`. A story never gets that: `storyPlan` sets no `Scope`, `handedTo` drops the row, `knowledge.Rows` leaves it out of `knowledge.md`. In `ao3-story-depth-1` KN-34 (the emulator) is in 0 of 20 briefs and not in `knowledge.md`; control: KN-38 is in briefs, KN-8 in the copy. Runs 2 and 3 would plan compatibility without the emulator's facts, and the plan's gate would pass.
"Read from the stand itself" also contradicts the page's "You run nothing".

In `stands`, replace "which ones there are ... where you can":

> which ones there are, each with its system or engine version and screen, real or emulated, as the project's files show it, else asked in your question on the stand: a fact row of scope `project` that names the stand, since every plan chooses from it

Scope bullet, after "is scoped to it":

> (except the row that says which devices or browsers there are: its scope is `project`)

Plan, "and a row that describes the emulator" ->

> and a row of scope `project`, its source the answer, that describes the emulator

Other stand rows stay unseen in stories, from before this commit. Proposed card, executor the Lead: `storyPlan` sets that scope.

**F2, this round, before the package is frozen; does not block.** "that page stands in `executor_pages` too" is an instruction to the planner, not the automatic loading she suggested.
- Free: action `check-security` with page `security`, `executor_pages` without it: `checkPlan` passes, and nobody reads the plan again.
- Story: `askAddedPages` checks existing rows, never a missing one. The second reader is now told to look; if he misses it, the stop flags nothing.

Smallest sound remedy, free: a key `type_pages` (the six page ids) beside `test_page` in `free-stages.yaml`; every reader of `plan.json` adds an action's page from that list to `ExecutorPages`. Test: the plan above gives a brief with `### Page security`. Story: no code now, since a check has no field for its type.

**F3, this round, does not block.** `story_plan_check`: "which is all the tester gets, and against `added_pages`" is now false. Replace from "against `what`" to "`added_pages`":

> against `what` of the checks, where the tester learns the type and its depth, and against `added_pages`

**Watch in run 2.** The tester's first brief was 100,732 bytes with accessibility; three more pages add 49,678. The largest brief seen read in one call: 129,805 characters. Check that the read reached the end.

## The reply
Device, version, screen, no internet, one at a time, reset: stand facts and limits. Accessibility "in a file" says where cases go, not how to test.

## Edges
- put aside: no page; with a stated requirement it gets check and page: sound
- no page of its own: none, nothing stops
- named twice: `withPages`, `groupPages` keep one

## Verdict lines
- class completeness: siblings walked; the second tester gets no type page (not asked)
- Tests: none added; three planner cases of `golden.json` carry the new words
- DUPLICATION AND CONSISTENCY: F1, F3
- CODE QUALITY: no code; one road: F1
- otherwise: own type -> `other`, no page; no devices -> no row
- VARIETY: nothing blocks on an unknown value
- docs: none holds; factory node: three answers present
- probe: none -- no new code; runs forbidden
- CI: commit not pushed; PR 207 CONFLICTING. Request: the `golden.json` test tail
- replacement texts: F1, F3 re-read; not re-read: none

## Trail
Given files (`RULES.md` by search), the diff, `assignments.yaml`, `free-stages.yaml`, `brief.go`, `gates.go`, `story_gate.go`, `run.go`, `next.go`, `knowledge.go`, `golden.json`, `depth-runbook.md`, `reply-2.md`, `knowledge-depth.yaml`, record of `ao3-story-depth-1`; W-1028MOB, W-1021MOB.

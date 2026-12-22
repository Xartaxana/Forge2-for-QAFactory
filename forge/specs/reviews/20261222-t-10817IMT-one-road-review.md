# Review: one road, the agent in the chat (t-10817IMT, t-10818IMT, t-10819IMT)

Reviewed: `git diff fc18f8a1 8891dfe4`. Nodes A2, C, R are not built and not reported as missing. During the review the branch moved to dd6c3e11, whose tree is the same (`git show --stat` is empty: the commit changes no file, though its title says rule lines left); the CI run read below is of that commit.

- A1 (t-10817IMT): blocker -- findings 1, 2; the led road itself is unchanged
- B (t-10818IMT): blocker -- finding 2 (one line, errcheck); behaviour is right in every case run
- D (t-10819IMT): fit -- arm.py and the cards follow plan section 8; read, not run
- E (t-10819IMT): fit_with_fixes -- findings 5, 6
- failure_class: capability (1; errcheck and the unused variable of 2), spec (`StageSession` of 2 and finding 3: plan 16.1 removed the last writer, no node owns the rest)
- tests: fit_with_fixes -- finding 4
- one road: fit -- no harness name in the changed code; profiles are found by a loop over data
- factory node: fit -- a harness with no profile works: default form printed, `printed:` id kept, request led to its end
- VARIETY: fit -- no variable, two variables or a bad value stops no command
- DUPLICATION AND CONSISTENCY: none found: read the new functions (`shipped`, `active`, `find`, `runnerLed`, `goneError`, `removed`); the two small "gone verb" types stand in two packages, four lines each
- CODE QUALITY: fit_with_fixes -- findings 2, 3
- class completeness: every state a 1.0.0 runner leaves (running with a live runner, waiting, dead end at the planner, dead end at a checker) against `status`, `next`, `said` in both forms, `ask`, `resume` in three choices, `run`, `wait`, `start` beside it; agent-led records upgraded at ten points

## Blocking

**1. `free status` of a 1.0.0 request at a dead end shows two contradicting doors, one of them refused (A1).**
`state.go::view` prints the `part_old_runner` line and then the row's stored question. A real 1.0.0 runner record, upgraded, prints: `this version does not take it up ... End it with: ... --choice stop`, then `(retry) Run the step "planning" once more`, then `Answer: factory free resume --task r-... --choice <one of: retry, stop>` (at a checker also `without`). `retry` and `without` are then refused. The command text tells the agent to run the offered word the person names, so the person is led into a refusal. Plan 16.1 asks for one door.
Fix: in `view`, for `runnerLed(rs)`, print `why it stopped: <why>` instead of the stored question. In `TestRunnerLedRequestOnlyStops` give the dead end row its `question` and assert that `status` does not print it: today's fixture has none, so the test could not show this.

**2. CI is red on findings no unbuilt node takes** (run 51175428559, dd6c3e11).
- go-errcheck: `host_adapter/transcript.go::Transcripts`, `mine, _ := active(s)` (B). Handle the error explicitly.
- go-staticcheck: `free/run_test.go`, `moneyKey` is unused (A1). Delete it with its comment.
- go-dead: `journal.go::StageSession` has no caller in the product (A1). It is now shipped for tests alone. Remove it; let the tests write the event line a 1.0.0 record holds.
- go-crap: `feed.go::retireSaid`, covered 0/9: finding 3.
- For A2 and R, not new work: `goneWithout` (crap), `ReadLaunches`, `FindLaunch` (dead).

## Fixes (not blocking, same round)

**3. The restart of a checker can no longer be reached.** `deadEnd` has one caller left, `planLeft`, so a new dead end is always the planner's, with group 0; a runner's old one is refused. So `run.go::fresh`, `feed.go::retireSaid` (the `.dead.said.md` file) and the search for the group in `afterDeadEnd` serve nothing once A2 takes `goneWithout`. The plan lists `fresh` as staying: add all three to A2.

**4. One kept behaviour lost its guard (A1).** After a `retry` at the planner's dead end the plan is returned a second time, and that return must keep its own row and file (`returnKept` stops at the last `stage_start`). `TestGateReturnDeathAndDoubt` held it (`count(gate_return) != 2`). Probe: with that stop removed `TestGateReturnIsKept` stays green, and no other test counts two returns (grep `gate_return` over `free/*_test.go`). Fix: in the retry part of `TestNextReturnsOnceThenDeadEndsDebtsAndDrops` assert `count(rs, "gate_return") == 2`.

**5. START.md, the paragraph on two harnesses, cannot be followed as written (E).** "unset the other harness's session variable first" names no variable, and `host_adapter list` prints none. "that list" has no list before it. Fix: `If host_adapter list does not name your harness and it was started from another harness's shell, unset that harness's session variable first (the name after env: in session_id_from of .light-factory/factory/data/hosts/<id>.yaml); else ...`.

**6. Release notes, "Before you update" (E).** On Windows an update while a 1.0.0 stage was still running, or right after one, ended with `RemoveAll factory.incoming: Access is denied.`, exit 1, in 4 of 5 of my upgrades of a runner's project. The new version was in place and worked, but the next install then refuses until `--after-cut`. The installer's code is not in this diff. Fix: add `If the installer says "Access is denied", wait until no stage runs and repeat it with --after-cut.`

## Nits

- `register` without `--print` or with an odd flag: "expected --profile <id> [--name <name>]"; `--profile` is optional now.
- The `free` row: "gives each brief, and you see that it is done" can be read as "you will notice"; `and you make sure it is done`.
- Release notes say "coding agent" and "harness" for one thing; use one word.
- `part_old_runner` starts with a lower-case letter; in `status` it stands as a line of its own.
- By code reading: a 1.0.0 request its runner handed to the agent midway keeps `running` as its last state, so it is refused although the agent led it; the notes say such a request goes on. Rare; plan 16.1 rules it this way. One clause in the notes is enough.
- `TestRunnerLedRequestOnlyStops`, last row: accepts either a brief or a dead end, so it says little about an agent-led record.
- `.light-factory/probe/` is left by 1.0.0 beside the two files the notes name.
- `end.go::StartEnd`'s comment names `free.go::spawn`, which is gone (C owns the file).

## Spot-checks

- Led road, base against head, both built from copies, each driven through install, a refused start, an onboarding with a question, and a request, with the profile set on both sides: stubs `happy`, `pages3`, `nowork`, `question`, `planbad`, `finalask`, `answer`, `question` with `without`, and a stop. All briefs, gates, refusals and other rows are equal. Differences: the grant question, the `road` row, `led` -> `running`, the changed texts, and the empty fields `reply`, `resume`, `returned`, `session` of a `waiting` row, which plan section 3 names.
- 1.0.0 runner's records were made by the base binary with a stand-in harness and upgraded by the head's installer. Every verb refuses with the usable line and changes no byte of the rows; `stop` ends each; a live runner wrote nothing in the 35 s after it. `start` beside one is not blocked.
- Agent-led 1.0.0 records upgraded at ten points, one of them on the old `solo` road, go on to `done` or to their dead end.
- Session: none, two, empty, control character, 257 bytes, a secret form -> `printed:` id, exit 0; one -> its id; the same bad values under `FACTORY_HOST_PROFILE` -> refused with a door. The secret form tried was a shipped one, not a person's own pattern: the same `s.Check`, by code reading.
- Page: built on old and new records; no `end unknown` on a new request with the variable set; an old record shows its launches and the killed ones as unmeasured.
- Deleted tests read for behaviour that stays: `TestDeadEndsAndEntry`, `TestStartRefusalsLedAndStubSteps`, `TestRetryOnceThenDeadEnd`, `TestResumeRetryAndRefusals`, `TestTakeoverRelaunchesTheStageInFlight`, `TestGateReturnDeathAndDoubt` (finding 4), `TestBindingAndSessionIntegrity`, `TestOutputAndStoreFailures`, `TestInvalidTrustedProfilesAndReceipt`, `TestReadCappedLineCap` (moved). The rest is guarded in head by `TestNextReturnsOnceThenDeadEndsDebtsAndDrops`, `TestStartRefusalsAndItsDoor`, `TestResumeRefusalsAndStop`, `TestRetryWritesOneResumedRow`, `TestStatusWritesNothingAndNamesABigRowsFile`, `TestDoubtAfterACutStep`, `TestActiveProfile`. Of launch_test.go I read names and stated expectations only.

## Trail

- Read whole: the plan, its review, START.md, the release notes; head free/{run,next,free,state,ask,entry}.go, host_adapter/{adapter,transcript}.go, cmd/factory/{main,project}.go, stub_test.go; the diff of data, cmd, install, rows. In part: base run.go, free.go, launch.go; the diffs of measure and FACTORY.md. Not read: test_score.py and test_arm_prepare.py bodies, FACTORY.md whole.
- Run, in scratchpad `t-10817IMT-crit-1`: `drive.py`, `cmp.py` (base against head), `old.py` (runner records), `led.py` (upgrades), `sess.py`, `page.py`.
- probe: `mutate_once.py --root <scratch clone>`; the clone stood at dd6c3e11. Three runs:
  - `run.go::returnKept`, `return false` -> `continue`, `TestGateReturnIsKept`: `outcome: survived` (finding 4)
  - `adapter.go::Session`, `errTwoProfiles` dropped, `TestActiveProfile`: `outcome: killed`
  - `state.go::runnerLed`, the no-`brief` half dropped: `outcome: invalid` (build error in my mutant); not repeated, the limit is three. The live runs of waiting and dead-end records cover that half.
- CI: `gh run view 51175428559`: failed go-dead, go-errcheck, go-staticcheck, go-crap. No pull request is open for the branch.

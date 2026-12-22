# Plan review: the launched road leaves the factory (t-10816IMT)

Plan: `forge/specs/20261222-launched-road-out-draft.md` at 7ff5468d. The owner's decision is not reviewed.

- plan as a whole: blocker -- the design stands, but A1 and B, built as written, give wrong behaviour on old records (1, 2), can stop every command (3) and do not pass the tests they name (5, 6). All fixes are wording or a few lines.
- A1: blocker -- findings 1, 2, 5, 6
- A2: fit_with_fixes -- finding 7
- B: blocker -- findings 3, 4
- C: fit -- its site list matches my grep of the five variables, `LaunchField`, `InLaunch`
- R: fit -- `launchesOf`, `ReadLaunches`, `FindLaunch` are all of launches.go; the `launch` type lives in walk_data.go
- D: fit -- read in part (arm.py install_factory)
- E: fit_with_fixes -- finding 4 (START.md sentence)
- one road: fit -- profiles are found by looping over data; no harness name in code
- factory node: fit_with_fixes -- `project differs`, `free agent`, no-package harness are answered; the last one breaks in finding 4
- tests: blocker -- findings 5, 6
- failure_class: recon (tests read by name; two row fields not followed to their readers)
- class completeness: walked every row kind a 1.0.0 runner writes (road, running, beat, stage_start with and without `answer`, stage_session, dead, gate, gate_return, doubted, carried, unattended, waiting, dead_end, resumed, saved, done, stopped) against `next`, `said`, `ask`, `resume`, `status`; fields `returned`, `answer`, `choice`, `group`, `page`, `brief`

## Findings

**1. An old request gets a second gate return. Blocks A1.**
A 1.0.0 `waiting` row carries `returned: true` when the return turn itself asked (`ask.go::park`, `run.go::afterWaiting`). The plan drops `afterWaiting` and sends such a request through `gateHanded`, which reads `returned` from the `stage_start` row; a runner's row never has it. Run on a prototype of the plan's text with the stub `returnask`: before the takeover 1 `gate_return` row; after the answer, `next` writes a second one and hands a second return. `TestQuestionInTheReturnTurnCrossesProcesses` guards exactly this and is on the "go" list.
Fix: in `gateHanded`, for a row with no `brief`, take `returned` from the `waiting` row after it. Port that test to `next` as a row of `TestNextTakesUpAnOldRequest`.

**2. An answer already delivered to checker 1 is handed to checker 2. Blocks A1.**
The plan makes `consumed` count only `stage_start` rows with `answer` and `brief`. `partition` matches questions by stage alone, and both checker groups share the stage id. Record: checker 1 asked, was answered and gated under the runner; the runner died in checker 2. Run: with the plan's rule, `next` after checker 2's reply writes `stage_start {group: 2, answer: [1]}`, a turn with an answer checker 2 never asked for; with today's `consumed` it goes to the gate.
The plan's reason (an answer given to a dead launch is handed again) already holds today: a takeover leaves no `stage_session` after that row.
Fix: leave `consumed` as it is; or, shorter, also count an `answer` row once a `gate` row of its stage and group follows it.

**3. A person's own secret pattern can stop every request command. Blocks B.**
Plan, node B, `Session`: "A secret-shaped value is refused by `s.Check` in both cases". `Session` runs in `project.go::prepare` for free, journal and collect, and its error ends the command. `s.Check` includes the person's `secret_patterns` (`JoinSecretPatterns`). A pattern for UUID-form keys matches the harness's session id, so every one of these commands is refused in every chat. In 1.0.0 that needed `FACTORY_HOST_PROFILE`; now the person has set nothing. It also contradicts the plan's own sentence two lines earlier ("no command may stop on it"). By code reading, not run.
Fix: for a profile found by its variable, a secret-shaped value gives an empty session too; refuse only under `FACTORY_HOST_PROFILE`. Change that row of `TestActiveProfile`.

**4. The direction of error is stated wrongly, and one case has no door. Blocks B (text) and E (one sentence).**
Section 1.1: a wrong profile gives an id and "the price page then says `session not found`". Not so for an unshipped harness started from the shell of a shipped one: it inherits the outer variable (e0-hooks-codex.md records the inheritance of `CLAUDE_CODE_*`). Only one variable is set, so `active` picks the outer profile; the outer transcript exists, is found, and its tokens are shown as this request's price: a wrong number, not an unknown. The door in START.md does not serve this person: `FACTORY_HOST_PROFILE` with an unshipped id is refused. By code reading.
Fix, no code: correct the sentence in 1.1; add to START.md: `If your harness is not in that list and was started from another harness's shell, unset the other harness's session variable first; else the price page counts the other session.` Two shipped harnesses, a plain terminal, and no variable are ruled rightly; `Transcripts` asking each profile does find old sessions in a plain terminal.

**5. A1 does not pass its own tests alone. Blocks A1's DoD.**
A1 stops writing the `road` row, but `where`, `doorLines`, `continueDoor` lose their road reading only in A2. I dropped the row in a copy and ran the led tests: `TestAgentLedQuestionAndAnswerBrief` fails: `said` prints `continue: factory free status`, `status` prints `road "" is not known`, and `resume --choice without` on a waiting request is refused. An old launched request would be told `continue: factory free run`, a verb A1 has removed. Also `Runner.road` goes in A1, but `part_next_"+r.road` is read until A2.
Fix: move the first bullet of A2 ("Roads go") and the text change of `part_next_led`/`part_done_led` into A1. A2 keeps claims, `without` and `timing`.

**6. The proof that the led road is unchanged loses its reference. Blocks A1's DoD.**
"Pass with changes to the fixture alone" is not true for:
- `TestNextPagesAndSaid`: its expected page 2 brief and said blocks come from a live runner run (`drive`, `launches`), which goes.
- `TestNextWalksTheRoute`: asserts the `road` row, the `solo` rows and `part_solo`.
- `TestAgentLedQuestionAndAnswerBrief`: calls `free wait` and has a `solo` row.
Fix: before the first edit the builder records, on the base commit, the led road's prints, briefs and rows (ids and times masked) for the stubs `happy`, `pages3`, `nowork`, `question`, `planbad`, and shows the diff after A1; only the differences of section 1 item 3 may stand. A one-time check in the report, no new test. For `pages3` the test's expectation becomes the brief, the said file and the `feed_next` row composed in the test.

Of the "go with the runner" list, these hold behaviour the led road keeps; keep the named part:
- `TestCheckerRestartAndLedResume`, second half: on `led`, `retry` writes one `resumed` row and no `running`, a second `resume` is refused naming status.
- `TestQuestionInTheReturnTurnCrossesProcesses`: finding 1.
- `TestTakeoverRelaunchesTheStageInFlight`: a rows file over the bound is named, never "no request here"; and its T5: with the journal held the takeover writes nothing (the new `leftLaunch` in `fromRunner` needs that row).
- `TestWaitStatusRunAreReadOnly`: besides `status`, `retry` on a running request is refused with no row written.
- `TestTakeoverKeepsTheDeadRunnersRetry` (d): `without` answered at `waiting`, the runner died: the question is carried, the stage is not run again. One row of the new table.
The rest of the list I read serves the runner alone.

**7. `without` has two meanings; the ruling reads as removing both. Fix before A2.**
Section 15: "It only answered a launch that died". `without` also answers an open question ("go on without an answer"): `offeredAt` at `waiting`, `unattendedFirst`, `questionsView`. That is led-road behaviour and must stay. Say so in A2 and in section 15. A2 also misses `state.go::refusal`: at a dead end it prints `--choice <retry|without|stop>`; after A2 this names a choice that is refused. Change it to `<retry|stop>`.

## Asked questions

1. Removable but used by the led road: none in the function lists; I walked `next`, `lead`, `leadOn`, `gateHanded`, `asked`, `gate`, `giveBack`, `stages`, `saveOnce`, `doubtOnce`, `onboardPlan`. `takeover` -> `overGate` is right: no stage is in flight there.
2. No record is left without a way on. Two are led on wrongly: findings 1, 2. A request the runner itself switched to `led` still ends in a `running` row, so it gets `part_taken` once; harmless.
3. Findings 3, 4.
4. The one text is clear and the order (subagent first, else yourself) cannot be read as a free choice. The final answer rests on the agent's word alone; `part_done_led` asks for it plainly. One gap: it lost "the stages were not launched by code"; nothing to say any more, so right.
5. Finding 6.
6. Below.
7. Finding 5. B needs D in the same pull request, as said.

Nine edges: 1 right but for findings 1 and 2; 2, 3, 4, 6, 8, 9 right; 5 right but for 3 and 4; 7 right.

## Still too much (not blocking, same round)

- `feed.go::writeSaid`: the blank-reply branch and `part_no_reply` have no caller left (`readReply` refuses a blank reply; `goneWithout` goes). Remove both; the row stands in `rows/testdata/briefs/golden.json`, so add that file to the owns of A1/A2.
- `feed.go::pageText`: the `brief == ""` branch served resume only.
- `timing`: no new request ever has a duration, so `stage time: unmeasured` would stand in every print for good. Print that half only when a row holds `duration_s`; the page shows the time.
- `dashboard.OpenLog` has no caller outside its package after `spawn` goes: lower-case it in C (it owns end.go).

## Nits

- "under a second of local code" (edge 1, the lost retry) is unmeasured; label it an estimate.
- Comments in collect.go, gates.go and journal.go name "the free runner" or `host_adapter grant`; E or C should take them.
- The Lead's blind-spot search was run: beyond the plan's files it hits collect.go, gates.go, journal.go, record/storage.go, forge/worklist.yaml, forge/owner-words.yaml. Work-list row L-486LOQ is about the runner's own errors: close it with this change.

## Spot-checks

- C3 (a led dead end is always the planner's form): holds; callers of the function `deadEnd` are `deadAt` and `planLeft`, and `deadAt` is reached only from the runner's method and `takeover`.
- C4, readers of launches.yaml: holds.
- Edge 3, writers of the five variables: `run.go::granted` only; the rest are readers and tests (positive control: the grep finds `granted` and `next_test.go`).
- `without` as an answer to a question is tested on the led road by `withoutOnWaiting`.

## Trail

- Read whole: the plan, the brief, free/{run,next,free,ask,state,feed,record,entry}.go, run_test.go, stub_test.go, host_adapter/adapter.go, cmd/factory/{main,project,exit_cli}.go, local/caller.go, launches.go, walk_data.go, START.md. In part: next_test.go, ask_test.go, transcript.go, launch.go (195-315), capture.go, end.go, journal.go, assignments.yaml, arm.py, the recon. Not read: grant.go, launch_test.go, adapter_test.go and project_test.go bodies, save_test.go, state_test.go bodies, FACTORY.md, BOOT.md: the test list of node B is therefore not checked.
- Run in a copy (`git archive 7ff5468d factory`), scratchpad `t-10816IMT-1`:
  - `f2`, no `road` row: `go test ./tools/free/ -run 'TestAgentLedQuestionAndAnswerBrief|TestAgentRoadAsksOnce|TestNextOnboardingHands|TestNextReturnsOnceThenDebts'` -> `--- FAIL: TestAgentLedQuestionAndAnswerBrief`, `said: recorded; continue: factory free status --task r-c383d61b`.
  - `f2` plus `fromRunner`, the `leadOn`/`gateHanded`/`consumed` changes: `-run TestZZ -v` -> `next 1: ... gate_return rows 2`; `plan=true next2: last row map[answer:[1] ... group:2 kind:stage_start]`; control `plan=false next2: ... returned:true` with no `answer`.
  - The whole `./tools/free/` baseline was started and had not reported when I stopped; no claim rests on it.
- probe: none -- a plan gate, no new behaviour in the tree.

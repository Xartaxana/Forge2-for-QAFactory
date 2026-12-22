# Draft: the launched road leaves the factory (t-10816IMT, 22.12.2026)

Rests on W-699IMT, D-89IMT, D-88IMT item 3, W-698IMT (forge/owner-words.yaml), the brief `forge/specs/20261222-launched-road-out-brief.md`, and two rulings of the Lead given during the work: (L1) no `solo` road, no `subagents` word, one text for every harness; (L2) setup may be done by the chat agent at the person's request, and the session variable's name suffix is not demanded.

designer: this file. manifest-skip: carry -- removal node by D-89IMT. No shell in this role: every line count marked `est.` is an estimate, not verified; the command for all of them is `git diff --numstat` after each node.

## 0. Contradictions and facts noticed

- C1. The brief says the led road does not change; ruling L1 changes its texts. All its differences are listed in section 1 item 3; nothing else may differ.
- C2. The profile is not only a setup choice. In 1.0.0 `host_adapter.Session` reads the session id only when `FACTORY_HOST_PROFILE` is set, while `Transcripts` and `Subagents` read the env or the probe receipt. So in a plain setup the journal holds `printed:r-...` instead of the session. Finding the profile by the session variable cures this too.
- C3. The dead ends with a `without` choice (`free_check`, `free_final`) arise only from a launch that died. On the led road a dead end is always the planner's form problem (`run.go::planLeft`), whose choices are retry and stop (`choicesFor`). So about 130 lines of "gone without" code serve only the launched road: fork F1.
- C4. `launches.yaml` rows of the five `free_*` stages are read by `free/run.go::granted` and `cmd/factory/project.go::freeToolWords` alone (grep `ReadLaunches|FindLaunch|launchesOf` over factory Go: run.go, project.go, launches.go, launches_test.go, walk_data.go, walk_check_test.go). The caps in them never bound the led road.
- C5. `free status` on the led road prints `stage time: 0 s` always, since no `stage_session` row exists there: an unknown shown as zero (RULES, Measurement). Fixed in node A2, as it becomes the only road.

## 1. The road after the change

1. `factory free start` records the request and prints the way on. `factory free next` gates the stage just done and hands the next brief. `free said`, `free ask`, `free status`, `free resume` stay. The factory starts no harness process. Its one remaining child process is its own page build (`dashboard/end.go::StartEnd`), which is no harness and stays.
2. No road is recorded and none is read. A request is led by the agent, always. What tells a 1.0.0 runner's request apart is in its rows already: a last state row of kind `running` (only a runner's claim writes it) and a `stage_start` row with no `brief` field (only a runner's launch writes it).
3. Differences of the led road, each on purpose:
   - `start` writes no `road` row and prints no grant question, no trial line, no `part_solo`.
   - the brief door has one text for every harness (ruling L1); the last print has one text that asks the agent to say how the stages were run.
   - `free status` says `state: running` where it said `state: led` or `state: solo`.
   - `stage time` is printed as `unmeasured` when no row holds a duration (C5).
   - the journal holds the harness's session id when its variable is set (C2); the page then shows the request's end instead of `end unknown: no session id`.

variety: none -- one road for every harness, known or not; the changed code reads no project fact. No `narrows` line.

### 1.1 Invariants touched (RULES.md) and the check in the DoD

| invariant | how it is kept | check |
|---|---|---|
| a refusal names a usable door | each vanished verb prints one line with the command to use now | A1 test 3, B test 3 |
| every state recorded has a way out | each 1.0.0 state, see 1.2 | A1 test 1 |
| an unknown is never 0 or a pass | a launch the runner left open gets its `killed:` journal event, so its price stays unknown | A1 test 2 |
| one artifact, one writer | `stages.jsonl` keeps `appendRow` and `claimRows`; journal keeps its writer | review |
| code never names a harness | profiles are found by looping over shipped data rows | B test 1 |
| minimal code | whole functions go; no adapter layer is written | numstat |

- project differs: n/a -- package-internal; the only project-side path is the entry place, which `register` still prints from the profile or the default form.
- free agent: no worse: the agent uses its own tools and subagents. A harness no package file names works: the default command form and `printed:` ids are kept.
- Owner and class of each altered check: `next`'s state check -- data, presence; the session variable's name -- data, shape; `register`'s arguments -- data, shape. No new check is added.
- Direction of error, for the function given a bigger role (`active`, now choosing the profile without a person): a wrong profile gives a wrong session id or none; the price page then says `session not found`, and no gate or answer changes. Adversarial inputs: both variables set; the variable set but empty; a value with control characters or over 256 bytes; a secret-shaped value; an unshipped id in `FACTORY_HOST_PROFILE`. All are in B test 1.

### 1.2 The nine edges ruled

**Edge 1, a 1.0.0 project upgraded.** Invariant: nothing recorded is lost, one record has one leader.

| what stands in the project | rule |
|---|---|
| `launch-grant.json`, `host-probe.json` | no reader is left; the files are ignored and left in place |
| last state `running` (runner dead, or alive) | `free next` takes the request over: it writes `resumed` with `choice: taken`, prints `part_taken`, and goes on. The runner's stage in flight starts again from its brief; its replies are set aside by `fresh`, as today in `leadOn` |
| runner still alive | the `resumed` row ends its claim: 1.0.0's own `beats` sees that within 30 s and kills its launch, and every row it tries to write is refused (`mayWrite`). `part_taken` tells the agent to wait one minute first. Fork F2 |
| `waiting` with open questions | `next` prints the questions again (`park`) and starts nothing |
| `waiting`, all answered | `next` hands the brief plus the answers to a fresh subagent. The stage is not repeated: its launch had ended |
| `dead_end` | `free resume --choice retry` or `stop`; `without` by fork F1 |
| no state row (a cut start) | `next` starts at the first stage |
| `done`, `stopped` | `free status` prints the record as before |

One window is accepted and named: a person's `retry` or `without` claimed by a 1.0.0 runner that died before it wrote its next row (under a second of local code) is not remembered; the stage runs once more, and the dead end can be answered again.

**Edge 2, the idle story flow stays.** `data/launches.yaml` (six story rows), `rows/walk_data.go::checkLaunches`, `exit_check`, `record`, `assignments` stay compiled and tested. Unreachable today and after: the `exit_check` and `record` verbs' story road and the route loading, as D-88IMT item 3 says. New in this change: the story rows' caps and tools keep only their shape check as a reader. They stay until the trial operation's judgement.

**Edge 3, the variables.** `FACTORY_KIND`, `FACTORY_STAGE`, `FACTORY_ATTEMPT` had one writer, `run.go::granted`, which goes; `FACTORY_GROUP` and `FACTORY_AGENT` have none already (grep `FACTORY_[A-Z]+` over `factory/{cmd,tools}` Go: every other hit is a reader, a test or a comment). All five and `local.LaunchField`, `local.InLaunch` go (node C). `FACTORY_STORY`, `FACTORY_MODE`, `FACTORY_HOST_PROFILE` are set by a person or an operator and stay.

**Edge 4, verbs.** Vanish: `free run`, `free wait`, `host_adapter probe`, `host_adapter grant`. Stay: `free start`, `free resume`, `host_adapter list`, `host_adapter register --print`. One line each, exit 2, from a small map read before the "unknown subcommand" refusal:

- `free run`, `free wait`: `the factory no longer runs stages by itself; go on with the request: factory free next --task <id>`
- `host_adapter probe`: `no profile is stored any more, so nothing is tested; print the setup: factory host_adapter register --print --profile <id>`
- `host_adapter grant`: `the factory starts no agent, so there is nothing to grant; go on with your request`

**Edge 5, the profile.** Who needs it, measured in the code: (a) `Session` -- the session variable's name; (b) `Transcripts` -- the place and form of transcript files, for the price page; (c) `register` -- the entry place and command form; (d) `Subagents` -- gone by L1; (e) `active` for grant and launch -- gone. Ruling: the choice step goes and nothing is stored.
- (a) `active`: `FACTORY_HOST_PROFILE` when set, else the one shipped profile whose own session variable is set and not empty in this process. Measured: Claude Code's shell and its child shells carry the variable (measure/runs/20261212-claude-code-session-env/notes.md; also measure/runs/phase4/free-path/safety/e0-hooks.md on Windows), Codex's shell carries its own (e0-hooks-codex.md row 9). None set, or two set (one harness started inside another): no profile, the journal prints an id as today.
- (b) `Transcripts` asks each shipped profile for the session id, so the page works in a plain terminal, where no session variable is set, and for 1.0.0 records.
- (c) `register --print --profile <id>`; without `--profile` it uses `active`, else the default form.

**Edge 6, unattended.** Served only the runner: `wait`'s test that skips the question print. Everything else is used on the led road and stays: `unattended`, `carry`, `unattendedFirst`, `deadEnd`'s `stopped` for comparison and night, `banPart`'s refusal.

**Edge 7, by ruling L1.** `subagents`, `Subagents`, `agentRoad`, `solo` and its texts go. No reader needs the distinction: grep `\broad\b|"solo"|"led"|subagents` over dashboard, journal, record, rows, collect, exit_check Go finds none (positive control: the same grep finds `launched` in dashboard/capture.go and journal.go). The page counts subagents from the transcripts. The final answer gets it from the agent itself, asked by `part_done_led`. So the agent tells the factory nothing. The rows of a 1.0.0 `solo` request read as any other.

**Edge 8, texts**: node E. **Edge 9, readers outside**: node D.

Setup by the chat agent (ruling L2): it may, when the person asks for it. The person's part is trust: the digest comes from the person, never from the package or the project. No code refuses this after node C.

The session variable's suffix (ruling L2): no invariant needs it. What protects the value is `s.Check` (a secret-shaped value is refused), the length and control-character test, and the profile being shipped data. The pattern becomes a plain variable name.

## 2. Order and landing

A1 -> A2 -> B -> then C, R (parallel) -> D with B -> E last. One pull request for all: nobody should get a package with half of it.

| node | may break alone |
|---|---|
| A1 | builds alone; leaves `hostadapter.ConfirmedOrTried`, `Grant`, `Call` with no caller, so the dead-code ratchet is red until B |
| B | breaks `forge/tests/test_score.py` (reads `launch-confirmed.golden`) and `measure/tools/arm.py` (calls `probe`, `grant`): lands with D |
| R | needs B (`project.go::freeToolWords` reads `ReadLaunches`) |
| C | needs B (`project.go` is shared, serial) |
| E | texts only; the verb tests read START.md, so after A1 and B |

## 3. Node A1 -- the runner leaves `free`

owns: `factory/tools/free/*.go`, `factory/data/assignments.yaml`, `factory/tools/rows/brief_test.go`, `factory/cmd/factory/free_launch_test.go`.

**run.go goes:** `dead`, `runStages`, `beats`, `entry`, `afterClaim` (`carrier` stays here for `finalGone` and goes in A2 with F1), `afterWaiting`, `deaths`, `takeover`, `runnerWords`, `logTail`, the loop of `stage`, `pass`, the method `deadEnd`, `deadAt`, `led`, `agentRoad`, `call`, `killedLaunch`, `owed`, `writeOwed`, `sessionEvent`, `putTokens`, `rowTokens`, `granted`, `died`, `attemptEnv`. Runner fields: `canResume`, `lastSession`, `lastReply`, `back`, `words`, `agent`, `road`, `cancel`. Imports `context`, `sync`, `io`-only uses, `host_adapter`, `journal` as they fall free.

**run.go stays, used by the led road:** `newRunner`, `onboardPlan`, `stages`, `planBefore`, `stageGroups`, `saveOnce`, `doubtOnce`, `at`, `overGate`, `split`, `afterGate`, `fresh`, `afterDeadEnd`, `readPlan`, `debts`, `brief`, `predicate`, `problems`, `unknownScopes`, `texts`, `gate`, `left`, `planLeft`, `giveBack`, `returnKept`, `render`, `attempt`, `choicesFor`, the function `deadEnd`.
- `stage(st, k)` becomes: render the brief, return `r.handOut(st, k, text)`.
- `gate`: the return condition becomes `len(all) > 0 && !r.returned`.
- `giveBack` ends with `return nil, nil, r.sendBack(st, k, text)`.

**free.go goes:** rows `run` and `wait` of `subcommands` and of `Usage`, `launched`, `spawn`, `run`, `launch`, `wait`, `waitArgs`, the trial block of `startLocked`, the grant part of `sayFront` (and `part_host_profile`), the `launched` branches of `answerAt`. `agentStart` becomes the one line that prints `part_led_continue`. `answerAt` is: `stop` -> `endRequest`; any other offered choice -> `claim(s, rec, "resumed", again, fields, before...)`, then `ledContinue`. `unattendedFirst` loses its `road` argument. Add `gone`, the map of edge 4, read in `parse`.

**next.go:** `agentLed` keeps only its state check. `next` calls the new `fromRunner` before `endWaiting`:

```go
// fromRunner takes over a request the runner of version 1.0.0 left: its `running` claim is the last state row. The `resumed`
// row ends that claim, so a runner still alive stops at its next beat.
func fromRunner(s local.Store, rec Record, rs []Row, m *maker, out io.Writer) ([]Row, error)
```
It returns `rs` unchanged unless the last state row is `running`; else, through `claimRows` with a precondition that runs `stillAt` and then `leftLaunch(s, rec, rows)`, writes `resumed {choice: taken, stage: <the last stage_start's>}`, prints `part_taken`, and returns the rows read again.

```go
// leftLaunch gives the launch a 1.0.0 runner left open its journal event with no counts, so the request's spend reads unknown.
func leftLaunch(s local.Store, rec Record, rs []Row) error
```
The last `stage_start` with no `brief` and no later row of kind `stage_session`, `dead` or `gate` -> `journal.StageSession(s, rec.ID, stage, "killed:<stage>/<group>/<attempt>", 0, nil)`; else nothing. The id form is 1.0.0's, so an event written twice merges. `endRequest` calls it where `writeOwed` stood. Dropped with `sessionEvent`: the repair of an event lost between two writes of one 1.0.0 call; named here, not covered.

`leadOn`: the restart branch is taken when `j > g`, the row has no `brief`, and no `waiting` row follows it (`lastKind(rs, "waiting") < j`). `gateHanded`: when the row has no `brief`, after `readPlan` the page is `r.lastPage(k)`, since a runner's checker had said every page before it could ask. `leadOn` calls `r.overGate(rs)` where it called `takeover` (no stage is in flight there; `overGate` answers a file with no gate row itself).

**feed.go:** `feed` goes. **ask.go goes:** the launch-field test in `ask`, `news`, in `park` the fields `session`, `resume`, `returned`, `reply` and the non-agent branch, the non-agent half of `answerTurn`. In `asked` the answer turn always returns its error. `consumed` counts only `stage_start` rows that carry `answer` and `brief`: an answer given to a dead 1.0.0 launch is handed again to the fresh one. **record.go:** `room` goes; `rowSlack` stays (`changes.go`).
**state.go goes:** `Heartbeat`, `Stale`, `pollEvery`, `watchDoor`, `watchRefusal`, `runnable`, the `running` branch of `claimRows` with the grant fields, the grant lines ("tools of a run") of `view`. **entry.go:** the `launched` refusal of `otherState` goes, so such a request gets the line "is still open".

**assignments.yaml goes:** `part_why_died`, `part_why_launch`, `part_why_lost`, `part_why_lost_log`, `part_why_lost_nolog`, `part_runner_stopped`, `part_runner_started`, `part_runner_watch`, `part_reply_dropped`, `part_grant`, `part_trial_ok`, `part_trial_failed`, `part_host_profile`. New and changed rows:
- `part_taken`: `The runner of an earlier version of the factory led this request; you lead it from now on, from where its record stands. If the factory was updated a moment ago, wait one minute before you start the next step: a runner still alive stops by itself within that time.\n`
- `part_led_continue`: `This request goes on step by step; continue: factory free next --task %(task_id)s\n`
- `part_dead_end`: in (retry), `as a fresh agent. The factory: one more launch and its cost.` becomes `. The factory: one more run of this step and its cost.`; the last words `if this launch succeeds` become `if this run succeeds`.
- the `free` row's text, second sentence: `The factory goes on in stages: factory free next --task <id> gives each brief, and you see that it is done.`
`rows/brief_test.go` keeps its two lists of part rows equal to the table.

**Tests.** The stub host stops being a harness and stays as the test's "subagent": `stub_test.go` loses `hello`, the grant doubles, the runner branch of `TestMain`, `launchBinary`, `grantFile`, `hostOf`'s profile, receipt and grant; its variables become `FREE_STAGE`, `FREE_ATTEMPT`, `FREE_STORE`, so node C cannot touch it. `turn` (next_test.go) is the one step; `drive` becomes a loop: `turn` until no `Brief: ` is printed, `reply` after each checker page.

test: (red before) table `TestNextTakesUpAnOldRequest`, one row per line of the edge 1 table, rows files written as 1.0.0 wrote them (kinds `road: launched`, `running` with a claim and a `beat`, `stage_start` with no `brief`, `waiting`, `dead_end`): the stage handed, the questions printed, the `resumed` row, and that no earlier row's bytes changed. A checker group in `waiting` hands its answer turn, not page 2.
test: (red before) a `running` request with an open `stage_start`: after `next` and, in a second row, after `resume --choice stop`, `journal.Spend` prints `unknown (k of n known)`; with a `stage_session` row after it no event is added.
test: (red before) `free run --task x` and `free wait --task x --cap 5` exit 2 with the line of edge 4, whatever flags follow.
test: `TestNextWalksTheRoute`, `TestNextPagesAndSaid`, `TestNextReturnsOnceThenDeadEndsDebtsAndDrops`, `TestNextReturnsOnceThenDebtsAnOmittedTarget`, `TestAgentLedQuestionAndAnswerBrief`, `TestAgentRoadAsksOnce`, `TestNextOnboardingHandsTheExecutorFirst` pass with changes to the fixture alone: this is the proof that the led road is unchanged. The builder shows their diff in the report.

Ported to `drive` over `next` (the behaviour is shared; keep the expectation, change the driver): `TestRenamedReorderedTablesSameRuns`, `TestLeftoversAreDebtsAndDroppedRows`, `TestGroupsMinutesAndSubfolder` (without its minutes part), `TestGateReturnIsKept`, `TestGateReturnCollectFailureKeepsRequest`, `TestDoubtCollectFailureKeepsRequest`, `TestOneReturnHoldsBothKinds`, `TestRenamedStandReturnsAtT1`, `TestResumeRetryAndRefusals`, `TestEndingBeforeTheSavers`, `TestSaversCloseAcrossSessions`, `TestEndPrintAndSaversRunOnce`, `TestSaversRefuseAfterTheEnd`, `TestTakeoverAtAFailingGate`, `TestTakeoverAtAKnowledgeOnlyGate`, `TestPlanLearnedProblemIsADebt`, `TestStopAtEveryState`, `TestOnboardRouteCheck`, `TestOnboardingRunsOnlyTheExecutor`, `TestOnboardingRowDefectRefuses`, `TestUnknownScopeProblem`, `TestUnattendedCarriesTheQuestion`, `TestAskAndSaidRefusals`, `TestWithoutOnAWaitingFinal`, `TestStartRefusalsLedAndStubSteps` (its refusals only), `TestSecondStartRefusedWithItsDoor` (its `waiting` rows). A port whose expectation already stands in a `next` test is deleted, not doubled, and the report names the pair.

Go with the runner: `TestQuestionAnsweredOnTheLaunchedRoad`, `TestDyingAnswerTurnLosesNoReply`, `TestQuestionInTheReturnTurnCrossesProcesses`, `TestWithoutOnAWaitingLaunchedRequest`, `TestStartRepeatsTheTestLaunch`, `TestStartRunsStages`, `TestGrantChangeLeadsTheRequest`, `TestDeadEndsAndEntry`, `TestResumedSessionAndResultLines`, `TestNoReplyAndDeadLaunch`, `TestNoResumeLeavesDebts`, `TestLostClaimStopsTheRunner`, `TestRetryOnceThenDeadEnd`, `TestWaitStatusRunAreReadOnly` (keep its `status` part), `TestTakeoverRelaunchesTheStageInFlight`, `TestLostRunnerDeadEndNamesItsLastWords`, `TestRunnerWordsRedactBeforeTheCut`, `TestCheckerRestartAndLedResume`, `TestGateReturnDeathAndDoubt` (keep its doubt part), `TestStopARunningRunner`, `TestResumedLaunchKilledLeavesUnknownSpend`, `TestMeasuredRowBeforeItsEvent`, `TestTakeoverKeepsTheDeadRunnersRetry`, `TestWatchRowOnALaunchedRequest`, `TestSessionEventTokens`, `TestLaunchWritesNoMoney`, `TestBeatsSurviveABusyLock`, `TestNextTakesOverARunnersRequest` (replaced by the first test), `cmd/factory/free_launch_test.go` whole. Stub scripts under `testdata/stub/` with no reader left go too (Grep each name).

est.: Go and data 1,130 out, 110 in; tests 1,650 out, 380 in.

## 4. Node A2 -- one road, one text, no claim

owns: the same files as A1, after it.

- Roads go: `lastRoad`, `knownRoad`, `unknownRoad`, `continueDoor` (its callers in ask.go, entry.go, state.go print `next`), the road branch of `where`, the road line of `doorLines`, the `road` row. `where(rs)` returns the last state kind, `running` for none or `resumed`, and the door `part_led_continue` exactly when the word is `running`.
- Claims go: `holds`, `ErrClaimLost`, the claim test of `mayWrite` (its refusal after an end stays), the `claim` argument of `appendRow`, `newRunner` and `deadEnd`, the runner's `claim` field, the returned id of `claim` and `claimRows`; `claimRows`' kinds become `resumed`, `stopped` and those Grep shows in use.
- Texts: `part_solo`, `part_solo_no`, `part_solo_unknown`, `part_next_solo`, `part_done_solo` go. The row ids `part_next_led` and `part_done_led` stay, since only the text changes:
  - `part_next_led`: `Give this brief file to a subagent with a fresh context; do not do this step yourself.\nBrief: %(brief)s\nIf you have no way to start a subagent, do the step yourself now, only this one step; where the brief tells you to end, go on with the next line instead.\nWhen the step is done: factory free next --task %(task_id)s\n`
  - `part_done_led`: `Say in your answer how the stages were run. If you did any of them yourself, say that these stages were not independent, and that the result was not independently checked if you did the check yourself.`
- `timing`: with no row holding `duration_s`, the first half reads `stage time: unmeasured`.
- Fork F1 as recommended: `goneWithout`, `finalGone`, `saveStage`, `carrier`, `save.go::gone`, `lastFile`, `deadSaveFile`, `notSaved` and the `dead` arguments of `save` and `gather`, `view`'s `dead`, the `without` half of `deadEnd` and of `choicesFor` (which becomes the literal retry, stop), both `part_without` rows, `part_unchecked`, the `%(without)s` slot. `offeredAt` drops `without` from the choices of an old `dead_end` row.

test: (red before) `resume --choice without` on a 1.0.0 dead end row that lists it is refused, naming `retry, stop`; nothing is written; `retry` then hands the stage.
test: (red before) one `next` print for a profile, for an unshipped harness and with no session variable: the same bytes; no `road` row is written; a rows file of 1.0.0 with `road: solo` or an unknown road word goes on with `next`.
test: (red before) `status` of a running request prints `state: running` with its door, and `stage time: unmeasured`; of a 1.0.0 record with durations, their sum.
Go: `TestFinalGonePredicate`, `TestLastStageGoneWithoutKeepsHerRows`, `TestWithoutAtTheDeadFinalRunsTheSavers`, `TestClaimEndsAtAnyStateRow`, `TestWritersAroundClaim`, the claim half of `TestClaimsAndRows`, the road rows of `TestOtherRequestsNeverBlockBeyondTheTable`.

est.: Go and data 260 out, 35 in; tests 330 out, 70 in.

## 5. Node B -- `host_adapter` without launch, grant and receipt

owns: `factory/tools/host_adapter/*` (goldens included), `factory/data/hosts/*.yaml`, `factory/data/craft-pages.yaml` (`common` only), `factory/cmd/factory/project.go`, `factory/cmd/factory/project_test.go`.

- `launch.go` and `grant.go` are deleted whole. `expand` moves to adapter.go, `readCapped` with `maxFileLen` to transcript.go; nothing else of the two files is read elsewhere (grep `hostadapter\.` over factory Go: free, project.go, stub tests; dashboard uses only transcript.go's names).
- `adapter.go` goes: `checkGrant`, `grantOpts`, `grantArgs`, `receipt`, `launchReceipt`, `errNoReceipt`, `errBadReceipt`, `withProbeDoor`, `unreadableReceipt`, `selected`, `receiptProfile`, `writeJSON`, `sameHost`, `checkedReceipt`, `probe`, `probeLaunch`, `profileArg`, the profile fields `Launch` and `Subagents` with their checks in `check`, and the sha256 `load` returns. Both hosts files lose `launch` and `subagents` in this same node, since the decoder refuses unknown fields.
- `shipped(s) ([]profile, error)`: every shipped profile, sorted by id, taken out of `list`; `list`, `active` and `Transcripts` use it.
- `active(s) (profile, error)`: the rule of edge 5 (a). `errNoProfile` for none; for two or more, an error naming their ids and `set FACTORY_HOST_PROFILE to the one this session runs in`.
- `Session`: the active profile's variable; `errNoProfile` and the two-profiles error give an empty session, as today with no profile. With `FACTORY_HOST_PROFILE` set, a bad value is refused as today; for a profile found by its variable, a value that is no session id (over 256 bytes, control characters, `printed:`, `unknown`) gives an empty session, never a refusal: the person set nothing, so no command may stop on it. A secret-shaped value is refused by `s.Check` in both cases. `SessionForProfile` has no caller outside the package: folded in.
- `sessionName` becomes `^[A-Z][A-Z0-9_]{0,127}$`.
- `Transcripts`: check the id's form once, then ask each shipped profile (today's body under a method of `Transcript`); the first that finds the session answers; else `Why` is each profile's own word as `<id>: <why>`, joined by `; `.
- `register`: no `--profile` -> `active`; none -> the default form, whose reason reads `no profile fits this session; if factory host_adapter list names your harness, print this again with --profile <id>`. `Usage` and `CheckArgs` hold `list` and `register`, plus the `gone` map of edge 4.
- `craft-pages.yaml` common: `entry_line` -> `QA factory here. A subagent with a brief follows its brief, not this line. The person starts a request with `<call>`; do not start one on your own. When they call it, follow the command text at `<command place>` and what the factory prints. Set the factory up or change its setup only when the person asks: `<package>/START.md`. If the package is absent, ignore this line. (light-factory entry)`. `command_text` line 3 ends after `tells you to do`, plus `; change the factory's setup only when the person asks for it.` `register-claude-code.golden` follows; `launch-confirmed.golden` goes.
- `project.go`: `init`, `freeToolWords`, `grantText` go; tests at `project_test.go` that run `probe` set the profile's session variable instead, and the test of the two readers goes.

test: (red before) `TestActiveProfile`, a table over fixture profiles: one variable set; none; two; empty value; `FACTORY_HOST_PROFILE` over a set variable; an unshipped and a malformed id; a control character and a 257-byte value by detection (empty session) and by `FACTORY_HOST_PROFILE` (refused); a variable named `X_RUN`; a secret-shaped value. No file is written in the work root.
test: (red before) `Transcripts` with no variable set finds a session and a `printed:` id under a fixture place; an unknown id names each profile's word.
test: (red before) `probe` and `grant` with any flags exit 2 with their line; a stale `host-probe.json` and `launch-grant.json` in the work root, valid or broken, change no command's output.
test: `TestRegisterPrintsTheCommandBlock`, `TestRegisterWithNoCommandRowSaysDefault`, `TestRegisterName`, `TestCommandRowShape`, `transcript_test.go`, `dashboard/capture_test.go` pass; the last is the proof that the price page reads 1.0.0 launches as before.
Go: `launch_test.go` (move `TestReadCappedLineCap` to transcript_test.go), `TestGrantNeedsItsReaders`, `TestStandingGrantSurvivesTheAgent`, `TestGrantDoors`, `TestLaunchReceiptHoldsNoCost`, `TestProbeWritesOnlyWhatIsRead`, `TestOldReceiptRefused`, `TestUntrustedReceiptAndProfile` (keep its profile half), `TestCheckedLocalConsistency`, `TestReceiptDoorsF3F4`, the receipt rows of `TestDoorsAndActs` and `TestOutputAndStoreFailures`.

est.: Go and data 1,330 out, 120 in; tests 1,330 out, 140 in.

## 6. Node C -- the launch variables

owns: `factory/tools/local/caller.go`, `caller_test.go`, `factory/cmd/factory/{main,project,exit_cli}.go`, `record_cli_test.go`, `dashboard_cli_test.go`, `version_test.go`, `project_test.go` (after B), `factory/tools/journal/{journal,journal_test}.go`, `factory/tools/dashboard/{end,end_test,cmd}.go`, `factory/tools/install/{install,install_test}.go`.

- `InLaunch`, `LaunchField`, `errLaunched`, `openStore`'s `launched` argument, `storeAction` (folds into `project`), `launchedFree`, `operatorProject` (its callers use `project(fn, false)`), `journal.launch` with its two uses, `EndBuild`'s guard, the refusal in `installPackage`, `adapter`, `checkExit`, and `install.go`'s `FreeTicket` refusal: all refuse a caller that no longer exists.
- Stay: `FreeTicket`, `SessionTicket` (an empty `FACTORY_STORY` is still refused where a ticket is read: `free start`, `record`).
- `exit_check` answers with a named ticket set, where it said `unreadable`: the story flow's behaviour is otherwise untouched.

test: (red before) with `FACTORY_KIND` and `FACTORY_STORY` set: `free start`, `journal tickets`, `host_adapter list`, `dashboard page` work, and `EndBuild` starts one build.
test: `TestSessionTicket` unchanged.
est.: Go 75 out, 10 in; tests 120 out, 15 in.

## 7. Node R -- launches.yaml without the free stages

owns: `factory/data/launches.yaml`, `factory/tools/rows/launches.go`, `launches_test.go`, `walk_data.go`, and the walk tests that count these rows.

- Delete `launches.go` and `launches_test.go` whole; `walkLaunches` calls `table[launch](r, "launches")` directly, and the walk test's missing-table row keeps that error covered.
- Delete the five `free_*` rows; `checkLaunches` loses its `free` parameter and the `isFree` test, so a free stage in the table is an `unknown stage`.

test: (red before) a `free_plan` row in the table is a finding; the shipped table has none.
test: the story rows' findings (missing performer, nonpositive cap, duplicate) pass unchanged.
est.: Go and data 55 out, 3 in; tests 35 out, 8 in.

## 8. Node D -- measuring and forge tests

owns: `measure/tools/arm.py`, `measure/free-path/U3/card-launched-win.yaml`, `card-led-win.yaml`, `runbook-win.md`, `forge/tests/test_arm_prepare.py`, `forge/tests/test_score.py`.

- `install_factory`: the `probe`, `grant`, `probe` calls go; `register --print` gets `--profile <card profile>`. The `launch_grant` key goes from the docstring, the call and the card check, with no special case for an old card.
- The pricing keeps its reader of `road` rows and of launched transcripts: rows measured on 1.0.0 stay readable. A new run gives `roads: []`.
- The two win cards were one experiment with one difference, which is gone: `card-launched-win.yaml` is deleted, `card-led-win.yaml` loses the key. `runbook-win.md` gets one first line: `Done on package 1.0.0 (result: measure/runs/phase4/free-path/two-roads/result.md); newer packages have one road.`

test: (red before) prepare calls exactly `register --print --profile <id>` of `host_adapter`; a refusing `register` refuses the arm. `test_launch_grant`, `test_probe_grant_probe_and_each_refusal_refuses_the_arm`, `test_probe_runs_before_register_and_a_failing_probe_refuses` go, with the fake's `grant` and `probe` branches and `LAUNCH`.
est.: 30 out, 5 in; tests and cards 125 out, 15 in.

## 9. Node E -- texts

owns: `factory/START.md`, `factory/RULES.md`, `forge/BOOT.md`, `forge/FACTORY.md`, `forge/mechanisms.json`, `forge/universality-names.json`, a notes file for the next version.

- START.md: paragraph 2 loses the two clauses on launches; "do not start a launch" goes from its last sentence. Steps 1 and 2 of the install section: `The person gives the digest, from the place they trust; an agent never takes it from the package or the project. With the digest given, the agent in the chat may do every step below when the person asks for it.` The setup section becomes two steps: `factory host_adapter list` names the profiles; `factory host_adapter register --print --profile <id>` prints the entry line and the command, to be put where it says (a harness with no profile: the same command with no `--profile`). The paragraph on `FACTORY_HOST_PROFILE`: `Only when one harness runs inside another: set FACTORY_HOST_PROFILE to the one you work in.` The operator-terminal paragraph keeps its sentence on `FACTORY_STORY` alone. In "Work on one request" the subagent bullet says ruling L1's rule and drops "On the agent-led road" and "On a host with no subagents the factory says so first".
- RULES.md: line "This start load describes the configured launch..." -> what binds is the brief, and any harness goes the agent-led way; its sentence on time and token ceilings goes. "a missing route row or launch profile leaves the agent-led path" -> the row alone. The relaunch and `run_stage.py` clauses are the story flow's design and are left. "A story's spend is the sessions its own journal names -- a record of what the factory launched": drop the last clause.
- Craft pages: no change (`launch probe` in onboarding.md names the old factory; "In an unattended run" in questions-to-person.md stays true).
- BOOT.md provisions, by D-89IMT. 1: `... one story record passes between them, code prints the next stage's brief and checks each stage at its gate, the agent in the chat gives the brief to a fresh subagent, and inside a stage the executor acts as a free agent`. 9: `Routes are data rows and one road leads them all, the agent in the chat: story, ...`.
- FACTORY.md: section 2, the road list starting `Среда позволяет запускать агентов из кода` becomes the one road; section 8 item 3 (the probe) becomes: the profile is found by the harness's session variable. In section 11 the limit rows say that they are the idle story flow's declarations.
- mechanisms.json, row `factory/tools/host_adapter`: protects `the session id, the transcripts' place and the command's form are read from shipped data`, cost `reads the shipped profiles`. Other factory/ rows: Grep `launch|runner`. universality-names.json: the `launch_test.go` row goes.
- Release notes of the next version, for the person: one road on every harness; setup in one step, also by asking the agent; `free run`, `free wait`, `probe`, `grant` are gone; stages no longer go on when the chat is closed; before updating let open requests end or stop them -- one left open goes on with `factory free next`; the files `launch-grant.json` and `host-probe.json` may be deleted. The 1.0.0 notes stay as they were published.

test: `TestShippedVerbsAreNamed`, `TestNamedVerbsAreShipped` and the page tests pass; Grep over `factory/` for `free run|free wait|host_adapter (probe|grant)|launch grant|test launch|runner` finds only the `gone` lines, `part_taken`, comments on 1.0.0 records, and craft pages' "test runner".
est.: 60 lines out, 40 in.

## 10. Readers of what goes

| removed | search (Grep over factory, measure, forge/tools, forge/tests) | readers, and where they change |
|---|---|---|
| host_adapter launch and grant names | `hostadapter\.` in factory Go | feed.go, free.go, run.go, state.go, stub_test, run_test -> A1; project.go, project_test -> B; rows/package.go (`CheckProfile`) unchanged; dashboard (transcript names) unchanged |
| part rows | `part_(solo\|grant\|runner\|trial\|why\|done\|next\|host_profile\|reply_dropped\|without\|unchecked\|led)`: 86 hits in 17 files | free -> A1, A2; project.go, host_adapter -> B; rows/brief_test.go -> A1, A2; none in forge/tools, forge/tests or measure |
| `ReadLaunches`, `FindLaunch` | see C4 | A1, B, R |
| launch fields | `FACTORY_[A-Z]+` | C; `next_test.go`, `stub_test.go` -> A1 |
| `probe`, `grant` verbs | `host_adapter\|grant\|probe` in measure and forge/tests | arm.py, U3 cards, test_arm_prepare, test_score -> D |
| `road` rows | `roads` in arm.py; `road` in the other packages | arm.py unchanged for old rows; no other |
| `stage_session` journal events | `StageSession\(` | writer `leftLaunch`; readers `Spend`, `Accounting`, dashboard unchanged: they show 1.0.0 requests |
| goldens | `golden` in forge/tests, forge/tools, measure/tools | test_score.py -> D |

Blind spot not searched by this role: `forge/tools/dispatch.py::READER_ROOTS` whole, and `.claude/`. For the Lead: `git grep -nE "launch-grant|host-probe|free (run|wait)|host_adapter (probe|grant)" -- . ":!logs" ":!forge/archive" ":!forge/specs" ":!measure/runs"`.

## 11. Forks

- **F1. `without` at a dead end of an old request.** Only a 1.0.0 request that stood at a checker's or the last stage's dead end can still use it. (a) Remove: about 130 lines of code and 120 of tests go; such a request offers retry and stop, and a retry is now likelier to work, since no launch can fail. Costs: the old question's printed text still lists `without`, and the refusal names the two that are left; `free status` of an old request that ended this way may print the answer line of an unfinished save.json. (b) Keep it for old records. Recommended: (a). It drops behaviour built by W-659LOQ and L-509LOQ, so the Lead confirms it.
- **F2. A runner still alive at the update.** (a) `next` takes the request over at once, and the text asks for one minute's wait: no code. (b) `next` refuses while the last beat is under 90 s old: keeps `Stale`, `Heartbeat` and a test, about 40 lines, for a case that ends minutes after the update. Risk of (a): an agent that ignores the line may for up to 30 s work beside the old stage; the rows are safe either way. Recommended: (a).

## 12. Small choices closed by the designer

- `run.go`, the type `runner` and the row ids `part_next_led`, `part_done_led`, `part_led_continue` keep their names: a rename hides the removal in the diff.
- `FACTORY_HOST_PROFILE` stays: it settles two harnesses in one shell, and the tests use it.
- `journal.StageSession` keeps its token argument: its tests write the 1.0.0 lines the page must read.

## 13. Totals (est., not verified)

All nodes: code, data and texts 2,940 out, 323 in; tests 3,590 out, 628 in.

## 14. Reading trail

Read whole: the brief, RULES.md, result.md, START.md; free/{run,next,free,feed,entry,state,ask}.go; host_adapter/{adapter,launch,grant,transcript}.go; both hosts files; cmd/factory/{main,project,exit_cli}.go, free_launch_test.go; local/caller.go; dashboard/{capture,end}.go; journal/journal.go; rows/{launches,package}.go; launches.yaml; owner-words records W-692IMT to D-89IMT. In part: assignments.yaml (part rows), craft-pages.yaml (common), save.go (86-270), walk_data.go (33-89), next_test.go, stub_test.go, arm.py (795-864), install.go (108-122). By name or by their "Expected from" line only: run_test.go, launch_test.go, adapter_test.go, project_test.go, test_score.py, test_arm_prepare.py. So the test lists of A1 and B rest on names and stated expectations: the builder reads each test before it goes and reports any that guards what the led road still does.
Not read: FACTORY.md outside the grepped lines, `dashboard/page.go`, `forge/ci-jobs.json` (a name search found no removed name).

## 15. Rulings of the Lead (22.12.2026)

- F1 (a): `without` goes as an answer to a dead end only. As an answer to an open question at `waiting` ("go on without an answer") it stays: `offeredAt` at `waiting`, `unattendedFirst`, `questionsView`.
- F2 falls away with section 16 item 1.
- The two edits to `forge/BOOT.md` and `forge/FACTORY.md` are the owner's words W-699IMT and D-89IMT carried in; nothing else of the provisions changes.

## 16. Changes after the plan review (they win over the text above)

Review: `forge/specs/reviews/20261222-t-10816IMT-launched-road-out-review.md`.

1. **A request the runner of 1.0.0 leads is not taken up (replaces edge 1's takeover; review findings 1 and 2 fall away with it).** Version 1.0.0 came out on 22.12.2026 and its launched requests are few; a takeover needs a new function, a reader of old row forms and a table of tests, against the owner's aim. The rule: when the last `stage_start` row has no `brief`, or the last state row is `running`, and the request has not ended, then `free next`, `free said`, `free ask` and `free resume` with any choice but `stop` refuse with one line: `version 1.0.0 of the factory ran the stages of this request by itself, and this version does not take it up; its files stay in <record>. End it with: factory free resume --task <id> --choice stop, then start the request again`. `free status` prints the record and the same line as its door; `resume --choice stop` ends it from every state, `running` included: the end row makes a runner still alive stop, since `mayWrite` refuses its rows. One small predicate over the rows, one text row (`part_old_runner`). No `fromRunner`, no `leftLaunch`, no `part_taken`; no change to `leadOn`, `gateHanded`, `consumed` for old rows. Named, not covered: the spend of the one launch such a runner left open is missing from the journal's sum.
   A request the agent led in 1.0.0 (`road` `led` or `solo`, its `stage_start` rows carry `brief`) goes on as before.
   Test (red before): rows files of 1.0.0 with a runner at `running`, `waiting`, `dead_end`: each verb refuses with the line and writes no row, `stop` ends each; a led one goes on.
2. **Roads go in A1**, not A2: the first bullet of A2 and the texts `part_next_led`, `part_done_led`, `part_solo*`, `part_next_solo`, `part_done_solo` move into A1 with their tests. A2 keeps claims, `without` at a dead end, `timing`.
3. **The proof that the led road is unchanged (A1).** Before the first edit the builder records on the base commit the led road's prints, briefs and rows (ids and times masked) for the stubs `happy`, `pages3`, `nowork`, `question`, `planbad`, and shows the diff after the last edit: only the differences of section 1 item 3 may stand. A one-time check in the report, not a new test. The expectation of `TestNextPagesAndSaid` is composed in the test; `TestNextWalksTheRoute` and `TestAgentLedQuestionAndAnswerBrief` lose their road, `solo` and `wait` rows.
4. **Behaviour to keep from the "go with the runner" list (A1):** of `TestCheckerRestartAndLedResume` the second half (on the led road `retry` writes one `resumed` row, a second `resume` is refused naming status); of `TestTakeoverRelaunchesTheStageInFlight` that a rows file over the bound is named, never "no request here"; of `TestWaitStatusRunAreReadOnly` that `status` writes nothing and `retry` on a running request is refused with no row. `TestTakeoverKeepsTheDeadRunnersRetry` goes whole by item 1.
5. **A2 also:** `state.go::refusal` at a dead end offers `<retry|stop>`. `timing` prints its stage-time half only when a row holds `duration_s`; no `unmeasured` is printed (replaces C5's wording and its test).
6. **Also out (A1):** `feed.go::writeSaid`'s blank-reply branch with `part_no_reply`; `feed.go::pageText`'s branch for an empty brief. `factory/tools/rows/testdata/briefs/golden.json` joins the owns of A1 and A2.
7. **B, `Session`:** for a profile found by its variable a secret-shaped value gives an empty session too; only under `FACTORY_HOST_PROFILE` is it refused. A person's own secret pattern may match a session id, and no command may stop on it when the person set nothing.
8. **B, the direction of error in 1.1 is corrected:** an unshipped harness started from the shell of a shipped one inherits the outer variable, so the price page counts the outer session: a wrong number. No code; START.md (E) says: `If your harness is not in that list and was started from another harness's shell, unset the other harness's session variable first; else the price page counts the other session.`
9. **C also:** `dashboard.OpenLog` is lower-cased; comments that name "the free runner" or `host_adapter grant` in collect.go, gates.go, journal.go and record/storage.go are brought up to date by the node that owns the file, else by C.
10. Order: A1 and B start in parallel (disjoint files; B's `cmd/factory` part compiles once A1 is merged in), then A2, C, R, D, E. All in one pull request. L-486LOQ closes with it.

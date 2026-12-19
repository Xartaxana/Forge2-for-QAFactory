# Review t-10386LOQ: NQ, a blocking question asked at once (diff 0ab29534..8272045e)

Critic, 17.12.2026. Spec: `forge/specs/20261216-free-stages-plan-amend.md` part C NQ, r2-r5, section 1 (A 2 Questions, A 4); part B N4b, N4c. Tree: clone `scratchpad/t-10386LOQ-1/repo` at 8272045e, `git status --porcelain` empty before the probes and after each.

## Verdict lines
- NQ build: blocker -- F1, F2, F3 (a waiting state with no exit on the agent's road, a reply lost on a dead answer turn, an agent-led request left with no move). failure_class: capability.
- tests (Q5): fit_with_fixes -- 2 probes killed and 1 survived (probe 1). Rows owed: R2, R3, U1, U2, U15 (F11). The builder's report names 3 unwritten rows; 13 more spec rows are unwritten and unnamed (ruled below).
- duplication and consistency: fit_with_fixes -- Audit D-a..D-d.
- code quality: fit_with_fixes -- F10.
- one road: blocker -- F1. The `waiting` state ends by `run`'s claim on `launched` but never on `led`/`solo`.
- VARIETY: fit_with_fixes. On an unknown road, `said`, `status` and `ask` print the `next` door (ask.go:217-220, state.go:333, ask.go:171-174), and that door refuses naming status, so this is not a block. Fold it into the D-b helper. `forge/tools/universality.py` exit 3 "not judged here: python 3.13"; CI judges.
- factory node: fit. The commit carries `project differs:` and `free agent:`.
- seams P-NS3: fit. P-NB3 (b), (c): fit. P-NB3 (a): fit_with_fixes (F9).
- class completeness: I walked the surfaces of state exit on both roads (F1), answer delivery on death (F2), readers of `resumed` (F3, a new producer), record-file magnitude (F8), fail direction of the question reader (F5), the said doors (F7), and the launch fields (probe 1). Siblings from the dispatch: said's two forms (one reader `readReply`, fit). Readers of the last road row: `lastRoad` everywhere, but the door choice is written twice (D-b). Record-file readers: `fault()` (fit).
- ratchets: not read. The dispatch names no CI run of the branch.

## Findings
F1 (blocks). ask.go::park :297-301; next.go::next/lead. On road `led`/`solo` nothing ever ends `waiting`. `next` writes no state row: `claim(` is called only in free.go start, run and resume. Scenario: q1 at free_plan, `said`, `next` (answer brief), `next` (gate, hands free_execute). `lastState` stays `waiting` until `done`. (a) While free_execute works, `status` prints `state: waiting` and "answers in; continue: next" instead of `part_led_continue` (state.go::where handles only running/resumed). (b) free_execute asks q2. `park` sees `lastState == "waiting"` and writes no row. `waitingOpen` reads free_plan's row and gets []. So `status` says "answers in" while q2 is open, which is a self-contradicting packet. (c) `resume --choice without` is accepted at any later stage with no question open. It writes `unattended` and drops `part_ask` for the rest of the request. (d) `timing` counts everything from q1 to `done` as waiting. The spec says "it exits by `run` once replied (agent-led: by `next`)". The commit's "`waiting` exits by run/next" claims more than the code does. Fix: when the last state is `waiting` and its stage has no open question, `next` ends it before the answer turn with a state row through `claim`, under the precondition "last state is still that `waiting`" (e.g. `resumed` {choice: answered, stage}, after F3's fix). `park` skips its row only when the last state row is a `waiting` of the same stage and group. Row: in TestAgentLedQuestionAndAnswerBrief, after the last `next`, `status` shows no `waiting`.

F2 (blocks; rejects the deviation "a dying turn counts as delivered"). ask.go::consumed :77-84; run.go::stage. `call` writes the answer turn's `stage_start{answer:[1]}` before the launch. If that launch dies (wall_s, crash), `stage` relaunches fresh. `asked` then finds q1 replied and `consumed` true, so pend is empty and the gate runs. Her words never reach any live session. The last print and the said slot still say "reply used: <her words>". A dead_end followed by `retry` loses it the same way. Fix: `consumed` is true only when the answer row is followed, for the same stage and group, by a `stage_session` row before any `dead` row, or when the row carries `brief` (the agent's hand). Row R2 is owed.

F3 (blocks). next.go::lead :82. `de := lastKind(rs[:last], "dead_end")` is not scoped to the `resumed` row it answers. Before NQ, `resumed` followed only a dead end. NQ adds `resumed` after `waiting`, so an older dead end matches. Scenario on `led`: the planner dies twice, dead_end, `retry`, then the planner passes. free_execute asks, `waiting`, `resume --choice without` writes `unattended` + `resumed`. `next` calls `afterDeadEnd(old free_plan dead end, without)` and gets k=0: "free: only a checker is gone without". Every `next` repeats this. `resume` is refused because the last state is `resumed`, so no command moves the request. With an older checker dead end, it instead marks the asking checker's pages unchecked and carries nothing. Fix: take `de` only when the state row just before `last` is that dead_end (`lastKind(rs[:last], stateKinds...)`). Row: TestWithoutOnAWaitingLedRequest's world with one prior dead_end+retry row.

F4 (fix before merge, not blocking). run.go::deadEnd. The spec says "a second death -> `deadEnd`, its question lists the open numbers". This is not built and not reported. Fix: when the stage has open questions, append "open questions: <n ...>" to the `why` slot. The R2 row checks it.

F5 (fix). ask.go::openNums :66-67 drops `questionsOf`'s error, so state.go::runnable's `waiting` arm passes on an unreadable `questions/<n>.json`. `run` then claims and spawns a runner that fails at `asked`. An unknown becomes a pass. Fix: return the error. `runnable` refuses naming the file, as `view` already does.

F6 (fix). free.go::resume :322-326. The `unattended` row is appended outside the lock, before `claim` checks `again`. A `resume` that loses a race with `run` or a second `resume` is refused but leaves `unattended`, and the rest of the request runs unattended. `again`'s text says "the dead end was answered already" for a `waiting` (:317). Fix: write `unattended` in the same locked check as the claim. Make the text name both states.

F7 (fix). ask.go::saidQuestion :221 computes "still open" over the replied question's stage, not the `waiting` row's stage. A second reply to an answered q1, while `waiting` on q2, prints "continue: factory free run", and `run` then refuses. Fix: use `waitingOpen` in the `waiting` arms. Also, :208 prints "asked: 1..0" when nothing was asked.

F8 (fix; magnitude surface). feed.go::writeReply bounds each reply, not the file. Two replies of about 600 KB make `questions/<n>.answer.md` exceed `maxRecord`. Then `questionsOf` fails, and with it `status`, `wait`, `said` and the runner's `asked`. The `waiting` row's `reply` (deviation 1) puts a host reply of up to 1 MiB into `stages.jsonl`, whose read has the same bound. Fix: `writeReply` refuses a reply that would push the file over the bound ("give its substance in fewer"). Keep `reply` out of the row when it would push `stages.jsonl` over the bound, and say so in the answer turn.

F9 (fix; P-NB3 a). record.go:46-48 says the live count equals the copy's rows "at brief time". That is false when a row is added mid-request by another request's saver or the person: re-review t-10380LOQ-2 F12 S2 (copy 1 row, `part_pointer` says 2). QC8 (a) accepted staleness only for this request's own saver. Fix: count `part_pointer`'s rows from the copy (brief.go:346 `rowLine` over the `knowledge.md` that `copyState` already reads). Otherwise narrow the comment and name a node with its owner.

F10 (fix; code quality). These functions passed 60 lines in this diff: state.go::view :309-378 (53->70), run.go::gate :501-562 (58->62), free.go::resume :291-362 (61->72). run.go::call :589-652 grew 61->64. ask.go::asked :259-265 nests 4 levels. Extract view's question block, resume's `waiting` arm, gate's return turn, and the carry loop of `asked`.

F11 (fix; tests). Probe 1 survived: no row binds `FACTORY_ATTEMPT` (U15). free_launch_test.go `state()` hashes the names in `questions/` and the grant's path, not their bytes, while the spec row says byte-identical. next_test.go::expected takes its expected value from production `unattended()`, so the oracle follows the code; key it on the test's own mode. ask_test.go:87 pins `part_ask`'s first words; render `part_ask` the way :69 does.

F12 (fix; Changing the factory). The commit names RULES headings, not the section 1 lines it touches (A 2 Questions, A 4 rows `questions/`, `waiting`, `stage_start.answer`, `stage_session.duration_s`). Name them and correct the F1 claim.

## Deviations
1. Extra fields on the `waiting` row (session, resume, group, returned, reply): accepted. A new runner process has no other carrier, and `afterWaiting` is the one reader. The magnitude of `reply` is F8.
2. The `answer` list on `stage_start`: accepted as the carrier. "A dying turn counts as delivered" is rejected (F2).
3. `said --question` before the stage ends is delivered at its end: this is the spec's own text ("the stage gets it when it ends"), not a deviation.

## Unwritten test rows
Rows the builder named:
- R1, a reply between the runner's read and its `waiting` row: droppable. `dropped: it leaves the same rows and files as said after waiting, which TestQuestionAnsweredOnTheLaunchedRoad walks; no lock, no code of its own (ruling 3)`.
- R2, killed at wall_s with a question open: owed. One row: the answer turn dies once, the relaunch gets `part_answer`; a second death gives a dead_end naming the open numbers; `said` + `retry` gives the answer turn (F2, F4, C-9 dead_end).
- R3, a question in the gate's return turn: owed, merged with item 8 "T1 failing and a question open at one exit". The `returned` flag crossing processes (run.go::gate, afterWaiting) has no row.

Rows not named in the report:
- U1, launched `resume --choice without` on `waiting`, carries and goes on, `retry` refused: owed. The launched carry branch has no row.
- U2, ruling 10 (b), the last print lists reply used + tools: owed as one assertion after `done` in TestQuestionAnsweredOnTheLaunchedRoad.
- U15, `FACTORY_ATTEMPT` of another attempt refused: owed, 2 lines.
- These are droppable, each with its `dropped:` reason:
  - U3, a reply after the answer turn: `consumed is one predicate; R2 walks it`.
  - U5, two questions of a stage: `one []Q loop in park and answerTurn; the "still open" arm is one switch arm`.
  - U6, checker 2 asks on page 1: `asked runs after feed; no checker arm`.
  - U7, last stage asks: `no last-stage arm in asked`.
  - U8, 10 s waiting: `10 s of CI for arithmetic over rows`.
  - U10, renamed/reordered fixture: `ask.go holds no stage id (grep free_ in ask.go: 0; control: ask_test.go:103 hits)`.
  - U11, two `run` at once: `run_test.go:698 walks the same claim`.
  - U12, agent-led comparison: `unattended() is one function; its mode arm is walked by TestUnattendedCarriesTheQuestion, its row arm by TestWithoutOnAWaitingLedRequest`.
  - U13, the stub runs the rendered `part_ask`: `the stub's argv is part_ask's command with the same flags (data/assignments.yaml part_ask); a row would pin role text`.
  - U14, an old `waiting` taken by `run`: `runnable's waiting arm reads no time; run_test.go:688 walks Stale`.

## Audit (code over 2x estimate)
Duplicates:
- D-a: project.go::launchedFree :143-157 copies `project`'s body (:127-138). Merge into one body that takes `launched`; about 7 lines go.
- D-b: the continue door is chosen by road twice, ask.go:217-220 and state.go:333. Merge into one helper in state.go (status door on an unknown road); about 3 lines go.
- D-c: `num` (ask.go:35), `grp` (state.go:225) and next.go:123's page cast do one thing. Merge into `num`; 2 lines go.
- D-d: `lastState` is new, but the old idiom stays on lines the diff edits (next.go:68, free.go:300-301). Merge, 0 net lines.
- Keep: askingStage's end text vs `refusal()`. The spec gives `ask` the start door on dead_end too.
- Keep: `readReply`. It merges said's two readers.

Tests no row needs:
- ask_test.go:115-117, `open: 1` on led: the branch is road-independent and ask_test.go:51 already walks it. Cut 3 lines.
- ask_test.go:174, the `rec.Dir` row, with code ask.go:185 `|| rel == "."`: a directory is refused by the read anyway through `fault`. Cut both, 2 lines.
- TestAskAndSaidRefusals has two tables. Merge into one (args, stdin, want); about 6 lines go.
- TestWithoutOnAWaitingLedRequest builds a separate world. Begin it as a second request in the led world. Keep the others: their host profiles differ.

Code no requirement needs: none found beyond ask.go:185. I grepped the diff's new identifiers against the NQ build lines. `timing`, `duration_s`, `lastReply`, `live` and `back` are each needed by a spec line.

## RULES pass
- Minimal code: fit (audit).
- Refusals and doors: blocker (F3: no move), plus F7.
- Text shown to a person: blocker (F1 (b) contradicts itself).
- Contracts: fit.
- Identity and evidence (every state has a way out): blocker (F1, F3).
- Delivery: n/a.
- Measurement: F1 (d), F2 (a false "reply used").
- Writing code: F10. The regex `replyHead` is proven by test 1's "### reply 2".
- Universality: VARIETY line above.
- One action: D-a..D-d.
- Continuity: the producers and readers of `answer`, `duration_s` and the `waiting` fields are each walked; F9.
- Changing the factory: F12.

## Spot-checks
- P-NS3: knowledge.go:500 `lineBreaks` exists, so the comment holds.
- fault(): the old gates.go ladder is unchanged except that the PathError is unwrapped.
- No Cyrillic in the diff or the commit (0; positive control "абв" gives 3), and no control bytes.
- Line endings: LF by attribute.

## Trail
Read: ask.go whole; the diff of run.go, state.go, next.go, free.go, feed.go, brief.go, gates.go, record.go, project.go, main.go; ask_test.go whole; test diffs; RULES.md whole; spec NQ, QC7-QC10, N4b, N4c.
- DoD, in the clone: `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/collect/ ./tools/rows/ ./cmd/factory/`
```
ok  	factory/tools/free	28.368s
ok  	factory/tools/collect	0.127s
ok  	factory/tools/rows	0.597s
ok  	factory/cmd/factory	0.619s
```
- probe 1: ask.go, drop the `FACTORY_ATTEMPT` clause; TestLaunchedStageReachesOnlyItsOwnAsk; control pass; `outcome: survived`.
- probe 2: next.go::hand, drop `row["answer"] = r.answers`; TestAgentLedQuestionAndAnswerBrief; `ask_test.go:131: led: the gate and the next stage`; `outcome: killed`.
- probe 3: ask.go::answerTurn, drop `r.lastReply`; TestQuestionAnsweredOnTheLaunchedRoad; `ask_test.go:72: resume=false`; `outcome: killed`.
- After each probe, `git status --porcelain` printed nothing.

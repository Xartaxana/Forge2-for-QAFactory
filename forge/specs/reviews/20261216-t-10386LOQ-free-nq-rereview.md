# Re-review t-10386LOQ: NQ fix round 1 (diff 8272045e..94db3d76)

Critic, 17.12.2026. This re-reviews `20261216-t-10386LOQ-free-nq-review.md`. Tree: clone `scratchpad/t-10386LOQ-2/repo` at 94db3d76. `git status --porcelain` printed nothing before the probes and after each one.

## Verdict lines
- overall: fit_with_fixes. No finding blocks. The fixes owed before merge are T1-T2 and N1-N5.
- NQ build (F1-F3 blockers): fit. Each one is fixed, and a probe kills each fix.
- tests (Q5): fit_with_fixes. 3 probes, 3 killed. The owed rows R2, R3, U1, U2 and U15 are written. Two rows are still owed (T1: F5, F8) and two duplicate rows should be cut (T2).
- duplication and consistency: fit. D-a..D-d are done. I grepped the diff's new helpers (stillAt, continueDoor, attemptEnv, died, offeredAt, ledContinue, partition, carry, giveBack, questionsView, endNotes, room) against the package for the same shape and found no second implementation. `grp(` has 0 hits in factory/ (control: `num(` 16).
- code quality: fit_with_fixes. No production function is over 60 lines and none nests past 3 levels (awk over tools/free/*.go and project.go). The test helper harness is the exception (N2).
- one road: fit. `waiting` now ends on both roads: `run`'s claim on `launched`, and on `led`/`solo` the `resumed {choice: answered}` that `next` writes (endWaiting).
- VARIETY: fit. On an unknown road continueDoor gives `status` (state.go continueDoor). That door is not a block.
- factory node: fit. The commit carries `project differs:` and `free agent:`.
- class completeness: I walked the waiting exit on both roads, answer delivery on death (dead row on a failed launch and on takeover), the readers of the new `choice: answered` value (`["choice"]`: next.go:82 and run.go:321, both only behind retry or dead_end), and the readers of questionsOf's error (every caller of openNums, waitingOpen and questionsOf). On record-file magnitude, F8 covered `answer.md` and the rows file, but its third file in the same read is not covered (N4).
- ratchets: not read, because the dispatch names no CI run.

## Per finding
- F1: fixed. ask.go endWaiting, called from next.go next, writes a `resumed {choice: answered, stage}` through claim with stillAt, while that waiting is the last state and no question is open. park (ask.go, the agent road) adds a row only when the last state is not a waiting of the same stage and group. The (a)-(d) effects follow from where(): led with resumed now gives part_led_continue, resume is refused on resumed, and timing ends the wait at the resumed row. The F1 row is in TestAgentLedQuestionAndAnswerBrief, and probe 3 kills it.
- F2: fixed. ask.go consumed counts a reply as consumed in two cases: a stage_session of the same stage and group that comes before any dead row, or a row that carries `brief`. A failed launch writes dead (run.go died), and so does a lost runner (run.go takeover). So a dead answer turn never counts. Row R2. Probe 1 killed it.
- F3: fixed. In next.go lead, `de` is the state row just before `resumed`, and it must be a dead_end. Row: withoutOnWaiting with deadFirst. Probe 2 killed it.
- F4: fixed. run.go deadAt adds `"; open questions: <n>"` to the reason (run.go:455). R2 asserts the suffix `open questions: 2`. The new read adds N1.
- F5: fixed. openNums and waitingOpen return the error. runnable, questionsView, saidQuestion and endWaiting all check it, and the questionsOf text names `<rel>/questions/<n>.json`. No row yet (T1).
- F6: fixed. claim takes `before ...Row` and writes those rows in its single write loop, after pre holds (state.go claim). resume passes `unattended` to both claim calls. The stillAt text now names both states.
- F7: fixed. The waiting arm of saidQuestion reads waitingOpen, and "asked: none yet" prints when nothing was asked.
- F8: fixed. writeReply refuses a file over maxRecord (feed.go). park leaves `reply` out of the row when `len(json)+rowSlack > room` (ask.go park, record.go room). afterWaiting tells the answer turn this happened (run.go:246). The rest of the class is N4, and the string needs a part_ row (N3).
- F9: fixed. part_pointer counts from the copy that copyState reads (brief.go:347). It falls back to the live index count when the copy shows no rows. The comment does not mention that fallback (N5).
- F10: fixed. view 46 lines, resume 57, call 57, gate 48 (awk count from `^func` to `^}`). asked's loop now goes through partition and carry.
- F11: fixed. free_launch_test.go state() hashes each file's path and bytes. U15 sets `FACTORY_ATTEMPT=free_plan/0/2` and expects the refusal. expected() now reads `mode` and `unattended` from the rows rather than production unattended(). ask_test.go renders part_ask instead of pinning its first words.
- F12: fixed. The commit names A 2 Questions and the A 4 rows (`questions/`, `waiting`, `stage_start.answer`, `stage_session.duration_s`), and its F1 claim ("waiting exits by run, agent-led by next") is now true.

## Owed rows
- R2: fixed. ask_test.go TestDyingAnswerTurnLosesNoReply with stub answerdie.json. The answer turn dies, the relaunch asks q2 and dies, and the dead end names q2. Then said, retry, q3 and said, and exactly one answer turn holds all three replies. 0.29 s.
- R3: fixed. TestQuestionInTheReturnTurnCrossesProcesses with stub returnask.json and the harness `return` kind. It checks that the waiting row has `returned: true` and that there are 3 launches. A second return would make 4 or more.
- U1: fixed, but it has two cuts (T2). TestWithoutOnAWaitingLaunchedRequest.
- U2: fixed. The status assertion after done expects `reply used:` and `tools of a run:`.
- U15: fixed. free_launch_test.go, the FACTORY_ATTEMPT row.

## Audit
- D-a: fixed. project.go storeAction is the one body, and launchedFree is a single line.
- D-b: fixed. state.go continueDoor is used by askingStage, saidQuestion and questionsView.
- D-c: fixed. grp is gone and num takes its place, including next.go's page.
- D-d: fixed. lastState is used at next.go:53 and agentLed. resume keeps `i` because stillAt needs the index.
- Test cuts: fixed. The `open: 1` wait is cut. The `rec.Dir` row is cut together with `|| rel == "."`. The refusal tables are merged into one (args, stdin, want). TestWithoutOnAWaitingLedRequest is now withoutOnWaiting inside the led world.

## Rulings
- F5: one row owed (T1). Under RULES Continuity, a gate read states its behaviour on unreadable input and a test pins it. runnable's waiting arm is such a gate read, and it was added by NQ.
- F6: droppable. `dropped: reached only through a lost race; the before rows are written in claim's one loop after pre, and a refused pre appending nothing is state_test.go:47's row`.
- F7: droppable. `dropped: the arm reads waitingOpen, the one source questionsView's "answers in" reads (TestAgentLedQuestionAndAnswerBrief, TestQuestionAnsweredOnTheLaunchedRoad); the cross-stage world needs a second asking stage in a new stub`.
- F8 (writeReply bound): one row owed (T1). It costs one line, and a mutant that drops the bound would survive today.
- F8 (room and afterWaiting): droppable. `dropped: needs a host reply near 1 MiB through the stub; the branch is one length comparison`.
- The inline string at run.go:246: a part_ row is owed (N3, fix, not blocking). Every other text the answer turn reads is rendered from data/assignments.yaml through r.render. This string is a second home for role text, which goes against One action. Its words "this folder" also do not name the folder. Widening owns to data/assignments.yaml for the fix round is the Lead's decision.

## Findings (all fix before merge; none blocks)
T1. Owed rows. (a) F5: in TestQuestionAnsweredOnTheLaunchedRoad at `waiting`, take a byte copy of `questions/1.json`, write `{` into it, then run `run`. It must be refused with an error naming `questions/1.json` and `sum` unchanged. Then restore the copy. (b) F8: add one row to the TestAskAndSaidRefusals table (ask_test.go:204): `said --question 1` with `strings.Repeat("x", maxRecord)` and want `in all`. readReply accepts maxRecord bytes, and the `### reply 1` head pushes the file over the bound.

T2. Duplicate and dead rows in U1. (a) ask_test.go:295-297, the "later without" check, is the done-refusal at run_test.go:605 ("resume on done"). Its clause `count(rs, "unattended") != 1` reads `rs` from before the call, so it can never fail. Cut the 3 lines. (b) ask_test.go:285-287, retry on waiting, repeats ask_test.go:157. offeredAt refuses before the road switch (free.go offeredAt), so the refusal does not depend on the road. Cut the 3 lines. My first review asked for it inside U1, and that over-asked.

N1. run.go:450-453, deadAt. If questions/ is unreadable, openNums returns an error and no dead end is written. takeover then appends a `dead` and fails on every `run`. That leaves the request with no way out, and the dead end exists to be the way out. Fix: on that error, add "open questions: <fault words>" to `why` and still write the dead end.

N2. stub_test.go:73-144, harness, is 72 lines. The NQ diff took it from 57 to 63, and my first review missed that. This round took it to 72. Fix: move the launch-mode classification (:85-90) and the `read` step (:99-108) into helpers.

N3. run.go:246. Move the inline "too long to keep" sentence into a part_ row in data/assignments.yaml, and have the sentence name the record folder.

N4. ask.go:161 (class of F8, record-file magnitude). The question text is up to maxRecord bytes (questionFile). json.Marshal escapes `<`, `>`, `&` and control characters into 6-byte sequences, and `--blocks` has no bound. So `questions/<n>.json` can go over maxRecord. questionsOf then fails, and with it status, wait, said, asked and run. Fix: ask refuses when `len(doc)+1 > maxRecord` ("write the question in fewer words"). This is a neighbour in the same read as F8 that this round left unfixed.

N5. record.go:46-47. The comment says the count "is read from this copy". brief.go:347 falls back to the live index when the copy shows no rows, for example when the copy is over the bound. Fix: name the fallback in the comment.

## Spot-checks
- Builder counts: "code +276 -151, tests +149 -40" did not reproduce. `git diff --numstat` gives code +290 -151 and tests (including testdata) +154 -40. The builder's count has no named carrier. It is a report number only, not a code finding.
- `similar:` and `friction:`: the dispatch does not carry the builder's report, so I did not check them.
- Cyrillic in the diff and commit: 0 (control "абв" gives 3). Control bytes: 0. CR: 0.

## Trail
Read: the diff of every file in 8272045e..94db3d76, plus ask.go 30-112 and 150-420, next.go 74-120 and 232-243, run.go 215-300 and 430-460 and 598-615, state.go 255-300 and 455-470, free.go 316-330, state_test.go 44-50, run_test.go 581-645 (resume rows), RULES.md whole, and the first verdict whole.
- DoD, in the clone, run once before the probes and once after: `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/collect/ ./tools/rows/ ./cmd/factory/`
```
ok  	factory/tools/free	26.715s
ok  	factory/tools/collect	0.120s
ok  	factory/tools/rows	0.461s
ok  	factory/cmd/factory	0.532s
```
- probe 1 (F2): ask.go consumed, `if kindOf(t) == "dead" {` -> `"dead_x"`. Test TestDyingAnswerTurnLosesNoReply. Control PASS. Mutant failed with `ask_test.go:254: answer turns holding all three replies: 0`. `outcome: killed`.
- probe 2 (F3): next.go lead, `lastKind(rs[:last], stateKinds...)` -> `lastKind(rs[:last], "dead_end")`. Test TestAgentLedQuestionAndAnswerBrief. Control PASS. Mutant failed with `ask_test.go:173: next after without: free: only a checker is gone without`. `outcome: killed`.
- probe 3 (F1): ask.go endWaiting, `!= "waiting" {` -> `!= "waiting_x" {`. Test TestAgentLedQuestionAndAnswerBrief. Control PASS. Mutant failed with `ask_test.go:144: solo: status while free_execute works: state: waiting ... answers in`. `outcome: killed`.
- Function length and nesting: awk from `^func` to `^}` over tools/free/*.go and cmd/factory/project.go. Over 60: harness 72 plus three old test functions this diff does not touch. Lines at 5 or more tabs ending in `{`: none. harness at 0ab29534/8272045e/94db3d76: 57/63/72.

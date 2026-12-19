# Re-review 2, t-10371LOQ: part B after the re-spec on brief 5 section 12 (1ea26be -> 335eaa5)

verdict: blocker -- failure_class: spec (2 blocking findings, M1 and M2; each is a text fix in B N4b / N4a)
ruling 1: carried -- `ask` is C's (NQ); B builds nothing that contradicts it
ruling 2: carried, with a defect -- N4b `wait`/`status` are read-only and (c), (d) are built; (c) misfires on C's road switch (M1)
ruling 3: carried -- `said --question` is C's; B's `writeSaid` writes by temp file and rename with no lock (N4a)
ruling 4: carried -- the runner's reply read is C's; the runner's entry on a `waiting` claim is a seam gap (M4, does not block)
ruling 5: carried, with defects -- `state.go::claim` (N4a), `start` claims first, the claim row is the first beat, `run` is in N4b (Q11); all three walked cases hold on the launched road (Spot-checks); M1, M3
ruling 6: carried -- lock `free-<task>-rows` is taken only by `appendRow`/`claim`, around read/check/append; `writeSaid` by rename; tests within 1 s
ruling 7: carried -- `deadEnd` covers 4 sites plus the agent-led T1 site; mode read from the `start` row; `%(step)s` = `label`; M8 does not block
ruling 8: carried -- `unattended` is C's; B's agent-led `choice` row leaves the state at `dead_end` (M5, does not block)
ruling 9: carried, with fixes -- NL `subagents`, N4c brief file + `part_next_led`, `part_no_stages`; M6, M7 do not block
ruling 10: carried -- B claims no file boundary (grep, Trail)
ruling 11: carried -- B adds no question store
ruling 12: not fully carried -- `Dir`, `%(task_id)s`, N5-N8, N10 and the kept sha pin are carried; part B N4 (stub steps go through the test binary's own `factory` entry) is not carried (M2)
Q11: carried -- N4b builds `run` with the stale precondition; NQ widens it
Q12: carried -- `unknown` is read as `no` (N4c, with a test)
QC10: carried -- B's only mode carrier is the `start` row; Grep `FACTORY_FREE_MODE` over B at 335eaa5 -> 0; control `FACTORY_MODE` over C -> 11 lines
N1: fixed -- `deadEnd` at T1 form, retries, launch error, lost session and agent-led T1; a test per site and per mode class
N2: fixed -- `appendRow`'s lock is not the request lock, `claim` does not call `appendRow` under it, and `said` takes no lock
N3: fixed -- the claim row is the first beat; no runner spawned by `said`; the quick answer goes through `waiting`
N4: not fixed -- see M2
N5: fixed -- both source greps are cut; the `parallel_max` row is now a behaviour row
N6: fixed -- `knowledge show` is dropped
N7: fixed -- `Add` wraps `add`; `cli.go` is not owned
N8: fixed -- refused with its door; this never fires in a real store, because `paths_test.go:34` gives Work = Project/.light-factory
N9: fixed -- `label` column, rendered and tested per stage
N10: fixed -- 8 lines (reproduced in the earlier review's trail)
one road: blocker -- M1: two readers decide which road a request is on (B's "no `running` row ever" and C's `road` row)
factory node: fit -- every touched card carries `project differs:` and `free agent:` (NL and N4c are rewritten for `subagents`)
VARIETY: fit_with_fixes -- `subagents` defaults to `unknown` in data and the run says so, but `part_no_stages` claims something it has not established (M6)
tests: fit_with_fixes -- a row per site and walked case; C's boundary rows cannot be reached through B's stub step (M2); a `writeSaid` row is ambiguous (M3 note)
DUPLICATION AND CONSISTENCY: M1; none else found (grepped B at the head for `RunnerLive|runner gone|s.Locked("free-<task>")|nothing yet|road`: only r2 history lines and the NB literal)
CODE QUALITY: n/a -- plan gate
class completeness: walked every writer and reader of the state rows (`start`, `run`, `resume`, runner, `deadEnd`, `next`, `wait`, `status`) against every row kind of C's A 4 list (`start`, `running`, `stage_start`, `waiting`, `carried`, `unattended`, `road`, `knowledge_dropped`); every `deadEnd` site; every stub step against C's NQ rows
probe: none -- plan gate

## Findings

**M1 (blocking) N4b `wait` (c), `run`, `resume` ignore C's `road` row.** B decides that a request is "led by `next`" from "no `running` row ever" (N4b `run`, `resume`). C N4a writes a `road` row at `start` and, before each launch, switches the request to agent-led on a changed or narrower grant. It then expects that "the runner exits, `wait` prints the `next` door" and that the road is "never moved to launched mid-way". Trace at 335eaa5: the grant is narrowed to [read, write] while the row needs `exec`. The runner writes `road` "tool exec not granted" and exits. The last state row is still the claim `running`, and its beats stop. After 3 x `HEARTBEAT_S`, B's `wait` (c) prints `part_runner_stopped` ("continue: factory free run"), not the `next` door. Then `run` (precondition: `running` and `Stale`) claims, and the new `running` row records the current grant, so C's sha check passes. The new runner reaches the same row and writes `road` again, and the cycle repeats without end. The request never reaches `next`. A widened grant instead silently goes back to launched mid-way, against C. Fix (B N4b, one clause): the road is read from the last `road` row, the one carrier. A request whose last `road` row says agent-led is "led by `next`" for `wait` (c), for `run`'s refusal and for `resume`. "No `running` row ever" is deleted. Name `road` in B's Readers. Designer C reads it as is.

**M2 (blocking) N4a stub step `run <argv>` bypasses the launch refusal (ruling 12, re-review N4).** The step runs "`factory free <verb>` through this test binary's own `free.Run`". The launch-field refusal and C's one launched door are in package main: `approvedStore` (`cmd/factory/project.go:52-54`, `local.LaunchField()`) and NQ's `launchedFree`/`openStore`. A `free` test binary cannot import package main. Failure: C NQ's row "stub stage runs `said --question 1`, `run`, `resume`, `start` -> each refused" goes through `free.Run`, where nothing refuses, so `said` writes the answer file and the row is red. Its owner NQ cannot change `stub_test.go`, which is N4a-only in C section 4's shared list. That is the N4 class again. A builder who adds a refusal inside `free.Run` makes a second guard (one road). Fix (pick one): the `run` step execs a `factory` binary built once in `TestMain` (`go build` of `./cmd/factory` into a temp folder), with the stage environment; or C section 4 hands `stub_test.go` N4a -> NQ, and the boundary rows move to `cmd/factory/project_test.go` (NQ owns it). The choice is the Lead's.

**M3 (fix before merge, does not block) N4a the claim is checked only "at start and before each launch".** Beat, `stage_session` and gate rows go through plain `appendRow`, untagged. `Stale` reads "the beat rows after" the last `running` row, whoever wrote them. Case: the laptop sleeps mid-stage. On wake, a polling `wait` sees the stale beat before the old runner's next beat and prints (c), and the session runs `run`, so a second claim relaunches the stage. The old runner's in-flight `Call` returns. Up to its next check it writes gate rows and its stage writes the same record files, and its beats keep the new claim "fresh" after the new runner dies. Fix: runner rows carry `claim`; `appendRow(…, claim)` refuses under its lock when the last `running` row is not that claim; `Stale` counts only beats with the last claim. Test: old runner appends after a takeover -> refused, no row. Note: the row "two `writeSaid` for pages 1 and 2 -> both blocks" must be sequential; concurrent read-modify-rename loses one block, and that is acceptable only because one writer is ever live.

**M4 (does not block) N4a/N4b the runner's entry on a `waiting` claim.** B defines "a stage in flight" as "a launch row after the last gate row", and that also matches the asking stage after `waiting`. Read literally, a runner spawned after `waiting` counts the stage dead and relaunches it fresh, which loses the answer turn. NQ's test ("`run` -> planner resumed with the reply") forces the right branch, but B's text should key the takeover on "the state row before my claim is a stale `running`" and leave the `waiting` and `dead_end` entries to their owners (NQ, `resume`).

**M5 (does not block) N4b agent-led `resume`.** `retry`/`without` append a `choice` row and no state row, so the last state stays `dead_end`. While the subagent re-runs the stage, `status`/`wait` print the dead-end question again, and a second `resume` is accepted. Fix: on the agent-led road the choice row ends the `dead_end` for `wait`, `status` and `resume` (for example a state row `led`), with a test.

**M6 (does not block) R1 `part_no_stages` on `unknown`.** It says "This host can neither start the stages nor give each one to a subagent". For `codex: unknown` that is not established. RULES Universality requires saying "what it could not establish", and CLAUDE.md requires a claim to rest on a measurement. Fix: a text for `unknown` ("the factory has not confirmed that this host can …"), or a `%(why)s` slot.

**M7 (does not block) NL `claude-code: yes` premise.** It cites "the N7e arm 2 runs r64-r66". `forge/specs/20261216-free-stages-n7e.md` (26 lines) ends at "its result below" with no result, and `measure/runs` holds no r64-r66 (Trail). NL is wave 1 and N7e comes before N4c. Fix: NL ships `yes` citing arm 2's notes once they land, or the row moves to N4c (which waits on N7e). Until then it is `estimate, not verified`.

**M8 (does not block) R1/N4b the dead end after `retry`.** The one retry launch dies, and `deadEnd` repeats `part_why_died` ("ended twice") word for word. RULES Text shown to a person says "a question asked again changes its text". Fix: a `part_why_retry` row ("it failed again after your retry"), and a test.

**M9 (does not block) N4c `<record>/briefs/<n>-<stage id>.md`** is a new record file. Neither B's Readers nor C's A 4 table names it (A 4 lists every record file with its writer and readers). Add the row (writer `next.go`, reader the subagent).

## Seam and class notes

- M1 and M2 sit on C's cards (`road` row, NQ boundary rows). Under section 9 seam 8, designer C reads B's fix, and B writes nothing in C.
- C N4b delta "print once after T1 'knowledge handed'" with a read-only `wait` has no "once" carrier except `--seen`. That is for the part C critic, not B.

## Spot-checks

- Walked case 1 (a reply between the reply read and `waiting`): the runner reads none. `said` reads `running` and prints "the stage gets it when it ends". The runner appends `waiting` and exits 0. The next `wait` gets (b) "answers in", `run` claims on `waiting` (NQ precondition), and the answer is delivered. Nothing is lost. The only lock is the rows lock, which `said` never takes.
- Walked case 2 (two `run` at once): both reach `claim` under `free-<task>-rows`. One appends `running`, and the other sees `running` with a fresh claim row (the first beat) and prints "already running". B N4a and N4b test this.
- Walked case 3 (a quick answer): `run` reads `waiting` and never a beat, so no refusal. On the agent-led road `next` reads `waiting` the same way (C NQ). It holds, with M4's entry clause.
- `paths_test.go:34`: Work = `<dir>/.light-factory`, so N8's refusal only reaches fixtures. `stub_test.go` is not in C section 4's shared list.
- `subagents` -i over `factory` -> 0 (control `resume_argv|launch:` over `factory/data` -> 1 file). `road` over B at the head -> 0 card lines (control over C -> many).

## Trail

Read whole: `git diff 1ea26be 335eaa5 -- forge/specs/20261216-free-stages-plan-nodes.md` (323 lines, scratchpad copy); the re-review; brief 5 sections 9-12; C at the head, sections r3, 0-3. Read in part: RULES Refusals and doors, Text shown to a person, Universality (Grep); `cmd/factory/project.go:44-149` (Grep); `paths/paths.go`, `paths_test.go`; `local/store.go` (Grep); `n7e.md` whole; C section 4.
Commands: `git diff --stat 1ea26be 335eaa5`; `grep -rni subagents factory | wc -l` -> 0; `ls measure/runs/phase4/free-path/road/` -> no r64-r66; `grep -rln 'r64|r65|r66' measure/runs` -> none; `git log --all --oneline | grep 'arm 2'` -> only 38c2f80 (arm 2 added to the mock, not run); `grep -n 'func approvedStore|LaunchField' factory/cmd/factory/*.go` -> project.go:52, 54 (package main).

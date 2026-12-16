#  Re-review 2 t-10372LOQ: free stages part C after the re-spec on brief 5 section 12 (plan gate, 1ea26be..335eaa5)

verdict: fit_with_fixes -- 0 blocking, 4 fix before merge (F1-F4), 3 minor (F5-F7)
ruling 1: fit -- `ask` as drafted, one question file; the print is now one line on both roads ("... then end"), which ruling 9 asks for (the subagent's `ask` prints what a launched one prints)
ruling 2: fit_with_fixes -- `wait`/`status` read-only, (a) by `--seen` (QC10, taken), (b) in NQ, (c)/(d) left to B N4b; F5, F6
ruling 3: fit -- `said` by temp file and rename, no lock, no row, starts nothing, prints the next step per state; refused under the launch fields
ruling 4: fit -- the runner reads replies once at a stage's end; `waiting` as its last row, exit 0; no loop, timer or second process
ruling 5: fit_with_fixes -- `run` through B's `claim`, `waiting` precondition and refusal added, three walked tests written; the three cases hold (trace below); F2 (the spawned runner's entry after a `waiting` claim is not written)
ruling 6: fit -- the rows lock is `appendRow`'s and `claim`'s only; `said` under 1 s tested
ruling 7: fit -- `ErrHostLaunch` second failure and the killed-with-a-question site go through `deadEnd`; F7 (a duplicate row)
ruling 8: fit -- one `unattended` row read by the runner, `next` and `ask`; open = no reply and no `carried` row
ruling 9: fit_with_fixes -- subagent per brief, `part_ask_led` rewritten, "else a pass" removed, `part_no_stages` left to B, START.md (NE) and FACTORY.md (N0) say when she sees the question; F4 (the agent-led answer brief names an input with no producer)
ruling 10: fit_with_fixes -- NP edges, section 0, N4a and N0 say the command level only and no file boundary; F3 (NQ edges claims "no other factory command"), F1 (the "grant's sha256" the check compares is the profile sha by NP's own field list)
ruling 11: fit -- question file {id, stage, blocks, text, at}, a field test; NM names the story's move onto the same files and verbs
ruling 12: fit -- N4 `%(task_id)s`, N5 `main.go` and `openStore`, N6 row, N7 one carrier and the frame form; hello launch per-call `Dir` (NP); the empty-store sha256 pin kept (NB)
N1: fixed -- replaced by ruling 10: no file boundary claimed in NP edges, section 0 direction of error, N0, Readers; residual F3
N2: fixed -- the `said` spawn, its `running` claim and the store lock around `said` are gone (N4b delta, NQ, section 9)
N3: fixed -- `next` reads the `unattended` row; NQ test "agent-led live, q1 open, `resume --choice without` -> `next` prints the gate's next brief"
N4: fixed -- `%(task_id)s` in `part_ask` and `part_ask_led`; a stub stage runs the rendered `part_ask` command
N5: fixed -- NQ owns `cmd/factory/main.go`; section 4 `main.go` N4a -> NQ -> NE; `approvedStore(pkg)` = `openStore(pkg, false)`, one opener
N6: fixed -- NQ row: launched and agent-led live briefs end with `part_ask`
N7: fixed -- `FACTORY_MODE` for both roads through `record/mode.go::ModeWord` (N4a; NM reads it); `FACTORY_ATTEMPT` = `<stage>/<group>/<n>` (frame part3b: "`FACTORY_ATTEMPT` `<stage>/<group>/2`"); `ask` bound by `FACTORY_STAGE`; QC9 says "the frame spec's story launches ... no setter in code yet"
contradictions (diff vs A, B at 335eaa5, RULES): fit_with_fixes -- F2 (B `Run`/takeover vs the `waiting` entry), F4 (B N4c has no stage-reply carrier); part A's "else a pass" (A, No confirmed launch) is the text section 1 now overrides; no RULES conflict found
one road: fit -- one mode carrier, one opener, one launcher, one question store with the story (NM); `wait` (b) door per road: F5
factory node: fit -- NQ, NP, NM carry `project differs:` and `free agent:`; NQ's `free agent:` now says the person sees it when the stage returns
variety: fit -- unknown `--mode`/`FACTORY_MODE` word refused naming the three words; `subagents` not `yes` -> no stages, said (Q12, the Architect's)
tests: fit_with_fixes -- the three walked cases, N6, ruling 10 (b) and the field set have rows; F7 duplicate; F4 changes one row's expected value
duplication and consistency: fit_with_fixes -- F7; none other found: Grep of `RunnerLive|shown. row|FACTORY_FREE_MODE|runner gone` over part C at 335eaa5 -> 4 history or search lines (control 13, Spot-checks)
code quality: n/a -- plan gate, no code
class completeness: the "claims more than the body" class walked on every edges, direction-of-error, QC9, N0 and Readers line of part C (F3 the one left); the "input with no producer" class walked on `part_answer`'s slots on both roads (F4) and on `running` row fields (F1); the state-row class walked on `waiting`, `carried`, `unattended` against B's `Stale` and `claim` (F2)
probe: none -- plan gate, no code

## Findings

F1 (fix before merge; N4a Road, section 0 xref, Readers `launch-grant.json`; NP `grant.go`). N4a: "`claim` writes the grant's sha256 and tools into every `running` row", and before each launch "missing, `none`, or a sha256 other than the last `running` row's -> no launch". NP's `grant.go` writes `launch-grant.json` {..., profile, sha256, ...}, and `Grant` refuses "another profile or sha". So that `sha256` field is the profile's sha. A builder reading "the grant's sha256" as that field gets a check that never fires on a changed grant. Input: `launch-grant.json` rewritten with tools [read, write] -> [read, write, exec, web], same profile. The field is equal, so the launch goes on with no `road` row. Ruling 10 (a) asks that "a launch whose grant file differs stops". Section 0 says "sha256 and tools", while the card compares the sha only. N4a's test "grant rewritten after `start` (narrowed or widened) -> no further launch" would go red, so the fault is in the text, not the tests. Fix: "the sha256 of the grant file's bytes" in N4a (claim fields and the check), section 0, A 2 (1) and Readers.

F2 (fix before merge; NQ `run`/runner vs B N4a `run.go::Run`, B N4b Takeover and `Stale`). B's runner "goes on from `stages.jsonl`: the stage after the last gate row (... a stage in flight under a dead runner: N4b)". After `waiting`, the asking stage has a `stage_start` row after the last gate row. As B's text reads, it is in flight, and N4b's takeover "counts it dead, its session lost" and relaunches it fresh with its brief. The reply then reaches no answer turn. NQ's build text never names the runner's entry after a claim taken over `waiting`. Only its test row ("`run` -> planner resumed with the reply byte-identical") pins it. The same gap holds for `Stale`: B counts as state rows `running`, `done`, `dead_end`, `stopped`. If `waiting` is not one, a `waiting` request goes stale after 3 x `HEARTBEAT_S`, `wait` prints door (c), and `run` claims it as a takeover. NQ's N4b delta test guards that outcome, but no build line says it. Fix (NQ `run.go`, `state.go`): "`waiting`, `carried`, `unattended` are state rows for `Stale` and `claim`; a runner whose claim follows a `waiting` row runs that stage's answer turn (resume of its last session), never the takeover".

F3 (fix before merge; NQ edges; ruling 10). NQ edges say a launched stage "reaches `ask` for its own stage and no other factory command". That holds only while the launch fields are set. NP edges (the same diff) say a stage can start the host's CLI "without the launch fields", and QC9 says "an agent with Bash can unset variables". With `env -u FACTORY_KIND ...`, `free said` runs. So NQ's sentence claims more than ruling 10's "refused under the launch fields". Fix: "under the launch fields it reaches only `ask` for its own stage; holding `exec` it can drop them (NP edges)".

F4 (fix before merge; NQ `next` agent-led, test row ruling 9; Continuity). The answer brief is "the stage's brief, its own reply, `part_answer` per question". On the agent-led road the subagent returns its reply to the leader, not to code. B N4c's `next` gates record files, and its `said --checker n --page p` carries checker page replies only. Nothing produces "its own reply" for `next`. Input: agent-led planner asks q1, returns, `next` -> `waiting`, `said`, `next` -> the slot has no source. A builder must invent one. Fix, the Lead picks: (i) the answer brief = the stage's brief + `part_answer`, and the stage's record files stand for its reply (say so, test adjusted); or (ii) the leader passes the reply to `next` on stdin through one writer, named.

F5 (minor; NQ `wait` (b)). (b) prints "continue: factory free run --task <id>" on every road. On an agent-led request `run` refuses, naming `next` (B N4b). `said` already gives its door per road ("agent-led: `factory free next`"). Fix: (b) prints the `next` door on an agent-led request.

F6 (minor; N4b delta "`wait`, `status` print once after T1 'knowledge handed'"). Ruling 2 makes `wait` read-only, so "once" has no carrier. It is the same class QC10 solved for questions. Fix: "every print after T1 carries the line".

F7 (minor; tests, N4a delta). "missing stub binary -> relaunch, then `deadEnd`: a question with `part_why_launch` (live) / stopped with debts, no question (comparison)" duplicates B N4b tests "N1, launch site" and "N1, mode class" (the launch site in `comparison`). Fix: cut the N4a delta row, keep B's.

## Seam and class notes

- Ruling 1's print changed from "go on" to "... then end". It is consistent with `part_ask` and ruling 9, so it is not a finding. The Lead may note it beside "as drafted".
- For designer B (B text): B N4b's state-row list and `Run`'s "stage in flight" need the `waiting` case of F2 on B's side too, or a line naming NQ as the owner of that entry.

## Spot-checks (walked cases of ruling 5, cards at 335eaa5)

- A reply between the runner's read and its `waiting` row (launched). NQ runner: it reads q1 with no reply, then `said` renames `1.answer.md` (no lock, ruling 6), then the runner appends `waiting` and exits 0. `wait`: last state `waiting`, all replied -> (b). `run`: B `claim` under `free-<task>-rows`, NQ precondition holds -> `running` with the grant fields, `spawn`. Delivered, subject to F2's entry. Agent-led: `next` appends `waiting`, then `said`, then `next`: all replied -> answer brief (F4's slot). Holds.
- Two `run` at once. Both enter `claim` in turn under one lock. The first appends `running`. The second reads last state `running`, not `Stale` (the claim row is the first beat, B N4a) -> "already running", no row. Holds. NQ test row present.
- A quick answer. `said` and `run` within 1 s of the runner's exit: the precondition reads the `waiting` row and never a beat. Holds. NQ test row present.
- Premise R-g re-run: `grep -rIil FACTORY_MODE factory measure forge/tools forge/tests` -> 0; control `FACTORY_SAFE_COPY`, same command -> 6 files.
- Frame form: part3b "a second launch of the same stage and group ... `FACTORY_ATTEMPT` `<stage>/<group>/2`" (Grep).
- Part A: "the agent runs each as a fresh sub-agent where it can, else a pass" (A, No confirmed launch) -- the text section 1 replaces.
- `project.go`: `project(fn, records)` opens through `approvedStore`, then `prepare` (Read 120-147). `openStore` keeps that path for every caller.
- Leftovers in part C at 335eaa5: Grep -i `RunnerLive|shown. row|FACTORY_FREE_MODE|runner gone` -> 4 lines, all history or search records (r3 Revision `shown` deleted, r2 C-4 line, R-f, R-g); control `FACTORY_MODE\b|record/mode.go`, same tool -> 13 lines.

## Trail

Read whole: `git diff 1ea26be 335eaa5 -- forge/specs/20261216-free-stages-plan-amend.md` (300 lines), the re-review t-10372LOQ, brief 5 sections 9-12. Part B at 335eaa5 (`git show`): Revision r2 lines, N4a, NS, N4b, N4c whole, Grep of `claim|Stale|subagents|deadEnd|unattended|waiting|%(task_id)s` with hits read. Part A: Grep "else a pass". Frame specs: Grep `FACTORY_ATTEMPT`, part3b. `factory/cmd/factory/project.go` 120-147; Grep `func project|approvedStore|adapter`. Commands: `git diff --stat 1ea26be 335eaa5`; the R-g re-run above. No code run, no probe; no file written but this one.

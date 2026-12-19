#  Re-review t-10372LOQ: free stages part C after the fix round (plan gate, a9603e7..1ea26be)

verdict: blocker -- failure_class: capability (2 blocking, 4 fix before merge, 2 minor)
fixed: C-1 -- NP `grant.go` (existing `adapter` guard), NP `deny_argv`, N4a launch fields and late-grant print, NP edges limit, tests NP and NQ; QC9 closes the command route as fully as the verdict's form and wider (every other command stays refused); the file route stays open: N1
fixed: C-2 -- N4a road snapshot and per-launch narrowing, NP `Launch.Granted`, tests in N4a and NP; holds against package and config changes from outside the request, not against a stage (N1)
not fixed: C-3 -- the lock closes the race of the verdict, but the `running` claim `said` writes makes the spawned runner refuse itself, or lets `wait` mark it gone (N2)
fixed: C-4 -- N4a Mode, NE `FACTORY_FREE_MODE` with a `test_score.py` row, section 1 B Q10 overridden (B Q10 at 1ea26be agrees), NQ reads only
not fixed: C-5 -- `next` handles a non-live mode; the verdict's second case (`resume --choice without` on the agent-led road) is not covered by `next` (N3)
fixed: C-6 -- N7e second arm, "no hook", seam 6 bound
fixed: C-7 -- N4c takeover from `stages.jsonl`, N4a shared T1 step, N4c tests
fixed: C-8 -- NP `Launch.Granted` argv rules, `read` says, hello folder, NP tests
fixed: C-9 -- NQ `said` (open, replies, `dead_end`), `run.go` `%(reply)s`, "the stage's own reply", NQ test C-9
fixed: C-10 -- NP `grant.go`, N4a, section 1, NP edges (no "once" left: Grep)
fixed: C-11 -- NP Comments, AR-5, `storage.go` in NP owns and in section 4 (NP -> NA; B NA owns it)
fixed: C-12 -- section 7, node NM with the three gaps and `tokens`/`turns` (B-17)
fixed: C-13 -- NK `Index`/`Rows` through `s.RedactText`, N4a non-list leftover, tests
fixed: C-14 -- NB appends none, NQ `brief.go` the one appender, section 4 stub line
fixed: C-15 -- K10 11 `any`, K8 control 2 (rerun below)
B halves (B-3, B-4, B-6, B-8, B-9, B-17): applied in NB, R1, NP, section 1, NL as brief 5 section 9 lists them
contradictions (fix diff vs A, B at 1ea26be, RULES): blocker -- N1, N2; N4 (slot), N5 (owns) fix before merge
one road: fit_with_fixes -- launch fields reused (QC9); N7 (`FACTORY_FREE_MODE` named for one road, `FACTORY_ATTEMPT` in a second form)
factory node: fit -- NM carries `project differs:` and `free agent:`; NQ, NK, NP keep theirs
variety: fit -- an unknown `--mode` or `FACTORY_FREE_MODE` word is refused naming the three words
tests: fit_with_fixes -- N6 (a live `part_ask` row dropped with no row left)
class completeness: launch rights walked on every route into `launch-grant.json`, the road snapshot and `questions/*` (command, deny row, file write by a launched stage); one runner walked on `start`, `said`, `resume` and `wait`; `%(task)s` walked on every R1 row of part C; owns walked for every file NQ needs
probe: none -- plan gate, no code

## Findings

N1 (blocks; NP edges, N4a Road, NQ `run.go`; F1's property). B-11 puts every stage's cwd at the project root and the record under it (`.light-factory/free/<id>/`, B NB `record.go::Open`); every free row grants `[read, write, exec, web]` (B R1 `launches.yaml`), and the stages write `plan.json` etc. there by design. So a launched stage can, with its `write` tool alone and no factory command: (a) write `questions/1.answer.md` itself. At the stage's end the runner sees q1 replied and runs the answer turn "Her words: ..." with text the person never wrote, so the stage still answers its own blocking question. (b) Rewrite the `road` row's snapshot in `stages.jsonl` and `launch-grant.json` together, so the next launch gets a widened grant in the same request. The NP edges say a stage can widen only "for a LATER request" and "foreign instructions -- pass". That claims more than the body checks. `record/storage.go`'s own rule ("Never use a record row ... to confer a right") is broken by (b). Fix, the Lead picks: (i) keep the answer files, the grant and the snapshot outside the stage's writable tree (Edit/Write reach the cwd tree; the Bash route stays the named limit; `estimate, not verified` for the harness's write scope); or (ii) name it: "a launched stage can write any record file, answers and the snapshot included" beside the Bash limit, change "foreign instructions -- pass" to "pass for commands; record forgery left to the security nodes", and list it with the scenarios left to them (a node with an id).

N2 (blocks; NQ `said`, N4b delta vs B N4b `RunnerLive`). `said` writes a `running` row, then spawns `free run`. B's `free run` refuses while `RunnerLive` holds, which means the last state row is `running` and the latest `beat` is younger than 3 x `HEARTBEAT_S`. Case 1: she answers within 90 s of the stage's end. The old runner's last beat is fresh, so the spawned runner sees the claim `said` wrote, refuses itself and exits. The request sits in `running` with no runner, `wait` later appends `dead_end` "runner gone", and the answer turn never runs. That is F3's lost answer again. Case 2: the request waited longer than 90 s. The claim carries no beat, so a `wait` the entry agent runs right after `said`, before the new runner's first beat, sees `RunnerLive` false and appends "runner gone". The claim also never blocks a second runner, because it is never "live". Fix: `said` writes `running` plus a `beat` under the lock and passes the claim to the runner (`free run --task <id> --claim <at>`), which takes over its own claim and refuses any other live one. Tests: `said` within 3 x `HEARTBEAT_S` of the runner's exit -> answer turn runs; `wait` at once after `said` on a request that waited past 3 x `HEARTBEAT_S` -> no "runner gone". Analog in B (`free/state.go`, B N4b, for designer B): `start`'s runner has the same gap before its first beat if that beat is not written with the `running` row.

N3 (fix before merge; NQ `next`, `state.go`). `run.go` carries "mode not `live` or after `without`". `next` carries only "Mode not `live`", and "open question, mode `live` -> prints `waiting`". "Open" now means "no reply yet" (C-9). After `resume --choice without` on an agent-led live request, the question has no reply, so `next` prints `waiting` again, while `state.go` says "chain goes on". Fix: `next` reads "mode not `live` or after `without`" as `run.go` does, and the hold counts a question open only with no reply and no `carried` row. Test: agent-led live, q1 open, `resume --choice without` -> `next` prints the gate's next brief.

N4 (fix before merge; R1 `part_ask`, `part_ask_led`; a contradiction the rewritten R1 line now holds). R1 maps `.task` -> `%(task)s`, the record path (`%(task)s/knowledge.md`, QC8; B `run.go`: `%(task)s` = `rec.Rel`). The same line keeps `factory free ask --task %(task)s` and `said --task %(task)s`. Rendered, that is `--task .light-factory/free/<id>`, so `ask` refuses "unknown task" and no launched question reaches the person. B's `part_dead_end` uses `--task %(id)s` for the same command. Fix: `%(id)s` in both rows, plus an R1 or NQ row that runs the rendered `part_ask` command against the stub.

N5 (fix before merge; NQ owns, section 4). NQ's `launchedFree` is "used by the `free` row", and that row sits in `cmd/factory/main.go` (B N4a: `project(free.Run, true)`). NQ does not own `main.go`, and section 4 keeps `main.go` N4a -> NE. Fix: add `main.go` to NQ owns, and make the line read N4a -> NQ -> NE. Also say that `launchedFree` opens the store through `approvedStore` with a parameter, not a copy of it "less its launch refusal" (one opener).

N6 (minor; R1, NB, NQ tests). The fix removes R1's "a live brief ends with `part_ask`" and NB's comparison row. NQ keeps only "no `part_ask`" under comparison, so no row checks that a live brief, launched or agent-led, ends with `part_ask`. Fix: one NQ row.

N7 (minor; one road; N4a, NE, QC9). (a) The arm's mode carrier is named `FACTORY_FREE_MODE`, so a story run on an arm needs a second carrier. Name it for both roads, or say the story's `record start --mode` reads the same carrier later (NM or the story plan). (b) `FACTORY_ATTEMPT` = `<task>/<stage>/<n>`, while the frame spec counts `<stage>/<group>/<n>` (`forge/specs/20261125-forge2-light-factory-spec*.md`). That is a second form of one field. Bind `ask` through `FACTORY_STAGE` and the open row, or name the form. QC9's "the story's launches already set the same fields" has no setter in code (Grep below). Say "the frame spec's story launches".

Seam note for designer B (B text, not C's): B NE tests still say the rows name `factory knowledge show (part C)`. Part C r2 ships no `show` (QC8).

## Spot-checks

- K12 by Read: `local/caller.go::LaunchField` lists the five fields; `project.go::adapter` refuses under `InLaunch`; `approvedStore` refuses on any field; B N4a row `free` = `project(free.Run, true)`, so `said` and `start` are refused in a launch: confirmed.
- Setters of `FACTORY_KIND|FACTORY_ATTEMPT` outside tests and specs: 0 in `factory`, `measure/tools`, `measure/free-path` (positive control: the readers `caller.go`, `journal.go`, `context_test.go` show up in the same Grep).
- `stages.py::Runner.env` drops 4 names (AWS x2, CLAUDE_CODE_MESSAGING x2), so `FACTORY_SAFE_COPY`/`FACTORY_TRUST_SHA256` reach a launched `ask`.
- B R1 `launches.yaml`: all four rows `[read, write, exec, web]`. B N4b `RunnerLive` and B `run.go` "a `running` row {start}; a `beat` row every `HEARTBEAT_S`": read (1ea26be).
- K10: 16 `person`, 11 `any` of 27 `source_must_be`. K8: `forge/FACTORY.md` 2, `factory` 0.
- B NB owns `free/record.go` (`Open`), B NA owns `record/storage.go`, B NE owns `main.go` and `project.go`: read.
- C at 1ea26be: Grep `knowledge show|show <id>|once per profile|FACTORY_FREE_STAGE` -> only QC9's history line.

## Trail

Read whole: the verdict, `git diff a9603e7 1ea26be -- forge/specs/20261216-free-stages-plan-amend.md` (336 lines), brief 5 sections 9-10 (diff). Grep and parts at 1ea26be: part B (`git show 1ea26be:...plan-nodes.md`: Revision, R1, NL, NB, N4a, N4b, N4c, NE, NA owns, Q10, Readers), part A (mode and launch terms: 0 conflicting lines), `factory/tools/local/caller.go` 1-52, `cmd/factory/project.go` 30-158, `main.go` 25-80, `exit_cli.go`, `journal.go` 50-65, `stages.py` 428-440 and `knowledge.md` writers, `arm.py` mode lines, `record/storage.go` mode lines, `knowledge-keys.yaml` counts. Not run: no code, no probe. No file written but this one.

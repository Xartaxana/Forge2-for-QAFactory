# Spec: the free runner's ways out (L-498LOQ, L-492LOQ)

Designer draft r1, t-10436LOQ, 18.12.2026, for Lead acceptance. Brief: `forge/specs/20261218-runner-ways-out-brief.md` (owner's word W-635LOQ). Base: 9133a519. Code read in this worktree: `factory/tools/free` run.go, state.go, free.go, ask.go, next.go, entry.go, gates.go and their tests.

Manifest lines: `designer: forge/specs/20261218-runner-ways-out-spec.md` (once accepted). `manifest-skip: carry -- a defect node of the free path; no old-forge card carries it`.

## 0. Brief contradictions found (reported, settled here)

- C1. Brief (a) asks for the invariant "no stage after a failing gate starts without a person's choice or the gate's own one return". For T2-T4 the code (`run.go::gate`) and the design (forge/FACTORY.md, "Стадии свободного запроса", bullet "Один возврат на ворота") both say the opposite. A failing T2-T4 gate, after its one return, writes one `debt` row per problem and the request goes on. Only T1 (plan_form) dead-ends. The invariant is restated in 1.2 I1: a takeover does after a gate row exactly what the gate's own step does.
- C2. Brief item 1 says a takeover "lets a failing plan or work go on". A failing work gate goes on by design. At T2-T4 the takeover loses only the `debt` rows. At T1 it skips the dead end.
- C3. The brief puts "the entry command" out of scope. The stop is reachable by the person only through the go-between's command text (W-627LOQ: she types no commands). This is fork Q1. `entry.go`'s running refusal ("answer stop at its next question") was a workaround for the missing stop. It is fixed here (1 line, in the node's package): closed choice S3.
- C4. The brief's readers table covers run.go, state.go and free.go. This spec also changes next.go, entry.go, three test files and one bullet of forge/FACTORY.md. Readers for all of them are in section 4.
- C5. Sibling of L-498LOQ, found in `next.go::leadOn`: on the agent road, after the runner's own launch, `afterGate` is used, and it goes past a failing T1 gate when the launch was a `retry` of T1. Fixed in the same node (Fix the class), item 1b.

## 1. Frame

### 1.1 What changes

1. **L-498LOQ.** On a takeover at a gate row that no `stage_start` followed, the gate's leftovers step runs again: T1 form problems lead to T1's dead end; T1 dropped knowledge ids get `knowledge_dropped` rows; T2-T4 problems get `debt` rows. Rows that the dead runner already wrote are kept and not written twice. Only then does the stage after the gate start. If the gate row's `problems` field cannot be read, the gate runs again. This is one road for `run` (launched) and `next` (led, solo), because both go through `takeover`.
2. **L-492LOQ.** A claim holds only while the last state row is its own `running` row, so any state row written after it ends the claim. A request that has ended (`stopped`, `done`) takes no further row from any writer. The person's stop is `factory free resume --task <id> --choice stop`, and it is now accepted at every state that has not ended (none, `running` fresh or stale, `resumed`, `dead_end`, `waiting`). A live runner ends at its next append. A stage launched before the stop runs to its own end, at most its wall time.

### 1.2 Invariants touched (factory/RULES.md; frame spec section 1)

| id | invariant | where kept | change check (DoD) |
|---|---|---|---|
| I1 | (L-498LOQ) After a gate row, no stage starts before that gate's leftovers are handled by its exit kind. T1 form problems lead to a dead end, which is the person's choice. Any other leftover becomes a recorded row. The takeover never gives a second return. | `run.go::overGate`, `left`; `next.go::leadOn` | tests 1, 2, 9, 10 |
| I2 | (L-492LOQ) A claimed writer writes only while the last state row is its own `running` row. No writer appends after `stopped` or `done`. | `state.go::holds`, `appendRow`; `run.go::runStages` | tests 4, 5, 7 |
| I3 | RULES Identity and evidence: every state has a sanctioned way out. Today `running` and "no state row" have none: `run` takes over only a stale launched runner, and a launched start that died before its claim stays stuck. After the change, `resume --choice stop` exits from every state that has not ended. | `free.go::resume`, `offeredAt`, `answerAt` | test 6 (every state) |
| I4 | RULES Refusals and doors: a refusal names a door the refused party can use, and a test opens every door. | entry.go refusal; resume refusals | tests 3, 6, 11 |
| I5 | RULES Continuity: a gate never passes on an unknown. An unreadable `problems` field runs the gate again. | `overGate` | test 9 |
| I6 | RULES Refusals and doors (P22 line): "the worst allowed is unplanned spend". A stop costs at most the wall of one launch already in flight, and the why says so. | `answerAt` why text | test 3 |
| I7 | RULES One action, one way: one reader per fact. "Does this claim hold" is `holds` alone (appendRow, runStages). The leftovers step is `left` alone (gate, overGate). | state.go, run.go | critic: Grep `lastKind(rows, "running")` / `lastKind(rs, "running")` used for a claim check: 0 outside `holds` |
| I8 | RULES Minimal code: no new verb, no process kill, no new row kind, no new field. | whole node | estimate in 3 |
| I9 | RULES Universality: `project differs:` and `free agent:` | 1.4 | critic walks 1.4 |
| I10 | RULES Changing the factory: the commit names I1-I9 | builder | report |

### 1.3 Variety walk (frame spec `20261125-forge2-light-factory-spec.md`, Variety walk)

axis 1: none -- no project language or command is read. axes 2, 3, 4, 5, 6, 7: none -- no surface, test command, readiness, source, destination or stand is read. axis 8: none -- the stop kills no host process, so nothing is read per harness. The launched road (runner) and the agent roads (`next`) end by the same rule, at their next append. axis 9: held by table -- `stop` is the same closed token a dead end and a wait already offer. Her free words "stop" reach it only through the go-between (Q1). axis 10: held by key -- package text English. axes 11, 12, 13: none. No `narrows` line.

### 1.4 `project differs:` and `free agent:`

- `project differs:` the rows file, its row kinds, the claim rule and the `resume` verb: `n/a -- package-internal`. No path, format, list, order or limit of the project is fixed or changed.
- `free agent:` would the factory do worse than a free agent? Today yes. A free agent stops when she says stop, and the factory had no stop for a running request. A free agent does not skip its own failing plan check after a crash, and the takeover did. This node removes both gaps. Outside a flow: the free request's three roads share one claim rule and one stop.

### 1.5 Owners and classes of the checks added or altered

| check | owner | class |
|---|---|---|
| `holds`: the claim is the last state row's, kind `running` | data (code) | xref |
| `appendRow` with no claim refused after `stopped`/`done` | data (code), state | xref |
| `overGate`: the gate row's leftovers handled; an unreadable `problems` field runs the gate again | data (code) | shape (the gate's own form checks) |
| `resume --choice stop` at a state that has not ended | intent (the person): her closed answer, recorded | safety (P13) |
| `stillAt` before the stop's append | data (code), state | xref |

### 1.6 Direction of error

- L-498LOQ (`afterGate` was advice on where to go next; `overGate` now gates). Permissible errors: an extra dead end, where the person is asked again, and a gate run a second time on files that did not change. Forbidden: a stage after a failing T1 gate starting with no person's choice, and a debt lost or written twice. A T1 sentence that the recomputed knowledge leftovers no longer explain (for example, the store changed after the gate row) counts as a form problem and leads to a dead end.
- L-492LOQ (the claim check becomes stricter, so the runner stops more often). Permissible: a runner stopped that could have gone on. `run` takes over again once it is stale, if the state allows. Forbidden: a runner or a `next` writing after a stop, or a `done`/`waiting`/`dead_end` appearing after `stopped`.
- The stop races a state change. Permissible: the stop is refused (`stillAt`) with the status door, and the person stops again from the new state. Forbidden: a `stopped` row written over a state the person did not see.
- Adversarial inputs: a state row that carries the runner's own claim (its own `dead_end`; `appendRow` stamps `claim` on every claimed row, so `holds` must check the kind as well as the claim); a `running` row of another claim; a state row with no claim; a beat after `done`; `problems` absent, `null`, `"x"`, `[1]` or `[]`; duplicate problem texts; more `debt` rows after the gate than problems; a gate row whose stage is not in the table; `--choice retry` on `running`; a stop twice; a stop with no state row; a rows file over its bound.

## 2. Node N1 -- the runner's ways out (one builder; starts after L-501LOQ lands on the `_test.go` files)

- owns: `factory/tools/free/run.go`, `state.go`, `free.go`, `next.go`, `entry.go`; `run_test.go`, `state_test.go`, `next_test.go`, `entry_test.go`; `forge/FACTORY.md` (one bullet, S5). If Q1 is (A): also `factory/data/craft-pages.yaml` (`command_text` item 5) and `factory/tools/host_adapter/testdata/register-claude-code.golden`.
- Order: test 1 first, red on 9133a519, in a commit of its own or as the first hunk named in the report. Then item 1 and item 1b, then item 2.

### Item 1 -- L-498LOQ: takeover at a gate row (run.go)

- `takeover`: the branch `if j < 0 || j < g { return r.afterGate(rs) }` becomes `return r.overGate(rs)`. The branch with a stage in flight (`j > g`) is unchanged.
- New `overGate(rs []Row) (pos, error)`:
  1. `g := lastKind(rs, "gate")`; `g < 0` -> `pos{}, nil`.
  2. `i, err := r.at(stage of rs[g])`; error -> returned as today. `st, k := r.table[i], num(rs[g], "group")`; `pred, err := r.predicate(st)`.
  3. `raw, has := rs[g]["problems"]`; `form, read := strs(raw)`. A passing gate row holds `"problems": null` when the gate function returned a nil slice (`texts` clones it with `slices.Clone`, and `encoding/json` writes a nil slice as `null`), or `[]` when it returned an empty one. Both read as "passed, no leftovers": `has && raw == nil`, or `read` with `len(form) == 0`. `unread := !read && (!has || raw != nil)`.
  4. When `unread`, or `pred == plan_form && len(form) > 0`: `again, know, err := r.problems(st, k)`. If `unread`, `form = again` (the gate ran again). Otherwise `form, know = split(form, know)`.
  5. `r.left(st, k, pred, form, know, rs[g+1:])`; error -> returned (`errStop` after a dead end propagates as today).
  6. `return r.afterGate(rs)`.
- New `split(was []string, know []leftover) (form []string, kept []leftover)` (gates.go is not touched, so it goes in run.go): `kept` are the entries of `know` whose `problem` is in `was`; `form` are the entries of `was` that no kept entry's `problem` equals. For a non-T1 gate `know` is nil, so `form == was`.
- New `left(st, k, pred, form, know, after []Row) error`. It replaces the tail of `gate` after its `appendRow(gate ...)`: plan_form -> `r.planLeft(st, pred, form, know[min(len(know), len(kindRows(after, "knowledge_dropped"))):])`; any other exit -> one `debt` row per `form[min(len(form), len(kindRows(after, "debt"))):]`, the same row as today. `gate` calls `r.left(st, k, pred, form, know, nil)`. Rows are written in order, so a count is enough: the first n already written are `form[:n]`.
- `afterGate` keeps its body. Callers after the change: `overGate` only.

### Item 1b -- the sibling in `next.go::leadOn`

- In the branch `j > g && str(rs[j]["brief"]) == ""` (the runner's own launch, before a road switch), the start position becomes the stage and group of `rs[j]`: `i, err := r.at(str(rs[j]["stage"]))`; `from := pos{i, num(rs[j], "group")}`; `r.fresh(group)` as today; `r.stages(from)`. When `g` precedes the stage of `rs[j]`, this is the same position `afterGate` gave. It differs only when `rs[j]` relaunches the stage of gate `g`, which is a T1 `retry` after its failing gate. Reachable path: dead_end at T1, `retry`, the runner's T1 `stage_start`, then a road switch in `granted`, called from the gate return's or the answer turn's `call`.

### Item 2 -- L-492LOQ: the claim, the end, the stop (state.go, run.go, free.go, entry.go)

- state.go, new `holds(rows []Row, claim string) bool`: `i := lastKind(rows, stateKinds...)`; `i >= 0 && kindOf(rows[i]) == "running" && str(rows[i]["claim"]) == claim`.
- `appendRow` always reads the rows under the lock: `claim != "" && !holds(rows, claim)` -> `ErrClaimLost`. `claim == ""` and the last state is `stopped` or `done` -> `fmt.Errorf("free: the request has ended (%s); see factory free status --task %s", word, rec.ID)`, and nothing is written. The doc comment states both rules.
- `run.go::runStages`: `i := lastKind(rs, "running"); if i < 0 || claim != ...` becomes `if !holds(rs, claimID) { return nil }`, then `i := lastKind(rs, "running")` as before. A runner spawned after a stop has landed exits with no row and no launch.
- `stillAt` message (it now also guards a stop at `running`): `"free: the request changed since it was read; see factory free status --task %s"`. The `see factory free status --task` part stays, because existing tests pin it.
- free.go `resume`: `i := lastKind(rs, stateKinds...)`; `row := Row{}` (or `rs[i]` when `i >= 0`). If the last state is `done`/`stopped`, the refusal is `"free: the request has ended (%s); see factory free status --task %s"`. Otherwise `offeredAt(row, choice, id)`.
- `offeredAt`: switch on `kindOf(row)`. `dead_end` -> its `choices` (today). `waiting` -> today's (retry refused naming `said`; `without`, `stop`). Any other (none, `running`, `resumed`): `choice == "stop"` -> `["stop"]`, else `fmt.Errorf("free: the request is not at a dead end or waiting for an answer; only --choice stop ends it now; see factory free status --task %s", id)`.
- `answerAt(s, rec, rs, i, choice, out)`: it reads the row through the same `row` guard (`i == -1` is "no state row", and `stillAt(-1, id)` holds while none appears). `stage := str(row["stage"])`. Stop at `dead_end`/`waiting`: today's row and why. Stop at any other state: `Row{"why": "the person stopped it while it ran; a stage already launched ends by itself, within its wall time, and nothing after it is gated or written"}` with no `stage` field, `kind` `stopped`, through the same `claim(s, rec, "stopped", again, end)`. The rest is unchanged (`view` prints `state: stopped`, `why it stopped: ...`, record, debts, spend).
- entry.go `otherState`, running refusal: `"...; to stop it, answer stop at its next question"` -> `"...; or stop it: `factory free resume --task %s --choice stop`"`.
- Doc comments: `resume` ("`stop` ends the request at any state that has not ended"), `claim` (unchanged kinds), `ErrClaimLost` ("the claim is no longer the last state row's").

### What the person sees (c)

`resume --choice stop` on a running request prints `view`: `state: stopped`, `why it stopped: the person stopped it while it ran; a stage already launched ends by itself, within its wall time, and nothing after it is gated or written`, then the record, the debts and the spend. The spend can still grow while a launch in flight ends: `journal.StageSession` writes before the runner's next append, so `status` shows the final spend later. `wait`, `status` and `run` show `stopped` at once. A late `factory free ask` from the stage is refused (`askingStage`: stopped). The runner's beats stop at their next tick (`ErrClaimLost`). The runner itself exits at its next append, after `Call` returns.

Reused parts: `claim` with `stillAt` (the one check-and-append), `view` (the one print), `refusal`'s wording, `deadEnd`/`planLeft` (T1's dead end), `r.problems` (the one gate run), `kindRows`, `strs`. Nothing new is printed except the why text and two refusal texts.

### Edges (d) and limits

| edge | behaviour | test |
|---|---|---|
| runner dead, no `stopped` row (stale `running`) | `run` takes over (today) or `stop` ends it; `wait` still prints part_runner_stopped | 6 |
| launched start died between its `road` row and its claim (no state row, road launched) | today stuck (`run`: "already running"); now `stop` -> `stopped` | 6 |
| stop races a stage end (runner writes `waiting`/`dead_end`/`done` first) | `stillAt` refuses, naming status, and rows are unchanged; she stops again from the new state (`done` -> "has ended") | 8 |
| stop lands first | the runner's next append (`stage_session`, `dead`, `gate`, `done`, `waiting`, a beat) -> `ErrClaimLost`, exit 0, no row after `stopped` | 3 |
| stop on `led`/`solo` (`running`, `resumed`, or no state row) | `stopped`; the next `next` is refused (`agentLed` -> `refusal`); a `next` in flight gets "has ended" at its next append | 7 |
| stop twice | the second is refused: "has ended (stopped); see status"; rows unchanged | 6 |
| stop while waiting (today's road) | unchanged: `stopped` with the waiting row's stage and "the person chose to stop" | 6 |
| stop at a dead end | unchanged | existing TestResumeRetryAndRefusals |
| `retry`/`without` on `running` | refused naming status, rows unchanged (the existing test row keeps its assertion) | existing TestWaitStatusRunAreReadOnly |
| runner spawned after the stop (`run`/`resume` spawn raced) | `holds` false -> exit 0, no row, no launch | 5 |
| takeover, gate row `problems` null (passed) | no leftovers, next stage (today) | existing TestGateReturnDeathAndDoubt |
| takeover, `problems` `[]` | same as null | 9 |
| takeover, `problems` absent / `"x"` / `[1]` | gate runs again; its leftovers handled | 9 |
| takeover, T1 row with form problems, no `dead_end` | T1's dead end (`part_why_form`), no T2 launch | 1 |
| takeover, T2-T4 row, debts not written | the missing debts written once, then the next stage | 2 |
| takeover, debts already written (all or some) | none twice; more debt rows than problems -> none written | 2, 10 |
| takeover, T1 knowledge-only problems | `knowledge_dropped` rows not yet written; goes on | 10 (split unit) |
| takeover, gate row's stage not in the table | error as today (runner.log); the request stays `running`, and now `stop` is its way out | 6 covers the door |
| gate row missing (runner died after the session, before the gate) | `stage_start` after the last gate -> counted dead, relaunched (today) | existing |
| rows line not JSON / rows over the bound | `readRows` error naming the file, as today, for every command; a new `start` is not blocked (`otherState`: "could not be read") | existing |
| `--choice` empty or `--task` unknown | `parse` / `lookup` refusals as today | existing |
| comparison/night modes | the stop reads no mode; the takeover's T1 dead end is `stopped` there (`deadEnd`) | 1 runs live; mode path existing |

### Test rows (strongest first; the builder writes top-down until the test lines reach the code lines)

1. **Reproduction, L-498LOQ, first, red on 9133a519.** `TestTakeoverAtAFailingGate` (run_test.go). `host(t, "planbad")`, `drive(t, s, "live")`: the rows end `gate` (free_plan, problems non-empty), `dead_end`. Keep the lines up to and including the last `gate` row (the `keep` pattern of TestGateReturnDeathAndDoubt), take the launch count, `claim(running)`, `runStages`. Want: nil error; last row `dead_end` with stage `free_plan`; no `stage_start` of `free_execute`; launch count unchanged. Today: a T2 launch or a plan-read error.
2. Same test, T2. `hostOf(t, "nowork", false)`, drive -> `done` with 1 debt; note its `problem`. (a) Keep the rows through the `free_execute` gate row and drop the debt row, then take over. Want: exactly 1 `debt` with the same `problem`, last row `done`. Today: 0 debts. (b) Keep the debt row too. Want: still exactly 1.
3. `TestStopARunningRunner` (run_test.go). `host(t, "sleep")` with free_plan's `wall_s` patched to 2 (the TestDeadEndsAndEntry pattern); `setup`; `runStages` in a goroutine; `await` `stage_start`; `say resume --task <id> --choice stop`. Want: nil error, output has `state: stopped` and the why's "ends by itself"; the runner returns nil; the last row is `stopped`, with no row after it; 1 launch.
4. `TestClaimsAndRows` (state_test.go), new rows. After claim `a`, `writeRow` each of `stopped`, `done`, `dead_end` carrying `"claim": a`, `waiting`, `resumed` (one record each). Want: `appendRow(gate, a)` -> `ErrClaimLost`. After claim `a` plus `gate`, `debt`, `beat` rows: `appendRow(gate, a)` passes. `appendRow(stage_start, "")` after `stopped` and after `done` -> error containing "has ended", rows unchanged. After `dead_end` and after `waiting` -> passes.
5. Same test or run_test: `claim(running)` -> `id`, then `claim(s, rec, "stopped", nil, Row{})`, then `runStages(id)`. Want: nil error, the row count unchanged, no launch log.
6. `TestStopAtEveryState` (run_test.go, table over `staged`). Cases: no state row (road `launched`, made with `Open` plus `start` and `road` rows only), fresh `running`, stale `running`, `resumed` on `led`, `waiting` (today's why), `dead_end` (today's). Each: `resume --choice stop` -> `state: stopped`. Then on each: a second stop -> error with "has ended (stopped)" and `factory free status --task`, `sum` unchanged. On `done`: the same refusal.
7. Agent road (next_test.go). `bare(t, "happy", "yes")`; `start`; one `turn` (a brief handed, the state is no state row or `running`); `resume --choice stop` -> stopped; `next` -> refused with "has ended (stopped)"; rows unchanged after `stopped`.
8. Race (run_test.go, the finding-2 pattern). Staged fresh `running`. Hold `rec.lock()`, start `resume --choice stop` in a goroutine, sleep 300 ms, `writeRow` a `waiting` row, release. Want: an error containing `factory free status --task`; the last state is `waiting`; no `stopped`.
9. Corrupt gate row (run_test.go, from 2(a)'s cut). Rewrite the gate row's `problems` to `"x"`, then remove the field, then `[]`. Want: `"x"` and absent -> exactly 1 debt (the gate ran again); `[]` -> 0 debts, `done`.
10. `split` unit (run_test.go). `split([]string{"a", K}, []leftover{{"KN-9", K}, {"KN-8", L}})` -> form `[a]`, kept `[{KN-9 K}]`; with `know` nil -> form equals `was`. A `left` call with 2 problems and 3 debt rows in `after` writes none.
11. Door test (entry_test.go, TestSecondStartRefusedWithItsDoor). The running refusal contains `factory free resume --task <first> --choice stop`. Open that door: stop -> nil, then a new `start` passes.
12. 1b (next_test.go). `bare(t, "happy", "yes")`, staged on road `launched`: `gate` free_plan `["p"]`, `dead_end` free_plan, then `claim(running, Row{"choice": "retry"})`, `stage_start` free_plan (no brief), `road` led. `next`. Want: the handed `stage_start` is `free_plan` (with a brief), not `free_execute`. Today: `free_execute`.

Fixture churn the builder owes: the fixtures that append after `done` with claim `""` (run_test.go: the `knowledge_written`/`save_note` rows of TestEndPrintAndSaversRunOnce, twice; ask_test.go: the `appendRow(done)` line, if a row follows it) switch to `writeRow`, as test 4 does. `ask_test.go` is not in owns: if the builder finds a row there that must change, that line is the one widening and the report names it.

## 3. Size estimate (nonblank lines, estimate, not measured)

Production, added or changed: run.go ~38 (`overGate` ~20, `split` ~9, `left` ~9, `gate` -7, `takeover` 1, `runStages` 1); state.go ~10 (`holds` 4, `appendRow` +4, `stillAt` 1); free.go ~14 (`resume` +4, `offeredAt` +5, `answerAt` +5); next.go ~4; entry.go 1. Total about 65 changed, net about +55. Tests: about 130 (rows 1-12 plus fixture switches). FACTORY.md: 1 line. If Q1 is (A): 1 data line plus the golden regenerated.

## 4. Readers of the touched files

Brief's command (quoted): `dispatch.py context --all --owns run.go state.go free.go` -> run.go 1 (forge/mechanisms.json), state.go 0, free.go 0. My own Grep over READER_ROOTS less RECORDS for `\b(next|entry|run|state|free)\.go\b` (case-insensitive; globs excluding forge/specs, logs, owner-words, worklist and the package itself) gave 8 hits. Positive control: the same search hit `install/state.go` in host_adapter/adapter.go and in two forge/archive files.

| file | reader | answer |
|---|---|---|
| run.go, state.go | forge/mechanisms.json, row of the free runner ("edits state.go and run.go"; its detector names TestClaimsAndRows, TestStartRunsStages, ...) | unchanged: names and detectors still hold; the new tests need no row |
| free.go, next.go, entry.go | none outside the package (Grep above) | -- |
| forge/archive/* (3 hits) | records of another file (install/state.go) | unchanged |
| in-package readers of changed functions | `appendRow`: section 5; `stillAt`: `answerAt`, `endWaiting` (message only); `afterGate`: `overGate` only, after 1b; `gate`: `pass`, `gateHanded` (behaviour identical, tail moved to `left`); `offeredAt`/`answerAt`: `resume`; `view`: unchanged | changes in N1 |
| run_test.go / state_test.go / next_test.go / entry_test.go | L-501LOQ (parallel, `_test.go` files) | N1 starts after it lands |
| forge/FACTORY.md | the owner, the Lead | one bullet added (S5) |
| craft-pages.yaml `command_text` (Q1 A only) | rows/package.go, pages_check (shape), host_adapter register (golden) | changes in N1 if Q1 (A) |

Blind spots: transitive readers -- `ErrClaimLost` is read by `runStages` and `beats` (unchanged handling); `refusal` text by `run`/`next`/`agentLed` (not changed). Pinned values this node changes, Grepped on the base: "the dead end or the wait was answered already" 1 hit (state.go; tests 0); "answer stop at its next question" 1 hit outside records (entry.go; tests 0); "not at a dead end or waiting" 1 hit (free.go, kept as the prefix). The existing test pins that stay true: "factory free status --task" in the refusals (run_test TestResumeRetryAndRefusals and its race row; TestWaitStatusRunAreReadOnly), and `state: running` with no "factory free" in the fresh running print (`view` is unchanged, see S2). Short stems and prose out of scope: none. Base: `9133a519` is origin/main: `estimate, not verified -- environment check is outside this role's tools -- a tier with Bash is needed` (`git merge-base --is-ancestor 9133a519 origin/main`).

## 5. Siblings walk: every writer of free rows

Writers found by Grep `appendRow\(|claim\(|writeRow\(` over factory/tools/free (non-test): 24 `appendRow` calls, 6 `claim` calls, 2 `writeRow` calls. Positive control: the 2 definitions are in the hits. Outside the package nothing writes stages.jsonl: Grep `stages\.jsonl|rowsFile` over factory/ shows only test fixtures in cmd/factory/free_launch_test.go.

| # | writer (row) | claim | verdict |
|---|---|---|---|
| 1 | free.go `startLocked` (start) | "" | unchanged: before any state row |
| 2 | free.go `agentStart` (road) | "" | unchanged: before any state row |
| 3 | free.go `launched` (road launched) | "" | unchanged |
| 4 | next.go `hand` (stage_start with brief) | "" | now refused after `stopped`/`done` (test 7) |
| 5 | ask.go `carry` (carried) | runner's or "" | claim rule / end rule |
| 6 | ask.go `park`, runner (waiting) | runner's | refused after a stop: no `waiting` after `stopped` (test 3 shape) |
| 7 | ask.go `park`, agent (waiting) | "" | end rule |
| 8 | run.go `beats` (beat) | runner's | ends at its first tick after any state row (was: only after a new claim) |
| 9 | run.go `stages` (done) | runner's | no `done` after `stopped` |
| 10 | run.go `saveOnce` (saved) | runner's | claim rule; the store write before it is the analog in `similar` |
| 11 | run.go `doubtOnce` (doubted) | runner's | claim rule |
| 12 | run.go `takeover` (dead) | runner's | claim rule; unchanged path |
| 13 | run.go `gate` (gate) | runner's or "" | claim rule; tail moved to `left` |
| 14 | run.go `left` (debt; formerly in `gate`) | runner's or "" | L-498LOQ: written also by `overGate`, never twice |
| 15 | run.go `planLeft` (knowledge_dropped) | runner's or "" | L-498LOQ: skips those written |
| 16 | run.go `led` (road) | runner's | claim rule |
| 17 | run.go `call` (stage_start) | runner's | claim rule: no launch after a stop |
| 18 | run.go `call` (stage_session) | runner's | claim rule; the journal spend before it is kept (true spend) |
| 19 | run.go `died` (dead) | runner's | claim rule |
| 20 | run.go `deadEnd` (stopped, non-live) | runner's or "" | claim / end rule |
| 21 | run.go `deadEnd` (dead_end) | runner's or "" | claim / end rule; reached by `overGate` for T1 |
| 22 | save.go (save_note) | runner's | claim rule |
| 23 | save.go (knowledge_written) | runner's | claim rule; the store row before it: `similar` |
| 24 | save.go (knowledge_not_written) | runner's | claim rule |
| 25 | free.go `launched` -> `claim(running)` | pre: no state | unchanged |
| 26 | free.go `run` -> `claim(running)` | pre: `runnable` | unchanged; `runnable` refuses `stopped` |
| 27 | free.go `answerAt` -> `claim(resumed)` | `stillAt` | unchanged |
| 28 | free.go `answerAt` -> `claim(running)` | `stillAt` | unchanged |
| 29 | free.go `answerAt` -> `claim(stopped/done)` | `stillAt` | L-492LOQ: now also from no state, `running` and `resumed` (stop only) |
| 30 | ask.go `endWaiting` -> `claim(resumed)` | `stillAt` | message text only |
| 31 | state.go `appendRow` -> `writeRow` | -- | carries both rules |
| 32 | state.go `claim` -> `writeRow` | -- | unchanged: `pre` decides; writes no claimed row after an end because every `pre` refuses there (`runnable`, `stillAt`, "already has a state") |

Readers of "the last running row" (siblings of the claim check): `runStages` (now `holds`); `granted` and `run` read `grant_sha256` of the last `running` row (a field, not the claim; unchanged); `Stale`/`where` read the last state row (unchanged).

## 6. Forks (questions to the Lead, with a recommendation)

- **Q1. The go-between's door to the stop.** Today `command_text` item 5 (craft-pages.yaml) tells the chat agent to keep her words while no question is open, to be given "at their next question or at the end". With that text, her "stop" never reaches `resume --choice stop`, and she types no commands (W-627LOQ). (A) Recommended: N1 adds to item 5, ahead of "otherwise": "if she asks to stop the request, run `<factory> free resume --task <id> --choice stop` and show her what it prints". Owns widen by craft-pages.yaml and the one golden (`register-claude-code.golden`). Cost: one data line and a regenerated golden, plus the brief's out-of-scope line lifted for that one clause. (B) A separate node on the entry command text, after N1. Until it lands, the stop exists but is reachable only through Usage. (C) No text: not offered, because a door the person cannot reach fails RULES Refusals and doors.

## 7. Choices closed by the designer

Decisions with weight (the Lead may reopen them):

- D1. The stop is a `resume` choice, not a new `free stop` verb. `stop` is already the closed token of a dead end and a wait. The verb is in Usage, entry.go, FACTORY.md and the command text. A new verb would cost a subcommand row, a Usage change and a mechanisms.json row (RULES Writing factory code), and nothing would gain from it.
- D2. The runner ends at its next append. No stage process is killed. No PID is recorded; a kill is per-OS machinery (process trees on Windows and POSIX); RULES allows unplanned spend as the worst case. The cost is one launch in flight, bounded by its `wall_s`, and the why says it.
- D3. A T1 takeover splits the recorded problems by recomputing only the knowledge leftovers. There is no new gate-row field, so rows written before this change read the same way (RULES Universality: no in-flight record is refused for lacking a new field).
- D4. When `problems` cannot be read, the gate runs again rather than taking a dead end: it is a pure check of the record files, and it is the declared safe default "run again".

Small choices with no design weight:

- S1. Debts and dropped ids are skipped by count, not by text, because rows are written in order.
- S2. `view` prints no stop door. The door's readers are the go-between (Q1) and the entry refusal. Adding it would change the fresh-running print that TestWaitStatusRunAreReadOnly pins as having no "factory free".
- S3. entry.go's running refusal names the stop (1 line).
- S4. A stop of a running request writes no `stage` field.
- S5. forge/FACTORY.md, "Стадии свободного запроса": one bullet, «**Состояние `running`.** Выходы: `wait`; `run`, когда исполнитель молчит; `resume --choice stop` — остановить: уже запущенная стадия доходит до своего конца (не дольше своего лимита времени), дальше ничего не пишется.» This is the state-exits row RULES asks for.

## 8. DoD

- (a) Test 1 is red on 9133a519 and green after the change; the report quotes both runs.
- (b) Locally, run the narrow target only: `go test ./tools/free/ -run 'TestTakeoverAtAFailingGate|TestStopARunningRunner|TestClaimsAndRows|TestStopAtEveryState|TestSecondStartRefusedWithItsDoor|TestResumeRetryAndRefusals|TestWaitStatusRunAreReadOnly|TestGateReturnDeathAndDoubt|TestLostClaimStopsTheRunner'` plus the next_test names. Full sets run on CI.
- (c) Grep in the report: a claim check on `lastKind(..., "running")` outside `holds` -> 0 (I7). `afterGate(` callers -> `overGate` only.
- (d) The commit names I1-I10 and Q1's ruling. No Cyrillic under `factory/` (C1-2). Russian only in the FACTORY.md bullet.
- (e) The rows of section 5 hold: the builder reports any writer the Grep shows that the table lacks.

## Reading trail

- Brief, whole. factory/RULES.md, whole. forge/FACTORY.md: the free-request parts (around "Как свободный запрос находит фабрику" and "Стадии свободного запроса"). The entry-command spec: F10, 1.2, 1.3, N1's command_text. The frame spec's variety walk (20261125-forge2-light-factory-spec.md).
- Code, whole: run.go, state.go, free.go, next.go, ask.go, entry.go. gates.go: `strs`, `leftover`, `droppedKnowledge`.
- Tests read: state_test.go (head), run_test.go (TestNoResumeLeavesDebts, TestOneReturnHoldsBothKinds, TestLostClaimStopsTheRunner, TestResumeRetryAndRefusals, staged, TestWaitStatusRunAreReadOnly, TestEndPrintAndSaversRunOnce, TestGateReturnDeathAndDoubt), next_test.go (bare, turn), entry_test.go (TestSecondStartRefusedWithItsDoor), testdata/stub/sleep.json.
- Facts I add, each measured by reading its carrier:
  - A passing gate row's `problems` is JSON `null` or `[]`, depending on whether the gate function returned nil or an empty slice: run.go::texts (`slices.Clone`) marshalled by `encoding/json`. Which one each gate gives was not read.
  - The gate row is written after the one return: run.go::gate.
  - A road switch is written in `granted`, before `stage_start`: run.go::call.
  - The existing pins quoted in section 4.
  - craft-pages.yaml `command_text` item 5.
  - One golden file: Glob `register-*.golden`.
- Searches with their positive controls are in sections 4 and 5.
- No shell: the base-is-main check is marked as an estimate (section 4), and nothing was run.

## 9. Lead rulings (18.12.2026)

- Q1: (A). N1 adds the stop clause to `command_text` item 5 in factory/data/craft-pages.yaml and regenerates `factory/tools/host_adapter/testdata/register-claude-code.golden` (UPDATE_GOLDEN=1 through factory/cmd/factory/project_test.go). The brief's out-of-scope line is lifted for that one clause only. Reason: a stop the person cannot reach is no way out (W-627LOQ: she types no commands).
- C1-C5 accepted as written. The invariant is the one in section 1.2 I1, not the brief's (a).

## 10. Revision r2: plan review t-10437LOQ (`forge/specs/reviews/20261218-t-runner-ways-out-plan-review.md`)

This section overrides sections 2-3 and 8 where they differ. The builder implements sections 2 and 9 together with this section.

- **F1, ruled (A): a stop ends the stage in flight.** `beats` sees the lost claim and cancels the launch in flight through the same kill that `host_adapter/launch.go::Call` already uses at the time cap (`stop(cmd.Process)`). One kill road serves both the cap and the stop. The other caller, the adapter's hello launch, passes no cancel and keeps today's behaviour. Owns widen by factory/tools/host_adapter/launch.go and its test. Test: a stub stage that runs long, a stop during it, and the stage process gone within a short bound. The section 1.4 `free agent:` line then holds as written.
- **F2: no knowledge row without a claim.** `saveOnce` and `doubtOnce` check `holds` before `knowledge.Add`, `collect.Path` and `collect.Doubt`. A stopped request writes nothing more. Add a test for each.
- **F3: a takeover keeps the dead runner's choice.** In `entry`, the takeover reads the `choice` of the dead runner's claim row (retry or without) and carries it out, never losing it or relaunching twice. Add a test.
- **F4: one builder of the "has ended" refusal.** Reuse the one next to `refusal()`, and add no second builder.
- **F5: test budget about 130 lines, as in section 3.** Rows 11 (the door) and 12 (1b) stay.
- **F6: a behaviour test instead of an internals test.** Row 10 is replaced by a test of behaviour seen in rows and prints. Add an agent-road row for `overGate`.
- **F7: Q1 clause wording.** The clause in `command_text` item 5 reads: "if she asks to stop the request, run `<factory> free resume --task <id> --choice stop` and show her what it prints; if her words may not mean stop, ask her in one line whether to stop it, and wait".
- **F8: readers.** Add the two missing readers named by the review to section 4. They are read only; nothing more changes.

Estimate after r2: about 80 production lines and about 140 test lines (estimate, not measured).

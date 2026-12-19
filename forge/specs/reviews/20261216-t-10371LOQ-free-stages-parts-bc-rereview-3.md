# Re-review 3, t-10371LOQ: parts B and C after fix round 3 (335eaa5 -> 4c798db; plan gate)

verdict: fit_with_fixes -- 0 blocking, 4 fix before merge (R1-R4), 4 minor (R5-R8); all are wording or data-text fixes with no new function, state, branch or write path
part B (`forge/specs/20261216-free-stages-plan-nodes.md`): fit_with_fixes -- a builder can start after R2, R3 (the `part_next_solo` text), R4; R6, R8 are minor
part C (`forge/specs/20261216-free-stages-plan-amend.md`): fit_with_fixes -- a builder can start after R1, R2 (NQ side), R3, R4 (names); R5, R7 are minor
seam (names both files define and use): fit_with_fixes -- `part_*` list (14 ids, same order), `appendRow(..., claim)`, `stateKinds` (`waiting` in, `carried`/`unattended` out), `claim` kind `led`, `grant_sha256`/`profile_sha256`, `free_launch_test.go`, `stage_start` writer all match; road values differ once (R1); `wait`'s led door against NQ's (a)/(b) (R2)
one road: fit -- `led` and `solo` are one `next` driver that differs only in the print row (B N4c), keyed on the data row `subagents` (default `unknown`, NL), so no host name reaches code
factory node: fit -- N4c, NL, NQ carry `project differs:`/`free agent:`; `solo` is worse than a free agent and that is carried by the owner's words W-619LOQ and W-620LOQ, both quoted
VARIETY: fit_with_fixes -- `unknown` -> `solo` with `part_solo_unknown` (no block, no silent default); the runner's mid-request switch to `solo` gives no notice (R3)
tests: fit -- a row per fix (13.1 to 13.9, W-619LOQ, F4, F5); NQ test 13.1 (F5) contradicts B's (c) text (R2)
DUPLICATION AND CONSISTENCY: R1, R4; otherwise none found. Grep -i over both files at the head for `part_no_stages|no stages|a .choice. row|no .running. row ever|once after T1|grant's sha256|else .led. or .none.` returned 13 hits. All of them are revision history, R-g, Q12 or NR, except C N4a `or none` (R1). The search shape is its own positive control (13 hits).
CODE QUALITY: n/a -- plan gate; one lying name (R4)
class completeness: road inferred from other rows (M1 class): walked every reader of the road in both files (`wait`, `status`, `run`, `resume`, `next`, NQ `said`, NQ `ask`). The last two still say "agent-led" with no road row (R2 class line). W-619LOQ: walked every place `led` is named (start, switch, wait, run, resume, next, ask, said, done line, N0, NE, A 2, A 8). That walk found R3.
failure_class: n/a (not blocker)
probe: none -- plan gate, no code

## Per finding of the earlier verdicts

| id | status | place |
|---|---|---|
| M1 | fixed | B N4a `start` road row; N4b `wait` (c), `run`, `resume`; N4c `next`; C N4a delta switch; test 13.1 both files (residual R1, R2) |
| M2 | fixed | B N4a stub `run` step (ask only, no guard in `free.Run`); C NQ `cmd/factory/free_launch_test.go`, section 4 order, NP row moved |
| M3 | fixed | B N4a `state.go::appendRow(..., claim)`, `ErrClaimLost`, `Stale` by last claim; test 13.3; `feed.go` sequence note |
| M4 | fixed | B N4a `Run` entry switch; N4b takeover and `dead_end` branches; C NQ `waiting` branch |
| M5 | fixed | B N4b `resume` on `led`/`solo` through `claim` kind `led`; C NQ `state.go`; tests 13.5 (name: R4) |
| M6 | fixed otherwise | `part_no_stages` replaced by `part_solo` + `part_solo_no`/`part_solo_unknown` (W-619LOQ), B R1, N4c |
| M7 | fixed | B NL (cites arm 2), C section 4 item 0; the result is now in n7e.md "Arm 2" (R8) |
| M8 | fixed | B R1 `part_why_retry`, N4b, test 13.8 |
| M9 | fixed | B Readers r3; C section 1 A 4 table, section 6 |
| F1 | fixed | C N4a delta `grant_sha256`; NP `grant.go` `profile_sha256`, `Record.FileSHA256`, `Confirmed`; section 0; A 2 (1); Readers; tests 13.9 |
| F2 | fixed otherwise | B N4a entry switch + `waiting` in `stateKinds`; the wider set was not taken (Architect, brief 5 section 14) |
| F3 | fixed | C NQ edges; section 6 Blind spots; N0 item 8 |
| F4 | fixed | C R1 `part_answer` fourth line; NQ `next`; ruling 9 test |
| F5 | fixed | C NQ `wait` (b) by road (residual R2) |
| F6 | fixed | C N4b delta |
| F7 | fixed | C N4a delta tests (row cut) |

## Findings (new in this round)

**R1 (fix before merge; C N4a delta "Road (13.1, M1)").** The text reads "`start` writes `launched` by `hostadapter.Confirmed`, else `led` or `none`, B N4c". B N4a, B N4c, C's A 4 table and C N4c all use `solo`, and B N4a says the row is `launched | led | solo`. A builder of the C delta who takes this text writes a fourth value. Every reader (B N4b, N4c) then treats that value as unknown. Fix: "`led` or `solo`".

**R2 (fix before merge; B N4b `wait` (c) against C NQ `wait` (a), (b)).** B: "road `led` or `solo`, last state neither terminal nor `dead_end` -> prints `part_led_continue` and returns at once". NQ makes `waiting` a state, so this clause also catches `waiting`. NQ's test "13.1 (F5): road `led`, `waiting`, all replied -> `wait` prints 'answers in; continue: factory free next'" then contradicts B's text. The same holds for (a) and for the "open: <n>" print on an agent-led request. Fix (B N4b): "last state none, `running` or `led` (`waiting` is NQ's (a), (b))". Class line, same carrier: NQ `said` prints its door "(agent-led: `factory free next`)", and NQ `ask` checks "agent-led: the stage `next` printed last". Neither names the last `road` row, so word both "by the last `road` row (`led` or `solo`)". Those lines are old, but the 13.1 fix leans on them.

**R3 (fix before merge; W-619LOQ on the runner's switch; C N4a delta, B R1 `part_next_solo`).** On a host with a confirmed launch and `subagents` not `yes`, the runner switches to `solo` mid-request. Nothing then prints `part_solo`. `wait` prints `part_led_continue` and `next` prints `part_next_solo` ("Do this step yourself now"). W-619LOQ asks that the factory say plainly that its checked path cannot run there before the one agent goes on. Today no shipped host reaches this: NL ships `claude-code` `yes`, and `codex` has no launch. Fix (data text only): `part_next_solo` gains the line "The factory's checked path cannot run on this host, so the stages are not independent." Its "When it is done" line also says that the brief's "then end" means: run `factory free next`. On `solo` the stage is the session, and `part_ask`'s "then end" could be read as ending the session before `next` writes `waiting`.

**R4 (fix before merge; lying name; the coordinator's question).** The note added to B N4b (the STATE row `led` "is not the road value") stops a wrong comparison in N4b only. It leaves two problems. (a) The row of kind `led` is written on road `solo`, where nothing is agent-led. (b) The token `led` is both a `kind` and a `road` value in the same file and in the same reader clause (B N4b `wait` (c), C A 4 table). The note is not enough. Rename the state kind to `resumed`. It records a resume choice {choice, stage} that ends `dead_end`/`waiting`. Grep -i `resumed` over both files finds only prose ("resumed session"), so the name is free. Places to rename: B N4a `stateKinds` and `claim` (kind); B N4b "State rows", `resume`, test 13.5, edges ("`led` by `next`"); B N4c "After a `led` state row"; B Revision r3 13.5 line, Small choices r3, Readers r3; C r4 13.5 line; C A 4 table; C NQ `state.go`, test 13.5; C section 5 row "`led`: B N4b"; C section 6 r4 answer. This changes the name brief 5 ruling 13.5 used, so the decision is the Lead's. Keeping `led` with the note is the alternative, and it costs one misread per builder of N4b, N4c and NQ.

**R5 (minor; C section 6 Answers, `cmd/factory/project.go` line).** "`project_test.go` -- NQ adds the launched `ask` rows" is stale. 13.2 moved the launched rows (`ask` allowed, the five refusals) into `free_launch_test.go`, but NQ still owns `project_test.go` and it stays in section 4's order. Fix: name what NQ adds there, or drop it from NQ's owns and from the order.

**R6 (minor; B Q12).** The Rec still says "`unknown` reads as `no` (stages not run, said) ... W-618LOQ forbids the agent doing the stages itself", and an r3 sentence is appended after it. r3's own rule is "passages r3 replaces are rewritten in place". Fix: rewrite the Rec and its cost line for `solo`.

**R7 (minor; C N4a delta).** A switch to `solo` writes `why` "agent-led from <stage>: ...". On `solo` that is wrong. Fix: "led by the session from <stage>".

**R8 (minor; B NL).** "(today the file ends at 'its result below' ...)" is stale at 4c798db. n7e.md now holds "Arm 2" and the r64-r66 tables. Fix: drop the parenthesis and cite "Arm 2".

## The three walked cases (road `solo`, cards at 4c798db)

1. **Start on a host with `subagents: no`.** B N4a `start`: `journal.Start`, `record.Open`, prints. `Confirmed` is false, so N4c's branch reads `Subagents` = `no`. It appends `road` `solo` {why: `no`} and prints `part_solo` with `why` = `part_solo_no` ("this host can neither start the stages from code nor give each one to a subagent"), then the `next` door. There is no `running` row and no state row. `wait`: road `solo`, last state none -> `part_led_continue`. `run`: refused, naming `next`. `next`: road `solo` -> writes `briefs/<n>-<stage id>.md`, prints `part_next_solo`. `done` -> the `solo` not-independent line (B N4c test). Holds. `unknown` is the same with `part_solo_unknown`.
2. **A blocking question on `solo`.** In mode `live` the brief ends with `part_ask` (NQ `brief.go`, both roads). The agent runs `ask`: no launch fields, and the open stage is "the stage `next` printed last". `ask` writes `questions/1.json`. The agent runs `next`: live, q1 unreplied -> appends `waiting` {stage, open} (claim "") and prints `part_ask_led` with the text verbatim. The agent shows it to her and writes `said --question 1` -> the `next` door (R2 class: by road). `next`: all replied -> the answer brief (brief + `part_answer`) under `part_next_solo`. `next` -> gate. NQ test W-619LOQ covers it. `wait` on this request: B's (c) and NQ's (b) disagree (R2). Holds, with R2 and the "then end" reading of R3.
3. **Resume after a dead end on `solo`.** `next` gates; T1 fails twice -> `deadEnd(claim "")`. Mode `live` -> `dead_end` with `part_dead_end`. `wait` (d) prints the question, because B's (c) excludes `dead_end`. `resume --choice retry`: state is `dead_end`, road `solo` -> `claim` kind `led`, precondition "still that `dead_end`" -> one state row `led` {retry, stage}. A second `resume` is refused (state `led`), and `wait` prints `part_led_continue`. `next` after the `led` row -> the stage's brief again under `part_next_solo`. A failure -> `deadEnd` with `part_why_retry`. `stop` -> `stopped`. Holds (name: R4).

## Seam and class notes

- R1 and R3 sit in C's N4a delta and B's R1 row. One designer owns both files, so the fixes go in one round.
- Outside the diff, not counted: on road `led`/`solo`, `run` on a `done` request names `next`, not `factory free start` (B N4b reads the road first). This is a door order, not a defect of the round.

## Spot-checks

- W-620LOQ "no card changes": C N7e accept "(3), (4) reported, not gating" (Grep). B N7's 5x accept is the launched road only. n7e.md "Arm 2": "Not judged against the 5x ceiling (W-620LOQ)". Holds.
- W-619LOQ ground: n7e.md "Arm 2" line "arm 1, one context: 1 of 3" and the "Reading" line. Holds.
- `part_*` lists: B R1 test list and C R1 `amend-rows.txt` are both 14 ids in one order (read from the diff).
- N4c writes no `stage_start` on ordinary stages. Grep `stage_start` in the N4c section -> 0, with the whole file as control -> 8. So NQ `ask`'s agent-led rule ("the stage `next` printed last") is the only one that applies on `solo`.

## Trail

Read whole: `git diff 335eaa5 4c798db` of both files (scratchpad copies, 210 and 244 lines); both re-review 2 verdicts; the brief 5 section 13, 14 additions (diff); n7e.md lines 24-51. Grep at 4c798db: the leftover search above (13 hits); `NQ adds the launched .ask. rows` -> C section 6, one line; `launch boundary` -> 3 lines in C; `stage_start` B -> 8, N4c section -> 0; C N7e "Accept:" line. Commands: `git diff --stat 335eaa5 4c798db -- forge/specs/` (6 files: the two reviewed plus brief 5, n7e.md and the two re-review 2 files, which are the `given` inputs). No code run, no probe, no file written but this one.

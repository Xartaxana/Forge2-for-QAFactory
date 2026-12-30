# Review: emergency stop, phase 1 (spec 20261223), t-10845NRG

Reviewed: `forge/specs/20261223-emergency-stop-spec.md` at c604072e, with F4 and section 9 item 3 read in their later state (914b1ed3, `repeat_next.out`). Code: `w/walk-110` at 3a32b366, tree clean before and after.

## Verdict

N1 the flag: fit_with_fixes -- the entry point, fail-closed look and way out hold; what happens to a stage at work and to a lost id is unsaid
N2 the numbers: fit_with_fixes -- the order of words holds; the skipped-row rule read literally prints a false line on every request
N3 the count and the question: blocker -- failure_class: spec; under F3 the time ceiling cannot fire on a request shaped like any of the eight measured, and START.md tells the person it will

Going on from the same place (question 3): holds in all four cases, no step redone, skipped or asked twice.

## Findings

**Blocks the build**

1. **N3 item 3, F3; N2 START.md text.** A gap counts at most 1800 s, and every other row of a `next` call is written within that call, so a hand-out adds about one countable gap. The largest measured request handed 11 steps (`request_times.out`): 11 x 1800 = 19800 < 20100. Input: 11 stages of 5 hours each, counted 19800 s, 11 steps: neither counter stops it. A person's number is weakened the same way: `--set work_s=7200`, one stage of 8 hours, counted 1800. START.md says "stops ... when it has worked for 20100 seconds": false here. The spec's Limit names the half hour, not this result. It narrows W-707NRG ("or so much time"). Fix, the Architect's choice: a cap that one night cannot turn into a false stop yet long stages can reach (for example 14400 s: one night stays under 20100), held as a data value; or keep 1800 and say in START.md, in the print of `free ceiling` and to the owner that time fires only after about 12 long steps.

**Fix before the build, no redesign**

2. **N2 item 4.** `words` counts a row of "another `kind`" as skipped and prints "`<n>` ceiling line(s) ... cannot be read" beside the next hand-out. In `stages.jsonl` nearly every row is another kind (`start`, `stage_start`, `gate`), so every normal request gets the line; this contradicts section 1 (no byte changes) and N3 test 6. Fix: in `stages.jsonl` other kinds are not looked at; "another kind" counts only in `ceilings.jsonl`. Add the row.
3. **N3 item 6 against test 2.** "The next `free next` show[s] the question in the morning" is false: `next.go::next` calls `agentLed` first and returns `refusal`, one line with the command and no question. In night the morning agent gets `--choice <go_on|stop>` without the person's text. Fix: only `free status` shows it; the refusal for a ceiling names `free status` first.
4. **N3 Where.** `free.go::Usage` prints `--choice <retry|without|stop>`; no item adds `go_on`, and section 8 lists only "one verb added". Fix: add it to N3 and section 8.
5. **N1, a stage at work.** The text says the stage "is not interrupted", but its brief sends it to factory commands (`part_ask`: `factory free ask`); under the flag these answer "end your turn". The stage ends early, its question is not recorded, and after the lift `next` gates the unfinished record and spends the one return. Fix: say so in the stop text and START.md, and say what to do after the lift (let the stage finish, then `next`).
6. **N1 item 6.** `free status` needs an id; `journal tickets`, the only command that gives a lost one (START.md, Recover the assignment), is refused under the flag. It only reads (`journal/commands.go`: writes stand in the refile path). Fix: let `journal tickets` through, or print the open ids with the standing line.
7. **N1, `install`.** Allowing it is right, but an install of an earlier release (1.1.0) puts back a program that does not know the flag, and work goes on. Fix: name it in Limits, and let `install` print the standing line when a flag stands.
8. **N3 item 6, mode.** `modeOf` gives "" with no `start` row, and the present test is `!= "live"`. The spec decides live, night and comparison only; a builder extending the present condition ends an unknown mode as `stopped`, losing the work. Fix: only `comparison` stops, everything else keeps the question; add to test 9.
9. **F4 and section 9 item 3.** The ruling (no counter of calls) is right, the generalisation is not. The carrier measured planning, the only stage whose leftovers make a dead end (`run.go::left`, `PlanForm`). Later, by code: a missing work record gives one return, then a debt; route `work` goes on to `done`, and `work_checked` reaches `needSaid`, refused with no row and no question. Finite in briefs, but "ends at the person's question" is true of planning only. Fix the sentence.
10. **Limits, recursion.** W-706NRG names recursion. `entry.go::otherState` refuses a new `free start` only while another request is `waiting`; a running or stopped one gives a line. A loop that starts requests gets a fresh ceiling each time. Only the flag holds it. That follows her "per request", but the spec must say it.
11. **N2 START.md, numbers in prose.** 20100 and 110 are copied from `free-stages.yaml`; W-708NRG expects them to change, and then the text lies. "Asks the person once" is also wrong: it asks after every portion (test 10). Fix: point at `free status`, or one test comparing the two.
12. **`part_ceiling_end`.** RULES (dead_end at a cap) asks to raise the cap or stop. The question offers the same amount again and never says the number can be changed. Fix: one line, "to change the number itself, say so in your own words". Say too that a raise at the stop does not lift it: `go_on` is still needed.
13. **N3 item 3, a row with no time.** "Stepped over; its state still counts" leaves work 0 s, untimed `waiting`, work 5000 s open: work or wait? Fix: such an interval takes the state of the last row before its end, untimed included; add to test 9.
14. **N2 reader.** `opened.go::Read` strips a BOM and CRLF and counts torn lines; the spec cites `opened.Add` but no reader rule. A file saved by Notepad with a BOM loses its first word. Fix: share the line reader or name both.
15. **N1 item 3.** A `Remove` that fails for another reason (file held open, no rights) has no outcome. Fix: non-zero exit, the path named, "the stop still stands".
16. **N1 item 5, `exit_check`.** It always prints a JSON result, and its code 1 means open debts (`exit_check/result.go::ExitCode`). Under the flag: empty stdout, code 1. Fix: code 2 (unreadable) there, or name the exception.
17. **Small.** (a) N3 item 4 changes the end print of a request with an answered ordinary `dead_end`; section 1 says no byte changes: name it. (b) N3 item 12: does `free status` of an ended request show the counters? (c) `free status` under the flag prints "continue: factory free next" below "no command works": drop the first while the flag stands.

## Rulings

- **F1: right.** The registry's question was "stop and wait, or let the agent extend once". Cost said, except findings 3 and 8.
- **F2: right**, cost said.
- **F3: right direction** (a closed laptop must not stop a request), cost understated: finding 1.
- **F4: right**, wording too wide: finding 9.

Owner's words otherwise: per request only, no self-extension, ten times the largest, nested agents left to phase 2: kept.

## The count and what a loop costs

Harmful stop of a normal request: none found on the measured ones; on a big project 12 steps of 30 minutes each, the time the brief itself names (`rows.STAGE_MINUTES`), reach 21600 s and get the question. That is the lower edge she accepted ("we will see if it hinders").
Runaway: finding 1; loops with no hand-out: finding 9; loops of new requests: finding 10.
Before 110 steps: request r-254e0a8f spent [private] tokens over 10 steps, so about [private] a step and about [private] tokens (estimate from one request, cache reads included). The spec gives no such figure; put it beside the Limit.

## Same place after go_on (traced through `lead` with item 9)

- Return: `gate_return` stands, no new `stage_start`; `j > g`, the gate runs again, `returnKept` passes over the `dead_end` row, `sendBack` hands. One `gate_return`.
- Page 2: `gateHanded` finds page 1 answered, `handPage` again.
- Answer turn: `endWaiting` wrote `answered`; the question is not `consumed` (no `stage_start`), so `answerTurn` again.
- After `retry`: filtered, the last state row is `retry` and the row before it the planner's `dead_end`, so the planner is handed. Unfiltered, `overGate` would raise the dead end again: the filter is needed.
- `leadOn` rereads unfiltered rows after a gate; harmless, `overGate` reads only gate, dropped and debt rows.

## Class lines

- One road: fit -- the stop goes through `deadEnd` alone; no harness, language or project name in code.
- Factory node: fit_with_fixes -- `project differs:` and `free agent:` present and true but for finding 5; works with no host profile.
- Tests: fit_with_fixes -- strong rows at doors, both sides of each limit; missing rows in findings 2, 8, 13. Nothing to cut.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 14; one figure of waiting (item 4) is a good merge.
- CODE QUALITY: fit -- by my count `hand` is 14 and `saidQuestion` 15 of 15 (`go_cyclomatic`); moving the kind choice frees 3 in `hand`, enough for the ceiling and the line. `lead`, `resume`, `deadEnd`, `run` have room.
- VARIETY: fit_with_fixes -- finding 8.
- Invariant checks of section 1: real, except "no byte changes" (findings 2, 17a).
- Shape for phases 2 to 4: fit -- `used, why` carries tokens and agents; no counter is looked at without a hand-out.
- RULES headings: Refusals and doors 3, 5, 6, 12; Text shown to a person 11, 12, 17; Contracts 16; Identity (way out) holds but for 15; Measurement 1; Writing code: verb named in START.md; Universality holds; One action 14; Continuity 8, 13; Delivery, Minimal code: not touched.
- Not buildable without a question: N2 item 4; N3 items 3, 6, 12; N1 item 3.
- class completeness: axis 1 walked (stop road, spend reader, thresholds as rows); neighbours: modes, untimed rows, BOM, ended requests, other requests, earlier package, exit codes.
- probe: none -- a plan gate, no code.

## Trail

Premises that hold, read in code: `hand` is the one writer of `stage_start` and briefs; `deadEnd` has one caller, `planLeft`, and is the one writer of `dead_end`; `rows.go::table` refuses unknown keys through `local.DecodeJSON`; `main.go::run` is the one entry; `host_adapter` and `exit_check` skip `project`; `opened.Add` is a locked append; `refusal` has the three callers named. `commands()` holds ten commands; against the table all but `version`, `install`, `free status` are refused, so nothing hands out work or writes a record under the flag.

Reader missed in section 7: `entry.go::otherState` prints `dead_end` as an open request; with F1 a night request can now stand there. Unchanged, but list it. Grep `dead_end|"resumed"|refusal\(|deadEnd\(` over `factory/**/*.go`, non-test (control: it finds the known sites in `run.go` and `state.go`).

Run from `factory/`: `go vet` over `cmd/factory`, `free`, `rows`, `install`: no output. `go test -count=1 -run`: `TestStatusWritesNothingAndNamesABigRowsFile|TestRunnerLedRequestOnlyStops` (free) ok; `TestShippedVerbsAreNamed|TestUsageBeforeStore` (cmd/factory) ok; `TestPartRows|TestFreeStages|TestShippedFreeStages` (rows) ok.

Read whole: the spec, the plan, `factory/RULES.md`, `START.md`; `free/next.go`, `run.go`, `state.go`, `free.go`, `ask.go`, `entry.go`; `cmd/factory/main.go`, `project.go`, `exit_cli.go`; `local/store.go`, `json.go`; `paths.go`, `opened.go`, `install.go`, `swap.go`, `rows.go`, `free_stages.go`; the measurements folder; W-706NRG to W-710NRG. In part: `changes.go`, `capture.go`, `save.go`, `journal/commands.go`, `assignments.yaml`, the frame spec (by grep: invariants, variety walk, thresholds ruling). Not read: the scouts' file.

verdict: fit_with_fixes

# t-10889IMT: code review of the cut step (N1, L-611IMT), commit 1de79d2b on w/t-10888IMT

No finding blocks. Six small fixes, all before the merge. The code does what section 2, F13 and F14 ask.

- handCut / gateHanded: fit -- once per hand-out, no return spent, no loop
- hand / startRow: fit_with_fixes -- F1
- part_cut: fit_with_fixes -- F2
- cut answer turn: fit_with_fixes -- F3
- status (doorLine, stepLine): fit_with_fixes -- F4
- needSaid refusal: fit -- names the command and the way on
- ownFile: fit -- all five predicates; an unknown one falls to the gate
- requests begun by 1.1.0: fit -- same row shape (Spot-checks)
- tests: fit_with_fixes -- F5; three mutants killed, each expected value names its source
- size: fit_with_fixes -- audit below; the rest is worth it
- one road: fit -- keyed by the exit predicate; no stage, route, mode, language or harness is named in a condition
- factory node: fit -- both answers stand in draft 2.7; a chat with no subagents has its sentence in both doors
- VARIETY: fit -- no unknown value stops a stage: no `at` prints `unknown`, an unknown stage prints its id, a gone brief goes to the gate
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F5 (`leadOn` repeats `inFlight`)
- CODE QUALITY: none found: no function over 60 lines or 3 levels, no dead branch, every result read
- class completeness: walked the five stage kinds, every reader of a `stage_start` row, every print that names the step in flight, live and unattended, absent once / twice / three times
- ratchets: not measured on CI: the branch has no pull request. Open a draft one before the merge

## Findings

**F1. `next.go::hand`: a second `next` while the worker is busy does not say so.** Blocks: no.
- Input: the executor is handed out and still working; another chat runs `next`.
- Output (run): only `part_next_same`: "This step goes on from the one before it ... Otherwise give the file to a subagent with a fresh context". Nothing says that this is the same step again, why, or that its worker may be alive. That chat starts a second executor on the same stand.
- The brief then tells the second worker, as a fact, that the first one "left this step unfinished". The factory does not know that (RULES, Measurement: an unknown is never reported as a fact). `status` says it honestly; `next` does not.
- Before this commit it was no better (a returned brief), hence not blocking.
- Smallest fix: a row `part_cut_door`, printed by `hand` before the door when `r.cut` (about 4 lines of Go):
> This step left no record file, so it is handed out once more. The factory cannot see whether its worker still works. If it may (a subagent of yours that has not ended, or another chat), do not start a second one: let it finish and run the last line below, or ask the person.

**F2. `assignments.yaml`, `part_cut`: "repair what is half done" has no limit to this step's own work.** Blocks: no. Found by reading; no model was run on it.
- The text sends the worker to "the files of the project that changed since this request began (its version control shows them ...)". Version control shows every uncommitted change, also the person's own from before the request. A half-written test of theirs then reads as something to repair.
- A checker gets the same words after a brief that says "You write nothing outside `checks/`", and `evidence/` there is the first tester's. The planner's brief says "do not change anything". `part_cut` stands last in the file, so it is the word a weak model follows.
- Smallest fix, in place of "Keep what holds, repair what is half done, do what is missing, and do not repeat":
> Of what this step itself made, keep what holds and repair what is half done. A change you cannot tie to this step may be the person's own or another step's: leave it as it is. Do what is missing, inside the limits this brief sets, and do not repeat
- A project with no version control or another place for results is not misled ("if it has one"; "the places where the request has its results go").

**F3. `assignments.yaml`, `gate_return`: the person's words are lost one step later.** Blocks: no.
- Input: question answered, the answer turn cut, the repeated turn cut too, `next`.
- Run: brief 3 (answer turn) holds the words; brief 4 (`cut`) holds them; brief 5 (`returned`) does not hold them and does not name `questions/`. `sendBack` composes from `r.brief`, and `consumed` counts the answer as handed.
- Older than this commit, but the same loss `handCut` was written to avoid.
- Smallest fix: in `gate_return`, "Read the record first." becomes "Read the record first, the person's answers in its `questions/` included." No code.

**F4. `state.go::doorLine`: after `resume --choice without`, `status` offers to run the finished step again.** Blocks: no.
- Input: the step asked, ended, `next` parked it, the person said go on without an answer.
- Run: `resume` prints "continue: factory free next". `status` right after prints `part_in_flight` with the old brief and "Its chat or its worker is gone: give that brief file again".
- A parked step has ended for certain. A new chat reads only `status` (START.md, Recover the assignment) and may pay for a second run.
- Smallest fix: in `doorLine`, take the in-flight branch only when no `resumed` row stands after the last `stage_start`; otherwise `part_led_continue`. One condition, and one row in `TestStatusNamesTheStepInFlight`.

**F5. `next_test.go`, `next.go::leadOn`: lines that can go.** Blocks: no. See the audit.

**F6. `factory/START.md`, "Every brief goes to a subagent" item.** Blocks: no.
- It lists the replies that do not go back with `said`: "not the one after a return or an answer". The cut hand-out is a third one. An agent led by START.md may pass a second reply, and `writeSaid` replaces the recorded one. The print itself rightly asks for none.
- Smallest fix: "not the one after a return, an answer or a step handed out again". The file is outside the builder's owns; the Lead widens them.

## The dispatch's edges, decided

| Edge | Decision |
|---|---|
| `next` twice, worker busy | handed again, no warning: F1 |
| absent once, twice, thrice | cut hand-out, return, debt (plan: dead end): correct |
| bad file (empty, not JSON, over the bound, a folder), old brief gone | the gate judges at once: correct |
| cut answer turn | answers kept: correct; lost at the return after it: F3 |
| question asked inside a cut hand-out | parks; the answer turn carries no `cut`, so it may be handed again once more (run: attempt 4). Right: otherwise the return would lose the answer. Each round needs a reply, so no loop |
| checker, reply missing | refused with the way on. `status` names `next` first, which refuses once more and names `said`: one extra command, no dead end |
| checker, reply given, no file | handed again, no second reply asked: correct (F6 for START.md) |
| record file of an earlier attempt | the gate judges it; `status` and `part_cut` warn. As ruled, fork F2 (a) |
| `next` died between `gate_return` and the hand-out | the cut row stays last, `returnKept` holds, no second return row: correct (read) |
| begun by 1.1.0; comparison, night | handed again once: correct |

## Readers of a `stage_start` row (siblings)

- `attempt`: counts the cut hand-out, so the return is attempt 3. The number reaches no gate.
- `lastPage`: the cut row stands at the last page; `needSaid` finds the recorded reply.
- `consumed`: reads the first answer turn's row; the cut row carries no `answer` and needs none.
- `hand` (brief number), `returnKept`, `overGate`, `noFlowFirst`, `runnerLed`: unchanged in meaning.
- `dashboard/capture.go::windows`: the cut row closes the window before it and opens one of the same stage; nothing is lost or counted twice (read).

## Size audit

Code +99 against an estimate of 45. The estimate missed the two status helpers, the split of `hand`, and comments.

Can go:
1. `TestBadRecordFileIsReturnedAtOnce`: 21 worlds (7.6 s). `handCut` reads the file by one road for all stages, so the five bodies on `free_execute` are enough: 5 worlds, and the skip condition goes (about 4 lines). Lost: nothing I can name; a wrong name in `ownFile` makes a present file look absent, and the happy walks then break (read, not run).
2. `TestCutCheckerWithNoReply`, the last two lines (a reply, then `next`): the `free_check` row of `TestCutStepIsHandedOnceMore` does the same. Lost: nothing.
3. `next.go::leadOn` compares `j > g` by hand, the test `inFlight` now makes, while the comment on `inFlight` calls itself "the one test". Call `inFlight(rs)` there and drop the two parameters. Lost: nothing.

Stays, with its reason:
- `startRow`: about 5 net lines; without the split `hand` would stand at about 16 against the cyclomatic limit of 15 (my count, not the tool's).
- `ownFile` and `TestEveryGateHasItsRecordFile`: the only guard for a sixth gate.
- `TestCutAfterAQuestion`, both modes; the changed row "debt" with its stage check (F13 of the plan review).

The rest is worth its size: without it a half-done step is told to write its report.

## RULES.md headings touched

- Minimal code: kept, less the three lines above.
- Refusals and doors: kept, but F4 is a door for the wrong state.
- Text shown to a person; Measurement and money: `status` kept, `next` F1.
- Contracts between code and roles; Identity and evidence; Universality: kept (a field and a file's presence are read, never words; the state leaves by `next` or `stop`).
- One action, one way: `leadOn` left out of `inFlight` (audit 3).
- Continuity between stages: `cut` has its reader; an absent file never passes a gate.
- Changing the factory: the commit names its invariants.

## Spot-checks

- Release 1.1.0 (5c285d25) writes the same `stage_start` row without `cut` (git grep in `next.go`).
- No second home of the new kinds: grep `part_cut|part_in_flight|part_led_continue` over `factory`; control: the known site of `part_led_continue` in `free.go` is found.
- The builder's `similar:` and `friction:` lines were not given to me.

## Probe

Through `mutate_once.py --root <clone>`, the clone clean before and after; control run green (39.7 s).
1. `handCut`, the `row["cut"] == true` test dropped -> killed by `TestCutStepIsHandedOnceMore`.
2. `handCut`, a read error treated as absent -> killed by `TestBadRecordFileIsReturnedAtOnce`.
3. `hand`, a cut step asks for a second reply -> killed by `TestCutStepIsHandedOnceMore/free_check`.

## Trail

- Read whole: the diff, the dispatch, the draft, the plan review, `RULES.md`, `free/{entry,feed,record,stub_test}.go`. In part: `next.go` from 60, `run.go` from 20, `state.go` from 130, `ask.go` from 60, `free.go` from 200, `capture.go` 585-700, `gates.go` (diff, grep), the stage briefs, `START.md` (grep).
- Run, in a clone at `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10889IMT-1/r`: `go test -count=1 ./tools/free -run 'CutStep|CutAfter|CutChecker|StatusNames|BadRecord|EveryGate|Debt|Leftovers'`: ok 39.7 s. A throwaway test file of five scenarios (F1, F3, F4, the question in a cut turn, the checker's status), removed after.
- Scans there: `go_checks.py clone`: 0 findings; `size_ratchet.py`, `universality.py`: exit 0.
- Not run: the whole package (the builder's run stands), the dashboard on a cut request, any live agent.

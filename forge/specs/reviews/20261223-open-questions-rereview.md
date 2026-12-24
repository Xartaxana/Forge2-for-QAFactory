verdict: fit_with_fixes

# t-10896IMT: re-review of the fix round of L-614IMT, 4da5e597..7a190d4f

F1 to F9 are fixed on every route. Nothing blocks. Seven small fixes remain for this round; R1 to R3 were tried in my clone and the `free` package stays green (149 s).

- F1: fit -- `ask.go::takerOf` clears the return before the `r.plan == nil` exit. Run on `work` and `answer` with the first pass's return spent, and on `work_checked`: a second `gate_return` comes, then a debt.
- F2: fit -- `run.go::withList`. The words stand once, above the part, at the first hand-out, after an `ask` and in the returned brief, on all three routes.
- F3: fit_with_fixes -- `state.go::waitingNotes`, `gateFinds`: debts are shown at the list on all three routes; R1, R5
- F4: fit_with_fixes -- `next.go::gateHanded`, `run.go::problems`, `listClosed`: `stop` and `without` end `done` with work.json, save.json or answer.md gone; R2, R3
- F5, F6, F7: fit
- F8: fit_with_fixes -- R6
- F9: fit -- invariants are named; the sentence "close always closes" is not true yet (R2)
- tests: fit_with_fixes -- R6
- one road: fit -- stages come from the table and the exit predicate; no stage, project or harness name in the new code
- factory node: fit -- no new node
- VARIETY: fit_with_fixes -- a plan that does not read is named at the list, yet stops the close (R2)
- DUPLICATION AND CONSISTENCY: none found: grepped `holds(`, `readPlan(`, `"line": st.Label`, `DeleteFunc(know` in `free/*.go` (control: `holds(` finds its three users)
- CODE QUALITY: fit_with_fixes -- R7
- class completeness: walked routes work, answer, work_checked; the stage's own file, its evidence and plan.json gone; stop, without, next; a list alone, a list with an ordinary reply, a part reply; first hand-out, ask, return
- probe: three mutants, all killed (Trail)

## Findings (none blocks; fix in the round)

**R1. `state.go::endNotes` -- after an answer turn on work_checked an executor debt prints twice, or prints though it is gone.**
- Input: work.json names `out/none.png`, which is missing; the list; "yes".
- Run: the end print has the line `debt: doing the work: evidence 'out/none.png' ... is not a file here` two times. When the answer turn creates the file, the line still stands once, and is false.
- Cause: the stage is gated a second time and the first pass's rows stay. It was so at 4da5e597 too. At the list a stored and a found debt cannot repeat each other: the waiting stage has no gate row yet.
- Fix: print no debt of a gate when a later `gate` row of the same stage and group exists. Tell it from a debt of `changes` (written before its gate) by the gate row's `problems`. 14 lines as a helper `judgedAgain`; tried, both cases right.

**R2. `free.go::closeList` -- with plan.json gone, `stop` fails on every route.**
- Run: `free: the plan cannot be read after its gate: ... is missing`; the state is then `running` and `next` fails the same way. Only a second `stop` ends it, as `stopped`. On `answer` a gate row is written on the way.
- It does not end as `done` with nothing: `planLeft` reads the plan again and refuses. Not blocking: the file is the factory's own and a way out exists.
- Fix, 3 lines before `unattendedFirst`: `if _, problem := readPlan(s.Project, rec.Dir); problem != "" { return answerAt(s, rec, i, rs[i], "stop", out) }`. Tried: one `stop` ends the request on all three routes.

**R3. `free.go::closeList` -- an ordinary question answered beside the list turns `stop` into a new brief.**
- Input: at the list the last stage's worker runs `free ask`; the person answers question 2, then closes.
- Run: `stop` prints `Brief:` on `work` and `work_checked`. Rare: the worker must outlive `next`.
- Fix, one condition: `q.List` becomes `q.Stage == stage && q.Changes == nil`. Tried: `done`, no brief.

**R4. `state.go::gateFinds` -- the person reads `debt: doing the work: free: the plan cannot be read after its gate: ...`.** R7 removes it: the gates of `work` and `answer` name the missing plan themselves.

**R5. `assignments.yaml`, part_ask_list, item 1 -- `status` now prints `not done:` and `not looked by` at the list, and the text tells the agent to pass on only the `debt` lines and the lines on existing tests.** Fix: name those two there.

**R6. `ask_test.go::TestOpenListOfThePlanner` -- nothing guards F1 on route `answer`.** Moving `r.returned = false` below the `r.plan == nil` exit would bring back half of F1; by reading, no test goes red, since the planner's first pass there spends no return. Fix with no new world: in world "lost" write `answer.md` on `"when": "return"` and expect two `gate_return` rows. That run gives them today.

**R7. `gateFinds` is longer than it needs.** See Size.

## What the fix could have broken

- `status` writes nothing: a hash of every file of the project before and after, on three routes, sound and broken: 0 changed, 8 to 10 ms. `problems`, `newRunner`, `readPlan` and `onboardRefs` hold no writer (read; onboarding has no list).
- `status` fails only where `next` fails too (a broken package table), and after the state, the questions and the debts it could read are printed.
- `listClosed` with `r.returned = true`: after a closed list only the end is left. A partly answered list is not carried, so its answer turn keeps its return. The one honest turn that loses it is R3's ordinary reply after `without`; the result is a debt, never a silent pass.
- `slices.DeleteFunc` in `listPart`: `questionsOf` builds a new slice on each call.
- Both replies in one turn: brief, list with words, part_answer_list, ordinary answer. Right.

## The builder's open points

- plan.json gone: worth the 3 lines (R2).
- `without` after a part reply hands the answer turn: right. The words are taken in and the request ends `done` (run on three routes); only "close" drops them, and its text says so.
- A keep/undo wait shows no debts: right. The answer is not out yet, and the end print follows.
- `ask`, retry and cut of F2: no committed row owed. All use `brief()`, which the return row guards; the cut copies the old brief.
- `status` hash on one route: enough, the code is one.

## Size

104 added confirmed (state 37, run 34, ask 24, next 5, changes 4), 36 removed. What can go:
- `gateFinds`: the `readPlan` block, `st` and the first loop. Use `slices.DeleteFunc` on `know` and the existing `texts(form, know)`: 10 lines less, tried. On work_checked a missing plan is then not named at the list; with R2 nothing depends on it.
- Nothing else by name. `listClosed` is needed in both places (a cut between the gate row and its debts comes back through `overGate`, not `gateHanded`).
- With R1 to R3 added and R7 cut the balance is about +9 lines.

## Trail

- Read whole: both reports, the fix diff, `free/{ask,run,next,state}.go`, `stub_test.go`, `mutate_once.py`. In part: `free.go`, `changes.go`, `gates.go`, `ask_test.go`, `onboard.go`, `assignments.yaml`. RULES.md was not read again: its headings are taken from the first review.
- Clones: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10896IMT-1/{c1,c2}`; probes `zz_rerev_test.go.keep`, output `zz.txt`, `zz-fixed.txt`, tried fixes `fix.py`. The builder's worktree is untouched, its status empty.
- Mutants (`mutate_once.py --root c1 --package tools/free`, control PASS each):
  - `ask.go` `r.returned = false //` -> `_ = 0 //`, TestOpenListAfterAReturnedPass: `ask_test.go:899`, `outcome: killed`
  - `run.go` `range handed {` -> `range handed[:0] {`, TestLostAnswersAreReturned: `ask_test.go:799`, `outcome: killed`
  - `next.go` `r.returned = r.returned || closed` -> `_ = closed`, TestOpenListLaterAndClose: `ask_test.go:774` in both worlds, `outcome: killed`
- F3 has no mutant of mine: the role's limit is three runs. Its red is the builder's run on 4da5e597, `red-final.txt`, `ask_test.go:892: at the list:`.
- 7a190d4f in c1: vet clean; `free` ok 155 s, `rows` ok, `pages_check` ok (two suites side by side). Tree clean after.
- `universality.py --base 4da5e597`: exit 0; four `default:` rows, all of `record-schema.yaml`, a file outside this diff.
- CI: `git ls-remote` shows no branch w/t-10894IMT (control: it shows main), so the ratchets were not read.

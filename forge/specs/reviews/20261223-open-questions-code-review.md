verdict: blocker
failure_class: capability

# t-10895IMT: code review of L-614IMT (the open questions as one list), w/t-10894IMT at 4da5e597

The main road works: one list with the answer, a reply to the executor, a second look by the last stage, no checker again, one path line, `done`. Four defects block, all reproduced. Each fix is small.

- N1, the list: blocker -- F3
- N2, the answer turns: blocker -- F1, F2
- N3, later, close, new chat: blocker -- F4; also F5
- N4, lost answers: blocker -- F1; also F6
- tests: fit_with_fixes -- F8, F9
- one road: fit -- work stage and last stage are found from the table and the exit predicate; no stage, route, project or harness name in the new code
- factory node: fit -- `project differs:` and `free agent:` stand per node in the draft; no harness is named; a chat with no subagents is covered by `part_next_same`
- VARIETY: fit -- a non-string entry is printed as it is, a plan that does not read means no list, an unreadable record file is the gate's own problem; none stops a stage
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F7
- CODE QUALITY: none found: every new function is under 60 lines and 3 levels; no dead branch or unread result
- class completeness: walked routes work_checked, work, answer, answer turned heavier, onboard (read); modes live, night, comparison; at the list: all, part, later, stop, without, a list beside keep or undo; in both answer turns: a cut, a return, an `ask`, a late reply, a dead end with `retry`
- probe: one mutant, survived (F8)

## Findings

### Blocking

**F1. `ask.go::takerOf` -- on `work` and `answer` a cut answer turn closes the request without the person's answer.** Blocks: yes.
- Input: route `work`; the executor was returned once in its first pass; the list; the reply "it is a bug"; the answer turn's agent dies; `next`.
- Run: `... gate_return stage_start waiting resumed stage_start gate debt saved done`. The old verdict stands and nobody read the reply. Route `answer`: the same. With a clean first pass the turn is returned, as the spec asks.
- Cause: `r.returned = false` is set only when the taker is another stage. On these routes it is the same stage, or the function leaves early because `r.plan` is nil, so the return spent in the first pass counts against the new turn.
- Fix: in `takerOf`, set `r.returned = false` as soon as `pend` holds a list, before the `r.plan == nil` exit. Tried in my clone on route `work`: a `gate_return` now comes, and the `TestOpenList*` and `TestLostAnswers*` tests stay green.

**F2. `run.go::withList` -- a brief says "the reply is theirs to all of the list at once" and holds neither the list nor the reply.** Blocks: yes.
- Input: inside the executor's answer turn (a) it runs `free ask` and gets an answer, (b) it is cut and returned, (c) the planner's answer turn ends in a dead end and `retry` is chosen.
- Run: in all three the new brief holds `part_answer_list` and not the words. In (b) the problem line names the `questions/` folder; in (a) and (c) nothing says where the words are.
- A fresh agent must write one `answers` row per question it cannot see. On `work` and `answer` nobody looks after it. This is the rest of plan review F7.
- Fix: in `withList`, for `part_answer_list`, put `partAnswer(q)` of the handed list before the part; in `answerTurn`, leave a list question out of `parts` (keep its number in `r.answers`). It also restores the spec's order: today "This is the list" stands above the list.

**F3. `state.go::waitingNotes` -- the first answer hides the last stage's leftover problems (the builder's own question).** Blocks: yes.
- Yes, the person misses a debt. Input: route `work`, the evidence file of `work.json` missing on both passes.
- Run: neither the list's print nor `status` names it; the print says "The work is finished". Only after `stop` comes `debt: doing the work: evidence 'out/none.png' ... is not a file here`. After "later" that may be never.
- On `work` and `answer` the last stage is the only one, so all its problems are hidden. This is what plan review F3 asked to prevent.
- Fix: in `waitingNotes`, run the waiting stage's gate read-only and print what it finds: `newRunner`, `r.at(stage)`, `r.problems(st, group)`, one `debt:` line per text (about 6 lines, no new field, always current). Also call `leftNotes` when there is no save.json: on `work` the "not done" and "not looked" lines are missing at the list too. Read, not run.

**F4. `free.go::closeList` -- "close" hands out a repair brief when a file has gone since.** Blocks: yes.
- Input: a clean first pass, the list; `out/answer.md` is no longer in the tree (another branch, a clean-up: the print itself says "today or in a month"); `--choice stop`.
- Run: `stop` prints `Brief: .../6-free_final.md`, the state is `resumed`. A second `stop` would end it as cut, with no savers. It is the symptom of plan review F1 by another cause.
- Cause: `closeList` goes through `gate`, which gives the stage its one return.
- Fix: no return for a stage whose own list is carried; the problems become debts and the request closes (about 3 lines, in `gateHanded` where `r.returned` is set). `without` then `next` is covered by the same lines.

### Not blocking, fix in the round

**F5. `ask.go::askedText` -- a part reply, then "close": the print says `reply used: 1 it is a bug`, and nobody used it.** The question stands as open in the same print. Fix: when a question has both `Carried` and `Reply`, print "their words, not taken in:". In `part_ask_list`, "Close it", add: "an answer already passed is not taken in; if they want it taken in, run `next` instead."

**F6. `part_answer_list` -- the rest of the answers, sent while the answer turn runs, is read by nobody on `work` and `answer`.**
- Run: "2 it is a bug" passed during the executor's turn; the request ends `done` and shows it under `reply used`. The `said` print only hints at it ("unless it has had an answer to this question already").
- On work_checked the last stage's brief holds a reply that comes before that brief is made; a later one is lost the same way.
- Fix: one sentence in `part_answer_list` and `part_final_again`: "Before you end, read the list's `questions/<n>.answer.md` once more: a later reply is added there."

**F7. Repeated code.**
- "Does the row's number list hold n" is written three times: `consumed`, `carriedRow`, `listPart`. One helper `holds(row, key, n)`.
- `waitingNotes` repeats the debt line of `endNotes`: call `endNotes`.

**F8. The tests do not guard F1 to F4.** Mutant `st, r.returned = w, false` -> `st = w` survived `TestLostAnswersAreReturned`: no test has a return in the first pass. Fix: one row per blocking finding. F1 fits `TestLostAnswersAreReturned`, F2 the same test (the returned brief holds the person's words), F3 and F4 `TestOpenListLaterAndClose`.

**F9. No invariants are named.** The commit names no invariant of `factory/RULES.md` (Changing the factory). I did not see the builder's report. Fix: the fix commit names those of the draft's section 1.

## The builder's claims

- Vet clean, `free`, `rows`, `pages_check` ok: confirmed in a clone (105 s, 6 s, 3 s). `host_adapter` not run.
- First pass writes no gate row, so debts are not shown: true, F3.
- "F7: cut not tested": by probe, a cut executor turn and a cut last turn are both returned on work_checked, the second with `part_final_again` and the words. `handCut` does not fire, because the first pass's file stands. The holes are F1 and F2.
- No list on onboarding: right, its form has no such field.
- Own wording for plan review F3 and the bug sentence: fit.
- No row for 40 entries: agreed, no branch depends on the count. No row for onboarding: agreed, one early exit; read, not run.
- Plan review fixes: F1, F2, F4, F5, F6, F10, F11, F12, F15, F16 are in the code. F3 and F7 are in part (here F3, F2).

## Size audit

251 non-comment code lines (ask 110, run 81, state 28, free 21, next 9, gates 2), confirmed. Against 130: part of the growth is the plan review's fixes (about 45 lines, my estimate), and `withAsk`, `exitProblems` and `door` are splits for the function bound. No line serves nobody. Cut:
- F7: about 7 lines.
- Tests, weakest first: in `TestNoListNoStop` the rows `[]` (same path as nil) and `comparison` (same predicate as `night`), two worlds.
- The block that decodes, edits and writes the stub script stands twice (`TestOpenListOfThePlanner`, `TestOpenListOnTheWorkRoute`): one helper, about 6 lines.
- Keep the rest: each test guards its own door.
- Text: a brief grows by 552 characters for the executor and 989 for the last stage, plus 217 of `part_ask` in every live brief.

## Headings of factory/RULES.md

- Minimal code: kept.
- Refusals and doors: the exception for this list is written in the rule. Broken at F4: the door "close" does not close.
- Text shown to a person: broken at F3 (the answer and the known problems disagree) and F5.
- Contracts: kept; the trigger is a field and the presence of entries, no wording is read. An entry is put on one line, so it cannot pose as an agent command.
- Identity and evidence: no new state; `waiting` has its exits.
- Delivery and reporting: F3.
- Measurement and money: no live run yet, the draft asks for one.
- Writing factory code: standard library only; no Cyrillic in `factory/`.
- Universality: no new default; the scan prints no row from this diff.
- One action, one way: F7.
- Continuity: `questions_open`, `answers` and the row field `list` each have a producer and a reader. "An unknown never becomes a pass" is broken at F1.
- Changing the factory: F9.

## Trail

- Read whole: the diff `main..HEAD`; the draft; the plan review; RULES.md; `free/{ask,run,next,state,changes,brief,record,stub_test}.go`. In part: `free.go` from line 90, `save.go::answerOwners`, `run_test.go`, `changes_test.go`, `craft-pages.yaml`, `free-stages.yaml`. Not read: the light-factory frame spec, `20261223-cut-step-rereview.md`, `entry.go`.
- Clones: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10895IMT-1/{c,p}`. The builder's worktree was not edited; its status was empty at the end.
- Scenario tests in `p`: `go test ./ -run TestProbe -v` ok 110 s; `-run TestQrobe -v` ok 15 s. Also there: the list answered before keep/undo works; `stop` after the person changed a file closes as `done`.
- Mutant: `python -B forge/tools/mutate_once.py --root <c> --package tools/free --target factory/tools/free/ask.go --old 'st, r.returned = w, false' --new 'st = w' --test TestLostAnswersAreReturned`: control PASS, mutant PASS, `outcome: survived`; tree clean after. Two earlier calls had a wrong `--package` and stopped before any mutant (`outcome: invalid`); with them the limit of three is used up, so no mutant shows a kill.
- Duplicate search over `factory/**/*.go`: `float64(` in `free` gives the three sites of F7; `strings.Join(strings.Fields` gives two one-off uses elsewhere (control: it finds them), no shared helper to reuse.
- CI: no run was found for the branch and `git ls-remote` shows no such branch on origin, (control: it shows `main`), so the ratchets were not read.

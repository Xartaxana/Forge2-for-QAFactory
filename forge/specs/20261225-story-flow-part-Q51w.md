# Story flow, node 5: ruling Q51 as a warning (one return, then the report is taken)

Written by the coordinator of the cloud track bd3b7f8f as a narrow node (`dispatch_skipped`, designer: one behaviour, about 10 code lines), 25.12.2026. Read by a plan critic before the build, because it changes what a gate does (COORDINATOR, Delegation and roles).

## Revision r1 (25.12.2026, fixes applied by the coordinator)

By the plan review `forge/specs/reviews/20261225-story-flow-part-Q51w-plan.md` (t-11084JOR, blocker, failure_class: spec, nine fixes). All nine are entered below. The code blocks of the review's fixes 1, 2 and 3 (`groupDebts`, `owesReturn`, `gateRow`, `wentOn`, the changed lines of `gate`, `overGate` and `story_rows.go::exit`) are part of this spec and are built as the review writes them; the review tried them in a scratch copy. Fix 5 is taken by the review's recommendation: a return that meets a full ceiling ends by the ceiling's own stop. The word and the decision of section 1 are on `origin/main` since f5b1885c (W-818CWD, D-129CWD; L-658EEQ is dropped there).

## 1. Where it comes from

- Ruling Q51 as built on `origin/w/story-flow-q51` (pull request 256, three commits over `w/story-flow`, files `factory/tools/free/story_gate.go` and `story_end_test.go`): at the exit of a story's last stage (`report`), `storyExit` calls `groupsLeft`, which judges every group of every earlier grouped stage by that stage's own rules over the record as it stands now (`stageLeft`, `corrected`, `groupNames`, `withdrawn`). Its lines join the gate's form problems: one return, and a line still there at the second end is a dead end (`storyLeft`: `dead_end` in live mode, `stopped` in comparison mode).
- The owner's word of 25.12.2026 on it, in this session's chat and as the Architect's session passed it (W-818CWD there, not on `origin/main` at ad75c787; the owner confirmed the node in this chat): «это зачем? Что бы агент раньше времени отчёт не написал? Пусть это будет просто предупреждение агенту, работа ему возвращается, но если он второй раз отправляет отчёт, то отчёт принимается (может агент ничего с этой проблемой сделать не может)».
- The Architect's decision D-129CWD (passed by message, not on `origin/main`): (1) one return with the groups and rows named and what the step can do; the report sent again is taken whatever the rows are; no refusal stands. (2) A report taken on the second sending names those groups among what is not proven. (3) Ruling Q62 (L-658EEQ) is dropped whole: nothing of it is built. (4) The record must show whether the warning fired.
- It leans on part T (`forge/specs/20261225-story-flow-part-T.md`, revision r1, built by t-11082JOR): after it a story's gate carries `know []leftover` entries with `debt: true`, `left` writes one `debt` row per such entry when no form problem stands, and `overGate` carries a cut between the gate row and the debt. Node 5 is built on the branch that holds part T and the three commits of `origin/w/story-flow-q51`.

Data premise (how often a needed row goes stale after its group's gate): estimate, not verified. The thin pass keeps no story record in the repository (`grep -rlI '"state": *"stale"' measure/runs/20261225-story-thin` prints nothing, and the same search for `"live"` prints nothing either, so the records are not there to count).

## 2. The change

The judging stays as pull request 256 built it: `groupsLeft`, `stageLeft`, `corrected`, `groupNames`, `withdrawn` keep their bodies but for one constant. Only what follows a line changes.

**N5-a. The lines leave the form problems and become leftovers that end as a debt.** In `factory/tools/free/story_gate.go::storyExit` the block `if st.ID == r.led[len(r.led)-1].ID { ... groupsLeft ... }` is removed. A helper `groupDebts(st)` in `story_gate.go` (review fix 1) returns, for the last led stage, each line of `groupsLeft` as `leftover{problem: line, debt: true}`; `run.go::exitProblems` calls it inside `if st.Story != nil`, after part T's `targetGate`, and appends its result to `know`. The report's own branch of `exitProblems` (`pred == pagescheck.SaveForm`) returns `know` in place of `nil`: without that the lines would vanish in silence.

**N5-a2. One return per line, also after an answer or a retry (review fix 2).** `gate` asks `owesReturn(st, k, form, know)` (in `story_gate.go`) in place of its test of `r.returned`: in a story with no form problem, a debt that an earlier brief of this stage and group was already given back for is not given back again after an answered question list or a `retry`; a line that is new since is given back once. For a free request, and for a story with a form problem, the answer is today's (`!r.returned` and a problem standing). This serves part T's account debt too.

**N5-a3. The gate row says that it was passed with debts (review fix 3).** The gate row of a story passed with debts alone carries `"went_on": true` (`gateRow` in `run.go`). `overGate` then writes the debts from that row's own words (`wentOn`) and computes nothing again, so a cut between the gate row and the debts can never turn a line into a dead end, whatever the package or the record say by then. `story_rows.go::exit` writes the record's `exits` row with the verdict `went_on` for such a gate (the schema has the word). A free request's rows keep every byte. Part S2's "`went_on` is written only from N7 on" is amended for this case.

Invariant of the position: a line of `groupsLeft` is never in `form`, so it can never reach `storyLeft`; a form problem of the report (no `save.json`, a missing verdict, ruling R1 of the seams) still ends as today, alone or beside such lines, and when both stand at the second end the dead end names the form problems only; after `retry` the line is not given back again (N5-a2) and stands as a debt once the form problem is gone. `factory exit check` prints the same lines as the gate's return.

What then happens: the first end of `report` with a line standing is given back once (`giveBack` writes the `gate_return` row with the lines); at the next end the gate row is written with `went_on` and `left` writes one `debt` row per line still standing, each with `stage` `report`; the story goes on to its end as `done`, in live and in comparison mode alike. A line the step put right between the two ends leaves no `debt` row of stage `report`.

**N5-b. The line says what the step can do (review fix 4).** The constant `way` of `stageLeft` becomes:

> `wayOut` + "this step cannot write that group's row. Name the group and what it lacks in the answer among what is not proven, and claim nothing in the verdict that rests on it. If nobody led the group and its check no longer holds, withdraw the check (factory record stale) and this line goes. This line gives the report back once; it does not hold the report a second time"

**N5-c. Comments.** The comments of `groupsLeft`, `storyExit`, `gate` and `left` that speak of a refusal or of "no debt for a story" at the report say what is true now. Ruling R1 of the seams kept every debt away from a story's report; this one debt is the owner's word W-818CWD and stands in the Lead's decisions file.

**How decision D-129CWD's four points are met**

| point | by what |
|---|---|
| 1, one return, then taken | N5-a |
| 2, the taken report names the groups | two carriers, neither a check of the report's text: the return's own line asks the step to name the group among what is not proven (N5-b), and each `debt` row is a `debt:` line of `factory free status` and of the end print, which the leading agent's rule already tells it to pass to the person (`factory/data/craft-pages.yaml::common.command_text`, `part_ask_list`). A step that ignores the line still leaves the `debt` line; nothing reads the answer file to enforce it, by W-818CWD ("the report is taken") |
| 3, Q62 dropped | nothing is built; `forge/specs/20261225-story-flow-part-Q62.md` stays as history; closing L-658EEQ is the Architect's, whose decision record it follows |
| 4, the record shows it | in the request's rows: a `gate_return` row with `stage` `report` whose `problems` hold the lines (the warning fired), the report's `gate` row with `went_on` and `debt` rows with `stage` `report` (it still stood when the report was taken); in the story's record the last `exits` row says `went_on`. One new field on the gate row, no new row kind or file |

## 3. Tests (`factory/tools/free/story_end_test.go`, rewritten in place; no new file)

The tests that assert the refusal's dead end are changed, not kept beside new ones.

Wherever a count of `debt` rows is asserted it is of the rows with `stage` `report`: a clean story of this fixture already holds one debt of stage `sources` (no version control).

- N5-1 `TestStoryEndReadsEveryGroup` (three cases as today): the story ends `done`; one `gate_return` row; at least one `debt` row of stage `report` whose `line` holds the stage's label with the group and the word `findings`, and `FND-1` in the case `stale`; the last `exits` row of the record says `went_on`; `factory exit check` at the report still prints the gate's line; `factory free status` prints a `debt:` line. The tail "the row given back, `retry`, done" is removed.
- N5-1b one case more in N5-1's table: live mode, the report leaves one entry in `questions_open`, the person answers: one `gate_return` row in all, `done`, the debt row of stage `report`.
- N5-2 input D (a group never led): the report step withdraws `CHK-3` after the return: `done`, one `gate_return` row, no `debt` row of stage `report`.
- N5-3 one case of N5-1 in comparison mode (`inMode(t, rec, "comparison")`): `done`, never `stopped`.
- N5-4 `TestStoryEndAfterAChangeAtReds`: the two cases that named a refusal ("the correction withdrawn", "D: a group never led") end `done` with a `debt` line holding the same parts; the field `retry` and its tail are removed. Cases A and C stay.
- N5-5 `TestStoryEndWithARowMadeTheEmptyWord` and `TestStoryStopAtACeiling`: unchanged and green.
- N5-6 a report with a form problem of its own (no verdict) beside a group's line, twice: `dead_end` as today, its `why` names the form problem; after `retry` and the verdict written the story ends `done` with the group's `debt` row, and `gate_return` stays 1 in all.
- N5-7 a `next` cut after the gate row and before the debt (the rows end at the report's `gate` row holding a group's line, its words after "way out:" altered in the row): the next `next` writes the `debt` rows of stage `report` once, in the row's own words, and ends `done`; a third call writes none.

- N5-8 (fix 2 of the code review of part T, `forge/specs/reviews/20261225-story-flow-part-T-code.md`): in `story_gate_test.go::TestStoryAccountDebt`, after `product` misses its account twice and the story goes on, the record's `exits` row of `product` says `went_on`, not `stopped`. The first half of that test stays as it is.

Row ids: part T's first three stages now write `findings` rows of their own (the list and the accounts), so the ids the Q51 tests name by hand have moved (`FND-1` of group `a` is `FND-4` after part T: `TestStoryEndReadsEveryGroup/stale` is red on the plain merge for that reason alone, and `TestStoryEndAfterAChangeAtReds` revises `FND-1`, which is now the list's row). The tests find a group's row by its stage and group, or name the id that is true now; no test revises or withdraws the list's row by accident.

If rows must go, weakest first: the `status` line of N5-1, then the second debt case of N5-4.

## 4. Edges

| edge | what happens | invariant |
|---|---|---|
| no line at the report | as before pull request 256: no return, no row | a clean story pays nothing |
| a line at the first end only | one return, no `debt` | the warning is one return |
| a line at both ends | `debt` row per line, `done` | no story is left without a way to done (D-129CWD 1) |
| many lines (several groups, several rows) | one `debt` row each | each is named to the person |
| a form problem of the report at both ends | `dead_end` / `stopped`, as today | R1 of the seams for the report's own file |
| the record cannot be read in `groupsLeft` | the error is returned, as today | no silent pass over an unreadable record |
| a story with no grouped stage, or a free request | `groupsLeft` finds nothing / is not called | the free route is byte-equal |
| comparison mode | the same as live | a run of the pass is not stopped by a line; a ceiling still can |
| the return meets a full ceiling | the ceiling's own stop, as for any return: a question in live (`go_on` hands the report once more, then it is taken), `stopped` in comparison | the reason is the ceiling, never the line |
| an answered question list or a `retry` after the return | no second return for the same line; a new line is given back once | D-129CWD 1: sent again, the report is taken |
| a cut between the gate row and the debts, the line's words changed since | the debts are written from the gate row's own words | a line never becomes a dead end |

## 5. Owns, estimate, not built

owns: `factory/tools/free/story_gate.go`, `factory/tools/free/run.go`, `factory/tools/free/story_rows.go`, `factory/tools/free/story_end_test.go`, `factory/tools/free/story_gate_test.go` (N5-8 only). Estimate: 45 nonblank code lines changed or added (review fix 8); the tests shrink by the two `retry` tails and grow by about 35 lines.

What part T's code must keep (its code review): `know` as `exitProblems` returns it is appended to, never replaced; form problems come first in `left`; the story condition in `overGate` stays; the first half of `TestStoryAccountDebt` stays green.

Not built: ruling Q62; any check of the report's text; a new row kind; a change of `factory/data/assignments.yaml` (the return's line carries the words); the safety block, the change check and the free request's report.

## 6. The three questions and `factory/RULES.md`

- What if the project does it otherwise: nothing here knows a project's form; the groups, rules and labels are the story's own rows.
- Not worse than the free agent: the free route ends with a `debt` line for what its gates found and could not have put right; a story now ends the same way instead of a stop a step cannot leave. Cost: at most one more hand of the report stage per story, only when a line stands.
- Outside a flow: `factory exit check` prints the same lines to any agent that asks.
- Minimal code: about 45 lines; the mechanism (`leftover`, `debt`, `left`, `overGate`) is part T's and the free route's.
- Refusals and doors: the refusal is removed; the line names what the step can do and that the second end is taken.
- One action, one way: one `debt` writer, one return.
- Every choice has an otherwise: section 4.
- Harness: nothing here reads a harness; rows, record and the printed line are the same on one no package file names. Variety walk: axis 11 (groups): any group word is kept as written; the other axes are untouched. Invariants: AR-9 (the line names a door the step has), AR-25 (the report has a move in every state), AR-27 (the debt is reported by name). The change overrides the invariant of seams Q51 ("a story does not reach `done` while ...") by W-818CWD; the comments that cite Q51 say so.

## 7. Not proven

No stage was run on a stand. Open until the repeated thin pass: whether the report step, given the line, names the group among what is not proven; whether the leading agent passes the `debt` line on; how often the warning fires at all (no record of the thin pass is in the repository to count from).

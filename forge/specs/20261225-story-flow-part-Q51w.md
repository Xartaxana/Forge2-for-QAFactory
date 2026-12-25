# Story flow, node 5: ruling Q51 as a warning (one return, then the report is taken)

Written by the coordinator of the cloud track bd3b7f8f as a narrow node (`dispatch_skipped`, designer: one behaviour, about 10 code lines), 25.12.2026. Read by a plan critic before the build, because it changes what a gate does (COORDINATOR, Delegation and roles).

## 1. Where it comes from

- Ruling Q51 as built on `origin/w/story-flow-q51` (pull request 256, three commits over `w/story-flow`, files `factory/tools/free/story_gate.go` and `story_end_test.go`): at the exit of a story's last stage (`report`), `storyExit` calls `groupsLeft`, which judges every group of every earlier grouped stage by that stage's own rules over the record as it stands now (`stageLeft`, `corrected`, `groupNames`, `withdrawn`). Its lines join the gate's form problems: one return, and a line still there at the second end is a dead end (`storyLeft`: `dead_end` in live mode, `stopped` in comparison mode).
- The owner's word of 25.12.2026 on it, in this session's chat and as the Architect's session passed it (W-818CWD there, not on `origin/main` at ad75c787; the owner confirmed the node in this chat): «это зачем? Что бы агент раньше времени отчёт не написал? Пусть это будет просто предупреждение агенту, работа ему возвращается, но если он второй раз отправляет отчёт, то отчёт принимается (может агент ничего с этой проблемой сделать не может)».
- The Architect's decision D-129CWD (passed by message, not on `origin/main`): (1) one return with the groups and rows named and what the step can do; the report sent again is taken whatever the rows are; no refusal stands. (2) A report taken on the second sending names those groups among what is not proven. (3) Ruling Q62 (L-658EEQ) is dropped whole: nothing of it is built. (4) The record must show whether the warning fired.
- It leans on part T (`forge/specs/20261225-story-flow-part-T.md`, revision r1, built by t-11082JOR): after it a story's gate carries `know []leftover` entries with `debt: true`, `left` writes one `debt` row per such entry when no form problem stands, and `overGate` carries a cut between the gate row and the debt. Node 5 is built on the branch that holds part T and the three commits of `origin/w/story-flow-q51`.

Data premise (how often a needed row goes stale after its group's gate): estimate, not verified. The thin pass keeps no story record in the repository (`grep -rlI '"state": *"stale"' measure/runs/20261225-story-thin` prints nothing, and the same search for `"live"` prints nothing either, so the records are not there to count).

## 2. The change

The judging stays as pull request 256 built it: `groupsLeft`, `stageLeft`, `corrected`, `groupNames`, `withdrawn` keep their bodies but for one constant. Only what follows a line changes.

**N5-a. The lines leave the form problems and become leftovers that end as a debt.** In `factory/tools/free/story_gate.go::storyExit` the block `if st.ID == r.led[len(r.led)-1].ID { ... groupsLeft ... }` is removed. The same call moves to the place where part T joins `targetGate`'s leftovers to `know` (in `run.go::exitProblems`, inside `if st.Story != nil`, or inside one helper of `story_gate.go` that returns both; the builder takes the form that keeps `exitProblems` under the complexity bound): for the last led stage each line of `groupsLeft` is appended as `leftover{problem: line, debt: true}`.

Invariant of the position: a line of `groupsLeft` is never in `form`, so it can never reach `storyLeft`; a form problem of the report (no `save.json`, a missing verdict, ruling R1 of the seams) still ends as today, alone or beside such lines, and when both stand at the second end the dead end names the form problems only and the lines are judged anew after `retry`. `factory exit check` prints the same lines as the gate's return (they come from the one `problems` call).

What then happens, with no further code (the road part T opens): the first end of `report` with a line standing is given back once (`giveBack` writes the `gate_return` row with the lines); at the second end the gate row is written and `left` writes one `debt` row per line still standing, each with `stage` `report` and the line (`debtLine`); the story goes on to its end as `done`, in live and in comparison mode alike. A line the step put right between the two ends leaves no `debt` row.

**N5-b. The line says what the step can do.** The constant `way` of `stageLeft` becomes:

> `wayOut` + "this step cannot write that group's row. Name the group in your answer among what is not proven, so the verdict does not claim it; a check that no longer holds you can withdraw: factory record stale. Then end again: the report is taken as it stands"

**N5-c. Comments.** The comments of `groupsLeft`, `storyExit`, `gate` and `left` that speak of a refusal or of "no debt for a story" at the report say what is true now. Ruling R1 of the seams kept every debt away from a story's report; this one debt is the owner's word W-818CWD and stands in the Lead's decisions file.

**How decision D-129CWD's four points are met**

| point | by what |
|---|---|
| 1, one return, then taken | N5-a |
| 2, the taken report names the groups | two carriers, neither a check of the report's text: the return's own line asks the step to name the group among what is not proven (N5-b), and each `debt` row is a `debt:` line of `factory free status` and of the end print, which the leading agent's rule already tells it to pass to the person (`factory/data/craft-pages.yaml::common.command_text`, `part_ask_list`). A step that ignores the line still leaves the `debt` line; nothing reads the answer file to enforce it, by W-818CWD ("the report is taken") |
| 3, Q62 dropped | nothing is built; `forge/specs/20261225-story-flow-part-Q62.md` stays as history; closing L-658EEQ is the Architect's, whose decision record it follows |
| 4, the record shows it | in the request's rows: a `gate_return` row with `stage` `report` whose `problems` hold the lines (the warning fired), and `debt` rows with `stage` `report` (it still stood when the report was taken). No new row kind, field or file |

## 3. Tests (`factory/tools/free/story_end_test.go`, rewritten in place; no new file)

The tests that assert the refusal's dead end are changed, not kept beside new ones.

- N5-1 `TestStoryEndReadsEveryGroup` (three cases as today): the story ends `done`; one `gate_return` row; at least one `debt` row whose `line` holds the stage's label with the group and the word `findings`, and `FND-1` in the case `stale`; `factory exit check` at the report still prints the gate's line; `factory free status` prints a `debt:` line. The tail "the row given back, `retry`, done" is removed.
- N5-2 one case more in N5-1: the group's row is given back between the return and the second end: `done`, one `gate_return` row, no `debt` row.
- N5-3 one case of N5-1 in comparison mode (`inMode(t, rec, "night")`): `done`, never `stopped`.
- N5-4 `TestStoryEndAfterAChangeAtReds`: the two cases that named a refusal ("the correction withdrawn", "D: a group never led") end `done` with a `debt` line holding the same parts; the field `retry` and its tail are removed. Cases A and C stay.
- N5-5 `TestStoryEndWithARowMadeTheEmptyWord` and `TestStoryStopAtACeiling`: unchanged and green.
- N5-6 a report with a form problem of its own (no verdict) beside a group's line, twice: `dead_end` as today, its `why` names the form problem; after `retry` and the verdict written the story ends `done` with the group's `debt` row.
- N5-7 a `next` cut after the gate row and before the debt (the rows end at the report's `gate` row holding a group's line): the next `next` writes the `debt` rows once and ends `done`; a third call writes none.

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
| comparison mode | the same as live | a run of the pass is not stopped by a warning |

## 5. Owns, estimate, not built

owns: `factory/tools/free/story_gate.go`, `factory/tools/free/run.go`, `factory/tools/free/story_end_test.go`. Estimate: 10 nonblank code lines changed or added; the tests shrink by the two `retry` tails and grow by four cases.

Not built: ruling Q62; any check of the report's text; a new row kind; a change of `factory/data/assignments.yaml` (the return's line carries the words); the safety block, the change check and the free request's report.

## 6. The three questions and `factory/RULES.md`

- What if the project does it otherwise: nothing here knows a project's form; the groups, rules and labels are the story's own rows.
- Not worse than the free agent: the free route ends with a `debt` line for what its gates found and could not have put right; a story now ends the same way instead of a stop a step cannot leave. Cost: at most one more hand of the report stage per story, only when a line stands.
- Outside a flow: `factory exit check` prints the same lines to any agent that asks.
- Minimal code: about 10 lines; the mechanism (`leftover`, `debt`, `left`, `overGate`) is part T's and the free route's.
- Refusals and doors: the refusal is removed; the line names what the step can do and that the second end is taken.
- One action, one way: one `debt` writer, one return.
- Every choice has an otherwise: section 4.

## 7. Not proven

No stage was run on a stand. Open until the repeated thin pass: whether the report step, given the line, names the group among what is not proven; whether the leading agent passes the `debt` line on; how often the warning fires at all (no record of the thin pass is in the repository to count from).

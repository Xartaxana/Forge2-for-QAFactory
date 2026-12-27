# Story on the request's road, part A: the road, code and data (27.12.2026)

Card L-698CWD, dispatch t-11170JHC. Intent: `forge/specs/20261227-story-on-request-road-plan.md` (v4). Seams: `forge/specs/20261227-story-road-seams.md` (S0 to S13), binding. Fixed after both critics (S13). Read from `main` at 097afe91, designed against its state after part D (`forge/specs/20261227-free-request-defects-brief.md`); where D changes a function named here, its form stays and this part changes only what is said. Paths without a folder are under `factory/tools/free/`.

designer: this file. manifest-skip: none. Joined with part B by the Lead (seams file, S11): where the two drafts met, both now say the same.

## 1. The shape

**One idea carries the part: the runner's table becomes the request's own walk, and the runner's `Plan` is filled from the row and the record when no planner ran.** `runner.table` holds only the rows of the request's flow, so every "first row" and "last row" keeps its meaning. `onboardPlan` already does so for the onboarding, so the loops over `r.plan` stay as they are. New machinery is three things: portions, a stop, a return after the check.

Walk of a story: `free start --flow story` (`start` row with `"flow":"story"`) -> `story_sources`: portion, gate, one return for form, stop (`waiting`), gate row -> `story_plan`, the same -> `story_test`: portion, `said --page 1`, next portion, gate -> `story_check`: the second tester with his gate, then the critic -> findings that go back: a `check_return` row and `story_test` once more with its gate -> `story_report` and the free request's own end.

**Variety walk** (axes of the frame spec): 1, 2, 3, 4, 5, 7, 10: not touched, no value of theirs is read. 6 (where results go): the places come from the record's `delivery`, a role's or the person's word; the code holds no place. 8 (harness): the walk is the free request's, led by `next`; no profile is read, so an unknown harness works the same. 9 (stops and questions): touched, sections 5 and 9, and fork F1. 11 (requirement groups): not read by code; one tester. 12 (craft kinds): core pages are data of the row, added pages are the planner's. 13 (onboarding first): the same refusal, section 2.

**Invariants touched** (`factory/RULES.md`), each with its check:

| invariant | what keeps it here | change check in the DoD |
|---|---|---|
| One action, one way, everywhere | one table, one walk, one feed of pages, one question road; `planOf` is the one reader of "what this request planned" | A2: the calls of the free function `readPlan(` left outside `gates.go` are four: `planOf`, `runner.readPlan`, `leftNotes` and T1's own in `exitProblems` |
| Refusals and doors | every new refusal below names its command | A1 to A4: the refusal rows of the tests |
| Every choice has an otherwise | section 9 | the critic |
| Continuity between stages | each new key and row has its reader in section 2 or 6; an unread record is never a pass | A2, row "record unreadable" |
| Closed variety lives in data | pages, moments, checkers, stops and the flow's word are rows | A1; A2: a search for `"story` in non-test Go of `factory/tools/free` finds none |
| Every form is a default | the stop, the places and the added pages follow the person's word | A3 |

**Checks this part adds, owner and class.** The table's shape: data, `shape`. A portion's reply is there before the next: data, `presence`. A stop passes only on `go_on`: intent (the person). Whether a finding goes back: judgment (the checker), code reads his field. Nothing here judges content.

**Direction of error.** Two functions take a heavier role. `optionOffered` now also lets a stop pass, so an error there would skip the person: an option passes a stop only when the question holds `stop: true` and offered it; words never do. `exitChanges` reads the story's places: an unread record or a place with no path names nothing, so everything is asked. Adversarial inputs: a words file holding `option: go_on` (refused today by `saidWrite`, kept for a stop); `go_on` followed by words before `next` (goes back to the step); a `delivery` path `**`, `.` or outside the project (`madeHere` refuses through `opened.Refuse`); a finding whose field holds an unknown word (goes back).

## 2. The rows (`factory/data/free-stages.yaml`, reader `factory/tools/rows/free_stages.go`)

```
"flows": ["story"],
{"id":"story_sources","label":"sources and understanding","runs_on":["story"],"exit":"T6",
 "core":[{"moment":"sources_start","pages":[...]}],
 "stop":["sources","understanding","requirements","assumptions"]},
{"id":"story_plan","label":"the check plan","runs_on":["story"],"exit":"T6",
 "core":[{"moment":"plan_start","pages":[...]}], "stop":["checks","assumptions","added_pages","delivery","findings"]},
{"id":"story_test","label":"testing","runs_on":["story"],"exit":"T6",
 "core":[{"moment":"test_start","pages":[...]},{"moment":"first_run","pages":["red-analysis"]},{"moment":"first_bug","pages":["bug"]}]},
{"id":"story_check","label":"checking","runs_on":["story"],"exit":"T6","back":"story_test",
 "checkers":[{"id":"second_tester","label":"the second tester","core":[...]},{"id":"critic","label":"the critic","core":[...]}]},
{"id":"story_report","label":"the report","runs_on":["story"],"exit":"T4","core":[{"moment":"report_start","pages":[...]}]}
```

The page lists and the cut into moments are part C's; `asks` (left out of the sample) and the rule `T6` are part B, section 7. The five rows and `flows` land in the shipped table only in node A6, together with the performer rows and the rule: `walk_check_test.go` refuses a stage with no performer row or no rule.

| key | where | absent | reader | refused (the message names file, row, reason, as today) |
|---|---|---|---|---|
| `flows` (top level) | list of words a request is started by | no flow but the request's own | `FreeStages`: the word of a row's `runs_on` that is in `flows` becomes `FreeStage.Flow` | a word that is no identifier, or is in the first row's `runs_on` (a misspelt one fails at its row) |
| `core` | a row with `Flow` | see right | `runner.parts`, `storyPlan` | on a row with no flow; empty; a portion with no `pages`; a moment that is no identifier or repeats in the whole table; a flow row with neither `core` nor `checkers`, or both |
| `checkers` | a row with `Flow` | one performer | `parts`, `storyPlan`; the reader sets `GroupsMax = len(checkers)`, so `stageGroups`, `afterGate` and `roleOf`'s role stay as they are | fewer than one; an entry with no `label` or `core`, or whose `id` is no identifier or repeats in the row (its text is found by the `id`); a second row with `checkers` in one flow (replies and pages are kept by the checker's number alone) |
| `stop` | a row with `Flow` | no stop | `openStop` | empty; a word that is no identifier; beside `checkers` (a stop is the step's, not a checker's) |
| `asks` | a row with `Flow`, or an entry of `checkers` | nothing of the record is asked | `storyAsks` (part B) | empty; a word that is neither an identifier nor `filled:` with an identifier after it; on a row with no flow |
| `back` | a row with `checkers` | no return after the check | `checkReturn` | an id that is no earlier row of the same flow |

Go: `type Portion struct{Moment string; Pages []string}`, `type Checker struct{ID, Label string; Core []Portion; Asks []string}`; `FreeStage` gains `Flow string; Core []Portion; Checkers []Checker; Stop, Asks []string; Back string`. A row's words are either all from the first row's list or exactly one word of `flows`; a mix is refused, so a misspelt route word is refused as today. `test_page`, `view_page`, `onboarding`, `questions_max`, `page` and `groups_max` are refused on a flow row (a step is handed to one performer, and the checkers' number is theirs). In a file with no `flows` every accepted and refused input of today stays so.

New functions, and what gets worse without each: `flowRowProblem(row, seen, flows)`: a wrong row would surface in a paid run as an empty brief. `Walk(table []FreeStage, flow string) []FreeStage` (rows whose `Flow` equals the word, in order): without it every positional read needs its own condition. `Flows(table) []string`: the refusal of an unknown word could not name the known ones.

### Every positional read of the table

Found by a Grep over `factory/**/*.go` for `table[0]`, `raw[0]`, `len(table)-1`, `len(raw)-1`, `routeSets`, `roleOf`, `freeTable(`, `FreeStages(In)(`; the same run gave the known reads of `free_stages.go`, its positive control.

| read | today | new form |
|---|---|---|
| `rows/free_stages.go::FreeStages` `raw[0].RunsOn`, `i==0`, `i==len-1` | first row holds the planner's routes; onboarding is neither first nor last | the first row of the file stays the planner's (a flow row in first place is refused); "last" is the last row with no flow |
| `run.go::newRunner` `freeTable` | whole table | `Walk(table, flowOf(rs))`; an empty walk is refused, section 9 |
| `run.go::stages` `i==0 && r.onboard` | the planner is skipped | unchanged: a flow's first row runs (`onboard` is false) |
| `run.go::stageGroups` `i==0` -> `readPlan`, `doubtOnce`; `planBefore` | after the planner | only when a planner ran: `!r.noPlan` (new field, true for the onboarding and for a flow; replaces `r.onboard` in `planBefore`, `stageGroups` and `readPlan`) |
| `run.go::doubtOnce` `table[0].ID` | the planner's gate | not reached with `noPlan` |
| `run.go::afterGate`, `listPart`, `reopened`, `next.go::handOut` last row | the final stage | unchanged over the walk: `story_report` is last |
| `brief.go::roleOf`, `planner`, `slots` | role by place; `slots` reads the whole table itself | a flow row goes to `flowSlots` (`runner.brief`, when `st.Flow != ""`); `slots` reads `Walk(table, "")`: with the story's rows behind it `free_final` is not the table's last row, and every free request with checkers would fail at its last brief |
| `next.go::knowledgeCounts` `r.table[0]` (part D's code) | the planner's step | nil when `r.noPlan` |
| `feed.go::saidHeader` last row's id | row `part_said_header` of `free_final` | the walk's last id; "for part C": the row for `story_report` |
| `gates.go::routeSets`, `checkPlan` | first row's routes | only T1 calls them; they get `r.table`, the free walk |
| `save.go::ran`, `gather` `table[0]` | the planner's list | unchanged: a flow's `Plan` has no `Learned`, its `save.json` is the last list |
| `ask.go::questionCap`, `onboard.go::onboardRow` | found by its key, not by place | unchanged |
| `state.go::stepLine`, `entry.go::standsAt`, `ceiling.go::doneSteps` | by id | unchanged: the whole table or the walk both name it |
| `dashboard/numbers.go::route` `table[0].RunsOn` | the plan's word | node A5 |
| `rows/walk_check_test.go` `free[0].TestPage` | first row | unchanged: the planner stays first |
| `collect/pack.go::ownWords` | every id and route word | unchanged, takes the new ones; moments are not in the pack |

## 3. The start

`free.go`: `start` takes the flag `flow` (a value); `Usage` gains `[--flow <word>]`, the option word `go_on` and the form `said --task <id> --page <p> --file <file>`. `opening` gains `flow`. In `start`, before `startRequest` reads the request file: with `--flow` the word must be one of `rows.Flows(freeTable)`, else a refusal: `free: --flow "x" is no flow of this package (known: story); without --flow the request is an ordinary one`. `--flow` beside `--onboard` is a usage refusal: the onboarding has its own walk. `startRequest` keeps its refusal for a project not got to know; its last words become "start this request again with the same request file and the same flags" (`onboard.go`, one line).

`startRecord`: after `Open` and before the `start` row, a flow calls `record.Init` (part B); an error ends the start as an error of `Open` does. The row gets `"flow": as.flow`; with no flag there is no field. `flowOf(rs) string` reads it, "" for none: the one reader, used by `newRunner` and `planOf`. `sayFront`, `sayNoGit`, `ledContinue`, the held start and the reminder are the free request's.

## 4. In place of `Plan`, and the portions (new file `flow.go`)

**`planOf(s, rec, rs) (Plan, string)`**: with no flow it is `readPlan`; for a flow it is `storyPlan`. The fields for a flow: `Route` the flow's word; `TestsProduct` true (a flow tests the product; the brief's `runs` slot reads it); `ExecutorPages` every core and added page of the rows without checkers, `Checks[k].Pages` the core and added pages of checker k+1, both without repeats (`save.go::pathLine` counts handed pages from them); `Targets` from the live rows of `targets` (`name`, `weight`), `TargetsSet` true; `Outputs` the `path` of every live `delivery` row that has one. All other fields stay zero. An unread record is the second result: `the story's record cannot be read (<cause>); see: factory record load --task <id>; to end the request: factory free resume --task <id> --choice stop`. `next` builds its runner before `endWaiting`, so such a record refuses with nothing written and the wait still open; `closeList` takes it for no plan: a plain stop, no gate and no saver.

| who asks the `Plan` | for | after this part |
|---|---|---|
| `runner.readPlan`, `stages`, `stageGroups`, `lastPage`, `handOut`, `lastOnRoute` | route, number of checkers | `newRunner` sets `r.plan` through `storyPlan`, `r.noPlan` true; `readPlan` returns nil at once |
| `changes.go::exitChanges` | the request's own output places (L-693CWD) | `planOf`: `delivery` stands where `outputs` stood; `madeHere` is unchanged |
| `free.go::closeList` | is there a plan to end over | `planOf` |
| `next.go::said` | the checkers' pages | a `runner` and its `parts` |
| `save.go::ran`, `pathLine`, `planFacts` | route, handed pages, learned | `r.plan` |
| `state.go::handed` | knowledge rows handed | prints nothing for a flow (no planner's gate, D point 6) |
| `state.go::leftNotes` | targets nobody looked at | keeps `readPlan`, so a story prints none: the end print names the record; the account of looks is the report's |
| `gates.go` (T1 to T3) | form of `plan.json` | not run for a flow; `T4` reads `save.json` alone |
| `brief.go::slots`, `executor`, `checker`, `final`, `scope` | their slots | `flowSlots` |

**`r.parts(st, k) []rows.Portion`**, the one reader of what a step is handed in turns. A flow row: `st.Core`, or `st.Checkers[k-1].Core` for k > 0, with the pages of `added_pages` for this step (and checker) appended to the first portion; a page the portions hold already is not added twice. A checker of the free request: one portion a page, `Moment` and `Pages` both that page, so its briefs, headers and commands stay byte for byte. Any other stage: none.

`gateHanded`, `handPage`, `pageText`, `lastPage`, `needSaid`, `saidPages`, `writeSaid` take their count and names from `parts` in place of `Checks[k-1].Pages` (D's shared bounds check gets the portions; for a flow its refusal names the record, not `plan.json`). `gateHanded`: for a checker of the free request the block of reply and next page runs as today, whatever `parts` holds, so a shrunk plan is refused as today. For a flow row it runs only while the page in flight is not the last part: the reply is needed, then the next part is handed. The reply to a step's last part is not asked for: nobody reads it. One performer's replies stand in `checks/<step id>.said.md`, a checker's in `checks/<k>.said.md` as today: `saidFile(st, k)`.

`said`: `--page <p> --file <f>` with no `--checker` is the reply of the step in flight; on a step with no portions it is refused as today ("name --question, or --checker and --page"). `saidCommand` prints that form for k = 0. `hand` prints its "Before that, give the reply" line under the same condition, never at a return, an answer turn or a cut. `handOut` checks all replies before the last brief of a free request alone: a flow's next part is not handed without them.

**Text of a portion.** The first stands in the brief's slot `core`: each page under `### Page <id>`, whole. A later one is composed by `pageText`: for a flow row the brief, the replies so far, then the row `moment` of the portion's id with `n`, `of`, `pages` (the texts), `task`, `id`, `task_id`. `seen`, the portions already handed, is read from the rows (the highest `page` of this step's and checker's `stage_start` rows, 0 for none), so every later turn has it with nothing to set; when it is above 0 the slot `core` holds, in place of the texts, the names of the files of those pages (`<task>/pages/<id>.md`): the subagent that lives has read them, a fresh one opens them. Without this each later brief of the tester loads his first portion once more.

**The row in `stages.jsonl`**: `stage_start` with `page` (the portion's number, as a checker's page), and for a flow `moment` and `of`. `status` in the middle: `stepLine` adds ` (part <page> of <of>)` to the step's name when `of` is above 1; the free request's rows have no `of`, its print does not change.

**The text of a flow row** is the `performer` row of the step's id, of a step with checkers the row of the checker's `id` (`runner.brief`; C-F2). **`flowSlots(st, k)`** fills: `request`, `task`, `task_id`, `language`, `aim` (the row `part_aim`; node A6 fills it in `fill.shared`, for a row that names it, as `need` is, so a story and a free request take it from one place, D-161CWD), `knowledge` (`fill.knowledge` as for an executor: the project's rows and the pointer to the whole copy), `minutes`, `core`, `form` (part B's `Schema.Form(step)`), `said` (every question asked so far with its reply or why it has none: the piece of `final` split out as `fill.questions()`, which counts `held` as today), `targets` (one line a target: name, weight), and the shared `runs` and `need`. A slot a row does not name is dropped, a slot named and unknown is an error, by the check of `slots`. What a performer reads of the record he reads with `factory record load`; the brief carries no rows.

**The gate.** In `exitProblems`: for any row, or checker's entry, with `asks` the lines of part B's `r.storyAsks(st, k)` are added after the row's own form (`T4` at the last step, none at the others). `predicate` takes a rule whose predicate is not in `Gates` when the row, or each of its checkers, has `asks`. `ownFile` has no entry for such a predicate: `handCut` and `takenProblems` return nil when the entry is empty. A story step cut before it wrote anything therefore spends its one return on the gate's lines; `status` names the brief to hand again before that. After a return, leftovers become `debt` rows as for any stage.

Worse without: `planOf` (each reader learns two worlds alone), `parts` (a second feed), `flowSlots` (role code by place would take the first step for a planner), `form` (each brief repeats the record's fields and drifts).

Harness that cannot reach a living subagent: `part_next_same` leads to a fresh one as today; it gets the brief, the page files by name, the replies and the new portion whole, and goes on from the record.

## 5. The stops (new file `stop.go`, edits in `ask.go`)

A stop is `questions/<n>.json` with `"stop": true`, `"options": ["go_on"]` and `"shown"` (the ids of every live row of the stop's sections: consent holds for the whole). `Q` gains `Stop bool`, `Shown []string`, and `passed()`: the last reply is `option: go_on`.

**`openStop(st, form []string) error`**, called by `gate` after the one return and before `openList`. Nothing when the row has no `stop`, or when the stage's last stop is carried, open, holds words not handed on yet, or is passed **and what it showed still stands**: none of its `Shown` rows was replaced or ended, and no row was added in the stop's sections but in `sources` (an answer taken in is a `sources` row; alone it changes nothing they agreed to). Else it writes the question. Text: the row `part_stop` of the step, slots `shown`, `problems`, `record`, `task`, `task_id`:

- `shown`: for each section of the row's `stop`, its name, then its live rows, one a line, through B's `Line(row)`; at a repeat only the rows whose id no earlier stop of this step showed (a corrected row has a new id), under the row's line for "changed since", then the line that the rest stands as shown. A shown row that was ended and not replaced is named by id with its `why`.
- `problems`: form lines still open after the return, or "".
- the record's path, so that the person can open the whole.

The step's own blocking questions (`factory free ask`) stand beside it: at a row with a stop, `gateHanded` leaves out its first `asked` while a question of the step is open, so the form is judged first and `asked` inside `gate` then parks the step with the stop and every open question in one message (`askText` prints them all). S8 asks for one message; without this change the person is stopped twice. A reply already given goes to the step before its form is judged: the person agrees to a list that holds it. Beside a question still open its answer turn comes after the stop, and the stop opens again if the list no longer stands.

Answers, in `ask.go`:

- `saidWrite` refuses a words file that begins with `option: ` for a stop too. `optionOffered`: a stop offers its options with no glob. `saidQuestion` writes the permission log only for a question with a `Glob` (today: for any option not of a changes question), else a `go_on` would become a permission row.
- `partition`: a passed stop is neither open nor pending; a stop whose last reply is words is pending until handed on, then `answerTurn` gives it to the step that asked, with `part_answer`. The step corrects the record, `gate` runs, `openStop` asks again with what changed.
- `wordsOnly` stays false for a stop: words there are a way on. `offeredWord` takes a file that holds `go_on` and nothing else.
- Words to a stop that a later stop of the same step replaced are refused: `question 2 was asked again as question 4: answer that one`.
- Late words, after the walk went on: kept, printed by `saidNext` as "the stop is passed: every brief from the next on carries these words", and carried by the slot `said`. They reopen nothing.
- Of a stop that is no longer open `askedText` prints, in place of its text, `the stop after <step>; what it showed: questions/<n>.json`, then the replies as for any question; `partAnswer` gives the same line as the question. An open stop is printed whole. Else each later brief would carry both stops, about 12,000 tokens (estimate).
- Blocking questions answered together with `go_on`: the replies go to the step as an answer turn, then the gate runs. When the step changed nothing the stop had shown, the stop stands passed; else it opens once more with what changed. Consent holds for the version they saw.

Modes. Live: `waiting`, as any question; `without` carries the stop, `stop` ends the request. Comparison, night and after `without`: the question is written and `asked` carries it in the same call, as every question there today (`carried` row, "nobody was asked: unattended"); its text is printed nowhere, the file holds it whole; a later answer reaches later steps by the slot `said`. No code of its own. A measured run whose operator answers the stops runs in `live` (C-F1).

Before a write outward: no code. The last step's text (part C) names what could be sent and puts it into `questions_open`, the list `openList` already asks.

`StepOf`, the step in flight for the record's verbs, stands in part B's `story_gate.go` over `askingStage`.

## 6. The return after the check (new file `back.go`)

`checkReturn(i int, rs []Row) error`, called by `stages` before it hands row i, when row i-1 has `back`:

1. No `check_return` row yet: `SendBacks()` of the record (part B: the live findings of this step with `send_back`). None: go on. Else append `{"kind":"check_return","stage":<back>,"from":<row i-1>,"findings":[ids],"problems":[the `send_back` texts]}`, then `collect.Return(s, <row i-1>, 0, lines)`; a refusal of collect is a `save_note` row, as in `giveBack`. A cut between the two loses that line of the collect count, as at `giveBack` today; L-701YTF closes both.
2. A `check_return` row with no later `stage_start` of its stage (cut between the two, or stopped at a ceiling): hand again, write nothing.
3. A `check_return` row with a later `stage_start`: used; go on.

The hand-out: the step's brief (its core by file names, section 4) plus the row `part_check_return` (slots `findings`, `task`, `task_id`), one line a finding, its id and its `send_back`; page the last one, no key of its own in the `stage_start` row (nobody read it; the `check_return` row before it says the same), the door "the one that did the step". The turn has its own one return for form, as an answer turn over the list has (`takerOf`).

`afterGate`: after a reply to the final list the last step follows at once (below). Else, when the last gate row is of the stage of a `check_return` row that stands before it, the walk goes on after row `from`; else as today. So nothing is checked twice, and a second return cannot start: the row is there.

**The final list** (C-F3). For a flow `ask.go::takerOf` gives the person's reply to the open list to the step the row with `back` names, with its own gate, then the last step again; the rows `part_answer_list` and `part_final_again` are found by the step's id, else the general row. The check is not run again.

The gate's return (`gate_return`) and this one (`check_return`) have their own kinds and are counted apart; both leave one collect file with their lines (S7, L-379JGZ).

## 7. Cuts: a request cut at every new point

| cut | what the next `next` or `status` does |
|---|---|
| between `Init` and the `start` row | no request (`lookup`), as a cut after `Open` today |
| portion p handed, not the last, its worker gone | `next` refuses: no reply to part p; `status` names the brief and the part. For the last part the gate's lines go back |
| a stop answered, then the record cannot be read | `next` refuses and writes nothing; put right, the same call goes on |
| reply recorded, portion p+1 not handed | `next` hands p+1 |
| stop question written, no `waiting` | `openStop` finds it open; `asked` parks; one question |
| `go_on` recorded, no gate row | the gate runs again, the stop is passed, the walk goes on |
| words recorded, not handed | the answer turn |
| gate row of the critic, no `check_return` | `stages` calls `checkReturn`, rule 1 |
| `check_return`, no hand-out | rule 2 |
| ceiling in the middle of any of these | `hand` stops before the `stage_start`; `go_on` enters the same rule |

Ceilings on a story: about 25 hand-outs (estimate) against 110; the third pass's first story worked 6,903 s (`brief-cost.txt`, its sums) against 20,100. The table's numbers stay.

## 8. Readers, line by line of `readers.txt`

- `free-stages.yaml`: `dashboard/numbers.go` and its test: A5. `free/ceiling_test.go`, `onboard_test.go`, `run_test.go`: unchanged, free walk (they read ids, not the count; A6 runs them). `rows/free_stages_test.go`: A1. `rows/walk_check_test.go`: A6 (a `moment` row for every portion past the first; no other row of that kind). `forge/FACTORY.md`: outside this spec. `forge/mechanisms.json`: the Lead, at A6.
- `assignments.yaml`: every reader reads by kind and stage, unchanged; the new kinds are `moment`, `part_stop`, `part_check_return`, read by A2 to A4, written by C. `free_stages_test.go`, `walk_check_test.go`: as above. `forge/universality-names.json`: C.
- `gate-rules.yaml`, `free/gates.go` with `record.go`: part B's files; this part reads `ReadGateRules` as today. `pages_check/due.go`: unchanged.
- `craft-pages.yaml`: C's file; every page id of `core` must be in its index: `walk_check_test.go`, A6. `collect.go`, `host_adapter`, `pages_check`: unchanged, no key changes.
- `free_stages.go`: no reader outside. `free.go`: `knowledge.go` names it in a text, unchanged. `next.go`: `forge/mechanisms.json`, the Lead. `run.go`: `onboard_test.go`, unchanged. `brief.go`, `feed.go`, `ask.go`, `changes.go`, `ceiling.go`, `state.go`: none outside. `save.go`: `save_test.go`, unchanged.
- `START.md`: `project_test.go`, `verbs_test.go`, `pages_check_test.go`, `install_test.go`, `test_factory_build.py`, `test_score.py`, `test_install_smoke.py`: the commands in it are parsed or its presence checked; A6 runs `verbs_test.go` and `pages_check_test.go` with `--flow` in the usage. `RULES.md`, `adapter.go`, `state.go`, `tree.go`, `register-claude-code.golden`, `install_smoke.py`, `factory-build.json`: name the file, not its lines; unchanged.
- `cmd/factory/main.go`: part B's.
- `forge/archive/*`: history, unchanged.
- Blind spots, by Grep: `plan.json` and `readPlan(` over `factory/tools` found one more reader, `dashboard/testing.go::plan` (a story would be listed as "no readable plan"): A5. `gate_return` over the dashboard found `factory.go::row` and `found`: A5.

Seams: S1 F3; S2 sections 2, 3; S3, S6 section 4; S4, S5 section 11; S7 section 6; S8 section 5; S9 section 12; S10 section 10.

## 9. Otherwise

project differs: result places are the record's `delivery`: the performer finds the practice, the person's word at the second stop changes it. A project whose person wants no stops: `without`, and fork F1. All other values are package-internal.

free agent: no. A free agent asks nothing and keeps no links; this part costs the leading agent two turns a portion and two a stop, and loads each page once. The free request gives up nothing: every new branch is entered by a row's key, and its rows have none.

| choice held or read | a case it does not name |
|---|---|
| `flows` words at `--flow` | refused with the known words; without the flag the ordinary request takes any task |
| a `start` row whose flow this package's table no longer has | refused: "this request was started as <word>, which this version of the package does not have; go on with the version that started it, or end it: ... --choice stop"; the record stays |
| `added_pages` of a checker the row does not have | the gate of the plan names it (part B); left standing, the first checker's first portion |
| `added_pages` page the index does not know | left out; the plan's gate named it, the debt stands (past that gate no step could put its row right) |
| a finding with `send_back`, whatever its words | goes back; with none it stays for the report |
| a target's `weight`, a word of its own | shown as written |
| an answer at a stop that is no `go_on` | words: go to the step |
| a reply that ends in the middle | kept as said; the next portion goes on |
| `delivery` without a path | names no place; its changes are asked about |
| a section of `stop` with no live rows | the question says "<word>: nothing recorded"; that every word of `stop` is a section of the record is a line of `walk_check_test.go` (A6) |
| a mode other than live; an unknown row kind in `stages.jsonl` | as today: unattended; passed over |

## 10. The nodes

Owned files are disjoint within each wave. Every node runs in the cloud: Go tests over the repository, no stand, no paid run (the toolchain there: estimate, not verified; `go version`). Tests use a fixture package whose table has invented flow words, never `story`. Test lines stay at or under code lines; rows stand strongest first.

| node | owns | waits for | code / tests, nonblank lines (built, else estimated again by the ratio of S10) |
|---|---|---|---|
| A1 rows | `rows/free_stages.go`, its test | nothing | built 176 / 62 |
| A3 stop | `free/stop.go`, `free/stop_test.go`, `free/ask.go` | A1, D, N2 | 163 / 85 |
| A2 walk | `free/flow.go`, `flow_test.go`, `free/{free,onboard,next,run,brief,feed,state,changes}.go`, one line of `ask.go` (A3 is merged by then), the end of `openAt` in `free/story_gate.go` (when `exitProblems` calls `storyAsks`, `openAt` calls it no more, or `load --open` prints each line twice); creates `free/back.go` with `checkReturn` returning nil and `afterCheck` returning "not mine" | A3, N3 (both after D) | 349 / 185 |
| A4 return | `free/back.go`, `free/back_test.go`, `takerOf` and the list rows in `free/ask.go` | A2 | 93 / 55 |
| A5 numbers | `dashboard/{numbers,testing,factory}.go` and their tests | A1 (`Flows`) | built 25 / 17 |
| A6 landing, with N4 and C1: one branch, one builder | `factory/data/{free-stages,gate-rules}.yaml`, `factory/START.md`, `pages_check/due.go` and the count in its test, `rows/{walk_test,walk_check_test}.go`, `free/story_walk_test.go` (new); for the aim (D-161CWD) `free/brief.go`, `rows/testdata/briefs/{golden.json,amend-rows.txt}`, `rows/brief_test.go`; the owns of N4 and C1 | A4 | 8 and N4's 194 / 140 for the three |
| A7 standing word | `knowledge/knowledge.go`, its test, `factory/data/knowledge-keys.yaml`, `free/stop.go`, `free/stop_test.go` | A6 | 39 / 15 |

Order: D (in `main`); A1 and N1; A5 and N2; A3 and N3; A2; A4; A6 with N4 and C1; A7. All of it before the fourth pass, on `w/story-road` and not in `main` (the Architect, 27.12.2026, on W-814CWD and W-830CWD): one open pull request that waits for the pass and the owner's word. The sums and the measured table stand in S10. `ceiling.go`, `save.go`, `entry.go` (A's by S1) need no change.

### A1. Rows

Build section 2: types, keys (`asks` too), refusals, `Walk`, `Flows`. `project differs:` n/a -- package-internal. `free agent:` no: data read at start.
test: a file with no `flows` gives the same stages as before, field by field (guard of the free walk).
test: each refusal of the key table, one table row each, the message naming the row.
test: `Walk` by "", by a flow, by an unknown word (empty).
test: a `checkers` row reads `GroupsMax` 2.
DoD: `go test ./tools/rows -run 'FreeStages|Walk'` from the module root.

### A3. Stop

Build section 5: `Q.Stop`, `Q.Shown`, `passed`, `openStop`, the edits of `optionOffered`, `saidQuestion`, `partition`, `saidNext`, the refusal of a replaced stop. `openStop` is a method of `runner` called only in tests until A2. `project differs:` a person without stops: `without`, F1. `free agent:` no: two questions; words are taken in once and only the change is shown again.
test: words never pass, `go_on` does, `go_on` then words goes back (partition over the three replies).
test: `go_on` at a stop writes no row to `opened.jsonl`; `allow` at a permission still does.
test: a second call of `openStop` with the question open, passed or carried writes nothing; after words were handed on it writes one with only the rows not shown yet.
test: unattended: `asked` carries the stop and names it, no `waiting` row.
test: `go_on` beside an answer: nothing shown changed, the stop stands passed; a requirement replaced, it opens again with that row alone; a new `sources` row alone opens nothing.
test: the text of a passed stop stands in no later `askedText`, its reply does.
test: a blocking question beside the stop: one `waiting` row with both numbers.
test: words to a replaced stop name the new number.
DoD: `go test ./tools/free -run 'Stop|Ask|Said'`.

### A2. Walk

Build sections 3 and 4, `noPlan` in `runner`, `lastPage(st, k)` (its call in `ask.go::answerTurn` is the one line of `ask.go` this node changes), the hook of B's gate in `exitProblems`, the calls `openStop` in `gate`, `checkReturn` in `stages` and `afterCheck` in `afterGate`, `gateHanded` without its first `asked` at a row with a stop while a question is open. `project differs:` places from the record. `free agent:` no, as section 9.
The fixture's table holds the free rows and, behind them, a flow whose rows have `exit` T4 and no `asks` (T6 lands in A6); its stand-in worker writes a small valid `save.json`.
test: a flow of four rows, one with two checkers, walked by `next` and `said` from start to `done`, with a stop and a step of two portions: the rows of `stages.jsonl` in order (one test carries the road).
test: over the same table a free request with a checker reaches its last brief and `done` (F1: the free side of the shared table).
test: the reply to the last part is not asked for; `next` between two portions with no reply is refused and names `said --task <id> --page 1`; with the reply it hands part 2, whose brief holds the new page's text and the first page's file name, not its text.
test: the existing tests of the free checkers' briefs, `said` files and commands stay as they are, unedited (the free road's guard).
test: record unreadable after `go_on`: `next` refuses naming both doors, writes no row, `resumed` included; `--choice stop` ends the request.
test: a changed file under a `delivery` path is not asked about, one outside is; with the record unread both are.
test: an added page comes with the first portion; a repeat is handed once.
test: `--flow` unknown, `--flow` with `--onboard`, a project not got to know: refused, nothing in the journal.
test: `status` in the middle of a step says part 1 of 2.
DoD: `go test ./tools/free`, the two searches of section 1.

### A4. Return

Build section 6 in `back.go`. `project differs:` n/a -- package-internal. `free agent:` no: one more look at named findings, once.
test: two findings with `send_back`, one without: the step is handed once with the first two; after its gate the last step follows, though the findings still stand.
test: cut between the `check_return` row and the hand-out: handed, no second row, one collect file.
test: no finding goes back: no row, the last step follows.
test: a reply to the open list goes to the tester, then the report is made again; a free request's list goes where it goes today.
DoD: `go test ./tools/free -run 'CheckReturn'`.

### A5. Numbers

`numbers.go::route`: a `start` row with `flow` gives that word when the table has the flow, else `other`. `testing.go::plan`: for such a request a document `{"tests_product": true}` stands in the file's place, so its `save.json` fills the Testing page; its name there is the ticket and "not recorded", as for a record with no title or goal (the request's text is shown nowhere: the testing page's own spec). `check_return` is a return, not a hand-in. `factory.go::row` and `found`: `check_return` is counted as a return beside `gate_return`. `project differs:` n/a -- package-internal. `free agent:` no: a page.
test: a story's request has route, returns and a line on the Testing page.
DoD: `go test ./tools/dashboard`.

### A6. Landing

One branch and one builder with N4 (part B) and C1 (part C). The rows of section 2 with C's pages and B's `asks`; the rule `T6` and `StoryForm` in `due.go` (a rule no stage names, and a form no rule names, are both red, so the three land together); the walk test's check that every portion past the first has its `moment` row. `START.md`, section "Work on one request", in the lines that stand there (no new list):

- after "run `factory free start --request-file <file>` once": "; when the person asks to test a story, a task or a feature as a whole (its requirements, cases, autotests and a report), add `--flow story`; when you cannot tell, ask which of the two they mean, saying that the story takes longer and costs more";
- the onboarding clause ends "then start their request again with the same flags";
- after the clause on the blocking question: "in a story the request stops twice for the person, after the sources and after the check plan, unless they lifted a stop for good: show the whole text; when they agree and add nothing, `factory free said --task <id> --question <n> --option go_on`; anything else they say goes back in their words with `--file`";
- after the clause on a checker page's first reply: "a story's step may also come in parts: give the reply to each part back with `factory free said --task <id> --page <p> --file .light-factory/reply.md`".

test, the first to write (`story_walk_test.go`): a story over the shipped package from `free start --flow story` to `done`: both stops answered, one with a blocking question beside it, one finding with `send_back`, one reply to the final list; the rows of `stages.jsonl` in order, no slot left empty, the record's gate green at each step. Nobody walks a story before the paid run but this test.
The builder's report gives the bytes of each brief that walk writes, a line a hand-out; the Lead reads them against part C's price table before the paid pass is proposed to the owner (the Architect, 27.12.2026).
Cut here, once the walk test covers what it guards (a checker's row shipped with no asks): `asksRecord`, 6 lines (D-159CWD).
test: the shipped table walks: every flow row has its performer row, its rule, its `moment` rows, and pages of the index (`walk_test.go`, the existing walk over the shipped package).
DoD: `go test ./tools/free ./tools/rows ./cmd/factory ./tools/pages_check` (`./tools/free` holds the free request's own walk over the shipped table).

### A7. The standing word

Fork F1, ruled (a): the key `stops.<step id>` with the value `lifted`, its source the person's own answer only, as for `areas`; one read in `openStop` that carries the stop with the why "lifted by the person's standing word" and prints it. `project differs:` this node is that answer. `free agent:` no.
The way back (the review of A7, F1 and F2): the report's step ends the row on the person's word (`stale`); a look asked for in one story under a lifted stop is a question of the step itself. Both are sentences of part C's rows, no code.
test: lifted: no question, a `carried` row that says why; the same key from another source than the person is refused; another step's stop still opens.
DoD: `go test ./tools/knowledge ./tools/free -run 'Stop|Keys'`.

## 11. What this part needs from the others

**From part B** (its sections 6, 7 and 12): `Init(s, id)`, `Load`, `Live`, `Line(row)`, `SendBacks()`, `Account`, `Schema.Form(step)`, `r.storyAsks`, `StepOf`. An unread record is an error, never an empty list. At a stop the form is judged before the person's answer, so a section that waits for it holds a row with `none` and the question's number.

**For part C.** Performer rows for the five steps, with the slots of `flowSlots`; a row `moment` for each portion past the first, its `stage` the moment's id, slots `n`, `of`, `pages`, `task`, `id`, `task_id`; `part_stop` for `story_sources` and `story_plan`, slots of section 5, naming both answers and that a word of consent with nothing added is `go_on`; the line for "changed since" and "the rest as shown" (a kind-wide `part_stop` row with two `lines`, because a staged row holds none); `part_check_return`; `part_said_header` for `story_report`; `part_ask_led` read once against a message that holds a stop. The measuring operator answers a stop between two calls of `next`.

## 12. Price, and what is not measured

- Adds turns of the leading agent: about 2 a portion past the first, 2 a stop (estimate; command: `python -B measure/runs/20261226-story-thin-3/tools/brief_cost.py <run>` over a request run, whose checkers are fed this way).
- Saves: the tester's core is 143 KB, about 36,000 tokens at four bytes a token (estimate); all at once every turn carries it. With `red-analysis` and `bug` (43,040 bytes, about 10,800 tokens) held to their moments, the turns before them do not; each later brief leaves out the first portion, about 25,000 tokens. The dollar effect is not measured: the fourth pass shows it.

## 13. Forks for the Lead

Ruled by the Lead (seams file, S11).

- **F1. The person's standing word that lifts a stop for good (S8, W-374).** `main` has a store of the person's answers, `.light-factory/knowledge.yaml`, but no key for a stop: a Grep over `factory/tools/knowledge/knowledge.go` for `standing`, `lift`, `stops_` (no case) finds no line, while the same Grep with `secret_patterns` added finds three. Ruled: built, node A7. The last question before a write outward has no such key.
- **F2. The record's `questions` section (S4).** Every question and reply stands in `questions/<n>.*`, read by one reader, and the briefs carry them all in the slot `said`. Ruled: no such section. A person's answer a row rests on is a `sources` row whose `where` names the question.
- **F3. Files S1 gives to nobody**: `free/onboard.go` (one line) and `dashboard/{numbers,testing,factory}.go`. Ruled: this part's.

## 14. Small choices closed by the designer

- `flows` is one top-level list: `runs_on` names the flow already.
- `go_on` is the stop's word, as at a ceiling; the last reply decides.
- A stop with form problems left after the return still opens and shows them; they stay as debts.
- A reply between portions is obligatory (S6): it stops a second `next` from handing part 3 while part 2 is at work. Its content is not checked.
- The planner's added pages reach steps 2 to 5 only: step 1 is over when they are named; the analyst has every page file.

## 15. Trail

Read whole: the plan, the seams, part D's brief, `readers.txt`, the recon of the request's road, `free-stages.yaml`, `rows/free_stages.go`, `free/{next,run,feed,brief,state,ask,changes,free}.go`, `START.md`. In part: `free/{gates,save,onboard,entry}.go`, `dashboard/{numbers,testing,factory}.go`, `collect/{collect,pack}.go`, `assignments.yaml`, `RULES.md`, `walk_check_test.go`; on the branch `free/story.go`, `record/story.go`, the function list of `record/`. Not read: the recon of the built story, `forge/FACTORY.md` (one Grep), the frame spec's list of invariants (named here by the lines of `RULES.md`), `ceiling.go` beyond its table reads, test bodies, the worktree of part D. Measured by Grep: the positional reads, the readers of `plan.json`, the missing key of F1. No shell: nothing was run.

# Rework of the story, part three: item 12, the critic of the plan (t-11413CWD, 28.12.2026)

Part one: `forge/specs/20261228-story-rework-spec.md` (the nodes, prices, forks); part two: `forge/specs/20261228-story-rework-spec-2.md` (items 6, 7, 11). Brief: `forge/specs/20261228-story-rework-brief.md`, "Added 28.12.2026", fourth and fifth. What the old critic of the plan asked: the last table of `forge/specs/recon/20261228-old-critics-against-story.md`. Branch `w/story-road`, head d90cc67d7.

designer: forge/specs/20261228-story-rework-spec-3.md

## 1. The choice: A1, the critic puts the rows right itself

| | A1: one pass, each change shown with why | A2: findings back to the planner |
|---|---|---|
| independence | a fresh context reads the sources before it weighs the rows. Its own changes are read by the critic at the end (TP2) | the same reading; the planner may answer, and his repair has no second reader either |
| what the person sees | the plan as it stands now, and questions when there are any (W-913CWD) | the repaired plan; the finding is a word between two agents |
| turns, price | one step: +0.5 to 0.9 USD, 4 to 8 minutes (estimate) | the same, and the planner again: +0.1 to 0.3 USD |
| code | **none**: a row of the table with `core`, `stop` and `asks`, as `story_plan` is today | `free_stages.go` allows a flow one row with checkers and no `stop` beside them; `back.go`, `returnOpen` and `afterGate` know one `check_return` a request; replies are kept by the checker's number alone. All four change: 60 to 100 lines (estimate) |
| where it breaks | a wrong change by the critic: `RULE` below, and the critic at the end reads each `Plan changed:` row | a second return nobody reads |

**Ruling: A1.** What A2 adds, the planner's defence, is worth less than its price: a return would have no more readers, a doubt about what the person agreed to is a question to them, and the last critic reads the changes.

The step takes the second stop over from `story_plan`. So the person's words at the stop go to this step (`stop.go`, `Q.Stage`), which changes the rows they touch, and the planner is not handed again. The case "the planner changes rows the critic already read" cannot arise.

**Variety walk** (axes as in part one). 9 (stops, questions): the second stop moves by one step; their number stays two. The other axes: not touched. variety: narrows none.
**Invariants.** The critic judges by the page the author worked by: `check-selection` already speaks of "the plan critic", and its lines now find their reader. A rule has one home: the assignment names the page's questions and repeats none; it adds the three the page does not ask of a reader. A report never changes a role's verdict: the critic changes the plan before any result exists. Every state has a way out: section 3. A gate never passes an unknown: the ask `filled:findings`.
**Checks added:** the reading of the plan (owner a role, class judgment, accepted by the person at the stop); `filled:findings` (code, data, presence). **Direction of error.** The step gets power over the plan. Its wrong change may drop a check or add work. `RULE`: a check it ends leaves its requirement another check as strong, or a `not_checked` with why, which the stop shows; what the person agreed to is never changed, ended or narrowed. Adversarial inputs: a plan with nothing wrong; a plan whose check differs from its target by one word; a requirement the person kept against advice.
**project differs:** a project that keeps its plan in another form or level words: the pages say its practice wins, and the critic has them. **free agent:** not worse in what is checked, dearer by this step's price; whether its runs reread their own plan was not looked at. Outside a flow nothing changes. **harness:** the step is handed as every step; where no subagent can be started, the text of the hand-out already says what to do.
**otherwise:** a row that is neither right nor wrong in its eyes stays as it is, with the doubt in the closing row.

## 2. The texts and the data

**D12.1** `data/free-stages.yaml`. From the row `story_plan` the key `stop` goes. After it a new row:

```json
{"id":"story_plan_check","label":"the second reading of the plan","runs_on":["story"],"exit":"T6",
 "core":[{"moment":"plan_check_start","pages":["check-selection","test-design"]}],
 "stop":["checks","assumptions","added_pages","delivery"],
 "asks":["targets","requirements","added_pages","delivery","refs","filled:findings"]},
```

Two pages of the planner's four. `check-selection` carries the old critic's questions (the recon file's last table) and says "each self-check line is a criterion for the plan critic"; `test-design` holds the classes and edges the second question asks for. `levels` is not needed: the question on a level higher than its risk stands in the self-check of `check-selection`, and a doubt about the project's own level words is settled by opening the page from `index.md`. `automate` is not needed: the three questions on assumptions stand on `check-selection` too, and the number of tests is the tester's.

**D12.2** `data/record-schema.yaml`: `story_plan_check` joins `steps` of `sources`, `requirements`, `targets`, `findings`, `assumptions`, `added_pages`, `delivery`, `checks`: all that `story_plan` may write, for it does the same work. No section and no field is new. `edit.go::own` lets a step change any row of a section it may write, but no finding of another step: a planner's finding that is wrong gets a finding of the critic's own.

**D12.3** `data/knowledge-keys.yaml`, key `stops`: `"observed_fields":["story_sources","story_plan_check"]`. `knowledge.go::StopLifted` asks for `stops.<step that holds the stop>`, so the name moves with the stop. A project that holds the old `stops.story_plan` is stopped again: the safe side, and only stands of the measured passes can hold one, for the story has not been released.

**T12.1** `data/assignments.yaml`, new row, kind `performer`, stage `story_plan_check`. The paragraphs marked [as story_plan] are byte copies of that row's.

> You are the second reader of one story's check plan; you did not write it. One tester with a fresh context works from these rows alone, and the person sees the plan after you.
>
> %(aim)s The aim of a story: [as story_plan, up to "none is invented."] Your step is there so that what the plan would miss is found before the testing, where it costs a row and not a repair.
>
> [as story_plan: the request, asked and answered, what this project knows, the language, the minutes, Your craft]
>
> ## What you do
>
> You put the plan right yourself, in one pass. Test nothing, change nothing of the project. When `findings` rows of this step stand in the record already, a reading before yours was cut or the person has replied: go on from there.
>
> 1. Load `sources,understanding,requirements,assumptions`. Open the sources that state most and, where there is one, the change in the project's own version control, and ask yourself what you would check. Only then load `targets,checks,added_pages,delivery,findings`. With no code to read, the sources and the product's own documents carry your reading; say so at the end.
> 2. Judge the plan by the page on choosing checks, the riskiest part first: each line of its `Self-check before you finish` and of its `How checked`. Then four questions more:
> - Is there a branch of the change, or a part of the scope or a way in, that no check walks and no row gives a reason for?
> - Is there a limit with no value at it and beyond it, or a class of any datum the behaviour depends on with no value?
> - Does a requirement on an assumption have its check like any other? The person was shown it.
> - Is a check weaker than its target or its requirement: a word lost or softened on the way ("while" to "before", "at once" to "twice"), a place dropped?
> 3. Put right what would let a failure through, call a right behaviour wrong, or make work for nothing: add the row, `revise` it or end it. Wording, order and taste stay as they are. What the person said or agreed to, a requirement among it, is never changed, ended or made narrower: a doubt about it is a question (step 5). A check you end leaves its requirement another check as strong, or a `not_checked` with why. Before each change write one `findings` row that begins `Plan changed:` and says what stood there, what stands now and why; it is for the later steps, and the person is not shown it. Where your page has you keep a field you disagree with and say so, here you change it.
> 4. A plan that holds is a good outcome: then change nothing and invent nothing.
> 5. Take the live `findings` rows that begin `Open question:` whose answer could change the plan, and your own doubts of step 3. When the end of this brief tells how to ask the person, ask them all as one question, once, numbered, each with the answers you foresee, though your work could go on without it: they answer it beside the plan. What is answered above is not asked again. With none, ask nothing. With no way to ask, a doubt stays an `Open question:` row and the plan goes by what stands. A question of its own is this: when a place in `delivery` lies in their repository where neither the request nor an answer named there allows changes, ask for it now with the same command and `--ban write --glob`, one question a place: they answer it beside the plan, and the later steps write there without asking.
> 6. Close with one `findings` row that begins `The plan was read a second time:`; it is the critic's note your page speaks of, and says which sources and what code you opened, what you did not, and how many changes you made, or none.
>
> What the person answers decides. [as story_plan, from "An answer a row rests on" to "the last step puts it to the person."] When they change the plan, change only the rows their words touch; what they asked for needs no `Plan changed:` row. When a row of project knowledge above lifts the stop after this step (`stops.story_plan_check`), [as story_plan, to "only their answer ends one."]
>
> [as story_plan: The story's record, with %(form)s]
>
> Your last message: what you changed in the plan, or that it holds.

**T12.2** `story_plan`. Old: "the person reads your plan first." New: "a second reader, and then the person, read your plan first." Step 6: cut from "When the end of this brief tells how to ask the person, and a place lies" to "the later steps write there without asking." (moved to T12.1, or the question would stop the person once more, alone, before the critic). Cut from "When a row of project knowledge above lifts the stop after this step" to "only their answer ends one." (moved with the stop). A question of the planner that his work rests on may still be asked, and then the request waits for it before the critic, as any step's question.

**T12.3** the row `part_stop` of `story_plan` becomes that of `story_plan_check`. Old: "Is this the right set of checks? Below is". New: "Is this the right set of checks? A second reader who did not write the plan has held it against the sources, unless a line under "Still open" says that nothing is recorded in findings. Below is". T2.1 of part one changes the last line of this same row.

**T12.4** `story_report`. In the paragraph on `knowledge`, old: "\"stops.story_plan\" (after the check plan)". New: "\"stops.story_plan_check\" (after the check plan)".

**T12.5** documents.
- `docs/story.md`: heading "The five steps" becomes "The six steps". The table gains after the check plan: "| the second reading of the plan (`story_plan_check`) | a second reader, who did not write the plan, holds it against the sources and the code, puts right what would let a failure through, and records each change with why |". In The two stops, old: "after the sources and after the check plan. A stop is". New: "after the sources, and after the check plan has been read a second time. A stop is", and one sentence at the end of that paragraph: "Your words at the second stop go to that reader. What the reader changed is kept in the record and not shown; a doubt about something you agreed to comes to you as a question." In What it does not do, old: "The checkers look once,". New: "The plan is read a second time once, the checkers look once,".
- `README.md`. Diagram, old: `T2 -->|"you agree"| T3["Testing"]`. New: `T2 --> T2b["A second reader puts the plan right"]` and `T2b -->|"you agree"| T3["Testing"]`. Old: "After the sources and after the check plan you see". New: "After the sources, and after a second reader has gone over the check plan, you see".
- `docs/free-request.md`: "the five steps of a" becomes "the six steps of a"; the generated table of stages is made anew.
- `docs/knowledge.md`: `stops.story_plan` becomes `stops.story_plan_check` in both places of the prose; the generated table is made anew.

**TP1 falls away:** the self-check of `check-selection` asks its author nearly the same, and the critic now asks the rest. **TP2** stays, part two, section 4.

## 3. States and edges

| case | what happens |
|---|---|
| the plan is whole | one closing row, no change; `filled:findings` is met; the stop shows the plan |
| an empty hand-back, or a cut before the first row | the gate returns the step once ("nothing is recorded in findings"); when it stays empty, that line is a debt, the stop opens with the planner's plan, shows the line under "Still open" and says that only the author has read it. The request never dies on it |
| a cut after some rows | no gate sees it, as with the critic at the end today. Each change has its row written before it, so none is silent; that there is no closing row is named by the critic at the end (TP2), not by the stop. A row written for a change that was cut may announce what was not done: the next reader of the step, when it is handed again, goes on from the rows |
| the person corrects at the stop | the words go to this step, by the text it had; only the rows they touch change; the next stop shows the changes alone, under T2.1 to T2.3 |
| the stop is lifted, a night run, `without` | the stop is written and carried, as today; the testing goes by the changed plan; an open question goes to the report |
| a story with no code | step 1 of the text; the closing row says so |
| a story with cases only, or a project with no tests | nothing special: levels and modes are the plan's |
| the critic adds a requirement | it gets a check in the same pass, or the ask `requirements` returns it; the report names it as added after the first stop (T5.4), for the requirements are no part of this stop |
| a planner's check names a requirement the critic ended | `refs` names it: `Dangling` reads every row this step may change |
| a request begun before this change, past the plan's gate | `afterGate` goes to the next row of the table: a request still before its testing gets the second reading and one more look at the stop; one that is in testing or later does not |
| a request begun before it, waiting at the old stop | the open question keeps its step; the reply goes to the planner, who takes it in; then the second reading and the new stop follow |
| an old record | rows and sections are as they were; the schema only lets one more step write |

**What the stop's change list sees.** `openStop` counts the stops of its own step: at the first one every live row of its four sections is shown, the critic's replacements in place of the planner's rows; `findings` are not among them (W-913CWD). After `go_on` the consent holds for all of them.

## 4. Where it is built, tests, price

No new node: all these files belong to the nodes of part one, and the row, its assignment, its stop and its key must land together or the package's own walk is red.
- **R3** takes D12.2 (`record-schema.yaml`): one word in eight lists, green alone.
- **R2** takes D12.1, D12.3, T12.1 to T12.4 and the two documents with generated tables: its `owns` grow by `factory/data/knowledge-keys.yaml`, `factory/docs/knowledge.md`, `factory/docs/free-request.md`, `factory/tools/free/stop_test.go`, `factory/tools/rows/story_rows_test.go`, and, once R3 has landed, `factory/tools/free/story_walk_test.go`.
- **R1** takes `docs/story.md` and `README.md` of T12.5.

Net code lines: 0 in the program; tests about +10.

`test:` (R2), strongest first:
- `TestShippedStoryWalk`: after the plan's gate the walk is handed `story_plan_check`, owes "nothing is recorded in findings", writes one row, `Plan changed: ...`, which the print of the second stop does not hold, and the second stop, its correction and its consent stand in this step. The wanted road has `story_plan`, `gate story_plan`, `story_plan_check`, `waiting`, `story_plan_check`, `waiting`, `gate story_plan_check`; the finding answered later moves from `FND-3` to `FND-4`
- `TestStoryRowsWriteOnlyWhatTheirStepMay`: one row more, `{"performer", "story_plan_check", "story_plan_check"}`
- `TestStopLiftedByTheirWord`: the shipped name it takes from the keys table becomes `story_plan_check`; it stays the case of a lifted stop of another step
- `go -C factory test ./tools/rows ./tools/free ./tools/knowledge`, whole for these three packages: `TestWalkRealTree` holds the row to its performer, pages and sections. Whether another test counts the rows of the shipped table was not searched

**Needs a live run:** what the critic changes and whether it was right, against the key; the behaviours of item 7; a row it invented; its price and time.

**Price** (estimate): two pages, the sources, the change and the record once in a fresh context, with the leading agent's share, 0.5 to 0.9 USD a story, 0.25 to 0.45 times the free agent (the cheapest fresh step measured cost 0.51). The person's correction at the stop costs what it did: another step takes it.

## 5. Readers and trail

**Readers.** `free-stages.yaml`: `rows.FreeStages` and its users (`run.go`, `flow.go`, `stop.go`, `story_gate.go`), all by the row's keys, none by the name `story_plan` (a search of `factory/**/*.go`: the name stands in tests alone); the generated table of `docs/free-request.md`. `flow.go::storyPlan` adds this row's pages to the executor's: the same pages, no change. `knowledge-keys.yaml`: `knowledge`, `stop_test.go`, `docs/knowledge.md`. The ceilings (110 steps handed out, 20,100 seconds) leave room. The dashboard: no hit for a story's step by name.
**Who else orders the same act:** asking for a place to write: T12.1 step 5 alone, once it is cut from `story_plan`; reading the plan against its targets: TP2 at the end, on purpose.
**Trail.** Read whole for this part: `stop.go`, `story_gate.go`, `back.go`, `edit.go`, `flow.go`, `free-stages.yaml`, `record-schema.yaml`, `knowledge-keys.yaml`, `story_walk_test.go`, `story_rows_test.go`, `walk_check_test.go`, `docs/story.md`, the rows `story_plan`, `critic`, `story_report`, `part_stop`, the recon file's last table. In part: `check-selection` (from Techniques to the end), `levels`, `free_stages.go`, `run.go` (the walk, the gate, the return), `stop_test.go`, `knowledge.go`, `docs/knowledge.md`, `docs/free-request.md`, `README.md`. No shell: no test was run; prices and the line count of A2 are estimates.

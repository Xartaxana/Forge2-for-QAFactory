# Review of part S1 of the story flow, revision r2 (t-10997CWD)

Plan gate on `forge/specs/20261224-story-flow-part-S1.md` at a3bc204a. Code read at `origin/w/story-flow` 70f772a5. The wording below is a proposal; the ruling is the Architect's.

## Verdicts

part S1: blocker -- eight blocking findings (B1 to B8): four are section 9 written after the draft, four are code the draft does not name
failure_class: spec (B1 to B4), recon (B5 to B8)
S1-1 stage rows: blocker -- B1
S1-2 the record: blocker -- B5, B6
S1-3 the entry: fit -- each step checked in `startRequest`, `startRecord`, `look`
S1-4 the leader: blocker -- B2, B3, B7
S1-5 the briefs: blocker -- B3, B4
S1-6 the schema: blocker -- B8
S1-7 to S1-12: fit -- no ruling contradicted
one road: fit_with_fixes -- one gate, saver and brief maker; N1 is a second reader of one rule
factory node: fit_with_fixes -- `project differs:`, `free agent:` and the harness answer stand once for the part (section 10), not per node; N9
otherwise: blocker -- tried: level `contract` (refused, B8); "stop" at a story's list (work lost, B7); a third group (led); an unknown flow word (refused with the list); a check with no group (`all`)
VARIETY: blocker -- B8 refuses a project's word; nothing else stops on one
DUPLICATION AND CONSISTENCY: fit_with_fixes -- N1, N3
CODE QUALITY: n/a -- a plan
Tests: fit_with_fixes -- one row or more per thin item; two rows change (B2, B6), one is missing (B7)
class completeness: walked: readers of the old record home, readers of the plan and of the free table in `tools/free`, tests of build step 1, every section of the schema against C1, P1, S2 N2 and D section 4
probe: none -- a plan gate, no new behaviour

## 1. The eleven items

1. Stage rows: done as ruled; the text on `Check` breaks on Q8 (B1).
2. Verbs by the step in flight: done as ruled; `inFlight` and `askingStage` are as described.
3. S1-4: done as ruled, but for one plan reader (B7).
4. Schema: done as ruled; Q9 and Q11 change it (B8, N2).
5. Briefs: not done in full: the bug line and the dead-end words (B3).
6. S1-7, S1-3, section 5: done as ruled.
7. Five verbs: done as ruled.
8. Paths, `checkItem`: done as ruled; N3.
9. Repeated sentences, default file: done as ruled.
10. Estimate: done (565 lines; not checked).
11. Step 1 edits, stub: done as ruled, but step 1 cannot turn green (B6).

## 2. Section 9

Met: Q1, Q2, Q3. Differs: Q4 (N4), Q5 (B2), Q7 (B3), Q8 (B1), Q9 (B8), Q11 (N2), Q14 (B4). No text of S1 touched: Q6, Q10, Q12, Q13, Q15.

## Findings, blocking

**B1. S1-1: an empty `required` is tested by a function that changes in the same step.** S1-1 lets `check.go::Check` accept an empty list only when `snapshot.IsFinal(stage)` is true. By Q8 and S2's N1, `IsFinal` then means the last stage that requires a section, `reds`. Input: `Check` at `report`. Result: "Cannot resolve the stage".
Replace the sentence on `Check` by: "`Check` answers 'Cannot resolve the stage' only when `Required(stage)` is nil; an empty list owes nothing. `record/story.go::IsFinal` becomes the last stage of the route that requires a section (Q8)."

**B2. S1-4 builds the late check in the thin pass (Q5 says N11).** In "Groups of `tests`" replace "A group is owed when no `gate` row has its name, or when a live check ... or a new one, before `reds`." by: "A group is owed when no `gate` row stands for it: the row holds the number, and the `stage_start` row of that number holds the name. A late check of a group not yet led is taken with it; one of a group already led waits for N11 (Q5)."
In the groups test strike "a check for group one written by group two -> group one once more, then `reds`". In section 7 the last edge becomes "| a late check after its group's gate | no result; named in the report as not run; led again once with N11 | never a pass |".

**B3. The bug line, the dead-end words and the hooks (Q7).** Surface: rows S2 supplies.
- S1-5 puts the `--bug` line into `part_story`, so night mode shows it too. S2 wants it in live and comparison, and `withAsk` appends in live alone.
- S1-5 asks for a row `part_dead_end_story`. S2 supplies no such text: "`part_dead_end` serves as it ships", and the words are `part_why_gate`. S2's `left` renders that row at step 2, and S1's step 2 does not enter it.
- S1-4 names none of the hooks it must call.

Replace in S1-5, "S2's `--bug` line into `part_story` ... (until step 4 the shipped row)" by: "S2's line as the row `part_ask_bug`, which `brief` appends on a story in live and comparison, not in night; it enters at step 4, after the flag. `part_why_gate` enters at step 2, word for word from N1; `part_dead_end` stays as it ships."
Add to step 2 in the table: "the row `part_why_gate`". Add to S1-4: "At step 2 it calls the empty functions of S2's `story_rows.go`: `mirror` at the start of a story's `next`, in `gate` after the `gate` row and at the end of `ask`; `bugDoor` in the doors a story prints; `bugReplies` in `brief`."

**B4. The shared report text (Q14).** S1-5 makes D's steps 2 to 4 and the field list one row. The shipped `free_final` names the plan's `sources` and targets in step 2, and "executor, check:<checker number>" in `found_by`.
Replace "D's report text shares steps 2 to 4 ... `brief.go::slots`." by: "What is true on both roads of steps 2 to 4 and of the field list of `save.json` is one row `part_save_form`, a slot of both performer rows, filled for the free one in `brief.go::slots`. Every sentence that names `plan.json`, `work.json`, the plan or the checkers stays in the free row; the story's row names the record's rows in its place (Q14)." D-1's sentence "Where the steps below name `plan.json` ..." then goes.

**B5. S1-2 moves the record and leaves its readers behind.** Surface: whoever finds a record by its ticket under `stories/`.
- `record/details.go::TicketDetails` is set in `cmd/factory/project.go` and called with a ticket by `journal/commands.go::mergeStory`. After the move `Load` looks for `free/<ticket>/record.yaml`, finds none, and the goal silently leaves `journal tickets`. `cmd/factory/tickets_test.go::TestTicketGoals` pins the goal; the fixture edits S1-2 lists cannot turn it green. The draft's trail says `details.go` was not read.
- `install/swap.go::checkStories` holds a package replacement while `stories/` is not empty; it will never fire for a new story. `journal/tickets.go::held` lists the same folder.

Proposed text for step 1, by the one road: "`record/details.go`, `Store.TicketDetails`, its line in `project.go` and its call in `mergeStory` go: a story's ticket shows the request's words, as a free request's does; `TestTicketGoals` keeps its refile part. `checkStories` and `held` stay for old folders; an update amid a story goes through (section 7)." Add these files to `owns` and to section 6.

**B6. Build step 1 cannot pass the tests of `exit_check`.** S1-2 makes the group required on `tests` at step 1. `Check` has no group before S2's step 2: `owns`, `checkTrace`, `priorResults` and `coverage` compare `row.Group` with an empty one. `check_test.go::TestLocalCoverage` writes rows at `tests` and expects findings on `TST-1` and `RES-1`: with no group the write is refused, with one the findings vanish.
In S1-2 add: "At step 1 a group is admitted on a grouped stage and refused on another; that it is required enters at step 2, with S2's `sees`." The half "no group on `tests` -> refused" of the library test moves to step 2.

**B7. S1-4 misses one reader of the plan: `free.go::closeList`.** In live, `resume --choice stop` at the final list closes a finished request with everything saved. `closeList` first calls `readPlan`; a story has no plan, so the request ends as `stopped`: no knowledge saved, no `done`.
Add to the table of S1-4: "| free.go | `closeList` | the plan is asked for only when `Free` is set; a story goes on to `next`, whose gate and `saveStory` run |". Add the test: "in live, `stop` at the list of `report` -> `done`, the knowledge rows in the store."

**B8. S1-6 refuses an unknown level (Q9).** "`rung` renamed `scale` (its type word stays)" and "another is `other: <words>`, as today": `fields.go::scalar` refuses a bare word. Input: `scale` `contract`. Result: the row is refused.
Replace by: "`rung` renamed `scale`, type `text`: a word outside `levels` is kept (Q9); the type `rung` leaves `fields.go::scalar` and `schema.go::validField`; `levels` is the list of known words the briefs print." C1's cell and its test "scale `lab` refused" fall with it.

## Findings, not blocking, to fix in the same round

- **N1.** S1-1, `bindRules`: S2's `Family` is the one reader of "the id, or the id and a dot". Write "`bindRules` binds what `pages_check.Family` returns".
- **N2.** Q11: "as is" keeps `grounding`. Add to S1-6: "at step 2 the reader `grounding` leaves `checks.requirement` and `checks.then`, and `pendingReaders`".
- **N3.** S1-2, `fileStore`. `paths.Place` cuts the value at `#`, `::` and `:<digits>` and resolves no link. So `record.yaml#x` passes a check of the raw rest, and a linked folder leads out of the project. Add: "`availablePath` judges the path `Place` returned, not the value; the folder goes through `paths.Resolve` and is compared by `paths.Rel` with the canonical root, as `ask.go::questionFile` does." A test row for each.
- **N4.** Q4: add to S1-2's fixtures "their `runs`, `evidence` and `results` rows in P2's form, a saved file per run".
- **N5.** S1-4: `knowledge` must be "the ids of the rows put whole into the brief" (S2's N5), not every indexed row. `brief.go::knowledge` drops the `shown` list of `knowledge.Selected`: say that it returns it.
- **N6.** S1-6 against C1: C gives new fields the reader `docs_build`, S1 and P `record`. No draft builds `docs_build`. Write "S1-6's readers win over C1's".
- **N7.** S1-5: `%(groups_max)s` stands in the text of `plan`, but the number is on the row `tests`. Say that `storyText` reads it from the route's grouped row.
- **N8.** S1-1: `GroupsMax int` cannot tell 0 from absent, yet the test refuses 0. Name the pointer, as `free_stages.go::freeRow` has it. Route words must match `identifier`, as `bindRoutes` checks today.
- **N9.** Section 10: name the thin nodes each answer covers. "Its case form, tools and places" is S1-5; S1-2 needs its own: a case kept outside the project has no digest.
- **N10.** S1-2's row for `exit_check`: say that at step 2 the row of `main.go::commands` becomes `exit` (S2 leaves it to S1).

## 3. Can a weaker builder build it

- S1-1: yes after B1, N1, N8.
- S1-2: no at step 1 (B5, B6); step 2 yes.
- S1-3: yes. The guard is `onboard.go::startRequest`; a request with no rows is not listed (`entry.go::look`).
- S1-4: yes after B2, B3, B7. Its function names were found on the branch, but for those it creates.
- S1-5: no: the row it asks for has no text (B3), and what is shared is stated wrongly (B4).
- S1-6: yes after B8, N2, N6.

## 4. Seams

- Fields: `questions` and `exits` equal S2's N2; `runs`, `evidence`, `results` equal P1; `delivery` equals D's section 4; `expectations` to `bugs` equal C1, but for the readers (N6). None is missing.
- The gate call: S1 takes `leadStage` first and S2 follows; `predicates`, `left` and `handCut` agree. S2's `notLed` and `group_name` are supplied.
- Brief rows: P3 and C2 fit, `part_runs` first. S2's rows: B3. D-1: B4.

## 5. RULES.md

- Refusals and doors: the refusals name a verb the executor has; holds.
- Continuity: a reader starved by a removed producer is B5; the empty outcomes hold.
- Every choice has an otherwise: B7, B8. One action, one way: N1.
- The shipped program: holds once the verbs are named (step 2).

## 6. Left to the builder's guess

The goal in the ticket list (B5); the text of `part_dead_end_story` (B3); which sentences of `free_final` are shared (B4); the reader per new field (N6); the source of `groups_max` in `plan` (N7).

## Spot-checks

- The draft read 779925c7. `git diff --stat 779925c7 origin/w/story-flow` over `record`, `exit_check`, `pages_check`, `rows`, `cmd`, `run.go`, `next.go`, `save.go` and the story's data tables: only a golden file differs. The names stand; `free.go`, `state.go`, `ask.go`, `entry.go` and `gates.go` moved in part.
- `git grep` on the branch: `SectionForm`, `leadStage`, `fileStore`, `StepOf` 0 hits (new, as the draft says); controls of the same form: `TicketDetails` 9, `closeList` 3, `lastOnRoute` 3.
- X1, X7 and `implied` are still on the merged branch, though S2 says main has them no longer: its N1 removes them.

Not checked: nothing was built or run; the line counts; `forge/FACTORY.md` beyond its headings; the frame beyond a search; the bodies of `record_test.go`; a readers search over all of `READER_ROOTS`. `forge/mechanisms.json` holds one row for `routes.yaml`.

## Trail

- Whole: the draft, the seams file v4, S2, RULES.md, both seams reviews. In part: P (P1 to P3), C (C1, C2), D (D-1 and lines naming S1).
- Branch, unpacked by `git archive` into the scratchpad. Whole: `rows/{rows,schema,due}.go`, `record/{storage,story,fields,files,history,edit,pause,mode,contract,details}.go`, `exit_check/check.go`, `free/{run,next}.go`, `cmd/factory/{record_cli,main,tickets_test}`, `data/{stages,routes,free-stages,empty-outcomes,record-schema}.yaml`. In part: `free/{ask,save,state,entry,free,onboard,brief,changes,gates,record}.go`, `rows/{package,walk_check_test}.go`, `exit_check/{trace,result,predicates,check_test}.go`, `paths/paths.go`, `local/store.go`, `journal/commands.go`, `install/swap.go`, `data/{assignments,gate-rules}.yaml`.
- Searches over `factory/**/*.go`: `readPlan(|freeTable(|.table` (carrier of B7), `stories/` and `TicketDetails|record.Load|record.Init` (B5), `Group` in `exit_check` (B6), `docs_build` (N6).
- No test, build or probe was run.

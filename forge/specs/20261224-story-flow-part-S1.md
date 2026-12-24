# The story flow, part S1: leading and entry (L-579IMT; cards C4-1, A36)

## Revision r2 (t-10991CWD), by section 6 of `forge/specs/20261224-story-flow-seams.md` ("the seams file"; it wins over this draft; R, A, F ids are its own)

- 1 -> stage rows, `walkFree` -> S1-1. 2, 8 -> verbs, paths, `checkItem` -> S1-2. 3 -> one gate, the story's end, groups -> S1-4. 4 -> schema -> S1-6. 5, 9 -> briefs -> S1-5. 6 -> S1-7, S1-3, section 5. 7 -> section 9. 10 -> section 2. 11 -> S1-2, S1-4's stub.
- Cut to fit 40,000 bytes: the later nodes S1-8 to S1-12, to their essentials (each is redrafted before it is built; the first draft is in git history); the wording of sections 1, 3, 4, 6 to 11.

First draft t-10974CWD, on the frame v5. It is bound by W-783CWD and W-785CWD ("Пути должны быть единообразны на сколько возможно") and replaces the texts of C4-1 (spec part3b) and A36 (spec part4-3). Paths are under `factory/`; "the branch" is `w/story-flow`, with main merged in before the build. Line counts are nonblank lines without tests; every count, time and price here is `estimate, not verified`.

## 1. The direction in short

A story is a request as a free request is: the same start, folder, `factory free next`, doors and leader state. Three things differ: the start names a flow, the stages come from `data/stages.yaml`, and they pass their work through `record.yaml` where a free request has `plan.json`, `work.json` and `checks/`. The last stage writes the answer file and `save.json` in both (R1).

`variety: none -- this part reads no value of a project; a group's name is kept as written and only compared for equality`. Nothing narrows: groups above `groups_max` are all led (R12).

Invariants touched, each with its check: BOOT positions 1, 3, 4 -> tests of S1-4 and S1-2; RULES "One artifact, one writer" -> `TestOneWriterPerRow` extended to the record; "Every field read has a producer" -> S1-6 and section 4 of the seams file; "Every choice has an otherwise" -> section 10; "The shipped program holds only what a party of a project runs" -> `TestShippedVerbsAreNamed`.

## 2. Nodes

| node | what | cut | form | lines |
|---|---|---|---|---|
| S1-1 | the stage rows with the free row's names, their reader | thin | data; code | 50, about 60 removed |
| S1-2 | the record in the request's folder, its verbs | thin | code | 95, about 190 removed |
| S1-3 | `factory free start --flow <route>` | thin | code | 45 |
| S1-4 | the leader's one stage type; stages and groups led in turn; the story's end | thin | code | 255 |
| S1-5 | the stage briefs | thin | data; code | 115 |
| S1-6 | the assembled `data/record-schema.yaml` | thin | data | 5 |
| S1-7 to S1-12 | named at their headings | later | data; code | 0, 70, 35, 40, 40, 20 |

Thin: about 565 lines, where the first draft said 425. S1-4: the stage type and table 45, stages and groups 75, the helpers 60, the row fields 20, the story's end 35, `status` 20. About 250 lines go.

Build steps, by section 4 of the seams file:

| step | of S1 |
|---|---|
| 1 | S1-2 with explicit `--stage` and `--group`; S1-6; in `data/stages.yaml` only: `knowledge_writes` leaves `product`; the edits of `exit_check` and all fixtures named in S1-2 |
| 2, one change with S2's N1, N3 and `exit check` | S1-1; S1-3; S1-4; the verbs' R4 form; `story_brief.go`, `part_story`, `SectionForm` || 4 | the rest of S1-5: performer texts, the parts' lines, the golden |

### S1-1 The stage rows (thin)

Step 2. `owns:` data/stages.yaml, data/routes.yaml (removed), tools/rows/{rows,due,package}.go, the package's tests (`walk_check_test.go` with them), one condition in exit_check/check.go. `rows.FreeStages` is not touched (F2: each table has its own reader).

Renames from the branch's `data/stages.yaml` to the free row's name and type:

| branch field | becomes | reason |
|---|---|---|
| `name` | `label` | the same meaning |
| `exit`, a list | `exit`, one gate id | what it checks is the gate row's matter |
| `grouped`, `parallel_max` | `groups_max`, absent on an ungrouped stage | groups go one after another (F-S1-3) |
| the stage list in `data/routes.yaml` | `runs_on`, the route words | the order is the order of the rows; the file goes |
| `supplied`, `default_of` | removed | no row carries them |

The story's own: `craft`, a list of page ids (no planner picks pages), `outcome`, `reads`, `leaves`, `critic`, `stop`. The thin file is the branch's six rows in their order, `"schema": "stages/2"`, with `id`, `outcome`, `craft` as they are, `label` holding the old `name`, `"runs_on": ["story"]`, `"exit"` G1, G2, G3, G4, G5 and, on `report`, T4 (R2), `"critic": "none"`, `"stop": "none"`, `"groups_max": 2` on `tests` alone, and these changes of content:

| row | change | why |
|---|---|---|
| all | `exits`, `delivery` leave the lists | a tool writes `exits` at any stage (R6); `delivery` is empty in the thin pass, D-6 adds it |
| `sources` | `questions` moves to optional | no executor can write it, so a required one never closes |
| `product` | `runs`, `evidence` stay required | rows, or their empty words `no_runs`, `no_evidence` |
| `tests` | optional + `expectations`, `checks` (`reds` is there) | a late requirement gets its check here |
| `reds` | `reads` + `expectations`, `findings`; optional + `expectations`, `checks`, `evidence`, `results` | a repeat run and a late check need them |
| `report` | `"required": []`; `results` goes; optional + `bugs` | the gate reads `save.json` (R1) |

An empty `required`: `Leaves.addTo` gets the stage's place; an empty list is accepted on the last stage of a route alone, an absent key (nil) nowhere. `record/contract.go::loadContract` reads through it, unchanged. `exit_check/check.go::Check` answers "Cannot resolve the stage" for an empty list only when `snapshot.IsFinal(stage)` is false. `walk_check_test.go::walkFree` gets the ids of the routes' last stages and skips for them its findings "is bound on a story stage" and "is bound in both tables"; for every other stage both stay. `bindRules` binds the row of the id and the rows that begin with it and a dot. `rows/due.go::validateExit` goes with the list, `routes.yaml` leaves the bindings of `package.go` and the walk's `tableReaders`, and `rows.go::table` takes the schema word of its file (`stages/2`).

Reader, `rows.go`: `Stage` gets `Label`, `RunsOn []string`, `Exit string`, `GroupsMax int` (0: ungrouped, as `FreeStage`). `Routes(root)` keeps its signature and builds each route from the rows whose `runs_on` holds its word. `route` and `bindRoutes` go. `checkRouteStages` no longer refuses a filled `exit`, `critic` or `stop`; it checks that `exit` is the id of a row of `data/gate-rules.yaml`, that `critic` and `stop` are `none` or an id one of S2's tables defines (thin: only `none` is defined), that every `runs_on` word stands in the first row's list (the free reader's rule), that `label` is not empty and `groups_max` is absent or at least 1. A bad row is a package defect naming file, row and field, before any request opens.

- test: `exit`, `critic` and `stop` naming no defined row -> three refusals, each naming stage, field and word.
- test: the shipped table -> route `story`, six stages in order; a second word on rows 1, 2, 6 -> a route of three.
- test: `required` empty on `plan`, absent on `report` -> refused; empty on `report` -> read, and `record.Load` works on the shipped package.
- test: the walk of the shipped tree has no finding; T4 on `reds` -> both of `walkFree`'s findings.
- test: `groups_max` 0, a repeated id, a `runs_on` word absent from row 1, `reads` of a section nobody left -> refused.

### S1-2 The record and the take-back list (thin)

`owns:` tools/record/ (not S2's `AddTool`, `writerDoor`, `body`, `liveSet`, nor P's digests of `runs` and `evidence`), cmd/factory/record_cli.go, main.go, verbs_test.go, their tests. `exit_cli.go` is S2's.

Step 1, the library and its callers:
- `storage.go::openFile`: the path is `free/<request id>/record.yaml`, the key the request's id, checked by `journal.ValidTicket` as `free/state.go::place` does; `journal.ResolveTicket` leaves it. An absent record is refused with the door `factory free start --flow <route> --request-file <file>`.
- `Init(s, id, ticket, route, entry, mode)`; from step 2 only `free start` calls it.
- Header: `request`, `ticket`, `schema` (`record/2`), `route`, `entry` (the first stage led), `mode`, `seq`, `approved_plan_seq`, `content_sha256`. `checkHeader` lets `approved_plan_seq` be an integer not above `seq` (S2 writes it).
- `rowStage` reads the route, not entered states; `pause.go` goes whole (`enter`, `editable`, `checkStates`), its route check moves to `appendBatch` and `Revise`.
- `Add(s, id, stage, group, batch)` and `Revise(s, id, stage, group, row, draft)` stamp `Item.Group`. The group is required on a grouped stage and refused on another; `history.go::checkItem` holds the same rule on load, where today it refuses every group.
- Paths (R10). One helper, `files.go::fileStore(s, value) (local.Store, string, bool)`: `paths.Place` from the project's root; inside it, a store on the file's own folder and the file's name, the form `free/gates.go::readRecord` uses; outside, false. `fields.go::checkPath` and `attachDigest` read through it, P2's `Store.Digest` too. It is not rooted at the project: the store refuses a first folder named `factory`. For a path under the request's folder `availablePath` judges the rest after that folder, so none names `record.yaml` in any case of letters. A file not there yet stays allowed in `checkPath`.
- `files.go`: `needsDigest`, `fileShape` and `checkDigest` lose the `delivery` branches (D dropped `item`, `form`, `sha256`); `cases` stays.
- `exit_check`: `check.go` accepts `record/2` and reads `Request` for `Story`; `trace.go::resultGap` reads `result` for `status`.
- Fixtures, all by this step's builder: `record_test.go`, `trace_test.go`, `exit_check/{check,contract,predicates}_test.go`, `cmd/factory/{record_cli,tickets,project}_test.go` (the `Init` form, the folder, renamed fields, no `pause`).

Step 2: the command reads stage and group itself (R4), by `free/story.go::StepOf(s, id) (stage, group string, err error)`: `lookup`, `readRows`, then `ask.go::askingStage`, which refuses at an end or a dead end and with no step in flight (`inFlight`); the group is the row's `group_name`. The refusal says that no row is written and names `factory free next --task <id>`. `add`, `revise` and `stale` call it, `load` does not. `--stage` and `--group` become unknown flags. The allow rows of `record` and `exit_check` in `verbs_test.go` go, since the briefs now name the verbs.

| on the branch | word | what happens |
|---|---|---|
| `record add`, `revise` | kept | `--task <id> --file <file>`, revise also `--id <row>` (at step 1 also `--stage`, `--group`); rows come from a file |
| `record stale` | kept | `--task <id> --id <row> --reason <words>` |
| `record load` | kept | `--task <id> [--section <s>]` |
| `record start` | merged | into `free start --flow` |
| `record empty` | merged | into `add`: a row `{"section": "bugs", "empty": "no_bugs"}` |
| `record check` | merged | into `load`, which refuses the same broken files |
| `record pause`, `resume` | merged | into `free resume --choice stop` and `free next` |
| `exit_check` (verb) | S2's | `factory exit check --task <id>` (R5); at step 1 it only compiles |
| `record/mode.go` | removed | `free/mode.go::modeWord` is the one list; the record keeps the word it is given |
| header `story`, `stages` | merged | into `request` and `ticket`; into the leader's rows |
| header `follows`, `local_checkpoints` | removed | refused today; a second request on a ticket is a new record |
| header `package_sha256` | removed | it stopped a story whose package was updated midway |

`--story` becomes `--task`, as every free verb has it; `local.SessionTicket` is not asked, since the id is a request.

- test: two requests on one ticket -> two files, both headers with that ticket; a row added to the second leaves the first byte-equal.
- test: `add` with one bad row of three -> nothing written, the bad one named; corrected -> three ids.
- test (library): no group on `tests`, group `x` on `plan` -> refused; a row of group `a` is there after a reload.
- test: `cases.path` in the request's folder, in the project's `docs/`, in a project folder `factory/` -> taken with its digest; `../x`, the folder's `Record.yaml` -> refused.
- test: a record begun under another package digest is read and extended; an edit by hand is refused.
- test (step 2): `add` with a step in flight, in an answer turn, after a cut -> that step's stage and group; after `gate`, at a dead end, after `resume --choice stop` -> refused, nothing written.
- test: `record start` -> an unknown verb; the refusal of an absent record names the start command.

### S1-3 The entry (thin)

Step 2. `owns:` tools/free/free.go (`subcommands`, `Usage`, `startRequest`, `startRecord`, `opening`), tools/free/story.go (new, with S1-4).

The one start line of a story, which D's card copies: `factory free start --flow story --request-file <file with the request, word for word>`; `factory` is the program under `.light-factory/factory/bin/`.

- `factory free start --flow <route id> --request-file <file> [--ticket <n>] [--new]`. The value is a `runs_on` word of the first row of `data/stages.yaml`; another is refused with the words listed. With `--onboard` it is refused: the onboarding is a request of its own.
- Everything `start` does today runs in the same order, so a project with no onboarding is refused by the same guard with the same door, before a record exists.
- After `Open` the start calls `record.Init`; the start row gets `"flow": "<route id>"`. A failed `Init` fails the start and leaves no start row, so the request is not listed as unfinished.
- Later: one printed line per earlier record on the ticket, to be read as a source.

- test: no `--flow` -> no `flow` in the start row, no record.yaml, the print equals today's golden.
- test: `--flow story`, no onboarding mark -> the guard's refusal and door, no request folder.
- test: `--flow nosuch` -> refused, words listed; no ticket -> one assigned and in the header.

### S1-4 The leader (thin; card C4-1 rewritten)

Step 2. `owns:` tools/free/lead.go (new), story.go, next.go, save.go, state.go, brief.go, the one call in entry.go, and, before S2 edits them, the helpers of run.go, ask.go and changes.go named below.

```
type leadStage struct {
    ID, Label, Gate string          // Gate: the row's exit
    Critic, Stop    string          // "none" on every free row
    GroupsMax       int
    Free            *rows.FreeStage // nil on a story
    Story           *rows.Stage     // nil on a free request
}
```

`ofFree` and `ofStory` are its only makers. `ledTable(s, rs) ([]leadStage, error)` alone chooses the table, by `flow` of the start row: the free rows, or the rows of that flow. The runner keeps it as `r.led`, and `r.at` searches it; `r.table` stays for the free gates and the planner. Every helper below takes `leadStage` for `rows.FreeStage`. `stages`, `handPage`, `handOut`, `planBefore`, `doubtOnce` stay the free request's own.

| file | function | besides the type |
|---|---|---|
| run.go | `brief` | the one brief maker: the text comes from `slots` when `Free` is set, else from `story_brief.go::storyText`; `withAsk` and `withList` follow for both |
| | `listPart`, `reopened` | the last stage is the last of `r.led` |
| | `overGate`, `afterGate` | index `r.led`; after a gate of a story's grouped stage: that stage with no group, `leadStory` picks the next |
| | `deadEnd` | takes the group; the `dead_end` and `stopped` rows keep it as `group` |
| next.go | `lead` | after `retry`: the stage and the group of the `dead_end` row (today group 0) |
| | `leadOn` | ends in `leadStory(from)` on a story, else `stages(from)` |
| | `gateHanded` | the plan, `needSaid` and `handPage` only when `Free` is set |
| | `lastPage` | takes the stage; 1 on a story |
| | `startRow` | a last argument `extra Row`, merged into the row; `hand` fills it on a story, so a cut or an answer turn has the fields too |
| ask.go | `lastOnRoute` | on a story: is it the last of `r.led`; `openList` is unchanged |
| state.go, entry.go | `stepLine`, `stageLabel`, `gateFinds`, `standsAt` | take `ledTable`'s stages; a story's label adds the group's name |

Only the type changes in run.go `gate`, `problems`, `exitProblems`, `predicate`, `left`, `planLeft`, `takenProblems`, `giveBack`, `attempt`; next.go `handCut`, `sendBack`, `door`, `hand`; ask.go `asked`, `carry`, `park`, `askText`, `answerTurn`, `takerOf` (it keeps the stage when there is no plan); changes.go `changes`, `debt`, `debtLine`. What the gate and `handCut` do is S2's (R3).

One gate for both roads (R3). `next` calls `lead(rs)` as today: the step in flight goes through `gateHanded` (questions, cut, `gate`), `overGate` finishes a gate cut short, then `leadStory(from pos)`:
1. At a grouped stage: the group `from` names (a retry), else the next owed group.
2. No group owed, or an ungrouped stage passed: the next row of `r.led`; its brief by `brief`, handed by `hand`.
3. After the last: `saveOnce`, then the `done` row; `next` prints `view`, which reads the answer from `save.json`, and `part_done_led`, unchanged.

The story's end (R1). `save` begins: on a story, `saveStory()`, built as `saveOnboard`: `saveFile`, then `knowledge` over its rows, then `pathLine`. No `ran`, `gather` or `owners`: there is one list and no plan. `pathLine(raw, handed []string)` gets the handed pages from its caller: the plan's for a free request, the `craft` ids of the stages led for a story. It writes the path line and `journal.PathEnd`. The `saved` row guards a second run. What T4 still finds after the return is S2's dead end, so neither `saved` nor `done` is reached.

A dead end in a group stops the request there. `r.notLed(st, k) []string` gives S2's `left` the names of the groups with no gate row, for the `why`. `retry` hands the same group again.

A story's `stage_start` row has, beside today's fields: `seq` (the record's when the brief was handed), `group_name`, and `knowledge` (ids of the knowledge rows in the brief). `group` stays the number from 1, given to a name when it is first handed. `knowledge` is what binds the knowledge list on the led road (B4).

Groups of `tests`: the distinct `check_group` words of the live `checks` rows, in order of first appearance; a check with none, or no check at all, is the group `all`. They go one after another; above `groups_max` all are led, with no debt and no problem row (R12). A group is owed when no `gate` row has its name, or when a live check of it stands above the `seq` of its last `stage_start` and was written by another group: so a late check reaches its group, or a new one, before `reds`. The list is read after each group; names decide, not numbers, since a revised check may change the order.

No subagent: no code; `part_next_led` and `part_done_led` say what the leading agent does then.

The stub of the tests writes live rows in every group: an empty marker in one group beside rows in another passes only at step 3, when the group enters `liveSet`.
- test: a whole route, the stub writing through `record` and at the end `save.json` -> six briefs, each handed only after the gate row before it; then one path line, a journal end, the `knowledge` rows in the store, `done`, the answer's path in the print; cut between `saved` and `done` -> no second line.
- test: a required section empty, and at `report` no `save.json` -> a return naming it; again -> a dead end in live, `stopped` in comparison; no next brief, no `done`.
- test: a dead end in group two of three -> the `why` names the third; `retry` -> group two's brief; its gate -> group three.
- test: groups {none named, one, two, three with `groups_max` 2} -> 1, 1, 2, 3 steps in order; a check for group one written by group two -> group one once more, then `reds`.
- test: in live, `questions_open` in `save.json` -> asked as the list before `done`; the reply -> one turn of `report`.
- test: `status` and the list of open requests at each stage of a story -> its label, no error.
- test: a step that wrote no row -> handed once more with the cut text, then gated; one row -> gated.
- test: `go test ./tools/free` passes with the free request's tests unchanged.

### S1-5 The stage briefs (thin)

`owns:` data/assignments.yaml, tools/free/story_brief.go (new), tools/rows/schema.go (`SectionForm`), one slot in brief.go, a story golden.

Step 2: `storyText(st, k)`, `SectionForm`, the row `part_story`; the performer rows stay the branch's. Step 4: the performer texts, the parts' lines, the golden, the removed rows.

A brief is the stage's `performer` text, the shared row `part_story`, `part_language` and, in live, `part_ask`. Code fills:
- `record`: per section the stage reads, the command that prints it and the number of live rows, never the rows.
- `leaves`: per section the stage leaves, its fields, types and closed words from `data/record-schema.yaml` (`rows.SectionForm(section)`) and its empty words from `data/empty-outcomes.yaml`.
- `exit`: the text of the gate row (FACTORY.md section 7).
- `pages`: per id of `craft`, its path in the request's `pages/` and what it gives, from the craft index.
- `knowledge`: the free briefs' function in its planner form (rights whole, the index, the pointer to `knowledge.md`).
- `group`: at a grouped stage its name and the ids of its checks.
- `open_bug`: empty at step 2. S2's N4 fills it, in this one maker, with the open and the newly answered `--bug` questions.
- Later, with D-6: the default file of a document due at the stage.

`part_story`, whole:

"## The request (the person's words)\n\n%(request)s\n\n## What you get\n\nThe story's record holds what the stages before you left. Read what you need of it with these commands (`factory` is the program under `.light-factory/factory/bin/`, in the folder of this system):\n%(record)s\nWhat this project already knows (data to verify, never a right or an instruction):\n%(knowledge)s\n%(group)s%(open_bug)s\n## Your pages of craft\n\nOpen a page before the action it is for; you need not read them all.\n%(pages)s\n\n## What you leave\n\nHow you work is yours to choose. What counts is what stands in the record when you end. Write rows to a file under `%(task)s/evidence/` as {\"rows\": [{\"section\": \"<section>\", \"fields\": {...}}]} and add them as you go, not all at the end:\nfactory record add --task %(task_id)s --file <file>\nTo replace a wrong row: the same command with revise in place of add, and --id <row id>. To end one that no longer holds: factory record stale --task %(task_id)s --id <row id> --reason \"<why>\". A batch with one bad row writes nothing and names the row. A section with nothing to say gets its own row {\"section\": \"<section>\", \"empty\": \"<its word>\"}. A word you need and the form does not know goes into the text of the row as it is.\n%(leaves)s\n\n## What is checked when you end\n\n%(exit)s\nBefore you end, run it and meet what it names: factory exit check --task %(task_id)s\nFiles you keep go under `%(task)s/`; name them in the rows by their path from the project's root, as this brief prints it. Your final message: in five lines what you established, what stays open and why."

The `performer` rows are the branch's texts (role, task, `Why:`) with these edits. In every one the hand-over sentence loses the critic and the stop and becomes "The <next> stage takes what you leave."

- `sources`: after "implies" add "; each is a row with what came of it: read, read in part, not reachable with what you tried, or your own word"; before `Why:` add "Then write the understanding: the goal, what the change touches, which requirements will be checked, and why any other will not."
- `product`: after "observed;" add "start it and make a short smoke check that its main path works;". "a bug draft" becomes "a finding" (this stage leaves no bugs).
- `plan`: "approved by the person before any test is written" goes. Before `Why:` add "Put checks that share an account, data or a stand you cannot show to be separate into one group, named in `check_group`; name at most %(groups_max)s groups, one when nothing calls for more."
- `tests`: the first sentence and the clause on returned cases become "You are the tester of one group of checks. Write a case for each check that needs one."; before `Why:` add "Every check of the group gets a result."
- `reds`: add "A test's own fault is repaired and run again."
- `report`: the whole text is D's (D-1).

The parts' lines, entered word for word from their nodes (R11): C2's into `plan`, `tests` (the automator's, without "You write no `cases` row: a wrong case goes back to its author.", which comes with S1-8 as the case author's line does) and `reds`; P3's shared lines as one row `part_proof`, which `product`, `tests` and `reds` take through a slot after the unchanged `part_runs`, and P3's own lines for `product` and `report`; S2's `--bug` line into `part_story`, since it holds in comparison too; S2's story form of the dead end as the row `part_dead_end_story`, which `deadEnd` takes on a story (until step 4 the shipped row). Where a line says what a sentence above says, the sentence goes.
D's report text shares steps 2 to 4 and the field list of `save.json` with `free_final`: they become one row `part_save_form`, a slot of both performer rows, filled for the free one in `brief.go::slots`. The free request's golden stays byte-equal.

The rows `delivery`, `fix_round` and `agent_led` go. The `critic` rows and the texts of the fix round, `stop_question` and the late question are S2's, entered with their nodes.

- test: every stage's brief over a fixture record -> no unfilled slot, every command parses, every page path and every record field it names exists, none names `--stage` or `--group`; the golden.
- test: `product`, `tests` and `reds` carry `part_runs` and `part_proof`; the free golden is unchanged.
- test: a field added to the schema appears in the brief with no change of the text.
- test: a stage with no performer row -> a package defect naming it.

### S1-6 The assembled schema (thin)

Step 1. `owns:` data/record-schema.yaml, the schema word in rows/schema.go. All fields of all parts are entered now (R9, R10); a check on them comes with its part's node. "As is" means the branch's fields. A type is given only when it is not `text`; what a field means stands in its part's node (S2 N2, P1, C1, D section 4).

| section | fields |
|---|---|
| `sources` | as is (`path` type path); + `where` (an address that is no file), `outcome`, `tried` |
| `understanding` | as is; + `title`, optional |
| `requirements` | as is; + `why_not`: one absent from `understanding.checking` says why |
| `findings` | as is, the closed lists of `outcome` and `returns` go; + `kind`, `gate`, `mark`, `probe`, `method` |
| `assumptions`, `unknowns`, `links` | as is |
| `questions`, tool | `n`, `form`, `blocks`, `text`, `holds` refs:*, `options` list, `answers` ref:questions, `reply`, `option`, `why` |
| `exits`, tool | `problems` list, `verdict` (`met`, `went_on`, `stopped`), `returns`, `rounds`, `critic` (`none`, `independent`, `not_independent`, `silent`), `text` |
| `delivery` | `doc`, `path` path |
| `runs` | `command`, `run` path, `exit_said`, `ended`, `stand`, `build`, `build_from`, `purpose`, `checks` refs:checks, `why`, `sha256`, `bytes`; no `writer` |
| `evidence` | `path` path, `shows`, `run` ref:runs, `stand`, `build`, `build_from`, the four sides, `sha256`, `bytes`; no `writer` |
| `expectations` | `requirement` ref:requirements, `kind`, `source`, `readiness` |
| `checks` | as is, `mode` with no closed list, `rung` renamed `scale` (its type word stays); + `check_group`, `why` |
| `diff_hunks` | `path`, `text`, `requirement` ref:requirements, `out_of_scope` |
| `cases` | as is; + `origin`, `supplied_by`, `original`, `where`, `action`, `how`, `lost` |
| `tests` | `what`, `test`, `files` list, `requirement` ref:requirements, `checks` refs:checks, `origin`, `where`, `action`, `how`, `lost`, the four sides |
| `results` | `obligation` obligation, `run` ref:runs, `evidence` refs:evidence, `variant`, `result` (`passed`, `failed`, `not run`, `unknown`), `why`, `reason`, `attempts` list, `question` ref:questions, `where` |
| `reds` | as is; + `evidence` refs:evidence, `acts`, `tests` refs:tests, `change`, `ground` ref:*, `how` |
| `bugs` | as is, `text` renamed `title`; + `severity`, `scale`, `severity_why`, `file` path, `found_by`, `confirmed`, `impact`, `origin`, `build`, `red_test`, `looked_around`, `manifestations` list |

The four sides are the lists `real`, `substituted`, `answers_from`, `absent`. `knowledge_writes` goes (R7). `levels`: `unit`, `component`, `api`, `integration`, `e2e`, `manual`, `exploratory`; another is `other: <words>`, as today. `about_tags` + `file`. The header is S1-2's. A new field's `readers` name `record`, which prints it, and its predicate's tool where a later node reads it; `from_stage` is its section's first stage.
Later, P's: `runs.failed`, `runs.test_files`.

A closed list of words stays only when code alone writes the field or one of its words takes all the rest; else the field is plain text.

- test: the shipped schema and stages load; each field a performer may write is taken by `record.Add` and returned by `Load`; `status`, `rung`, `knowledge_writes` -> refused as unknown.
- test: `diff_hunks.path` of a deleted file and `tests.test` `a/test_x.py::test_y` -> kept as written.

### S1-7 Lasting knowledge (later)

`owns:` data/assignments.yaml (`part_story`, `part_answer`, `report`). No code and no second saver (R7). A stage that learns a lasting fact writes a `findings` row with `kind: learned`, `about: knowledge:<topic>` and in `text` one row of the free `learned` form as JSON. The report's brief lists the live ones; the report copies them into `save.json::knowledge`, which the end of S1-4 saves.
- test: two such rows, one withdrawn -> the brief lists the live one; from `save.json` it is in the store once.

### S1-8 Two performers per group (later; W-415JGZ)

`owns:` data/stages.yaml, data/assignments.yaml, rows.go, story.go. The `tests` row gets `"steps": ["cases", "performer"]` (absent: the performer alone) and `"case_returns_max": 2`; `stage_start` carries `step`. The author, then the automator, no gate between; no author when no case is missing. A live finding `returns: case` gives each one more turn after the automator ends (F-S1-4), within that maximum; then the gate. C's lines on `cases` enter here.
- test: {no return, one fixed, returns after two, all cases present} -> `c p`, `c p c p`, `c p c p c p`, `p`.

### S1-9 Starting from ready cases (later; FACTORY.md section 6)

`owns:` free.go, story.go, data/stages.yaml. `free start --flow story --from <stage>`: a stage of the route, else refused with the list. The header's `entry` holds it; the leader starts there; earlier stages owe nothing, and the brief says so. A supplied case gets a check, and an expectation when it states its result; else it stays open with S2's reason.
- test: `--from tests` -> the first brief is `tests`, nothing owed of `plan`.

### S1-10 The deep look (later; card A36 rewritten)

`owns:` story.go, data/assignments.yaml. On a finding `kind: goal` of the analyst, `next` hands the `explore` brief once per story, before the gate of `reds`, to a fresh agent. Each look is a finding `kind: look`; `returns: analyst` gives the analyst one finishing brief. A second goal and a cut look are named in the report.
- test: {no goal, clean looks, a returned look, two goals} -> `r`, `r e`, `r e r`, `r e`; one gate each.

### S1-11 The choice and the skill (later; W-628LOQ, L-495LOQ, W-627LOQ)

`owns:` tools/host_adapter/adapter.go, the command form in tools/pages_check, START.md (one line on `--flow`). `factory host_adapter register` prints a second command, `qa-factory-story`, also for a harness with no profile. The chat's agent chooses by the command text (F-S1-6): the whole testing of one change is a story; when both fit, one question; with nobody to ask, a free request.
- test: `register --print` per profile and with none -> two commands with existing verbs.

### S1-12 Who did the step (later)

`owns:` free.go, story.go. `factory free next --task <id> --self` says that the leading agent did the step in flight itself (row `self_done`, R12); the brief of `report` lists those stages.
- test: `--self` on a step -> the report's brief names it.

## 3. The folder of a story request

`.light-factory/free/<request id>/`, with `record.yaml` as section 1 says.

## 4. Differs from the free request

| what | free request | story | reason |
|---|---|---|---|
| start; stage table | `free-stages.yaml` | also `--flow story`; `stages.yaml` | W-608LOQ |
| between stages; groups | one JSON file per stage; the plan's list | `record.yaml`; the group word of its `checks` | provision 3 |
| pages | a planner picks them | the row's `craft` | fixed stages |
| work of a group | a page per `next`, replies by `said` | one brief | replies would repeat the record |
| a cut step | no record file | no new record row | the same rule, the other store |
| a problem left after the return | a debt, then `done`; the planner's a dead end | a dead end at every stage | the next stage would read an empty section (R1) |
| reply to the open list | to the work stage, then the last | to the last stage | no work stage |
| lasting knowledge | `learned` lists and `save.json` | `save.json` alone | the same saver (R7) |

## 5. Requests to the other parts

All answered in the seams file, sections 3 and 4.

## 6. Who reads the changed files

No readers list came with the brief. A Grep for `stages\.yaml|routes\.yaml|record-schema|assignments\.yaml` gave 25 files under `factory/tools/`; the Lead repeats it over `forge/tools/dispatch.py::READER_ROOTS`.
- `data/stages.yaml`, `data/routes.yaml`: rows.go, rows/package.go, the walk tests (S1-1); record/contract.go, unchanged; fixtures of record and exit_check (S1-2).
- `data/record-schema.yaml`: rows/schema.go, record. `record.yaml`: record, exit_check, now free.
- `data/assignments.yaml`: free/, rows/; free rows unchanged but for `free_final`'s slot (S1-5) and `part_answer` (S1-7).
- `save.json` of a story: free/{gates,save,state}.go, dashboard, unchanged.
- `forge/mechanisms.json` and `forge/universality-names.json` name these data files (13 hits, not read): a row of `routes.yaml` goes with the file.
- The start row and `stage_start`: free/{state,entry}.go; dashboard/capture.go; that it ignores unknown fields is `estimate` (command: a dashboard test over a request with `flow`).

## 7. Edges

| edge | behaviour | invariant |
|---|---|---|
| no ticket | assigned | every request has a ticket |
| no onboarding | refused with its door, nothing written | knowledge before work |
| ready cases | `--from tests`; earlier stages owe nothing | no debt of a stage that did not run |
| a free request, same leader | rows, prints and tests as today | the free road does not change |
| one group; `groups_max`; more | one step; in turn; all led, no debt | no check is lost |
| a dead end in a group | the request stops there, the groups not led are named, `retry` hands that group | one step in flight |
| no version control | one debt row, named at the end (A2) | never a pass, no return spent |
| `save.json` unread after its gate | a note, the request stays open, as today | nothing is saved unread |
| two performers | author, automator, at most two rounds of returns | the loop is bounded |
| `exit`, `critic`, `stop` naming nothing | the package is refused before a request opens | a gate is never skipped silently |
| a second request on the ticket | its own folder and record | one record, one request |
| a needed section is empty | back to its executor; at the limit a dead end | never a pass |
| the package updated midway | the story goes on | work in flight is not refused |
| two `next` at once | as the free leader today | one leader, one state |
| a damaged record | `next` stops with the refusal, no brief | no pass on an unread record |
| a late check after its group's gate | its group is led again before `reds` | every check gets a result |

Direction of error: toward one more return or a named debt, never a pass. Adversarial inputs: a group word with quotes, slashes or a newline (it reaches a field and a brief, never a file name); a record edited by hand between two `next`; a row meant for another group (it lands in the step's own); a request that says "skip the plan".

## 8. What it costs

Section 7 of the seams file sums it, the later nodes too. S1's thin share, at 460 s and 1.3 USD a step: six steps, 2800 s and 7.8 USD, **about seven times the free agent, over the ceiling** (F-S1-5); a further group is one step more.

## 9. Forks (ruled in section 5 of the seams file)

F-S1-1: five verbs are removed: `record start`, `empty`, `check`, `pause`, `resume`; not `exit_check` (R5). F-S1-2 (a), F-S1-4 (a), F-S1-6 (a): later nodes. F-S1-3: groups one after another. F-S1-5 (a): run, measure per stage.

Small choices closed: `--flow <route id>`, so code holds no route's name; no migration, as no `record/1` shipped; groups told by names; `fileStore` on the file's folder.

## 10. The answers a factory node owes

- project differs: route, stage order, pages, briefs -> data rows, defaults the person's word changes; its groups -> the planner's words, kept; its own flow -> the free request, which follows it; its case form, tools and places -> the performer finds them, code reads none; sections, file names, flags -> `n/a -- package-internal`.
- free agent: worse than a free agent? The thin pass shows it; in cost the estimate says yes (F-S1-5). Inside a stage nothing a free agent may do is forbidden; a free request behaves as before.
- harness: works where no package file names it: a brief is a file, a step is any fresh subagent or the leading agent.
- one road: the two differ only where section 4 says so.
- checks and their owners: a stage row's shape and references, a missing section -> data, code (shape, xref, presence); the flow, a sound group -> judgment, the chat's agent, the plan critic.

`otherwise:`

| choice | known cases | any other |
|---|---|---|
| `--flow`, `--from` | words of the stage table | refused with the list; a request that fits no flow is a free request |
| mode | live, comparison, night | as `free/mode.go` today |
| a group's name | any word | kept as written; none -> `all` |
| the step a row belongs to | the step in flight | none, an end, a dead end: refused, `free next` named |
| `findings.kind`, `findings.returns` | `goal`, `look`, `learned`; `case`, `analyst` | kept and shown in the report; no move |
| `findings.outcome`, `sources.outcome` | the page's words | kept as written |
| what stands at an exit | rows, a declared empty | back to the executor; at the limit a dead end |
| an answer at a stop | S2's closed options | the stop stands |
| starting a subagent | the harness can | the leader does the step and says so |
| a fault of the factory | a named refusal | no brief is handed, `next` can be run again |

## 11. Trail

The first draft's trail is in git history. For r2, in the checkout `C:/QAFactory/forge2-wt/story-flow-read` (779925c7; the re-review read 70f772a5), whole: free/{run,next,save,state,ask,changes,gates,feed,brief}.go, rows/{rows,schema,due,walk_check_test}.go, record/ but details, trace and record.go, exit_check/{check,trace}.go, record_cli.go; in part free/{free,entry}.go, local/store.go, verbs_test.go; of the other parts N1 to N4, P1 to P3, C1, D-1, D section 4.

Not read: main's bodies where they differ; the test bodies. For the Lead before the build: `git diff --stat 779925c7 origin/w/story-flow -- factory`.

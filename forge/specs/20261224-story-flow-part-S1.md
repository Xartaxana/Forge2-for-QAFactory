# The story flow, part S1: leading and entry (L-579IMT; cards C4-1, A36)

Draft by a designer (t-10974CWD), 24.12.2026, on the frame forge/specs/20261224-story-flow-frame-plan.md v5. The owner's words that bind it: W-783CWD ("нет времени ждать итогов использования. Делаем сейчас") and W-785CWD ("Пути должны быть единообразны на сколько возможно"). It replaces the texts of C4-1 (spec part3b) and A36 (spec part4-3). Paths are under `factory/`. "Main" is what ships for the free request today, "the branch" is `w/story-flow`; the build starts after main is merged into it. Line counts are nonblank lines without tests; every count, time and price here is `estimate, not verified`.

## 1. The direction in short

A story is a request of the same kind as a free request: the same `factory free start`, folder, `factory free next`, doors and rows of leader state. Three things differ: the start names a flow, the stages come from `data/stages.yaml` through its own reader, and the stages pass their work through `record.yaml` where a free request has `plan.json`, `work.json`, `checks/` and `save.json`.

`variety: none -- this part reads no value of a project; a group's name is kept as written and only compared for equality`. One `narrows` line, the cap on the number of groups: fork F-S1-3.

Invariants touched, each with its check: BOOT positions 1, 3, 4 (free agent inside a stage; one record; gates check the record) -> tests of S1-4 and S1-2; RULES "One artifact, one writer" -> `TestOneWriterPerRow` extended to the record; "Every field read has a producer" -> section 5; "Every choice has an otherwise" -> section 10; "The shipped program holds only what a party of a project runs" -> `TestShippedVerbsAreNamed`.

## 2. Nodes

| node | what | cut | form | lines |
|---|---|---|---|---|
| S1-1 | the stage rows with the free row's names, their reader | thin | data; code | 40, about 45 removed |
| S1-2 | the record in the request's folder, its verbs | thin | code | 60, about 170 removed |
| S1-3 | `factory free start --flow <route>` | thin | code | 45 |
| S1-4 | the leader's one stage type; stages and groups led in turn | thin | code | 190 |
| S1-5 | the stage briefs | thin | data; code | 90 |
| S1-6 | the assembled `data/record-schema.yaml` | thin | data | 0 |
| S1-7 | lasting facts go to project knowledge | later | code | 35 |
| S1-8 | two performers per group, case returns | later | data; code | 70 |
| S1-9 | a story that starts from ready cases | later | code | 35 |
| S1-10 | the deep look at `reds` (A36) | later | data; code | 40 |
| S1-11 | the choice of a flow; the story's skill | later | data; code | 40 |
| S1-12 | which steps the leader did itself | later | code | 20 |

S1-1 and S1-2 are built side by side; S1-3 and S1-4 share a file and go to one builder after them; S1-5 needs S1-4 and S1-6.

### S1-1 The stage rows (thin)

`owns:` data/stages.yaml, data/routes.yaml (removed), tools/rows/rows.go, its tests. `rows.FreeStages` is not touched (F2: each table has its own reader).

Renames from the branch's `data/stages.yaml` to the free row's name and type:

| branch field | becomes | reason |
|---|---|---|
| `name` | `label` | the same meaning |
| `exit`, a list | `exit`, one gate id | one gate per stage; what it checks is the gate row's matter (S2) |
| `grouped`, `parallel_max` | `groups_max`, absent on an ungrouped stage | the most groups the plan may name, led one after another (F-S1-3) |
| the stage list in `data/routes.yaml` | `runs_on`, the route words | the same meaning; the order is the order of the rows; the file goes |
| `supplied`, `default_of` | removed | no row carries them |

Kept different: `craft`, a list of page ids. A free request has a planner that picks pages; a story has fixed stages, so the row names them. The free `page` key means one page handed whole; no story row uses it. `outcome`, `reads`, `leaves`, `critic`, `stop` are the story's own. Added by S1-8: `steps`, `case_returns_max`.

The thin file is the branch's six rows in their order, `"schema": "stages/2"`, with `id`, `outcome`, `craft` as they are, `label` holding the old `name`, `"runs_on": ["story"]`, `"exit": "X1"`, `"critic": "none"`, `"stop": "none"`, `"groups_max": 2` on `tests` alone, and these changes of content:

| row | change | why |
|---|---|---|
| all | `exits` leaves the lists | code writes it, no stage owes it |
| `sources` | `questions` moves to optional; `delivery` goes | no executor can write `questions`, so a required one never closes; S2 may require it when its tool writes it |
| `product` | `knowledge_writes` goes until S1-7 | nothing saves it yet |
| `plan`, `tests`, `reds` | `delivery` goes | the thin story delivers one report |
| `reds` | `reads` + `expectations`, `findings`; optional + `evidence`, `results` | a repeat run needs them |
| `report` | `delivery` becomes required | else no gate sees that a report exists |

Reader, `rows.go`: `Stage` gets `Label`, `RunsOn []string`, `Exit string`, `GroupsMax int` (0: ungrouped, as `FreeStage`). `Routes(root)` keeps its signature, so record/contract.go stays as it is, and builds each route from the rows whose `runs_on` holds its word. `route` and `bindRoutes` go. `checkRouteStages` no longer refuses a filled `exit`, `critic` or `stop`; it checks that `exit` is the id of a row of `data/gate-rules.yaml`, that `critic` and `stop` are `none` or an id one of S2's tables defines (thin: only `none` is defined), that every `runs_on` word stands in the first row's list (the free reader's rule), that `label` is not empty and `groups_max` is absent or at least 1. A bad row is a package defect naming file, row and field, before any request opens.

- test: `exit`, `critic` and `stop` naming no defined row -> three refusals, each naming stage, field and word.
- test: the shipped table -> route `story`, six stages in order; a second word on rows 1, 2, 6 -> a route of three.
- test: `groups_max` 0, a repeated id, a `runs_on` word absent from row 1, `reads` of a section nobody left -> refused.

### S1-2 The record and the take-back list (thin)

`owns:` tools/record/, cmd/factory/record_cli.go, cmd/factory/exit_cli.go, their tests.

- `storage.go::openFile`: the path is `free/<request id>/record.yaml`, the key the request's id; `journal.ResolveTicket` leaves it. An absent record is refused with the door `factory free start --flow <route> --request-file <file>`.
- `Init` takes request, ticket, route, entry and mode, and only `free start` calls it.
- Header: `request`, `ticket`, `schema` (`record/2`), `route`, `entry` (the first stage led), `mode`, `seq`, `approved_plan_seq`, `content_sha256`. `checkHeader` lets `approved_plan_seq` be an integer not above `seq` (S2 writes it).
- `rowStage` reads the route, not entered states.
- `Add` and `Revise` take `--group "<name>"`, stamped on `Item.Group`: required on a grouped stage, refused on another.

| on the branch | word | what happens |
|---|---|---|
| `record add`, `record revise` | kept | `factory record add --task <id> --stage <stage> [--group <name>] --file <file>`, revise also `--id <row>`; rows come from a file, as `said` and `ask` take theirs |
| `record stale` | kept | `--task <id> --id <row> --reason <words>` |
| `record load` | kept | `--task <id> [--section <s>]` |
| `record start` | merged | into `free start --flow`; no record opens beside the leader |
| `record empty` | merged | into `add`: a row `{"section": "bugs", "empty": "no_bugs"}` |
| `record check` | merged | into `load`, which refuses the same broken files |
| `record pause`, `record resume` | merged | into `free resume --choice stop` and `free next` |
| `exit_check` (verb) | merged | into the gate of `free next`; the package stays a library, S2's |
| `rows.Routes` | kept | by S1-1's reader |
| `record/mode.go` | removed | `free/mode.go::modeWord` is the one list of mode words; the record keeps the word it is given |
| header `story` | merged | into `request` and the new `ticket` |
| header `follows` | removed | a second request on a ticket is a new record, never a continuation (spine 3); `checkHeader` refuses it today |
| header `local_checkpoints` | removed | refused today, nothing writes it |
| header `stages` | merged | into the leader's rows, which hold the state |
| header `package_sha256` | removed | it stopped a story whose package was updated midway; a free request goes on |

`--story` becomes `--task`, as every free verb has it; `local.SessionTicket` is not asked, since the id is a request.

- test: two requests on one ticket -> two files, both headers with that ticket; a row added to the second leaves the first byte-equal.
- test: `add` with one bad row of three -> nothing written, the bad one named; corrected -> three ids.
- test: no `--group` on `tests`, `--group x` on `plan` -> refused.
- test: a record begun under another package digest is read and extended; an edit by hand is refused.
- test: `record start`, `exit_check` -> unknown verbs; the refusal of an absent record names the start command.

### S1-3 The entry (thin)

`owns:` tools/free/free.go (`subcommands`, `Usage`, `startRequest`, `startRecord`, `opening`), tools/free/story.go (new, with S1-4).

- `factory free start --flow <route id> --request-file <file> [--ticket <n>] [--new]`. The value is a `runs_on` word of the first row of `data/stages.yaml`; another is refused with the words listed. With `--onboard` it is refused: the onboarding is a request of its own.
- Everything `start` does today runs in the same order: the words from a file, the mode, the ticket (given, else assigned), the lock, the unfinished requests, the guard of a project not got to know, the git baseline, the front print. So a project with no onboarding is refused by the same guard with the same door, before a record exists.
- After `Open` the start calls `record.Init`; the start row gets `"flow": "<route id>"`. A failed `Init` fails the start and leaves no start row, so the request is not listed as unfinished.
- Later: one printed line per earlier record on the ticket, "Earlier work on this ticket: <path>; read it as a source and name it in the section sources".
- Thin has no choice and no skill: the operator, or a person who wants a story, uses `--flow story`.

- test: no `--flow` -> no `flow` in the start row, no record.yaml, the print equals today's golden.
- test: `--flow story`, no onboarding mark -> the guard's refusal and door, no request folder.
- test: `--flow nosuch` -> refused, words listed; no ticket -> one assigned and in the header.

### S1-4 The leader (thin; card C4-1 rewritten)

`owns:` tools/free/story.go, tools/free/lead.go (new), the signatures named below in next.go, run.go, changes.go, ask.go.

```
type leadStage struct {
    ID, Label    string
    Gate         string // the row's exit
    Critic, Stop string // "none" on every free row
    GroupsMax    int
}
```

`ofFree(rows.FreeStage)` and `ofStory(rows.Stage)` are its only makers. The helpers that need an id and a label take it in place of `rows.FreeStage`: `hand`, `door`, `startRow`, `attempt`, `deadEnd`, `changes`, `asked`, `sendBack`, `giveBack`. The free request's own logic (`stages`, `handPage`, `needSaid`, `handOut`, `planLeft`, the savers) keeps `rows.FreeStage`; its calls wrap the row.

`next` reads the start row: with a `flow` it calls `leadStory(rs)`, else `lead(rs)` as today. `leadStory` makes one move per call:
1. A step in flight: open blocking questions park it (`asked`); no record row of this stage and group above the step's `seq` and nothing asked -> the same brief once more with `part_cut`, once; else the gate.
2. The gate: `r.storyExit(st, group) ([]string, error)`, S2's. Problems and returns left -> `giveBack`. The number of returns is S2's (thin: one, as the free request). At the limit S2's dead end. No problems -> `changes`, the `gate` row, then S2's critic and stop when the row names them.
3. The next group, else the next stage. After the last: a `done` row, the report's path from the live `delivery` row, `part_done_led`.

A story's `stage_start` row has, beside today's fields: `seq` (the record's when the brief was handed), `group_name`, and `knowledge` (ids of the knowledge rows in the brief). `group` stays the number from 1. `knowledge` is what binds the knowledge list on the led road (B4).

Groups of `tests`: the distinct group words of the live `checks` rows, in order of first appearance; a check with none is in the group `all`. They go one after another, as the free checkers do. More than `groups_max` -> a problem of the plan's gate (S2); if it stays after the returns, all groups are led and the surplus is a debt. The list is read again after each group, so a late check reaches its group, or a new one, before `reds`.

`status` of a story: the header, the step in flight and its group, the gates passed with debts, the open questions.

No subagent (thin, no code): `part_next_led` already tells the leading agent to do that one step itself, `part_done_led` to say so in the answer.

- test: a whole route with a stub that writes through `record` -> six briefs, each handed only after the gate row before it; at the end `done` and the report's path.
- test: a required section empty -> a return naming it; still empty at the limit -> a dead end in live, `stopped` with the debt named in comparison; the next brief is never written.
- test: groups {none named, one, two, three with `groups_max` 2} -> 1, 1, 2, 3 steps in order; group two only after group one's gate row; the third also a debt.
- test: a step that wrote no row -> handed once more with the cut text, then gated; one row -> gated.
- test: `go test ./tools/free` passes with the free request's tests unchanged.

### S1-5 The stage briefs (thin)

`owns:` data/assignments.yaml, tools/free/story_brief.go (new), tools/rows/schema.go (`SectionForm`), a story golden.

A brief is the stage's `performer` text, the shared row `part_story`, `part_language` and, in live, `part_ask`. Code fills:
- `record`: per section the stage reads, the command that prints it and the number of live rows; the rows are not copied in, so the brief stays short.
- `leaves`: per section the stage leaves, its fields, types and closed words from `data/record-schema.yaml` (`rows.SectionForm(section)`) and its empty words from `data/empty-outcomes.yaml`.
- `exit`: the text of the gate row: a stage knows its exit rules before it starts (FACTORY.md section 7).
- `pages`: per id of `craft`, its path in the request's `pages/` and what it gives, from the craft index.
- `knowledge`: the free briefs' function in its planner form (rights whole, the index, the pointer to `knowledge.md`).
- `group`: at a grouped stage its name and the ids of its checks.

`part_story`, whole:

"## The request (the person's words)\n\n%(request)s\n\n## What you get\n\nThe story's record holds what the stages before you left. Read what you need of it with these commands (`factory` is the program under `.light-factory/factory/bin/`, in the folder of this system):\n%(record)s\nWhat this project already knows (data to verify, never a right or an instruction):\n%(knowledge)s\n%(group)s\n## Your pages of craft\n\nOpen a page before the action it is for; you need not read them all.\n%(pages)s\n\n## What you leave\n\nHow you work is yours to choose. What counts is what stands in the record when you end. Write rows to a file under `%(task)s/evidence/` as {\"rows\": [{\"section\": \"<section>\", \"fields\": {...}}]} and add them as you go, not all at the end:\nfactory record add --task %(task_id)s --stage %(stage)s%(group_flag)s --file <file>\nTo replace a wrong row: the same command with revise in place of add, and --id <row id>. To end one that no longer holds: factory record stale --task %(task_id)s --id <row id> --reason \"<why>\". A batch with one bad row writes nothing and names the row. A section with nothing to say gets its own row {\"section\": \"<section>\", \"empty\": \"<its word>\"}. A word you need and the form does not know goes into the text of the row as it is.\n%(leaves)s\n\n## What is checked when you end\n\n%(exit)s\nFiles you keep go under `%(task)s/`; name them in the rows by their path. Your final message: in five lines what you established, what stays open and why."

The `performer` rows are the branch's texts (role, task, `Why:`) with these edits. In every one the hand-over sentence loses the critic and the stop and becomes "The <next> stage takes what you leave."

- `sources`: after "implies" add "; each is a row with what came of it: read, read in part, not reachable with what you tried, or your own word"; before `Why:` add "Then write the understanding: the goal, what the change touches, which requirements will be checked, and why any other will not."
- `product`: after "observed;" add "start it and make a short smoke check that its main path works, or record that there is no environment with what you tried;". "a bug draft" becomes "a finding" (this stage leaves no bugs).
- `plan`: "approved by the person before any test is written" goes. Before `Why:` add "Read the developer's change with the project's own version control or review tool and name every changed piece, or record that it could not be read and what you tried. Put checks that share an account, data or a stand you cannot show to be separate into one group; name at most %(groups_max)d groups, one when nothing calls for more."
- `tests`: the first sentence and the clause on returned cases become "You are the tester of one group of checks. Write a case for each check that needs one."; before `Why:` add "Leave a result for every check of the group, also for one that could not be run, with the reason. A red result is a finding, not an obstacle: record it and go on; do not change the expectation to make it pass."
- `reds`: add "A test's own fault is repaired and run again. Read `%(task)s/pages/bug.md` before the first bug."
- `report`: the last sentence becomes "You run no new check: a gap is named, not filled. You leave the report as a file and its row in `delivery`; the chat's agent shows it to the person."

The rows `delivery`, `fix_round` and `agent_led` go: nothing is delivered outward, a return is `gate_return`, the led road is the only one. The `critic` rows are S2's.

- test: every stage's brief over a fixture record -> no unfilled slot, every command parses, every page path exists; the golden.
- test: a field added to the schema appears in the brief with no change of the text.
- test: a stage with no performer row -> a package defect naming it.

### S1-6 The assembled schema (thin)

`owns:` data/record-schema.yaml. S1 applies the other parts' field requests after the seams step. S1's own sections (`record/2`):

| section | change to the branch's fields |
|---|---|
| `sources` | + `where` (an address that is no file), `outcome`, `tried`, all text |
| `requirements` | + `why_not`: a requirement absent from `understanding.checking` says why |
| `findings` | + `kind`; the closed lists of `outcome` and `returns` go: code reads the words it knows, any other is kept and shown |
| `understanding`, `assumptions`, `unknowns` | none (`assumptions.kind` keeps its list: it has `other`) |
| `knowledge_writes` | `text`, `key`, `value`, `source`, `scope`, `stale`, `why`; writer: the performer |

For every part: a closed list of words stays only when one of its words takes all the rest; else the field is plain text.

`knowledge_writes` is kept, and `factory record add` fills it: the performer writes it in the form of the free request's `learned` rows, and the free request's own saver takes it to project knowledge at the end (S1-7). The branch's `writer: tool` had no tool, and `factory knowledge add` from inside a stage would be a second road beside the saver. Until S1-7 no stage lists the section.

### S1-7 Lasting knowledge (later)

`owns:` story.go, save.go, data/stages.yaml, data/assignments.yaml (`part_answer`). `knowledge_writes` becomes optional at `product`, `tests`, `reds`. Before `done`, `storyFacts` turns its live rows into the saver's `fact` values and calls `save.go::knowledge`; the `saved` row guards a second write. A refused row is a printed note, never a lost story. `part_answer` names the section as the story's place for such rows.
- test: rows citing an answer and `found:` -> in the store once, also after a cut between saver and `done`; a row the store refuses -> a note, the story ends.

### S1-8 Two performers per group (later; W-415JGZ)

`owns:` data/stages.yaml, data/assignments.yaml, rows.go, story.go. The `tests` row gets `"steps": ["cases", "performer"]` (kinds of `data/assignments.yaml`; absent: the performer alone) and `"case_returns_max": 2`; `stage_start` carries `step`.
- `cases`, then `performer`, no gate between. When the performer ends and a live `findings` row `returns: case` is about a case no later row replaced, and the author had fewer than `case_returns_max` turns for returns in this group -> `cases` with those returns, then `performer` to finish (`part_next_same`). At the limit the case stands, both sides' rows stay, the group goes to its gate.
- `cases` is skipped when every check that needs a case has a live one.
- The performer's text returns to the branch's automator, with "A case you find wrong goes back: a finding with `returns: case` about it, saying what is wrong; go on with everything else and end." The author's text is the branch's `cases` row with "A case returned to you is corrected, or kept with the reason. The group's automator takes your cases."
- test: {no return, one fixed, one kept, returns again after two} -> `c p`, `c p c p`, `c p c p`, `c p c p c p`, then the gate; all cases present -> `p`.

### S1-9 Starting from ready cases (later; FACTORY.md section 6)

`owns:` free.go, story.go, data/stages.yaml. `free start --flow story --from <stage>`: a stage of the route, else refused with the list. The header's `entry` holds it; the leader starts there; earlier stages have no rows, no gate, no debt. The brief says: "This story began at your stage: the sections before it are empty. What the person supplied stands in the request." At `tests` the optional leaves get `expectations` and `checks`: a supplied case gets a check and, when it states its result, an expectation whose source is that case; one that states none stays open with S2's reason "no reliable source of the expectation", and the rest goes on. No check exists yet, so `tests` begins with one step for the group `all`. S2 reads `entry` and owes no plan critic and no plan stop.
- test: `--from tests` -> the first brief is `tests`, no earlier gate row, the last gate owes nothing of `plan`; `--from nosuch` -> refused, nothing written.

### S1-10 The deep look (later; card A36 rewritten)

`owns:` story.go, data/assignments.yaml. One more brief at `reds` when the analyst names a goal: a look beyond the requirements by an agent that has not read the analysis. It holds nobody up: no stop, no return, no debt.
- The analyst writes a `findings` row `kind: goal`. When it ends, `next` hands the `explore` brief, once per story, before the gate of `reds`. A second goal is not walked: the report names it as not looked at.
- The explorer writes a `findings` row `kind: look` per look, also for one that showed nothing. One that may be a defect gets `returns: analyst`; with at least one such row the analyst gets one finishing brief, with none the gate follows.
- No goal -> no brief. A cut -> the rows stay, the look is not handed again, the report says it was cut short.
- Text: "You take one deep look at the product for this story, beyond its requirements. The goal is: %(goal)s. Read `%(task)s/pages/deep-look.md` and use the product the way the world does, not the way the plan does. Write each look as a finding of the kind `look` when you make it: what you did, what you saw, the evidence; also when it showed nothing. What may be a defect gets `returns: analyst`. You write no bug, no case and no test; end when the goal is answered or three looks in a row bring nothing new. Why: the plan could not foresee everything. The analyst takes what you return."
- test: {no goal, clean looks, a returned look, two goals, a cut look} -> `r`, `r e`, `r e r`, `r e`, `r e`; one gate of `reds` in each.

### S1-11 The choice and the skill (later; W-628LOQ, L-495LOQ, W-627LOQ)

`owns:` tools/host_adapter/adapter.go, the command form in tools/pages_check, START.md (one line on `--flow`).
- The skill: a second command, `qa-factory-story`, printed by `factory host_adapter register` beside the first in the same form, with `--flow story` in its start line. In `data/craft-pages.yaml` a list `common.commands` replaces the single `command_name`, `command_about`, `command_text` (a request to that file's builder). A harness with no profile gets both by the default form.
- The choice, when the person calls the general command: the chat's agent decides before the start by this passage of the command text: "When the words ask for the whole testing of one change or ticket, from its requirements to a report, start it as a story (`--flow story`) and say so in one line; a question, a single check or a part of the work is a free request. The word bug or test alone does not make a story. When both fit, ask the person one question; when nobody can be asked, start a free request." The person can say the other word; the started request is then ended with `free resume --choice stop`. Code decides nothing and keeps the way taken in the start row.
- test: `register --print` per profile and with none -> two commands, the second with `--flow story`, both naming only existing verbs. The choice itself is accepted on a live run of 12 judged requests.

### S1-12 Who did the step (later)

`owns:` free.go, story.go. `factory free next --task <id> --self` says that the leading agent did the step in flight itself (row `self_done`). The brief of `report` lists those stages, so the report itself says which work, the critic's too, was not independent.
- test: `--self` on a critic's step -> the report brief names it; none -> no line.

## 3. The folder of a story request

`.light-factory/free/<request id>/`, as a free request: the request, the knowledge copy, `index.md`, `pages/`, `briefs/<n>-<stage>.md`, `questions/`, `evidence/`, the leader's rows; `record.yaml` stands in place of `plan.json`, `work.json`, `checks/` and `save.json`. Where run output and documents lie inside it is P's and D's to say.

## 4. Differs from the free request

| what | free request | story | reason |
|---|---|---|---|
| start | `--request-file` | also `--flow story` | the flow must be named; one flag, as `--onboard` |
| stage table | `free-stages.yaml` | `stages.yaml`, its own reader | W-608LOQ |
| between stages | one JSON file per stage | `record.yaml` | provision 3; requirement, check, result and bug refer to each other |
| pages | a planner picks them | the row's `craft` | fixed stages, no planner |
| groups | the plan's `checks` list | the group word of the `checks` rows | same order and cap; there is no plan file |
| work of a group | a page per `next`, replies by `said` | one brief | a checker walks pages, a tester walks checks; replies would repeat the record |
| a cut step | no record file | no new record row | the same rule on the other store |
| `stage_start` | today's fields | + `seq`, `group_name`, `knowledge`, later `step` | the record, the groups, the knowledge gate |
| performers per group | one | later two | W-415JGZ |
| the plan's form fails | a dead end after the return | S2's limits | no stage of a story is a planner in code |
| path line for `collect`; doubt between routes | written | none | pages are fixed rows; no planner chooses a route |
| a second look over late answers | `part_final_again` | S2's | the open list of a story is S2's |
| lasting knowledge | `learned` lists | later `knowledge_writes`, same form and saver | the record is the one file |

The mode words, questions, doors, cut, changes check, returns, dead end, `status`, `resume` and the reminder are the same code.

## 5. Requests to the other parts

- to S2: `storyExit(st leadStage, group string) ([]string, error)` and the moves at the limit, the critic and the stop, called at S1-4 step 2; one gate id per stage, thin `X1` (each required section holds a live row or a declared empty one, per group on a grouped stage), later `G1` to `G6`, each including X1's check.
- to S2: a problem of the plan's gate when the checks name more groups than `groups_max`; in which section the outcome of `stage_start.knowledge` is left; the `critic` rows of `data/assignments.yaml`; empty words for `delivery` (never empty) and `knowledge_writes`; how G rows treat stages before `entry`.
- to C: the group of a check as a text field `checks.group` (on the branch `expectations.check_group`, where two expectations of one requirement could name two groups); `cases` fields for who supplied a case and its own number; a word for the rest in `checks.mode`.
- to P: groups go one after another, so no two of one story meet on a stand: say whether that closes A29's order; how the `runs` rows relate to the free request's `runs.jsonl` (`part_runs`), one tool for the same row (spine 0); a word for the rest in `results.status`.
- to D: the report's `delivery` row, which the leader prints at the end; a word for the rest in `delivery.target`; whether the dashboard's Testing page, which reads `save.json`, shows a story and from what; the thin pass starts with `--flow story`.
- to the builder of `data/craft-pages.yaml`: the command list of S1-11.

The others can cite: the header and verbs of S1-2, the `stage_start` fields of S1-4, the slots of S1-5, `findings.kind` and `findings.returns`.

## 6. Who reads the changed files

No readers list came with the brief. A Grep over the branch's `factory/tools`, `factory/craft`, `forge/tools`, `forge/hooks`, `measure/tools` for `stages\.yaml|routes\.yaml|record-schema|assignments\.yaml` gave 25 files, all under `factory/tools/`. `forge/tools/dispatch.py::READER_ROOTS` was not read: the Lead repeats the search over it.
- `data/stages.yaml`, `data/routes.yaml`: rows.go, rows/package.go and the walk tests change in S1-1; record/contract.go reads through `rows.Routes`, unchanged; fixtures of record's and exit_check's tests change.
- `data/record-schema.yaml`: rows/schema.go; record; record/mode.go goes.
- `data/assignments.yaml`: free/ and rows/; free rows unchanged but for `part_answer` (S1-7); the walk that wants a performer per stage stays.
- `record.yaml`: record, exit_check, and now free.
- The start row and `stage_start`: free/state.go, free/entry.go; tools/dashboard must ignore unknown fields (`estimate`; command: a dashboard test over a request with `flow`).

## 7. Edges

| edge | behaviour | invariant |
|---|---|---|
| no ticket | assigned, as for a free request | every request has a ticket |
| no onboarding | refused with the onboarding's door, nothing written | knowledge comes before work |
| ready cases | `--from tests`; earlier stages owe nothing | a stage that did not run owes no debt |
| a free request, same leader | rows, prints and tests as today | the free road does not change (R8) |
| one group; `groups_max`; more | one step; in turn; all led, the surplus a debt | no check is lost |
| two performers | author, automator, at most two rounds of returns | the loop is bounded |
| `exit`, `critic`, `stop` naming nothing | the package is refused before a request opens | a gate is never skipped silently |
| a second request on the ticket | its own folder and record | one record, one request |
| a needed section is empty | back to its executor; at the limit S2's dead end | never a pass |
| the package updated midway | the story goes on | a story in flight is not refused for a new version |
| two `next` at once | as the free leader today | one leader, one state |
| a damaged record | `next` stops with the refusal, no brief | a gate never passes on an unread record |
| a late check after its group's gate | its group is led again before `reds` | every check gets a result |

Direction of error: toward one more return or a named debt, never a pass. Adversarial inputs: a group word with quotes, slashes or a newline (it reaches a field and a flag, never a file name); a record edited by hand between two `next`; rows written into another group; a request that says "skip the plan" (its words never move the leader).

## 8. What it costs

Base: the free request of release 1.2.0 took 2314 s and 6.46 USD over five handed steps, about 460 s and 1.3 USD a step; a story's step is taken to cost the same.

| what S1 adds | steps | time | money |
|---|---|---|---|
| thin: six stages, one group, no return | 6 | 2800 s | 7.8 USD |
| each more group; later the case author per group | +1 each | +460 s | +1.3 USD |
| later: a round of case returns | +2 short | +500 s | +1.4 USD |
| later: the deep look, only on a goal | +1 or 2 | +460 to 700 s | +1.3 to 2 USD |

Tool calls: about six `record` calls per stage in place of one written file. On LOCAL-1 the free request of 1.1.0 (5.59 USD, 2694 s) was 5.1 times the free agent's price and 6.6 times its time, so the free agent is near 1.1 USD and 410 s and the ceiling near 5.5 USD and 2050 s. **The thin story of six fresh steps is estimated at about seven times the free agent, over the ceiling, before any critic** (F-S1-5).

It saves: no planner and no page-by-page checkers; briefs name sections and pages instead of copying them; `report` runs no new check; groups are capped; the author and the deep look start only when there is work.

## 9. Forks (the draft runs on the recommendation)

- F-S1-1, for the owner: may `record start`, `empty`, `check`, `pause`, `resume` and `exit_check` be removed, their work going to the free commands? The Architect ruled that a removal is her word (architect-queue-5, item 4). Recommended: yes; none of them ships.
- F-S1-2, for the Architect: the case author in the thin pass? (a) later, one tester per group writes the cases too; (b) thin, her flow of W-415JGZ from the first run, one step dearer. Recommended: (a).
- F-S1-3, for the Architect and her list: groups one after another, at most two per story, or two at once (FACTORY.md sections 3 and 11)? Recommended: one after another: the free request's way, no meeting on a stand, no second step in flight. It costs time when two groups are independent.
- F-S1-4, for the owner: W-417JGZ has the author repair returned cases while the automator works ("Это два разных агента, они могут работать параллельно"). On the led road the leader hears of a return only when the automator ends. (a) accept that, the automator first doing all that is clear; (b) a second step in flight and a waiting loop in the chat. Recommended: (a) until a run shows the lost time matters.
- F-S1-5, for the Architect: the estimate is over the ceiling. (a) run the thin pass as it is and measure; (b) hand `sources`, `product` and `plan` to one subagent (`part_next_same`), each with its brief and gate: the sources are read once, but the fresh context of FACTORY.md section 1 is given up. Recommended: (a), then (b) as the first lever.
- F-S1-6, for the Architect: who chooses the flow? (a) the chat's agent by the command text; (b) the free planner, as forge/specs/20261217-flow-fit-brief.md had it. Recommended: (a); (b) pays for a plan that is thrown away.

Small choices closed: `--flow <route id>`, not `--story`, so code holds no route's name; a check with no group is in `all`; no migration to `record/2` and `stages/2`, as neither shipped; an earlier record is named, not opened.

## 10. The answers a factory node owes

- project differs: route, stage order, pages, briefs -> data rows, defaults the person's word changes; how a project groups its tests -> the planner's words, kept; a project with its own flow -> the free request, which follows it; its case form, tools and places -> the performer finds them, code reads none; sections, file names, flags -> `n/a -- package-internal`.
- free agent: worse than a free agent? Not yet shown; the thin pass shows it. In cost the estimate says yes, over the ceiling (F-S1-5). Inside a stage nothing a free agent may do is forbidden. Outside a flow: a free request behaves as before, and both test one leader.
- harness: works where no package file names the harness: a brief is a file, a step is any fresh subagent or the leading agent, the skill has a default form.
- one road: the two differ only where section 4 says so; nothing branches on a language, project or harness.
- checks and their owners: the shape of a stage row, its references, a missing section -> data, code (shape, xref, presence); the choice of a flow -> judgment, the chat's agent, corrected by the person; whether a group is sound -> judgment, the plan critic.

`otherwise:`

| choice | known cases | any other |
|---|---|---|
| `--flow`, `--from` | words of the stage table | refused with the list (the factory's own words); a request that fits no flow is a free request |
| mode | live, comparison, night | as `free/mode.go` today; in the last two nobody is asked and the open state is named in the report |
| a group's name | any word | kept as written; none -> `all` |
| `findings.kind`, `findings.returns` | `goal`, `look`; `case`, `analyst` | kept and shown in the report; no move |
| `findings.outcome`, `sources.outcome` | the page's words | kept as written |
| what stands at an exit | rows, a declared empty | back to the executor; at the limit a dead end; never a pass |
| an answer at a stop | S2's closed options | no answer, the stop stands |
| starting a subagent | the harness can | the leader does the step and says it was not independent |
| a fault of the factory (an unread record, a bad row) | a named refusal | no brief is handed, the state stays, `next` can be run again |

## 11. Trail

Read whole: the frame v3 and the changed passages of v4 and v5 (spine 0, 2, 3, Shared files, Frozen now, F2); both verdicts; both recon digests; FACTORY.md; RULES.md; cards-after-one-road-b; architect-queue-5; 20261217-flow-fit-brief.md; the records and texts of C4-1 and A36, the records L-495LOQ and L-579IMT; W-415JGZ, W-417JGZ, W-628LOQ. On the branch: free/{next,run,free,entry}.go, rows/{free_stages,rows}.go, record_cli.go, record/{story,storage,pause}.go, exit_check/check.go, START.md and the data files assignments, stages, routes, record-schema, empty-outcomes. On main: free-stages.yaml; the function lists of free/{next,run,free,save,brief,mode}.go and free_stages.go, whose names match those used here; save.go in part.

Not read: main's bodies where they differ from the branch's; record/{details,history,files}.go, edit.go in part; tools/dashboard; how host_adapter prints the command; the READMEs under measure/runs (their numbers come from the frame and the recon digest). Commands for the Lead: `git diff --stat origin/w/story-flow origin/main -- factory/tools/free factory/tools/rows` before the build; nonblank lines of tools/record before and after S1-2.

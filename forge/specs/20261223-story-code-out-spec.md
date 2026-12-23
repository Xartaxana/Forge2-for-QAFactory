# The story flow's code leaves the shipped factory

Owner's word W-748IMT: the story flow does not work yet, so its code lies on its own branch and does not stand in the way of what we ship. It replaces W-691IMT item 3.

## Fact

Nothing a person or an agent reads names the two commands: `cmd/factory/verbs_test.go::TestShippedVerbsAreNamed` allows `record` and `exit_check` as idle. The free request takes one thing from this code, the mode word (`tools/record/mode.go::ModeWord`, called by `tools/free/free.go::start`), and through it reads four data files of the story at every `free start`.

## What leaves

| What | Where |
|---|---|
| The story record | `tools/record` whole, its tests; `cmd/factory/record_cli.go`, its tests, its row in `main.go::commands` |
| The stage exit check | `tools/exit_check` whole, its tests; `cmd/factory/exit_cli.go`, its row in `main.go::commands` |
| Stages and routes of the story | `tools/rows`: `Routes` and all that only it, `ReadSchema` or the walk tests of the story use (`rows.go` but `table`, `identifier` and what `FreeStages` needs; `schema.go`; `due.go`; `walk_data.go`; `pages.go`, `package.go` when no reader is left) |
| Data | `stages.yaml`, `routes.yaml`, `record-schema.yaml`, `empty-outcomes.yaml`; the rows of `assignments.yaml` no code of the free request asks for (`performer` of the six story stages, `cases`, `critic`, `explore`, `delivery`, `fix_round`, `agent_led`); the rules X1 and X7 of `gate-rules.yaml` with their two predicates and `Implied` |
| The journal's reading of story folders | `local.Store.TicketDetails`, its wiring in `cmd/factory/project.go`, `journal/commands.go::mergeStory`, `journal/tickets.go::storyFolders` and the one caller of each |
| The install's look at story folders | `tools/install/swap.go`, the reading of `stories`, when nothing but a story launch can make it refuse |
| The idle rows | `verbs_test.go`: `allow` becomes empty |

A symbol is judged by its readers, not by this table: what the free request, onboarding, the dashboard, knowledge, install or the journal still reads stays, and the report names it.

## What stays

- The free request's own record, `.light-factory/free/<request>/` (plan, work, checks, save, `stages.jsonl`), and its gates T1-T5: code of `tools/free`, no part of the story record. It is how its stages hand work on.
- The ticket of a request: `FACTORY_STORY`, `--ticket`, `--story`, `journal tickets`, `refile`, the journal's `story` field of `path_end`. These serve the free request.
- Craft pages, `RULES.md` and `forge/FACTORY.md`: how the story flow is meant to work is design, not code. `FACTORY.md` gets one sentence in the section that names `routes.yaml`: the code lies on the branch `w/story-flow`.
- `ModeWord` moves into `tools/free` with its test; the words (`live`, `comparison`, `night`) become a short list in code, the refusal keeps its text. No new data file.
- Package checks that today run only through `Routes` (`packageFiles`, `loadOtherData`, the craft index, profiles): say in the report which of them the free request, install or a test still makes. Where a check of a file the free request reads would be lost, keep it at the place that reads the file; never keep `Routes` for it.

## Edges

- `factory record` and `factory exit_check` answer as any unknown command: the usage table, exit 2.
- A project that holds a `.qa-factory/stories` folder, an empty one, a file by that name: `free start` and `journal tickets` work and leave it alone.
- A journal line with a `story` value is read as before; the ticket is still held.
- `FACTORY_MODE` absent, `live`, `comparison`, `night`, any other word: as before.
- An upgrade from 1.1.0: `factory install` over a package that holds the four data files leaves none behind (or say how install treats a file the new package lacks).

## Tests

Tests of the code that leaves go with it. A test that proved something about the free request through the story's code is rewritten on the free request's own code, never dropped. No new test beyond the edges above.

Expected: about 1,900 nonblank Go lines and about 1,300 test lines fewer, about 30 KB of data fewer; about 25 lines added.

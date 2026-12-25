# Story and free request: one thing done in two ways (the list of pull request 175)

Copied on 25.12.2026 from the text of pull request 175 (cloud Lead session bbaf1360, the merge of main into `w/story-flow`), where four read-only scouts collected it. Kept here as the carrier for the design's check against the owner's word W-785CWD (uniform roads).

## Where the story's code and the free request's code do the same thing in two ways

For the owner's word "the roads should be uniform as far as possible". A list only: no code is changed for it here. Read on this branch after the merge; the free side is main's. Collected by four read-only scouts, each symbol checked against the tree.

### Stage table and its readers

- story: `factory/data/stages.yaml::rows` with `factory/data/routes.yaml::rows` | free: `factory/data/free-stages.yaml::rows` | two stage tables. Story: six rows (sources, product, plan, tests, reds, report) with keys `id, name, outcome, reads, leaves, craft, exit, critic, stop, grouped, parallel_max`, and the order of a route kept apart in `routes.yaml` (one row, `story`). Free: five rows (free_plan, free_onboard, free_execute, free_check, free_final) with keys `id, label, runs_on, exit, page, test_page, view_page, onboarding, questions_max, onboarding_version, groups_max`; no routes file: the order is the row order and a route is a word of the row's `runs_on`.
- story: `factory/data/stages.yaml::rows[].name` | free: `factory/data/free-stages.yaml::rows[].label` (read by `factory/tools/free/state.go::stageLabel`) | two key names for a stage's human name.
- story: `factory/data/stages.yaml::rows[].grouped` and `parallel_max` | free: `factory/data/free-stages.yaml::rows[].groups_max` (read by `factory/tools/free/run.go::runner.stageGroups`) | two ways to say a stage runs in groups: a flag plus a parallel cap against one maximum of checker groups.
- story: `factory/data/stages.yaml::rows[].exit` (an empty list in every row; the gate rows are picked in code) | free: `factory/data/free-stages.yaml::rows[].exit` (a gate rule id, T1 to T5) | the same key, a list against one id, and only the free side binds a stage to its gate row through it.
- story: `factory/tools/rows/rows.go::Routes` (with `readRoutes`, `bindRoutes`) | free: `factory/tools/rows/free_stages.go::FreeStages` | two readers of a stage table in one package, both over the shared `table[T]`: the story's takes the package folder as a path, reads `routes.yaml` and `stages.yaml` and returns a map from route id to its stages; the free one takes an opened `*os.Root`, reads `free-stages.yaml` and returns the rows in table order.
- story: `factory/tools/rows/rows.go::Stage` (checked by `Stage.checkDefinition`, `Stage.checkHandoff`) | free: `factory/tools/rows/free_stages.go::FreeStage` (checked by `freeRowProblem`) | two row types and two sets of row checks: the story's checks run by position on a route (the first stage reads nothing, each `reads` id is an earlier stage's leave); the free ones by position in the table and by the `runs_on` words.
- story: `factory/tools/rows/rows.go::checkPlanData` with `factory/tools/rows/package.go::loadOtherData`, `walkProfiles`, `walkOtherTables` | free: `factory/tools/rows/assignments.go::ReadAssignments`, `factory/tools/pages_check/due.go::ReadGateRules`, `factory/cmd/factory/project.go::openStore` | when a table is checked: the story checks the whole package once, at route loading (assignments, gate rules, the record schema, every host description, the secret table; the standing exception of factory/RULES.md, W-691IMT item 3); the free leader reads each table where it uses it, and the secret table at each command.
- story: `factory/tools/rows/pages.go::readPages` | free: `factory/tools/free/record.go::craftFiles` | two readers of the craft page index: the story's checks the schema tag, the page path and a repeated id and returns id to path; the free one goes through `pagescheck.ReadIndex` and copies the page bodies into the request's folder.
- story: `factory/tools/rows/rows.go::bindRoutes` | free: `factory/tools/free/gates.go::routeSets` | where the set of route words comes from: the rows of `routes.yaml` against the `runs_on` words of the stage table.
- story: `factory/tools/record/contract.go::loadContract` (type `contract`: `stages` and `routes` as maps by id) | free: `factory/tools/free/brief.go::freeTable` (kept as `factory/tools/free/run.go::runner.table`, an ordered slice) | two in-memory forms of the stage table.
- story: `factory/tools/record/story.go::Story.onRoute` | free: `factory/tools/free/run.go::runner.stages` | "is this stage on the request's route": membership in `routes[route]` against a filter of the rows by `runs_on`.
- story: `factory/tools/record/story.go::Story.IsFinal` | free: `factory/tools/free/brief.go::roleOf` | "which stage is the last": the last element of the route list against the row's position in the table.

### Mode words

- story: `factory/tools/record/mode.go::modeWords` (splits `factory/data/record-schema.yaml::header.mode`, `live|comparison|night`) | free: `factory/tools/free/mode.go::modeWords` (a literal list `live, comparison, night`) | the same three words held twice, in a schema header and in code; the free file's comment says so.
- story: `factory/cmd/factory/record_cli.go::startRecord` (the mode comes as a flag of `record start` and is stored in the record header, `factory/tools/record/story.go::Story.Mode`) | free: `factory/tools/free/mode.go::modeWord` (the environment variable `FACTORY_MODE`, default `live`; stored in the start row, read back by `factory/tools/free/state.go::modeOf`) | two carriers of a run's mode and two places it is stored; only the free side has a default.

### The request's own files

- story: `factory/tools/record/storage.go::openFile` (listed by `factory/tools/journal/tickets.go::storyFolders`) | free: `factory/tools/free/state.go::place` | another folder: `stories/<id>/record.yaml`, one file per story, against `free/<id>/` with `stages.jsonl`, `request.md`, `questions/`, `checks/`, `pages/`.
- story: `factory/tools/record/storage.go::storyID` and `deviceID` | free: `factory/tools/journal/tickets.go::ValidTicket` | two rules of a request id: ASCII letters, digits, `_` and `-`, at most 64, device names refused, the spelling made canonical by `ResolveTicket`; against at most 64 bytes with no control or path characters, used as given.
- story: `factory/tools/record/storage.go::storyLock` | free: `factory/tools/free/state.go::Record.lock` | two lock keys: `story-<lowercased id>` against `free-<id>-rows`.
- story: `factory/tools/record/storage.go::storyFile.read` and `Load` | free: `factory/tools/journal/journal.go::StageRows` and `factory/tools/free/record.go::Record.read` | reading the record: one JSON document up to 8 MiB (`storyLimit`), refused unless its re-encoded bytes equal the file, re-validated whole (`factory/tools/record/history.go::storyFile.validate`); against JSON lines up to 1 MiB (`journal.MaxRecord`), each line only required to be an object.
- story: `factory/tools/record/storage.go::mutate` and `storyFile.write` | free: `factory/tools/free/state.go::appendRow` | writing the record: the whole file rewritten under the lock, against one appended line; the free record is never rewritten.
- story: `factory/tools/record/storage.go::Init` | free: `factory/tools/free/record.go::Open` | creating the request: one `record.yaml` with route, mode and the package hash, against a folder with the request text, page copies and an index; both refuse an existing request.
- story: `factory/tools/record/files.go::attachDigest` | free: `factory/tools/free/changes.go::takeBaseline` | pinning files the request made: a sha256 of the file inside the row, against a baseline list of changed files compared at each exit.

### Field names for the same meaning

- story: `factory/data/record-schema.yaml::header.stages` (per stage `state`: `open` or `stopped`, with `since` and `reason`; `factory/tools/record/pause.go::checkStates`) | free: `factory/tools/journal/account.go::StateKinds` (`running, done, dead_end, stopped, resumed, waiting`, the `kind` of the last state row; `factory/tools/free/state.go::lastState`) | two vocabularies and two places for "where the request stands": a map of stage states in the header against the kind of the last row.
- story: `factory/tools/record/pause.go::now` (field `since`) | free: `factory/tools/free/state.go::stamp` (field `at`) | two names for the time of a row. Both write RFC 3339 with nanoseconds in UTC; a free question's `at` (`factory/tools/free/ask.go::writeQuestion`) is RFC 3339 to the second.
- story: `factory/data/record-schema.yaml::header.story` (flag `--story`, `factory/cmd/factory/record_cli.go::parseRecord`) | free: `factory/tools/free/record.go::Record` (field `ID`, the folder name) and the start row's `ticket` (flag `--ticket`, `factory/tools/free/free.go::start`) | the request's id: the story's record is named by its ticket, in the ticket's canonical spelling; a free request has its own id and keeps the ticket as a field.
- story: `factory/data/record-schema.yaml::sections.sources` (rows with `text`) | free: `factory/tools/free/record.go::Open` (`request.md`) | the person's request text: section rows against one file kept verbatim.
- story: `factory/data/record-schema.yaml::sections.questions` | free: `factory/tools/free/ask.go::writeQuestion` and `factory/tools/free/feed.go::writeReply` | a question and its answer: rows of the record against `questions/<n>.json` and `questions/<n>.answer.md`.
- story: `factory/data/record-schema.yaml::sections.checks` | free: `factory/tools/free/state.go::checkFile` | a check: a row with requirement, level and rung against one file `checks/<n>.md` per checker.
- story: `factory/data/record-schema.yaml::sections.knowledge_writes` | free: `factory/tools/free/save.go::runner.writeFact` | a learned fact: a tool-written row of the record against the knowledge store plus `knowledge_written` and `knowledge_staled` rows.
- story: `factory/data/record-schema.yaml::sections.results.fields.status` | free: `factory/tools/free/run.go::runner.gate` (gate rows with `problems`) | an outcome: a status word from a closed list against a list of problem texts.
- story: `factory/tools/record/edit.go::Revise` and `Stale` (a new row with `supersedes`; `stale` with a reason and a cascade) | free: `factory/tools/free/save.go::runner.writeFact` (a `knowledge_staled` row with `why`) | correcting an earlier row: supersede or stale any row of the record, against staling knowledge rows only.

### Questions to the person and pauses

- story: `factory/tools/record/pause.go::Pause` | free: `factory/tools/free/ask.go::ask` and `park` | stopping for the person: a stage state `stopped` with a reason and no question text, against a question file plus a `waiting` row. The story's code has no question writer and no answer reader of its own.
- story: `factory/tools/record/pause.go::Resume` | free: `factory/tools/free/free.go::resume` | going on: the stage state set back to `open`, against a row appended by the person's choice (`retry`, `without`, `stop`).

### Gate path

- story: `factory/tools/exit_check/check.go::Check` | free: `factory/tools/free/run.go::runner.gate` with `factory/tools/free/gates.go::Gates` | a second gate path: a verb the agent calls that returns a verdict and writes nothing, against the leader running the stage's predicate and writing the gate row and the dead end itself.
- story: `factory/tools/exit_check/check.go::loadRules` with `factory/tools/pages_check/due.go::RuleFor` | free: `factory/tools/free/run.go::runner.predicate` | choosing the rule row of `gate-rules.yaml` (both through `pagescheck.ReadGateRules`): by predicate constant (`RowOrEmpty`, `KnowledgeOutcome`) against the stage row's `exit` id; the two story predicates have no entry in the free `Gates` map.
- story: `factory/tools/exit_check/result.go::Result` | free: `factory/tools/free/gates.go::Gate` | the form of a verdict: a JSON object (`verdict`, `debts`, `unknowns`, `diagnostics`, `provisional`) against a list of problem strings; only the story has an "unknown" outcome.
- story: `factory/tools/exit_check/result.go::Result.ExitCode` | free: `factory/cmd/factory/project.go::report` | exit codes: 2 unreadable, 1 debts, 0 met, 3 otherwise, against the error's own code or 1.
- story: `factory/tools/exit_check/result.go::refuse` | free: `factory/tools/free/gates.go::evidenceProblems` | the text of a refusal: the rule row's `debt` and `door` fields against sentences built in code.
- story: `factory/tools/exit_check/predicates.go::checkLeaves` with `factory/data/empty-outcomes.yaml` (`factory/tools/record/story.go::Story.EmptyAllowed`) | free: `factory/tools/free/gates.go::gateWork` | what an empty outcome means: a table of allowed empty outcomes per section against a fixed rule in code.
- story: `factory/data/gate-rules.yaml::X1` and `X7` (`implied` true, with `over` and `on_unknown`) | free: `factory/data/gate-rules.yaml::T1` to `T5` (`implied` false) | one table, two uses of its fields. X7 always ends as an unknown (`check.go::Check` adds it last), so `exit_check` never exits 0 today.

### Verbs of the executable

- story: `factory/cmd/factory/main.go::commands` (`record` through `project(recordCommand, false)`; `exit_check` outside `project`) | free: `factory/cmd/factory/main.go::commands` (`free` through `project(free.Run, true)`) | three ways into a project for three verbs; only the free one opens the host session.
- story: `factory/cmd/factory/record_cli.go::parseRecord` with `recordFlags`, and `factory/cmd/factory/exit_cli.go::exitArguments` | free: `factory/tools/free/free.go::parse` with `subcommands` | argument parsing: a `flag.FlagSet` per verb built in a switch against one data table of verbs and flags read by `local.Options`.
- story: `factory/cmd/factory/record_cli.go::recordCommand` (`--story <id>` on every action, the session ticket checked each time) | free: `factory/tools/free/free.go::start` (`--ticket`, checked at start only) | naming the request: two flag names, checked at different moments.
- story: `factory/cmd/factory/record_cli.go::readDrafts` (standard input, one JSON object, 1 MiB) | free: `factory/tools/free/free.go::readGivenFile` (a named text file) | handing content to the program.
- story: `factory/cmd/factory/exit_cli.go::checkExit` and `factory/cmd/factory/record_cli.go::inspectRecord` (JSON on standard output) | free: `factory/tools/free/free.go::status` (text lines) | what a verb prints.

### Lists of requests

- story: `factory/tools/journal/commands.go::OpenTickets` (joined with the story folders by `factory/tools/journal/tickets.go::held`) | free: `factory/tools/journal/commands.go::Requests` | two lists of what is open: tickets from the journal plus the folders under `stories/`, against the journal's requests alone.
- story: `factory/tools/journal/commands.go::mergeStory` (the goal from the record, `factory/tools/record/details.go::TicketDetails`) | free: `factory/tools/free/gates.go::readPlan` (the goal from `plan.json`) | where a request's goal is read from for a list.

Not twins, so not in the list: the story's record rows, sections, trace and coverage checks (`factory/tools/record/history.go`, `fields.go`, `trace.go`, `factory/tools/exit_check/trace.go`) have no counterpart in the free request, and the free request's onboarding, question files and changed-files questions have none in the story's code.

https://claude.ai/code/session_01RoMLu1SYQUq6tY3irAqFz7

---
_Generated by [Claude Code](https://claude.ai/code)_

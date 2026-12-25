# Scout digest t-10957JUP, verbatim: the story flow's code against the free request's code -- questions, gates, executable verbs (tree: w/story-flow-sync at the merge of main, 24.12.2026)

t-10957JUP scout digest. Read only, no file written, no edit, so no verification run. Paths are repo-root relative under /home/user/wt/story-flow-sync. Exit codes and verdicts are what the code says; nothing was executed.

finding rows (story | free | what differs):
story: factory/tools/record/pause.go::Pause | free: factory/tools/free/ask.go::ask | story writes a stage state row (State "stopped", Reason, Since, pause.go:74-76); free writes a question file and no state row (ask.go:169 "writes no state row"), and marks a wait with a `waiting` row from ask.go::park (kind, stage, group, open numbers, list)
story: factory/tools/record/pause.go::Resume | free: factory/tools/free/free.go::resume | story sets State back to "open" and clears Reason, only for the hand-stopped stage; free appends a row by choice (retry|without|stop) through claim, choices offered by free.go::offeredAt
story: factory/tools/record/pause.go::checkStates | free: factory/tools/free/ask.go::askingStage | story requires each stage state open or stopped, at most one stopped with a valid reason; free returns the open stage_start row or refuses by stopsHere
story: factory/tools/record/pause.go::now | free: factory/tools/free/ask.go::writeQuestion | story helper uses RFC3339Nano in UTC; free inlines time.Now().UTC().Format(time.RFC3339) (ask.go:284)
story: factory/tools/record/pause.go::errOffRoute | free: factory/tools/free/gates.go::routeProblems | story: "unknown stage; use a stage of this record's route"; free: "`route` must be one of ..." (gates.go:404)
story: factory/tools/exit_check/check.go::Check | free: factory/tools/free/gates.go::Gates | story returns a Result (verdict, debts, unknowns); free Gates maps exit predicate to a Gate returning []string problems; no entry for knowledge_outcome
story: factory/tools/exit_check/check.go::loadRules | free: factory/tools/free/run.go::predicate | both call pagescheck.ReadGateRules; story selects by pagescheck.RuleFor(rules, predicate constant); free selects rule.ID == st.Exit (the free-stages exit) and needs Gates[rule.Predicate] to exist
story: factory/tools/exit_check/predicates.go::checkLeaves | free: factory/tools/free/gates.go::gateWork | story counts live rows per required section and a declared empty outcome (empty-outcomes.yaml), refuses when exactly one of them holds; free gateWork checks list types (notLists) and refuses when done and not_done are both empty (gates.go:520)
story: factory/tools/exit_check/result.go::Result | free: factory/tools/free/gates.go::Gate | story is a JSON struct with verdict/debts/unknowns/diagnostics/provisional; free Gate is a func type returning []string
story: factory/tools/exit_check/result.go::ExitCode | free: factory/cmd/factory/project.go::report | story: 2 unreadable, 1 if debts, 0 only if verdict "met" and no unknowns, else 3; free report: the error's ExitCode() (2) if it has one, else 1
story: factory/tools/exit_check/result.go::Unreadable | free: factory/tools/free/gates.go::readRecord | story message carries no path ("without echoing paths"); free readRecord names the file relative to the project root
story: factory/tools/exit_check/result.go::refuse | free: factory/tools/free/gates.go::evidenceProblems | story builds Debt from rule.Debt and rule.Door (result.go:98-101); free builds text in code with wayOut/evidenceDoor (gates.go:531-535)
story: factory/tools/exit_check/trace.go::repairRow | free: factory/tools/free/gates.go::evidenceDoor | both are fixed door sentences; story's is one const, free's is a function
story: factory/tools/exit_check/trace.go::missing | free: factory/tools/free/gates.go::pageProblems | story: a referenced live row id absent; free: an action page not in the index
story: factory/tools/exit_check/exit_cli.go::checkExit | free: factory/tools/free/free.go::Run | story opens the store itself, prepare(..., false), always encodes the Result as JSON to out and returns its ExitCode; free returns an error, printed by report
story: factory/tools/exit_check/exit_cli.go::exitSyntax (const) | free: factory/tools/free/free.go::Usage | story: one-line syntax "exit_check --story <id> --stage <stage> --when exit"; free: the whole subcommand table
story: factory/tools/exit_check/exit_cli.go::checkExitArgs | free: factory/tools/free/free.go::CheckArgs | both run the verb's own parser before any project opens
story: factory/tools/exit_check/exit_cli.go::exitArguments | free: factory/tools/free/free.go::parse | story: its own flag.FlagSet, requires --story, --stage and --when exit with no extra args; free: local.Options against the verb's flag table
story: factory/tools/exit_check/exit_cli.go::readExit | free: factory/tools/free/answers.go::AnswerOf | story validates ids, record.Load, then exitcheck.Check(s.Package, ...); free looks up the request and reads its questions, no gate
story: factory/cmd/factory/record_cli.go::recordSyntax (const) | free: factory/tools/free/free.go::Usage | record: one line listing actions; free: the table
story: factory/cmd/factory/record_cli.go::recordUsage (const) | free: factory/tools/free/free.go::Usage | recordUsage is "factory " + recordSyntax only
story: factory/cmd/factory/record_cli.go::checkRecordArgs | free: factory/tools/free/free.go::CheckArgs | both pre-parse before the project opens
story: factory/cmd/factory/record_cli.go::parseRecord | free: factory/tools/free/free.go::parse | story returns a recordArgs struct and requires --story (and --route with start); free returns verb plus flag map
story: factory/cmd/factory/record_cli.go::recordFlags | free: factory/tools/free/free.go::subcommands | story flags registered per action in a switch; free holds flags as data per verb
story: factory/cmd/factory/record_cli.go::recordCommand | free: factory/tools/free/free.go::start | story checks the session ticket with --story for every action (record_cli.go:93) and the secret patterns (:97); free checks the ticket with --ticket only in start (free.go:111)
story: factory/cmd/factory/record_cli.go::runRecord | free: factory/tools/free/free.go::Run | story switches on action; free dispatches by the subcommands table
story: factory/cmd/factory/record_cli.go::startRecord | free: factory/tools/free/free.go::startRecord | story record.Init(route, mode); free journal.Start, Open, a start row (kind, mode, ticket, onboard), baseline, front print
story: factory/cmd/factory/record_cli.go::inspectRecord | free: factory/tools/free/free.go::status | story prints record JSON, a live section, or "record: valid"; free prints the request's view
story: factory/cmd/factory/record_cli.go::readDrafts | free: factory/tools/free/free.go::readGivenFile | story reads stdin, 1 MiB, one JSON object with an explicit rows list; free reads a named text file under maxRecord
story: factory/cmd/factory/record_cli.go::writeRecord | free: factory/tools/free/ask.go::writeQuestion | story add/revise through record.Add/Revise; free creates questions/<n>.json at the lowest free n via s.Create
story: factory/cmd/factory/main.go::commands (record entry) | free: factory/cmd/factory/main.go::commands (free entry) | record is project(recordCommand, false); free is project(free.Run, true), which opens the host-adapter session; exit_check bypasses project() and writes JSON to stdout
story: factory/data/gate-rules.yaml::X1 | free: factory/data/gate-rules.yaml::T1 | X1: predicate row_or_empty, over leaves, on_unknown ask, implied true; T1: plan_form, over plan.json and answer.md, implied false, run by gatePlan
story: factory/data/gate-rules.yaml::X7 | free: factory/data/gate-rules.yaml::T4 | X7: predicate knowledge_outcome, over findings, on_unknown "default: knowledge list at exit"; its check.go:31 always adds an unknown, so Check never returns verdict met; T4 save_form is checked by gates.go::gateSave with knowledgeRowProblems
story: factory/data/empty-outcomes.yaml::schema | no twin
(keys rows, section, kind, words, never follow below)

no twin lines:
no twin: factory/tools/record/pause.go::enter -- nearest free function askingStage (ask.go) only reads state; no free function opens a stage row
no twin: factory/tools/record/pause.go::editable -- story refuses edits while any stage is stopped; free has no whole-request edit lock (nearest stopsHere in ask.go)
no twin: factory/tools/exit_check/predicates.go::owns -- row ownership by stage and group; free has no counterpart
no twin: factory/tools/exit_check/result.go::unknown -- free gates never return an unknown verdict
no twin: factory/tools/exit_check/result.go::note -- non-blocking diagnostics; free has none of this type
no twin: factory/tools/exit_check/result.go::result -- pre-built verdict constructor; no free counterpart
no twin: factory/tools/exit_check/result.go::label -- story id regexp; no free counterpart
no twin: factory/tools/exit_check/result.go::Debt, Unknown, Diagnostic, Provisional -- types with no free counterpart; Provisional is only initialised (result.go:66), no assignment in non-test files
no twin: factory/tools/exit_check/trace.go::traceIndex -- trace index type; free has no link index
no twin: factory/tools/exit_check/trace.go::checkTrace, index, priorResults, connected, gap, executionGap, resultGap, coverage, requirePlan, requireResults -- trace and coverage checks of record rows; free checks pages and counts only
no twin: factory/cmd/factory/record_cli.go::showRecordWrite -- free prints text lines instead of JSON ids
no twin: factory/cmd/factory/record_cli.go::recordArgs -- free parse returns map[string]string
no twin: factory/data/empty-outcomes.yaml::schema, ::rows, ::section, ::kind, ::words, ::never -- free never reads an empty-outcome table (grep G5)
question and wait facts (story side): no question writer or answer reader in factory/tools/record (grep G9: 7 hits, none a writer); story marks a pause only as a stage state. Free: question file questions/<n>.json (id, stage, blocks, text, at, plus glob, branch, options, list); answer in questions/<n>.answer.md via feed.go::writeReply; options are allow/deny (ask.go:704).

trail:
files read whole: factory/tools/record/pause.go; factory/tools/exit_check/check.go; factory/tools/exit_check/predicates.go; factory/tools/exit_check/result.go; factory/tools/exit_check/trace.go; factory/cmd/factory/exit_cli.go; factory/cmd/factory/record_cli.go; factory/cmd/factory/main.go; factory/cmd/factory/project.go; factory/data/empty-outcomes.yaml; factory/data/gate-rules.yaml; factory/tools/free/ask.go; factory/tools/free/answers.go; factory/tools/free/gates.go; factory/tools/free/onboard.go; factory/tools/free/free.go; factory/tools/pages_check/due.go; factory/tools/rows/package.go
partial: factory/tools/free/run.go lines 380-439
Globs: **/*.{go,yaml} under factory/
Greps (pattern | path | hits):
G1 ^(func|type|const|var) | pause.go | 7 lines
G2 ^(func|type|const|var) (non-test) | exit_check | 29 in 4 files
G3 ^(func|type|const|var) | free/gates.go | 64
G4 gate-rules|ReadGateRules|RuleFor|RowOrEmpty|KnowledgeOutcome | factory | 44 in 12 files
G5 EmptyAllowed|empty-outcomes|emptyOutcome | factory | 25 in 11 files
G6 \.Door\b|\.Debt\b|OnUnknown|\.Over\b|\.Predicate\b|ExitCode (*.go) | factory | 54 in 23 files
G7 Verdict\s*=|"met" (non-test) | exit_check | 3 in result.go
G8 Verdict\s*=|"met"|Provisional|Diagnostic|\.note\( -i | free | 12 in 2 files
G9 questions|\bask\b|answer -i | tools/record | 7 in 3 files
G10 questions/|question|ask -i | free/ask.go | 134
G11 func writeReply|func lookup|func readGivenFile|func startRecord|SessionTicket | free | 5 lines
G12 Verdict/Provisional/Diagnostics/.note( patterns, content (non-test) | exit_check | 10 lines
positive controls: G6 and G4 contain known present names (rule.Door in result.go:101, ReadGateRules in check.go:35); G9 vs G10 run with the same pattern; G5 contains check.go:29.

Not done: record package internals (Story.Required, Live, IsFinal, EmptyAllowed body at factory/tools/record/story.go:101, Init, Add, change, claim) were outside the given list and only seen as grep hits. Free runner printing (run.go beyond 380-439), lookup in free/state.go, writeReply in free/feed.go, and the tests were not read. No run of any verb was made; exit codes and refusal texts are from reading the code. Memory: none used.

<!-- scout t-11143ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

DIGEST t-11143ERL: the story route in factory/ as far as it is built (read-only; no writes; no accept/reject run; no verdict given, scout role)

Root for all paths: /home/user/Forge2-for-QAFactory/. Symbols are given as file::symbol.

Bottom line: the story route as the task describes it (six stages, one story record, gates between stages, delivery verdict, route table as data rows) is NOT built. What is built is the "free request" route (`factory free ...`), plus ticket plumbing that Go code calls "story". No command, data row, record file or skill named story, route or delivery exists.

## (1) What a person can do

- Run a free request from a request file: `factory free start --request-file <file>`. Symbol: tools/free/free.go::start, onboard.go::startRequest. Without --onboard, start refuses until the project has been onboarded (knowledge.Onboarded, onboard.go::startRequest).
- Onboard a project once: `factory free start --onboard [--request-file <file>]`. Symbols: onboard.go::onboardRequest; stage row free_onboard in factory/data/free-stages.yaml.
- Then drive the request by stages: `free next --task <id>` prints the brief of the next stage; `free status`, `free said`, `free ask`, `free resume`, `free ceiling`. Symbol: free.go::subcommands and free.go::Usage.
- Name a ticket for a request: `free start --ticket <n>`, or the session variable FACTORY_STORY. Symbols: local/caller.go::FreeTicket and SessionTicket; journal/journal.go::Start (if no ticket is named, the journal assigns the next one); journal/tickets.go::ValidTicket.
- Other top-level commands (factory/cmd/factory/main.go::commands): version, install, host_adapter, knowledge, journal, collect, free, dashboard, stop.
- Read a page: `factory dashboard page [--end]`, `dashboard archive <id>...`, `dashboard show <id>...` (tools/dashboard/cmd.go::Usage).

## (2) By which commands and flags

From free.go::Usage (same text as the inventory file's block 1, which I did not re-run):
- free start --request-file <file> [--ticket <n>] [--new]
- free start --onboard [--request-file <file>] [--new]
- free status [--task <id>]
- free resume --task <id> --choice <retry|without|go_on|stop> [--file <words file>]
- free next --task <id>
- free said --task <id> --question <n> (--file <file> | --option <allow|deny|keep|undo>)
- free said --task <id> --checker <n> --page <p> --file <file>
- free ask --task <id> --blocks <what rests on it> --file <question file> [--ban write --glob <pattern>]
- free ceiling --set <name>=<n|default> [--task <id>]
- stop [--lift] (tools/stop/stop.go::Usage)
Flag table: free.go::subcommands. Positive control of the command table: the search `\{name: "` in cmd/factory/main.go returns 9, which matches the inventory's "9 top-level commands".

## (3) What is stored and where

- Work root = <project>/.light-factory (paths/paths.go::Marker; the comment at paths.go says the work root is Find's Project/.light-factory).
- The request's record folder: <project>/.light-factory/free/<id>/ (free/state.go::place, Dir = filepath.Join(s.Work,"free",id); free/record.go::Open).
- Files Open writes at start (record.go::Open): request.md (the person's words), checks/evidence/.keep, the craft page files (craftFiles), and knowledge.md when the knowledge store has rows.
- Files the agents write later and gates read (gate-rules.yaml, `over` lists): plan.json, answer.md, work.json, checks/<n>.md, save.json, onboard.json.
- Row log of each request: free/<id>/stages.jsonl (journal/journal.go::RowsFile = "stages.jsonl").
- Request journal, all requests: <work root>/requests/journal.jsonl (journal/journal.go::journalPath).
- Ceiling overrides: <project>/.light-factory/ceilings.jsonl (free/ceiling.go::ceilingsFile, projectPlace).
- Reply file the leading agent writes before `free said`: <project>/.light-factory/reply.md (paths/paths.go::ReplyFile).
- Path line of a finished request: written through tools/collect/collect.go::Path (under the work root, via WorkRel). Its "story" field is the ticket (collect.go::storyForFile).
- Defaults: the stage table and ceilings are in factory/data/free-stages.yaml (ceilings: work_s max 20100 seconds, gap_max 14400; stages max 110; onboarding questions_max 10). These are defaults; `free ceiling --set` changes them per project through ceilings.jsonl (free/ceiling.go::ceilingSet).

## (4) Where the product stops and asks the person

- `free ask` writes questions into the request (free/ask.go::ask, writeQuestion). The person answers with `free said --option allow|deny|keep|undo` or `--file` (ask.go::saidQuestion, saidWrite).
- A request at a dead end or waiting for an answer offers choices by row kind: free.go::offeredAt offers `without` and `stop` for a waiting request, and `retry` or `without` for a dead end. `free resume --choice ...` applies one (free.go::resume, answerAt). `stop` ends the request (free.go::endRequest).
- Starting a request while others are unfinished is held unless --new is given (free.go::startLocked, sayHeld).
- Reminder for unfinished requests: journal/journal.go::RemindDays (the term comes from `journal remind --days`).
- The factory-wide stop flag: tools/stop/stop.go; cmd/factory/main.go::refusedByStop refuses every command except those marked whileStopped; free allows only free.ReadOnly while stopped.
- Secret patterns are set only from the person's answer (knowledge_test: "secret_patterns is set only from the person's answer", a test name, not a runtime search).

## (5) What it does not do

- No `story` command, no `route` command, no `delivery` command. Search: `\bstor(y|ies)\b` in non-test *.go returns only ticket plumbing (see Trail); no command-table row (main.go::commands) carries these words.
- No six-stage table. The stage table is free-stages.yaml with five rows: free_plan ("planning"), free_onboard ("getting to know the project"), free_execute ("doing the work"), free_check ("checking"), free_final ("the final answer"). Loader: tools/rows/free_stages.go (freeData). None of the six story stage names appears as an id. Search for `smoke|autotest|red analysis|requirement|understanding|sources of` in non-test *.go: hits are comments and brief text, none an id.
- Route values are not route rows named after the six routes. The runs_on words in free-stages.yaml are answer, work, work_checked, onboard. The plan's `route` field is checked by gates.go::routeProblems, and the planner sets it (the planner's text is in data/assignments.yaml). Route names story, bug, pre-code, rerun, exploration are not data rows: search `pre.code|rerun|re-run|exploration|bug` in *.go returns only dashboard styling and bug tables. In craft-pages.yaml, ids `exploration`, `bug` and `onboarding` are craft pages, not routes (positive control: the same grep found them).
- Gates between stages exist (see below), but they check the form of files, not meaning: gates.go file header says the gates "return the problems, never a verdict on meaning".
- Gate table, factory/data/gate-rules.yaml: T1 (plan_form, over plan.json and answer.md), T2 (work_form, work.json and plan.json), T3 (check_form, checks/<n>.md), T4 (save_form, save.json), T5 (onboard_form, onboard.json). All use when "exit". Code map: gates.go, the map at package level (pagescheck.PlanForm to gatePlan, WorkForm to gateWork, CheckForm to gateCheck, SaveForm to gateSave, OnboardForm to gateOnboard).
- Delivery verdict: built only as a checked word. gates.go::verdictWords = ready | ready after your checks | not ready | not decided. gates.go::wordProblems requires save.json `verdict` {word, why} when the plan has tests_product true, and its message names "the delivery word in the page report". The dashboard reads it (tools/dashboard/testing.go::verdict). No command produces a verdict; an agent writes save.json and code checks the word.
- A skill or flow file under factory/: none shipped as a flow. The only skill-like item is the host command form in factory/data/hosts/claude-code.yaml (command.place `.claude/skills/%(name)s/SKILL.md`, call `/%(name)s <request>`), written by tools/host_adapter/adapter.go; the golden file tools/host_adapter/testdata/register-claude-code.golden shows `.claude/skills/qa-factory/SKILL.md`. That is the factory's own entry command, not a story flow.
- The factory does not run stages itself: free.go::goneRunner refuses the old `run`/`wait` verbs ("the factory no longer runs stages by itself"). Briefs are handed out by `free next`; agents do the work (data/assignments.yaml performer texts).
- Tickets get no special treatment: "story" in code is the ticket string carried into the path line and journal (free/save.go::runner.story, its comment: "story is the ticket of the request's start row, which the journal calls the story"; journal/journal.go::PathEnd, pathStory). No hit I read branches on a ticket's kind.

Named in text, not found in code:
- factory/RULES.md: "Build the story flow after the free request (W-550CZK)"; RULES also speaks of "routes" and "the chosen flow". Search: `story|route|flow` -i in factory/RULES.md.
- Code comments name a branch `w/story-flow` (W-748IMT, cmd/factory/verbs_test.go::TestShippedVerbsAreNamed; tools/free/mode.go header; tools/rows/assignments_test.go header; tools/host_adapter/profile_check_test.go comment). Search of this clone's .git for `story` returned only two hook samples; positive control `main` in .git returned 5 files. Other clones and remote branches were not checked.
- factory/START.md names a "save" route ("the save or work route", "the answer route"); the runs_on words in free-stages.yaml are answer, work, work_checked, onboard. No `save` route word in the table.
- factory/craft pages describe a story's stages in prose (craft/*.md, craft-pages.yaml); these texts were not taken as facts.

## Trail
Files read: factory/cmd/factory/main.go; factory/data/free-stages.yaml; factory/data/gate-rules.yaml; forge/specs/recon/20261227-factory-inventory.md (lines 1-140); factory/tools/free/free.go; factory/tools/free/record.go (first 60 lines); factory/tools/free/onboard.go (via grep, lines 100-125); factory/tools/rows/free_stages.go (first 60 lines); factory/tools/local/caller.go; factory/tools/journal/journal.go (lines 322-351); factory/tools/journal/tickets.go (lines 14-33); factory/cmd/factory/verbs_test.go (lines 150-175); factory/data/hosts/claude-code.yaml (lines 1-30).
Searches (case-insensitive unless noted; hit counts):
- `\bstor(y|ies)\b` in factory/, glob *.go, non-test: code hits in collect/collect.go (8), journal/journal.go (11), journal/tickets.go (2), free/save.go (about 9), free/mode.go (1 comment), free/ask.go (1 comment). Literal "stories" appears only in *_test.go files (positive control: the same pattern matched test lines).
- `story` in factory/, glob !*_test.go: 233 occurrences in 49 files (substring; includes craft pages and "history").
- `route` in factory/, glob !*_test.go: 141 occurrences in 43 files.
- `stage` in factory/, glob !*_test.go: 718 occurrences in 62 files.
- `flow` in factory/, glob *.go: hits in verbs_test.go, mode.go (comment naming branch w/story-flow), host_adapter/profile_check_test.go, rows/assignments_test.go, plus CSS "overflow" noise in dashboard/page.go. Non-test: mode.go only.
- `route|verdict|delivery|skill` in factory/, glob !*_test.go: 270 occurrences in 63 files (all file types).
- `verdict` in factory/, glob *.go: 47 occurrences in 14 files (non-test: gates.go 8, dashboard/testing.go 7, dashboard/page.go 9, knowledge.go 1, pages_check/due.go 1, run.go 1).
- `skill|delivery|smoke|autotest|understanding|sources of` in *.go non-test: hits only comments and dashboard/free texts (free/brief.go autotest comment, gates.go autotest and delivery word, state.go autotest notes); no stage or skill row.
- `pre.code|rerun|re-run|exploration|bug` in *.go: dashboard styling and bug tables only.
- `"id": "(story|bug|pre-code|pre_code|rerun|exploration|onboarding|onboard)"` in factory/data, -i: craft-pages.yaml ids exploration, bug, onboarding (positive control); no match in other data files.
- `story|route|delivery|verdict|skill` in factory/data/dashboard.yaml: verdict/delivery column labels only.
- `story|route|flow|skill|delivery|verdict|stage` in forge/specs/recon/20261227-factory-inventory.md: block 1 usage and block 4 grep of command names.
- `\{name: "` in factory/cmd/factory/main.go: 9 (verification run, output: `factory/cmd/factory/main.go:9`).
- `free` in factory/cmd/factory/main.go: 2 (positive control for the command-table search).
- `story` in /home/user/Forge2-for-QAFactory/.git: 2 files (both .git/hooks/*.sample); `main` in .git: 5 files (positive control).
- `func startRequest|request-file|--onboard` in factory/tools/free/onboard.go: positive hits.
- `\bstor(y|ies)\b` in factory/, all file types: craft and RULES text, not code.
No file was edited; the verification run above is the only run after reading.

## Not done
- Did not run the built binary or any free command; usage text is copied from the inventory file and free.go::Usage, not re-measured.
- Did not read the bodies of tools/free/run.go, next.go, brief.go, ask.go beyond their symbol lists; the behaviour of `free next` and of brief files is not described beyond what free.go and onboard.go show.
- Did not check git branches or remotes beyond this clone's .git; the w/story-flow branch is named in comments and was not located here.
- Did not list every row id of factory/data/dashboard.yaml; the route-name search covered it.
- Did not check whether any project-level override exists for the onboarding questions_max default.
- Did not read craft pages or START.md as facts; their names are reported only as named-in-text.
- Memory: no memory note was used for this digest.

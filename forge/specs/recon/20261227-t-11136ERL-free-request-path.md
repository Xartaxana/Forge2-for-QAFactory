<!-- scout t-11136ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

Digest for t-11136ERL, free request part 1 of 2 (the road). Read-only: no file was written and no edit was made, so no verification run follows from an edit. No accept or reject was run. No stored memory was used.

## 1. What a person can do

- Give a request as a text file and have it run as steps led by the chat's agent: `free start --request-file <file>`, then `free next --task <id>` until the program prints the request as done (`factory/tools/free/free.go::start`, `factory/tools/free/next.go::next`, `part_done_led` in `factory/data/assignments.yaml`).
- Run the once-per-project onboarding: `free start --onboard [--request-file <file>]` (`factory/tools/free/onboard.go::onboardRequest`). A first ordinary request is refused until the project is onboarded (`factory/tools/free/onboard.go::startRequest`, `knowledge.Onboarded`).
- See one request, or every unfinished one: `free status [--task <id>]` (`factory/tools/free/free.go::status`, `factory/tools/free/entry.go::listOpen`).
- Set time and step ceilings for one request or for the project: `free ceiling --set <name>=<n|default> [--task <id>]` (`factory/tools/free/ceiling.go::ceilingSet`).
- Answers, resume and stop belong to part 2.

## 2. Commands and flags (road only)

**`free start --request-file <file> [--ticket <n>] [--new]`** (`factory/tools/free/free.go::start`, `startRequest`, `startLocked`, `startRecord`)
- Takes: the request words from the file (`readRequestFile`, bounded by `journal.MaxRecord`; missing, empty or over-bound is refused). The text passes the store's secret check (`s.Check`) before anything is written.
- `--ticket <n>`: names the journal ticket. If `FACTORY_STORY` is set, both must agree (`factory/tools/local/caller.go::SessionTicket`). Without it the journal assigns one (`factory/tools/journal/journal.go::Start`, `nextTicket`; `ticket_by` is `assigned`, or `named` when given).
- `--new`: says the request is none of the open ones. It skips the held-start check (`free.go::opening.anyway`). Without it, if another readable unfinished request exists, nothing is created and the print is `part_open_list` (`entry.go::sayHeld`).
- Mode: `FACTORY_MODE`, default `live`; the words are `live`, `comparison`, `night` (`factory/tools/free/mode.go::modeWord`). In `live` each brief ends with the ask rule (`run.go::runner.live`, `brief.go::withAsk`).
- Creates: a `free_start` event in `.light-factory/requests/journal.jsonl` (`journal.go::Start`); the record folder and its first files (section 3, `record.go::Open`); `baseline.json` (`changes.go::takeBaseline`); a `start` row in `stages.jsonl` holding `mode` and `ticket`, plus `onboard` and `onboard_version` for an onboarding (`free.go::startRecord`). The request id is `r-…` (`journal.go::Start`, `randomID`).
- Prints (`free.go::sayFront`, `ledContinue`): the refile line of the `free` row of `assignments.yaml`, then that row's text; then `ticket: <ticket> (named|assigned); request <id> started; record .light-factory/free/<id>/` (`part_ticket`); a line from `changes.go::sayNoGit` (its condition was not read in full); then `This request goes on step by step; continue: factory free next --task <id>` (`part_led_continue`).
- Onboarding text (`onboard.go::onboardRequest`): the `part_onboard_request` text, followed by the person's file as `part_onboard_words` when a file is given.

**`free next --task <id>`** (`next.go::next`, `lead`, `leadOn`, `stages`, `hand`; `run.go::stages`, `brief`; `brief.go::slots`)
- Refused unless the request is running, resumed or waiting (`next.go::agentLed`), or if it is led by the 1.0.0 runner.
- First gates the stage handed before, if one is in flight (`gateHanded`; part 2). Then `stages` walks the `free-stages.yaml` rows in order, skipping any row whose `runs_on` lacks the plan's route; a grouped row runs once per checker (`stageGroups`).
- Brief: the stage's `performer` row in `assignments.yaml`, with slots filled, plus the safety text, the factory-fault text, the scope list and, in live mode, the ask rule.
- Writes `.light-factory/free/<id>/briefs/<n>-<stage id>.md`, where n is the count of `stage_start` rows plus one (`next.go::hand`), and appends a `stage_start` row (`next.go::startRow`).
- Who launches: the program starts no agent; no `os/exec` use in the package (section 5). It prints the door: `Give this brief file to a subagent with a fresh context; do not do this step yourself`, with the brief path (`part_next_led`). For a checker's later page, or a repeat, `part_next_same` asks for the same subagent if it can still be messaged, else a fresh one (`next.go::door`). If the agent cannot start a subagent, the text lets it do that one step itself.
- A checker's brief is preceded by the `said` command for the previous reply (`next.go::hand`, `saidCommand`).
- Before handing, the step checks the ceilings and may stop instead (`ceiling.go::runner.ceiling`, see the ceiling entry below).
- When the last stage is done, `next` prints `part_done_led`: say how the stages were run (`next.go::next`).

**`free status [--task <id>]`** (`free.go::status`; `state.go::view`; `entry.go::listOpen`; `free.go::openedNote`; `ceiling.go::sayCeilings`)
- No `--task`: the list of unfinished requests with id, ticket, begun, last moved, stands, first words, or `no unfinished requests` (`part_open_request`, `openNone`).
- With `--task`: `state:` line, the door line, what is handed, questions, the `answer:` line (from `save.json`'s `answer` only, `state.go::answerLine`), the record path, timing, and a cost line pointing to the dashboard. Then the opened-places note and the ceiling lines. Under `factory stop`, a standing text comes first (`readonly.go::sayStopped`); `status` is the only verb allowed while stopped (`readonly.go::ReadOnly`, `main.go` command table). It writes nothing.

**`free ceiling --set <name>=<n|default> [--task <id>]`** (`ceiling.go::ceilingSet`, `ceilingWord`, `keepForProject`, `keepForRequest`, `ceilings`)
- `name` must be a ceiling in `factory/data/free-stages.yaml`. `n` is a whole number from 1 to 1,000,000,000 (`rows.CeilingNumber`). `default` removes the person's word.
- Without `--task`: appends a row to `.light-factory/ceilings.jsonl`, applying to the whole project. With `--task`: appends to that request's `stages.jsonl`; refused under the 1.0.0 runner.
- Precedence (`ceiling.go::ceilings`, `words`): the request's word, then the project's word, then the package default. Prints the line that now holds, with its owner: `the factory's default`, `the person's word for this project`, or `the person's word for this request` (`part_why_ceiling` lines).

## 3. What is stored, and where

The record folder is `.light-factory/free/<id>/` (`factory/tools/free/state.go::place`, built as `filepath.Join(Work, "free", id)`, Work being `.light-factory`, `factory/tools/paths/paths.go::Marker`). Paths below are relative to that folder unless marked.
- `request.md`: the request text as given (`record.go::Open`).
- `knowledge.md`: a copy of the project knowledge rows, written only when rows exist (`record.go::Open`).
- `pages/<id>.md` and `index.md`: copies of the craft pages and the action index (`record.go::craftFiles`, `pagescheck.ReadIndex`).
- `checks/evidence/.keep`: the checkers' evidence folder (`record.go::Open`).
- `baseline.json`: the git baseline at start (`changes.go::takeBaseline`, `baselineFile`).
- `stages.jsonl` (`journal.RowsFile`): every row of the request: start, stage_start, gate, dead_end, done, saved, knowledge_written and others (`state.go::appendRow`, `writeRow`).
- `briefs/<n>-<stage>.md`: each brief handed (`next.go::hand`).
- `plan.json` (planner; `gates.go::gatePlan`, `ownFile`), `answer.md` (planner, on route `answer`; `gates.go::routeProblems` requires it).
- `work.json` (executor; `gates.go::gateWork`).
- `checks/<k>.md` (checker k; `gates.go::gateCheck`), `checks/<k>.said.md` (the recorded reply to a checker's pages; `feed.go::writeSaid`, `saidFile`, written by `free said --checker`).
- `save.json` (final stage; `gates.go::gateSave`). `onboard.json` (onboarding; `gates.go::gateOnboard`).
- `questions/<n>.json` (`ask.go`, `s.Create`) and `questions/<n>.answer.md` (`feed.go::writeReply`). Part 2.
- `evidence/`: written by the agents as their briefs say; no code writes it.

Outside the record, relative to the project root:
- `.light-factory/requests/journal.jsonl` (`journal.go::journalPath`): the `free_start` events.
- `.light-factory/ceilings.jsonl` (`ceiling.go::ceilingsFile`).
- `.light-factory/opened.jsonl` (`opened.go::File`): places opened for writes. Part 2.
- `.light-factory/reply.md` (`paths.go::ReplyFile`): where the agent writes the person's words before `free said`.
- `.light-factory/request.md`: named as where the request file goes in `factory/tools/host_adapter/testdata/register-claude-code.golden`. It is a test golden, not a path the free package writes.

## 4. Where the road stops and asks (details in part 2)

- `start` stops: held start, with other readable unfinished requests and no `--new` (`entry.go::sayHeld`); not onboarded (`onboard.go::startRequest`); secret or over-bound text; bad `FACTORY_MODE`; a conflicting ticket; the factory stopped (`readonly.go::ReadOnly`).
- `next` stops: the state is not running, resumed or waiting (`next.go::agentLed`); a stage's gate fails, one return, then a dead end (part 2); a counter reaches its maximum before a hand-out, which is a dead end with `ceiling` (`ceiling.go::stopAtCeiling`, offered choices `deadChoices`: `go_on` or `stop`).
- The planner's route is checked at T1 (`gates.go::checkPlan`): a route word must be in `free-stages.yaml` row 1's `runs_on`; the onboarding route is refused in an ordinary request and vice versa (`onboard.go::onboardRoute`, called from `run.go`).
- Asks: a stage may hand an `ask` in live mode (`run.go::runner.live`, `unattended`). An onboarding asks at most 10 questions, `questions_max` on the `free_onboard` row (`ask.go`).

## 5. What it does not do (on this road)

- It launches no agent. Negative claim: `grep -i` for `os/exec|exec\.Command|exec\.LookPath` in `factory/tools/free`, non-test files: 0 hits. Positive control, same tool, glob and flags, pattern `os\.Getenv|LookupEnv`: 1 hit (`mode.go`).
- It runs no test and touches no product. It writes briefs and reads record files; the testing is done by subagents from the briefs in `assignments.yaml`.
- It does not judge the plan's meaning. Gates check form, presence and cross-references (`factory/data/gate-rules.yaml`, `class`). The route is the planner's choice, stated in `route_why`; the planner brief says in doubt take the heavier route.
- It prints no answer file for route `answer`. Negative claim: grep `answer\.md|"answer"` in `factory/tools/free`, non-test files: the only code that names `answer.md` is in `gates.go` (`checkPlan`'s requirement and `readRecord`), and no print reads it. Positive control, same tool and filters, `"answer"`: hits `state.go::answerLine`, which prints `answer:` from `save.json` only. So `status` shows an answer only when `save.json` exists. The planner brief is the only text naming `answer.md` as the person's answer.
- Checker 2 and later read the earlier checker's file: the brief names `checks/<k>.md` (`brief.go::checker`, `part_earlier`).
- It does not accept or reject journal items.
- It does not run the 1.0.0 runner: `run` and `wait` are refused (`free.go::gone`, `goneRunner`).

## Assignments summary (`factory/data/assignments.yaml`, `kind: performer`, by `stage`)

- `free_plan`: the planner. Reads the request and the sources, runs no test, changes nothing. Writes `plan.json` (route, route_why, tests_product, person_sees, targets, sources, outputs, actions, executor_pages, learned, risks, checks, route_doubt, questions_open). On route `answer`, writes `answer.md`. Its final message is the plan in five lines.
- `free_onboard`: learns the project topic by topic, runs and changes nothing, asks at most 10 questions in one turn. Writes `onboard.json`.
- `free_execute`: the executor. Does the work, keeps evidence under `<task>/evidence/`, writes `work.json` (done, not_done, changed_in_plan, questions, questions_open, learned, existing, targets).
- `free_check`: a second tester. Makes the looks its pages ask for that the executor's results do not show. Writes `checks/<k>.md`, one row per look. Changes nothing in the product.
- `free_final`: the last stage. Reads all, goes to the product only where no evidence shows a finding, writes `save.json` (answer, verdict, defects, tests, questions_open, knowledge, existing, path). Its final message is the answer for the person.

## Stages of `factory/data/free-stages.yaml`, in order

1. `free_plan`: "planning"; runs_on answer, work, work_checked, onboard; exit T1; test_page `deep-look`; view_page `manual-pass`; no page or groups.
2. `free_onboard`: "getting to know the project"; runs_on onboard; exit T5; page `onboarding`; onboarding true; questions_max 10; onboarding_version 1.
3. `free_execute`: "doing the work"; runs_on work, work_checked; exit T2.
4. `free_check`: "checking"; runs_on work_checked; exit T3; groups_max 2.
5. `free_final`: "the final answer"; runs_on work_checked; exit T4.

The request kinds (`runs_on` words):
- `answer`: the planner alone; the answer is `answer.md`.
- `work`: planner, then executor; no checkers.
- `work_checked`: planner, executor, checkers, final stage.
- `onboard`: the onboarding only, begun by `start --onboard`. The planner is skipped (`run.go::stages`, `onboardPlan`).

The planner chooses answer, work or work_checked; the program checks the word and the rules at T1. Checkers: the plan's `checks` count is at most `groups_max` (2), checked at T1 (`gates.go::checkerProblems`). Each checker holds about 3 pages (`rows/brief.go` `MAX_PAGES` = 3). Checkers run one after another, each gated before the next. Page 1 is in the brief; later pages come after the earlier reply is recorded (`brief.go::checker`, `feed.go`, `feed_first`/`feed_next`). Each stage's brief states `This stage has 30 minutes` (`rows/brief.go` `STAGE_MINUTES` = 30); the factory sets no time limit beyond the ceilings.

## Ceilings (`factory/data/free-stages.yaml`, `ceilings`)

- `work_s`: counter `work_seconds`, label "time at work", unit seconds, max 20100, gap_max 14400. Time is summed over the request's record intervals, skipping time waiting for the person and capping each interval at gap_max (`ceiling.go::workSeconds`, `worked`, `gap`).
- `stages`: counter `stage_starts`, label "steps handed out", unit count, max 110 (`ceiling.go::stageStarts`).
- Both defaults are the package values (`free-stages.yaml`). The person changes them with `free ceiling --set` (section 2). The count starts at the last `start` or `go_on`. The first brief of a portion is never compared. Near 80 percent of the maximum prints a note (`part_ceiling_near`).

## Final stage output and where the person reads it

- Route `work_checked`: `save.json`'s `answer` file, named in the final brief. The default answer location is `<task>/answer.md` when the request names none. `status` prints it as `answer:`. The open questions and the defects are in `save.json` and shown by `status`.
- Route `work`: no `save.json`. The executor's final message is the answer, and it is named in `work.json` `done` with evidence (its brief). `status` prints `not done` and `not looked by` lines (`state.go::leftNotes`).
- Route `answer`: the answer is `answer.md` at the record root (planner brief). No code prints it (section 5).

## Verdict

Recon complete. No accept or reject was written; no verdict on design choices is given. One observed fact for the coordinator: the planner brief lists only answer, work and work_checked as routes, while `free-stages.yaml` row 1 also lists `onboard`. The code refuses `onboard` in an ordinary request (`onboard.go::onboardRoute`), so the mismatch is handled in code.

## Trail

Files read (all under `/home/user/Forge2-for-QAFactory/`):
- `factory/data/free-stages.yaml` (whole); `factory/data/assignments.yaml` (whole); `factory/data/gate-rules.yaml` (whole)
- `factory/tools/free/free.go`, `entry.go`, `next.go`, `mode.go`, `record.go`, `save.go`, `readonly.go` (whole); `state.go` (lines 30–90 and 283–360); `gates.go` (1–200, 225–265, 340–430); `run.go` (1–330); `brief.go` (1–360); `ceiling.go` (44–215, 260–440); `onboard.go` (100–160, 278–302)
- `factory/tools/rows/rows.go` (whole); `factory/tools/rows/free_stages.go` (whole); `factory/tools/local/caller.go` (whole)
- `factory/tools/journal/journal.go` (20–50, 296–390)
- `forge/specs/recon/20261227-factory-inventory.md` (lines 1–400)

Searches (tool Grep unless noted; counts are hits in non-test files unless noted):
- Glob `factory/tools/free/**/*`: about 50 paths
- `free` in `factory/cmd/factory/main.go`: 2 hits
- `^func |^var |^const |^type ` in `factory/tools/free`, non-test: output over the size cap, read in part; count not taken
- `GroupsMax|QuestionsMax|TestPage|ViewPage|\.Page\b|RunsOn|\.Exit\b|OnboardingVersion|Onboarding\b` in `factory/tools`, non-test: about 60 lines
- `func (ceilingSet|Start|ValidTicket|RemindDays|Requests|FirstWords|GoOn|StageRows)\b` in `factory/tools`, non-test: 8 hits
- `\.(Write|Create|Append|Set|Add|Locked)\(` in `factory/tools`, non-test: about 46 hits
- `os/exec|exec\.Command|exec\.LookPath` in `factory/tools/free`, non-test, case-insensitive, count: 0 hits (positive control `os\.Getenv|LookupEnv`, same filters: 1 hit, `mode.go`)
- `answer\.md|"answer"` in `factory/tools/free`, non-test: about 14 hits; `answer\.md` alone in `factory/tools/free`, non-test: 3 hits in `gates.go`, plus the planner brief in `assignments.yaml`
- `onboard|Onboard` in `factory/tools/free/gates.go`, non-test: 2 hits (no route check there)
- `route.*onboard` (case-insensitive) in `factory/tools/free`: about 12 hits, including `onboard.go::onboardRoute` and its call in `run.go`
- `light-factory` in `factory/tools`, non-test: about 20 hits (`paths.go::Marker`, `ReplyFile`)
- `\.(Write|Create|Append|...)` filtered to `free|rows|changes|opened|local`, non-test: used to list record writers
- Grep `light-factory` / `SessionTicket` / `FACTORY_STORY` / `FACTORY_MODE` in `factory/tools`: about 20 hits

Not done
- Not read in full: `factory/tools/free/feed.go`, `ask.go`, `changes.go`, `run.go` beyond line 330 (brief composition, gates' run, `withAsk`), `onboard.go` after 160, `state.go` outside the ranges above, the knowledge tool. Part 2 covers gates, stops, asks, resume and said in detail.
- The condition for the no-git line in `changes.go::sayNoGit` was not read.
- The exact wording of the `free` row's second line was not read.
- The program was not run and no test was run; the facts are from code and data only.
- Memory: no stored note was used. Nothing from memory is reported as a fact.

<!-- scout t-11137ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

## Digest: the free request, part 2 of 2 (gates, stops and the person)

Read-only recon from code and data. Paths are relative to the project root. No edits. Journal accept/reject not run.

### 1. What a person can do
- Answer a question the request put to them: `free said --question` (with `--option` or `--file`).
- Choose a way on at a dead end, a ceiling, or a waiting request: `free resume` (`resume`, `factory/tools/free/free.go`).
- Set a ceiling: `free ceiling --set <name>=<n|default> [--task]` (`ceilingSet`, `factory/tools/free/ceiling.go`).
- Stop a request: `free resume --choice stop`.
- Allow or deny agent writes to a set of files: answer a ban question with `said --option allow|deny` (`saidQuestion`, `factory/tools/free/ask.go`).
- Read the state: `free status` (`status`, `free.go`).
- Not a person stop: the checker's reply is relayed by the leading agent with `said --checker` (`saidCommand`, `factory/tools/free/next.go`).

### 2. Commands and flags (`subcommands` and `Usage` in `factory/tools/free/free.go`)
- **`free resume --task <id> --choice <retry|without|go_on|stop> [--file <words>]`** (`resume`, `answerAt`, `endRequest`, `closeList`):
  - `retry`: a `resumed` row, then the stage is handed again; `--file` words go into later briefs (`withWords`). Refused on a waiting request (answer it with `said`).
  - `go_on`: only at a ceiling dead end. Clears the ceiling stop; counters restart at this row (`portionStart`, `ceiling.go`).
  - `without`: only on a waiting request. Writes an `unattended` row, then `resumed`; open questions are carried and the stage marks what rests on them not done.
  - `stop`: writes `stopped`; the why text differs for a dead end or waiting request ("the person chose to stop") and a running one. If a list reply is recorded, `closeList` writes a `without` claim first.
  - `--file` is accepted only with `retry` or `go_on`.
  - Offered choices (`offeredAt`, `deadChoices`): dead end `retry, stop`; ceiling dead end `go_on, stop`; waiting `without, stop`; none, running or resumed: `stop` only.
- **`free said --task <id> --question <n> (--file <f> | --option <allow|deny|keep|undo>)`** (`saidQuestion`, `offeredWord`, `optionOffered`, `ask.go`):
  - `allow`/`deny` answer a ban question: an `opened.Row` is appended (`opened.Add`, the only writer). The last row for a glob and branch decides (`opened.Standing`).
  - `keep`/`undo` answer a changes question (`changes_question`, `factory/tools/free/changes.go`). `keep` settles those paths; `undo` leaves them open, the person undoes the change, git is asked again later.
  - A file whose whole content is one offered word counts as that option (`offeredWord`); else the file is the person's words.
  - Refused if the option is not offered or the question is already answered with an option (`optionOffered`).
- **`free said --task <id> --checker <n> --page <p> --file <f>`** (`said`, `writeSaid`, `factory/tools/free/feed.go`): records one checker page's reply, written by the agent to `.light-factory/reply.md` (`paths.ReplyFile`). Gate `needSaid` refuses until every checker page has a reply. The person is not asked.
- **`free ask --task <id> --blocks <text> --file <question file> [--ban write --glob <glob>]`** (`ask`, `askingStage`, `questionFile`, `questionCap`, `banPart`):
  - Only the leading agent of an in-flight stage asks. Refused in a dead end, at a ceiling, or in a stopped or closed request. The question file must sit inside the request folder and be non-empty.
  - Without `--ban`: written to `free/<id>/questions/<n>.json` under the work root. Numbered lines. Onboarding: one ask, at most `questions_max` (10) over the project (`questionCap`, `free-stages.yaml`).
  - With `--ban write --glob`: `--glob` without `--ban` is refused. The glob must pass `opened.Refuse`. Refused outside live mode and when the branch HEAD is unreadable. The code adds the glob, branch, matching count and first files (`opened.Count`), and the offered `allow`/`deny` (`ban_question` row, `factory/data/assignments.yaml`). A ban question holds no number.
  - Lifting: a later `said --option allow|deny` on a new ban question, or deleting the matching lines of `.light-factory/opened.jsonl` (the `ban_question` text names this route).

### 3. What is stored and where (paths as the code builds them, relative to the project root)
- Request record: `.light-factory/free/<id>/` (`Record.Dir`, `lookup`, `state.go`; `paths.Marker` = `.light-factory`). Rows file `journal.RowsFile`. Questions `free/<id>/questions/<n>.json`. Briefs `free/<id>/briefs/`. Reply `.light-factory/reply.md`.
- Gate rows in the rows file: `gate`, `gate_return`, `debt`, `knowledge_dropped`, `dead_end`, `stopped`, `waiting`, `resumed`, `stopped` (`gate`, `giveBack`, `left`, `planLeft`, `deadEnd` in `run.go`).
- Opened places: `.light-factory/opened.jsonl` (`opened.File`); fields glob, branch, task, question, option, at. A file over 1 MiB opens nothing (`opened.Max`, fail closed).
- Project ceiling words: `.light-factory/ceilings.jsonl` (`ceilingsFile`, `keepForProject`).
- Changes baseline: a file in the request record (`baselineFile`, `changes.go`).
- Stage and ceiling data: `factory/data/free-stages.yaml`. Gate table: `factory/data/gate-rules.yaml`, read by `pages_check.ReadGateRules`.

### 4. Where the product stops and asks the person
States that wait for the person: `waiting` and `dead_end` (`awaitsPerson`, `state.go`).
1. Open question in live mode: `asked` → `park` writes `waiting`, prints the questions (`part_ask_led`, or the list). No gate runs. Answered by `said --question`, then `resume --choice without` or `next`.
2. Ordinary dead end, live mode: `deadEnd` writes `dead_end` with a `part_dead_end` question; answered by `resume --choice retry|stop`. A plan form that fails twice reaches this (`planLeft`).
3. Ceiling, live mode: `stopAtCeiling` writes `dead_end` with `ceiling` set and a `part_ceiling_end` question; answered by `resume --choice go_on|stop`.
4. Changes question at the request's last exit: `changes` writes a `changes_question` with keep/undo.
5. Checker reply missing: the next `next` refuses until the agent relays it (`needSaid`). Not a person stop.
- In comparison or night mode nobody is asked (`unattended`, `carry`, `deadEnd`): an ordinary dead end becomes `stopped` in comparison and in night mode; a ceiling in night mode stays a waiting `dead_end`. `FACTORY_MODE` sets the mode (`modeWord`, `mode.go`); default `live`; values `live`, `comparison`, `night`.

### 5. The gates, the ceilings, and what the product does not do

**Gates T1 to T5** (rows in `factory/data/gate-rules.yaml`, all `when: exit`, `owner: data`; code `factory/tools/free/gates.go`; predicate constants `factory/tools/pages_check/due.go`):
- **T1** over plan.json, answer.md; checks `plan_form` → `gatePlan` → `checkPlan`. Plain words: goal and route_why non-empty; route is one of the first table row's routes; answer.md required on a plan-only route; actions and risks on later routes; checkers only on checker routes, within the table's bound; every page is in the index, no page in two checkers; targets (at least one main, unique names, weights); scope forms; route_doubt shape; tests_product and person_sees rules (`testingProblems`); executor_pages in the index. Knowledge ids not in the store become `knowledge_dropped` rows, not a stop.
- **T2** over work.json, plan.json; `work_form` → `gateWork`. done, not_done, learned, questions_open are lists; each done row names evidence files inside the project that exist; each not_done row has what and why; done and not_done not both empty; every plan target has an account entry (looks or a not_looked reason; the reason is not judged).
- **T3** over checks/<n>.md, plan.json; `check_form` → `gateCheck`. The plan names checkers; n in range (0 = all); checks/<k>.md exists; its closing targets block accounts every target; an optional learned block is a list of rows.
- **T4** over save.json; `save_form` → `gateSave`. answer is a project file or "final message"; each defect names an existing file; knowledge rows; path is a list; test counts; verdict word one of `ready`, `ready after your checks`, `not ready`, `not decided`; a test product needs a verdict (`wordProblems`).
- **T5** over onboard.json; `onboard_form` → `gateOnboard`. knowledge is a list; topics non-empty; each topic has id and an outcome (done, asked, unavailable, not_applicable) with what that outcome needs; an asked outcome names an existing question file.

- **Gate fails**: first failure gives one return (`giveBack`: a `gate_return` row, `collect.Return`, a fresh brief with the problems). Second failure: for T1 form problems → a dead end (`planLeft`); for T2 to T5 each remaining problem becomes a `debt` row and the request goes on (`left`).
- **Input missing or unreadable**: `readRecord`/`fault` turn it into an ordinary problem: "`<file>` is missing", "is larger than 1 MiB", "cannot be read (cause)", "is empty", "is not JSON" (`record.go`, `gates.go`). Not a crash. A stage that wrote no record file is handed again once, with no return spent (`handCut`).
- **on_unknown**: every row says `"ask"`. `GateRule.OnUnknown` is parsed and checked only for non-blank (`pages_check/due.go::GateRule.problems`). Nothing branches on it. Searched `OnUnknown|on_unknown|...` in `factory/` non-test: 12 hits (5 in the rows file, the struct and its field list, and the `opened`/`whileStopped` control rows).
- The table must hold exactly one rule per (when, checks) pair from `gatePairs`; any other row refuses the table (`checkGateRows`).

**Ceilings** (`factory/data/free-stages.yaml`, `ceilings`; reader `rows.Ceilings`):
- `work_s` (`work_seconds`): max 20100 s of work in the portion; an interval over `gap_max` 14400 s counts as 14400; time at a waiting or dead end does not count (`worked`).
- `stages` (`stage_starts`): max 110 hand-outs in the portion.
- At max the request stops before the next brief is written (`ceiling`, `stopAtCeiling`). At 80% of max only a line is printed. `free ceiling --set` overrides the table max (request or project word); default is the table's.

**Dead end**: `deadEnd` writes `dead_end` (a question for the person in live mode) or `stopped` (comparison, or ordinary dead end in night mode). The person is shown the `part_dead_end` or `part_ceiling_end` question with its reason. `view` (status print) was not read in full.

**changes and git** (`factory/tools/changes/changes.go`, `factory/tools/free/changes.go`):
- Start: `changes.Take` runs `git rev-parse --show-cdup`, `git rev-parse --verify -q HEAD` (or `git hash-object -t tree --stdin` when there is no commit: the empty tree id, no `-w`), `git diff --name-only ...`, `git ls-files -o --exclude-standard`. Baseline saved in the request record. Read-only; git runs with fsmonitor off, optional locks off, a time limit (`git`).
- Last exit: `changes.Since` repeats the calls and hashes changed files with sha256 (`hash`). Asked about only when no allowed place covers it and no keep settles it (`exitChanges`). Plan-named result places are listed, not asked (`madeHere`).
- No git write command found (searched `"(add|commit|stash|checkout|reset|update-index|write-tree|config|apply|restore|clean|hash-object|diff|ls-files|rev-parse|read-tree)"` in `factory/tools/changes` non-test: 6 hits, all read-only).

**Opened places** (`factory/tools/opened/opened.go`): a row is added only by `said --option allow|deny` on a ban question. `opened.Allowed` is called from one place, `exitChanges`. No write guard that blocks an agent's write was found: searched `opened\.(Allowed|Standing|Add|Read|Refuse|Count)\(` in `factory` non-test: 6 hits, none a write guard. The `ban_question` text says a deny keeps the work as a patch under `.light-factory/`; searched `patch` in `factory/tools/free` non-test: 2 hits, both in error strings. Named in `factory/data/assignments.yaml` (`ban_question`), not found in code: "keep the work as a patch".

**Stop flag** (`factory/cmd/factory/main.go` commands table and `refusedByStop`; `factory/tools/free/readonly.go::ReadOnly`): while the stop flag stands the only `free` verb that runs is `status` (`ReadOnly` true when args[0] is `status`). Every other free verb is refused with the stop line; `status` prints the stop line and that only `status` works until it is lifted (`sayStopped`). `version`, `install`, `stop` always run; `journal` runs only its read-only verbs.

### 6. Trail
Files read: `factory/data/gate-rules.yaml`, `factory/data/free-stages.yaml`, `factory/data/assignments.yaml` (ban_question and changes_question rows), `factory/tools/free/gates.go`, `free.go`, `next.go`, `run.go`, `ceiling.go`, `ask.go` (header and the ask, questionFile, questionCap, banPart, openList, asked, park, carry, saidQuestion, optionOffered, offeredWord, saidNext ranges), `readonly.go`, `mode.go`, `onboard.go` (gateOnboard, topicProblems), `record.go` (fault), `changes.go` (changes, exitChanges, standing, tooMany), `factory/tools/changes/changes.go` (git, list, Take, Since, hash), `factory/tools/opened/opened.go` (Add, Read, Lines, Allowed, Standing), `factory/tools/pages_check/due.go` (ReadGateRules, checkGateRows, problems), `factory/tools/rows/free_stages.go` (CeilingMax, CeilingNumber), `factory/tools/paths/paths.go` (Marker), `factory/cmd/factory/main.go` (commands, refusedByStop).

Searches (pattern, scope, hits):
- Glob `factory/tools/free/**`: 50 files. Glob `factory/tools/{changes,opened}/**`: 6 files.
- Grep `^func (said|ask|ceilingSet|next|ReadOnly|sayStopped|deadChoices|readReply|answerGiven|stateRow|kindOf|sayCeilings|ceilingHit|checkCeilings)\b` in `factory/tools/free` non-test: 11 hits.
- Grep `(free|factory) (resume|said|ask|next|ceiling|status|start)|...|ReadOnly|Stopped|STOP` (case-insensitive) in `factory/cmd/factory/main.go`: 8 hits.
- Grep `func |const |var |...` in `factory/tools/free` non-test: output too large, saved and read in parts.
- Grep `gate|overGate|stages|...|errStop|go_on|"retry"|"without"` in `factory/tools/free` non-test: 22 hits.
- Grep `patch|func \(r \*runner\) asked|awaitsPerson|waitingOpen|...` in `factory/tools/free` non-test: 2 patch hits (error strings) plus name hits.
- Grep `opened\.(Allowed|Standing|Add|Read|Refuse|Count)\(` in `factory`: 6 hits.
- Grep `git|exec\.|"status"|"diff"|...` in `factory/tools/changes/changes.go` (case-insensitive): 9 hits. Grep `git\(|"(add|commit|...)"` in `factory/tools/changes` non-test: 6 hits.
- Grep `ban_question|changes_question|"ceilings"|ceilings` in `factory` non-test: 22 hits.
- Grep `CeilingMax\s*=|func CeilingNumber|...|"free"|Rel:|Dir:` in `factory/tools` non-test: 12 hits.
- Grep `Marker\s*=` in `factory/tools/paths/paths.go`: 1 hit.
- Final verification (only run after the last reads; no edits made): Grep `OnUnknown|on_unknown|opened\.Allowed\(|opened\.Add\(|whileStopped: (always|journal|free)` in `factory` non-test: 12 hits; the positives (`opened.Add`, `opened.Allowed`, the three `whileStopped` rows) confirm the search shape.

Not done:
- `view` and the full `status` print, and the `next` branches beyond those named; not needed for the five sections, and the DoD cites them only where named.
- The text of the dead-end and ceiling questions (`part_*` rows): only slot names and wiring were read.
- `factory/tools/opened/branch.go::Branch`: not confirmed whether it runs a command or reads the `.git` files.
- `factory/tools/stop` (the flag's setter) and any other writer of the opened store beyond `opened.Add`: not searched.
- Live behaviour: no command was run against a real request; this is code and data only.

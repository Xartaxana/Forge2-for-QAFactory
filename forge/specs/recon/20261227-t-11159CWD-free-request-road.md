# Recon t-11159CWD: the free request's road in main (27.12.2026)

The scout's final message, verbatim. For the goal document `forge/specs/20261227-story-on-request-road-plan.md` (L-698CWD). The Architect's spot check is at the end.

**Digest: the free request's road in `main`, facts only.** Repo root `C:/QAFactory/forge2-repo`. Code is `factory/tools/free/` (Go, stdlib). The stage table is `factory/data/free-stages.yaml`. No file was written and no command was run, so there is no verification run and no verdict. I did not run journal accept or reject.

**E1. Route, in the names code uses**

- `start`: `free.go::start` → `onboard.go::startRequest` (refuses a project not yet onboarded) → `free.go::startLocked` (while other requests are open and `--new` is not given, it shows them and starts nothing) → `startRecord`: `journal.Start`, `record.go::Open`, `changes.go::takeBaseline`, a `start` row, `sayFront`, `sayNoGit`, `ledContinue`. The chat agent acts; no subagent.
- `next`: `next.go::next` → `agentLed` → `ask.go::endWaiting` → `run.go::newRunner` → `next.go::runner.lead` → `leadOn` → `gateHanded` (gates the stage the last `next` handed) → `run.go::overGate` → `run.go::stages` → `stageGroups` → `stage` → `brief` → `handOut` → `next.go::hand`.
- `hand` writes `briefs/<n>-<stage>.md`, appends a `stage_start` row and prints a door. The door is `part_next_led` (a fresh subagent) or `part_next_same` (the subagent that did the previous step). `same` is set for a page above 1, a return, an answer turn, a cut step, or a reopened request (`next.go::door`).
- Stages (`free-stages.yaml`): `free_plan` (exit T1, planner, routes `answer|work|work_checked|onboard`, `test_page` `deep-look`, `view_page` `manual-pass`); `free_onboard` (T5, onboard route only); `free_execute` (T2); `free_check` (T3, `groups_max` 2); `free_final` (T4).
- Brief content: `brief.go::slots` fills request, task, knowledge, language, plus role slots (planner: max and page ids; executor: `executor_pages` plus the stage page; checker: its group pages and the results named in `work.json`; final: every `checks/<n>.md`, the said replies and the questions asked). `run.go::brief` adds `part_safety`, `part_factory`, and in live mode `part_ask`, which lists the test places (`changes.go::testPlaces`).
- Freshness: the planner and each handed stage get a new subagent unless `door` says otherwise (FACTORY.md: "a fresh one, or the one that did the step before").

**E2. The record** (`record.go::Open`, `state.go::place`, folder `free/<id>/` in the work root)

- Written at open by code: `request.md`, `pages/<id>.md`, `index.md` (`craftFiles`), `knowledge.md` (`knowledge.Rows`, only when rows exist), `checks/evidence/.keep`.
- Written by code: `baseline.json` (`changes.go::takeBaseline`), the rows file (`state.go::appendRow`, `claim`, `claimRows`), `questions/<n>.json` (`ask.go::writeQuestion`), `questions/<n>.answer.md` and the answer fields (`ask.go::saidWrite`, `saidQuestion`), `checks/<n>.said.md` (`feed.go::writeSaid`), `briefs/*`.
- Written by the agent, read by gates (`gates.go::ownFile`): `plan.json` (`readPlan`: goal, route, route_why, actions, risks, checks, route_doubt, executor_pages, knowledge, learned, scope, outputs, tests_product, person_sees, targets), `answer.md`, `work.json` (done, not_done, learned, questions_open, targets, answers), `checks/<n>.md` (```targets and ```learned blocks), `save.json` (answer, defects, knowledge, questions_open, tests, verdict, path, existing), `onboard.json` (topics, knowledge).
- Written by the saver (`save.go::save`): knowledge rows through the knowledge package, then `pathLine` → `collect.Path` and `journal.PathEnd`. The answer route ends with no path line.

**E3. The person**

- Kinds of question: blocking `ask` from a stage (`ask.go::ask`, `asked`, `park` → `waiting`); the open list `questions_open` (`openList`, once, on the last route stage); the changes question (`changes.go::changes`, options `keep`/`undo`); the test-write permission (`ask.go::banPart`, options `allow`/`deny`, writes `opened` entries); dead end (`run.go::deadEnd`, `deadChoices`: retry/stop, or go_on/stop for a ceiling); ceiling (`ceiling.go::stopAtCeiling`); onboarding cap of 10 (`ask.go::questionCap`).
- Keep-or-undo: `changes.go::changes` runs at the route's last exit, after `gate` and before the row. One question lists every changed file outside the standing places, the request's own output places (`madeHere`) and the work root. It is not asked when nothing is left.
- Answer path: `free said --question n` → `ask.go::saidQuestion` (option checked by `optionOffered`, words written by `saidWrite`) → `asked` / `answerTurn` hands the reply to the stage that asked (`takerOf`). The final brief shows all questions with replies (`brief.go::final`). Unattended mode (`carry`) closes questions with a `carried` row.
- `resume` takes only the choices a row offered (`free.go::offeredAt`).

**E4. Checkers**

- Plan `checks` is a list of `{pages}`. `gates.go::checkerProblems` enforces the count (at most `groups_max`), a known page id, and no page in two groups.
- Each checker group gets its own brief; its pages are handed one at a time (`next.go::handPage`, `feed.go::pageText`). Each page's reply is recorded by `free said --checker n --page p` (`feed.go::writeSaid`, header check `replyProblem`). Group k+1 starts only after group k's gate (`run.go::stageGroups`).
- Wording of what each checker is asked: in the performer rows of the assignments file, not read (see Not done).
- Failed gate: `run.go::gate` → `giveBack` once (`gate_return` row, `collect.Return`, then `sendBack`). The `returned` flag stops a second return. Leftovers after that: a plan's form problems → dead end; other leftovers → `debt` row (`run.go::left`).
- Attempts: `run.go::attempt` counts `stage_start` rows. Ceilings: `work_s` 20100 s and `stages` 110, with `gap_max` 14400 (`free-stages.yaml`, `ceiling.go`).

**E5. Enforcement at exits**

- `gates.go::Gates` maps exit predicate to gate: `plan_form`→`gatePlan` (T1), `work_form`→`gateWork` (T2), `check_form`→`gateCheck` (T3), `save_form`→`gateSave` (T4), `onboard_form`→`gateOnboard` (T5). Gate rule rows are read by `pagescheck.ReadGateRules`.
- Gates check form: field presence, list types, evidence paths inside the project (`evidenceProblems`, `evidenceFault`), targets accounted for (`accountProblems`), `verdict` words (`verdictWords`), counts and wording (`wordProblems`, `countProblems`), knowledge row shape (`rowFormProblems`).
- The code comments state the boundary: "The gate judges form only; whether a file shows the claim is the checkers' and the final stage's (P27)" (`evidenceProblems`).
- Request-end checks: `changes.go::exitChanges` (git baseline, no git = debt row), `run.go::takenProblems` (planner must write `answers` when a reply was handed over).

**E6. Requirements and tests**

- No requirement register and no requirement-to-check-to-result link in non-test Go. Negative claim: `Grep` with `(?i)requirement|autotest|automat|test_page|TestPage|requirements` over `factory/tools/free` excluding `*_test.go`. Positive control, same tool and filters: that pattern matched `autotest` in `brief.go` and `gates.go` and `test_page` in `brief.go` and `gates.go`. Zero matches for `requirement` in non-test code.
- Nearest structures: `plan.targets` (`gates.go::readTargets`, `targetProblems`: at least one `main`, names unique) and each target's account (`accountProblems`: `looks` ≥ 1 or a `not_looked` reason, which is never judged).
- Tests: `tests_product` (bool) and `person_sees` (bool) decide whether `deep-look` and `manual-pass` are in `executor_pages` and a checker group (`gates.go::testingProblems`, `heldProblems`). The executor brief gets `runs`/`build` slots only when `TestsProduct` is true (`brief.go::slots`).
- Autotest count: not found in code. No count gate and no count question. `save.json` `tests` rows (`level, origin, passed, failed, not_run, list`) are counted only for consistency (`wordProblems`). Autotests changed are printed in chat, not asked (`state.go::existingNotes`).
- Reuse of the project's own test means: not found in `factory/tools/free`. Knowledge rows reach the stages through `knowledge.Selected`, but whether they carry project test practice is outside this package and not read.

**Completeness: Go files under `factory/tools/free` (35)**

- Production (17): `answers.go` (AnswerOf, the knowledge reader of answers); `ask.go` (question file, cap, ask/said, answer turns, ban); `brief.go` (slots, roles, knowledge slot); `ceiling.go` (ceilings and their stop); `changes.go` (baseline, keep/undo question, testPlaces); `entry.go` (reminder and held start, open-request list); `feed.go` (checker page feed, said files); `free.go` (verb table, start, status, resume, stop); `gates.go` (Gates, Plan reader, T1–T4 gates); `mode.go` (live/comparison/night); `next.go` (next, agentLed, lead, hand, door, said); `onboard.go` (onboarding start, T5 gate); `readonly.go` (status while stopped); `record.go` (Open, craftFiles, read); `run.go` (runner, stages, gate, giveBack, deadEnd); `save.go` (savers, knowledge rows, path line); `state.go` (rows I/O, claims, refusals, view).
- Tests (18): `answers_test.go`, `ask_test.go`, `brief_test.go`, `ceiling_test.go`, `changes_test.go`, `entry_test.go`, `free_test.go`, `gates_test.go`, `mode_test.go`, `next_test.go`, `onboard_test.go`, `prints_test.go`, `readonly_test.go`, `record_test.go`, `run_test.go`, `save_test.go`, `state_test.go`, `stub_test.go`. Each is paired with its code file by name. Test bodies were not read, so their parts are by name only.

**Not done**

- Not read in full: `ask.go` (lines 1–235, 420–460, 506–580, 670–770, 870–end); `brief.go` (400–end); `ceiling.go` (60–265, 375–end); `entry.go` (60–end); `feed.go` (80–end); `free.go` (460–end); `gates.go` (400–481, the checks and pages problems); `onboard.go` (130–end); `run.go` (700–end); `save.go` (260–530); `state.go` (300–530, 610–end).
- Not read: `factory/data/craft-pages.yaml` and the assignments file (performer and checker wording, `ban_question`, `part_*` texts); `pages_check` and `knowledge` packages; `journal` rows constants.
- Test bodies not read; `testdata/` fixtures not read.
- No live run; all claims are what the code says, not runtime behaviour.

**Trail**

- Glob: `factory/tools/free/**/*` (repo root).
- Grep (content, non-test): `^func |^type |^var |^const ` over `factory/tools/free`; the same over the named production files.
- Grep (content, tests): `^func Test` over `factory/tools/free` (head-limited; names truncated).
- Grep (case-insensitive): `(?i)requirement|autotest|automat|test_page|TestPage|requirements`, non-test, over `factory/tools/free`.
- Read: `factory/tools/free` (directory, failed); `factory/FACTORY.md`; `factory/START.md`; `factory/RULES.md`; `factory/craft/automate.md`; `factory/craft/check-selection.md`; `factory/data/free-stages.yaml`; `factory/tools/free/{free,run,next,gates,brief,record,ask,changes,save,state,feed,mode,readonly,answers,ceiling,entry,onboard}.go` (ranges as in Not done).
- Read: the persisted search results of one Grep call (a file of the session's own tool results, outside the repository).
- Not read: `factory/tools/free/testdata/`, `mybooks-seeds`/`mybooks-traps`, `measure/runs`.

## The Architect's spot check (27.12.2026)

Run in the main checkout: `factory/data/free-stages.yaml` holds the five stages with the exits T1, T5, T2, T3, T4, `groups_max` 2 on `free_check` and the two ceilings as written; a case-insensitive search for `requirement` over the non-test Go files of `factory/tools/free` finds no file, and the same search for `autotest` finds three (`brief.go`, `gates.go`, `state.go`; the digest names two); `next.go` holds both `part_next_led` and `part_next_same`. The claims hold. One slip of the trail: the digest names `factory/FACTORY.md`, the file is `forge/FACTORY.md`.

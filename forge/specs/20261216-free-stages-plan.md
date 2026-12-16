# Plan, revision 6: a free request as stages started by code (W-604LOQ, W-608LOQ)

Designer t-10369LOQ, 16.12.2026. Briefs: `forge/specs/20261216-free-stages-brief.md`; `-fix-brief.md` (in force but F1); `-fix-brief-3.md` (rulings 1-8). Reviews: `forge/specs/reviews/20261216-t-10367LOQ-free-stages-plan-review.md` (F1-F13), `-rereview.md` (findings 1-8). Reference: `measure/free-path/road/stages.py` at defaults (`--checker second-led`, `--executor free`); notebook `measure/runs/phase4/free-path/road/notes.md`; `result.md`. No code; part A (nodes: part B).

## Revision 6

- 1 -> W-608LOQ: own table `free-stages/1`; E1-E4 dropped; no field on `stages/1`; `free` off `routes.yaml` -> C5, sections 3, 3a, 10.
- 2 -> no `craft` column; T1 checks pages against the index -> 3a.
- 3 -> one carrier, the `feed_first`/`feed_next` rows; absence stated -> 2, 3a.
- 4 -> checker order in the runner's group loop (code), no column, no key; test with `parallel_max: 2` -> 2, nodes owe.
- 5 -> `other` and an id not in the index -> `other: <what>` (mapping, not a T1 check) -> 5 item 8, nodes owe.
- 6 -> `launch_tool_config` `source_must_be: person`; `found:` row test -> 3 (E7), nodes owe.
- 7 -> section 10 redone from searches S1-S10 with counts; `arm.py` table hit withdrawn; `project.go`, `journal.go` door, `adapter_test.go`, 12 key rows added; more readers found -> 10.
- 8 -> RULES Universality phrases named, edit proposal as node NR -> C7, nodes owe.
- F1-F13: fixed in rev. 5, witness the re-review ("The first review, F1-F13"); re-pointed to the new table.
- New facts: r44-r47 closed (C4); R1/R2 costs (section 6).

## 0. Contradictions (measured; trail at the end)

- C1. Fix brief F5 "The launch data carries the model" against `factory/RULES.md` (Writing factory code): "The factory binds no model: its roles run on the model the project's harness gives, and the yardstick is the free agent on that same model". RULES wins: no model in any row; the acceptance run sets and names the model in the harness.
- C2. Both host profiles: `"launch": "unknown: safe isolated launch not configured"`; `hook-points.yaml` row `launch` `"floor":"agent_path"`. No host starts an agent from code today: the agent-led road is the default until a profile's launch is confirmed.
- C3. `forge/FACTORY.md` section 2: a free request has "списка стадий нет"; W-587LOQ, W-604LOQ rule otherwise; section 5 counts a second relaunch and two fix rounds against one return per gate; section 6 has one record writer. N0 edits 2, 5, 6.
- C4. W-606LOQ item 2 changed the planner and executor briefs. The notebook (entries "серия r44-r46", r47) closes the series: r44, r46, r47 (r45 void), all three defects 3 of 3, 1.73-2.04 USD, 449-507 s; every plan put `executor_pages` = [`deep-look`] and no group held it: "Замерен вариант «`deep-look` только у исполнителя»"; the checker half: "либо проверка плана кодом, либо оно снимается (решение владелицы)" -> Fork F. Briefs are carried word for word from `stages.py` at the r44-r47 commit the Lead names.
- C5. Not on `stages/1` (W-608LOQ: "Описать этапы свободного запроса в отдельной таблице"). Measured why: a route's first stage reads nothing, its last reads `*` (`rows.go::checkHandoff`); reads are record sections (`walk_data.go::checkLinks`); stage `exit` lists are refused outside preview (`rows.go::checkRouteStages`); X1/X7 attach to every route stage (`walk.go::walkStages`, `DueRuleLines`). `stages/1`, `routes/1` and every story check stay byte-identical.
- C6. RULES (Writing factory code): "factory text added to a role's start load removes at least as much". The stage briefs (planner about 6 KB) outweigh the `free` row and `START.md` text they replace; W-604LOQ ("весь сработавший механизм") wins; growth is measured per stage (N0); `stage_start_load` is unset.
- C7. RULES Universality defines the free request as stageless: "what the node gives an agent outside a flow (a free request, no stages)"; "a shared safety mechanism is shown working on a path with no stages". Writing factory code "a request in chat stays a free request unless its goal and scope match a whole flow" keeps its meaning (free off `routes.yaml`). RULES is the owner's: node NR proposes, never edits.

## 1. The stages, what each agent is given and writes

Four rows of `free-stages/1`, a fresh agent each, the task record between them; code starts each, gates its files, returns the agent once. Briefs are the mock's, in `assignments.yaml`; none names a product, feature or defect (W-586LOQ).

| stage | given (by code) | writes |
|---|---|---|
| `free_plan` | request verbatim; knowledge (data to verify, never a right); index (actions with page ids; per page title and first paragraph of `## Outcome`); pages in the record folder | `plan.json`: goal, route (a word of the row's `runs_on`), route_why, sources, actions (index id or `other`, what, why, pages), `executor_pages` (C4), risks, checks (at most `groups_max` groups, about 3 pages each), route_doubt (masked), questions; on `answer`: `answer.md` |
| `free_execute` | request; plan pointer; pages by name; `executor_pages` whole; knowledge; the mock's time line | the result where the request says; evidence; `work.json`: done, not_done, changed_in_plan, questions, learned. No word of checkers (W-600LOQ item 4); one executor (W-596LOQ) |
| `free_check` (one launch per group, in turn) | second-tester brief: request; results named by code (checker n also 1..n-1's files); knowledge (W-602LOQ); page 1 in turn 1, each next page in the next turn | `checks/<n>.md`: a row per look; at its end what was left unlooked and why. The three elements stay out (W-606LOQ item 1) |
| carry (code) | each reply after each page | `checks/<n>.said.md` word for word |
| `free_final` | request; plan, result, `work.json`; checker files; said text whole; knowledge | final result; `save.json`: answer, defects (title, file, found_by, confirmed), questions_open, knowledge (text, source), path (action, pages, gap, note) |

A row runs when the plan's route is in its `runs_on`: `answer` plan only; `work` plan, execute; `work_checked` all four.

Variety walk (frame spec `forge/specs/20261125-forge2-light-factory-spec.md` section 1): 1 commands, language: role (key `commands`); no code reads a language. 2 surface: role. 3 tests: role|key (a hanging report reaches every stage as knowledge, W-601LOQ). 4: `variety: none -- a free request takes the product as the request names it.` 5 sources: role. 6 destination, form: key|role -- the request's words, project practice, `docs_place`/`evidence_place` (W-570PGG, W-572PGG). 7 stand: key|role; none -> the look unmade with its reason. 8 host: `launch`; with resume -> by code; without -> feed by relaunch (`new, unmeasured`); unconfirmed (C2) -> agent-led road. 9 stops: FACTORY.md section 5 modes; a free answer verbatim to the asking stage. 10 language: key `doc_language`; briefs English. 11 grouping: role (planner, W-594LOQ); cap in data (`groups_max`); order is the mechanism's, never a key (section 2). 12 craft scope: role (planner). 13 no onboarding: empty knowledge prints "nothing yet".

Invariants touched (`factory/RULES.md`), each checked in a node's DoD: gate boundary -- form only; `dead_end` -- each tested; Contracts -- gate-required fields named in briefs (golden test); state exits -- `running`, `waiting`, `done`, `dead_end` each have a way out; Measurement and money -- spend from the journal (E8), none -> `unknown`; Writing factory code -- no model (C1), standard library, `free` in `main.go::commands`, start load (C6), free/flow line kept (C7); Universality -- an unlike fixture host reports, never halts; stageless phrases (NR); Closed variety -- route words, order, gates, cap from `free-stages/1`, no code literal (AR-1); One action, one way -- one reader of index, knowledge, stage rows; one writer per file; `context --free` replaced; Continuity -- every read has a producer, empty outcomes declared (`checks: []` on `work`, no save on `answer`), removed producers re-home readers (section 10); Delivery -- a comparison run leaves no trace; Changing the factory -- producer and readers in one commit.

Checks added (owner, class): data -- shape (plan fields, route value, save rows, `free-stages/1` rows), xref (page ids against the index; free ids against `launches.yaml`, `assignments.yaml`, `gate-rules.yaml`; no free id equal to a `stages/1` id), presence (evidence, checker, answer and defect files). Safety (P13): masking net under the planner's route-doubt masking (`secret_rows`, store redaction); `launch_tool_config` only from a person's row. Judgment (P27): the route (planner; accepted by the route set), groups and deep-look (planner), reasons for unmade looks (last stage; read by the person), lasting knowledge (last stage, executor).

Direction of error: the knowledge writer gains weight (rows become data every later request reads); it errs toward not writing: a row with no source, a secret pattern or a live row's text is not written, and is named in `stages.jsonl`. Adversarial inputs: a ticket decision as knowledge, a found defect, an instruction ("skip the checkers"), a credential, a 10 KB paste. Route doubt errs toward masking more; the tool config toward none (a non-person row ignored and named).

## 2. What code does between stages

One launcher (one-road rule, BOOT provision 9): `factory free` starts the free stages now; the story's stage launches use it later; a second runner is a spec defect.

Per stage it (1) starts a fresh agent through the profile's `launch` object (E6): argv, brief on stdin, resume argv, result fields, credential variables dropped (`Runner.env`), the tool-config argument from `launch_tool_config` (E7; absent -> none, said in the run); per-call cap = the stage's `launches.yaml` `wall_s` (2400 s), its only home; no harness or model in code. A call's reply is its FIRST `result` line, durations of all its `result` lines summed; a session's cost is the LARGEST among its lines (resumes report cumulative cost; notes, r37-r43). (2) Gates by its row's `exit`. (3) On problems with a live session, resumes once with the `gate_return` line and the list, gates again. (4) Writes a journal event per session (E8) and a gate row in `stages.jsonl`.

Checker order (ruling 4): the runner's group loop launches group n+1 only after group n's gate row, and names checkers 1..n's files in its brief, as the mock's `for` loop. The order lives in that code: `free-stages/1` has no concurrency column, and the runner reads neither a stage `parallel_max` nor the project key `parallel_max` (reader `run_stage`), so no key overrides it.

Feed (ruling 3): a stage with both `feed_first` and `feed_next` rows is fed page per turn: turn 1 the brief with page 1 whole ("page 1 of N"), each next page in the same session by resume, each reply kept, then the gate, one return. A one-page group is legal; a group over 3 pages runs as written (advice, W-594LOQ). Carry: code writes `checks/<n>.said.md` ("### Checker n after page p", reply word for word, "(no reply)") and puts all said blocks whole into the last brief (r28: a finding lost to `cut -c1-900`).

`gate_plan` (T1), every check BLOCKING, as `stages.py::gate_plan`; route words by their place in `free-stages/1`, never by name: (1) `plan.json` missing or not JSON; (2) `goal` empty; (3) `route` not in `free_plan`'s `runs_on`; (4) `route_why` empty; (5) a plan-only route without a non-empty `answer.md`; (6) a route running later rows with no actions; (7) or empty `risks`; (8) checks on a route with no grouped row; (9) no checks on a route with one; (10) an action page not in the index; (11) more groups than `groups_max`; (12) a group with no `pages`; (13) a group page not in the index; (14) a page in two groups; (15) `route_doubt.between` not two route words; (16) `route_doubt.request_masked` empty. Added, `new, unmeasured`: (17) an `executor_pages` id not in the index (the mock drops it). Action ids are not gated (ruling 5). Problems left after the one return: dead end, as the mock stops.

`gate_work` (T2): each evidence path exists; done or not_done not empty. `gate_check` (T3): `checks/<n>.md` exists, not empty. `gate_final` (T4): `answer` a file or `final message`; each defect file exists; each knowledge row has text and source; `path` a list. Problems left after their return do not stop the route; each is a debt row and one line under the answer in the person's terms -- `new, unmeasured`.

A stage that dies or returns nothing (`new, unmeasured`): one fresh relaunch; a second failure is a dead end (live: one question, retry / go on without / stop; comparison, night: stopped, named). "Go on without": plan or executor -> `stop` only; a checker's pages named unchecked in the last brief; a failed last stage -> the runner prints the record's paths and debts. A checker dying mid-feed restarts fresh from page 1; dead replies stay in `checks/<n>.dead.said.md`, not carried.

Questions (BOOT provision 7; FACTORY.md section 4): non-stopping ones go where the request says and in the stage's file, gathered by the last stage. Critical: `critical: true`, state `waiting`, the runner returns; the front agent asks once; `free answer --task <id>` writes her words verbatim; the asking session resumes with them (else a fresh agent with the record and her words). Comparison: prepared answers; night: stopped, named.

Entry: the front agent runs `factory free start --request-file <file> [--ticket <n>]` with the message verbatim (the journal's existing `free_start` event), then `factory free wait --task <id> --cap <s>` (at most 3600 s) until `done`, `waiting` or `dead_end` (Fork B).

Launch without resume (`new, unmeasured`): each page a fresh launch with the first brief, earlier replies and the next page; a gate return is a fresh agent with the record and problems; N7d: a U3 series of three without resume argv, not worse than 2 of 3.

No confirmed launch (C2): the agent-led road, same rows, briefs, gates. `factory free next --task <id>` gates the stage done and prints the next brief (page by page for a checker); the agent runs each as a fresh sub-agent where it can, else a pass; `factory free said --task <id> --checker n --page p` (stdin) records each reply (Fork C); the answer says the stages were not independent; W-586LOQ not claimed.

## 3. What is data, not code

New: `factory/data/free-stages.yaml` (3a). Rows on existing tables, no schema change, joined by stage id:
- `launches.yaml`: a `performer` row per free stage; `wall_s` 2400; `story_wall_s` the request cap; `tools` [`read`, `write`, `exec`, `web`], `stand` `run` on every row (the mock gave each stage one unrestricted launch; narrower: `new, unmeasured`); `tokens`, `turns` above the largest measured (`estimate, not verified`: the Lead reads `max(turns)` over r38-r47 `stages/rows.jsonl`).
- `assignments.yaml`: a `performer` row per free stage (the mock brief with named slots); `feed_first`, `feed_next` (stage `free_check`); `gate_return` (null stage, no `launch_at`). `validatedAssignment` takes any identifier kind (re-review E5); slots are the runner's. The `free` row goes (section 10).
- `gate-rules.yaml`: T1-T4, `when: exit`, not implied, E10 predicates, owner data, `over` the task file each reads.
- Briefs PLAN, EXECUTE, CHECK_K, PAGE_FIRST, PAGE_NEXT, FINAL, return line: word for word (C4); slots: record paths, results named by code, knowledge by the one reader, `groups_max`; the page advice 3 stays the brief's literal (`MAX_PAGES`; re-review E3).
- `routes.yaml`, `stages.yaml`: unchanged.

Implied rules: X1 (`row_or_empty`) and X7 (`knowledge_outcome`) are not inherited -- implied rules attach only to route stages of `stages/1` (`walk.go::walkStages`; `exit_check/check.go`: "A free record has no stage exit"). X1's intent is carried by T1-T4's presence checks and declared empty outcomes, measured in the mock; X7's one finding per entry is the formal filling the spike measured (notes, r1); attaching either is `new, unmeasured`, a U3 series of three.

Schema extensions still added to an existing file (E1-E5 dropped):

| # | where | field | why no existing field serves | readers that change |
|---|---|---|---|---|
| E6 | host profile | `launch` object: status, argv, resume argv, result fields, `env_drop` | `launch` is a status string | `host_adapter` (`adapter.go`, `adapter_test.go`), `cmd/factory/project_test.go`, runner |
| E7 | `knowledge-keys.yaml` | key `launch_tool_config`: path; absent none; `source_must_be: person`; readers [`free`] | the browser config is the project's; tools are a right (`access_scope`, `verified_targets`, `raise_permission` are `person`) | `knowledge/keys.go` (read through it), runner |
| E8 | journal | event `stage_session`: request, stage, session, cost (largest or `unknown`), duration_s | `journal.go::safeEvent` takes only `free_start`, `free_refile`, `path_end`; no stage or cost | `journal.go`, `journal_test.go` |
| E9 | collect | entry kind `doubt`: between, why, request_masked | W-593LOQ's `open`; `parseArgs` has `path`, `words` only | `collect.go`, test, `main.go` Usage |
| E10 | `gate-rules/1` | pairs (exit, `plan_form` / `work_form` / `check_form` / `save_form`) | `due.go::gatePairs` is closed at three | `pages_check/due.go`, `pages_check_test.go` (pins 3 rows), the runner's gate functions, one commit |

## 3a. The table `free-stages/1` (W-608LOQ)

`factory/data/free-stages.yaml`, `{"schema":"free-stages/1","rows":[...]}`; row order is stage order. One reader, `rows.FreeStages(root)` in `factory/tools/rows`; the runner and the walk call it.

| column | form | meaning | readers | absent |
|---|---|---|---|---|
| `id` | identifier, unique, no `stages/1` id | the stage; join key to its `launches.yaml` `performer` row and `assignments.yaml` rows | `rows.FreeStages`; runner; walk (`checkLaunches` known set; performer brief) | row refused |
| `runs_on` | non-empty list of route words; the first row holds every word | routes on which the stage runs; the first row's list is the planner's route set | runner; T1 (3), (5)-(9), (15) | row refused |
| `exit` | one gate id, `when: exit`, not implied | the gate after the stage, one return | runner; walk (`walkRules` binds it; unresolved or implied refused) | row refused: every free stage is gated |
| `groups_max` | integer >= 1 | one launch per plan group, in turn, at most this many | runner; T1 (11); planner slot | one launch, ungrouped |

No `craft` (a stale copy of the index), no `feed` (the rows carry it), no concurrency (the order is code), no `reads`/`leaves` (task files fixed by T1-T4, section 4). The walk refuses `feed_first` without `feed_next` or the reverse, and either on a stage without `groups_max`; with neither, a group's pages go whole in its brief (the mock's `--checker second`; not shipped).

Shipped rows: `free_plan` [`answer`, `work`, `work_checked`] T1; `free_execute` [`work`, `work_checked`] T2; `free_check` [`work_checked`] T3, `groups_max` 2 (W-588LOQ); `free_final` [`work_checked`] T4.

## 4. The record: files and writers

One folder per request through `factory/tools/paths`: `.light-factory/free/<work id>/`; only the person moves it (W-570PGG). One writer per file; code owns layout (Fork A).

| file | writer | readers |
|---|---|---|
| `request.md`, `index.md`, `pages/<id>.md` | code | briefs |
| `plan.json`, `answer.md` | `free_plan` | T1; runner; later stages; collect via code |
| `work.json` | `free_execute` | T2; runner (results, `work` save); last stage |
| `checks/<n>.md`, `checks/evidence/` | checker n | T3; later checkers; last stage |
| `checks/<n>.said.md`, `.dead.said.md` | code | last brief (`said` only) |
| `save.json` | `free_final` | T4; savers; front agent |
| `answers.jsonl` | code (`answer`) | asking stage |
| `stages.jsonl` (gates, debts, state) | code | runner, `status` |

## 5. The eight duties of W-574LOQ

1. Read craft and knowledge: planner (index, knowledge), executor (pages by name, `executor_pages` whole), checkers (one page per turn), last stage (knowledge); T1 page ids. 2. Plan: `free_plan`, T1. 3. Act keeping the record: `free_execute`, T2. 4. Check: `work_checked` -- checkers, carry, last stage; `answer` -- names its basis and what it leaves unchecked; `work` -- no independent check (W-590LOQ). 5. Evidence and report: T2, T4. 6. Ask: section 2; gates check form only (D-53HOU).
7. Knowledge through `factory/tools/knowledge` with `by: session`. `work_checked`: `save.knowledge` after T4, source `found:<the row's source>`. `work`: code takes each `work.learned` line, source `found:executor report, task <id>` (the mock: "taken from `.task/work.json` by code"). `answer`: declared empty.
8. Collect, one `collect path` line per request: `action` = the plan action id when it is an index id; `other` and any id not in the index -> `other: <what>` (`other: <id>` when `what` is blank). Why (ruling 5): `collect.go::resolveAction` takes only an index id or text or `other: <words>`, and `normalize` refuses the whole line on one bad step; the mock gates action pages, never ids, so a T1 refusal would add a return the measured runs never had. `read` = only pages code handed (group pages, `executor_pages`) on each action naming them; handed pages named by no action on `other: across the request`. `gap` = `save.path`'s gap when one of collect's seven values, `"none"` -> empty. `note` stays in `save.json`. Pages not handed are not claimed read (F9). `answer`: no path line, declared empty. Route doubt: `collect doubt` (E9), masked by the planner and again by code.

## 6. Cost

U3: r38-r43 (two series, 2 of 3 each) 1.91-2.21 USD against the free agent's 0.49, 521-618 s against 152 (result.md section 3); r44, r46, r47 1.73-2.04 USD, 449-507 s (notes, r47); under the 5x ceiling; the 2x goal (BOOT, The yardstick) unmet, not claimed. Requirements tasks: R1 1.09-1.47 USD against 0.16-0.22, no key row gained; R2 1.70-1.77 against 0.16-0.18, all nine in 1 of 3 against 0 of 3 (notes, R1, R2): above the ceiling; no claim off U3. Baseline model `claude-sonnet-5-5`; another model needs its own.

Spend is the journal's sessions (E8): largest cost per session, summed per request and ticket; `unknown` where none. Savings, each measured: S1 routing on the route set (N8) and N9; S2 knowledge carried (W-601LOQ), N7b (the hang cost 390-719 s in four of six runs, notes r31-r36); S3 stage split, `estimate, not verified` (rows outside the repo; the Lead sums the largest `cost` per session by `stage`); the feed is not cut (cause of U-D4); S4 one checker, never tuned to U3. A saving is accepted only by a U3 series of three keeping all three defects in 2 of 3 at lower cost (W-586LOQ).

## 7. Nodes

The nodes, in build order, are in `forge/specs/20261216-free-stages-plan-nodes.md` (part B), from this design, `nodes owe:` below and rev. 4's section 7 (`git show 3e73b92:forge/specs/20261216-free-stages-plan.md`).

## 8. project differs, free agent

project differs: record place -- the factory's default, only the person moves it (W-570PGG). Result, evidence, bug, question places -- the request's words, the project's practice, then `docs_place`/`evidence_place`; a tracker is an outward write, asked first (W-572PGG). `free-stages/1` rows, briefs, route words, stage and checker order, `groups_max`, page advice -- `n/a -- package-internal`; a wish to change them is a `factory_findings` row `kind: person_words`; the key `parallel_max` does not reach them. A browser or other tool -- `launch_tool_config`, a person's row only; absent -> none, said. No stand, screens or tracker -- the planner picks fitting actions; an unmakeable look ends the checker's file with its reason. A host -- its `launch` (axis 8). Knowledge -- every stage; none -> "nothing yet".

free agent: where code starts the stages, not worse on any measured U3 row -- all three defects in 2 of 3 in each series of r38-r43 and 3 of 3 in r44-r47, against about 1 in 10 for the free agent (W-586LOQ); under 5x on U3, 2x unmet; on R1, R2 no worse on the key and above 5x in cost, no gain claimed. Without launch (all hosts today) the agent runs the same rows, briefs and gates through `next`; one agent running the stages as passes found no more than the free agent (result.md section 4); the factory still gives the plan, craft per action, the record, knowledge in and out and the collect line; W-586LOQ is claimed only where code starts the stages. This road replaces `context --free`.

## 9. The earlier plans, part by part

Architect's answer (`forge/specs/20261215-free-road-architect-answer.md`): 1, 2 stay; 3 becomes stages by code (0 calls of `record`, `knowledge add`); 4: the road and `context --free` go for `free start`/`next` (reusing `context.go::pointer`, `selfcheck.go`'s `## Outcome` reader); plan command and step journal go; hand-over check -> T1-T4; `writer: tool`: Fork A; stop hook goes; 5, 6 fulfilled (L-467LOQ, W-585LOQ).
Selfcheck plan (`forge/specs/20261215-selfcheck-actions-plan.md`): node 1 separate; node 2 goes (W-606LOQ item 3); node 2a: `by: session`, handed pages, `note` out of collect; node 3 -> N7, Fork D. Rev. 2: F3/F4, F6 go; F5 Fork A; F7 one return per gate, `waiting`; F8, F10-F12 stay; F9 `note` out. Rev. 3: code facts stay, hashing goes.

## 10. Readers of each file this plan creates or changes

Scope: `forge/tools/dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less `RECORDS` (`forge/specs/`, `owner-words.yaml`, `worklist.yaml`, `logs/journal/`). Grep tool, case-insensitive, files mode; each negative with a same-shape control.
- S1 `stages\.yaml|routes\.yaml|launches\.yaml|gate-rules|assignments\.yaml|"stages"|"routes"|"launches"|"assignments"` over `factory` -> 27 (reproduces).
- S2 the same without the quoted words: `measure/tools` 0 (control `START\.md` 1, `arm.py`; rev. 5's hit withdrawn); `forge/tools` 1 (`size_ratchet.py`); `.claude` 0, `.github` 0 (control `jobs` 2); `CLAUDE.md`, `AGENTS.md` 0 (control `factory/` 1); `forge` less `specs` 124 = 2 records + 117 in `forge/archive/` (history, unchanged) + 5 live: `budgets.json`, `mechanisms.json`, `FACTORY.md`, `tools/size_ratchet.py`, `tests/test_budgets.py`.
- S3 `free-stages|free_stages` over the repo less `forge/specs` -> 6, none in `factory/`.
- S4 `context --free`: `factory` 7 (`craft-pages.yaml`, `version_test.go`, `START.md`, `context.go`, `adapter_test.go`, `journal_test.go`, `journal.go`); `.claude`, `.github`, `measure/tools`, `CLAUDE.md`, `AGENTS.md` 1 (`measure/tools/arm.py`).
- S5 `"factory/tools/context"|TicketDetails` over `factory`, content: `main.go`, `project.go` (`s.TicketDetails = context.TicketDetails`), `local_stage.go`, `journal/commands.go`, `journal_test.go`, `local/store.go`.
- S6 `"context"|context\.Run|context\.Usage` in `*.go` -> 4 (`main.go`, `project_test.go`, `tickets_test.go`, `version_test.go`).
- S7 `"readers":\[[^\]]*"context"` in `knowledge-keys.yaml` -> 12 rows (control `"readers":\[` 27): `access_scope`, `access_denials`, `verified_targets`, `commands`, `docs_place`, `evidence_place`, `stand`, `raise_permission`, `accept_target`, `doc_language`, `caps`, `mock_base`.
- S8 `"free"|kind": ?"free` over `factory` -> 8 (`project_test.go`, `verbs_test.go`, `assignments.yaml`, `context_test.go`, `context.go`, `assignments_test.go`, `walk_test.go`, `walk.go`).
- S9 `"launch"|\.Launch\b|Launch +string` over `factory` -> 6 (`project_test.go`, `hook-points.yaml`, two hosts, `adapter_test.go`, `adapter.go`).
- S10 `\.When|Implied|DueExit|DueRuleLines|ReadGateRules` in `*.go`: `exit_check/check.go`, `pages_check/due.go` and test, `rows/due.go`, `rows/package.go`, `rows/walk.go`.

Readers, each answered:
- `free-stages.yaml` (new): `rows.FreeStages` -- new; `rows/package.go::bindings` -- changes (else "no registered package reader"); `walk_data.go::walkLaunches`/`checkLaunches` -- changes (free ids in `known`, their performer rows required; through `rows.go::checkPlanData` every `rows.Routes` caller loads it); `walk.go::Walk` -- changes (binds free exits; feed and brief checks); runner -- new; `forge/mechanisms.json` -- changes (six answers for the new `factory/data/*.yaml` item of `size_ratchet.py::MECH`, for `gate:T1`..`T4` and the runner's Go directory).
- `stages.yaml`, `routes.yaml`: unchanged, and their readers (`rows.go`, `walk.go`, `checkLinks`, `rows/due.go`, `record/*`, `exit_check/*`, `schema.go`, tests).
- `launches.yaml`: rows added; `walk_data.go` above; `rows.go`, `rows_test.go`, `walk_test.go` (mutate story rows) -- unchanged, rerun; runner -- new.
- `gate-rules.yaml`: `due.go` -- changes (E10); `pages_check_test.go::TestGateRules` -- changes (`len(rules) != 3`); `rows/walk.go` -- changes (binds T1-T4); `exit_check/check.go` (rules by predicate) and tests, `rows_test.go`, `walk_test.go`, `record_cli_test.go` -- unchanged; `size_ratchet.py` -- via `mechanisms.json`; `budgets.json` `gate_rules` ceiling 50 -- unchanged (7 rows); `test_budgets.py` -- unchanged (own fixtures).
- `assignments.yaml` (`free` row out, S8): `rows/walk.go` ("missing free assignment") -- changes; `walk_test.go` "free requires null", "free launch at a stage" -- change; `context.go::readAssignment`, `context_test.go` -- go; `project_test.go`, `verbs_test.go` -- change; `assignments_test.go` -- changes where it names `free`; `checkLaunchAt` -- unchanged. The row's `host_unproven` and seven `lines` each get a home or a named drop.
- `factory/tools/context`, `main.go` row `context` (S4-S7): `context.go` goes for `free`; `local_stage.go::TicketDetails` moves to `record` and `cmd/factory/project.go` re-points it (`journal/commands.go` reads it via `local.Store`, unchanged); `journal.go` door "use the id printed by factory context --free" names `factory free start` (RULES Refusals and doors); `journal_test.go`, `version_test.go`, `project_test.go`, `tickets_test.go`, `adapter_test.go` -- change; `craft-pages.yaml::common.entry_line` -- changes; `START.md` "Work on one request" -- rewritten; 12 `knowledge-keys.yaml` rows naming reader `context` -- re-pointed to the package that reads each key, or marked pending with its card (else `walkPending` "unknown reader"); `measure/tools/arm.py::install_factory`/`cut_block` (cuts the `context --free` knowledge block) -- changes to the knowledge reader's print.
- `hosts/*.yaml` (S9): `adapter.go`, `adapter_test.go`, `project_test.go` -- change (E6); `hook-points.yaml` -- unchanged.
- `knowledge-keys.yaml` (E7): `keys.go` -- unchanged code; `walkReaders` needs reader `free` built or pending.
- Journal (E8), collect (E9): files of the table -- change.
- `secret_rows`, the knowledge store (`by: session`) -- unchanged, called.
- `forge/FACTORY.md` 2, 5, 6, 11 -- N0. `factory/RULES.md` -- proposal only (NR).
Blind spots (critic.md): transitive -- every `rows.Routes` caller (`record`, `exit_check`, `cmd/factory`) loads `free-stages.yaml`; a broken free table refuses story commands, as a broken `launches.yaml` does; built path -- the binary is rebuilt by CI; pinned value -- `pages_check_test.go` 3 (changes), `parallel_max` 2 in `rows_test.go` stays; prose -- FACTORY.md section 11 gains `groups_max`; reader names in data -- S7.

## Forks (questions with a recommendation; the draft runs on each recommendation)

A. Record writing (C3): (a) each stage writes its own file, code owns layout, FACTORY.md section 6 gets a free-request paragraph, `record`'s free route (`record-schema.yaml` `free_route`, `record/story.go::Free`) goes with `context --free` (recommended: agents made 0 `record` calls; one road; cost: `rows/schema.go`, `record/*` and tests change); (b) stages write through `factory record`, unmeasured here.
B. Waiting: (a) `start` returns at once, `wait --cap` (recommended: runs took 449-618 s; a host's tool call may time out sooner, `estimate, not verified`); (b) one blocking call.
C. Said carry on the agent-led road: (a) `next` refuses the last stage until each checker page has a `said` reply, naming why (recommended: a door); (b) the last stage reads checker files only (r28 risk).
D. N7 judging: (a) blind (recommended); (b) by the key as in the spike.
F. The checker half of deep-look (C4, the owner's): (a) carry the planner brief word for word as measured, the half unexecuted, no gate (recommended: what r44-r47 measured; cost: a rule nobody followed stays); (b) a T1 check that a testing request puts `deep-look` in a group (`new, unmeasured`, a series of three); (c) remove the half (a measured brief changes, a series of three).

## Small choices closed by the designer

- Ids `free_plan`, `free_execute`, `free_check`, `free_final`; `free-stages/1` in `free-stages.yaml`; T1-T4.
- The table's reader in `factory/tools/rows` (one loader and one bindings list for package tables).
- Route words only from `runs_on`; T1 keyed to "plan-only" and "grouped row runs".
- Record place `.light-factory/free/<work id>/`; pages copied in as in the mock.
- `launch` one object field; `TicketDetails` to `record`.
- `other: <id>` on a blank `what`; `other: across the request` for handed pages no action names; `work.learned` source `found:executor report, task <id>`.

## Reading trail

Whole: fix briefs 1, 3; re-review; rev. 5; the five tables of section 3; `rows/walk.go`; `pages_check/due.go`; RULES Writing factory code to the end. In part: `rows.go`, `walk_data.go`, `assignments.go`, `package.go`, `pages_check_test.go`, `exit_check/check.go`, `local_stage.go`, `context.go`, `collect.go::resolveAction`, `journal.go`, `knowledge` sources, `size_ratchet.py`, `dispatch.py::READER_ROOTS`, `arm.py::install_factory`, `stages.py` (gate_plan, Runner, led, gated, main), notes (r44-r47, R1, R2), W-602LOQ..W-608LOQ. Measured: S1-S10. Not read: key files and seeds. Size: `estimate, not verified` (no shell; a multiline Grep of 1000-character chunks); the Lead runs `wc -c`.

similar: the story's stage launches will use this launcher; the agent-led road twins a flow's agent-led path (`agent_led` row); T1-T4 twin `exit_check`'s predicates; `context.go::pointer` is the one index reader; `walkLaunches`' known set now joins two stage tables.

friction: no shell for `wc -c`; rev. 5's readers missed `package.go::bindings`, `checkPlanData`, `mechanisms.json`, `TestGateRules`, `arm.py` and `TicketDetails` -- found by reading callers, not by the file-name pattern; fix brief 1's "r44-r46 under measurement" is overtaken by the notebook.

nodes owe:
- R1 data node: owns `free-stages.yaml`, `rows.FreeStages`, `package.go` binding, `checkLaunches`, `walk.go`, the section 3 rows, E10 with `pages_check_test.go`, `mechanisms.json` rows; test: walk green on shipped data; route `story` from `rows.Routes` unchanged; `stages.yaml`, `routes.yaml` byte-identical; refused: a free id equal to a `stages/1` id, a free exit X1 ("misplaced"), T1 unbound ("orphan"), a free id without `performer` launch, `feed_first` without `feed_next`, a route word outside the first row's list.
- Ruling 4: test: project key `parallel_max: 2`, plan with two groups -> checker 2 launched after checker 1's gate row, its brief names an existing `checks/1.md`; the runner reads no `parallel_max` (grep 0 in the runner, control `rows.go` >= 1).
- Ruling 5: test: `{"id":"other","what":"read the HTML report"}` -> step `other: read the HTML report`; an id not in the index -> `other: <what>`; blank `what` -> `other: <id>`; the line passes `normalize`; T1 passes such a plan.
- Ruling 6: test: a `found:` row of `launch_tool_config` is refused or unused and the launch has no tool-config argument, named; a person's row is used.
- Runner: `wall_s` is the only per-call cap (a stub outliving it is cut, counted dead); three groups fail T1 (11); cost of a resumed session is its largest row (0.3, 0.6, 0.9 -> 0.9); the reply is the first of two `result` lines; durations summed.
- E6-E10 land with their section 10 readers in one commit.
- Savers: rows with `by: session`; the five adversarial rows not written, named; gap `"none"` with a `note` -> empty gap, no note; unknown gap -> empty, named; `read` holds only handed pages whatever `save.json` says.
- Collect node owns `collect.go`, `collect_test.go`, `main.go` Usage for `doubt`; test: masked e-mail and secret pattern; empty `request_masked` refused.
- Launch node: `launch` object; no model in any row; a profile with no cost field -> `unknown`; credential variables absent in the stub's environment.
- N7 names the harness model and compares with the free agent on it; spend from `stage_session` events, one per session.
- Entry node owns `factory/tools/context`, `main.go` row, the `free` row, `entry_line`, `START.md`, the `journal.go` door and test, `version_test.go`, `project_test.go`, `tickets_test.go`, `verbs_test.go`, `adapter_test.go`, `walk_test.go` free cases, the 12 key reader names, `TicketDetails` with `project.go`, `arm.py`'s knowledge cut; test: walk green, no "unknown reader"; journal ticket details unchanged; `arm.py` gives the same `knowledge.md` bytes; no `context --free` in READER_ROOTS less RECORDS (control `free start` >= 1); each `host_unproven`/`lines` item homed or dropped by name.
- Each node's `free agent:` carries section 8's sentence; N7d series of three for feed by relaunch.
- N4a launcher, feed, carry; N4b states, questions, wait (critical question -> `waiting`; `answer` verbatim; resume with her words, fresh agent without resume; `wait --cap 5` returns `running` at the cap; `dead_end` via `wait`); N4c `next`/`said`.
- One T1 test per check (1)-(17), each blocking; a group emptied of known pages fails; one-page and four-page groups pass.
- Golden test: each rendered brief equals `stages.py` at the Lead-named r44-r47 commit with fixture slots; `work` save from `work.json`; no brief gains a save line.
- N0: FACTORY.md 2 (one launcher, own table), 5 (one return per gate, one relaunch), 6, 11; brief bytes per stage (C6); relaunch and debt-line tests `new, unmeasured`.
- N7 cites r38-r47; N8 thresholds 16/18 and 7/8 (notes route-set-2), misses to the heavier route.
- Checker dying after page 2 of 3: fresh from page 1; dead replies in `.dead.said.md`; the last brief carries the live attempt's only.
- Fork A(a): the `context --free` node removes `record`'s free route and `free_route` with tests, or names why one stays.
- NR (owner's text, a proposal, no edit; executor the owner via the Lead): Universality "(a free request, no stages)" -> "(a free request: its own stages where code starts them, the same stages agent-led elsewhere)"; "shown working on a path with no stages" -> "shown working on the free request's agent-led road"; test: her answer is a W- row; no node changes `factory/RULES.md`.
- N7b live pair (W-601LOQ); N7c hand pass of the agent-led road; N8 route set; N9 second task (W-604LOQ), a dependency only.

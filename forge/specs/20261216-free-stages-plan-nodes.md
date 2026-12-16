# Part B: build nodes of the free stages (W-604LOQ, W-608LOQ)

Designer t-10371LOQ, 16.12.2026. Design: part A, `forge/specs/20261216-free-stages-plan.md` rev. 7 (accepted; cited as "A" with its section). Rev. 4's node list (A section 7) was not readable here (no shell for `git show 3e73b92`); its ids and splits are taken from review t-10367LOQ (findings 2, 5, 7: N2/N3 data, N4 -> N4a/N4b/N4c, N5 savers, N6 entry, N7, N8, N9). Forks F and G are not decided here; briefs run on F(a).

## Common to every code card (a builder reads its card and this section)

- Worktree from the session branch; write only `owns`; Go 1.26: `export GOTOOLCHAIN=go1.26.12`.
- `RATCHETS` = `for j in size universality refs words suppress rule-cuts; do python -B forge/tools/ci.py --base origin/main --only $j || exit 1; done` (lessons of the split plan: base-compared jobs run locally; universality is mandatory).
- `WALK` = `go -C factory run ./cmd/factory rows walk --pilot && go -C factory run ./cmd/factory pages_check`.
- Tests: rows strongest first, `input -> expected`; written top-down until test lines reach code lines (forge/TESTING.md 5); every row names `expected from:` (A section, a ruling, the mock `stages.py` at fd35e9c, or a W- record). Each new read of a file states missing, broken (not JSON), empty and oversized (> 1 MiB, the `collect.readInput` bound) input.
- The commit message carries the node's `project differs:` and `free agent:` lines, the invariants touched (A section 1) and how each is kept, and any `ratchet-raise:` line the ratchets ask for. No model name in any row, test or text (C1). No edit of `factory/RULES.md`.
- S8F (A section 8, `free agent:`, carried whole in every code commit): "where code starts the stages, not worse on any measured U3 row -- all three defects in 2 of 3 in each series of r38-r43 and 3 of 3 in r44-r47, against about 1 in 10 for the free agent (W-586LOQ); under 5x on U3, 2x unmet; on R1, R2 no worse on the key and above 5x in cost, no gain claimed. Without launch (all hosts today) the agent runs the same rows, briefs and gates through `next`; one agent running the stages as passes found no more than the free agent (result.md section 4); the factory still gives the plan, craft per action, the record, knowledge in and out and the collect line; W-586LOQ is claimed only where code starts the stages. This road replaces `context --free`."
- S8P (A section 8, `project differs:`): carried whole; each card names which of its clauses the node touches.
- Series merge: nodes merge in build order into `w/free-stages-int`; the series lands on `main` as ONE squashed commit (the piece 2-4 precedent), so E6-E10, every producer and its readers land in one commit (RULES Changing the factory); `go-dead` and the full CI set are judged on the integration head (node NX), never per node.

## Build order

1. Wave 1, parallel (owns pairwise disjoint): R1, NJ, NC, NL; document nodes N0, NR any time.
2. NG (after R1). 3. NB (after R1, NL). 4. N4a (after NG, NB, NJ). 5. NS (after N4a, NC). 6. N4b (after NS). 7. N4c (after N4b). 8. NE (after N4c). 9. NA (after NE). 10. NX (merge). 11. N7c (after NX); N8; N7; N7b; N7d (after N7).
Shared files and their writers, in sequence: `factory/cmd/factory/main.go` N4a -> NE; `factory/data/assignments.yaml` R1 -> NE; `factory/data/gate-rules.yaml`, `launches.yaml` R1 only; `forge/mechanisms.json` R1 -> N4a; `factory/data/knowledge-keys.yaml` N4a -> NE; `factory/tools/journal/journal.go`, `journal_test.go` NJ -> NE; `cmd/factory/project_test.go`, `host_adapter/adapter_test.go` NL -> NE; `factory/tools/free/free.go` N4a -> N4b -> N4c; `free/run.go` N4a -> NS -> N4b.

## R1 -- data, table and walk

goal: `free-stages/1` with its rows on the existing tables, one reader, the walk's refusals, E10, the briefs and their golden test.
owns: `factory/data/free-stages.yaml` (new), `factory/data/launches.yaml`, `factory/data/gate-rules.yaml`, `factory/data/assignments.yaml`, `factory/tools/rows/free_stages.go` (new), `rows/free_stages_test.go` (new), `rows/brief.go` (new), `rows/brief_test.go` (new), `rows/testdata/briefs/` (new), `rows/package.go`, `rows/walk.go`, `rows/walk_data.go`, `rows/assignments.go`, `rows/assignments_test.go`, `rows/walk_test.go`, `factory/tools/pages_check/due.go`, `pages_check/pages_check_test.go`, `forge/mechanisms.json`.
depends on: none.
build:
- `free-stages.yaml` (new): `{"schema":"free-stages/1","rows":[...]}` as A 3a shipped rows: `free_plan` [answer, work, work_checked] exit T1; `free_execute` [work, work_checked] T2; `free_check` [work_checked] T3, `groups_max` 2; `free_final` [work_checked] T4.
- `rows/free_stages.go::FreeStages(root) ([]FreeStage, error)` (new), `FreeStage{ID, RunsOn []string, Exit string, GroupsMax int}`: the one reader (via `table[T]`/`local.PackageData`); refuses wrong schema, empty rows, a non-identifier or duplicate id, empty `runs_on`, a word outside the first row's list, `exit` not one id, `groups_max` < 0, no row with `groups_max`.
- `package.go::bindings`: row `{"free-stages.yaml","W-608LOQ","rows"}`.
- `walk.go::Walk`: calls `FreeStages`, then new `walkFree`: a free id equal to a `stages/1` id; free exit unresolved, not `when: exit`, implied ("misplaced"), or predicate not a free form; a free-form rule bound on a `stages/1` stage; a rule bound in both tables; `feed_first` without `feed_next` or the reverse, or either on a stage without `groups_max`; a free id with no `performer` assignment -- each a finding. `walkRules` counts free exits as bound (else "orphan"). X1/X7 are NOT attached to free stages.
- `walk_data.go::checkLaunches`: free ids join `known`; each needs a `performer` launch row; any other kind on a free id is a finding.
- `assignments.go::ReadAssignments`: expands `launch_at` `"*"` to the `stages.yaml` ids (new `expandLaunchAt`); `Launchable` drops its `"*"` branch, so `"*"` admits `stages/1` ids only.
- `pages_check/due.go`: constants `PlanForm`, `WorkForm`, `CheckForm`, `SaveForm` (`plan_form` ...) and `FreeForms` (new); `gatePairs` gains the four `exit` pairs.
- `gate-rules.yaml`: rows T1-T4, `when: exit`, `implied` false, `checks` the four predicates, `owner: data`, `class: presence` (T1 also xref), `over` `plan.json`+`answer.md` / `work.json` / `checks/<n>.md` / `save.json`, debt and door lines in the person's terms.
- `launches.yaml`: four `performer` rows, `wall_s` 2400, `tools` [read, write, exec, web], `stand` run, `tokens` 300000, `turns` 80, `story_wall_s` 7200, `warn_at` 0.8 (A 3: each at least twice the largest measured).
- `assignments.yaml`: `performer` rows for the four free ids = PLAN, EXECUTE, CHECK_K, FINAL of `stages.py` at fd35e9c word for word; `feed_first` = PAGE_FIRST, `feed_next` = PAGE_NEXT (stage `free_check`); `gate_return` (stage null, no `launch_at`) = the mock's return line; the mock's code-built fragments as rows (Q1). Slots keep the mock's `%(name)s` / `%(name)d` form; `.task` becomes `%(task)s`; `%(max)d` and `%(pages)d` filled from `groups_max` and `MAX_PAGES`.
- `rows/brief.go::RenderBrief(text string, slots map[string]string) (string, error)` (new): replaces each `%(name)s`/`%(name)d`; an unfilled or unused slot is an error. Constants `MAX_PAGES` = 3, `STAGE_MINUTES` = 30 with their W- records.
- `forge/mechanisms.json`: six-answer rows for `factory/data/free-stages.yaml` and `gate:T1`..`gate:T4`.
tests:
- shipped data -> `rows walk` green; `rows.Routes` route `story` unchanged; `stages.yaml`, `routes.yaml` byte-identical to the base (sha256).
- golden: each rendered brief with fixture slots (`task` = `.task`, request, knowledge, results, page texts) -> equals the mock's text at fd35e9c rendered with the same slots (testdata produced by `git show fd35e9c:measure/free-path/road/stages.py` and a one-off render; command in the test's `expected from:`); no brief holds a save line or a field the mock lacks.
- a free id `plan` -> finding; free exit X1 -> "misplaced"; T1 bound nowhere -> "orphan"; a free id without `performer` launch -> finding; `feed_first` without `feed_next` -> finding; a route word outside the first row's list -> refused; no `groups_max` row -> refused (ruling 3(d)).
- ruling 7: a `plan_form` rule on story stage `plan` -> finding; T2 bound in both tables -> finding; a `cases` launch row on `free_check` -> finding; `Launchable(fix_round, free_check)` -> false, `Launchable(fix_round, plan)` -> true.
- `pages_check_test.go::TestGateRules`: 7 rules; a second `plan_form` rule -> refused; a free form at `ci` -> refused.
- `FreeStages`: missing file -> error naming it; not JSON -> error; `rows: []` -> error; > 1 MiB -> error; `groups_max` 0 -> one launch ungrouped (A 3a absent), -1 -> refused.
- `RenderBrief`: unfilled slot -> error; extra slot -> error; empty slot value -> rendered empty.
edges: no new column on `stages/1`, `routes/1`; `parallel_max` untouched; no route word, gate id or stage id as a code literal outside data (AR-1); a broken free table refuses story commands like a broken `launches.yaml` (A 10 blind spots).
project differs: S8P clause "`free-stages/1` rows, briefs, route words, stage and checker order, `groups_max`, page advice -- n/a -- package-internal; a wish to change them is a `factory_findings` row `kind: person_words`".
free agent: S8F; node: the stage rows and briefs the free agent never had, data only.
estimate: 200
DoD: `cd factory && go test ./tools/rows/ ./tools/pages_check/ && cd .. && go -C factory run ./cmd/factory rows walk --pilot && go -C factory run ./cmd/factory pages_check && RATCHETS`

## NG -- gates T1-T4

goal: the four exit gates as code, every check blocking, keyed by predicate.
owns: `factory/tools/free/gates.go` (new), `free/gates_test.go` (new), `free/testdata/gates/` (new).
depends on: R1.
build: `free/gates.go::Gates` map predicate -> func(record dir, index, table) []string; `checkPlan(plan, answerBytes, index ids, table) []string` pure (Q8); T1 checks (1)-(17) of A 2 in that order, route words by their place in `free-stages/1` (plan-only = a word only in the first row; grouped = a word of the row with `groups_max`); action ids not gated. T2: each evidence path exists (the mock's `#`/`::` cut), `done` or `not_done` non-empty. T3: `checks/<n>.md` exists, not empty. T4: `answer` a file or `final message`; each defect file exists; each knowledge row has text and source; `path` a list. Problem texts are the mock's.
tests:
- one row per T1 check (1)-(17), each -> its problem, every one blocking; a group whose pages are all unknown -> (13); a one-page group -> pass; a four-page group -> pass (advice only).
- T2: evidence `out/a.png#x` present -> pass; missing -> problem; both lists empty -> problem. T3: empty file -> problem. T4: `final message` -> pass; `path` a string -> problem; a knowledge row without source -> problem.
- each gate: missing file, not JSON, empty object, > 1 MiB -> a problem, never a pass.
edges: gates read form only (RULES gate boundary); no stage id in a gate; a problem names the file and field.
project differs: n/a -- package-internal (record files and their form).
free agent: S8F; node: the form checks the free agent's own work never had.
estimate: 170
DoD: `cd factory && go test ./tools/free/ && cd .. && RATCHETS`

## NL -- the launch object (E6) and the knowledge getter

goal: a host profile's `launch` becomes an object; the launch command and its result fields are built from it.
owns: `factory/data/hosts/claude-code.yaml`, `factory/data/hosts/codex.yaml`, `factory/tools/host_adapter/adapter.go`, `host_adapter/adapter_test.go`, `host_adapter/launch.go` (new), `host_adapter/launch_test.go` (new), `factory/cmd/factory/project_test.go`, `factory/tools/knowledge/cli.go`, `knowledge/knowledge_test.go`.
depends on: none.
build:
- `adapter.go::profile.Launch` becomes `Launch` object: `status` (`unknown: <why>` | `confirmed`), `argv`, `resume_argv` (empty = no resume), `result` (`type`, `reply`, `session`, `cost`, `duration_ms` field names), `env_drop`. Both shipped profiles: status `unknown: safe isolated launch not configured`, other fields empty (C2). `load` refuses a missing status.
- `launch.go::Confirmed(s) (Launch, bool)`; `Launch.Command(stdin io.Reader, resume, toolConfig string) (*exec.Cmd, error)`: argv, resume argv when resume is set, the tool-config argument only when `toolConfig` is set, env = `os.Environ()` less `env_drop`; `Launch.Cost(line map[string]any) string` -> decimal or `unknown` when the profile names no cost field or the line lacks it.
- `knowledge/cli.go::Get(s, key, area) (string, error)` (new, exported); `runGet` calls it.
tests:
- a stub process run by `Command` -> its environment holds none of the `env_drop` variables (fixture `AWS_SECRET_ACCESS_KEY=x`); argv has no model unless the profile row has it (shipped rows: none).
- a profile with no cost field -> `unknown`; a line with cost 0.3 -> `0.3`.
- `resume` set and `resume_argv` empty -> error "no resume".
- an unlike fixture host (unknown status, empty argv) -> `Confirmed` false, `Status` still reports, nothing halts.
- profile file: launch a string (old form) -> refused naming the field; empty object -> refused; > 1 MiB -> refused.
- `Get`: unknown key -> error; set key -> value; unset -> default.
edges: a changed profile changes its sha256: receipts registered on the old bytes re-register (state that in the commit); `hook-points.yaml` unchanged; no harness or model in code.
project differs: S8P clause "A host -- its `launch` (axis 8)".
free agent: S8F; node: no host launches yet; the agent-led road stays the default.
estimate: 110
DoD: `cd factory && go test ./tools/host_adapter/ ./tools/knowledge/ ./cmd/factory/ && cd .. && WALK && RATCHETS`

## NJ -- journal event `stage_session` (E8)

goal: each stage session is a journal event; spend is read only from them.
owns: `factory/tools/journal/journal.go`, `journal/journal_test.go`.
depends on: none.
build: `journal.go::safeEvent` takes `stage_session` (request, stage, session, cost, duration_s); `StageSession(s, request, stage, session, cost string, durationS float64) error` (new): cost a decimal string or `unknown`; `Spend(s, request) (string, error)` (new): per session the largest cost, summed; any `unknown` session -> `unknown` with the count of known ones.
tests: three sessions 0.3, 0.6, 0.9 of one resumed session -> spend 0.9; two sessions 0.9 and 0.4 -> 1.3; one `unknown` -> `unknown (1 of 2 known)`; an event with a secret in `stage` -> refused; existing events (`free_start`, `free_refile`, `path_end`) unchanged.
edges: one writer of the journal (`appendEvent`); events of the old kinds read back byte-identical.
project differs: n/a -- package-internal.
free agent: S8F; node: spend per request the free agent cannot report.
estimate: 50
DoD: `cd factory && go test ./tools/journal/ && cd .. && RATCHETS`

## NC -- collect `doubt` (E9) and the one path writer

goal: route doubt as a collect entry; the path line written through one exported function.
owns: `factory/tools/collect/collect.go`, `collect/collect_test.go`.
depends on: none.
build: `Usage` = `collect path [--story <ticket>] | words | doubt`; `parseArgs` takes `doubt`; `doubt(s, in, out)`: JSON {between, why, request_masked}, refuses empty `request_masked`, masks e-mail addresses (Q5) and redacts through `s.Redact`, writes `collect/doubt/<stamp>-<n>.json`. `Path(s, story string, steps []Step) (string, error)` (new, exported; `Step` exported): `path` and the runner both call it. `main.go` unchanged (prints `collect.Usage`).
tests: request_masked "write to anna@acme.io" -> `[masked]`, no `anna`; a secret pattern -> redacted; empty `request_masked` -> refused; not JSON -> refused; > 1 MiB -> refused; `path` via stdin -> same bytes as before (existing tests green).
edges: `normalize` unchanged; one writer per collect file.
project differs: n/a -- package-internal.
free agent: S8F; node: unsure routes are kept for the builders, masked.
estimate: 70
DoD: `cd factory && go test ./tools/collect/ && cd .. && RATCHETS`

## NB -- record, index and slots

goal: the request folder, its index and every brief's slots.
owns: `factory/tools/free/record.go` (new), `free/brief.go` (new), `free/record_test.go` (new), `free/brief_test.go` (new), `factory/tools/pages_check/selfcheck.go`, `pages_check/selfcheck_test.go`.
depends on: R1, NL.
build:
- `record.go::Open(s, request)`: folder `free/<request id>/` under the store's work root (`.light-factory/`), only through `local.Store`; writes `request.md` (verbatim), `index.md` (the mock's two lists: per action its page ids; per page title and the first paragraph of `## Outcome`), `pages/<id>.md`, `checks/evidence/`. One writer per file (A 4).
- `pages_check/selfcheck.go::OutcomeParagraph(src) string` (new, exported, reuses `pageHeading`/`sectionEnd`).
- `brief.go::Slots(...)`: request, `task`, knowledge = the free row's `host_unproven` first while `hostadapter.Proven` is false, then the untrusted line (Q2), then `knowledge.Context` ("nothing yet" when empty); `results` = the mock's `results_of`; checkers 1..n-1's files; said blocks whole; `minutes` = `STAGE_MINUTES`; renders through `rows.RenderBrief`.
tests: index of the shipped craft pages -> each action lists its pages, each page its Outcome paragraph; a page with no `## Outcome` -> title only; request with a backtick fence and 10 KB -> written verbatim; knowledge empty -> "nothing yet"; unproven fixture host -> slot starts with `host_unproven` byte-identical, proven -> none; `results_of` with no evidence folders -> the mock's fallback words.
edges: record place only the person moves (W-570PGG); `.light-factory/free/` is never a project document place.
project differs: S8P clauses "record place" and "Knowledge -- every stage; none -> nothing yet".
free agent: S8F; node: the record and craft index handed by code.
estimate: 160
DoD: `cd factory && go test ./tools/free/ ./tools/pages_check/ && cd .. && WALK && RATCHETS`

## N4a -- launcher, feed, carry

goal: `factory free start` records the request and, where launch is confirmed, runs the stages in a background runner.
owns: `factory/tools/free/free.go` (new), `free/run.go` (new), `free/feed.go` (new), `free/run_test.go` (new), `free/testdata/stub/` (new), `factory/cmd/factory/main.go`, `factory/data/knowledge-keys.yaml`, `forge/mechanisms.json`.
depends on: NG, NB, NJ, NL.
build:
- `free.go`: `Usage`, `CheckArgs`, `Run`, a subcommand table; `start --request-file <f> [--ticket <n>]`: `journal.Start` (`free_start`), `record.Open`, prints the front line and kept prints (10a), then spawns `free run --task <id>` detached and returns at once (B(a)); with no confirmed launch prints the `next` door instead (C2).
- `main.go::commands`: row `free` (`project(free.Run, true)`).
- `run.go::Run(task)`: for each `free-stages/1` row whose `runs_on` holds the plan's route: launch through `hostadapter.Launch.Command`, per-call cap = the row's `launches.yaml` `wall_s` (a call outliving it is killed, counted dead); reply = the FIRST `result` line, durations of all `result` lines summed, session cost = largest (`Launch.Cost`); `journal.StageSession` per session; gate by the row's `exit` predicate (`Gates`); problems with a live session -> one resume with `gate_return` + list, gate again; leftovers: `plan_form` -> `dead_end`, others -> one debt row each in `stages.jsonl` and one line under the answer; gate rows in `stages.jsonl`.
- groups: group n+1 launched only after group n's gate row; its brief names checkers 1..n's files; no `parallel_max` read.
- `feed.go`: `feed_first`/`feed_next` page per turn by resume; without `resume_argv` each page a fresh launch with the first brief, earlier replies and the next page; `checks/<n>.said.md` ("### Checker n after page p", reply verbatim, "(no reply)"); all said blocks whole into FINAL.
- `knowledge-keys.yaml`: key `launch_tool_config` (path; absent none; `source_must_be: person`; readers [`free`]); its value read via `knowledge.Get`; a non-person row ignored and named.
- `mechanisms.json`: row for `factory/tools/free`.
tests:
- ruling 4: project key `parallel_max: 2`, plan with two groups -> checker 2 launched after checker 1's gate row, its brief names an existing `checks/1.md`; `Grep parallel_max` over `factory/tools/free` -> 0 (control `rows/rows.go` >= 1).
- stub outliving `wall_s` -> killed, counted dead; three groups -> T1 (11), one return, `dead_end`, no checker launched.
- resumed session costs 0.3, 0.6, 0.9 -> 0.9; two `result` lines -> reply is the first, durations summed.
- rows reordered and renamed in a fixture table -> same runs (no id literal); `plan_form` leftover -> `dead_end`; `work_form` leftover -> a debt row and a line under the answer.
- `minutes` slot -> 30; one-page group -> "page 1 of 1".
- ruling 6: a `found:` row of `launch_tool_config` -> refused at write (`permits`) and the launch has no tool-config argument, named in the run; a person's row -> its path passed.
- stub environment -> no `env_drop` variable; `start` with empty request file -> refused; > 1 MiB -> refused.
edges: one launcher (BOOT provision 9): the story's stage launches use it later; no second runner; no harness or model in code; questions never stop.
project differs: S8P clauses "A browser or other tool -- `launch_tool_config` ..." and "the key `parallel_max` does not reach them".
free agent: S8F; node: fresh agents per stage where launch is confirmed.
estimate: 300
DoD: `cd factory && go test ./tools/free/ ./cmd/factory/ && cd .. && WALK && RATCHETS`

## NS -- savers: knowledge, collect line, debts

goal: what outlives the request is written by code from the stages' files.
owns: `factory/tools/free/save.go` (new), `free/save_test.go` (new), `free/run.go`, `factory/tools/knowledge/knowledge.go`.
depends on: N4a, NC.
build:
- `knowledge.go::Add(s, Entry) (string, error)` (new, exported); `runAdd` calls it.
- `save.go::Knowledge`: after T4 on a route with a `save_form` row: `save.knowledge` rows, `by: session`, source `found:<row source>`; on a route that ran the `work_form` row and no `save_form` row: each `work.learned` line, source `found:executor report, task <id>`; `answer`: nothing. Not written, named in `stages.jsonl`: no source, a secret (`s.Check`), a live row's text, text over 2000 bytes (Q4).
- `save.go::PathLine`: one `collect.Path` call per request: action = plan action id when an index id, else `other: not in the index`; `read` = only pages code handed (group pages, `executor_pages`) on each action naming them, the rest on `other: across the request`; gap = `save.path` gap when one of collect's seven, `"none"` -> empty, unknown -> empty and named; `note` stays in `save.json`; `answer` route: no line.
- `save.go::Doubt`: after T1 with `route_doubt`: `collect` doubt entry, masked again by code.
- `run.go`: calls the three at their points.
tests:
- ruling 1: `what` "token sk-live-<40 hex>", `what` "log in as anna@acme.io on staging.acme.io", an id not in the index -> each `other: not in the index`; the line passes `collect.normalize`, holds no `sk-live`, `anna`, `acme`; T1 passes.
- `read` holds only handed pages whatever `save.json` claims; gap `"none"` with a note -> empty gap, no note; gap `weird` -> empty, named.
- adversarial rows: credential, 10 KB paste, no source, a live row's text -> not written, named; ticket decision, found defect, instruction -> written only with `found:` source and listed for the person (judgment of the last stage, Q4).
- route `work` -> `work.learned` saved, source `found:executor report, task <id>`; `answer` -> no knowledge, no path line.
edges: knowledge only through `factory/tools/knowledge`; no task word leaves in collect (W-593LOQ).
project differs: S8P clause "Knowledge -- every stage".
free agent: S8F; node: lasting knowledge and the path line written by code, not left to the agent.
estimate: 120
DoD: `cd factory && go test ./tools/free/ ./tools/knowledge/ ./tools/collect/ && cd .. && RATCHETS`

## N4b -- states, wait, relaunch

goal: the request's states and their ways out; a dead stage's one relaunch.
owns: `factory/tools/free/state.go` (new), `free/state_test.go` (new), `free/free.go`, `free/run.go`.
depends on: NS.
build: `stages.jsonl` state rows `running` (runner pid, start), `done`, `dead_end`, one writer `state.go::appendState`; `wait --task <id> --cap <s>` (cap 1..3600, else refused) polls until `done`/`dead_end` or the cap -> prints `running`; at the end prints the answer place, `questions_open`, debts, spend (`journal.Spend`); a dead runner pid with no terminal state -> `dead_end` "runner gone". `status --task`. A stage that dies or returns nothing: one fresh relaunch; a second -> dead end with one question (retry / go on without / stop; Q10), "go on without" by predicate: `plan_form`, `work_form` -> stop only; `check_form` -> its pages named unchecked in the last brief; `save_form` -> record paths and debts printed. A checker dying mid-feed restarts fresh from page 1; dead replies to `checks/<n>.dead.said.md`, not carried.
tests: a question in `plan.json` -> run reaches `free_final`, state never `waiting`, the question in `questions_open` printed by `wait`; `wait --cap 5` on a running stub -> `running`; `--cap 3601` -> refused; a stage stub dying twice -> `dead_end` via `wait`; dying once -> relaunched, `done`; checker dying after page 2 of 3 -> fresh from page 1, the two dead replies in `.dead.said.md`, FINAL carries the live attempt's only; killed runner -> `dead_end` "runner gone".
edges: every state has a way out; a question never stops (NQ later).
project differs: n/a -- package-internal (states).
free agent: S8F; node: a request never hangs silently.
estimate: 130
DoD: `cd factory && go test ./tools/free/ && cd .. && RATCHETS`

## N4c -- `next` and `said` (the agent-led road)

goal: with no confirmed launch, the agent runs the same rows, briefs and gates.
owns: `factory/tools/free/next.go` (new), `free/next_test.go` (new), `free/free.go`.
depends on: N4b.
build: `next --task <id>` gates the stage just run (the same `Gates`, the same one return: problems printed once, a second failure by predicate as in N4a), runs the savers at their points and prints the next brief through the same slot code; a checker's pages one per `next`; `said --task <id> --checker n --page p` (stdin, 1 MiB cap) records each reply into `checks/<n>.said.md`; `next` refuses the last stage until every checker page has a `said` reply (C(a)); at `done` adds the line "the stages were run by one agent, not independent". Shares `run.go`'s step functions; no second driver.
tests: unproven fixture host -> each `next` prints the brief of the next row on the route; `answer` route -> done after T1; missing `said` for page 2 -> last stage refused naming it; `said` empty -> refused; > 1 MiB -> refused; a T2 failure twice -> debt line; `done` -> the not-independent line present.
edges: the story's `agent_led` will use this `next` (its own plan; dependency).
project differs: S8P clause "A host -- its `launch` (axis 8)".
free agent: S8F; node: the agent-led road every host takes today.
estimate: 120
DoD: `cd factory && go test ./tools/free/ && cd .. && RATCHETS`

## NE -- entry: `context --free` replaced

goal: one free road: `free start`; the old context road and its prints go.
owns: `factory/tools/context/` (removed whole), `factory/tools/record/details.go` (new), `record/details_test.go` (new), `factory/cmd/factory/project.go`, `factory/cmd/factory/main.go`, `factory/data/assignments.yaml` (`free` row), `factory/data/craft-pages.yaml` (`common.entry_line`), `factory/START.md`, `factory/tools/journal/journal.go` (door), `journal/journal_test.go`, `cmd/factory/version_test.go`, `project_test.go`, `tickets_test.go`, `factory/tools/host_adapter/adapter_test.go`, `factory/data/knowledge-keys.yaml` (12 readers), `measure/tools/arm.py`, `factory/tools/free/prints_test.go` (new).
depends on: N4c.
build: `TicketDetails`, `liveGoal`, `briefText` move to `record/details.go`; `project.go` sets `s.TicketDetails = record.TicketDetails`; `main.go` drops the `context` row; the `free` row trimmed by A 10a (host_unproven byte-identical; lines kept: runs no flow, journal refile, untrusted; dropped: knowledge add, record start, collect path, craft page paths; `text` = the front line `free start`, then `wait`/`next`); `journal.go` door names `factory free start`; `entry_line` and START.md "Work on one request" rewritten to the front line; 12 `knowledge-keys.yaml` readers `context` -> `free`; `arm.py::install_factory`/`cut_block` cut the knowledge reader's print instead of `context --free`.
tests: walk green, no "unknown reader"; journal ticket details unchanged (`TestTicketDetailsFallback`); `arm.py` -> same `knowledge.md` bytes (sha256) on a fixture; `Grep 'context --free'` over READER_ROOTS less RECORDS -> 0 (control `free start` >= 1); 10a: unproven fixture host -> `free start`, each `next`, each slot hold `host_unproven` byte-identical (proven: none); each slot holds the untrusted line; first `next` holds "runs no flow".
edges: producer and readers of `context` in this node; a stale `context` call gets the usage table.
project differs: n/a -- package-internal (entry text).
free agent: S8F; node: the free agent's entry gets stages instead of a pointer list.
estimate: 45
DoD: `cd factory && go test ./tools/record/ ./tools/journal/ ./tools/free/ ./tools/host_adapter/ ./cmd/factory/ && cd .. && WALK && RATCHETS`

## NA -- the record's free route goes (Fork A(a))

goal: `record` keeps routed stories only.
owns: `factory/tools/record/story.go`, `record/edit.go`, `record/fields.go`, `record/pause.go`, `record/storage.go`, `record/record_test.go`, `factory/cmd/factory/record_cli.go`, `record_cli_test.go`, `factory/data/record-schema.yaml` (`free_route`), `factory/tools/rows/schema.go`, `rows/schema_test.go`, `rows/rows_test.go`, `factory/tools/exit_check/check.go`, `exit_check/check_test.go`.
depends on: NE.
build: remove `record/story.go::Free`, every `Free()` branch, `free_route` from the schema and `schema.go::FreeRoute`, `record_cli.go::startRecord`'s free form; a record on disk with route `none` -> refused with a door (Q7).
tests: rows `free route is a route`/`no free route` removed; a route-`none` record -> refused naming its folder; story records load unchanged; `Grep 'Free\(\)|free_route'` over `factory` -> 0 (control `Routed\(` >= 1).
edges: readers of `free_route` change in this node; exit_check's "free record has no stage exit" goes.
project differs: n/a -- package-internal.
free agent: S8F; node: one record per free request (the folder), not two.
estimate: 30 (removal about 90)
DoD: `cd factory && go test ./tools/record/ ./tools/rows/ ./tools/exit_check/ ./cmd/factory/ && cd .. && WALK && RATCHETS`

## NX -- series merge (coordinator)

goal: one squashed commit on `main`. owns: the merge commit message. depends on: NA.
build: CI green on `w/free-stages-int` head (go-dead, full set); the message carries every node's `project differs:`/`free agent:` lines and the `ratchet-raise:` lines of the node commits; E6-E10 with readers present (A 3 table check by Grep).
DoD: `gh run view <id> --log-failed | python -B forge/tools/trim.py` empty on the head run.

## Document nodes (coordinator)

N0 -- `forge/FACTORY.md` sections 1, 2 (one launcher, its own table, the PDCA paragraph), 5 (one return per gate, one relaunch; relaunch and debt lines `new, unmeasured`), 6 (code owns the layout, A(a) paragraph), 11 (`groups_max`); brief bytes per stage (C6) measured by `wc -c` of each rendered brief. DoD: `python -B forge/tools/ci.py --base origin/main --only refs`.
NR -- a proposal to the owner via the Lead (no edit): Universality "(a free request, no stages)" -> "(a free request: its own stages where code starts them, the same stages agent-led elsewhere)"; "shown working on a path with no stages" -> "shown working on the free request's agent-led road". DoD: her answer is a W- row; `Grep` shows no node owns `factory/RULES.md`.

## Measuring nodes (coordinator runs; acceptance numbers)

All on the NX head; the run names the harness model and compares with the free agent on that model (RULES); spend from `stage_session` events, one per session; blind (D(a)); a comparison run leaves no trace.
- N7 -- U3, series of three where code starts the stages (Q6). Accept: all three defects in at least 2 of 3 runs; cost at most 5x the free agent on U3 (baseline 0.49 USD, 152 s on the baseline model; another model takes its own baseline). Cites r38-r47 (2 of 3 per series r38-r43; 3 of 3 r44, r46, r47; 1.73-2.21 USD). Also read: no knowledge row of the three judged kinds (Q4).
- N7b -- live pair (W-601LOQ): U3 with and without the hanging-report knowledge row. Accept: with the row no stage loses time to the hang (r31-r36: 390-719 s in four of six); a saving claimed only by a series of three keeping all three in 2 of 3 at lower cost.
- N7c -- hand pass of the agent-led road on an unproven host: `free start`, `next` x stages, `said` per page. Accept: 4 of 4 stages gated, the last stage refused until every `said`, 0 hand edits of the record, the not-independent line present, W-586LOQ not claimed.
- N7d -- U3 series of three without `resume_argv` (feed by relaunch). Accept: not worse than 2 of 3.
- N8 -- route set (Q9). Accept: at least 16 of 18 on `route-set-2` and 7 of 8 on the held-out set (notes, route-set-2); every miss to the heavier route.
Dependencies only, not built here: N9 (second task, W-604LOQ); the story flow's move of `agent_led` onto `next` (its plan); NQ (stop on a question, `waiting`), later, after its own measured task.

## `nodes owe:` of part A -> node

| A item | node |
|---|---|
| R1 data node (owns, refusals, ruling 3(d), ruling 7) | R1 |
| Ruling 4 | N4a |
| Ruling 1 | NS |
| Ruling 6 | N4a (getter and argv from NL) |
| Runner (wall_s, three groups, cost, reply, durations, rows reordered, predicates, `minutes`) | N4a; "no save_form row -> code save" in NS |
| E6-E10 with readers in one commit | NX |
| Savers | NS |
| Collect node | NC |
| Launch node | NL |
| N7 names the model, spend from events | N7 |
| Entry node | NE |
| Each node's `free agent:`; N7d | every card (S8F); N7d |
| N4a; N4b; N4c; NQ later | N4a; N4b; N4c; NQ named, not built |
| One T1 test per check | NG |
| Golden test | R1 |
| N0 | N0 |
| N7 cites r38-r47; N8 thresholds | N7; N8 |
| Checker dying after page 2 of 3 | N4b |
| Fork A(a) | NA |
| NR | NR |
| N7b; N7c; N8; N9; story `agent_led` | N7b; N7c; N8; dependencies |

## Questions (each card runs on the recommendation)

- Q1. The mock's code-built brief fragments (executor page lines, results fallback, "findings of the second tester before you", unmade line, said header, "(no reply)") have no home in A 3. Rec: rows of `assignments.yaml`, kind `part_<name>` on their stage (RULES Closed variety: phrasings live in data); alternative: named Go constants beside `MAX_PAGES`.
- Q2. 10a sends different kept lines to start, next and the slot, but the row is one `lines` list and A closes "not a new kind". Rec: `lines` order is a contract [runs no flow, refile, untrusted], each print site takes its line by one named index, NE's test pins it.
- Q3. A says E6-E10 land with readers "in one commit" while nodes are separate. Rec: series squash (NX), as pieces 2-4.
- Q4. Code cannot tell a ticket decision, a defect or an instruction from knowledge. Rec: code refuses what it can (no source, secret, live text, over 2000 bytes, the limit `n/a -- package-internal`); the rest is the last stage's judgment, read in N7.
- Q5. E-mail masking site: no e-mail row in `secret-patterns.yaml` (16 rows). Rec: one named regexp in `collect.go`, doubt text only; a pattern row would redact e-mails in every store.
- Q6. No host has a confirmed launch (C2). Rec: measuring arms build from the NX head plus one unmerged commit setting the profile's `launch` confirmed with the harness argv, named in the run notes.
- Q7. Free records already on disk after NA. Rec: refused with a door, no migration.
- Q8. TESTING.md rule 2 refuses a row per check unless the function is listed. Rec: the Lead lists `free.checkPlan` (route words x groups x index ids).
- Q9. N8 has no plan-only mode. Rec: agent-led road to the first `next`, then read `plan.json`'s route.
- Q10. The live dead-end question and run modes have no command. Rec: `free resume --task <id> --choice retry|without|stop` in N4b; `start` runs live only in this build.

## Small choices closed by the designer

`free` package `factory/tools/free`; record root `free/<request id>/` under the store's work root; cost stored as a decimal string or `unknown`; `RenderBrief` in `rows` beside the briefs' reader; `Launchable`'s `*` expanded at read; `free run` the background runner's subcommand; `OutcomeParagraph` exported from `selfcheck.go`; NC's `Path` exported for the savers.

## Readers

As A section 10, answered there line by line; changes per node: `free-stages.yaml`, `launches.yaml`, `gate-rules.yaml`, `assignments.yaml` (briefs) -- R1; `assignments.yaml` (`free` row), `context`, `knowledge-keys.yaml` readers, `craft-pages.yaml`, `START.md`, `arm.py` -- NE; hosts -- NL; `knowledge-keys.yaml` (E7) -- N4a; journal -- NJ, NE; collect -- NC; `record-schema.yaml` `free_route` and its readers (`schema.go`, `story.go`, `edit.go`, `fields.go`, `pause.go`, `storage.go`, `record_cli.go`, `exit_check/check.go`, tests; Grep `free_route|\bFree\(` over `factory`: 18 lines in 11 files, plus `record_cli.go`, `exit_check/check.go` by `FreeRoute`/"free record") -- NA; `selfcheck.go` -- NB; `knowledge.go` (`Add`) -- NS; `cli.go` (`Get`) -- NL.

## Reading trail

Read: A rev. 7 whole; review t-10367LOQ findings; `stages.py` lines of the briefs, gates, `Runner`, `main`; `rows/{package,walk,walk_data,assignments,rows}.go`; `pages_check/due.go`, `pages_check.go` types, `selfcheck.go`; `context/{context,local_stage}.go`; `collect.go`; `knowledge/{keys,cli,knowledge}.go` parts; `host_adapter/adapter.go` profile; `journal` function list; `main.go`, `project.go`, `cmd/factory/rows.go`; data `gate-rules`, `launches`, `assignments`, `hosts/claude-code`, `knowledge-keys` guidance; `local/store.go`; TESTING.md; `ci-jobs.json`; split plan lessons; notes route-set-2 line. Searches with controls: `factory/tools/free` absent (Glob of `factory/**/*.go`, control `context/*.go` listed); `mail|@` in `secret-patterns.yaml` 0 (control `"id"` 16); `context --free` in START.md 3, craft-pages 1, arm.py 5; `Launchable(` callers: `walk_data.go` only.

similar: `Launchable`'s `*` was the wildcard reaching free ids (fixed in R1); NC's `Path` and NL's `Get` are the same move as NS's `Add`: an unexported writer exported once so code and CLI share one road; the story's `agent_led` joins `next`.

friction: rev. 4's node list needs `git show` (no shell here); A's per-item "one commit" against separate nodes (Q3); TESTING rule 2 against A's one test per T1 check (Q8).

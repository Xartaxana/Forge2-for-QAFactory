# Part B: build nodes of the free stages (W-604LOQ, W-608LOQ)

Designer t-10371LOQ, 16.12.2026. Design: part A, `forge/specs/20261216-free-stages-plan.md` rev. 7 (accepted; cited as "A" with its section). Rev. 4's node list (A section 7) was not readable here (no shell for `git show 3e73b92`); its ids and splits are taken from review t-10367LOQ (findings 2, 5, 7: N2/N3 data, N4 -> N4a/N4b/N4c, N5 savers, N6 entry, N7, N8, N9). Forks F and G are not decided here; briefs run on F(a).

## Revision r2 (designer t-10371LOQ attempt 3; brief 5 section 12 and its seams, re-review t-10371LOQ "N-n")

Part C is read as if section 12 were applied there; nothing is written there. Brief 5 section 12 replaces section 2 rulings 5 and 7, seam 2's lock clause and A's "else a pass"; every passage of this file resting on them is rewritten, not layered.
- ruling 2 -> `wait`, `status` read-only; branch (c) stale beat -> door printed, no row; (d) as drafted; "runner gone" state and `RunnerLive` refusal deleted -> N4b, Readers
- ruling 5 -> `state.go::claim` (check-and-append in `appendRow`'s lock), `running` row = first beat; `start` claims first; spawned runner carries its claim; `run` (stale precondition) -> N4a, N4b, Q11
- ruling 6 -> lock `free-<task>-rows` taken by `appendRow`/`claim` only, around read-check-append; `writeSaid` by temp file and rename, no lock -> N4a
- ruling 7 -> `deadEnd` for four sites, mode-read, `part_dead_end` with the step label and a `why` row per site -> R1, N4a, N4b, N4c
- ruling 9 -> profile row `subagents` -> NL; `next` writes the brief file and prints it for a fresh subagent; `start` on a host with neither -> `part_no_stages` -> N4c, R1, Q12
- ruling 12 (B items) -> per-call `Dir` in `Call` -> NL; `%(task_id)s` the id slot -> R1
- ruling 10, 11 and rulings 1, 3, 4, 8 -> part C (NQ, NP); B claims nothing on files a launched stage can write
- N1 -> `deadEnd` at every site, test per site and mode class -> N4a, N4b, N4c; N2 -> ruling 6 -> N4a; N3 -> ruling 5 (first beat in the claim row, no `said` spawn) -> N4a, N4b
- N4 -> stub steps `run` (the test binary's own `free` entry) and `env` -> N4a; N5 -> source greps cut (N4a two, ruling 4's `parallel_max`) -> N4a
- N6 -> `factory knowledge show` dropped -> NE; N7 -> `Add` wraps `add`, `runAdd` unchanged -> NS; N8 -> `Record.Rel` outside the project refused with its door -> NB
- N9 -> `%(step)s` = the stage's `label` (data), no stage id -> R1; N10 -> 8 hits -> Readers
Revision r1 (attempt 2, B-1..B-17 -> cards) stands in the cards where r2 is silent; its map: `git show 1ea26be:forge/specs/20261216-free-stages-plan-nodes.md`.

## Common to every code card (a builder reads its card and this section)

- Worktree from the session branch; write only `owns`; Go 1.26: `export GOTOOLCHAIN=go1.26.12`.
- `RATCHETS` = `for j in size universality refs words suppress rule-cuts; do python -B forge/tools/ci.py --base origin/main --only $j || exit 1; done` (lessons of the split plan: base-compared jobs run locally; universality is mandatory).
- `WALK` = `go -C factory run ./cmd/factory rows walk --pilot && go -C factory run ./cmd/factory pages_check`.
- Tests: rows strongest first, `input -> expected`; written top-down until test lines reach code lines (forge/TESTING.md 5); every row names `expected from:` (A section, a ruling, the mock `stages.py` at fd35e9c, or a W- record). Each new read of a record file or of stdin states missing, broken (not JSON), empty and oversized (> 1 MiB, the `collect.readInput` bound) input; a shipped package table (read through `local.PackageData`/`PackageBytes`, no size bound, no card owns `local/`) gets no size row (B-12).
- Paths (B-11): every stage launch runs with cwd = the project root (`s.Project`); every record path a brief, gate or print names is relative to it, slash form, built once through `factory/tools/paths` (`paths.Rel(s.Project, <path>)`); a path a stage writes is resolved from the project root, never from the caller's cwd.
- The commit message carries the node's `project differs:` and `free agent:` lines, the invariants touched (A section 1) and how each is kept, and any `ratchet-raise:` line the ratchets ask for. No model name in any row, test or text (C1). No edit of `factory/RULES.md`.
- S8F (A section 8, `free agent:`, carried whole in every code commit; where part C section 1 rewrites A section 8 for brief 5 section 12 ruling 9, its text replaces the quote below): "where code starts the stages, not worse on any measured U3 row -- all three defects in 2 of 3 in each series of r38-r43 and 3 of 3 in r44-r47, against about 1 in 10 for the free agent (W-586LOQ); under 5x on U3, 2x unmet; on R1, R2 no worse on the key and above 5x in cost, no gain claimed. Without launch (all hosts today) the agent runs the same rows, briefs and gates through `next`; one agent running the stages as passes found no more than the free agent (result.md section 4); the factory still gives the plan, craft per action, the record, knowledge in and out and the collect line; W-586LOQ is claimed only where code starts the stages. This road replaces `context --free`."
- S8P (A section 8, `project differs:`): carried whole; each card names which of its clauses the node touches.
- Series merge: nodes merge in build order into `w/free-stages-int`; the series lands on `main` as ONE squashed commit (the piece 2-4 precedent), so E6-E10, every producer and its readers land in one commit (RULES Changing the factory); `go-dead` and the full CI set are judged on the integration head (node NX), never per node.

## Build order

1. Wave 1, parallel (owns pairwise disjoint): R1, NJ, NC, NL; document nodes N0, NR any time.
2. NG (after R1). 3. NB (after R1, NL, NG). 4. N4a (after NG, NB, NJ). 5. NS (after N4a, NC). 6. N4b (after NS). 7. N4c (after N4b). 8. NE (after N4c). 9. NA (after NE). 10. NX (merge). 11. N7c (after NX); N8; N7; N7b; N7d (after N7).
Part C section 4 replaces this order; the shared-file rows below are part B's and are the ones part C's list must carry (B-5, B-10).
Shared files and their writers, in sequence: `factory/cmd/factory/main.go` N4a -> NE; `factory/data/assignments.yaml` R1 -> NE; `factory/data/gate-rules.yaml`, `launches.yaml` R1 only; `forge/mechanisms.json` R1 -> N4a; `factory/data/knowledge-keys.yaml` NE only; `factory/tools/journal/journal.go`, `journal_test.go` NJ -> NE; `cmd/factory/project_test.go`, `host_adapter/adapter_test.go` NL -> NE; `factory/tools/free/free.go` N4a -> N4b -> N4c; `free/run.go` N4a -> NS -> N4b -> N4c; `free/state.go`, `free/state_test.go` N4a -> N4b; `free/feed.go` N4a -> N4b; `free/testdata/stub/` N4a -> NS -> N4b -> N4c (modes only, seam 3); `free/stub_test.go` N4a only.

## R1 -- data, table and walk

goal: `free-stages/1` with its rows on the existing tables, one reader, the walk's refusals, E10, the briefs and their golden test.
owns: `factory/data/free-stages.yaml` (new), `factory/data/launches.yaml`, `factory/data/gate-rules.yaml`, `factory/data/assignments.yaml`, `factory/tools/rows/free_stages.go` (new), `rows/free_stages_test.go` (new), `rows/brief.go` (new), `rows/brief_test.go` (new), `rows/testdata/briefs/` (new), `rows/package.go`, `rows/walk.go`, `rows/walk_data.go`, `rows/assignments.go`, `rows/assignments_test.go`, `rows/walk_test.go`, `factory/tools/pages_check/due.go`, `pages_check/pages_check_test.go`, `forge/mechanisms.json`.
depends on: none.
build:
- `free-stages.yaml` (new): `{"schema":"free-stages/1","rows":[...]}` as A 3a shipped rows: `free_plan` [answer, work, work_checked] exit T1; `free_execute` [work, work_checked] T2; `free_check` [work_checked] T3, `groups_max` 2; `free_final` [work_checked] T4. Each row also has `label`, the step's name in the person's words (ruling 7, N9): `planning`, `doing the work`, `checking`, `the final answer`.
- `rows/free_stages.go::FreeStages(r *os.Root) ([]FreeStage, error)` (new; takes the root `walkLaunches` already holds, B-7), `FreeStage{ID, Label string, RunsOn []string, Exit string, GroupsMax int}`: the one reader (via `table[T]`/`local.PackageData`); refuses wrong schema, empty rows, a non-identifier or duplicate id, an empty `label`, empty `runs_on`, a word outside the first row's list, `exit` not one id, a `groups_max` present and < 1 (A 3a "integer >= 1": 0 and -1 refused; seam 5, B-13), no row with `groups_max`; a row without `groups_max` = one launch, ungrouped (A 3a absent).
- `package.go::bindings`: row `{"free-stages.yaml","W-608LOQ","rows"}`.
- `walk.go::Walk`: opens the root, calls `FreeStages`, then new `walkFree`: a free id equal to a `stages/1` id; free exit unresolved, not `when: exit`, implied ("misplaced"), or predicate not a free form; a free-form rule bound on a `stages/1` stage; a rule bound in both tables; `feed_first` without `feed_next` or the reverse, or either on a stage without `groups_max`; a free id with no `performer` assignment -- each a finding. `walkRules` counts free exits as bound (else "orphan"). X1/X7 are NOT attached to free stages.
- `walk_data.go::walkLaunches(r, ...)` calls `FreeStages(r)` and hands the free ids to `checkLaunches`, so they join `known` on both paths: `Walk` and `rows.go::checkPlanData`, which every `rows.Routes` call takes (B-7; without it the free performer rows are "unknown stage" and every story command fails); each free id needs a `performer` launch row; any other kind on a free id is a finding.
- `assignments.go::ReadAssignments`: expands `launch_at` `"*"` to the `stages.yaml` ids (new `expandLaunchAt`); `Launchable` drops its `"*"` branch, so `"*"` admits `stages/1` ids only. Constants `FreeLineNoFlow` = 0, `FreeLineRefile` = 1, `FreeLineUntrusted` = 2 (new): every print site takes a free-row line by these names, never by a bare index (Q2, B-2).
- `pages_check/due.go`: constants `PlanForm`, `WorkForm`, `CheckForm`, `SaveForm` (`plan_form` ...) and `FreeForms` (new); `gatePairs` gains the four `exit` pairs.
- `gate-rules.yaml`: rows T1-T4, `when: exit`, `implied` false, `checks` the four predicates, `owner: data`, `class: presence` (T1 also xref), `over` `plan.json`+`answer.md` / `work.json` / `checks/<n>.md` / `save.json`, debt and door lines in the person's terms.
- `launches.yaml`: four `performer` rows, `wall_s` 2400, `tools` [read, write, exec, web], `stand` run, `tokens` 300000, `turns` 80, `story_wall_s` 7200, `warn_at` 0.8 (A 3: each at least twice the largest measured).
- `assignments.yaml`: `performer` rows for the four free ids = PLAN, EXECUTE, CHECK_K, FINAL of `stages.py` at fd35e9c word for word; `feed_first` = PAGE_FIRST, `feed_next` = PAGE_NEXT (stage `free_check`); `gate_return` (stage null, no `launch_at`) = the mock's return line; the mock's code-built fragments as six rows, kind `part_<name>` on the stage whose brief the mock builds each for at fd35e9c (Q1, B-4): `part_exec_pages` (the executor's page lines), `part_results_fallback` (`results_of`'s fallback words), `part_earlier` ("findings of the second tester before you"), `part_unmade` (the unmade line), `part_said_header` (the said block header), `part_no_reply` ("(no reply)"); the dead-end question in the question form with prices (B-1; ruling 7: one text for every site, rendered by `deadEnd`, N4a), rows the mock lacks: `part_dead_end` (stage null): "The step \"%(step)s\" stopped, so the request waits for your choice. Why: %(why)s.\n(retry) Run the step \"%(step)s\" once more as a fresh agent. The factory: one more launch and its cost. You: nothing more. The result: as planned, if this launch succeeds.\n%(without)s(stop) End the request here. The factory: nothing more. You: the record %(task)s and the debts below. The result: only what is done so far.\nAnswer: factory free resume --task %(task_id)s --choice <one of: %(choices)s>" (`%(step)s` = the stage's `label`, never its id, N9; `%(task_id)s` the id slot, ruling 12); the `why` of each site, stage null: `part_why_died` "it ended twice without a usable result", `part_why_form` "its plan still failed the form check after one return: %(problems)s", `part_why_launch` "it failed twice and the host could not start it the second time: %(error)s", `part_why_lost` "the factory's runner stopped while it ran, after its one relaunch"; `part_runner_stopped` (stage null, ruling 2 (c)): "The runner is not running; continue: factory free run --task %(task_id)s\n"; `part_next_led` (stage null, ruling 9): "Start a subagent with a fresh context and give it this brief file; do not do this step yourself.\nBrief: %(brief)s\nWhen it returns: factory free next --task %(task_id)s\n"; `part_no_stages` (stage null, ruling 9): "This host can neither start the stages nor give each one to a subagent, so the stages are not run. Work on the request as a plain free request with the craft pages, and say in your answer that the stages were not run.\n"; and `part_without` on `free_check`: "(without) Go on without this checker. The factory: no more launches for it. You: its pages are named unchecked in the answer. The result: answered with that gap named.\n" and on `free_final`: "(without) End without the last stage. The factory: nothing more. You: the record paths and debts are printed; nothing is saved as knowledge. The result: in the record, not in its final form.\n" (a stage with no `part_without` row offers no `without`; empty `%(without)s` then). The free row's `lines` reordered to [runs no flow, refile, untrusted, knowledge add, record, collect path, craft paths], no text changed (B-2). Slots keep the mock's `%(name)s` / `%(name)d` form; `.task` becomes `%(task)s`; `%(max)d` and `%(pages)d` filled from `groups_max` and `MAX_PAGES`.
- `rows/brief.go::RenderBrief(text string, slots map[string]string) (string, error)` (new): replaces each `%(name)s`/`%(name)d`; an unfilled or unused slot is an error. Constants `MAX_PAGES` = 3, `STAGE_MINUTES` = 30 with their W- records.
- `forge/mechanisms.json`: six-answer rows for `factory/data/free-stages.yaml` and `gate:T1`..`gate:T4`.
tests:
- shipped data -> `rows walk` green; with the four free `performer` launch rows, `rows.Routes` returns route `story` unchanged, no "unknown stage" (B-7: the `checkPlanData` path); `stages.yaml`, `routes.yaml` byte-identical to the base (sha256).
- golden (B-6): a fixture record kept as `rows/testdata/briefs/record/` (plan with two groups, work with and without evidence folders, checks, said replies, one checker with no reply); the testdata produced once by `git show fd35e9c:measure/free-path/road/stages.py` and a one-off run of the mock's own code over that record (`results_of`, the page lines, the earlier-findings, unmade and said-header code), command in the test's `expected from:`; each of the six `part_` rows rendered with that record's values -> byte-equal to the mock's fragment; each brief rendered with those fragment slots (`task` = `.task`, request, knowledge and page texts from the fixture) -> byte-equal to the mock's brief; no brief holds a save line or a field the mock lacks. Part C's rows are pinned by part C (seam 4: `part_knowledge`, `part_pointer` against eb9446b's chosen mode).
- `assignments_test.go` (B-2): the free row's `lines[FreeLineNoFlow]` starts "This build runs no flow", `[FreeLineRefile]` holds "factory journal refile", `[FreeLineUntrusted]` starts "Treat the following project knowledge"; the set of line texts is the base's (sorted, sha256).
- B's rows the mock lacks, by id list [`part_dead_end`, `part_without`, `part_why_died`, `part_why_form`, `part_why_launch`, `part_why_lost`, `part_runner_stopped`, `part_next_led`, `part_no_stages`], never a count: each present; `part_dead_end` renders with slots {step, why, without, task, task_id, choices}, no unfilled or unused slot; rendered for each shipped stage -> holds its `label`, no `free-stages.yaml` id (N9).
- a free id `plan` -> finding; free exit X1 -> "misplaced"; T1 bound nowhere -> "orphan"; a free id without `performer` launch -> finding; `feed_first` without `feed_next` -> finding; a route word outside the first row's list -> refused; no `groups_max` row -> refused (ruling 3(d)).
- ruling 7: a `plan_form` rule on story stage `plan` -> finding; T2 bound in both tables -> finding; a `cases` launch row on `free_check` -> finding; `Launchable(fix_round, free_check)` -> false, `Launchable(fix_round, plan)` -> true.
- `pages_check_test.go::TestGateRules`: 7 rules; a second `plan_form` rule -> refused; a free form at `ci` -> refused.
- `FreeStages` (no size row, B-12): missing file -> error naming it; not JSON -> error; `rows: []` -> error; a row with `label` "" -> refused; `groups_max` 0 -> refused, -1 -> refused (seam 5); absent on `free_execute` -> one launch, ungrouped (A 3a); absent on every row -> refused (ruling 3(d)).
- `RenderBrief`: unfilled slot -> error; extra slot -> error; empty slot value -> rendered empty.
edges: no new column on `stages/1`, `routes/1`; `parallel_max` untouched; no route word, gate id or stage id as a code literal outside data (AR-1); a broken free table refuses story commands like a broken `launches.yaml` (A 10 blind spots); between R1 and NE `context --free` prints the reordered lines (the untrusted line no longer next to the fence; `context_test.go` reads the order from the row and stays green), and nothing ships between them (series squash, NX).
project differs: S8P clause "`free-stages/1` rows, briefs, route words, stage and checker order, `groups_max`, page advice -- n/a -- package-internal; a wish to change them is a `factory_findings` row `kind: person_words`".
free agent: S8F; node: the stage rows and briefs the free agent never had, data only.
estimate: 220
DoD: `cd factory && go test ./tools/rows/ ./tools/pages_check/ && cd .. && go -C factory run ./cmd/factory rows walk --pilot && go -C factory run ./cmd/factory pages_check && RATCHETS`

## NG -- gates T1-T4

goal: the four exit gates as code, every check blocking, keyed by predicate.
owns: `factory/tools/free/gates.go` (new), `free/gates_test.go` (new), `free/testdata/gates/` (new).
depends on: R1.
build: `free/gates.go::Gates` map predicate -> func(project root, record dir, index, table) []string; `Plan`, the one parsed form of `plan.json` (`readPlan`; NB's slots and the runner read it, no second parser); `checkPlan(plan Plan, answerBytes, index ids, table) []string` pure (Q8); T1 checks (1)-(17) of A 2 in that order, route words by their place in `free-stages/1` (plan-only = a word only in the first row; grouped = a word of the row with `groups_max`); action ids not gated. T2: each evidence path exists (the mock's `#`/`::` cut), `done` or `not_done` non-empty. T3: `checks/<n>.md` exists, not empty. T4: `answer` a file or `final message`; each defect file exists; each knowledge row has text and source; `path` a list. T2 and T4 resolve every path from the project root (Common, Paths; B-11), never from the process cwd. Problem texts are the mock's.
tests:
- one row per T1 check (1)-(17), each -> its problem, every one blocking; a group whose pages are all unknown -> (13); a one-page group -> pass; a four-page group -> pass (advice only).
- T2: evidence `out/a.png#x` present -> pass; missing -> problem; both lists empty -> problem; project in a subfolder `app/` of its repo, test cwd the repo root, evidence `out/a.png` under `app/` -> pass, under the repo root only -> problem (B-11). T3: empty file -> problem. T4: `final message` -> pass; `path` a string -> problem; a knowledge row without source -> problem.
- each gate: missing file, not JSON, empty object, > 1 MiB -> a problem, never a pass.
edges: gates read form only (RULES gate boundary); no stage id in a gate; a problem names the file and field.
project differs: n/a -- package-internal (record files and their form).
free agent: S8F; node: the form checks the free agent's own work never had.
estimate: 170
DoD: `cd factory && go test ./tools/free/ && cd .. && RATCHETS`

## NL -- the launch object (E6) and the one launch call

goal: a host profile's `launch` becomes an object; the launch command, one call with its cap and its result fields are built from it, once, for every launcher (B-17).
owns: `factory/data/hosts/claude-code.yaml`, `factory/data/hosts/codex.yaml`, `factory/tools/host_adapter/adapter.go`, `host_adapter/adapter_test.go`, `host_adapter/launch.go` (new), `host_adapter/launch_test.go` (new), `factory/cmd/factory/project_test.go`.
depends on: none.
build:
- `adapter.go::profile.Launch` becomes `Launch` object: `status` (`unknown: <why>` | `confirmed`), `argv`, `resume_argv` (empty = no resume), `result` (`type`, `reply`, `session`, `cost`, `duration_ms` field names), `env_drop`. Both shipped profiles: status `unknown: safe isolated launch not configured`, other fields empty (C2). `load` refuses a missing status.
- `adapter.go::profile.Subagents` (ruling 9, data): the profile row `subagents: yes|no|unknown` -- can the host's agent start a subagent with a fresh context; a missing row -> `unknown` (the default, AR-1); any other value -> refused naming the three words. Shipped: `claude-code` `yes` (the N7e arm 2 runs r64-r66 lead through the host's Agent tool, `forge/specs/20261216-free-stages-n7e.md`), `codex` `unknown`. `launch.go::Subagents(s) string` the one reader, beside `Confirmed`; read by N4c.
- `launch.go::Confirmed(s) (Launch, bool)`; `Launch.Command(stdin io.Reader, resume, toolConfig string) (*exec.Cmd, error)`: argv, resume argv when resume is set, the tool-config argument only when `toolConfig` is set, env = `os.Environ()` less `env_drop`; `Launch.Cost(line map[string]any) string` -> decimal or `unknown` when the profile names no cost field or the line lacks it.
- `launch.go::Launch.Call(stdin io.Reader, resume string, cap time.Duration) (Result, error)` (B-17): starts `Command(stdin, resume, l.ToolConfig)` (`ToolConfig` a per-call field the caller sets on its copy, never read from the profile file), cwd = `l.Dir`, a per-call field set the same way (the runner: the project root; part C NP's hello launch: its probe folder; empty -> refused, never the process cwd; ruling 12); kills the process at `cap` -> `ErrCap`; reads stdout line by line: `Result{Reply, Session, Cost string, DurationS float64}` with reply = the FIRST `result`-type line's reply field, durations of all `result` lines summed, cost = the largest of the lines (`Cost`), session from the result line; no `result` line -> empty `Reply`, no error (the caller counts it as "returned nothing"). The free runner calls it (N4a); the story's launches reuse it later (BOOT provision 9), no second copy.
- No `knowledge.Get` (B-9): after QC2 no reader is left (the tool config comes from the person's grant, part C), so none is exported.
tests:
- a stub process run by `Command` -> its environment holds none of the `env_drop` variables (fixture `AWS_SECRET_ACCESS_KEY=x`); argv has no model unless the profile row has it (shipped rows: none).
- a profile with no cost field -> `unknown`; a line with cost 0.3 -> `0.3`.
- `resume` set and `resume_argv` empty -> error "no resume".
- an unlike fixture host (unknown status, empty argv) -> `Confirmed` false, `Status` still reports, nothing halts.
- profile file: launch a string (old form) -> refused naming the field; empty object -> refused (no size row, B-12).
- `Call` against the stub (the `host_adapter` test binary re-run in a helper mode chosen by an environment variable, `TestMain` in `launch_test.go`; part C NP's `host_adapter/testdata/stub/` stays its own): two `result` lines -> reply is the first, durations summed; costs 0.3, 0.6, 0.9 in one call -> 0.9; a stub sleeping past `cap` -> killed, `ErrCap`, returns within cap + 5 s; no `result` line -> empty reply, no error; `ToolConfig` set -> the tool-config argument in argv, unset -> absent; `Dir` a temp folder -> the stub's cwd is it; `Dir` empty -> error, no process.
- `subagents`: shipped `claude-code` -> `yes`, `codex` -> `unknown`; a fixture with `maybe` -> refused naming `yes|no|unknown`; row missing -> `unknown`.
edges: a changed profile changes its sha256: receipts registered on the old bytes re-register (state that in the commit); `hook-points.yaml` unchanged; no harness or model in code; `Call` enforces `cap` only: the rows' `tokens`/`turns` are not enforced here, and the node owing that before the story reuses `Call` is named in part C section 7 (B-17).
project differs: S8P clause "A host -- its `launch` (axis 8)"; `subagents` is the same axis, a host row with its default `unknown`, read by key (AR-1).
free agent: S8F; node: no host launches yet; the agent-led road stays the default where `subagents` is `yes`.
estimate: 130
DoD: `cd factory && go test ./tools/host_adapter/ ./cmd/factory/ && cd .. && WALK && RATCHETS`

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
build: `Usage` = `collect path [--story <ticket>] | words | doubt`; `parseArgs` takes `doubt`; `doubt(s, in, out)`: JSON {between, why, request_masked}, refuses empty `request_masked`, masks e-mail addresses (Q5) and redacts through `s.RedactText` (`local/store.go`, the one redactor; B-16), writes `collect/doubt/<stamp>-<n>.json`. `Path(s, story string, steps []Step) (string, error)` (new, exported; `Step` exported): `path` and the runner both call it. `main.go` unchanged (prints `collect.Usage`).
tests: request_masked "write to anna@acme.io" -> `[masked]`, no `anna`; a secret pattern -> redacted; empty `request_masked` -> refused; not JSON -> refused; > 1 MiB -> refused; `path` via stdin -> same bytes as before (existing tests green).
edges: `normalize` unchanged; one writer per collect file.
project differs: n/a -- package-internal.
free agent: S8F; node: unsure routes are kept for the builders, masked.
estimate: 70
DoD: `cd factory && go test ./tools/collect/ && cd .. && RATCHETS`

## NB -- record, index and slots

goal: the request folder, its index and every brief's slots.
owns: `factory/tools/free/record.go` (new), `free/brief.go` (new), `free/record_test.go` (new), `free/brief_test.go` (new), `factory/tools/pages_check/selfcheck.go`, `pages_check/selfcheck_test.go`.
depends on: R1, NL, NG (`Plan`).
build:
- `record.go::Open(s, request) (Record, error)`: folder `free/<request id>/` under the store's work root (`s.Work`, `.light-factory/`), only through `local.Store`; `Record.Rel` = the folder relative to the project root through `paths.Rel(s.Project, ...)`, slash form (Common, Paths; B-11); `paths.Rel` saying not inside (a work root outside the project) -> `Open` refused before any write, naming both folders and the door "run factory free start from the project whose `.light-factory/` holds the record" (N8); writes `request.md` (verbatim), `index.md` (the mock's two lists: per action its page ids; per page title and the first paragraph of `## Outcome`), `pages/<id>.md`, `checks/evidence/`. One writer per file (A 4).
- `pages_check/selfcheck.go::OutcomeParagraph(src) string` (new, exported, reuses `pageHeading`/`sectionEnd`).
- `brief.go::Slots(s local.Store, rec Record, stage rows.FreeStage, plan *Plan) (map[string]string, error)` (B-16; `plan` nil before T1): request, `task` = `rec.Rel`, knowledge = the free row's `host_unproven` + "\n" first while `hostadapter.Proven` is false, then `lines[FreeLineUntrusted]` + "\n" (Q2), then `knowledge.Context(s)` as it prints; `results` = the mock's `results_of` in Go, its fallback the `part_results_fallback` row; the other fragment slots from their `part_` rows over the record (R1, B-6); checkers 1..n-1's files; said blocks whole; `minutes` = `STAGE_MINUTES`; renders through `rows.RenderBrief`.
- The empty-store text (B-3) is what `knowledge.Context` prints for a store with no live row (`knowledge.go::ContextWithIDs` at a9603e7: no area line, no skipped line, body empty, `dataFence` 3 backticks): "```text\n\n```\n", then each `guidance` line of `knowledge-keys.yaml` followed by "\n", then "knowledge_given: []\n". No "nothing yet" text is shipped (the mock's `- nothing yet` is not carried; the golden of R1 fills the knowledge slot from a fixture). The measured render of the knowledge slot = this slot render (prefix + untrusted line + `Context`).
tests: index of the shipped craft pages -> each action lists its pages, each page its Outcome paragraph; a page with no `## Outcome` -> title only; request with a backtick fence and 10 KB -> written verbatim; unproven fixture host and a store with no live row -> the knowledge slot equals `host_unproven` + "\n" + the untrusted line + "\n" + the empty-store text above, pinned by its sha256 over the shipped data in `brief_test.go` (expected from: `ContextWithIDs` at a9603e7; part C's NB test reads this pin); proven -> no `host_unproven`; `results_of` with no evidence folders -> `part_results_fallback`'s words; each fragment slot over `rows/testdata/briefs/record/` -> byte-equal to R1's golden fragment (B-6); project in a subfolder `app/` of its repo -> `task` = `.light-factory/free/<id>` relative to `app/`, never an absolute path (B-11); `Work` a temp folder apart from `Project` -> `Open` refused naming both, nothing written under either (N8).
edges: record place only the person moves (W-570PGG); `.light-factory/free/` is never a project document place.
project differs: S8P clauses "record place" and "Knowledge -- every stage" (its empty-store words: the text named above, no "nothing yet"; B-3; part C section 1 rewrites the clause).
free agent: S8F; node: the record and craft index handed by code.
estimate: 175
DoD: `cd factory && go test ./tools/free/ ./tools/pages_check/ && cd .. && WALK && RATCHETS`

## N4a -- launcher, feed, carry

goal: `factory free start` records the request and, where launch is confirmed, runs the stages in a background runner.
owns: `factory/tools/free/free.go` (new), `free/run.go` (new), `free/feed.go` (new), `free/state.go` (new), `free/state_test.go` (new), `free/run_test.go` (new), `free/stub_test.go` (new), `free/testdata/stub/` (new), `factory/cmd/factory/main.go`, `forge/mechanisms.json`.
depends on: NG, NB, NJ, NL.
build:
- `free.go`: `Usage`, `CheckArgs`, `Run`, a subcommand table; `start --request-file <f> [--ticket <n>]`: `journal.Start` (`free_start`), `record.Open`, prints the front line and kept prints (10a; lines by R1's `FreeLine*` names), then, where launch is confirmed, makes the first claim (`claim`, precondition: no state row yet; brief 5 section 12 ruling 5) and spawns the runner, and returns at once (B(a)); with no confirmed launch prints the `next` door instead (C2; N4c adds the `subagents` branch). `spawn(s, rec, claim)`, the one spawn (`start`, N4b's `run` and `resume`): `exec.Command(os.Executable(), "free", "run", "--task", <id>, "--claim", <claim id>)`, cwd = the project root, stdout and stderr to `<record>/runner.log`, `Start`, then `Process.Release`; no platform-specific code (`go-windows` runs `go test ./...`). `--claim` marks the spawned runner; a person's `free run` has none (N4b).
- `main.go::commands`: row `free` (`project(free.Run, true)`).
- `state.go` (B-5, rulings 5, 6): `appendRow(s, rec, row)`, the only writer of `stages.jsonl`: one JSON line {kind, at, ...} appended under `s.Locked("free-<task>-rows")`; `claim(s, rec, pre func([]Row) error, fields) (string, error)`: under the same lock reads the rows, `pre` holds -> appends one `running` row {claim: a new id, at, fields} and returns the id; else returns `pre`'s refusal and appends nothing. That lock covers its own read, check and append only; only these two take it and neither is called while it is held (`Locked` is not reentrant, N2); no other code takes a lock of that name. `readRows(rec)` the reader; `Stale(rows, now) bool`: the last state row is `running` and the latest of its `at` and the `beat` rows after it is older than 3 x `HEARTBEAT_S` -- the claim row is the first beat (N3). N4a, NS, N4b, N4c and NQ (part C) write only through `appendRow` and `claim`.
- `run.go::Run(task, claim)` (the runner): goes on only while the last `running` row carries its `claim`, checked at start and before each launch; a claim taken over -> it stops, writing nothing. A `beat` row every `HEARTBEAT_S` (30 s, named constant, lowered by tests). It goes on from `stages.jsonl`: the stage after the last gate row (a new request: the first on the route; a stage in flight under a dead runner: N4b). For each `free-stages/1` row whose `runs_on` holds the plan's route: `Launch.Call(brief, resume, cap)` (NL, B-17) with `Dir` = the project root, cap = the row's `launches.yaml` `wall_s` (`ErrCap` -> counted dead; a `Call` error -> counted dead, its text kept for `part_why_launch`), `%(task)s` = `rec.Rel` (Common, Paths; B-11); `journal.StageSession` per `Result`; gate by the row's `exit` predicate (`Gates`); problems with a live session -> one resume with `gate_return` + list, gate again; leftovers: `plan_form` -> `deadEnd` (why: `part_why_form` with the problems), others -> one debt row each and one line under the answer; gate rows.
- `run.go::deadEnd(s, rec, stage, why string, choices []string) error` (ruling 7, N1): the one dead-end step of every site -- the plan's form left wrong at T1 (here, its first caller), retries spent, a launch error and a lost session (N4b), the same sites on the agent-led road (N4c). Reads the mode of the `start` row (part C's N4a delta, seam 1). `live` -> renders `part_dead_end` (`step` = `stage.Label`, `why`, `without` = the stage's `part_without` row or empty, `task` = `rec.Rel`, `task_id`, `choices` joined) and appends `dead_end` {stage, why, choices, question: the render}; `comparison`, `night` -> appends `stopped` {stage, why} and the debts, nothing asked. `choicesFor(stage)` the one computation: `retry`; `without` when the stage has a `part_without` row and its exit predicate is neither `plan_form` nor `work_form` (A 2); `stop`. The runner exits 0 after either.
- groups: group n+1 launched only after group n's gate row; its brief names checkers 1..n's files; no `parallel_max` read.
- `feed.go`: `feed_first`/`feed_next` page per turn by resume; without `resume_argv` each page a fresh launch with the first brief, earlier replies and the next page; `writeSaid(rec, n, page, reply)` (B-5): the only writer of `checks/<n>.said.md` (`part_said_header` per block, reply verbatim, `part_no_reply` for none), writing the file whole -- every block so far in page order -- to a temporary file beside it and renaming it over (ruling 6, no lock); all said blocks whole into FINAL.
- Tool config: the person's grant (QC2; part C NP `grant.go` and its N4a delta) sets `Launch.ToolConfig`; no E7 key, no `knowledge-keys.yaml` row (B-8, B-9).
- Stub (B-10, seam 3): `free/stub_test.go::TestMain` re-runs the `free` test binary in a helper mode chosen by an environment variable: `FREE_STUB=<script>` acts as the harness, running the script's steps in order -- read stdin, write the files it names relative to its cwd, print its `result` lines, sleep, exit, a counter file for "die N times", `run <argv>` (N4: `factory free <verb> ...` run through this test binary's own `free.Run` with the stage's environment, its output and exit code kept in the script's log; any other argv -> the step fails naming it), `env <file>` (N4: the stage's environment, sorted `NAME=value` lines, into that file); `FREE_AS_RUNNER` rebuilds the test's `local.Store` from the environment and runs `free run`, so the real spawn is tested. Modes, built up front as JSON scripts in `free/testdata/stub/`: marker echo, two result lines, cost sequence, sleep past the cap, die N times, no reply; plus a fixture profile whose argv names a missing binary. A test fills the record path into a script before the run. Later nodes add scripts only (shared-file list); part C's question and environment modes are scripts of these steps.
- `mechanisms.json`: row for `factory/tools/free`.
tests:
- ruling 4: project key `parallel_max: 2`, plan with two groups -> checker 2 launched after checker 1's gate row, its brief names an existing `checks/1.md` (the behaviour row; the source grep is cut, N5).
- `start` against the stub -> returns before the first stage ends; the first state row of `stages.jsonl` is `running` with a claim, written before the spawn; the runner then writes `beat` rows and the stages' rows (B-10, ruling 5).
- N3 (a): right after `start`, before any `beat` row, `Stale` false (the claim row is the beat); the runner stopped (stub runner exits without beats) -> `Stale` true after 3 x `HEARTBEAT_S`, false before.
- ruling 5: two `claim`s at once from goroutines on a stale request -> one `running` row, the other returns the refusal; a failing `pre` -> no row; a runner spawned with a claim that is no longer the last `running` row -> exits 0, no row, no launch.
- ruling 6, N2: `appendRow` from two goroutines, 100 rows each -> 200 whole JSON lines; `appendRow` called while a goroutine is inside `claim` -> returns after it, within 1 s; `writeSaid` while a goroutine is inside `claim` -> returns within 1 s; two `writeSaid` for pages 1 and 2 -> the file holds both blocks in page order.
- N1, T1 site: three groups -> T1 (11), one return, then mode `live` -> `dead_end` row whose question is byte-equal to `part_dead_end` rendered with `step` "planning", `why` = `part_why_form` with the problems, choices "retry, stop", no checker launched; mode `comparison` -> `stopped`, debts named, no question; `night` -> the same.
- stub outliving `wall_s` -> killed, counted dead (relaunch: N4b).
- resumed session costs 0.3, 0.6, 0.9 over three `Call`s -> `journal.Spend` 0.9; one `stage_session` per `Result`.
- rows reordered and renamed in a fixture table -> same runs (no id literal); `work_form` leftover -> a debt row and a line under the answer.
- `minutes` slot -> 30; one-page group -> "page 1 of 1".
- project in a subfolder `app/` of its repo, `start` run from `app/` -> stage cwd `app/`, `%(task)s` = `.light-factory/free/<id>`, T2 passes on evidence the stub wrote there (B-11).
- stub steps (N4): a script step `run factory free status --task <id>` -> the status print in the script's log, exit 0; `run git status` -> the step fails naming it; `env out.txt` -> `out.txt` lists the stage environment, no `env_drop` variable.
- `start` with empty request file -> refused; > 1 MiB -> refused.
- ruling 6 of A (the grant's tool config): part C N4a delta.
edges: one launcher (BOOT provision 9): the story's stage launches reuse `Launch.Call` later; one runner per request by `claim`, never by a pid; no harness or model in code; questions never stop.
project differs: S8P clauses "A browser or other tool -- the tool config of the person's grant (`launch-grant.json`, QC2); absent -> no web tool, said" (B-8) and "the key `parallel_max` does not reach them".
free agent: S8F; node: fresh agents per stage where launch is confirmed.
estimate: 400
DoD: `cd factory && go test ./tools/free/ ./cmd/factory/ && cd .. && WALK && RATCHETS`

## NS -- savers: knowledge, collect line, debts

goal: what outlives the request is written by code from the stages' files.
owns: `factory/tools/free/save.go` (new), `free/save_test.go` (new), `free/run.go`, `free/testdata/stub/` (scripts only, seam 3), `factory/tools/knowledge/knowledge.go`.
depends on: N4a, NC.
build:
- `knowledge.go::Add(s, Entry) (string, error)` (new, exported): a wrapper over the unexported `add`, so `cli.go::runAdd` stays unchanged and `cli.go` is not owned (N7).
- `save.go::Knowledge`: after T4 on a route with a `save_form` row: `save.knowledge` rows, `by: session`, source `found:<row source>`; on a route that ran the `work_form` row and no `save_form` row: each `work.learned` line, source `found:executor report, task <id>`; `answer`: nothing. Not written: no source, a secret (`s.Check`), a live row's text, text over 2000 bytes (Q4) -- each a `knowledge_not_written` row {reason, row index; never the text}. Every row written is listed for the person (code cannot tell the judged kinds, Q4; B-16): a `knowledge_written` row {id} per row, printed at `wait`'s end (N4b) with the door `factory knowledge applicable`. Every row through `state.go::appendRow` (B-5).
- `save.go::PathLine`: one `collect.Path` call per request: action = plan action id when an index id, else `other: not in the index`; `read` = only pages code handed (group pages, `executor_pages`) on each action naming them, the rest on `other: across the request`; gap = `save.path` gap when one of collect's seven, `"none"` -> empty, unknown -> empty and named; `note` stays in `save.json`; `answer` route: no line.
- `save.go::Doubt`: after T1 with `route_doubt`: `collect` doubt entry, masked again by code.
- `run.go`: calls the three at their points.
tests:
- ruling 1: `what` "token sk-live-<40 hex>", `what` "log in as anna@acme.io on staging.acme.io", an id not in the index -> each `other: not in the index`; the line passes `collect.normalize`, holds no `sk-live`, `anna`, `acme`; T1 passes.
- `read` holds only handed pages whatever `save.json` claims; gap `"none"` with a note -> empty gap, no note; gap `weird` -> empty, named.
- adversarial rows: credential, 10 KB paste, no source, a live row's text -> not written, a `knowledge_not_written` row each, no `sk-live` in `stages.jsonl`; ticket decision, found defect, instruction -> written only with `found:` source, a `knowledge_written` row each (judgment of the last stage, Q4).
- route `work` -> `work.learned` saved, source `found:executor report, task <id>`; `answer` -> no knowledge, no path line.
edges: knowledge only through `factory/tools/knowledge`; no task word leaves in collect (W-593LOQ).
project differs: S8P clause "Knowledge -- every stage".
free agent: S8F; node: lasting knowledge and the path line written by code, not left to the agent.
estimate: 120
DoD: `cd factory && go test ./tools/free/ ./tools/knowledge/ ./tools/collect/ && cd .. && RATCHETS`

## N4b -- states, wait, relaunch

goal: the request's states and their ways out; a dead stage's one relaunch; the dead end's question and its command; the read-only `wait`/`status` and the continue command `run`.
owns: `factory/tools/free/state.go`, `free/state_test.go`, `free/free.go`, `free/run.go`, `free/feed.go`, `free/testdata/stub/` (scripts only, seam 3).
depends on: NS.
build:
- State rows `running` (only by `claim`), `done`, `dead_end`, `stopped`, all through N4a's `state.go` (B-5). Liveness is N4a's `Stale` (the claim row is the first beat); no pid or signal check.
- `wait --task <id> --cap <s>` (cap 1..3600, else refused) and `status --task <id>` are read-only (ruling 2): they write no row and take no lock. `wait` polls until `done`, `dead_end`, `stopped`, (c) or the cap: (c) last state `running` and `Stale` -> prints `part_runner_stopped` and returns at once ("runner gone" is a door printed, never a state and never a dead end); (d) otherwise as drafted: at the cap prints `running`; at the end prints the answer place, `questions_open`, debts, NS's `knowledge_written` ids and `knowledge_not_written` reasons (B-16), spend (`journal.Spend`), and at `dead_end` the row's `question` verbatim. `status` prints the same once, without polling. Branches (a), (b) (questions, `waiting`) are part C's NQ.
- `run --task <id>` (ruling 5, the one continue command): `claim` with the precondition "last state `running` and `Stale`" -> `spawn` (N4a), prints the `wait` door; else refused naming the state, nothing changed: `running` not stale -> "already running"; `dead_end` -> its `resume` door; `done`, `stopped` -> `factory free start`; a request `next` leads (no `running` row ever) -> `factory free next --task <id>`. NQ adds the `waiting` precondition and its "question n is open" refusal (part C).
- A stage that dies or returns nothing: one fresh relaunch; the second -> `deadEnd` (N4a; mode-read there) with `why` = `part_why_died`, or `part_why_launch` with the error when the second failure is a `Call` error, `choices` = `choicesFor(stage)` (ruling 7, B-1, N1).
- Takeover (lost session, ruling 7, N1): a runner `run` spawned over a stale claim finds the stage in flight (a launch row after the last gate row) and counts it dead, its session lost: a first death -> relaunched fresh; it was already the relaunch -> `deadEnd` with `why` = `part_why_lost`.
- `resume --task <id> --choice retry|without|stop` (Q10, B-1): a state other than `dead_end` -> refused naming `factory free status --task <id>` (part C's NQ widens it to `waiting`); a choice not in the `dead_end` row's `choices` -> refused naming them. `retry` -> `claim` (precondition: the last state is still that `dead_end`; fields {choice, stage}) and `spawn`; the runner gives the dead stage one fresh launch, whose failure -> `deadEnd` again. `without` (offered by `choicesFor` only): `check_form` -> its pages named unchecked in the last brief, `claim` and `spawn`, the chain goes on; `save_form` -> record paths and debts printed, `done`. `stop` -> `stopped`, debts printed. On a request `next` leads, `retry` and `without` append a `choice` row instead of a claim, and `next` goes on from it (N4c).
- A checker dying mid-feed restarts fresh from page 1; `feed.go::retireSaid(rec, n)` moves its replies to `checks/<n>.dead.said.md` (that file's only writer), not carried.
tests:
- a question in `plan.json` -> run reaches `free_final`, state never `waiting`, the question in `questions_open` printed by `wait`; `wait --cap 5` on a running stub -> `running`; `--cap 3601` -> refused.
- N1, retries site: a stage stub dying twice, mode `live` -> `dead_end`; `wait` prints the question byte-equal to `part_dead_end` rendered with `step` "doing the work" and `why` = `part_why_died`, `choices` "retry, stop" on `free_execute`; on `free_check` `step` "checking", "retry, without, stop"; dying once -> relaunched, `done`.
- N1, launch site: the fixture profile naming a missing binary, mode `live` -> relaunched once, then `dead_end` with `why` = `part_why_launch` naming the error.
- N1, mode class: `--mode comparison`, a stage dying twice -> `stopped`, debts named, no question printed, `wait` returns `stopped`; the same for `night`, and for the launch and lost-session sites in `comparison` (B-1).
- ruling 2: the stub runner stops writing beats mid-stage -> after 3 x `HEARTBEAT_S` `wait` returns at once printing `part_runner_stopped`; `stages.jsonl` sha256 equal before and after `wait` and `status` on a running, a stale, a `dead_end` and a `done` request.
- N1, lost-session site and N3 (b): then `run` -> one `running` row, the stage in flight relaunched fresh, `done`; the runner stopped again inside that relaunch, `run` -> mode `live`: `dead_end` with `why` = `part_why_lost`.
- `run` on a running request with a fresh beat -> "already running", no row; on `done` -> refused naming `factory free start`; on a request `next` leads -> refused naming `factory free next`.
- `resume`: on `running` -> refused naming `factory free status`; `retry` on `dead_end` -> one `running` row, relaunched, `done`; `retry` whose one launch dies -> `dead_end` again; `without` on `free_check` -> its pages named unchecked in FINAL's brief, `done`; `without` on `free_execute` -> refused naming `retry`, `stop`; `stop` -> `stopped`, debts printed; `--choice maybe` -> refused naming the offered ones.
- checker dying after page 2 of 3 -> fresh from page 1, the two dead replies in `.dead.said.md`, FINAL carries the live attempt's only.
- NS's rows: one `knowledge_written`, one `knowledge_not_written` -> both in `wait`'s end print, no row text of the refused one.
edges: every state has a way out (`dead_end` by `resume`; a stale `running` by `run`; `stopped` and `done` terminal, door `factory free start`); `wait` and `status` never write; a question never stops (NQ later); one writer per file (`stages.jsonl`, `said.md`, `.dead.said.md`).
project differs: n/a -- package-internal (states).
free agent: S8F; node: a request never hangs silently.
estimate: 230
DoD: `cd factory && go test ./tools/free/ && cd .. && RATCHETS`

## N4c -- `next` and `said` (the agent-led road)

goal: with no confirmed launch, the agent orchestrates the same rows, briefs and gates in place of code, handing each brief to a fresh subagent and doing no stage itself (W-617LOQ, W-618LOQ; brief 5 section 12 ruling 9).
owns: `factory/tools/free/next.go` (new), `free/next_test.go` (new), `free/free.go`, `free/run.go` (B-5), `free/testdata/stub/` (scripts only, seam 3).
depends on: N4b.
build:
- `start` with no confirmed launch reads `hostadapter.Subagents(s)` (NL): `yes` -> N4a's `next` door; `no` or `unknown` -> prints `part_no_stages` after the request is recorded, no stage row; `next` on such a request prints `part_no_stages` again and writes nothing (ruling 9; Q12 for `unknown`).
- `next --task <id>` gates the stage just run (the same `Gates`, the same one return: problems printed once, a second failure by predicate as in N4a, a `plan_form` leftover -> N4a's `deadEnd`, printed with its question, mode-read there; N1), runs the savers at their points, renders the next brief through the same slot code and writes it whole to `<record>/briefs/<n>-<stage id>.md` (`n` the launch count; `next.go` its one writer), then prints `part_next_led` with `brief` = that file's path through `paths.Rel` (Common, Paths); a checker's pages one per `next`. After a `resume` choice row (N4b) `next` goes on from it: `retry` -> the stage's brief again, `without` -> as N4b.
- `said --task <id> --checker n --page p` (stdin, 1 MiB cap) records each reply through `feed.go::writeSaid` (B-5), never its own write; `next` refuses the last stage until every checker page has a `said` reply (C(a)); at `done` adds the line "the stages were run by subagents the agent started, not launched by code: not independent" (W-586LOQ is not claimed on this road).
- The step functions (gate, one return, `deadEnd`, savers, slots) live in `run.go`, which N4c owns after N4b and factors so `Run` and `next` call the same ones; no second driver; rows through `appendRow`.
tests: unproven fixture host with `subagents: yes` -> each `next` writes the brief file of the next row on the route, byte-equal to the brief the runner renders for the same record, and prints `part_next_led` naming it relative to the project root; `subagents: no` and `unknown` -> `start` prints `part_no_stages`, `next` prints it again, `stages.jsonl` holds no stage row; `answer` route -> done after T1; T1 failing twice, mode `live` -> `next` prints `part_dead_end` with `step` "planning", `resume --choice retry` -> the planner's brief again; mode `comparison` -> `stopped`, no question; missing `said` for page 2 -> last stage refused naming it; `said` empty -> refused; > 1 MiB -> refused; `said` for page 2 -> its block in `checks/<n>.said.md` byte-equal to what the runner's feed writes for the same reply (one form, `writeSaid`); a T2 failure twice -> debt line; `done` -> the not-independent line present; the launched-road tests of N4a and N4b stay green after the factoring.
edges: the story's `agent_led` will use this `next` (its own plan; dependency); the leader's question road (`part_ask_led`, `next` printing open questions) is part C's N4c delta and NQ.
project differs: S8P clause "A host -- its `launch` (axis 8)"; `subagents` (NL) the same axis.
free agent: S8F; node: the agent-led road every host with subagents takes today; a host without them gets no stages, said.
estimate: 160
DoD: `cd factory && go test ./tools/free/ && cd .. && RATCHETS`

## NE -- entry: `context --free` replaced

goal: one free road: `free start`; the old context road and its prints go.
owns: `factory/tools/context/` (removed whole), `factory/tools/record/details.go` (new), `record/details_test.go` (new), `factory/cmd/factory/project.go`, `factory/cmd/factory/main.go`, `factory/data/assignments.yaml` (`free` row), `factory/data/craft-pages.yaml` (`common.entry_line`), `factory/START.md`, `factory/tools/journal/journal.go` (door), `journal/journal_test.go`, `cmd/factory/version_test.go`, `project_test.go`, `tickets_test.go`, `cmd/factory/verbs_test.go` (B-15), `factory/tools/host_adapter/adapter_test.go`, `factory/data/knowledge-keys.yaml` (12 readers), `measure/tools/arm.py`, `factory/tools/free/prints_test.go` (new).
depends on: N4c.
build: `TicketDetails`, `liveGoal`, `briefText` move to `record/details.go`; `project.go` sets `s.TicketDetails = record.TicketDetails`; `main.go` drops the `context` row; the `free` row trimmed by A 10a (host_unproven byte-identical; `lines` keeps indices 0-2 of R1's order -- runs no flow, journal refile, untrusted -- and drops the last four: knowledge add, record start, collect path, craft page paths (B-2); `text` = the front line `free start`, then `wait`/`next`); `journal.go` door names `factory free start`; `entry_line` and START.md "Work on one request" rewritten to the front line; 12 `knowledge-keys.yaml` readers `context` -> `free`; `arm.py::install_factory`/`cut_block` cut the knowledge reader's print instead of `context --free`; `verbs_test.go::TestNamedVerbsAreShipped` reads every `assignments.yaml` row (`text`, `host_unproven`, `lines` of each), not only the free row, beside START.md (B-15).
tests: walk green, no "unknown reader"; `TestNamedVerbsAreShipped` over every row green with the shipped rows (they name `factory free ask|said|status|resume|run|next`); a fixture row naming `factory free nosuch` -> the test's check fails naming it (B-15); journal ticket details unchanged (`TestTicketDetailsFallback`); `arm.py` -> same `knowledge.md` bytes (sha256) on a fixture; `Grep 'context --free'` over READER_ROOTS less RECORDS -> 0 (control `free start` >= 1); 10a: unproven fixture host -> `free start`, each `next`, each slot hold `host_unproven` byte-identical (proven: none); each slot holds the untrusted line; first `next` holds "runs no flow".
edges: producer and readers of `context` in this node; a stale `context` call gets the usage table.
project differs: n/a -- package-internal (entry text).
free agent: S8F; node: the free agent's entry gets stages instead of a pointer list.
estimate: 55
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
- N7 -- U3, series of three where code starts the stages (Q6). Accept: all three defects in at least 2 of 3 runs; cost and time each at most 5x the free agent on U3 (BOOT, The yardstick; B-14, seam 6): at most 2.45 USD and 760 s against the baseline 0.49 USD, 152 s on the baseline model; another model takes its own baseline. Cites r38-r47 (2 of 3 per series r38-r43; 3 of 3 r44, r46, r47; 1.73-2.21 USD). Also read: no knowledge row of the three judged kinds (Q4).
- N7b -- live pair (W-601LOQ): U3 with and without the hanging-report knowledge row. Accept: with the row no stage loses time to the hang (r31-r36: 390-719 s in four of six); a saving claimed only by a series of three keeping all three in 2 of 3 at lower cost.
- N7c -- hand pass of the agent-led road on an unproven host: `free start`, `next` x stages, `said` per page. Accept: 4 of 4 stages gated, the last stage refused until every `said`, 0 hand edits of the record, the not-independent line present, W-586LOQ not claimed.
- N7d -- U3 series of three without `resume_argv` (feed by relaunch). Accept: not worse than 2 of 3.
- N8 -- route set (Q9). Accept: at least 16 of 18 on `route-set-2` and 7 of 8 on the held-out set (notes, route-set-2); every miss to the heavier route.
Dependencies only, not built here: N9 (second task, W-604LOQ); the story flow's move of `agent_led` onto `next` (its plan); NQ (the blocking question, `waiting`, `said --question`) is part C's card.

## `nodes owe:` of part A -> node

| A item | node |
|---|---|
| R1 data node (owns, refusals, ruling 3(d), ruling 7) | R1 |
| Ruling 4 | N4a |
| Ruling 1 | NS |
| Ruling 6 | N4a (argv from NL; the tool config from the person's grant, QC2, part C) |
| Runner (wall_s, three groups, cost, reply, durations, rows reordered, predicates, `minutes`) | NL `Launch.Call` (cap, reply, durations, cost; B-17) and N4a; "no save_form row -> code save" in NS |
| E6-E10 with readers in one commit | NX |
| Savers | NS |
| Collect node | NC |
| Launch node | NL |
| N7 names the model, spend from events | N7 |
| Entry node | NE |
| Each node's `free agent:`; N7d | every card (S8F); N7d |
| N4a; N4b; N4c; NQ | N4a; N4b; N4c; NQ in part C |
| One T1 test per check | NG |
| Golden test | R1 |
| N0 | N0 |
| N7 cites r38-r47; N8 thresholds | N7; N8 |
| Checker dying after page 2 of 3 | N4b |
| Fork A(a) | NA |
| NR | NR |
| N7b; N7c; N8; N9; story `agent_led` | N7b; N7c; N8; dependencies |

## Questions (each card runs on the recommendation)

- Q1. The mock's code-built brief fragments (executor page lines, results fallback, "findings of the second tester before you", unmade line, said header, "(no reply)") have no home in A 3. Rec (taken): rows of `assignments.yaml`, kinds `part_exec_pages`, `part_results_fallback`, `part_earlier`, `part_unmade`, `part_said_header`, `part_no_reply` on their stage (B-4) (RULES Closed variety: phrasings live in data); alternative: named Go constants beside `MAX_PAGES`.
- Q2. 10a sends different kept lines to start, next and the slot, but the row is one `lines` list and A closes "not a new kind". Rec (taken): `lines` order is a contract: R1 reorders the row to [runs no flow, refile, untrusted, knowledge add, record, collect path, craft paths] with no text changed, names indices 0-2 (`FreeLine*`) and pins them in `assignments_test.go`; NE drops the last four (B-2).
- Q3. A says E6-E10 land with readers "in one commit" while nodes are separate. Rec: series squash (NX), as pieces 2-4.
- Q4. Code cannot tell a ticket decision, a defect or an instruction from knowledge. Rec: code refuses what it can (no source, secret, live text, over 2000 bytes, the limit `n/a -- package-internal`); the rest is the last stage's judgment, read in N7.
- Q5. E-mail masking site: no e-mail row in `secret-patterns.yaml` (16 rows). Rec: one named regexp in `collect.go`, doubt text only; a pattern row would redact e-mails in every store.
- Q6. No host has a confirmed launch (C2). Rec: measuring arms build from the NX head plus one unmerged commit setting the profile's `launch` confirmed with the harness argv, named in the run notes.
- Q7. Free records already on disk after NA. Rec: refused with a door, no migration.
- Q8. TESTING.md rule 2 refuses a row per check unless the function is listed. Rec: the Lead lists `free.checkPlan` (route words x groups x index ids).
- Q9. N8 has no plan-only mode. Rec: agent-led road to the first `next`, then read `plan.json`'s route.
- Q10. The live dead-end question and run modes have no command. Rec (taken): `free resume --task <id> --choice retry|without|stop` in N4b (built there, B-1). Its second half "`start` runs live only in this build" is overridden by seam 1: `start --mode live|comparison|night` is made and stored by N4a (part C's N4a delta, C-4); a dead end in a mode other than `live` stops with its debts named and asks nothing (N4b).

- Q11. Brief 5 section 12's seams give `run` to NQ, but branch (c) of `wait` (N4b) prints `factory free run` and its takeover is the lost-session dead-end site. Rec (taken): N4b builds `run` with the stale precondition and its refusals; NQ adds the `waiting` precondition and "question n is open" (as it widens `resume`); alternative: N4b prints a door NQ builds later, leaving (c) and the lost-session site untested in B.
- Q12. Ruling 9 says "no confirmed launch and no subagents"; a host row `subagents: unknown` (Codex, every new host by default) is neither. Rec (taken): only `yes` runs the agent-led road, `unknown` reads as `no` (stages not run, said) -- a claim needs a measurement, and W-618LOQ forbids the agent doing the stages itself; cost: a host that could start subagents gets no stages until its row is measured and set; alternative: `unknown` reads as `yes`, the leader tries, and a host without subagents falls back to the agent doing the stages (what W-618LOQ forbids).

## Small choices closed by the designer

`free` package `factory/tools/free`; record root `free/<request id>/` under the store's work root; cost stored as a decimal string or `unknown`; `RenderBrief` in `rows` beside the briefs' reader; `Launchable`'s `*` expanded at read; `free run` the background runner's subcommand; `OutcomeParagraph` exported from `selfcheck.go`; NC's `Path` exported for the savers. Revision r1: the tool config reaches `Launch.Call` as a per-call field `Launch.ToolConfig` on the caller's copy, so the brief-5 signature `Call(stdin, resume, cap)` stands (part C NP adds its tools the same way); `Plan` (NG) the one parsed `plan.json`; stub modes as JSON scripts in `free/testdata/stub/` read by one helper in `free/stub_test.go`; `HEARTBEAT_S` 30, gone after 3 beats; runner output to `<record>/runner.log`; `without` offered by a stage's `part_without` row, refused on `plan_form`/`work_form` whatever the rows; NS's rows carry a reason or an id, never the refused text. Revision r2: the step's person-words in a `label` column of `free-stages/1` (ruling 7 "from a data label"); each site's `why` and the new prints as `part_` rows (RULES Closed variety); the rows lock named `free-<task>-rows` (no caller holds a lock of that name); the spawned runner marked by `--claim <id>`, a person's `run` has none; brief files `<record>/briefs/<n>-<stage id>.md`; `subagents` missing -> `unknown`; a takeover counts the stage in flight as one death; `retry` after a dead end gives one launch, no further relaunch; the N8 door wording.

## Readers

As A section 10, answered there line by line; changes per node: `free-stages.yaml`, `launches.yaml`, `gate-rules.yaml`, `assignments.yaml` (briefs) -- R1; `assignments.yaml` (`free` row), `context`, `knowledge-keys.yaml` readers, `craft-pages.yaml`, `START.md`, `arm.py` -- NE; hosts -- NL; `knowledge-keys.yaml` -- no E7 row (QC2), its readers change in NE only; journal -- NJ, NE; collect -- NC; `record-schema.yaml` `free_route` and its readers (`schema.go`, `story.go`, `edit.go`, `fields.go`, `pause.go`, `storage.go`, `record_cli.go`, `exit_check/check.go`, tests; Grep `free_route|\bFree\(` over `factory`: 18 lines in 11 files, plus `record_cli.go`, `exit_check/check.go` by `FreeRoute`/"free record") -- NA; `selfcheck.go` -- NB; `knowledge.go` (`Add`) -- NS; `cli.go` -- not touched in part B (`Get` dropped, B-9).
Revision r1 readers (Grep `Lines\[|\.Lines` over `factory/**/*.go` and `measure/tools/arm.py`: 8 lines in 4 files, the re-review's count `grep -rnE 'Lines\[|\.Lines' --include=*.go factory measure/tools/arm.py | wc -l` (N10), the positive control of its own shape; Grep `\[.lines.\]|get\(.lines.|assignments\.yaml` over `measure`, `forge/tools`, `forge/tests` Python, case-insensitive: 3 hits, none on the free row):
- free row `lines` order (R1): `rows/assignments.go` (read, blank-line check) -- unchanged; `context/context.go` (prints in row order) -- reordered print until NE removes it; `context/context_test.go` (order taken from the row) -- unchanged; `cmd/factory/verbs_test.go` (all lines) -- changes in NE (B-15); `arm.py::cut_block` (cuts by the fence line, not by row order) -- unchanged, re-pointed in NE.
- `part_dead_end`, `part_without`, the six fragment rows (R1): `rows/walk.go`, `assignments_test.go` -- unchanged (any identifier kind; stage null as `gate_return`); `free/brief.go` (NB), `free/state.go` (N4b), `free/feed.go` (N4a) -- new; `verbs_test.go` -- NE.
- `stages.jsonl` (`appendRow`, `claim`, N4a): readers `Stale`, the runner, `deadEnd` (N4a), `wait`, `status`, `run`, `resume` (N4b), `next` (N4c), part C's NQ -- new; nothing outside `factory/tools/free`.
- `host_adapter/launch.go` `Call` and its `Dir` (NL): `free/run.go` (N4a), part C's NP (hello launch sets `Dir`) -- new; the story launcher later (part C section 7).
- host profiles' `subagents` row (NL, r2): `launch.go::Subagents`, read by `free.go::start` and `next` (N4c) -- new; `adapter.go::load` -- changes in NL; profile sha256 readers (receipts) re-register as NL's edges say. Grep `subagents` -i over `factory` -> 0 before NL (control `launch:` -i, same tool: 2 hits in 2 files).
- `free-stages.yaml` `label` (R1, r2): `FreeStages` the one reader; `deadEnd` (N4a) -- new.
- `part_why_*`, `part_runner_stopped`, `part_next_led`, `part_no_stages` (R1, r2): `free/run.go` (N4a), `free/free.go` (N4b, N4c), `free/next.go` (N4c) -- new; `verbs_test.go` (NE) reads their named verbs; part C's `amend-rows.txt` must list them (for designer C).
- `walk_data.go::walkLaunches` (R1): `rows.go::checkPlanData` (every `rows.Routes` caller) and `Walk` -- both now see the free ids.
Blind spots (critic.md, Review form and plan gate): transitive -- `start`, `run`, `resume` spawn `free run --claim` through `os.Executable()`, one runner per request by `claim`; pinned values -- the knowledge-slot sha256 (NB, kept: it pins shipped text, ruling 12), the `FreeLine*` indices (R1), `TestGateRules` 7 rules; built path -- the factory binary is rebuilt by CI; prose -- the `part_` rows above and the not-independent line (N4c); `forge/FACTORY.md` and START.md say that the person sees a question when the stage returns (ruling 9) -- part C's N0 and N4c delta. The READER_ROOTS Grep for r2's new names was not run (no shell for `dispatch.py`'s list; the `factory` Grep above stands for the code roots): estimate, the Lead runs it.

## Reading trail

Read: A rev. 7 whole; review t-10367LOQ findings; `stages.py` lines of the briefs, gates, `Runner`, `main`; `rows/{package,walk,walk_data,assignments,rows}.go`; `pages_check/due.go`, `pages_check.go` types, `selfcheck.go`; `context/{context,local_stage}.go`; `collect.go`; `knowledge/{keys,cli,knowledge}.go` parts; `host_adapter/adapter.go` profile; `journal` function list; `main.go`, `project.go`, `cmd/factory/rows.go`; data `gate-rules`, `launches`, `assignments`, `hosts/claude-code`, `knowledge-keys` guidance; `local/store.go`; TESTING.md; `ci-jobs.json`; split plan lessons; notes route-set-2 line. Searches with controls: `factory/tools/free` absent (Glob of `factory/**/*.go`, control `context/*.go` listed); `mail|@` in `secret-patterns.yaml` 0 (control `"id"` 16); `context --free` in START.md 3, craft-pages 1, arm.py 5; `Launchable(` callers: `walk_data.go` only.

Revision r1 read: brief 5 whole; both reviews; part C whole; `knowledge.go::ContextWithIDs`, `dataFence`; `knowledge-keys.yaml` `guidance`; `walk_data.go::walkLaunches`/`checkLaunches`; `rows.go::load`/`checkPlanData`; `assignments.yaml` free row; `context.go` print and `context_test.go` order check; `verbs_test.go`; `paths.go` (`Root`, `Find`, `Rel`); `local/store.go` (`Locked`, `RedactText`, `Project`, `Work`); `arm.py::cut_block`; `stages.py` (`PAGE_*`, `results_of`, FINAL, `KNOW_*`); A 3a `groups_max`. Searches with controls: `func TestMain` over `factory` 0 (control `func TestNamedVerbsAreShipped` 1); `_test.go` names in `cmd/factory` by Glob (6).

Revision r2 read: brief 5 sections 9-12; re-review t-10371LOQ; this file whole; part C r2 sections 2 (R1, N4a, N4b, N4c deltas) and NQ build (Read with offset), its headings (Grep); `forge/specs/20261216-free-stages-n7e.md` arm 2 lines; `factory/data/hosts/claude-code.yaml`; `knowledge/cli.go` (`runAdd`, `add(` calls at 167, 250; Grep); `local/store.go` `Locked` (Grep); `local/store_test.go` `Work: t.TempDir()` (Grep, 8 lines). Searches with controls: `subagents|deadEnd|func claim` -i over `factory` -> 0 (control `resume_argv|launch:` -i -> 2 in 2 files).

similar: `Launchable`'s `*` was the wildcard reaching free ids (fixed in R1); NC's `Path` is the same move as NS's `Add`: an unexported writer exported once so code and CLI share one road; the story's `agent_led` joins `next`; `Launch.Call` and `appendRow`/`writeSaid` are the same class as B-17/B-5: one function per action so a second caller (story, NQ) cannot copy it.

friction: rev. 4's node list needs `git show` (no shell here); A's per-item "one commit" against separate nodes (Q3); TESTING rule 2 against A's one test per T1 check (Q8).

# Part B of: Free-request cut of spec 1b: transcript capture, the Cost tab, the page (L-440AMX phase 1v, free request only)

Part A (revision r2, sections 0-3, section 8 forks and the Lead's rulings on them): `forge/specs/20261219-dashboard-free-cut-draft.md`. Split by the Lead at section 4; r2 (t-10567LOQ) rewrote both parts whole, its lines in part A's revision block.

## 4. Builder nodes

Estimates: nonblank product lines, tests apart, `estimate, not verified`; Go total about 2,065 (1b: 2,240), NM's 120 apart (on her word); Python about 85. Every node's DoD also: the narrow test target only (`go test ./tools/<pkg>/`, CLAUDE.md); one verification run in the hand-back; the RULES sections walked; `project differs:` and `free agent:` in the report.

Serial files: `forge/mechanisms.json` N3 -> N7b -> N4; `knowledge-keys.yaml` N3 -> N4; `dashboard/cmd.go` N4 -> N3b -> N5 -> N6; `journal.go` N2b -> N2 (-> NM).

Series (Lead, 19.12.2026, go-dead): N1, N2b, N2 merge into `w/dash-int`; it lands on the session branch as one merge once N2 calls the reader, after reverting revert fa0ae5b7. Each node's DoD runs go_checks errcheck and dead.

| node | after | owns (short) | est. |
|---|---|---|---|
| N0 spec apply (Lead) | Q4; Q3 for m9, m24, m27, m28 | 1b section 3 spec files, FACTORY.md, craft-pages.yaml | text |
| N1 reader | -- | host_adapter transcript.go (new), profile field, claude-code/codex `transcript` | 420 |
| N3 price | -- | dashboard price.go, testdata price_cases.json, knowledge-keys.yaml (Q6), mechanisms.json (package row) | 220 |
| N7a views counter | -- | size_ratchet.py, test_budgets.py | Py 25 |
| N7b rate ship | N3 | price.py ship, factory/data/rates.yaml, ci-jobs.json, mechanisms.json row | Py 60 |
| N2b launch tokens (Q2 a) | N1 | launch.go usage, journal.go `tokens`, run.go | 60 |
| N1b probe point | N1, road-safety N4 | adapter.go probe, hook-points.yaml | 60 |
| N2 capture | N1, N2b, N3 | dashboard capture.go, journal.go reader | 400 |
| N4 page | N0 less m9, m24, m27, m28; N2, N3, N7a, N7b | page.go, cmd.go, main.go row, dashboard.yaml, knowledge keys.go `Value`, knowledge-keys.yaml, rows walk_test.go | 585 |
| N3b rate add | N4 | rate_add.go, cmd.go row | 80 |
| N5 serve | N3b (cmd.go) | serve.go, cmd.go row | 170 |
| N6 end build | N4, N5 (cmd.go) | end.go, cmd.go `page --end`, collect.go, free/save.go | 70 |
| NM one money road (Q3 b) | her word; N2b, N2, N3 | journal.go, free/run.go, free/state.go | 120 |
| N8 witness (Lead) | all, N7b | measure/runs notes | -- |

**N0 SPEC APPLY** (executor: the Lead). owns: the seven spec files of 1b section 3 (frame, part2, part2b, part3, part3b, part4b-2, part10), `forge/FACTORY.md`, `factory/data/craft-pages.yaml` (m34). Delivers: pairs m1-m36 of part A as written; m9, m24, m27, m28 ("no money ... outside `<work_root>/dashboard/`") only after Q3 is ruled, worded as her word rules (review F1: today's code contradicts them). DoD: each OLD `grep -cF` 1 before, its NEW 1 after; then each 1a OLD (1a part A) still 1, listed; `words.py` on FACTORY.md, `refs.py`, the craft-pages index check pass. test: none -- text; witness: those outputs. red-before: n/a (text). project differs / free agent: as in each pair's text.

**N1 TRANSCRIPT READER** (C4-5, C4-9 READ). owns: `factory/tools/host_adapter/transcript.go` (new: `Transcripts(s, session)`, `ReadTranscript(path, form)`), `transcript_test.go` (new), `testdata/transcripts/` (new), `adapter.go` (profile field `Transcript` only), `factory/data/hosts/claude-code.yaml` (row `transcript`: `place`, `children`, `form`, from `measure/runs/20261213-transcript-usage-read/notes.md`), `codex.yaml` (`transcript: "unknown: no rollout read (N8)"`). estimate: 420.
- test (`transcript_test.go`, one table): 1b N1's read table verbatim (claude-code 35-request shape, 5m/1h split, duplicates keep the largest `out`, tie keeps the earlier, `<synthetic>` skipped, server-tool count, child with `meta.json` spawn and `spawnDepth` 2; missing `cache_write_1h` -> `unknown`; total only -> `cache_write_total`; non-neutral tier, geo, iterations -> `incomplete: <field>=<value>`; form `unknown`; counts 10^13, negative, string -> `unknown`; torn last line; a 17 MB and a non-UTF-8 line -> `unread lines: 2`) | AR-27, success 5, 6.
- test: `Transcripts` {id `../x` refused; a symlink out of the place refused; `printed:r-<hex>` in `factory free start`'s tool result found once -> that file; in two files -> `ambiguous: 2`; echoed in another command's tool result -> no match; none -> `session not found`; `printed:e-<hex>` in `factory collect path`'s stderr -> found; `printed:` plus a refused char -> refused} | RULES Identity, P13.
- red-before: the `cache_write_1h` row on a mutant that defaults a missing kind to 0; the `printed:` row on a mutant matching the id in any tool result.
- edges: row absent (older profile) -> `unknown: not in profile`, loads; path outside the place -> refused, named.
- DoD: `go test ./tools/host_adapter/`; `factory rows walk --pilot` green (profiles walk through `CheckProfile`); C1-2 counter; the AR-5 and reader Greps of section 1.
- project differs: place, form, children -> the harness's profile; unknown -> `unmeasured`. free agent: no -- reads files after the fact, 0 tokens.

**N1b PROBE POINT `transcript`** (C4-13 m17, m18). owns: `factory/tools/host_adapter/adapter.go` (probe: point `transcript` after launch (a)), `adapter_test.go` rows, `factory/data/hook-points.yaml` (row `transcript`, `floor: unmeasured`, the field the `usage` row writes; `HookPoint` has no `fallback`, re-review t-10568LOQ R3). After N1 and the road-safety draft's N4 (Q7). estimate: 60.
- test: fixture -> PROVED; no usage record -> UNPROVEN `why: no usage record`; children `unknown` -> PROVED `children: unmeasured`; the child's `session_id_from` value equal to `launch.result.session` -> proved | C4-13 K13.
- red-before: on base the receipt holds no `transcript` point.
- DoD: `go test ./tools/host_adapter/`; `factory rows walk --pilot` green.
- project differs: an assembled profile's rows stay UNPROVEN until probed. free agent: no -- one probe launch on her grant, at install.

**N2b LAUNCH TOKENS** (fork Q2 (a); the free analog of m6). owns: `factory/tools/host_adapter/launch.go` (`ResultFields.Usage`: kind -> result-line key path, or one `unknown: <tried>` string, decoded as N1's `transcript` row is; `Result.Tokens`), `launch_test.go` rows, `claude-code.yaml` (`launch.result.usage`), `codex.yaml` (`launch.result.usage: "unknown: no result usage read (N8)"`), `factory/tools/journal/journal.go` (`stage_session` optional `tokens` {in, out, cache_read, cache_write, cache_write_1h}, each an integer 0..10^12; `safeStageSession`), `journal_test.go` rows, `factory/tools/free/run.go` (row `sr` and `sessionEvent` carry tokens), `run_test.go` rows; plus one line reader (review t-10575LOQ F2, fix the class): `launch.go::readLine` and N1's `transcript.go::readCappedLine` become one capped line reader in `host_adapter`, both callers on it, its rows in `launch_test.go`. estimate: 60.
- test: a result line with usage -> the event's `tokens` equal per kind; a kind missing -> absent, never 0; 10^13 -> absent; killed launch -> no `tokens`; resumed launches -> each event its own result's counts; a profile whose `usage` is `unknown: <tried>` -> no `tokens`, and the reconciliation reads `second sum: not measured: <tried>`; Spend's existing cases (`1.3`, `unknown (0 of 2 known)`, `unknown (4 of 5 known)`) unchanged | P18, AR-28, m1, m3.
- red-before: a raw `stage_session` line holding `tokens`, written into the fixture journal, is skipped on base (`DecodeJSON` strict: `request journal: invalid line <n> skipped`, its cost absent from `Spend`); after N2b the line reads, its tokens back per kind.
- edges: the claude-code `usage` key names are `estimate, not verified` until the Lead runs the profile's own argv (`claude -p --output-format stream-json --verbose --strict-mcp-config --permission-mode acceptEdits "ok"`, `claude-code.yaml` `launch.argv`) and reads the `"type":"result"` line's `usage` keys (N8 records them); an older binary reading a newer line refuses the field and skips the line (part A section 0 item 7), so downgrade is not supported, named in the report.
- DoD: `go test ./tools/host_adapter/ ./tools/journal/ ./tools/free/`.
- project differs: usage keys -> profile; none -> `unknown: <tried>`, read as `second sum: not measured: <tried>`. free agent: no -- reads the result line the launch already returns.

**N2 CAPTURE** (C4-6). owns: `factory/tools/dashboard/capture.go` (new), `capture_test.go` (new), `reconcile_test.go` (new), `factory/tools/journal/journal.go` (one exported reader `Accounting(s)`, built on the journal's own projection: per request its current ticket (last wins) from `commands.go::projectRequests` as `journal.go::current` reads it, start and end events, `stage_session` events with the per-session best cost by `bestCosts`, unmatched `path_end`s, invalid line numbers; no second projection, no second max rule), `journal_test.go` row. After N3 (never the package's first file). estimate: 400.
- test (`capture_test.go`, ONE world, one table): {caller session C: launched request R1 on QA-1 (`free_start`, wait turns, the runner's `path_end` mid-turn, a final reply in that turn); stage sessions L1 and L2, L2 resuming L1's session (two events, one session); one killed launch; led request R2 on QA-1 in C later (harness subagent per brief, a nested child, `factory collect path` end, then in the same user turn R3's `free_start`); R3 assigned `LOCAL-1`, refiled to QA-1 after its `path_end`; a parallel session P on QA-2 interleaved; a printed session found once, with no found end; the same id echoed in another tool's output; a resumed copy repeating 20 keys; a file grown between two builds} -> QA-1 holds R1, R2, R3, `no ticket` 0, R1's final reply on its `tail after end` sub-line and R2's tail ended by R3's `free_start` | success 1, Q1 REACH-FORWARD; L1, L2 whole under R1, each record's stage from its session's next event | section 3; the killed launch `unmeasured: launch killed, session not named`, its duration shown | L-503LOQ; R3 moved, nothing copied | S3, S4; P only on QA-2 | S2; the printed session labelled from its found file, `end unknown: no session id` | 1b r1 F2; `copied history: 20`, label unmoved | 1b N1 (d); second build larger, each equal to a hand count to its last completed request, `open, until <t>` | success 6; (a) request rows + `no ticket` = by agent = by session, one request recounted by hand | P18.
- test (`reconcile_test.go`, by Q2): (a) transcript sum equal to the event's `tokens` -> `agree`; differs in `cache_write_1h` -> tokens and money `from .. to ..` with the finding; no `tokens` -> `second sum: not measured`; one session named by two events (L1/L2) -> `second sum: not measured: resumed session`; profile usage source `transcript` -> `second sum: not independent`; a gap equal to the children's sum -> named so | success 3b, P18, section 3.
- red-before: no dashboard capture on base; the P row is red on a mutant that labels by the last bound across sessions (a time join); the tail row is red on a mutant without REACH-FORWARD (R1's final reply under `no ticket`).
- edges: no journal -> `no request journal`; an invalid line -> named by number on the warnings line, its figures `unmeasured`; 100k lines -> streamed; a child file absent while spawned -> `child: unmeasured: file absent`; a session in two requests -> `ambiguous`.
- DoD: `go test ./tools/dashboard/ ./tools/journal/`; `factory rows walk --pilot` green; the section 1 Greps: reader, AR-5, and the capture read check (Grep `capture*.go` non-test for `\bos\.|ReadFile|ReadDir|\.Open\(|WalkDir|Glob\(` = 0, control over `host_adapter/transcript.go` > 0).
- project differs: tickets in her form (as stored); sessions and places by profile. free agent: no -- code reads after the fact.

**N3 PRICE** (C4-6; the first file of `factory/tools/dashboard`, so it carries the package's rows). owns: `factory/tools/dashboard/price.go` (new: reader of `factory/data/rates.yaml` and of `<work_root>/dashboard/rates.yaml`; `bucket`, `pick`, `compute` as `measure/tools/price.py`; the SUM RULE), `price_test.go` (new), `factory/tools/dashboard/testdata/price_cases.json` (new; also read by N7b), `factory/data/knowledge-keys.yaml` (Q6: `marathon_minutes` reader `dashboard` -> `factory_tab`, pending `L-440AMX phase 3`; the `dashboard` pending mark dropped), `forge/mechanisms.json` (row `factory/tools/dashboard`, as the `factory/tools/journal` row's fields). After: -- . estimate: 220.
- test: 1b N3's `price_cases.json` cases verbatim (Opus 5.5 5m vs 1h; Haiku 5.5 at 100,000 and 100,001 prompt tokens; speed `fast` with no row; a server-tool count; an unknown model in a mix; mixed currency; no split with `cache_write_total`; a non-neutral request; a project row for Haiku replacing both list rows whatever its date), each equal to `price.py::compute` or the SUM RULE summed by hand; plus three bucket rows (the Lead's ruling on review t-10574LOQ F3): a token kind with no rate -> `unknown`, never 0; two dated rows of one model -> the latest at or before `at`; a model with two tiers -> the `> prompt_over` boundary on both | 1b r1 F8, success 7, AR-28.
- red-before: the Opus 5m-vs-1h case on a four-kind price (no `cache_write_1h`); the rows red: base plus `price.go` alone -> `factory rows walk --pilot` exit 1 `reader "dashboard" is built; drop its pending mark` (review t-10566LOQ F2 witness).
- edges: list absent or unreadable -> `unmeasured: no rate list`, tokens shown; correction unreadable -> named, the list alone.
- DoD: `go test ./tools/dashboard/`; with `price.go` present, `factory rows walk --pilot` exit 0 and `python -B forge/tools/size_ratchet.py` green (`GO_ROOTS` counts the new dir); the cases green on both sides once N7b lands.
- project differs: currency and her rate -> correction row; a mix -> per currency. free agent: no.

**N4 PAGE** (C4-6, L-10). owns: `factory/tools/dashboard/page.go` (`place`, page build, `html/template`; the caller of N3's `Load` opens the package and work roots once as `*os.Root`, so a linked `dashboard/` folder is refused, re-review t-10576LOQ N3), `cmd.go` (verb table, `page`), `page_test.go`, `factory/cmd/factory/main.go` (row `dashboard`, wrapped by `operatorProject`, never an `InLaunch()` refusal: the detached `page --end` child inherits FACTORY_STORY, R2), `factory/data/dashboard.yaml` (written in JSON syntax `{"rows": [{"id": ...}]}` like gate-rules.yaml: size_ratchet's `view:` counter reads it with json, N7a t-10570LOQ, else exit 2; each id a `view:<id>` item needing its `forge/mechanisms.json` row; view rows: summary, by ticket, by agent and launch, by model, by day, token composition, top tools, human wait, warnings; `labels.en`; data rows `active_gap_s` 120, `human_wait_cap_s` 1800, `line_cap_bytes` 16777216, `end_build_cap_s` 60, `serve_idle_s` 3600), `factory/data/knowledge-keys.yaml` (`doc_language` readers + `dashboard`, m23), `factory/tools/knowledge/keys.go` (exported `Value(s, key) (value string, set bool, err error)`: the project value through `selectValues`, else the row's `default` with `set` false so the caller names `absent_means`; beside `renderValue`, no second read of the store), `knowledge_test.go` rows, `factory/tools/rows/walk_test.go` (`walkRoot` builds `dashboard`), `forge/mechanisms.json` (rows `factory/data/dashboard.yaml` and each `view:<id>`). estimate: 585.
- Delivers: 1b N4 Delivers, minus stage rows and turns (section 2). The launch rows show request, stage, session, transcript sums, harness `duration_s` and the second sum (Q2). A request's REACH-FORWARD tail is its own sub-line (part A section 3). The page head shows its build time (`built <t>`).
- test: page fixture -> every view present; a tool name `<script>x</script>` and a model id with `"` rendered as text; no `src=`/`href=` to another host; the currency sign on the page; on a fixture work root, after `page`, `page --end` and `place`, no file outside `<work_root>/dashboard/` is created or changed, and the key-and-sign grep (case-insensitive) finds nothing in what changed; the report names L-516LOQ for the two journal files that already hold `cost` (the whole-folder grep is not N4's: r3, R1); `place` twice -> one `.gitignore`; a deleted `.gitignore` not re-created | success 7, F7, rule 13.
- test: `doc_language: ru` -> English labels and one line naming it; `en` -> no line; absent -> English and the row's `absent_means` | axis 10. `Value`: a set value -> it, `set` true; absent -> the default, `set` false; an unknown key -> error, as `get` refuses it.
- red-before: on base `factory dashboard page` -> usage, exit 2; on base plus the `doc_language` reader edit alone, `go test ./tools/rows/ -run TestWalkStory$` fails `unknown reader "dashboard"` (review t-10566LOQ F3 witness).
- edges: `<work_root>/dashboard/` unwritable -> `dashboard: not built: <why>`, exit 1, door "free the folder or set `work_root`"; MyBooks-size run under 2 s (N8).
- DoD: `go test ./tools/dashboard/ ./tools/knowledge/ ./tools/rows/ ./cmd/factory/`; `factory rows walk --pilot` green; size_ratchet green (after N7a); manual look at widths 1160 and 390 beside the old snapshots (success 9).
- project differs: label language, VCS, place as section 1. free agent: no -- a person's command.

**N3b RATE ADD** (C4-6). owns: `factory/tools/dashboard/rate_add.go`, `rate_add_test.go`, `cmd.go` (row `rate add`). estimate: 80.
- test: valid -> appended (rows in `measure/rates.yaml` form plus `basis: project`); a row `row_why` refuses -> refused naming the field, nothing written; a launch env, read as `local.LaunchField() != ""` (not `InLaunch()`: a nonblank FACTORY_STORY alone is a free ticket, F-f) -> refused, door "run it in your terminal"; fresh work root -> `.gitignore` present, a fixture repo's `git status --porcelain` empty | AR-14, P15.
- red-before: on base `dashboard rate add` is an unknown verb.
- DoD: `go test ./tools/dashboard/`. project differs: her rate and currency. free agent: no.

**N5 SERVE**. owns: `factory/tools/dashboard/serve.go`, `serve_test.go`, `cmd.go` (row `serve`). estimate: 170. Delivers and edges: 1b N5 verbatim (127.0.0.1 only, port 0, per-run token, Host/Origin checks, `busy`, CSP, idle exit, the "Refresh is off here" line naming `factory dashboard serve`).
- test: 1b N5 verbatim (refresh with the token changes the numbers without a restart; wrong `Host`, foreign `Origin`, no token, GET `/refresh`, `/../x` refused, no build; two refreshes -> one build, one `busy`; the snapshot as a file -> the line) | success 8, rule 13.
- red-before: on base `dashboard serve` is unknown. DoD: `go test ./tools/dashboard/`.
- project differs: port -> `--port`; remote -> `ssh -L` named. free agent: no -- refused under a launch env, read as `local.LaunchField() != ""` (R2).

**N6 END BUILD** (C4-9 m22, today's path_end writers; Q8 (a)). owns: `factory/tools/dashboard/end.go` (`EndBuild(s)`: in a launch env nothing, the launch env read as `local.LaunchField() != ""`, never `InLaunch()`, whose FACTORY_STORY reading would skip a session that names its ticket and the runner that inherits it (R2); else starts this executable's `dashboard page --end`, cwd the project, output to `<work_root>/dashboard/build.log`, released at once, the start idiom of `free.go::spawn`; prints nothing and returns nothing the caller waits on; a start error goes to `build-error.txt` through `place`), `end_test.go`, `cmd.go` (`page --end`: the build under `end_build_cap_s`; over the cap or on error the previous page is kept and `build-error.txt` written; the page is written by rename), `factory/tools/collect/collect.go` (`finish`: after a recorded path end), `collect_test.go` row, `factory/tools/free/save.go` (`pathLine`, `closeAnswer`, `closeEnded`: after `PathEnd` returned an id), `save_test.go` rows. estimate: 70.
- test: `factory collect path` stdout and exit byte-equal with the build on and off; the start is a package var the test replaces with a child that sleeps 2 s: the writer returns in under 0.5 s; `page --end` over the cap -> the previous page kept, `build-error.txt` written, and the next `factory dashboard page` (no cap) shows its line on the warnings line; launch env (`LaunchField` set) -> no start; `FACTORY_STORY=QA-1` with no launch field -> one start; the runner's save, `free next`'s save and `free resume`'s stop (`closeEnded`) -> one start after their `path_end`, none when `PathEnd` wrote nothing | RULES Contracts, W-559AMX.
- red-before: on base no page exists after `collect path`; the `closeEnded` row starts nothing on base.
- edges: a history whose full build exceeds `end_build_cap_s` -> every end build cut; the page keeps its `built <t>` head, `build-error.txt` names the cap, the door is `factory dashboard page` or `serve` (no cap); N8 records the build wall on MyBooks. Two end builds at once (parallel sessions) -> rename, last wins. Windows: the same `exec.Cmd.Start` and `Process.Release` as `spawn` (go-windows CI).
- DoD: `go test ./tools/dashboard/ ./tools/collect/ ./tools/free/`.
- project differs: none read. free agent: no wait -- a detached start after a path end, 0 tokens; N8 measures the wall at `done` and at `collect path`.

**N7a VIEW COUNTER** (B16 residual; before N4; a forge tool, no factory file). owns: `forge/tools/size_ratchet.py` (`view:<id>` items from `dashboard.yaml` rows as `gate:` ids, replacing its refusal), `forge/tests/test_budgets.py` rows. estimate: Py 25.
- test: a tree with `dashboard.yaml` of 9 rows -> 9 `view:` items, each needing its mechanisms row (old refusal row replaced) | B16.
- red-before: today's `size_ratchet.py::items` refusal "view rows not counted". DoD: narrow pytest of `test_budgets.py`.

**N7b RATE SHIP** (D-40, Python). After N3 (its test reads N3's `price_cases.json`; mechanisms.json after N3's row). owns: `measure/tools/price.py` (`ship [--check]`, the one writer of `factory/data/rates.yaml` as `{"rows": [...]}`; `add-rate` calls `ship`), `factory/data/rates.yaml` (generated), `forge/ci-jobs.json` (job `rates` adds `&& python -B measure/tools/price.py ship --check`), `forge/mechanisms.json` (row `factory/data/rates.yaml`), `forge/tests/test_score.py` rows; the case form carries `extra` (rows appended to the list) and a per-case `at`, which the Python side applies; `ship` writes the top-level key `rows` only, since `local.DecodeJSON` refuses any other key (re-review t-10576LOQ N4). estimate: Py 60.
- test: `ship --check` red when one rate differs, green after `ship`; `add-rate` then `--check` green; N3's per-bucket cases priced by `compute` equal to N3's expected figures | one road for price rules.
- red-before: on base `price.py ship` is an unknown subcommand. DoD: narrow pytest of `test_score.py`.
- project differs: the list rows are the package's (list prices, USD); her rate or currency is her correction row (`dashboard rate add`, N3b), never `rates.yaml`; a model with no list row -> `unmeasured: no rate`. free agent: no -- a package-time forge command, 0 tokens; no agent reads a rate.

**NM ONE MONEY ROAD** (Q3 (b); dispatched on her word, L-516LOQ; not dispatched on (a) or (c)). owns: `factory/tools/journal/journal.go` (`stage_session` written with `tokens` and no `cost`; `Spend` returns per-kind token sums), `journal_test.go`, `factory/tools/free/run.go` (row `sr`, `sessionEvent`: no `cost`), `run_test.go`, `factory/tools/free/state.go` (`free status` prices the tokens at display through N3's `dashboard` price), `state_test.go`. estimate: 120.
- test: a launch -> `stage_session` and `sr` hold `tokens`, no `cost`; `free status` prints the list price from tokens, `unmeasured: no rate list` without a list; a killed launch -> `unknown`; an old line with `cost` read and never shown; NM's own whole-folder money grep over `requests/` and `free/`, no exemption, green (under (b) this grep is NM's row, not N4's: r3, R1) | W-561AMX, P18.
- red-before: on base a launch writes `cost` into both files (the money grep row red).
- edges: old lines keep their `cost` on disk (removing it from her history is her call, named in the report); `journal` never imports `dashboard` (a cycle), so pricing is `free`'s; N2's harness-cost column reads `not recorded` for new lines.
- DoD: `go test ./tools/journal/ ./tools/free/`. project differs: her rate -> correction row through N3. free agent: no.

**N8 WITNESS** (the Lead's pass). owns: `measure/runs/<date>-dashboard-free-pass/notes.md`. First: one Codex rollout read (place, form, children, session id), written to `codex.yaml` through N1's row or kept `unknown`. On MyBooks: one launched and one led free request about one ticket, one more with no number. Success 1 (request part), 3a, 3b, 4, 5, 6, 7, 8, 9, each with figure and carrier. Live checks, each `estimate, not verified` until read: the runner's `path_end.session` equals the caller's; whether a launch's result `usage` and `total_cost_usd` cover its subagents; a subagent's session value equals the parent's; a resumed and a compacted session read; a resumed launch's result `usage` cumulative or per launch (section 3, F8); the `usage` keys of the result line of the profile's own argv (N2b). Also: `git check-ignore -v` on `.light-factory/requests/journal.jsonl`, `.light-factory/free/<id>/stages.jsonl` and `.light-factory/dashboard/index.html` (review F1); the wall added at the runner's `done` and at `collect path` (Q8); the full end-build wall and the REACH-FORWARD tail's share of its request. DoD: notes.md, each line with figure and carrier.

**Deferred (named nodes, executor: the story-flow build, W-656LOQ/W-657LOQ):** N6s STORY PRODUCERS: 1b N6 m21 (`exit_check` line), m35 (`story_start`), m36 (`caller_session`), the `exit_check` and `story_start` journal kinds, 1b N6's first two tests verbatim; owns as 1b N6. N2s STORY WORLD: 1b N2's story A, story B, flow from a free request, JOINED spans, 1b N2 test verbatim. N9 EXPORT (Q5): `dashboard --all --out` `requests` rows and `price.py --run --requests`, 1b N7's second test verbatim; owns `factory/tools/dashboard/out.go`, `price.py` (`--run --requests`).

## 5. Edges: 1b's limits and unknowns, kept or dropped

| edge (1b section 5) | here | node |
|---|---|---|
| unknown usage form or field | kept | N1, N2 |
| unknown rate, speed, server tool | kept | N3 |
| price-neutral fields not neutral | kept | N1, N3 |
| unread lines | kept | N1, N2 |
| 5m/1h, speed, prompt tier | kept | N1, N3 |
| no profile session id | kept; printed ids of `free start`, `collect path`; a runner/`next`/`resume` `path_end` -> `end unknown` | N1, N2 |
| resumed or compacted session | kept; compaction live in N8; second sum `not measured: resumed session` | N2, N8 |
| subagent bound | kept | N2, N8 |
| launch's own exit lines | dropped -- no exit lines on the free road (story) | -- |
| harness figure from the transcript | kept, `second sum: not independent` | N2 |
| Codex | kept, `unmeasured` until N8; `usage` `unknown: <tried>` | N1, N2b, N8 |
| children files absent | kept | N2 |
| mid-work build | kept | N1, N2 |
| serve remote or as a file | kept | N5 |
| outside input: port, transcript, correction | kept | N5, N1, N3b |
| money leaving the work folder | N4: the dashboard writes nothing outside its place; the two journal files as Q3 rules (her word, L-516LOQ): NM (b), N0's pair (a) or the ignore node (c); the `--out` and C4-7 copy dropped with Q5 (nothing exported) | N4; NM or N0 or ignore node |
| the folder born by any node | kept, `dashboard.place` alone | N3b, N4, N5, N6 |
| install with no ignore row | kept (the folder's own `.gitignore`) | N4 |
| journal session id forged | kept, plus `killed:` | N1, N2 |
| parallel sessions | kept | N2 |
| new: killed launch | `unmeasured: launch killed, session not named`, duration shown | N2 |
| new: one session in two launches | split at its own events' `at`; records after the last -> `stage open` | N2 |
| new: `path_end` mid-turn by the runner | REACH-FORWARD, tail sub-line (Q1) | N2, N4 |
| new: `path_end` by `free resume` (stop, `without` at the last stage) | an end bound like the others; one end build | N2, N6 |
| new: end build over its cap as history grows | stale page with `built <t>`, `build-error.txt`, door `factory dashboard page` | N6, N8 |
| new: a newer journal line read by an older binary | skipped; downgrade unsupported, named | N2b |

Limits kept as data rows or constants: `line_cap_bytes` 16,777,216; `active_gap_s` 120; `human_wait_cap_s` 1800; `end_build_cap_s` 60 (no one waits on it, Q8); `serve_idle_s` 3600; `MAX_TOKENS` 10^12. Unknowns kept `estimate, not verified`: the prompt-tier token sum, children inside the harness figure, compaction, Codex, the result `usage` keys and whether they are cumulative on resume, the full build's wall on a grown history (N8).

## 6. Checks added: owner and class

| check | owner | class |
|---|---|---|
| unknown field/form/killed -> `unknown`/`unmeasured` | data (code) | presence |
| price-neutral fields -> `incomplete` | data | presence |
| dedupe by request key | data | shape |
| request labels from journal bounds; REACH-FORWARD tail shown apart | data | xref |
| launched session's stage from its `stage_session` events | data | xref |
| which ticket a free request is about | judgment (agent, 1a; her words correct it: intent) | judgment (P27) |
| reconciliation (a), (b); resumed session not measured | data | xref |
| price per request; `ship --check` equality | data | xref |
| session id charset, path inside the place | data | safety (P13) |
| serve Host, Origin, token | data | safety (P13) |
| money keys outside the place (Q3) | data (rule: her word) | presence |
| folder born with its `.gitignore` | data | presence |
| `tokens` per kind on `stage_session` (Q2) | data | shape |
| `view:<id>` counted | data | presence |
| first package file with its pending-reader and mechanisms rows | data | xref |
| capture reads only through the journal and host_adapter readers | data | xref |

## 7. Readers

Lead's line quoted: `dispatch.py context --all --owns forge/specs/20261213-dashboard-cost-capture-spec.md | 0 outside owns` -- answered: this draft touches no file the base spec's readers hold; the touched files of the nodes follow. The Lead runs `dispatch.py context` on each node's owns at dispatch.
- `host_adapter/adapter.go` (profile field, probe): `rows/package.go::walkProfiles` through `CheckProfile` (unchanged), `cmd/factory/project.go` `Session` (unchanged), `free` `Confirmed`/`Subagents` (unchanged). Also changed by the road-safety draft N1, N3, N4 and L-463PGG: shared, Q7.
- `host_adapter/launch.go`: `free/run.go` (changes in N2b), the hello `Call` (unchanged).
- `claude-code.yaml`, `codex.yaml`: `host_adapter` load, the rows walk, tests naming the path (`adapter_test`, `launch_test`, free `next_test`, `run_test`, `stub_test`): unchanged (struct field lands in the same commit). Road-safety N1, N3 change other keys: shared, Q7.
- `hook-points.yaml`: `host_adapter` (`hookFile`), `rows/package.go`, mechanisms row: unchanged; road-safety N1 adds rows: shared, N1b after.
- `journal/journal.go`: callers `free` (Start, StageSession, Spend, PathEnd, Ended, Requests), `collect` (PathEnd, ResolveTicket), `cmd/factory` (Run), tests: unchanged (N2 adds a reader on `projectRequests`; N2b adds an optional field Spend ignores; NM changes `Spend` and the writer, on her word). Road-safety N1 exports `OpenRequest`: shared, Q7.
- `free/run.go`, `free/save.go`, `collect/collect.go`: their tests (rows added N2b, N6); stdout of `collect path` unchanged (N6 test). `save.go::closeEnded`: caller `free.go::answerAt` (from `resume`, unchanged), `save_test.go` (row added N6).
- `free/state.go` (NM only): `free status` output and `state_test.go` (changes in NM, on her word).
- `free.go::spawn`: unchanged; `EndBuild` copies its start idiom (Q8), named in N6's report.
- `cmd/factory/main.go`: `verbs_test.go` (verb list: changes, N4 row); road-safety N1 adds `hook`: shared.
- `knowledge-keys.yaml`: `knowledge/keys.go`, `rows/walk_data.go` (pending readers: changes, N3 Q6, N4), mechanisms row: unchanged; road-safety N3 removes `hook_registration`, its N6 changes `guidance`: shared.
- `knowledge/keys.go` (`Value` added, N4): callers of the package (`free` brief/save/ask, `cmd/factory/project.go`, `host_adapter` applicable golden, `knowledge/cli.go` `get`): unchanged, an added function on `selectValues`. Road-safety N1 (`SecretPatterns`) and N6 (`fenced`, `index`, `Rows`) own `knowledge.go`, not `keys.go`: file-disjoint; the project-knowledge spec 20261218 owned `keys.go` (its dispatch state not read: `estimate, not verified`).
- `rows/walk_test.go::walkRoot` (N4): read by `TestWalkStory` and the walk cases of the same file: changes in N4 (one name added).
- `forge/tools/size_ratchet.py::items` (`GO_ROOTS` reads every Go dir under `factory/tools/` as an item): unchanged code; the `factory/tools/dashboard` item meets its mechanisms row in N3; `VIEWS` changes in N7a.
- `factory/data/dashboard.yaml` (new): size_ratchet `VIEWS` (changes, N7a), `test_budgets.py` (N7a), mechanisms (N4).
- `factory/tools/dashboard/cmd.go` `page --end` (N6): its one caller is `EndBuild`'s argv.
- `factory/data/rates.yaml` (new): size_ratchet MECH glob -> mechanisms row (N7b); reader N3; writer `price.py ship`. `measure/rates.yaml` readers (`band.py`, `test_band.py`, `test_score.py`): unchanged.
- `measure/tools/price.py`: 1b part A list (ci-jobs, mechanisms, test_band, test_score, test_seeded, band.py, journal.py, arm.py): unchanged (a new subcommand only).
- `forge/tools/size_ratchet.py`: ci-jobs, `test_budgets.py` (changes N7a).
- N0's spec files, FACTORY.md, craft-pages.yaml: 1b part A section 7, each line as answered there.
- `forge/mechanisms.json`: size_ratchet, test_budgets: rows added (N3, N7b, N4, serial).

Grep list (`forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`; forge/archive also left out):
- `stage_session|StageSession|journal\.Spend|requests/journal|session_id_from|(?i:dashboard)|rates\.yaml|hook-points|knowledge-keys`: factory/ 104 in 23 files; forge/ 26 in 8 (COORDINATOR.md, FACTORY.md, mechanisms.json, test_band.py, test_budgets.py, test_score.py, band.py, size_ratchet.py); measure/tools 2 (price.py); .claude 1 (builder.md, mechanisms rule: unchanged); .github: 0 for a wider pattern, control `go|python` 16.
- `data/hosts|claude-code\.yaml|codex\.yaml` over forge tools/tests/hooks, forge root files, measure/tools, factory Go, .claude, CLAUDE.md: 14 in 7 files, all factory.
- `requests/journal` over factory non-test: 2, both `journal.go`. `stage_session|"cost"|requests/journal|journal\.jsonl` over forge tools/tests/hooks and measure/tools: 13 (test_budgets `cost` = mechanisms cost; test_score and price.py `journal.jsonl` = the story journal): unchanged.
- `collect path|free start` over forge tools/tests/hooks and measure/tools: 0; control `free` in measure/tools: arm.py 16.
- r2: `closeEnded|walkRoot|GO_ROOTS|renderValue|selectValues|end_build_cap` over the repo less forge/specs, forge/archive, logs: 15 in 7 files (free.go 1, save.go 3, knowledge cli.go 1, keys.go 3, knowledge.go 1, walk_test.go 3, size_ratchet.py 3), each answered above.
Blind spots: transitive -- `free status` prints `journal.Spend` (unchanged by N2b; NM changes it). Built name -- `dashboard` package flips a pending reader (Q6, now in N3); `view:<id>` built in N7a; the first Go file of a package is an item of `GO_ROOTS` and a reader for `walkPending` (both in N3). Pinned value -- `end_build_cap_s` 5 -> 60 (a new row, no reader before N4). Short stem -- `dashboard`: Go in factory 0 (fact line), data 2 (knowledge-keys). Prose out of scope -- plans, reviews, drafts: records. Base -- `base is origin/main`: no (review t-10566LOQ: forge-only divergence), not load-bearing.

## 8. Forks and small choices closed

In part A (moved in r2 for this part's 40,000-byte cap): Q1-Q8, Q8 new.

## 9. Trail

Read whole: the brief; scout t-10558LOQ; 1b parts A and B; seams; plan v5; `factory/RULES.md`; `journal/journal.go`; `cmd/factory/main.go`. Read in part: `free/run.go` (call, killedLaunch, owed, writeOwed, sessionEvent); `free/free.go` (Usage, start, startLocked, launched, spawn); `free/state.go` (writeRow, appendRow, view, timing); `free/save.go` (by Grep: PathEnd sites, closeAnswer); `next.go` (stage_start, `r.stages` by Grep); `host_adapter/launch.go` (ResultFields, Launch, Result, CallCancel, results); `adapter.go` (profile, Session, SessionForProfile); `journal/commands.go` (OpenTickets..printRequests); `collect/collect.go` (finish); `rows/walk_data.go` (walkReaders, walkPending, readerFile); `rows/package.go` (walkProfiles); `local/json.go` (DecodeJSON); `assignments.yaml` (`part_ticket`); `knowledge-keys.yaml` (rows 21, 22, pending); `claude-code.yaml`, `codex.yaml` (session, result keys); `size_ratchet.py` (VIEWS refusal); `price.py` (defs); frame section 1 axes (Grep); `forge/worklist.yaml` rows L-440AMX, L-476LOQ, L-463PGG, L-451PGG; `owner-words.yaml` W-656LOQ, W-657LOQ; road-safety draft N1, N3, N4 owns; free-request-quality Q6 owns; `critic.md` readers line; `dispatch.py` READER_ROOTS, RECORDS.
r2 read: brief `pk-1/d72.brief.md`; plan review t-10566LOQ whole; both draft parts whole; `rows/walk_test.go` (walkRoot, build, case "pending and built"); `rows/walk_data.go::walkPending`; `size_ratchet.py::items` and `GO_ROOTS`; `ci-jobs.json` row `size`; `cmd/factory/rows.go` (`walk --pilot`); `free/save.go` (storyOf, closeEnded, closeAnswer); `free/free.go` (spawn, `resume` verb, answerAt -> closeEnded by Grep); `free/run.go::stages` (saveOnce then `done`); `journal/commands.go::projectRequests`; `journal.go` (bestCosts, current, PathEnd head, the invalid-line message); `knowledge` exported functions (Grep), `cli.go::runGet`, `keys.go::renderValue`; `claude-code.yaml` whole; mechanisms row `factory/tools/journal`; road-safety draft lines naming `knowledge`; 20261218 project-knowledge spec owns (Grep).
Facts added by me (read, not run): `writeRow` stamps `at`; `DecodeJSON` is strict; `spawn` inherits the environment and releases the child; `free start` prints `request <id> started`; `collect path` prints `path end <id>` on stderr; `free next` reaches the save that writes `path_end`; `free resume` reaches `closeEnded`; the runner appends `done` after `saveOnce`; `walkRoot` builds 10 named packages, no `dashboard`; road-safety N1 and N6 own `knowledge.go`, its N3 and N6 edit `knowledge-keys.yaml`; `knowledge` has no exported key reader, `get` reads by `renderValue` on `selectValues`; the profile argv is `-p --output-format stream-json --verbose ...`; no `factory/craft/host-profile.md`; no `turn_unit` in factory; no `factory/tests/`; the dashboard pending reader in knowledge-keys.yaml; 1b OLDs m1, m8, m22, m24 still hit once (Grep: part3b 3, frame 1).
Witnesses cited from the review (not rerun: no shell): `rows walk --pilot` exit 1 with `price.go` alone; `TestWalkStory` red with the `doc_language` reader edit; `git check-ignore` exit 1 on both money files.
Not run (no shell): go tests, the binary, git. Draft size: Grep count of `.{1000}` (multiline) per part, in the hand-back; the Lead runs `wc -c` on both parts.

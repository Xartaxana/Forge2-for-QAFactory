# Part B of: Free-request cut of spec 1b: transcript capture, the Cost tab, the page (L-440AMX phase 1v, free request only)

Part A (sections 0-3 and the Lead's rulings on the forks): `forge/specs/20261219-dashboard-free-cut-draft.md`. Split by the Lead at section 4, text unchanged.

## 4. Builder nodes

Estimates: nonblank Go product lines, tests apart, `estimate, not verified`; total about 2,010 (1b: 2,240). Every node's DoD also: the narrow Go test target only (`go test ./tools/<pkg>/`, CLAUDE.md); one verification run in the hand-back; the RULES sections walked; `project differs:` and `free agent:` in the report.

| node | after | owns (short) | est. |
|---|---|---|---|
| N0 spec apply (Lead) | Q4 | 1b section 3 spec files, FACTORY.md, craft-pages.yaml | text |
| N1 reader | -- | host_adapter transcript.go (new), profile field, claude-code/codex `transcript` | 420 |
| N3 price | -- | dashboard price.go, testdata price_cases.json | 220 |
| N7a views counter | -- | size_ratchet.py, test_budgets.py | Py |
| N7b rate ship | -- | price.py ship, factory/data/rates.yaml, ci-jobs.json | Py |
| N2b launch tokens (Q2 a) | N1 | launch.go usage, journal.go `tokens`, run.go | 50 |
| N1b probe point | N1, road-safety N4 | adapter.go probe, hook-points.yaml | 60 |
| N2 capture | N1, N2b | dashboard capture.go, journal.go reader | 400 |
| N4 page | N0, N2, N3, N7a | page.go, cmd.go, main.go row, dashboard.yaml | 560 |
| N3b rate add | N4 | rate_add.go, cmd.go row | 80 |
| N5 serve | N3b (cmd.go) | serve.go, cmd.go row | 170 |
| N6 end build | N4 | end.go, collect.go, free/save.go | 50 |
| N8 witness (Lead) | all, N7b | measure/runs notes | -- |

**N0 SPEC APPLY** (executor: the Lead). owns: the seven spec files of 1b section 3 (frame, part2, part2b, part3, part3b, part4b-2, part10), `forge/FACTORY.md`, `factory/data/craft-pages.yaml` (m34). Delivers: pairs m1-m36 of part A as written. DoD: each OLD `grep -cF` 1 before, its NEW 1 after; then each 1a OLD (1a part A) still 1, listed; `words.py` on FACTORY.md, `refs.py`, the craft-pages index check pass. test: none -- text; witness: those outputs. red-before: n/a (text). project differs / free agent: as in each pair's text.

**N1 TRANSCRIPT READER** (C4-5, C4-9 READ). owns: `factory/tools/host_adapter/transcript.go` (new: `Transcripts(s, session)`, `ReadTranscript(path, form)`), `transcript_test.go` (new), `testdata/transcripts/` (new), `adapter.go` (profile field `Transcript` only), `factory/data/hosts/claude-code.yaml` (row `transcript`: `place`, `children`, `form`, from `measure/runs/20261213-transcript-usage-read/notes.md`), `codex.yaml` (`transcript: "unknown: no rollout read (N8)"`). estimate: 420.
- test (`transcript_test.go`, one table): 1b N1's read table verbatim (claude-code 35-request shape, 5m/1h split, duplicates keep the largest `out`, tie keeps the earlier, `<synthetic>` skipped, server-tool count, child with `meta.json` spawn and `spawnDepth` 2; missing `cache_write_1h` -> `unknown`; total only -> `cache_write_total`; non-neutral tier, geo, iterations -> `incomplete: <field>=<value>`; form `unknown`; counts 10^13, negative, string -> `unknown`; torn last line; a 17 MB and a non-UTF-8 line -> `unread lines: 2`) | AR-27, success 5, 6.
- test: `Transcripts` {id `../x` refused; a symlink out of the place refused; `printed:r-<hex>` in `factory free start`'s tool result found once -> that file; in two files -> `ambiguous: 2`; echoed in another command's tool result -> no match; none -> `session not found`; `printed:e-<hex>` in `factory collect path`'s stderr -> found; `printed:` plus a refused char -> refused} | RULES Identity, P13.
- red-before: the `cache_write_1h` row on a mutant that defaults a missing kind to 0; the `printed:` row on a mutant matching the id in any tool result.
- edges: row absent (older profile) -> `unknown: not in profile`, loads; path outside the place -> refused, named.
- DoD: `go test ./tools/host_adapter/`; `factory rows` green (profiles walk through `CheckProfile`); C1-2 counter; the AR-5 and reader Greps of section 1.
- project differs: place, form, children -> the harness's profile; unknown -> `unmeasured`. free agent: no -- reads files after the fact, 0 tokens.

**N1b PROBE POINT `transcript`** (C4-13 m17, m18). owns: `factory/tools/host_adapter/adapter.go` (probe: point `transcript` after launch (a)), `adapter_test.go` rows, `factory/data/hook-points.yaml` (row `transcript`, `fallback: unmeasured`). After N1 and the road-safety draft's N4 (Q7). estimate: 60.
- test: fixture -> PROVED; no usage record -> UNPROVEN `why: no usage record`; children `unknown` -> PROVED `children: unmeasured`; the child's `session_id_from` value equal to `launch.result.session` -> proved | C4-13 K13.
- red-before: on base the receipt holds no `transcript` point.
- DoD: `go test ./tools/host_adapter/`; `factory rows` green.
- project differs: an assembled profile's rows stay UNPROVEN until probed. free agent: no -- one probe launch on her grant, at install.

**N2b LAUNCH TOKENS** (fork Q2 (a); the free analog of m6). owns: `factory/tools/host_adapter/launch.go` (`ResultFields.Usage`: kind -> result-line key path; `Result.Tokens`), `launch_test.go` rows, `claude-code.yaml` (`launch.result.usage`), `codex.yaml` (`usage: {}`), `factory/tools/journal/journal.go` (`stage_session` optional `tokens` {in, out, cache_read, cache_write, cache_write_1h}, each an integer 0..10^12; `safeStageSession`), `journal_test.go` rows, `factory/tools/free/run.go` (row `sr` and `sessionEvent` carry tokens), `run_test.go` rows. estimate: 50.
- test: a result line with usage -> the event's `tokens` equal per kind; a kind missing -> absent, never 0; 10^13 -> absent; killed launch -> no `tokens`; resumed launches -> each event its own result's counts; Spend's existing cases (`1.3`, `unknown (0 of 2 known)`, `unknown (4 of 5 known)`) unchanged | P18, AR-28.
- red-before: the journal_test row reading `tokens` back is red on base.
- edges: the claude-code `usage` key names are `estimate, not verified` until the Lead runs `claude -p --output-format json "ok"` and reads the result line's `usage` keys (N8 records them); an older binary reading a newer line refuses the field and skips the line (section 0 item 7), so downgrade is not supported, named in the report.
- DoD: `go test ./tools/host_adapter/ ./tools/journal/ ./tools/free/`.
- project differs: usage keys -> profile; none -> `second sum: not measured`. free agent: no -- reads the result line the launch already returns.

**N2 CAPTURE** (C4-6). owns: `factory/tools/dashboard/capture.go` (new), `capture_test.go` (new), `reconcile_test.go` (new), `factory/tools/journal/journal.go` (one exported reader `Accounting(s)`: per request its current ticket (last wins), start and end events; `stage_session` events with the per-session best cost by `bestCosts`; unmatched `path_end`s; invalid line numbers), `journal_test.go` row, `factory/data/knowledge-keys.yaml` (`marathon_minutes` pending reader per Q6), `forge/mechanisms.json` (row `factory/tools/dashboard`). estimate: 400.
- test (`capture_test.go`, ONE world, one table): {caller session C: launched request R1 on QA-1 (`free_start`, wait turns, the runner's `path_end` mid-turn, a final reply in that turn); stage sessions L1 and L2, L2 resuming L1's session (two events, one session); one killed launch; led request R2 on QA-1 in C later (harness subagent per brief, a nested child, `factory collect path` end); R3 assigned `LOCAL-1`, refiled to QA-1 after its `path_end`; a parallel session P on QA-2 interleaved; a printed session found once, with no found end; the same id echoed in another tool's output; a resumed copy repeating 20 keys; a file grown between two builds} -> QA-1 holds R1, R2, R3, and `no ticket` is as Q1 rules | success 1; L1, L2 whole under R1, each record's stage from its session's next event | section 3; the killed launch `unmeasured: launch killed, session not named`, its duration shown | L-503LOQ; R3 moved, nothing copied | S3, S4; P only on QA-2 | S2; the printed session labelled from its found file, `end unknown: no session id` | 1b r1 F2; `copied history: 20`, label unmoved | 1b N1 (d); second build larger, each equal to a hand count to its last completed request, `open, until <t>` | success 6; (a) request rows + `no ticket` = by agent = by session, one request recounted by hand | P18.
- test (`reconcile_test.go`, by Q2): (a) transcript sum equal to the event's `tokens` -> `agree`; differs in `cache_write_1h` -> tokens and money `from .. to ..` with the finding; no `tokens` -> `second sum: not measured`; profile usage source `transcript` -> `second sum: not independent`; a gap equal to the children's sum -> named so | success 3b, P18.
- red-before: no dashboard package on base; the P row is red on a mutant that labels by the last bound across sessions (a time join).
- edges: no journal -> `no request journal`; an invalid line -> named by number on the warnings line, its figures `unmeasured`; 100k lines -> streamed; a child file absent while spawned -> `child: unmeasured: file absent`; a session in two requests -> `ambiguous`.
- DoD: `go test ./tools/dashboard/ ./tools/journal/`; `factory rows` green; the section 1 Greps (reader, AR-5, file reads).
- project differs: tickets in her form (as stored); sessions and places by profile. free agent: no -- code reads after the fact.

**N3 PRICE** (C4-6). owns: `factory/tools/dashboard/price.go` (new: reader of `factory/data/rates.yaml` and of `<work_root>/dashboard/rates.yaml`; `bucket`, `pick`, `compute` as `measure/tools/price.py`; the SUM RULE), `price_test.go` (new), `factory/tools/dashboard/testdata/price_cases.json` (new; also read by N7b). estimate: 220.
- test: 1b N3's `price_cases.json` cases verbatim (Opus 5.5 5m vs 1h; Haiku 5.5 at 100,000 and 100,001 prompt tokens; speed `fast` with no row; a server-tool count; an unknown model in a mix; mixed currency; no split with `cache_write_total`; a non-neutral request; a project row for Haiku replacing both list rows whatever its date), each equal to `price.py::compute` or the SUM RULE summed by hand | 1b r1 F8, success 7.
- red-before: the Opus 5m-vs-1h case on a four-kind price (no `cache_write_1h`).
- edges: list absent or unreadable -> `unmeasured: no rate list`, tokens shown; correction unreadable -> named, the list alone.
- DoD: `go test ./tools/dashboard/`; the cases green on both sides once N7b lands.
- project differs: currency and her rate -> correction row; a mix -> per currency. free agent: no.

**N4 PAGE** (C4-6, L-10). owns: `factory/tools/dashboard/page.go` (`place`, page build, `html/template`), `cmd.go` (verb table, `page`), `page_test.go`, `factory/cmd/factory/main.go` (row `dashboard`), `factory/data/dashboard.yaml` (view rows: summary, by ticket, by agent and launch, by model, by day, token composition, top tools, human wait, warnings; `labels.en`; data rows `active_gap_s` 120, `human_wait_cap_s` 1800, `line_cap_bytes` 16777216, `end_build_cap_s` 5, `serve_idle_s` 3600), `factory/data/knowledge-keys.yaml` (`doc_language` readers + `dashboard`, m23), `forge/mechanisms.json` (rows `factory/data/dashboard.yaml` and each `view:<id>`). estimate: 560.
- Delivers: 1b N4 Delivers, minus stage rows and turns (section 2). The launch rows show request, stage, session, transcript sums, harness `duration_s` and the second sum (Q2).
- test: page fixture -> every view present; a tool name `<script>x</script>` and a model id with `"` rendered as text; no `src=`/`href=` to another host; the currency sign on the page, and absent (key and sign grep, case-insensitive) from every file outside `<work_root>/dashboard/`, as Q3 rules; `place` twice -> one `.gitignore`; a deleted `.gitignore` not re-created | success 7, F7, rule 13.
- test: `doc_language: ru` -> English labels and one line naming it; `en` -> no line | axis 10.
- red-before: on base `factory dashboard page` -> usage, exit 2.
- edges: `<work_root>/dashboard/` unwritable -> `dashboard: not built: <why>`, exit 1, door "free the folder or set `work_root`"; MyBooks-size run under 2 s (N8).
- DoD: `go test ./tools/dashboard/ ./cmd/factory/`; size_ratchet green (after N7a); manual look at widths 1160 and 390 beside the old snapshots (success 9).
- project differs: label language, VCS, place as section 1. free agent: no -- a person's command.

**N3b RATE ADD** (C4-6). owns: `factory/tools/dashboard/rate_add.go`, `rate_add_test.go`, `cmd.go` (row `rate add`). estimate: 80.
- test: valid -> appended (rows in `measure/rates.yaml` form plus `basis: project`); a row `row_why` refuses -> refused naming the field, nothing written; launch env -> refused, door "run it in your terminal"; fresh work root -> `.gitignore` present, a fixture repo's `git status --porcelain` empty | AR-14, P15.
- red-before: on base `dashboard rate add` is an unknown verb.
- DoD: `go test ./tools/dashboard/`. project differs: her rate and currency. free agent: no.

**N5 SERVE**. owns: `factory/tools/dashboard/serve.go`, `serve_test.go`, `cmd.go` (row `serve`). estimate: 170. Delivers and edges: 1b N5 verbatim (127.0.0.1 only, port 0, per-run token, Host/Origin checks, `busy`, CSP, idle exit, the "Refresh is off here" line naming `factory dashboard serve`).
- test: 1b N5 verbatim (refresh with the token changes the numbers without a restart; wrong `Host`, foreign `Origin`, no token, GET `/refresh`, `/../x` refused, no build; two refreshes -> one build, one `busy`; the snapshot as a file -> the line) | success 8, rule 13.
- red-before: on base `dashboard serve` is unknown. DoD: `go test ./tools/dashboard/`.
- project differs: port -> `--port`; remote -> `ssh -L` named. free agent: no -- refused under a launch env.

**N6 END BUILD** (C4-9 m22, today's path_end writers). owns: `factory/tools/dashboard/end.go` (`EndBuild(s)`: no launch env; under `end_build_cap_s`; a build error -> `<work_root>/dashboard/build-error.txt`, shown by the next build; prints nothing), `end_test.go`, `factory/tools/collect/collect.go` (`finish`: after a recorded path end), `collect_test.go` row, `factory/tools/free/save.go` (`pathLine`, `closeAnswer`: after `PathEnd` returned an id), `save_test.go` row. estimate: 50.
- test: `factory collect path` stdout and exit byte-equal with the build on and off; a build over the cap -> the previous page kept, `build-error.txt` written; launch env -> no build; the runner's save and `free next`'s save -> one build after their `path_end`, none when `PathEnd` wrote nothing | RULES Contracts, W-559AMX.
- red-before: on base no page exists after `collect path`.
- DoD: `go test ./tools/dashboard/ ./tools/collect/ ./tools/free/`.
- project differs: none read. free agent: at most 5 s added at a path end on the led road (the agent's own command); on the launched road it runs in the runner.

**N7a VIEW COUNTER** (B16 residual; before N4). owns: `forge/tools/size_ratchet.py` (`view:<id>` items from `dashboard.yaml` rows as `gate:` ids, replacing its refusal), `forge/tests/test_budgets.py` rows.
- test: a tree with `dashboard.yaml` of 9 rows -> 9 `view:` items, each needing its mechanisms row (old refusal row replaced) | B16.
- red-before: today's `size_ratchet.py::items` refusal "view rows not counted". DoD: narrow pytest of `test_budgets.py`.

**N7b RATE SHIP** (D-40, Python). owns: `measure/tools/price.py` (`ship [--check]`, the one writer of `factory/data/rates.yaml` as `{"rows": [...]}`; `add-rate` calls `ship`), `factory/data/rates.yaml` (generated), `forge/ci-jobs.json` (job `rates` adds `&& python -B measure/tools/price.py ship --check`), `forge/mechanisms.json` (row `factory/data/rates.yaml`), `forge/tests/test_score.py` rows.
- test: `ship --check` red when one rate differs, green after `ship`; `add-rate` then `--check` green; N3's per-bucket cases priced by `compute` equal to N3's expected figures | one road for price rules.
- red-before: on base `price.py ship` is an unknown subcommand. DoD: narrow pytest of `test_score.py`.

**N8 WITNESS** (the Lead's pass). owns: `measure/runs/<date>-dashboard-free-pass/notes.md`. First: one Codex rollout read (place, form, children, session id), written to `codex.yaml` through N1's row or kept `unknown`. On MyBooks: one launched and one led free request about one ticket, one more with no number. Success 1 (request part), 3a, 3b, 4, 5, 6, 7, 8, 9, each with figure and carrier. Live checks, each `estimate, not verified` until read: the runner's `path_end.session` equals the caller's; whether a launch's result `usage` and `total_cost_usd` cover its subagents; a subagent's session value equals the parent's; a resumed and a compacted session read; the result line's `usage` keys (N2b). DoD: notes.md, each line with figure and carrier.

**Deferred (named nodes, executor: the story-flow build, W-656LOQ/W-657LOQ):** N6s STORY PRODUCERS: 1b N6 m21 (`exit_check` line), m35 (`story_start`), m36 (`caller_session`), the `exit_check` and `story_start` journal kinds, 1b N6's first two tests verbatim; owns as 1b N6. N2s STORY WORLD: 1b N2's story A, story B, flow from a free request, JOINED spans, 1b N2 test verbatim. N9 EXPORT (Q5): `dashboard --all --out` `requests` rows and `price.py --run --requests`, 1b N7's second test verbatim; owns `factory/tools/dashboard/out.go`, `price.py` (`--run --requests`).

## 5. Edges: 1b's limits and unknowns, kept or dropped

| edge (1b section 5) | here | node |
|---|---|---|
| unknown usage form or field | kept | N1, N2 |
| unknown rate, speed, server tool | kept | N3 |
| price-neutral fields not neutral | kept | N1, N3 |
| unread lines | kept | N1, N2 |
| 5m/1h, speed, prompt tier | kept | N1, N3 |
| no profile session id | kept; printed ids of `free start`, `collect path`; a runner/`next` `path_end` -> `end unknown` | N1, N2 |
| resumed or compacted session | kept; compaction live in N8 | N2, N8 |
| subagent bound | kept | N2, N8 |
| launch's own exit lines | dropped -- no exit lines on the free road (story) | -- |
| harness figure from the transcript | kept, `second sum: not independent` | N2 |
| Codex | kept, `unmeasured` until N8 | N1, N8 |
| children files absent | kept | N2 |
| mid-work build | kept | N1, N2 |
| serve remote or as a file | kept | N5 |
| outside input: port, transcript, correction | kept | N5, N1, N3b |
| money leaving the work folder | kept as Q3 rules; the `--out` and C4-7 copy dropped with Q5 (nothing exported) | N4 |
| the folder born by any node | kept, `dashboard.place` alone | N3b, N4, N5, N6 |
| install with no ignore row | kept (the folder's own `.gitignore`) | N4 |
| journal session id forged | kept, plus `killed:` | N1, N2 |
| parallel sessions | kept | N2 |
| new: killed launch | `unmeasured: launch killed, session not named`, duration shown | N2 |
| new: one session in two launches | split at its own events' `at`; records after the last -> `stage open` | N2 |
| new: `path_end` mid-turn by the runner | Q1 | N2 |
| new: a newer journal line read by an older binary | skipped; downgrade unsupported, named | N2b |

Limits kept as data rows or constants: `line_cap_bytes` 16,777,216; `active_gap_s` 120; `human_wait_cap_s` 1800; `end_build_cap_s` 5; `serve_idle_s` 3600; `MAX_TOKENS` 10^12. Unknowns kept `estimate, not verified`: the prompt-tier token sum, children inside the harness figure, compaction, Codex, the result `usage` keys (N8).

## 6. Checks added: owner and class

| check | owner | class |
|---|---|---|
| unknown field/form/killed -> `unknown`/`unmeasured` | data (code) | presence |
| price-neutral fields -> `incomplete` | data | presence |
| dedupe by request key | data | shape |
| request labels from journal bounds | data | xref |
| launched session's stage from its `stage_session` events | data | xref |
| which ticket a free request is about | judgment (agent, 1a; her words correct it: intent) | judgment (P27) |
| reconciliation (a), (b) | data | xref |
| price per request; `ship --check` equality | data | xref |
| session id charset, path inside the place | data | safety (P13) |
| serve Host, Origin, token | data | safety (P13) |
| money keys outside the place (Q3) | data | presence |
| folder born with its `.gitignore` | data | presence |
| `tokens` per kind on `stage_session` (Q2) | data | shape |
| `view:<id>` counted | data | presence |

## 7. Readers

Lead's line quoted: `dispatch.py context --all --owns forge/specs/20261213-dashboard-cost-capture-spec.md | 0 outside owns` -- answered: this draft touches no file the base spec's readers hold; the touched files of the nodes follow. The Lead runs `dispatch.py context` on each node's owns at dispatch.
- `host_adapter/adapter.go` (profile field, probe): `rows/package.go::walkProfiles` through `CheckProfile` (unchanged), `cmd/factory/project.go` `Session` (unchanged), `free` `Confirmed`/`Subagents` (unchanged). Also changed by the road-safety draft N1, N3, N4 and L-463PGG: shared, Q7.
- `host_adapter/launch.go`: `free/run.go` (changes in N2b), the hello `Call` (unchanged).
- `claude-code.yaml`, `codex.yaml`: `host_adapter` load, the rows walk, tests naming the path (`adapter_test`, `launch_test`, free `next_test`, `run_test`, `stub_test`): unchanged (struct field lands in the same commit). Road-safety N1, N3 change other keys: shared, Q7.
- `hook-points.yaml`: `host_adapter` (`hookFile`), `rows/package.go`, mechanisms row: unchanged; road-safety N1 adds rows: shared, N1b after.
- `journal/journal.go`: callers `free` (Start, StageSession, Spend, PathEnd, Ended, Requests), `collect` (PathEnd, ResolveTicket), `cmd/factory` (Run), tests: unchanged (N2 adds a reader; N2b adds an optional field Spend ignores). Road-safety N1 exports `OpenRequest`: shared, Q7.
- `free/run.go`, `free/save.go`, `collect/collect.go`: their tests (rows added N2b, N6); stdout of `collect path` unchanged (N6 test).
- `cmd/factory/main.go`: `verbs_test.go` (verb list: changes, N4 row); road-safety N1 adds `hook`: shared.
- `knowledge-keys.yaml`: `knowledge/keys.go`, `rows/walk_data.go` (pending readers: changes, N2 Q6, N4), mechanisms row: unchanged; road-safety N3 removes `hook_registration`: shared.
- `factory/data/dashboard.yaml` (new): size_ratchet `VIEWS` (changes, N7a), `test_budgets.py` (N7a), mechanisms (N4).
- `factory/data/rates.yaml` (new): size_ratchet MECH glob -> mechanisms row (N7b); reader N3; writer `price.py ship`. `measure/rates.yaml` readers (`band.py`, `test_band.py`, `test_score.py`): unchanged.
- `measure/tools/price.py`: 1b part A list (ci-jobs, mechanisms, test_band, test_score, test_seeded, band.py, journal.py, arm.py): unchanged (a new subcommand only).
- `forge/tools/size_ratchet.py`: ci-jobs, `test_budgets.py` (changes N7a).
- N0's spec files, FACTORY.md, craft-pages.yaml: 1b part A section 7, each line as answered there.
- `forge/mechanisms.json`: size_ratchet, test_budgets: rows added (N2, N4, N7b).

Grep list (`forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`; forge/archive also left out):
- `stage_session|StageSession|journal\.Spend|requests/journal|session_id_from|(?i:dashboard)|rates\.yaml|hook-points|knowledge-keys`: factory/ 104 in 23 files; forge/ 26 in 8 (COORDINATOR.md, FACTORY.md, mechanisms.json, test_band.py, test_budgets.py, test_score.py, band.py, size_ratchet.py); measure/tools 2 (price.py); .claude 1 (builder.md, mechanisms rule: unchanged); .github: 0 for a wider pattern, control `go|python` 16.
- `data/hosts|claude-code\.yaml|codex\.yaml` over forge tools/tests/hooks, forge root files, measure/tools, factory Go, .claude, CLAUDE.md: 14 in 7 files, all factory.
- `requests/journal` over factory non-test: 2, both `journal.go`. `stage_session|"cost"|requests/journal|journal\.jsonl` over forge tools/tests/hooks and measure/tools: 13 (test_budgets `cost` = mechanisms cost; test_score and price.py `journal.jsonl` = the story journal): unchanged.
- `collect path|free start` over forge tools/tests/hooks and measure/tools: 0; control `free` in measure/tools: arm.py 16.
Blind spots: transitive -- `free status` prints `journal.Spend` (unchanged by N2b; Q3 (b) changes it). Built name -- `dashboard` package flips a pending reader (Q6); `view:<id>` built in N7a. Pinned value -- none changed; new data rows only. Short stem -- `dashboard`: Go in factory 0 (fact line), data 2 (knowledge-keys). Prose out of scope -- plans, reviews, drafts: records. Base -- `base is origin/main`: not measured, outside this role's tools.

## 8. Forks (questions, with a recommendation) and small choices closed

- **Q1 The caller's tail after a mid-turn `path_end`.** On the launched road the runner writes `path_end` while the caller's turn goes on (wait, the final answer). (a) As 1b: those requests are `no ticket`, so success 1's "`no ticket` 0" fails on every launched request. (b) REACH-FORWARD, twin of REACH-BACK: the requests of the user turn that holds an end bound keep its label up to the next human message, or a `free_start` in that turn; one clause in N2, one world row. (c) (a) now, N8 measures the `no ticket` share, decide after. Recommend (b). It changes one 1b BOUNDS clause, so a critic pass is advised.
- **Q2 The second sum (b).** (a) N2b: tokens from the launch's result line onto `stage_session` (1b's own design, C4-6 m6, on today's event); about 50 lines; shared keys with road-safety. (b) Money against money: the harness `cost` against the list price of the same session, always shown as a range with the finding "rate source differs", never `agree`. (c) `second sum: not measured` in this cut. Recommend (a).
- **Q3 Money already in the request journal (F7, W-561AMX).** (a) Her word: the harness's own cost stays in `requests/journal.jsonl` and `stages.jsonl`. N0 adds an F7 pair naming it, and N4's grep exempts `stage_session.cost` by key. (b) Node NM after N2b: `stage_session` and its rows drop `cost` for `tokens`; `Spend` and `free status` price at display through N3. One money road. Owns `journal.go`, `free/run.go`, `free/state.go`, their tests; about 120 lines; the killed-spend tests reworked. (c) `requests/` and `free/` hide themselves from git as the dashboard place does. An owner's decision. The designer recommends (b): no exception to W-561AMX and one price rule. (a) is the cheapest.
- **Q4 N0 against seams 1a F8 ("1a first").** (a) Apply 1b's pairs now. m22's NEW keeps 1a p1's OLD as its prefix, and 1b's trail found no other shared anchor. N0's DoD re-greps every 1a OLD after. (b) Wait for 1a's re-cut. Recommend (a).
- **Q5 Terminal views, `--out requests`, `price.py --run --requests` (C4-7).** (a) Defer as node N9: no consumer is built (`collect.go::Usage` has no pack verb), and comparison runs read transcripts by forge's readers (L-30). (b) Build now (1b N2, N7). Recommend (a).
- **Q6 `marathon_minutes`'s pending reader `dashboard`.** (a) Rename it to a phase-3 pending name (`factory_tab`, pending `L-440AMX phase 3`) and drop the `dashboard` mark (N2). (b) Keep reader `dashboard` and read the key with no view (a dead read). Recommend (a).
- **Q7 Files shared with the road-safety draft (N1, N3, N4), free-request-quality Q6 and L-463PGG.** (a) N1, N2b, N2, N4 run beside them with line-disjoint edits (a struct field, other YAML keys, one `main.go` row, one reader name, an exported function); the second to land rebases. N1b waits for road-safety N4 (both edit `probe`). (b) The cut waits for road-safety to land. Recommend (a). That draft's dispatch state was not read: `estimate, not verified`.

Small choices closed: `price_cases.json` under `factory/tools/dashboard/testdata/` (no `factory/tests/` folder: Glob `factory/tests/**` 0, control `factory/craft/*` 21). A launch's group and attempt are not shown (the journal event lacks them; `stages.jsonl` is not a bound source here). The harness `duration_s` is shown beside a launch's transcript time, named, never summed with it. One exported journal reader named `Accounting`. `EndBuild` lives in `dashboard`, called by `collect` and `free` (dashboard imports `journal`, `host_adapter` and `local`, so no cycle). 1b's printed prefixes `x-`, `s-`, `l-`: unused (story). Each node adds its own mechanisms row.

## 9. Trail

Read whole: the brief; scout t-10558LOQ; 1b parts A and B; seams; plan v5; `factory/RULES.md`; `journal/journal.go`; `cmd/factory/main.go`. Read in part: `free/run.go` (call, killedLaunch, owed, writeOwed, sessionEvent); `free/free.go` (Usage, start, startLocked, launched, spawn); `free/state.go` (writeRow, appendRow, view, timing); `free/save.go` (by Grep: PathEnd sites, closeAnswer); `next.go` (stage_start, `r.stages` by Grep); `host_adapter/launch.go` (ResultFields, Launch, Result, CallCancel, results); `adapter.go` (profile, Session, SessionForProfile); `journal/commands.go` (OpenTickets..printRequests); `collect/collect.go` (finish); `rows/walk_data.go` (walkReaders, walkPending, readerFile); `rows/package.go` (walkProfiles); `local/json.go` (DecodeJSON); `assignments.yaml` (`part_ticket`); `knowledge-keys.yaml` (rows 21, 22, pending); `claude-code.yaml`, `codex.yaml` (session, result keys); `size_ratchet.py` (VIEWS refusal); `price.py` (defs); frame section 1 axes (Grep); `forge/worklist.yaml` rows L-440AMX, L-476LOQ, L-463PGG, L-451PGG; `owner-words.yaml` W-656LOQ, W-657LOQ; road-safety draft N1, N3, N4 owns; free-request-quality Q6 owns; `critic.md` readers line; `dispatch.py` READER_ROOTS, RECORDS.
Facts added by me (read, not run): `writeRow` stamps `at`; `DecodeJSON` is strict; `spawn` inherits the environment; `free start` prints `request <id> started`; `collect path` prints `path end <id>` on stderr; `free next` reaches the save that writes `path_end`; no `factory/craft/host-profile.md`; no `turn_unit` in factory; no `factory/tests/`; the dashboard pending reader in knowledge-keys.yaml; 1b OLDs m1, m8, m22, m24 still hit once (Grep: part3b 3, frame 1).
Not run (no shell): go tests, the binary, git. Draft size: an estimate under 40,000 bytes; the Lead runs `wc -c forge/specs/20261219-dashboard-free-cut-draft.md`.

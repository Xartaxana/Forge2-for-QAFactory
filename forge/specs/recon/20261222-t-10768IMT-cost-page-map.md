# Scout digest: the cost page, the transcript reader and the launch (t-10768IMT, 22.12.2026)

Saved verbatim by the Architect from the scout's final message.

## Scout digest: cost page, transcript reader, launch (t-10768IMT)

Read-only map. No verdict on what to remove, no edits. Places are given as `path::symbol`, with no line numbers.

### 1. Per-file map (non-test Go)

Counting method: `Grep` with `^\s*\S` (non-blank lines) minus `^\s*//` (line comments), per file, count mode. Block comments are not subtracted. `page.go` includes about 55 lines of HTML/CSS in the `pageTemplate` raw string; `serve.go` includes browser-shell JS/CSS in raw strings.

Top-five function lengths are approximate: distance from one top-level `func` to the next (no tool measured the ends).

| File | Code lines | Purpose | Five largest functions (approx.) | Mark |
|---|---|---|---|---|
| `dashboard/capture.go` | 765 (850 nonblank, 85 comment) | Walks each free request's journal stages and host transcripts, builds `Captured` rows, prices them, produces verdict, unmeasured and waiting figures. | `stageUnit` ~44, `children` ~39, `callerUnit` ~38, `read` ~38, `rows` ~35 | reached in a person's request (via `page`/`Build`) |
| `dashboard/page.go` | 1152 (1297 nonblank, 145 comment) | Builds the HTML page: data-driven view list, cards, tabs, tables, donut, rendered by `pageTemplate`. | `Build` ~57, `stageTable` ~43, `summary` ~37, `money` ~33, `tokensOf` ~30 | reached in a person's request |
| `dashboard/price.go` | 349 (381, 32 comment) | `Rate` type; `ParseRates`, `Load` (shipped list plus correction file); `Price`/`Compute` per token-kind bucket; `Sum`/`Money`/`Amount` totals. | `cacheSplit` ~32, `rowJSON.rate` ~27, `Compute` ~25, `Price` ~25, `withCorrection` ~24 | reached in a person's request (`Load` from free `state.go`) |
| `dashboard/rate_add.go` | 140 (154, 14 comment) | `dashboard rate add`: validates flags, appends one row to `<work>/dashboard/rates.yaml` under a lock. | `RateAdd` ~25, `rateValue` ~25, `rateOpts` ~24, `rateLine` ~23, `addRow` ~23 | reached only by an operator's verb |
| `dashboard/serve.go` | 240 (272, 32 comment) | `dashboard serve [--port N]`: local HTTP server on 127.0.0.1 with per-run token, serves shell, `/page`, `POST /refresh`, idle stop. | `listen` ~34, `ServeHTTP` ~30, `Serve` ~25, `refresh` ~20, `pageBody` ~19 | reached only by an operator's verb |
| `dashboard/cmd.go` | 83 (95, 12 comment) | Verb table: `CheckArgs`, `Run`, `pageEnd` (detached `page --end`), `placePage`, `page`. | `pageEnd` ~27, `Run` ~15, `CheckArgs` ~13, `placePage` ~10 | reached in a person's request (main.go verb table) |
| `dashboard/end.go` | 59 (72, 13 comment) | Detached end build: `Start` var (default `noStart`), `EndBuild` (after a path end), `StartEnd` (spawns child), `OpenLog`, `writeBuildError`. | `StartEnd` ~20, `OpenLog` ~11, `EndBuild` ~10 | reached in a person's request (path end in free/collect) |
| `dashboard/port_other.go` | 3 (6, 3 comment) | `//go:build !windows`: `addrInUse = syscall.EADDRINUSE`. | none | reached only by serve |
| `dashboard/port_windows.go` | 3 (7, 4 comment) | `//go:build windows`: `addrInUse = syscall.Errno(10048)` (Winsock). | none | reached only by serve |
| `host_adapter/transcript.go` | 586 (655, 69 comment) | Reads a harness's transcript files through the `form` row: finds main and child files for a session, parses records into `Request`/`Read`. | `Transcripts` ~41, `reading.request` ~38, `candidates` ~36, `scan` ~27, `Transcript.check` ~24 | reached in a person's request (via dashboard capture) |
| `host_adapter/launch.go` | 455 (528, 73 comment) | Starts a harness by profile argv, env, resume argv, with cap and cancel; reads the result line for reply, session, cost, tokens. | `CallCancel` ~58, `Confirmed` ~31, `valid` ~31, `Granted` ~30, `toolGroup` ~24 | reached in a person's request (free run, host probe) |

Totals: `dashboard/` non-test code is 2,794 lines, matching the owner's "about 2,800". `page.go` and `capture.go` together are 1,917 of them.

### 2. `page.go`: what the page renders

Header, from `factory/data/dashboard.yaml::labels.en`: title "Free request cost", a built timestamp, language notes (`lang_absent`, `lang_unread`, `lang_other`), a Refresh button, and the `refresh_off` line.

Tabs (radio buttons, `Build`):
- Testing: one sentence, `placeholder_testing` ("Testing figures come in phase 2."). No figures.
- Cost: default tab, carries all figures below.
- Factory: one sentence, `placeholder_factory` ("Factory figures come in phase 3."). No figures.

Cards on the Cost tab, built in `Build`:
- "Requests" (`card_requests`, `requestsCard`): "%d stages, %d launches".
- One card per ticket (`card_ticket`, "%s list price"), filled as a side effect of the `by_ticket` view (`b.tickets`).
- "Project spend" (`card_spend`): `cardOf["spend"]`, set by `summary`.
- "Tokens" (`card_tokens`): `tokens_total` and `tokens_inout`.
- "Waiting for the person" (`card_wait`).
- "The three groupings" (`card_same`): consistency check of three groupings of model requests.

Views (`dashboard.yaml` `rows`, all nine present; each id maps to a builder in `Build`'s `build` map; each is a nav link and a `<section>`):

| View id | Title | Builder | Shows |
|---|---|---|---|
| summary | Summary | `summary` | Sums: Free requests, Model requests, Active time, Tokens, List price; groupings "By ticket / no ticket", "By agent", "By session"; "The rows add up to the total" check; tariff line |
| by_request | By request and stage | `byRequest` → `stageTable`, per-request sub-tabs ("All" plus one per request) | Stage rows: Launches, Agents, Launch time, Active time, Tokens, List price; "Sum" row |
| by_ticket | By ticket | `byTicket` (`walkTickets`) | Ticket and request rows |
| by_model | By model | `byModel` (`grouped`) | Model rows |
| by_day | By day | `byDay` (`grouped`) | Day rows |
| token_composition | Token composition | `composition`, `ring` (donut) | Donut and legend by token kind; share of known total; "Hot-cache share"; kind rows |
| top_tools | Top tools | `topTools` | Tool, Kind, Uses |
| human_wait | Waiting for the person | `wait` (`waitCells`) | Waits, Waiting time, cap note |
| warnings | Warnings | `warnings` | Unmeasured, incomplete, "not compared", agree/differ, tail, unknown and journal-unmatched lines |

Built but hidden, or never added:
- No builder is orphaned: all nine `build` entries appear in the shipped `dashboard.yaml`.
- `Build` runs `summary` and `by_ticket` even when absent from `rows`, discarding the view and keeping only `cardOf` and tickets (the code comment says so).
- `IsPrice` is used only by the template; no Go caller.
- Non-active tabs are hidden by CSS (`.panel{display:none}`); nothing else is built and hidden.

### 3. `capture.go` and `transcript.go`: what is read

Fields read per transcript record (through `Form`, JSON tags in `transcript.go::Form`, all from the `form` row): `request_key` (requestId / uuid), `at` (timestamp), `type`, `human` ("user"), `not_person` (isMeta, isCompactSummary, isSidechain equal "true"), `person_origin` (origin.kind equal "human"), `content`, `model`, `speed`, `usage`, `kinds` (in, out, cache_read, cache_write, cache_write_1h, cache_write_total), `server_tools`, `price_neutral` (service_tier, inference_geo, iterations), `skip_models`, `tool` (tool_use id/name/command; tool_result id/text), `spawn_tools`, `line_cap_bytes`.

`transcript.go::Read` returns `Requests` (`Request`: Key, At, Model, Speed, End, Tokens, Server, Tools, Incomplete, Gaps), `Humans`, `ToolAt`, `Spawns`, `Unread`, `Unmeasured`.

Transcript form per host row (`factory/data/hosts/`):
- `claude-code.yaml`: `transcript` is an object with keys `place` (`~/.claude/projects/*/{session}.jsonl`), `children` (`{stem}/subagents/*.jsonl`), `form`. `form` has 17 keys: request_key, at, type, human, not_person, person_origin, content, model, speed, usage, kinds, server_tools, price_neutral, skip_models, tool, spawn_tools, line_cap_bytes.
- `codex.yaml`: `transcript` is a string: `"unknown: no rollout read (N8)"`. The Go code treats that as unknown (`Transcript.Unknown`; `Form.Unknown` has `json:"-"`), so no codex transcript is read.

Harness-specific names in Go:
- Grep `claude|codex|anthropic|openai`, case-insensitive, over `factory/tools/dashboard/*.go` and `factory/tools/host_adapter/*.go`, non-test only: 0 hits (count mode).
- Positive control, same directories and glob including tests: 31 hits, all in `*_test.go` (`capture_test.go` 8, `page_test.go` 2, `launch_test.go` 2, `transcript_test.go` 19).
- So non-test Go has no harness name; per-harness data is only the row. The one literal is a kind name, not a host name: `isTotal` compares `cache_write_total`. The `hook` block of `claude-code.yaml` is not read by these two packages (checked by absence of the key in them, not a full trace).

### 4. `price.go` and `rate_add.go`: where rates come from

- Shipped list `factory/data/rates.yaml`: 6 rows, all `basis: list_price`, `tariff_date: 2026-12-01`. Models: claude-fable-5-2, claude-fable-5-1, claude-opus-5-5, claude-sonnet-5-5, and claude-haiku-5-5 twice (one with `prompt_over: 100000`). Read by `Build` as `Load(s.Package/data/rates.yaml, <work>/dashboard/rates.yaml)`.
- Correction file `<work>/dashboard/rates.yaml` (`rate_add.go::ratesFile`), rows marked `basis: project`.
- `rate_add.go::RateAdd` appends one row under a lock. Required flags: `model, in, out, cache-read, cache-write, currency, tariff-date, source`. It refuses a row with the same key and tariff date ("rows are never edited").
- Who is told to run it: grep `(?i)dashboard|rate_add|rate add|rates\.yaml` over `factory/START.md`, `factory/RULES.md`, `factory/data/*.yaml`, `factory/craft/*.md`: `rate_add` 0 hits. The `dashboard` hits: `craft-pages.yaml` (reason "dashboard metrics: carried by phases of L-440AMX, no craft page"), `dashboard.yaml` (`refresh_off`), `knowledge-keys.yaml` (`doc_language` readers include "dashboard"). Positive control: the same glob returns these for `dashboard`.
- Grep over `forge/tools`: 3 hits, `band.py` (2, forge's own `measure/rates.yaml`) and `size_ratchet.py` (1, counts rows of `factory/data/dashboard.yaml`). Nothing there tells anyone to run `rate add`.
- The `rate_add.go` comment names `price.py add-rate`, the old forge tool, as the origin of the flag order. It is a comment, not a call.

### 5. `serve.go`, `port_*.go`, `end.go`, `cmd.go`

- Served: a local HTTP server, `net.Listen("tcp", "127.0.0.1:"+port)` only. Default port 0 (free port, `servePort`). The printed address carries the token in the URL fragment.
- Routes (`refresher.ServeHTTP`): `GET /` is the shell (CSP header with per-response nonce; no money, no token, off line only). `GET /page` returns the page body after the token check (`passed`). `POST /refresh` rebuilds, with an Origin check and `errBusy` if a refresh is running.
- Idle stop: `serve_idle_s` = 3600 from `dashboard.yaml::limits`; the clock restarts only after a request passes its checks.
- Verbs (`cmd.go::CheckArgs`, `Run`, `Usage`): `dashboard page [--end]`, `dashboard rate add ...`, `dashboard serve [--port N]`.
- Who starts them: `dashboard page` and `dashboard serve` by a person or operator at a terminal (main.go verb table). `dashboard page --end` is a detached child started by `end.go::StartEnd`; `main.go` sets `dashboard.Start = dashboard.StartEnd`. Callers of `EndBuild`: `tools/collect/collect.go` (1 site) and `tools/free/save.go` (3 sites).
- After a request ends: `EndBuild` returns at once if `local.LaunchField()` is non-empty (inside a launch). Otherwise `StartEnd` runs `<exe> dashboard page --end` with cwd the project, output to `<work>/dashboard/build.log`, and releases the child without waiting. The child builds under `end_build_cap_s` = 60 s (`cmd.go::pageEnd`); on cap or error it writes `build-error.txt` and the previous page is kept.
- OS-specific: only `port_windows.go` (`addrInUse` = Winsock 10048) and `port_other.go` (`syscall.EADDRINUSE`). `exec.Command`, `Process.Release`, `os.Executable` have no OS branch in these files.
- Browser: no browser-open call found in the read parts of `serve.go`; the search was truncated at 60 hits, so this is not confirmed.

### 6. Who is told to open or refresh the page

Grep `(?i)dashboard` over `factory/START.md`, `factory/RULES.md`, `factory/data/*.yaml`, `factory/craft/*.md`:
- `START.md`: 0 hits. `craft/*.md`: 0 hits (21 craft files, confirmed by Glob).
- `data/*.yaml`: 3 hits: `craft-pages.yaml` (1, "no craft page"), `dashboard.yaml` (1, `refresh_off`: "On the computer holding %s, run `factory dashboard serve` and open the printed address there"), `knowledge-keys.yaml` (1, `doc_language` readers).
- So the only instruction to open the page is the `refresh_off` line on the static page. The page path is printed as `dashboard: built <place>`.

### 7. Exported names of `dashboard`

Non-test callers outside the package (grep `dashboard\.[A-Z]\w*` over all `*.go`, incl. tests; 15 hits):
- `cmd/factory/main.go`: `Usage` 1, `Run` 1, `CheckArgs` 1, `StartEnd` 1, `Start` 1 (assignment).
- `tools/collect/collect.go`: `EndBuild` 1.
- `tools/free/save.go`: `EndBuild` 3.
- `tools/free/free.go`: `OpenLog` 1.
- `tools/free/state.go`: `Load` 1.
- Test-only: `Start` in `collect_test.go` 2 and `save_test.go` 1.

Exported names with 0 non-test callers outside the package: `Build` (value use in `cmd.go::buildHTML`), `Serve` (used by `cmd.go::Run`), `RateAdd` and `RateUsage` (used inside `rate_add.go`), `Capture` (used by `page.go::Build`), `Money`, `SumTokens`, `Captured` (and `Captured.Rows`), `Row`, `Span`, `Unmeasured` (and `Unmeasured.Line`), `Wait`, `Heard`, `Recon`, `ParseRates`, `Bucket`, `Compute`, `Price`, `Sum`, `Amount`, `Total`, `Tokens`, `Result`, `Request`, `Part`, `Rate`, `Loaded`. Each has callers inside the package.

Unexported functions with no caller: grep over non-test dashboard files, about 110 names in one alternation, about 290 call-site lines. Every name reached a call or value reference. Value-only references: `noStart` (`end.go::Start`), `Build` (`cmd.go::buildHTML`), `addrInUse` (`serve.go::serveOn`). Template-only: `IsPrice`. One unread site: `Line(` in `page.go` (probably `Unmeasured.Line`).

### 8. `launch.go`: starting a harness versus reading usage

Starting a harness by code:
- `Launch.Command`: argv from the profile's `launch.argv` (claude-code: `claude -p --output-format stream-json --verbose --strict-mcp-config --permission-mode acceptEdits`), `resume_argv` for a session, extra args, environment from `Launch.env()` minus `env_drop`.
- `Launch.Granted`, `toolGroup`, `configUnchanged`: the person's grant decides tools and MCP config.
- `Launch.CallCancel`: `exec.Cmd` with cwd `Dir` and stdin; a cap timer (`ErrCap`) and a cancel channel (`ErrCancelled`), both calling `stop` (kill and close the pipe). `Launch.Call` wraps it with no cancel channel.
- Callers outside: `tools/free/run.go` calls `Confirmed`, `Granted`, `CallCancel`, `Subagents`. `tools/host_adapter/adapter.go` calls `Granted` and `Call` for the hello probe.

Reading usage and cost from output:
- `Launch.results`: reads each result line (type = profile's `result.type`), keeps the first line's reply and session, and the largest-cost line's counts.
- `Launch.Cost`: a decimal or the word `unknown`.
- `Launch.tokens`: the profile's `result.usage` paths.
- `usage_scope` (claude-code: `launch`) decides whether counts are added per launch. The launch code cites a measurement (`measure/runs/20261220-resume-usage`), not re-checked here.
- The dashboard reads usage from transcripts (`transcript.go`), not from launch output.

### Not done

- `page.go` builder bodies (`stageTable`, `tokensOf`, `money`, `groups`, `index`) and `capture.go` bodies (`stageUnit`, `children`, `callerUnit`, `read`, `rows`) were not read line by line; only signatures, call sites and the `Build` wiring.
- `transcript.go` (`Transcripts`, `candidates`, `reading.request`, `scan`) and `launch.go` (`Confirmed`, `valid`, `Granted`, `toolGroup`) were read at signature level; `launch.go` `Command`/`CallCancel`/`results` were read in full.
- `serve.go` routes and refresh were read from grep output, not full bodies; the browser-open check was truncated at 60 hits.
- The `OpenLog` call in `free.go` (what the free runner writes) was not read.
- `factory/data/assignments.yaml` (named in the dispatch) was not opened; the grep items did not need it.
- No per-function line counts were measured; top-five lengths are estimates from `func` start spacing.
- The `hook` block of `claude-code.yaml` was not traced to its reader (outside the two packages).
- Whether the `Line(` site in `page.go` is `Unmeasured.Line` was not read.
- `forge/tools` was checked only for the three hits; the other scouts' packages were not checked.

### Trail

Globs:
- `factory/tools/dashboard/*.go`: 18 files (9 non-test)
- `factory/tools/host_adapter/*.go`: 7 files
- `factory/data/hosts/*.yaml`: 2 files
- `factory/data/dashboard.yaml`, `factory/data/rates*`: 1 file each
- `factory/craft/*.md`: 21 files

Greps:
- `^\s*\S` and `^\s*//`, count mode, over `dashboard/*.go` (per-file counts, section 1) and over `{transcript,launch}.go`: 655/69 and 528/73
- `^func |^type |^var |^const ` over the 9 dashboard files: about 190 lines
- `\{\{define|<h[1-6]|<section|<details|<summary|class="tab|<nav|hidden` over `page.go`: 5 hits
- `dashboard|rate_add|rates\.yaml|rate add` over `START.md`, `RULES.md`, `data/*.yaml`, `craft/*.md`: 3 hits (`craft-pages.yaml` 1, `dashboard.yaml` 1, `knowledge-keys.yaml` 1); `rate_add` alone: 0
- `rates|rate add|rate_add` over `factory/`, files_with_matches: 19 files
- `dashboard\.[A-Z]\w*` over all `*.go` in the repo, content mode: 15 hits
- `"factory/tools/(dashboard|host_adapter)"` over `factory/*.go`: 26 hits
- `claude|codex|anthropic|openai`, case-insensitive, over `dashboard/*.go` and `host_adapter/*.go`: 0 non-test; 31 in test files (positive control, same glob)
- `hostadapter\.(Transcripts|...)|\.(CallCancel|Call|Granted)\(` over `factory/` non-test: 13 hits
- Unexported-name alternation (~110 names) over `dashboard/` non-test: about 290 call-site lines
- `dashboard|rate_add|rate add|rates\.yaml` over `forge/tools`: 3 hits (`band.py` 2, `size_ratchet.py` 1)
- `dashboard` in `factory/tools/collect/collect.go` with context: 1 hit (`EndBuild`)
- `port|idle|Token|Listen|127\.0\.0\.1|...` over `serve.go`: 60 hits (truncated)
- `^//go:build|^package|addrInUse` over `port_other.go` and `serve.go`: as in section 5
- `dashboard\.(Start|StartEnd)|Start\s*=|StartEnd|LaunchField` over `cmd/factory/main.go`: 1 hit

Reads:
- `factory/START.md` (all 32 lines)
- `factory/data/dashboard.yaml`
- `factory/data/rates.yaml` (8 lines total)
- `factory/data/hosts/claude-code.yaml`, `factory/data/hosts/codex.yaml`
- `factory/tools/dashboard/rate_add.go`, `cmd.go`, `end.go`
- `factory/tools/dashboard/page.go` (`Build` region and template region)
- `factory/tools/host_adapter/transcript.go` (`Request`/`Read` region)
- `factory/tools/host_adapter/launch.go` (`Command` through `tokens` region)
- `factory/tools/dashboard/port_windows.go` and `port_other.go` (grep)

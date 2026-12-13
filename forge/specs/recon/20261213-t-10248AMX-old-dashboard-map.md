# Scout t-10248AMX: map of the old factory dashboard (Xartaxana/QAFactory at 8310d668), final message verbatim

DIGEST t-10248AMX: old test factory dashboard (read-only, /home/user/qafactory). Keys are path::symbol; no line numbers.

## Q1. What the dashboard is

- **Artifact:** one self-contained HTML page (inline CSS and JS, dark palette, title "Test Factory Metrics"), written by `qa-factory/scripts/factory_dashboard.py::main` to `qa-factory/state/factory-dashboard.html` (or `--out`). `--read-only` and `--task` require `--out`. Write is temp file plus `os.replace`. Console line: `factory_dashboard: <out> (stories N, bugs N, cost sessions N)`.
- **Side files:** `state/metrics.json` (projection, `metrics_projection.py::project`), `state/metrics-history.json` (one point per UTC date, `metric_signals.py::refresh`), `state/metric-signals.json` (signals and lifecycle), `state/dashboard-refresh.json` (receipt: current / pending / stale), `state/dashboard-dirty.json` (input hash written before a render), lock dir `state/.dashboard-writer`.
- **Who opens it:** a person, in a browser. Opening the file runs no checks (`design/metric-signal-policy.md`). Callers that regenerate it: doctor (`skills/qa-doctor/SKILL.md`, the one file doctor writes), S9 (`skills/qa-story/phases/s9.md`), onboarding apply (`scripts/onboard_apply.py::REGENERATE_SCRIPTS`; `skills/qa-onboarding/phases/p4-generate.md`).
- **Refresh mechanism:** `scripts/dashboard_refresh.py::refresh_project` is the single chokepoint. It hashes every `.json`, `.md`, `.jsonl` under `qa-factory/`, the artifacts root and `cases_root` (skipping `metrics.json`, `metric-signals.json`, `metrics-history.json`, `dashboard-dirty.json`, `evidence/`, `events.lock`), plus today's date. If the receipt is `current` with the same hash, it returns. Otherwise it writes the dirty marker, renders under the writer lock, re-hashes, and retries up to 3 times. `QA_FACTORY_SKIP_DASHBOARD_REFRESH=1` skips it.
- **Triggers:** `cost_capture.py::_after_capture` (after the Stop capture, lock free); `bug_snapshot.py` main; `project_decisions.py` (calls `refresh_project`); `controller.py` (`refresh_for_task`); `dashboard_refresh.py` comment also names `validate_artifacts`, `environment_preparation` and `environment_preparation._refresh_projection` (not traced). Hooks in `hooks/hooks.json`: PostToolUse (`cost_capture --debounced`, no render, per `test_cost_capture_hot_path`), SubagentStop (`--debounced`), Stop (full capture, then render). `hooks/codex.json` carries three `cost_capture` entries.
- **Inputs (path patterns):** `qa-factory/config.json` (`metrics.*`, `cost.*`, `retro.orchestrator_share_max`); `qa-factory/state/cost/<session>.json` (+ `*.pending`, `.writers/`); `qa-factory/artifacts/<task>/state/driver-runs.jsonl`, `run-report.json`, `pipeline.json`, `controller.json`; `qa-factory/state/obligations.md`; `records/journal.jsonl` and `records/estimation-ledger.jsonl` (via `runtime_paths` RP.record / RP.configured); `factory-backlog.md` (or `state/factory-backlog.md`); `qa-factory/bugs/*.md`, `state/bug-snapshot.json`; `state/scheduler-receipts/*.json`; `state/benefit-inputs.json`; `state/readiness.json`; test-case folders (quarantine, red_lock); `DEBT-*.md`; last upkeep report (`factory_dashboard.py::load_maintenance`); `external-agent-calls.json`.

## Q2. Views and widgets

**Counting carrier:** `factory_dashboard.py::main` (tabs list), `tab_automation`, `_tab_cost`, `tab_estimates`, `tab_factory`, `factory_health`, `dashboard_widgets.py::render` (`scalar_ids`, `bars()` calls, `trend_specs`), `dashboard_widgets.py::signals_html`. Three tabs, in this order: **Testing, Cost, Factory**. Above the tabs (all tabs): the **"Metric warnings"** block (`signals_html`: one line per active signal, with Evidence link and window/evaluation details, plus estimate and retry and F09 lines), the "Ripe deferred factory decisions" alert, and the "Deferred decisions ready for review" line. Widget-level count: Testing 3 picture widgets + 5 quality charts + 14 scalar cards + 13 trend specs; Cost 6 summary cards + 1 token-composition donut + 5 named tables + 1 conditional table + 5 scalar/widget items + 10 trend specs + estimates block; Factory 3 "glance" widgets + findings + deferred + 8 health cards (2 conditional) + test-health block + host receipts + 1 scalar + 7 trend specs.

**Testing** (display order; `tab_automation`):
1. "The picture at a glance": "Test traffic light" (donut: green / yellow / red, "not run" breakdown), "Test pyramid" (tier width = count, colour = state), "Remaining checks" (bars: "Waiting for condition" / "Ready to perform"; only if obligations exist).
2. "Quality and outcomes" (`dashboard_widgets.render` prefix T): bars "Bug snapshot" (T07), "Area defect weight" (T08), "Bug flow" (T10), "Repeated status cycles" (T14, if a dict), "Open bug age (weeks)" (T09, age columns). Scalar cards (only when numeric): "Behavior verified", "Critical behavior verified", "Manual proof completeness", "Rejected-bug cohort rate", "Reopen rate", "Time to first fix", "First-attempt pass rate", "Current pass rate", "Flaky evidence rate", "Retry rescue", "Unexplained failure rate", "Automation risk coverage", "Duplicate execution", "Reused evidence".
3. "Trends": sparkline cards for T01, T10 opened, T10 closed, T11, T12, T13, A01, A02, A03, A04, A05, A09, A10 (shown only with 2+ consecutive daily snapshots; the rest go to "History not yet sufficient").
4. "All metric values, formulas, samples and sources" (details).
5. "Tests by task (pyramid)": feature groups "Feature X -- stories: N" (`[ARCHIVE]` badge). Each story: head line (instances, failures and triage, delivery_ready, "left with you", awaiting, MR, bugs); mini cards "The story's traffic light", "The story's pyramid", "Left with the person"; "Test runs:"; "Bugs of this story"; level groups "Unit autotests", "Component autotests", "API autotests", "Integration autotests", "UI autotests (e2e)", "level not recorded"; "Functional testing (agent)"; "Blocked by the stand" (ENV_ISSUE); "With the person" (handed tests, planned manual); "Not run by design" (unreachable / deferred).
6. "Delivery, jobs, obligations and lifecycle evidence" (collapsed details): "Remaining checks: N" alert table; "Recorded verification" table (planned rows, executed instances, manual planned and executed, verified, failed, unverified, env-blocked, deferred) with conditional "Before/after comparisons"; "Task lifecycle"; "Delivery blockers and related findings"; "Behavior coverage -- by gap"; "Manual evidence"; "Case lifecycle proposals"; "Environment preparation jobs"; "Projection stale" alert; "Case-version proof gaps" alert.

**Cost** (`_tab_cost`, then `render_widgets` C, then `tab_estimates`):
1. Summary cards: "factory spend, this project" (or "factory spend, known subtotal (floor)"); one card per story (title = story id; price range or figure; "where the story stands" chart); "tokens, this project's sessions"; "orchestrator token share"; "human wait"; "sum reconciliation" (check / cross / ?).
2. Notes and alerts (conditional): reprice note; "Historical attribution recovered..." note; "Stale cost files" alert; "Factory findings -- cost capture"; "Incomplete external cost"; "Sessions of parent directories -- not this project".
3. "Token composition": "Hot cache share: X%" donut plus legend (input, output, cache read, cache write 5m, cache write 1h).
4. "By task": task, sessions, time, tokens, estimated known USD, completeness.
5. "By agent": agent, calls, turns, tokens, "transcripts at catalogue rates", "the CLI's charge", price, records.
6. "By model": model, calls, in, out, cache read, cache write, pricing, known subtotal.
7. "External consumers" (conditional): consumer, invocation, task, receipt, remote cost.
8. "By day": day, sessions, tokens, cost, human wait.
9. "Top tools": tool, calls.
10. Metric widgets: scalar cards "Human wait" (C04), "Activity time" (C05), "Time to first test" (C07), "Cost drift" (C10), "Monetary ROI" (C15, if numeric); widgets "MMRE and PRED(25)" (C11) and "Automation time benefit" (C14, if a dict); "Quality and outcomes" bars "Estimate revisions" (C12); trends "Tokens", "Estimated USD", "Human wait", "Activity time", "Requests/tools/rework · rework usd", "Time to first test", "Tokenomics band hit", "Cost drift", "MMRE and PRED(25) · MMRE", "· PRED25".
11. Estimates (`tab_estimates`): with no precedents, "Estimates (by cost)" empty note. Otherwise "Estimates at a glance" (cards "$-band hit rate" donut and "$-band vs fact (median)" dumbbells), "Precedents" table (task, date, size forecast to fact, scenarios range to fact, cost forecast to fact, days, re-estimation, drivers, obligations), "Revision matrix", "Divergence causes (Pareto)".

**Factory** (`tab_factory`, then `render_widgets` F):
1. "The factory at a glance": "Findings about the factory and deferred decisions" (donut), "Age of the open ones" (age columns), "Next actions".
2. "Findings about the factory: N open (+ M fixed)" table (id, essence, scope, created, age).
3. "Deferred factory decisions: N" details table (id, essence, marker, trigger).
4. "Factory health" cards: "marathon dispatches (>80 turns)", "gate_block", "unsafe_completion", "dispatches ended incomplete", "orchestrator share of the cost", "repair rounds", "retries" (if F05 available), "rejected handoffs" (if F02 has rejects); plus "manifest bookkeeping" line (if F07 issues).
5. "Recorded test health" details (quarantine, active red_lock, open DEBT, overdue DEBT; last upkeep report flags).
6. "Host mechanism receipts" details.
7. Metric widgets: scalar card "Long dispatches" (F04); trends "Rejects by role · rate", "Blocked/unsafe handoffs · gate block", "· unsafe completion", "Long dispatches", "Retries · retries", "Orchestrator shares · token percent", "· cost percent".

Not drawn as widgets (catalogue details only): T06, A07, A08 (the code says "duration noise" and "duplicated"), C03, C06, C09 (as its own card; estimates dumbbells cover it), C13 (Pareto covers it), F01 (donut uses registries), F06 (lifecycle table is in Testing), F07 (line only), F09 (banner line, not a metric value).

## Q3. Metric catalogue

Source: `references/metrics/catalogue.json` (48 entries, counted by grep `"id": "[TAFC][0-9]+"`), per-group `references/metrics/{testing,automation,factory,cost}.md` (headings match). Groups: **Testing 14 (T), Automation 10 (A), Factory 9 (F), Cost 15 (C) = 48.** Mismatch: `design/dashboard-metric-coverage.md` and `design/dashboard-design-contract.md` say 47 with 8 Factory; F09 was added later. `metrics_projection.py::compute` initialises an entry for every catalogue row (F09 has no value, "not computed here"). `dashboard_widgets.py::render` comment says "All 48".

| ID | Name | One-line meaning |
|---|---|---|
| T01 | Behavior verified | share of current-task obligations evidenced by reducer |
| T02 | Critical behavior verified | T01 restricted to P0/P1 |
| T03 | Test outcomes | unique instances per status, by task/level/repo/owner |
| T04 | Test pyramid | T03 counts by recorded level |
| T05 | Manual proof completeness | approved manual-agent cases with full evidence |
| T06 | Open obligations and regression | counts by kind/status/age; regression "not run by factory" |
| T07 | Bug snapshot | unique bugs by severity and status |
| T08 | Area defect weight | weighted bug sum per area (8/5/3/1) |
| T09 | Bug age | age in days of open bugs |
| T10 | Bug flow | bugs opened and closed in window |
| T11 | Rejected-bug cohort rate | window-created bugs with Rejected disposition |
| T12 | Reopen rate | Fixed to Reopened share |
| T13 | Time to first fix | median days created to first Fixed |
| T14 | Repeated status cycles | bugs with 2+ verified reopen transitions |
| A01 | First-attempt pass rate | first conclusive attempt passes |
| A02 | Current pass rate | snapshot pass share of automated instances |
| A03 | Flaky evidence rate | identities with both pass and fail |
| A04 | Retry rescue | fail then pass under same fingerprint |
| A05 | Unexplained failure rate | failures without valid red_lock bug |
| A06 | Automation risk coverage | P0/P1 obligations with sufficient automated links (design metric) |
| A07 | Run duration and volume | job count, execution seconds, median |
| A08 | Test health | quarantined, red_lock, open DEBT, overdue DEBT |
| A09 | Duplicate execution | re-runs of current passing instances |
| A10 | Reused evidence | instances satisfied by earlier receipt |
| F01 | Findings and DD | open/closed counts and age |
| F02 | Rejects by role | unique rejected handoffs by role/reason; rate |
| F03 | Blocked/unsafe handoffs | gate_block and unsafe_completion counts |
| F04 | Long dispatches | dispatches with more than 80 model requests |
| F05 | Retries | parent_retry share, split by retry_reason |
| F06 | Blockers and lifecycle | blocked, paused, halted tasks |
| F07 | Projection/evidence health | stale projections, missing proof links |
| F08 | Orchestrator shares | orchestrator token share and cost share |
| F09 | Orchestrator share over the limit | stories above `retro.orchestrator_share_max` (default 0.35) |
| C01 | Tokens | normalized categories by activity, role, model, UTC day |
| C02 | Estimated USD | tokens times rate / 1e6 |
| C03 | Reconciliation | activity, role and model sums of one request set agree |
| C04 | Human wait | answered question waits (uncapped) plus capped turn gaps |
| C05 | Activity time | capped (120 s) gap sums within activity segments |
| C06 | Requests/tools/rework | requests, tools, rework USD via parent_retry |
| C07 | Time to first test | first behavioral execution minus S0 start |
| C08 | Tokenomics band hit | fully priced tasks inside the size's USD band |
| C09 | Band vs actual | per size: band and median complete USD |
| C10 | Cost drift | median of (actual minus upper band) / upper band |
| C11 | MMRE and PRED(25) | upper-band benchmark error statistics |
| C12 | Estimate revisions | counts of (initial, final) size pairs |
| C13 | Divergence drivers | counts of recorded driver labels |
| C14 | Automation time benefit | modeled hours avoided minus authoring and maintenance |
| C15 | Monetary ROI | (counterfactual minus actual) / actual |

## Q4. Capture, attribution, unknowns, rates

**(a) Usage sources and capture paths**
| Path | Source and fields | Code |
|---|---|---|
| Claude main transcript | host `transcript_path` on hook event; assistant `message.usage` (input, output, cache_read_input_tokens, cache_creation_input_tokens, cache_creation.ephemeral_5m / 1h); model from `message.model`; key `requestId` or `uuid`; `<synthetic>` skipped; `usage.iterations` split per model | `cost_capture.py::scan_file`, `value_usage`, `add_usage` |
| Claude subagents | `<stem>/subagents/agent-*.jsonl` plus `.meta.json` (name, purpose); rows marked isSidechain are counted in agent files | `cost_capture.py::_capture`, `scan_file` (own_chain), `test_cost_capture_subagent_usage` |
| SubagentStop | `agent_transcript_path` names the child file; the capture writes the parent's cost file | `cost_capture.py::_choose_subagent_transcript` |
| Codex rollout | `rollout-*.jsonl` (hook `transcript_path`; `host_adapter.py` checks the `rollout-` prefix); `session_meta` id replaces session id; `token_usage_record` rows keyed by `response_id`, thread must match; input minus cached, cached as cache read, output (reasoning included); diagnostics for unsupported rows; adapter `codex-response-usage-v1` | `codex_usage.py::scan`, `metadata`, `cost_capture.py::main` |
| Driver journal (headless `claude -p` role and conductor sessions) | `artifacts/<task>/state/driver-runs.jsonl`: session_id, num_turns, `total_cost_usd` (the CLI's charge) | `driver_journal.py::parse_driver_runs`, `root_charged` |
| External consumers | `external-agent-calls.json` and `cost.external_agent_forms` matched by shell command; `__external__:` keys; statuses pending, available, unavailable | `cost_capture.py::external_forms`, `merge_external_calls` |
| Historical recovery | `recover_codex_usage.py` (HistoricalImport event) | `recover_codex_usage.py` |

Transcript location: the host supplies `transcript_path`. Claude names its per-project folder by slugging the directory (`cost_capture.py::project_slug`). Codex writes under a dated folder, so its scope is "unknown" (`session_belongs_to`). Negative control: a grep for `CODEX_HOME` or `.codex/sessions` in `scripts/` gave no hit, while the same run found `rollout-` in `host_adapter.py`. The Codex path is therefore taken from the event, not hard-coded.

**(b) Attribution unit and mechanism**
- Unit: session, then task, activity (story, doctor, onboarding, unclassified), agent, model, UTC request day. Labels are built in `dashboard_cost_groups.py::group` (FIXED_LABELS: Unclassified, Doctor, Onboarding, Environment-Maintenance, Collect).
- Session to project: slug of transcript folder must equal the project or sit under it (`session_belongs_to`; "parent" sessions are excluded).
- Session to task: (1) a driver journal that names the session binds the whole session to that task (`factory_dashboard.py::task_binding`); (2) otherwise timeline markers: writes into `qa-factory/artifacts/<task>/` and `log_append --task` (`cost_capture.py::task_at`). Preamble stays "(no task)".
- Activity: explicit start and end intervals (`activity_binding`). For stories only, the gap between two segments of the same story, or the tail, is sticky (`sticky_activity_binding`).
- Stage: `factory_dashboard.py::orchestrator_by_stage` places F09 orchestrator requests by the story's stage clock from `pipeline.json`.

**(c) Subagents, resumed agents, waits, gaps**
- Subagents: each file is priced separately; `agents[]` lists them all.
- Resumed agents: `scan_file_incremental` keeps a checkpoint. It rebuilds on truncation, inode change, forms change or reader-stamp change. The usage-lost guard re-reads from 0 (`test_cost_capture_resumed_agent`).
- Question waits: a question tool call (`claude.person_question_tools`) is paired with its tool_result; span counted uncapped ("measured"). Other turn gaps are capped at `cost.human_wait_cap_s` (default 1800). If not measured, a named floor is shown (`human_wait`).
- Role gaps: `cost_capture.py::incomplete_roles` flags `agents[]` entries with zero tokens and journal `subagent_stop` lines with no file (matched by role_name, distinct dispatch ids). Shown on the task cell as "incomplete agents", never as a silent sum.
- Cost gap rows: `dashboard_cost_groups.py::gap_places` puts a gap on the label of its activity. A gap with no rows is attached once per document (`attach_rowless_gaps`).
- Stale files: `cost_capture.py::session_verdict` and `recapture_stale`. The tail rule flags a file when an assistant usage row lies past the checkpoint offset (B-228). Files not recomputed are listed in a "Stale cost files" alert.

**(d) Unknown usage shown as**
- USD: "known subtotal (floor)" label, "pair_text" range while the two records differ, "no session of this task has a record" when nothing is known. Unpriced model: cost null, tokens counted, "missing exact model/category prices".
- Human wait: "Unknown" card value when not measured.
- Reconciliation: "?" when unknown, "✗" on mismatch.
- Metric statuses: available, partial, unavailable, no_data, not_applicable, pending (`metrics_projection.py`); C02 "never total label" on missing price.
- Tariff unconfirmed: "public reference / override -- tariff unconfirmed" label.

**(e) Rates and money sources**
Order in `cost_capture.py::resolve_rate`: (1) `config.json` `cost.rate_overrides` (exact id or alias); (2) bundled `references/model-rates.json` (exact id or alias, date and provider window, `verified_at`, `source_url`); (3) legacy `cost.model_prices` (longest substring, only for a model that neither (1) nor (2) knows); (4) unpriced. Every cost file is re-priced at read (`factory_dashboard.py::main`). Bands: `references/tokenomics-baseline.json`. Second money record: the CLI charge in `driver-runs.jsonl` (`task_price` range or agreement).

**Test files (one line each)**
- `test_cost_capture_ownership`: cost pass reads only this project's transcripts (I-93).
- `test_cost_capture_role_gaps`: role gaps matched by role_name and count.
- `test_cost_capture_hot_path`: debounced capture never renders; Stop renders once, lock not held.
- `test_cost_capture_nonfactory_summary`: a non-factory session writes a one-line summary, ledger collapsed.
- `test_cost_capture_settled`: a session that has ended is final; state derived at render.
- `test_cost_capture_iterations`: fallback request priced per message (CD1-9).
- `test_cost_capture_lock_scope`: dashboard refresh runs after the cost lock is released.
- `test_cost_capture_question_wait`: question waits measured, uncapped.
- `test_cost_capture_resumed_agent`: resumed agent usage never lost.
- `test_cost_capture_recapture`: `--recapture` / `--all-stale`; foreign sessions marked not recomputed.
- `test_cost_capture_sticky_attribution`: gaps within a story belong to it.
- `test_cost_capture_tail`: missed tail detected by usage past checkpoint (B-228).
- `test_cost_capture_subagent_usage`: subagent usage not parsed as zero.
- `test_cost_capture_start_turn`: the turn that starts an activity belongs to it; state folders are not tasks.
- `test_dashboard_task_binding`: journal-named sessions bound whole to a task; one price per task.
- `test_dashboard_cost_gap_rows`: a role's gap shown once, on its own rows.
- `test_dashboard_restore`: trend gaps break series; partial cost is not green; all 60 named cases shown.
- `test_dashboard_task_row`: a driver story is one By-task row with money and time; tag-only sessions named unbound.
- `test_dashboard_task_price`: one price asked per task; range while records differ; By agent columns add to price.
- `test_dashboard_events`: approved cases shown before automation; partial price is not a whole cost; unknown external named; latency not rendered.
- `test_dashboard_cost_widgets`: By-activity section gone; other-directory sessions apart; incomplete-agents mark; token composition card; not-recomputed alert.
- `test_dashboard_single_source`: "single source" is information, never a finding.

## Q5. Design contract and signal policy

- Restore, do not redesign: palette `#101216`, `#14171c`, `#2297F6`, `#2dd4a0`, `#FDB022`, `#F9303C`, `#C084FC`; pill tabs; donuts; pyramid; obligation and age bars; dumbbells.
- Hierarchy: feature, story, level, check; API and Component kept separate; stories never merged.
- Disclosure: groups with any non-green case open; all-green groups collapse; every case row shows ID, name, status, evidence or reason; missing evidence is never green.
- Obligations are "Remaining checks / Waiting for condition / Ready to perform", readiness only from a recorded trigger.
- Removed: By activity, Cadences, ping-pong inference, hand-authored trends. ROI is conditional.
- Thresholds: none default to demo values; illustrative Terra prices are never production defaults.
- Signal rules: deterministic, event-driven, no LLM. Each rule has metric, direction, threshold, window, min sample, recovery. Absolute vs trend; trend compares complete non-overlapping windows; percentage points.
- Built-in rules: `legacy-estimate-v1` (three latest completed fully priced same-size precedents above or all below the band); `hot-cache-v1` (hot-cache share under `metrics.hot_cache_min_percent`, default 90; sessions and labels under 200,000 tokens not counted; one signal per task label).
- Lifecycle: active, verifying (after human ack via `metric_signals.py --ack`), resolved (only after recovery samples). Missing data gives "not_evaluated", never zero or all-clear.
- Acceptance: 60 named cases reconcile to 50 passed, 2 failed, 2 blocked, 6 not run (story counts 32/18/10); contrast 4.5:1 normal, 3:1 large; widths 1160, 736, 390, 320.

## Q6. Known problems recorded in the design documents

- **Cause:** commit `c9c956b4` replaced graphics with catalogue tables (`dashboard-design-contract.md`, `dashboard-cost-repair-plan.md`). Restored in 0.7.x per the implementation record, with the mock still illustrative.
- **Codex gap:** no `state/cost/` or activity evidence in the inspected run, so cost was unavailable, not zero. `activity_capture.py` returned silently without a session identity (`dashboard-cost-repair-plan.md`). Readiness covered only the Claude adapter. The repair plan says codex usage is implemented; live host acceptance is not.
- **Pricing:** Terra or standard API reference prices, not subscription bills (`codex-scout-reliability-plan.md`, P1 defaults for a fresh install). Open: an unknown model yields partial USD.
- **Historical import (0.7.x record):** 81 responses, 10,784,922 tokens, subtotal $2.7986828 (doctor $0.369212, onboarding $0.9425888, story $0.0924484, unclassified $1.3944336). Original activity receipts are missing, so the attribution is partial.
- **Validation record:** 74 of 74 test modules passed; install smoke passed; Chromium widths passed. Not certified: installed and trusted host workflows, real child delivery, compaction and interruption, paired Claude and Codex acceptance (`dashboard-release-validation.md`). The neighbour task ran an older cached plugin; `--hygiene` flagged new files because the inventory is `git ls-files`.
- **Coverage:** 42 demo metrics and 5 unavailable (T12, T13, T14, C14, C15) in the mock. Reopen, first-fix and ROI must become real widgets once inputs exist (`dashboard-metric-coverage.md`).
- **Count mismatch:** 47 in design, 48 in catalogue (F09) -- see Q3.
- **Open limits in code/docs:** B-195 (a session touching several labels counted whole under each); B-222 (a per-call root where no session falls is priced as running totals); TP1-15045 A07 duration noise (43 of 76 run blocks ended before start); I-93 (foreign sessions inflated totals, fixed in 0.7.15); cmp1 family rate 1.5x priced known models, fixed by the precedence order.

## Trail

Globs: `qa-factory/design/**`, `qa-factory/references/metrics/**`, `qa-factory/scripts/tests/test_cost_capture_*.py`, `test_dashboard_*.py`, `test_factory_dashboard_*.py`, `**/*dashboard*`, `**/*{backlog,finding,known,issue}*` (repo-wide). Greps: `^(def |class |[A-Z_]+ = )` over factory_dashboard.py, cost_capture.py, dashboard_widgets.py, codex_usage.py, dashboard_cost_groups.py, metric_signals.py, metrics_projection.py; `<h2|<h3|card\(` and `summary>|<th>` in factory_dashboard.py; `factory-dashboard\.html|dashboard-refresh\.json|...` and `refresh_project|dashboard_refresh|factory_dashboard` repo-wide (excluding tests); `cost_capture` in `*.json`; `transcript_path|CODEX_HOME|rollout-` in scripts; `def test_` in test_dashboard_*.py; `F09|catalogue.json|def project` in metrics_projection.py; `"id": "[TAFC][0-9]+"` count in catalogue.json; `Dashboard` in design/*.md.
Files read: qa-factory/design/dashboard-design-contract.md, dashboard-cost-repair-plan.md, dashboard-release-validation.md, dashboard-signal-acceptance.md, dashboard-metric-coverage.md, metric-signal-policy.md; qa-factory/references/metrics/catalogue.json, cost.md (other group files by heading grep); qa-factory/scripts/factory_dashboard.py (main, tab_automation, tab_cost/_tab_cost ranges, tab_factory, factory_health, orchestrator_shares, tab_estimates, estimate_signals, LEVEL_LABELS, delivery_summary_html, story-card block); dashboard_widgets.py (whole file); dashboard_refresh.py (whole file); cost_capture.py (header, project_slug, resolve_rate, _capture, main, _after_capture, scan_file usage bits, task_at, activity_binding, sticky_activity_binding, incomplete_roles, _session_scope_ok); codex_usage.py (header and scan); metric_signals.py and metrics_projection.py (headers and project); driver_journal.py (header, root_charged); hooks/hooks.json (event names); scripts/tests headers for the 22 test files. Also read: design/codex-scout-reliability-plan.md and codex-repair-acceptance.md (grep only), design/codex-compatibility-audit.md (grep only), references/install-paths.json (grep only).

## Not done

- Not read in full: `metrics-contract.md`, `activity_capture.py`, `retro_numbers.py`, `driver_runner.py` (Codex tariff path), `task_price` (status constants), `story_progress.py`, `host_capabilities.py`, `hooks/codex.json` event names, the full bodies of `tab_estimates` and `_tab_cost` beyond the sections named. Anything here outside those spans is from grep hits, not from reading.
- Not traced: which callers reach `validate_artifacts`, `environment_preparation._refresh_projection`.
- Not verified: live state of any project; no claim about the current rendered page.
- Size: the dispatch asked for about 2,500 words with full enumeration. The CLAUDE.md final-message cap (2,000 characters) cannot hold that enumeration, so I kept the digest whole per the scout rule; the Lead decides whether to accept the length.
- No journal.py accept or reject was run; no verdict is given.

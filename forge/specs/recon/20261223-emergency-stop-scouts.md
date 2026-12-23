# Emergency stop: the scout digests, verbatim (L-582NRG)

Saved by the Architect from the hand-backs of 23.12.2026.

## t-10837NRG: where an emergency stop can stand in the factory code

Digest (scout t-10837NRG, read-only; all keys are path::symbol, no line numbers; base: factory/ in the working tree)

1. Entry: cmd/factory/main.go::run loops commands(), calls each entry's check, then its run. Project commands pass through cmd/factory/project.go::project (openStore, then prepare, then fn). Not through project: version, install (installPackage), host_adapter (adapter), exit_check (checkExit). A stop check fits in run (all commands) or project (all project commands). Each tool package has its own Run: tools/free/free.go::Run, knowledge.Run, journal.Run, collect.Run, dashboard.Run, host_adapter/adapter.go::Run.

2. Time: tools/free/state.go::writeRow sets `at` (RFC3339Nano, UTC) on every row it writes. Start time = `at` of the first row, kind "start", written by free.go::startLocked into <work>/free/<id>/stages.jsonl (state.go::rowsFile, place). Yes, seconds since start can be computed from the record alone (state.go::at). The journal's free_start event also has At (journal.go::Start).

3. Row kinds: stages handed = stage_start (next.go::hand). Returns = gate_return (run.go::giveBack, at most one per stage). Gate results = gate (run.go::gate). Questions asked = waiting (ask.go::park) plus questions/<n>.json (ask.go, the question-file writer, with `at`). Carried when unattended = carried (ask.go::carry). Ends: done (run.go::stages), stopped and dead_end (run.go::deadEnd). Others: start, resumed (state.go::claimRows), saved, doubted, debt, knowledge_dropped.

4. Spend: dashboard/capture.go::Capture reads journal.Accounting, then for each session hostadapter.Transcripts (host_adapter/transcript.go), then Transcript.find and candidates, then ReadTranscript (transcript.go, called via capture.go::readOne). Child files: Found.Children (capture.go::children). The session id comes from host_adapter/adapter.go::Session, which reads the env var named by the profile's session_id_from; only cmd/factory/project.go::prepare calls it, and only for records=true commands. If empty, journal.go::session writes "printed:<id>" and transcript.go::find matches by the printed id. In 1.1.0 the factory launches nothing, so the id must come from the harness process env (inference, not measured).
 - Claude Code (data/hosts/claude-code.yaml): session_id_from env:CLAUDE_CODE_SESSION_ID; transcript.place "~/.claude/projects/*/{session}.jsonl"; transcript.children "{stem}/subagents/*.jsonl"; form.at "timestamp", form.usage "message.usage", form.kinds (in, out, cache_read, cache_write, cache_write_1h, cache_write_total), form.spawn_tools ["Task","Agent"].
 - Codex (data/hosts/codex.yaml): session_id_from env:CODEX_THREAD_ID; transcript "unknown: no rollout read (N8)". No place, no form, so no spend is read.

5. The record does not hold the session. The start row holds only mode and ticket (free.go::startLocked). The session is in the journal free_start event (journal.go::session; Mark.Session in journal.go). The dashboard links request to session through journal Marks (capture.go::Capture, units, callers), not through the record.

6. next.go::next -> runner.lead -> leadOn -> gateHanded -> gate. A repeat `next` while a stage is out is neither refused (agentLed checks state only) nor a repeat of the same brief. If there are problems and no return yet, run.go::giveBack writes gate_return and next.go::hand writes a new briefs/<n>-<stage>.md (attempt+1, returned). Otherwise a gate row is written and the stages advance. I did not run this against an empty work folder.

7. Grep (?i)subagent|launch|delegat|sub-agent|spawn|agent on data/assignments.yaml: matches in the reporter text, the case author, the analyst's deep-look text, the fix-round text, the agent_led text ("if the harness can launch an independent critic"), the free_plan performer text ("Another agent with a fresh context"), the retry text ("as a fresh agent"), the stage brief door ("Give this brief file to a subagent with a fresh context ... If you have no way to start a subagent, do the step yourself"), and a file-permission line ("the agents may create ..."). None forbids or counts a stage's launches. Control: the same pattern on tools/free/brief.go gave 0 matches, and on assignments.yaml it gave matches, so the search works. Counting of nested subagents exists only in dashboard transcript reading (spawn_tools, Child depth).

Not done: record_cli.go and exit_cli.go bodies; the Run bodies of knowledge, journal, collect; the said-file rows (writeSaid); gate behaviour on an empty folder; no tests run; tools/local read only by grep count; no live-state check (no process or hook measured). Reply length held near the 2,000-character cap by compression.

Trail:
Globs: factory/tools/free/*.go; factory/tools/dashboard/*; factory/tools/host_adapter/*; factory/data/hosts/*.yaml; factory/cmd/factory/*.go; factory/tools/local/*.
Reads: cmd/factory/main.go; cmd/factory/project.go; tools/free/run.go, next.go, free.go (1-250), ask.go (418-467), state.go (1-100, 530-580); dashboard/capture.go (84-203); data/hosts/claude-code.yaml, codex.yaml; data/assignments.yaml (70-82); measure/runs/20261223-emergency-stop/notes.md (grep only).
Greps: ^func and "kind" values in tools/free (non-test); \bat\b|time\. in tools/free; ^func and Session in host_adapter; hostadapter\.Session\(, printed:, journal session; "running"|"unattended"; Again|Twice|Repeat|Same|Out|InFlight in tools/free tests (no match); (?i)subagent|launch|delegat|spawn|agent on assignments.yaml and brief.go.

## t-10838NRG: world practice on budget ceilings and kill switches for agents

t-10838NRG scout report. Nothing written, installed or logged in.

Labels: `full` = page text read by me; `extract` = fetch tool answered targeted questions from the page (not my own full read); `by summary` = catalogue's summary/FAQ only (every Gifts of Prometheus transcript stops at ~0:30-0:55 behind a login). Only one verbatim quote in the report (my quoting limit is one per reply); the rest is paraphrase.

| # | practice | where | what the source says | read |
|---|---|---|---|---|
| 1 | Turn cap + money cap in the harness | code.claude.com/docs/en/agent-sdk/agent-loop | `max_turns`, `max_budget_usd`, both unlimited by default. Result subtype `error_max_turns` / `error_max_budget_usd`. Budget is compared after each response, so spend overshoots by one response plus running subagents; subagent spend counts | full |
| 2 | Stop by signal | code.claude.com/docs/en/headless | SIGTERM: exit 143, current turn left unfinished with no result, command trees killed; SIGINT/`interrupt()` ends the turn first. Waiting on background work is capped at 10 min, its partial result dropped | full |
| 3 | Turn cap with fallback handler | openai.github.io/openai-agents-python/running_agents/ | `max_turns` raises `MaxTurnsExceeded`; a `max_turns` error handler returns a controlled answer; `None` disables | extract |
| 4 | Step (super-step) cap | docs.langchain.com/oss/python/langgraph/graph-api; .../errors/GRAPH_RECURSION_LIMIT | `recursion_limit`, default 10,007 since 1.1.4; `GraphRecursionError`. Usually a cycle, but: "complex graphs may hit the default limit naturally" | extract |
| 5 | Composable stop conditions | microsoft.github.io/autogen/stable/.../tutorial/termination.html | Max messages, token usage, timeout, external stop; AND/OR; checked once after each agent response | extract |
| 6 | Iteration cap forcing an answer | docs.crewai.com/en/concepts/agents | `max_iter` 20, then the agent must give its best answer; `max_execution_time` seconds; `max_retry_limit` 2 | extract |
| 7 | Loop detection by pattern | docs.openhands.dev/sdk/guides/agent-stuck-detector | On by default: same action+observation 4+, same action erroring 3+, monologue 3+, ping-pong 6+, repeated context errors | extract |
| 8 | Run-level cost guard that steers | giftsofprometheus.com/talks/finops-for-ai-agents-who-spent-all-the-tokens (5:46, 16:23) | Budget per run, not per model call; guard watches share spent and burn rate; compaction, trimming, loop detection and a "be brief" steer come before a hard stop; preview mode evaluates without enforcing | by summary |
| 9 | Kill switch as a flag | giftsofprometheus.com/talks/agents-need-feature-flags | Per agent and per tool; subagents pass the same middleware; a running process sees it at its next decision point, no restart | by summary |
| 10 | Budget of actions, enforced outside the agent | giftsofprometheus.com/talks/give-the-agent-a-budget-not-a-token (8:26, 15:30) | Rate limits per resource in a webhook/proxy the agent cannot spoof; inside the limit no approvals, over it a human decides | by summary |

**Framework versus caller**
- Framework: rows 1, 3, 4, 6, 7; row 5 (caller declares, framework checks at agent-response boundaries).
- Caller/infrastructure: wall-clock for a whole run (no such option on the Claude or Codex pages read; a supervisor plus signal, row 2); external stop; rows 8-10; per-agent timeouts and duplicate-run locks (talk agents-in-orbit-workflows-not-autopilot, 9:06, by summary).

**Work done when a cap fires**
- Claude SDK: no final text; cost, usage, turn count and session id kept on every subtype; resumable; single-shot `query()` raises, nonzero exit.
- OpenAI Agents: items so far in `exc.run_data`, session history kept; resume after the cap not stated.
- AutoGen: next run continues where it stopped; conditions need reset.
- CrewAI: forced "best answer"; time-cap behaviour not stated.
- LangGraph, OpenHands: state at fire not stated on pages read.

**Warnings against a ceiling**
- Row 4 quote; LangGraph's default now sits at 10,007.
- Row 8: hard stop is the last resort; authors claim steering raised completed runs 67% to ~96% versus plain throttling.
- Claude SDK: a turn cap without room for the final turn ends with no answer.
- OpenAI: tools can finish though the agent runs out of turns before answering.
- OpenHands issue 762 (by summary, search snippet): hardcoded thresholds, false positives on polling.
- Opposite failure: agents stop too early; an outside watchdog keeps them going (talk what-does-done-even-mean..., by summary).

**Codex CLI** (config reference read as extract in two halves; CLI reference's last 10,909 chars unread)
- Turn limit: not documented in what I read.
- Token budget: keys `features.rollout_budget.enabled` (off by default), `.limit_tokens`, `.reminder_at_remaining_tokens`, and `goals.max_goal_token_budget`; behaviour at the limit not documented in what I read. Money budget: none.
- Run timeout: not documented. Only `stream_idle_timeout_ms` 300000, MCP `tool_timeout_sec` 60, `background_terminal_max_timeout` 300000.
- Logs: rollout files persist unless `--ephemeral`; official pages give no path. `CODEX_HOME` defaults to `~/.codex`; example `~/.codex/history.jsonl`; `log_dir` `$CODEX_HOME/log`. `$CODEX_HOME/sessions/YYYY/MM/DD/rollout-*.jsonl` comes from a user-written issue (openai/codex #2288), not docs. Incremental writing: not documented. `codex exec --json` streams events; `turn.completed` carries token usage. Local install not inspected.

Instruction-like text seen, not followed: giftsofprometheus.com/agent offers a prompt telling an agent to npm-install its CLI; Claude docs pages carry a header pointing agents to a search endpoint.

snag: dispatch allows ~700 words, CLAUDE.md caps a final message at 2,000 characters -> this report exceeds the cap -> state the cap per dispatch.

trail:
- Catalogue searches (`giftsofprometheus.com/?q=`): kill switch (2), budget (80, page 1), cost limit (61, page 1), max turns (3, none relevant), runaway agent (3), timeout (15), loop detection (4), circuit breaker (6), watchdog (2).
- Catalogue pages: /, /agent, talks: finops-for-ai-agents-who-spent-all-the-tokens, give-the-agent-a-budget-not-a-token, agent-harness-primitives-loop-control-and-trust-over-black-box-models, agents-in-orbit-workflows-not-autopilot, what-does-done-even-mean-agents-and-paperclip-s-liveness-model-dotta-paperclip, agents-need-feature-flags, high-context-agent-runtimes-declarative-budgets-and-legacy-system-reliability, building-deterministic-infrastructure-for-non-deterministic-ai-agents.
- Docs: the URLs in rows 1-7; learn.chatgpt.com/docs/config-file/config-reference (two offsets), /docs/config-file/config-advanced, /docs/non-interactive-mode.md, /docs/cli/reference; github.com/openai/codex/issues/2288.
- Web searches: catalogue name; Codex exec session rollout files; OpenHands max_iterations/stuck detector; Codex `~/.codex/sessions`.
- Not opened: Aider, YouTube transcripts, remaining search-result pages.

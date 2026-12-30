# Emergency stop of the factory: what was measured before the design (W-706NRG, L-582NRG)

23.12.2026, the Architect, session fb76fde5, the owner's computer, Claude Code (desktop app).

## What already bounds a request (read in code at 359cc682, `factory/` equal to origin/main db6253ae)

- One return per stage: `factory/tools/free/run.go` (`returned`, `giveBack`); after it a debt row and the request goes on.
- A ceiling on the number of checkers at T1: `factory/tools/free/gates.go` ("`checks` holds %d checkers, at most %d").
- Not bounded by any code: the turns and time inside one stage's subagent, the leading agent itself, the request's total spend.

## Is the spend readable while the request runs (Claude Code)

Command: a Python reading of `~/.claude/projects/*/fb76fde5-2286-4d2b-ba43-03af3d0df109.jsonl` and of the files under its `subagents/` folder: the modification time against the clock, and the sum of `message.usage.output_tokens` per file.

Result at 23.12.2026 about 00:42Z:
- the main transcript was modified 0 s before the reading (6,238,816 bytes): it is written while the session runs;
- 6 subagent transcripts; the one of a critic that was still running was modified 103 s before the reading and held 24 messages with usage, [private] output tokens so far.

So on Claude Code a check at a stage boundary can read what the request has spent so far, the subagents included. The factory's dashboard already reads these files after the fact (`factory/tools/dashboard/capture.go` through `hostadapter.ReadTranscript`).

Not measured: Codex (its session files during a run); what the harness's own turn and budget caps do when they fire (to be probed by a run before the design names them).

## What the Claude Code documentation says (read 23.12.2026 by a documentation reader; what a file says, not a measured state)

Pages under code.claude.com/docs/en: sub-agents, settings, cli-reference, headless, sessions, env-vars, tools-reference. The reader could read the env-vars and cli-reference pages only in part.

- A subagent definition file has `maxTurns`: "Maximum number of agentic turns before the subagent stops. When the subagent reaches the limit, Claude Code returns its output marked as partial, and Claude can resume it." The form of the mark is not documented.
- An interactive session has no documented cap on tokens, cost or wall time, per subagent or per session. `--max-turns` and `--max-budget-usd` exist in print mode only; a subagent's spend counts toward the budget; the exit code and the printed text at a cap are not documented.
- One launch of a subagent takes no turn cap or timeout of its own (the documented launch parameters are model, effort, name, isolation).
- A subagent can launch subagents, by default up to three layers below the main conversation; `CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH` sets the depth, 1 turns nesting off.
- Transcripts are "saved continuously"; subagents write their own files under the session's `subagents/` folder. The entry format is called internal and changing: the token fields measured above are not a documented contract.
- A shell call is bounded by `BASH_DEFAULT_TIMEOUT_MS` (120 s) and `BASH_MAX_TIMEOUT_MS` (600 s); a call that reaches it can move to the background in an interactive session.

What this means for the three options she took (the Architect's reading, for the goal document):
- Option 1 on Claude Code is `maxTurns` in a stage's subagent definition and the nesting depth; both are data a host-profile row can carry. There is no harness cap on tokens or time in a chat session, so those two ceilings can only be the factory's own check (option 2).
- Option 2 reads a file format the harness does not promise; the dashboard already depends on it, and the check must say "spend not readable on this harness" and fall back to time and steps, never guess.

## Wall time and steps of real requests (23.12.2026)

Command: `python -B measure/runs/20261223-emergency-stop/request_times.py C:/QAFactory/mybooks-runs`, output in `request_times.out`. Nine records, eight ended `done` (one holds two rows only). Seconds from the first row to the last: 185, 246, 529, 677, 774, 1083, 1826, 2010. Stages handed (`stage_start`): 2 to 11. Returns (`gate_return`): 0 to 2. Longest gap between two rows: 788 s. The span includes the wait for the person's answer (`waiting` rows: 0 to 2 per request). Tokens are not read by this script.

## Session id in a command's environment (23.12.2026)

In the Bash tool of the leading Claude Code session `CLAUDE_CODE_SESSION_ID` is set, 36 characters. Not measured: a subagent's shell, Codex (`CODEX_THREAD_ID`).

In a subagent's shell (an Explore agent launched from the leading session, one command, 23.12.2026): `CLAUDE_CODE_SESSION_ID` is set, 36 characters, and its first eight characters equal those of the leading session. So a factory command a stage's subagent runs sees the leading session's id.

## Second pass on two outside sources (23.12.2026)

A page reader fetched the Claude Agent SDK page agent-loop whole: `max_turns` and `max_budget_usd`, both "No limit" by default; subtypes `error_max_turns` and `error_max_budget_usd`; the result text is absent on them while cost, usage, turn count and session id stay and the session can be resumed; spend is compared after a model response arrives and subagent spend counts. This agrees with rows 1 of the world-practice digest. The Codex configuration reference (learn.chatgpt.com, 166,526 characters) was read verbatim only for its first 39,932 characters; the four budget keys of the digest were reported present only by the fetch tool's own summary, so they stay `by extract, not verbatim`.

## Tokens of the two 1.1.0 walks, from their built cost pages (23.12.2026)

Carrier: `walk_pages.out` (the text of `.light-factory/dashboard/index.html` of `C:/QAFactory/mybooks-runs/walk11-claude` and `walk11-codex`, read only; pages built 2026-12-23T00:03:27Z and 00:01:57Z by the 1.1.0 package there). Claude Code: 2 requests, 126 model requests, tokens total [private]M (in 252, out 111.1k); request r-1657dc69 [private] tokens and 25 model requests, request r-254e0a8f [private] tokens and 101 model requests; waiting for the person 22m55s; every row stands under "general chat", stages 0, launches 0, agents 0. Codex: every figure `unknown: no rollout read (N8)`. No rate for the model, so no price is shown.

## A repeated `free next` while a stage is out (23.12.2026)

Carrier: `repeat_next.out`. A copy of `C:/QAFactory/mybooks-runs/walk11-claude` in the scratch folder, the 1.1.0 binary installed there, a new request started, then `free next` five times while no stage wrote anything. Call 1: the planning brief, one `stage_start`. Call 2: a `gate_return` and a second brief, a second `stage_start`. Call 3: a `gate` row and a `dead_end` with the question retry or stop. Calls 4 and 5: refused with exit 1, no row, no brief. So a loop of calls ends at the person's question after three calls and two briefs; each brief handed is a `stage_start` row. Not measured: the same on the base branch w/walk-110 (its hand-out row differs), a stage other than planning.

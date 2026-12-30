# Claude Code: does one agent's own session transcript give usage per model request, with time and the commands it ran? (L-440AMX, L-430PKP)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Measured 2026-12-13 by the Architect session 5c534ac3 on its own transcript (Claude Code cloud session, Linux). One Python read of `/root/.claude/projects/*/$CLAUDE_CODE_SESSION_ID.jsonl`; requests deduplicated by `requestId` (else `uuid`), as the old factory's `cost_capture.py::scan_file` does.

| what was read | result |
|---|---|
| transcript named by `CLAUDE_CODE_SESSION_ID` | found: 1 file |
| records in it | 361 |
| model requests carrying `message.usage` | 35, each with a `timestamp` (35 of 35) |
| usage summed over them | input [private], output [private], cache read [private], cache write [private] |
| a Bash command the session ran, searched by its text | found in a `tool_use` record with its timestamp |
| child agent files in `<session>/subagents/*.jsonl` | 1 (the scout t-10248AMX) |

Reading: with no subagent at all, the one agent's own requests are in its session transcript, each with usage and a time; the commands it ran (a factory command would be one) are there too, so a bound can be found in the transcript or taken from the factory journal by time. Not measured: Codex or any other harness, a local CLI, Windows; a session after a compaction or a resume.

## Cost of the read (W-559AMX), measured 2026-12-13 a little later in the same session

One whole read of the same transcript by Python `json.loads` per line, timed by `time.perf_counter`: 1,648,500 bytes, 488 records, 8 ms. The read is done by code after the work, at display; it sends nothing to a model, so it adds 0 model tokens. Not measured: a transcript of tens of megabytes; the Go reader.

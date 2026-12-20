# Resumed launch: is the result line's usage cumulative? (L-548LOQ, W-673LOQ)

Date: 2026-12-20. Host: Claude Code 2.1.353 headless, `--output-format json`, model alias haiku, a scratch folder (no project).

Commands (scratchpad L-548LOQ-1):
1. `claude -p "Reply with exactly the word one." --output-format json --model haiku > r1.json`
2. `claude -p "Reply with exactly the word two." --resume <session of r1> --output-format json --model haiku > r2.json`
3. `claude -p "Run the shell command 'echo three' with the Bash tool, then reply with its output." --resume <same> --allowedTools Bash --output-format json --model haiku > r3.json`

Result lines (usage and total_cost_usd, verbatim numbers):

| line | num_turns | input | cache_creation | cache_read | output | total_cost_usd |
|---|---|---|---|---|---|---|
| r1.json | 1 | 2 | 11490 | 13939 | 3 | 0.00243909 |
| r2.json | 1 | 2 | 41 | 25428 | 3 | 0.0027032700000000002 |
| r3.json | 2 | 4 | 161 | 50993 | 77 | 0.0032843000000000004 |

Transcript of the same session (one row per assistant message id, usage verbatim):

| request | input | cache_creation | cache_read | output |
|---|---|---|---|---|
| 1 (launch 1) | 2 | 11490 | 13939 | 3 |
| 2 (launch 2) | 2 | 41 | 25428 | 3 |
| 3 (launch 3, tool call) | 2 | 57 | 25468 | 74 |
| 4 (launch 3, reply) | 2 | 104 | 25525 | 3 |

Findings:
- Token usage in a result line is the launch's OWN requests, not a running total: launch 2 equals request 2; launch 3 equals requests 3 + 4 (4, 161, 50993, 77).
- `total_cost_usd` IS a running total of the session: 0.00243909, 0.00270327, 0.0032843 (it only grows).
- So a resumed session's second sum compares the SUM of its launches' usage with the transcript's whole-session sum; the session's cost is its last launch's cost.
- journal.go::Spend reads per session each kind's LARGEST count (written as `estimate, not verified`, N8): on a resumed session it undercounts tokens. Fix in the same card.

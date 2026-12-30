# Resumed launch: is the result line's usage cumulative? (L-548LOQ, W-673LOQ)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Date: 2026-12-20. Host: Claude Code 2.1.353 headless, `--output-format json`, model alias haiku, a scratch folder (no project).

Commands (scratchpad L-548LOQ-1):
1. `claude -p "Reply with exactly the word one." --output-format json --model haiku > r1.json`
2. `claude -p "Reply with exactly the word two." --resume <session of r1> --output-format json --model haiku > r2.json`
3. `claude -p "Run the shell command 'echo three' with the Bash tool, then reply with its output." --resume <same> --allowedTools Bash --output-format json --model haiku > r3.json`

Result lines (usage and total_cost_usd, verbatim numbers):

| line | num_turns |
|---|---|
| r1.json | 1 |
| r2.json | 1 |
| r3.json | 2 |

Transcript of the same session (one row per assistant message id, usage verbatim):

The rows are private: each of the four requests has its input, cache creation, cache read and output counts.

Findings:
- Token usage in a result line is the launch's OWN requests, not a running total: launch 2 equals request 2; launch 3 equals requests 3 + 4.
- `total_cost_usd` IS a running total of the session (it only grows).
- So a resumed session's second sum compares the SUM of its launches' usage with the transcript's whole-session sum; the session's cost is its last launch's cost.
- journal.go::Spend reads per session each kind's LARGEST count (written as `estimate, not verified`, N8): on a resumed session it undercounts tokens. Fix in the same card.

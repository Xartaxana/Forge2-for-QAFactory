# Claude Code: does the shell tool see a session id that names the transcript? (L-430PKP, cost spec F3)

Measured 2026-12-12 by the Lead session in a Claude Code cloud session (CLAUDE_CODE_VERSION 2.1.42, Linux).
Values are not printed; only names and comparisons.

| command | result |
|---|---|
| `env \| grep -i "session\|claude" \| sed 's/=.*/=<set>/'` | `CLAUDE_CODE_SESSION_ID=<set>` among the names |
| `ls /root/.claude/projects/*/"$CLAUDE_CODE_SESSION_ID".jsonl` | exists: the transcript file is named by the variable |
| `[ "$CLAUDE_CODE_SESSION_ID" = "$FORGE_SESSION" ]` | equal (the forge's own session id) |
| `bash -c 'printenv CLAUDE_CODE_SESSION_ID'` | a child shell sees it |

Reading: for the claude-code profile, `session_from: env:CLAUDE_CODE_SESSION_ID` resolves the session of a mark and
its transcript directly. Not measured: a local (non-cloud) Claude Code CLI, other versions, a Windows host -- each
is one repeat of the same four commands.

# Codex as a launched harness: one trial launch (L-562IMT, the Lead, 22.12.2026)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Codex CLI of the desktop app, Windows 11, an empty temporary git folder, no trust flag, prompt on stdin:

`codex.exe exec --json -s workspace-write --skip-git-repo-check -`, prompt: create `ok.txt`, then answer DONE.

- Exit 0 in 15 s, the file stands on the disk, no question to a person. A background launch works.
- stdout is JSON lines, and what the factory reads stands in three of them, not in one:
  - session: `{"type":"thread.started","thread_id":...}`
  - reply: `{"type":"item.completed","item":{"type":"agent_message","text":"DONE","phase":"final_answer"}}`; an earlier line of the same type carries `"phase":"commentary"`
  - usage: `{"type":"turn.completed","usage":{"input_tokens":[private],"cached_input_tokens":[private],"cache_write_input_tokens":[private],"output_tokens":[private],"reasoning_output_tokens":[private]}}`
- No price in money, tokens only.
- stderr held three lines `MCP tool call failed during startup` (servers of the desktop app); the run went on.

What it means: `factory/tools/host_adapter/launch.go` reads reply, session, cost and usage from one line of one type (`launch.result.type`), so the row of `factory/data/hosts/codex.yaml` cannot be filled by data alone. The reader has to take each field by its own line type and path, for any harness.

Not measured: resume, how a grant maps to Codex's sandbox and approval settings, a longer stage, whether `input_tokens` includes the cached ones.

Order (proposed): L-569IMT first. If the launched road leaves the factory by its result, this work is not needed.

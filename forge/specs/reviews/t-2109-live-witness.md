# t-2109 live witness: the dispatch-line hook on a real Agent launch (W-210)

Measured 30.11.2026 by the Lead (session 0e4776ae), in the worktree of `w/t-2109` at 5c77d52 (main 3a581f7 merged in), whose `.claude/settings.json` registers `forge/hooks/dispatch_line.py` as a PostToolUse hook on `Agent|Task`.

## Command

Run from the worktree root, with no permission flag:

`claude -p "<one Agent call: subagent_type scout, description 'scout: t-2109 live witness node: C1-5', prompt 'Reply with the single word ok. Use no tools.'>" --model claude-sonnet-5-5 --max-turns 4 --output-format json`

Claude Code 2.1.322. Result object: `subtype: success`, `is_error: False`, `result: done`, session `c0ea88dc-9e7e-4125-b8fa-50d313af6bcc`.

## What the harness returned (the probe session's transcript)

- tool call: `Agent {"description": "scout: t-2109 live witness node: C1-5", "subagent_type": "scout", ...}`
- `toolUseResult`: `{"isAsync": true, "status": "async_launched", "agentId": "a26e70466094ced83", ...}`
- tool result text starts `Async agent launched successfully.` and carries `agentId: a26e70466094ced83 (internal ID ...`

## What the hook wrote

`logs/journal/c0ea88dc-9e7e-4125-b8fa-50d313af6bcc.jsonl` in the worktree, the whole file (one line, 142 bytes):

`{"ts": "2026-11-30T21:56:14Z", "task": "t-2109", "event": "dispatch", "by": "lead", "note": "role:scout handle:a26e70466094ced83 node: C1-5"}`

## Reading

- one real launch, one returned handle, exactly one `dispatch` line; the handle in the line equals the `agentId` the harness returned;
- the role, the task id and the node came from the description, in the form the rule edit of this branch asks for (forge/COORDINATOR.md, Delegation);
- the Lead of the probe session spent no turn on the line.

Not covered by this witness: a `Task`-named call, a foreground (non-async) launch, a critic launch with `reviewed:<sha>`, a replacement with `replaces:<handle>`; these stay covered by the rows of forge/tests/test_dispatch_line.py only. The probe's journal file is not committed: it would leave a `dispatch` with no closing line in the open list.

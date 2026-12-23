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
- 6 subagent transcripts; the one of a critic that was still running was modified 103 s before the reading and held 24 messages with usage, 47,888 output tokens so far.

So on Claude Code a check at a stage boundary can read what the request has spent so far, the subagents included. The factory's dashboard already reads these files after the fact (`factory/tools/dashboard/capture.go` through `hostadapter.ReadTranscript`).

Not measured: Codex (its session files during a run); what the harness's own turn and budget caps do when they fire (asked of the documentation on 23.12.2026, to be probed by a run before the design names them).

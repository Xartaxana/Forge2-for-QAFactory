# trail_unbacked probe, 12.12.2026 (Lead, session a7f77d62)

Question (owner, W-551PKP): how complex and reliable is FO-1121 trail_unbacked.
Data: 90 critic and scout dispatches of this session with a journal handle and a readable subagent transcript.
Probe: probe.py in this folder, run from the repo root. A trail path counts as backed when its file name appears
in the worker's tool calls (and, variant B, in tool results). Positive control: three paths planted into every trail
(a file that does not exist, forge/tools/retro.py, factory/RULES.md).

| variant | real trail paths | flagged | planted nonexistent caught | planted retro.py caught | planted RULES.md caught |
|---|---|---|---|---|---|
| calls and results | 365 | 0 | 90/90 | 85/90 | 12/90 |
| calls only | 365 | 3 (one scout) | 90/90 | 90/90 | 54/90 |

The 3 flags of "calls only" are files the scout named from a search's file list (Grep files_with_matches), not
read: honest, so "calls only" needs the trail to tell a read from a search hit. A planted RULES.md is not caught
where the worker really opened it: the check proves the file was touched, not what was said about it.
Commands: python3 -I measure/runs/20261212-trail-unbacked-probe/probe.py (variant A as saved); variant B drops the
tool_result branch.

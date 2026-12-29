# An id with a slash in the settings, 29.12.2026

Command: `python -B run.py <scratch folder> forge/tools/chat_gateway.py`. The scratch folder holds an empty `home`,
`proj/.claude/agents` and `stub.py` of `measure/runs/20261229-gateway-model-per-role`, the stand-in service.

Three sessions of `claude -p` with no `--model`. `model` of `.claude/settings.json` is `svc-a/lead-1`, the scout's role file names
`svc-b/small-1`. In all three (`result.txt`) the session asked for `svc-a/lead-1` and the scout for `svc-b/small-1`; no other id was asked for.
Claude Code said that it does not know the model and takes its context window for 1 million tokens.

Not shown: an interactive session; the tool WebFetch; a real service.

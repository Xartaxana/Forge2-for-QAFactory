# Three roles on two models of a real service, 29.12.2026

Until this run the page on the part `api` said that a model for each role had been tried on a stand-in service alone.

Command: `python -B run.py <scratch folder> forge/tools/chat_gateway.py https://api.subq.ai/v1 SAVANT_API_KEY <lead id> <scout id>
<builder id>`. The scratch folder holds an empty `home` and `proj/.claude/agents`. One session of `claude -p` starts a
scout that reads a file, then a builder that writes one. The key stays in its variable; the script counts its value in
the gateway's log.

| run | Lead | scout | builder | outcome |
|---|---|---|---|---|
| `result-1.txt` | subq-savant-1.5 | subq-snap-1.3 | not reached | the service answers 400 for the scout's model: it takes no such calls |
| `result-2.txt` | subq-savant-1.5 | subq-savant-1.4 | subq-savant-1.5 | done in 13 s: each call was served by its role's model, the builder wrote the file |

The key stood in the log 0 times in both runs.

Not shown: an interactive session; the forge's own role files (`run.py` writes two short ones); a third model for the builder; roles on two services in one session; Anthropic's own service.

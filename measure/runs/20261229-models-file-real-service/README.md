# The roles' models from one file, two named services, 29.12.2026

The first real run of `forge/project/models.json` with `in_use` `api`: `models.py apply` carries the ids into the forge's own role
files, `chat_gateway.py serve --models` serves two services, one session of `claude -p` starts the scout, then the builder.

Command: `python -B run.py <scratch folder> <forge checkout> 8995 first=https://api.subq.ai/v1=SAVANT_API_KEY
second=https://api.subq.ai/v1=SAVANT_API_KEY first/subq-savant-1.5 second/subq-savant-1.4 first/subq-savant-1.5`. The key stays in its
variable; the script gives the second service a variable of its own with the same value, which the gateway allows on one host.

Result (`result.txt`): done in 34 s. The session and the builder were served as `first/subq-savant-1.5`, the scout as
`second/subq-savant-1.4`, all twelve calls 200, the file written, the key in the log 0 times.

Not shown: two services at two addresses with two keys (tests do that on stand-ins); Anthropic's own address; an interactive session.

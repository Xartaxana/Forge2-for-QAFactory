# Whether each role reaches its own model over the gateway, 29.12.2026

The question, asked by the owner: why can a role not have its own model over an API key, when each role's model stands in
a file of its own? The run of 28.12.2026 (`../20261228-gateway-role-names`) had set all four names to one id.

Command: `python -B run.py <scratch folder> forge/tools/chat_gateway.py`. The scratch folder holds `stub.py`, an empty `home` and
`proj/.claude/agents`; the script writes the role file `scout.md` before each session. Five sessions of `claude -p`, each
starts one worker; the service is `stub.py` on 127.0.0.1: no key, no money. The output is `result.txt`.

What it shows:
- With `ANTHROPIC_DEFAULT_OPUS_MODEL`, `..._SONNET_MODEL`, `..._HAIKU_MODEL` and `..._FABLE_MODEL` set to four ids, the
  session and the worker each ask for the id of the name they carry.
- An exact id in the `model:` line of the role file goes to the service as it stands, with the names mapped or not.

Not shown: the name `fable`; a real service; workers that write files; an interactive session.

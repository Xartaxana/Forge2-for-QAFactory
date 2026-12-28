# Which model id reaches the upstream under a role file's model name, 28.12.2026

The question: Q4 of `forge/specs/20261228-forge-standalone-phase2-spec.md`. Asked for as a paid run; it needed neither the
key nor money. The id a call carries is set by Claude Code before the service sees it, so a stand-in upstream on
127.0.0.1 (`stub.py`) shows it.

Command: `python -B run.py <scratch folder> forge/tools/chat_gateway.py`. The scratch folder holds `stub.py`, an empty
`home`, and `proj/.claude/agents/scout.md` with `model: haiku`. Claude Code 2.1.357, Windows; its home and settings lie in
the scratch folder. Seven sessions of `claude -p`, each starts one worker of the role `scout`; the output is
`result.txt`.

What it shows:
- A short name does not arrive as it stands. Claude Code turns it into the exact id of Anthropic's model (`opus` into
  `claude-opus-5-6`), and the gateway passes that id on. A service that serves another model gets an id it does not know.
- The model given to the session does not reach a worker: a role file with `model: haiku` sent `claude-haiku-5-5` while
  the session ran on another id.
- With `ANTHROPIC_DEFAULT_OPUS_MODEL`, `ANTHROPIC_DEFAULT_SONNET_MODEL`, `ANTHROPIC_DEFAULT_HAIKU_MODEL` and
  `ANTHROPIC_DEFAULT_FABLE_MODEL` set to the service's id, the session and the worker both send that id.

Not shown: the answer of a real service to an id it does not serve; an interactive session; each name mapped by its own
variable alone (all four were set to one id).

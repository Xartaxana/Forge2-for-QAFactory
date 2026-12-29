api.md: blocker -- by the forge's rule, a session started as the section says does not count as the Lead (F1)
failure_class: recon

## Findings

F1 (blocks), api.md:44-57. "a `model:` line in each `.claude/agents/<role>.md`": the Lead has no such file; roles.md:29 names `.claude/settings.json`. With `--model opus` the session runs on `id-for-the-lead`; the settings still say `opus`. COORDINATOR, Tiers: "a model matching no binding or known family never reads as Lead". An id in `architect.md` switches no session (roles.md:32).

F2 (before merge), :56. "the id your service uses": an alias answered under another id is refused until the gateway restarts (`srv.latched`).

F3 (before merge), :56. By exact id alone, a role left with a name asks for Anthropic's model (run of 28.12). An id starting with `@` is invalid YAML unquoted (PyYAML).

F4 (before merge), :47-55. Names and files also reach later gateway-less sessions.

Replacement for lines 44-57 (F1-F4):

> Each worker's model stands in the `model:` line of `.claude/agents/<role>.md`, the Lead's in `model` of
> `.claude/settings.json` ([the page on roles](docs/roles.md)). Use the exact id that your service puts in its replies:
> the gateway refuses a reply that names another.
>
> - **The session.** Write the Lead's id into `model` of `.claude/settings.json` and the Architect's into the `model:`
>   line of `.claude/agents/architect.md`. By rule, a session whose model matches neither does not count as the Lead. In
>   terminal 2, set `MODEL_ID` to the Lead's id, or to the Architect's for an Architect session.
> - **The workers.** In terminal 2, before the `claude` line, with your own ids:
>
>   ```sh
>   export ANTHROPIC_DEFAULT_OPUS_MODEL=id-for-the-critic-and-designer
>   export ANTHROPIC_DEFAULT_SONNET_MODEL=id-for-the-builder ANTHROPIC_DEFAULT_HAIKU_MODEL=id-for-the-scout
>   ```
>
> - **One worker apart.** To give the critic and the designer different models, write an id into the `model:` line of
>   one of them; it wins over the variable. Put an id that starts with `@` in quotes.
>
> Before a session without the gateway, put the old names back into the files and open a new terminal.

F5 (before merge), :66-68. "the four variables ... each": neither result has a call under a mapped `fable`; one exact id was tried. Replacement from "With the four variables":

> With the variables set, the session and a worker each asked for the id of its own name (`opus`, `sonnet`, `haiku`);
> with an exact id in its role file, `vendor-x/small-1`, the worker asked for that id.
> - Not measured: an interactive session; a real service with a model for each role; a worker that writes files; an id
>   in `.claude/settings.json`; an id with a colon, a dot or `@`.

F6 (before merge), forge/specs/20261229-forge-1.0.0-release-notes.md, "теми же строками `model:` в файлах ролей" -> "строками `model:` в файлах ролей, а для Лида -- `model` в `.claude/settings.json`".

replacement texts: F1-F6 re-read; not run in a session.

## Checks

- Edge 1: "one address and one key" is true.
- Edge 3: gateway, bash and PyYAML keep slash, colon and dot.
- class completeness: roles.md, docs/README.md, install.md, first-page.md, CHANGELOG.md: no contradiction.
- probe: none -- a docs-only gate
- Trail: given files, both runs, `settings.json`, COORDINATOR (Tiers), `budget.py::astray`.

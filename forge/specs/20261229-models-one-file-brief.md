# Brief: one file names the model of every role (L-737ZSB)

By the Lead, 29.12.2026. The owner's words: W-935ZSB, W-936ZSB; her yes of 29.12.2026, before 1.0.0, to this shape: one
file, a program that carries it into the places the hosts read and shows where they differ, and a service for each role,
"for example the Lead on Anthropic and the scout on Savant".

## What it is for

A person opens one file, sees which model each role runs on in every way of working, changes a line, runs one command, and it
is so. Today the same fact stands in twelve places of two hosts. The old kit had the one file (`delegation.config.yaml`: a role, under it
`subscription` and `api` with provider, model and the name of the key's variable), but nothing carried it further: Claude Code
read the role files, and the two could differ unseen.

## Rulings (no forks)

1. The file is `forge/project/models.json`, the project's own: an update of the forge never changes a value in it. JSON, as every
   data file of the forge. It holds no key, only names of variables; a value that looks like a key is refused.
2. It holds three tables by role (`lead`, `architect`, `critic`, `designer`, `builder`, `scout`): `claude` (the subscription; names as
   `opus` or exact ids), `codex` (ids), `api` (ids as `<service>/<model id>`, split at the first slash), and `services`: a name, its
   `upstream` address and its `key_env`. `api` and `services` may be empty. A key `in_use`: `claude` or `api`, what the Claude Code files
   carry now. The Codex files always carry `codex`.
3. A program `forge/tools/models.py`, core, with `show` (a table: role, model, where it stands, same or not), `apply` (writes only the
   model values of the twelve places, every other byte stays, refuses a file it cannot read and then writes nothing) and
   `check` (exit 1 and one line per difference, naming the command that mends it). `check` runs in CI and before a push.
4. The gateway of the part `api` learns to serve several services in one run from the same file: the id's part before the first slash picks
   the service, the rest goes upstream, the reply carries the id that was asked for. The refusal of a reply served by
   another model stays, per service. Today's one-service options stay as they are. A key is read from its variable at the start,
   scrubbed from every log and error as today, all keys and not only the one of the call; a key goes to its own service alone.
5. An install makes the file; an update of a project without it makes it from the values that stand in that project's files,
   so nothing changes by the update. After that the file wins: a release that changes a default model does not
   change the project's, and the plan says the release's default beside it. The `model:` line of a role page is then no clash.
6. A service of Anthropic's own kind (Messages, not Chat Completions) is outside this version. With Anthropic's key alone
   Claude Code needs no gateway: the page says so.
7. The readers of the places (`forge/hooks/budget.py`, `forge/tools/spend.py`, `forge/tools/other_vendor.py`) keep reading the
   places: they judge what runs, not what is meant.
8. The rule text that names the places (forge/COORDINATOR.md, Tiers and roles) names the file; pages: `forge/docs/roles.md`,
   `forge/api.md`, `forge/docs/install.md`, `forge/docs/project.md`.

## Measured facts

| fact | command | result |
|---|---|---|
| Claude places | `grep -m1 '^model:' .claude/agents/*.md`, `"model"` of `.claude/settings.json` | architect fable, builder sonnet, critic opus, designer opus, scout haiku; Lead opus |
| Codex places | `grep -m1 '^model' .codex/agents/*.toml .codex/config.toml` | gpt-6.3-astra, gpt-6.1-terra, gpt-6.2-sol, gpt-6.2-sol, gpt-6-luna; Lead gpt-6.2-sol |
| a role file may carry an id with a slash | `measure/runs/20261229-gateway-model-per-role/result.txt` | the id went to the service as it stood |
| two models of one real service in one session | `measure/runs/20261229-gateway-real-service/result-2.txt` (branch w/api-real) | done; each call served by its role's model |
| `model` of `.claude/settings.json` with an id `svc-a/lead-1`, no `--model` | `python -B run.py <folder> forge/tools/chat_gateway.py` (session scratch `u12`, three sessions of `claude -p` on a stand-in service, 29.12.2026) | the session asked for `svc-a/lead-1`, exit 0 |
| ids asked for outside the roles, no variable set, a role file with `svc-b/small-1` | the same run | none: every call named the Lead's or the scout's id; an interactive session and the tool WebFetch not measured |
| role pages and `.claude/settings.json` are joined by an update | `forge/forge-build.json`, `lines` | listed; `.codex/config.toml` and `.codex/agents/*.toml` are not |
| D-143CWD | `words.py show D-143CWD` | the Claude Code bindings name families, never exact ids: the table `claude` keeps family names as its defaults |

Память: модель роли; файл моделей; настройки моделей / delegation.config; model binding; role model -- D-143CWD, W-935ZSB, W-936ZSB

## Unknowns for the draft

None of the two asked for at first is left. An interactive session and WebFetch may ask for Claude Code's own small model: the draft
says what the gateway answers to an id with no service, and how a person sets the small model's name to the scout's id.

## Fact found after the draft (fork F1)

Anthropic's page "OpenAI SDK compatibility" (platform.claude.com, read 29.12.2026): the address `https://api.anthropic.com/v1` takes Chat
Completions with tools and streaming on every model. It is meant for testing and comparing, not for lasting work, and it has no prompt caching,
so each call of a long session is paid at the full price of its whole input. Whether it takes what the gateway sends is not measured.

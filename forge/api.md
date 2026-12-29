# The part `api`: a session on another model

A release may leave this part out; the forge works without it. It is one program,
`forge/tools/chat_gateway.py`, on 127.0.0.1. It turns Claude Code's calls into Chat Completions calls to the address
of each service, with your API key for it, and refuses a reply served by another model id than the one asked for.

With Anthropic's own API key alone you need no gateway: Claude Code takes it from `ANTHROPIC_API_KEY`. Anthropic also has a
Chat Completions address, `https://api.anthropic.com/v1`. By [its page](https://platform.claude.com/docs/en/cli-sdks-libraries/libraries/openai-sdk)
it is meant for tests and has no prompt caching, so a long session pays for its whole context at each call.

## Run it

The commands are for `bash` (Git Bash on Windows), in two terminals open in your project's folder. Type them yourself:
the forge refuses a worker's command that names `logs/budget`. Set `UPSTREAM_URL` to the address before
`/chat/completions` (`https`; plain `http` only on 127.0.0.1). The key, 16 to 256 letters, digits or `._+/=-`, never
stands in a command or a file. Terminal 1, this line alone: it waits, you paste the key and press Enter.

```sh
read -rs UPSTREAM_KEY && export UPSTREAM_KEY
```

Then, in the same terminal, the gateway, which stays in it:

```sh
python -c "import os; os.makedirs('logs/budget', exist_ok=True)"
python -B forge/tools/chat_gateway.py serve --port 8787 --upstream "$UPSTREAM_URL" --key-env UPSTREAM_KEY --log logs/budget/gateway.jsonl
```

Terminal 2:

```sh
python -B forge/tools/chat_gateway.py ready --port 8787
unset ANTHROPIC_API_KEY UPSTREAM_KEY
ANTHROPIC_BASE_URL=http://127.0.0.1:8787 ANTHROPIC_AUTH_TOKEN=gateway-local claude -p --model "$MODEL_ID" "your task"
python -B forge/tools/chat_gateway.py stop --port 8787
```

`MODEL_ID` is the exact id the upstream serves. The token `gateway-local` is a placeholder: the gateway forwards no
header of the session and sends only its own key.

Claude Code may not know your model's id. It then prints a warning and assumes a context window, 1 million tokens in the runs below. If your
model's window is another, set it before the next session, as the page linked in the warning says.

`serve` ends with exit 2 and a line when it cannot start; with no key it names the variable. It also ends by
itself after an hour with no call. `serve --help` lists the other options. The log holds no header value and no key. When
the upstream refuses a call, up to 200 characters of its answer stand there, and they may quote your task. Git leaves the
log out.

## A model for each role, from several services

`forge/project/models.json` names the model of every role ([the page on roles](docs/roles.md)). Fill in `api` and
`services`, and write `api` for `in_use`:

```json
"in_use": "api",
"api": {"lead": "first/big-1", "architect": "first/big-2", "critic": "first/big-1",
        "designer": "first/big-1", "builder": "second/vendor-x/mid-1", "scout": "second/small-1"},
"services": {
  "first": {"upstream": "https://api.first.example/v1", "key_env": "FIRST_API_KEY"},
  "second": {"upstream": "https://api.second.example/v1", "key_env": "SECOND_API_KEY"}
}
```

What stands before the first slash names the service: at most 15 small letters, digits and `-`, a letter first. The rest is the exact id that the service puts in its replies:
the gateway refuses a reply that names another. A service must speak Chat Completions. One service is fine too.
The gateway serves the services that `api` names; another row of `services` waits unused. A role that is `null` in `claude` is `null` in `api` too.

```sh
python -B forge/tools/models.py apply
```

Terminal 1: each key into its own variable, one line at a time, then the gateway.

```sh
read -rs FIRST_API_KEY && export FIRST_API_KEY
read -rs SECOND_API_KEY && export SECOND_API_KEY
python -c "import os; os.makedirs('logs/budget', exist_ok=True)"
python -B forge/tools/chat_gateway.py serve --port 8787 --models --log logs/budget/gateway.jsonl
```

Terminal 2:

```sh
python -B forge/tools/chat_gateway.py ready --port 8787
unset ANTHROPIC_API_KEY FIRST_API_KEY SECOND_API_KEY
export ANTHROPIC_DEFAULT_HAIKU_MODEL=second/small-1
ANTHROPIC_BASE_URL=http://127.0.0.1:8787 ANTHROPIC_AUTH_TOKEN=gateway-local claude -p "your task"
```

The session takes the Lead's model from its settings; for an Architect session add `--model` with the Architect's id.
The `export` line gives Claude Code's own small calls, if it makes any, to the scout's model. An id with no service in the
file gets an error that names the services, and is sent nowhere. Each key goes to its own service alone: where
one of these keys stands in the text of a session, the gateway sends `<key>` in its place.

Before a session without the gateway, write `claude` for `in_use`, run `apply` and open a new terminal.

## What was measured

- Measured: whole sessions run with `claude -p` went through the gateway, with `ANTHROPIC_BASE_URL` on 127.0.0.1 and
  the model named by its exact id and the tools `Read`, `Glob` and `Grep` alone.
- Measured on a stand-in service on 127.0.0.1: a worker whose role file names `haiku` asks your service for Anthropic's
  `claude-haiku-5-5`, whatever `--model` the session has. With `ANTHROPIC_DEFAULT_OPUS_MODEL`, `..._SONNET_MODEL` and `..._HAIKU_MODEL` set, the session and a worker each asked for the id of its own name;
  with an exact id in its role file, `vendor-x/small-1`, the worker asked for that id.
- Measured on a real service, with the forge's own role files and `forge/project/models.json`: a `claude -p` session and its builder used one
  model and its scout another, each under a service name of its own. The scout read a file, the builder wrote one. Both names stood for one address.
- Measured on two real services at two addresses in one run, one of them Anthropic's Chat Completions address: the session and its builder
  used the first, the scout `claude-haiku-5-5` of Anthropic. Each service took its own key, all nine calls were answered, and no key stood in the log.
- Another model of the first service refused every call.
- Measured on the stand-in service: an id in `model` of `.claude/settings.json`, `svc-a/lead-1`, reached the service with no `--model`.
- Not measured: an interactive session; an id with a colon or `@`.

The effort setting of Claude Code does not reach the model, and an image is replaced by a line of text.

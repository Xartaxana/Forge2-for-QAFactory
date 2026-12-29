# The part `api`: a session on another model

A release may leave this part out; the forge works without it. It is one program,
`forge/tools/chat_gateway.py`, on 127.0.0.1. It turns Claude Code's calls into Chat Completions calls to the address
you give, with your API key, and refuses a reply served by another model id than the one asked for.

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

## A model for each role

Each worker's model stands in the `model:` line of `.claude/agents/<role>.md`, the Lead's in `model` of
`.claude/settings.json` ([the page on roles](docs/roles.md)). Use the exact id that your service puts in its replies:
the gateway refuses a reply that names another.
Try each id first, while the gateway runs: the `claude` line of terminal 2 with that id as `MODEL_ID`.

- **The session.** Write the Lead's id into `model` of `.claude/settings.json` and the Architect's into the `model:`
  line of `.claude/agents/architect.md`. By rule, a session whose model matches neither does not count as the Lead. In
  terminal 2, set `MODEL_ID` to the Lead's id, or to the Architect's for an Architect session.
- **The workers.** In terminal 2, before the `claude` line, with your own ids:

  ```sh
  export ANTHROPIC_DEFAULT_OPUS_MODEL=id-for-the-critic-and-designer
  export ANTHROPIC_DEFAULT_SONNET_MODEL=id-for-the-builder ANTHROPIC_DEFAULT_HAIKU_MODEL=id-for-the-scout
  ```

- **One worker apart.** To give the critic and the designer different models, write an id into the `model:` line of
  one of them; it wins over the variable. Put an id that starts with `@` in quotes.

Before a session without the gateway, put the old names back into the files and open a new terminal.

A gateway knows one address and one key, so all the roles of a session use models of one service.

## What was measured

- Measured: whole sessions run with `claude -p` went through the gateway, with `ANTHROPIC_BASE_URL` on 127.0.0.1 and
  the model named by its exact id and the tools `Read`, `Glob` and `Grep` alone.
- Measured on a stand-in service on 127.0.0.1: a worker whose role file names `haiku` asks your service for Anthropic's
  `claude-haiku-5-5`, whatever `--model` the session has. With the variables set, the session and a worker each asked for the id of its own name (`opus`, `sonnet`, `haiku`);
  with an exact id in its role file, `vendor-x/small-1`, the worker asked for that id.
- Measured on a real service, in one `claude -p` session: the session and its builder used one model and its scout another, each id set by its variable.
  The scout read a file, the builder wrote one. The ids had a dot; the role files were short ones made for the run, not the forge's.
- Another model of that service refused every call.
- Measured on the stand-in service: an id in `model` of `.claude/settings.json`, `svc-a/lead-1`, reached the service with no `--model`.
- Not measured: an interactive session; an id with a colon or `@`.

The effort setting of Claude Code does not reach the model, and an image is replaced by a line of text.

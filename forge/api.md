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

`serve` ends with exit 2 and a line when it cannot start; with no key it names the variable. It also ends by
itself after an hour with no call. `serve --help` lists the other options. The log holds no header value and no key. When
the upstream refuses a call, up to 200 characters of its answer stand there, and they may quote your task. Git leaves the
log out.

## A model for each role

The models of the roles stand where they stand without a key: a `model:` line in each `.claude/agents/<role>.md`, as
[the page on roles](docs/roles.md) says. Two ways to point a role at a model of your service:

- **By name.** Leave the role files as they are and say which of your models each name means. In terminal 2, before the
  session, with your own ids:

  ```sh
  export ANTHROPIC_DEFAULT_FABLE_MODEL=id-for-the-architect ANTHROPIC_DEFAULT_OPUS_MODEL=id-for-the-lead-critic-designer
  export ANTHROPIC_DEFAULT_SONNET_MODEL=id-for-the-builder ANTHROPIC_DEFAULT_HAIKU_MODEL=id-for-the-scout
  ```

  Then start the session with `--model opus`.
- **By exact id.** Write the id your service uses into the `model:` line of the role. This wins over the names, and
  it is the way to give the critic and the designer different models.

A gateway knows one address and one key, so all the roles of a session use models of one service.

## What was measured

- Measured: whole sessions run with `claude -p` went through the gateway, with `ANTHROPIC_BASE_URL` on 127.0.0.1 and
  the model named by its exact id and the tools `Read`, `Glob` and `Grep` alone: no file written, no command run.
- Measured on a stand-in service on 127.0.0.1: a worker whose role file names `haiku` asks your service for Anthropic's
  `claude-haiku-5-5`, whatever `--model` the session has. With the four variables of the section above, the session and
  a worker each asked for the id of its own name; with an exact id in its role file, the worker asked for that id.
- Not measured: an interactive session; a real service with a model for each role.

The effort setting of Claude Code does not reach the model, and an image is replaced by a line of text.

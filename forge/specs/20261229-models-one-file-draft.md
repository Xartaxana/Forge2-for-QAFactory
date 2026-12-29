# Draft: one file names the model of every role

designer: forge/specs/20261229-models-one-file-draft.md (task t-11549ZSB; brief `20261229-models-one-file-brief.md`)

Reviewed by a critic: `forge/specs/reviews/20261229-models-one-file-plan-review.md`, blocker, 12 findings; all taken, the texts put in by the Lead.

## 0. Where the brief meets the code

Every ruling can hold. Three need something the brief does not say; the draft does it.

1. **Rulings 3 and 5, the Codex files.** `.codex/config.toml` and `.codex/agents/*.toml` are not in `lines` of `forge/forge-build.json`. `install.py::verdict` judges such a file whole, so one changed model name makes it `yours` and no later release text comes in. `apply` would thus cut every project that uses it off those six files. Node 3 adds the six to `lines`.
2. **Ruling 2, a role with no place.** A project may have deleted a role file or have one with no `model:` line. A file "made from the values that stand" then has no value for that role. The draft allows `null`: this place is left as it is, `check` does not judge it. A role that is missing altogether is a fault.
3. **Ruling 5, who makes the file.** An install with no data file runs `start_project.py`, which refuses when one of its targets stands. So the start makes `models.json` where it makes the data file, and `install.py` makes it where the data file stands already. Both call one function.

## 1. Goal, invariants, seams

A person changes a line of `forge/project/models.json`, runs `python -B forge/tools/models.py apply`, and each role runs on that model in the next session. `check` says where file and places differ. One gateway run serves several services.

`variety: none -- the change reads no language, product or project kind; hosts are the two the forge has`

Invariants:

- **I1** The file holds no key. A refused value that may be a key is never printed.
- **I2** `apply` changes the bytes of the model value alone, or writes nothing.
- **I3** A key goes to the address of its own service alone; every key is scrubbed from every log line, error and reply.
- **I4** A reply served by another model than the one asked for is refused, per service.
- **I5** An update changes no model that a project runs on, and no model name makes a clash.

| Check added or changed | Owner served | Class |
|---|---|---|
| `models.py check` (CI row `models`, also before a push) | data | xref |
| `models.parse`, the shape of the file | data | shape |
| key-like value refused; `serve --models` refusals; id with no service | data | safety |
| the update's substitution of the model value | data | data |

Direction of error. `check` errs to red: a place it cannot read is a difference. The gateway errs to refusal: no guess of a service, ever. The update errs to what stands: the release's text gets the model that its own base names, and where that cannot be done it stays as released and a real clash is still shown.

**Seams.** `forge/tools/models.py` alone parses the file.

| Function (node 1) | Caller |
|---|---|
| `load(root) -> doc`, raises `project.Broken` with the whole line, door included | `models.py` itself; gateway (node 2) |
| `parse(raw) -> (doc or None, fault or "")` | `load` alone |
| `wanted(doc) -> {path: id or None}`, twelve paths | `models.py` alone |
| `stands(path, raw) -> id or None`; `Broken` when unreadable | `models.py`; `install.py` (node 3) |
| `swapped(path, raw, value) -> bytes` | `apply`; `install.py` |
| `made(files) -> bytes`, `files`: {path: bytes or None}; `text_of(root) -> str` | `install.py`; `start_project.py` |
| `REL`, `PLACES` | `install.py`, `start_project.py` |

Order: node 1 first; then nodes 2 and 3 at once, both cut from node 1's branch. All land in one pull request (else the row `vulture` may call `made` and `text_of` unused: estimate, not verified). All nodes are cut from origin/main at 76a79a8e4 or later: it holds the `forge/api.md` to change.

## 2. The file

`forge/project/models.json`, full example:

```json
{
  "schema": "models/1",
  "in_use": "api",
  "claude": {"lead": "opus", "architect": "fable", "critic": "opus", "designer": "opus", "builder": "sonnet", "scout": "haiku"},
  "codex": {"lead": "gpt-6.2-sol", "architect": "gpt-6.3-astra", "critic": "gpt-6.2-sol", "designer": "gpt-6.2-sol", "builder": "gpt-6.1-terra", "scout": null},
  "api": {"lead": "first/big-1", "architect": "first/big-2", "critic": "first/big-1", "designer": "first/big-1", "builder": "second/vendor-x/mid-1:free", "scout": "second/small-1"},
  "services": {
    "first": {"upstream": "https://api.first.example/v1", "key_env": "FIRST_API_KEY"},
    "second": {"upstream": "https://api.second.example/v1", "key_env": "SECOND_API_KEY"}
  }
}
```

| Key | Rule |
|---|---|
| `schema` | `models/1` |
| `in_use` | `claude` or `api`: the table the six Claude Code files carry. The Codex files carry `codex` always |
| `claude`, `codex` | all six roles, no other key; an id or `null` |
| `api` | `{}`, or all six roles; an id `<service>/<model id>` or `null`. The service stands in `services`; the rest is not empty |
| `services` | `{}` or `{name: {"upstream", "key_env"}}`, both fields and no other |

- id: `[A-Za-z0-9@][A-Za-z0-9._:/@+\[\]~-]{0,199}`, ASCII, not ending in `:` (YAML would read a mapping).
- service name: `[a-z][a-z0-9-]*`, so the first slash of an id always ends it.
- `key_env`: `[A-Z_][A-Z0-9_]*`. A pasted key holds small letters or a hyphen nearly always and is refused.
- `upstream`, whole: `https://[A-Za-z0-9.-]+(:[0-9]{1,5})?(/[A-Za-z0-9._~/%:+-]*)?`, or `http://127\.0\.0\.1` with the same port and path. So no `@`, `?`, `#`, backslash, space or letter outside ASCII. Fault: `<service>: upstream must be https://host/path (http only for 127.0.0.1)`, the value not printed.
- Two services may have one address (two accounts). Two may not name one variable: a key goes to one service.
- key-like id: `(?i)(?:^|/)(?:sk|pk|rk)-` or a run of 24 letters and digits with a digit in it, `(?i)(?=[a-z]*\d)[0-9a-z]{24}`. Text: `looks like a key; this file holds only names, the value is not printed`. This is a net beside the secret table, which the commit hook, the push hook and CI already hold against this file.

The places:

| Role | Claude Code | Codex |
|---|---|---|
| lead | `.claude/settings.json`, top-level `model` | `.codex/config.toml`, top-level `model` |
| the other five | `.claude/agents/<role>.md`, `model:` between the first two `---` | `.codex/agents/<role>.toml`, top-level `model` |

## 3. Node 1: the table, its program and check

**Owns:** `forge/tools/models.py (new)`, `forge/tests/test_models.py (new)`, `forge/project/models.json (new)`, `forge/ci-jobs.json`, `forge/mechanisms.json`, `forge/tools/spend.py`, `forge/tools/rule_cuts.py`, `forge/tests/test_rule_cuts.py`, `forge/COORDINATOR.md`, `forge/docs/roles.md`, `forge/docs/checks.md`.
**Estimate** (not measured): 175 nonblank code lines in `models.py`, 1 in `spend.py`, 24 of data, at most 110 of tests.

### 3.1 `models.py`

`# card: L-737ZSB`. Standard library and `project` alone; reuse `project._parse`, `_repeats`, `_row`, `_bytes`, `_shown`, `ABSENT`, `LIMIT`, `Broken`.

- `ROLES`, `CLAUDE = {role: path}`, `CODEX = {role: path}`, `PLACES = (*CLAUDE.values(), *CODEX.values())`, `REL = "forge/project/models.json"`, `COMMAND = "python -B forge/tools/models.py apply"`.
- `SHAPE = project._row(schema=..., in_use=..., claude=_table, codex=_table, api=..., services=...)`, `_table = project._row(**{role: _id for role in ROLES})`; `_id(None)` is sound. Service names and values are judged without being printed.
- `parse(raw)`: `project._parse` (empty, cut, not UTF-8, not JSON), a repeated key by `_repeats`, `SHAPE`, then the joints: two services with one `key_env`; an `api` id with no known service (its text: `builder: its service does not stand in services`; the id is not printed) or nothing after the slash; where `api` is not `{}`, a role that is `null` in one of `claude` and `api` alone (its text: `scout: null in one of claude and api; write null in both, or a model in both`); `in_use` is `api` and `api` is `{}`. The first fault is the answer.
- `load(root)`: `project._bytes`. Absent: `forge/project/models.json: absent; door: restore it from git; a project that never had it gets it from an update of the forge (forge/docs/install.md)`. Any other fault: `forge/project/models.json: <fault>; door: mend that line`.
- `_doc(path, raw)`: the document that carries the model; a UTF-8 mark at the start is cut for reading only. `.json`: `project._parse`, one object, no repeated key. `.toml`: `tomllib.loads` (`ValueError`, which its errors and `UnicodeDecodeError` are, and `RecursionError` are turned into `Broken`). `.md`: the block between a first line `---` and the next `---`, its lines `name: rest` as a dict; two `model:` lines are `Broken`; the value of `model` is one plain or quoted word, a comment ` # ...` after it allowed, quotes taken off. No such block: an empty dict. A `model:` with no value counts as no model.
- `stands(path, raw)`: `None` for `None` and for a document with no `model`; `Broken` when it is no text.
- `swapped(path, raw, value)`: returns `raw` when `stands` is `value` already. Else:

```python
FORMS = {".json": rb'"model"\s*:\s*("(?:[^"\\]|\\.)*")',
         ".toml": rb'''(?m)^(?:\xef\xbb\xbf)?[ \t]*model[ \t]*=[ \t]*("[^"\r\n]*"|'[^'\r\n]*')''',
         ".md": rb'''(?m)^model:[ \t]*("[^"\r\n]*"|'[^'\r\n]*'|[^\s#"']\S*)'''}

    want = dict(_doc(path, raw), model=value)
    for found in re.finditer(FORMS[os.path.splitext(path)[1]], raw):
        new = raw[:found.start(1)] + written + raw[found.end(1):]
        try:
            if _doc(path, new) == want:  # a `model` of a hook, of a table or of the page's body changes something else
                return new
        except Broken:  # this match closed a text elsewhere: the next one may be the right one
            continue
    raise Broken("its model cannot be changed in place")
```

  `written`: `json.dumps(value)` for JSON and TOML; in a role page the bare id, in double quotes when it starts with `@`. A document with no `model` is `Broken("holds no model")`: `apply` adds no line.
- `wanted(doc)`: the six Claude paths from `doc[doc["in_use"]]`, the six Codex paths from `doc["codex"]`.
- `made(files)`: `in_use` `claude`, `api` and `services` `{}`, each role what `stands` says, `null` where it says none, raises, or gives a word `_id` refuses. Bytes of `json.dumps(doc, indent=2)` and one LF.
- `text_of(root)`: `made` over the twelve files of the disk, absent or unreadable as `None`, decoded.
- `main`: `show | apply | check`, `--root D` (default as in `project.py`). Exit 0 green, 1 red or refused, 2 usage.

**show**: `Claude Code runs on: <in_use>`, then twelve rows `role  model  file  state`; state is `same`, `differs: <what stands>`, `left as it is: <what stands, or none>` for `null`, or the reason it cannot be read. With `in_use` `api` one line more: `a session needs the gateway (forge/api.md) and: export ANTHROPIC_DEFAULT_HAIKU_MODEL=<the scout's id>` (left out when the scout is `null`). Exit 0 when the file itself is sound.

**check**: one line per difference, exit 1; else `models: green, 12 places, <n> left as they are`.

```text
.claude/agents/scout.md: has opus, forge/project/models.json says haiku; door: python -B forge/tools/models.py apply writes haiku; to keep opus, write it for scout in the table claude first
.codex/agents/scout.toml: is not there; door: bring it back from git, or write null for scout in the table codex
```

The first line names the table that the place carries. The second door also stands for `holds no model` and for an unreadable file (`mend it` in place of `bring it back`).

**apply**: read the file and all twelve places first; any place with a wanted model that is absent, unreadable, holds none or cannot be changed: print every such line, exit 1, nothing written. Then for each changed place write `<path>.forge-new` beside the real path (`os.path.realpath`, so a link stays a link) and `os.replace` it. It prints `<path>: <old> -> <new>`, or `nothing to change`, and at last `start a new session: an open one keeps the models it has read`. An `OSError` half way: `stopped at <path>: <why>; written: <paths or none>; door: run it again`, exit 1. A second run finishes: what is written is `same`; a `.forge-new` left behind is written over.

### 3.2 The home's file, the CI row, the mechanism rows

`forge/project/models.json` of this repository: `in_use` `claude`, `api` and `services` `{}`, the two tables with the values that stand (brief, Measured facts). No choice of another default. It is a project file here (`project_files` covers `forge/project/**`), so no release holds it.

`forge/ci-jobs.json`, last row. `none` is a legal card word, and a shipped file names no card:

```json
  {"id": "models", "command": "python -B forge/tools/models.py check", "card": "none", "state": "built", "group": "quick-a", "setup": []}
```

No `"local": false`, so the push runs it too. The word `models` stands in neither workflow file (Grep, 0 hits; control: `project` hits), which `test_ci_setup_steps_in_workflow` demands.

`forge/mechanisms.json`, three rows; the builder puts the counted lines for `<n>`:

```json
{"id": "forge/project/models.json", "protects": "the model of every role stands in one file of the project.", "origin": "the same fact stood in twelve files of two hosts, and two could differ unseen; 29.12.2026.", "cost": "about 15 lines of data.", "pays": "the person who changes a model.", "detector": "the CI row `models`.", "skip": "the row is red when the file is gone or unsound."},
{"id": "forge/tools/models.py", "protects": "a changed model reaches every file a host reads, and no other byte of it changes.", "origin": "the same.", "cost": "<n> nonblank lines, 13 file reads per run.", "pays": "who runs it.", "detector": "`test_models.py`, in the CI job `tests`.", "skip": "a file changed by hand: the CI row `models` names it."},
{"id": "ci:models", "protects": "a role that runs on another model than the file says is named before the push.", "origin": "the same.", "cost": "CI time.", "pays": "who changes a model.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
```

### 3.3 `spend.py::posts`, a sibling

It reads the `model:` line of `architect.md` with its quotes; `budget.py` strips them. An id that starts with `@` must stand in quotes, and the spend page would then not know the Architect. Change `bound.group(1)` to `bound.group(1).strip("'\"")`. It still reads the place.

### 3.4 Texts

`forge/COORDINATOR.md`, Tiers and roles: the line `Use the active host's bindings...` becomes (shorter than today's, so the ceiling holds):

> - Use the active host's bindings. Each role's model is set in `forge/project/models.json`; `python -B forge/tools/models.py apply` carries it into the files the hosts read, `check` names a file that differs. A cloud session's own model comes from none of these: before starting or proposing one read `forge/CLOUD.md`, Before the start (its model; the take of its records).

The commit needs one line: `rule-reworded: "In Claude Code, the Lead model is set in" -- "Each role's model is set in"`. With it `rule_cuts.py` is green (`1 covered`); the other sentences pair by themselves. No rule is dropped: where a model is set is still said, in one place. The line on function-to-model bindings `defined in the active host's configuration` stays true and unchanged.

`forge/docs/checks.md`, after the line `project`:

> - `models`: a role's model that differs between `forge/project/models.json` and the file a host reads, or a fault in that file.

`forge/docs/roles.md`: the section `Changing a model`, down to `The Architect's line does not switch your session`, becomes:

> ## Changing a model
>
> One file, `forge/project/models.json`, names the model of every role. Change a line in it, then run:
>
> ```sh
> python -B forge/tools/models.py apply
> ```
>
> It writes the names into the files that Claude Code and Codex read, and changes nothing else in them. `show` in place of
> `apply` prints each role, its model and its file. `check` is red when one differs; it runs before a push and in CI.
>
> | In the file | What it holds |
> |---|---|
> | `claude` | the models of Claude Code on your subscription or on Anthropic's own API key: a family such as `opus`, or an exact id |
> | `codex` | the models of Codex |
> | `api` | the models of a session over other services, each as `<service>/<model id>`; `{}` for none. It needs the part `api` |
> | `services` | the address of each service and the name of the variable that holds its key; never a key |
> | `in_use` | `claude` or `api`: which of the two Claude Code uses now |
>
> `null` for a role leaves its file as it is. If you use `api`, write it in both `claude` and `api`.
>
> | Where `apply` writes | Claude Code | Codex |
> |---|---|---|
> | The Lead's | `model` in `.claude/settings.json` | `model` in `.codex/config.toml` |
> | Any other role's | the `model:` line in `.claude/agents/<role>.md` | `model` in `.codex/agents/<role>.toml` |

On the same page: `The Architect's line does not switch your session` becomes `The Architect's model does not switch your session`; `takes its own model from neither file` becomes `takes its own model from none of these files`.

### 3.5 Tests (`test_models.py`), strongest first

test: 1. `swapped`, by table: settings with a hook that has its own `"model"` before the top-level one, CR LF, a UTF-8 mark; a TOML with `model` in a later table and a line `model = "x"` inside a multi-line string before it; a TOML with a UTF-8 mark and `model` on the first line, one with an indented `model`, one with a multi-line string that closes on a line `model = """`; a role page with CR LF, `model: opus # why` and a line `model: x` in its body; the ids `a/b/c:free`, `@x/y` (quoted in the page), `opus[1m]`. Expected bytes are written by hand in each row.
test: 2. `parse`, by table: empty, `{`, `[]`, a repeated key, a role missing, a role too many, `""`, `" "`, `sk-` text, a 32-digit run, a small-letter `key_env`, `in_use` `api` with `{}`, an unknown service, `first/`, `null` for a role in `claude` alone and in `api` alone, two services with one variable, `http://` to another host, `https://u:p@h/`. Each says its word; the planted value is in no output.
test: 3. `apply` with one cut TOML among twelve: exit 1, the tree byte for byte as before.
test: 4. `check` red with the command in the line; `apply`; `check` green; a `null` role with another model stays and stays green; `in_use` changed to `api` carries the `api` ids into the six Claude Code files and leaves the Codex ones.
test: 5. `os.replace` fails at the second place: exit 1, both paths named; the next run ends green.
test: 6. `made` over a set with one file absent, one with no head and one unreadable: `null` for the three, and `parse` takes the result.

**DoD:** `python -B -m pytest forge/tests/test_models.py forge/tests/test_rule_cuts.py forge/tests/test_spend.py -q -p no:cacheprovider`; `python -B forge/tools/models.py check`; `python -B forge/tools/ci.py check`; `python -B forge/tools/size_ratchet.py`; `python -B forge/tools/rule_cuts.py`.

### 3.6 `rule_cuts.py::read`, a reader that would refuse the change

The `model:` line in the head of a page is no rule text. Beside the other patterns:

```python
HEAD_MODEL = re.compile(r"\A(---\r?\n(?:(?!---)[^\n]*\n)*?)model:[^\n]*\n")  # no rule text: forge/project/models.json names it
```

and in `read`: `parse(rel, HEAD_MODEL.sub(r"\1", files[rel]), p)`. A line `model: x` below the head stays rule text.

test: in `test_rule_cuts.py`, one table: the head's `model: sonnet` becomes `model: x/y`: no cut; a body line `model: one two three` is taken out: a cut.

## 4. Node 2: the gateway

**Owns:** `forge/tools/chat_gateway.py`, `forge/tests/test_chat_gateway.py`, `forge/api.md`.
**Estimate** (not measured): 55 nonblank code lines added or changed, at most 50 of tests.

### 4.1 Code

- `Service = collections.namedtuple("Service", "upstream key")`.
- `scrub(text, keys)`: a tuple, longest first, each replaced (a key may be a part of another). Every caller passes `srv.keys`: `http_error`, `stream_error`, `read_stream`, `call_retrying`, `Log`, `send`, `send_error_json`, `messages`. `srv.key` goes away, so a caller left behind fails at once. A single string must never be passed: it would be walked letter by letter.
- `make_server(port, upstream, key, log, timeout, idle, session_header, services=None)`: `srv.services = services or {None: Service(upstream, key)}`; `srv.keys` from it. Existing callers stay as they are. With several services `upstream`, which `/api/hello` and the start line show, is `first=<url>, second=<url>`.
- `GatewayServer.route(asked) -> (name, model)`: not a non-empty text: `bad("model is required")`. One-service mode: `(None, asked)`. Else `asked.partition("/")`; an unknown name or nothing after the slash is `Fail(404, "not_found_error", "no service for the model id <asked>: an id is <service>/<model id>, the services here: first, second; door: in_use is api in forge/project/models.json, then models.py apply, then a new session")`. 404 is not in `RETRY_ON`, and nothing is sent.
- `messages`: `name, _ = srv.route(body.get("model"))` before `convert_request`; the session handed to `convert_request` and to `work` is `(rec["session"], name)`, so the opaque reasoning one service gave is never sent to another. `chat["model"]` stays the asked id: the latch, the log and the heartbeat's opening event use it, so a latch holds one id of one service.
- `fetch_reply`: `name, model = srv.route(chat["model"])`, `service = srv.services[name]`; the request goes to `service.upstream` with `service.key` and `dict(chat, model=model)`; `read_stream` gets `model` as the requested id.
- `work`: `convert_response(resp, self.server.route(chat["model"])[1], raw_reply)`, then the message's `model` is set to `chat["model"]`. Comparing with the service's own id and naming the asked one after it keeps I4 strict: a service that itself answers `first/big-1` to `big-1` is refused.
- `serve`: `--upstream` and `--key-env` lose `required`; new `--models`, `nargs="?"`, `const` the root of this copy (three `dirname`s of the file, as in `project.py`), help `serve the services of forge/project/models.json`. Neither `--models` nor both others, or `--models` beside one of them: exit 2, `give --models, or both --upstream and --key-env`.
- `asked_services(args) -> {name: (upstream, key_env)}`: one-service: `{None: (args.upstream, args.key_env)}`. With `--models`: a late `import models`, `models.load(root)`, and the services that an id of the table `api` names. An empty `api`: `Broken("... the table api names no model")`. The import stays inside the function, so the file still runs alone in one-service mode (a run in the brief's facts took it so).
- `serve_refusal(args, services)`: timeouts and log as today; then per service the address rules and `key_refusal` as today, with `service <name>: ` before the text when it has a name. Every unset or unfit variable is named in one run. New: no address may hold the value of any key, raw or percent-encoded; two services on different hosts (`urlsplit(...).netloc`) may not have one key value (`FIRST_API_KEY and SECOND_API_KEY hold one value: a key goes to its own service alone; door: make a key at each service`). No text holds a value.
- `Broken` from the file: its line on stderr, exit 2. Keys are read once, at the start. Redirects stay refused, so a service cannot pass its key on.

### 4.2 `forge/api.md`

First paragraph: `to the address you give, with your API key` becomes `to the address of each service, with your API key for it`. A line after it:

> With Anthropic's own API key alone you need no gateway: Claude Code takes it from `ANTHROPIC_API_KEY`.

The section `A model for each role`, whole, becomes:

> ## A model for each role, from several services
>
> `forge/project/models.json` names the model of every role ([the page on roles](docs/roles.md)). Fill in `api` and
> `services`, and write `api` for `in_use`:
>
> ```json
> "in_use": "api",
> "api": {"lead": "first/big-1", "architect": "first/big-2", "critic": "first/big-1",
>         "designer": "first/big-1", "builder": "second/vendor-x/mid-1", "scout": "second/small-1"},
> "services": {
>   "first": {"upstream": "https://api.first.example/v1", "key_env": "FIRST_API_KEY"},
>   "second": {"upstream": "https://api.second.example/v1", "key_env": "SECOND_API_KEY"}
> }
> ```
>
> What stands before the first slash names the service. The rest is the exact id that the service puts in its replies:
> the gateway refuses a reply that names another. A service must speak Chat Completions. One service is fine too.
>
> ```sh
> python -B forge/tools/models.py apply
> ```
>
> Terminal 1: each key into its own variable, one line at a time, then the gateway.
>
> ```sh
> read -rs FIRST_API_KEY && export FIRST_API_KEY
> read -rs SECOND_API_KEY && export SECOND_API_KEY
> python -c "import os; os.makedirs('logs/budget', exist_ok=True)"
> python -B forge/tools/chat_gateway.py serve --port 8787 --models --log logs/budget/gateway.jsonl
> ```
>
> Terminal 2:
>
> ```sh
> python -B forge/tools/chat_gateway.py ready --port 8787
> unset ANTHROPIC_API_KEY FIRST_API_KEY SECOND_API_KEY
> export ANTHROPIC_DEFAULT_HAIKU_MODEL=second/small-1
> ANTHROPIC_BASE_URL=http://127.0.0.1:8787 ANTHROPIC_AUTH_TOKEN=gateway-local claude -p "your task"
> ```
>
> The session takes the Lead's model from its settings; for an Architect session add `--model` with the Architect's id.
> The `export` line gives Claude Code's own small calls, if it makes any, to the scout's model. An id with no service in the
> file gets an error that names the services, and is sent nowhere. Each key goes to its own service alone.
>
> Before a session without the gateway, write `claude` for `in_use`, run `apply` and open a new terminal.

`What was measured`: the last line, `- Not measured: an interactive session; an id with a colon or @.`, becomes `- Not measured: an interactive session; two real services in one run; an id with a colon or @.` (`@` in backticks, as now). The other lines stay. When the Lead has made the run of section 7, the Lead changes that line.

### 4.3 Tests, strongest first

test: 1. Two stand-in services with two keys in one gateway: ids `a/m-1` and `b/v/m-2:x@1` reach their own service as `m-1` and `v/m-2:x@1`; each saw its own key in `Authorization` and the other's nowhere in headers or body; the reply names the asked id, streamed and not.
test: 2. Service `a` answers 400 with both keys in its text: neither is in the reply or the log. One key is the beginning of the other.
test: 3. `claude-haiku-5-5`, `c/m` and `a/` get 404 with the names of the services, and no service saw a call; `a` serving another id is 502 and latched, `a/m-1` served as `a/m-1` too, while `b` goes on.
test: 4. `serve` refusals by table: `--models` beside `--upstream`; neither; one variable unset (named); one value for two hosts; the second key inside the first address; the file absent; `api` empty. Exit 2, no value printed.
test: 5. A reasoning string from `a` is sent back to `a`, and not to `b` in the same session with the same tool ids.

The one-service tests of today stay unchanged; they are the proof that the old options work as before.

**DoD:** `python -B -m pytest forge/tests/test_chat_gateway.py -q -p no:cacheprovider`; Grep `srv\.key\b|server\.key\b` in the file: 0 hits, control `srv\.keys` hits.

## 5. Node 3: install, start and update

**Owns:** `forge/tools/install.py`, `forge/tools/start_project.py`, `forge/forge-build.json`, `forge/tests/test_install.py`, `forge/tests/test_start_project.py`, `forge/docs/install.md`, `forge/docs/project.md`.
**Estimate** (not measured): 45 nonblank code lines, 2 of data, at most 40 new test lines beside lines reworded in place.

### 5.1 `forge-build.json`

`lines` gets `.codex/config.toml` and the five `.codex/agents/*.toml`. All six have LF ends (Grep for CR in `.codex`, 0 files), which `lined` demands. An installed copy whose Codex file is untouched gets its kept text at the next update. One that a person changed before stays `yours`, as today.

### 5.2 `start_project.py`

`TARGETS`: `models.REL` after `forge/project/PRINCIPLES.md`, before `project.REL`. `texts_of`: `texts[models.REL] = models.text_of(os.path.abspath(a.root))`. It runs after the install has written the release's files, so it reads what will stand. In a folder with none of the places every role is `null`; the file is sound. In `look_problem` the tuple `(BESIDE, REMOTE)` becomes `(BESIDE, REMOTE, models.REL)`: a project begun before this file has none in git.

### 5.3 `install.py`

- `project_of`: `models.REL` and `*models.PLACES` join the paths read.
- Before `judge_file`:

```python
def model_in(path, raw):
    """The model a place names; None for any other file, for no file and for one that cannot be read."""
    try:
        return models.stands(path, raw) if path in models.PLACES else None
    except project.Broken:
        return None


def carried(path, raw, held):
    """The release's text with the model that held names: a release's default is no change of the project's file."""
    want = model_in(path, held)
    try:
        return raw if raw is None or want is None else models.swapped(path, raw, want)
    except project.Broken:
        return raw
```

- `judge_file`. The digests are judged over the raw texts, as today. After the line `since = ...`:

```python
    if act == "replace":
        after = carried(path, after, mine)
        act = "recorded" if after == mine else act
```

  In the call of `join`, `theirs` becomes `carried(path, theirs, kept)`; `kept` and `mine` go in as they are. After the line `note = ...`:

```python
    was, now, stays = (model_in(path, raw) for raw in (mine if kept is None else kept, theirs, mine))
    if stays and now and now not in (was, stays):
        said.notes.append("the release's default model in %s is %s, yours stays %s" % (path, now, stays))
```

  The manifest row and the kept text stay the release's own bytes (`kept_rows`, unchanged).
- `models_rows`, called in `rows_of` in a line of its own after `data_rows`, `rows += models_rows(proj, rows, said)`:

```python
def models_rows(proj, rows, said):
    """The row of forge/project/models.json: made once, of the models that stand after the run; the start makes a new project's."""
    raw = proj.files[models.REL]
    if raw is not None or proj.files[project.REL] is None:
        return [] if raw is None else [change(models.REL, raw, raw)]
    files = {**proj.files, **{row.path: row.after for row in rows}}
    said.notes.extend("%s names no model that can be read: null in %s" % (path, models.REL) for path in models.PLACES
                      if files.get(path) is not None and model_in(path, files[path]) is None)
    return [change(models.REL, None, models.made(files))]
```

An update keeps the model that stands in each file, applied or not. It does not judge `models.json`: a fault there, or a difference, is older than the update, and the row `models` names it. The row of `change(REL, raw, raw)` writes nothing and lets `place_faults` see an uncommitted edit.

### 5.4 Texts

`forge/docs/install.md`, Update, after `are joined by key and hook.`:

> The Codex role files and `.codex/config.toml` are updated line by line too. A model name never stops an update: the names in your
> `forge/project/models.json` stay, and the plan says when the release has a new default.

What stays yours, first item, at its end:

> A project that has no `models.json` yet gets one, made from the models that its files name.

`forge/docs/project.md`: `The four files in` becomes `The five files in`; the table gets the row:

> | `models.json` | the model of each role: [how to change one](roles.md#changing-a-model) |

and `CLAUDE.md, the role pages and forge/COORDINATOR.md do` becomes `CLAUDE.md`, the role files of both hosts and `forge/COORDINATOR.md` do.

### 5.5 Tests, strongest first

test: 1. An update over three places at once (a role page, `.claude/settings.json`, a Codex TOML): the file names X, the release changes its default from A to B, changes the line beside the model and adds one; the project has an own line on the other side. No clash, `--keep-mine` not needed; each place has X, the file says X, the release's lines and the project's stand; the plan says the default B once; the kept text is the release's bytes.
test: 2. The same project with no `models.json`: after the write the places name what they named before, and the made file says so and passes `models.parse`; a second run says `the same version, nothing changed`.
test: 3. A role file the project deleted: `null` in the made file, not brought back.
test: 4. An uncommitted `models.json`: refused as changed, nothing written.
test: 5. A role page whose `model:` line the project took out, `null` in the file: the release changes the default; no clash, the line stays out, the release's other line comes.

Existing tests to reword in place: `installed()` also puts a `models.json` made over its files (else `test_hidden_journal` and others get a new row); `test_hook_files` uses `model` as its sample of a clash, which is now none: take another key, `theme`; `test_start_project.py`: the list `NINE` gets the new path before the workflow, and 9 becomes 10 in its four places (`of 9` twice, `< 9`, `range(9)`).

**DoD:** `python -B -m pytest forge/tests/test_install.py forge/tests/test_install_joins.py forge/tests/test_start_project.py forge/tests/test_forge_build.py -q -p no:cacheprovider`; then, committed, `python -B forge/tools/forge_build.py prove --no-tests` (it installs, updates and runs every CI row, `models` among them).

## 6. Every edge of the dispatch

| Edge | Answer | Node |
|---|---|---|
| file absent | `check`, `show`, `apply`, `serve --models` stop with the door; an update makes it | 1, 2, 3 |
| empty, cut, not JSON | one line, exit 1 (`serve`: 2); nothing written; an update leaves the file as it is | 1, 2 |
| role missing or unknown | `lacks the field scout`; `holds the extra field cook` | 1 |
| blank or key-like value | refused, the value not printed | 1 |
| `in_use` `api` with an empty table, or a role with no service | refused by `parse`, so by all callers | 1 |
| id with several slashes, a colon, a dot, `@` | split at the first slash; `@` at the start is quoted in a role page; all pass test 1 of nodes 1 and 2 | 1, 2 |
| two services, one address | allowed, two keys | 1 |
| two services, one variable; or one value in two variables for two hosts | refused by `parse`; refused by `serve` | 1, 2 |
| a variable unset at `serve` | exit 2, every such variable named; only services that `api` uses are asked for | 2 |
| a key reaching another service or a log | I3: chosen by route alone, all keys scrubbed, no redirect, no key in any address | 2 |
| `apply` stopped half way | written files are whole; `check` red; run again | 1 |
| a role page edited around the model line | `apply`: only the value; update: joined, the release's text with the model of its base | 1, 3 |
| CR LF | the value's bytes alone change; an update that replaces a file converts line ends as today | 1, 3 |
| update with no `models.json` | made from what stands; no model changes | 3 |
| update with a changed default | what stands stays, the plan names the default, no clash | 3 |
| the part `api` absent | `models.py` is core and imports nothing of it; `api: {}` is sound | 1 |
| the home itself | its own committed file; `install.py` refuses the home as today; no release holds the file | 1 |
| a Codex file absent | made as `null`; gone later: `check` red, door: bring it back or `null` | 1, 3 |
| a call for an id with no service | 404 with the names, nothing sent, not retried, not latched | 2 |

States of what is read between two calls: `apply` and `check` read each file once per run; a place another program changes between `apply`'s read and its write loses that change (the window is one run; an editor open on the file is the person's). The gateway reads the file once at the start: a later edit needs a restart.

Who else writes the places: a person's editor, `install.py`, a release's own text at the first install. Who else writes `models.json`: the person or a session, `start_project.py` once, `install.py` once. Who else says how to set a model: `roles.md` and `api.md`, both changed here; no other page (Grep below).

## 7. Producers, readers, trail

**Producers.** `models.json`: the home's by node 1; a new project's by `start_project.py`, an old one's by `install.py`, both node 3. The kept texts of the six Codex files: `install.py::kept_rows`, unchanged. The run on two real services, Anthropic's address one of them: the Lead, after the merge and before 1.0.0, with the keys in his own terminal. The changelog line: whoever raises `forge/VERSION`; proposed text: `One file, forge/project/models.json, names the model of every role; the gateway serves several services in one run.`

| Reader | Answer |
|---|---|
| `forge/hooks/budget.py::astray` | unchanged; reads `architect.md` and `settings.json`, strips quotes |
| `forge/tools/spend.py::posts` | node 1, one line; compares with the id in the transcript, which is the asked id since the gateway names it so |
| `forge/tools/other_vendor.py` | unchanged; `tomllib` over `critic.toml` |
| `forge/hooks/session_start.py`, `ratchets.py`, `size_ratchet.py` (`settings.json`) | unchanged; they read hooks |
| `forge/hooks/dispatch_line.py` | unchanged; file stems of the role pages |
| `forge/tools/codex_arm.py` | unchanged; its `config.toml` is one in its own home folder |
| `measure/tools/arm.py`, `seeded.py` (`chat_gateway.is_local`, `hello`) | unchanged; both functions and the three headers stay |
| `forge/tools/rule_cuts.py` | node 1, section 3.6: the `model:` line of a page's head is no rule text |
| `forge/budgets.json`, `rules_worker` (the bytes of the role pages) | unchanged; a new project has about 43500 of 50000 bytes. This repository has 49997 of 50000: long ids of `api` in its own role pages would turn `size` red here |
| `measure/tools/seeded.py::role_model`, `measure/tools/arm.py` (`ROLE_FILE`) | unchanged; they read a role page at a commit, the place and not the file |
| `forge/other-vendor.md`, the skill `other-vendor` (`critic.toml` names the model) | unchanged; still true |
| `forge/tools/ci.py`, both workflows | unchanged; the row comes by the list, group `quick-a` |
| `forge/tools/forge_build.py` | unchanged; reads `lines`; `prove` runs the new row |
| `forge/forge-docs.json` | unchanged; its kinds `checks` and `tools` list the new names by themselves |
| `forge/tools/page_merge.py`, `install_joins.py`, `release_manifest.py` | unchanged; they get other bytes, no new form |

Readers search, blind spots: a transitive reader: `measure/tools/seeded.py` through `arm.py`, answered above. A built path: `spend.py`, `budget.py`, `other_vendor.py` build theirs from parts and were found by the file names. Pinned values: `NINE` and `of 9` in `test_start_project.py`, named in 5.5. A short stem: `models` also names `forge/models/` (`tlc.py`, `replay.py`): a folder, no clash with `forge/tools/models.py`; no file `models.py` stood under `forge/` (Glob, 0). Prose out of scope: `forge/CLOUD.md` and `AGENTS.md` stay true. Stale base: see section 1, Order.

Searches made: Grep `claude/agents|codex/agents|config\.toml|settings\.json|\bmodel:|"model"` over the hooks, tools, general pages, docs and data of `forge/` (every hit in code is in the table above or reads a transcript's own `model` field); Grep `chat_gateway|start_project|forge-build\.json|ci-jobs\.json` over `.claude`, `.github`, the root pages and `forge/` without tests: 20 files; Grep `chat_gateway|make_server|cg\.|Gateway-Upstream` over `measure/tools` and `measure/tests`.

Read whole: the brief, `chat_gateway.py`, `install.py`, `install_joins.py`, `page_merge.py`, `project.py`, `start_project.py`, `forge_build.py`, `ci-jobs.json`, `forge-build.json`, `forge-docs.json`, `roles.md`, `checks.md`, `install.md`, `project.md`, `api.md` of `api-real`, `forge/project/ROLES.md`. In part: `test_install.py`, `test_chat_gateway.py`, `test_start_project.py`, `test_home.py`, `budget.py`, `spend.py`, `secret_scan.py`, `COORDINATOR.md` (Tiers and roles), the heads of the role files, `result.txt` and `result-2.txt` of the two gateway runs.

Not measured by the designer (no shell): every line estimate; the exact gists `rule_cuts.py` will print; whether `vulture` counts a function used only by tests.

## 8. Forks

| Id | Question | Options | Recommended; the nodes run on it |
|---|---|---|---|
| F1 | The owner's example is the Lead on Anthropic beside a scout on another service. Ruling 6 leaves the Messages kind out. Anthropic also offers a Chat Completions address, `https://api.anthropic.com/v1` (estimate, from memory, not verified), and the gateway as drafted would call it as any service. Does the page name it? | a) page silent until the Lead has made one real run through it; b) name it now with `not measured`; c) leave the example out of this version | a), and the Lead's run of section 7 takes this address as one of its two services, before 1.0.0, with a key made for one workspace. It passes: `forge/api.md` gets the line below. It fails: the page says that the Lead on Anthropic beside a worker on another service does not work yet, and the owner is told, since it is her example. `- Measured with Anthropic's Chat Completions address, https://api.anthropic.com/v1, as one of two services in one run. Anthropic calls it a tool for testing, not a long-term solution, and it has no prompt caching: a long session costs more there than in Claude Code without the gateway.` |

## 9. Small choices closed here

1. `null` is legal in all three tables, one meaning everywhere.
2. `parse` gives the first fault, not all: `project._row` works so, and a second run is cheap.
3. `apply` adds no missing `model:` line: where it goes in a person's own page is the person's choice.
4. Only services that the table `api` uses need a key at `serve`; the others may stand in the file.
5. `--models` takes an optional folder, so that a test or another checkout can be named.
6. The key-like test is not run on `upstream`: a real address may hold a long account id. The gateway looks there for the real keys.
7. The gateway does not limit ids to those of the table `api`: any model of a listed service may be asked for by `--model`.
8. The six Codex files join `lines` in place of a second rule for them in the updater.
9. Node 1 stands first, not beside node 2: the gateway's tests need the real reader of the file.

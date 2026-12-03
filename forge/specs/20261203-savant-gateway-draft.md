# Draft t-9249: another model behind the same harness -- the chat gateway, the per-model env, the canary (L-133, W-355 (2))

designer: this file (draft for Lead acceptance; no dispatch uses it before)
brief: forge/specs/20261203-savant-gateway-brief.md. Not a factory node (`factory/` untouched): `project differs:` / `free agent:` do not apply.
Nodes: N1 the gateway (new files) -> N2 launcher and data (imports N1's `hello`) -> N3 the guide text (after N1, N2 and G1 are in main). Lead steps L1-L3 (section 6) run after N3.

## 1. Scope, variety, invariants, owners, facts

### 1.1 What is built
A stdlib program on 127.0.0.1 turning Claude Code's Messages calls into Chat Completions calls to SubQ and back; arms.yaml `launch.endpoints` pointing examinee sessions of one model id at it; the fingerprint naming the gateway; a one-task `canary` set. Harness, tools, trees, role files, judge: unchanged.

### 1.2 Variety walk (forge/siblings.md)
- axis 1 (one road): ONE `{env:NAME|default}` resolver, `arm.resolve`, read by seeded.py `projects_dir` (its private `ENV_REF` goes) and by the new env; ONE hello probe, `chat_gateway.hello`, read by `ready` and seeded.py's preflight; examinee env reaches the harness only through arm.py `run_cmd`. The endpoint is a data row read by model id, default "no row = today's launch" (AR-1): no model, provider or harness name in code; another OpenAI-compatible model is one more row; L-130's adapter may read it (its zone, reported).

### 1.3 Invariants touched
- I1 (one model id per exam): kept; the env is keyed by that id, so both arms get it and no Claude participant ever does.
- C0-4 K2 (no money key written): the gateway writes no cost; arm.py's drop is unchanged.
- I7 (arm.py the one launcher): kept; DoD: no `subprocess` call is added outside arm.py `run_cmd` (grep in N2's hand-back).
- I2 (stand files never in an arm tree): `forge/tests/test_chat_gateway.py` joins seeded.py `ALWAYS`; `measure/tools` is already there. DoD: test_tree_per_arm's list carries it.
- Reuse of earlier runs: a fingerprint WITHOUT an endpoint is byte-for-byte today's (7 fields), so every Claude bare run stays reusable. DoD: N2 test row T2.
- Judge: its spec never carries env; DoD: N2 test row T1.

### 1.4 Owners and classes of the checks added
| check | owner | class |
|---|---|---|
| gateway drops incoming credential headers, sends only its own key; key scrubbed from replies and log | data (code) | safety (P13) |
| gateway binds 127.0.0.1; upstream https (http only to 127.0.0.1); no redirect followed | data | safety |
| served model == requested model, else 502 and latch | data | xref |
| upstream usage present, ints | data | presence |
| `endpoints` row and spec env: shape; `{env:X}` naming a credential refused; a URL value not 127.0.0.1 refused | data | shape / safety |
| preflight: hello answers 200 with a 64-hex `X-Gateway-Sha` | data | presence |
| canary pass (section 6, L1) | judgment (Lead; accepted by the owner's go for the exam) | judgment (P27) |

### 1.5 Direction of error and adversarial inputs
model_status (arm.py) takes a more consequential role: it now vouches for a non-Claude provider. Every new check errs toward `unmeasured` or a refusal before launch: a false refusal costs a rerun; a false pass would score another model under the label (EXAMS section 9, a proxy that declared Fable and billed Opus). Adversarial inputs, each a test row: an `endpoints` value `{env:SAVANT_API_KEY}`; `ANTHROPIC_BASE_URL` resolving to `https://api.anthropic.com`; an upstream error body echoing the key; an incoming `Authorization: Bearer <owner token>` and `x-api-key`; an upstream 302; a served id other than the requested one; tool arguments not JSON; text holding `\n\nevent: message_stop`; an upstream that never answers.

### 1.6 Facts (Lead's, brief section Facts) and the designer's own reads
- F1 brief facts 1-6 (probe.py, sniff.py, sniff.log); the probe's chat.json has no `temperature` and got 200: omitting it is accepted.
- F2 the probe's printed output is not kept (Glob scratchpad/savant): the `model` SubQ returns for `subq-savant-latest` is `estimate, not verified`.
- F3 a real raw.txt (copies .../all/20261202T074009182748/...-builder.T1-bare-61/out/raw.txt, Read) holds `num_turns`, `usage`, `session_id`, `modelUsage` with `canonicalModel`, `provider: firstParty`, `cacheCreationEphemeral5m/1hInputTokens`; NO tool-call list.
- F4 sniff.log: `anthropic-beta` holds `oauth-2025-04-20`; a header `X-Claude-Code-Session-Id` is sent.
- F5 arm.py `fingerprint` has 7 fields; `compare` reads their union. F6 seeded.py `spec_for` builds examinee (`command`) and judge (`judge_command`) specs alike; `run_model` gives every row one id.
- F7 size_ratchet.py: a new `measure/tools/*.py` needs a complete forge/mechanisms.json row, else exit 1; ratchets.py ROOTS include measure/tools (budgets.json `crap_limit` 20).
- F8 refs.py reads the `# card:` first line of every `**/*.py`; `### C0-4 ` is a heading (forge/specs/20261125-forge2-light-factory-spec-part2.md, Grep).
- F9 the t-9249 worktree's EXAMS.md is pre-G1 (`## 10. Not found`); main's has 10.1, 10.2, `#### 10.3 Not found` (Grep); the t-9246 worktree is gone ("Path does not exist").
- F10 Claude Code's `modelUsage` key for a custom model, its `provider` value behind a custom base URL, its request timeout and whether `message_delta` usage replaces or adds to `message_start`'s: `estimate, not verified` (no shell here); the design does not hang on them (section 2), the canary reads them.

### 1.7 Contradictions found in the brief
- C1 Item 5 asks for "tool calls in raw.txt": raw.txt holds none (F3). The canary reads `num_turns` from raw.txt and the tool calls from the gateway log.
- C2 Item 6 names "10.3": 10.3 in main is "Not found" (F9). N3 inserts the new 10.3, Not found becomes 10.4 (Grep `10\.3` outside logs, specs, runs: only that heading).
- C3 Item 3 "per-arm env": arms share one model id (I1) and the rows `new`/`bare` serve every participant; an env there or on the launch row would send Claude participants to the gateway. Keyed by model id (fork Q2).
- C4 End state names `subq-savant-latest`; the owner said "Savant" (W-355). An alias that can move between exams while the fingerprint stays equal lets a later exam reuse bare runs of another version (fork Q1).
- C5 Item 1 "how it starts and stops per exam step": the bare and participant steps of one model run inside one detached driver (EXAMS Part B step 6), so the gateway lives for the model's whole exam, not per step (section 2.4).

## 2. Decisions

### 2.1 Served model id (brief item 2)
The gateway passes the requested `model` to SubQ unchanged and refuses (502 `api_error`, "served model <s> is not the requested <r>") any response whose `model` is absent or differs by one character; after one mismatch it answers every later request for that requested id with the same 502 without calling upstream (latch; Claude Code retries a failed call 5 times, sniff.log, each a paid call). `message_start.message.model` is SubQ's `model` field. So whatever Claude Code keys `modelUsage` by -- the response's model or its `--model` (F10) -- a measured run's key equals SubQ's served id and `model_status` checks a served id, not an echo; no measurement is needed to decide, the canary records it. If SubQ serves `latest` as `subq-savant-1.4`, the canary fails here and the exam runs `--model subq-savant-1.4` (both rows exist).

### 2.2 Per-model env (brief item 3)
arms.yaml `launch.endpoints` (optional mapping): model id -> `{"env": {NAME: template}, "unset": [NAME], "hello": template}`. Templates resolve `{env:NAME}` and `{env:NAME|default}` at launch time in arm.py, so launch.json holds templates only, never a resolved value. Applied only where seeded.py builds an examinee spec (`command`); never to `judge_command`, never to the version command, never to `--dry-run` (it runs no session). `unset` names leave the examinee's environment: the SubQ key and the owner's ANTHROPIC_API_KEY never reach Claude Code. The gateway sha joins the fingerprint as field `endpoint`, present only for an endpoint spec.

### 2.3 Tokens and price (brief item 4)
The gateway sends SubQ's own counts: `input_tokens` = prompt_tokens - cached, `output_tokens` = completion_tokens, `cache_read_input_tokens` = cached only when SubQ reports `prompt_tokens_details.cached_tokens`; no cache-write fields (AR-27: an unreported count is never sent as 0); reasoning tokens to the log only. What Claude Code writes in modelUsage is read by the canary (`estimate, not verified`); arm.py collect then says `tokens` measured or `unmeasured: no cacheCreation...`, either stands. Price stays `unmeasured` (no rates.yaml row; the gateway never invents Claude's run_expect fields). The table has no token or price column (tokens go to score rows only); result.md may give Savant's token totals from the gateway log, labelled "SubQ tokenizer", never in one column with Claude counts (one metric per comparison). status.py `new USD` counts judges only for Savant: its spend is watched in the gateway log.

### 2.4 Start, stop, waits (brief item 1)
The Lead starts the gateway detached before the canary and keeps it for the model's exam; `ready` waits at most 30 s for hello (cap 120); seeded.py refuses a run whose hello does not answer in 5 s; `stop` ends it; `--idle-exit` (default and cap 3600 s without a request) ends a forgotten one. `--timeout` default 540 s (cap 600), below Claude Code's request timeout (estimate 600 s, F10): a slow call ends as a 504 that Claude Code retries.

### 2.5 Upstream form
Upstream `stream: false` (the measured form), re-emitted as Anthropic SSE when the request has `stream: true`: status and errors are known before the first byte, so SubQ errors keep their status. Nothing is sent while SubQ thinks (fork Q4).

## 3. N1 -- the gateway

owns: measure/tools/chat_gateway.py (new), forge/tests/test_chat_gateway.py (new), forge/mechanisms.json (one row added)
designer: forge/specs/20261203-savant-gateway-draft.md (once accepted)
First line of both .py files: `# card: C0-4 (the chat gateway behind the launcher, draft t-9249)` (F8). Stdlib only (http.server ThreadingHTTPServer, urllib.request, json, hashlib, threading, argparse).

### 3.1 Command line
```
chat_gateway.py serve --port P --upstream URL --key-env NAME --log FILE [--timeout S] [--idle-exit S]
chat_gateway.py ready --port P [--wait S]
chat_gateway.py stop --port P
```
- No option carries a key; `serve` reads `os.environ[NAME]` once. Exit 2 with one line naming the problem (never a value) when: NAME unset or empty; URL not `https://`, except `http://127.0.0.1[:port]`; `--timeout` outside 1..600, `--idle-exit` outside 1..3600, `--wait` outside 1..120; the log cannot be opened for append; the bind fails ("port P in use").
- `serve` binds `("127.0.0.1", P)` (P 0 = any free port, for tests), prints `listening 127.0.0.1:<port> sha <sha>` and flushes; SHA = sha256 of the gateway file's own bytes.
- `ready`: HEAD hello every 0.5 s until 200 or `--wait` (default 30) s; exit 0 printing `ready <sha>`, else 1 `not ready after <S> s`.
- `stop`: POST `/__gateway/stop`, timeout 5 s; exit 0 `stopped`, 1 `no gateway on port P`.
- `hello(url, timeout)` -> `(status or None, sha or None)`: the one probe (urllib, no proxy, no redirect); `ready` and seeded.py call it.
- `make_server(port, upstream, key, log, timeout, idle)` returns the server (tests run it in a thread).

### 3.2 Routes
- HEAD or GET `/api/hello` -> 200, header `X-Gateway-Sha: <sha>`, empty body.
- POST `/v1/messages` (any query, e.g. `?beta=true`) -> the mapping below.
- POST `/__gateway/stop` -> 200, then shutdown from another thread.
- Anything else (count_tokens included) -> 404 Anthropic error `not_found_error`, logged.
- Handler socket timeout 60 s; Content-Length required (else 411), at most 32 MiB (else 413 `request_too_large`); body not one JSON object -> 400.

### 3.3 Request: Messages -> Chat Completions
| Anthropic field | Chat field |
|---|---|
| `model` (required str) | `model`, unchanged |
| `max_tokens` | `max_tokens` |
| `system` str, or list of `text` blocks | first message `{"role": "system", "content": texts joined by "\n\n"}`; another block type -> 400 |
| user `content` str | `{"role": "user", "content": s}` |
| user blocks | every `tool_result` first, in order, as `{"role": "tool", "tool_call_id": tool_use_id, "content": text}`; then one user message of the `text` blocks joined by "\n\n" |
| `tool_result.content` str or blocks | text blocks joined; `is_error: true` prefixes `[tool error] ` |
| `image` / `document` block (user or tool_result) | text `[image omitted by the gateway]`; counted in the log as `images_dropped` |
| assistant str or blocks | `text` blocks joined -> `content` (None when empty); `tool_use` -> `tool_calls[] {id, type: function, function: {name, arguments: json.dumps(input)}}`; `thinking`, `redacted_thinking` dropped; a message left with neither is skipped |
| any other block type | 400 `unsupported block <type>`, no upstream call |
| `tools[] {name, description, input_schema}` | `{"type": "function", "function": {name, description, parameters: input_schema}}`, every tool as sent (DeferredToolPlaceholder too: the same tools as Claude arms); a tool without `input_schema` -> 400 |
| `tool_choice` auto / any / tool / none | `"auto"` / `"required"` / `{"type": "function", "function": {"name"}}` / `"none"`; `disable_parallel_tool_use: true` -> `parallel_tool_calls: false` |
| `stop_sequences` | `stop` |
| `stream` | upstream always `false`; the reply form follows the incoming value |
| `thinking`, `context_management`, `output_config`, `metadata`, `temperature`, `top_p`, `top_k`, `service_tier`, any other key | dropped; key names logged in `dropped` |
`cache_control` inside any block is ignored. The Chat body never holds `temperature` or `top_p`.

Upstream call: POST `<upstream>/chat/completions`, headers exactly `Content-Type: application/json`, `Accept: application/json`, `Authorization: Bearer <key>`, `User-Agent: chat-gateway/1`; no incoming header is forwarded (Authorization, x-api-key, anthropic-*, X-Claude-Code-Session-Id, X-Stainless-*). Redirects are not followed; for host 127.0.0.1 no proxy, otherwise the environment's proxy as probe.py used it. The gateway never retries.

### 3.4 Response: Chat Completions -> Messages
- `model` absent, not a str, or != requested -> 502 and latch (2.1).
- `usage.prompt_tokens`, `usage.completion_tokens` not non-negative ints -> 502 `upstream usage missing`.
- `choices[0].message`: `content` str (or a list of text parts, joined) -> one `text` block when non-empty; each `tool_calls[i]` -> `{"type": "tool_use", "id", "name", "input"}`; `arguments` "" -> `{}`; arguments not JSON or not an object -> 502. Id: the upstream id when it matches `[A-Za-z0-9_-]{1,64}`, else `toolu_` + first 24 hex of its sha256 (a missing id: of `<response id>:<i>`); the same rule maps the id back in the next request, so ids agree within each request.
- `stop_reason`: tool_use blocks present -> `tool_use`; else `stop` -> `end_turn`, `length` -> `max_tokens`, `content_filter` -> `refusal`; any other value -> 502.
- Message: `{"id": "msg_" + id or sha, "type": "message", "role": "assistant", "model": served, "content": blocks, "stop_reason", "stop_sequence": null, "usage": U}`, U as 2.3.
- Not streaming: that JSON, 200.
- Streaming: 200, `Content-Type: text/event-stream`, Content-Length set, events each `event: <type>\ndata: <json.dumps>\n\n`, in order: `message_start` (message with `content: []`, `stop_reason: null`, usage U with `output_tokens: 0`); per block i `content_block_start` (`{"type": "text", "text": ""}` or `{"type": "tool_use", id, name, "input": {}}`), `content_block_delta` (`text_delta` with the whole text, or `input_json_delta` with `partial_json` = json.dumps(input)), `content_block_stop`; `message_delta` (`delta: {stop_reason, stop_sequence: null}`, usage U); `message_stop`.

### 3.5 Errors
Every error reply is `{"type": "error", "error": {"type": T, "message": M}}`. Upstream HTTP status s -> the same s; T = 400 invalid_request_error, 401 authentication_error, 403 permission_error, 404 not_found_error, 413 request_too_large, 429 rate_limit_error, 503 and 529 overloaded_error, other >= 500 api_error, other 4xx invalid_request_error; M = `upstream <s>: <body, first 500 chars>`. Upstream 3xx -> 502 `upstream redirect refused`; timeout -> 504 api_error `upstream timeout after <S> s`; connection failure -> 502 `upstream unreachable (<exception class>)`; 200 with no JSON object or no `choices[0].message` -> 502. Every string forwarded or logged has the key replaced by `<key>`.

### 3.6 Log
`--log` (JSONL, append, flush per line, one lock). Per request: `ts`, `method`, `path` (no query), `session` (the X-Claude-Code-Session-Id value or null), `model`, `served`, `status`, `ms`, `finish`, `stop_reason`, `tools_called` (names), `usage` {prompt, completion, reasoning, cached} as SubQ sent them (absent ones omitted), `dropped`, `images_dropped`, `error` (first 200 chars). Never a body, a header value other than the session id, or the key. `serve` start and idle exit are lines `{"event": "start", "sha", "upstream", "port"}` and `{"event": "idle-exit"}`. The file goes in the exam's report folder (EXAMS Part B step 10), never in a result base or under copies_root.

### 3.7 forge/mechanisms.json row
id `measure/tools/chat_gateway.py`, the six fields: protects (another model's API under the same harness, served id checked, key held by the gateway only), origin (W-355 (2), L-133, draft t-9249), cost (nonblank lines at merge; one process per model exam), pays (the Lead at a non-Claude exam), detector (`none -- the canary of EXAMS 10.3 is read by the Lead`), skip (seeded.py refuses an endpoint run with no gateway answer; started by hand).

### 3.8 Tests (forge/tests/test_chat_gateway.py; a fake upstream ThreadingHTTPServer on 127.0.0.1:0 in-process records path, headers and body and answers a queued (status, body, delay); the gateway via make_server in a thread; the key is a test value set by monkeypatch; never the live API)
test: credentials: a request with `Authorization: Bearer OWNER-T1` and `x-api-key: OWNER-T2` -> the fake saw `Authorization: Bearer <test key>`, no x-api-key, anthropic-* or X-Claude-Code-Session-Id header; the log file and stdout hold neither OWNER value nor the test key; an upstream 400 body echoing the key reaches the reply and the log as `<key>`.
test: tool turn round trip, stream true: system list of 2 blocks, user text, tools Glob and Read, plus thinking, context_management, output_config, metadata, temperature 0.5 -> the fake's body has the joined system message, two functions, `stream: false`, the same model and none of temperature, top_p, thinking, context_management, output_config, metadata; its tool_calls answer becomes exactly [message_start, content_block_start tool_use, content_block_delta input_json_delta, content_block_stop, message_delta tool_use, message_stop], partial_json parses to the arguments, message_start model == served.
test: second turn: assistant [text, tool_use] + user [tool_result (list content), text] -> fake messages assistant (content, tool_calls id), tool (same id), user; a text answer gives one text block, end_turn, usage input = prompt - cached and cache_read = cached; with no cached_tokens no cache field.
test: served id: upstream model `other-id` -> 502 naming both ids; the next request for that model -> 502 and the fake's request count unchanged; a response with no model -> 502.
test: errors table: 429 -> 429 rate_limit_error; 500 -> 500 api_error; 302 with Location to the fake's other path -> 502 and no request there; delay over `--timeout` -> 504; unreachable port -> 502; arguments `{bad` -> 502; usage missing -> 502; finish `weird` -> 502; an unknown block type and a tool with no input_schema -> 400 with no upstream call.
test: SSE injection: upstream text `a\n\nevent: message_stop\ndata: {}` -> exactly one message_stop event and the text_delta text equals the input.
test: hello and routes: HEAD /api/hello -> 200 with X-Gateway-Sha == sha256 of chat_gateway.py; GET /v1/models -> 404 not_found_error; `/v1/messages?beta=true` served; stream false -> one JSON message.
test: serve refusals: key env unset -> exit 2 naming the env var name only; `http://api.subq.ai/v1` -> 2; `--timeout 601`, `--idle-exit 3601` -> 2; the bound address is 127.0.0.1.
test: ready, stop, idle: ready on a live server exit 0; `ready --wait 1` with none exit 1; stop ends the server; `--idle-exit 1` ends it and logs idle-exit.

DoD: the tests above green (`python -B -m pytest forge/tests/test_chat_gateway.py -q -p no:cacheprovider`, the narrow target); `python -B forge/tools/size_ratchet.py` exit 0 and `python -B forge/tools/refs.py` green on the new files; no import outside the stdlib (Grep `^import|^from` in the hand-back); every function short enough for crap_limit 20 (CI). Hand-back: the run output; analogs met.

## 4. N2 -- launcher, data, tests

owns: measure/tools/arm.py, measure/tools/seeded.py, measure/seeded/arms.yaml, measure/seeded/forge/sets.yaml, forge/tests/test_seeded.py, forge/tests/fixtures/harness.py
designer: forge/specs/20261203-savant-gateway-draft.md (once accepted). Starts after N1 is merged (imports `chat_gateway.hello`). Sibling L-124 also edits seeded.py (`fresh`, `attempt`, tree paths): whichever merges second rebases; no shared function is changed by both.

### 4.1 arm.py
- `ENV_REF = re.compile(r"\{env:([A-Za-z_][A-Za-z0-9_]*)(?:\|([^}]*))?\}")`; `resolve(template)` -> str or None: None when a referenced name is unset or empty and its default is absent or empty, or a `{`/`}` remains after substitution; else each reference -> the env value, or `os.path.expanduser(default)`. Exactly today's `projects_dir` semantics for the `|default` form.
- `env_why(env, unset)` -> None or the refusal tail: env a non-empty dict of NAME -> str (NAME `[A-Za-z_][A-Za-z0-9_]*`); a referenced name matching `(?i)key|token|secret|passw|credential|auth` -> "env <NAME>: {env:<ref>} names a credential; the key goes to the gateway only"; unset a list of NAMEs.
- `local_why(name, value)`: a value starting with `<scheme>://` must be `http` with host `127.0.0.1`, else "env <NAME> points at <scheme>://<host>, not 127.0.0.1".
- `endpoint_why(row)` (for seeded.py's load): fields exactly env, unset (optional), hello; hello a str; env_why. Unknown field -> "unknown field X".
- Spec: optional `env`, `unset`, `endpoint`, all three or none; `endpoint` 64 lowercase hex; read_spec refuses otherwise (`spec <path>: ...`), via env_why too.
- `child_env(spec)` -> (None, None) for a spec with no env; else every value resolved (None -> why "env <NAME> does not resolve") and local_why'd; the result is `os.environ` copied, minus every key equal case-insensitively to an `unset` name, plus the resolved values.
- `launch`: harness unknown -> as today; else child_env's why -> row status `unmeasured: <why>`, no session, no `start` (collect then says "no harness session"); else `session(spec, task, out, env)`.
- `run_cmd(argv, cwd, env=None)` passes `env` to subprocess.run (None = the parent's environment: version command and judge). `harness_version` passes none.
- `fingerprint`: adds `"endpoint": spec["endpoint"]` only when the spec has one.
- Docstring: the spec's optional env, unset, endpoint; run_cmd's env.

### 4.2 seeded.py
- `LAUNCH` gains optional `endpoints`; `LAUNCH_TYPES["endpoints"] = dict`; load_arms runs `arm.endpoint_why` on every row: `measure/seeded/arms.yaml launch endpoints <id>: <why>`.
- `projects_dir` resolves through `arm.resolve`; its private ENV_REF goes.
- `endpoint_check(doc, model)` -> None when `endpoints` has no row for model; else: hello and every env value resolved (unresolved -> Refuse `endpoint <model>: <NAME> does not resolve`), local_why on each and on hello; `chat_gateway.hello(url, 5)` must give 200 and a 64-hex sha, else Refuse `endpoint <model>: no gateway answer at <url> (<status or error class>)`; returns sha256 of `json.dumps([env, unset, sha], sort_keys=True)`.
- `run`: `endpoint = endpoint_check(doc, model)` after `preflight` and before `claim_dir` (every refusal before the first launch); `ex.endpoint = endpoint`. `Exam.endpoint = None` at class level.
- `spec_for`: when `command_key == "command"` and the model has a row: Refuse `endpoint <model> not checked` if `ex.endpoint` is None; else `spec.update(env=row["env"], unset=row.get("unset", []), endpoint=ex.endpoint)`. `judge_command` specs never get them.
- `ALWAYS` gains `forge/tests/test_chat_gateway.py`.

### 4.3 arms.yaml
`launch.endpoints`, two equal rows `subq-savant-1.4` and `subq-savant-latest` (fork Q1 may drop one):
`{"env": {"ANTHROPIC_BASE_URL": "http://127.0.0.1:{env:CHAT_GATEWAY_PORT|8787}", "ANTHROPIC_AUTH_TOKEN": "gateway-local"}, "unset": ["SAVANT_API_KEY", "ANTHROPIC_API_KEY"], "hello": "http://127.0.0.1:{env:CHAT_GATEWAY_PORT|8787}/api/hello"}`
The `note` gains one sentence: endpoints = model id -> examinee env (templates resolved at launch by arm.py), never the judge; EXAMS 10.3.

### 4.4 sets.yaml
Set row `"canary": {"folders": ["builder"], "tasks": ["builder/T1"]}` (builder/T1 is in `positive`, read: sets.yaml). No steps (the table's by-step reads `none`).

### 4.5 fixtures/harness.py
Mode `env`: result = json.dumps of `ANTHROPIC_BASE_URL`, `ANTHROPIC_AUTH_TOKEN`, `GW_TEST_SECRET` from os.environ (None when absent); usage as other modes.

### 4.6 Tests (forge/tests/test_seeded.py; `fake_cmd` becomes `fake_cmd(argv, cwd, env=None)`; a hello stub is a ThreadingHTTPServer on 127.0.0.1:0 in a thread answering 200 with a fixed 64-hex X-Gateway-Sha)
test: T1 env reaches the examinee only: a world doc with an endpoints row for MODEL (env from `{env:GW_PORT|1}`, unset `GW_TEST_SECRET`), the hello stub, a recording run_cmd through arm_in_process -> the examinee call's env holds the resolved URL and token and no GW_TEST_SECRET; every version call and every judge call gets env None; launch.json holds the template, not the port; the same through a real `arm.py launch` subprocess with fixture mode `env` prints the resolved values and None for GW_TEST_SECRET.
test: T2 fingerprint: a spec with no endpoint gives exactly today's 7 fields (the key list asserted); with one, `endpoint` added; compare of two fingerprints differing only there -> `endpoint`.
test: T3 refusals (REFUSALS rows, run refused, no result folder): `{env:SAVANT_API_KEY}` in env -> "names a credential"; ANTHROPIC_BASE_URL `https://api.anthropic.com` -> "not 127.0.0.1"; hello `{env:GW_UNSET_X}` -> "does not resolve"; hello on a closed port -> "no gateway answer"; a stub answering without X-Gateway-Sha -> "no gateway answer"; an unknown field -> "unknown field"; `endpoints: []` -> "field endpoints must be a dict".
test: T4 arm.py spec refusals, launch --dry-run and collect alike: env without endpoint; endpoint `abc`; a credential reference.
test: T5 a value that does not resolve at launch -> status `unmeasured: env ANTHROPIC_BASE_URL does not resolve`, run.json with no `start`, only the version call made.
test: T6 resolve table: set / unset with default / `{env:A}` unset -> None / `{env:A|}` unset -> None / no closing brace -> None; the SESSIONS rows stay green unchanged.
test: T7 data: the committed arms.yaml loads with both endpoints rows; task_ids(ROOT, "canary") == ["builder/T1"], a subset of positive; test_tree_per_arm's list carries forge/tests/test_chat_gateway.py.

DoD: `python -B -m pytest forge/tests/test_seeded.py forge/tests/test_score.py -q -p no:cacheprovider` green (the narrow target; test_score reads SPEC_FIELDS and the shape, unchanged); Grep `subprocess` in seeded.py and arm.py shows no new call site; refs.py green. Hand-back: the run output; L-124 overlap named.

## 5. N3 -- EXAMS.md 10.3

owns: measure/seeded/EXAMS.md. Starts from main with G1, N1 and N2 merged (the t-9249 worktree's copy is pre-G1, F9).
- Section 10 opening names 10.3. New `#### 10.3 Another model behind the same harness (chat gateway)`: when (an OpenAI-compatible API; Claude Code stays the harness); what the code does (2.1-2.5 in short); section 6's L1-L3 with commands and checks; what result.md adds (gateway sha, log path, dropped keys, images_dropped, served id, modelUsage `contextWindow`/`maxOutputTokens` for an unknown id, the canary's answers to F10).
- `#### 10.3 Not found` becomes `#### 10.4 Not found`, text unchanged. No Cyrillic; keys, never line numbers.
DoD: Grep `^#### 10\.` lists 10.1-10.4 in order; refs.py green; the critic reads the commands against N1 and N2 as merged.

## 6. Lead steps (written into 10.3 by N3; run after N3)

L1 canary, before any exam step:
1. A worktree from main (Part B step 1); in that shell the key is present (`serve` refuses otherwise). Start: `Start-Process -WindowStyle Hidden -FilePath python -ArgumentList '-B','measure/tools/chat_gateway.py','serve','--port','8787','--upstream','https://api.subq.ai/v1','--key-env','SAVANT_API_KEY','--log','<report folder>/gateway.jsonl'`; then `python -B measure/tools/chat_gateway.py ready --port 8787`. Another port: set `CHAT_GATEWAY_PORT` in the shell that runs seeded.py and pass the same `--port`.
2. `python -B measure/tools/seeded.py run --set canary --role builder --model <id> --arm bare --repeat 2`.
3. Pass only when all hold, per run: (a) runs.jsonl row `status` measured, `fingerprint.model` = id, `fingerprint.endpoint` 64 hex; (b) raw.txt `is_error` false, `result` non-empty, `modelUsage` keys exactly [id], `num_turns` >= 2; (c) gateway.jsonl lines with `session` = raw.txt `session_id` (if Claude Code's header differs from it, the lines inside the run's start..end; say which was used): at least one, all status 200, `served` = id, at least one `finish` tool_calls with `tools_called` non-empty, their count written next to `num_turns`; (d) modelUsage inputTokens and outputTokens against the sums of those lines (equal, or the difference named: F10). A measured run with no gateway line reached another endpoint: the canary fails. Write in the report: the modelUsage key, `provider`, cache fields, and (a)-(d).
L2 exam: `--set positive`, then `--set all` (fork Q5), Part B steps 3-6 with `--role builder --model <id>`, the gateway kept alive across them; status.py hourly; the gateway log's tail read with it.
L3 after the last step: `python -B measure/tools/chat_gateway.py stop --port 8787`; the log stays in the report folder.

## 7. Readers of every touched file

Lead's list (brief, Readers): arms.yaml -> test_score.py, test_seeded.py, EXAMS.md, arm.py, seeded.py; counts arm.py 267, arms.yaml 148, run_cmd 9, sessions_dir 33.
| file | reader | answer |
|---|---|---|
| arms.yaml | seeded.py load_arms | changes in N2 (endpoints accepted) |
| arms.yaml | test_seeded.py (SHAPE, test_data_rows) | changes in N2 (T7) |
| arms.yaml | test_score.py (SHAPE row only) | unchanged |
| arms.yaml | arm.py (named in docstring) | unchanged |
| arms.yaml | EXAMS.md | changes in N3 |
| arm.py | seeded.py (import; subprocess launch/collect) | changes in N2 |
| arm.py | test_seeded.py (run_cmd monkeypatch x4, compare, main) | changes in N2 (fake_cmd env) |
| arm.py | test_score.py (SPEC_FIELDS, collect, launch refusals) | unchanged: SPEC_FIELDS kept, env optional |
| arm.py | fixtures/refusing_arm.py | unchanged (imports nothing) |
| seeded.py | test_seeded.py (import) | changes in N2; test_score.py: no reader (Grep for `import seeded` or `seeded.` 0 hits; the same Grep gives 4 in test_seeded.py) |
| seeded.py | measure/runs/forge-roles/all-20261202/run_exam.py (subprocess) | unchanged: argv and output lines kept |
| runs.jsonl fingerprint | status.py (`harness`, `model`, `price`) | unchanged; Savant `price` unmeasured counts 0 (2.3) |
| runs.jsonl price | summarise.py (`price`, unpriced counts) | unchanged; Savant runs count as unpriced |
| sets.yaml | seeded.py load_sets / check_set_rows | unchanged code; the new row passes the same checks (T7) |
| sets.yaml | test_regular_and_positive_sets_split_all | unchanged (reads all, main, positive only) |
| fixtures/harness.py | test_seeded.py | changes in N2 (mode env) |
| chat_gateway.py (new) | seeded.py (import hello), test_chat_gateway.py, EXAMS.md | N2, N1, N3 |
| chat_gateway.py, test_chat_gateway.py | refs.py (card line), size_ratchet.py (MECH, mechanisms row), ratchets.py ROOTS (crap, lint, clone) | answered in N1 DoD |
| test_chat_gateway.py | CI job `tests` (pytest forge/tests, forge/ci-jobs.json) | unchanged: picked up |
| forge/mechanisms.json | size_ratchet.py | changes in N1 (one row) |
| EXAMS.md | itself (the 10.3 heading, F9 C2) | changes in N3 |

Blind-spot Grep (critic.md readers line), pattern `arm\.py|arms\.yaml|seeded\.py|sets\.yaml|EXAMS\.md|chat_gateway|measure/tools`, case-insensitive: forge/tools 5 hits (journal.py 1, a comment on seeded.py append, unchanged; ratchets.py 1 ROOTS; refs.py 1 CODE_DIRS; size_ratchet.py 2 MECH/PRODUCT -- all answered above), forge/hooks 0, factory 0, .claude 0. My own `run_cmd` count: 11 over the worktree (brief 2, a review 1, test_seeded 4, arm.py 4) against the Lead's 9 (other scope; every code hit answered).

## 8. Forks (questions, recommendation first)

Q1 Model id. (a) `subq-savant-1.4`, recommended: an exact id (W-268), stable across exams, so reused bare runs are one version; (b) `subq-savant-latest` as the brief's end state: if SubQ's response names another id the guard fails every call (2.1); if it echoes `latest`, a later exam can reuse bare runs of an older version under an equal fingerprint. Owner's words name only "Savant" (W-355). Cost of (a): none in code (both rows exist). DECIDED (a) by the Lead (W-355).
Q2 Where the env lives. (a) `launch.endpoints` by model id, recommended (C3; AR-1 data row with default); (b) an `env` on the launch row: every examinee of every model goes to the gateway while it is set, arms.yaml edited per exam; (c) an `env` on arm rows: `new` and `bare` are shared by Claude participants -- same defect. DECIDED (a) by the Lead (W-355).
Q3 Who runs the gateway. (a) the Lead, detached, with `ready`/`stop` and an idle cap, recommended: no process management in seeded.py, one gateway for a model's exam; (b) seeded.py starts and stops it per run: more code in the launcher's caller (start, wait, kill, port choice), and a key-holding child of every run. DECIDED (a) by the Lead (W-355).
Q4 Upstream streaming. (a) non-streaming upstream, SSE synthesized, recommended (2.5): measured form, statuses kept; risk: a SubQ call longer than Claude Code's request timeout (estimate 600 s, F10) fails and is retried; (b) streaming upstream translated chunk by chunk: no idle gap, but SubQ's chunk form is unmeasured and a mid-stream error cannot keep its status. If the canary's gateway log shows `ms` over 400000, the Lead reopens Q4. DECIDED (a) by the Lead (W-355).
Q5 The exam set after positive. (a) `all`, recommended: W-355 "the same exam everyone took" -- set `all` of 02.12.2026; (b) `main`, the regular set since L-107. DECIDED (a) by the Lead (W-355).

## 9. Small choices closed by the designer

File name chat_gateway.py (provider-neutral, one road for any OpenAI-compatible API); port 8787 via `CHAT_GATEWAY_PORT`; token `gateway-local`; system blocks joined by "\n\n"; images replaced by a counted marker (a 400 would lose a run for one Read of an image file); `[tool error] ` prefix; empty assistant messages skipped; no temperature (F1); no gateway retries; latch only on the served-id mismatch; preflight hello 5 s; tool ids kept or hashed; `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC` not set (harness as for Claude arms); `unset` also drops ANTHROPIC_API_KEY; the canary is a sets.yaml row, no code; the endpoint digest covers env, unset and the running gateway's sha, so a changed gateway ends reuse of earlier Savant runs.

## 10. Reading trail

Read whole: the brief; measure/tools/arm.py; measure/seeded/arms.yaml; scratchpad/savant probe.py, sniff.py, sniff.log, chat.json, brief.md; forge/tests/fixtures/harness.py, refusing_arm.py; forge/siblings.md. Read in part: measure/tools/seeded.py (header, load, Exam, spec_for, call_arm, attempt, reuse, run, cleanup, projects_dir); forge/tests/test_seeded.py (world, fixtures, LAUNCH, REFUSALS, SESSIONS, set rows); measure/seeded/EXAMS.md of t-9246 (Part B, sections 6-10, before that worktree went); measure/seeded/forge/sets.yaml (positive row); forge/mechanisms.json (arm, price, seeded rows); forge/tools/size_ratchet.py head; forge/refs.json (card_id, allow); forge/budgets.json; forge/ci-jobs.json tests row; forge/worklist.yaml L-133; forge/owner-words.yaml W-355; one real raw.txt (F3); status.py and summarise.py by Grep. Greps: run_cmd, ENV_REF/projects_dir/SPEC_FIELDS/spec_for, import arm|seeded, arms.yaml|sets.yaml readers, the blind-spot pattern (section 7), `^### C0-4 `, `10\.3`, `^#### 10\.` in main and t-9249. Not measured (no shell): every F10 item, Claude Code's behaviour behind the gateway, wc -c of this file (the Lead runs it).

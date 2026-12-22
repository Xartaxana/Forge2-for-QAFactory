# Draft t-9249: another model behind the same harness -- the chat gateway, the per-model env, the canary (L-133, W-355 (2))

Note of 22.12.2026, L-133: streaming upstream, retries and returned reasoning replaced this draft's text (`stream: false`, reasoning dropped, no retries, Q4 decided (a)); the code is measure/tools/chat_gateway.py.

Part 1 of 2 (sections 1-3: scope, decisions, N1). Part 2, `forge/specs/20261203-savant-gateway-draft-2.md`, holds N2, N3, the Lead steps and sections 7-10 (readers, forks, small choices, trail) for both parts; the split is the Lead's, for the 40,000-byte draft cap.

## Revision r2 (critic t-9256 R1-R7, Lead rulings W-355; full rewrite: section 1 touched; r1 at 67c549a)
M<n> facts; F<n> t-9253's findings; R<n> t-9256's.
- R1 -> `is_local` refuses a URL holding `\` or `@` -> 1.4, 1.5, 3.1, 4.1, T3, 3.8 serve refusals
- R2 -> serve refuses a key with whitespace or control characters; `handle_error` logs the class only; `log_message` silent -> 1.4, 3.1, 3.5, 3.6, 3.8 serve refusals
- R3 -> M12 measured at bf43c7d; N2 touches no reader function or pattern; J1 list corrected; `reusable` left alone -> M12, 4 header
- R4 -> T1: child_env of the launch.json the run wrote; the subprocess runs that file in fixture mode `env` -> T1, C6
- R5 -> T5's door `arm.main(["launch", ...])` -> T5
- R6 (ruling) -> refusal reads only the row's `key`; other `unset` names stripped from the examinee, not refused -> 1.3-1.5, 2.2, 4.1-4.3, C6, T1, T3, 5, 8, 9
- R7 -> (a) exit-2 line to stderr -> 3.1; (b) `-WorkingDirectory <task worktree>` in L1 and (N3) in EXAMS Part B step 6 -> 5, 6

## Lead amendment after N1 review (W-357; critics t-9258, t-9259, t-9260; overrides 1.4, 3.1, 3.5 and the 3.8 serve-refusal row where they differ)
- The key rule replaces R2's "whitespace or control characters": `serve` refuses a key shorter than 16 or longer than 256 characters, or holding any character outside `[A-Za-z0-9._+/=-]`; none of these is escaped by JSON, so `scrub` replaces the raw form only, at every depth.
- `http_error` reads the error body up to 65536 bytes, scrubs it, then cuts to 500; every slice of upstream text comes after the scrub.
- `serve` refuses an upstream URL holding the key, raw or percent-encoded.
- Joins: tool_result text blocks join with a blank line; response text parts join with nothing. With no upstream `id`, the message and tool ids derive from sha256 of the raw reply bytes.
- 3.8 serve refusals follow these rules; N1 on w/t-9257 is their witness.

designer: this file (draft for Lead acceptance; no dispatch uses it before)
brief: forge/specs/20261203-savant-gateway-brief.md. Not a factory node (`factory/` untouched): `project differs:` / `free agent:` do not apply.
Nodes: N1 gateway (new files) -> N2 launcher and data (imports N1) -> N3 guide text (after N1, N2, G1, J1 (t-9251) are in main). Lead steps L1-L3 (section 6) after N3.

## 1. Scope, variety, invariants, owners, facts

### 1.1 What is built
A stdlib program on 127.0.0.1 turning Claude Code's Messages calls into Chat Completions calls to SubQ and back; arms.yaml `launch.endpoints` pointing examinee sessions of one model id at it; the fingerprint naming the gateway; a one-task `canary` set. Harness, tools, trees, role files, judge: unchanged; the exam runs after J1 merges, under J1's head (decided by the Lead (W-355); M12).

### 1.2 Variety walk (forge/siblings.md)
- axis 1 (one road): ONE `{env:NAME|default}` resolver, `arm.resolve` (seeded.py `projects_dir` and the new env; seeded's private `ENV_REF` goes); ONE hello probe, `chat_gateway.hello` (`ready`, seeded.py); ONE local-URL test, `chat_gateway.is_local` (`serve`, proxy bypass, arm.py `local_why`); examinee env reaches the harness only via arm.py `run_cmd`. The endpoint is a data row by model id, default "no row = today's launch" (AR-1): no model, provider or harness name in code (session header an option, key variable a row field); another OpenAI-compatible model is one more row; L-130's adapter may read it (its zone, reported).

### 1.3 Invariants touched
- I1 (one model id per exam): kept; the env is keyed by that id: both arms get it, no Claude participant does.
- C0-4 K2 (no money key written): the gateway writes no cost; arm.py's drop unchanged.
- I7 (arm.py the one launcher): DoD: no `subprocess` call added outside arm.py `run_cmd` (Grep in N2's hand-back).
- I2 (stand files never in an arm tree): `forge/tests/test_chat_gateway.py` joins seeded.py `ALWAYS` (`measure/tools` is there). DoD: T7.
- Reuse: a fingerprint WITHOUT endpoint is today's (7 fields): Claude bare runs stay reusable. DoD: T2.
- Judge: its spec never carries env; seeded.py's own env never holds the endpoint's `key` (4.2). DoD: T1, T3.

### 1.4 Owners and classes of the checks added
| check | owner | class |
|---|---|---|
| incoming credential headers dropped, only the gateway's key sent; key scrubbed from replies and log | data (code) | safety (P13) |
| serve refuses a key holding whitespace or a control character; a handler exception reaches the log as its class only | data | safety |
| bind 127.0.0.1; upstream https (http only when `is_local`: hostname 127.0.0.1, no `\` or `@`); no redirect | data | safety |
| POST only with application/json and Host 127.0.0.1:<port>, else 403 | data | safety |
| served model == requested, else 502 and latch | data | xref |
| upstream usage present, ints | data | presence |
| `endpoints` row and spec env: shape, `key` in `unset`; `{env:X}` naming a credential refused; URL not `is_local` refused | data | shape / safety |
| seeded.py refuses while the row's `key` is in its own env | data | safety (P13) |
| preflight: hello 200 with 64-hex `X-Gateway-Sha`, `X-Gateway-Upstream`, `X-Gateway-Timeout` | data | presence |
| canary pass (L1) | judgment (Lead; accepted by the owner's go for the exam) | judgment (P27) |

### 1.5 Direction of error and adversarial inputs
model_status (arm.py) now vouches for a non-Claude provider. Every new check errs toward `unmeasured` or a refusal before launch: a false refusal costs a rerun; a false pass scores another model under the label (EXAMS section 9, the proxy that declared Fable and billed Opus). Adversarial inputs, each a test row: endpoints value `{env:SAVANT_API_KEY}`; `ANTHROPIC_BASE_URL` = `https://api.anthropic.com`, `http://127.0.0.1@evil.example/` or `http://evil.example\@127.0.0.1:8787/`; the key variable in seeded.py's shell; another `unset` name there (stripped, not refused); a key holding a newline; a text/plain POST (browser page); an upstream error body echoing the key; incoming `Authorization: Bearer <owner token>` and `x-api-key`; upstream 302; another served id; tool arguments not JSON; text holding `\n\nevent: message_stop`; an upstream that never answers.

### 1.6 Facts (Lead's, brief section Facts) and the designer's reads
- M1 brief facts 1-6 (probe.py, sniff.py, sniff.log); chat.json has no `temperature` and got 200.
- M2 the probe's output is not kept (Glob scratchpad/savant): the `model` SubQ returns for `subq-savant-latest` is `estimate, not verified`.
- M3 a real raw.txt (copies .../forge-roles/all/20261202T074009182748/...-builder.T1-bare-61/out/raw.txt) holds `num_turns`, `usage`, `session_id`, `modelUsage` with `canonicalModel`, `provider: firstParty`, `cacheCreationEphemeral5m/1hInputTokens`; NO tool-call list.
- M4 sniff.log: `anthropic-beta` holds `oauth-2025-04-20`; header `X-Claude-Code-Session-Id` sent; names only, no values.
- M5 arm.py `fingerprint` has 7 fields; `compare` reads their union. M6 seeded.py `spec_for` builds examinee (`command`) and judge (`judge_command`) specs alike; `run_model` gives every row one id.
- M7 size_ratchet.py: a new `measure/tools/*.py` needs a complete forge/mechanisms.json row, else exit 1; ratchets.py ROOTS include measure/tools (`crap_limit` 20).
- M8 refs.py reads the `# card:` first line of every `**/*.py`; `### C0-4 ` is a heading (forge/specs/20261125-forge2-light-factory-spec-part2.md).
- M9 the t-9249 worktree's EXAMS.md is pre-G1 (`## 10. Not found`); main's has 10.1, 10.2, `#### 10.3 Not found`.
- M10 `estimate, not verified`, read by the canary, the design not hanging on them: Claude Code's `modelUsage` key for a custom model, `provider` behind a custom base URL, request timeout, whether `message_delta` usage replaces or adds to `message_start`'s, Content-Type and Host values; Chat-form premises the probe did not exercise (chat.json: one user message, no system or tool role, no max_tokens, tool_choice, parallel_tool_calls, stop; one turn).
- M11 the Lead read docs.subq.ai function-calling on 03.12.2026: nothing about returning `reasoning` in multi-turn tool use; so `reasoning` is dropped (3.4); that this does not handicap Savant is `estimate, not verified`; the canary's multi-turn task compares.
- M12 J1 (t-9251, accepted at bf43c7d, unmerged): score rows gain `"head": HEAD_DIGEST`, sha256 of JUDGE_HEAD, INTACT_PREAMBLE, CATCH_PREFIX, ITEM_LINE, OUTPUT_FRAME and READER (the source of parse_marks, fold, quote_in, checked and settle plus the MARK, DASH and FOLD_MARKS patterns); `keyed` requires it, so `reusable` does. N2 changes none of the five reader functions and none of the three patterns, because any change to them changes HEAD_DIGEST and ends reuse (inspect.getsource reads their text, not their place: N2's lines elsewhere leave the digest).
- M13 user env var SAVANT_API_KEY exists; the Lead's process tree does not hold it (critic t-9253, F1).

### 1.7 Contradictions found in the brief and the rulings
- C1 Item 5 "tool calls in raw.txt": raw.txt holds none (M3); the canary reads `num_turns` there, tool calls in the gateway log.
- C2 Item 6 "10.3": main's 10.3 is "Not found" (M9); N3 inserts the new 10.3, Not found becomes 10.4.
- C3 Item 3 "per-arm env": arms share one model id (I1), `new`/`bare` serve every participant; an env there or on the launch row sends Claude participants to the gateway. Keyed by model id (Q2).
- C4 End state names `subq-savant-latest`; the owner said "Savant" (W-355); an alias moving under an equal fingerprint reuses bare runs of another version (Q1).
- C5 Item 1 "per exam step": a model's bare and participant steps run in one detached driver (EXAMS Part B step 6): the gateway lives for the model's exam.
- C6 Rulings F1, F6, R6: F6 has version and judge calls see GW_TEST_SECRET in a run; seeded.py refuses a run while the row's `key` is in its env. So T1 sets GW_TEST_SECRET after the run, at the arm.py layer, on the launch.json the run wrote (R4); T3 holds the refusal; another `unset` name in the shell is stripped, not refused (T1).

## 2. Decisions

### 2.1 Served model id (brief item 2)
The gateway passes the requested `model` unchanged and refuses (502 `api_error`, "served model <s> is not the requested <r>") a response whose `model` is absent or differs; after one mismatch later requests for that id get the same 502, no upstream call (latch: Claude Code retries 5 times, sniff.log, each paid). `message_start.message.model` is SubQ's `model`, so whatever Claude Code keys `modelUsage` by (response model or `--model`, M10), `model_status` checks a served id; the canary records which. If SubQ serves `latest` as `subq-savant-1.4`, the canary fails and the exam runs `--model subq-savant-1.4`.

### 2.2 Per-model env (brief item 3)
arms.yaml `launch.endpoints` (optional): model id -> `{"env": {NAME: template}, "unset": [NAME], "key": NAME, "hello": template}`. `{env:NAME}` and `{env:NAME|default}` resolve at launch in arm.py: launch.json holds templates only. Applied only to examinee specs (`command`); never `judge_command`, the version command or `--dry-run`. `unset` names leave the examinee's env; `key`, one of them, names the variable the gateway reads its key from. The key enters the gateway process only (L1); seeded.py refuses while `key` is in its own env (4.2), proving the judge and version command, which inherit it, key-free. Other `unset` names (ANTHROPIC_API_KEY and the like, possibly the judge's credential) are stripped from the examinee only, never refused (decided by the Lead (W-355), R6). arm.py leaves the judge's env as is; stripping the `unset` union from every child is rejected (decided by the Lead (W-355)). The endpoint digest joins the fingerprint as `endpoint`, only for an endpoint spec.

### 2.3 Tokens and price (brief item 4)
The gateway sends SubQ's counts: `input_tokens` = prompt_tokens - cached, `output_tokens` = completion_tokens, `cache_read_input_tokens` = cached only when SubQ reports `prompt_tokens_details.cached_tokens`; no cache-write fields (AR-27); reasoning tokens to the log only. The canary reads modelUsage; collect's `tokens` measured or `unmeasured: no cacheCreation...` both stand. Price `unmeasured` (no rates.yaml row, no invented run_expect fields). No token or price column; result.md may give Savant's totals from the gateway log as "SubQ tokenizer", never beside Claude counts. status.py `new USD` counts judges only; Savant's spend is in the gateway log.

### 2.4 Start, stop, waits (brief item 1)
The Lead starts the gateway detached before the canary, kept for the model's exam; `ready` waits at most 30 s (cap 120); seeded.py refuses when hello does not answer in 5 s; `stop` ends it; `--idle-exit` (default and cap 3600 s) ends a forgotten one. `--timeout` default 540 s (cap 600), below Claude Code's request timeout (estimate 600 s): a slow call ends as a retried 504.

### 2.5 Upstream form
Upstream `stream: false` (measured), re-emitted as SSE for `stream: true`: status and errors known before the first byte; nothing sent while SubQ thinks (Q4).

## 3. N1 -- the gateway

owns: measure/tools/chat_gateway.py (new), forge/tests/test_chat_gateway.py (new), forge/mechanisms.json (one row added)
designer: forge/specs/20261203-savant-gateway-draft.md (once accepted)
First line of both .py files: `# card: C0-4 (the chat gateway behind the launcher, draft t-9249)` (M8). Stdlib only.

### 3.1 Command line
```
chat_gateway.py serve --port P --upstream URL --key-env NAME --log FILE [--session-header H] [--timeout S] [--idle-exit S]
chat_gateway.py ready --port P [--wait S]
chat_gateway.py stop --port P
```
- `is_local(url)` -> `urlsplit(url).hostname == "127.0.0.1"` and no `\` or `@` in the URL: the one local-URL test (`http://127.0.0.1@evil.example/` is not local; `http://evil.example\@127.0.0.1:8787/` is 127.0.0.1 to Python, evil.example to Node, R1).
- No option carries a key; `serve` reads `os.environ[NAME]` once. Exit 2, one line to stderr naming the problem (never a value): NAME unset or empty, or its value holding whitespace or a control character (R2); URL scheme not `https`, except `http` with `is_local`; `--timeout` outside 1..600, `--idle-exit` 1..3600, `--wait` 1..120; log not openable for append; bind fails ("port P in use").
- `serve` binds `("127.0.0.1", P)` (P 0 = free port, tests), prints `listening 127.0.0.1:<port> sha <sha>`, flushes; SHA = sha256 of the gateway file's bytes.
- `ready`: HEAD hello every 0.5 s until 200 or `--wait` (default 30) s; exit 0 `ready <sha>`, else 1 `not ready after <S> s`.
- `stop`: POST `/__gateway/stop`, `Content-Type: application/json`, body `{}`, timeout 5 s; exit 0 `stopped`, 1 `no gateway on port P`.
- `hello(url, timeout)` -> `(status or None, info or None)`, info `{"sha", "upstream", "timeout"}` from the hello headers (None when absent): the one probe (urllib, no proxy, no redirect).
- `make_server(port, upstream, key, log, timeout, idle, session_header)` returns the server; `main(argv)` -> exit code.

### 3.2 Routes
- HEAD or GET `/api/hello` -> 200, headers `X-Gateway-Sha`, `X-Gateway-Upstream` (`--upstream`), `X-Gateway-Timeout` (`--timeout`), empty body.
- Every POST first: media type (Content-Type before `;`) `application/json` and Host exactly `127.0.0.1:<port>`, else 403 `permission_error`, logged, no upstream call (F2).
- POST `/v1/messages` (any query, e.g. `?beta=true`) -> the mapping below.
- POST `/__gateway/stop` -> 200, then shutdown from another thread.
- Anything else (count_tokens included) -> 404 `not_found_error`, logged.
- Socket timeout 60 s; Content-Length required (else 411), at most 32 MiB (else 413 `request_too_large`); body not one JSON object -> 400.

### 3.3 Request: Messages -> Chat Completions
| Anthropic field | Chat field |
|---|---|
| `model` (required str) | `model`, unchanged |
| `max_tokens` | `max_tokens` |
| `system` str, or list of `text` blocks | first message `{"role": "system", "content": texts joined by "\n\n"}`; another block type -> 400 |
| user `content` str | `{"role": "user", "content": s}` |
| user blocks | every `tool_result` first, in order, as `{"role": "tool", "tool_call_id": tool_use_id, "content": text}`; then one user message of the `text` blocks joined by "\n\n"; no text block -> no user message |
| `tool_result.content` str or blocks | text blocks joined; `is_error: true` prefixes `[tool error] ` |
| `image` / `document` block | text `[image omitted by the gateway]`; logged count `images_dropped` |
| assistant str or blocks | `text` blocks joined -> `content` (None when empty); `tool_use` -> `tool_calls[] {id, type: function, function: {name, arguments: json.dumps(input)}}`; `thinking`, `redacted_thinking` dropped; a message left with neither is skipped |
| any other block type | 400 `unsupported block <type>`, no upstream call |
| `tools[] {name, description, input_schema}` | `{"type": "function", "function": {name, description, parameters: input_schema}}`, all as sent (DeferredToolPlaceholder too); no `input_schema` -> 400 |
| `tool_choice` auto / any / tool / none | `"auto"` / `"required"` / `{"type": "function", "function": {"name"}}` / `"none"`; `disable_parallel_tool_use: true` -> `parallel_tool_calls: false` |
| `stop_sequences` | `stop` |
| `stream` | upstream always `false`; reply form follows the incoming value |
| `thinking`, `context_management`, `output_config`, `metadata`, `temperature`, `top_p`, `top_k`, `service_tier`, any other key | dropped; names logged in `dropped` |
`cache_control` in any block is ignored. The Chat body never holds `temperature` or `top_p`.

Upstream call: POST `<upstream>/chat/completions`, headers exactly `Content-Type: application/json`, `Accept: application/json`, `Authorization: Bearer <key>`, `User-Agent: chat-gateway/1`; no incoming header forwarded (Authorization, x-api-key, anthropic-*, the session header, X-Stainless-* never leave; code names none). Redirects not followed; an `is_local` upstream gets no proxy, others the environment's proxy as probe.py. No retries.

### 3.4 Response: Chat Completions -> Messages
- `model` absent, not a str, or != requested -> 502 and latch (2.1).
- `usage.prompt_tokens`, `usage.completion_tokens` not non-negative ints -> 502 `upstream usage missing`.
- `choices[0].message`: `content` str (or text parts, joined) -> one `text` block when non-empty; each `tool_calls[i]` -> `{"type": "tool_use", "id", "name", "input"}`; `arguments` "" -> `{}`; not JSON or not an object -> 502; `reasoning` (any form) dropped, never returned upstream (M11). Id: the upstream id when it matches `[A-Za-z0-9_-]{1,64}`, else `toolu_` + first 24 hex of its sha256 (missing: of `<response id>:<i>`); the same rule maps ids back in the next request.
- `stop_reason`: tool_use blocks -> `tool_use`; else `stop` -> `end_turn`, `length` -> `max_tokens`, `content_filter` -> `refusal`; other -> 502.
- Message: `{"id": "msg_" + id or sha, "type": "message", "role": "assistant", "model": served, "content": blocks, "stop_reason", "stop_sequence": null, "usage": U}`, U as 2.3. Not streaming: that JSON, 200.
- Streaming: 200, `Content-Type: text/event-stream`, Content-Length set, events `event: <type>\ndata: <json.dumps>\n\n` in order: `message_start` (message with `content: []`, `stop_reason: null`, usage U with `output_tokens: 0`); per block `content_block_start` (`{"type": "text", "text": ""}` or `{"type": "tool_use", id, name, "input": {}}`), `content_block_delta` (`text_delta` with the whole text, or `input_json_delta` with `partial_json` = json.dumps(input)), `content_block_stop`; `message_delta` (`delta: {stop_reason, stop_sequence: null}`, usage U); `message_stop`.

### 3.5 Errors
Every error reply is `{"type": "error", "error": {"type": T, "message": M}}`. Upstream status s -> the same s; T = 400 invalid_request_error, 401 authentication_error, 403 permission_error, 404 not_found_error, 413 request_too_large, 429 rate_limit_error, 503 and 529 overloaded_error, other >= 500 api_error, other 4xx invalid_request_error; M = `upstream <s>: <body, first 500 chars>`. Upstream 3xx -> 502 `upstream redirect refused`; timeout -> 504 api_error `upstream timeout after <S> s`; connection failure -> 502 `upstream unreachable (<exception class>)`; 200 without a JSON object or `choices[0].message` -> 502. Every string forwarded or logged has the key replaced by `<key>`. `handle_error` writes `{"event": "error", "class": <exception class>}` to the log only, no traceback or message; `log_message` writes nothing: stderr carries only serve's exit-2 line (R2).

### 3.6 Log
`--log` (JSONL, append, flush per line, one lock). Per request: `ts`, `method`, `path` (no query), `session` (the `--session-header` value; null without option or header), `model`, `served`, `status`, `ms`, `finish`, `stop_reason`, `tools_called` (names), `usage` {prompt, completion, reasoning, cached} as SubQ sent them (absent omitted), `dropped`, `images_dropped`, `error` (first 200 chars). Never a body, another header value, or the key. Lines `{"event": "start", "sha", "upstream", "port"}`, `{"event": "error", "class"}`, `{"event": "idle-exit"}`. The log, gateway.out and gateway.err live in positive's report folder `<report>` (L1); all's result.md points there; never in a result base or under copies_root.

### 3.7 forge/mechanisms.json row
id `measure/tools/chat_gateway.py`: protects (another model's API under the same harness, served id checked, key in the gateway only), origin (W-355 (2), L-133, draft t-9249), cost (nonblank lines at merge; one process per model exam), pays (the Lead at a non-Claude exam), detector (`none -- the canary of EXAMS 10.3 is read by the Lead`), skip (seeded.py refuses an endpoint run with no gateway answer; started by hand).

### 3.8 Tests (forge/tests/test_chat_gateway.py)
World: module-scope fake upstream (ThreadingHTTPServer on 127.0.0.1:0; records path, headers, body; answers a queued (status, body, delay), reset per row) and gateway (make_server, port 0, timeout 1, session header `X-Test-Session`) in threads; the idle row its own make_server (idle 1); serve refusals, ready, stop via `main(argv)` in-process; key a monkeypatched test value; never the live API. Sleeps about 3 s; the file within 10 s.
test: credentials: `Authorization: Bearer OWNER-T1`, `x-api-key: OWNER-T2`, `X-Test-Session: s1` -> the fake saw `Authorization: Bearer <test key>`, no x-api-key, anthropic-* or X-Test-Session; log `session` is `s1`; log and stdout hold no OWNER value and no test key; an upstream 400 body echoing the key reaches reply and log as `<key>`.
test: tool turn round trip, stream true: system list of 2 blocks, user text, tools Glob and Read, plus thinking, context_management, output_config, metadata, temperature 0.5 -> the fake's body has the joined system message, two functions, `stream: false`, the same model, none of those five keys nor top_p; its tool_calls answer becomes exactly [message_start, content_block_start tool_use, content_block_delta input_json_delta, content_block_stop, message_delta tool_use, message_stop]; partial_json parses to the arguments; message_start model == served.
test: second turn: assistant [text, tool_use] + user [tool_result (list content), text] -> fake messages assistant (content, tool_calls id), tool (same id), user; a text answer with `reasoning` -> one text block, end_turn, input = prompt - cached, cache_read = cached; no cached_tokens -> no cache field; a next user turn of only tool_result -> tool messages, no user message, no `reasoning` in the fake's body.
test: served id: upstream model `other-id` -> 502 naming both ids; the next request for that model -> 502, fake's count unchanged; no model -> 502.
test: errors table: 429 -> 429 rate_limit_error; 500 -> 500 api_error; 302 to the fake's other path -> 502, no request there; delay 2 s -> 504; unreachable port -> 502; arguments `{bad` -> 502; usage missing -> 502; finish `weird` -> 502; unknown block type, tool without input_schema -> 400, no upstream call.
test: SSE injection: upstream text `a\n\nevent: message_stop\ndata: {}` -> exactly one message_stop; the text_delta text equals the input.
test: hello and routes: HEAD /api/hello -> 200, X-Gateway-Sha == sha256 of chat_gateway.py, X-Gateway-Upstream == the fake's URL, X-Gateway-Timeout `1`, as `hello()` returns them; POST /v1/messages as text/plain, and with Host `localhost:<port>` -> 403, fake's count unchanged; stop as text/plain -> 403, hello still 200; GET /v1/models -> 404 not_found_error; `?beta=true` served; stream false -> one JSON message.
test: serve refusals: key env unset -> exit 2 naming the name only; key `PARTA1\nPARTB2` -> 2, stderr holds neither part (R2); upstream `http://api.subq.ai/v1`, `http://127.0.0.1@evil.example/` and `http://evil.example\@127.0.0.1:8787/` -> 2 (R1); `--timeout 601`, `--idle-exit 3601` -> 2; bound address 127.0.0.1.
test: ready, stop, idle: ready on a live server 0, `--wait 1` with none 1; stop ends it; `--idle-exit 1` ends it, logs idle-exit.

DoD: the tests green (`python -B -m pytest forge/tests/test_chat_gateway.py -q -p no:cacheprovider`, narrow target, within 10 s); `python -B forge/tools/size_ratchet.py` exit 0; `python -B forge/tools/refs.py` green; stdlib imports only (Grep `^import|^from` in the hand-back); functions within crap_limit 20 (CI). Hand-back: run output; analogs met.

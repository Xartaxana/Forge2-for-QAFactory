# Draft t-9249: another model behind the same harness -- the chat gateway, the per-model env, the canary (L-133, W-355 (2))

## Revision r1 (critic t-9253 F1-F13, the Lead's r1 rulings; full rewrite: section 1 touched)
Facts renamed F1-F10 -> M1-M10 (M11-M13 new): F<n> means t-9253's finding. Lead rulings: "decided by the Lead (W-355)".
- F1 -> key into the gateway process only (one PowerShell call); seeded.py refuses while an `unset` name is in its own env; judge env untouched -> 1.4, 1.5, 2.2, 4.2, T3, L1
- F2 -> POST needs application/json and Host 127.0.0.1:<port>, else 403 -> 3.2, 3.8 routes
- F3 -> no text block, no user message -> 3.3, 3.8 second turn
- F4 -> one helper `chat_gateway.is_local` for serve, proxy bypass, arm.local_why -> 1.2, 3.1, 3.3, 4.1, T3
- F5 -> hello answers X-Gateway-Upstream, X-Gateway-Timeout; both in the digest -> 3.1, 3.2, 3.8 hello, 4.2
- F6 -> T1 sets GW_TEST_SECRET by monkeypatch.setenv at the arm.py layer (C6) -> 1.7, T1
- F7 -> T4 = three rows of test_score.py's spec-refusal table; N2 owns gain test_score.py -> 4, 4.1, T4, 7
- F8 -> test world, 10 s budget -> 3.8
- F9 -> `--session-header NAME` (L1 passes it) -> 1.2, 3.1, 3.6, L1
- F10 -> sibling J1 (t-9251) -> 4 header
- F11 -> reader seeded.py score; base line -> 7
- F12 -> exam after J1 merges, under J1's head; named in L2, 10.3, result.md with the old-head note -> 1.1, M12, 5, L2
- F13 -> gateway files in positive's report folder, all's result.md points there; Chat-form premises and `reasoning` on the canary list -> M10, M11, 3.4, 3.6, 5, 6

designer: this file (draft for Lead acceptance; no dispatch uses it before)
brief: forge/specs/20261203-savant-gateway-brief.md. Not a factory node (`factory/` untouched): `project differs:` / `free agent:` do not apply.
Nodes: N1 gateway (new files) -> N2 launcher and data (imports N1) -> N3 guide text (after N1, N2, G1, J1 (t-9251) are in main). Lead steps L1-L3 (section 6) after N3.

## 1. Scope, variety, invariants, owners, facts

### 1.1 What is built
A stdlib program on 127.0.0.1 turning Claude Code's Messages calls into Chat Completions calls to SubQ and back; arms.yaml `launch.endpoints` pointing examinee sessions of one model id at it; the fingerprint naming the gateway; a one-task `canary` set. Harness, tools, trees, role files: unchanged. The judge is not changed here; the exam runs after J1 merges, under J1's head (decided by the Lead (W-355); M12).

### 1.2 Variety walk (forge/siblings.md)
- axis 1 (one road): ONE `{env:NAME|default}` resolver, `arm.resolve` (seeded.py `projects_dir` and the new env; seeded's private `ENV_REF` goes); ONE hello probe, `chat_gateway.hello` (`ready`, seeded.py); ONE local-URL test, `chat_gateway.is_local` (`serve`, proxy bypass, arm.py `local_why`); examinee env reaches the harness only via arm.py `run_cmd`. The endpoint is a data row by model id, default "no row = today's launch" (AR-1): no model, provider or harness name in code (the session header is an option); another OpenAI-compatible model is one more row; L-130's adapter may read it (its zone, reported).

### 1.3 Invariants touched
- I1 (one model id per exam): kept; the env is keyed by that id: both arms get it, no Claude participant does.
- C0-4 K2 (no money key written): the gateway writes no cost; arm.py's drop unchanged.
- I7 (arm.py the one launcher): DoD: no `subprocess` call added outside arm.py `run_cmd` (Grep in N2's hand-back).
- I2 (stand files never in an arm tree): `forge/tests/test_chat_gateway.py` joins seeded.py `ALWAYS` (`measure/tools` is there). DoD: T7.
- Reuse: a fingerprint WITHOUT endpoint is today's (7 fields): Claude bare runs stay reusable. DoD: T2.
- Judge: its spec never carries env; seeded.py's own env holds no `unset` name (4.2). DoD: T1, T3.

### 1.4 Owners and classes of the checks added
| check | owner | class |
|---|---|---|
| incoming credential headers dropped, only the gateway's key sent; key scrubbed from replies and log | data (code) | safety (P13) |
| bind 127.0.0.1; upstream https (http only when `is_local`); no redirect | data | safety |
| POST only with application/json and Host 127.0.0.1:<port>, else 403 | data | safety |
| served model == requested, else 502 and latch | data | xref |
| upstream usage present, ints | data | presence |
| `endpoints` row and spec env: shape; `{env:X}` naming a credential refused; URL value not `is_local` refused | data | shape / safety |
| seeded.py refuses while an `unset` name is in its own env | data | safety (P13) |
| preflight: hello 200 with 64-hex `X-Gateway-Sha`, `X-Gateway-Upstream`, `X-Gateway-Timeout` | data | presence |
| canary pass (L1) | judgment (Lead; accepted by the owner's go for the exam) | judgment (P27) |

### 1.5 Direction of error and adversarial inputs
model_status (arm.py) now vouches for a non-Claude provider. Every new check errs toward `unmeasured` or a refusal before launch: a false refusal costs a rerun; a false pass scores another model under the label (EXAMS section 9, the proxy that declared Fable and billed Opus). Adversarial inputs, each a test row: endpoints value `{env:SAVANT_API_KEY}`; `ANTHROPIC_BASE_URL` = `https://api.anthropic.com` or `http://127.0.0.1@evil.example/`; SAVANT_API_KEY in seeded.py's shell; a text/plain POST (browser page); an upstream error body echoing the key; incoming `Authorization: Bearer <owner token>` and `x-api-key`; upstream 302; another served id; tool arguments not JSON; text holding `\n\nevent: message_stop`; an upstream that never answers.

### 1.6 Facts (Lead's, brief section Facts) and the designer's reads
- M1 brief facts 1-6 (probe.py, sniff.py, sniff.log); chat.json has no `temperature` and got 200.
- M2 the probe's printed output is not kept (Glob scratchpad/savant): the `model` SubQ returns for `subq-savant-latest` is `estimate, not verified`.
- M3 a real raw.txt (copies .../all/20261202T074009182748/...-builder.T1-bare-61/out/raw.txt) holds `num_turns`, `usage`, `session_id`, `modelUsage` with `canonicalModel`, `provider: firstParty`, `cacheCreationEphemeral5m/1hInputTokens`; NO tool-call list.
- M4 sniff.log: `anthropic-beta` holds `oauth-2025-04-20`; header `X-Claude-Code-Session-Id` sent; names only, no values.
- M5 arm.py `fingerprint` has 7 fields; `compare` reads their union. M6 seeded.py `spec_for` builds examinee (`command`) and judge (`judge_command`) specs alike; `run_model` gives every row one id.
- M7 size_ratchet.py: a new `measure/tools/*.py` needs a complete forge/mechanisms.json row, else exit 1; ratchets.py ROOTS include measure/tools (`crap_limit` 20).
- M8 refs.py reads the `# card:` first line of every `**/*.py`; `### C0-4 ` is a heading (forge/specs/20261125-forge2-light-factory-spec-part2.md).
- M9 the t-9249 worktree's EXAMS.md is pre-G1 (`## 10. Not found`); main's has 10.1, 10.2, `#### 10.3 Not found`.
- M10 `estimate, not verified`, read by the canary, the design not hanging on them: Claude Code's `modelUsage` key for a custom model, `provider` behind a custom base URL, request timeout, whether `message_delta` usage replaces or adds to `message_start`'s, Content-Type and Host values; the Chat-form premises the probe did not exercise (chat.json: one user message, no system or tool role, no max_tokens, tool_choice, parallel_tool_calls, stop; one turn).
- M11 the Lead read docs.subq.ai function-calling on 03.12.2026: nothing about returning `reasoning` in multi-turn tool use. So `reasoning` is dropped on the way back (3.4); that this does not handicap Savant is `estimate, not verified`; the canary's one multi-turn task is the comparison.
- M12 J1 (t-9251, unmerged): score rows gain `"head": HEAD_DIGEST` (sha256 of JUDGE_HEAD + INTACT_PREAMBLE); reuse requires it.
- M13 user env var SAVANT_API_KEY exists; the Lead's process tree does not hold it (critic t-9253, F1).

### 1.7 Contradictions found in the brief and the rulings
- C1 Item 5 "tool calls in raw.txt": raw.txt holds none (M3); the canary reads `num_turns` there, tool calls in the gateway log.
- C2 Item 6 "10.3": main's 10.3 is "Not found" (M9); N3 inserts the new 10.3, Not found becomes 10.4.
- C3 Item 3 "per-arm env": arms share one model id (I1), `new`/`bare` serve every participant; an env there or on the launch row sends Claude participants to the gateway. Keyed by model id (Q2).
- C4 End state names `subq-savant-latest`; the owner said "Savant" (W-355); an alias moving under an equal fingerprint reuses bare runs of another version (Q1).
- C5 Item 1 "per exam step": a model's bare and participant steps run in one detached driver (EXAMS Part B step 6): the gateway lives for the model's exam.
- C6 Rulings F1 vs F6: F6 has version and judge calls see GW_TEST_SECRET in a run; under F1 seeded.py refuses that run. T1 sets it for the arm.py layer; T3 holds the refusal.

## 2. Decisions

### 2.1 Served model id (brief item 2)
The gateway passes the requested `model` unchanged and refuses (502 `api_error`, "served model <s> is not the requested <r>") a response whose `model` is absent or differs; after one mismatch later requests for that id get the same 502, no upstream call (latch: Claude Code retries 5 times, sniff.log, each paid). `message_start.message.model` is SubQ's `model`, so whatever Claude Code keys `modelUsage` by (response model or `--model`, M10), `model_status` checks a served id; the canary records which. If SubQ serves `latest` as `subq-savant-1.4`, the canary fails and the exam runs `--model subq-savant-1.4`.

### 2.2 Per-model env (brief item 3)
arms.yaml `launch.endpoints` (optional): model id -> `{"env": {NAME: template}, "unset": [NAME], "hello": template}`. `{env:NAME}` and `{env:NAME|default}` resolve at launch in arm.py: launch.json holds templates only. Applied only to examinee specs (`command`); never `judge_command`, the version command or `--dry-run`. `unset` names leave the examinee's env. The key enters the gateway process only (L1); seeded.py refuses while an `unset` name is in its own env (4.2), proving the judge and version command, which inherit it, key-free. arm.py leaves the judge's env as is; stripping the `unset` union from every child is rejected (decided by the Lead (W-355)). The endpoint digest joins the fingerprint as `endpoint`, only for an endpoint spec.

### 2.3 Tokens and price (brief item 4)
The gateway sends SubQ's counts: `input_tokens` = prompt_tokens - cached, `output_tokens` = completion_tokens, `cache_read_input_tokens` = cached only when SubQ reports `prompt_tokens_details.cached_tokens`; no cache-write fields (AR-27); reasoning tokens to the log only. The canary reads modelUsage; collect says `tokens` measured or `unmeasured: no cacheCreation...`, either stands. Price `unmeasured` (no rates.yaml row; no invented run_expect fields). No token or price column; result.md may give Savant's totals from the gateway log as "SubQ tokenizer", never in one column with Claude counts. status.py `new USD` counts judges only: Savant's spend is read in the gateway log.

### 2.4 Start, stop, waits (brief item 1)
The Lead starts the gateway detached before the canary, kept for the model's exam; `ready` waits at most 30 s (cap 120); seeded.py refuses when hello does not answer in 5 s; `stop` ends it; `--idle-exit` (default and cap 3600 s) ends a forgotten one. `--timeout` default 540 s (cap 600), below Claude Code's request timeout (estimate 600 s): a slow call ends as a 504 that is retried.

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
- `is_local(url)` -> `urlsplit(url).hostname == "127.0.0.1"`, the one local-URL test (`http://127.0.0.1@evil.example/` is not local).
- No option carries a key; `serve` reads `os.environ[NAME]` once. Exit 2, one line naming the problem (never a value): NAME unset or empty; URL scheme not `https`, except `http` with `is_local`; `--timeout` outside 1..600, `--idle-exit` 1..3600, `--wait` 1..120; log not openable for append; bind fails ("port P in use").
- `serve` binds `("127.0.0.1", P)` (P 0 = free port, tests), prints `listening 127.0.0.1:<port> sha <sha>`, flushes; SHA = sha256 of the gateway file's bytes.
- `ready`: HEAD hello every 0.5 s until 200 or `--wait` (default 30) s; exit 0 `ready <sha>`, else 1 `not ready after <S> s`.
- `stop`: POST `/__gateway/stop`, `Content-Type: application/json`, body `{}`, timeout 5 s; exit 0 `stopped`, 1 `no gateway on port P`.
- `hello(url, timeout)` -> `(status or None, info or None)`, info `{"sha", "upstream", "timeout"}` from the hello headers (None when absent): the one probe (urllib, no proxy, no redirect).
- `make_server(port, upstream, key, log, timeout, idle, session_header)` returns the server; `main(argv)` -> exit code.

### 3.2 Routes
- HEAD or GET `/api/hello` -> 200, headers `X-Gateway-Sha`, `X-Gateway-Upstream` (the `--upstream` value), `X-Gateway-Timeout` (`--timeout`), empty body.
- Every POST first: media type (Content-Type before `;`) `application/json` and Host exactly `127.0.0.1:<port>`, else 403 `permission_error`, logged, no upstream call (a browser page's text/plain POST, F2).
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

Upstream call: POST `<upstream>/chat/completions`, headers exactly `Content-Type: application/json`, `Accept: application/json`, `Authorization: Bearer <key>`, `User-Agent: chat-gateway/1`; no incoming header is forwarded (Authorization, x-api-key, anthropic-*, the session header, X-Stainless-* never leave; code names none). Redirects not followed; an `is_local` upstream gets no proxy, others the environment's proxy as probe.py. No retries.

### 3.4 Response: Chat Completions -> Messages
- `model` absent, not a str, or != requested -> 502 and latch (2.1).
- `usage.prompt_tokens`, `usage.completion_tokens` not non-negative ints -> 502 `upstream usage missing`.
- `choices[0].message`: `content` str (or text parts, joined) -> one `text` block when non-empty; each `tool_calls[i]` -> `{"type": "tool_use", "id", "name", "input"}`; `arguments` "" -> `{}`; not JSON or not an object -> 502; `reasoning` (any form) dropped, so it never returns upstream (M11). Id: the upstream id when it matches `[A-Za-z0-9_-]{1,64}`, else `toolu_` + first 24 hex of its sha256 (missing: of `<response id>:<i>`); the same rule maps ids back in the next request.
- `stop_reason`: tool_use blocks -> `tool_use`; else `stop` -> `end_turn`, `length` -> `max_tokens`, `content_filter` -> `refusal`; other -> 502.
- Message: `{"id": "msg_" + id or sha, "type": "message", "role": "assistant", "model": served, "content": blocks, "stop_reason", "stop_sequence": null, "usage": U}`, U as 2.3. Not streaming: that JSON, 200.
- Streaming: 200, `Content-Type: text/event-stream`, Content-Length set, events `event: <type>\ndata: <json.dumps>\n\n` in order: `message_start` (message with `content: []`, `stop_reason: null`, usage U with `output_tokens: 0`); per block `content_block_start` (`{"type": "text", "text": ""}` or `{"type": "tool_use", id, name, "input": {}}`), `content_block_delta` (`text_delta` with the whole text, or `input_json_delta` with `partial_json` = json.dumps(input)), `content_block_stop`; `message_delta` (`delta: {stop_reason, stop_sequence: null}`, usage U); `message_stop`.

### 3.5 Errors
Every error reply is `{"type": "error", "error": {"type": T, "message": M}}`. Upstream status s -> the same s; T = 400 invalid_request_error, 401 authentication_error, 403 permission_error, 404 not_found_error, 413 request_too_large, 429 rate_limit_error, 503 and 529 overloaded_error, other >= 500 api_error, other 4xx invalid_request_error; M = `upstream <s>: <body, first 500 chars>`. Upstream 3xx -> 502 `upstream redirect refused`; timeout -> 504 api_error `upstream timeout after <S> s`; connection failure -> 502 `upstream unreachable (<exception class>)`; 200 without a JSON object or `choices[0].message` -> 502. Every string forwarded or logged has the key replaced by `<key>`.

### 3.6 Log
`--log` (JSONL, append, flush per line, one lock). Per request: `ts`, `method`, `path` (no query), `session` (the `--session-header` header's value; null without option or header), `model`, `served`, `status`, `ms`, `finish`, `stop_reason`, `tools_called` (names), `usage` {prompt, completion, reasoning, cached} as SubQ sent them (absent omitted), `dropped`, `images_dropped`, `error` (first 200 chars). Never a body, another header value, or the key. Lines `{"event": "start", "sha", "upstream", "port"}` and `{"event": "idle-exit"}`. The log, gateway.out and gateway.err live in positive's report folder `<report>` (L1); all's result.md points there; never in a result base or under copies_root.

### 3.7 forge/mechanisms.json row
id `measure/tools/chat_gateway.py`: protects (another model's API under the same harness, served id checked, key in the gateway only), origin (W-355 (2), L-133, draft t-9249), cost (nonblank lines at merge; one process per model exam), pays (the Lead at a non-Claude exam), detector (`none -- the canary of EXAMS 10.3 is read by the Lead`), skip (seeded.py refuses an endpoint run with no gateway answer; started by hand).

### 3.8 Tests (forge/tests/test_chat_gateway.py)
World: module-scope fake upstream (ThreadingHTTPServer on 127.0.0.1:0; records path, headers, body; answers a queued (status, body, delay), reset per row) and gateway (make_server, port 0, timeout 1, session header `X-Test-Session`) in threads; the idle row its own make_server (idle 1); serve refusals, ready, stop via `main(argv)` in-process; key a monkeypatched test value; never the live API. Sleeps about 3 s (wait 1, idle 1, timeout 1); the file within 10 s.
test: credentials: `Authorization: Bearer OWNER-T1`, `x-api-key: OWNER-T2`, `X-Test-Session: s1` -> the fake saw `Authorization: Bearer <test key>`, no x-api-key, anthropic-* or X-Test-Session; log `session` is `s1`; log and stdout hold no OWNER value and no test key; an upstream 400 body echoing the key reaches reply and log as `<key>`.
test: tool turn round trip, stream true: system list of 2 blocks, user text, tools Glob and Read, plus thinking, context_management, output_config, metadata, temperature 0.5 -> the fake's body has the joined system message, two functions, `stream: false`, the same model, none of those five keys nor top_p; its tool_calls answer becomes exactly [message_start, content_block_start tool_use, content_block_delta input_json_delta, content_block_stop, message_delta tool_use, message_stop]; partial_json parses to the arguments; message_start model == served.
test: second turn: assistant [text, tool_use] + user [tool_result (list content), text] -> fake messages assistant (content, tool_calls id), tool (same id), user; a text answer with `reasoning` -> one text block, end_turn, input = prompt - cached, cache_read = cached; no cached_tokens -> no cache field; a next user turn of only tool_result -> tool messages, no user message, no `reasoning` in the fake's body.
test: served id: upstream model `other-id` -> 502 naming both ids; the next request for that model -> 502, fake's count unchanged; no model -> 502.
test: errors table: 429 -> 429 rate_limit_error; 500 -> 500 api_error; 302 to the fake's other path -> 502, no request there; delay 2 s -> 504; unreachable port -> 502; arguments `{bad` -> 502; usage missing -> 502; finish `weird` -> 502; unknown block type, tool without input_schema -> 400, no upstream call.
test: SSE injection: upstream text `a\n\nevent: message_stop\ndata: {}` -> exactly one message_stop; the text_delta text equals the input.
test: hello and routes: HEAD /api/hello -> 200, X-Gateway-Sha == sha256 of chat_gateway.py, X-Gateway-Upstream == the fake's URL, X-Gateway-Timeout `1`, as `hello()` returns them; POST /v1/messages as text/plain, and with Host `localhost:<port>` -> 403, fake's count unchanged; stop as text/plain -> 403, hello still 200; GET /v1/models -> 404 not_found_error; `?beta=true` served; stream false -> one JSON message.
test: serve refusals: key env unset -> exit 2 naming the name only; upstream `http://api.subq.ai/v1` and `http://127.0.0.1@evil.example/` -> 2; `--timeout 601`, `--idle-exit 3601` -> 2; bound address 127.0.0.1.
test: ready, stop, idle: ready on a live server 0, `--wait 1` with none 1; stop ends it; `--idle-exit 1` ends it, logs idle-exit.

DoD: the tests green (`python -B -m pytest forge/tests/test_chat_gateway.py -q -p no:cacheprovider`, narrow target, within 10 s); `python -B forge/tools/size_ratchet.py` exit 0; `python -B forge/tools/refs.py` green; stdlib imports only (Grep `^import|^from` in the hand-back); functions within crap_limit 20 (CI). Hand-back: run output; analogs met.

## 4. N2 -- launcher, data, tests

owns: measure/tools/arm.py, measure/tools/seeded.py, measure/seeded/arms.yaml, measure/seeded/forge/sets.yaml, forge/tests/test_seeded.py, forge/tests/test_score.py, forge/tests/fixtures/harness.py
designer: forge/specs/20261203-savant-gateway-draft.md (once accepted). After N1 merges (imports `hello`, `is_local`). Siblings, the second to merge rebases: L-124 (seeded.py `fresh`, `attempt`, tree paths); J1 t-9251 (seeded.py JUDGE_HEAD, parse_marks, ask_judge, marks_of, second_look, judge, judge_critic, verdicts_for, score_rows, keyed, outcomes; test_seeded.py). N2 changes ALWAYS, LAUNCH/LAUNCH_TYPES, load_arms, Exam, spec_for, projects_dir, run, new endpoint_check: none shared; `fake_cmd(argv, cwd, env=None)` keeps J1's monkeypatch valid.

### 4.1 arm.py
- `ENV_REF = re.compile(r"\{env:([A-Za-z_][A-Za-z0-9_]*)(?:\|([^}]*))?\}")`; `resolve(template)` -> str or None: None when a referenced name is unset or empty and its default absent or empty, or a `{`/`}` remains; else each reference -> the env value, or `os.path.expanduser(default)`. Today's `projects_dir` semantics for `|default`.
- `env_why(env, unset)` -> None or a refusal tail: env a non-empty dict NAME -> str (NAME `[A-Za-z_][A-Za-z0-9_]*`); a referenced name matching `(?i)key|token|secret|passw|credential|auth` -> "env <NAME>: {env:<ref>} names a credential; the key goes to the gateway only"; unset a list of NAMEs.
- `local_why(name, value)`: a value holding `://` must be scheme `http` and `chat_gateway.is_local`, else "env <NAME> points at <scheme>://<hostname>, not 127.0.0.1". arm.py imports chat_gateway (same folder).
- `endpoint_why(row)` (seeded.py's load): fields exactly env, unset (optional), hello; hello a str; env_why; else "unknown field X".
- Spec: optional `env`, `unset`, `endpoint`; read_spec refuses (`spec <path>: <why>`): "env, unset and endpoint come together" unless all or none; "endpoint is not 64 lowercase hex"; env_why's tail.
- `child_env(spec)` -> (None, None) without env; else each value resolved (None -> "env <NAME> does not resolve") and local_why'd; result = `os.environ` copied, minus keys equal case-insensitively to an `unset` name, plus the resolved values.
- `launch`: harness unknown -> as today; child_env's why -> `unmeasured: <why>`, no session, no `start` (collect: "no harness session"); else `session(spec, task, out, env)`.
- `run_cmd(argv, cwd, env=None)` passes `env` to subprocess.run (None = parent env: version, judge).
- `fingerprint` adds `"endpoint"` only when the spec has one. Docstring: spec env, unset, endpoint; run_cmd's env.

### 4.2 seeded.py
- `LAUNCH` gains optional `endpoints`, `LAUNCH_TYPES["endpoints"] = dict`; load_arms runs `arm.endpoint_why` per row: `measure/seeded/arms.yaml launch endpoints <id>: <why>`.
- `projects_dir` resolves through `arm.resolve`; its private ENV_REF goes.
- `endpoint_check(doc, model)` -> None without a row; else in order: an `unset` name in os.environ (case-insensitive) -> Refuse `endpoint <model>: <NAME> is in this shell; run seeded.py from a shell without it` (decided by the Lead (W-355)); hello and env values resolved (else `endpoint <model>: <NAME> does not resolve`) and local_why'd; `chat_gateway.hello(url, 5)` gives 200, 64-hex sha, non-empty upstream and timeout, else `endpoint <model>: no gateway answer at <url> (<status, missing header or error class>)`; returns sha256 of `json.dumps([env, unset, sha, upstream, timeout], sort_keys=True)`.
- `run`: `ex.endpoint = endpoint_check(doc, model)` after `preflight`, before `claim_dir`; `Exam.endpoint = None` at class level.
- `spec_for`: `command_key == "command"` and a row: Refuse `endpoint <model> not checked` when `ex.endpoint` is None; else `spec.update(env=row["env"], unset=row.get("unset", []), endpoint=ex.endpoint)`. Never on `judge_command` specs.
- `ALWAYS` gains `forge/tests/test_chat_gateway.py`.

### 4.3 arms.yaml
`launch.endpoints`, two equal rows `subq-savant-1.4` and `subq-savant-latest`:
`{"env": {"ANTHROPIC_BASE_URL": "http://127.0.0.1:{env:CHAT_GATEWAY_PORT|8787}", "ANTHROPIC_AUTH_TOKEN": "gateway-local"}, "unset": ["SAVANT_API_KEY", "ANTHROPIC_API_KEY"], "hello": "http://127.0.0.1:{env:CHAT_GATEWAY_PORT|8787}/api/hello"}`
`note` gains: endpoints = model id -> examinee env (templates resolved at launch by arm.py), never the judge; EXAMS 10.3.

### 4.4 sets.yaml
`"canary": {"folders": ["builder"], "tasks": ["builder/T1"]}` (builder/T1 is in `positive`). No steps (by-step reads `none`).

### 4.5 fixtures/harness.py
Mode `env`: result = json.dumps of `ANTHROPIC_BASE_URL`, `ANTHROPIC_AUTH_TOKEN`, `GW_TEST_SECRET` from os.environ (None when absent); usage as other modes.

### 4.6 Tests (test_seeded.py unless named; hello stub: ThreadingHTTPServer on 127.0.0.1:0 in a thread, 200 with fixed 64-hex X-Gateway-Sha, X-Gateway-Upstream, X-Gateway-Timeout)
test: T1 env reaches the examinee only: endpoints row for MODEL (env from `{env:GW_PORT|1}`, unset `GW_TEST_SECRET`), the stub, a recording run_cmd through arm_in_process -> the examinee env holds the resolved URL and token; every version and judge call gets env None; launch.json holds the template. Then GW_TEST_SECRET set by monkeypatch.setenv (C6): child_env of that spec lacks it; a real `arm.py launch` subprocess, fixture mode `env`, prints the resolved values and None for GW_TEST_SECRET.
test: T2 fingerprint: no endpoint -> exactly today's 7 keys (asserted); with one, `endpoint` added; compare of two differing only there -> `endpoint`.
test: T3 refusals (REFUSALS rows, run refused, no result folder): `{env:SAVANT_API_KEY}` -> "names a credential"; ANTHROPIC_BASE_URL `https://api.anthropic.com` and `http://127.0.0.1@evil.example/` -> "not 127.0.0.1"; GW_TEST_SECRET monkeypatch.setenv'd and in `unset` -> "GW_TEST_SECRET is in this shell"; hello `{env:GW_UNSET_X}` -> "does not resolve"; closed port, a stub without X-Gateway-Sha, one without X-Gateway-Upstream -> "no gateway answer"; unknown field -> "unknown field"; `endpoints: []` -> "field endpoints must be a dict".
test: T4 (test_score.py) three rows of `test_spec_refusals_from_collect_and_launch` (collect and launch --dry-run): env without endpoint -> "env, unset and endpoint come together"; endpoint `abc` -> "endpoint is not 64 lowercase hex"; a credential reference -> "names a credential".
test: T5 a value not resolving at launch -> `unmeasured: env ANTHROPIC_BASE_URL does not resolve`, run.json without `start`, only the version call.
test: T6 resolve table: set / unset with default / `{env:A}` unset -> None / `{env:A|}` unset -> None / no closing brace -> None; SESSIONS rows green unchanged.
test: T7 data: committed arms.yaml loads with both rows; task_ids(ROOT, "canary") == ["builder/T1"], a subset of positive; test_tree_per_arm's list carries test_chat_gateway.py.

DoD: `python -B -m pytest forge/tests/test_seeded.py forge/tests/test_score.py -q -p no:cacheprovider` green; Grep `subprocess` in seeded.py and arm.py: no new call site; refs.py green. Hand-back: run output; L-124 and J1 overlap.

## 5. N3 -- EXAMS.md 10.3

owns: measure/seeded/EXAMS.md. From main with G1, J1, N1, N2 merged (M9).
- Section 10 opening names 10.3. New `#### 10.3 Another model behind the same harness (chat gateway)`: when (an OpenAI-compatible API; Claude Code stays the harness); the code (2.1-2.5 briefly); L1-L3 with commands and checks; result.md adds: gateway sha and upstream, the `<report>` path (positive's; all's result.md points to it), dropped keys, images_dropped, served id, modelUsage `contextWindow`/`maxOutputTokens` for an unknown id, the canary's M10-M11 answers, the judge head (the score rows' `head`, J1), and that the 02.12.2026 participants were judged under the old head, a note the comparison carries.
- `#### 10.3 Not found` becomes `#### 10.4 Not found`, text unchanged. No Cyrillic; keys, never line numbers.
DoD: Grep `^#### 10\.` lists 10.1-10.4 in order; refs.py green; the critic reads the commands against N1 and N2 as merged.

## 6. Lead steps (written into 10.3 by N3; run after N3)

L1 canary, before any exam step:
1. A worktree from main with J1 merged (Part B step 1); `<report>` = positive's report folder (`positive-<yyyymmdd>`, Part B step 10), created now. ONE PowerShell call puts the key into the gateway process only (decided by the Lead (W-355)): `$env:SAVANT_API_KEY = [Environment]::GetEnvironmentVariable('SAVANT_API_KEY','User'); Start-Process -WindowStyle Hidden -FilePath python -ArgumentList '-B','measure/tools/chat_gateway.py','serve','--port','8787','--upstream','https://api.subq.ai/v1','--key-env','SAVANT_API_KEY','--session-header','X-Claude-Code-Session-Id','--log','<report>/gateway.jsonl' -RedirectStandardOutput <report>/gateway.out -RedirectStandardError <report>/gateway.err`. The next tool call is a fresh child without the key (`estimate, not verified`; seeded.py's refusal (4.2) and the canary confirm it). Then `python -B measure/tools/chat_gateway.py ready --port 8787`; on `not ready` read gateway.err. Another port: `CHAT_GATEWAY_PORT` for seeded.py, the same `--port`.
2. `python -B measure/tools/seeded.py run --set canary --role builder --model <id> --arm bare --repeat 2`.
3. Pass only when all hold, per run: (a) runs.jsonl `status` measured, `fingerprint.model` = id, `fingerprint.endpoint` 64 hex; (b) raw.txt `is_error` false, `result` non-empty, `modelUsage` keys exactly [id], `num_turns` >= 2; (c) gateway.jsonl lines with `session` = raw.txt `session_id` (if the header differs, the lines inside the run's start..end; say which): at least one, all status 200 (no 403), `served` = id, at least one `finish` tool_calls with `tools_called` non-empty, their count next to `num_turns`; (d) modelUsage inputTokens and outputTokens against those lines' sums (equal, or the difference named). A measured run with no gateway line reached another endpoint: fail. Report (a)-(d) and the M10-M11 answers (modelUsage key, `provider`, cache fields, Chat-form premises, the multi-turn task without `reasoning`).
L2 exam: `--set positive`, then `--set all` (Q5), Part B steps 3-6, `--role builder --model <id>`, the gateway alive across them, under J1's head (decided by the Lead (W-355)): the report names it (the score rows' `head`, one value); status.py hourly with the gateway log's tail.
L3 after the last step: `python -B measure/tools/chat_gateway.py stop --port 8787`; log, gateway.out, gateway.err stay in `<report>`; all's result.md points there.

## 7. Readers of every touched file

Lead's list (brief, Readers): arms.yaml -> test_score.py, test_seeded.py, EXAMS.md, arm.py, seeded.py; counts arm.py 267, arms.yaml 148, run_cmd 9, sessions_dir 33.
| file | reader | answer |
|---|---|---|
| arms.yaml | seeded.py load_arms | N2 (endpoints accepted) |
| arms.yaml | test_seeded.py (SHAPE, test_data_rows) | N2 (T7) |
| arms.yaml | test_score.py (SHAPE row) | unchanged |
| arms.yaml | arm.py (docstring) | unchanged |
| arms.yaml | EXAMS.md | N3 |
| arm.py | seeded.py (import; subprocess launch/collect) | N2 |
| arm.py | test_seeded.py (run_cmd monkeypatch x4, compare, main) | N2 (fake_cmd env) |
| arm.py | test_score.py (SPEC_FIELDS, collect, launch refusals) | N2 (T4 rows; SPEC_FIELDS kept) |
| arm.py | fixtures/refusing_arm.py | unchanged (imports nothing) |
| seeded.py | test_seeded.py (import) | N2; test_score.py no reader (Grep `import seeded` or `seeded.` 0 hits; same Grep 4 in test_seeded.py) |
| seeded.py | measure/runs/forge-roles/all-20261202/run_exam.py (subprocess) | unchanged: argv, output lines kept |
| runs.jsonl fingerprint | status.py (`harness`, `model`, `price`) | unchanged; Savant price unmeasured counts 0 |
| runs.jsonl fingerprint | seeded.py score (participant key, `judge_models`, `snapshot_line`) | unchanged: endpoint not read; the table names no endpoint, result.md does (N3) |
| runs.jsonl price | summarise.py | unchanged; Savant runs unpriced |
| sets.yaml | seeded.py load_sets / check_set_rows | unchanged; new row passes (T7) |
| sets.yaml | test_regular_and_positive_sets_split_all | unchanged (all, main, positive) |
| fixtures/harness.py | test_seeded.py | N2 (mode env) |
| test_score.py, test_chat_gateway.py | CI job `tests` (pytest forge/tests, forge/ci-jobs.json) | unchanged: picked up |
| chat_gateway.py (new) | seeded.py (hello), arm.py (is_local), test_chat_gateway.py, EXAMS.md | N2, N2, N1, N3 |
| chat_gateway.py, test_chat_gateway.py | refs.py (card line), size_ratchet.py (MECH, row), ratchets.py ROOTS | N1 DoD |
| forge/mechanisms.json | size_ratchet.py | N1 (one row) |
| EXAMS.md | itself (10.3 heading, C2) | N3 |

Blind-spot Grep (critic.md readers line), `arm\.py|arms\.yaml|seeded\.py|sets\.yaml|EXAMS\.md|chat_gateway|measure/tools`, case-insensitive: forge/tools 5 (journal.py 1 comment, unchanged; ratchets.py ROOTS; refs.py CODE_DIRS; size_ratchet.py 2 MECH/PRODUCT: answered), forge/hooks 0, factory 0, .claude 0. My `run_cmd` count 11 (brief 2, review 1, test_seeded 4, arm.py 4) vs the Lead's 9 (other scope; code hits answered).
Base: 609aa02 is origin/main: no (main ee3f4be); `git diff --stat 609aa02 ee3f4be` over measure/tools, arms.yaml, sets.yaml, forge/tests, mechanisms.json, size_ratchet.py, refs.py: only test_dispatch_paths.py, test_token_tools.py; no N1/N2 premise moves (critic t-9253's measurement).

## 8. Forks (recommendation first; all decided)

Q1 Model id. (a) `subq-savant-1.4`, recommended: exact id (W-268), reused bare runs are one version; (b) `subq-savant-latest`: another served id fails every call (2.1), an echoed `latest` reuses older bare runs under an equal fingerprint. Owner: "Savant" only (W-355). Cost of (a): none. DECIDED (a) by the Lead (W-355).
Q2 Where the env lives. (a) `launch.endpoints` by model id, recommended (C3; AR-1); (b) on the launch row: every model's examinees go to the gateway while set, arms.yaml edited per exam; (c) on arm rows: `new`/`bare` shared with Claude participants. DECIDED (a) by the Lead (W-355).
Q3 Who runs the gateway. (a) the Lead, detached, `ready`/`stop`, idle cap, recommended; (b) seeded.py per run: process code in the launcher's caller, a key-holding child per run. DECIDED (a) by the Lead (W-355).
Q4 Upstream streaming. (a) non-streaming, SSE synthesized, recommended (2.5); risk: a call past Claude Code's timeout is retried; (b) chunk-by-chunk: no idle gap, SubQ's chunk form unmeasured, a mid-stream error loses its status. Canary `ms` over 400000 reopens Q4. DECIDED (a) by the Lead (W-355).
Q5 Set after positive. (a) `all`, recommended: W-355 "the same exam everyone took"; (b) `main`, regular since L-107. DECIDED (a) by the Lead (W-355).
r1 adds no fork: F1, F12, the reasoning drop are rulings; C6 follows from F1.

## 9. Small choices closed by the designer

chat_gateway.py (provider-neutral); port 8787 via `CHAT_GATEWAY_PORT`; token `gateway-local`; system joined by "\n\n"; images a counted marker (a 400 loses a run for one image Read); `[tool error] `; empty assistant messages skipped; no temperature (M1); no retries; latch only on served-id mismatch; hello 5 s; tool ids kept or hashed; `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC` not set; `unset` also drops ANTHROPIC_API_KEY; canary a sets.yaml row; upstream, timeout as hello headers; 403 `permission_error`; test header `X-Test-Session`; digest over env, unset, sha, upstream, timeout: a changed gateway or provider ends reuse of earlier Savant runs.

## 10. Reading trail

Read whole: brief; arm.py; arms.yaml; scratchpad/savant probe.py, sniff.py, sniff.log, chat.json, brief.md; fixtures harness.py, refusing_arm.py; siblings.md; r1: review t-9253. In part: seeded.py (header, load, Exam, spec_for, call_arm, attempt, reuse, run, cleanup, projects_dir); test_seeded.py (world, fixtures, LAUNCH, REFUSALS, SESSIONS, set rows); EXAMS.md of t-9246 (Part B, 6-10); sets.yaml; mechanisms.json; size_ratchet.py head; refs.json; budgets.json; ci-jobs.json; L-133; W-355; one raw.txt (M3); r1: test_score.py spec-refusal table, brief items. Greps: run_cmd, ENV_REF/projects_dir/SPEC_FIELDS/spec_for, import arm|seeded, readers, blind-spot pattern, `^### C0-4 `, `10\.3`, `^#### 10\.`; r1: `JUDGE_HEAD|judge_head` over t-925* seeded.py (only t-9251 has HEAD_DIGEST), `HEAD_DIGEST|"head"` in t-9251's (M12). From critic t-9253: M13, base line. Not measured (no shell): M10, Claude Code behind the gateway, `$env:` not reaching the next tool call, wc -c (the Lead runs it).

# Review t-9258: N1 chat gateway (t-9257 at ff80e61) against draft t-9249 part 1 section 3

critic: t-9258. Reviewed: `git diff origin/main w/t-9257` (ee3f4be..ff80e61; measure/tools/chat_gateway.py, forge/tests/test_chat_gateway.py, forge/mechanisms.json). Spec: draft t-9249 part 1 section 3, part 2 (N2's use of `hello`/`is_local`).

## Verdict lines
- 3.1 command line: fit_with_fixes -- `hello` raises on a non-HTTP listener (F3) and uses the environment proxy for a non-local URL (F4).
- 3.2 routes: fit_with_fixes -- a non-ASCII digit in Content-Length drops the connection with no reply (F3).
- 3.3 request mapping: fit_with_fixes -- an image block in `system` becomes a marker; the spec says 400 (F6).
- 3.4 response mapping: fit_with_fixes -- a non-dict `choices[0]` drops the connection instead of a 502 (F3); id-less replies share one msg id and one tool_use id (F5).
- 3.5 errors: blocker -- a key that straddles the 500-char cut reaches the reply as a prefix; an escaped key is never scrubbed (F1). Uncaught `http.client.HTTPException` (F3).
- 3.6 log: blocker -- the log's `error` field is cut at 200 chars before the scrub, so a key prefix reaches the log (F1).
- 3.7 mechanisms row: fit -- all six fields present, as the spec words them; the edit is additive (the old last row gains its comma).
- 3.8 tests: fit_with_fixes -- 23 passed in 6.74 s; the rows named in F2 would pass against a wrong implementation.
- deviation 1 (no red-before): fit -- this is a new feature, and a red-before run is owed only for a defect item. F2 lists the rows that would pass against a wrong implementation.
- deviation 2 (`hello` dict with None per header, None only with no answer): fit -- lets N2 name the missing header (part 2 4.2 "missing header"). The spec's "(None when absent)" reads either way. Seam note S1.
- deviation 3 (`https://no-such-host.invalid`): fit -- a name failure and a refused port take the same `URLError` branch to 502 (call_upstream). An NXDOMAIN-hijacking resolver or a proxy still ends in 502 (TLS or tunnel error, or the proxy's own 502).
- deviation 4 (dead-port `stop` untested): fit -- 3.8 asks for no such row. A mutant returning 0 survives, but it prints the wrong line only to the Lead.
- deviation 5 (tool_result texts joined by "\n\n"): fit -- consistent with the system and user joins in 3.3. The spec left the value open (F7).
- deviation 6 (unknown `tool_choice` -> 400): fit -- the refusal comes before any upstream call, which is the safe direction (1.5).
- deviation 7 (key scrubbed from every reply and log line): blocker -- the claim is false at both truncations and for a JSON-escaped key (F1).
- tests (Q5): fit_with_fixes -- F2 and F10. Two parameterised tables in one new file were planned by 3.8 (accepted), so they are not charged.
- DUPLICATION AND CONSISTENCY: none found -- grepped `def .*sha|def .*digest`, `urlsplit|ProxyHandler|HTTPRedirectHandler`, jsonl appenders and `ThreadingHTTPServer|text/event-stream` over measure/ and forge/. The one neighbour is arm.py::sha (a one-line sha256). Reusing it would make chat_gateway import arm, while N2 has arm import chat_gateway, so it is not a finding. The tokenizer and refusal-text builder have no analogue here; the path resolver is not touched.
- CODE QUALITY: fit_with_fixes -- F10. No function is over 60 lines or over 3 nesting levels.
- one road (Q12): fit -- the upstream URL, key variable and session header are options. No provider or model name is in the code; the only hits are the docstrings at lines 2, 31 and 259, which name the wire format the gateway translates. `universality.py --root . --base origin/main` exits 0 and prints nothing.
- factory node: n/a -- draft line 16 says this is not a factory node (`factory/` is untouched).
- VARIETY (Q10): fit_with_fixes -- on an unknown upstream shape or non-HTTP bytes the gateway neither passes nor defaults, but it drops the connection with no reply (F3). Claude Code retries that, and each retry is paid.
- architecture: fit_with_fixes -- N1 touches AR-27 (no cache-write fields, as 2.3 cites it; usage_of writes none) and C0-4 K2 (no cost written). The commit names neither (F8). I7 holds: no `subprocess` import in chat_gateway.py.
- ratchets: no CI run exists for w/t-9257 (`gh run list --branch w/t-9257` printed 0 lines; positive control: `gh run list` prints runs). The builder's size_ratchet and refs tails were not attached: this is a request, not run by the critic.
- similar/friction: the builder's hand-back was not in the dispatch, so not checked.
- hygiene: LF in the index and CRLF in the worktree, as arm.py. Cyrillic: 0 in both .py files (positive control: owner-words.yaml 53107).

verdict: blocker -- 2 blocking findings (F1, F2a); failure_class: capability.
class completeness: surface = strings forwarded and logged. Axes walked: truncation (500 reply, 200 log), encoding (JSON escape of `"`, `\`, non-ASCII under ensure_ascii), placement (header, URL, stderr, traceback: clean). Second surface = upstream and wire input shape. Walked: non-dict choices[0], non-HTTP bytes and IncompleteRead (HTTPException), Content-Length digits, int `tools`/`tool_calls` (TypeError, same class). Neighbours in the same artifact: hello, cmd_stop and cmd_ready share the HTTPException gap.
probe: none -- forge 2 has no mutation runner with `--root` (tool: none yet) and L-116 forbids a copy. Tests were read against mutants instead. The witness ran N1's unmutated code (trail).

## Findings
F1 (blocks) chat_gateway.py::http_error, Handler.send_error_json, Handler.send, Log.write. The scrub runs after the cuts and only on the raw key:
- http_error: `body[:500]`
- send_error_json: `rec["error"] = f.message[:200]`
- `.replace(key)` on the json.dumps output

Witness: upstream 400 with body `" "*490 + KEY + " tail"` -> the reply holds `TESTKEY-ab` (w1). With body `" "*180 + KEY` the log's `error` ends in `TESTKE` (w1b). key_refusal accepts `QK"abc123`, and the echoed key reaches the reply as `QK\"abc123` (w2). This breaks the security core and 3.5 "every string forwarded or logged". Fix:
- scrub the raw upstream text before any slice (http_error), and scrub f.message before the [:200];
- in Log.write and send, also replace the JSON-escaped form `json.dumps(key)[1:-1]`. With ensure_ascii that covers `"`, `\` and non-ASCII.

Rows: give the credentials row a second echo whose key straddles position 500, and a key holding `"`.

F2 (F2a blocks, the rest fix before merge) forge/tests/test_chat_gateway.py. These rows would pass against a wrong implementation:
- a) test_credentials_never_forwarded_or_logged: the echoed key sits at body offset 8, so scrub-after-truncate passes (F1). Its stdout check is vacuous: the gateway thread never prints, and no row reaches handle_error or log_message (R2).
- b) test_tool_turn_round_trip_stream: `parameters` from input_schema, `description`, and content_block_start id/name are unchecked. Mutant `"parameters": {}` survives, and the model would then see no schema.
- c) test_second_turn_mapping_and_usage: the tool message `content` ("r"), the assistant `content` ("t") and tool_calls `arguments` are unchecked. Mutant `text = ""` in tool_msg survives: the model never sees tool output. "No reasoning in the fake's body" is vacuous, because no code path can put it there.
- d) test_serve_refusals: `http://127.0.0.1@evil.example/` is refused without the `@` test, since urlsplit already reads evil.example (w5). Add `http://x@127.0.0.1:1/` (urlsplit host 127.0.0.1, spec: not local), and assert `is_local` directly, since N2 imports it. Only `\n` from the whitespace and control set is tried: mutant `c == "\n"` survives; add a space and `\x7f`. The timeout and idle-exit rows share one message that holds both flags, so a removed check shows as a hang in serve_forever, not as a failure.
- e) test_ready_stop_idle: "ready with none" probes a socket that is still bound (shutdown without server_close) rather than a closed port.

F3 (fix before merge) chat_gateway.py::convert_response, call_upstream, hello, cmd_stop, Handler.read_body. Reproduced by the witness:
- upstream 200 with `choices: ["x"]` -> AttributeError, no reply (w3);
- a non-HTTP upstream -> BadStatusLine, no reply (w4);
- `hello` raises BadStatusLine (w4b), so N2's seeded.py would crash where it should refuse "no gateway answer";
- `Content-Length: ²` -> `isdigit` is true, int() raises ValueError, no reply (w7).

The log shows `['AttributeError', 'BadStatusLine', 'ValueError']`. The spec wants 502, 411 and (None, None). Fix: check `isinstance(choices[0], dict)`; catch `http.client.HTTPException` beside OSError in call_upstream, hello and cmd_stop; use `raw.isascii() and raw.isdigit()`.

F4 (fix before merge) chat_gateway.py::hello uses `opener(url)`, which keeps the environment proxy for a non-local URL. 3.1 says "no proxy". It is unreachable from N2 (local_why runs first) but is a text mismatch. Fix: `ProxyHandler({})` in hello.

F5 (fix before merge; against the spec, the value is the Lead's) chat_gateway.py::convert_response. When the upstream sends no `id`, every reply gets `msg_toolu_233cf0285e3527260164e4df`, and every first tool call gets one fixed tool_use id (w6). Two such turns in one history would hand Claude Code and the upstream duplicate tool ids; the effect on Claude Code is `estimate, not verified`. 3.4 says "of `<response id>:<i>`" and is silent when the response id is missing. Proposed: hash the raw reply bytes.

F6 (fix before merge) chat_gateway.py::convert_messages -> join_text turns an image in `system` into a marker. The 3.3 system row says "another block type -> 400". Fix: refuse non-text blocks for system.

F7 (no block; against the spec) 3.3 does not give the tool_result join separator (deviation 5) or the response-parts join (`""` in text_of). The builder's values are sound. Proposed: the Lead records them at acceptance.

F8 (fix before merge) commit ff80e61 names axis 1 but not AR-27 or C0-4 K2, which N1 touches. No reader is starved. Fix: name them in the fix-round commit.

F9 (no block on N1; against part 2, owner the Lead) part 2 4.2 wants "<status, missing header or error class>", but 3.1 `hello` returns no error class. Proposed fix to N2's dispatch: print `no answer` when status is None.

F10 (fix before merge) code quality:
- test_error_table line 179: `1 + (item.get("status") == 302 and 0)` is always 1, a dead expression. Write `== 1`.
- Handler.messages: the latch keys on `f.message.startswith("served model")`. Mark it with a Fail attribute instead.
- usage_of: a redundant `or {}` after the isinstance test.
- do_HEAD on a non-hello path writes a body.
- The test gateways are never server_close'd.

## Seam and class notes
- S1: N2 calls `hello(url, 5)` after local_why and checks 200, 64-hex sha, and non-empty upstream and timeout. Per-key None serves that. After F3, a non-HTTP listener gives (None, None) where today it raises.
- Out of the node, `estimate, not verified`: Claude Code's ToolSearch results may carry `tool_reference` blocks, which 3.3 answers with 400. The L1 canary is where this shows; the spec is not re-opened.
- `--idle-exit` below the upstream time ends a call in flight (`last` is set at finish), which is harmless at the defaults (3600 > 600).

## Spot-checks
- Bind: make_server binds ("127.0.0.1", port), and test_bound_to_loopback would kill `0.0.0.0`.
- Incoming credentials: call_upstream builds fresh headers, and no incoming header is read except the session header (Handler.new_rec). The credentials row kills a header copy through the x-api-key check.
- Redirect: NoRedirect returns None, so the 3xx surfaces as HTTPError and http_error returns 502. A follow mutant turns the POST into a GET that the fake answers 501, which the row kills.
- `log_message` is silent. `handle_error` logs the class only, confirmed by the witness log above.
- The key appears in no option, URL or stderr line: key_refusal names only the variable.

## Trail
- Read whole: chat_gateway.py (lines 1-584), test_chat_gateway.py (1-262), draft part 1 (1-170). Read the mechanisms.json diff. Grepped part 2 for hello and is_local (lines 13, 14, 24, 40, 43, 91, 110).
- `python -B -m pytest forge/tests/test_chat_gateway.py -q -p no:cacheprovider` in t-9257 -> `23 passed in 6.74s` (control, green; `git status --porcelain` empty before and after).
- Witness `python -B scratchpad/t-9258-1/witness.py`, importing the unmutated t-9257 module, printed:
```
w1 truncation: 400 partial key in reply: True full key: False
w1b log error field holds partial key: False '      TESTKE'
w2 key_refusal on a quoted key: None
w2 escaped key in reply: 400 True
w3 choices[0] a string: ('no reply', 'RemoteDisconnected')
w4 non-HTTP upstream: ('no reply', 'RemoteDisconnected')
w4b hello raised BadStatusLine
w5 is_local: False urlsplit host: 127.0.0.1 | spec row url host: evil.example
w6 same ids across two id-less replies: True True msg_toolu_233cf0285e3527260164e4df
w7 Content-Length superscript two: b'(closed, no reply)'
log events: ['AttributeError', 'BadStatusLine', 'ValueError']
```
  The w1b check string was `TESTKEY`; the printed tail `TESTKE` is the partial key.
- `git ls-files --eol` -> i/lf w/crlf for both .py files and arm.py.
- `universality.py --root . --base origin/main` -> exit 0.
- `gh run list --branch w/t-9257` -> 0 lines.

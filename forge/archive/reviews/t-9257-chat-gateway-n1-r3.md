# Review t-9260: N1 chat gateway fix round 2 (t-9257 at bf7a301) against t-9259, ruling W-357 and draft t-9249 section 3

critic: t-9260. Reviewed: `git diff cf0e2d5 bf7a301` (measure/tools/chat_gateway.py, forge/tests/test_chat_gateway.py) and commit message bf7a301. Against: review t-9259 (F11 blocks; F2c, F3, F12-F16), the Lead's structural ruling W-357 as quoted in the dispatch, draft t-9249 part 1 section 3.

## Verdict lines (t-9259 findings)
- F11 (read cut before scrub): fit -- `http_error` reads 65536 bytes, scrubs, then cuts to 500. The window proof holds: the 500-char window covers at most 2000 bytes (UTF-8 `replace` gives at least 1 byte per char), and a key is at most 256 ASCII bytes. So a key that starts inside the window ends by byte 2256, well inside the read. `test_key_straddling_the_error_read_is_scrubbed` is red on a5e3f76 with an assertion line (`'SECRET-xx"}}'` in the reply, trail).
- F12 (escape depth 3): fit -- under W-357 `scrub` replaces the raw form only. w2 confirms that every key character escapes to itself at depth 3. Rows for `"`, `\`, `é` and 257 characters are red on a5e3f76 (`assert (0 == 2)` at :357).
- F13 (TypeError siblings): fit -- `tool_calls: 5` and `finish_reason: []` now give 502, and `tools: 5` gives 400. All three rows are red on a5e3f76 (RemoteDisconnected). I walked the other shapes in the same functions: `tool_block` on a non-dict, `text_of`, `usage_of`, `convert_choice`, `system: 5` and a truthy dict `tools`. Each ends in a 400 or 502 reply.
- F14 (3.8 checks deleted): fit -- `reasoning: "secret thoughts"` is back in the upstream reply, and a `thinking` block was added to the request side. Both are asserted absent, so a mutant that forwards reasoning or thinking text is killed. The stdout half reads a real `listening` print in `test_serve_accepts_a_256_char_key_and_prints_no_key`.
- F15 (file over 10 s): fit -- 8.45 s here (Lead: 7.31 s). The deleted `stop --port <closed>` row is still covered: `test_non_http_peer_and_odd_wire_input` asserts `main(["stop", ...]) == 1` at test_chat_gateway.py:257.
- F16 (key in X-Gateway-Upstream): fit_with_fixes -- `serve_refusal` refuses an upstream URL that holds the raw key, and the row is red on a5e3f76 (:377). The same URL with the key percent-encoded still passes (F19).
- F2c: fit -- the `reasoning` drop that 3.4 asks for is tested again (F14).
- F3: fit -- the three siblings are closed (F13).
- F4 (closed in t-9259): reopened for test power only -- the gateway code is unchanged, but bf7a301's rewrite of the proxy row no longer kills the F4 revert (F17).

## Standing questions
- tests (Q5): fit_with_fixes -- every new row kills the mutant it names (9 red on a5e3f76, trail). Two exceptions: the proxy row lets the F4 revert survive (F17), and the 256 row re-implements the `serve` helper (F18). No rows are duplicated. The budget holds at 8.45 s for 47 rows.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- in the tests, the 256 row copies `serve` (F18). In the gateway, none found. I grepped `def scrub|.replace(key|A-Za-z0-9` over measure/, forge/tools and forge/hooks. `scrub` is still the only scrub (chat_gateway.py:40), and `KEY_OK` is the only key-shape check. `ID_OK` and journal `SESSION_RE` serve other fields. Positive control: the same grep finds `KEY_OK` and `ID_OK`. The tokenizer, refusal-text builder and path resolver have no analogue here.
- CODE QUALITY: fit -- no new function is over 60 lines or nested more than 3 levels deep. The `scrub` docstring now matches its body.
- one road (Q12): fit -- no provider, model or harness name was added. `universality.py --root . --base origin/main` exits 0 and prints nothing.
- factory node: n/a -- `factory/` is untouched.
- VARIETY (Q10): fit_with_fixes -- unknown upstream shapes now get replies (F13). A key outside the charset is refused at `serve` with a line that names the rule. The refusal is the safe direction under 1.5, but it stops the exam for a key with a different alphabet. That is a hole in the ruling (F20), and the call is the Lead's.
- architecture: fit -- the commit names AR-27, C0-4 K2, axis 1 and W-357. Twin check: `key_refusal` has one producer and two consumers, `serve_refusal` and the `scrub` precondition. Both read the same `KEY_OK`. `make_server` is reached only from `cmd_serve` and the tests, so the refusal sits on the only production road.
- plan section 3 / siblings: fit -- `hello(url, timeout)` and `is_local(url)` are untouched by the diff, so N2's imports stand. Section 3.1's refusal list now lags W-357 (F21).
- ratchets: no CI run exists for w/t-9257 (`gh run list --branch w/t-9257` printed 0 lines; positive control: `gh run list -L 2` printed 2).
- hygiene: Cyrillic count is 0 in both files and in the commit message (positive control: `тест` gives 4). EOL: test file i/lf, gateway i/lf w/crlf, unchanged from t-9259.

verdict: fit_with_fixes -- 0 blocking findings; F17-F19 should be fixed in this round, and F20-F21 are the Lead's.
class completeness: the surface is strings that are forwarded, logged or echoed. Axes walked:
- truncation: read 65536, 500 and 200 cuts. All are scrubbed before the cut, and the window proof is above.
- encoding: JSON escape at every depth is closed by the charset (w2). UTF-8 `replace` never swallows an ASCII key byte (w5). URL percent-encoding gives F19.
- placement:
  - reply body and SSE: scrubbed in `send` after the final json.dumps;
  - log: `Log.write` scrubs the final line;
  - `handle_error`: class only;
  - stderr: fixed strings that name only the variable;
  - headers: `X-Gateway-Upstream` is guarded by the refusal (F19 aside), and `X-Gateway-Sha` and `X-Gateway-Timeout` are not key-bearing.
- magnitude: the key length floor gives F20(a).

The second surface, input shape, is walked under F13.
probe: none -- forge 2 has no mutation runner with `--root` (tool: none yet), and L-116 forbids mutating a copy. Instead, the new rows ran against the unmutated a5e3f76 blob, which is the natural mutant for every fix, and w1 tests the proxy row's predicate by direct calls. Control: the narrow file was green in t-9257, and `git status --porcelain` was empty before and after.

## Findings
F17 (fix in round, does not block) forge/tests/test_chat_gateway.py::test_hello_ignores_the_environment_proxy. The row calls hello on `http://127.0.0.1:<port>`, and `is_local` is already true there. `opener(url, False)` then builds `ProxyHandler({})`, which `add_handler` drops because it has no `*_open` method. w1 shows `direct=True proxied: False | direct=False proxied: False` for that URL. So the F4 revert, `opener(url)` in `hello`, passes both asserts. The control: for the non-local `localhost` URL, `direct=False` is proxied. Section 3.1 says "no proxy" whatever the URL, which is the builder's deviation lost. Fix (one line, no network cost): the spy also records the opener for a non-local twin, e.g. `built.append(real("http://gw.invalid/", direct))`, and the row asserts `not proxied(built[0])`. Under the dead HTTP_PROXY, the revert then fails.

F18 (fix in round, does not block) forge/tests/test_chat_gateway.py::test_serve_accepts_a_256_char_key_and_prints_no_key. The row repeats the `serve` helper line by line: the patch on `serve_forever`, `setenv`, and the same `main([...])` argv as test_chat_gateway.py:330-335. It does this only because `serve` returns `err` alone. Fix: `serve` returns `(code, out, err)`, or keeps `capsys` unread for the caller, and the row calls it with `key=` set.

F19 (fix in round, does not block) measure/tools/chat_gateway.py::serve_refusal. `key in args.upstream` compares raw text. w4: with `--upstream https://h.invalid/v1?k=%54ESTKEY0123456789` and key `TESTKEY0123456789`, the refusal returns None. The control is the raw form, which is refused. urllib sends the URL as written, the upstream decodes it, and `X-Gateway-Upstream` echoes the encoded key to N2 (`info["upstream"]`). The `start` log line carries it too, and `scrub` cannot see it. W-357 says "an upstream URL that holds the key is refused". Fix: `key in args.upstream or key in urllib.parse.unquote(args.upstream)`. Both checks are needed because unquoting can break a raw match next to a `%XX`. Add one row.

F20 (ruling hole, the Lead's call, does not block) measure/tools/chat_gateway.py::key_refusal. There are two holes in W-357's bounds, both measured on bf7a301:
- (a) Floor 1. w3: key `1` is accepted, and `scrub` turns `"output_tokens": 17` into `<key>7`, which is invalid JSON on every reply. Claude Code then retries, and each retry is paid. Any key that equals a run of gateway-written text, such as a digit run or `text`, corrupts replies without any error. A floor such as 16 removes this without refusing any real key (`estimate, not verified`).
- (b) The charset is narrower than its own reason. w2: every printable ASCII character except `"` and `\` escapes to itself at depth 3, yet `key_refusal` refuses 27 of them (`!#$%&'()*+,/:;<=>?@[]^`{|}~`). A base64 key holding `+`, `/` or `=` stops the exam at `serve` with no reason in the ruling's own terms.

Proposed for the Lead:
- before the exam, check the real key's alphabet with a command that prints a boolean only: `python -c "import os,re;print(bool(re.fullmatch(r'[A-Za-z0-9._-]{16,256}', os.environ.get('SAVANT_API_KEY',''))))"`;
- then rule on the floor and on widening to `[!#-\[\]-~]`.

The critic did not read the owner's key.

F21 (does not block, owner the Lead) draft t-9249 sections 3.1 and 1.4. Both still describe the key refusal as "whitespace or a control character (R2)". The code now enforces W-357's charset, the 256 cap and the upstream-URL refusal, and 3.8's "serve refusals" row lists only the newline key. A reader of the draft, such as N2's builder or the next critic, gets two rules for one check. Proposed: a revision line in the draft that records W-357 against 1.4, 3.1 and 3.8. This is a Lead edit, outside N1's owns.

## Seam and class notes
- S1 (N2): the diff leaves `hello` and `is_local` unchanged. W-357 may refuse a key that N2's `endpoints` row names (F20 b). N2 should expect serve's exit 2 with the new text.
- The leaks closed in rounds 1 and 2 (the 500 and 200 cuts, escape depths 1-3, the read cut, and the header) were all of one class. The charset removes the escape axis structurally, and the remaining axis is URL encoding (F19).

## Spot-checks
- Builder's red-before claim reproduced on a5e3f76: the F11 row fails at :146 with `'SECRET-xx"}}'` in the reply. The `"`, `\`, `é` and 257 rows fail at :357 with `assert (0 == 2)`, and so does the upstream-key row at :377. The F13 rows fail with RemoteDisconnected, which is an HTTP-level red and not an import error. The 256, second-turn and proxy rows pass on a5e3f76, as non-regression rows should.
- Lead's witness reproduced: `47 passed in 8.45s`.
- Key-leak paths, retraced under the charset:
  - reply: `send` scrubs the final body;
  - SSE: partial_json is at depth 2 and the event at depth 3, both raw by w2;
  - log: `Log.write` scrubs, and `rec["error"]` is a cut of an already scrubbed message;
  - `handle_error`: class only;
  - stderr: the new line names `args.key_env` only, and the row asserts `PARTA1` and `host.invalid` are absent;
  - headers: F19.
- `"%s" % finish` with a list `finish` is safe: `%` expands only tuples, and JSON yields none.

## Trail
- Read: the t-9259 review (whole); the fix diff and commit message; chat_gateway.py 1-16, 47-240 and 240-558; test_chat_gateway.py 1-30, 245-260 and 326-360; draft t-9249 by grep (1.4, 1.5, 3.1, 3.5, 3.6, 3.8).
- `python -B -m pytest forge/tests/test_chat_gateway.py -q -p no:cacheprovider --durations=6` in t-9257 printed `47 passed in 8.45s`, with ready_stop_idle at 3.08 s. `git status --porcelain` printed nothing before and after.
- Red-before: `git show a5e3f76:measure/tools/chat_gateway.py` was written to scratchpad/t-9260-1 and loaded as `sys.modules["chat_gateway"]`, then pytest ran with `-k` on the new rows: `9 failed, 21 passed, 17 deselected in 4.40s`.
- `python -B scratchpad/t-9260-1/witness.py` (unmutated bf7a301):
```
w1 proxy row predicate, local url: direct=True proxied: False | direct=False proxied: False
w1 control, non-local url direct=False proxied: True | direct=True proxied: False
w2 printable ASCII minus quote/backslash, escaped == raw at depth 3: True | refused by key_refusal: !#$%&'()*+,/:;<=>?@[]^`{|}~
w3 key '1': {"usage": {"output_tokens": <key>7}, "type": "message"} | json valid: False
w3 key_refusal('K','1'): None
w4 encoded key in upstream, serve_refusal: None
w4 control raw key in upstream, serve_refusal: upstream URL must not contain the value of GW_K
w5 key intact after broken sequences: True
```
- `universality.py --root . --base origin/main` printed `exit 0`. `git ls-files --eol`: test i/lf w/lf, gateway i/lf w/crlf.

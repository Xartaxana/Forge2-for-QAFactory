# Review t-9259: N1 chat gateway fix round 1 (t-9257 at a5e3f76) against t-9258 and draft t-9249 section 3

critic: t-9259. Reviewed: `git diff b8606ff a5e3f76` (measure/tools/chat_gateway.py, forge/tests/test_chat_gateway.py) and commit message a5e3f76. Against: review t-9258 (F1-F10), draft t-9249 part 1 section 3, Lead rulings F5 and F7 from the dispatch.

## Verdict lines (t-9258 findings)
- F1 (key scrub after the cut): blocker -- fixed at the 500-char reply cut, the 200-char log cut, and escape depths 1 and 2. The red-before rows fail on ff80e61 with assertion lines (trail). But `http_error` still cuts before it scrubs: `e.read(2000)` is a cut. A key that straddles byte 2000 leaks a prefix into the reply (F11). Depth 3 is not scrubbed (F12).
- F2a: fit -- `test_key_cut_by_a_truncation_is_still_scrubbed[484]` and `[170]` put the key across the 500 and 200 cuts. The vacuous stdout check is gone, so the 3.8 row no longer checks stdout (F14).
- F2b: fit -- the content_block_start dict and the function's `parameters` are now asserted exactly.
- F2c: fit_with_fixes -- the tool and assistant `content` and the tool_calls `arguments` are now asserted. The `reasoning` input was removed from the upstream reply as well, so nothing tests 3.4's drop any more (F14).
- F2d: fit -- `test_is_local` asserts the function directly with `x@127.0.0.1`. The space and `\x7f` key rows are added. `serve_forever` is patched, so a removed refusal now fails instead of hanging.
- F2e: fit -- `ready` now probes a port that was bound and then closed. It costs time (F15).
- F3: fit_with_fixes -- the four named items are fixed and each has a row that is red on ff80e61. Three siblings of the same shape that t-9258's class line named still drop the connection with no reply (F13).
- F4: fit -- `hello` uses `opener(url, direct=True)`. Witness w4 shows the row kills a revert: the old opener gives URLError under a dead HTTP_PROXY, while direct gives 200.
- F5: fit -- the Lead's ruling is implemented: `rid = ... or "r" + sha256(raw)[:24]`. `raw` is passed from `call_upstream`. The row is red on ff80e61 (the shared `msg_toolu_233c...`).
- F6: fit -- `join_text(..., None)` refuses media in `system`. Row: `system=[{"type": "image"}]` -> 400, red on ff80e61.
- F7: fit -- per the Lead's ruling both joins are kept, and the code now says why.
- F8: fit -- the commit names AR-27, C0-4 K2 and axis 1.
- F9: n/a for N1 -- it was proposed against N2's dispatch, owner the Lead. a5e3f76 changes neither the return shape of `hello` nor `is_local`.
- F10: fit -- all five items are done: the dead expression, `Fail.latch`, `usage_of`, the HEAD body (`head_only` passed through), and `server_close` in world, gate and ready_stop_idle.

## Standing questions
- tests (Q5): fit_with_fixes -- every new row kills the mutant it is named for. Each was shown red on ff80e61 code or with a direct call (w4). Two survivors are left: the read cut (F11) and a `reasoning` leak (F14). The file runs over its 10 s budget (F15).
- DUPLICATION AND CONSISTENCY: none found -- `def scrub|"<key>"|'<key>'` grepped over measure/, forge/tools and forge/hooks finds only chat_gateway.py:39/44 (positive control: the same grep finds `def scrub`). `scrub` is now the one scrub, and Log.write, send, send_error_json and http_error all call it. The tokenizer and refusal-text builder have no analogue, and the path resolver is untouched.
- CODE QUALITY: fit_with_fixes -- the `scrub` docstring says "Run BEFORE any cut", which claims more than the code does (F11). No new function is over 60 lines or over 3 nesting levels.
- one road (Q12): fit -- no provider, model or harness name was added. `universality.py --root . --base origin/main` exits 0 and prints nothing.
- factory node: n/a -- `factory/` is untouched.
- VARIETY (Q10): fit_with_fixes -- an unknown upstream or request shape still ends in a dropped connection on three inputs (F13). Claude Code retries each one, and each retry is paid.
- architecture: fit -- AR-27 and C0-4 K2 are named. `usage_of` still writes no cache-write field and no cost. Twin check: `call_upstream` now returns `(resp, raw)`, and its one reader, `Handler.messages`, unpacks both. No other caller exists (grep `call_upstream` in the repo: only the module).
- plan section 3 / siblings: fit -- the signatures of `hello(url, timeout)` and `is_local(url)` are unchanged. `opener` gains an optional `direct=False`, and draft-2 reads no `opener`, `call_upstream`, `http_error` or `join_text` (grep 0 hits; positive control `hello|is_local` 9 hits). After F3, `hello` returns (None, None) for a non-HTTP listener, as S1 of t-9258 expected. The split `--timeout`/`--idle-exit` lines are still one line each, as 3.1 asks.
- ratchets: no CI run exists for w/t-9257 (`gh run list --branch w/t-9257` printed 0 lines; positive control `gh run list -L 2` printed 2). The Lead's size_ratchet exit 0 was read, not re-run.
- hygiene: Cyrillic 0 in both files. Both files are LF in the index, as before. The worktree copy of the test file is now LF where it was CRLF, a local checkout artifact that does not change the committed bytes.

verdict: blocker -- 1 blocking finding (F11); failure_class: capability.
class completeness: the surface is strings forwarded and logged. Axes walked:
- truncation: the read(2000) cut gives F11; the 500 and 200 cuts are fixed.
- encoding: escape depth 1 and 2 are fixed; depth 3 gives F12.
- placement: reply body and SSE are clean, the log is clean, `handle_error` logs the class only, and stderr has fixed strings only. Response headers give F16.

A second surface is input shape (F13).
probe: none -- forge 2 has no mutation runner with `--root` (tool: none yet), and L-116 forbids mutating a copy. Instead the new rows were run against the unmutated ff80e61 blob, the natural mutant for every fix (trail).

## Findings
F11 (blocks) chat_gateway.py::http_error. `scrub(e.read(2000).decode(...), key)[:500]` cuts at 2000 bytes before it scrubs. With n four-byte characters before the key, a key of L chars straddles the read when 4n > 2000 - L. Up to L/4 chars of it then land inside the 500-char window. Witness w1, with a 64-char key and upstream 401 body `"\U0001F600"*485 + KEY`: the reply ends `TESTKEY-0123456"}}`, a 15-char prefix. The control case, where the key sits whole inside the read, gives `<key>`. This is F1's exact class at the third cut of the same function, and the docstring claims every cut is covered. Fix: read enough bytes that a key starting inside the 500-char window always ends inside the read, e.g. `e.read(2000 + 16 * len(key))`, then scrub, then `[:500]`. Add a row with a key that straddles byte 2000 behind 4-byte characters, using `gate` with a long key.

F12 (fix in round, does not block) chat_gateway.py::scrub. It scrubs escape depths 0-2 only. Witness w2 uses key `QK"abc\123` and upstream tool arguments `json.dumps({"k": json.dumps({"j": key})})`. The stream reply holds `abc`, because `partial_json` adds a third escape level; the non-stream reply is clean. The leak needs both a key holding `"` or `\` and an upstream that nests the key, which is why it does not block. Two fixes:
- (a) `scrub` iterates `form = json.dumps(form)[1:-1]` until the form stops changing or outgrows the text. This needs no spec change.
- (b) `key_refusal` also refuses `"`, `\` and non-ASCII. Then every escaped form equals the key at any depth, but this changes 3.1's refusal list, which is the Lead's call.

F13 (fix in round, does not block) chat_gateway.py::convert_response, convert_request. These are the TypeError siblings named in t-9258's class line (witness w3; the log shows `TypeError` x3; control: `finish_reason: "stop"` gives 200):
- upstream `tool_calls: 5` -> `enumerate(5)` fails, no reply;
- upstream `finish_reason: []` -> `finish in STOP_REASONS` raises unhashable, no reply;
- request `tools: 5` -> `for t in 5` fails, no reply.

The spec wants 502 for the first two and 400 for the third. Fix: `isinstance(..., list)` for `tool_calls` and `tools`, and `isinstance(finish, str)` before the dict lookup. Add the three as table rows.

F14 (fix in round, does not block) forge/tests/test_chat_gateway.py::test_second_turn_mapping_and_usage, test_credentials_never_forwarded_or_logged. Two checks that 3.8 names were deleted, and no row names where they are still checked:
- "a text answer with `reasoning` -> one text block": the upstream reply no longer carries `reasoning`. Mutant `content.append(text block of msg.get("reasoning"))` in convert_response now survives. Fix: restore `msg={"reasoning": "secret thoughts"}` and `"secret" not in text`. Only the request-side half was vacuous.
- "log and stdout hold ... no test key": the stdout half was vacuous in-process (t-9258 F2a). Either the Lead records that half as dropped from 3.8, or a form that bites is written. The choice is the Lead's.

F15 (fix in round, does not block) forge/tests/test_chat_gateway.py. The file takes 12.60 s here (Lead: 11.54 s). 3.8 says "the file within 10 s", and it was 6.74 s at ff80e61. The `--durations` costs, weakest first:
- in `test_ready_stop_idle`, `stop --port <closed>`, which F2e did not ask for. The file's own comment puts a refused connect on Windows at about 2 s; the row is 5.18 s in total.
- `test_hello_ignores_the_environment_proxy` at 2.06 s. `localhost` tries ::1 first against a 127.0.0.1-only bind. Any non-`is_local` name that resolves straight to 127.0.0.1 would do, or the row can check the handler chain of `opener(url, direct=True)`.

On Linux CI refused connects are fast (`estimate, not verified`).

F16 (fix in round, does not block) chat_gateway.py::Handler.do_GET / send. `send` scrubs only the body, and `X-Gateway-Upstream` is `srv.upstream` verbatim. With `--upstream "https://host/v1?key=$K"`, HEAD /api/hello returns K in a header, and N2 reads that header (`info["upstream"]`). 3.1 says no option carries a key, but nothing enforces it. Fix: `serve_refusal` refuses an upstream URL that contains the key value. The refusal goes the safe way and touches one line.

## Seam and class notes
- S1 (N2): the return values of `hello` and `is_local` are unchanged. N2's `hello(url, 5)` now never goes through a proxy, as 3.1 says.
- Under the F5 ruling, two id-less replies with identical bytes share ids. That follows from the Lead's rule and is not a finding.

## Spot-checks
- Key paths traced:
  - reply body: `send` scrubs the final ASCII bytes, after json.dumps with ensure_ascii, so non-ASCII key chars match the `\uXXXX` form of `once`;
  - SSE: the twice form is covered and `test_escaped_key_is_scrubbed_everywhere` (stream, tool case) kills its removal;
  - log: `Log.write` scrubs the final line, and `rec["error"]` is a cut of an already scrubbed message;
  - `handle_error`: class only, unchanged;
  - stderr: only `serve_refusal` and "port in use" lines, which name the variable, never the value;
  - built-in `send_error` pages echo only client-sent bytes.
- `send` decodes the body as UTF-8. Every body is json.dumps output, `b""` or `b"{}"`, so the decode cannot raise.
- Red-before claim reproduced: on ff80e61 the three named rows fail at test_chat_gateway.py:136 (x2) and :147 with assertion lines, not import errors.

## Trail
- Read: t-9258 review (whole), the full fix diff, chat_gateway.py 1-599, test diff and test world 1-100, draft part 1 section 3 (lines 97-166).
- `python -B -m pytest forge/tests/test_chat_gateway.py -q -p no:cacheprovider` in t-9257 -> `39 passed in 12.56s`. Control: green, `git status --porcelain` empty before and after. With `--durations=10` -> `39 passed in 12.60s`, with ready_stop_idle 5.18 s and the proxy row 2.06 s.
- Red-before: `git show ff80e61:measure/tools/chat_gateway.py` to scratchpad/t-9259-1/old. It was loaded into `sys.modules["chat_gateway"]` and pytest ran on the new rows -> `9 failed, 14 passed, 16 deselected`. Failures: truncation [484] and [170], escaped, error_table[item7], unreachable (`assert 200 == 400`), non_http (RemoteDisconnected), idless (equal msg ids), head (`assert False`), proxy (`assert None == 200`).
- Witness `python -B scratchpad/t-9259-1/witness.py`, which imports the unmutated a5e3f76 module:
```
w1 read-cut: status 401 | full key in reply: False | 15-char prefix in reply: True | key chars after the last emoji escape: TESTKEY-0123456"}}
w1 control (key whole inside the read): status 401 | prefix in reply: False | <key> in reply: True
w2 nested escape stream=False: status 200 | 'abc' in reply: False
w2 nested escape stream=True: status 200 | 'abc' in reply: True
w3 tool_calls=5: ('no reply', 'RemoteDisconnected')
w3 finish_reason=[]: ('no reply', 'RemoteDisconnected')
w3 request tools=5: ('no reply', 'RemoteDisconnected')
w3 control finish stop: 200
w3 log events: ['TypeError', 'TypeError', 'TypeError']
w4 opener(direct=False): URLError
w4 opener(direct=True): 200
```
- `git ls-files --eol` -> test i/lf w/lf; gateway i/lf w/crlf. `universality.py` exit 0. `gh run list --branch w/t-9257` -> 0 lines.

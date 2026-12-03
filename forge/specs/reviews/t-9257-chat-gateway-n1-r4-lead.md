# t-9257 N1 fix round 3: Lead check inside the border (critic t-9260 fit_with_fixes)

Reviewed base c1c08f2 (verdict t-9257-chat-gateway-n1-r3.md), fix commit 2e0a6b3. Builder model sonnet, Lead claude-opus-5-5: acceptor strictly above, the tier clause holds.

Border: 0. The code diff is 12 lines in measure/tools/chat_gateway.py: one import (`unquote`), the `KEY_OK` pattern, the `key_refusal` condition and message, the `serve_refusal` condition, a docstring. No new function, branch, state or write path.

Fixes:
- F17 fixed: test_hello_ignores_the_environment_proxy builds the non-local twin `http://gw.invalid/` through the spy and asserts that it is not proxied, against a proxied `direct=False` control. The builder reports the row red with `hello` reverted to `opener(url)`.
- F18 fixed: the test helper `serve` returns `(code, out, err)`; the 256, 16 and `+/=` rows call it as one parametrized row.
- F19 fixed: chat_gateway.py::serve_refusal checks the raw and the unquoted upstream. The `%50ARTA1...` row is red on bf7a301 (builder's red-before).
- F20 fixed, ruling W-357: chat_gateway.py::KEY_OK `[A-Za-z0-9._+/=-]{16,256}`. Rows: 15 refused, 16 accepted, `+/=` accepted and scrubbed from an error reply and from the log.
- F21: Lead edit of the draft part 1, w/t-9249 fa5ffa5.

Questions walked:
- Correctness: `fullmatch` on `{16,256}` covers the empty key too; the empty case keeps its own message, which is checked first.
- Escaping: json.dumps escapes none of `+`, `/` and `=`, so the raw-only scrub stays complete at every depth.
- Tests: each new row has a named mutant: the F17 revert, the old pattern for the 15-character and `+/=` rows, and the raw-only check for the `%50` row.
- Expected values come from the ruling, not from the code.
- Siblings: `KEY_OK` is the one key check, `serve_refusal` the one upstream check, `scrub` the one scrub. The builder's grep had a positive control.
- One road: there is no second path to these checks.
- Security: no key appears in a message. The refusal names the variable only.
- Size: size_ratchet ratio 0.62. The file runs within its 10 s budget.
- Readers: N2 imports `hello` and `is_local`, and their signatures are unchanged.

Witness (Lead): `python -B -m pytest forge/tests/test_chat_gateway.py -q -p no:cacheprovider` -> 52 passed in 8.73s, exit 0.

fixes checked by Lead: forge/specs/reviews/t-9257-chat-gateway-n1-r3.md, border 0

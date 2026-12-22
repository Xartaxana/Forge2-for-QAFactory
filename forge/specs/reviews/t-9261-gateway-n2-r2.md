verdict: blocks

# Critic t-9268: N2 gateway fix round 1 (t-9261, `git diff bc0d6bf..58772c0`)

Reviewed: the fix commit 58772c0 (arm.py, seeded.py, test_seeded.py; 68+ 26-) against the t-9265 verdict (forge/specs/reviews/t-9261-gateway-n2.md, F1-F6) and plan part 2 section 4 (forge/specs/20261203-savant-gateway-draft-2.md). failure_class of the blocker: capability (F1's fix closes the forms named in t-9265 and leaves sibling forms of the same surface open).

## Verdict lines

- F1 arm.py::local_why: blocker -- the slash-less forms are refused now (`https:/x`, `http:\\x`, `http:x`, measured), and so are my own values (userinfo, trailing newline, IPv6, 127.0.0.2, localhost, fragment `@`); but a value whose scheme Node reads after removing leading spaces/C0 or inner tab/newline passes (N1); same surface as F1, a residual of its class
- F2 arm.py::credential_why / endpoint_why: fit -- one credential test over env values and hello; the hello refusal names the reference, never the value; the gateway refusal prints the template (`absent` row); walked: every other Refuse text of endpoint_check prints a label, not a resolved value
- F3 seeded.py::endpoint_check: fit -- `or (None, None)` gone; hello URL in its own variable `url`, env keyed by the NAME, so an env NAME `hello` reaches the digest (the digest test kills the old code: red on b77dc66, measured)
- F4 seeded.py::endpoint_check: fit -- local_why takes the label; texts read `env <NAME> ...` and `hello ...`
- F5 forge/tests/test_seeded.py::GW / REFUSALS: fit -- `gw_test_other` in GW's unset with `GW_TEST_OTHER` setenv'd: T1 asserts it absent from the examinee env, so the case-sensitive child_env mutant fails on both OSes; the lowercase key row (`gw_test_secret` vs `GW_TEST_SECRET` in the shell) kills `k == row["key"]` on Windows (upper keys) and on Linux alike (traced: the mutant falls through to "no gateway answer", fragment "is in this shell" missing)
- F6 forge/tests/test_seeded.py (digest and timeout): fit_with_fixes -- the timeout row and the upstream comparison are in; a mutant dropping `sha` (or `limit`) from the digest still survives (N3)
- tests (Q5): fit_with_fixes -- 17 new rows (12 REFUSALS, 4 pass rows, 1 digest row), each with an expected-from line; no duplicate row; no new file; N3 survives; spec-silent values picked in the safe direction (port required, `HTTP://` refused, a query refused): a finding against the spec only, no builder fix; their rows cite "plan 4.6 T3 (R1)" though the source is t-9265 F1 (the trailing comment says so)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- arm.py now holds a second local-URL test beside chat_gateway.py::is_local ("The one local-URL test"), and arm.py's `import chat_gateway` is dead with a comment that says it reads is_local (N2)
- CODE QUALITY: fit_with_fixes -- dead import and lying comment (N2); no function over 60 lines or 3 nesting levels (local_why 8 lines, endpoint_check 27)
- one road (Q12): fit -- no model, provider or harness name added; the row stays data keyed by model id; `forge/tools/universality.py` printed `raises not judged: no base`
- factory node: fit -- not a factory node (`factory/` untouched)
- architecture / VARIETY: fit_with_fixes -- R1 (Python and Node read one host) is the touched invariant; producer local_why vs reader Node walked both ways (Spot-checks): N1 breaks it; an unknown value otherwise refuses before claim_dir, never a silent default
- seams: fit -- additive; endpoint_check placement and spec_for guard unchanged; committed arms.yaml rows (`http://127.0.0.1:{env:CHAT_GATEWAY_PORT|8787}`, `/api/hello`) still pass the new fullmatch
- hygiene: fit -- LF kept: CRLF count 0 in bc0d6bf and 58772c0 for all three files (python count, positive control 1)
- builder claims: local_why scheme-wide fullmatch -- true for a scheme at index 0 only (N1); credential_why the one test over env and hello -- true; endpoint_check prints the template -- true; red-before "10 failed on b77dc66" -- not reproduced: 11 on the dispatch's narrow set (N4); verification "486 passed" -- consistent (469 at b77dc66 per t-9265 + 17 new rows)
- class completeness: surface = the text Node's WHATWG URL parser reads as a scheme vs the text Python's SCHEME regex reads; walked: leading space, leading tab, leading NUL, tab inside the scheme, trailing newline, userinfo, fragment, IPv6, other loopback, localhost, leading-zero port, dot segments, case of scheme. Open: N1. Credential surface walked over every template field (env, hello; key and unset are names, not templates). Print surface walked over every Refuse text of endpoint_check and child_env.
- probe: none -- no mutation runner with `--root` in forge 2 (`ls forge/tools | grep -i -E "trim|mutat|probe"` printed only `trim.py`, the positive control); mutants traced against the rows instead

## Findings

N1 measure/tools/arm.py::local_why -- blocks: yes. The trigger `SCHEME.match(value)` reads the raw text; Node's URL parser first strips leading/trailing C0 controls and spaces and removes every tab, CR and LF. Inputs (measured, both sides):
- `" https://api.anthropic.com"` -> local_why None; `new URL(v + "/v1/messages")` -> `https://api.anthropic.com/v1/messages`
- `"\thttps://api.anthropic.com"` -> None; Node -> same host
- `"ht\ttps://api.anthropic.com"` -> None; Node -> same host
- (`"\x00https://..."` also None and read as https by Node; an OS env cannot hold NUL, a YAML row can.)
Scenario: a row `ANTHROPIC_BASE_URL: "{env:GW_URL}"` with a shell value carrying a leading space, or a quoted YAML literal with a tab, reaches the examinee unrefused; endpoint_check probes the separate hello template, passes, and the fingerprint carries a gateway digest while the examinee talks to another host -- t-9265 F1's scenario. Fix: compute the trigger on the WHATWG-preprocessed text (`probe = re.sub(r"[\t\n\r]", "", value).strip("".join(map(chr, range(33))))`; `if not SCHEME.match(probe): return None`) and keep the fullmatch on the raw value, so every such form refuses; one REFUSALS row per form (`" https://..."`, `"ht\ttps://..."`). The Anthropic SDK's own use of `new URL` on the base URL: estimate, not verified (t-9265 rested F1 on the same Node reading).

N2 measure/tools/arm.py (import line, local_why) -- blocks: no, fix before merge. `import chat_gateway  # same folder: is_local is the one local-URL test (R1)` is the module's only mention of chat_gateway (grep; same-shape positive control: seeded.py's import is used at endpoint_check). local_why became a URL regex, a second local-URL test; plan part 2 says arm.py reads `is_local` (readers table) and the frozen decision "`is_local` by a `\`/`@` character test beside `urlsplit`, not a URL regex". Fix, the choice is the Lead's: (a) keep the regex and drop the import, fix the comment, and amend the plan rows (the stricter test is the safe direction); or (b) local_why = N1's trigger + `chat_gateway.is_local(value)` + scheme `http` + port present, the regex dropped.

N3 forge/tests/test_seeded.py::test_endpoint_digest_follows_the_gateway_and_every_env_name -- blocks: no, fix before merge. The stub sends the constant `SHA`; a mutant digesting `[env, unset, up, limit]` (sha dropped) passes every row, as does one dropping `limit`. Plan section 9 ("a changed gateway or provider ends reuse"): the gateway's sha is the "changed gateway" half. Fix: let `gateway()` read sha (and timeout) per call like `upstream`, and add `!=` asserts to the same row.

N4 builder hand-back (red-before line) -- blocks: no. The claim "10 failed on b77dc66" does not reproduce: b77dc66's tree (git archive into scratchpad) with 58772c0's test file, the dispatch's narrow `-k`, gives `11 failed, 67 passed, 233 deselected`. The extra red is consistent with the diff (all 11 are new rows), so no code defect; the report line is wrong or from another selection. Fix: the next hand-back quotes the command with its output.

## Seam and class notes

- N1's fix belongs in local_why only; child_env and endpoint_check both call it, so one change covers env and hello.
- chat_gateway.py::is_local (gateway's own upstream and proxy choice) is read by Python itself, no Node reader: not a sibling of N1.
- N3 (EXAMS 10.3) should quote the refusal texts after N1-N2.

## Spot-checks

- Own refused values (DoD, at least 3), `python -B -c "import arm; arm.local_why('env X', v)"` in measure/tools: `http://127.0.0.1:8787@evil.example`, `http://127.0.0.1:8787\n`, `http://[::1]:8787`, `http://127.0.0.2:8787`, `http://localhost:8787`, `http://127.0.0.1:8787/v1#@evil`, `http://127.0.0.1:8787?x=1`, `https://api.anthropic.com` -> each the refusal text; positive pass controls `http://127.0.0.1:08787` and `http://127.0.0.1:8787/..//evil.example` -> None, and Node reads both with host 127.0.0.1 (no defect).
- Credential: CREDENTIAL is `re.I`, so `{env:anthropic_api_key}` in hello is refused too; endpoint_why runs at load_arms, before any resolve of hello.
- Print path: endpoint_check's three Refuse texts carry `row["key"]`, a label, or `row["hello"]`; child_env's carry a label; chat_gateway.hello prints nothing.
- Red-before: 11 failing rows on b77dc66 = digest row, 3 F2/F4 rows, 7 URL rows; the timeout row and the lowercase-key row pass on b77dc66 (coverage rows for code already right).

## Trail

- Read: dispatch; t-9265 verdict; `git diff bc0d6bf..58772c0`; arm.py ENV_REF/CREDENTIAL, resolve, env_why, child_env; seeded.py endpoint_check, spec_for; chat_gateway.py is_local, hello; test_seeded.py GW, gateway, T1, REFUSALS, test_refusals; measure/seeded/arms.yaml endpoint rows; plan part 2 section 4 and the decisions line.
- Empirics (tree 58772c0, `git status --porcelain` empty before and after): `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "endpoint or resolve or refus or local or credential or digest"` -> `78 passed, 233 deselected in 31.08s`, exit=0 (pytest's own code, output redirected to a file, no pipe).
- Red-before reproduction: `git archive b77dc66` into scratchpad/t-9268-1 plus `git show 58772c0:forge/tests/test_seeded.py`, same command -> `11 failed, 67 passed, 233 deselected in 49.92s`, exit=1; folder removed after.
- Node: `new URL(v + "/v1/messages").href` for `" https://api.anthropic.com"`, `"\thttps://..."`, `"ht\ttps://..."`, `"\u0000https://..."` -> `https://api.anthropic.com/v1/messages` each.
- `python -B forge/tools/universality.py` -> `raises not judged: no base`.

verdict: fit_with_fixes

# Critic t-9271: N2 gateway fix round 2 (t-9261, `git diff 96644ce..9de3b5f`)

Reviewed: commit 9de3b5f (measure/tools/arm.py, forge/tests/test_seeded.py; 31+ 17-) against verdict t-9268 (forge/specs/reviews/t-9261-gateway-n2-r2.md, N1-N4) and the Lead's ruling on N2 (W-357): chat_gateway.is_local is the one local test, no URL regex; local_why cleans the value as a WHATWG parser does and, when a scheme is present, requires nothing cleaned, literal `http://`, is_local, port 1-65535, empty query and fragment. Re-review because the builder ran on the Lead's own model. No blocker: the two findings below are fix-before-merge.

## Verdict lines

- N1 arm.py::local_why (scheme read before cleaning): fit -- the trigger now reads `SCHEME.match(cleaned)` with C0/space stripped at both ends and tab/CR/LF removed, and a scheme value passes only when `cleaned == value`. I measured 28 values on both sides (Spot-checks). Every value that Node resolves to a host other than 127.0.0.1 is refused. Every Unicode form that passes the Python trigger (NBSP, BOM, full-width scheme, NBSP inside the scheme, ideographic space, DEL) makes Node throw `ERR_INVALID_URL`, so no host is reached and the run fails loudly.
- N2 arm.py (second local test, dead import): fit -- `LOCAL_URL` is gone (grep below, with a positive control); local_why calls `chat_gateway.is_local(value)`, so the import is used and its comment is true. `SCHEME` stays as the trigger only ("if a scheme is present"), which is not a URL regex. The ruling's five conditions are all in `plain`, so it follows the ruling.
- N3 test_seeded.py::test_endpoint_digest_follows_the_gateway_and_every_env_name: fit -- the stub now reads every header per call. The row moves upstream, then sha, then timeout, and asserts 4 distinct digests. Traced: dropping `sha` makes seen[3] == seen[2]; dropping `limit` makes seen[4] == seen[3]; dropping `up` makes seen[2] == seen[0]. Each leaves 3 distinct digests, so the assert fails.
- N4 red-before line: fit -- the builder's "4 failed" reproduces exactly (git archive of 96644ce plus the test file of 9de3b5f, narrow -k: `4 failed, 79 passed`; the 4 are the leading-space, leading-tab, inner-tab and leading-\x01 rows).
- open finding (`http://127.0.0.1:8787/#`, `/?`): fit_with_fixes, blocks: no -- confirmed (F1 below). I measured Node on these values: host `127.0.0.1:8787`, path `/`, and the `/v1/messages` suffix goes into the hash or the query. R1 (one host) holds. The examinee's calls hit chat_gateway.py::Handler.do_POST with path `/` and get a 404, a loud failure, not a leak. Smallest fix: in F1.
- tests (Q5): fit_with_fixes -- 5 new REFUSALS rows, each with an expected-from line. Red-before 4 reproduced. The 5th row (`...:8787\n`) is green on 96644ce but it is the only row that kills dropping `cleaned == value` (traced: urlsplit drops the `\n` itself, so without the clause the value passes). No duplicate row, no new file, no subprocess per row added. The query/fragment clause has no row (F1).
- DUPLICATION AND CONSISTENCY: fit -- one local-host test (is_local). local_why's own `urlsplit` reads only port, query and fragment, which is_local does not expose, so it is not a second host test. Grepped `LOCAL_URL|C0_SPACE|SCHEME` over measure, forge/tools and forge/tests: only arm.py:237-246 (C0_SPACE and SCHEME hits are the positive control of the same grep). Checked the refusal-text builder, path resolver and tokenizer: nothing new.
- CODE QUALITY: fit_with_fixes -- local_why is 18 lines at nesting depth 2; no dead branch; `parts` is read. The refusal text claims more than the body checks (F2).
- one road (Q12): fit -- no model, provider, harness or language name added; the endpoints row stays data keyed by model id.
- factory node: fit -- not a factory node (`factory/` untouched).
- architecture / VARIETY: fit -- R1 (Python and Node read one host) is the touched invariant, named in the diff (arm.py import comment `(R1, W-357)`; the commit message names "one local-URL test (is_local)" but not the key R1). I walked producer local_why against reader Node `new URL(base + "/v1/messages")` both ways (Spot-checks), with positive controls `http://127.0.0.1:8787` (passes, Node host local) and `https://api.anthropic.com` (refused, Node host remote). An unknown value refuses with a named label before claim_dir: no silent default.
- seams: fit -- the local_why signature is unchanged; seeded.py and chat_gateway.py are untouched. The test helper `gateway(omit, upstream)` became `gateway(omit, said)`, and all 3 callers in the file are updated (test_seeded.py:417, 555, 576). No other file imports it (grep `test_seeded import`: empty; the positive control `upstream=` grep hits test_chat_gateway.py's own `serve`).
- hygiene: fit -- LF kept: CRLF count 0 in both files at 9de3b5f, and 0 in r2.md, the LF control.
- builder claims: red-before 4 -- reproduced. 491 passed -- consistent: t-9268 recorded 486 at 58772c0, plus 5 new rows. Not re-run: that is the 2-file DoD run, outside a critic's cheap control. My narrow run gave 83 = t-9268's 78 + 5. "4 mutants killed" -- the mutant list was not attached. By trace, these four die: the trigger on raw `value` (killed by the 4 cleaned rows), dropping `cleaned == value` (the `\n` row), dropping `startswith("http://")` (the `HTTP://` row), and dropping the port range (`:0`). A fifth, dropping `not parts.query and not parts.fragment`, survives (F1).
- class completeness: the surface is the text Node's WHATWG parser reads as scheme, host and suffix, against the text local_why tests. Walked: magnitude (port 0, 1, 65535, 65536, `+8787`, double port, full-width port); encoding (NBSP, BOM, U+3000, full-width scheme letters and host digits, full-width `#` and `/`, percent-encoded host, hex host, trailing-dot host); nesting and brackets (`[127.0.0.1]`, `evil.example[127.0.0.1]`); empty or broken (three slashes, empty `?`, empty `#`, `?#`, inner space, inner C0, DEL, `\x1f`). Open: F1 and F2. Sibling chat_gateway.py::serve_refusal reads `is_local` for an upstream that Python itself fetches, with no Node reader, so it is not part of this surface (as in t-9268).
- probe: none -- forge 2 has no mutation runner with `--root` (`ls forge/tools | grep -i -E "trim|mutat|probe"` printed only `trim.py`, the positive control). I traced the mutants against the rows instead (builder claims line).

## Findings

F1 measure/tools/arm.py::local_why and forge/tests/test_seeded.py::REFUSALS -- blocks: no, fix before merge. Input `http://127.0.0.1:8787/#` gives local_why None, and so do `/?`, `:8787#` and `:8787?#` (measured). urlsplit reports an empty query and fragment for a bare `?` or `#`. Node reads `http://127.0.0.1:8787/#/v1/messages` as host 127.0.0.1:8787, path `/`, hash `#/v1/messages`. The examinee then gets a 404 on every call, while endpoint_check passes because it probes the separate hello URL. The refusal text says "no ... query, fragment", and the ruling's intent is a plain base URL. No row covers the clause either: dropping `and not parts.query and not parts.fragment` passes all 83 rows (traced: no URL row holds `?` or `#`; the hello row with `?t=` is refused earlier by credential_why). Smallest fix:
- replace `not parts.query and not parts.fragment` with `"?" not in value and "#" not in value`. This is a character test of is_local's own kind, no regex.
- add `"http://127.0.0.1:8787/?"` and `"http://127.0.0.1:8787/#"` to the t-9268 REFUSALS tuple (both red on 9de3b5f, so they give the red-before).
Not blocking because the host stays local (R1 holds) and the failure is loud: it is the same class as the already-allowed `[path]` row `http://127.0.0.1:8787/v1`, which Node sends to `/v1/v1/messages`, also a 404.

F2 measure/tools/arm.py::local_why (refusal text) -- blocks: no, fix before merge. The text says `no \`, `@`, query, fragment, space or control`. The body refuses space and control only at the ends, and tab/CR/LF anywhere. Measured: `http://127.0.0.1:8787/a b` and `http://127.0.0.1:8787/a\x01b` both give None (Node percent-encodes them into the path; host local, so this is no leak). A sentence that claims more than the body checks is a finding. Fix: word the text to the body, e.g. `(http://127.0.0.1:<port>[/path]; no \`, `@`, `?`, `#`, leading or trailing space or control, tab or newline)`, after F1. Its row fragment `not an http URL on 127.0.0.1` stays valid.

## Seam and class notes

- F1 and F2 both sit in local_why. One edit covers env values and hello, because child_env and endpoint_check both call it.
- Pre-existing, outside this diff: since t-9265 F1 any env value of the form `word:rest` (for example `ab:cd`) is refused as a scheme value. That is loud and fail-closed, and the committed rows hold only URLs and `gateway-local`. Noted for the Lead; not a finding of this round.

## Spot-checks

- Own bypass values (DoD, at least 3), run through `arm.local_why("env X", v)` (Python 3.12.10) and through Node v26.13.0 `new URL(v + "/v1/messages")` (scratchpad t-9271-1, probe_py.py and probe_node.js). Format: value -> Python / Node.
  - ` https://api.anthropic.com` -> PASS / THROWS ERR_INVALID_URL
  - `﻿https://...` (BOM) -> PASS / THROWS
  - full-width `ｈｔｔｐｓ://...` -> PASS / THROWS
  - `ht tps://...` -> PASS / THROWS
  - `　https://...` -> PASS / THROWS
  - `\x7fhttps://...` -> PASS / THROWS
  - `\x1fhttps://...` -> refused / host api.anthropic.com (the cleaning catches the last C0)
  - `http://１２７.0.0.1:8787` -> refused / host 127.0.0.1 (safe direction)
  - `http://%31%32%37.0.0.1:8787` -> refused / host 127.0.0.1 (safe)
  - `http://127.0.0.1:8787＃@evil.example` -> refused / host evil.example (is_local's `@` test holds)
  - `http://0x7f.0.0.1:8787`, `http://127.0.0.1.:8787`, `http:///127.0.0.1:8787` -> refused / host 127.0.0.1 (safe)
  - `http://127.0.0.1:８７８７`, `:8787:9999`, `:+8787`, `:8787　`, `:8787／evil.example` -> refused / THROWS
  - `http://evil.example[127.0.0.1]:8787`, `http://[127.0.0.1]:8787` -> refused
  - `/a b`, `/a\x01b` -> PASS / host 127.0.0.1, path percent-encoded (F2)
  - `/#`, `/?`, `#`, `?#` -> PASS / host 127.0.0.1, path `/` (F1)
  - controls: `http://127.0.0.1:8787`, `/v1`, `:1`, `:65535` -> PASS; `https://api.anthropic.com` -> refused / host api.anthropic.com
- Not one value is accepted by Python while Node reads a host other than 127.0.0.1. Reason: with `cleaned == value`, Python's urlsplit does no pre-cleaning of its own, and Python 3.12's port check (ASCII digits only) plus `hostname == "127.0.0.1"` pin the netloc to `127.0.0.1:<digits>`.
- Gateway on a wrong path: chat_gateway.py::Handler.do_POST raises `Fail(404, ...)` when `self.path.split("?")[0]` is not `/v1/messages` (read).

## Trail

- Read: dispatch n2-r3-critic-task.txt; builder dispatch n2-fix2-task.txt (edges name query and fragment); critic.md; r2.md; `git diff 96644ce..9de3b5f` and the commit message; arm.py child_env, local_why; seeded.py endpoint_check (lines around the digest return); chat_gateway.py is_local, do_POST, serve_refusal; test_seeded.py gateway, REFUSALS, test_local_why_lets_these_pass, digest row, test_refusals; arms.yaml endpoints rows; plan draft-2 local_why line.
- Empirics, tree 9de3b5f, `git status --porcelain` empty: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "endpoint or resolve or refus or local or credential or digest"`, output redirected to a file, no pipe -> `83 passed, 233 deselected in 53.71s`, exit=0.
- Red-before: `git archive 96644ce` into scratchpad/t-9271-2 plus `git show 9de3b5f:forge/tests/test_seeded.py`, same command -> `4 failed, 79 passed, 233 deselected in 61.50s`, exit=1 (FAILED change53-56, the four cleaned-scheme rows). Folder removed afterwards.
- Bypass probe: `python -B -I probe_py.py <wt>/measure/tools values.json` exit 0; `node probe_node.js values.json` exit 0 (output summarised in Spot-checks).
- CRLF: `git show 9de3b5f:<f>` count of `\r\n`: arm.py 0, test_seeded.py 0.

# Critic t-9256: plan gate re-review of draft t-9249 r1 (Savant gateway), commit 67c549a

verdict: fit_with_fixes -- 0 blocking findings; F1 (blocks) and F2-F13 of t-9253 fixed; 7 non-blocking fixes R1-R7 for the same round
probe: none -- plan gate, no new behaviour in a tree
Base: draft branch merge-base 609aa029, origin/main ee3f4be (reproduced; the draft's base line holds).

## Verdict lines

t-9253 findings:
- F1: fit -- one road for the key (one PowerShell call, key read from the User scope into the gateway process only, 6 L1), seeded.py refuses while an `unset` name is in its own env (4.2), judge env untouched (2.2), T3 row, M13. Measured with a dummy variable (Spot-checks): the started child inherits `$env:` of the same call, survives the call's end, and the next tool call lacks the variable.
- F2: fit -- 3.2 media type and Host check before any route, 403, no upstream call; routes row (text/plain, Host `localhost`, stop as text/plain).
- F3: fit -- 3.3 "no text block -> no user message"; second-turn row carries a tool_result-only turn.
- F4: fit_with_fixes -- one helper `is_local` read by serve, proxy bypass and `local_why`; a parser-differential neighbour passes it (R1).
- F5: fit -- hello answers `X-Gateway-Upstream`, `X-Gateway-Timeout`; digest over env, unset, sha, upstream, timeout (4.2); hello row checks both.
- F6: fit -- T1 sets GW_TEST_SECRET after the run (C6, below); the naming of "that spec" is R4.
- F7: fit -- T4 = three rows of `test_spec_refusals_from_collect_and_launch` (test_score.py, same two doors, read); owns and reader line changed.
- F8: fit -- one module world, timeout 1, in-process `main(argv)`, about 3 s of sleeps, 10 s budget.
- F9: fit -- `--session-header NAME`; L1 passes the harness's header name; code names none.
- F10: fit_with_fixes -- J1 named; its function list is stale against J1 r2 (R3).
- F11: fit -- reader line for seeded.py score added; base line present and reproduced.
- F12: fit_with_fixes -- the head is named in 1.1, L2, 5 and result.md with the old-head note; M12's composition is stale (R3).
- F13: fit -- `<report>` = positive's folder, all's result.md points there; Chat-form premises and `reasoning` on the canary list (M10, M11, L1 3).

C6: fit -- T1's arm.py layer proves `unset` both ways: the direct `child_env(spec)` assertion and the real `arm.py launch` subprocess (which inherits GW_TEST_SECRET from the test process) each kill the mutant "child_env ignores unset". The run layer needs no GW_TEST_SECRET: T3 proves seeded.py never runs with an `unset` name in its env, and T1's "every version and judge call gets env None" proves the judge and version calls only inherit that env; together the chain is closed. One gap in the wording: R4.

Plan sections:
- 1 scope, variety, invariants, facts: fit_with_fixes -- R3 (M12)
- 2 decisions: fit
- 3 N1: fit_with_fixes -- R1, R2
- 4 N2: fit_with_fixes -- R1, R3, R4, R5, R6
- 5 N3: fit
- 6 Lead steps: fit_with_fixes -- R7
- 7 readers: fit
- 8 forks: fit -- Q1-Q5 and the six rulings applied, none reopened (W-355 rulings found in 1.1, 2.2, 4.2, L1, L2)
- 9 small choices: fit_with_fixes -- R6

DoD questions:
- 67c549a fixes F1 and F2-F13: yes (F4, F10, F12 with the residuals R1, R3)
- a builder applies N1-N3 with no question: yes after R4 and R5 (two test rows whose door or object is unnamed); neither stops a builder
- adds nothing that breaks the brief: yes -- the judge's env stays untouched (brief fact 6), the env holds the base URL and a dummy token only (item 3), no temperature (item 1); R6 is an operating consequence, not a break
- key never in a file, log, URL, redirect or the judge's environment: yes by design; gateway.err (new in r1) is a file carrier with one uncovered path (R2)
- size: 39880 bytes, Cyrillic 0 (python count, reproduced); R1-R7 add text, so the designer trims (the r1 revision list or section 10) or returns `decomposable:`

Mandatory lines:
- one road: fit -- one resolver `arm.resolve`, one hello, one `is_local`, env only through `run_cmd`, endpoints a data row by model id with default "no row = today"; no project or model name in code; L-130 is its own node
- factory node: n/a -- `factory/` untouched (draft header)
- DUPLICATION AND CONSISTENCY: none found -- grepped `ENV_REF|def resolve` over forge and measure (seeded.py:971 goes, per 4.2), `127\.0\.0\.1|localhost` over forge/tools, forge/hooks, measure/tools (0; control `subprocess` 2 files), `passw|secret|credential` (secret_scan.py reads factory/data/secret-patterns.yaml: value patterns in files, not env-name references; env_why's name rule is another carrier, no reuse owed)
- CODE QUALITY: none found at plan level -- functions named and small
- VARIETY: fit -- an unknown endpoints field, an unresolved template, a non-local URL, an unknown upstream form are refusals or 502 -> `unmeasured`; no silent default, no hand-off
- role judgment in code: none -- canary pass stays the Lead's (P27)
- Tests (Q5): fit_with_fixes -- R4, R5; R1 and R2 add one row each
- class completeness: walked the key's carriers (files, gateway.jsonl, gateway.out, gateway.err, stdout, URL, reply, examinee, judge, version, driver run_exam.py, a persistent shell) and the local-URL parse across Python and Node (userinfo, backslash, fragment, short IPv4, IPv6, case); neighbours: every L1-L3 command, every T1-T7 row against a mutant

## Findings

R1 (non-blocking, fix this round; 3.1 `is_local`, 4.1 `local_why`, 1.5, T3, 3.8 serve refusals). Surface: URL authority parsing by two parsers. `urlsplit(url).hostname == "127.0.0.1"` passes `http://evil.example\@127.0.0.1:8787/` (Python 3.12: hostname 127.0.0.1), while Node's WHATWG URL reads host `evil.example`, path `/@127.0.0.1:8787/` (measured, Trail). In ANTHROPIC_BASE_URL the examinee then talks to a foreign host while every check says local. Neighbours walked: `127.0.0.1@evil` (refused, consistent), `#@` (consistent), `127.1`, `[::1]` (refused by Python: safe direction). Fix: `is_local` also requires no `\` and no `@` in the URL (or a full match of `http(s)://127.0.0.1[:port][/path]` without those characters); one value added to T3 and to the serve refusals row.

R2 (non-blocking; 3.5, 3.6, L1). Since r1 stderr is a file (`gateway.err`). socketserver's default `handle_error` prints a traceback to stderr, and http.client puts the header value in its error text: `ValueError Invalid header value b'Bearer DUMMYKEY\r\n'` (measured with a dummy value). 3.5 names timeout, connection failure and 3xx, not ValueError. Today's trigger (a key with CR/LF) is ruled out by the probe's 200 (urllib applies the same check), so this is a hardening of an edge, not a live leak. Fix: `serve` refuses a key holding whitespace or a control character (exit 2, the name only); the server's `handle_error` writes the exception class to the log only; `log_message` silenced; one serve-refusal row (key `a\nb` -> 2, stderr holds neither part).

R3 (non-blocking; M12, 4 header). J1 r2 (t-9251 at 98ca24e) computes `HEAD_DIGEST` over JUDGE_HEAD, INTACT_PREAMBLE, CATCH_PREFIX, ITEM_LINE and OUTPUT_FRAME (t-9251 seeded.py, the HEAD_DIGEST line), not "JUDGE_HEAD + INTACT_PREAMBLE"; J1's hunks also touch `uniform`, `judge_prompt`, `reusable`. N2 touches none of them, so disjointness holds. Fix: M12 and the sibling list as measured; N2 leaves `reusable` alone (the fingerprint `endpoint` reaches it through the dry-run probe's fingerprint, seeded.py `arm_rows`).

R4 (non-blocking; T1, C6). "child_env of that spec" leaves the object open. If the builder builds a spec by hand, the mutant "spec_for writes `unset: []`" survives: read_spec's "come together" rule accepts an empty list, T3 checks the row not the spec, T4 checks read_spec. Fix: "child_env of the launch.json the run wrote", and the `arm.py launch` subprocess runs that file with the command switched to fixture mode `env`.

R5 (non-blocking; T5). Through `seeded.py run` the value is resolved first by endpoint_check (4.2: "does not resolve") and the run is refused before launch, so T5 cannot reach arm.py's `unmeasured: env ... does not resolve` that way. Fix: name the door, `arm.main(["launch", ...])` on a spec whose env holds `{env:GW_UNSET_Y}`, recording run_cmd sees only the version call.

R6 (non-blocking; 4.3, 9, N3 text). The row's `unset` holds ANTHROPIC_API_KEY, so 4.2's refusal also stops every endpoint run from a shell that holds ANTHROPIC_API_KEY, which is the judge's credential if Claude Code is ever authenticated by API key. Measured now: absent from this worker's process and from User and Machine scope. The ruling stands; fix: 9 and 10.3 say this in one sentence (the refusal names it; drop the name from `unset` or move the judge to another login before such a run, the Lead's call).

R7 (non-blocking; 3.1, 6 L1 step 1). (a) 3.1 does not say which stream carries serve's exit-2 line; L1 reads only gateway.err. Fix: "to stderr" in 3.1. (b) Start-Process resolves the relative `measure/tools/chat_gateway.py` and `<report>` against the call's PowerShell location (measured: the child's cwd was the Set-Location folder, not the parent's cwd); the Lead's tool calls start in the main checkout, which can be behind origin, so the gateway file and its sha could be main checkout's. Fix: `-WorkingDirectory <worktree>` in the L1 call (Part B step 6's driver command has the same form: report it, not this node's zone).

## Seam and class notes
- N2's arms.yaml row and test values: the pre-commit secret scan's `key-assignment` row matches `api_key = "<16+ chars>"`; test keys stay short or out of that form (checked: `"x-api-key": "OWNER-T2"` does not match).
- A persistent Lead shell (unknown) fails closed: the key stays in it, seeded.py refuses with the name. That is why the refusal, not the "fresh child" estimate, carries F1.
- `reusable` sees `endpoint` because the dry-run spec carries it (spec_for has no dry flag; arm.py launch fingerprints before the dry return, arm.py `launch`).

## Spot-checks (facts M1-M13)
- M1: chat.json has no `temperature` (grep count 0; control: one `model`); "got 200" is the brief's fact, no output kept (M2).
- M2: scratchpad/savant holds brief.md, chat.json, msg.json, probe.py, sniff.py, sniff.log, tree: no probe output. Confirmed.
- M3: the raw.txt is under `C:/QAFactory/forge2-copies/seeded/forge-roles/all/20261202T074009182748/...-builder.T1-bare-61/out/` (the draft's `...` hides `forge-roles`); keys num_turns, usage, session_id, modelUsage with canonicalModel, provider firstParty, both cacheCreationEphemeral fields; no tool-call list (only `tool_schema_build_detail`). Confirmed.
- M4: sniff.log anthropic-beta holds `oauth-2025-04-20`; X-Claude-Code-Session-Id in 6 POSTs; Content-Type and Host present as names; every POST model `subq-savant-latest`. Confirmed.
- M5: arm.py `fingerprint` 7 fields, `compare` over the union. Confirmed.
- M6: `spec_for` one builder for `command` and `judge_command`; `run` gives every row one model. Confirmed.
- M7: size_ratchet docstring "exit 1 ... a mechanism item with no complete row ... that is new"; MECH holds `measure/tools/*.py`; ratchets.py ROOTS hold measure/tools; budgets.json crap_limit 20. Confirmed.
- M8: refs.py CODE_DIRS holds measure/tools/; `### C0-4 The one arm launcher` in the part-2 spec. Confirmed.
- M9: t-9249 EXAMS.md `## 10. Not found`; main 10.1, 10.2, `#### 10.3 Not found`. Confirmed.
- M10, M11: estimates and the Lead's docs read; no carrier to check (M11 is the Lead's statement).
- M12: stale (R3).
- M13: SAVANT_API_KEY in User scope True, Machine False, this process False (presence only, no value read). Confirmed.
- F1 road (dummy `GW9256_DUMMY`, Bash tool -> powershell.exe, not the Lead's PowerShell tool): `-WindowStyle Hidden` with both redirects accepted; child printed `start var=True`, then `alive after 6 s` after the call had returned; the next call: `False`.
- REPEAT_MIN 2 (seeded.py), so L1's `--repeat 2` passes; `family_names` opus, sonnet, haiku, fable do not refuse `subq-savant-1.4`.

## Trail
- Read whole: draft 67c549a, review t-9253, brief, sniff.py, probe.py, chat.json.
- Read in part: arm.py run_cmd, harness_version, fingerprint, compare, session, launch, read_spec; seeded.py run_model, LAUNCH, spec_for, call_arm, run_check, reusable, reuse, arm_rows, projects_dir, run; test_score.py spec-refusal table; test_seeded.py fake_cmd, SESSIONS rows; fixtures/harness.py; EXAMS.md Part B steps 1-10; secret-patterns.yaml rows.
- Commands: `git diff 8684cd0 67c549a --stat` -> 1 file, 170+/144-; `wc -c` -> 39880; `git merge-base 67c549a ee3f4be` -> 609aa029; `git -C t-9251 diff -U0 ee3f4be HEAD -- measure/tools/seeded.py` hunk heads (J1 r2); env presence checks (booleans only); dummy Start-Process inheritance and cwd runs (scratchpad/t-9256-1); `node urls.js` -> `node hostname: evil.example path: /@127.0.0.1:8787/`; `python -I urls.py` -> `python hostname: 127.0.0.1`; http.client putheader with a dummy -> `ValueError Invalid header value b'Bearer DUMMYKEY\r\n'`.
- No live API call; no key value read.

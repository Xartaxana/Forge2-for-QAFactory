# Draft t-9249, part 2 of 2: N2, N3, Lead steps, readers, forks, trail (L-133, W-355 (2))

Note of 22.12.2026, L-133: streaming upstream, retries and returned reasoning replaced this draft's text (`stream: false`, reasoning dropped, no retries, Q4 decided (a)); the code is measure/tools/chat_gateway.py.

Part 1, `forge/specs/20261203-savant-gateway-draft.md`, holds the revision block, sections 1-3 (scope, invariants, facts M1-M13, decisions, N1) that this part cites by number; sections 7-10 here cover both parts.

## 4. N2 -- launcher, data, tests

owns: measure/tools/arm.py, measure/tools/seeded.py, measure/seeded/arms.yaml, measure/seeded/forge/sets.yaml, forge/tests/test_seeded.py, forge/tests/test_score.py, forge/tests/fixtures/harness.py
designer: forge/specs/20261203-savant-gateway-draft.md and forge/specs/20261203-savant-gateway-draft-2.md (once accepted). After N1 merges (imports `hello`, `is_local`). Siblings, the second to merge rebases: L-124 (seeded.py `fresh`, `attempt`, tree paths); J1 t-9251 at bf43c7d (seeded.py `import inspect`, the M12 parts, uniform, judge_prompt, ask_judge, marks_of, second_look, UNSURE_TWICE, judge, judge_critic, verdicts_for, score_rows, keyed, reusable, outcomes; test_seeded.py). N2 changes ALWAYS, LAUNCH/LAUNCH_TYPES, load_arms, Exam, spec_for, projects_dir, run, new endpoint_check: none shared (ALWAYS, spec_for, run read equal in both trees); N2 leaves `reusable` alone (`endpoint` reaches it through the dry-run probe's fingerprint, seeded.py `arm_rows`) and every reader part (M12); `fake_cmd(argv, cwd, env=None)` keeps J1's monkeypatch valid.

### 4.1 arm.py
- `ENV_REF = re.compile(r"\{env:([A-Za-z_][A-Za-z0-9_]*)(?:\|([^}]*))?\}")`; `resolve(template)` -> str or None: None when a referenced name is unset or empty and its default absent or empty, or a `{`/`}` remains; else each reference -> the env value, or `os.path.expanduser(default)`. Today's `projects_dir` semantics for `|default`.
- `env_why(env, unset)` -> None or a refusal tail: env a non-empty dict NAME -> str (NAME `[A-Za-z_][A-Za-z0-9_]*`); a referenced name matching `(?i)key|token|secret|passw|credential|auth` -> "env <NAME>: {env:<ref>} names a credential; the key goes to the gateway only"; unset a list of NAMEs.
- `local_why(name, value)`: a value holding `://` must be scheme `http` and `chat_gateway.is_local`, else "env <NAME> is not an http URL on 127.0.0.1 (no `\` or `@`)", value not printed. arm.py imports chat_gateway (same folder).
- `endpoint_why(row)` (seeded.py's load): fields exactly env, unset, key, hello, all required ("missing field X", "unknown field X"); hello a str; key a NAME in unset, else "key <NAME> is not in unset"; env_why.
- Spec: optional `env`, `unset`, `endpoint` (no `key`: seeded.py reads it); read_spec refuses (`spec <path>: <why>`): "env, unset and endpoint come together" unless all or none; "endpoint is not 64 lowercase hex"; env_why's tail.
- `child_env(spec)` -> (None, None) without env; else each value resolved (None -> "env <NAME> does not resolve") and local_why'd; result = `os.environ` copied, minus keys equal case-insensitively to an `unset` name, plus the resolved values.
- `launch`: harness unknown -> as today; child_env's why -> `unmeasured: <why>`, no session, no `start` (collect: "no harness session"); else `session(spec, task, out, env)`.
- `run_cmd(argv, cwd, env=None)` passes `env` to subprocess.run (None = parent env: version, judge).
- `fingerprint` adds `"endpoint"` only when the spec has one. Docstring: spec env, unset, endpoint; run_cmd's env.

### 4.2 seeded.py
- `LAUNCH` gains optional `endpoints`, `LAUNCH_TYPES["endpoints"] = dict`; load_arms runs `arm.endpoint_why` per row: `measure/seeded/arms.yaml launch endpoints <id>: <why>`.
- `projects_dir` resolves through `arm.resolve`; its private ENV_REF goes.
- `endpoint_check(doc, model)` -> None without a row; else in order: the row's `key` in os.environ (case-insensitive) -> Refuse `endpoint <model>: <KEY> is in this shell; run seeded.py from a shell without it` (decided by the Lead (W-355), R6: only the key; other `unset` names are stripped from the examinee by child_env and stay with the judge); hello and env values resolved (else `endpoint <model>: <NAME> does not resolve`) and local_why'd; `chat_gateway.hello(url, 5)` gives 200, 64-hex sha, non-empty upstream and timeout, else `endpoint <model>: no gateway answer at <url> (<status, missing header or error class>)`; returns sha256 of `json.dumps([env, unset, sha, upstream, timeout], sort_keys=True)` (`key` is in `unset`).
- `run`: `ex.endpoint = endpoint_check(doc, model)` after `preflight`, before `claim_dir`; `Exam.endpoint = None` at class level.
- `spec_for`: `command_key == "command"` and a row: Refuse `endpoint <model> not checked` when `ex.endpoint` is None; else `spec.update(env=row["env"], unset=row["unset"], endpoint=ex.endpoint)`. Never on `judge_command` specs.
- `ALWAYS` gains `forge/tests/test_chat_gateway.py`.

### 4.3 arms.yaml
`launch.endpoints`, two equal rows `subq-savant-1.4` and `subq-savant-latest`:
`{"env": {"ANTHROPIC_BASE_URL": "http://127.0.0.1:{env:CHAT_GATEWAY_PORT|8787}", "ANTHROPIC_AUTH_TOKEN": "gateway-local"}, "unset": ["SAVANT_API_KEY", "ANTHROPIC_API_KEY"], "key": "SAVANT_API_KEY", "hello": "http://127.0.0.1:{env:CHAT_GATEWAY_PORT|8787}/api/hello"}`
`note` gains: endpoints = model id -> examinee env (templates resolved at launch by arm.py), never the judge; `key` refused in seeded.py's shell; EXAMS 10.3.

### 4.4 sets.yaml
`"canary": {"folders": ["builder"], "tasks": ["builder/T1"]}` (builder/T1 is in `positive`). No steps (by-step reads `none`).

### 4.5 fixtures/harness.py
Mode `env`: result = json.dumps of `ANTHROPIC_BASE_URL`, `ANTHROPIC_AUTH_TOKEN`, `GW_TEST_SECRET` from os.environ (None when absent); usage as other modes.

### 4.6 Tests (test_seeded.py unless named; hello stub: ThreadingHTTPServer on 127.0.0.1:0 in a thread, 200 with fixed 64-hex X-Gateway-Sha, X-Gateway-Upstream, X-Gateway-Timeout)
test: T1 env reaches the examinee only: endpoints row for MODEL (env from `{env:GW_PORT|1}`, unset [`GW_TEST_SECRET`, `GW_TEST_OTHER`], key `GW_TEST_SECRET`), the stub, GW_TEST_OTHER monkeypatch.setenv'd, a recording run_cmd through arm_in_process -> the run is not refused (R6); the examinee env holds the resolved URL and token and no GW_TEST_OTHER; every version and judge call gets env None; launch.json holds the template and both unset names. Then GW_TEST_SECRET set by monkeypatch.setenv (C6): child_env of the launch.json the run wrote lacks it; a real `arm.py launch` subprocess runs that file with the command switched to fixture mode `env` and prints the resolved values and None for GW_TEST_SECRET (R4).
test: T2 fingerprint: no endpoint -> exactly today's 7 keys (asserted); with one, `endpoint` added; compare of two differing only there -> `endpoint`.
test: T3 refusals (REFUSALS rows, run refused, no result folder): `{env:SAVANT_API_KEY}` -> "names a credential"; ANTHROPIC_BASE_URL `https://api.anthropic.com`, `http://127.0.0.1@evil.example/` and `http://evil.example\@127.0.0.1:8787/` -> "not an http URL on 127.0.0.1"; GW_TEST_SECRET monkeypatch.setenv'd as the row's `key` -> "GW_TEST_SECRET is in this shell"; `key` not in `unset` -> "is not in unset"; hello `{env:GW_UNSET_X}` -> "does not resolve"; closed port, a stub without X-Gateway-Sha, one without X-Gateway-Upstream -> "no gateway answer"; unknown field -> "unknown field"; `endpoints: []` -> "field endpoints must be a dict".
test: T4 (test_score.py) three rows of `test_spec_refusals_from_collect_and_launch` (collect and launch --dry-run): env without endpoint -> "env, unset and endpoint come together"; endpoint `abc` -> "endpoint is not 64 lowercase hex"; a credential reference -> "names a credential".
test: T5 door `arm.main(["launch", "--task", T, "--spec", S, "--out", O])` (seeded.py run refuses earlier, 4.2) on a spec whose env holds `{env:GW_UNSET_Y}` -> `unmeasured: env ANTHROPIC_BASE_URL does not resolve`, run.json without `start`; the recording run_cmd sees only the version call (R5).
test: T6 resolve table: set / unset with default / `{env:A}` unset -> None / `{env:A|}` unset -> None / no closing brace -> None; SESSIONS rows green unchanged.
test: T7 data: committed arms.yaml loads with both rows; task_ids(ROOT, "canary") == ["builder/T1"], a subset of positive; test_tree_per_arm's list carries test_chat_gateway.py.

DoD: `python -B -m pytest forge/tests/test_seeded.py forge/tests/test_score.py -q -p no:cacheprovider` green; Grep `subprocess` in seeded.py and arm.py: no new call site; refs.py green. Hand-back: run output; L-124 and J1 overlap.

## 5. N3 -- EXAMS.md 10.3

owns: measure/seeded/EXAMS.md. From main with G1, J1, N1, N2 merged (M9).
- Section 10 opening names 10.3. New `#### 10.3 Another model behind the same harness (chat gateway)`: when (an OpenAI-compatible API; Claude Code stays the harness); the code (2.1-2.5 briefly); seeded.py refuses only while the row's `key` is in its shell, ANTHROPIC_API_KEY and the other `unset` names are stripped from the examinee and stay with the judge (R6); L1-L3 with commands and checks; result.md adds: gateway sha and upstream, the `<report>` path (positive's; all's result.md points to it), dropped keys, images_dropped, served id, modelUsage `contextWindow`/`maxOutputTokens` for an unknown id, the canary's M10-M11 answers, the judge head (the score rows' `head`, J1), and that the 02.12.2026 participants were judged under the old head, a note the comparison carries.
- Part B step 6's driver command (`Start-Process ... run_exam.py ...`) gains `-WorkingDirectory <task worktree>`, the L1 form (R7, fix the class: relative paths otherwise resolve against the calling shell's location).
- `#### 10.3 Not found` becomes `#### 10.4 Not found`, text unchanged. No Cyrillic; keys, never line numbers.
DoD: Grep `^#### 10\.` lists 10.1-10.4 in order; Grep `-WorkingDirectory` 2 hits (step 6, 10.3 L1); refs.py green; the critic reads the commands against N1 and N2 as merged.

## 6. Lead steps (written into 10.3 by N3; run after N3)

L1 canary, before any exam step:
1. A worktree from main with J1 merged (Part B step 1); `<report>` = positive's report folder (`positive-<yyyymmdd>`, Part B step 10), created now. ONE PowerShell call puts the key into the gateway process only (decided by the Lead (W-355)): `$env:SAVANT_API_KEY = [Environment]::GetEnvironmentVariable('SAVANT_API_KEY','User'); Start-Process -WindowStyle Hidden -WorkingDirectory <task worktree> -FilePath python -ArgumentList '-B','measure/tools/chat_gateway.py','serve','--port','8787','--upstream','https://api.subq.ai/v1','--key-env','SAVANT_API_KEY','--session-header','X-Claude-Code-Session-Id','--log','<report>/gateway.jsonl' -RedirectStandardOutput <report>/gateway.out -RedirectStandardError <report>/gateway.err` (`<report>` absolute; `-WorkingDirectory` makes the gateway file and its sha the worktree's, R7). The next tool call is a fresh child without the key (`estimate, not verified`; seeded.py's refusal (4.2) and the canary confirm it). Then `python -B measure/tools/chat_gateway.py ready --port 8787`; on `not ready` read gateway.err. Another port: `CHAT_GATEWAY_PORT` for seeded.py, the same `--port`.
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
| EXAMS.md | itself (10.3 heading, C2; Part B step 6, R7) | N3 |

Blind-spot Grep (critic.md readers line), `arm\.py|arms\.yaml|seeded\.py|sets\.yaml|EXAMS\.md|chat_gateway|measure/tools`, case-insensitive: forge/tools 5 (journal.py 1 comment, unchanged; ratchets.py ROOTS; refs.py CODE_DIRS; size_ratchet.py 2 MECH/PRODUCT: answered), forge/hooks 0, factory 0, .claude 0. My `run_cmd` count 11 (brief 2, review 1, test_seeded 4, arm.py 4) vs the Lead's 9 (other scope; code hits answered).
Base: 609aa02 is origin/main: no (main ee3f4be); `git diff --stat 609aa02 ee3f4be` over measure/tools, arms.yaml, sets.yaml, forge/tests, mechanisms.json, size_ratchet.py, refs.py: only test_dispatch_paths.py, test_token_tools.py; no N1/N2 premise moves (critics t-9253, t-9256).

## 8. Forks (recommendation first; all decided)

Q1 Model id. (a) `subq-savant-1.4`, recommended: exact id (W-268), reused bare runs are one version; (b) `subq-savant-latest`: another served id fails every call (2.1), an echoed `latest` reuses older bare runs under an equal fingerprint. Owner: "Savant" only (W-355). Cost of (a): none. DECIDED (a) by the Lead (W-355).
Q2 Where the env lives. (a) `launch.endpoints` by model id, recommended (C3; AR-1); (b) on the launch row: every model's examinees go to the gateway while set, arms.yaml edited per exam; (c) on arm rows: `new`/`bare` shared with Claude participants. DECIDED (a) by the Lead (W-355).
Q3 Who runs the gateway. (a) the Lead, detached, `ready`/`stop`, idle cap, recommended; (b) seeded.py per run: process code in the launcher's caller, a key-holding child per run. DECIDED (a) by the Lead (W-355).
Q4 Upstream streaming. (a) non-streaming, SSE synthesized, recommended (2.5); risk: a call past Claude Code's timeout is retried; (b) chunk-by-chunk: no idle gap, SubQ's chunk form unmeasured, a mid-stream error loses its status. Canary `ms` over 400000 reopens Q4. DECIDED (a) by the Lead (W-355).
Q5 Set after positive. (a) `all`, recommended: W-355 "the same exam everyone took"; (b) `main`, regular since L-107. DECIDED (a) by the Lead (W-355).
r1 and r2 add no fork: F1, F12, R6, the reasoning drop are rulings; C6 follows from F1 and R6; `key` as a row field is a small choice (9).

## 9. Small choices closed by the designer

chat_gateway.py (provider-neutral); port 8787 via `CHAT_GATEWAY_PORT`; token `gateway-local`; system joined by "\n\n"; images a counted marker (a 400 loses a run for one image Read); `[tool error] `; empty assistant messages skipped; no temperature (M1); no retries; latch only on served-id mismatch; hello 5 s; tool ids kept or hashed; `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC` not set; the key variable a required row field `key`, listed in `unset` (not "the first `unset` name", not a hello header: seeded.py reads it before any gateway call); `unset` also strips ANTHROPIC_API_KEY from the examinee, never refused (R6); `is_local` by a `\`/`@` character test beside `urlsplit`, not a URL regex; handler errors a log event; canary a sets.yaml row; upstream, timeout as hello headers; 403 `permission_error`; test header `X-Test-Session`; digest over env, unset, sha, upstream, timeout: a changed gateway or provider ends reuse of earlier Savant runs.

## 10. Reading trail

Read whole: brief; arm.py; arms.yaml; scratchpad/savant probe.py, sniff.py, sniff.log, chat.json, brief.md; fixtures harness.py, refusing_arm.py; siblings.md; r1: review t-9253; r2: review t-9256. In part: seeded.py (header, load, Exam, spec_for, call_arm, attempt, reuse, run, cleanup, projects_dir); test_seeded.py (world, fixtures, LAUNCH, REFUSALS, SESSIONS, set rows); EXAMS.md of t-9246 (Part B, 6-10); sets.yaml; mechanisms.json; size_ratchet.py head; refs.json; budgets.json; ci-jobs.json; L-133; W-355; one raw.txt (M3); r1: test_score.py spec-refusal table, brief items; r2: t-9251 seeded.py (imports, ALWAYS, spec_for, run, CATCH_PREFIX/READER/HEAD_DIGEST lines, keyed), arm.py main, main's EXAMS.md Part B step 6. Greps: run_cmd, ENV_REF/projects_dir/SPEC_FIELDS/spec_for, import arm|seeded, readers, blind-spot pattern, `^### C0-4 `, `10\.3`, `^#### 10\.`; r1: `JUDGE_HEAD|judge_head` over t-925* seeded.py (only t-9251 has HEAD_DIGEST), `HEAD_DIGEST|"head"` in t-9251's (M12); r2: `^def |^[A-Z_]+ = ` in both seeded.py (J1 list: new names measured, changed ones per r1 and t-9256's hunk read), `Start-Process` in main's EXAMS.md (1 hit); size by Grep count of `\A[\s\S]{N}` multiline (control on r1: 39880 matches, 39881 not). `.git/refs/heads/w/t-9251` = bf43c7d (M12; that worktree's uncommitted state not checked). From critics t-9253, t-9256: M13, base line. Not measured (no shell): M10, Claude Code behind the gateway, `$env:` not reaching the next tool call, J1 hunks (`git -C C:/QAFactory/forge2-wt/t-9251 diff -U0 ee3f4be bf43c7d -- measure/tools/seeded.py`), wc -c (the Lead).

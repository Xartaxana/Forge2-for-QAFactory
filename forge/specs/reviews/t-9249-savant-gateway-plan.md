# Critic t-9253: plan gate on draft t-9249 (Savant gateway), commit c4a9f38

verdict: blocker -- 1 blocking finding (F1: where the key enters, and the judge's environment); 12 non-blocking fixes for the same round
failure_class: recon (the key's presence in the process tree was not measured; the plan claims it never reaches Claude Code)
probe: none -- plan gate, no new behaviour in a tree

## Verdict lines

Plan sections:
- 1 scope, variety, invariants, facts: fit_with_fixes -- F9 (harness name in code against 1.2), F11 (readers, stale base)
- 2 decisions: blocker -- 2.2 claims "the SubQ key ... never reach Claude Code"; the judge's Claude Code gets it (F1)
- 3 N1 gateway: fit_with_fixes -- F2, F3, F4, F5, F8
- 4 N2 launcher and data: fit_with_fixes -- F4, F6, F7, F10 (sibling line)
- 5 N3 EXAMS.md 10.3: fit -- `#### 10.3 Not found` is the only 10.3 heading in main (my grep); J1 edits Part A and section 7 only, no overlap
- 6 Lead steps: blocker -- F1 (L1 step 1 as written either starts a keyless gateway or leaks the key to every judge), F12, F13
- 7 readers: fit_with_fixes -- F11
- 8 forks: fit -- Q1-Q5 (a) not reopened; none breaks the plan
- 9 small choices: fit
- 10 trail: fit

Brief items:
- 1 gateway (file, stdlib, 127.0.0.1, start/stop, mapping, errors, hello, timeout): fit_with_fixes -- F2, F3, F4, F12
- 2 served model id: fit -- 2.1 moves the check into the gateway (served == requested, else 502 + latch), so `model_status` checks a served id whether Claude Code keys by response or by `--model`; sound without the measurement
- 3 per-arm env: blocker -- shape and judge exclusion fit; the key in the judge's environment is unanswered (F1)
- 4 tokens and price: fit -- price `unmeasured` (price.compute "no rate for", price.py:180); tokens never in a table column
- 5 canary: fit -- C1 correct (raw.txt has no tool-call list); "a measured run with no gateway line" covers the api.anthropic.com case
- 6 exam steps: fit_with_fixes -- F12, F13
- 7 tests: fit_with_fixes -- F6, F7, F8

DoD questions:
- key out of files, logs, URLs: yes (launch.json templates only, scrub of replies and log, header only, no redirect)
- key out of the judge's environment: no (F1)
- 127.0.0.1 only: yes (bind 127.0.0.1; local_why on env and hello); F2 hardens it against browser-origin requests
- incoming credential never forwarded: yes (3.3 fixed header set, test "credentials")
- exam comparable (harness, tools, trees): yes for all three (command row, `--tools`, trees, role-file model rewrite unchanged); judge head open (F12)
- builders apply N1, N2, N3 with no question: N3 yes; N1 and N2 after F1 (where the key lives) and F3 (user turn with only tool results)

Mandatory lines:
- one road: fit -- one resolver (`arm.resolve`, seeded's private ENV_REF goes), one hello probe, env only through `run_cmd`, endpoints a data row keyed by model id with default "no row = today"; a second URL-host rule is F4; L-130 is an open node (owner lead), not a line to pass on
- factory node: n/a -- `factory/` untouched (plan line 4); the universality scanner's roots are factory/ only (universality-names.json basis)
- DUPLICATION AND CONSISTENCY: F4 (URL host check written three times), F7 (T4 duplicates test_score.py's spec-refusal table); grepped: run_cmd, ENV_REF, spec refusal tables in forge/tests, `127.0.0.1` checks in the plan
- CODE QUALITY: none found at plan level -- functions are named and small; `spec_for`'s "endpoint not checked" guard has no caller that can reach it (run sets ex.endpoint first), keep it as a guard for future callers, no row needed
- VARIETY: fit -- an unknown endpoints field is refused at load like every arms.yaml field (REFUSALS pattern); unknown upstream form is a 502, the run `unmeasured` and rerun once, no stage stops, no hand-off
- role judgment in code: none -- the canary pass stays the Lead's (P27); code checks shape, presence and joins
- Tests (Q5): fit_with_fixes -- F6 (T1 killing power), F7 (duplicate table), F8 (world count, budget)
- J1 collision (t-9251 at 68223e4): no shared function -- J1 changes JUDGE_HEAD, parse_marks, ask_judge, marks_of, second_look, judge, judge_critic, verdicts_for, score_rows, keyed, outcomes; N2 changes ALWAYS, LAUNCH/LAUNCH_TYPES, load_arms, Exam, spec_for, projects_dir, run, plus new endpoint_check; test_seeded.py: J1 uses `fake_cmd` via monkeypatch, N2's new signature `(argv, cwd, env=None)` keeps those calls valid; a textual rebase only (F10); the comparability effect is F12
- class completeness: walked the key's carriers (files, log, URL, reply, child env of examinee, judge, version command, stderr) and the URL checks (env values, hello, upstream, proxy bypass); neighbours in the same artifact: every Lead step command, every N2 test row against its killing mutant

## Findings

F1 (blocks; sections 2.2, 6 L1; brief item 3; DoD 1). The user env var exists (`[Environment]::GetEnvironmentVariable('SAVANT_API_KEY','User')` -> True) but the Lead's process tree does not hold it (`'SAVANT_API_KEY' in os.environ` -> False in this worker). L1 step 1 says "in that shell the key is present"; `Start-Process` inherits the parent process's environment, so (a) from the Lead's session the gateway starts with no key, `serve` exits 2 in a hidden window and `ready` reports only `not ready after 30 s`, the reason lost; (b) if the Lead puts the key into the shell and runs step 2 from it, seeded.py inherits it and so does every child with env None (4.1: judge and version command) -- the judge's Claude Code holds SAVANT_API_KEY, against 2.2's claim and the DoD. Fix: L1 names one road for the key into the gateway process only, e.g. one PowerShell call `$env:SAVANT_API_KEY = [Environment]::GetEnvironmentVariable('SAVANT_API_KEY','User'); Start-Process ... -RedirectStandardOutput <report>/gateway.out -RedirectStandardError <report>/gateway.err` (the next tool call is a fresh child without the key; `estimate, not verified`), and seeded.py's endpoint_check refuses when any `unset` name of the row is in its own environment ("<NAME> is in this shell; run seeded.py from a shell without it") -- that proves the judge and version env key-free while leaving the judge's env otherwise untouched (brief fact 6). The alternative (arm.py strips the union of `unset` names from every child) changes the judge's env; the choice is the Lead's. A T3 row for the refusal.

F2 (non-blocking, fix this round; 3.2). The gateway accepts any POST on 127.0.0.1:8787 with no check. A web page in the owner's browser can send `fetch('http://127.0.0.1:8787/v1/messages', {method: 'POST', mode: 'no-cors', body: '{"model": ...}'})` (text/plain, no CORS preflight); the gateway forwards it with the key and SubQ bills it, for up to an hour of idle time; `/__gateway/stop` likewise. Fix: POST requires media type `application/json` and Host `127.0.0.1:<port>`, else 403 with no upstream call; one row in the routes test (sniff.log shows Claude Code sends Content-Type and Host; their values were not logged, `estimate, not verified`, the canary confirms).

F3 (non-blocking; 3.3). "every tool_result first ... then one user message of the text blocks": a user turn holding only tool_result blocks (Claude Code's usual turn) leaves the builder to ask whether an empty user message is sent. Fix: "no text block -> no user message" (as for assistant, "a message left with neither is skipped"), and the second-turn test carries such a turn.

F4 (non-blocking; 3.1, 3.3, 4.1). The rule "http on host 127.0.0.1" is written three times (serve's `--upstream` check, the proxy bypass, arm.local_why) and the parse is unnamed: with a prefix test `http://127.0.0.1@evil.example/` passes (urlsplit hostname is evil.example). Fix: one stdlib helper in chat_gateway.py (`urlsplit(url).hostname == "127.0.0.1"`), read by all three (arm.py imports it, as seeded.py imports hello); one T3 row with that value.

F5 (non-blocking; 2.2, 4.2). The endpoint digest covers env, unset and the gateway file sha, not `--upstream` (nor `--timeout`). A later exam whose gateway points at another provider serving the same id has an equal fingerprint and reuses bare runs. Fix: hello also answers `X-Gateway-Upstream` (and timeout); endpoint_check puts them in the digest; the hello test row checks them.

F6 (non-blocking; 4.6 T1). "the examinee call's env holds ... no GW_TEST_SECRET" passes when the test never set it: the mutant "child_env ignores `unset`" survives. Fix: T1 sets GW_TEST_SECRET by monkeypatch.setenv before the run, and the version and judge calls (env None) see it in os.environ.

F7 (non-blocking; 4.6 T4). T4's spec refusals "launch --dry-run and collect alike" are rows of the existing table `test_spec_refusals_from_collect_and_launch` (forge/tests/test_score.py:434-451, the same two doors). Fix: three rows there; N2 owns gain forge/tests/test_score.py; the reader line "test_score.py unchanged" changes.

F8 (non-blocking; 3.8). The file's world is not named: the 504 row needs a short `--timeout`, the idle row its own server, the refusal rows a CLI. Fix: one module fake upstream and one gateway at `--timeout 1`; serve/ready/stop rows through `main(argv)` in-process, no subprocess per row; state the 10 s budget (ready --wait 1, idle 1, timeout 1: about 3 s of sleeps).

F9 (non-blocking; 1.2 vs 3.6). 1.2 says "no model, provider or harness name in code"; 3.6 logs the header `X-Claude-Code-Session-Id` by name. Fix: `--session-header NAME` (L1 passes it), or 1.2 reworded to except the session header; forwarding needs no name (no incoming header is forwarded).

F10 (non-blocking; 4 header). The sibling line names L-124 only; J1 (t-9251) also edits seeded.py and test_seeded.py. Add it: disjoint functions (list above), whichever merges second rebases.

F11 (non-blocking; 7). Missing reader lines: seeded.py score reads fingerprint fields (participant key, `judge_models`, `snapshot_line`) -- answer "unchanged: endpoint not read; the table names no endpoint, result.md does (N3)". Missing blind-spot line: `base 609aa02 is origin/main: no` (main ee3f4be); `git diff --stat 609aa02 ee3f4be` over measure/tools, arms.yaml, sets.yaml, forge/tests, mechanisms.json, size_ratchet.py, refs.py shows only test_dispatch_paths.py and test_token_tools.py, so no N1/N2 premise moves.

F12 (non-blocking; 1.1 "judge unchanged", 6 L2). J1 rewrites JUDGE_HEAD (seeded.py:91 hunk) and makes the head part of the reuse key. If the Savant exam runs after J1 merges, its rows are judged under another head than the 02.12.2026 participants of set `all` ("the same exam everyone took"). Fix: L2 and 10.3 name the head the exam runs under and result.md says it; whether to run before or after J1 is the Lead's fork.

F13 (non-blocking; 3.6, 6 L1-L3). The gateway lives across `positive` and `all`, two report folders `<set>-<yyyymmdd>`; "the exam's report folder" does not say which. Fix: name it (positive's, with all's result.md pointing to it). Also add to the plan's F10 canary list the Chat-form premises the probe did not exercise (chat.json: one user message, no system or tool role, no max_tokens, tool_choice, parallel_tool_calls, stop, single turn) and SubQ's docs on returning `reasoning` in multi-turn tool use -- dropping it may handicap Savant where its own API expects it back (one docs read).

## Seam and class notes
- N2 changes `run_cmd`'s signature; its only fakes are test_seeded.py's four monkeypatches of `fake_cmd` (Grep `run_cmd` *.py: 7 hits, 4 tests, 3 arm.py); test_score.py has none.
- ALWAYS gains test_chat_gateway.py; the export sha ab6dc5f predates every new file, so the row is defensive and test_tree_per_arm's list (test_seeded.py:113-114) carries it.

## Spot-checks
- F6 of the plan, run_model: run() rewrites every row's model (seeded.py:1040-1041), so spec_for(row["model"]) is the `--model` id: confirmed.
- Role file: the role file's `model:` line is forced to the run id (test_seeded.py:95 "model forced equal"), so `--agent` runs the same id.
- canary set: builder/T1 in positive (python: True); task_ids positive 15, all 62; check_steps and all_steps accept a row with no steps (seeded.py:310-324).
- F7 of the plan: ratchets.py:24 ROOTS include measure/tools; budgets.json crap_limit 20; refs.py:33 CODE_DIRS include measure/tools/; size_ratchet.py:19 MECH includes measure/tools/*.py: confirmed.
- sniff.py drops authorization and x-api-key from the logged header names (sniff.py:19), so sniff.log cannot show which credential Claude Code sent; the plan's "drop every incoming header" covers both.
- negative "no 10.3 reference besides the heading": `git grep -n -i '10\.3\b'` outside logs and runs -> EXAMS.md:221 heading, a review line, a draft and release numbers 0.10.3; positive control: the same grep found the heading.
- Lead's measurement: wc -c 37106, Cyrillic 0 (python count): reproduced.

## Trail
- Read whole: draft c4a9f38, brief, arm.py, arms.yaml, sniff.py, sniff.log, probe.py, chat.json.
- Read in part: seeded.py 40-69, 185-226, 282-324, 500-870, 945-1055; test_seeded.py 95-119, 310-334; test_score.py 432-452; EXAMS.md Part B steps 1-11, section 10 headings; price.py bucket/compute; worklist L-124, L-130, L-133.
- Commands: `git merge-base c4a9f38 ee3f4be` -> 609aa02; `git diff -U0 ee3f4be..68223e4 -- measure/tools/seeded.py` hunk heads (J1); `git diff ee3f4be..68223e4 -- forge/tests/test_seeded.py | grep run_cmd` -> one `monkeypatch.setattr(arm, "run_cmd", fake_cmd)`; env presence checks as in F1 (values never printed); `grep '^#### 10\.'` t-9249 -> `## 10. Not found` (pre-G1), main -> 10.1, 10.2, 10.3 Not found.

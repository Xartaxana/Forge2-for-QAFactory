verdict: blocks

# Critic t-9276: N3, EXAMS.md 10.3 (commit 10bd094 on w/t-9273, `git diff fda84bd..10bd094`)

Spec: forge/specs/20261203-savant-gateway-draft-2.md sections 5 and 6 (part 1 read for the code), with the Lead's amendments. The code was read in the tree under review (fda84bd = merge-1203c HEAD, so its code is the merged code).

Verdict lines:
- 10.3 opening, "The code" bullets: fit -- every flag, field and refusal named matches chat_gateway.py, arms.yaml, arm.py and seeded.py (spot-checks).
- 10.3 L1 step 1: blocker -- `ready` resolves against the calling shell (F1); the Start-Process form itself works (measured).
- 10.3 L1 step 2: blocker -- the relative seeded.py runs the calling shell's checkout (F1).
- 10.3 L1 step 3 (a)-(d): fit_with_fixes -- F3, F6.
- 10.3 L1 step 3 (e): fit_with_fixes -- prints only an integer, exits non-zero on a missing variable (measured); exit-code sentence wrong, argument form fails in PowerShell (F2).
- 10.3 L2: fit_with_fixes -- idle cap not handled (F4); status.py relative (F1 class).
- 10.3 L3: blocker -- `stop` relative (F1).
- Key safety: fit_with_fixes -- no command prints, logs or hands the key to ANTHROPIC_* or the judge; one hardening fix (F5).
- Part B step 6 `-WorkingDirectory`: fit -- measured: the child's cwd is the worktree and the relative script resolves there.
- 10.4 renumber: fit -- heading only, body unchanged.
- Tests: n/a -- docs-only diff; the dispatch's test is the flag check below. probe: none -- docs-only gate, no new behaviour in code.
- one road: fit -- the examinee env comes from a data row keyed by model id (`launch.endpoints`), no branch per model, no exclusion.
- factory node: n/a -- measure/seeded is forge measurement, not factory/.
- DUPLICATION AND CONSISTENCY: none found: grepped `^#### 10\.` (10.1-10.4 in order), `-WorkingDirectory` (2 hits, the spec's count); the code bullets are the brief restatement section 5 asks.
- CODE QUALITY: n/a -- no code.
- VARIETY: fit -- an unknown served id stops the exam by the decided 502 latch (Q1, W-268), named in the text, never a silent default.
- Architecture: no AR-n code touched; R6 and R7 are described, and R7 is where F1 sits.
- Hygiene: LF kept (base 0 CRLF / 223 LF, new 0 / 255); Cyrillic 0 (control 1); refs.py check red, 23 findings, none in EXAMS.md (COORDINATOR.md 4, k1 drafts 11+12), outside this diff.
- class completeness: surface "path resolved against the calling shell" walked over L1.1 ready, L1.2 run, L1.3(e) arguments (absolute: fine), L2 status.py, L3 stop, Part B steps 3, 4, 5, 6, 9; surface "key carrier" walked over printed lines (assignment, Start-Process, gateway stdout/stderr, ready, stop, one-liner), files (gateway.jsonl/.out/.err, raw.txt, out.txt, run.json, launch.json, collected.json), environments (gateway, PowerShell session, seeded.py, examinee, judge, version command).

failure_class of the blocker: spec -- plan section 6 writes the same relative commands; the builder copied them.

## Findings

F1 (10.3 L1 steps 1-2, L3; L2 via Part B step 6; blocks: yes). `python -B measure/tools/chat_gateway.py ready`, `python -B measure/tools/seeded.py run --set canary ...` and `python -B measure/tools/chat_gateway.py stop` are relative. They run whatever checkout the calling shell is in, the very class 10.3 itself names ("relative paths otherwise resolve against the calling shell's location, R7"). Measured: a fresh Bash call starts in C:/QAFactory/forge2-repo (`/c/QAFactory/forge2-repo` after my probe). That checkout's HEAD has `endpoint_check` 0 hits and `"canary"` 0 hits; the worktree has 4 and 1 (same `git grep -c`). Input: the Lead runs L1 step 2 in a fresh call. Output today: main's seeded.py refuses the unknown set. Once N2 is on main, the canary runs in the shared main checkout (seeded.py:50 `ROOT` from its own file, `--root` defaults to it) and writes `measure/runs/forge-roles/canary/` there, while (a) reads the worktree; Part B step 1's one worktree per exam breaks. Fix: write `python -B <task worktree>/measure/tools/...` for ready, run and stop; seeded.py then takes its root from its file. Same round, same class: Part B step 6's `python -B measure/runs/forge-roles/<set>-<yyyymmdd>/status.py`, and the by-hand commands of Part B steps 3, 4, 5, 9 (the dispatch's siblings).

F2 (10.3 L1 step 3 (e); blocks: no). The one-liner prints only an integer, never the value (cases 2-4: a fake 24-char key never appeared in stdout or stderr), and exits non-zero when the variable is missing. But: (i) a missing user variable exits 1 with `FileNotFoundError: [WinError 2]` (case 1), not 2, so "exit 2 means the variable is missing or too short" is wrong; 2 is only "under 16 characters". (ii) It reads HKCU\Environment, not its process environment: in case 1 the name was set in the environment and the call still failed. With the user variable present, a key-free environment prints a count and exits 0, so stripping SAVANT_API_KEY from the environment is not what makes it fail. (iii) "one argument each" with a glob: PowerShell does not expand `*` for a native command. The literal path reaches open() and the call exits 1 (case 4: a missing path exits 1 and shows the path only). Fix: "exit 1 FileNotFoundError [WinError 2]: variable missing; exit 2: under 16 characters; another traceback: a bad path", and give the paths expanded (`(Resolve-Path <glob>).Path`, or Bash's glob). Optional, one argument: `<report>/gateway.out`, the third gateway file (cmd_serve prints only `listening 127.0.0.1:<port> sha <sha>` there).

F3 (10.3 L1 step 3 (b)-(e), raw.txt glob; blocks: no). The layout `<copies_root>/forge-roles/<set>/<stamp>/<run id>/out/raw.txt` is right (seeded.py `Exam.copies`, `attempt`; measured in forge2-copies/seeded/forge-roles/all/20261202T074009182748: 377 raw.txt). But `*` also matches the judge folders `<stamp>-<task>-judge-<n>/out/raw.txt` (`ask_judge`: `os.path.join(ex.copies, jid)`; 191 in that stamp). For (e) that is harmless. For (b), "per run", a judge raw.txt shows modelUsage `claude-opus-5-5` and reads as a failure. `<stamp>` has no named source. Fix: (b)-(d) read `*-bare-*/out/raw.txt`; `<stamp>` is the canary result folder's `finished.txt` line (`run` writes `ex.stamp`).

F4 (10.3 L2; blocks: no). "the gateway stays alive across them" is not guaranteed. serve exits after `--idle-exit` (default and cap 3600 s) with no request (`watch_idle`; `finish_rec` resets `last` on every request, hello included). Reading (a)-(e), or a pause at Part B step 8, can pass an hour. L2's first seeded.py then refuses `no gateway answer` and the driver exits 2. That is loud, with no leak, but there is no step for it. Fix: L2 opens with the absolute `ready --port 8787`. On `not ready`, repeat L1 step 1's call: the same file, upstream and timeout give the same `endpoint` digest (endpoint_check hashes env, unset, sha, upstream, timeout), so bare reuse holds. The restart redirects to `gateway-2.out`/`gateway-2.err` (that Start-Process truncates an existing file is `estimate, not verified`), and both are added to (e) and result.md.

F5 (10.3 L1 step 1; blocks: no). After Start-Process, `$env:SAVANT_API_KEY` stays in that PowerShell process; the text relies on the next call being fresh (`estimate, not verified`, as it says). If the Lead's PowerShell tool reuses its session, Part B step 6's driver inherits the key. Its seeded.py refuses (fail-closed): no leak to the judge, but L2 stops. Fix: end the same call with `; Remove-Item Env:SAVANT_API_KEY`. The gateway keeps its own copy: measured, a child of this Start-Process form inherited a `$env:` variable set before it (`probe_var_inherited True`).

F6 (10.3 L1 step 3 (d); blocks: no). "inputTokens and outputTokens against those lines' sums" names no field. The log's `usage.prompt` includes cached tokens, while the reply's `input_tokens` is `prompt - cached` (`usage_of`). Input: SubQ reports `cached_tokens`. Output: a false "difference" every time. Fix: compare inputTokens + cacheReadInputTokens with the sum of `usage.prompt`, and outputTokens with the sum of `usage.completion`.

## Seam and class notes

- Only EXAMS.md changes: the 10 opening, a new 10.3, the 10.4 heading and Part B step 6. Nothing is reordered.
- Amendments: canary then `--set all` with no positive (with its why); `<report>` = `all-<yyyymmdd>` in L1.1, L3 and result.md; (e) is the one-liner; the key stays out of prints, ANTHROPIC_* and the judge (true by code, below). Section 5's "positive's" `<report>` is superseded consistently.

## Spot-checks

- argparse (chat_gateway.py and seeded.py `main`): serve `--port --upstream --key-env --log [--session-header] [--timeout] [--idle-exit]`, ready `--port [--wait]`, stop `--port`, run `--set --arm --model --role --repeat`: every flag 10.3 names exists. `--repeat 2` passes (`REPEAT_MIN = 2`). `--role builder` on canary (folders `["builder"]`) passes. `not ready after <S> s` is cmd_ready's text.
- arms.yaml: both endpoint rows. `ANTHROPIC_BASE_URL` is on 127.0.0.1 via `{env:CHAT_GATEWAY_PORT|8787}`; `ANTHROPIC_AUTH_TOKEN` is `gateway-local`, not the key; unset `[SAVANT_API_KEY, ANTHROPIC_API_KEY]`; key `SAVANT_API_KEY`; `judge_model` `claude-opus-5-5`. sets.yaml canary `{"folders": ["builder"], "tasks": ["builder/T1"]}`.
- Judge environment: `spec_for` adds env only for `command_key == "command"`. The judge gets `run_cmd(..., env=None)`, i.e. seeded.py's environment, which endpoint_check refuses while it holds the key. The version command also gets None (`harness_version`). `fingerprint` adds `endpoint` only when the spec has one.
- Printing: the assignment and Start-Process (no -PassThru) print nothing. The refusals name the variable, not the value (`key_refusal`, `serve_refusal`). The log is scrubbed (`Log.write`) and handler errors log the class only. ready prints `ready <sha>`, stop `stopped`.
- SAVANT_API_KEY in this agent's environment: `False` (name test only, endpoint_check's own test; the value was never read).

## Trail

Read: critic.md; dispatch; spec part 2 whole, part 1 M11; the diff; EXAMS.md Part B 1-2, 10; chat_gateway.py 1-80, 216-275, 301-321, 340-609; seeded.py 50-62, 191-208, 520-690, 759-776, 884-912, 973-977, 1041-1166, 1741-1753; arm.py 278-295, 339-354; arms.yaml, sets.yaml.

Commands (trimmed, verbatim):
- `chat_gateway.py serve --help` -> `usage: chat_gateway.py serve [-h] --port PORT --upstream UPSTREAM --key-env KEY_ENV --log LOG [--session-header SESSION_HEADER] [--timeout TIMEOUT] [--idle-exit IDLE_EXIT]`; ready `[-h] --port PORT [--wait WAIT]`; stop `[-h] --port PORT`; `seeded.py run --help` `[-h] [--root ROOT] --set SET [--arm ARM] [--model MODEL] [--role ROLE] [--repeat REPEAT]`.
- `env -u SAVANT_API_KEY python -B scratchpad/t-9276-1/probe_e.py EXAMS.md` (the one-liner byte-exact from the file, never run on the real value name):
  `one-liner found: True | occurrences of SAVANT_API_KEY in it: 1`
  `1 absent user variable (name swapped), name set in env: exit 1 | stdout '' | stderr last line 'FileNotFoundError: [WinError 2] ...' | fake key in output: False`
  `2 fake winreg, 10-char value: exit 2 | stdout '' | stderr last line '' | fake key in output: False`
  `3 fake winreg, 24-char key, files 2+0: exit 0 | stdout '2' | stderr last line '' | fake key in output: False`
  `4 fake winreg, 24-char key, missing file: exit 1 | stdout '' | stderr last line "FileNotFoundError: [Errno 2] No such file or directory: '...nope.txt'" | fake key in output: False`
- `powershell -File scratchpad/t-9276-1/form.ps1` (L1's Start-Process form on a stub script): `cwd C:\QAFactory\forge2-wt\t-9273`, `script_rel_resolves_to C:\QAFactory\forge2-wt\t-9273\measure\tools\chat_gateway.py True`, `probe_var_inherited True`, stderr 0 bytes; `Bash default cwd now: /c/QAFactory/forge2-repo`.
- `git grep -c`: forge2-repo `endpoint_check= canary=`; t-9273 `endpoint_check=4 canary=1`.
- copies: `20261202T074009182748 raw=377 judgefolders=191`; judge `...-architect.T1-judge-2/out/raw.txt`.
- `^#### 10\.` -> 10.1-10.4; `-WorkingDirectory` -> 2.
- Slip: one `git fetch -q origin` ran in C:/QAFactory/forge2-repo (remote-tracking refs only; no branch or worktree state changed).

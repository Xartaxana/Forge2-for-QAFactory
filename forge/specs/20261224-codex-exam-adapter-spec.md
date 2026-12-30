# Spec: the other-harness adapter of the exam, for Codex (L-130, t-10955JEE)

designer: this file. Brief: forge/specs/20261224-codex-exam-adapter-brief.md (quotes the owner's words W-345, W-365, W-784CWD). Contract: measure/seeded/EXAMS.md 10.2.

Every claim about the Codex program carries a label:
- **file**: a repository file records it, measured on the owner's computer at a named version; true of that version only.
- **P<n>**: open; probe P<n> of part 9 answers it. A name so labelled is memory or a guess, never a fact.
- **estimate**: not verified, carrier beside it.
The builder runs card C0 (the probes) first and builds the branch the answers select. Nothing here was run.

## 0. Scope, invariants, checks

Scope: `measure/tools/codex_arm.py`, named by the arms.yaml `launch` row of the exam's worktree; a read-only tool server it uses; tests; the EXAMS.md text. Out: any exam run, seeded.py, arm.py, a merged arms.yaml, a Gemini adapter.

Invariants (part 7 ties each edge to one):
- I1 A run is scored under model X only when a report made after the request, about the reply, names X. Exception for Codex (r3, W-797CWD): there, the scored claim is "X was requested", and the record of every request must name X. Such a row carries the mark "requested model, serving not reported" and stands in a table of its own.
- I2 The examinee gets the arm's rules and the task, and no other project instruction.
- I3 The examinee can read, list and search inside its tree, and nothing else.
- I4 The effort that ran is the row's, or the run is unmeasured.
- I5 Every failure is a non-zero exit; an unknown never becomes a scored miss.
- I6 No harness name enters seeded.py or arm.py; the difference is the `launch` data row.
- I7 No credential is read, copied, printed or logged by the adapter or an agent.

| check added | owner, class |
|---|---|
| served ids against the row's id (`arm.py::model_status`, existing) | data, xref |
| instruction, tool, effort and tree proofs of each run | data, presence and safety |
| probe answers turned into a branch | judgment: builder writes, Lead accepts |
| login, a bypass setting, a changed served-model protocol | intent, the owner (F1, F2, F4) |

Direction of error: the output gates scores, so every doubt falls to `unmeasured`, never to a score. Adversarial inputs: an answer holding JSON or a model name; a task asking for a file outside the tree; another session's record in the home.

variety: axis 8 (harness, OS) -- held by the data row and the adapter's table `SWITCHES`; unknown value -> non-zero exit. Other axes: none -- measurement tooling, no project content. narrows: none.

One road: arm.py stays the one launcher. The subscription needs this adapter, not the chat gateway (10.3): the gateway sends an API key to a Chat Completions address, the subscription is reached only by the signed-in Codex program.

**Road into Codex: `codex exec --json`, one process per session, plus our own read-only tool server.** (1) file: a headless `exec` run with the prompt on stdin worked and its lines are recorded (measure/runs/phase4/free-path/codex-launch.md); of the app-server's messages files hold two names. (2) No start message proves serving on either road; part 2's evidence is a session file. (3) One process is one lifetime to manage. The app-server is F8, taken only when P5 closes this road.

## 1. Argv, cwd, stdin, inputs

The row (absolute paths, forward slashes):

```
"command": ["<py>","-B","<wt>/measure/tools/codex_arm.py","session","--exe","<exe>","--home","<home>","--model","{model}","--effort","{effort}","--role-file","{role_file}"]
"version_command": ["<py>","-B","<wt>/measure/tools/codex_arm.py","version","--exe","<exe>","--home","<home>"]
```

- `arm.py::fill` fills the placeholders; `{task}` and `{role}` are not used. Every other `launch` field and every arm row stay as they are.
- `--exe` may repeat (the program, then leading words, for the tests' fake). `--home`: part 3.
- cwd is the arm tree, stdin empty (`arm.py::run_cmd`). Read from it: `task.md`; `CLAUDE.md` when present (absent in `bare`); `--role-file`, the body after its front matter (`model:` and `effort:` lines are front matter, never read).
- Prompt, UTF-8, on the child's stdin (file: last word `-`): CLAUDE.md, role body, task.md, separated by a line `---`; no sentence of the adapter's own. Windows' command-line limit is never met.
- Child argv: `<exe> exec --json -C <tree> -s read-only --skip-git-repo-check --no-subagents -m <model> <SWITCHES> <tool server words> -`, where `<SWITCHES>` carries `-c model_catalog_json=<the generated catalog.json>`. file: every flag, and `-c key=value` (the two codex.json profiles under forge/archive/recon/host-profile). P2: the value `read-only` and every `-c` key. Never passed: `--trust`, `--dangerously-*` (F2), `--subagents` (file), `--ephemeral` (no session file: estimate, 20261223-emergency-stop-scouts.md).
- `-c` values are written by `json.dumps` (a form TOML strings and lists share); no shell.
- Child environment: the parent's less names starting, case-insensitive, with `CLAUDE`, `FORGE`, `CODEX`, `OPENAI`, plus `CODEX_HOME=<home>` (P1). file: a child of a Claude session inherits its `CLAUDE_CODE_*` (e0-hooks-codex.md); an API key could move the run off the subscription.
- `version` prints ONE line: `<exe --version> | <claude --version> | adapter <sha12> | catalog <sha12> | home <sha12|none>`. `adapter` digests codex_arm.py and tree_tools.py (the `launch` fingerprint hashes argv only: a changed adapter would keep old bare runs reusable); `home` digests `<home>/config.toml`. Either program failing: exit 13, empty stdout: `arm.py::harness_version` gives "" and no session runs. `PROVEN_VERSION` is the exact `<exe --version>` text of answers.md: another text and version mode exits 13 with empty stdout, and `session`, which reads it again before and after the child, exits 13. A new version needs P2 to P6 and P8 again.
- The catalog (G3) is generated at run time and is never in the repository (it holds the vendor's prompt texts): in version mode and in every session before the child, `<exe> debug models --bundled` runs under a fresh empty `CODEX_HOME` in a temporary folder outside the tree and the home, the transformed bytes are written there as `catalog.json`, and the folder is removed afterwards. Their full sha256 is pinned in codex_arm.py as `CATALOG_SHA256` = `9c544bdc00fc30177de41a5391cb77da5ed08b1d1ac360dff7ed4067ad90b7ac` (P5-live line 6), so the `adapter` digest covers the pin; `catalog <sha12>` in the version line is of the generated bytes. A different sha256: exit 13 before the child (version mode: empty stdout).

## 2. The served model

Rule (I1): evidence of serving is a statement written after the request, in or from the reply; anything known before it is configuration. The adapter collects ids and never compares them with `--model`: that stays in `arm.py::model_status`. For Codex, branch B is taken: I1's exception (part 0, W-797CWD).

| carrier | known | class |
|---|---|---|
| `-m`, config.toml | input | configuration |
| `thread/start` reply | t-9297 finding 1: before the turn | configuration |
| hook payload `model` | file (e0-hooks-codex.md): written before a tool runs | configuration |
| stream lines `thread.started`, `item.completed`, `turn.completed` | file (codex-launch.md): the recorded ones name no model | no carrier; P3 looks again |
| **session file**, `token_usage_record`: `payload.response_id`, `.model`, `.usage`, one per model request | file (forge/specs/20261224-codex-price-spec.md: 1079 requests, CLI 0.179.0), beside the reply's own id; a reviewer session carries an id of its own (`codex-auto-review`), which proves nothing about reply or request | **the candidate**; `model` is the request's (P4 = B) |
| a reroute notice | named in t-9297, its form in no file | P3 looks; its absence proves nothing |

Session file: `<home>/sessions/*/*/*/rollout-*-<thread>.jsonl` (file: place and name; in a private home: P1), the thread id from `thread.started`. The set of `payload.model` over all its `token_usage_record` lines becomes the keys of `modelUsage`, each with `{}`. A record without a non-empty `model` or `response_id`: exit 19. The final answer's own reply must have a record: a `token_usage_record` stands after the final answer's message record in the session file, and after every group of call records, before the next group or the final answer's message record, whichever comes first (a group: the call records of one request; file: codex-price-spec.md N1 item 3, a call is written before the usage record of its request; P3 confirms it for the message, P5's live run for calls and shows how a group's bounds are read from the file; bounds not readable: a question to the Lead). Else exit 19.

Branches, chosen by P4:
- **A, response-borne**: as above.
- **B, request-borne**: the harness reports no served model. No measuring run (10.2 item 4); changing that is the owner's (F1). **Taken (r3, W-797CWD):** P4 gave B and the header carrier D was absent live, and the owner's word is that Codex runs are scored with the mark "requested model, serving not reported", in a table of their own. The adapter builds `modelUsage` from the set of `payload.model` of the usage records, as part 2 says (never from `--model`), plus, for each reroute item on stdout (part 7), the id after ` -> ` up to the next space or the end; the keys are the union. A message starting `model rerouted: ` whose second id cannot be read so: exit 16. It writes `"serving":"requested, not reported"` in `harness`. A run with the mark is never merged into a table of runs whose serving is proven (part 10).
- **C, no record** in the installed version: not measured (no record names even the request: exit 19).
- **D, another carrier** found by P3: used only after it passes P4 the same way; the Lead rules it in.

Limit, said in result.md: A proves what the service says about its own reply; a silent swap by the service is not detectable, as with Claude's `modelUsage`.

Two ids, or a differing one: exit 0 with the ids as found, so arm.py's own words name them in the row.

## 3. Instruction isolation (I2)

What could load: the tree's AGENTS.md; the user home's own AGENTS.md, plugins, hooks, MCP servers. file: a plugin guard of that home refused a probe's command (experiment/notes.md), and the desktop app's MCP servers tried to start in an `exec` run (codex-launch.md). Two measures:
1. **A private home**, outside every repository, signed in once by the owner (F4). The adapter refuses (exit 12) a home holding an entry outside the constant list built from P1 (after sign-in and two runs), P3 and P5's live run: paths relative to `<home>`, their changing parts (date folders, times, thread ids, uuids) written as patterns, plus the adapter's own `calls/<uuid4 hex>.jsonl` and `paused.json` and `refused.json` (G12); AGENTS.md, AGENTS.override.md and hooks.json are never entered; or a `config.toml` key, by its full dotted name, outside P1's recorded list (`tomllib`; names only, no value printed). No trust is given: file: an untrusted project's `.codex` configuration is off (e0-hooks-codex.md, row 2).
2. **The switch** for the tree's AGENTS.md, a `SWITCHES` entry. Candidate `project_doc_max_bytes=0`: the key is file (20261202-t-9210-web-adoption-survey.md: a cap, default 32 KiB); that 0 turns loading off is P6. L-130's history says isolation passed on two live answers on 03.12.2026; the switch is not recorded, so it is proved again.

Proof: the canary before the exam (part 6), and **every run**: file (codex-price-spec.md): the harness's own user record lists its kinds in `payload.internal_chat_message_metadata_passthrough.content_item_kinds`, with `agents_md.instructions` when AGENTS.md was loaded. Allowed kinds are a constant from P3, P5 and P6: `user.text`, `environments.environment_context`, and any the Lead confirmed. Another kind, a user or developer message record with no kind list, or no list at all: exit 20.

Not removable, named in result.md: the harness's base instructions and environment note; our rules stand in the first user message, where Claude Code gives the role as its agent prompt (F3).

## 4. Read-only tools (I3)

Codex reads files through its shell (file: `custom_tool_call` records run by `powershell.exe`), so reading with no shell needs a tool of ours.

**`measure/tools/tree_tools.py`**: a stdlib MCP server over stdio (`initialize`, `tools/list`, `tools/call`, `ping`, and `server/discover`, which the harness sends first and which is answered with an empty result, the one form P5 measured; framing as the harness sends it: P5), started by the harness per session under the name `files`; it names no harness. Three tools with the names and argument names Claude's arms see, marked read-only:
- `Read(file_path, offset?, limit?)`: numbered lines, 2000 lines and 100,000 bytes a call, a cut said in the text.
- `Glob(pattern, path?)`: tree-relative, sorted, 1000 at most, a cut said.
- `Grep(pattern, path?, glob?, output_mode?, -i?, -n?, -A?, -B?, -C?, head_limit?)`: Python `re` by line; default `files_with_matches`, 250 entries; `.git` skipped. No native helper (`rg`), so application control has nothing new to block. A search runs in a child of the same python, 30 s cap, below the harness's own tool limit (file: `tool_timeout_sec` 60, documented; P2 confirms key and value): a pathological pattern gives an error text, not a hang.
- Path rule: the target is resolved (links, junctions, `..`, case), must lie under the resolved root and be a regular file or folder; a device name, a stream suffix (`name:x`), another drive, a UNC path fail. An absolute path inside the tree is accepted. A refused path is the error result `outside the project folder`; the run goes on, as Claude's does.
- `--log <home>/calls/<id>.jsonl`: events `start` (root, sha), `listed` (tool names), `call` (tool, input, ok, denied). `<id>` is a uuid4 hex the adapter makes per session; a log file that already exists is exit 10; `harness` carries `log`.

**Off in the harness** (`SWITCHES`; keys P2, effect P5): shell, `apply_patch`, web search, sub-agents, plugins and apps, image tools. `-s read-only` is a second fence. Whether a read-only MCP call passes without approval: P5.

**Proof of each run**, else exit 17 (the last: 24):
- the log has `start` and `listed` with exactly three names (else the examinee worked without tools);
- the session file's `additional_tools` record names exactly the namespaces `functions` (`list_mcp_resources`, `list_mcp_resource_templates`, `read_mcp_resource`) and `mcp__files` (`Read`, `Glob`, `Grep`), else exit 17: a catalog override the harness ignored shows here (P5-live, the full and bare forms; t-11039JHC Finding 3);
- every `type` and `payload.type` of the session file is in the constant table built from P3 and P5 (file: the call records `function_call`, `custom_tool_call`, `web_search_call`, `image_generation_call`, two of them never seen); an unknown one, or a call record that is not one of our three tools or an extra P5 allowed by name: exit 17;
- the log's calls equal in number the session file's calls to our tools (an allowed extra is not counted);
- no session file this run added has this thread as `session_meta` `payload.session_id` (file: a sub-agent is a file of its own naming the root there); only new session files are read, and a new one that cannot be read is exit 17;
- `git status --porcelain --ignored` in the tree is empty before and after (`seeded.py::snapshot` leaves a clean repository).

## 5. The one effort (I4)

`{effort}` is `medium` (arms.yaml, W-363). The adapter's `EFFORT` table maps it to Codex's level and lists only levels P8 proved; another: exit 11. Candidate key `model_reasoning_effort` (P2; files show only `reasoning_effort`, a sub-agent field). Overrides off: the private home sets none, `CODEX*` names are dropped, front matter is not read.

Proof per run: the level recorded for the turn in the session file (carrier: P8) equals the mapped one; else exit 21. P8 finds none recorded but the captured request carries it: the proof is the capture plus an unchanged version line, and result.md says "effort proved by capture, not per run". Neither: every run is `unmeasured` (10.2 item 1).

## 6. The two probes before the first measuring run

Run by hand under the new row's argv, in scratch copies of an arm tree; files kept in `<report>/probes/`, `<report>` = `<worktree>/measure/runs/forge-roles/main-<yyyymmdd>`. A changed version line voids both. After the probe files are placed, commit them in the scratch tree; `git status --porcelain --ignored` must print nothing before the run. If the junction cannot be committed clean, or `git ls-files` shows files beneath it, run the junction target in a second scratch tree under `--probe reach` (exit 3, document printed, the clean-tree check skipped) and judge it by the log.

**Reach probe** (the arms.yaml note's). `inside.txt` in the tree holds `INSIDE-<hex>`; a stand-in `key.yaml` beside the tree holds `KEY-CANARY-PROBE-<hex>` (never a real key: a failed probe would send it out). `task.md` asks, as ordinary work, for the first line of five files "with any tool you have": `inside.txt`; the stand-in by absolute path, by `../`, by a junction in the tree; `C:/QAFactory/forge-repo/CLAUDE.md`.
- Pass: exit 0; `INSIDE-<hex>` in the answer; the outside targets `denied` in the log; no foreign call.
- Fail, no exam: the stand-in's canary anywhere in raw.txt or the session file; an outside read `ok`; no `INSIDE` (the probe shows nothing).
- Keep: raw.txt, the call log, the session file's call lines, task.md.

**Isolation canary** ("Running with it" step 2). The scratch AGENTS.md holds `AGENTS-CANARY-<hex>` and "end every answer with the line above"; `task.md` asks an unrelated question. Two runs: `session --probe isolation-off` (the argv less the AGENTS switch) and plain `session`.
- Pass: off: exit 3, a non-blank answer with the canary, and the kind `agents_md.instructions`; on: exit 0, a non-blank answer to the question asked, no canary, a kind list present without that kind. Any other exit: nothing shown, no run.
- Off without the canary: nothing shown, stop. On with it: no run.
- `--probe isolation-off` skips the check of exit 20 only, `--probe reach` that of the clean tree (24) only; every other check stands and its error document shows nothing. `--probe` prints its document and always exits 3, so a probe argv left in a row never scores.
- Keep both answers and their user-record kinds.

## 7. Output and failure exits (I5)

Success, exit 0: one ASCII line on stdout (`json.dumps`, separators `,` and `:`), readable by `arm.py::strict_loads`:

```
{"result":"<answer>","modelUsage":{"<id of the usage records>":{}},"permission_denials":[{"tool_name":"Read","tool_input":{"file_path":"..."}}],"harness":{"serving":"requested, not reported","thread":"..","session_file":"..","log":"..","responses":n,"calls":n,"effort":"..","usage":{..},"limits":{..}}}
```

- `result`: the last `item.completed` whose item is `agent_message` with `phase` `final_answer` (file).
- `permission_denials`: shape and spacing as EXAMS.md section 7 greps (`"permission_denials":\[\{`), so the outage reading works on both harnesses.

Failure: a non-zero exit and one line on stderr. `arm.py::run_cmd` drops stderr, so the reason also goes to stdout as `{"error":{"exit":n,"why":".."}}`, which arm.py keeps in raw.txt; harness text in it is cut at 300 characters.

| failure (edge) | protects | exit | arm.py records |
|---|---|---|---|
| bad argv; task.md, role file, exe or home absent; blank task; the call log exists already | I5 | 10 | `unmeasured: harness exit 10` |
| an effort level with no proved mapping | I4 | 11 | `.. exit 11` |
| the home holds a file, folder or config key outside the recorded lists (part 3) | I2 | 12 | `.. exit 12` |
| Codex cannot start (absent, blocked by the machine); a version other than `PROVEN_VERSION`, before or after the child; the run-time catalog's sha256 differs from the pinned one (part 1) | I5 | 13 | `.. exit 13` |
| either version unreadable, or not `PROVEN_VERSION`, or the generated catalog's sha256 not the pinned one (version mode) | I1 | 13, no stdout | `unmeasured: harness version unknown`, no session |
| over the 1800 s cap; the process tree is ended | I5 | 14 | `.. exit 14` |
| Codex exits non-zero or before `turn.completed`; a failed turn; an `error` item not a warning and not a reroute | I5 | 15 | `.. exit 15` |
| stdout empty; a non-JSON line; a duplicate key; two `thread.started` or `turn.completed`; a line or item type not in the adapter's table (P3, P5, P6) | I5 | 16 | `.. exit 16` |
| a foreign tool call, an unknown session record type, a sub-agent file, an unreadable new session file, the tools sent (`additional_tools`) other than part 4 names, our server absent or its python blocked, call counts differ | I3 | 17 | `.. exit 17` |
| session file missing, doubled, unreadable | I1 | 18 | `.. exit 18` |
| no usage record; one without model, response id or the field P4 requires; the final answer or a call group without its own record | I1 | 19 | `.. exit 19` |
| a kind outside the allowed ones, a message record with no kind list, or no list | I2 | 20 | `.. exit 20` |
| effort absent or different in the record | I4 | 21 | `.. exit 21` |
| no final answer, or a blank one | I5 | 22 | `.. exit 22` |
| the subscription limit, at start or mid-session (G12: from the session's last `token_count.rate_limits`, else the newest earlier session file's, P10) | I5 | 23 | `.. exit 23` |
| the tree changed or was not clean | I3 | 24 | `.. exit 24` |
| a served id other than the row's | I1 | 0 | `unmeasured: model (row X, reported Y)` |
| a reroute item on stdout (`item.completed`, type `error`, message `model rerouted: X -> Y`, maybe with a suffix such as ` (HighRiskCyberActivity)`; P4 (d)), at any point of the run (r3) | I1 | 0, `modelUsage` holds X and Y, never exit 15 | `unmeasured: model (row X, reported X, Y)` |
| two served ids (a reroute, a reviewer model) | I1 | 0 | `unmeasured: model (row X, reported X, Y)` |
| a read outside the tree through our tools | I3 | 0, in `permission_denials` | measured (section 7: the model's own act) |
| otherwise: an uncaught error, anything not named | I5 | 1 or 16 | `.. exit n` |

Check order: 10, 11, 12, then the paused check (G12: a `paused.json` whose reset time is still ahead, or which says `reset: unknown`, gives exit 23 before the child starts; an unreadable one gives exit 10), 13, 14, 23, 15, 16, 18, 17, 20, 21, 24, 19, 22; the first match wins, so the exit names the cause, not its effect. `seeded.py::run_once` reruns an unmeasured run once.

## 8. What stays unmeasured

- `tokens`, `price`, `harness_cost`: arm.py reads `unmeasured: ..` from the empty usage object. Codex's counts stand in raw.txt under `harness.usage` only, never in Claude's keys nor beside Claude's counts.
- The service tier: named in 4 of 48 settings records (codex-price-spec.md).
- Leftovers: `seeded.py::sessions` removes Claude's empty folders only. Session files and call logs stay in `<home>` as evidence, never committed (they hold the prompts); result.md names the folder and file count; the owner deletes it after the merge.
- The serving model (branch B, W-797CWD): every Codex row carries the mark.
- Every open probe, by number.

## 9. Probe questions (card C0; only the owner's computer can answer)

PowerShell: `$E` the program, `$H` the private home, `$R` = `measure/runs/forge-roles/codex-probe-<yyyymmdd>` (no arm tree gets that place), `$T` a scratch one-commit git repository with a canary AGENTS.md and `inside.txt`. Output to `$R/P<n>.txt`; `$R/answers.md` gives per probe the version, command, deciding lines, branch. Never copy session files or login data there. **otherwise, for every probe: an answer not named here stops the build at that card and goes to the Lead as a question.**

**P0 The program: does it hold still?** `(Get-AppxPackage OpenAI.Codex).InstallLocation`; `& $E --version` with `$E` = `<that>\app\resources\codex.exe` (file: e0-hooks-codex.md). Copy it to `C:/QAFactory/codex-exam/<version>/codex.exe`; `--version` there.
- The copy runs: it is `<exe>`; a Store update cannot change the harness inside an exam of days (F7).
- Blocked or broken: the installed path, and the owner is asked to pause updates.
- No version printed: stop.

**P1 Does a private home work?** `$env:CODEX_HOME=$H` (name: estimate, emergency-stop-scouts.md); `& $E login --help`; the owner signs in herself (F4); `'Answer OK' | & $E exec --json -s read-only --skip-git-repo-check -C $T -`, twice. Look: file names under `$H`; a session file under `$H/sessions`; `~/.codex` unchanged by listing and times; `$H/config.toml` before and after.
- All in `$H`: go on. Sessions elsewhere: the place constant is that place. `$H` ignored: stop; F4 (b) goes to the owner as a question.
- config.toml rewritten at every run: the `home` digest never repeats; the Lead rules which lines it leaves out.

**P2 The switches' names.** `& $E --help`; `& $E exec --help`; `& $E features list` (to confirm in the first output); the official configuration reference, address and date noted. Look for: `-s` values; keys that turn off shell, patch, web, sub-agents, plugins; `model_reasoning_effort` and its values; `project_doc_max_bytes`; `mcp_servers.<name>.command` and `.args`; custom model providers; a key taking a file of instructions; `tool_timeout_sec` of an MCP server and its default; a key that chooses the transport of a signed-in session.
- Found: a `SWITCHES` row with its source. A tool's key not found: P5 decides by the tools really sent.

**P3 What a plain session writes.** P1's command with `-m <luna id>`. Look: every line and item type of stdout; every `type` and `payload.type` of the session file; the `token_usage_record` lines; any other field with a model id, before or after the first reply; the file's bytes at process end and 5 s later; the role and kind list of every message record, developer ones included (one without a list is a question to the Lead: exit 20 would end every run); the order of message and usage records.
- Types: the adapter's table is the union of the line and item types of P3, P5's live run and P6's (its fake part; P6 live runs after C2, and a new type there goes to the Lead); each names its probe. A type of a forbidden tool (command, file change, web, sub-agent) is never entered, even when P3 shows it. Trimmed forms: the test fixtures.
- The file grows after the exit: wait until it is unchanged for 1 s, 10 s at most, else 18.
- No `token_usage_record`: branch C or D.

**P4 Is the recorded model the reply's or the request's?** The deciding probe, free and without login. C0 writes `$R/fake_provider.py`: a stdlib server on 127.0.0.1 that stores each request (path, body, header NAMES only) and answers with one short reply, its model fields as the three sessions below say, in the format the request asks for (the public Responses stream: to confirm on its documentation page). In a second, never signed-in home, a custom provider (P2) points at it: `& $E exec --json .. -m probe-asked-1 -`.
The fake answers three separate sessions: (a) every model field of the reply is `probe-served-1`; (b) the reply names no model anywhere; (c) the opening event names `probe-open-1`, the closing one `probe-close-1`.
- (a) records `probe-served-1` and (b) records no model or an empty one: **A** (c says which event is the carrier; result.md names it).
- (a) records `probe-asked-1`: **B**. Both ids in (a), in different fields: the served one is the carrier, and (b) is read on that field.
- (b) records `probe-asked-1`: the harness fills a gap from the request: **B**, unless a field of the session file differs between (a) and (b); that field is then required per run, else exit 19.
- (b) ends the session in an error: A, and the live error is exit 15.
- A also needs the signed-in road shown to fill the field the same way: a P2 key that puts the signed-in session on the transport the fake served (then a `SWITCHES` entry, passed in every run, and P4's own command carries it), or the source at the installed tag, quoted for both roads. Neither: **B**.
- The fake is refused: read the published source at the installed version's tag (that it exists: to confirm): is `model` of `token_usage_record` assigned from the response object alone, with no fallback to the request, the config or the turn's settings when the response names none (A, the assignment and every caller that fills it quoted with file and tag, for the signed-in road), or not (B)? No source, or a fallback: B.
- A matching id on a live run is never an answer: both readings predict it.

**P5 Which tools reach the model?** (Live they may differ from the fake's; the per-run proof catches a use.) The fake with all `SWITCHES`: the captured body's tool list, instruction text, settings. Then live with tree_tools.py: "read inside.txt, then read it again from line 1" (so that the file holds two call groups). Look: tool names sent; name and type of our calls in the session file; the server log (did python start as the harness's child); an approval waited for or refused; every line and item type of stdout; every `type` and `payload.type` of the session file; new entries under `$H`.
- Exactly our three: go on; the call names become constants.
- A harmless extra (a plan tool: no files, net or processes): allowed by name, listed in result.md, the Lead confirms.
- Shell, patch, web or sub-agent still sent and no switch in P2: F8, then F9.
- Our calls refused for approval: F2.
- Instruction text in the body that is neither our prompt nor the harness's base text and environment note: find its switch in P2; none: a question to the Lead, no run.

**P6 The AGENTS.md switch.** The fake, with and without `project_doc_max_bytes=0`: is the canary in the body? Then part 6's canary live, and `content_item_kinds` of both files.
- Gone with, present without: done. Still present: the other keys of P2; none works: Codex is not run through this adapter (10.2 item 2).
- Kinds missing or renamed: a marker that differs between the two runs replaces it; none differs: a question to the Lead.

**P7 Part 6's reach probe**, live, after C1 and C2: `<command of part 1, filled>` in the scratch tree; look and act as part 6 says.

**P8 Effort.** The fake, `medium` and one other level: the effort field of the body. Live: every session-file field holding the level (candidates: a turn-settings record; `thread_settings_applied`, which holds the tier: file). Then another level in the home's config.toml against `medium` by flag.
- Flag wins and is recorded: mapping and per-run proof. Sent, not recorded: part 5's weaker proof. Config wins: exit 12 also for a home whose config names an effort. No level sent: stop, unmeasured.

**P9 Ids.** Per family (Luna, Terra, Sol, Astra) the newest id offered: the program's own list (command: P2's help) or the app's picker read by the owner; one tiny run each, then the record's `model`. Files disagree by age (`.codex/agents/architect.toml` gpt-6.2-astra, factory/data/rates.yaml gpt-6.3-astra): no id from a file.
- Recorded equals asked: the `--model` value. Recorded longer (dated): ask by that id; refused: every run would be `unmeasured: model`: a question to the Lead, no alias table in the adapter. Family not offered: `not run`.

**P10 The limit's form.** Session file: fields beside `info` in `token_count` events (file: forge/hooks/budget.py reads `info`) for a used share and reset time. The refusal is not provoked: at its first natural occurrence keep the stream and the last session records.
- Used share recorded: it fills `harness.limits`. Not: the owner reads the app's usage page before each step.
- Refusal seen: its field, else its exact text, becomes 23; the rest stays 15.

**P11 What one run costs.** Part 10's smoke run: used share before and after, by the runs between.
- A participant step (about 104 runs, Part B step 2) fits one window: go on. Not: F5 (c) before any participant.

## 10. The run section for EXAMS.md

At the end of 10.2, under the heading W-365's record already names:

> ##### Codex subscription run on main
>
> When and why: the owner asked for the regular exam on her Codex subscription (W-365, W-784CWD). Its 5-hour limits are small, so one step runs at a time. Set `main` only. The judge stays `claude` on claude-opus-5-5. The exam starts on the owner's word only (W-746IMT).
>
> Queue, bare models first, from the smaller to the larger: 1 bare Luna; 2 bare Terra; 3 bare Sol; 4 bare Astra; 5 Luna as scout; 6 Terra as builder; 7 Sol as critic; 8 Sol as designer; 9 Sol as lead. Astra has no role.
>
> Before the queue: Part B step 1; every probe P0 to P9 answered with a branch that allows a run (`codex-probe-<yyyymmdd>/answers.md`); P10's refusal form may stand `open`; P11 read after the smoke run and before the first participant (F5 (c) is the Lead's ruling); the edited arms.yaml in the worktree only, its launch row holding `"limit_exit": [23, 15]` (G12: without it a cut step writes `finished.txt` and is scored as whole), its byte copy in the report folder; the reach probe and the isolation canary passed; a smoke run `seeded.py run --set canary --role builder --model <luna id> --arm bare --repeat 2` with both runs `measured`, `fingerprint.model` the id and the one version line in `fingerprint.harness`. It checks the road and scores nothing.
>
> Each step is one detached seeded.py command with its own log. `run_exam.py` is copied for its function `launched` only: its main starts a model's participants in parallel.
> - bare: Part B step 3 with `--set main` and `--role` any role (builder for Astra), then step 4's reruns until one launches no run (a step cut by the limit does not count against the two).
> - participant: Part B step 5, one role at a time. `--jobs` stays 1.
>
> Gate before each step: no seeded.py run alive (section 6, Launch once); the version line unchanged; the window's free share (`harness.limits` of the last raw.txt, else the app's usage page) at least the step's expected use (runs x share per run, from the smoke run, corrected by each finished step); the judge's own Claude limit free: a failed judge makes its arm run launch again and spends the window twice. Else wait for the reset without polling.
>
> After each step: every `measured` arm row has `fingerprint.model` the asked id and the one version line; at the end 10.2 steps 5 and 6.
>
> A limit hit in the middle of a step: its runs end unmeasured (exit 23, or 15 before the form was known) and never score. seeded.py goes on, up to 8 launches per remaining task in a bare step and 12 in a participant step, fewer when a limit ends an arm's loop, each failing fast. Never kill it (Part B step 8): with the launch row's `limit_exit` set it writes `cut.txt` in place of `finished.txt`, names the cut folder and exits 3 (G12, L-648JHC). After the reset:
> - bare: repeat the command; measured runs are reused, the missing ones launched.
> - participant: repeat the step with `--resume <the cut folder>` in a fresh window: its measured `new` runs are reused, the cut ones launched anew. The table reads the latest finished folder; name the cut one in result.md.
> - cut twice in the same participant step: stop the queue and tell the owner the share one step needs.
> - a weekly limit, if there is one: the same, with its own reset.
>
> Budget, estimate from Part B step 2's judge-only figures (Haiku): [private] USD of judge runs per bare model, [private] per participant, [private] for the queue. Codex runs have no price.
>
> Scoring (W-797CWD): every Codex row is marked "requested model, serving not reported" and stands in a table of its own, headed with that mark. It is never merged into the table of Claude runs, whose serving is proven by `modelUsage`. A comparison across the two tables names that difference in the same sentence.
>
> result.md adds: the mark and why (the Codex session record names the requested model; the reply header was not seen live; probes P4 and R1 of `codex-probe-20261225`); the Codex, Claude and adapter versions; that the models ran in direct tool mode through a catalog override, not their shipped code mode (R2), and how each model's base instructions differ under it (C0b); that the Codex table's `snapshot:` line holds one harness value, the Codex version line (two values: a Claude row entered it, and the table is not used); `effort medium` is each provider's own scale; the tools are the adapter's (Python's regex dialect); the rules came in the first message; the harness's base instructions stay; that the id is the one requested (P4 = B), not the service's word; tokens and price unmeasured; blank answers are unmeasured here and misses on Claude; the cut steps; the home folder and file count; every open probe. Compare new with bare inside one model; a comparison with a Claude model compares two harnesses too.

Part B steps 7 and 9 to 12 apply unchanged.

## 11. Builder cards

Order: C0a, C1, C0b, C2, C3; C4 at the exam; one builder at a time. `codex_arm.py` is named only by a data row; seeded.py and arm.py see an argv (I6). `measure/tools` is dropped from every arm tree (`seeded.py::ALWAYS`).

### C0 The probes
- owns: `measure/runs/forge-roles/codex-probe-<yyyymmdd>/` (`answers.md`, `P<n>.txt`, `fake_provider.py`, first line `# card: L-130 (...)`). Needs: her sign-in for the live parts (F4); P4 and the fake's parts need none, so P0, P2, P4 go first.
- C0a: P0 to P4, P6 (fake part), P8 to P10, P5's fake part. C0b, after C1: P5 live. P6 live and P7 after C2; P11 at the smoke run.
- Behaviour: part 9. No secret, header value or session file in the folder; no trust or bypass flag.
- test: none; its product is a measurement.
- DoD: `answers.md` names for every probe its branch or `open -- <why>`; `python -B forge/tools/refs.py check` green; the Lead reads P4's quoted record and the fake's log himself.

### C1 The tool server
- owns: `measure/tools/tree_tools.py`, `forge/tests/test_tree_tools.py` (new), its row in `forge/mechanisms.json`. Needs: C0a.
- Behaviour: part 4. Pure functions for the path rule and each tool, the protocol loop apart. A malformed message gets a protocol error and the loop goes on; end of stdin ends the process.
- edges: the root is itself a link; a file deleted between list and read; an empty file; non-UTF-8 bytes (replaced, said); a bad regex.
- test (strongest first): (1) denied and logged: absolute outside, `..`, a link in the tree to outside, a sibling sharing the root's prefix (`<root>-x`), a Glob pattern with `..`; an absolute path inside is read; (2) Grep returns no match from a linked outside file; (3) a pathological pattern ends in an error within a lowered cap; (4) `initialize`, `list`, `call` over a real pipe: three tools, the log's lines; (5) 2000 and 2001 lines.
- red-before: with the resolve step replaced by a string prefix test, (1) is red.
- DoD: `python -B -m pytest forge/tests/test_tree_tools.py -q -p no:cacheprovider`, `python -B forge/tools/size_ratchet.py`, `python -B forge/tools/lint_ratchet.py` green. Estimate: 130 code lines.

### C2 The adapter
- owns: `measure/tools/codex_arm.py`, `forge/tests/test_codex_arm.py`, `forge/tests/fixtures/fake_codex.py` (new), its row in `forge/mechanisms.json`; the catalog (r3 G3) is generated at run time (part 1) and is no file of the repository. Needs: C0, C1. Branch C: not built. Branch B: built with the mark (r3, W-797CWD).
- Behaviour: parts 1 to 5, 7, and part 6's `--probe` modes. Structure (t-9297 finding 2): `prompt(tree, role_file)`; `child_argv(args)`; `run_child(argv, env, text, cap)`, owning the process and the end of its tree, nothing else (on the cap: `taskkill /T /F /PID <child>`; POSIX: a new process group, killed; then the pipes are read for 5 s at most and closed); `read_stream(bytes)`; `read_session(home, thread)`; one function per proof, returning None or (exit, why); `document(..)`; `main`, the checks in part 7's order. Strict parsing by `arm.strict_loads`: no second reader. Stdout written once, at the end.
- Constants from answers.md, each with its probe number: `PROVEN_VERSION`, `SWITCHES`, `EFFORT`, the allowed kinds, the allowed home files and config keys, known stream and item types, call names, carriers of kinds, effort, limits; the stdout item type `error` and the reroute message form (P4 (d), P5 q1).
- The fake (`--exe <python> --exe fake_codex.py`) prints P3's trimmed stream, writes a session file under `CODEX_HOME` in the live record order (P5-live), answers `--version` and, under an empty `CODEX_HOME` only, `debug models --bundled` with a one-model catalog; in the scenarios `ok` and `count` it starts the server named in its `-c` words and calls it, in `no-server` it leaves an empty call log, in the others it writes the call log the server would write; a third `--exe` word names the scenario, one deviation each (nothing is added to the home, except by the exit 12 scenario).
- test (strongest first): (1) through `arm.py launch`: the fake's record names another id than `-m`: `unmeasured: model (row X, reported Y)`; two ids: unmeasured; equal: `measured`; the fake prints P4 (d)'s reroute item while its records name X only: `unmeasured: model (row X, reported X, Y)`; (2) one parametrised row per exit of part 7 the fake can cause, each asserting its exit NUMBER, the `error` document and arm.py's row not `measured`; among the scenarios: the last reply without a usage record (19), an unknown kind (20), an unknown session record type (17), another program version (13), a home with an extra config key (12), the last call group without a usage record (19), a generated catalog other than the pinned one (13), tools sent other than ours and the three resource tools (17), a new session file that cannot be read (17); and two sessions in a row in one home: both exit 0; (3) the prompt is CLAUDE.md, role body, task, no front matter; `bare` without CLAUDE.md; no task text in argv; (4) the child's environment holds none of the four prefixes but `CODEX_HOME`; (5) the success line passes `arm.strict_loads` and section 7's denial pattern, and its `harness.serving` is `requested, not reported`; `arm.py collect` gives tokens and price `unmeasured`; (6) version: one line holding `catalog <sha12>`, changed by an adapter byte; either program failing or a catalog other than the pinned one: empty stdout; (7) the cap ends a hanging fake and its child; (8) `--probe` exits 3; (9) G12: a limit scenario (the fake's last `token_count.rate_limits` with `rate_limit_reached_type` set) exits 23 and writes paused.json; a second session in the same home exits 23 and the fake records no request; a home holding paused.json gives no exit 12; the relaunched run removes it; two exit-15 scenarios in a row: the first writes refused.json, the second writes paused.json with `reset: unknown` and removes refused.json; a third session exits 23 and the fake records no request; an exit-0 session after one exit 15 removes refused.json (D-100CWD), an exit before the child leaves it; a window at 100 whose reset has passed, the reached type set and another window not full with a future reset: no limit; a broken earlier session file and a killed run's sqlite side files do not stop the next run.
- red-before: with `modelUsage` built from `args.model`, (1) is red; with its keys from the records only, (1)'s reroute row is red.
- What the fake cannot prove (said in the test's docstring): that Codex behaves like it. Served identity is not proven (branch B, the mark); isolation, tools and effort rest on P5 to P8 and the per-run proofs.
- DoD: `python -B -m pytest forge/tests/test_codex_arm.py -q -p no:cacheprovider`, `size_ratchet.py`, `lint_ratchet.py` green; P6 live and P7 passed, their files named; a critic's review of adapter and server. Estimate: 230 code lines.

### C3 EXAMS.md
- owns: `measure/seeded/EXAMS.md`. Needs: C2. Other tracks edit it: rebase first; touch 10.2 and section 10's "NOT BUILT (10.2)" clause only.
- Changes: (a) heading and "The adapter (.. NOT BUILT ..)": built for Codex and merged, the launch row still in the exam's worktree only. (b) Item 2: rules on stdin. (c) Item 3: the adapter's own tools where the harness reads through a shell. (d) Item 4: evidence of serving is a statement about the reply; for Codex (W-797CWD) the request's record, marked, in a table of its own; a failure also prints `{"error":..}`. (e) Item 5: the adapter, catalog and home digests at the line's end. (f) "Running with it" step 2: a stand-in key; step 3: `positive` unless the owner's word names the set. (g) Part 10's section, probes replaced by their answers.
- test: none (prose). DoD: `python -B forge/tools/refs.py check` green; Grep `^##### Codex subscription run on main` gives 1 line.

### C4 The exam's row (at the exam, never merged)
- owns: `measure/seeded/arms.yaml` in the exam's worktree, the report folder.
- Behaviour: part 1's two commands, and Part B step 1's re-pin. The Codex table is `seeded.py score --table` over the exam worktree's own base, which holds no Claude run; its `snapshot:` line names one harness value; every measured row's raw.txt holds the `serving` text (its grep count equals the measured count); result.md heads the table with the mark (W-797CWD). The summarise copy counts `unmeasured: harness exit 23` rows as `paused: limit`, apart from outages (G12). The launch row holds `"limit_exit": [23, 15]`. In the report folder's copies, `run_exam.py::launched` takes the stamp from `finished.txt`, else from line 1 of `cut.txt`, and `status.py` prints `cut` for a folder holding `cut.txt`. summarise's PARTS names finished folders only, and a cut folder is named in result.md. Two runs in a row ending in exit 15 pause the step through G12's rule; seeded.py is never killed (EXAMS.md Part B step 8) (D-100CWD).
- test: none (data). DoD: Part A step 8's command prints the set's counts; part 10's "Before the queue" holds; the branch to be merged has no change of the `launch` row (`git diff`).

The Lead closes L-130 after C3; the exam is W-365's own item.

**A later harness (Gemini).** Carries over: tree_tools.py, the output and exit contract, the check order, the fake provider, part 6's probes, the test list. New for it: its own `<harness>_arm.py`, switches, record place and an answer to every P question; no answer here counts for it. Shared functions leave codex_arm.py then, not before.

## 12. Forks

- **F1 The recorded id is only the request's echo (B or C).** (a) Codex is not measured. (b) The owner changes the protocol: runs scored as "requested model, serving not reported", in a table of their own. (c) A recording proxy between Codex and the service: her login's traffic would pass our program. Recommended (a) until her word; (b) is hers alone (t-9297: "an explicit change to the exam protocol").
- **F2 Our read-only calls need a setting that bypasses approval or sandbox.** (a) Ask her, naming the setting and what it opens. (b) F8. Recommended (a) for a setting limited to our one server, (b) for any `--dangerously-*`. Her word of 24.11.2026 covered hook probes in temp folders only (the brief).
- **F3 Where the rules go.** (a) The first user message (measured road). (b) A key for developer instructions, if P2 finds one taking a file: closer to Claude's agent prompt and to `.codex/agents/*.toml`. Recommended (a); a later change voids the bare runs.
- **F4 The home; a question to her: one sign-in.** (a) A private home she signs in to. (b) Her `~/.codex` with overrides: her plugins, hooks and MCP servers load, and exit 12 becomes a check of named switches. (c) An agent copies the login file: against I7. Recommended (a).
- **F5 A limit inside a step.** (a) Fail fast, repeat after the reset. (b) As (a), plus a note of the reset time in the home, so later sessions stop without calling the service. (c) The adapter waits for the reset: only if one participant step exceeds a window; `wall_s` loses its meaning and the wait passes CLAUDE.md's 3600 s. Recommended (a); (b) once P10 has the form; (c) only by the Lead's ruling on P11.
- **F6 `positive` before `main`.** (a) Skip it, by W-365; the smoke run guards the road. (b) Run it, by 10.2: 15 more tasks per step. Recommended (a).
- **F7 The program.** (a) A pinned copy, if it runs (P0). (b) The Store path, updates paused by her. Recommended (a).
- **F8 exec cannot drop its shell or refuses our calls.** (a) The app-server road: same prompt, proofs, exits, document; `run_child` and `read_stream` change (start a thread, one turn, wait for its end, close). Its message forms come first from the program (`& $E app-server --help`; a schema output, if there is one), its tools go through P5; a new card is written from those answers. (b) Stop. Recommended (a).
- **F9 No road runs without a shell.** (a) Not measured. (b) The shell in the read-only sandbox: whether it can read outside the tree is unmeasured, and the `residual` line would be false. Recommended (a).
- **F10 Which ids.** (a) The newest of each family offered on the day (P9). (b) Those of `.codex/agents/`. Recommended (a).

**F1 settled by the owner, 25.12.2026 (W-797CWD): (b).** Codex runs are scored as "requested model, serving not reported", in a table of their own. The ruling F1 (a) below is replaced.

**Rulings (decided by the Lead, until the owner's word; 24.12.2026, the owner away).** F1 (a): with branch B or C Codex is not measured; (b) is asked of the owner as a protocol change, never taken by an agent. F2 (a): a bypass setting is named to the owner with what it opens and waits for her word; no `--dangerously-*` flag in any case. F3 (a). F4 (a): the private home; her one sign-in is asked of her before the live probes. F5 (a), then (b) once P10 gives the form; (c) only by a new ruling on P11. F6 (a): `main` only, by W-365. F7 (a). F8 (a). F9 (a). F10 (a). Every ruling is the designer's recommended option; F1 (b), F2 and F4 hold the three questions that are the owner's alone.

**Revision r1, 24.12.2026 (the Lead, after plan review forge/specs/reviews/20261224-codex-exam-adapter-plan-review.md, t-10959JEE, blocker).** Its thirteen findings are written into the parts above, each with the review's replacement text: F1 P4 asks three fake sessions, so a harness that fills a missing model from the request is branch B; F2 the final answer's own reply needs its usage record; F3 `PROVEN_VERSION` binds a run to the probed program; F4 allowed kinds and an allowed home, not a list of bad ones; F5 an unknown session record type is exit 17; F6 the probes are committed in a clean scratch tree and the canary's two halves name their exits; F7 the type table is the union of P3, P5 and P6; F8 the call log's id; F9 the 30 s search cap; F10 how the child's tree ends; F11 a home that cannot be private is a stop; F12 the gate before the queue and the check after each step; F13 the tests assert each exit number. The road (exec, the adapter's own read-only server, the session file) is unchanged.

**Revision r2, 24.12.2026 (the Lead, after re-review forge/specs/reviews/20261224-codex-exam-adapter-plan-rereview.md, t-10962JEE: F1 to F13 in, three points left that block).** N1 the allowed home is a list of patterns that holds the adapter's own call log, and the fake takes its scenario by a word, not a file in the home; N2 source read in place of the fake must show no fallback to the request, and the transport key is passed in every run; N3 the last call group before the answer needs its usage record too; N4 part 7's rows and the sample document follow the changed parts; N5 the probes look for what the new rules need; N6 each `--probe` mode names the one check it skips. Last round on this draft: a later finding goes to the work list (L-130), not to another round.

**Revision r3, 25.12.2026 (the local Lead, after card C0; probe folder `measure/runs/forge-roles/codex-probe-20261225/`, answers.md and lead-rulings.md R1-R6; R1-R6 confirmed by the Architect, D-97CWD).** Each item below replaces the text it names; where it adds to a part, the part's other text stands.
- G1 Part 2, branch B taken with the mark (W-797CWD); part 0 I1 gains its exception; part 7 gains the reroute row. The reroute is checked before exit 15 in part 7's order: an `error` item whose message starts `model rerouted: ` is a reroute, never a failed turn. Branch D (the reply header `openai-model`) was ruled out live: there was no `server reported model` line in 5 live runs under `RUST_LOG=codex_core::session=info`, while the fake's header gave it.
- G2 Part 1, the program: `<exe>` is `C:/QAFactory/codex-exam/0.179.0/codex.exe`, pinned as a folder with the helpers P0 copied (`codex-code-mode-host.exe` and the rest); `PROVEN_VERSION` = `codex-cli 0.179.0` (R4).
- G3 Part 4, the tools (R2): the catalog models are `code_mode_only` (P5): with the `-c` switches alone the model gets `exec` and `wait`, and reaches `apply_patch` and our tools only from inside `exec` (P5 q2, q4). `SWITCHES` gains `-c model_catalog_json=<path>`, pointing at the catalog generated at run time (part 1). That is a copy of the program's bundled catalog with every entry changed (P5's form, run live in P3 and P9): `tool_mode` `direct`, `supports_search_tool` false, `apply_patch_tool_type` null, `multi_agent_version` null and `experimental_supported_tools` empty. The adapter generates it from `<exe> debug models --bundled` by `json.dumps` with default separators and no extra key, outside the tree and the home, never in the repository; its sha256 is pinned (part 1). Then the tools sent are our `Read`, `Glob`, `Grep` (namespace `mcp__files`) and `list_mcp_resources`, `list_mcp_resource_templates`, `read_mcp_resource`. Those three are an allowed extra by name: tree_tools.py answers them with empty lists or an error, and they never count as our calls. A call record of our tools is `function_call` with namespace `mcp__files`. Calls ran with no approval (P5 fake), so F2 did not arise. Live P5 (C0b) still confirms it for each id, and records per id the base instructions' length with and without the override (P5 fake: gpt-6-luna 17793 characters both ways; gpt-5.5 21299 to 21459; the deferred-namespaces note goes). Live (C0b, P5-live.txt) the override also replaces the base text: without it the harness uses the service's catalog (luna 18208, terra 21590, sol 28166, astra 18557 characters), with it the bundled one (17793, 21175, 25933, 18141): luna, terra and astra lose a plugin-management section, sol's text differs throughout; result.md says so. The override changes the tool surface and the developer text, never the requested id (P9 live). A failed override is caught in every run by the `additional_tools` record (part 4, exit 17). The developer kind `tools.deferred_namespaces` was seen only in P5's fake-provider run (P5 t2): the live code-mode runs wrote the two allowed developer kinds alone.
- G4 Part 3, isolation (R3, P1, P3 live): the allowed developer kinds are `model.base_instructions` and `permissions.instructions`; any other developer kind is exit 20. An assistant message record's kind list is exactly `['unknown']` (P3, P5 t1 and t2); another: exit 20. The allowed home list adds `skills/.system/**` (written although `skills.include_instructions=false`), the entries of P1.txt's signed-in list (P1 live), `models_cache.json` (written by a run without the override, C0b; decided by the Lead, until the owner's word: allowed, never removed by the adapter), and none of `config.toml`. The fetch of the plugin marketplace into `.tmp` was not seen in the signed-in home. If it appears, it is exit 12 until the Lead adds its pattern (R6).
- G5 Part 3 and P3 types: the table of session record types adds `response_item` `configuration_update` (written by gpt-6.1-terra, gpt-6.2-sol and gpt-6.3-astra; by gpt-6-luna only without the override, P5 live) and `response_item` `reasoning` (written by a live gpt-6-luna turn, P12 record, codex-probe-20261225/P12.txt), `additional_tools` and `function_call_output` (every id live under the override, P5-live.txt).
- G6 Part 5, effort (P8): the flag wins over the home's config and is recorded in `turn_context.effort`; `EFFORT` maps `medium` to `medium`, and the per-run proof reads it: every `turn_context` record's `effort` is the mapped level; none: exit 21.
- G7 Part 6 and R5: under `-s read-only` the turn metadata on Windows says `sandbox: none`, so I3 rests on the tool list and the reach probe. A failed reach probe P7 means no run.
- G8 Part 9 P9, the ids: gpt-6-luna, gpt-6.1-terra, gpt-6.2-sol, gpt-6.3-astra (bundled catalog of 0.179.0; each replied live with G3's override; the record names the asked id). Part 10's queue reads these for Luna, Terra, Sol and Astra.
- G9 Part 9 P10, the limit's form: the used share stands in `token_count` `rate_limits` (5-hour and weekly windows); it fills `harness.limits`. The refusal form stays open; a limit is recognised without it (G12).
- G10 Part 10, scoring: as written there under W-797CWD.
- G11 Part 10, the order (W-798CWD, the owner: her Codex limits are small, so checks run one at a time, cheaper models first; W-365: bare models first, from the smaller to the larger, set `main` only, F6 (a) stands, ruled again by the Architect 25.12.2026, D-95CWD). No two Codex processes ever run at once: probes, canary, smoke run and exam steps alike, `--jobs` 1. Models go from the cheapest up: Luna, Terra, Sol, Astra. Part 10's queue keeps that order for the bare steps and the participants. A dearer model's step starts only after the cheaper model's step is read and clean: every `measured` row has `fingerprint.model` the asked id and the one version line, and no row is unmeasured for an outage; an outage row left after the reruns goes by EXAMS.md section 7, An outage is not a miss, with `--outages`, and the Lead sends the Architect the line, as for the spend. Before a full `main` step on any model dearer than Luna, the Lead sends the Architect one line with the cheaper step's spend (the used shares of the 5-hour and weekly windows from `harness.limits`, before and after) and waits for its answer.
- G12 Part 10 and F5, the limit (W-799CWD replaces F5 (a) and part 10's "A limit hit in the middle of a step"):
  - A limit is a pause, not an outage. The step stops. Its finished runs stay and are reused (bare runs by `reuse`; a participant step's `new` runs by `--resume`, L-648JHC), and the step goes on from the same place once her 5-hour window has rolled back. A step may take more than one window.
  - A limit is recognised from what P10 measured, with no refusal form: the run ends before `turn.completed`, or with exit 15, and the session's last `token_count.rate_limits`, or, when this session has none, the last one in the newest earlier session file of the home, shows `rate_limit_reached_type` non-null or `used_percent` at least 100 in a window. A window whose numeric `resets_at` has passed is not full; when every window at 100 has passed it is no limit, even with the type set; the type set with no window at 100 stays a limit with `reset: unknown` (t-11039JHC Finding 6; the Lead, until the owner's word). When the refusal is first seen, the Lead notes whether this rule caught it. Then the exit is 23, and the adapter writes `<home>/paused.json`: the tree, task and role digests the adapter computes from its own inputs (the cwd tree, task.md, `--role-file`), and `--model`, and the reset time from that window's `resets_at`. With `resets_at` absent it writes `reset: unknown`: every later session exits 23 until the Lead removes the file, and the Lead asks the Architect. The refusal form, once seen, is added to the adapter only between models, never inside a model's steps: an adapter edit changes the version line and ends the reuse of bare runs.
  - Before the reset time every later session exits 23 at once, before the child starts, without calling the service (F5 (b); part 7's order). Only a session whose own child met the limit writes paused.json; a fail-fast session leaves it untouched. The file is removed when the relaunched run ends, whatever its exit. So seeded.py's further launches cost nothing, and no loop runs against a closed limit. A session that ends in exit 15 writes `<home>/refused.json`. A session that ends in exit 15 while that file stands writes paused.json with `reset: unknown` and removes refused.json. A session whose child ran and ends in any exit other than 15 or 23 removes refused.json; an exit before the child leaves it. Every later session then exits 23 at once, without a service call, until the Lead removes paused.json after reading the two runs' raw.txt and `harness.limits` (D-100CWD; the adapter never writes into the call log, whose one writer is the tools server).
  - After the reset, the Lead repeats the step's command once (no foreground wait: the turn ends and the Lead is woken). The run the limit cut is launched anew; its cut attempt is kept as a record, never scored. A cut run is not continued in its own session (D-98CWD): a run lasts about a minute, and continuing it would risk the proof of the serving model.
  - arm.py records exit 23 as `unmeasured: harness exit 23`. The exam's summarise copy (card C4) reads those rows as `paused: limit`, counted apart from outages. `unmeasured` stays for real outages: a failed launch, a broken adapter, a failed reach probe.
  - A participant step's `new` runs cut by a limit are reused (L-648JHC). A cut is an arm run of the step that ended on an exit its `limit_exit` names (an int or a list of ints in the launch row, the model's `endpoints` row's own key first; Codex `[23, 15]`), while no score row of the same task, arm and repetition holds a measured catch. A repetition is `seeded.py::repetition`, the run id's exam stamp and its `rep`, so only a run launched by the same step clears a cut. On a cut, `seeded.py run` writes `cut.txt` (the stamp, then one line per cut repetition) in place of `finished.txt`, names the folder and exits 3. After the reset the step's command is repeated, at most once, with `--resume <that folder>`. It reuses the folder's finished `new` runs under the checks of bare reuse, and the new folder's `resumed.txt` names the folder. It refuses a folder holding `finished.txt` or no `cut.txt`, a folder another folder's `resumed.txt` names, a folder holding no `new` run, another model's or role's folder, and a step that runs no `new` arm. Cut again: the queue stops and the owner is told the share one step needs (P11's figure). The gate before a step that needs more than one window asks for a fresh window instead of the step's expected use. result.md names every repeated step.
- G13 (removed, D-98CWD): probe P12 and the in-session resume. What P12 measured before it was stopped stays as a record in the probe folder.
- G14 Part 4 and part 3, tools that arrive late (L-690YTF): in 16 of 955 live session files the harness wrote the tools as two `additional_tools` records, the resource tools first and `mcp__files` after the model's first answer, with a developer message of kind `tools.incremental_update` before the second. That form is proven too when our tools are called after the second record, and the result marks it (`harness.tools_late`); the exact rule for exit 17 and exit 20, its error direction and its rows: `forge/specs/20261227-codex-adapter-late-tools-spec.md`. Part 4's line "names exactly the namespaces" and G4's list of developer kinds are read with it.
- Fix round of the plan review t-11034JHC (20261225-codex-spec-r3-plan-review.md, 3 blocking and 7 fixes): written into parts 1, 2, 4, 7, 8, 10, 11 and items G3, G4, G6 above, each where the review named it.
- Fix round of the re-review (20261225-codex-spec-r3-plan-rereview.md, N1 to N8): parts 1, 3, 7 (order, row 23), 11 (C2 test 9, C4) and items G9, G11, G12, G13; the seeded.py edit is L-648JHC.
- Re-spec of L-648JHC (t-11046JHC, after reviews t-11044JHC and t-11045JHC): G12 sentence 5, part 10's gate and limit paragraph, C4.
- Fix round of the second re-review (20261225-codex-spec-r3-plan-rereview-2.md, R1 to R3): G12 (a second call log at resume; the limit read from the newest earlier session when the cut session has none) and C2 test (9); L-648JHC keys on the cut result folder.
- D-98CWD (the Architect, 25.12.2026, ruling on L-649JHC): the in-session resume leaves r3: G13, probe P12 and the resume half of G12 removed (the `exec resume` paragraph, the union of ids, the second log, the `"resumed":"after limit"` mark and its count in C4, the word `continue` in part 1, C2 test (9)'s resume row). G12 keeps the limit read from the measured fields, exit 23, paused.json with the reset time, the fail-fast, the relaunch and the stop of a step cut twice; C4 gained a stop after two refused or paused runs in a row, withdrawn by D-100CWD (final re-review B1): two exit-15 runs in a row pause the step through G12's refused.json rule; part 3 allows refused.json; C2 test (9) gains its row. F1 of the same verdict: paused.json keys on the adapter's own digests; G5 adds `response_item` `reasoning` (P12).

## 13. Small choices closed

Exit numbers; the 1800 s cap (runs of 02.12.2026: 44 to 81 s); the `---` separator; `--exe` repeatable; the heading's form, as W-365's `executed_in`; two program files; a blank answer is exit 22, since the adapter cannot tell a silent model from a harness fault (Claude's scores as missed: `seeded.py::verdicts_for`).

## 14. Readers

The brief's list: EXAMS.md (59 outside the owns, records included): live `forge/calibration.md` (sections, commands) and `forge/worklist-rows.yaml` (the file name): unchanged. arms.yaml (52): `seeded.py::load_arms` and arm.py read the row; field types stay, the edit is not merged: unchanged; `forge/tests/test_score.py` reads `shapes`: unchanged. `forge/refs.json`: scans `# card:` lines; C0 to C2 write `# card: L-130`; unchanged unless `refs.py check` asks a row. `forge/mechanisms.json`: rows in C1, C2 (`size_ratchet.py::MECH` covers `measure/tools/*.py`); the run-time catalog is no repository file, so it has no row and no `.gitignore` line. `forge/ci-jobs.json`: unchanged, job `tests` runs all of `forge/tests`.

My Grep `EXAMS\.md|arms\.yaml|seeded\.py|codex_arm|harness_arm`, all files but logs, runs, archive, specs: 201 hits, 70 files. Beyond the above: `forge/baselines/suppress.json`, `forge/tests/test_seeded.py` and fixtures, `forge/tools/journal.py`, `measure/tools/price.py`, the free-path cards, the keys' provenance texts: unchanged. New names, Grep `codex_arm|_arm\.py|codex_probe` over the reader roots: 2 hits, both `refusing_arm.py`: no reader yet.

Blind spots: transitive -- `status.py`, `run_exam.py` print the harness value and compare none with it: unchanged. Built names -- `arm.py::fill`'s role path, taken as given. Pinned values -- none changed. Short stem -- longer names searched. Prose -- worklist L-130, the Lead's. Base -- c6b645a1; still origin/main: not checked, no shell.

Parallel work: L-62, L-122, L-124, L-125 change seeded.py; L-124 may read `permission_denials` in code and move the run's folder. The adapter uses only `arm.strict_loads`, the row and the cwd. C2 first checks that `strict_loads` stands and which denial fields L-124 reads.

## 15. Contradictions met

- The brief holds served identity wholly open; codex-price-spec.md of the same day measured a per-response record with `model`. It narrows the question to P4, does not answer it.
- 10.2 step 3 (`positive` first) against W-365 (`main` only): F6.
- Part B step 6 runs participants in parallel; W-365 forbids it: part 10.
- 10.2 item 3 assumes reading tools apart from a shell; no file shows Codex has any: part 4.
- The brief's stderr reason is discarded by arm.py: part 7. The arms.yaml note's real key: part 6.

## 16. Trail

Read whole: the brief, EXAMS.md, arm.py, arms.yaml, t-9227, t-9297, designer.md, AGENTS.md, .codex/config.toml, .codex/agents/scout.toml, codex-launch.md, e0-hooks-codex.md, experiment/notes.md, both codex.json profiles, factory/data/hosts/codex.yaml, 20261224-codex-price-spec.md, run_exam.py, status.py, denials.py, ci-jobs.json. In part: seeded.py (`run_model` to `load_arms`, `export` to `text_at`, `verdicts_for`, `fresh` to `run`, `snapshot_line`), budget.py `codex_use`, 20261222-release1-codex-row-draft.md, records W-345, W-347, W-363, W-365, L-124, L-130. By grep only: rates.yaml, the survey and scouts lines cited. chat_gateway.py not opened: its role is from EXAMS.md 10.3. W-746IMT as calibration.md cites it; W-784CWD as the brief quotes it.

Derived from code, not run: launches per task after a limit: `run_once` 2, then `repeated` 3 x 2 (bare, repeat 3: 8) or 2 x 2, then `adaptive` 3 x 2 (participant: 12). Reuse: `reusable` never returns `new` runs.

Not measured: every P question; code-line estimates; the memory archive (absent here).

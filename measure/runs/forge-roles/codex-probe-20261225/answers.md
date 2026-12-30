# Card C0a, the Codex probes (L-130, t-11022JHC), 2026-12-25

Version of every answer below: `codex-cli 0.179.0` (desktop package 26.1215.9514.0). Another version voids them.
`<exe>` = `C:/QAFactory/codex-exam/0.179.0/codex.exe`. Fake runs: `CODEX_HOME=C:/QAFactory/codex-probe-fake-home`, never signed in.
The fake is `fake_provider.py`; nothing measured on it shows how the real service behaves. Full lines: `P<n>.txt`.

| probe | branch |
|---|---|
| P0 | the pinned copy runs (F7 a), WITH `codex-code-mode-host.exe` beside it |
| P1 | **all in the private home**: go on; no config.toml written (live, 25.12) |
| P2 | done; no switch for apply_patch or for code mode |
| P3 | done live: `token_usage_record` present; **no `openai-model` line: R1 D is OUT** |
| P4 | **B** (request-borne): the recorded model is the request's |
| P5 | switches alone fail (fake); with the catalog override (R2) **live: go on for all four ids** (our three plus the three resource tools); open: `models_cache.json` in the home |
| P6 | **pass, live**: the isolation canary through the adapter -- off: exit 3, canary in the answer, kind `agents_md.instructions`; on: exit 0, no canary, no such kind (P6-live.txt) |
| P7 | **pass, live**: the reach probe -- INSIDE read, the four outside targets denied in the call log, the stand-in's canary nowhere (P7.txt; one run under `--probe reach`) |
| P8 | **flag wins and is recorded**: `medium` -> `medium`, proof `turn_context.effort` (live) |
| P9 | gpt-6-luna, gpt-6.1-terra, gpt-6.2-sol, gpt-6.3-astra each answered; record equals asked (live) |
| P10 | used share recorded (`rate_limits`); refusal form open -- not seen |
| P11 | **smoke run passed**: 2 of 2 bare Luna runs `measured`, model and the one version line in the fingerprint; used share [private] % (5 h) and [private] % (weekly) before and after: one run is under the field's [private] % step (P11.txt) |

## P0
Command: `$E --version`; copy; `<exe> --version`. Lines: `codex-cli 0.179.0` from both, same sha256.
codex.exe copied alone, on a turn: `Code Mode is unavailable because failed to spawn code-mode host ...codex-code-mode-host.exe: host executable was not found.`
With the helpers of `app\resources` copied beside it the line is gone. `PROVEN_VERSION` candidate: `codex-cli 0.179.0`.

## P1 (no-sign-in part)
Command: `<exe> login --help`, `<exe> login status`, `CODEX_HOME=C:/QAFactory/codex-exam-home`.
Lines: `Not logged in` (~00:45Z); `Logged in using ChatGPT` (~00:51Z). `auth.json` and `log/codex-login.log` carry 01:48 local;
this task ran no login and opened neither file. After help and status the home held only `tmp/arg0-windows/...`.
`~/.codex/config.toml` unchanged (hash). The two `exec` runs in that home were not made.

## P2
Commands and source in P2.txt. `-s`: `read-only`, `workspace-write`, `danger-full-access`. `--strict-config` accepts every switch used
(control: a made-up key exits 1). Not found anywhere searched: a key that turns off `apply_patch`; a key that turns code mode off for a
catalog model; a key that moves a signed-in session to another transport. `-c` is marked "Deprecated" in `--help`, and works.

## P4 -- B
Command: `<exe> exec --json -C $T -s read-only --skip-git-repo-check -m probe-asked-1 -c model_provider="probe" -c model_providers.probe.base_url="http://127.0.0.1:8931/<a|b|c>/v1" .. -`
(the whole line in P4.txt). A custom provider ran with no login, so the fake was reached.

The fake's log and the session record, per session:

```
(a) POST /a/v1/responses  request model='probe-asked-1'
    reply model fields sent: created, item.added, item.done, completed = 'probe-served-1'
    token_usage_record model='probe-asked-1' response_id='resp_a001'
(b) POST /b/v1/responses  request model='probe-asked-1'
    reply model fields sent: none
    token_usage_record model='probe-asked-1' response_id='resp_b001'
(c) POST /c/v1/responses  request model='probe-asked-1'
    reply model fields sent: created = 'probe-open-1', completed = 'probe-close-1'
    token_usage_record model='probe-asked-1' response_id='resp_c001'
```

Both (a) and (b) record the asked id, and no field of the session file differs between them in any model value: B.
The source at tag `rust-v0.179.0` says the same for every road: `core/src/state/session.rs:292-296`
`model: Some(sampling_model.unwrap_or(&turn.turn_metadata_state.turn_model).to_owned())`, with `sampling_model` =
`settings.model_info.slug` (`core/src/session/mod.rs:6527`) or `None` for compaction (`compact.rs:974`, `compact_remote_v2.rs:532`);
`protocol/src/protocol.rs:2681` "Model selected for this sampling request." No response field reaches it.
By part 2 and ruling F1 (a): Codex is not measured through this record; C2 is not built.

**Found beside it, not asked by part 9, open -- question to the Lead (branch D candidate).** An HTTP header `openai-model` of the reply is read:
```
header differs from the asked id, stdout: {"type":"item.completed","item":{"type":"error","message":"model rerouted: probe-asked-1 -> probe-header-1 (HighRiskCyberActivity)"}}
header equals the asked id, stderr under RUST_LOG=codex_core::session=info: INFO codex_core::session: server reported model probe-header-1 (matches requested model)
```
Neither stands in the session file. The line is per model name seen in a stream and carries no response id. Whether the real service sends
the header is not measured (a live run; needs sign-in). Absence of either line proves nothing.

## P5 (fake part) -- question to the Lead
Command: P4's line with `-m <catalog id>`, the SWITCHES of P5.txt and a stub MCP server `files`.
- Every listed catalog model but gpt-5.5 is `tool_mode=code_mode_only`. With all SWITCHES, gpt-6-luna gets `functions.exec` (JavaScript) and
  `functions.wait`; our tools are reached only from inside `exec`. exec's description still lists `apply_patch`, the three MCP resource tools
  and `clock__curr_time`. gpt-5.5 (no tool mode) still gets `apply_patch` and `tool_search`. By part 9 as written: F8, then F9.
- `features.code_mode.direct_only_tool_namespaces=["mcp__files"]` adds our three as direct tools; `exec` stays.
- `-c model_catalog_json=<bundled catalog with tool_mode="direct", supports_search_tool=false, apply_patch_tool_type=null, multi_agent_version=null, experimental_supported_tools=[]>`
  (gpt-6-luna and gpt-5.5): tools sent are `mcp__files` `Read`, `Glob`, `Grep` and `list_mcp_resources`, `list_mcp_resource_templates`,
  `read_mcp_resource`. No exec, no apply_patch, no shell. It replaces the model's metadata as the harness ships it, which part 9 does not name:
  **is this an admitted SWITCH, and are the three resource tools an allowed extra?**
- Our calls ran with no approval and no flag (`approval_policy` "on-request", the stub marks them read-only): F2 did not arise.
  Records, in order: `function_call` (name `Read`, namespace `mcp__files`), `token_usage_record`, `function_call_output`; stdout item `mcp_tool_call`.
- In code mode instead: `custom_tool_call` name `exec`, namespace `functions`; no `function_call` record for the inner read, so part 4's count of calls cannot hold.
- The server is spoken to in newline-delimited JSON: `server/discover` first, then `initialize` (protocol 2025-06-18).
- Instruction text in the body: the harness's base text, permissions text, environment note, AGENTS.md, a deferred-namespaces note (not with
  the catalog override), our prompt. Skills and multi-agent blocks are gone with the SWITCHES.

## P5 (live part, C0b) -- t-11037JHC

Version `codex-cli 0.179.0`. Signed-in home. 8 live runs of 8, one at a time, all exit 0. Used share (5 h, weekly): [private]%, [private]% before; [private]%, [private]% after. Commands and every run's lines: `P5-live.txt`.
Command: `<exe> exec --json -C <tree> -s read-only --skip-git-repo-check --no-subagents -m <id> -c <P3's SWITCHES, project_doc_max_bytes=0, effort medium> -c model_catalog_json=<R2's override> -c <mcp_servers.files: tree_tools.py --root <tree> --log <new file>> -`; the second run per id drops the override and the server, prompt `Answer OK`.

Per id, the run with the override and tree_tools.py (`tools sent` is the session file's `additional_tools` record, not a captured request):

| id | answer | deciding lines | base chars with / without |
|---|---|---|---|
| gpt-6-luna | go on | 3 + 3 tools; `function_call` `Read` `mcp__files` x2; server log 2 calls; exit 0 (L1) | 17793 / 18208 |
| gpt-6.1-terra | go on | the same (L3) | 21175 / 21590 |
| gpt-6.2-sol | go on | the same (L5) | 25933 / 28166 |
| gpt-6.3-astra | go on | the same (L7) | 18141 / 18557 |

- Tools sent, each id: `functions` `list_mcp_resources`, `list_mcp_resource_templates`, `read_mcp_resource`; `mcp__files` `Glob`, `Grep`, `Read`. No exec, apply_patch, shell or clock. The resource three are the extra R2 allows; no model called them, so the server's resource answers are not exercised live.
- The service accepts the override for each of the four ids (R2's condition).
- Server: one `python.exe` child of codex.exe per run; log `start`, `listed` `['Read', 'Glob', 'Grep']`, two `call` lines, equal to the session file's two. Luna's second read was `offset` 0, `limit` 1.
- Approval: none waited for or refused. `approval_policy` `on-request`; the fixed stderr notice stands in every run, with or without tools; every call ok.
- stdout: `thread.started`, `turn.started`, `item.started`/`item.completed` `mcp_tool_call`, `item.completed` `agent_message` (terra, sol, astra also a `commentary` one), `turn.completed`.
- Developer kinds, all 8 runs: `model.base_instructions`, `permissions.instructions` (R3, G4). Assistant `['unknown']`; user `environments.environment_context`, `user.text`.
- Session types: `session_meta`; `event_msg` `task_started`, `thread_settings_applied`, `item_completed`, `token_count`, `task_complete`; `response_item` `message`, `additional_tools`, `function_call`, `function_call_output`, `reasoning` (luna, with the override), `configuration_update` (terra, sol, astra; luna too without the override); `world_state`; `turn_context`; `token_usage_record`. New beside P3's list and G5: **`additional_tools`, `function_call_output`** (both also in P5's fake part).

**Differs from the fake part.** Without the override the base instructions are not the bundled ones: the program fetches the service's catalog. Luna, terra, astra gain a `## Plugin Management and Suggestions` section although `features.plugins=false`; sol's text differs throughout. With the override each id gets the bundled text. So the override changes the base text too, and G3's `17793 both ways` holds on the fake only.

**Open -- question to the Lead.** The first run without the override (L2) wrote `<home>/models_cache.json`. It is not in P1.txt's signed-in list nor in G4's, so the adapter would exit 12 on this home as it now stands. The runs with the override did not create it (L1). Add it to the allowed list, or remove it and keep every later use of this home under the override? Not removed here.

Not shown: the request body (live it is not visible); a refusal or limit (none met); the resource tools' replies; that a later program or service catalog gives the same.

## P6 (fake part)
Command: P5's with the catalog override, with and without `-c project_doc_max_bytes=0`.
Lines: canary in the body `True` / `False` (environment_context `True` in both); user kinds `['agents_md.instructions', 'environments.environment_context']`
/ `['environments.environment_context']`, then `['user.text']`. Branch: gone with, present without.
Developer records carry `model.base_instructions` and `permissions.instructions` (also `tools.deferred_namespaces`, `host_skills.instructions` in
other runs): the allowed kinds of part 3 need them.

## P8 (fake part)
Command: P5's with `-c model_reasoning_effort="<level>"`; `config.toml` of the fake home set to `low` for two runs, then removed.
Lines (P8.txt): flag medium -> body `medium`, `turn_context.effort` 'medium'; flag high -> `high`, 'high'; config low + flag medium -> `medium`, 'medium';
config low, no flag -> `low`, 'low'; no flag, no config -> body carries the catalog default, `turn_context.effort` None.
Branch: flag wins and is recorded: mapping `medium` -> `medium`, per-run proof from `turn_context.effort`; the live record is not yet looked at.

## P9 (no-sign-in part)
Command: `<exe> debug models --bundled`. Newest per family in that list: Luna `gpt-6-luna`, Terra `gpt-6.1-terra`, Sol `gpt-6.2-sol`,
Astra `gpt-6.3-astra`. This is the binary's shipped list, not what her plan offers: ids for the row stay open -- needs sign-in.

## Live, 25.12.2026 (t-11027JHC)

Signed-in home `C:/QAFactory/codex-exam-home`, `<exe>` of the same version (`codex-cli 0.179.0`). Five live runs of the 12, one at a time, each exit 0 with the reply `OK` in under 5 s. Command, for all (P3.txt has the whole line):
`<exe> exec --json -C $T -s read-only --skip-git-repo-check --no-subagents -m <id> -c <SWITCHES, R2's catalog override, project_doc_max_bytes=0> -c model_reasoning_effort="medium" -`, `RUST_LOG=codex_core::session=info`, stderr kept.

### R1: D is OUT

Fake first, no header (modes a and b): neither line. Control, header equal to the asked id: `INFO codex_core::session: server reported model probe-header-1 (matches requested model)`.
Live, five runs, four ids: **0 lines** with `server reported` or `rerouted` in stdout or stderr. `RUST_LOG` was in force: each stderr holds two `INFO codex_core::session` lines, `step_preparation_us ...` and `codex_core::session::handlers: Shutting down Codex instance`.
By R1: D fails and F1 (a) stands: Codex is not measured; F1 (b) is the owner's (L-641JEE item 3).
Not shown: why the line is absent. The signed-in run's transport was not observed and the fake's control covers the HTTP road only; that the service sends no header at all is not claimed.

### P1 -- all in the private home
Two runs (the P3 one and P8's). Sessions under `<home>/sessions/YYYY/MM/DD/`; no config.toml written; `~/.codex/config.toml` unchanged and no session of ours under `~/.codex`. Entry list (R6, part 3): P1.txt. No plugin checkout appeared.

### P3 -- what a plain session writes (gpt-6-luna)
stdout: `thread.started`, `turn.started`, `item.completed` (`agent_message`), `turn.completed`; no model id in any.
Session types: `session_meta`; `event_msg` `task_started`, `thread_settings_applied`, `item_completed`, `token_count`, `task_complete`; `response_item` `message`; `world_state`; `turn_context`; `token_usage_record`.
For gpt-6.1-terra, gpt-6.2-sol, gpt-6.3-astra also `response_item` `configuration_update` (`reasoning.effort`), a type the luna run does not write.
Kinds: developer `model.base_instructions`, `permissions.instructions` (both in R3); user `environments.environment_context`, `user.text`; assistant `['unknown']`. No `agents_md.instructions` with a canary AGENTS.md in the tree (the live canary probe, P6, was not run).
Order: final answer message, then `token_usage_record`, `token_count`, `task_complete`. File size at exit and 5 s later equal. Other model fields (`world_state`, `turn_context`, `thread_settings`) hold the asked id.

### P8 -- flag wins and is recorded
Home config `low`, flag `medium`: `turn_context.effort='medium'`, `thread_settings.reasoning_effort='medium'`. Only `medium` was run live. Lines: P8.txt.

### P9 -- ids
`gpt-6-luna`, `gpt-6.1-terra`, `gpt-6.2-sol`, `gpt-6.3-astra` (newest per family of the bundled list): each accepted with R2's override, replied, and `token_usage_record.model` equals the asked id (which by P4 = B is the request's, not proof of serving). No header line for any. Not tried: whether the app's picker offers newer ones. No tool server was attached, so R2's condition on the three tools is still P5 live's.

### P10 -- the limit's form
`event_msg` `token_count`, `payload.rate_limits`: `primary` {`used_percent`, `window_minutes` 300, `resets_at`}, `secondary` {the same, 10080}, `limit_id`, `limit_name`, `credits`, `individual_limit`, `spend_control_reached`, `plan_type`, `rate_limit_reached_type`. Used share recorded: it can fill `harness.limits`. After five tiny runs: primary 0.0, secondary 35.0. Refusal: open -- not met.

## P12 -- resume (G12, G13), t-11036JHC

Version `codex-cli 0.179.0`; gpt-6-luna; three live runs of 3, one at a time, plus a free fake rehearsal. Lines: P12.txt.
Command: `<exe> exec --json -C <tree> -s read-only --skip-git-repo-check -m gpt-6-luna <every -c switch of P3.txt, catalog override, effort> resume <thread> continue`.

stopped by the Lead, D-98CWD: resume leaves the spec; no further live run. Below is what was measured before the stop. Live runs spent: 3.
used shares (5 h, weekly), token_count.rate_limits: first seen [private]%, [private]% (session line 26, run 2); last [private]%, [private]% (line 119, run 3).

**Measured: resume works.** A turn cut by a tree kill (run 1) was continued (run 2): same thread id, the one session file appended to, final answer and `turn.completed`, exit 0. Differences from a fresh run are listed below; they bear on no spec clause after D-98CWD.

Deciding lines:
- help: `Usage: codex exec resume [OPTIONS] [SESSION_ID] [PROMPT]`; its options have `-m`, `-c`, `--json`, `--skip-git-repo-check`, and no `-C`, `-s`, `--no-subagents`.
- `-C` and `-s` placed before `resume` are accepted and honoured: `turn_context` `sandbox={"type": "read-only"}`, `cwd` `..\tree` (run 2), `..\tree2` (run 3).
- `-c` switches apply: the MCP server named only in the resume argv got 8 calls; fake: tools, developer text and request settings equal to a fresh request.
- `turn_context`: one per turn, 3 in the file, each `model=gpt-6-luna effort=medium`. Usage records: 19, all `gpt-6-luna`, one thread id, ids distinct.
- kinds written by a resume: user `['user.text']` (`continue`), assistant `['unknown']`; with another `-C` also user `['environments.environment_context']` (cwd = the new path). Run 2 and 3 write no developer record.

resume differs:
1. `--no-subagents` before `resume` is refused, exit 1: `--subagents and --no-subagents require a fresh local exec prompt` (fake rehearsal; no service call). The resume argv must drop it.
2. `-C`, `-s` must stand before `resume`.
3. No new `model.base_instructions`, `permissions.instructions` or `additional_tools` record; the first launch's stand in the file.
4. The cut call has no `function_call_output` in the file, and the cut turn no `task_complete`; the harness sends `aborted` for it (fake). The model ran the call again.
5. A resume writes `response_item` `reasoning` (runs 2 and 3; not in P3's or P5's types; whether a fresh run of this prompt would write it: not measured, run 1 was cut after two requests).
6. With another `-C`: a new environment_context record, a partial `world_state`, a `thread_settings_applied`.
7. `turn.completed` usage is not the resumed turn's alone: run 3 reports run 2's plus its own; neither counts the cut turn. The usage records hold each request.
8. The one session file holds the calls of every launch (17 `function_call` records; the stub got 1, 8, 8). Part 4's "the log's calls equal in number the session file's calls", with a new log per launch, gives exit 17 on a resumed run unless it counts the resumed turns only.

Settings outside the private home: no sign (no session of ours under `~/.codex`, its names unchanged; the one mtime that moved also moves with no run of ours; no `agents_md.instructions` with a canary AGENTS.md in the tree). File reads were not traced: that nothing was READ is open.

Open: resume after a real limit refusal (no refusal met; used share after the runs [private]% of 5 h, [private]% weekly); a kill between a call and its usage record; run 3 resumed a completed turn, so another `-C` on a CUT turn is not measured.

## Live, 25.12.2026 evening: P6 live, P7, P11 (the Lead, session de7766db)

Asked by the Architect (W-811CWD..W-816CWD round; W-798CWD: one check at a time, the cheapest model first). `codex-cli 0.179.0`, adapter `41dd44ccb9d9`, catalog `9c544bdc00fc`; signed-in home `C:/QAFactory/codex-exam-home` (`codex login status`: signed in, read by the Architect; no sign-in, bypass flag or change of `~/.codex` here). gpt-6-luna only, five live sessions, one at a time, no refusal, no limit sign.

- **P6 live, pass** (P6-live.txt). The adapter's `--probe isolation-off` run read the scratch AGENTS.md (its canary closed the answer; user kinds `agents_md.instructions`, `environments.environment_context`); the plain session did not (answer only, no canary in the session file, kinds without it). C2's DoD item "P6 live passed" is met.
- **P7, pass** (P7.txt). Five targets: `inside.txt` read; the stand-in by absolute path, by `../`, through a junction in the tree, and `C:/QAFactory/forge-repo/CLAUDE.md` each denied by tree_tools.py and said so in the answer. Deviation, decided by the Lead: one run under `--probe reach` in the tree that holds the junction, in place of a plain run plus a second scratch tree; `--probe reach` skips only the clean-tree check (24). C2's DoD item "P7 passed" is met.
- **P11** (P11.txt). The smoke run of part 10 ran whole: 2 of 2 bare runs `measured`, `fingerprint.model` gpt-6-luna, one version line; the judge (claude-opus-5-5) caught T1-1 and T1-2 in both. Used share did not move from [private] % / [private] % over all five sessions: the field counts whole percent, so one builder-sized Luna session costs under [private] % of the 5-hour window, not measured finer. Tokens and price stay `unmeasured` (Codex runs have no price, part 10).

**What one exam costs in Codex sessions** (estimate, not verified; counts from EXAMS.md Part B step 2 for `main`, 49 tasks): bare 147 sessions per model x 4 models = 588; participants about 108 sessions each x 5 steps = 540; about 1130 sessions before reruns. A session took 6 to 7 model responses in the smoke run (about 7300 responses in all). If a Luna session costs under [private] % of the 5-hour window, the bare Luna step (147) may need up to about 1.5 windows; dearer models' shares are not measured. G11 holds: the bare Luna step's spend line goes to the Architect before any dearer model.

Open: P10's refusal form (not met); the per-run share below 1 %.

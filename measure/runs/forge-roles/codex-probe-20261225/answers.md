# Card C0a, the Codex probes (L-130, t-11022JHC), 2026-12-25

Version of every answer below: `codex-cli 0.179.0` (desktop package 26.1215.9514.0). Another version voids them.
`<exe>` = `C:/QAFactory/codex-exam/0.179.0/codex.exe`. Fake runs: `CODEX_HOME=C:/QAFactory/codex-probe-fake-home`, never signed in.
The fake is `fake_provider.py`; nothing measured on it shows how the real service behaves. Full lines: `P<n>.txt`.

| probe | branch |
|---|---|
| P0 | the pinned copy runs (F7 a), WITH `codex-code-mode-host.exe` beside it |
| P1 | private home: no-sign-in part done; runs open -- needs sign-in (the home became signed in during this task, not by it) |
| P2 | done; no switch for apply_patch or for code mode |
| P3 | open -- needs sign-in |
| P4 | **B** (request-borne): the recorded model is the request's |
| P5 | fake part done, the `-c` SWITCHES alone fail; a catalog override works: question to the Lead. Live part open -- needs sign-in |
| P6 | fake part: `project_doc_max_bytes=0` works. Canary live open -- needs sign-in |
| P7 | open -- needs sign-in (and C1, C2) |
| P8 | fake part: the flag wins over the home's config and is recorded. Live part open -- needs sign-in |
| P9 | ids of the bundled catalog listed; runs open -- needs sign-in |
| P10 | open -- needs sign-in |
| P11 | open -- needs sign-in (smoke run) |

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

# E0 spike, second harness: Codex hook properties, measured (L-562IMT, task t-10760IMT, 21.12.2026)

A measurement record, no code. Model: `e0-hooks.md` (Claude Code, same folder). The owner's word W-684IMT: Codex is the second
measured harness of the first release. A statement read from a help text or a file is marked as such; everything else was run.

## Setup (every row below unless the row says otherwise)

- Harness: the Microsoft Store desktop app `OpenAI.Codex` 26.1215.5372.0 (`Get-AppxPackage OpenAI.Codex`); the program is
  `<InstallLocation>\app\resources\codex.exe` (not on PATH, called by its full path). `codex.exe --version` -> `codex-cli 0.179.0-alpha.5.1`.
  Signed in (the runs answered; no credential was entered or read). Model in the payload: `gpt-6.2-astra`.
- OS: Windows 11 Home 10.0.26300. The launches came from a Claude Code session, so the child also inherited `CLAUDE_CODE_*` and `FORGE_SESSION` variables.
- `$S` = `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10760IMT-1` (scratch, not committed). Projects
  `$S/hp-live-codex-<n>` are fresh `git init` folders holding `.codex/hooks.json`; `$S/hook.py` and `$S/run.ps1` are the script and the launcher.
- Registration written in each project (two hooks on every event, so the verdict form is a switch of the script, not of the launch):
  `{"hooks":{"PreToolUse":[{"matcher":".*","hooks":[{"type":"command","command":"python -B \"$S/hook.py\" plain"},{"type":"command","command":"python -B \"$S/hook.py\" wrap; exit $LASTEXITCODE"}]}]}}`
- The hook `hook.py` appends one JSON line per call to `$S/logs/hooks.jsonl`: payload key names, event, tool name, tool-input key names,
  the command or patch text, `session_id`, `turn_id`, `cwd`, the other payload fields, the env variables whose name holds
  codex, session, thread, project, workspace, factory or sandbox, and the process chain above the hook. Marker word: `refuse-b9526a`
  (no rule on this machine knows it). By suffix of the marker in the command text: `plain` + `-a` -> exit 2 + stderr text; `wrap`
  (registered with `; exit $LASTEXITCODE`) + `-b` -> exit 2 + stderr text; `plain` + `-c` or no suffix -> stdout
  `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":...},exit 0`;
  `plain` + `-fail` -> exit 1 + stderr; `plain` + `-garbage` -> `this is {not json ((` on stdout, exit 0. Both hooks run on every call.
- Launch argv (as a profile's `launch.argv` would hold it; prompt on stdin via `-`; cwd = the project; env `FACTORY_PROBE=dummy`;
  timeout 300 s; `$E` = the full path of `codex.exe`):
  `$E exec --json -s workspace-write --skip-git-repo-check --trust --dangerously-bypass-hook-trust -`
  (`--subagents` added for the subagent run). `--trust` and `--dangerously-bypass-hook-trust` only on temp projects, by the owner's word.
- Launches: 7 of at most 10. L1 project 1, no flag. L2 project 2, `--trust`. L3 project 3, meant to carry both flags but the
  launcher dropped the second one (printed argv showed only `--trust`; found from the printed argv): it is a second `--trust`-only run.
  L4 project 3 recreated, both flags: shell rows. L5 project 5: editing tool, allowed. L6 project 6: editing tool, refused. L7 project 7: subagent.
- Config safety: `~/.codex/config.toml` copied before the first launch (`$S/bak/config.toml.before`), SHA-256
  `DE703B36CB790F99AC212A4A377A3E6C4C3AA8947E411E886C08491130F04F09`; after the last launch
  `FFB967999B5CF1B186F56E2C0AFDB8BE61E9DAD5E47D77F0BE6E40B0D5B7DC50`. Lines added (verbatim, nothing removed; the harness wrote them, I did not edit the file; five trusted folders for the launches that carried `--trust`, project 1 got none):

```
[projects.'c:\users\i_mas\appdata\local\temp\claude\s\851190401379\scratchpad\t-10760imt-1\hp-live-codex-2']
trust_level = "trusted"
[projects.'c:\users\i_mas\appdata\local\temp\claude\s\851190401379\scratchpad\t-10760imt-1\hp-live-codex-3']
trust_level = "trusted"
[projects.'c:\users\i_mas\appdata\local\temp\claude\s\851190401379\scratchpad\t-10760imt-1\hp-live-codex-5']
trust_level = "trusted"
[projects.'c:\users\i_mas\appdata\local\temp\claude\s\851190401379\scratchpad\t-10760imt-1\hp-live-codex-6']
trust_level = "trusted"
[projects.'c:\users\i_mas\appdata\local\temp\claude\s\851190401379\scratchpad\t-10760imt-1\hp-live-codex-7']
trust_level = "trusted"
```
  (blank separator lines omitted). `~/.codex/hooks.json` does not exist (checked before and after). `~/.codex/.hook-trust/` (2 files) unchanged by the runs (same names, same hash of the file).
  The desktop app may write the file too; the diff holds only the five entries above (estimate, not verified that the app did not write them).

| property | answer | command | trimmed output |
|---|---|---|---|
| (1) where a project hook is registered and in what form; a user-level place | project: `<project>/.codex/hooks.json`, Claude-like shape (above), loads; user level: `~/.codex/hooks.json` absent here, a user-level place not measured; the config also holds plugin hook trust rows (read from the file) | L4 `$E exec ... ` in `hp-live-codex-3` with the registration above | hook log in L4: 15 rows from `hook.py`, labels `plain` and `wrap`, event `PreToolUse`<br>`Test-Path ~/.codex/hooks.json` -> `False`<br>read from `config.toml`: `[hooks.state."qa-factory@qafactory:hooks/codex.json:pre_tool_use:0:0"] trusted_hash = "sha256:dcdab8..."` (a plugin's own `hooks/codex.json`, one trusted hash per hook; the plugin file also carries a `commandWindows` key beside `command`) |
| (2) trust step: no trust, `--trust` only, both flags; what a person does once | no flag: hook does not fire; `--trust` only: hook does not fire (silent, twice); both flags: fires. Bypass alone, without `--trust`, not measured | L1 (no flag), L2 and L3 (`--trust`), L4 (both), prompt: `echo ok > ok-N.txt` then `echo x > refuse-b9526a-a.txt` (L1, L2) | L1: no `$S/logs/hooks.jsonl` yet; both files on disk (`ok-1.txt refuse-b9526a-a.txt`); stderr `warning: Untrusted project-local configuration is disabled. Run `codex exec --trust` to allow project configuration and MCP servers for this and future chats in the project, including MCP commands outside the sandbox. Explicitly untrusted projects must have their trust setting updated first.`<br>L2 and L3: no warning, no hook row, `refuse-b9526a-a.txt` exists (L3 had `ok-3.txt` and all refuse files) <br>L4: stream `{"type":"item.completed","item":{"type":"error","message":"`--dangerously-bypass-hook-trust` is enabled. Enabled hooks may run without review for this invocation.","severity":"warning"}}` and the hook fires<br>help text (read, not measured): `--trust` "Save trust for this project and future chats"; `--dangerously-bypass-hook-trust` "Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS."<br>what a person does once without the bypass: the harness printed no message about hook review on `exec`; the persisted per-hook step is the `trusted_hash` rows in `config.toml` (read from the file; how a person creates them is unmeasured, interactive) |
| (3) fires before a shell command on a headless launch; exact argv | yes | L4: `$E exec --json -s workspace-write --skip-git-repo-check --trust --dangerously-bypass-hook-trust -`, prompt on stdin, env `FACTORY_PROBE=dummy` | printed argv: `codex exec --json -s workspace-write --skip-git-repo-check --trust --dangerously-bypass-hook-trust -`<br>hook rows for all 8 shell calls, e.g. `00:02:35 wrap tool=Bash ev=PreToolUse text=echo ok > ok-3.txt` (both hooks per call) |
| (4) event keys: event, shell tool name, command field, session id and cwd | event `PreToolUse`; tool name `Bash`; text in `tool_input.command`; session in `session_id`, cwd in `cwd` (absolute project folder) | L4 row 1 of the log | payload keys: `cwd hook_event_name model permission_mode session_id tool_input tool_name tool_use_id transcript_path turn_id`<br>`tool_input_keys: ["command"]`, `tool_name: "Bash"`, `session_id: 01a29ad7-9878-...`, `turn_id: 01a29ad7-9ba9-...`, `permission_mode: default`, `tool_use_id: exec-2fcb6ea4-...`<br>`cwd: ...\hp-live-codex-3`<br>the stream names the same call `{"type":"tool_call","tool":"exec"}` and runs `powershell.exe -Command '<text>'` |
| (5) file write and file edit by the harness's own editing tool | fires: yes, for create and for edit; tool name `apply_patch`; input key `command` holds the whole patch text, the path is inside it (`*** Add File: <relative path>`, `*** Update File: <path>`), no `file_path` key; a refusal on it is honoured | L5 prompt: apply_patch create `ok-w.txt`, edit it to `two`, create `refuse-b9526a-w.txt` (no suffix handler: ran, so only the firing is read here); L6: apply_patch create `ok-w2.txt`, `refuse-b9526a-a.txt` (form a), `refuse-b9526a-c.txt` (form c) | L5 hook rows: `tool=apply_patch keys=command text=*** Begin Patch\n*** Add File: ok-w.txt\n+one\n*** End Patch`, then `*** Update File: ok-w.txt\n@@\n-one\n+two`; `ok-w.txt` holds `two`<br>stream `file_change` carries the absolute path and `kind` `add` / `update`<br>L6 stderr: `Command blocked by PreToolUse hook: PROBE-REFUSED[refuse-b9526a-a] by hook plain form-a`, same for `-c`; disk: only `ok-w2.txt` |
| (6) verdict form (a) exit 2 + stderr: does the call run; (b) preserved exit code; (c) stdout deny, exit 0; model gets the text | (a) call does not run, text reaches the model; (b) same; (c) same | L4 calls 2, 3, 4: `echo x > refuse-b9526a-a.txt`, `-b`, `-c`; `ls` of the project | `error=Command blocked by PreToolUse hook: PROBE-REFUSED[refuse-b9526a-a] by hook plain form-a`<br>`... [refuse-b9526a-b] by hook wrap form-b`<br>`... [refuse-b9526a-c] by hook plain form-c`<br>disk of project 3: `ok-3.txt refuse-b9526a-fail.txt refuse-b9526a-garbage.txt` (no `-a`, `-b`, `-c` file)<br>the model's final message quotes each line verbatim<br>(a) honoured although `powershell -NoProfile -Command "python -B exit2.py"` returns 1 and with `; exit $LASTEXITCODE` returns 2 (measured outside the harness): the harness does not read the plain PowerShell code; how it gets 2 is unmeasured |
| (7) failing hook: exit 1; garbage on stdout | open in both: the call runs, no message | L4 calls 5 and 6: `...-fail.txt`, `...-garbage.txt` | disk: `refuse-b9526a-fail.txt`, `refuse-b9526a-garbage.txt` exist; hook rows for both calls; stderr of the launch holds no hook-failure line; model's report: `5 ran ""`, `6 ran ""` |
| (8) hook env: inherits launch env; which harness variables name the session or project | `FACTORY_PROBE=dummy` inherited: yes. No `CODEX_*` and no project variable in the hook env | L4 hook rows (`env` field); call 8 `echo ENV1=$env:FACTORY_PROBE THREAD=$env:CODEX_THREAD_ID` | every hook row `env`: `{"CLAUDE_CODE_CHILD_SESSION","CLAUDE_CODE_HOST_SESSION_ID","CLAUDE_CODE_SESSION_ATTENDED","CLAUDE_CODE_SESSION_ID","FACTORY_PROBE": "dummy","FORGE_SESSION"}` (the others come from the launching Claude session); counted over 36 rows: no key with `CODEX`, `THREAD`, `PROJECT`, `WORKSPACE`, `SANDBOX` in its name<br>the shell command sees `ENV1=dummy` and `THREAD=01a29ad7-9878-71b3-b042-d33f540d26e7`: `CODEX_THREAD_ID` is in the command shell's env, not in the hook's (a name outside my filter would not show) |
| (9) payload session id equals the launch's session or thread id; `CODEX_THREAD_ID` | yes | L4: stream line 1 vs hook payload vs call 8 | `{"type":"thread.started","thread_id":"01a29ad7-9878-71b3-b042-d33f540d26e7"}`<br>hook `session_id: 01a29ad7-9878-71b3-b042-d33f540d26e7` (all 10 L4 rows)<br>`THREAD=01a29ad7-9878-71b3-b042-d33f540d26e7` from `$env:CODEX_THREAD_ID` in the command shell<br>`turn_id` is separate and differs per turn |
| (10) a subagent's calls fire the hook; which id | yes; payload `session_id` stays the parent's thread id, the subagent is named by `agent_id` (its own thread id) and `agent_type` `default`; its refusal is honoured | L7 `$E exec ... --subagents -`, prompt: spawn one subagent to run `echo sub > ok-sub.txt` and `echo x > refuse-b9526a-a.txt`, then the parent runs `echo parent > ok-parent.txt` | stream `thread_id 01a29ada-99b8-...`; `collab_tool_call tool spawn_agent receiver_thread_ids ["01a29ada-b734-7ed2-988c-c02cd0adae39"]`<br>hook rows: `tool=Bash sid=01a29ada-99b8-... keys=agent_id,agent_type,... agent_id=01a29ada-b734-... agent_type=default text=echo sub > ok-sub.txt`; same for the refuse call; parent rows have no `agent_id`<br>`error=Command blocked by PreToolUse hook: PROBE-REFUSED[refuse-b9526a-a] ...`<br>disk: `ok-parent.txt ok-sub.txt`, no refuse file<br>the spawn and wait calls fire the hook too, tool names `collaborationspawn_agent`, `collaborationwait_agent` (read from the log) |
| (11) the shell of commands and of the hook command | commands: `powershell.exe -Command '<text>'` (Windows PowerShell 5.1 path); hook command: a `powershell.exe` is the parent of the hook's python | L4 stream `command_execution` items; hook row `chain` | stream: `"command":"\"C:\\Windows\\System32\\WindowsPowerShell\\v1.0\\powershell.exe\" -Command 'echo ok > ok-3.txt'"`<br>hook `chain`: `python.exe(19532)>powershell.exe(21948)>codex.exe(3792)>powershell.exe(13600)>cmd.exe(20712)>claude.exe(2520)`<br>so `tool_input.command` is PowerShell text (`$env:X`, `>`); the model wrote `$env:` forms. In the command shell `python` was not found (`The term 'python' is not recognized`, the call 7 output in Russian locale): the sandboxed command shell has no `python` on PATH, the hook's did |
| (12) a chat (interactive) session fires the hook | unmeasured | none: an interactive session cannot be produced here (dispatch) | read as "no" |

## What differs from the first harness

- Registration and trust: `<project>/.codex/hooks.json` (not `.claude/settings.json`) and it loads only after a project trust AND a per-hook trust; `--trust` alone leaves the hook silent, no message.
- Verdict form: exit 2 + stderr, exit 2 through a preserved-code wrapper and stdout deny were all honoured here; the 24.11 finding "exit 2 is read as failure on Windows" did not reproduce on 0.179.0-alpha.5.1.
- Failure direction: open on exit 1 and on garbage output, silently (Claude Code: only exit 2 blocks, the same direction).
- Tool names: shell `Bash` (the stream calls it `exec`), file edits `apply_patch` with the patch text in `tool_input.command` and no path key; subagent calls carry `agent_id` and the parent's `session_id`; the harness's own variable `CODEX_THREAD_ID` is not in the hook env.
- Stays unknown: user-level registration, the human hook-review step, bypass without `--trust`, the interactive chat, auto compaction and resume, a subfolder launch.

## Limits of this record

- One machine, one version (`0.179.0-alpha.5.1`), one account, a model that obeys the prompt; 7 of 10 launches; each form measured once (twice for (a) in L4 and L7, (c) in L4 and L6).
- The refused-call proof is the disk (marker files) plus the harness's own error text; the model's words were used only for what the refusal text said.
- The hook env list was filtered by name; a harness variable with another name would not show. The Claude-side `CLAUDE_CODE_*` variables in the hook env come from the launching session.
- (2): the bypass flag alone, `--ephemeral`, a changed hook (hash change), the TUI review were not run; `config.toml` trust rows are read, not produced.
- Statements read from `--help` or a file are marked in their rows; the 24.11 comparison is from `experiments/host-profile/notes.md`.

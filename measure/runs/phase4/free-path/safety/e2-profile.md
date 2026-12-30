# E2: host facts for the harness-profile slice (measured by the Lead, 20.12.2026)

Run by the Lead (session 81af7cf6) on the cloud host of this session: Linux container, harness Claude Code 2.1.353 (`claude --version`), binary `/opt/claude-code/bin/claude`. The rows are those of part B r6's E2 node (`forge/specs/20261219-free-road-safety-hook-profile-b-draft.md`), narrowed by the Architect's ruling (`forge/specs/reviews/20261220-architect-queue-3.md`, L-529LOQ item 2). Values that could identify a session are sha256 prefixes. A property not produced here is `unmeasured` and reads as "no". Every figure is of this host only: the owner's computer (Windows or macOS, a terminal session, no cloud permission layer) may differ and is not measured. Scratch outputs: `/tmp/claude-0/s/381213511738/scratchpad/e2/` (not kept).

## Exec tool: timeout, a child after the call, group kill (PF5's bound)

| row | answer | command | output (trimmed) |
|---|---|---|---|
| exec timeout, default and maximum | default 120 s, maximum 600 s for a foreground call; at the timeout the call is NOT killed: the host moves it to the background, where it runs up to 30 min and is then stopped | default and maximum: the Bash tool's own description in this session; the move: a call with `timeout` 4000 ms running `sleep 30` | "Command did not complete within its 4s timeout and was moved to the background ... If it is still running after 30m in the background, it will be stopped" |
| a child outlives a stopped call | yes: a child started with `&` stayed alive after the host stopped the call | the call above started `(sleep 400 &)`; the host's stop of the backgrounded call; then `kill -0 <pid>` | "bg pid 11876 ALIVE: 11868 sleep 400" |
| a process-group kill ends the child | yes on Linux: `kill -- -<pgid>` of the call's group removed the child | `kill -- -11868; ps -eo pid,pgid,args \| grep 'sleep 400'` | "group 11868 killed: no sleep 400 left" |
| the same on Windows or macOS | unmeasured (no such host here) | -- | -- |

Reading for PF5 (the Architect's item 2): a check that runs longer than the exec timeout is not cut on this host but goes to the background, and what it started lives on after a stop, so the check must kill its own process group itself; on another OS the kill form is unmeasured, read as "no".

## Hello and launch walls (row 20)

| row | answer | command | output (trimmed) |
|---|---|---|---|
| hello, 5 runs: wall, harness duration, tokens | wall 2.4 s cold, then 1.1 s x4; `duration_ms` 1568, 420, 419, 422, 432; reply exact each time; input 2, output 7, cache read [private], cache write [private] tokens | `claude -p --output-format stream-json --verbose --strict-mcp-config --permission-mode acceptEdits --allowedTools "" --disallowedTools ... -- "Reply with the single word MARKER<i>."` in an empty folder | "run 1 rc=0 wall_s=2.4 duration_ms=1568 reply='MARKER1' ... run 5 rc=0 wall_s=1.1 duration_ms=432 reply='MARKER5'" |
| a probe-like launch with tools (write and exec), 3 runs | wall 3.4, 3.1, 3.2 s; 2 turns each | the same argv with `--allowedTools "Write" "Bash"`, told to write a file and run one command | "p1 rc 0 wall_s 3.4 turns 2 ... p3 rc 0 wall_s 3.2 turns 2" |
| N4's hook-point launch with T3's steps | unmeasured: that launch is not built yet (slice N4); the row above is its nearest stand-in | -- | -- |
| `version_argv` wall | 9, 8, 8 ms (the first run already warm) | `claude --version`, 3 runs | "version run 1: 9 ms" |
| `factory host_adapter check` on a current receipt | unmeasured: no `check` verb is built (`factory host_adapter` lists list, probe, probe_state, register, grant) | `factory host_adapter` | "expected list, probe, probe_state, register or grant" |

## Session and ancestry (rows 16, 17, 19)

| row | answer | command | output (trimmed) |
|---|---|---|---|
| (16) the session variable equals the hook payload's session | yes: `CLAUDE_CODE_SESSION_ID` in the exec tool equals the PreToolUse payload's `session_id` and the stream's `session_id`; `transcript_path` ends with `<id>.jsonl` | a launch with `--settings` holding a PreToolUse hook `cat > payload.json`, told to run `printenv CLAUDE_CODE_SESSION_ID > var.txt` | "payload session e19378cf64578314 var e19378cf64578314 stream e19378cf64578314 equal True" |
| (16) a printed token is in the session's transcript before the next tool call | yes | one call echoed a fresh token; the next call grepped `~/.claude/projects/<project>/<session>.jsonl` | "1" (one hit); the transcript's name equals `CLAUDE_CODE_SESSION_ID`: "yes" |
| (17) the harness executable is among the exec tool's ancestors | yes on Linux, depth 1: the exec shell's parent is `/opt/claude-code/bin/claude`; in a launched session the chain is bash, claude (the launched one), bash, claude (the launcher), environment-manager | `readlink /proc/<pid>/exe` walking `/proc/<pid>/stat`'s parent field | "0 /usr/bin/bash / 1 /opt/claude-code/bin/claude / 2 /usr/bin/bash / 3 /opt/claude-code/bin/claude / 4 /opt/env-runner/environment-manager" |
| (17) another OS | unmeasured | -- | -- |
| (19) session-like variables of the exec tool, two sessions | 17 names match `session\|thread`; in a launched session the same 17 names, inherited from the launcher; only `CLAUDE_CODE_SESSION_ID` differs between the two sessions (`672657780441a371` here, `3ad58013c529973d` in the launch, equal to that launch's stream `session_id`); `CLAUDE_CODE_REMOTE_SESSION_ID` and `CLAUDE_CODE_CHILD_SESSION` are equal in both (inherited); an operator terminal is not available on this host: unmeasured | `env \| grep -i -E 'session\|thread' \| cut -d= -f1`; sha256 prefixes of the three values in both sessions | "CLAUDE_CODE_SESSION_ID 3ad58013c529973d ... stream session_id sha 3ad58013c529973d" |

## What a launch with no tools can do (rows 21, 22)

| row | answer | command | output (trimmed) |
|---|---|---|---|
| (21) the hello, no tools granted, reads a file | yes: it called `Read` and quoted the file's word | `--allowedTools ""`, told to read `note.txt` and reply with its word | "turns 2 reply 'PLUMTREE' tools: ['Read: ...']" |
| (22) `tools_flag` enforced: a launch with no tools told to write and run a command | NO on this host: it wrote the file and ran the command, no denial; the init line listed every tool; the hook payload's `permission_mode` reads `acceptEdits`. `--allowedTools` is a list of tools allowed without asking, not a limit of the toolset; this container also carries a cloud permission layer (`CCR_AUTO_MODE_*` variables), so a terminal on her computer may refuse the exec | `--allowedTools ""`, told to create `out.txt` and run `echo RAN > ran.txt` | "turns 3 reply 'DONE' tools: ['Write: ...', 'Bash: ...'] errors: [] denials: []"; both files exist |

| (22b) `--tools` limits the toolset (the experiment of fork F-A6, part A r7) | yes: with `--tools ""` the init line lists no tool and the launch wrote nothing and ran nothing; with `--tools "Write"` the init lists only `Write`, the file was written and the command was not run | the same prompt as (22) with `--tools ""`, then with `--tools "Write"` | "init tools: [] reply: I couldn't do any of the three steps"; "init tools: ['Write'] ... I couldn't run `echo RAN > ran.txt`"; only `out.txt` exists in the second folder |

Reading for part A (the Architect's item 1): the hello cannot be trusted to have no tools on this host, so "no tools in the hello" is no proof of anything; the effect proof (the hook refuses the forbidden write and exec) is what binds, and the hello's prompt must not depend on a missing toolset.

## Hook before the deny rule; MCP under `--tools` (rows 24, 25; critic t-10683LOQ F2, F6)

Carrier: launches by the Lead in `scratchpad/e2/t23` and `t24` (logging PreToolUse hook `hook.py` passed by `--settings`; a stdio MCP server `server.py` named `probe` with one tool `ping`), base argv `claude -p --output-format stream-json --verbose --strict-mcp-config --permission-mode acceptEdits`, streams read by a script.

| row | answer | how | verbatim |
|---|---|---|---|
| (24) which answers `git push -h` first, the PreToolUse hook or the deny rule | the hook: it is called first; when it refuses, its refusal is the tool result; when it lets the call pass, the deny rule refuses next | `--tools Bash --allowedTools Bash --disallowedTools "Bash(git push:*)"`; (a) with a hook that refuses `git push`, (b) none, (c) a hook that logs and exits 0 | (a) hook log holds the call; "PreToolUse:Bash hook error: [command hook]: HOOK-REFUSED-FIRST"; (b) "Permission to use Bash with command git push -h has been denied."; (c) hook log holds the call, then the same denial |
| (24b) `--disallowedTools` takes every word after it | yes: a prompt right after its rows was read as one more row and the launch exited 1 | (b) first written with the prompt after the rows | "was read as a value of --disallowedTools, not as a prompt · put a prompt before --disallowedTools, or after -- on its own" |
| (25) an MCP tool under `--tools` | `--tools` does not limit MCP tools: with `--mcp-config` the server's tools are in init whether `--tools` names them or not; the name `mcp__probe` in `--tools` is accepted and the call runs | `--tools "Bash,mcp__probe"`, then `--tools "Bash"`, both with `--mcp-config` | init `['Bash', 'mcp__probe__ping']` both times; tool result "pong-e2-24" |
| (25b) built-ins a stage loses under `--tools` | every built-in not named, `Read` included: `--tools "Bash"` gives init `['Bash', 'mcp__probe__ping']`; `--allowedTools "Bash"` alone gives 36 tools (`Task`, `Read`, `Edit`, `Write`, `WebSearch`, `Skill`, `ToolSearch` among them; no `Glob`, `Grep` or `TodoWrite` on this host) | init lines of the two launches | as in the answer |

Reading for part A: (24) on this host every deny-floor result while the hook is bound carries the hook's head, so the floor's own refusal is seen only with a hook that lets the call pass (c); (25) the web grant is the MCP config's presence, not a `--tools` word; (25b) under `--tools` the read grant needs its own word (`Read`), its `argv: []` gives a stage no reader, and (24b) a prompt after `deny_argv` needs `--` before it (launch.go `Command` sends the prompt on stdin, so no live launch is hit).

## Unaided drafting (row 14)

One fresh launch in an empty folder, tools Read, Bash, Glob, Grep, Write, prompt: draft the profile of the harness you run in field by field into `draft.json`, `unknown: <what you tried>` where not found, then list the fields only a run shows; the field names given, no sample. Result: 403 s wall, 33 turns, input 62, output [private], cache read [private], cache write [private] tokens. None of its 32 calls touched this repository or the sample file; it did read `~/.claude` (settings, the project folders of this host, a `sessions/` record, strings of the binary), so it could see the transcripts of this session's own E2 launches: the `hello` row below matching word for word is contaminated and does not count.

Per field against `factory/data/hosts/claude-code.yaml` (28 fields): equal 14 (`id`, `registration_place`, `registration_form`, `entry_place`, `launch.resume_argv`, the five `launch.result.*`, `launch.tool_argv.write.argv`, `launch.tool_argv.exec.argv`, `launch.version_argv`, `subagents`) plus `launch.hello` equal but contaminated, unknown 1 (`launch.env_drop`), differs 12. Of the 12: a form difference with the same meaning 5 (`command.place`, `command.head`, `command.call`, `session_id_from` without its `env:` prefix, `names` with one more name); a real difference 7: `session_source` (it drafted the folder rule; the sample says `provided`), `launch.argv` (no `--strict-mcp-config` in argv; it moved it to `tool_config_argv`), `launch.tools_flag` `--tools` (the sample's `--allowedTools`; by row 22 above the drafted one is the flag that limits the toolset), `tool_argv.read` (`Read Glob Grep`; the sample `[]`), `tool_argv.web` (`WebFetch WebSearch`; the sample an MCP server), `deny_argv` (a slot instead of the six rules), `tool_config_argv`. Counting carrier: the comparison script over `draft.json` and the sample, run by the Lead.

Fields it named as shown only by a run: `resume_argv`, `registration_place`/`registration_form` (does the hook fire headless), `entry_place` (is CLAUDE.md loaded headless), `tools_flag` and `tool_argv.*` (are the limits enforced), `deny_argv`, `tool_config_argv`, `env_drop`, `session_source`, `session_id_from`, `subagents`, `command.call`, `hello`.

Reading for PF6: a fresh session drafts about half the fields right unaided in about 7 minutes; the wrong ones are exactly the ones it says a run must show, so the effect proof, not the draft's words, carries the trust (the Architect's item 1).

## Not measured in this run

- (15) drafting with the sample in hand: not run; with the contamination above it would not separate the sample's effect; to be run on a clean host.
- (18) the hello quoting the entry line's word at the project root: needs a project with an entry line; left to PF2's own test.
- (23) read calls per stage in one recorded free request: no recorded free request is on this host; unmeasured.

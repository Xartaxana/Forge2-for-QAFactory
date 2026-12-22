# Release 1: the second measured harness (Codex) for the safety hook (designer t-10761IMT)

designer: this file. manifest-skip: owns -- the dispatch names none; each node names its own. Owner's word W-684IMT; ruling: forge/specs/20261221-release1-safety-scope.md, last section. Base read: worktree t-10758IMT (head 41916d4c).

## 1. Facts, invariants, variety
- Facts (record L-562IMT, measure/runs/phase4/free-path/safety/e0-hooks-codex.md, each row's command there): (1) `<project>/.codex/hooks.json`, the first harness's JSON shape, matcher `.*`; (2) fires only with project trust AND hook trust; (4) `PreToolUse`, `session_id`, `cwd`, `tool_name` `Bash`, `tool_input.command`; (5) `apply_patch`, patch text in `tool_input.command`, headers `*** Add File: `, `*** Update File: `, no path key; (6) exit 2 + stderr honoured; (7) exit 1 or garbage: the call runs; (9) `session_id` = the shell's `CODEX_THREAD_ID`; (10) subagent: parent's `session_id` + `agent_id`; spawn, wait fire as `collaborationspawn_agent`, `collaborationwait_agent`; (11) commands run in `powershell.exe -Command`, the hook's parent is `powershell.exe`; (12) chat unmeasured.
- Repo: `hook.go::exec` allows on an `unknown` dialect (the probe names it); `HookTool.keyed` has no patch kind; `register` only prints (N3 not built); `codex.yaml` is `unknown:` for hook, registration, launch.
- Invariants (factory/RULES.md): Closed variety lives in data (harness, shell, OS, patch form are rows read by a key; no tool or shell name in code); Universality across projects; Refusals and doors. Change check in every DoD: `python3.12 -B forge/tools/universality.py`.
- Variety: axis 8 (harness, shell, OS), OS a row key with a default; other axes: none -- payloads only, no project content.
- Owners, classes: patch reader, PowerShell rows: data (code), safety (P13); trust steps: the person's (intent).
- Direction of error (two new inputs gated): an unreadable patch or PowerShell text on a bound call is refused with a door (false red); a form outside the rows is the remainder, named by `host_unproven` (F1). Adversarial: `+*** Add File: x` as body, `..`, 10,000 headers, `-PATH:x`, a here-string holding `> f`.

## 2. Nodes (order P, S, R; all after the hook command merges)

### P Reader of the paths a patch names
- Needs: the hook command. owns: `factory/tools/hook/patch.go` and `patch_test.go` (new), `hook.go` (`outwardWrite` case `patch`; `secrets` kinds + `patch`; doors name kinds write and patch), `hook_test.go`, `factory/tools/host_adapter/adapter.go` (kind `patch` keyed on `text` + `dialect`; `Patch` struct; `RuleSet.Patches`; `shape`; `Ties` checks patch rows), `adapter_test.go`, `factory/data/hook-points.yaml` (`patches`).
- Data: `"patches":{"star_headers":{"begin":"*** Begin Patch","end":"*** End Patch","paths":["*** Add File: ","*** Update File: ","*** Delete File: ","*** Move to: "],"body":["+","-"," ","@@","*** End of File"],"max_paths":256}}`. Delete and Move unmeasured (estimate, not verified); reading them only adds judged paths.
- `PatchPaths(g, text, cwd) (paths, unjudged)`: split on `\n`, trim `\r`; first nonblank line = begin, last = end; between: a `paths` prefix -> its rest is a path (joined to cwd as shell.go joins); a `body` prefix or blank -> skipped; else unjudged. Each path goes to the one `j.path` judge.
- edges (invariant: every path the harness would write is judged, or the call is refused): 256 paths judged; 257 -> unjudged, door "split the patch, at most 256 files per call"; over `MaxEvent` -> the existing event refusal; empty path or leading/trailing space -> unjudged; no begin, no end, text after end, second begin -> unjudged; `..` -> the judge's door; unbound -> silent. Door: "this patch cannot be read for the files it names: send one file per patch (`*** Begin Patch`, `*** Add File: <path>`), or name the edit in your answer".
- test (strongest first): (1) L5's texts bound: Add File of a product path off the opened rows -> product door; the same under `free/<task>/evidence/` -> allowed; (2) 257 headers -> split door; 256 evidence headers -> allowed; (3) Move to a product path -> refused; (4) unknown `*** X:` line, missing end, text after end, empty path, trailing-space path -> patch door; (5) the secret fixture token in a patch -> `secrets` refuses; (6) a patch row with no or an unknown grammar -> error naming hook-points.yaml.
- red-before: (1) on base `apply_patch` reads as kind `refused`: the allowed row is red.
- project differs: patch form -> a `patches` row keyed by the tool row; another edit form -> its row; paths are the project's, one judge; OS: `\r` trimmed.
- free agent: no -- a free agent's patch is unguarded.
- DoD: `go test ./tools/hook/ ./tools/host_adapter/` green; universality.py; `go_checks.py crap`, `cognitive`.
- estimate: card 70 nonblank code lines (patch.go 40, adapter.go 22, hook.go 8); tests 90. Built at the slice's mean overrun 1.69x: about 118 (1.96x: 137).

### S PowerShell dialect (question 1 (a))
- Needs: the hook command. owns: `factory/tools/hook/shell.go`, `shell_test.go`, `hook.go` (dialect by `HookTool.DialectFor(runtime.GOOS)`), `adapter.go` (Dialect `fold_case`, `glued`, `opaque`, `lists`; Writer `values`, `unread`; HookTool `dialect_on`; `valid`; `Ties` over every named dialect), `adapter_test.go`, `hook-points.yaml` (`powershell` rows; row `unmeasured`: `{"unknown":"the harness's shell on this OS is not measured"}`).
- Fits the existing fields: quotes `'` `"`, expanding `"`; escape backtick; separators `;` `&&` `||` `|` `&` (the call operator splits off its command) `\n` `{` `}` (a script block's body read as commands); redirects `>` `>>` `2>`..`6>` with `>>` forms, `*>` `*>>`, fd_dup `&`; dynamic `$@()*?[]`; comment `#`; chdir `cd chdir sl Set-Location pushd Push-Location popd Pop-Location`; prefixes `.` `if` `elseif` `else` `while` `foreach`; git's `root` row; aliases are more `cmd` words.
- Needs lexer code (this card): case-insensitive command words and options; a row flag matched by any case-insensitive prefix (`-Dest`); `-Name:value` (`glued`); `values` options consuming their word (`-Value -Encoding -InputObject -ItemType -Filter -Include -Exclude -Width -Delimiter -Stream -Variable`); `unread` options -> unjudged (New-Item `-Name`); `opaque` marks -> unjudged (`@'` `@"` `<#` `--%`); a `,` in a writer operand -> unjudged.
- First rows: Set-Content sc Add-Content ac Out-File Clear-Content clc Export-Csv Export-Clixml Tee-Object tee Remove-Item rm del erase ri rd rmdir: `all` + values; New-Item ni mkdir md: `all` + values + unread; Copy-Item copy cp cpi, Expand-Archive: `flag` `-Destination`/`-DestinationPath`, then `last`; Move-Item move mv mi: `all` + flag `-Destination`; Invoke-WebRequest iwr Invoke-RestMethod irm curl wget: `flag` `-OutFile`.
- Remainder (named): Rename-Item and unnamed writers, Start-Process, `cmd /c`, `powershell -Command`, computed paths, `''` inside single quotes (loses one `'`), user aliases.
- edges (invariant: posix reading byte-identical with fold_case off): a one-letter value option not consumed -> false red; a value after an unknown option -> position (false red, as posix); `Set-Location -Path x` -> unjudged; `dialect_on` without the OS -> `dialect`.
- test: (1) `Set-Content -Path src/a.txt -Value x` and `set-content src\a.txt x` -> product door, no position `x`; (2) `Copy-Item src/app.js -Dest <evidence>/` -> allowed; `Move-Item a b` -> both judged; (3) here-string into Set-Content, `<# #>`, `--%`, `Remove-Item a,b`, `New-Item -Path d -Name f` -> unjudged door; (4) `if (Test-Path x) { Remove-Item y }` -> y; `cd sub; ni f` -> sub/f; `*> log.txt` a position, `2>&1` none; (5) posix rows of shell_test.go unchanged; (6) `windows` picks powershell, another OS the default (exit 0, named by the probe).
- red-before: (1) on base `powershell` is `unknown`: exit 0 on the product write.
- project differs: shell -> a dialect row; OS -> `dialect_on` key, default `unmeasured` (named by the probe); project aliases -> remainder.
- free agent: no -- its PowerShell writes are unguarded.
- DoD: as P; Grep `GOOS` in tools/hook: one site (control `Positions`).
- estimate: card 56 (shell.go 34, adapter.go 20, hook.go 2); data about 35 lines; tests 110. Built at 1.69x: about 95 (1.96x: 110).

### R The Codex row and its registration
- Needs: P, S, N3 merged; proved by N4. owns: `factory/data/hosts/codex.yaml`, `adapter.go` (fields `registration_note`, `hook.command_prefix_on`; check), `register.go` (N3's: matcher and event from the hook row; root `%(project)s` = the project's absolute slash path; prefix by `runtime.GOOS`; the note printed once before the question; `write` refused, print kept, when the filled path holds a space, quote, `$` or backtick), `adapter_test.go`, `testdata/register-codex.golden` (new).
- Row: `registration_place` `.codex/hooks.json`, form `json_merge` (the same shape: data, no new writer); `registration_local_place` `unknown: no local place measured`; hook: `PreToolUse`, matcher `.*`, fields `session_id cwd tool_name agent_id tool_input`; tools `Bash` exec text `command` dialect `unmeasured` dialect_on `{"windows":"powershell"}`, `apply_patch` patch text `command` dialect `star_headers`, `collaborationspawn_agent` spawn, `collaborationwait_agent` read; verdict as the first row; inherits session `yes`, env `unknown: only the launch's own calls measured`; `command_root` `%(project)s` (no project variable in the hook env, (8)); `command_prefix_on` `{"windows":"& "}` (estimate, not verified; the probe proves it); `subagents` `yes`; `session_id_from` `env:CODEX_THREAD_ID` (now measured, (9)); `launch` stays `unknown` (question 2); `transcript` unchanged.
- `registration_note`, the one text row: "Codex runs this hook only after you trust the project and review its hooks in Codex itself; the factory never does either for you." Printed once by `register --print`; the first row has none (non-goal).
- edges: a tool beyond the four -> kind refused on a bound call (question 4); a moved project -> the written command misses and the harness lets calls pass (7) (question 3); non-Windows -> shell `unmeasured`, the copy.
- test: (1) codex.yaml passes `Hook.check`, `Ties`; `HookOf` -> `.codex/hooks.json`; (2) `Event` on L4's and L7's payload shapes -> the parent's session and the agent id; (3) `--print` golden on a Windows-mode fixture: the note once, prefix and absolute root; a root with a space -> write refused, print kept; (4) `write` into a hooks.json with a foreign hook: its bytes kept, matcher `.*`.
- red-before: (1) on base `HookOf("codex")` errors "no hook form".
- project differs: place -> the harness row; root -> the project's own path at registration; trust -> the person's, named; OS -> row keys; a harness no package file names -> no row, the copy (scope item 2, W-662LOQ).
- free agent: no -- a free agent on Codex is unguarded; here: her yes, then the proof.
- DoD: `go test ./tools/host_adapter/ ./cmd/factory/` green; universality.py; `crap`, `cognitive`; transcript_test.go's codex row unchanged.
- estimate: card 26 (register.go 18, adapter.go 8); data about 70 lines; tests 50. Built at 1.69x: about 44 (1.96x: 51).
- All three: cards 152, built about 257 (1.96x: 298).

## 3. Questions (prices in nonblank code lines)
1. PowerShell rows. (a) Node S in release 1: card 56, built about 95. (b) Edits only: 0; per N4's card a granted exec on an `unknown` dialect leaves `outward_write` UNPROVEN, so `Guarded` is false and the WHOLE project works on the approved copy (every road), the point named in `Status`: Codex on a copy only. (c) POSIX only: 10 (`dialect_on` alone) plus a measurement on Linux or macOS with Codex (the shell of `tool_input.command`, the trust steps): no such machine measured; Windows as (b). Recommended (a): her machine is Windows, the only measured OS.
2. Road on Codex. (a) Launched: first a measurement M2 (her one interactive project and hook trust; then `codex exec --json -s workspace-write --skip-git-repo-check -` WITHOUT the two trust flags fires the hook; the stream's result, usage and refusal lines; the hook process cwd), then launch rows (data) and N4's probe reading Codex's stream: about 50 in launch.go (estimate, not verified), built about 85. The measured argv's two flags trust on her behalf: never in the row. (b) Chat-led only: 0; `Guarded(s, "led")` is false until F7 and (12) is unmeasured, so a copy only. Recommended (a): without it Codex never reaches a real tree in release 1.
3. N4's card (another node's zone): (i) exec counts as granted when the row has no `launch.tool_argv.exec` (Codex has no tool flag measured), else step (d) reads `n/a` and proves an untested point; (ii) the receipt binds the project root (an absolute registered root goes stale silently). (a) Both lines in N4: about 7. (b) Leave: a false PROVED. Recommended (a).
4. Codex tools beyond the four measured (a plan tool, web search: unmeasured). (a) Refused on bound calls: 0, false reds until named. (b) M2 lists them; rows are data: 0. Recommended (b) with 2 (a), else (a).

## 4. Small choices closed
Grammar name `star_headers`. Cap 256 paths. Blank patch line = body. `{` `}` separators. A comma operand unjudged. Wait tool = read. Trust text in the row.

## 5. Readers (Grep -i, worktree t-10758IMT, glob `{factory,forge/tools,forge/tests,.claude,.github,measure/tools}/**`)
- `hook-points`: 20 hits, 6 files: cmd hook_test.go, hook-points.yaml, adapter.go and adapter_test.go (P, S), rows/package.go and walk_test.go (unchanged: whole-file walk).
- `HookTool|hostadapter\.Dialect|hostadapter\.Writer|RuleSet|HookRules|\.Ties\(`: 42 hits, 6 files: hook.go (P, S), open.go (unchanged: calls `Ties`), shell.go, shell_test.go (S), adapter.go, adapter_test.go (P, S, R).
- `factory/tools/host_adapter"`: 18 importers; none else reads the changed types: unchanged.
- `shell\.go` 1, `hook\.go` 2 (comments): unchanged. `patch\.go` 0, `register\.go` 0, `claude-code\.yaml` 0 -- control `shell\.go` 1, same form; host rows are read by id via `hostFile`.
- `data/hosts|hostFile|"codex"`: 47 hits, 13 files; codex-specific: transcript_test.go (transcript `unknown`: unchanged by R); test_hooks.py `forge_host codex` is forge's own key: unchanged.

## 6. Contradictions
- The first harness's row has no PowerShell tool and the non-goal keeps it: after S that is a later one-line row.
- The measured argv carries both trust flags, which are the person's: question 2 keeps them out.

## 7. Trail
Read: L-562IMT; the scope file; hook draft N3, N4; RULES Universality; t-10758IMT hook.go, shell.go, adapter.go, both host rows, hook-points.yaml; dispatch.py. Not read in full: the n1b draft, FACTORY.md (estimate, not verified).

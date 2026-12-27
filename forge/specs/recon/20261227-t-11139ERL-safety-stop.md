<!-- scout t-11139ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

# Digest: safety and stop (`factory stop [--lift]` and the safety code other commands pass through)

Source: code and data under `factory/` only. Paths are repo-relative; each claim names a symbol. No memory notes used.

## 1. What a person can do

- Set an emergency stop for the project around the current folder: `factory stop` (`factory/tools/stop/stop.go::Run`, `set`).
- Lift it: `factory stop --lift` (`stop.go::lift`, `unflag`).
- While stopped, two commands still run: `factory free status` (`factory/tools/free/readonly.go::ReadOnly`, `sayStopped`) and `factory journal tickets` (`factory/tools/journal/commands.go::ReadOnly`).
- Without a stop, printed text is masked and secret-bearing text is refused for recording (`factory/tools/local/store.go::Store.Check`, `Store.RedactText`; table loader `factory/tools/secret_rows/secret_rows.go::LoadWithPatterns`).
- Factory writes are confined to `.light-factory/` in the project (`store.go::Store.access`, `validate`).
- A place in the product repository opens for agent writes only by her answer to a ban question (`factory/tools/free/ask.go::banPart`, `saidQuestion`; record `factory/tools/opened/opened.go::Add`).

## 2. Commands and flags

- `factory stop` takes no arguments; `--lift` is its only flag. Usage: `stop.go::Usage` = "stop [--lift]". Any other argument fails `stop.go::parse` ("stop takes nothing, or --lift"), exit 2 (`factory/cmd/factory/main.go::run`, `check` runs first).
- Printed lines (constants in `stop.go`):
  - `stop`, no flag yet: `stoppedText`, exit 0. It says a stage already at work "is not interrupted" and its next command is refused.
  - `stop`, a flag already stands: `standingText` with "by <account>, <UTC time>" (`whoAndWhen`), exit 0. The first stop keeps its time.
  - `stop`, flag cannot be written and nothing stands: `notStopped` error, exit 1.
  - `stop --lift`, nothing stands: `noneText`, exit 0.
  - `stop --lift`, lifted: `liftedText`, exit 0.
  - `stop --lift`, flag is a folder with files: `folderText` error, exit 1. Flag cannot be removed: `cannotText`, exit 1.
  - Outside a project: `paths.Find` error "no root: walked …", exit 1 (`factory/tools/paths/paths.go::Find`; also in the inventory file, section 5).
- A refused command prints the `standingText` line to stderr, exit 1 (`main.go::refusedByStop`; `factory/cmd/factory/project.go::report` returns 1 for a plain error).
- `stop` is `whileStopped: always` (`main.go::commands`), so `--lift` runs while stopped. Neither `stop.go::Run` nor `lift` checks who calls. The `standingText` tells agents never to lift; that is text, not a code check.

## 3. What is stored and where

- Flag file: `.light-factory/stopped.json` relative to the project root. `paths.go::Find` builds `Root{Project: dir, Work: filepath.Join(dir, Marker)}`, `paths.go::Marker` = ".light-factory"; `stop.go` name = "stopped.json". Written by `local/store.go::Store.Create` (exclusive create).
- Content: JSON `stop.go::flagFile` with `at` (UTC RFC3339) and `by` (OS account name without machine part; `accountName`, `goodName`: 1 to 64 runes, no newline or control character).
- Reader: `stop.go::Standing`. Only "no such name" means no stop; a file, folder, link or unreadable entry stands. The file is read as data, capped at 4096 bytes (`maxFlag`, `whoAndWhen`); if unreadable the line says "who and when: not readable".
- Lift removes only the flag entry (`unflag`, through the `remove` variable = `(*os.Root).Remove`). A folder with files is not emptied; the person is told to move it aside.
- Secret table `factory/data/secret-patterns.yaml`, schema "secret-patterns/2", 18 rows: 7 `path_glob` (env-file, credentials-file, credentials-ext, secret-file, secrets-file, pem-file, ssh-key-file) and 11 `token_regex` (private-key-header, key-assignment, aws-secret-name, jwt, aws-key-id, github-token, github-pat, anthropic-key, slack-token, bearer-token, auth-header). Example ids: `anthropic-key`, `env-file`.
  - `secret_rows.go::compileRow` validates `path_glob` rows but gives them no masking rule. Masking comes from the `token_regex` rows plus five code rules in `secret_rows.go::extensions`.
  - Decode limits default to 3 percent rounds and 8 escape rounds (`LoadWithPatterns`); the table has no `decode` key.
- Project patterns: knowledge key `secret_patterns` (`factory/data/knowledge-keys.yaml`: default "none", source_must_be "person"). Read by `factory/tools/knowledge/patterns.go::SecretPatterns` (project-scope rows of `secret_patterns` and `secret_patterns.<name>`). Each must compile as RE2 and must not match empty text (`secret_rows.go::compilePattern`); a bad one blocks every command (`patterns.go::JoinSecretPatterns`).
- Opened places: `.light-factory/opened.jsonl` (`opened.go::File`). Fields: glob, branch, task, question, option (allow or deny), at. Sole writer: `free/ask.go::saidQuestion` via `opened.Add`. Read cap `opened.go::Max` = 1 MiB; a larger file opens nothing.
- Lock: `.light-factory/<name>.lock` (`local/store.go::Store.Locked`); default wait 10 s (`Store.Wait` overrides).

## 4. Where the product stops and asks the person

- The stop is read once per `factory` call, before the command runs (`main.go::run` → `refusedByStop`, after the command's own check). `project.go::installPackage` prints the stop line for the install target but does not refuse.
- `whileStopped` column (`main.go::commands`):
  - Runs while stopped: `version`, `install`, `stop` (always); `journal` only for `tickets`; `free` only for `status`.
  - Refused while stopped (no `whileStopped`): `host_adapter`, `knowledge` (its list too), `collect`, `dashboard`.
- `free status` under a stop prints the stop line and `free/readonly.go::stoppedStatus` ("Until the person lifts the stop, start or go on with no step named there").
- Store refusals (`local/store.go`): text holding a secret ("secret detected: mask the value before recording it", `Check`); a name ending in dot or space, or a Windows device name (`Component`); a link or non-regular entry on the path (`ordinaryPath`); a lock still held after the wait (`ErrBusy`, naming the lock file).
- Ban question: `factory free ask --task <id> --blocks <…> --file <question file> --ban write --glob <glob>` (usage in `factory/tools/free/free.go::Usage`). `ask.go::banPart` writes a question with code-written options allow and deny. `--glob` without `--ban write` is refused; `--ban` takes only `write`. `factory/tools/opened/match.go::Refuse` refuses `<`, `[`, `{`, `\`, `..`, absolute and drive-letter globs. `ask_test.go::TestBanRefusalsAndKeepClosed` also expects `**/*` and `*/**` refused. A ban question counts as one question toward the cap (`ask.go::questionCap`).
- Her answer: `factory free said --task <id> --question <n> --option allow|deny` (`ask.go::saidQuestion` → `opened.Add`). With no allow row nothing is open (`opened.go::Standing`, `Allowed`); an unreadable branch opens nothing (`opened/branch.go::Branch` returns `Unknown`).
- Stage exit: `free/changes.go::exitChanges` lists changes since the request's baseline that no open place or plan covers, as `left`; the caller writes a keep/undo question (`free/changes.go`, `writeQuestion`). This runs after the agent's edits, not at them.
- Pattern refusal text tells her to record a corrected pattern with `factory knowledge set secret_patterns --value <RE2 pattern> --source answer:<request>/<n>` (`patterns.go::JoinSecretPatterns`).

## 5. What it does not do

- Interrupt a running agent or process. `stoppedText` says a running stage "is not interrupted"; no code does that either way. Search `(?i)kill|signal|sigint|os\.process|interrupt|pretooluse|posttooluse|tool_use|tool_input|permissiondecision` in non-test `*.go` under `factory/`: one hit, the `stoppedText` line. Positive control, same pattern and filters: hits in `factory/craft/*.md` and `factory/data/*.yaml`. The stop is seen only at the next `factory` call.
- Install or act as a harness hook. Search `(?i)hook` in `*.go` and `*.yaml` under `factory/`: 9 lines in 4 files, all comments or tests (`secret_rows.go` comments naming `forge/hooks/secret_scan.py`; `changes.go` comment on a harness's `GIT_CONFIG_*`; `adapter_test.go` asserting no "hooks:" line; `project_test.go` usage test). No hit in `factory/data`. Positive control: the grep hits `*.go`.
- Intercept the agent's tool calls. Same search as above: nothing runs at the moment of an agent's edit or shell command.
- Make a network call. Search `net/http|http\.|net\.Dial` in non-test `*.go`: 0 hits. Positive control, same filter, case-insensitive `(?i)http|net/|net\.|dial`: 5 files, all tests plus `dashboard/page.go`, whose only hit is an HTML meta tag. The only process calls are `changes/changes.go::git` (read-only git: rev-parse, diff, ls-files, hash-object without `-w`) and `dashboard/end.go`, which runs its own binary.
- Delete or roll back project files. Search `os\.Remove|RemoveAll|\.Remove\(|os\.Rename|\.Rename\(|Truncate|exec\.Command` in non-test `*.go`: about 15 lines in 5 files, all inside `.light-factory/`: `install/swap.go::swap` and `lockedInstall` (staged, old copy, receipt; the install root is the marker folder opened in `install/state.go`); `local/store.go::fresh`, `Write`, `releaseLock` (own temp and lock files). Gap: `stop.go::unflag` calls the `remove` variable, which the search does not match; read directly, it removes only the flag entry.
- Not established: whether an agent's own process keeps running after a stop; that is outside the factory's code.

## trail

Files read: `factory/cmd/factory/main.go`; `factory/cmd/factory/project.go`; `forge/specs/recon/20261227-factory-inventory.md`; `factory/tools/stop/stop.go`; `factory/tools/stop/stop_test.go` (first 60 lines); `factory/tools/secret_rows/secret_rows.go`; `factory/data/secret-patterns.yaml`; `factory/tools/local/store.go`; `factory/tools/opened/opened.go`; `factory/tools/paths/paths.go` (14–73); `factory/tools/free/readonly.go`; `factory/tools/free/free.go` (235–275); `factory/tools/knowledge/patterns.go`; `factory/tools/changes/changes.go`; `factory/tools/free/changes.go` (106–147); `factory/tools/install/swap.go` (first 110 lines); `factory/tools/free/ask.go` (455–495).

Searches (counts approximate where marked ~): Glob `factory/**/*` (about 230 files); Grep `stop\.|secretrows\.|Standing\(|refusedByStop|whileStopped` in `*.go` (~45 lines, ~14 files); `Marker|func Find|func Canon` in `factory/tools/paths` (15); `(?i)hook` in `*.{go,yaml}` (9 lines, 4 files); `net/http|http\.|net\.Dial` in `*.go` (0); `(?i)http|net/|net\.|dial` in `*.go` (5 files); `os\.Remove|RemoveAll|\.Remove\(|os\.Rename|\.Rename\(|Truncate|exec\.Command` non-test (~15 lines, 5 files); `(?i)kill|signal|…|permissiondecision` non-test (1 `.go` hit, others in craft and data); `RedactText|RedactJoined|\.Redact\(|\.Check\(|s\.Redact|Store\.Check|Redact:` non-test (~65 lines); `secret_patterns` in `knowledge-keys.yaml` (1); `opened\.Allowed|Allowed\(|changes\.` non-test (~20); `sayStopped\(|OpenRoot\(|func Target|marker` in `factory/tools` non-test (~27); `func ReadOnly` in `factory/tools/journal` (1); `func Branch|func Refuse|func Count` in `factory/tools/opened` non-test (3).

Verification: no test run and no edits. This role has no Bash tool, so `go test ./tools/stop/` was not run: environment check is outside this role's tools -- a tier with Bash is needed.

Not done: did not run the program; all claims are from reading code and data. Did not read `project_test.go` or `stop_test.go` past line 60 or the other packages' tests; test names are cited only where listed. Did not read `opened/match.go` and `opened/branch.go` in full, nor `free/free.go` `Usage` or `free/changes.go::writeQuestion` in full. Did not judge code quality. Did not use `forge/FACTORY.md`, `README.md`, `factory/START.md`, craft pages or release notes as facts. No journal accept or reject run; no verdict written.

# t-11218ZSB: ties of hooks, board, CI and data files to this project (scout digest)

Saved verbatim by the Architect, session 3ddd721b, 27.12.2026, for the idea L-705ZSB
(goal document `forge/specs/20261227-forge-standalone-plan.md`). The line numbers below are the scout's own
reading aids of that day, not references to lean on. The Architect's spot check stands in the journal's
`accept` line of the task.

Corrections by the Architect's spot check (the digest below is left as the scout wrote it):
- `forge/remote.json`: the origin it holds is `https://github.com/Xartaxana/Forge2-for-QAFactory.git`, not
  `Forge-for-QAFactory` as the row says (read by `Read`-equivalent print of the file's head); the verdict stands.
- `forge/mechanisms.json`: 156 rows confirmed; rows with a tie are 86 by the Architect's pattern
  `factory|measure/|go test|\.go\b|go\.mod|go_checks|"go"|golang` against the scout's 88 by its wider pattern.
- Confirmed as written: `forge/ci-jobs.json` 35 rows, 19 with a tie; the four roots of
  `forge/hooks/protected-roots.json`; `TABLE = "factory/data/secret-patterns.yaml"` in `forge/hooks/secret_scan.py`.

Scout map for t-11218ZSB. Read-only: no edits, no journal call (no accept or reject written). Verdict = scout's read in this handoff. The set is 36 files: forge/hooks 14 (git folder included, __pycache__ skipped), forge/board/*.py 4, .github/workflows 3, .claude/settings.json 1, .codex/hooks.json and config.toml 2, forge/*.json 12.

Table (file | verdict | ties (name, with the function, key or line that holds it) | what it does):

forge/hooks/hio.py | core | none | loads _io.py by path under another name
forge/hooks/protected-roots.json | this project only | whole file is four absolute roots: C:/QAFactory/ao3-wrapper, C:/QAFactory/mybooks-stand/MyBooks, C:/QAFactory/mybooks-stand/test-automation-framework, C:/QAFactory/forge-repo (abs path, measured projects, repo name) | lists four protected root folders on this machine
forge/hooks/codex_hook.py | core, names inside | lines 26-27: shell names powershell/pwsh.exe and sys.platform=="win32" choose tool_name "PowerShell" (Windows-only) | adapts Codex PreToolUse events to Forge hook inputs
forge/hooks/limits.json | core | none | sets hook time limits, row cap, stdin size
forge/hooks/pre_compact.py | core | none | PreCompact hook: writes a snapshot, never refuses
forge/hooks/dispatch_line.py | core | none | PostToolUse hook: writes the journal dispatch line after a launch
forge/hooks/budget.py | core, names inside | SHELLS tuple "PowerShell" (line 60); BASH_FORM/CMD_FORM with bash.exe, cmd.exe, chcp.com (81-82, 86); nt process rows claude.exe/codex.exe (94, 96); comment-only: 37, 68, 78-79, 84, 87, 252, 320 | caps hook, per usage_line.py docstring: token and wall budget checks
forge/hooks/usage_line.py | core | none | the one reader of a transcript's usage line
forge/hooks/git/pre-commit | core (comment-only) | line 2 "Git for Windows" in a comment only | refuses a commit whose paths match a table row
forge/hooks/git/pre-push | core, names inside | measure/ folder in code: lines 36, 120, 126, 128, 129, 267; line 7 comment-only | git pre-push gate: refuses pushes lacking owner clearance for measure/
forge/hooks/secret_scan.py | core, names inside | line 22 TABLE = "factory/data/secret-patterns.yaml" (code); line 4 docstring; lines 27, 86, 120 Go reader and Windows in comments | scans push ranges for secret shapes from a table
forge/hooks/_io.py | core, names inside | lines 54 and 114: PS_NT (Get-CimInstance Win32_Process) and "powershell" argv (Windows-only, code); lines 59-60, 164 comment/docstring-only | the one hook input reader, guard and journal helper
forge/hooks/foreign_write.py | core, names inside | PowerShell tool and cmdlets in code (lines 288, 493, 577, 735, 772, 790; 430 strips .exe); line 763 string "her W-id" (she/her for owner); lines 6-16, 153, 170, 423 docstring/comment | write guard: judges Write, Edit, Bash and PowerShell targets
forge/hooks/session_start.py | core, names inside | OLD_REPOS lines 705-706 (QAFactory, Forge-for-QAFactory repo names); "factory" at lines 27, 33, 695, 730, 735, 771; line 931 docstring Windows | prints session-start status lines: now, snapshot, hooks, worktrees
forge/board/answers.py | core | none | projects owner registry answers onto agent and browser views
forge/board/check_coverage.py | this project only | lines 33-38: archive/*light-factory-plan.md, specs/*light-factory-spec*.md, Russian plan headings and "Фаза" phase labels (Cyrillic) | checks spec and phase ids against the light-factory plan
forge/board/serve.py | core, names inside | Russian error and UI strings, lines 63-303 (Cyrillic, code); title_ru and note_ru fields, lines 94-104 | board server: reads worklist, writes owner answers
forge/board/digest.py | core, names inside | title_ru field (line 19, code); line 76 Windows comment-only | writes the board digest to stdout as bytes
.github/workflows/ci.yml | this project only | setup-go and hashFiles('factory/go.mod'), lines 81-90; sed on factory/go.mod, lines 84-85; Windows runner branch, line 77; comments lines 10-13 | CI workflow: job matrix, Go setup, all-green gate
.github/workflows/release.yml | this project only | factory/** path filters, lines 8-11; setup-go with factory/go.mod, lines 27-29; factory-build and factory_build.py; factory-package artifact; windows-latest matrix | builds and checks the factory release packages
.github/workflows/board-data.yml | core | none (no hit) | publishes the board queue to a branch on push to main
.claude/settings.json | core, names inside | line 2 "model": "opus" (hard-coded model id); line 13 matcher includes PowerShell | Claude Code project settings: model, compaction window, allow list, hooks
.codex/hooks.json | core, names inside | commandWindows PowerShell syntax, lines 9, 21, 33 (& python ...; exit $LASTEXITCODE) | Codex hook commands: session start, codex hook, pre-compact
.codex/config.toml | core, names inside | line 2 model = "gpt-6.2-sol" (hard-coded model id) | Codex default config: model and hooks flag
forge/caps.json | core | none | token and wall warn/stop caps per role
forge/carriers.json | core, names inside | line 7 "measure/runs/**" carrier | table: which file carries which kind of record
forge/remote.json | this project only | origin URL Xartaxana/Forge-for-QAFactory (line 2); measure_cleared owner-word quote in Russian (line 7); old_roots hashes | this repo's remote state: origin, visibility, measure clearance
forge/batteries.json | core | none | edge-case rows per input class, with the cases behind them
forge/rule-cuts.json | core, names inside | line 4 "factory/RULES.md" in the files list | rule-cut scan: file list and keep, prefix, gist numbers
forge/universality-names.json | core, names inside | roots factory/... (line 12); allow rows naming factory/*.go and claude-code paths (27-44); harness names claude, codex (line 20); golang (line 15) | name classes the universality check reads
forge/budgets.json | core, names inside | factory_code row factory/**/*.go (line 7); forge_code row includes measure/tools (line 8); gate_rules factory path (line 10); go_cyclomatic, go_cognitive, go_coverage (16-18) | ceilings per role and per artifact class
forge/refs.json | this project only | scan globs over this repo's CLAUDE.md, forge/, specs; allow rows naming factory/, measure/runs/, forge/specs (about 63 hits) | reference-scan globs and allow rows for this repo's docs
forge/factory-build.json | this project only | schema factory-build/1; out factory/bin; windows .exe suffix (lines 4, 7); CGO and ldflags | Go build targets, package list and flags for the factory binary
forge/ci-jobs.json | core, names inside | 19 of 35 rows carry a tie: 18 rows with setup ["go"] (lines 8-24 and 35; line 9 also "factory"; lines 23-24 Windows runner) and 1 row measure/tools/price.py (line 34); 16 rows carry none | CI job list: id, command, card, state, group
forge/product-docs.json | this project only | 40 hits: factory/README.md, factory/docs/*.md, factory/data/*.yaml, go run ./cmd/factory, .exe, FACTORY | doc pages and generated tables map for the factory
forge/mechanisms.json | core, names inside | 88 of 156 rows carry a tie (factory/ paths, go test, go_checks, factory word, Go tool names); 68 rows carry none | mechanism registry: each item's six answers

Counts: forge/mechanisms.json: 156 rows, 88 with a tie, 68 with none. forge/ci-jobs.json: 35 jobs, 19 with a tie, 16 with none.

Trail:
- Glob: forge/hooks/**/* ; forge/board/*.py ; .github/workflows/* ; forge/*.json ; .claude/settings.json ; .codex/* . Dotfile check: forge/hooks/**/.* gave no files, and .github/workflows/.* gave no files. Positive control of the dotfile form: **/.git* under forge gave forge\specs\.gitattributes.
- Grep, case-insensitive, content, one call per directory, tie pattern P = (factory|measure/|mybooks|ao3|go test|\.go\b|go\.mod|setup-go|golangci|C:[/\\]|QAFactory|Users[/\\]|i_mas|powershell|\.exe\b|cmd /c|win32|windows|Forge2-for-QAFactory|forge2-repo|forge-repo|_ru\b|russian|\bshe\b|\bher\b|[а-яё]|claude-[a-z0-9.-]+|opus|sonnet|haiku|gpt-). Paths: forge/hooks (glob !__pycache__/**), forge/board, .github/workflows, .claude, .codex. Hits by file: _io.py 5 lines; budget.py 16; codex_hook.py 2; foreign_write.py 14; git/pre-commit 1; git/pre-push 8; protected-roots.json 1; secret_scan.py 5; session_start.py 9; board check_coverage.py 6; serve.py about 30; digest.py 2; ci.yml 9; release.yml 13; board-data.yml 0; .claude/settings.json 2; .codex/hooks.json 3; .codex/config.toml 1. Zero-hit files (hio, limits, pre_compact, dispatch_line, usage_line, answers, board-data) are core. Positive controls for those core verdicts are the same P grep on the same directory, which hit the files listed above.
- A first pass used the same P with `\.exe` (no \b). It gave false hits on sys.executable and exec_module. I re-ran with `\.exe\b`; the table uses the re-run only.
- Grep, same P, glob {caps,carriers,remote,batteries,rule-cuts,universality-names,budgets,refs,factory-build,ci-jobs,product-docs,mechanisms}.json under forge: budgets 3, carriers 1, factory-build 4, remote 2, rule-cuts 1, universality-names 20, product-docs 40, refs 63, mechanisms 85 lines, ci-jobs 4 lines; caps.json and batteries.json 0 (positive control: budgets.json and carriers.json hit in the same run).
- Grep ^\s*\{"id" count: mechanisms.json 156, ci-jobs.json 35. Row-anchored P plus "go"|go_checks: mechanisms 88, ci-jobs 19.
- Grep -o P on session_start.py (9 lines); Grep count P on budget.py (16) and digest.py (2).
- Read, files opened: forge/hooks/hio.py, limits.json, pre_compact.py, dispatch_line.py, usage_line.py, codex_hook.py, _io.py, git/pre-commit (head); forge/board/answers.py (head); .github/workflows/board-data.yml, ci.yml (30 lines each); .claude/settings.json (30); .codex/hooks.json, config.toml (12); forge/mechanisms.json (8 lines), refs.json (30 lines), ci-jobs.json (whole), budgets.json, carriers.json, rule-cuts.json, remote.json, universality-names.json, factory-build.json, caps.json, batteries.json (whole).
- Outside the set but touched by a broad search's output (not opened, not used): a recursive Grep under forge with *.json printed lines from forge/archive/*.json; a Grep under .claude printed agent and skill lines. Neither changed a verdict.

Not done:
- Read in part only: forge/hooks/budget.py, foreign_write.py, git/pre-push, secret_scan.py, session_start.py (lines 27 and 33 not identified; they hit on "factory" only), board check_coverage.py, serve.py, digest.py, .github/workflows/release.yml, forge/product-docs.json, forge/refs.json (30 lines of 500+). For these, the description column and the ties come from grep hits and docstring fragments, not the full file. The verdicts rest on the hits, which settled them.
- Not in the set, not checked: forge/board/board.js, index.html, board.css (not .py); .codex/agents/*.toml; forge/hooks/__pycache__ (skipped by the DoD).
- The set is classified on the tie list only. A file with a non-listed tie (for example forge/tools/... paths or the forge/ path prefix) is marked core unless a listed tie holds.
- No verification run: no edits were made, so no post-edit run applies.
rows: 36

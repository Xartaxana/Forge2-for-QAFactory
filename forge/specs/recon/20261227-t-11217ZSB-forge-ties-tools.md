# t-11217ZSB: ties of forge/tools to this project (scout digest)

Saved verbatim by the Architect, session 3ddd721b, 27.12.2026, for the idea L-705ZSB
(goal document `forge/specs/20261227-forge-standalone-plan.md`). The Architect's spot check stands in the
journal's `accept` line of the task.

Scout report t-11217ZSB: ties in forge/tools/*.py (read-only map, no edits, no journal.py run, no accept or reject). Verdicts are my classification as asked; nothing here is a recommendation.

Key: "names" = a function or constant holds the name. "comment-only" = the tie sits in a comment or docstring only. Line numbers are not given; the holder is the function or constant.

file | verdict | ties (name, holder) | what the file does
--- | --- | --- | ---
archive.py | core, names inside | store_roots: Claude-Data (AppData path), claude-code-sessions, claude-app-sessions, codex-sessions; wanted_filter: claude-projects; spawn_auto: os.name "nt" branch; main: POSIX nice, Windows only in comment | Archives agent session transcripts as xz files, incrementally.
band.py | core, names inside | money: measure/rates.yaml in the no-rates message; module-level measure/tools in comment-only | Prints one session's token and cost band from transcripts.
carry.py | core, names inside | DECIDER and DECIDER_DOOR: owner decider forms; CYR (Cyrillic range) used by cells_findings; VERDICTS: waits-owner; Rules: owner's-word door text; module docstring factory (comment-only) | Checks carry ledgers: every old-forge item has a verdict row.
ci.py | core, names inside | check_fields: "windows-latest" runner name; SETUP ("go","pip"); LIST_REL: forge/ci-jobs.json; run_all owner comment (comment-only) | Runs or lists the one CI job list, locally or as a matrix.
clone_ratchet.py | core | none; no hit in T1-T5, T7-T8; T9 hits are the sliding-window helper windows() and prose, not Windows; roots come indirectly from ratchets.ROOTS | Clone ratchet: copied logic checked against a baseline.
crap_ratchet.py | core | none; no hit in T1-T9; roots indirect via ratchets.ROOTS | CRAP and complexity ratchet over the roots.
dispatch.py | core, names inside | REQUIREMENTS and otherwise_problems: factory/RULES.md, factory/ strings; MECHANISM: factory/RULES.md; READER_ROOTS: factory/, measure/tools/; CHANGE_PATHS: factory/, forge/tools/; RECORDS: forge/owner-words.yaml, forge/worklist.yaml; CI_ONLY: go-* job names; ci_only_lines: startswith("factory/"); envs: cmd.exe Windows warning; memory_lines: Russian label; C:/x examples in TAIL, KEY, entry, candidate, judge are comment-only | Checks a dispatch header and prints its context lines.
factory_build.py | this project only | CONFIG: forge/factory-build.json; NO_ROW; source_hash, toolchain: factory/go.mod, factory/*.go; build: ./cmd/factory with GOOS/GOARCH; copy_parts, build_all: factory/ parts and factory/bin; package; Win32 comment-only | Builds the factory executables, packages them, judges release binaries.
go_checks.py | this project only | GO (windows gate); module_findings: factory/go.mod, go.sum; format_findings: gofmt, factory/**/*.go; metrics, judge, tool_result: go test, go test -list; tool_result: native Windows gate; crap4go_findings and run: factory/ root; exe: .exe suffix; OWN: forge/tools/go_metrics; ANALYZERS: factory-pinned tool versions | Go quality gates over the factory's Go tree.
install_smoke.py | this project only | module import of factory_build; clean_env: factory_env; main: forge/factory-build.json targets, factory/bin; smoke: go build target fields, GOCACHE comment-only | Installs the built factory package into a scratch project.
journal.py | core, names inside | clone_ids: forge/worklist.yaml, forge/owner-words.yaml; witness: cmd.exe hint and Git Bash drive-path regex; take_lock: msvcrt (Windows lock); EVENTS: ask_owner; door: C:/QAFactory (comment-only); clone_ids docstring measure/ (comment-only) | Writes and reads the per-session event journal.
landing.py | core | none in code; module docstring only (comment-only): "factory files" case text, owner-words record, owner's; T1 and T7 hits are there | Finds silently lost files and conflict markers in merges.
lint_ratchet.py | core | none; no hit in T1-T9; roots indirect via ratchets.ROOTS | Pyflakes lint ratchet against a baseline.
memory.py | core, names inside | fold: replace("ё","е") Russian folding; module docstring names --ru/--en flags (argparse not read); live_sources: .codex store; archived_sources: claude-projects; lp: Windows long-path prefix (os.name nt); registries: owner-words.yaml, worklist.yaml; her/she wording and W-713VHO in docstrings or comments (comment-only) | Searches past conversations and registries by word.
mutate_once.py | core, names inside | go_test: go test -json list; go_paths, review_paths: factory/, factory/go.mod, .go targets; PY_DIRS: forge/tools, measure/tools; main: "relative to factory/" help text | Runs one manual Go or Python mutant in a clean review tree.
other_vendor.py | core, names inside | ADAPTER: measure/tools/codex_arm.py; model_of: .codex/agents/critic.toml; check_commit: Windows comment (comment-only) | Launches one other-vendor review session and writes its verdict file.
product_docs.py | core | none in code; Windows in docstrings and one comment only (comment-only); T9 hits only there | Builds product pages and the release readme from data-file lists.
ratchets.py | core, names inside | ROOTS: factory, measure/tools; drift_line: "py -" Windows launcher command text; RESOLVE_DOOR: forge/owner-words.yaml; module import of words; BINARY_SUFFIXES includes .exe (a file list, not a command) | The one driver module of the list ratchets.
refs.py | core, names inside | CODE_DIRS: forge/tools/, measure/tools/, factory/tools/, factory/cmd/; PathJudge: os.name "nt" case fold; words_findings docstring owner-words (comment-only) | Checks references by key across rule and code files.
replay.py | core | none in code; module docstring (Windows by hand, owner's computer) and one comment-only mention; go-%d names are gate signals, not Go | Replays writer-model traces against real tools in clones.
retro.py | core, names inside | PWSH, PS_REMOVE, PS_OPTION_VALUE: PowerShell names; ps_tree, recurses, script_of, blocks, shell_calls: PowerShell parsing logic; QUESTIONS (Q5): "she alone" prompt; NAMES: ask_owner; store_tools .exe and module docstring Windows/owner (comment-only) | Counts a session's journal and transcript events for its retro.
rule_cuts.py | core, names inside | CODE: forge/tools/, measure/tools/, factory/tools/, factory/cmd/; confirm: owner's-word message; batch: Windows timing docstring (comment-only) | Gates rule-text cuts between two commits.
size_ratchet.py | core, names inside | MECH, PRODUCT, GO_ROOTS, TESTS: factory/ and measure/tools/ paths; GATES, VIEWS: factory/data/gate-rules.yaml, factory/data/dashboard.yaml; items: .go under GO_ROOTS; measure: _test.go; figure: .go counts; owed docstring owner word (comment-only) | Measures budget rows against their ceilings.
suppress_ratchet.py | core, names inside | SCOPE: measure/**, factory/**/*.py, factory/**/*.go; GO_MARKERS; markers: .go; scan: factory/ prefix and person's-word red text; update_with_record: factory/ prefix; module docstring factory Go (comment-only) | Finds suppression comments in Python and factory Go.
tlc.py | core | none; no hit in T1-T9 | Runs the TLC model checker over model runs.
trail.py | core | none in file; imports band, journal, retro (their ties sit in those rows); no hit in T1-T9 | Checks a scout's or critic's Trail against its transcript.
trim.py | core | none; no hit in T1-T9 | Keeps the last N lines of run output.
universality.py | core, names inside | DATA_ROOT, NAME_ROOTS, TEXT_ROOT, SCOPE: factory/ roots; CYRILLIC range constant used by file_scan; source_files: forge/factory-build.json, factory/bin | Scans factory/ code for product names and hard-coded forms.
vulture_ratchet.py | core, names inside | ROOTS: forge/tools, forge/hooks, forge/board, measure/tools | Dead-code ratchet over the tool roots.
words.py | core, names inside | REG: forge/owner-words.yaml; WHO: owner, lead, architect; SCOPES: factory, forge; WALK_TOPS: factory; FACTORY_DESIGN: forge/FACTORY.md; WORKLIST, STATE_LINE, EXEMPT, NO_RECORD_DOOR: forge/worklist.yaml, owner-words paths; cite_findings, line_findings, boot_line: "owner's word" texts; boot_line comment "her words" (comment-only) | Checks owner-words citations and their liveness.
worklist.py | core, names inside | RUSSIAN_RE: Cyrillic check; question_value, held_fields, add_checks: "holds no Russian" refusals; _ru fields: plain_values, scalar_field_problems, queue_fields, list_header, cmd_check, MERGE_RULES; group_cards: Russian labels; OWNER_FIELDS, HER_PRIORITY, BY_DOOR: owner-only fields; owner_road, owner_checks, base_problems: owner-set road | The one work list: records, sealed store, board view.
snapshot.py | core | none; no hit in T1-T9 | Writes a state snapshot before a compaction.

Counts: this project only 3 (factory_build.py, go_checks.py, install_smoke.py); core 10 (clone_ratchet.py, crap_ratchet.py, landing.py, lint_ratchet.py, product_docs.py, replay.py, snapshot.py, tlc.py, trail.py, trim.py); core, names inside 19.

Boundary cases (verdict kept, reasons stated): worklist.py and dispatch.py hold Russian or factory logic as constants and regexes, not as data names, so the "names inside" class is the closest fit. go_checks.py is "this project only" because its whole job is the factory's Go gates; mutate_once.py stays "names inside" because it also runs Python mutants.

Trail:
Glob forge/tools/*.py: 32 files.
Grep (i, forge/tools, *.py unless noted), hit counts:
T1 `factory`: 148 hits in 16 files (count, then content). Control: factory_build.py, 30 hits.
T2 `measure/|MyBooks|ao3`: 12 hits in 10 files; MyBooks and ao3 zero. Control: band.py, 2 hits.
T3 `go test|\.go\b|go\.mod|gofmt|golangci`: 38 direct .py hits in 5 files (go_metrics/*.go excluded, not .py). Control: go_checks.py, 14 hits.
T4 list-form Go `["']go["']\s*,|["']gofmt["']|golangci|GOOS|GOARCH|GOCACHE|\bgo-`: 19 lines in 7 files; replay's go-%d are gate names. Control: mutate_once.py go_test (list form, hit).
T5 `C:[/\\]|QAFactory|\\Users\\|/Users/|i_mas`: 11 hits in 2 files (dispatch 9, journal 2). Control: dispatch.py hit.
T6 `Forge2-for-QAFactory|forge2-repo|forge-repo`: 0 hits in forge/tools. Control, same pattern on CLAUDE.md: 1 hit.
T7 `_ru\b|in Russian|russian|\bshe\b|\bher\b|\bowner\b|Cyrillic|[А-Яа-яЁё]`: 148 hits in 16 files; many are generic "owner". Control: worklist.py `_ru` hits.
T8 `claude-[a-z0-9.-]+|opus|sonnet|haiku`: 6 hits in 2 files (archive 5, memory 1), all folder names (claude-projects, Claude-Data, claude-code-sessions, claude-app-sessions); no model id. Control: archive.py.
T9 `powershell|cmd\.exe|\.exe\b|\bwin(32|dows)\b|schtasks|where\.exe`: 46 hits in 15 files. Control: dispatch.py cmd.exe, 2 hits.
T10 `windows|win32|codex|ADAPTER\s*=|Codex|\bnt\b` (content): listed in full, not counted.
T11 def and constant index (`^(def |class |[A-Z][A-Z_0-9]* ?= )`) over 21 files, used to map hits to holders.
Read: forge/tools/<each of the 32 files>, first 12 lines; ratchets.py lines 43-51.
Also Grep product_docs.py (owner|worklist|measure|factory|C:/|windows, 20 head limit).
Not read: forge/specs, forge/archive, logs, forge/worklist.yaml, forge/owner-words.yaml.

Verification: no edits, so no verification run. Checks: Glob 32 = rows 32.

Not done:
- memory.py --ru/--en flags: only the module docstring was read; argparse not opened.
- Full per-hit symbol mapping for worklist.py, words.py, retro.py and carry.py: the main holders are listed, not every owner hit.
- Comment-only rows for replay.py, product_docs.py and landing.py name the docstring, not a function.
- Core verdicts rest on zero hits in the T1-T9 forms plus the 12-line headers; no body was read in full.
- Digest exceeds the 2,000-character final-message cap because the dispatch requires one row per file; delivered whole, not truncated.
- rows: 32 of 32

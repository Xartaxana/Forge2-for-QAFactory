# Scout digest t-11125DJU: what the factory holds that product pages can be generated from or must describe

The scout's final message, verbatim (session 2cf7c849, 26.12.2026, for forge/specs/20261226-product-docs-plan.md).
The line numbers in its trail are the scout's own reading ranges.

**Digest: t-11125DJU (scout, read-only)**

Summary: all six items (b1 to b6) are answered from the files named below. Nothing was written. No edit was made, so no verification run applied. I did not run journal.py. Verdict on the DoD: met for b1 to b6 within the read scope. No judgment or recommendation is given.

**b1. The `factory` program (factory/cmd/factory/*.go)**

- Command table: `factory/cmd/factory/main.go::commands()`. Each entry has name, usage, run, check and whileStopped. Nine top-level commands, in order: version, install, host_adapter, knowledge, journal, collect, free, dashboard, stop.
- Dispatch: `factory/cmd/factory/main.go::run()`. It matches args[0] to a name, then calls `check`, then `refusedByStop`, then `run`. `main()` calls `run`.
- Help text: `factory/cmd/factory/main.go::usage()` prints `usage: factory <usage>` for every entry of `commands()` to stderr and returns 2. It runs when the first word is empty or unknown. So one output lists every top-level command, but it lists no subcommands.
- Refusal text: `factory/tools/local/refusal.go::Usage(problem, form)` builds each refusal from the tool's own Usage constant.
- Subcommands, by the symbol that holds them:
  - version (`factory/cmd/factory/version.go::version`, `checkVersion`): no subcommands. Takes no arguments. Prints "factory source <source>" via `versionLine()`.
  - install (`factory/tools/install/install.go::Usage`, `CheckArgs`): `--digest`, or `--project <folder> --trust-sha256 <approved digest> [--after-cut]`.
  - host_adapter (`factory/tools/host_adapter/adapter.go::Usage`, switch in `CheckArgs`): `list`; `register --print [--profile <id>] [--name <name>]`. The `gone` map refuses removed verbs `probe` and `grant`.
  - knowledge (`factory/tools/knowledge/cli.go::shapes`, `Usage` built by `usageOf`, switch in `Run`): `add`, `stale <id>`, `set <key>`, `list [--all]`.
  - journal (`factory/tools/journal/commands.go::Usage`, map `allowed`, switch in `Run`): `tickets [--ticket <t>]`, `refile --request <id> (--to <ticket> | --about <words>)`, `remind --days <n or never>`. `ReadOnly` lets `tickets` run while stopped.
  - collect (`factory/tools/collect/collect.go::Usage`, `parse`, `Run`): `words --file <file>`; `finding [--kind <word>] [--task <id>] --file <file>`.
  - free (`factory/tools/free/free.go::Usage`, map `subcommands`, `parse`, `Run`): `start`, `status`, `resume`, `next`, `said`, `ask`, `ceiling`. The `gone` map refuses `run` and `wait`.
  - dashboard (`factory/tools/dashboard/cmd.go::Usage`, `CheckArgs`, `Run`; `wordArchive` = "archive" and `wordShow` = "show" in `factory/tools/dashboard/archive.go`): `page [--end]`, `archive <id>...`, `show <id>...`.
  - stop (`factory/tools/stop/stop.go::Usage`, `CheckArgs`, `Run`): `stop [--lift]`.
- Test `factory/cmd/factory/verbs_test.go::TestNamedVerbsAreShipped` checks that verbs named in text are shipped. Not run.

**b2. factory/tools: package folders and package comments**

Count: 16 folders. Each entry is folder, then the first sentence of its package comment.

- changes: "Package changes asks the project's git which files changed since a request began (D-87IMT, W-689IMT): the one place that runs git."
- collect: "Package collect stores authorized free-request paths and words locally."
- dashboard: "Package dashboard prices what a request used: tokens times a dated rate row (the rules of measure/tools/price.py)."
- free: "Package free runs a free request: its record, the briefs of its stages for the agent that leads it, and their gates."
- host_adapter (package `hostadapter`): "Package hostadapter reads the shipped host profiles: the session id, the transcripts and the command's form."
- install: "Package install verifies and installs a released factory package."
- journal: "Package journal records local free requests and their ticket assignments."
- knowledge: no package comment. The only comment above `package knowledge` in `factory/tools/knowledge/knowledge.go` is "// card: C3-6, A49". Positive control: the search `^// Package ` over factory/tools `*.go` gave 15 folder hits, and this folder gave none.
- local: "Package local confines the free-request writers to the chosen work directory."
- opened: "Package opened is the record of the places a person opened for the factory's agents to write in her product repository: one row per answer she chose at the ban (`allow` or `deny`), standing for its glob and its branch (or every branch); the last one decides." Sentence continues onto the second comment line.
- pages_check (package `pagescheck`): "Package pagescheck reads the craft page index and the gate rules; the index's checks and the How checked renderer are its tests."
- paths: "Package paths resolves the free command's project independently of its executable."
- rows: "Package rows reads the free request's data tables: its stages, its briefs and the slots of a brief."
- secret_rows (package `secretrows`): "Package secretrows masks sensitive text using the installed package's secret table."
- stop: "Package stop is the person's emergency stop of the factory in one project: a flag file in the work folder."
- testpkg: "Package testpkg gives a test its own copy of the factory package data."

**b3. factory/data (top-level files; all eight have JSON syntax under a .yaml name and no comments)**

- secret-patterns.yaml: schema `secret-patterns/2`; `rows` of 18 masking patterns (ids env-file … auth-header), kinds path_glob and token_regex.
- knowledge-keys.yaml: `version` 1; `keys` = commands, stand, secret_patterns, areas (each with default, absent_means, source_must_be); `guidance` (two strings).
- gate-rules.yaml: schema `gate-rules/1`; `rows` T1 to T5 (each with over, when, checks, owner, class, protects, origin, on_unknown).
- rates.yaml: `rows` of model prices (model, in, out, cache_read, cache_write, currency, tariff_date, source, basis; optional prompt_over, speed). Row count not measured.
- dashboard.yaml: `rows` of ten section ids (trends, summary, by_request, by_ticket, by_model, by_day, token_composition, top_tools, human_wait, warnings); `limits` (active_gap_s 120, end_build_cap_s 60, shown_closed 5, trend_weeks 12); `signs`; `scales` (severity, level); `labels` (not read).
- craft-pages.yaml: schema `craft-pages/1`; `common` (self_check_open/close, how_checked_head, entry_line, command_name, command_about, command_text, command_default, critic_criteria, and more not read).
- free-stages.yaml: schema `free-stages/1`; `rows` = free_plan, free_onboard, free_execute, free_check, free_final; `ceilings` = work_s, stages.
- assignments.yaml: schema `assignments/1`; `rows` of brief texts. Counted 63 rows with a `kind` key (grep `"kind": "[a-z_]+"`). Kinds are performer (one per stage), feed_first, feed_next, gate_return, many part_* fragments, ban_question, changes_question, free.
- Subfolder `factory/data/hosts/`: claude-code.yaml, codex.yaml (not in the b3 folder listing, but inside the package; see b4).

**b4. Release package and installer-facing files**

- Included paths: `forge/factory-build.json` key `"package"` = ["START.md", "craft", "data", ".gitattributes"]. `forge/tools/factory_build.py::package_parts(cfg)` reads and validates that list. `copy_parts(parts, stage)` copies each `factory/<part>` (directories whole, so `factory/data/hosts/` and all 33 craft files are included). `package(cfg, out)` then builds `bin/` (targets in factory-build.json `"targets"`: windows, linux, darwin × amd64, arm64; `"out": "factory/bin"`) and runs `install --digest` on the staged executable.
- Not in the package by that list: factory/RULES.md, factory/cmd, factory/tools, factory/go.mod, visual/, forge/.
- `.github/workflows/release.yml` (read whole): triggers workflow_dispatch and pull_request on factory/**, .gitattributes, forge/factory-build.json, forge/tools/factory_build.py, the workflow. Matrix ubuntu-latest and windows-latest. Build job runs `python -B forge/tools/factory_build.py package …` and uploads artifact `build-${{ matrix.os }}` (retention 1 day). Compare job diffs the two builds, checks digests, and uploads artifact `factory-package` only on workflow_dispatch. The file has no GitHub Release or tag step.
- Installer-facing text in the package: `factory/START.md`. Its first heading is "# Free requests in your project" (preceded by a card comment). First sentence: "The factory works in the project it is started in." The text addresses the agent working in the project and refers to "the person" in the third person (e.g. "Have the person verify the release…").
- README or guide: none in the package. Positive control: `Glob **/README*` under visual/ found visual/README.md. Negative: `Glob factory/**/*` lists no README and no file with "guide" in its name.

**b5. Variety walk axes**

- forge/specs, the frame: `forge/specs/20261125-forge2-light-factory-spec.md`, heading "## 1. Frame and invariants", bold label "**Variety walk** (`architecture.md` § A forms):". The axes have no names, only numbers and a "held by" phrase. Quotes (each truncated):
  - axis 1: held by key -- commands, `repositories` (C3-6)
  - axis 2: held by entry|role -- surface kind is an open knowledge entry (2g)
  - axis 3: held by key|role -- test command, test roots, `test_timeout_s`
  - axis 4: held by table|role -- `readiness`
  - axis 5: held by role -- every source route
  - axis 6: held by key|table -- destination and form per result kind
  - axis 7: held by key|role -- stand keys, raise permission
  - axis 8: held by table|role -- host profile (C4-5); a second "axis 8:" line (runner) follows
  - axis 9: held by table|key -- stops in stage rows, question forms, key "who answers"
  - axis 10: held by key -- person-doc language (F4)
  - axis 11: held by table|role -- stage 4 by requirement group
  - axis 12: held by role -- start with functional craft
  - axis 13: held by key -- no request before onboarding
- Other forge/specs files cite these axes by number (e.g. forge/specs/20261212-comparison-run-spec.md, "Variety walk (frame section 1). Axes 1-7, 9-13: variety: none"). They list no new names.
- factory/RULES.md, heading "## Universality across projects": no axis list and no numbered axes. The section speaks of "a variety axis" in general terms and says closed variety "lives in data". Positive control: `(?i)axis` over factory/RULES.md returns 2 hits, so the search works.

**b6. Diagrams and visual README**

- forge/FACTORY.md has 4 mermaid blocks (opening fences matched by `mermaid`; closing fences not separately counted). Their sections:
  - "## 3. Маршрут истории: шесть стадий" (route of the history: six stages)
  - "## 5. Выход из стадии: отказ, обрыв, тупик" (exit from a stage: refusal, break, dead end)
  - "## 6. Запись истории: кто что пишет" (writing the history: who writes what)
  - "## 12. Карта репозитория" (repository map)
- visual/README.md, first lines: title "# Основная идея фабрики в картинках" (the factory's main idea in pictures). First sentence: "Страницы ремесла дают агенту знания о том, как тестировать." (Craft pages give the agent knowledge of how to test.) It then lists six numbered pictures and a section "## Как свободный агент проверяет свою работу" (how a free agent checks its own work). The README does not say what the pictures are for beyond this.

**Not done**

- factory/craft/*.md contents: only the file names were read (Glob). Not read: factory/data/hosts/*.yaml.
- Data row bodies beyond the first 25 lines: rates.yaml (row count), craft-pages.yaml (rest of `common`), gate-rules.yaml (T1 and T2 read only), dashboard.yaml `labels`.
- Code bodies beyond the named symbols. Not read: the install, journal and free internals beyond what the symbols show.
- factory/RULES.md except the Universality section. forge/FACTORY.md body beyond headings and mermaid placement.
- forge/specs: only the file list and the frame section. forge/specs/recon/20261226-product-docs-recon.md (background, section 3) was not read; b1 to b6 did not need it.
- Non-goals respected: forge/archive, measure/, logs/ not read. Nothing written. No journal accept or reject run.
- Tokens not measured. Wall time not measured.

**Trail**

- Globs: factory/cmd/factory/*.go; factory/tools/**/*; factory/data/*; forge/specs/*.md; factory/**/*; factory/*; visual/ with **/README*.
- Greps: `^(func |var |const |type …)` in factory/cmd/factory; `^// Package ` in factory/tools *.go (positive control); `Usage\s*=` and related across factory *.go; `case "…"` and `func (Run|CheckArgs)(` in factory/tools non-test; `mermaid` and `^#{1,6} ` in forge/FACTORY.md; `(?i)variety walk` in forge/specs *.md; `(?i)universality|variety` and `(?i)axis` in factory/RULES.md; `parts\s*=|def |PARTS` and `include|copy|README` in forge/tools/factory_build.py; `\.md|README|guide|START` in forge/factory-build.json; `(wordArchive|wordShow)\s*=` in factory/tools/dashboard; `"(stage|kind)"` and `"id"` in factory/data/assignments.yaml and gate-rules.yaml; `^#{1,4} ` in forge/specs/20261125-forge2-light-factory-spec.md.
- Files read: factory/cmd/factory/main.go, version.go; factory/tools/free/free.go (first 130 lines); collect/collect.go (first 100); dashboard/cmd.go (first 70); knowledge/knowledge.go (first 30); knowledge/cli.go (first 120); journal/commands.go (228 to 322); host_adapter/adapter.go (1 to 67); install/install.go (first 40); opened/opened.go (first 6); pages_check/pages_check.go (first 6); factory/data/*.yaml (first 25 lines each); factory/START.md (first 30 lines); .github/workflows/release.yml (whole); forge/factory-build.json (whole); forge/tools/factory_build.py (75 to 96, 244 to 300); forge/specs/20261125-forge2-light-factory-spec.md (55 to 99 and the heading list); factory/RULES.md (77 to 82); visual/README.md (first 25 lines).

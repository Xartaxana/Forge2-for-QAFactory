# Recon t-11135OFO: how forge reads the factory program, its usage output, its data files, the existing texts (L-686DJU)

The scout's final message, verbatim (saved by the coordinator of cloud session de1888d4, 26.12.2026). Spot check by the acceptor, by a run the scout could not make: `GOTOOLCHAIN=go1.26.12 go build -o <scratch>/factory-bin ./cmd/factory` in `factory/`, then the binary with no arguments: nine lines on stderr, each `usage: factory <form>`, exit 2; `help` the same, exit 2; `free` alone prints `name a subcommand; use factory free start ...`, exit 2; `version` prints `factory source unknown`, exit 0. `go run ./cmd/factory` adds its own stderr lines around the nine (`go: downloading go1.26.12 (linux/amd64)` before, `exit status 2` after) and exits 1. b3 and b4 hold.

---

Digest for t-11135OFO (scout, read-only; no file written, no shell, no journal call, no edits, so no verification run applies).

b1. forge/tools/factory_build.py
- Go callers: factory_build.py::go is the wrapper. Callers: ::toolchain (`go env GOVERSION`), ::build (`go build ...`), ::host_target (`go env GOHOSTOS GOHOSTARCH`).
- ::build command line: `go build -trimpath -buildvcs=false -ldflags "-s -w -buildid= -X main.source=<sha256>" -o <tmp>/<name> ./cmd/factory`. The -trimpath and -buildvcs=false come from flags.build; the ldflags value is flags.ldflags + " -X main.source=" + digest. The list is passed without a shell.
- Working directory: ROOT/factory for every go call. Git calls and the pre-push loader run at ROOT. The `install --digest` run in ::package runs with cwd = the staging folder.
- Environment, set in ::go: dict(os.environ, GOFLAGS="", GOENV="off", GOWORK="off", **settings). ::build adds CGO_ENABLED (from flags.CGO_ENABLED, "0"), GOOS and GOARCH. GOTOOLCHAIN is not set anywhere in code; it appears only in the error text of ::toolchain, which tells the person to set it. Other variables are inherited. ::package runs the built binary's `install --digest` with factory_env(), which drops variables starting FACTORY_.
- Binary location: factory/bin/<goos>-<goarch>/factory (.exe for windows), i.e. cfg["out"] + filename(target). ::build compiles into a tempfile.TemporaryDirectory beside the destination, then output.replace(destination). In package mode the root is <out>/bin/.
- Stdout/stderr/exit: factory_build.py::run uses subprocess.run(..., stdout=PIPE, stderr=PIPE, check=True). There is no returncode test. Failure arrives as CalledProcessError, and ::detail returns its stderr text. Stdout is read via .stdout.decode() in ::host (version), ::host_target, and ::package (parse_digest). ::build raises OSError when no file was produced. __main__ catches OSError, ValueError and CalledProcessError and exits 2 with "cannot judge: ...".
- Timeout: none. No timeout appears in the file (positive control: the same search shape matched def and argv lines; the subprocess|timeout count of 10 hits were all subprocess lines).
- Subcommands (factory_build.py::main; usage line on stderr with exit 2: `usage: factory_build.py build|host|check | package <out>`):
  - build: builds all six targets into factory/bin (::build_all); prints `<name>: built` or the problems; exit 1 if any failed.
  - host: builds only the host-target row, and only when the existing binary's version line differs from `factory source <digest>`; prints `fresh` or `built`; exit 2 when there is no row or the build fails.
  - check: compares git-tracked factory/bin entries (git ls-files -s) with fresh builds (::compare). Off a release (::is_release reads the pre-push ref pattern) it prints the tracked list or "binaries not judged here"; exit 1 on a difference.
  - package <out>: copies the package parts into a staging folder beside <out>, builds all targets there, runs install --digest on the host binary, renames the stage to <out> and prints the digest; exit 1 on refusal, 2 for "cannot build here".

b2. forge/factory-build.json (schema factory-build/1; six top-level keys)
- schema: "factory-build/1".
- targets: array of 6 rows {goos, goarch}, with suffix and exec_bit on the windows rows. First three: {"goos": "windows", "goarch": "amd64", "suffix": ".exe", "exec_bit": false}, {"goos": "darwin", "goarch": "arm64"}, {"goos": "linux", "goarch": "amd64"}.
- package: array of 4: "START.md", "craft", "data", ".gitattributes".
- out: "factory/bin".
- flags: object with CGO_ENABLED "0", build ["-trimpath", "-buildvcs=false"], ldflags "-s -w -buildid=".
Readers:
- forge/tools/factory_build.py::main loads CONFIG (the package branch and the build/host/check branch).
- ::source_hash hashes the CONFIG bytes. ::package_parts reads package; ::host_row and ::build_all read targets; ::host and ::build_all read out; ::build reads flags.
- forge/tools/install_smoke.py::main reads fb.CONFIG.
- forge/tools/universality.py::source_files holds the path string "forge/factory-build.json"; its read was not checked.
- Tests: forge/tests/test_factory_build.py and forge/tests/test_budgets.py use it.
- .github/workflows/release.yml lists it as a path trigger.

b3. factory/cmd/factory/main.go
Usage body, verbatim (main.go::usage):
```
func usage() int {
	for _, c := range commands() {
		if _, err := fmt.Fprintln(stderr, "usage: factory", c.usage); err != nil {
			break
		}
	}
	return 2
}
```
- Printed to stderr, exit 2. main.go::main calls os.Exit(run(...)). main.go::run calls usage() when there are no arguments or the first word matches no command. So no arguments, help, -h and any unknown word all print the table and exit 2. There is no help command.
- The table prints 9 lines, `usage: factory <form>`, one per entry of main.go::commands: version, install, host_adapter, knowledge, journal, collect, free, dashboard, stop.
- Dispatch: main.go::commands is the table (name, usage, run, check, whileStopped). main.go::run matches the name, calls check(args[1:]) (refusal via project.go::report), then main.go::refusedByStop, then run.
- Refusals from a tool go to stderr through project.go::report: exit 2 when the error has ExitCode() (local.Usage builds one), exit 1 otherwise.

b4. Usage constants under factory/tools
- Count: 8 of 16 folders have one, found by `Usage` in factory/tools/*.go.
  - const Usage: collect/collect.go, dashboard/cmd.go, free/free.go, host_adapter/adapter.go, install/install.go, journal/commands.go, stop/stop.go (7).
  - var Usage = usageOf(shapes): knowledge/cli.go (1, built from the shape table).
  - local/refusal.go::Usage is a function, not a constant.
- Verbatim, short form (factory/tools/stop/stop.go::Usage): const Usage = "stop [--lift]"
- Reaching it: `factory <tool>` with no further arguments calls the tool's CheckArgs with an empty slice. The refusal is built by factory/tools/local/refusal.go::Usage as "<problem>; use factory <Usage>", printed on stderr with exit 2 (project.go::report). Examples: knowledge/cli.go::parseArgs "expected set, add, stale or list"; free/free.go "name a subcommand".
- `factory <tool> help`: no help word exists. grep for "help", "-h", "--help" over factory/tools/*.go and main.go finds nothing. The word is refused as an unknown subcommand, e.g. free/free.go ("%q is not a free subcommand") or knowledge/cli.go ("unknown knowledge command"), exit 2.

b5. factory/data
- Glob factory/data/*: 8 files. Grep count over factory/data: 10 files; the 2 extra are hosts/claude-code.yaml and hosts/codex.yaml.
- Every file is JSON text under a .yaml name (each one read starts with `{`).
- assignments.yaml: object; schema "assignments/1"; rows array of 63 (`^    \{` count). Row keys seen: kind, stage, text.
- craft-pages.yaml: object; schema "craft-pages/1"; common (object); actions (array); pages (array); not_carried (array). 78 lines of `^    \{` across actions and pages, not split.
- dashboard.yaml: object; rows array of 10 {"id": ...} (trends, summary, by_request, by_ticket, by_model, by_day, token_composition, top_tools, human_wait, warnings); limits, signs, scales, labels (objects).
- free-stages.yaml: object; schema "free-stages/1"; rows array of 5 (ids free_plan, free_onboard, free_execute, free_check, free_final; keys id, label, runs_on, exit, ...); ceilings array of 2.
- gate-rules.yaml: object; schema "gate-rules/1"; rows array of 5 (T1 to T5 with keys id, over, when, checks, owner, class, protects, origin, on_unknown).
- knowledge-keys.yaml: object; version 1; keys array of 4 (commands, stand, secret_patterns, areas); guidance array of 2 strings.
- rates.yaml: object; rows array of 47 (keys model, in, out, cache_read, cache_write, cache_write_1h, currency, tariff_date, source, basis; some have off_peak, prompt_over, speed).
- secret-patterns.yaml: object; schema "secret-patterns/2"; rows array of 18 (keys id, kind, pattern, what; one row also has ref).
- hosts/claude-code.yaml: object; top-level keys id, origin, names, entry_place, session_source, command, session_id_from, transcript.
- hosts/codex.yaml: object; top-level keys id, origin, names, entry_place, session_source, session_id_from, transcript (no command).

b6. factory/tools (16 folders, factory/tools/*/*)
| folder | Go | Usage | tests |
|---|---|---|---|
| changes | yes | no | yes |
| collect | yes | yes (const) | yes |
| dashboard | yes | yes (const) | yes |
| free | yes | yes (const) | yes (also testdata/ with .md) |
| host_adapter | yes | yes (const) | yes |
| install | yes | yes (const) | yes |
| journal | yes | yes (const) | yes |
| knowledge | yes | yes (var) | yes |
| local | yes | no (func Usage) | yes |
| opened | yes | no | yes |
| pages_check | yes | no | yes |
| paths | yes | no | yes |
| rows | yes | no | yes (also testdata/ with .md) |
| secret_rows | yes | no | yes |
| stop | yes | yes (const) | yes |
| testpkg | yes | no | no |

Wired into main.go::commands (through factory/cmd/factory): collect, dashboard, free, host_adapter, install, journal, knowledge, stop. Imported by factory/cmd/factory/project.go: free, host_adapter, install, knowledge, local, paths, secret_rows, stop. pages_check and rows are imported only by verbs_test.go. changes and opened are not imported by factory/cmd.

b7. Existing texts about the product
- factory/*.md (Glob): RULES.md, START.md (2).
- factory/craft/*.md (Glob): 33: accessibility, levels, localization, compatibility, exploration, api-and-contract, impact-analysis, command-line, check-selection, event-driven, deep-look, manual-pass, background-processes, bug, data-migrations, concurrency, automate, test-data, stand, test-doubles, security, no-environment, test-design, performance, privacy, questions-to-person, requirements, red-analysis, onboarding, test-code, regression, test-case, report.
- factory/README.md: absent (Glob factory/README.md: no files; positive control: Glob factory/*.md found 2 files).
- factory/OVERVIEW.md: absent (same).
- factory/docs: absent (Read factory/docs: "File does not exist"; positive control: Read factory/craft returned EISDIR, so Read reaches directories).
- Outside factory/: root README.md and forge/FACTORY.md exist (Glob).
- forge/specs/recon/20261226-product-docs-recon.md finds:
  - F1: no text says what the factory does today; section 1 row "as built: what the product does today | none | nothing".
  - F2: the FACTORY.md paragraph "Состояние" and the README.md status line both said the factory has no tools folder; the recon says both are corrected in its commit.
  - F3: a co-change proxy: 62 of 255 commits touching factory/tools or factory/cmd also touch forge/FACTORY.md, README.md, factory/START.md, factory/RULES.md or factory/craft/ (13 touch FACTORY.md).
  - F4: L-325JGZ, open, the documents-for-the-person record, which holds only its title.
  - F5: forge/mechanisms.json pattern; F6: COORDINATOR.md rules on new main documents and CHANGELOG fragments.
  - The recon's "intent" row names forge/BOOT.md, forge/FACTORY.md, forge/PRINCIPLES.md (target picture, not as-built).

Verdict and memory: no verdict is given and no journal call was made. The memory notes were not used for this recon.

Trail:
- Grep: `"go"|exec\.Command|GOTOOLCHAIN|GOFLAGS|timeout|Timeout|Stdout|Stderr|ExitCode|def |subcommand|add_parser|argv` on forge/tools/factory_build.py; `subprocess|timeout` count on the same file.
- Grep: `factory-build\.json|factory_build|CONFIG\b` over the repo (paginated), then `factory-build|factory_build\.py|CONFIG\b` with glob `*.py` over forge/.
- Grep: `\bUsage\b\s*(=|:=|string)|const\s+Usage|var\s+Usage` over factory/; `Usage|"help"|"-h"|"--help"` over factory/tools with glob `*.go`; `"factory/tools/[a-z_/]+"` and `func report\(|os\.Exit|ExitCode\(\)` over factory/cmd/factory.
- Grep: `.` count over factory/data; `^\s*\{"id"` and `^\s*\{"model"` counts; `^    \{` counts on assignments, dashboard, gate-rules, craft-pages; `^  "[a-z_]+":|^  \}|^\]|^\}` on craft-pages; `^  "[a-z_]+":` over factory/data.
- Grep: `^def \w+|^    config = |^    cfg = ` over forge/tools with glob `{install_smoke.py,universality.py}`; `func \(?\w*\)?\s*CheckArgs|func CheckArgs` over factory/tools.
- Glob: factory/data/*, factory/tools/*/*, factory/*.md, factory/craft/*.md, factory/README.md, factory/OVERVIEW.md, factory/docs/**, factory/*, README.md, forge/FACTORY.md, factory/**/*.md.
- Read: forge/tools/factory_build.py (whole), forge/factory-build.json, factory/cmd/factory/main.go (whole), factory/cmd/factory/project.go (20 to 45), factory/tools/knowledge/cli.go (1 to 60), factory/tools/local/refusal.go, factory/tools/free/free.go (23 to 26), factory/go.mod, factory/data/free-stages.yaml, knowledge-keys.yaml, secret-patterns.yaml, rates.yaml (30 lines), gate-rules.yaml (30), dashboard.yaml (25 and 250 to 277), assignments.yaml (25), craft-pages.yaml (25), hosts/codex.yaml (25), forge/specs/recon/20261226-product-docs-recon.md, factory/docs and factory/craft (existence checks), and the persisted grep output.

Not done:
- No go command was run (no shell); GOTOOLCHAIN and go env behaviour are unmeasured.
- craft-pages, assignments and dashboard were read only for top-level keys and row counts; the 78 craft-pages rows are not split between actions and pages.
- The per-tool behaviour of `factory <tool>` with no arguments rests on the refusal call sites; the CheckArgs bodies were not read.
- universality.py::source_files: the read of the path string was not checked.
- The recon's git-derived numbers (162 files, 1371 specs, the F3 co-change counts) were not re-measured; a scout has no git.
- forge/tests/test_factory_build.py was not read.

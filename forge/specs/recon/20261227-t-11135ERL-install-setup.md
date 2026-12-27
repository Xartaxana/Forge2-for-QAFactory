<!-- scout t-11135ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

## Digest: install and setup (factory, as built today)

Repo root: /home/user/Forge2-for-QAFactory. Paths are repo-relative under that root; keys are `path::symbol`. Source: code and data read directly. Nothing was built or run. Recorded outputs in forge/specs/recon/20261227-factory-inventory.md were checked against code, not re-run. No edits, so no verification run. No accept or reject run; no verdict given. No memory facts used.

### 1. What a person can do
- Print a release package's digest: `install --digest` (factory/tools/install/install.go::Run, factory/tools/install/tree.go::tree).
- Install a package into a project: `install --project <folder> --trust-sha256 <digest>`. It lands at `.light-factory/factory/` and writes a receipt (install.go::runInstall, factory/tools/install/swap.go::lockedInstall, factory/tools/install/state.go::writeWitness).
- Replace an installed copy: old one moved aside, result says `replaced` (swap.go::swap, state.go::status.print).
- Clear a cut install's leftover: `--after-cut` (swap.go::prepare).
- Print the version line: `factory version` (factory/cmd/factory/version.go::version).
- List shipped host profiles: `host_adapter list` (factory/tools/host_adapter/adapter.go::list).
- Print the harness setup text: `host_adapter register --print` (adapter.go::register).
- Not a product command: the package is built by forge/tools/factory_build.py `package` (release job in .github/workflows/release.yml, grep only).

### 2. Commands and flags
Command table: factory/cmd/factory/main.go::commands. Parsers: install.go::parse, ::valid; adapter.go::CheckArgs, registerArgs.
- `factory install --digest`: no other flag. Prints one lowercase 64-hex line: the tree digest of the package folder, main.go::packageRoot(executable) (the folder above the `bin/` holding the running executable; `.` if not under a `bin` folder).
- `factory install --project <folder> --trust-sha256 <digest>`: both required. Digest must be 64 hex, any case (install.go::validDigest), compared with EqualFold. Project folder must exist (state.go::openWork).
- `--after-cut`: boolean, valid only with `--project` (install.go::valid).
- A repeated flag is refused: "use each option once" (install.go::parse).
- `factory version`: no arguments (version.go::checkVersion), else exit 2.
- `factory host_adapter list`: no arguments. Lines `<id> (<origin>): <names>`.
- `factory host_adapter register --print [--profile <id>] [--name <name>]`: `--print` must be first; each flag once; ids match `^[a-z0-9][a-z0-9-]{0,63}$` (adapter.go::registerArgs, validID). `--name` defaults to `command_name` in factory/data/craft-pages.yaml (`qa-factory`); the person can change it with `--name`.
- Bare command word: prints form lines (main.go::usage), exit 2. Shape refusals exit 2, other errors exit 1 (cmd/factory/project.go::report).

### 3. What is stored and where
The package (forge/factory-build.json):
- `package`: ["START.md","craft","data",".gitattributes"], each copied from `factory/<part>` (forge/tools/factory_build.py::package_parts, ::copy_parts).
- `targets`: six rows: windows/amd64 (.exe), darwin/arm64, linux/amd64, windows/arm64 (.exe), darwin/amd64, linux/arm64. The `exec_bit` key on two rows was not traced.
- Each target built to `bin/<goos>-<goarch>/factory` (factory_build.py::filename, ::build_all), with `flags` plus `-X main.source=<source_hash>` (factory_build.py::build).
- `out` = `factory/bin` is the in-repo build output of the build and host actions; `package` writes to the folder named on its command line (factory_build.py::package).

Package digest (install.go::Run compares it with --trust-sha256; tree.go::tree):
- For every regular file under the package folder (any directory named `.git` skipped): row `<relative path> <sha256 of content>`. Rows sorted and joined; digest = sha256 of the joined rows.
- Not covered: exec bit (tree.go::treeEntry; install_test.go::TestExecBitOutsideDigest), empty directories.
- Refused: symbolic links and special files (tree.go::node); names with backslash, CR or LF or invalid UTF-8 (treeEntry); a package without a regular `START.md` and a `bin/` directory (packageShape).

Written into the project (all via an os.Root of the work folder):
- `<project>/.light-factory/`, created if missing (state.go::openWork; marker in factory/tools/paths/paths.go::Marker).
- `.light-factory/factory/`: the installed copy (install.go, constant `current`). Files under `bin/` mode 0755, others 0644 (tree.go::copyDigest).
- `.light-factory/factory.incoming/`: lock and staging, mode 0700, holding `package/`, `old/`, `receipt`. Removed on exit unless swap undo failed (swap.go::lockedInstall, ::prepare).
- `.light-factory/install.json`: receipt `{"tree":"<digest>"}` (state.go::witness, ::writeWitness); read by state.go::receiptTree (one key, 64 lowercase hex, at most 4096 bytes).
- `.light-factory/.gitignore`: created only on a first install (no previous factory folder) when a `.git` exists in the project folder or above (swap.go::ignoreFile, ::hasGit); an existing one is kept. Content (swap.go::createIgnore): `/factory/`, `/factory.*/`, `/install.json*`, `/request.md`, `/reply.md`, `/stopped.json*`.
- Nothing else in the project is written by install code.

Host profiles: factory/data/hosts/claude-code.yaml and codex.yaml. Both are JSON text under a `.yaml` name, read by adapter.go::load; local/json.go::DecodeJSON refuses unknown fields and duplicate keys.
- Row fields (adapter.go::profile): `id`, `origin` (must be `shipped`), `names`, `entry_place`, `session_source` (must be `provided`), `session_id_from` (`env:<NAME>`), `transcript` (transcript.go::Transcript), `command` (pages_check/selfcheck.go::CommandForm: `place`, `head`, `call`, `status`).
- claude-code: entry_place `CLAUDE.md`; session variable `CLAUDE_CODE_SESSION_ID`; command place `.claude/skills/%(name)s/SKILL.md`; command block present.
- codex: entry_place `AGENTS.md`; session variable `CODEX_THREAD_ID`; no `command` block, so the default applies.
- Command default texts: factory/data/craft-pages.yaml `common` (`command_default`, `command_name`, `command_about`, `command_text`, `entry_line`).
- Profile choice (adapter.go::active): `FACTORY_HOST_PROFILE` if set; else the one shipped profile whose session variable is set and non-empty. Zero fits: default form. Two fit: refusal.

Stop flag (read by install's notice only): `.light-factory/stopped.json` (factory/tools/stop/stop.go::name).

### 4. Where the product stops and asks the person
install (install.go, swap.go, state.go):
- Digest differs from `--trust-sha256` (case-insensitive): "package digest differs from the approved digest; use the independently verified release copy" (install.go::Run). Checked before any write.
- Copy or re-read digest differs: "package changed during copy; retry from the approved release" (swap.go::stageCopy).
- `factory.incoming` exists without `--after-cut`: "...exists; after confirming no installer is active, rerun with --after-cut" (swap.go::prepare).
- `--after-cut` but incoming holds other entries: "incoming directory contains unrelated files; move it aside manually" (prepare).
- `.light-factory/factory` exists as a non-directory: "...is not a package directory; move it aside" (lockedInstall).
- Release copy inside the project's work root, or the reverse: "use a release copy outside the project's work root" (runInstall).
- `.light-factory` is a file or link: ".light-factory must be a real project directory" (openWork; links refused by node). Identity changed mid-install: refused (openWork).
- Swap fails and undo fails: message says move the old copy back by hand, or reinstall with `--after-cut`, which deletes it (swap.go::swap). Swap fails, undo ok: "install swap failed and no receipt stands; ... rerun the install" (lockedInstall).
- Receipt write fails: "receipt not written (the new copy stands; rerun the install)" (lockedInstall).
- Standing stop: install is NOT refused. The stop line is printed and the install continues (cmd/factory/project.go::installPackage; main.go::commands `whileStopped: always`).
- Running request: install does not check it (see section 5).
Store commands after install:
- No valid receipt: "no valid installation receipt in .light-factory (...); install with factory install --project <folder> --trust-sha256 <digest>" (state.go::receiptTree).
- Running executable is not the installed copy: "run the installed factory copy" (state.go::Approved).
Project root and host_adapter:
- No project above the current folder: "no root: walked <first> .. <top>; run inside the project or install with factory install --project <folder>" (paths/paths.go::Find, via main.go::refusedByStop and project.go::openStore). `host_adapter list` and `register` are refused this way; `install` and `version` are not.
- Unknown profile: "profile <id> is not shipped; factory host_adapter list names the shipped ones" (adapter.go::notShipped).
- Two fitting sessions: refusal naming `FACTORY_HOST_PROFILE` (adapter.go::active).
- Package outside the project in `register`: "the package is outside the project; run the installed factory copy" (adapter.go::register).
- Removed verbs `probe` and `grant` get one line of guidance (adapter.go::gone).
Acts left to the person: give the digest (the only trust input); lift the stop (`factory stop --lift`); choose `--after-cut` or move a folder aside; place the printed text into the harness.

### 5. What it does not do
- Does not write into harness files. `register --print` only prints; the person or agent places the text. Search `WriteFile|Create\(|OpenFile|Rename|Mkdir|Remove|WriteString` over factory/tools/host_adapter: 29 hits; adapter.go 4 (all `io.WriteString(out, ...)` or strings.Builder writes, adapter.go::output, ::commandBlock). Positive control, same pattern over factory/tools/install: 26 hits, including OpenFile, Mkdir, Rename.
- Does not read the harness's own entry or command file.
- Does not download, fetch, start a harness, or read stdin. Search `os\.Stdin|bufio|ReadString|Scanner|net/http|os/exec|exec\.Command` over factory/**/*.go: 11 files, none in factory/tools/install, factory/cmd/factory or adapter.go. Positive controls: factory/tools/dashboard/end.go, factory/tools/changes/changes.go. The hit in host_adapter/transcript.go is bufio reading transcript files.
- Does not check a signature. Trust is one digest equality.
- Does not re-hash the installed copy per command; store commands read the receipt only (state.go::Approved comment).
- Does not uninstall: no such verb in main.go::commands.
- Does not refuse on a running request or journal state. install imports only factory/tools/local and factory/tools/paths (imports read in install.go, state.go, swap.go, tree.go). Search `(?i)request|running|free` over factory/tools/install: 5 hits in 3 files, all comments or the `.gitignore` text. Positive control, same tool and case-insensitive over factory/tools/free/run.go with stop alternatives added: 20 hits.
- Does not put the exec bit in the digest, and does not set it outside `bin/`.
- Does not write `.gitignore` on a re-install, or when no `.git` is found above the project.
- Does not check the binaries under `bin/` against each other; only the tree digest is checked.

`factory version`:
- Released build: `factory source <64 lowercase hex>`. Value = factory_build.py::source_hash over `factory/go.mod`, `forge/factory-build.json` and every `factory/**/*.go` except `_test.go`, injected by `-X main.source`. It is not the package digest.
- Development build: `factory source unknown`, the default of version.go::source. The inventory's recorded output shows the same; not re-run.

How the program finds roots:
- Project root: paths.go::Find walks up from the physical current folder (links resolved by resolveLinks); the first folder holding a `.light-factory` directory wins. A symbolic link there is an error; a regular file there is skipped. install does not use Find; it takes `--project`.
- Package root: main.go::packageRoot, from the executable's canonical path.

## Trail
Files read in full: factory/tools/install/install.go, tree.go, state.go, swap.go; factory/cmd/factory/main.go, project.go, version.go; factory/tools/paths/paths.go; factory/tools/host_adapter/adapter.go; factory/data/hosts/claude-code.yaml, codex.yaml; factory/tools/local/json.go, refusal.go; forge/factory-build.json; forge/specs/recon/20261227-factory-inventory.md (as recorded output).
Read by range: factory/tools/stop/stop.go (lines 100-170, plus grep header); forge/tools/factory_build.py (lines 25-125 and 255-305, plus grep).
Searched only: .github/workflows/release.yml; factory/data/craft-pages.yaml; factory/tools/pages_check/selfcheck.go; factory/tools/host_adapter/transcript.go; factory/tools/install/install_test.go (names); factory/tools/host_adapter/adapter_test.go; factory/tools/local.
Not used as fact: factory/START.md, README.md, forge/FACTORY.md, factory/RULES.md.
Glob: `factory/**/*` (listing).
Grep content (repo): `factory-build|factory_build|-ldflags|bin/|-X ` (capped at 60 lines).
Grep count: `(?i)request|running|free` over factory/tools/install: 5; the same pattern with `|free ` ending: 5.
Grep count: `(?i)request|running|free |stopped|stop` over factory/tools/free/run.go: 20 (positive control).
Grep count: `WriteFile|Create\(|OpenFile|Rename|Mkdir|Remove|WriteString` over factory/tools/host_adapter: 29 (adapter.go 4, adapter_test.go 15, transcript_test.go 10); over factory/tools/install: 26 (install_test.go 10, state.go 3, swap.go 11, tree.go 2).
Grep content: same pattern over adapter.go: 4 lines.
Grep files: `os\.Stdin|bufio|ReadString|Scanner|net/http|os/exec|exec\.Command` over factory/**/*.go: 11 files.
Grep content: same pattern over transcript.go: 4 lines.
Grep content: `^func |t\.Run\(|^func Test` over install_test.go (names).
Grep content: `json:"(place|head|call|status)"` over factory/tools/pages_check: CommandForm fields.
Grep content: `json:"[a-z_]+"` and `^type Transcript` over transcript.go (capped at 30).
Grep count: `CheckArgs|func (Stop|Lift)|CommandForm` over adapter_test.go: 4.
Grep content: `DecodeJSON|Options|RegularFile|PackageDefect|Usage` over factory/tools/local: 5 lines.
Grep content: `entry_line|command_default|command_name|command_text|command_about` over factory/data/craft-pages.yaml: about 9 lines.
Grep content: `^CONFIG|^ROOT|def copy_parts|shutil\.copy|copytree|for part in` over factory_build.py: 4 lines.
Grep content: `^\s*name\s*=|maxFlag\s*=|flagFile struct` over stop.go: 3 lines.

## Not done
- Nothing built or run; `factory version`, `install --digest` and the refusal texts were not re-measured. Inventory outputs compared with code only.
- `exec_bit` on two target rows of forge/factory-build.json not traced. install_test.go read by names only.
- craft-pages.yaml `entry_line` text not read in full. transcript.go read by field tags only (belongs to another capability).
- copy_parts (factory_build.py) read by grep and the lines returned, not in full.
- stop.go read only for Standing and the flag name; the stop capability not traced.
- factory/tools/free and factory/tools/journal not read; the claim that install ignores requests rests on the import list and the search above.
- Windows junction handling in paths.resolveLinks not traced against install's project-root check.
- No journal.py accept or reject run; no verdict given.

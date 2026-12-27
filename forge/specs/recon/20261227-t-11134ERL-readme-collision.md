<!-- scout t-11134ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

DIGEST t-11134ERL: can a README.md inside the installed package be mistaken for the project's? (read-only recon; no edits made; scout has no Bash, so no git status was run; the only verification is the Glob control under Trail)

VERDICT (short): Code: NO collision. No non-test Go code reads or looks for a README.md, and the one project-tree walk excludes the package folder. Instructions: not excluded by code. Agent-read text says "the README" without a path, and a relative README.md read from a cwd inside the package would hit the package copy. The code cannot rule that out.

Q1. Install target and contents
- Target folder: `factory/tools/install/install.go::runInstall` takes the project from `--project` (`paths.Canon`). `openWork` creates `.light-factory` (`paths.Marker`) inside it. `install.go::lockedInstall` and `state.go` use `current = "factory"`. So the package lands at `<project>/.light-factory/factory/`. Its status line (`state.go::status.print`) says "at .light-factory/factory" and "follow .light-factory/factory/START.md".
- Inside the project tree: YES, it is a subfolder of the project root, under the work root `.light-factory`.
- Files: the copy is not limited to a list. `install/tree.go::tree` walks the whole source package (skips only `.git`) and `copyDigest` copies it into `factory.incoming/package`, then renames it to `factory`. `packageShape` requires `START.md` and `bin/` only. No README is required or checked.
- The `package` list in `forge/factory-build.json` (`START.md`, `craft`, `data`, `.gitattributes`) is read by `forge/tools/factory_build.py::package_parts` and `copy_parts`. That is the release assembler, and it copies `factory/<part>` into the staged tree.
- Executables: `factory_build.py::build_all` writes `bin/<goos>-<goarch>/factory` (`.exe` on windows). `filename(target)` gives the name. Six targets in `forge/factory-build.json` `targets`. `cmd/factory/main.go::packageRoot` resolves the package as two levels above the executable (`bin/<dir>/factory` gives `<package>`).
- Also written by install: `install.json` (receipt, `writeWitness`) and, if the project has `.git` (`install/swap.go::hasGit`), `.light-factory/.gitignore` with `/factory/`, `/factory.*/`, `/install.json*`, `/request.md`, `/reply.md`, `/stopped.json*` (`createIgnore`).

Q2. Non-test Go code that reads or looks for README.md
- Search: `readme`, -i, glob `!*_test.go` under `factory/`. Hits: `tools/host_adapter/transcript.go::readMeta` (3 hits, false positives: `readMeta` matches `readme` under -i, not a README file) and `tools/host_adapter/testdata/knowledge-list.golden` (not Go, a golden row `found:README`). Result: NO non-test Go file reads or looks for README.md.
- Positive control, same tool and shape: the same pattern with `*_test.go` found hits (see Q3), so the search runs.
- Where README appears as a value in non-test Go: a knowledge row's `source` string `found:README.md`. `tools/knowledge/knowledge.go::PlaceProblem` resolves it with `paths.Place(root, ref)` against the project root and does `os.Stat`. It refuses any path with a `.light-factory` segment (`inRecords`). So the root is the PROJECT ROOT. Also `tools/free/gates.go::under` resolves record-named paths from the project root (its comment says so).
- Package root: `local.PackageData` and `rows.ReadAssignments(s.Package)` (`tools/free/ask.go`) read package data files from `s.Package` = `<project>/.light-factory/factory`. No README is read from there.
- Work folder: no README lookup found in `tools/local` or `tools/collect`.

Q3. Tests and craft/data files naming README (case-insensitive `readme`, glob `*.go` for tests; `!*.go` for the rest)
- Test files (sum 62 lines; each file's `-i readme` count):
  - `factory/cmd/factory/project_test.go`: 2. Example: a test writes `os.WriteFile(filepath.Join(project, "README"), ...)` and cites `--source found:README`. Project's own file.
  - `factory/tools/free/gates_test.go`: 1. Example: a save fixture with `"source":"README.md"` and `"scope":"project"`. Project's own file (a source row).
  - `factory/tools/free/onboard_test.go`: 9. Example: a test writes `s.Project/README.md` and cites `found:README.md`. Project's own file.
  - `factory/tools/free/run_test.go`: 11. Example: helper `readme(t, s)` writes `README.md` into `s.Project`, with its comment "the place the tests cite as a row's source". Project's own file.
  - `factory/tools/free/save_test.go`: 30. Example: `readme(t, s)` in a save test, plus a sibling `MyBooks/README.md` against `README.md#top` checked for inside/outside the project. Project's own file, and a sibling-repo case.
  - `factory/tools/knowledge/knowledge_test.go`: 9. Example: a list of cited places `"README.md"`, `"README.md#top"`, and a sibling `MyBooks/README.md` written under the parent folder. Project's own file, plus sibling cases.
  - Not counted: `transcript.go` (readMeta, not README).
- Craft pages (`factory/craft/*.md`): 4 hits in 2 files, meaning the project's README: `command-line.md` 1 (cites "the project's help, README and documented codes"); `onboarding.md` 3 (the README as a topic to find in the project before asking; and one row example `source: found:README.md`).
- Data (`factory/data/*.yaml`): 0 hits. Also 0 in `factory/data/hosts/*.yaml` (they name `CLAUDE.md` and `AGENTS.md` as entry_place).
- Golden: `factory/tools/host_adapter/testdata/knowledge-list.golden` 1 (`found:README`, project's own).
- Meaning: every test and text hit refers to the project's README, never to a package README. No test names a README inside the package.

Q4. Verdict
- Code paths: NO. No walk, glob or read in non-test code targets README.md. The only walk over the project tree is `factory/tools/opened/match.go::Count` (called from `factory/tools/free/ask.go`, glob on `s.Project`). It skips any directory named `.git` and any directory matching `paths.IsMarker`, which is `.light-factory`. The package folder (`.light-factory/factory/`) is therefore EXCLUDED from that project scan. `install/tree.go::tree` walks only the package. `knowledge.go::PlaceProblem` marks any `.light-factory` path as records and refuses it as a source.
- Instructions an agent reads: YES, the collision is possible and not excluded by code. `paths.Find` climbs to the project root only for the `.light-factory` marker. A relative path read from a cwd inside `.light-factory/factory/` resolves to the package copy. Agent-read texts (`craft/onboarding.md`, `craft/command-line.md`) name "the README" with no path. No code guards against it.
- Package README at its own root, beside START.md: the package copy would be installed by `tree.go` as an ordinary file. The `factory-build.json` `package` list does not include README.md, so the planned `factory/README.md` would have to be added to that list for the release assembler to ship it. Then it lands at `<project>/.light-factory/factory/README.md`.
- Present state: `factory/**/README*` (Glob) finds nothing under `factory/`. Positive control: `factory/**/START.md` found `factory/START.md`. The project's own README.md exists at the repo root (Glob `README*`).

Other facts from code (no text taken as fact):
- `paths.Find` error text: "run inside the project or install with factory install --project <folder>".
- `install.go::Usage`: `install --digest | --project <folder> --trust-sha256 <approved digest> [--after-cut]`.
- The `Glob` and `Grep` results above are the only verification run; no edits were made, so no test run applies.

Memory: consulted the index only; no stored note bears on this task. No new facts for the owner.

Trail:
- Read: factory/cmd/factory/main.go; factory/cmd/factory/project.go; factory/tools/install/install.go; install/tree.go; install/swap.go; install/state.go; factory/tools/paths/paths.go; factory/tools/local/package_data.go; factory/tools/host_adapter/adapter.go (collectIDs); factory/tools/opened/match.go; factory/tools/collect/collect.go (Findings); factory/tools/free/gates.go (under); factory/tools/free/ask.go (around the opened.Count call); factory/tools/knowledge/knowledge.go (PlaceProblem); factory/tools/pages_check/pages_check.go (PagePath); forge/factory-build.json; forge/tools/factory_build.py (package_parts, copy_parts, package, filename).
- Grep (ripgrep, -i unless stated): `readme` in factory/ glob `*.go` (count and content); `readme` glob `!*_test.go` content; `readme` glob `!*.go` count (5 hits in 3 files); `README` case-sensitive count in factory/ (60 in 9 files); `install` in factory/tools (16 files); `packageRoot` in factory/cmd/factory (3); `Walk|Glob\(|ReadDir\(|os\.Open\(|\*\.md` in factory/ glob `!*_test.go` (content); `factory-build|factory/bin|"package"` in repo excluding testdata; `Place\(|func Package\(|WorkRel\(` in factory/ non-test; `opened\.Count\(|paths\.Find\(|WalkDir\(` in factory/ non-test; `Package\s*[:=]|Project\s*[:=]` in factory/tools/local (no match); `func openStore|Package:|\.Package\b` in factory/cmd/factory; `factory-build|factory_build|package` in forge/tools; `craft` in pages_check.go.
- Glob: `factory/**/README*` (none); `factory/**/START.md` (control, found); `README*` in repo root (root README.md found, plus many measure/ and forge/ READMEs).

Not done:
- No git status or git ls-files: this scout has no Bash tool. Read-only status is by construction (no write tool used).
- Did not read the text of factory/START.md, README.md, FACTORY.md, craft pages beyond the grep lines, or release notes, per non-goals. factory/START.md:15 (a path sentence) was seen only in grep output and is not used as fact.
- Did not read factory_build.py build_all/host_row or the Go build internals in full; the bin naming is from `filename()`.
- Did not read factory/tools/local/refusal.go (PackageDefect), the dashboard, the transcript walks in host_adapter (Glob of child transcripts, not project), or the tests' bodies beyond the cited lines.
- Did not run any Go test or the build (read-only role).
- Per-test names were not extracted; test hits are counted and quoted by fragment, with no line numbers.

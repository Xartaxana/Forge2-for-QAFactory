DIGEST t-10521LOQ (scout, recon, edge L-393JGZ). Read-only. No edits made, so no verification run. This role has no Bash tool: no git, build, test or factory binary was run. Git tracking of factory/bin and the live install/host state are NOT measured (see Not done).

(1) Card and milestone
- forge/worklist.yaml::L-393JGZ: text "Собрать и проверить устанавливаемый пакет фабрики", key RELEASE-PACK, kind build, state open, stage idea, milestones ["release"], owner_ids ["W-196"], priority P2 (history entry 2026-12-19T11:49:18Z, "priority by aff20e1d").
- forge/worklist.yaml::L-222JGZ ("milestone release"): state open, number 3072. Only two cards carry milestone "release" (grep of `"milestones": \["release"\]` = 2): L-392JGZ (P3, CI of release repo, out of scope) and L-393JGZ.
- forge/owner-words.yaml::W-657LOQ (scope factory, carrier chat with Lead 19.12.2026): the first release is a working factory without the story flow. Its open field says release cards and the milestone list are still to be aligned with it. No card text in the worklist mentions the story-flow boundary.
- forge/specs/20261219-priority-proposal.md row L-393JGZ: P2, reason "factory can run from sources". That file says nothing was written to the worklist, yet the worklist history shows the P2 priority applied. File and worklist disagree; reported as found.

(2) What a release package holds and how it is checked (per docs)
- forge/FACTORY.md, section 12: ready programs for supported systems lie in the repo, so no internet is needed to install; they are not signed. No other package contents are stated there.
- factory/START.md (card C4-14, spec forge/specs/20261125-forge2-light-factory-spec-part3b.md::C4-14 "Install: the package copied into the project"): operator verifies the executable under bin/<os>-<arch>/, runs `factory install --digest` on a trusted release; then `factory install --project <folder> --trust-sha256 <digest>` writes under .light-factory/. Env FACTORY_TRUST_SHA256 and FACTORY_SAFE_COPY are set in a clean terminal outside the project.
- Package identity is a tree digest, not a manifest file: factory/tools/install/tree.go::tree; install.go::Run refuses a digest that differs from the approved one. Control: grep "manifest" over factory/ hit prose and data files (e.g. factory/data/craft-pages.yaml), so the search works; no manifest file was found.
- Checks: forge/tools/factory_build.py::build_all, ::compare (sha256 of built binary vs git blob, mode 100755, "no target row"), ::off_release (binaries tracked off a release commit are refused). Targets and out dir: forge/factory-build.json (six os/arch pairs, out factory/bin).
- C1-2 English check: forge/tools/universality.py, pattern CYRILLIC over factory/ (factory/data text included). Control: the same grep matched the Cyrillic regex line in that file.

(3) What exists
- forge/tools/factory_build.py: host / build / check actions. Tests in forge/tests/test_factory_build.py::test_release_and_host_story, ::test_build_requires_new_output, ::test_wrong_go_version (fixture-based, Go toolchain).
- factory/tools/install/: install.go::Run, ::runInstall, ::parse; swap.go::install; state.go::Verify; tree.go::tree; install_test.go exists (not run).
- factory/cmd/factory/main.go command table entry "install" -> factory/cmd/factory/project.go::installPackage; project.go::openStore refuses unless FACTORY_SAFE_COPY is an absolute path equal to the project root ("host protection UNPROVEN").
- factory/tools/local/package_data.go::PackageData, ::PackageBytes (data-file reader).
- Binary on disk: factory/bin/linux-amd64/factory only (Glob). Other targets not on disk. Git tracking not checked.
- CI: forge/ci-jobs.json has rows "factory-build" (factory_build.py check, local false) and go-* rows (local false). .github/workflows/release.yml (read in full): job build (ubuntu, windows) runs factory_build.py build and uploads factory/bin/; job compare diffs the two artifacts and has a positive control; uploads factory-bin on workflow_dispatch. No step runs `factory install`, assembles a package, or installs into a scratch project. Control: ci.yml grep for install hits only the pip line.
- Command registration: factory/tools/host_adapter/ (adapter_test.go::commandKeys; testdata/register-claude-code.golden). START.md says automatic registration is disabled; `register --print` shows the entry and the person places the file. Command name comes from factory/data/craft-pages.yaml command_name "qa-factory".

(4) Gap to a package a person installs and runs (small nodes, owner file)
a. No package assembler: nothing builds the installable tree (factory/ tree + bin per target + data + START.md) and prints its digest. Owner: forge/tools/factory_build.py (or a new card under L-393JGZ).
b. Multi-target binaries: only linux-amd64 is on disk; the six-target set exists only as CI artifacts. Commit/publish rule lives in factory_build.py::off_release and the release ref in forge/hooks/git/pre-push. Owner: forge/factory-build.json, forge/tools/factory_build.py.
c. Install smoke: no job runs `factory install --digest` then `--project` on a scratch project, then `factory version`. Owner: forge/ci-jobs.json and .github/workflows/release.yml (CI repo L-392JGZ out of scope).
d. Real project free request: START.md steps 1-4 are operator-only (clean terminal, FACTORY_SAFE_COPY on an approved sanitized copy, `host_adapter probe`, grant answer by the person). Owner: factory/tools/host_adapter/. Probe result on the person's machine: not measured here.
e. Onboarding: stage free_onboard in factory/data/free-stages.yaml, page factory/craft/onboarding.md, command `free start --onboard`. Never run here. Owner: factory/tools/free/onboard.go and a sandbox project run.
f. Command file placement is manual (register --print). Owner: factory/tools/host_adapter/.

(5) Default mode and real work
- factory/tools/record/mode.go::ModeWord: with neither --mode nor FACTORY_MODE set, the mode is "live". The word list is the record-schema header `mode` "live|comparison|night" (factory/data/record-schema.yaml). So the code default is live, not measurement; comparison is set only by FACTORY_MODE (the arm sets it).
- forge/FACTORY.md section 5 table: live = a human answers; comparison and night = nobody answers. It names no default mode.
- Owner question "does a real project work": grep over forge/owner-words.yaml for "реальн|настоящ|работает на|работает ли|реальном проекте" found no owner word asking that directly. Control: the same grep matched other owner words in the file. Closest is W-657LOQ. Result: not found by search; estimate, not verified.
- Switching to real work needs: installed copy per START.md, operator-run probe with the person's grant, FACTORY_MODE unset (live), FACTORY_SAFE_COPY on an approved copy. FACTORY.md and START.md both say host isolation is not proven.
- Stale text: FACTORY.md status paragraph says factory/tools/ does not exist; section 11 says launches.yaml and stages.yaml are not created; section 12 says factory/ is almost empty. The tree shows factory/tools/ with about twenty packages, factory/data/launches.yaml and factory/data/stages.yaml present. The file is stale; the tree is the fact.

Verdict: none on the merits (role). Fork left open for the Lead: whether the first release is package-first (nodes a-c) or also needs the live probe (d-e); that choice is not made here.

Trail:
Globs: `**/*{factory_build,install,build}*`, `.github/workflows/*`, `factory/**/*`, `factory/bin/**/*`, `forge/BOOT.md`, `{.claude/skills/...,factory/**/SKILL*,factory/**/*.cmd,*.sh,*.ps1}`.
Greps: `L-393JGZ|W-657LOQ|L-392JGZ` (repo, worklist, owner-words); `"milestones": \["release"\]` count; `"id": "L-222JGZ"`; `(C4-14|C1-8|C4-13)` in worklist; `qa-factory` (repo, factory/); `install|"release"|incoming` in factory/cmd/factory/main.go; `installPackage|PackageData|PackageBytes` in factory/; `(cyrill|[а-яё])` in forge/tools/universality.py; `manifest` in factory/; `def test_` in forge/tests/test_factory_build.py; `mode` in factory/data/record-schema.yaml; owner-words patterns for "реальн|настоящ|работает"; `C4-14` in part3b spec.
Files read: forge/FACTORY.md; forge/worklist.yaml (L-392JGZ, L-393JGZ entries); forge/specs/20261219-priority-proposal.md; forge/tools/factory_build.py; forge/factory-build.json; .github/workflows/release.yml; forge/ci-jobs.json; factory/tools/install/install.go (header); factory/tools/install/tree.go (header); factory/tools/local/package_data.go; factory/cmd/factory/project.go (installPackage, openStore); factory/cmd/factory/main.go (packageRoot); forge/tests/test_factory_build.py (test_release_and_host_story); factory/START.md; factory/tools/record/mode.go (ModeWord).

Not done:
- git tracking of factory/bin and the release-tag state: no git tool in this role.
- Running factory_build.py check/build, go tests, install, or any host probe: no Bash tool; no build or test result exists in this report.
- Live host state (probe, grant, launch): not measured; reported as not checked.
- Card state of C4-14 and C1-8 in the worklist: the lines were not read to their state field.
- Body of forge/specs/20261125-forge2-light-factory-spec-part3b.md::C4-14 beyond its heading and the START.md text it points to.
- factory/ Cyrillic check (C1-2) not run; the brief's "not a path, not checked: factory" line is ambiguous, so factory/ was read only by listing and targeted file reads.
- Contents of install_test.go, free onboarding code, and the package-data files beyond the names above.

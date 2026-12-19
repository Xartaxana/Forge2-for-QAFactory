review t-10529LOQ (critic) of t-10525LOQ: install smoke, `git diff a3480253..97d0638a` on w/t-10525LOQ (/home/user/wt/t-10525LOQ, head 97d0638a). Inputs: recon forge/specs/recon/20261219-t-10521LOQ-release-package.md (gap c), factory/START.md, the spec card C4-14 (forge/specs/20261125-forge2-light-factory-spec-part3b.md).

## Verdict lines

- forge/tools/install_smoke.py: fit_with_fixes -- does what the dispatch asks and stays green with a real host build (run below). F3, F4, F5 and F6 are fixes for this round.
- forge/tests/test_install_smoke.py: blocker -- 3 of 3 probe mutants survived. The installed-copy steps and the env filter have no row that can fail (F1, F2).
- forge/ci-jobs.json row install-smoke: fit -- `local: false`. ci.yml's matrix job runs `actions/setup-go@v5` with `go-version-file: factory/go.mod` on every row while factory/go.mod exists. The row is appended additively. ci.py counts exit 2 (no Go) as FAIL on Actions, so it fails closed.
- forge/mechanisms.json rows forge/tools/install_smoke.py and ci:install-smoke: fit_with_fixes -- each has all seven keys. The detector text "step failures named by a stubbed runner" claims more than the test checks: only 3 of the 5 step names have a row (F1).
- tests (Q5): blocker -- killing power 0/3 (probe below). No row covers installed-version mismatch or installed-binary missing. `test_env_is_clean_and_home_is_inside` never checks that anything was cleaned. Expected values are sourced: DIGEST is a literal and the version comes from the stub. No duplicate row. No subprocess. One world helper and one param table: the file budget holds. The file has 53 lines, not the 38 the brief says.
- DUPLICATION AND CONSISTENCY: fix before merge -- F3 (host target and version line copied from factory_build.py) and F4 (".light-factory" as a second carrier).
- CODE QUALITY: fix before merge -- F5 (an OSError from the runner escapes step naming), F6 (the docstring claims more than the code does) and F7 (a no-op expression in the test stub). No function over 60 lines: smoke is 28 lines (install_smoke.py:52-79) and main is about 37. Nesting reaches 3 at most (main: with/for/if).
- one road: fit -- no language, project or case reaches a shared mechanism by a branch. The target comes from `go env GOHOSTOS GOHOSTARCH`, and Windows naming goes through `fb.filename`.
- factory node: n/a -- this is a forge CI tool under forge/tools/, not a factory/ node, so it owes no `project differs:` / `free agent:` answers.
- VARIETY: fit -- with no Go the tool exits 2, which counts as FAIL on Actions. Unexpected digest output gives a named FAIL digest. A short `go env` output would end in an IndexError traceback (exit 1, red, not silent).
- Architecture: the commit names no AR-n. The diff is a new reader of install's CLI. It changes no producer, so no reader is starved. I found no AR invariant touched (walked against C4-14 only, not the whole AR list).
- ratchets: no CI run exists for w/t-10525LOQ (`gh run list --branch w/t-10525LOQ` printed nothing; the branch is not on origin). The ratchet result is not read. No ratchet row was raised in the diff (forge/budgets.json is untouched).
- class completeness: walked the sibling factory_build.py host() (F3), the step set version/digest/install/installed-binary/installed-version (F1, F5), the env neighbours HOME/USERPROFILE/FACTORY_* plus every os.Getenv in factory/ outside tests (only FACTORY_* is read at runtime, so dropping FACTORY_* is enough), and the package parts against START.md (G1).
- probe: 3 mutants, 3 survived, controls green (below).
- verdict: blocker, failure_class: capability (the work). Two findings block (F1, F2). The fix round is small.

## Findings

F1 (blocks merge) forge/tests/test_install_smoke.py:15-18, 42-49. The stub keys on `args[1]` only, so the built `version` call and the installed copy's `version` call share one row. The table cannot express "built copy right, installed copy wrong". The steps installed-binary and installed-version have no row. Probe M1 replaced `if again != version:` (install_smoke.py:77) with `if False:` and it survived: a smoke whose installed copy reports another version would stay green. Probe M3 dropped `if not installed.is_file():` (line 75) and it survived. Fix: key the stub on whether args[0] lies under `.light-factory`. Add two rows to the same param table: `("installed-version", installed version "other")` and `("installed-binary", no installed file written)`.

F2 (blocks merge) forge/tests/test_install_smoke.py:51-53. The name says the env is clean, but the body asserts only keys that clean_env itself overwrites. Probe M2 turned the filter `if not k.startswith("FACTORY_")` into `if True` and it survived. The filter carries weight: in a session with FACTORY_STORY set (any launch), `install` refuses R2 (install.go Run: `local.FreeTicket()` -> "install outside a launch"). Fix: `monkeypatch.setenv("FACTORY_STORY", "1")` before the call, then assert it is absent and that USERPROFILE equals the safe copy.

F3 (fix before merge) install_smoke.py:86-87, 104, 112 duplicate factory_build.py:113-114 (host target detection, same `go env GOHOSTOS GOHOSTARCH` split) and factory_build.py:117 (version line `"factory source " + digest`). Line 104 rebuilds `bin/<goos>-<goarch>/<name>` by hand, but `package / "bin" / fb.filename(target)` already gives it. The diff should extend factory_build.py with `host_target()` and `version_line(digest)`, have host() and the smoke both call them, and use fb.filename whole. Positive control: the same grep finds both sites (Trail).

F4 (fix before merge) install_smoke.py:74 hard-codes `.light-factory/factory`. That is a second carrier of `paths.Marker` (factory/tools/paths/paths.go:16) and of the `work_root` default. install's stdout is a contract that sessions and arm.py parse (C4-14 Delivers 9; factory/tools/install/state.go:32 prints `install: <state> <version> at <marker>/factory`). The step discards that line. Fix: parse line 1 of the install output, require state `new` and the expected version, and take P from it. The smoke then also checks the output contract.

F5 (fix in this round, not a merge blocker on its own) install_smoke.py:47-56. `exec_` does not catch OSError. Input: the installer's 0755 for bin/ (tree.go copyDigest) regresses to 0644 -> `again = step(...)` raises PermissionError -> traceback, exit 1, and no `FAIL installed-version` line. The same happens with a wrong-arch or non-executable built binary at the version step. CI still goes red, but the step naming the dispatch asks for is lost. Fix: map OSError to `Failed(name, str(exc))` inside step().

F6 (fix in this round, not a merge blocker on its own) install_smoke.py:5. "Never writes factory/bin or the user's home" is not true of the build. `fb.build` runs with the process env (factory_build.py go()), and `go env GOCACHE` here prints /root/.cache/go-build, which is under the real home. The factory steps do run with HOME inside the temp tree: after the run ~/.light-factory is absent and factory/bin is absent. Fix: reword to "factory steps run with HOME inside the temp tree; the Go build uses the host's build cache".

F7 (fix in this round, not a merge blocker on its own) test_install_smoke.py:17. `key[:len("install --project")] if "--project" in args else key` is a no-op: key is already exactly "install --project" there. Remove the dead expression (F1's rekeying replaces it anyway).

## Seam and class notes

G1 (staged package vs START.md, gap named). START.md names START.md, `bin/<os>-<arch>/`, `data/assignments.yaml`, `data/craft-pages.yaml` and the craft pages, and all of them are staged (host target only). Not staged: factory/RULES.md (builder rules), go.mod, cmd/ and tools/. C4-14 defines a package only as "a folder holding START.md and bin/", a release copy ("a clone of the release repository"). No carrier in the repo lists package contents yet (recon gap a). PACKAGE_PARTS (install_smoke.py:20) is therefore a new, interim definition. It fits START.md, but it becomes a second carrier once the assembler lands. Proposed node (the coordinator of the proper tier opens it; owner: the Lead under L-393JGZ, gap a assembler node): "the assembler is the one definition of package contents; install_smoke stages from the assembler's output and PACKAGE_PARTS is removed". Second proposal under the same card, gap b: only linux on ubuntu-latest is smoked. A `runner: windows-latest` install-smoke row (ci.py accepts the key) would cover factory.exe and the Windows paths of install. Owner: the same Lead.

Seams: ci-jobs.json gains one inserted row and nothing is reordered. mechanisms.json is append-only, plus the comma on the old last row. No other node's file is touched. release.yml is untouched (non-goal). CRLF: 0 CR in all five files, matching the base files. Cyrillic: 0 in the two new files.

Not checked: the builder report's `similar:` / `friction:` lines (no report was attached, only the commit message); the toolchain pin. The smoke does not call `fb.toolchain()`, unlike `factory_build.py host`. On CI, setup-go pins the version. Locally any Go builds. That is a note, not a finding: install behaviour does not depend on the patch level.

## Spot-checks

- Dispatch edges: build through factory_build imports (fb.build into the temp package), staging, version, `install --digest`, `install --project ... --trust-sha256` with FACTORY_TRUST_SHA256 and FACTORY_SAFE_COPY set as in START.md step 2 (project.go:83 reads FACTORY_TRUST_SHA256), installed-version from cwd=project (START.md step 4). All are present and ran green.
- Temp cleanup: after the run, `ls -d /tmp/install-smoke-*` -> "No such file or directory". Positive control: the run printed `/tmp/install-smoke-nmne4fuu/project` during the run.
- factory/bin is absent before and after the run, and ~/.light-factory is absent after. `git status --porcelain` is empty after the run.
- Mechanisms cost "0.3 s with a warm build cache": reproduced as real 0m0.340s.

## Probe

Before M1, `git status --porcelain` was empty. Each control ran green in the same tree (the runner's control line). Runner: `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10525LOQ --target forge/tools/install_smoke.py ...`
- M1 `    if again != version:` -> `    if False:`, test `::test_failure_names_the_step`: control 3 passed, mutant 3 passed, outcome: survived.
- M2 `if not k.startswith("FACTORY_")}` -> `if True}`, test `::test_env_is_clean_and_home_is_inside`: control 1 passed, mutant 1 passed, outcome: survived.
- M3 `    if not installed.is_file():` -> `    if False:`, test `::test_green_prints_one_line_per_step`: control 1 passed, mutant 1 passed, outcome: survived.
After the probes: sha256 of install_smoke.py is 0a368a16... and equals `git show HEAD:` (same digest); status is empty.

## Trail

- Read: the brief; the full diff and the commit message; forge/tools/factory_build.py (whole); factory/START.md (whole); the recon spec (whole); part3b C4-14 (Delivers, edges); factory/tools/install/tree.go, install.go (whole), state.go:31-44; factory/cmd/factory/main.go packageRoot; factory/tools/local/package_data.go head; factory/tools/testpkg/copy.go; .github/workflows/ci.yml (whole); forge/tools/ci.py:37-43, 176-218; forge/mechanisms.json rows 7, 72-90 (ids); forge/factory-build.json.
- `python -B -m pytest forge/tests/test_install_smoke.py -q -p no:cacheprovider` -> `5 passed in 0.09s`.
- `python -B forge/tools/install_smoke.py` -> `ok build: linux-amd64` / `ok version: factory source 6cbf0c02...` / `ok digest: d2a25356...` / `ok install: /tmp/install-smoke-nmne4fuu/project` / `ok installed-version: factory source 6cbf0c02...` / `install smoke green`, exit 0, real 0m0.340s.
- `go env GOCACHE` -> `/root/.cache/go-build`.
- grep `GOHOSTOS|"factory source "|filename(target)` over forge/tools/factory_build.py hits 113, 117, 115, 151. In install_smoke.py it hits 86, 104, 112.
- grep `light-factory` over forge/tools/*.py hits only install_smoke.py:74 (positive control: words.py:30 matched "light-factory-plan"). paths.go:16 has `Marker = ".light-factory"`.
- grep of `Getenv|LookupEnv` over factory/*.go outside tests: the runtime keys are FACTORY_* only. The others (FREE_*, LAUNCH_*, NP_*) sit in test stubs.
- grep `FACTORY_TRUST_SHA256` over factory/*.go outside tests -> project.go:83.
- `gh run list --branch w/t-10525LOQ` and `git ls-remote origin w/t-10525LOQ` -> empty.

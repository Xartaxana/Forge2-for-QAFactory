# Package assembler (L-393JGZ, recon gaps a and b) -- designer draft t-10537LOQ

Brief: task t-10537LOQ, role designer; recon `forge/specs/recon/20261219-t-10521LOQ-release-package.md` section (4) gaps a, b. Card L-393JGZ (RELEASE-PACK, milestone release). Non-goals of the brief kept: no publication (COORDINATOR Release: owner's word only), no live probe on a real project (gap d, L-343JGZ), no story flow (W-656LOQ), no CI repository (L-392JGZ).
designer: this file, once accepted (builder dispatches carry its absolute path).
manifest-skip: none.

Nodes: N1 assembler (`factory_build.py package <out>`), N2 install smoke stages through N1, N3 release.yml builds and compares whole packages on both builders, N4 the measuring arm installs the assembled package (only on fork F5 = a). Order: N1 -> N2 -> N3 -> N4, sequential (N1..N3 share forge/mechanisms.json by row and factory_build.py; see Small choices C7).

## 1. Frame

**One road.** `factory_build.py package <out>` builds the tree a person gets (parts of key `package` copied from `factory/`, plus `bin/<goos>-<goarch>/factory[.exe]` per `targets` row, built by `factory_build.py::build`) and prints its digest as computed by the tree's own host executable (`install --digest`; never a second way, F2). install_smoke, release.yml and (F5) the measuring arm reach the tree only through it.

**Variety walk** (frame spec, forge/specs/20261125-forge2-light-factory-spec.md section 1, Variety walk):
- axis 1-7: variety: none -- a forge build tool; it reads no project, no language, no test command, no source route, no destination, no stand.
- axis 8: held by table -- the person's system is a row of `targets` in forge/factory-build.json, named by `goos`/`goarch` and `factory_build.py::filename`; a system with no row gets no executable and keeps START.md's agent-led path (unchanged, C4-1). On the BUILDING machine a host with no row cannot run `install --digest` from the tree: the assembler exits 2 `cannot judge` with its door (N1 edges), never a silent default.
- axis 9: variety: none -- no stop or question form.
- axis 10: held by key -- package text English: C1-2 (`forge/tools/universality.py`) already scans `factory/`, which holds every part, the new `factory/.gitattributes` included (F4 = a).
- axis 11-13: variety: none -- no grouping, craft order or onboarding touched.
- narrows: none.

**Invariants touched** (frame spec section 1 and factory/RULES.md lines):
- Frame layout: "The SHIPPED FACTORY is `factory/` only" -- kept: every part is under `factory/`; the package is a subset (no Go source, tests, `go.mod`, `RULES.md`: RULES.md is "for whoever changes the factory (not for the factory's own roles)"). Change check (N1 DoD): the package list names only paths under `factory/`; T2 refuses `../x`.
- C4-14 (part3b): "a package = a folder holding `START.md` and `bin/`" -- kept by install's own `packageShape`; the assembler does not re-check it (one carrier). Spec C4-14 still says a tree row carries the executable bit; tree.go::treeEntry drops it (F1 of the PR 101 review). The assembler follows the code by running it; the stale spec text is a record, not edited here (listed under Contradictions).
- COORDINATOR Release: "a release copy equals the package with deletions mirrored; the release fingerprint is checked last" -- kept: the tree is built fresh into a folder that must not exist (nothing stale survives), and the digest is computed after the last byte is in place, before the folder is renamed into `<out>`. Change check: N1 T1 (a deleted craft page is absent from the next package; an existing `<out>` is refused untouched).
- RULES One action, one way, everywhere ("A fact with a reader function is read only through it"): the package list has one reader (`factory_build.py::package_parts`); the digest has one computer (install); `install --digest` output has one parser in forge/tools (`factory_build.py::parse_digest`, moved from install_smoke). Change check: N2 T1 asserts `PACKAGE_PARTS` is gone.
- RULES Writing factory code ("no factory file carries a control byte"; escapes): `factory/.gitattributes` holds two plain lines. Change check: N1 DoD runs universality.py.
- RULES Changing the factory: N1 writes `factory/` (one dotfile, F4 = a); its builder report carries the RULES pass by heading (COORDINATOR Package changes).

**Direction of error.** `install --digest` moves from operator advice (START.md step 1) to the source of the digest a person approves. A wrong assembler digest cannot make install accept another tree: install.go::Run recomputes the tree from the bytes it copies and refuses on a mismatch (swap.go::stageCopy compares twice). So every assembler error fails toward a refusal (a false "digest differs"), never toward a false acceptance. Adversarial inputs (N1 T2 rows): `<out>` existing, inside the repository, with a missing parent, with a space and non-ASCII letters; a symlink inside a part; FACTORY_* in the caller's env (`FACTORY_STORY` makes install refuse); a host with no row; a build with no output; a digest step that exits nonzero or prints two lines; a package list that is empty, names `bin`, `..`, a slash, or is missing.

**Owner and class of each check added** (data = code, judgment = a role, intent = the person):
| check | owner | class |
|---|---|---|
| `<out>` must not exist | data | safety (no overwrite; deletions mirrored) |
| `<out>` outside the repository | data | safety (the repo tree and `factory/bin` stay untouched) |
| each listed part present | data | presence |
| package list shape | data | shape |
| host has a target row | data | presence |
| digest = output of the tree's own `install --digest` | data | xref |
| package files are LF on every checkout (N1 T3) | data | xref |
| two builders give byte-equal packages and digests (N3) | data | xref |
| which bytes ship (F1), what ships (F4), what is measured (F5) | intent (owner) | judgment -> forks |

**Factory node answers** (N1 writes `factory/.gitattributes` under F4 = a; the other nodes write no `factory/` path):
- project differs: `<work_root>/factory/.gitattributes` -- n/a -- package-internal; a project that tracks `<work_root>/factory/` in its own git gets LF line ends inside that subtree only; its attributes elsewhere are untouched; a `work_root` moved by key (C3-6) carries the file to the same place under it.
- free agent: no -- an agent outside any flow gets the same package bytes on every system (the digest it is told to approve then matches what it installs); the node adds no step, no text and no tool to any route.

## 2. Facts

- Lead: only linux-amd64 is on disk | Glob factory/bin/**/* | "Binary on disk: factory/bin/linux-amd64/factory only (Glob)." Re-measured: Glob `factory/bin/**/*` -> `factory/bin/linux-amd64/factory` (positive control: Glob `factory/*` -> go.mod, RULES.md, START.md).
- `factory/bin/` is git-ignored: Read .gitignore -> line `factory/bin/`.
- .gitattributes holds eol rules for `factory/**/*.go`, testdata, `factory/data/**/*.yaml`, `factory/go.mod`, `forge/factory-build.json`, `factory/bin/** binary`; none for `factory/START.md` or `factory/craft/**` (Read .gitattributes, whole file).
- A Windows checkout writes CRLF into `factory/START.md` and `factory/craft/*.md`, so a package assembled there has another digest: estimate, not verified -- measured by N1 T3 (red before) and by N3's cross-builder compare; command for the Lead: `git check-attr eol -- factory/START.md` (expected now: `unspecified`).
- The tree digest: sha256 over sorted rows `<slash path> <file sha256>\n`, regular files only, no exec bit, root `.git` skipped, a symlink or special file refused (Read factory/tools/install/tree.go::tree, ::treeEntry, ::node).
- packageRoot: two folders above the executable when the folder above is `bin`, else `.` (Grep factory/cmd/factory/main.go::packageRoot). So `<pkg>/bin/<t>/factory install --digest` digests `<pkg>` whatever its cwd.
- `install` refuses inside a launch: project.go::installPackage -> `local.InLaunch()`; install.go::Run -> `local.FreeTicket()` (Read).
- measure/tools/arm.py::install_factory requires exactly one executable under the installed `bin/` ("installed package holds %d factory executables, one expected"), and the measuring cards point `factory:` at `<repo>/factory/bin/linux-amd64/factory` (Grep measure/free-path `factory:`), so a measuring run installs `factory/` whole: Go source, RULES.md, go.mod included (packageRoot rule above).
- Six cross-builds per package: CI time of install-smoke rises from one build to six; estimate, not verified -- read on the first CI run (`gh run view <id>` job time of install-smoke).

## 3. The assembler contract (N1)

Command: `python -B forge/tools/factory_build.py package <out>`. Exit 0: stdout exactly one line, the 64-hex digest (the shape `install --digest` prints, read by `parse_digest`); progress (`<goos>-<goarch>/factory: built`) and every refusal on stderr. Exit 1: refused (`refused: <what>; door: <act>`), `<out>` not created, no `.<name>.incoming-*` left. Exit 2: cannot judge (no or wrong Go, host with no row, bad package list, bad arguments).

Edges (each a row of N1 T2 unless marked T1):
| edge | behavior | protects |
|---|---|---|
| `<out>` exists (file, dir, empty dir, link) | 1, `door: name a folder that does not exist`; `<out>` byte-identical (T1) | deletions mirrored; no overwrite |
| `<out>` resolves inside the repository root | 1, `door: name a folder outside <root>` | repo and `factory/bin` untouched; off_release unaffected |
| parent of `<out>` missing | 1, `door: create <parent>` | no silent mkdir of a mistyped tree |
| `<out>` relative, with a space and non-ASCII | resolved against cwd; works (T1 uses such a name) | battery |
| listed part missing in `factory/` | 1 naming `factory/<part>`, `door: restore it or drop its row from forge/factory-build.json package` | presence |
| key `package` missing, not a list, empty, a duplicate, an entry with `/` or a backslash, `.`, `..`, `.git`, `bin` | 2 `cannot judge: forge/factory-build.json package ...` | shape; `bin` is built, never copied |
| a symlink inside a part | copied as a link (never followed); install then refuses it by its own rule (T1 asserts the link) | one carrier of install's symlink rule |
| a FIFO or unreadable file in a part | `shutil` error -> 1 naming the path | safety |
| Go missing or not the go.mod toolchain | 2, `cannot build here: install the Go toolchain of factory/go.mod` | reproducible bytes |
| host `go env GOHOSTOS GOHOSTARCH` not a target row | 2, `door: run on a host with a row in forge/factory-build.json` | axis 8 |
| a target build fails or writes nothing | 1 `build failed`, its line names the target | freshness |
| `install --digest` exits nonzero or prints not exactly one 64-hex line | 1 with the first 300 chars of its stderr/stdout | xref |
| FACTORY_* set in the caller's env | dropped for the digest run (`factory_env`); exit 0 (T1) | install refuses in a launch |
| a cut (Ctrl-C, kill) mid-run | `.<name>.incoming-*` may stay beside `<out>`; never read; `<out>` absent; the person removes it | no half package at `<out>` |
| two runs racing for one `<out>` | the second rename fails -> 1 (no lock) | no merge of two trees |

Artifacts brought into existence: `<out>` (exit 0 only) and, transiently, `<parent>/.<name>.incoming-<random>` (removed on every exit but a hard kill). Nothing under the repository.

## 4. Nodes

### N1 -- the assembler in factory_build.py

- owns: /home/user/Forge2-for-QAFactory/forge/tools/factory_build.py; /home/user/Forge2-for-QAFactory/forge/tests/test_factory_build.py; /home/user/Forge2-for-QAFactory/forge/factory-build.json (key `package`); /home/user/Forge2-for-QAFactory/factory/.gitattributes (new; F4 = a) -- on F4 = b instead /home/user/Forge2-for-QAFactory/.gitattributes (two lines); /home/user/Forge2-for-QAFactory/forge/mechanisms.json rows `forge/tools/factory_build.py`, `forge/factory-build.json`.
- given: this draft; factory/RULES.md whole; the frame spec section 1; factory/tools/install/install.go, tree.go; factory/cmd/factory/main.go::packageRoot; forge/tools/install_smoke.py (parse_digest, clean_env to move from).
- non-goals: no change of `build`, `host`, `check` stdout or exit codes; no write under the repository by `package`; no Python digest of the tree.
- estimate: factory code 2 nonblank lines (`factory/.gitattributes`); forge code about 70.
- Items:
  1. `forge/factory-build.json`: add `"package": ["START.md", "craft", "data", ".gitattributes"]` (F4 = b: without `.gitattributes`). `schema` stays `factory-build/1` (additive key; no reader checks it: Grep `factory-build/1` -> code none).
  2. `factory/.gitattributes` (F4 = a), exactly two lines: `* text=auto eol=lf` and `bin/** binary`. Before committing run `git ls-files --eol -- factory` and renormalize any `i/crlf` file in the same commit (`git add --renormalize factory`); state the count in the report. F4 = b: append to root `.gitattributes` the lines `factory/START.md text eol=lf` and `factory/craft/** text eol=lf`.
  3. `class PackageRefused(Exception)`: `__init__(self, code, text)`, `self.code` is 1 (refused) or 2 (cannot judge).
  4. `factory_env()` -> dict: `os.environ` less every key starting with `FACTORY_`.
  5. `parse_digest(text)` -> str: moved verbatim from install_smoke.py::parse_digest (N2 deletes the old one).
  6. `package_parts(cfg)` -> list of str: the edges table rows for key `package`; raises `PackageRefused(2, ...)`.
  7. `build_all(action, cfg, digest, files, bins=None, say=print)`: when `bins` is given, targets are written to `bins / filename(target)`; `say` receives each progress line (`flush` kept for `print`). Defaults keep `build`/`check` output byte-identical.
  8. `package(cfg, out)` -> str: in this order -- parts = `package_parts(cfg)`; `out = Path(os.path.abspath(out))`; refuse `os.path.lexists(out)`; refuse a missing parent; refuse `Path(os.path.realpath(out.parent))` relative to `ROOT` (`is_relative_to`); `toolchain()` (errors -> 2); host = `host_target()`, not in `cfg["targets"]` -> 2; `stage = Path(tempfile.mkdtemp(prefix="." + out.name + ".incoming-", dir=out.parent))`; inside `try/finally` (finally: `shutil.rmtree(stage, ignore_errors=True)` when it still exists): copy each part from `ROOT / "factory" / part` (dir: `shutil.copytree(src, dst, symlinks=True)`; file: `shutil.copy2(src, dst, follow_symlinks=False)`; missing -> 1); `build_all("build", cfg, source_hash(), {}, bins=stage / "bin", say=<print to stderr, flush>)` nonzero -> 1; `run([str(stage / "bin" / filename(host)), "install", "--digest"], cwd=stage, env=factory_env())` (OSError/CalledProcessError -> 1 with `detail`); `digest = parse_digest(stdout)` (ValueError -> 1); `os.rename(stage, out)` (OSError -> 1); return digest. Keep the function under 40 lines; split the copy loop into `copy_parts(parts, stage)` if needed.
  9. `main()`: accept `package <out>` (exactly three argv items); `package` goes to `package(cfg, sys.argv[2])` before main's own `toolchain()` call; on success `print(digest)`, exit 0; on `PackageRefused` print `refused: ` or `cannot judge: ` plus the text to stderr, exit `code`. Usage line becomes `usage: factory_build.py build|host|check | package <out>`.
  10. mechanisms.json: row `forge/tools/factory_build.py` -- `protects` adds "and the installable package tree with its install digest", `detector` adds the three new test names; row `forge/factory-build.json` -- `protects` adds "and the package part list".
- test (strongest first, in forge/tests/test_factory_build.py; the fixture binary written by FIXTURE_GO answers `install --digest` by printing `"a" * 64` when cwd holds START.md and FACTORY_STORY is unset, exits 3 otherwise or when FIXTURE_DIGEST_FAIL is set; backslashes in it written with Edit, never a heredoc):
  - T1 `BuildStory.test_package_story`: fixture factory/ with START.md, craft/a.md, craft/link -> a.md (symlink), data/x.yaml, RULES.md, cmd/; `.gitattributes` in factory/ when the real list names it; env with FACTORY_STORY=1; out = `<tmp>/out dir ä/pkg`. Exit 0; stdout == `"a" * 64 + "\n"`; the set of relative files under out == START.md, craft/a.md, craft/link, data/x.yaml, bin/linux-amd64/factory (+ .gitattributes); craft/link `is_symlink()`; RULES.md, cmd, go.mod absent; `ROOT/factory/bin` absent; no `.pkg.incoming-*` in the parent. Then delete craft/a.md and link, package to `<tmp>/pkg2` -> no craft/a.md. Then package to the first out again -> exit 1, `exists` in output, sha256 of out/START.md unchanged.
  - T2 `BuildStory.test_package_refusals` (subTests, one table): part `data` missing -> 1 names `factory/data`; out inside the fixture root -> 1; parent missing -> 1; FIXTURE_NO_OUTPUT=1 -> 1, out absent, no incoming dir left; FIXTURE_DIGEST_FAIL=1 -> 1, out absent; targets `[windows-amd64]` only -> 2; FIXTURE_GO_VERSION=go1.27.0 -> 2; package list `[]`, `["bin"]`, `["../x"]`, `["a/b"]`, key absent -> 2; argv `package` alone -> 2 usage.
  - T3 `test_package_text_is_lf` (module level, the real repository): for every path of `git ls-files -z -- factory/<part>` over the real `package` list, `git check-attr eol text -- <path>` gives `eol: lf` or `text: unset`.
  - Existing tests unchanged and green.
- red-before: on the base, `python -B -m pytest forge/tests/test_factory_build.py -q -p no:cacheprovider -k "package"`: T1 fails (exit 2 usage, not 0), T2 fails on its first exit-1 row, T3 fails on `factory/START.md` (`eol: unspecified`). The builder runs it before the first edit and quotes its tail.
- DoD: `python -B -m pytest forge/tests/test_factory_build.py -q -p no:cacheprovider` green; `python -B forge/tools/universality.py` and `python -B forge/tools/size_ratchet.py` green; `git ls-files --eol -- factory | grep -c "i/crlf"` = 0; one real run `python -B forge/tools/factory_build.py package <scratchpad>/t-<task>-1/pkg` with its digest line and stderr tail quoted, or its `cannot build here` line when the go.mod toolchain is absent; RULES pass by heading in the report.

### N2 -- install smoke stages through the assembler

- owns: /home/user/Forge2-for-QAFactory/forge/tools/install_smoke.py; /home/user/Forge2-for-QAFactory/forge/tests/test_install_smoke.py; /home/user/Forge2-for-QAFactory/forge/mechanisms.json rows `forge/tools/install_smoke.py`, `ci:install-smoke`; on F3 = a also /home/user/Forge2-for-QAFactory/forge/ci-jobs.json (one new row) and a new mechanisms.json row `ci:install-smoke-windows`.
- given: this draft; N1's merged factory_build.py; forge/tools/install_smoke.py; forge/tests/test_install_smoke.py; forge/tools/ci.py (row keys, `runner`).
- non-goals: the smoke's steps, their names and their output lines stay as they are; no change to factory/.
- estimate: forge code -15 net.
- Items:
  1. Delete `PACKAGE_PARTS`, the copy loop and the `fb.build` call in `main`; delete `parse_digest` and call `fb.parse_digest`.
  2. `clean_env` starts from `fb.factory_env()` instead of its own filter.
  3. `smoke(binary, version, package, project, say, runner=exec_, expect=None)`: after `parse_digest`, when `expect` is set and differs -> `Failed("digest", "install --digest printed <d>, the assembler printed <expect>")`.
  4. `main`: keep `target = fb.host_target()` (no Go -> 2); `digest = fb.package(cfg, package)` where `package = Path(tmp, "package")` (not created before); `fb.PackageRefused` -> print `FAIL package: <text>`, return `exc.code`; `binary = package / "bin" / fb.filename(target)`; call `smoke(str(binary), fb.version_line(fb.source_hash()), str(package), str(project), print, exec_, expect=digest)` with `exec_` passed explicitly (so a test can replace the module global).
  5. Docstring: the package is built by `factory_build.py package` (every target); the Go build cache note stays.
  6. mechanisms.json: `forge/tools/install_smoke.py` `cost` -> "six cross-builds through factory_build.package, a package copy and four process runs; CI time not measured (estimate)"; `detector` names the new tests. F3 = a: ci-jobs.json row `{"id": "install-smoke-windows", "command": "python -B forge/tools/install_smoke.py", "card": "C1-8", "state": "built", "local": false, "runner": "windows-latest"}` and its seven-key mechanisms row.
- test (strongest first, forge/tests/test_install_smoke.py):
  - T1 `test_main_stages_through_the_assembler`: monkeypatch `s.fb.package` with a fake that asserts its `out` does not exist, creates `out/START.md` and `out/bin/linux-amd64/factory`, records the call, returns DIGEST; `s.fb.host_target` -> linux/amd64; `s.fb.source_hash` -> "x"; `s.exec_` -> the GOOD table runner (installed copy written as in `run`). Assert `s.main() == 0`, one fake call, stdout ends `install smoke green`, and `not hasattr(s, "PACKAGE_PARTS")`. Second row: the fake raises `fb.PackageRefused(2, "no row")` -> `s.main() == 2`, stdout has `FAIL package`.
  - T2 a row in `test_failure_names_the_step`: `expect="cd" * 32` with the GOOD table -> step `digest` (the helper `run` passes `expect`).
  - T3 the existing rows stay green unchanged.
- red-before: on N1's head, `python -B -m pytest forge/tests/test_install_smoke.py -q -p no:cacheprovider`: T1 fails (the base `main` calls `fb.build`, the fake is never called; with no Go the run prints `FAIL build`), T2 fails with TypeError (`expect` unknown).
- DoD: that pytest green; `python -B forge/tools/size_ratchet.py` green (mechanisms rows); on F3 = a also `python -B forge/tools/ci.py` row check as the builder finds it named in ci.py's usage (quoted); the CI install-smoke run is the Lead's.

### N3 -- release.yml builds and compares whole packages

- owns: /home/user/Forge2-for-QAFactory/.github/workflows/release.yml; /home/user/Forge2-for-QAFactory/forge/tools/factory_build.py::build_all (the `door:` string only, after N1); /home/user/Forge2-for-QAFactory/forge/mechanisms.json row `.github/workflows/release.yml`.
- given: this draft; release.yml; N1's factory_build.py; W-565PGG (workflow artifacts are no release).
- non-goals: no publication, no push to any release repository (L-392JGZ); `factory_build.py check` and its ci-jobs row unchanged.
- estimate: about 15 workflow lines.
- Items:
  1. `on.pull_request.paths`: replace `'factory/**/*.go'` and `'factory/go.mod'` with `'factory/**'` (every part now shapes the package; the list stays in one carrier, factory-build.json); add `'.gitattributes'`; keep the other three paths.
  2. job `build`: replace the `factory_build.py build` step with one bash step (`shell: bash`, both runners): `mkdir -p "$RUNNER_TEMP/release"` then `python -B forge/tools/factory_build.py package "$RUNNER_TEMP/release/package" > "$RUNNER_TEMP/release/digest.txt"`. Upload `${{ runner.temp }}/release/` as `build-${{ matrix.os }}` (retention 1 day, `if-no-files-found: error`).
  3. job `compare`: `test -s build-ubuntu-latest/digest.txt`; `diff -qr build-ubuntu-latest build-windows-latest` (the whole package and digest.txt); the sha256 list, its positive control and the check as now (they now cover every package file); `cat build-ubuntu-latest/digest.txt`. On `workflow_dispatch` upload `build-ubuntu-latest/` as `factory-package`.
  4. factory_build.py::build_all door: `door: rebuild with the release job and commit bin/ of its factory-package artifact as factory/bin/ (Go toolchain of factory/go.mod)`.
  5. mechanisms.json row `.github/workflows/release.yml`: `protects` -> "reproducible packages (every part and every target binary) and one install digest across both builder systems"; `skip` names `factory-package` on manual dispatch.
- test: the release.yml run on the PR (its paths filter hits) or `gh workflow run release.yml --ref w/<task>` by the Lead (the pipeline wait is the Lead's, never the builder's): both `build` legs green, `compare` green, both `digest.txt` equal; the positive control step still fails on its changed byte.
- red-before: on N2's head, the `build` artifacts hold no `digest.txt`, so step 3's `test -s` fails; without N1 item 2, the windows leg's craft pages are CRLF and `diff -qr` names them (estimate, not verified; the first run shows it).
- DoD: `python -B forge/tools/size_ratchet.py` green locally; the CI run id and the compare step tail quoted by the Lead at acceptance.

### N4 -- the measuring arm installs the assembled package (only on F5 = a)

- owns: /home/user/Forge2-for-QAFactory/measure/tools/arm.py::install_factory and a new helper `installed_exe`; /home/user/Forge2-for-QAFactory/forge/tests/test_arm_install.py (new). Executor of the COORDINATOR line: the Lead (Measuring runs; text in item 3).
- given: this draft; measure/tools/arm.py; one card, e.g. measure/free-path/onboard/card.yaml.
- non-goals: no change of the digest parse or `tree_sha` in arm.py (analog, see Similar); existing measuring records untouched.
- Items:
  1. `installed_exe(exe, work)` -> str: `rel = Path(exe).resolve().relative_to(Path(exe).resolve().parents[2])` (the packageRoot rule: `bin/<t>/factory[.exe]`); result `Path(work, PKG, "factory", rel)`; not a file -> `Refuse("installed package lacks " + rel)`; `exe` not under a `bin` folder -> `Refuse("card factory: is not <package>/bin/<os>-<arch>/factory")`.
  2. `install_factory`: replace the `bins` list and its "one expected" refusal with `installed = installed_exe(exe, work)`; every `bins[0]` becomes `installed`.
  3. COORDINATOR Measuring runs (the Lead's edit): "starts on a fresh package: `python -B forge/tools/factory_build.py package <run dir>/package` (exit 2: the run does not start), the card's `factory:` names `<run dir>/package/bin/<os>-<arch>/factory`, and its digest line stands in the hand-back (C1-8)".
- test: T1 `test_installed_exe` (one table): a fake installed tree holding six `bin/<t>/factory[.exe]` and exe `<pkg>/bin/linux-amd64/factory` -> the linux path; installed file missing -> Refuse; exe `<pkg>/factory` -> Refuse.
- red-before: `python -B -m pytest forge/tests/test_arm_install.py -q -p no:cacheprovider` on the base: AttributeError (`installed_exe` absent).
- DoD: that pytest green; `python -B -m pytest forge/tests/test_arm_prepare.py -q -p no:cacheprovider` green.

## 5. Readers

Search: Grep (ripgrep), case-insensitive, over the repository; counted over `forge/tools/dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less `RECORDS` (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`). The Lead's `dispatch.py context --all --owns` was not run (no shell): estimate for the Lead's counts, command `python -B forge/tools/dispatch.py context --all --owns forge/tools/factory_build.py forge/factory-build.json .github/workflows/release.yml forge/tools/install_smoke.py .gitattributes measure/tools/arm.py`.

- `factory_build` (pattern `factory_build`, -i): 44 files repo-wide; 19 in scope besides the file itself (Lead: 17 by dispatch.py, which drops related names). Each: .github/workflows/release.yml -- changes in N3; factory/cmd/factory/version.go (comment "Set by factory_build.py through -ldflags -X") -- unchanged (ldflags unchanged); forge/COORDINATOR.md (Measuring runs, `factory_build.py host`) -- unchanged, or the Lead's line on F5 = a (N4 item 3); forge/ci-jobs.json (`check` row) -- unchanged; forge/mechanisms.json (3 rows) -- changes in N1, N3; forge/tests/test_factory_build.py -- changes in N1; forge/tools/install_smoke.py -- changes in N2; forge/archive/* (12 files: 20261208-go-followups-cards-draft, -go-followups-draft, -onboarding-extras-draft, -sd1-secret-decoded-draft, 20261215-pr101-piece2-integration-node, reviews/20261208-architect-queue, -go-followups-rereview, -ins1-install-entry-rereview, -onboarding-extras-review, 20261209-clean-spec-digests, -t-9978JGZ-old-specs-status, spec-history/20261125-...-part2) -- unchanged (archived prose, names `build`/`check` which stay).
- `factory-build.json` (-i): 21 files; 11 in scope besides itself: .gitattributes (its own eol line) -- unchanged (F4 = b adds two lines in N1); release.yml (paths filter) -- the path stays (N3); forge/mechanisms.json -- changes in N1; forge/tests/test_budgets.py (fixtures `{"out": ...}` and a copy of the real file for universality) -- unchanged: universality reads key `out` only; forge/tests/test_factory_build.py (copies the real config, overrides `targets`) -- changes in N1 (the copied `package` key needs fixture parts only in the package tests); forge/tools/factory_build.py -- N1; forge/tools/universality.py::source_files (key `out` only) -- unchanged; forge/archive/* (5 files) -- unchanged. Transitive: install_smoke.py reads it through `fb.CONFIG` -- N2.
- `release.yml` (-i): 27 files; 6 in scope besides itself (matches the Lead's 6): forge/mechanisms.json (its row; the factory-build.json row's `skip` says a change triggers release.yml -- still true) -- N3; forge/tools/size_ratchet.py::MECH (needs a mechanisms row) -- unchanged, the row exists; forge/archive/* (4 files) -- unchanged.
- `install_smoke|install-smoke` (-i): 8 files; 4 in scope: forge/ci-jobs.json row (command unchanged) -- unchanged, one new row on F3 = a; forge/mechanisms.json (2 rows) -- N2; forge/tests/test_install_smoke.py -- N2; the file itself -- N2.
- `gitattributes` (-i, over forge/tools, forge/tests, forge/hooks, factory, .claude, .github, measure/tools, CLAUDE.md, AGENTS.md, forge/*.md, forge/*.json): 1 file: forge/tests/test_worklist.py copies the root file into a fixture -- unchanged (F4 = a leaves the root file alone; F4 = b adds lines it copies harmlessly). Git reads every attributes file: the intended change.
- `factory/.gitattributes` (new, F4 = a): readers -- git; universality.py scans `factory/` (English, two ASCII lines); `install --digest`/install copy it as a package file; go_checks.py copies `factory/` whole into a work dir (copytree) -- unchanged, a text file.
- `measure/tools/arm.py` (F5 = a): readers -- forge/tests/test_arm_prepare.py, forge/tests/fixtures/refusing_arm.py and other importers (Grep `arm\b|import arm` over forge/tests: 6 files) -- unchanged API: `install_factory` keeps its signature.

Blind spots (critic.md, Review form and plan gate):
- transitive readers: install_smoke imports factory_build (N2); measure cards name `factory/bin/<t>/factory` built by `host` (unchanged; F5 moves new runs).
- a built path or name: `bin/<goos>-<goarch>/factory[.exe]` is built by `filename()` in every node, never spelled by hand; `<out>` comes from the argument; `.<name>.incoming-` prefix is new and read by nobody.
- a pinned VALUE the plan changes: `PACKAGE_PARTS = ("START.md", "craft", "data")` moves to the `package` key (Grep `PACKAGE_PARTS` -> code: install_smoke.py only; records: two review files); the door string of `build_all` (Grep `rebuild by the release job` -> factory_build.py only; positive control: the same Grep shape found `PACKAGE_PARTS`).
- a short stem: `package` is a common word and owes nothing.
- prose out of scope: forge/FACTORY.md section 12 (programs lie in the repo, no internet) -- unchanged and still true; factory/START.md step 1 (`bin/<os>-<arch>/`, `install --digest`) -- unchanged, the assembler produces exactly that layout; spec C4-14 tree-row text (exec bit) -- stale, record.
- stale base: `base <sha8> is origin/main` -- not measured: environment check is outside this role's tools -- a tier with Bash is needed.

## 6. Forks (questions to the Lead; the nodes run on the recommendation)

- F1 Where the six-target binaries come from. (a) CI artifacts: the assembler takes `--bin <dir>` (the downloaded `factory-bin`), checks the target set, copies -- no Go needed locally, but a second input road whose freshness only the host binary can show (foreign binaries cannot run here); (b) local cross-build: the assembler always builds every row through `factory_build.py::build` with the go.mod toolchain, and CI runs the same command (N3), so a CI artifact IS an assembler output -- costs the pinned Go locally and six builds per package; (c) the tracked `factory/bin` of a release commit -- exists only on release refs, empty elsewhere (gitignored). Recommended: (b) -- one road, fresh by construction, byte equality across builders already proven by release.yml's compare and extended to the whole package by N3.
- F2 Who computes the digest. (a) the tree's own host executable (`install --digest`), one carrier; a host with no row exits 2; (b) a Python mirror of tree.go -- works on any host, but a second carrier of the digest rule that already drifted once (spec text vs code: exec bit). Recommended: (a).
- F3 Windows install smoke (critic t-10529LOQ G1, second proposal). (a) N2 adds `install-smoke-windows` (`runner: windows-latest`) -- covers `factory.exe`, Windows paths of install and the CRLF question on a real install; cost one Windows job per push (go-windows measured 77 s in run 49421485517 per mechanisms.json, as a scale; this job not measured); (b) none -- the Windows install stays unproven while N3 proves only Windows bytes. Recommended: (a).
- F4 Line ends of the shipped text. A release copy is "a clone of the release repository" (C4-14 R3); a Windows clone with `core.autocrlf=true` writes CRLF into START.md and craft pages, so the person's `install --digest` differs from the approved digest and install refuses. (a) ship `factory/.gitattributes` (`* text=auto eol=lf`, `bin/** binary`) as a package part: one file fixes this repository's Windows checkout (N3's Windows leg) and every clone of the release copy; costs one `factory/` file and a renormalize check; (b) two root `.gitattributes` lines for this repository only; the release repository's attributes left to L-392JGZ (a named card; its owner decides); (c) nothing -- N3's compare goes red on the first Windows leg (estimate). Recommended: (a).
- F5 What a measuring run installs. Today the arm installs `factory/` whole (Go source, tests, go.mod, RULES.md), not what a person gets, and refuses a package with more than one executable. (a) N4: measuring runs install the assembled package; COORDINATOR Measuring runs line changed by the Lead; costs six builds per run start (or a later host-only option, which would be a second road); (b) keep measuring on the source tree and state in COORDINATOR that a measured package differs from the shipped one. Recommended: (a) -- measurement of the shipped tree; N4 is written so it runs on the answer.
- F6 Release-ref binaries (`factory_build.py check`, `off_release`) versus the package. Today a release commit tracks `factory/bin` and `check` compares it with a rebuild; the package builds its own. (a) keep both in this card: N3 only re-points the door at the package artifact; whether the release repository receives the package or tracked `factory/bin` is L-392JGZ's (publication is the owner's word only); (b) this card retires tracked release binaries. Recommended: (a) -- (b) decides the release repository's shape, which is outside this card's non-goals.

## 7. Small choices closed

- C1 The assembler lives in factory_build.py as action `package`, beside `build`/`host`/`check` (config, `build`, `filename`, `toolchain` are there); no new module.
- C2 The package list is data: key `package` of forge/factory-build.json, one reader `package_parts`.
- C3 stdout carries only the digest (RULES Contracts); progress on stderr.
- C4 `<out>` must not exist, lies outside the repository, its parent exists (no mkdir).
- C5 Stage and rename: `<out>` exists only as a complete package; the digest is taken on the stage (relative names, rename-invariant).
- C6 The package is always built with the go.mod toolchain: `package()` calls `toolchain()` itself, so install_smoke is pinned too (it was not: critic note in t-10529LOQ).
- C7 N1..N3 run in sequence: they share factory_build.py (N3 one string) and mechanisms.json (different rows).
- C8 release.yml triggers on `factory/**` rather than a copy of the part list (one carrier).

## 8. Contradictions and analogs

Contradictions in the brief and carriers:
- The brief's parts list (START.md, craft, data, bin) ships CRLF text from a Windows clone -> F4.
- COORDINATOR Measuring runs prescribes `factory_build.py host` and the arm installs `factory/` whole, against "one road that builds the installable tree a person gets" -> F5.
- Spec C4-14 Delivers: the tree row carries the executable bit; tree.go::treeEntry drops it. Code governs the digest; the spec text is stale (record, not edited).
- Recon gap b names `off_release` as the commit rule; the assembler writes no tracked path, so off_release is unaffected (sibling answered).

Similar (analogs, reported, not widened): measure/tools/arm.py::install_factory parses `install --digest` by its own last-line rule (a second parser of one output; measure pile); arm.py::tree_sha is a third tree hash (a measuring cell, not the install digest); factory_build.py::filename branches on `goos == "windows"` for `.exe` (pre-existing; `go env GOEXE` would read it from Go).

## 9. Trail

Read: forge/specs/recon/20261219-t-10521LOQ-release-package.md; forge/tools/factory_build.py; forge/factory-build.json; .github/workflows/release.yml; factory/START.md; factory/tools/install/install.go, tree.go, swap.go, state.go; forge/tools/install_smoke.py; forge/tests/test_install_smoke.py; forge/tests/test_factory_build.py; forge/COORDINATOR.md (Package changes, Release, Dispatch form); factory/RULES.md; forge/specs/reviews/20261219-t-10525LOQ-install-smoke-review.md; part3b C4-14 (Delivers); frame spec section 1 (layout, variety walk); forge/mechanisms.json rows factory_build.py, factory-build.json, release.yml, ci:factory-build, install_smoke.py, ci:install-smoke; forge/ci-jobs.json; forge/owner-words.yaml W-565PGG, W-656LOQ, W-657LOQ; .gitattributes; forge/tools/universality.py::source_files; measure/tools/arm.py::install_factory.
Grep: `func packageRoot|packageRoot\(` (factory/cmd/factory); `func installPackage` (project.go); `READER_ROOTS|RECORDS\s*=` (dispatch.py); `blind spot|readers-search` (critic.md); `factory_build` -i count; `factory-build\.json` -i count; `release\.yml` -i count; `install_smoke|install-smoke` -i count; `gitattributes` -i; `PACKAGE_PARTS|package parts|...` -i; `factory-build/1`; `RELEASE_REF` (pre-push); `bin` (.gitignore); `timeout|setup-go` (ci.yml); `timeout|runner` (ci.py); `START\.md|copytree` (forge/tools, measure/tools); `install|factory/bin|package` -i (arm.py); `factory:` (measure/free-path); `one expected|install_factory`; `arm\b|import arm` (forge/tests); `variety` and `^#|package|release` (frame spec); `C4-14` (part3b).
Glob: `factory/tools/install/*`; `factory/*`; `factory/*/`; `factory/bin/**/*`; `factory/{craft,data}/**/*`.
Not measured (no shell): CRLF on the Windows runner; CI time of six builds; the base sha; dispatch.py's own reader counts; the red-before runs (each node's builder runs and quotes them).

# Package assembler (L-393JGZ, recon gaps a and b) -- designer draft t-10537LOQ, revision r2 by t-10545LOQ

## Revision r2

Full rewrite (section 1 and all nodes touched). Review: forge/specs/reviews/20261219-t-10537LOQ-package-assembler-review.md (critic t-10540LOQ). The Lead's calls stand until the owner's word: F1 b, F2 a, F3 a, F4 a, F5 a, F6 a.
- finding 1 (digest.txt CRLF): fixed at N1 item 9 (stdout `newline="\n"`), N3 item 3 -> 3, 4
- finding 2 (test_ratchets.py red): fixed at N2 (owns it; item 6; DoD) -> 4, 5
- finding 3 (test_score.py fixture): fixed at N4 (owns it; exe under `bin/<t>/`; DoD) -> 4, 5
- finding 4 (impossible link success): fixed at N1 T1, T2, section 3 link row
- finding 5 (new file, missing-symbol red): fixed at N4 (no new file; behavioural red-before)
- finding 6 (`hasattr` pin): fixed at N2 T1, section 1 (a Grep in N2 DoD)
- finding 7 (`call` streams; T3): fixed at N1 item 11, T3
- finding 8 (copy errors; shape rows): fixed at N1 item 8, T2
- finding 9 (`cost`; artifact path): fixed at N3 items 4, 5
- finding 10 (doors; AR ids): fixed at sections 3, 1
- finding 11 (DoD parent): fixed at N1 DoD
- finding 12 (`--allow package`): fixed at F5, N4 item 5
- finding 13a (second digest parser): fixed at N4 items 1-2
- finding 13b (goos branches): fork F7, recommended (a), N1 item 12
- seam note (reader-count reason): fixed at section 5

Brief: recon `forge/specs/recon/20261219-t-10521LOQ-release-package.md` (4) gaps a, b; card L-393JGZ. Non-goals kept: publication (owner's word only), live probe (L-343JGZ), story flow (W-656LOQ), CI repository (L-392JGZ).
designer: this file, once accepted.
manifest-skip: none.

Nodes: N1 assembler (`factory_build.py package <out>`), N2 install smoke through N1, N3 release.yml compares whole packages, N4 the measuring arm installs the assembled package (F5 = a). Order N1 -> N2 -> N3 -> N4 (C7). Owns paths are under /home/user/Forge2-for-QAFactory/.

## 1. Frame

**One road.** `factory_build.py package <out>` builds the tree a person gets (parts of key `package` from `factory/`, plus `bin/<filename(target)>` per `targets` row by `build`) and prints the digest the tree's own host executable computes (`install --digest`, F2). install_smoke, release.yml and the arm reach the tree only through it; `install --digest` output has one parser, `parse_digest` (N2, N4).

**Variety walk** (frame spec forge/specs/20261125-forge2-light-factory-spec.md section 1):
- axis 1-7: variety: none -- a forge build tool; it reads no project, language, test command, source route, destination or stand.
- axis 8: held by table -- the person's system is a `targets` row of forge/factory-build.json; its file name and exec-bit need are keys of the row (F7 = a), never the system's name. A system with no row gets no executable and keeps START.md's agent-led path (C4-1). A BUILDING host with no row cannot run `install --digest`: exit 2 with its door, never a silent default.
- axis 9: variety: none -- no stop or question form.
- axis 10: held by key -- package text English: C1-2 (`forge/tools/universality.py`) scans `factory/`, the new `factory/.gitattributes` included.
- axis 11-13: variety: none -- no grouping, craft order or onboarding touched.
- narrows: none.

**Invariants touched** (frame spec section 1, factory/RULES.md):
- Frame layout: "The SHIPPED FACTORY is `factory/` only" -- kept: every part lies under `factory/`; the package is a subset (no Go source, tests, `go.mod`, `RULES.md`: "for whoever changes the factory (not for the factory's own roles)"). Change check (N1): the list names only paths under `factory/`; T2 refuses `../x`.
- C4-14 (part3b): "a package = a folder holding `START.md` and `bin/`" -- kept by install's own `packageShape` (one carrier). C4-14 says a tree row carries the exec bit; tree.go::treeEntry drops it: the assembler follows the code by running it; the stale text is a record (section 8).
- COORDINATOR Release: "a release copy equals the package with deletions mirrored; the release fingerprint is checked last" -- kept: built fresh into a folder that must not exist, digest taken after the last byte, before the rename into `<out>`. Change check: N1 T1 (a deleted page is absent next time; an existing `<out>` is refused untouched).
- RULES One action, one way, everywhere ("A fact with a reader function is read only through it"): one package-list reader (`package_parts`); one digest computer (install); one `install --digest` parser (`parse_digest`, moved from install_smoke, read by arm.py too). Change check (N2, N4 DoD): Grep `PACKAGE_PARTS|def parse_digest|splitlines\(\)\[-1\]` over forge/tools and measure/tools -> only `factory_build.py::parse_digest`.
- RULES Writing factory code ("no factory file carries a control byte"): `factory/.gitattributes` holds two plain lines. Change check: N1 DoD runs universality.py.
- RULES Changing the factory: N1 writes `factory/` (one dotfile); its report carries the RULES pass by heading (COORDINATOR Package changes).
- AR-9 (a refusal names the expectation and a door): every exit-1 row of section 3 names a door. AR-27/AR-28 (an unknown never passes): no Go, wrong Go, a host with no row, a bad list -> exit 2, never 0.

**Direction of error.** `install --digest` moves from operator advice (START.md step 1) to the source of the digest a person approves. A wrong assembler digest cannot make install accept another tree: install.go::Run recomputes the tree from the bytes it copies and swap.go::stageCopy refuses a mismatch. Every assembler error fails toward a refusal (a false "digest differs"), never a false acceptance. Adversarial inputs: every row of the section 3 table (N1 T2), FACTORY_STORY in the caller's env (T1) and a non-ASCII `<out>` with a space (T1).

**Owner and class of each check added** (data = code, judgment = a role, intent = the person):
| check | owner | class |
|---|---|---|
| `<out>` must not exist | data | safety (no overwrite; deletions mirrored) |
| `<out>` outside the repository | data | safety (repo and `factory/bin` untouched) |
| each listed part present | data | presence |
| package list shape | data | shape |
| host has a target row | data | presence |
| digest = the tree's own `install --digest` output | data | xref |
| package files LF on every checkout (N1 T3) | data | xref |
| two builders give byte-equal packages and digests (N3) | data | xref |
| the arm runs the card's target executable of the installed package (N4) | data | xref |
| which bytes ship (F1), what ships (F4), what is measured (F5) | intent (owner) | judgment -> forks |

**Factory node answers** (only N1 writes `factory/`):
- project differs: `<work_root>/factory/.gitattributes` -- n/a -- package-internal; a project tracking `<work_root>/factory/` in its own git gets LF inside that subtree only; a `work_root` moved by key (C3-6) carries the file under it.
- free agent: no -- an agent outside any flow gets the same package bytes on every system; no step, text or tool is added to any route.

## 2. Facts

- Lead: "Binary on disk: factory/bin/linux-amd64/factory only (Glob)." Re-measured (Glob `factory/bin/**/*`, control `factory/*`). `factory/bin/` is git-ignored (.gitignore).
- .gitattributes has eol rules for `factory/**/*.go`, testdata, `factory/data/**/*.yaml`, `factory/go.mod`, `forge/factory-build.json`, `factory/bin/** binary`; none for START.md or `factory/craft/**` (Read). Critic t-10540LOQ: `git check-attr eol text` -> START.md, a craft page `unspecified`; `git ls-files --eol -- factory` -> 0 `i/crlf`.
- CRLF from a Windows checkout and from CPython's Windows text stdout (critic F1): estimate, not verified -- N1 T3 and N3's Windows leg measure them.
- Tree digest: sha256 over sorted `<slash path> <file sha256>\n` rows, regular files only, no exec bit, root `.git` skipped; tree.go::node: "symbolic links and special files are refused" (Read tree.go; Grep `symbolic`).
- packageRoot: two folders above the executable when the folder above is `bin`, else `.` (main.go::packageRoot): `<pkg>/bin/<t>/factory install --digest` digests `<pkg>` from any cwd.
- `install` refuses inside a launch: project.go::installPackage -> `local.InLaunch()`; install.go::Run -> `local.FreeTicket()` (Read; critic confirmed).
- arm.py::install_factory reads the digest by "last nonblank line" and refuses unless one executable lies under the installed `bin/`; cards point `factory:` at `<repo>/factory/bin/linux-amd64/factory` (Read; Grep measure/free-path `factory:`).
- test_score.py prepare world: card `factory: <tmp>/factory`; FAKE prints `noise`, `DIGEST1` and installs only `bin/linux-amd64/factory`; a launch test asserts `FACTORY_TRUST_SHA256 == "DIGEST1"` (Read; Grep).
- test_ratchets.py::test_ci_real_list_local_false_set pins the local-false id set and the runner list `[("go-windows", "windows-latest")]`; go-windows is the last ci-jobs.json row of the three install-smoke, factory-build, go-windows (Read; Grep).
- arm.py imports stdlib only (Grep `sys\.path|^import|^from|forge`); factory_build.py::is_release loads a file by path; measure/tools holds price.py, arm.py, seeded.py, chat_gateway.py (Glob).
- Six cross-builds per package raise install-smoke CI time: estimate, not verified (`gh run view <id>`).

## 3. The assembler contract (N1)

`python -B forge/tools/factory_build.py package <out>`. Exit 0: stdout the 64-hex digest and one LF on every system; progress (`<filename>: built`) and refusals on stderr. Exit 1: `refused: <what>; door: <act>`, `<out>` not created, no `.<name>.incoming-*` left. Exit 2: `cannot judge: ...` (no or wrong Go, host with no row, bad list, bad arguments).

| edge | behavior (T2 row unless marked T1) | protects |
|---|---|---|
| `<out>` exists (file, dir, empty dir, link) | 1, `door: name a folder that does not exist`; `<out>` byte-identical (T1) | deletions mirrored |
| `<out>` resolves inside the repository root | 1, `door: name a folder outside <root>` | repo and `factory/bin` untouched |
| parent of `<out>` missing | 1, `door: create <parent>` | no silent mkdir |
| `<out>` relative, with a space and non-ASCII | resolved against cwd; works (T1) | battery |
| listed part missing in `factory/` | 1 naming `factory/<part>`, `door: restore it or drop its row from forge/factory-build.json package` | presence |
| key `package` missing, not a list, empty, a duplicate, an entry with `/` or a backslash, `.`, `..`, `.git`, `bin` | 2 `cannot judge: forge/factory-build.json package ...` | shape; `bin` is built |
| a symlink inside a part | copied as a link (never followed); the stage's `install --digest` refuses it (tree.go::node) -> 1 with its stderr, `door: replace the link in factory/<part> by a file`; `<out>` absent | one carrier of the link rule |
| a FIFO or unreadable file in a part | `shutil.Error`/`OSError` -> 1 naming the path, `door: remove or repair <path>` | safety |
| Go missing or not the go.mod toolchain | 2, `cannot build here: install the Go toolchain of factory/go.mod` | reproducible bytes |
| host `go env GOHOSTOS GOHOSTARCH` not a target row | 2, `door: run on a host with a row in forge/factory-build.json` | axis 8 |
| a target build fails or writes nothing | 1 `build failed: <filename>`, `door: fix the build error above, then rerun` | freshness |
| `install --digest` exits nonzero or prints not one 64-hex line | 1 with the first 300 chars of its output, `door: fix what install names above, then rerun` | xref |
| FACTORY_* in the caller's env | dropped for the digest run (`factory_env`); exit 0 (T1) | install refuses in a launch |
| a cut (Ctrl-C, kill) mid-run | `.<name>.incoming-*` may stay; never read; `<out>` absent; the person removes it | no half package |
| two runs racing for one `<out>` | the second rename fails -> 1, `door: name a folder that does not exist` | no merge of two trees |

Artifacts: `<out>` (exit 0 only); transiently `<parent>/.<name>.incoming-<random>` (removed but on a hard kill). None in the repository.

## 4. Nodes

### N1 -- the assembler in factory_build.py

- owns: forge/tools/factory_build.py; forge/tests/test_factory_build.py; forge/factory-build.json (key `package`; `suffix`/`exec_bit` of target rows); factory/.gitattributes (new); forge/mechanisms.json rows `forge/tools/factory_build.py`, `forge/factory-build.json`.
- given: this draft; factory/RULES.md; frame spec section 1; install.go, tree.go; main.go::packageRoot; install_smoke.py.
- non-goals: `build`, `host`, `check` text and exit codes unchanged (their stdout becomes LF on Windows, item 9); `package` writes nothing under the repository; no Python digest.
- estimate: factory 2 lines; forge code about 85.
- Items:
  1. forge/factory-build.json: `"package": ["START.md", "craft", "data", ".gitattributes"]`; `schema` stays `factory-build/1` (Grep: no code reader).
  2. `factory/.gitattributes`, two lines: `* text=auto eol=lf`, `bin/** binary`. Run `git ls-files --eol -- factory`; renormalize any `i/crlf` in the same commit; state the count.
  3. `class PackageRefused(Exception)`: `__init__(self, code, text)`; `code` 1 (refused) or 2 (cannot judge).
  4. `factory_env()`: `os.environ` less every `FACTORY_*` key.
  5. `parse_digest(text)`: moved verbatim from install_smoke.py.
  6. `package_parts(cfg)`: the shape row of section 3; raises `PackageRefused(2, ...)`.
  7. `build_all(action, cfg, digest, files, bins=None, say=print)`: with `bins`, targets go to `bins / filename(target)`; `say` gets each progress line; defaults keep `build`/`check` output byte-identical.
  8. `package(cfg, out)` -> digest, in order: `package_parts`; `out = Path(os.path.abspath(out))`; refuse `os.path.lexists(out)`, a missing parent, `os.path.realpath(out.parent)` inside `ROOT`; `toolchain()` (-> 2); `host_target()` not in targets -> 2; `stage = Path(tempfile.mkdtemp(prefix="." + out.name + ".incoming-", dir=out.parent))`; in `try/finally` (rmtree the stage if it exists): `copy_parts(parts, stage)` (dirs `copytree(..., symlinks=True)`, files `copy2(..., follow_symlinks=False)`; missing -> 1; `shutil.Error`/`OSError` -> `PackageRefused(1, ...)` naming the path, never the outer `cannot judge`); `build_all("build", cfg, source_hash(), {}, bins=stage / "bin", say=<stderr, flush>)` nonzero -> 1; `run([str(stage / "bin" / filename(host)), "install", "--digest"], cwd=stage, env=factory_env())` (errors -> 1 with `detail`); `parse_digest` (ValueError -> 1); `os.rename(stage, out)` (OSError -> 1). Under 40 lines.
  9. `main()`: `package <out>` (three argv items) dispatched before its own `toolchain()`; success `print(digest)`, 0; `PackageRefused` -> `refused: `/`cannot judge: ` + text on stderr, exit `code`. Usage `usage: factory_build.py build|host|check | package <out>`. The `__main__` block first calls `sys.stdout.reconfigure(newline="\n")` (one stdout byte form on every system; the entry only, so the harness's StringIO is untouched).
  10. mechanisms.json: `forge/tools/factory_build.py` `protects` adds "and the installable package tree with its install digest", `detector` the new tests; `forge/factory-build.json` `protects` adds "and the package part list".
  11. Harness `BuildStory.call(self, action, env=None)`: `action` may be a list (`["package", out]`), argv `["factory_build.py", *action]`; stdout and stderr in two StringIO; result `out`, `err`, `stdout = out + err` (the field existing tests read).
  12. F7 = a: `windows-*` target rows gain `"suffix": ".exe", "exec_bit": false`; `filename` reads `target.get("suffix", "")`; `compare` checks 100755 only when `target.get("exec_bit", True)`; no `goos == "windows"` left (Grep). Fixture target rows take the same keys.
- test: strongest first, test_factory_build.py; FIXTURE_GO's binary answers `install --digest` with `"a" * 64` when cwd holds START.md, no symlink and FACTORY_STORY is unset, else exit 3, also on FIXTURE_DIGEST_FAIL; backslashes written with Edit:
  - T1 `BuildStory.test_package_story`: fixture factory/ with START.md, craft/a.md, craft/b.md, data/x.yaml, .gitattributes, RULES.md, cmd/; FACTORY_STORY=1; out `<tmp>/out dir ä/pkg`. Exit 0; `out` == `"a" * 64 + "\n"`; files == START.md, craft/a.md, craft/b.md, data/x.yaml, .gitattributes, bin/linux-amd64/factory; `ROOT/factory/bin` absent; no `.pkg.incoming-*`. Delete craft/a.md, package to `<tmp>/pkg2` -> no craft/a.md. Package to the first out again -> 1, `exists` in `err`, out/START.md sha256 unchanged.
  - T2 `BuildStory.test_package_refusals` (subTests, one table; each refusal asserts out absent, no incoming dir): `data` missing -> 1 names `factory/data`; out inside the fixture root -> 1; parent missing -> 1; craft/link symlink -> 1, `door:` in `err`; FIXTURE_NO_OUTPUT=1 -> 1; FIXTURE_DIGEST_FAIL=1 -> 1; a FIFO in data (skipped without `os.mkfifo`) -> 1 naming it; targets `[windows-amd64]` only -> 2; FIXTURE_GO_VERSION=go1.27.0 -> 2; list `[]`, `["bin"]`, `["."]`, `[".."]`, `[".git"]`, `["../x"]`, `["a/b"]`, `["a\\b"]`, `["data", "data"]`, `"data"`, key absent -> 2; argv `package` alone -> 2.
  - T3 `test_package_text_is_lf` (real repository): `git ls-files -z` over the real parts, then ONE `git check-attr --stdin -z eol text`; every path `eol: lf` or `text: unset`.
  - T4 `test_windows_names_from_row_keys`: a windows row with `suffix` -> `factory.exe`, without -> `factory`; `check` on a fixture release commit with a windows row `exec_bit: false`, mode 100644 -> `same`.
  - Existing tests green.
- red-before: base, `python -B -m pytest forge/tests/test_factory_build.py -q -p no:cacheprovider -k "package or windows_names"`: T1 exit 2 usage; T2 its first exit-1 row; T3 `factory/START.md` `eol: unspecified`; T4 the row without `suffix` gives `.exe`. Run before the first edit, tail quoted.
- DoD: `python -B -m pytest forge/tests/test_factory_build.py -q -p no:cacheprovider`, `python -B forge/tools/universality.py`, `python -B forge/tools/size_ratchet.py` green; 0 `i/crlf` under factory; `mkdir -p <scratchpad>/t-<task>-1`, then `python -B forge/tools/factory_build.py package <scratchpad>/t-<task>-1/pkg` with digest line and stderr tail quoted (or its `cannot build here` line); RULES pass by heading.

### N2 -- install smoke stages through the assembler

- owns: forge/tools/install_smoke.py; forge/tests/test_install_smoke.py; forge/ci-jobs.json (one new row); forge/tests/test_ratchets.py (test_ci_real_list_local_false_set); forge/mechanisms.json rows `forge/tools/install_smoke.py`, `ci:install-smoke`, new `ci:install-smoke-windows`.
- given: this draft; N1's factory_build.py; install_smoke.py; test_install_smoke.py; forge/tools/ci.py (row keys, `runner`, `check`).
- non-goals: the smoke's steps, names and output lines stay; no change to factory/.
- estimate: forge code -15 net; tests about 25.
- Items:
  1. Delete `PACKAGE_PARTS`, the copy loop, the `fb.build` call and `parse_digest`; call `fb.parse_digest`.
  2. `clean_env` starts from `fb.factory_env()`.
  3. `smoke(binary, version, package, project, say, runner=exec_, expect=None)`: `expect` set and differing -> `Failed("digest", "install --digest printed <d>, the assembler printed <expect>")`.
  4. `main`: `target = fb.host_target()` (no Go -> 2); `digest = fb.package(cfg, package)`, `package = Path(tmp, "package")` (not created); `fb.PackageRefused` -> `FAIL package: <text>`, return `exc.code`; `binary = package / "bin" / fb.filename(target)`; `smoke(..., print, exec_, expect=digest)`, `exec_` passed explicitly.
  5. Docstring: the package is built by `factory_build.py package`; the Go cache note stays.
  6. mechanisms.json `forge/tools/install_smoke.py` `cost` -> "six cross-builds through factory_build.package, a package copy and four process runs; CI time not measured (estimate)", `detector` the new tests. ci-jobs.json: `{"id": "install-smoke-windows", "command": "python -B forge/tools/install_smoke.py", "card": "C1-8", "state": "built", "local": false, "runner": "windows-latest"}` right after `go-windows`, and its seven-key mechanisms row. test_ratchets.py: the set gains `"install-smoke-windows"`; the runner list becomes `[("go-windows", "windows-latest"), ("install-smoke-windows", "windows-latest")]`.
- test: strongest first, test_install_smoke.py:
  - T1 `test_main_stages_through_the_assembler`: `s.fb.package` faked (asserts `out` absent, creates `out/START.md`, `out/bin/linux-amd64/factory`, records the call, returns DIGEST); `s.fb.host_target` -> linux/amd64; `s.fb.source_hash` -> "x"; `s.exec_` -> the GOOD runner. `s.main() == 0`, one call, stdout ends `install smoke green`. Row two: the fake raises `fb.PackageRefused(2, "no row")` -> 2, `FAIL package`.
  - T2 a row of `test_failure_names_the_step`: `expect="cd" * 32`, GOOD table -> step `digest`.
  - T3 existing rows green; test_ci_real_list_local_false_set green with the new row.
- red-before: on N1's head, `python -B -m pytest forge/tests/test_install_smoke.py -q -p no:cacheprovider`: T1 fails (base `main` calls `fb.build`), T2 TypeError (`expect`). After the ci-jobs row, before the test_ratchets edit, `-k ci_real_list` fails on the id set. Both quoted.
- DoD: `python -B -m pytest forge/tests/test_install_smoke.py -q -p no:cacheprovider`, `python -B -m pytest forge/tests/test_ratchets.py -q -p no:cacheprovider -k ci_real_list`, `python -B forge/tools/ci.py check`, `python -B forge/tools/size_ratchet.py` green; Grep `PACKAGE_PARTS|def parse_digest` over forge/tools -> factory_build.py only (control: the same Grep on N1's head finds install_smoke.py). The CI runs are the Lead's.

### N3 -- release.yml builds and compares whole packages

- owns: .github/workflows/release.yml; forge/tools/factory_build.py::build_all (the `door:` string only, after N1); forge/mechanisms.json row `.github/workflows/release.yml`.
- given: this draft; release.yml; N1's factory_build.py; W-565PGG (workflow artifacts are no release).
- non-goals: no publication or push to a release repository (L-392JGZ); `check` and its ci-jobs row unchanged.
- estimate: about 15 workflow lines.
- Items:
  1. `on.pull_request.paths`: `'factory/**'` replaces `'factory/**/*.go'` and `'factory/go.mod'`; add `'.gitattributes'`; keep the other three.
  2. job `build`: one bash step (`shell: bash`, both runners): `mkdir -p "$RUNNER_TEMP/release"`; `python -B forge/tools/factory_build.py package "$RUNNER_TEMP/release/package" > "$RUNNER_TEMP/release/digest.txt"`. Upload `${{ runner.temp }}/release/` as `build-${{ matrix.os }}` (retention 1 day, `if-no-files-found: error`).
  3. job `compare`: `test -s build-ubuntu-latest/digest.txt`; `diff -qr build-ubuntu-latest build-windows-latest` (byte-exact; N1 item 9 makes both digest.txt LF); the sha256 list, its positive control and the check as now; `cat build-ubuntu-latest/digest.txt`. On `workflow_dispatch` upload `build-ubuntu-latest/` as `factory-package`.
  4. build_all door: `door: rebuild with the release job and commit package/bin/ of its factory-package artifact as factory/bin/ (Go toolchain of factory/go.mod)`.
  5. mechanisms.json row: `protects` -> "reproducible packages (every part and every target binary) and one install digest across both builder systems"; `cost` -> "two legs of six cross-builds and a package copy per pull request touching factory/**, .gitattributes or the other listed paths, or manual dispatch; job seconds not measured"; `skip` names `factory-package` on manual dispatch.
- test: the PR's release.yml run or `gh workflow run release.yml --ref w/<task>` by the Lead (the wait is the Lead's): both legs green, `compare` green, both `digest.txt` byte-equal; the positive control still fails on its changed byte.
- red-before: on N2's head the artifacts hold no `digest.txt`, so `test -s` fails; without N1 items 2 and 9 the Windows craft pages and digest.txt are CRLF and `diff -qr` names them (estimate; the first run shows it).
- DoD: `python -B forge/tools/size_ratchet.py` green; the run id and compare tail quoted by the Lead.

### N4 -- the measuring arm installs the assembled package (F5 = a)

- owns: measure/tools/arm.py (`install_factory`, new `installed_exe`, the digest parse); forge/tests/test_score.py (FAKE, `world`'s exe, the `DIGEST1` assert, new prepare rows). The COORDINATOR line: the Lead (item 5).
- given: this draft; arm.py; test_score.py prepare world; N1's `parse_digest`; one card, e.g. measure/free-path/onboard/card.yaml.
- non-goals: `tree_sha` and every fingerprint field but `package` unchanged; measuring records untouched.
- estimate: arm.py about 20 lines; tests about 30.
- Items:
  1. arm.py loads `parse_digest` from `<repo>/forge/tools/factory_build.py` by file path (`importlib.util.spec_from_file_location`, the road of factory_build.py::is_release), never by `sys.path` (C9).
  2. `install_factory`: `digest = parse_digest(out)` on `code == 0`; ValueError or nonzero -> `Refuse("factory install --digest gave no digest: <reason>")`.
  3. `installed_exe(exe, work)`: `p = Path(os.path.abspath(exe))`; `p.parent.parent.name != "bin"` -> `Refuse("card factory: is not <package>/bin/<os>-<arch>/factory")`; returns `Path(work, PKG, "factory", "bin", p.parent.name, p.name)`; not a file -> `Refuse("installed package lacks bin/<t>/<name>")`.
  4. `install_factory`: the `bins` list and its "one expected" refusal go; each `bins[0]` becomes `installed_exe(exe, work)`.
  5. COORDINATOR Measuring runs (the Lead's edit): "starts on a fresh package: `python -B forge/tools/factory_build.py package <run dir>/package` (exit 2: the run does not start); the card's `factory:` names `<run dir>/package/bin/<os>-<arch>/factory`; its digest line stands in the hand-back (C1-8). A compare across this change needs `arm.py compare --allow package`."
- test: strongest first, test_score.py prepare world, door `prepare`:
  - fixture: `world`'s exe moves to `tmp_path/pkg/bin/linux-amd64/factory`; FAKE's `install --digest` prints `D = "d" * 64` (a `noise` line first when FAKE_DIGEST_NOISE is set); `install --project` copies `$0` to each relative path of `$FAKE_BINS` (default `linux-amd64/factory`); the `DIGEST1` assert reads `D`.
  - T1 `test_prepare_installs_the_card_target_of_a_six_target_package` (one table): FAKE_BINS = six targets (`windows-*/factory.exe`) -> 0, `free+factory` prepared; FAKE_BINS = `windows-amd64/factory.exe` -> 2, `installed package lacks bin/linux-amd64/factory`; card `factory: <tmp>/flat/factory` -> 2, `is not <package>/bin/<os>-<arch>/factory`; FAKE_DIGEST_NOISE=1 -> 2, `gave no digest`. Each refusal leaves no `copies/r1/free+factory`.
  - T2 the existing prepare and launch rows green with the moved exe.
- red-before: after the test edit, base arm.py, `python -B -m pytest forge/tests/test_score.py -q -p no:cacheprovider -k six_target`: the six row exits 2 "installed package holds 6 factory executables, one expected"; the noise row exits 0 (last-line rule). Quoted.
- DoD: `python -B -m pytest forge/tests/test_score.py -q -p no:cacheprovider` and `python -B -m pytest forge/tests/test_arm_prepare.py -q -p no:cacheprovider` green; Grep `splitlines\(\)\[-1\]` in arm.py -> no digest read.

## 5. Readers

Search: Grep (ripgrep), -i, over `forge/tools/dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less `RECORDS` (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`). `dispatch.py context --all --owns <six files>` (critic run: 17, 9, 6) drops files in its own owns; the counts below take every reader but the file itself; both hold.

- `factory_build`: 19 besides itself: release.yml -- N3; factory/cmd/factory/version.go (comment "Set by factory_build.py through -ldflags -X") -- unchanged; COORDINATOR.md (Measuring runs) -- the Lead's line (N4 item 5); ci-jobs.json (`check` row) -- unchanged; mechanisms.json (3 rows) -- N1, N3; test_factory_build.py -- N1; install_smoke.py -- N2; forge/archive/* (12: 20261208-go-followups-cards-draft, -go-followups-draft, -onboarding-extras-draft, -sd1-secret-decoded-draft, 20261215-pr101-piece2-integration-node, reviews/20261208-architect-queue, -go-followups-rereview, -ins1-install-entry-rereview, -onboarding-extras-review, 20261209-clean-spec-digests, -t-9978JGZ-old-specs-status, spec-history/20261125-...-part2) -- unchanged. New reader: measure/tools/arm.py (N4, by path).
- `factory-build.json`: 11 besides itself: .gitattributes (its eol line) -- unchanged; release.yml (paths) -- stays (N3); mechanisms.json -- N1; test_budgets.py (fixtures `{"out": ...}`, a copy for universality) -- unchanged, `out` only; test_factory_build.py -- N1; factory_build.py -- N1; universality.py::source_files (`out` only) -- unchanged; forge/archive/* (5) -- unchanged. Transitive: install_smoke.py through `fb.CONFIG` -- N2. Keys `suffix`/`exec_bit`: read by `filename`/`compare` only (Grep `filename\(|goos.{0,6}windows`, forge/tools, tests, hooks, measure/tools: factory_build.py, install_smoke.py).
- `release.yml`: 6 besides itself: mechanisms.json (its row; the factory-build.json row's `skip` still true) -- N3; size_ratchet.py::MECH -- unchanged, the row exists; forge/archive/* (4) -- unchanged.
- `install_smoke|install-smoke`: 5 besides itself: ci-jobs.json -- N2; mechanisms.json (2 rows) -- N2; test_install_smoke.py (`from forge.tools import install_smoke`, missed by dispatch.py) -- N2; test_ratchets.py::test_ci_real_list_local_false_set -- N2 (missed in r1, review F2).
- `ci-jobs` (over forge/tools, forge/tests, forge/hooks, factory, .claude, measure/tools, .github, CLAUDE.md, AGENTS.md, forge/*.md, forge/*.json): 14 files: test_ratchets.py -- N2; mechanisms.json -- N2; ci.py (keys, `runner`, `check`) -- unchanged, the row fits; ci.yml (matrix from `ci.py matrix`) -- unchanged, gains one Windows leg (setup as for go-windows: estimate, the CI run shows it); size_ratchet.py (a mechanisms row per ci row) -- unchanged, N2 adds it; dispatch.py (built local jobs missing from a DoD) -- unchanged, the row is local false; crap_ratchet.py (its own row) -- unchanged; test_hooks.py, test_dispatch_paths.py, test_budgets.py (own fixtures) -- unchanged; COORDINATOR.md, calibration.md, TESTING.md, CLAUDE.md (prose) -- unchanged.
- `mechanisms.json` (over forge/tools, forge/tests, forge/hooks, factory, .claude, measure/tools, .github): 4: size_ratchet.py (seven keys a row) -- unchanged, rows keep them; test_budgets.py (fixtures) -- unchanged; factory/RULES.md, .claude/agents/builder.md (prose) -- unchanged.
- `gitattributes` (scope of the `ci-jobs` line): 1: test_worklist.py copies the root file into a fixture -- unchanged (root file untouched). Git reads every attributes file: the intended change.
- `factory/.gitattributes` (new): git; universality.py (two ASCII lines); install and `install --digest` (a package file); go_checks.py copytree of `factory/` -- unchanged.
- `measure/tools/arm.py`: importers in forge/tests (Grep `arm\b|import arm`: 6, test_arm_prepare.py and fixtures/refusing_arm.py among them) -- unchanged API; test_score.py (reaches `install_factory`; Grep `install_factory|free+factory|host_adapter` over forge/tests: test_score.py only) -- N4.
- test_ratchets.py, test_score.py (changed tests): pytest only -- unchanged.

Blind spots (critic.md, Review form and plan gate):
- transitive readers: install_smoke imports factory_build (N2); arm.py loads it by path (N4); cards name `factory/bin/<t>/factory` built by `host` (unchanged; N4 item 5 moves new runs).
- a built path or name: `bin/<filename(target)>` built by `filename()` everywhere; `<out>` from the argument; the `.<name>.incoming-` prefix is read by nobody.
- a pinned VALUE the plan changes: `PACKAGE_PARTS` (Grep -> code: install_smoke.py only); the `build_all` door (Grep `rebuild by the release job` -> factory_build.py only); the local-false set and runner list (test_ratchets.py, N2); `DIGEST1` (test_score.py, N4); the windows exe suffix (F7: Grep `factory\.exe` in forge/tests, the N1 builder confirms no pin of the goos branch). Positive control: the same Grep shape found `PACKAGE_PARTS` and `DIGEST1`.
- a short stem: `package` is a common word and owes nothing.
- prose out of scope: forge/FACTORY.md section 12 -- still true; factory/START.md step 1 -- unchanged, the layout matches; C4-14 exec-bit text -- stale, record.
- stale base: critic measured base 5be83157 behind origin/main e0075255, none of the spec's files touched between; each builder reads `git merge-base` at dispatch.

## 6. Forks (questions to the Lead; F1-F6 carry the Lead's call until the owner's word)

- F1 Where the six-target binaries come from. (a) CI artifacts: `--bin <dir>` takes the downloaded `factory-bin`, checks the target set, copies -- no Go locally, but a second input road whose freshness only the host binary can show; (b) local cross-build: every row through `factory_build.py::build` with the go.mod toolchain, CI runs the same command (N3), so a CI artifact IS an assembler output -- costs the pinned Go locally and six builds per package; (c) tracked `factory/bin` of a release commit -- only on release refs (gitignored elsewhere). Recommended and called: (b).
- F2 Who computes the digest. (a) the tree's own host executable (`install --digest`), one carrier; a host with no row exits 2; (b) a Python mirror of tree.go -- any host, but a second carrier of a rule that drifted once (exec bit). Recommended and called: (a).
- F3 Windows install smoke (critic t-10529LOQ G1). (a) N2 adds `install-smoke-windows` -- covers `factory.exe`, Windows install paths, CRLF on a real install; one Windows job per push (go-windows 77 s in run 49421485517 per mechanisms.json, as a scale) and two pinned lists in test_ratchets.py; (b) none -- the Windows install stays unproven. Recommended and called: (a).
- F4 Line ends of shipped text. A release copy is "a clone of the release repository" (C4-14 R3); a Windows clone with `core.autocrlf=true` writes CRLF into START.md and craft pages, the person's digest differs, install refuses. (a) ship `factory/.gitattributes` (`* text=auto eol=lf`, `bin/** binary`) as a part: fixes this repository's Windows checkout and every release clone; one `factory/` file and a renormalize check; (b) two root `.gitattributes` lines for this repository only, the release repository left to L-392JGZ; (c) nothing -- N3's compare goes red (estimate). Recommended and called: (a).
- F5 What a measuring run installs. Today `factory/` whole (Go source, tests, go.mod, RULES.md), refusing more than one executable. (a) N4: the assembled package; the Lead changes COORDINATOR Measuring runs; six builds per run start, and every `package` cell differs across the change, so `arm.py compare` across it needs `--allow package` (review F12); (b) keep measuring the source tree and state in COORDINATOR that it differs from the shipped one. Recommended and called: (a).
- F6 Release-ref binaries (`check`, `off_release`) versus the package. (a) keep both; N3 re-points the door at the package artifact; what the release repository receives is L-392JGZ's (publication: owner's word only); (b) retire tracked release binaries here. Recommended and called: (a).
- F7 (new, review F13b) How `filename` and `compare` know a Windows target (today `goos == "windows"` twice: the `.exe` name, the skipped exec-bit check). (a) data keys on target rows: `windows-*` carry `"suffix": ".exe", "exec_bit": false`, defaults `""`, `true`, read by key (AR-1); N1 item 12; costs a rebuild (CONFIG is in `source_hash`) and fixture rows; (b) `go env GOEXE` per target -- Go's own carrier, but a Go run per `filename` call (install_smoke and its tests need Go or a fake) and the exec-bit branch stays; (c) the owner's keep, quoted with its carrier. Recommended: (a); N1 runs on it unless the Lead answers otherwise.

## 7. Small choices closed

- C1 `package` is an action of factory_build.py (config, `build`, `toolchain` live there).
- C2 The part list is data: key `package`, one reader.
- C3 stdout: the digest only (RULES Contracts), LF by one entry-level `reconfigure`.
- C4 `<out>` must not exist, lies outside the repository, its parent exists.
- C5 Stage and rename; digest on the stage (rename-invariant).
- C6 `package()` calls `toolchain()`, pinning install_smoke too.
- C7 N1..N4 in sequence (shared files by row; N4 reads `parse_digest`).
- C8 release.yml triggers on `factory/**`, not a copy of the list.
- C9 arm.py loads factory_build.py by path, not `sys.path` (like-named modules).
- C10 The new ci-jobs row follows `go-windows` (runner list in file order).

## 8. Contradictions and analogs

- The brief's parts (START.md, craft, data, bin) ship CRLF from a Windows clone -> F4.
- COORDINATOR Measuring runs prescribes `host` and the arm installs `factory/` whole, against one road to the tree a person gets -> F5.
- C4-14 Delivers: the tree row carries the exec bit; tree.go::treeEntry drops it; code governs, the spec text is stale (record).
- Recon gap b names `off_release`; the assembler writes no tracked path, so it is unaffected.

Similar: arm.py::tree_sha fingerprints the whole installed folder, not the install digest -- no residual (review F13). Folded into nodes: arm.py's parser (N4), the goos branches (F7), the stdout line end (N1 item 9).

## 9. Trail

Read (r1): recon 20261219-t-10521LOQ-release-package.md; factory_build.py; factory-build.json; release.yml; factory/START.md; factory/tools/install/install.go, tree.go, swap.go, state.go; install_smoke.py; test_install_smoke.py; test_factory_build.py; COORDINATOR.md (Package changes, Release, Dispatch form); factory/RULES.md; reviews/20261219-t-10525LOQ-install-smoke-review.md; part3b C4-14; frame spec section 1; mechanisms.json rows factory_build.py, factory-build.json, release.yml, ci:factory-build, install_smoke.py, ci:install-smoke; ci-jobs.json; owner-words W-565PGG, W-656LOQ, W-657LOQ; .gitattributes; universality.py::source_files; arm.py::install_factory.
Read (r2): the r1 draft; review t-10540LOQ; factory_build.py whole; test_score.py prepare world; arm.py::install_factory.
Grep (r1): `func packageRoot|packageRoot\(`; `func installPackage`; `READER_ROOTS|RECORDS\s*=`; `blind spot|readers-search`; -i counts of `factory_build`, `factory-build\.json`, `release\.yml`, `install_smoke|install-smoke`, `gitattributes`; `PACKAGE_PARTS|package parts`; `factory-build/1`; `RELEASE_REF`; `bin` (.gitignore); `timeout|setup-go` (ci.yml); `timeout|runner` (ci.py); `START\.md|copytree`; `install|factory/bin|package` (arm.py); `factory:` (measure/free-path); `one expected|install_factory`; `arm\b|import arm`; `variety`, `^#|package|release` (frame spec); `C4-14`.
Grep (r2): `def test_ci_real_list_local_false_set` (test_ratchets.py); `factory|install|DIGEST|def test_|FAKE`, `def armrun|^import|sys.path|DIGEST1` (test_score.py); `def install_factory`, `sys\.path|^import|^from|forge` (arm.py); `forge[/\\.]tools` -i (measure: one run script, no tool); `def parse_digest|def clean_env|PACKAGE_PARTS` (install_smoke.py); `def call|class BuildStory|FIXTURE_GO|sys.argv|StringIO` (test_factory_build.py); `"id": "(go-windows|install-smoke|factory-build)"` (ci-jobs.json); `usage|argv|check` (ci.py); `filename\(|goos.{0,6}windows`; mechanisms.json release.yml row; `install.smoke|ci-jobs\.json` -i (forge/tests less test_install_smoke.py; control: the known test_ratchets hit); `AR-(9|27|28)`; `ci-jobs` -i; `mechanisms\.json` -i; `symbolic|Symlink` (tree.go); size `[\s\S]` count of this file.
Glob: `factory/tools/install/*`; `factory/*`; `factory/*/`; `factory/bin/**/*`; `factory/{craft,data}/**/*`; `measure/tools/*.py`.
Not measured (no shell): Windows CRLF (checkout, Python stdout); CI time of six builds; dispatch.py counts (critic's run quoted); red-before runs (builders quote them); whether ci.yml's Windows leg sets up the go.mod Go for install-smoke-windows.

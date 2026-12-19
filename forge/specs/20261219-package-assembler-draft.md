# Package assembler (L-393JGZ, recon gaps a and b) -- designer draft t-10537LOQ, r2 t-10545LOQ, r3 t-10583LOQ

Part file: N4 (the measuring arm) and fork F5 stand whole in forge/specs/20261219-package-assembler-n4-draft.md with their own frame lines, facts, edges, readers, forks and trail; this file keeps the frame, N1-N3 and the Revision lists.

## Revision r3

Full rewrite (section 1 touched). Re-review t-10547LOQ: forge/specs/reviews/20261219-t-10545LOQ-package-assembler-rereview.md. Ruling: forge/specs/reviews/20261219-architect-queue-2.md, L-393JGZ (plan stands; N4 to a part; no new node). Findings 1-13 stay closed.
- G1 (host dict fed to row-key readers) -> one `host_row(cfg)`: N1 items 8, 13, non-goals, T4; N2 item 4, T1; section 3 host rows; section 5.
- G2 (upload drops the `.gitattributes` dotfile) -> `include-hidden-files: true` on both uploads and a re-digest of the downloaded tree `cmp`ed with digest.txt: N3 items 2, 3, test, red-before.
- G3 (the arm installs a source tree) -> by code: the arm refuses, before any install, a package root holding a name outside `package_parts(cfg) + ["bin"]`; cards re-pointed at assembled packages: part file N4 items 3, 5, 6, T1, F8.
- G4 (`*action` splats a str) -> N1 item 11.
- G5 (two carriers of factory eol rules) -> C11 (keep recorded), section 5 `.gitattributes` lines.
- G6 (three exit-2 forms; shape row without door) -> section 3 (one form `cannot build here: <what>; door: <act>`), N1 items 3, 6, 8, 9, T2.
- G7 (mkdtemp OSError) -> section 3 row, N1 item 8, T2.
- G8 (fact "arm.py imports stdlib only") -> part file section 2.
- G9 (T1 `<out>` inside the fixture root) -> N1 T1 (second temporary folder).
- Re-review architecture note (F7 cited AR-1) -> F7, axis 8 drop the id.
- Class beyond the re-review: 14 cards carry `factory:` (five counted) -> part file item 6, F8; test_main_exit_codes fakes `host_target`, `build`, which N2's `main` no longer calls -> N2 T1; deleting `host_target` in N1 breaks install_smoke.py until N2 -> C12.

## Revision r2

Review t-10540LOQ (forge/specs/reviews/20261219-t-10537LOQ-package-assembler-review.md), findings 1-13 and the seam note: all closed, each place named in the re-review's verdict lines (3, 5, 12, 13a now in the part file). The Lead's calls stand until the owner's word: F1 b, F2 a, F3 a, F4 a, F5 a, F6 a.

Brief: recon `forge/specs/recon/20261219-t-10521LOQ-release-package.md` (4) gaps a, b; card L-393JGZ. Non-goals kept: publication (owner's word only), live probe (L-343JGZ), story flow (W-656LOQ), CI repository (L-392JGZ).
designer: this file and its part file, once accepted.
manifest-skip: none.

Nodes: N1 assembler (`factory_build.py package <out>`), N2 install smoke through N1, N3 release.yml compares whole packages, N4 the arm (part file). Order: C7. Owns paths are under /home/user/Forge2-for-QAFactory/.

## 1. Frame

**One road.** `factory_build.py package <out>` builds the tree a person gets (parts of key `package` from `factory/`, plus `bin/<filename(row)>` per `targets` row by `build`) and prints the digest the tree's own host executable computes (`install --digest`, F2). install_smoke, release.yml and the arm reach the tree only through it; the arm refuses any other tree by code (part file N4 item 3). `install --digest` output has one parser, `parse_digest` (N2, N4); the building host is found by one reader, `host_row(cfg)`, which returns the target row itself.

**Variety walk** (frame spec forge/specs/20261125-forge2-light-factory-spec.md section 1):
- axis 1-7: variety: none -- a forge build tool; it reads no project, language, test command, source route, destination or stand.
- axis 8: held by table -- the person's system is a `targets` row of forge/factory-build.json; its file name and exec-bit need are keys of the row (F7 = a), never the system's name. A system with no row gets no executable and keeps START.md's agent-led path (C4-1). A BUILDING host is matched to its row by `host_row`; a host with no row cannot run `install --digest`: exit 2 with its door, never a silent default.
- axis 9: variety: none -- no stop or question form.
- axis 10: held by key -- package text English: C1-2 (`forge/tools/universality.py`) scans `factory/`, the new `factory/.gitattributes` included.
- axis 11-13: variety: none -- no grouping, craft order or onboarding touched.
- narrows: none.

**Invariants touched** (frame spec section 1, factory/RULES.md):
- Frame layout: "The SHIPPED FACTORY is `factory/` only" -- kept: every part lies under `factory/`; the package is a subset (no Go source, tests, `go.mod`, `RULES.md`: "for whoever changes the factory (not for the factory's own roles)"). Change check (N1): the list names only paths under `factory/`; T2 refuses `../x`.
- C4-14 (part3b): "a package = a folder holding `START.md` and `bin/`" -- kept by install's own `packageShape` (one carrier). C4-14 says a tree row carries the exec bit; tree.go::treeEntry drops it: the assembler follows the code by running it; the stale text is a record (section 8).
- COORDINATOR Release: "a release copy equals the package with deletions mirrored; the release fingerprint is checked last" -- kept: built fresh into a folder that must not exist, digest taken after the last byte, before the rename into `<out>`; the release artifact is re-digested after download (N3). Change check: N1 T1 (a deleted page is absent next time; an existing `<out>` is refused untouched); N3's `cmp`.
- RULES One action, one way, everywhere ("A fact with a reader function is read only through it"): one package-list reader (`package_parts`); one digest computer (install); one `install --digest` parser (`parse_digest`); one host-row reader (`host_row`). Change check (N2, N4 DoD): Grep `PACKAGE_PARTS|def parse_digest|splitlines\(\)\[-1\]` over forge/tools and measure/tools -> only `factory_build.py::parse_digest`; Grep `host_target` over forge/tools and forge/tests -> factory_build.py only.
- RULES Writing factory code ("no factory file carries a control byte"): `factory/.gitattributes` holds two plain lines. Change check: N1 DoD runs universality.py.
- RULES Changing the factory: N1 writes `factory/` (one dotfile); its report carries the RULES pass by heading (COORDINATOR Package changes).
- AR-9 (a refusal names the expectation and a door): every exit-1 and exit-2 row of section 3 names a door. AR-27/AR-28 (an unknown never passes): no Go, wrong Go, a host with no row, a bad list -> exit 2, never 0.

**Direction of error.** `install --digest` moves from operator advice (START.md step 1) to the source of the digest a person approves. A wrong assembler digest cannot make install accept another tree: install.go::Run recomputes the tree from the bytes it copies and swap.go::stageCopy refuses a mismatch. Every assembler error fails toward a refusal (a false "digest differs", a false exit 2), never a false acceptance. Adversarial inputs: the section 3 rows (T2), FACTORY_STORY in the env and a non-ASCII `<out>` with a space (T1), a Windows host and a host with no row (T4).

**Owner and class of each check added** (data = code, judgment = a role, intent = the person):
| check | owner | class |
|---|---|---|
| `<out>` absent; outside the repository | data | safety |
| each listed part present; host has a row (`host_row`) | data | presence |
| package list shape | data | shape |
| digest = the tree's own `install --digest`; LF files (T3); two builders byte-equal, artifact re-digests (N3) | data | xref |
| the arm's card names an assembled package (part file) | data | safety, xref |
| which bytes ship (F1), what ships (F4), what is measured (F5) | intent (owner) | judgment -> forks |

**Factory node answers** (only N1 writes `factory/`):
- project differs: `<work_root>/factory/.gitattributes` -- n/a -- package-internal; a project tracking `<work_root>/factory/` in its own git gets LF inside that subtree only; a `work_root` moved by key (C3-6) carries the file under it.
- free agent: no -- an agent outside any flow gets the same package bytes on every system; no step, text or tool is added to any route.

## 2. Facts

- Lead: "Binary on disk: factory/bin/linux-amd64/factory only (Glob)." Re-measured (Glob `factory/bin/**/*`, control `factory/*`). `factory/bin/` is git-ignored (.gitignore).
- Root .gitattributes holds eight `factory/` rows (`bin/** binary`; seven `text eol=lf`: `*.go`, four testdata, `data/**/*.yaml`, `go.mod`) and `forge/factory-build.json text eol=lf`; none for START.md or `factory/craft/**` (Read). Critic t-10540LOQ: `git check-attr eol text` -> START.md, a craft page `unspecified`; `git ls-files --eol -- factory` -> 0 `i/crlf`. Critic t-10547LOQ, scratch repo: a deeper `* text=auto eol=lf` turns a .go file from `text: set` to `text: auto`.
- CRLF from a Windows checkout and from CPython's Windows text stdout (critic F1): estimate, not verified -- N1 T3 and N3's Windows leg measure them.
- Tree digest: sha256 over sorted `<slash path> <file sha256>\n` rows, regular files only, no exec bit, root `.git` skipped; tree.go::node: "symbolic links and special files are refused" (Read tree.go; Grep `symbolic`).
- packageRoot: two folders above the executable when the folder above is `bin`, else `.` (main.go::packageRoot): `<pkg>/bin/<t>/factory install --digest` digests `<pkg>` from any cwd.
- `install` refuses inside a launch: project.go::installPackage -> `local.InLaunch()`; install.go::Run -> `local.FreeTicket()` (Read; critic confirmed).
- factory_build.py::host_target returns a bare `{"goos", "goarch"}` (`go env GOHOSTOS GOHOSTARCH`); callers in section 5. `filename` and `compare` branch on `goos == "windows"` today; factory-build.json: six target rows, no `package` key (Read).
- upload-artifact@v4 defaults `include-hidden-files: 'false'` (critic t-10547LOQ's fetch of its action.yml; no fetch tool here: `estimate, not verified`, command `curl -s https://raw.githubusercontent.com/actions/upload-artifact/v4/action.yml | grep -A5 include-hidden-files`). release.yml has two upload steps (Read).
- ci.yml sets up Go from `factory/go.mod` on every matrix leg, Windows included (critic t-10547LOQ).
- test_ratchets.py::test_ci_real_list_local_false_set pins the local-false id set and the runner list `[("go-windows", "windows-latest")]`; go-windows is the last ci-jobs.json row of the three install-smoke, factory-build, go-windows (Read; Grep).
- Facts of the measuring arm, the cards and test_score.py: part file section 2.
- Six cross-builds per package raise install-smoke CI time: estimate, not verified (`gh run view <id>`).

## 3. The assembler contract (N1)

`python -B forge/tools/factory_build.py package <out>`. Exit 0: stdout the 64-hex digest and one LF on every system; progress (`<filename>: built`) and refusals on stderr. Exit 1: `refused: <what>; door: <act>`. Exit 2: `cannot build here: <what>; door: <act>` -- one form, the same prefix `build` and `host` print today (no or wrong Go, host with no row, bad list); bad arguments print the usage line. On every refusal `<out>` is not created and no `.<name>.incoming-*` is left.

| edge | behavior (T2 row unless marked T1/T4) | protects |
|---|---|---|
| `<out>` exists (file, dir, empty dir, link) | 1, `door: name a folder that does not exist`; `<out>` byte-identical (T1) | deletions mirrored |
| `<out>` resolves inside the repository root | 1, `door: name a folder outside <root>` | repo and `factory/bin` untouched |
| parent of `<out>` missing or not a folder | 1, `door: create <parent>` | no silent mkdir |
| parent unwritable: the stage folder cannot be created | 1, `door: name a writable folder` | no traceback, no `cannot judge` |
| `<out>` relative, with a space and non-ASCII | resolved against cwd; works (T1) | battery |
| listed part missing in `factory/` | 1 naming `factory/<part>`, `door: restore it or drop its row from forge/factory-build.json package` | presence |
| key `package` missing, not a list, empty, a duplicate, an entry with `/` or a backslash, `.`, `..`, `.git`, `bin` | 2 `cannot build here: forge/factory-build.json package <what>; door: fix key package in forge/factory-build.json` | shape; `bin` is built |
| a symlink inside a part | copied as a link (never followed); the stage's `install --digest` refuses it (tree.go::node) -> 1 with its stderr, `door: replace the link in factory/<part> by a file` | one carrier of the link rule |
| a FIFO or unreadable file in a part | `shutil.Error`/`OSError` -> 1 naming the path, `door: remove or repair <path>` | safety |
| Go missing or not the go.mod toolchain | 2, `cannot build here: Go is not the toolchain of factory/go.mod; door: install the Go toolchain of factory/go.mod` | reproducible bytes |
| `host_row(cfg)` is None (`go env GOHOSTOS GOHOSTARCH` matches no target row) | 2, `cannot build here: this host has no row in forge/factory-build.json targets; door: run on a host with a row in forge/factory-build.json` (T2, T4) | axis 8 |
| a Windows host | its row's `suffix` names the digest run `bin/windows-<arch>/factory.exe`; 0 (T4) | axis 8 |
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
- non-goals: `build` and `check` text and exit codes unchanged (their stdout becomes LF on Windows, item 9); `host` unchanged on a host with a target row, and exit 2 with the section 3 host door on a host with none (today it builds a bare goos/goarch pair); `package` writes nothing under the repository; no Python digest.
- estimate: factory 2 lines; forge code about 95.
- Items:
  1. forge/factory-build.json: `"package": ["START.md", "craft", "data", ".gitattributes"]`; `schema` stays `factory-build/1` (Grep: no code reader).
  2. `factory/.gitattributes`, two lines: `* text=auto eol=lf`, `bin/** binary`. Run `git ls-files --eol -- factory`; renormalize any `i/crlf` in the same commit; state the count. The root file is not touched (C11).
  3. `class PackageRefused(Exception)`: `__init__(self, code, text)`; `code` 1 (refused) or 2 (cannot build here); `text` ends with `; door: <act>`.
  4. `factory_env()`: `os.environ` less every `FACTORY_*` key.
  5. `parse_digest(text)`: moved verbatim from install_smoke.py.
  6. `package_parts(cfg)`: the shape row of section 3; raises `PackageRefused(2, "forge/factory-build.json package <what>; door: fix key package in forge/factory-build.json")`.
  7. `build_all(action, cfg, digest, files, bins=None, say=print)`: with `bins`, targets go to `bins / filename(target)`; `say` gets each progress line; defaults keep `build`/`check` output byte-identical.
  8. `package(cfg, out)` -> digest, in order: `package_parts`; `out = Path(os.path.abspath(out))`; refuse `os.path.lexists(out)`, a parent that is not a folder, `os.path.realpath(out.parent)` inside `ROOT`; `toolchain()` (`OSError`/`ValueError`/`CalledProcessError` -> 2, Go door); `row = host_row(cfg)` (None -> 2, host door); `stage = Path(tempfile.mkdtemp(prefix="." + out.name + ".incoming-", dir=out.parent))` (OSError -> 1, `cannot create a folder in <parent>: <error>; door: name a writable folder`); in `try/finally` (rmtree the stage if it exists): `copy_parts(parts, stage)` (dirs `copytree(..., symlinks=True)`, files `copy2(..., follow_symlinks=False)`; missing -> 1; `shutil.Error`/`OSError` -> 1 naming the path); `build_all("build", cfg, source_hash(), {}, bins=stage / "bin", say=<stderr, flush>)` nonzero -> 1; `run([str(stage / "bin" / filename(row)), "install", "--digest"], cwd=stage, env=factory_env())` (errors -> 1 with `detail`); `parse_digest` (ValueError -> 1); `os.rename(stage, out)` (OSError -> 1). Every refusal is a `PackageRefused`; no OSError leaves `package` unconverted. Under 40 lines (texts and `copy_parts` outside).
  9. `main()`: `package <out>` (three argv items) dispatched before its own `toolchain()`; success `print(digest)`, 0; `PackageRefused` -> `refused: ` (code 1) or `cannot build here: ` (code 2) + text on stderr, exit `code`. Usage `usage: factory_build.py build|host|check | package <out>`. The `__main__` block first calls `sys.stdout.reconfigure(newline="\n")` (one stdout byte form on every system; the entry only, so the harness's StringIO is untouched).
  10. mechanisms.json: `forge/tools/factory_build.py` `protects` adds "and the installable package tree with its install digest", `detector` the new tests; `forge/factory-build.json` `protects` adds "and the package part list".
  11. Harness `BuildStory.call(self, action, env=None)`: argv `["factory_build.py", *(action if isinstance(action, list) else [action])]` (`["package", out]`; `self.call("build")` stays one argument); stdout and stderr in two StringIO; result `out`, `err`, `stdout = out + err` (read by existing tests).
  12. F7 = a: `windows-*` target rows gain `"suffix": ".exe", "exec_bit": false`; `filename` reads `target.get("suffix", "")`; `compare` checks 100755 only when `target.get("exec_bit", True)`; no `goos == "windows"` left (Grep). Fixture target rows take the same keys.
  13. `host_row(cfg)`: `pair = host_target()` (kept, C12); returns the `cfg["targets"]` row whose `goos` and `goarch` equal the pair, else None. `host`: `row = host_row(cfg)`; None -> stderr, the section 3 host line, exit 2; else `dest = ROOT / cfg["out"] / filename(row)`, `build(row, ...)` as today. `package`: item 8. Every `filename(`/`compare(` caller then gets a row.
- test: strongest first, test_factory_build.py; FIXTURE_GO answers `env GOHOSTOS GOHOSTARCH` with FIXTURE_HOST (default `linux amd64`, one value a line); its binary answers `install --digest` with `"a" * 64` when cwd holds START.md, no symlink and FACTORY_STORY is unset, else exit 3, also on FIXTURE_DIGEST_FAIL; backslashes written with Edit:
  - T1 `BuildStory.test_package_story`: fixture factory/ with START.md, craft/a.md, craft/b.md, data/x.yaml, .gitattributes, RULES.md, cmd/; FACTORY_STORY=1; `<out>` = `<second>/out dir ä/pkg`, `<second>` a SECOND `tempfile.mkdtemp()` outside `self.root` (`addCleanup`). Exit 0; `out` == `"a" * 64 + "\n"`; files == START.md, craft/a.md, craft/b.md, data/x.yaml, .gitattributes, bin/linux-amd64/factory; `self.root/factory/bin` absent; no `.pkg.incoming-*`. Delete craft/a.md, package to `<second>/pkg2` -> no craft/a.md. Package to the first out again -> 1, `exists` in `err`, out/START.md sha256 unchanged.
  - T2 `BuildStory.test_package_refusals` (subTests, one table; `<out>` in the second folder unless the row says otherwise; each refusal asserts out absent, no incoming dir, and `door:` in `err`; each exit-2 row asserts `err` starts `cannot build here: `): `data` missing -> 1 names `factory/data`; out inside the fixture root -> 1; parent missing -> 1; parent a file -> 1; `tempfile.mkdtemp` patched to raise PermissionError -> 1 `name a writable folder`; craft/link symlink -> 1; FIXTURE_NO_OUTPUT=1 -> 1; FIXTURE_DIGEST_FAIL=1 -> 1; a FIFO in data (skipped without `os.mkfifo`) -> 1 naming it; targets `[windows-amd64]` only -> 2 `no row`; FIXTURE_GO_VERSION=go1.27.0 -> 2; list `[]`, `["bin"]`, `["."]`, `[".."]`, `[".git"]`, `["../x"]`, `["a/b"]`, `["a\\b"]`, `["data", "data"]`, `"data"`, key absent -> 2 `fix key package`; argv `package` alone -> 2 usage.
  - T3 `test_package_text_is_lf` (real repository): `git ls-files -z` over the real parts, then ONE `git check-attr --stdin -z eol text`; every path `eol: lf` or `text: unset`.
  - T4 `test_windows_names_from_row_keys` (one table): a windows row with `suffix` -> `filename` `factory.exe`, without -> `factory`; `check`, fixture release commit, windows row `exec_bit: false`, mode 100644 -> `same`; FIXTURE_HOST=`windows amd64`, targets linux + windows (with `suffix`, `exec_bit`): `package` -> 0, out holds `bin/windows-amd64/factory.exe`, not `.../factory` (the fixture script runs on Linux under any name), and `host` -> 0 writing `factory/bin/windows-amd64/factory.exe`; FIXTURE_HOST=`plan9 amd64`: `package` and `host` -> 2 with the host door.
  - Existing tests green.
- red-before: base, `python -B -m pytest forge/tests/test_factory_build.py -q -p no:cacheprovider -k "package or windows_names"`: T1 exit 2 usage; T2 its first exit-1 row; T3 `factory/START.md` `eol: unspecified`; T4 the row without `suffix` gives `.exe`, and `host` on `plan9 amd64` exits 0. Run before the first edit, tail quoted.
- DoD: `python -B -m pytest forge/tests/test_factory_build.py -q -p no:cacheprovider`, `python -B forge/tools/universality.py`, `python -B forge/tools/size_ratchet.py` green; 0 `i/crlf` under factory; `mkdir -p <scratchpad>/t-<task>-1`, then `python -B forge/tools/factory_build.py package <scratchpad>/t-<task>-1/pkg` with digest line and stderr tail quoted (or its `cannot build here: ...; door: ...` line); RULES pass by heading.

### N2 -- install smoke stages through the assembler

- owns: forge/tools/install_smoke.py; forge/tests/test_install_smoke.py; forge/ci-jobs.json (one new row); forge/tests/test_ratchets.py (test_ci_real_list_local_false_set); forge/mechanisms.json rows `forge/tools/install_smoke.py`, `ci:install-smoke`, new `ci:install-smoke-windows`.
- given: this draft; N1's factory_build.py; install_smoke.py; test_install_smoke.py; forge/tools/ci.py (row keys, `runner`, `check`).
- non-goals: the smoke's steps, names and output lines stay; no change to factory/.
- estimate: forge code -15 net; tests about 30.
- Items:
  1. Delete `PACKAGE_PARTS`, the copy loop, the `fb.build` call and `parse_digest`; call `fb.parse_digest`.
  2. `clean_env` starts from `fb.factory_env()`.
  3. `smoke(binary, version, package, project, say, runner=exec_, expect=None)`: `expect` set and differing -> `Failed("digest", "install --digest printed <d>, the assembler printed <expect>")`.
  4. `main`: `row = fb.host_row(cfg)` (`OSError`/`CalledProcessError` -> stderr `cannot judge: no Go: ...`, 2 as today; None -> stderr `cannot judge: this host has no row in forge/factory-build.json targets`, 2); `package = Path(tmp, "package")` (not created); `digest = fb.package(cfg, package)`; `fb.PackageRefused` -> `FAIL package: <text>`, return `exc.code`; `binary = package / "bin" / fb.filename(row)`; `smoke(..., print, exec_, expect=digest)`, `exec_` passed explicitly. No `host_target` call is left.
  5. Docstring: the package is built by `factory_build.py package`; the Go cache note stays.
  6. mechanisms.json `forge/tools/install_smoke.py` `cost` -> "six cross-builds through factory_build.package, a package copy, four process runs; CI time not measured", `detector` the new tests. ci-jobs.json: `{"id": "install-smoke-windows", "command": "python -B forge/tools/install_smoke.py", "card": "C1-8", "state": "built", "local": false, "runner": "windows-latest"}` right after `go-windows`, and its seven-key mechanisms row. test_ratchets.py: the set gains `"install-smoke-windows"`; the runner list becomes `[("go-windows", "windows-latest"), ("install-smoke-windows", "windows-latest")]`.
- test: strongest first, test_install_smoke.py:
  - T1 `test_main_exit_codes` rewritten (one table; fakes `s.fb.host_row`, `s.fb.package`, `s.fb.source_hash`, `s.fb.version_line`, `s.smoke`, no `host_target`/`build` fake left; the fake package asserts `out` absent, creates `out/START.md` and `out/bin/<fb.filename(row)>`, records the call, returns DIGEST): host_row OSError -> 2 `cannot judge: no Go`; host_row None -> 2 `no row`; `fb.PackageRefused(1, "x")` -> 1 `FAIL package`; `fb.PackageRefused(2, "y")` -> 2 `FAIL package`; smoke `Failed("digest", "bad")` -> 1 `FAIL digest: `; all pass -> 0 `install smoke green`, one package call, smoke got `expect=DIGEST`; host_row a windows row with `"suffix": ".exe"` -> 0, smoke's binary ends `bin/windows-amd64/factory.exe`.
  - T2 a row of `test_failure_names_the_step`: `expect="cd" * 32`, GOOD table -> step `digest`.
  - T3 existing rows green; test_ci_real_list_local_false_set green with the new row.
- red-before: on N1's head, `python -B -m pytest forge/tests/test_install_smoke.py -q -p no:cacheprovider`: T1's `no row`, `FAIL package` and windows rows fail (base `main` never calls `host_row` or `package`), T2 TypeError (`expect`). After the ci-jobs row, before the test_ratchets edit, `-k ci_real_list` fails on the id set. Both quoted.
- DoD: `python -B -m pytest forge/tests/test_install_smoke.py -q -p no:cacheprovider`, `python -B -m pytest forge/tests/test_ratchets.py -q -p no:cacheprovider -k ci_real_list`, `python -B forge/tools/ci.py check`, `python -B forge/tools/size_ratchet.py` green; Grep `PACKAGE_PARTS|def parse_digest` over forge/tools -> factory_build.py only, and Grep `host_target` over forge/tools and forge/tests -> factory_build.py only (control: both Greps on N1's head find install_smoke.py). The CI runs are the Lead's.

### N3 -- release.yml builds and compares whole packages

- owns: .github/workflows/release.yml; forge/tools/factory_build.py::build_all (the `door:` string only, after N1); forge/mechanisms.json row `.github/workflows/release.yml`.
- given: this draft; release.yml; N1's factory_build.py; W-565PGG (workflow artifacts are no release).
- non-goals: no publication or push to a release repository (L-392JGZ); `check` and its ci-jobs row unchanged.
- estimate: about 20 workflow lines.
- Items:
  1. `on.pull_request.paths`: `'factory/**'` replaces `'factory/**/*.go'` and `'factory/go.mod'`; add `'.gitattributes'`; keep the other three.
  2. job `build`: one bash step (`shell: bash`, both runners): `mkdir -p "$RUNNER_TEMP/release"`; `python -B forge/tools/factory_build.py package "$RUNNER_TEMP/release/package" > "$RUNNER_TEMP/release/digest.txt"`. Upload `${{ runner.temp }}/release/` as `build-${{ matrix.os }}` (retention 1 day, `if-no-files-found: error`, `include-hidden-files: true`: the package part `.gitattributes` is a dotfile, dropped by default).
  3. job `compare`: `test -s build-ubuntu-latest/digest.txt`; `diff -qr build-ubuntu-latest build-windows-latest` (byte-exact; N1 item 9 makes both digest.txt LF); the sha256 list, its positive control and the check as now; then the re-digest of the downloaded tree (one carrier for any part an upload drops), with `x=build-ubuntu-latest/package/bin/linux-amd64/factory` (the compare runner's row): `chmod +x "$x"` (artifacts drop modes; the digest holds none), `"$x" install --digest > redigest.txt` (outside the tree), `cmp redigest.txt build-ubuntu-latest/digest.txt`; `cat build-ubuntu-latest/digest.txt`. On `workflow_dispatch` upload `build-ubuntu-latest/` as `factory-package` with `include-hidden-files: true`.
  4. build_all door: `door: rebuild with the release job and commit package/bin/ of its factory-package artifact as factory/bin/ (Go toolchain of factory/go.mod)`.
  5. mechanisms.json row: `protects` -> "reproducible packages (every part, every target binary), one install digest on both builder systems, an artifact that re-digests to it"; `cost` -> "two legs of six cross-builds and a package copy per pull request on the listed paths or manual dispatch; job seconds not measured"; `skip` names `factory-package` on manual dispatch.
- test: the PR's release.yml run or `gh workflow run release.yml --ref w/<task>` by the Lead (the wait is the Lead's): both legs green, `compare` green, both `digest.txt` byte-equal, `cmp` silent, `./package/.gitattributes` in the printed sha256 list; the positive control still fails on its changed byte.
- red-before: on N2's head the artifacts hold no `digest.txt`, so `test -s` fails; without `include-hidden-files: true` the downloaded tree lacks `.gitattributes` and `cmp` fails while `diff -qr` stays green; without N1 items 2 and 9 the Windows craft pages and digest.txt are CRLF and `diff -qr` names them (estimate; the first run shows it).
- DoD: `python -B forge/tools/size_ratchet.py` green; the run id and compare tail quoted by the Lead.

### N4 -- the measuring arm installs the assembled package (F5 = a)

Whole in the part file forge/specs/20261219-package-assembler-n4-draft.md.

## 5. Readers

Search: Grep (ripgrep), -i, over `forge/tools/dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less `RECORDS` (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`). `dispatch.py context --all --owns` counts (critic run: 17, 9, 6) omit files in its owns; the counts below omit only the file itself. Readers of N4's files (arm.py, test_score.py, the cards, COORDINATOR Measuring runs): part file section 5.

- `factory_build`: 19 besides itself: release.yml -- N3; factory/cmd/factory/version.go (an `-ldflags -X` comment) -- unchanged; COORDINATOR.md (Measuring runs) -- the Lead's line (part file); ci-jobs.json (`check` row) -- unchanged; mechanisms.json (3 rows) -- N1, N3; test_factory_build.py -- N1; install_smoke.py -- N2; forge/archive/* (12 files) -- unchanged. New reader: measure/tools/arm.py (part file, by path; it reads `parse_digest`, `package_parts`, `CONFIG`, `PackageRefused`: N1 keeps these names).
- `host_target` / `host_row`: factory_build.py::host -- N1 item 13; install_smoke.py `main` -- N2 item 4; test_install_smoke.py::test_main_exit_codes (fakes it) -- N2 T1; worklist.yaml (a record) -- unchanged. Positive control: the same Grep found the def.
- `filename(` / `compare(` callers (Grep `filename\(|compare\(` over forge/tools, forge/tests, forge/hooks, measure/tools): build_all (rows) -- unchanged; `host` -- N1 item 13 (row); `package` -- N1 item 8 (row); install_smoke `main` -- N2 item 4 (row); arm.py::compare (another function) -- unchanged.
- `factory-build.json`: 11 besides itself: .gitattributes (its eol line) -- unchanged; release.yml (paths) -- stays (N3); mechanisms.json -- N1; test_budgets.py (fixtures `{"out": ...}`, a copy for universality) -- unchanged, `out` only; test_factory_build.py -- N1; factory_build.py -- N1; universality.py::source_files (`out` only) -- unchanged; forge/archive/* (5) -- unchanged. Transitive: install_smoke.py through `fb.CONFIG` -- N2; arm.py through `package_parts` -- part file. Keys `suffix`/`exec_bit`: read by `filename`/`compare` only (Grep `filename\(|goos.{0,6}windows`, forge/tools, tests, hooks, measure/tools: factory_build.py, install_smoke.py).
- `release.yml`: 6 besides itself: mechanisms.json (its row; the factory-build.json row's `skip` still true) -- N3; size_ratchet.py::MECH -- unchanged, the row exists; forge/archive/* (4) -- unchanged.
- `install_smoke|install-smoke`: 5 besides itself: ci-jobs.json -- N2; mechanisms.json (2 rows) -- N2; test_install_smoke.py (`from forge.tools import install_smoke`, missed by dispatch.py) -- N2; test_ratchets.py::test_ci_real_list_local_false_set -- N2.
- `ci-jobs` (forge/{tools,tests,hooks}, forge/*.md, forge/*.json, factory, .claude, measure/tools, .github, CLAUDE.md, AGENTS.md): 14 files: test_ratchets.py -- N2; mechanisms.json -- N2; ci.py (keys, `runner`, `check`) -- unchanged, the row fits; ci.yml (matrix from `ci.py matrix`) -- unchanged, gains one Windows leg (setup-go from go.mod on every leg: Facts); size_ratchet.py (a mechanisms row per ci row) -- unchanged, N2 adds it; dispatch.py (built local jobs missing from a DoD) -- unchanged, the row is local false; crap_ratchet.py (its own row) -- unchanged; test_hooks.py, test_dispatch_paths.py, test_budgets.py (own fixtures) -- unchanged; COORDINATOR.md, calibration.md, TESTING.md, CLAUDE.md (prose) -- unchanged.
- `mechanisms.json` (over forge/tools, forge/tests, forge/hooks, factory, .claude, measure/tools, .github): 4: size_ratchet.py (seven keys a row) -- unchanged, rows keep them; test_budgets.py (fixtures) -- unchanged; factory/RULES.md, .claude/agents/builder.md (prose) -- unchanged.
- root `.gitattributes`: test_worklist.py copies it into a fixture -- unchanged. Git: under `factory/` the deeper file wins for `text` (`auto`, not `set`, on its seven rows; `eol=lf` and `binary` the same): bytes unchanged (0 `i/crlf`), a recorded keep (C11).
- `factory/.gitattributes` (new): git; universality.py (two ASCII lines); install and `install --digest` (a package file); go_checks.py copytree of `factory/` -- unchanged; upload-artifact (a dotfile: N3 `include-hidden-files`).

Blind spots (critic.md, Review form and plan gate):
- transitive readers: install_smoke imports factory_build (N2); arm.py loads it by path (part file); cards name a package `bin/<t>/factory` (part file item 6).
- a built path or name: `bin/<filename(row)>` built by `filename()` from a row everywhere; `<out>` from the argument; the `.<name>.incoming-` prefix is read by nobody; `redigest.txt` read by the next `cmp` only.
- a pinned VALUE the plan changes: `PACKAGE_PARTS` (Grep -> code: install_smoke.py only); the `build_all` door (Grep `rebuild by the release job` -> factory_build.py only); the local-false set and runner list (test_ratchets.py, N2); `DIGEST1` (test_score.py, part file); the windows exe suffix (F7: Grep `factory\.exe` in forge/tests; the N1 builder confirms no goos pin); `host_target` (test_install_smoke.py, N2). Positive control: the same Grep shape found `PACKAGE_PARTS`, `DIGEST1`.
- a short stem: `package` is a common word and owes nothing.
- prose out of scope: forge/FACTORY.md section 12 -- still true; factory/START.md step 1 -- unchanged, the layout matches; C4-14 exec-bit text -- stale, record.
- stale base: critic t-10547LOQ measured HEAD 3321f727, origin/main e0075255, no spec file touched since r2; each builder reads `git merge-base` at dispatch.

## 6. Forks (questions to the Lead; F1-F6 carry the Lead's call until the owner's word)

- F1 Where the six-target binaries come from. (a) CI artifacts: `--bin <dir>` takes the downloaded `factory-bin`, checks the target set, copies -- no Go locally, but a second input road whose freshness only the host binary can show; (b) local cross-build: every row through `factory_build.py::build` with the go.mod toolchain, CI runs the same command (N3), so a CI artifact IS an assembler output -- costs the pinned Go locally and six builds per package; (c) tracked `factory/bin` of a release commit -- only on release refs (gitignored elsewhere). Recommended and called: (b).
- F2 Who computes the digest. (a) the tree's own host executable (`install --digest`), one carrier; a host with no row exits 2; (b) a Python mirror of tree.go -- any host, but a second carrier of a rule that drifted once (exec bit). Recommended and called: (a).
- F3 Windows install smoke (critic t-10529LOQ, its first finding). (a) N2 adds `install-smoke-windows` -- covers `factory.exe`, Windows install paths, CRLF on a real install; one Windows job per push (go-windows 77 s in run 49421485517 per mechanisms.json, as a scale) and two pinned lists in test_ratchets.py; (b) none -- the Windows install stays unproven. Recommended and called: (a).
- F4 Line ends of shipped text. A release copy is "a clone of the release repository" (C4-14 R3); a Windows clone with `core.autocrlf=true` writes CRLF into START.md and craft pages, the person's digest differs, install refuses. (a) ship `factory/.gitattributes` (`* text=auto eol=lf`, `bin/** binary`) as a part: fixes this repository's Windows checkout and every release clone; one `factory/` file and a renormalize check; (b) two root `.gitattributes` lines for this repository only, the release repository left to L-392JGZ; (c) nothing -- N3's compare goes red (estimate). Recommended and called: (a).
- F5 What a measuring run installs: whole in the part file (called: (a)), with F8.
- F6 Release-ref binaries (`check`, `off_release`) versus the package. (a) keep both; N3 re-points the door at the package artifact; what the release repository receives is L-392JGZ's (publication: owner's word only); (b) retire tracked release binaries here. Recommended and called: (a).
- F7 How `filename` and `compare` know a Windows target (today `goos == "windows"` twice: the `.exe` name, the skipped exec-bit check). (a) data keys on target rows: `windows-*` carry `"suffix": ".exe", "exec_bit": false`, defaults `""`, `true`, read by key, never by the system's name; the host is matched to its row by `host_row` (N1 item 13); N1 item 12; costs a rebuild (CONFIG is in `source_hash`) and fixture rows; (b) `go env GOEXE` per target -- Go's own carrier, but a Go run per `filename` call (install_smoke and its tests need Go or a fake) and the exec-bit branch stays; (c) the owner's keep, quoted with its carrier. Recommended: (a). DECIDED by the Lead 19.12.2026: (a).

## 7. Small choices closed

- C1 `package` is an action of factory_build.py (config, `build`, `toolchain` live there).
- C2 The part list is data: key `package`, one reader.
- C3 stdout: the digest only (RULES Contracts), LF by one entry-level `reconfigure`.
- C4 `<out>` absent, outside the repository, its parent an existing folder.
- C5 Stage and rename; digest on the stage (rename-invariant).
- C6 `package()` calls `toolchain()`, pinning install_smoke too.
- C7 N1 -> N2 -> N3; N4 after N1 (it reads `parse_digest`, `package_parts`); shared files by row.
- C8 release.yml triggers on `factory/**`, not a copy of the list.
- C9 arm.py loads factory_build.py by path, not `sys.path` (like-named modules).
- C10 The new ci-jobs row follows `go-windows` (runner list in file order).
- C11 The root `.gitattributes` factory rows stay; `factory/.gitattributes` overrides them for `text` under `factory/` (same bytes, `eol=lf` in both). The shipped file stands alone in a release clone (no root file there); moving the root rows in (the other option) would ship Go and testdata rows no person gets. Recorded in section 5.
- C12 `host_target()` stays as `host_row`'s helper (install_smoke works between the N1 and N2 merges); after N2 it has no other caller (N2 DoD Grep).

## 8. Contradictions and analogs

- The brief's parts (START.md, craft, data, bin) ship CRLF from a Windows clone -> F4.
- COORDINATOR Measuring runs prescribes `host` and the arm installs `factory/` whole, against one road to the tree a person gets -> F5, part file.
- C4-14 Delivers: the tree row carries the exec bit; tree.go::treeEntry drops it; code governs, the spec text is stale (record).
- Recon gap b names `off_release`; the assembler writes no tracked path, so it is unaffected.
- The ruling names five cards; 14 carry `factory:` -> part file F8.

Similar: arm.py::tree_sha fingerprints the installed folder, not the install digest -- no residual (review F13). Folded: arm.py's parser (part file), goos branches (F7), stdout line end (N1 item 9), host dict (N1 item 13), artifact dotfile (N3).

## 9. Trail

One trail for both files, whole (r1, r2, r3: Read, Grep, Glob, not measured): the part file's section 9 (moved for size, not cut).

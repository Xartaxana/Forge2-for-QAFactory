# Package assembler, part N4: the measuring arm installs the assembled package (L-393JGZ) -- designer t-10583LOQ, r3

Main draft: forge/specs/20261219-package-assembler-draft.md (frame, N1-N3, forks F1-F4, F6, F7, the Revision lists). This part was split out in r3 by the Architect's ruling (forge/specs/reviews/20261219-architect-queue-2.md, section L-393JGZ: the plan stands, N4 to its own part, no new node); its fixes are listed in the main draft's Revision r3. The node and its content are r2's N4 (critic t-10540LOQ findings 3, 5, 12, 13a, closed) plus the re-review t-10547LOQ fixes for the arm (the source-tree refusal by code, the re-pointed cards, the import fact).
designer: this file, once accepted, with the main draft.
manifest-skip: none.

## 1. Frame of this part

**One road.** The main draft's frame: install_smoke, release.yml and the arm reach the tree a person gets only through `factory_build.py package`. Here that holds by code: the arm refuses, before any clone or install, a card whose `factory:` is not `<pkg>/bin/<os>-<arch>/<name>` of a folder that holds only package parts and `bin` (item 3); every card names such a package (item 6); `install --digest` output is read by the one parser `parse_digest`, and the part list by the one reader `package_parts`, both loaded by path from factory_build.py (items 1-2).

**Variety walk** (frame spec forge/specs/20261125-forge2-light-factory-spec.md section 1): axis 1-7, 9-13: variety: none -- a forge measuring tool; it reads no project language, test command, source route, destination, stand, stop form, text language, grouping, craft order or onboarding of its own. Axis 8: held by table -- the card's `<os>-<arch>` folder names a `targets` row; the arm reads the folder name, never a system's name. narrows: none.

**Invariants touched** (frame spec section 1, factory/RULES.md, COORDINATOR):
- Frame layout "The SHIPPED FACTORY is `factory/` only" with the package as its subset -- a measuring run installs what a person gets (F5 = a), never the source tree. Change check: T1 `go.mod` row; DoD Grep over the cards.
- RULES One action, one way ("A fact with a reader function is read only through it"): one digest parser, one part-list reader, both factory_build.py's. Change check: Grep `PACKAGE_PARTS|def parse_digest|def package_parts|splitlines\(\)\[-1\]` over measure/tools -> no hit.
- COORDINATOR Measuring runs ("starts on a fresh host build ... `factory_build.py host`") -- changed by the Lead (item 7) to a fresh package. Change check: the Lead's diff of that line.
- C9 (a like-named module never through `sys.path`) -- kept: factory_build.py is loaded by file path.
- AR-9 (a refusal names the expectation and a door): every refusal row of section 3 names a door. AR-27/AR-28 (an unknown never passes): an unloadable factory_build.py or a bad part list stops the run (exit 2), never passes.

**Direction of error.** install_factory moves from "installs whatever tree the executable's root is" to a gate on the card's path (a more consequential role). A wrong refusal stops a run before any clone (exit 2, no arm folder; the Lead rebuilds and reruns); a wrong acceptance would measure a tree no person gets, so the gate fails toward refusal: an extra top-level name refuses even when harmless. A package missing a part passes this gate (presence is the assembler's and install's `packageShape`). Adversarial inputs: a source tree (`go.mod` beside `bin/`), a flat executable, a package lacking the card's target, a noisy digest, a six-target package (T1).

**Owner and class of each check added**:
| check | owner | class |
|---|---|---|
| card `factory:` is `<pkg>/bin/<os>-<arch>/<name>`; `<pkg>` holds only package parts and `bin` | data | safety (one road) |
| the installed package holds the card's target executable | data | presence |
| the install digest is one 64-hex line (`parse_digest`) | data | shape |
| what a run measures (F5), which cards move (F8) | intent (owner) | judgment -> forks |

**Factory node answers:** N4 writes no `factory/` file: project differs / free agent: n/a -- a forge measuring tool and forge records.

## 2. Facts

- arm.py's top-level imports are stdlib (12 lines `^import`, none `^from`); eight function-level `import price` reach measure/tools/price.py through `sys.path[0]` (Grep `import price` over arm.py: 8 hits; the re-review's count of five missed three). Loading factory_build.py by file path keeps C9: no second `sys.path` entry, no clash of like-named modules. This replaces r2's "arm.py imports stdlib only".
- arm.py::install_factory reads the digest as the last nonblank line of `install --digest`, installs, then refuses unless exactly one executable lies under `<work>/.light-factory/factory/bin/` (Read).
- arm.py::prepare runs `check_factory(card, base)` for free+factory before any clone, the dry run included; `check_factory` refuses a `factory` that is not an executable (`os.access(..., X_OK)`); every `Refuse` exits 2 and a refused prepare removes the arm folder (Read prepare, main).
- main.go::packageRoot makes the package root two folders above the executable when the folder above is `bin`: a card naming `<repo>/factory/bin/linux-amd64/factory` installs `<repo>/factory` whole -- Go source, go.mod, RULES.md, cmd/, tools/ (re-review t-10547LOQ, main.go read by the critic; main draft Facts).
- Cards: 14 files under measure/ carry `factory:` (Grep `^factory:` over measure/: 14; the five `*/card.yaml` the re-review counted are among them, the positive control). All name `<tree>/factory/bin/linux-amd64/factory`: six the main checkout /home/user/Forge2-for-QAFactory (R1/card, R1/card-pk, R2/card, R2/card-pk, U3/card-n7, onboard/card), five /home/user/wt/t-10353PGG (U/card, U3/card, road/card-check, road/card-hook, road/card-nohook), one each /home/user/wt/series-before (U3/card-S-before), /home/user/wt/series-after (U3/card-S-after), /home/user/wt/t-10359PGG (U3/card-selfcheck). All 14 carry `copies_root: /home/user/mybooks-runs` (Grep `^copies_root:`).
- A card's `factory` key is read by arm.py only (install_factory, check_factory; Grep `\[.factory.\]|get\(.factory.` over forge/tools, forge/hooks, forge/tests, measure/: arm.py, besides `factory_mode`).
- A head before N1 has no `package` action and no `package` key (factory_build.py `main` accepts build|host|check, Read): its tree cannot be assembled at that head.
- test_score.py `world`: card `factory: <tmp>/factory`; FAKE prints `noise`, `DIGEST1` for `install --digest` and installs only `bin/linux-amd64/factory`; a launch row asserts `FACTORY_TRUST_SHA256 == "DIGEST1"`; test_score.py is the only test that builds a card with `factory` (Grep over forge/tests).

## 3. Edges of the arm (T1 rows unless marked)

| edge | behavior | protects |
|---|---|---|
| card `factory:` not `<x>/bin/<os>-<arch>/<name>` (a flat executable) | 2 before any clone: `card factory: <p> is not <package>/bin/<os>-<arch>/<name>; door: build a package with factory_build.py package and name its bin/<os>-<arch>/factory` | one road |
| `<pkg>` holds a top-level name outside `package_parts(cfg) + ["bin"]` (a source tree: go.mod, RULES.md, cmd/) | 2 before any clone: `card factory: <pkg> is not an assembled package (holds <first three extra names>); door: python -B forge/tools/factory_build.py package <copies_root>/packages/<label>, name its bin/<os>-<arch>/factory` | one road |
| `<pkg>` lacks a listed part | passes this gate; install's `packageShape` judges | one carrier |
| forge/factory-build.json `package` key bad | `PackageRefused` text -> `Refuse`, 2 (T1 not needed: N1 T2 owns the shape) | an unknown never passes |
| forge/tools/factory_build.py missing or not loadable | 2 `cannot load forge/tools/factory_build.py: <error>` | an unknown never passes |
| card names a package not built yet | 2 by `check_factory` as today (`factory` is not an executable) | presence |
| `install --digest` nonzero or not one 64-hex line | 2 `factory install --digest gave no digest: <reason>` | xref |
| the installed package lacks the card's `bin/<os>-<arch>/<name>` | 2 `installed package lacks bin/<t>/<name>` | presence |
| a six-target package | 0; the card's target runs | the old one-executable rule goes |
| a card of a head before N1 | its package cannot be assembled there; the card is refused at prepare until the Lead names a package (F8) | no source-tree measurement |
| a dry run | the gate runs (check_factory); nothing made | early refusal |

## 4. N4 -- the measuring arm installs the assembled package (F5 = a)

- owns: measure/tools/arm.py (`check_factory`, `install_factory`, new `factory_build()` loader, `package_exe`, `installed_exe`); forge/tests/test_score.py (FAKE, `world`'s exe, the `DIGEST1` assert, new prepare rows); the `factory:` line and its comment of the 14 cards: measure/free-path/R1/card.yaml, R1/card-pk.yaml, R2/card.yaml, R2/card-pk.yaml, U/card.yaml, U3/card.yaml, U3/card-n7.yaml, U3/card-S-before.yaml, U3/card-S-after.yaml, U3/card-selfcheck.yaml, onboard/card.yaml, road/card-check.yaml, road/card-hook.yaml, road/card-nohook.yaml. The COORDINATOR line: the Lead (item 7).
- given: this part; the main draft section 3; arm.py; test_score.py `world`; N1's factory_build.py (`parse_digest`, `package_parts`, `CONFIG`, `PackageRefused`).
- non-goals: `tree_sha` and every fingerprint field but `package` unchanged; measuring records under measure/runs untouched; no card field but `factory:` changes; no package is built by N4.
- estimate: arm.py about 30 lines; tests about 35; cards 14 lines.
- Items:
  1. `factory_build()`: loads `<repo>/forge/tools/factory_build.py` by file path (`importlib.util.spec_from_file_location`, `module_from_spec`, `exec_module`), once, never by `sys.path` (C9); any error -> `Refuse("cannot load forge/tools/factory_build.py: <error>")`. Only free+factory calls it.
  2. `install_factory`: `digest = fb.parse_digest(out)` on `code == 0`; `ValueError` or nonzero -> `Refuse("factory install --digest gave no digest: <reason>")`.
  3. `package_exe(exe)` -> `p`: `p = Path(os.path.abspath(exe))`; `p.parent.parent.name != "bin"` -> `Refuse` (section 3 row 1); `cfg = json.loads(fb.CONFIG.read_text(encoding="utf-8"))`; `parts = fb.package_parts(cfg)` (`fb.PackageRefused` -> `Refuse(text)`); `extra = sorted(set(os.listdir(p.parents[2])) - set(parts) - {"bin"})`; `extra` -> `Refuse` (section 3 row 2). `check_factory` calls it right after its executable check, so the gate runs before any clone and in a dry run.
  4. `installed_exe(exe, work)`: `p = Path(os.path.abspath(exe))`; returns `Path(work, PKG, "factory", "bin", p.parent.name, p.name)`; not a file -> `Refuse("installed package lacks bin/<t>/<name>")`.
  5. `install_factory`: the `bins` list and its "one expected" refusal go; each `bins[0]` becomes `installed_exe(exe, work)`.
  6. The 14 cards: `factory:` -> `/home/user/mybooks-runs/packages/<label>/bin/linux-amd64/factory`, `<label>` `main` for the main checkout, else the worktree folder name (`t-10353PGG`, `t-10359PGG`, `series-before`, `series-after`); the trailing comment keeps its head words and adds `package: python -B <tree>/forge/tools/factory_build.py package <that folder> (C1-8)`. A label whose head predates N1 stays refused until the Lead assembles it (F8).
  7. COORDINATOR Measuring runs (the Lead's edit, replacing the `host` sentence): "A measuring run or a pilot story between releases starts on a fresh package: before its first story step the card's package folder `<copies_root>/packages/<label>` is removed and rebuilt by `python -B forge/tools/factory_build.py package <that folder>` in the run's tree (exit 1 or 2: the run does not start); its digest line stands in the hand-back (C1-8). The card's `factory:` names `<that folder>/bin/<os>-<arch>/factory`; arm.py refuses any other tree. A compare across this change needs `arm.py compare --allow package`." The `(case: ...)` tail stays.
- test: strongest first, test_score.py prepare world, door `prepare`:
  - fixture: `world`'s exe moves to `tmp_path/pkg/bin/linux-amd64/factory` (the card names it); FAKE's `install --digest` prints `D = "d" * 64` (a `noise` line first when FAKE_DIGEST_NOISE is set); `install --project` copies `$0` to each relative path of `$FAKE_BINS` (default `linux-amd64/factory`) under the installed `factory/bin/`; the `DIGEST1` assert reads `D`.
  - T1 `test_prepare_installs_the_card_target_of_a_package` (one table): FAKE_BINS = six targets (`windows-*/factory.exe`) -> 0, `free+factory` prepared; `go.mod` written into `tmp_path/pkg` -> 2 `is not an assembled package`, door in the output, FAKE_LOG holds no line (nothing ran); card `factory: <tmp>/flat/factory` -> 2 `is not <package>/bin/<os>-<arch>/<name>`; FAKE_BINS = `windows-amd64/factory.exe` -> 2 `installed package lacks bin/linux-amd64/factory`; FAKE_DIGEST_NOISE=1 -> 2 `gave no digest`. Each refusal leaves no `copies/r1/free+factory`.
  - T2 the existing prepare and launch rows green with the moved exe.
- red-before: after the test edit, base arm.py, `python -B -m pytest forge/tests/test_score.py -q -p no:cacheprovider -k package`: the six row exits 2 "installed package holds 6 factory executables, one expected"; the `go.mod` row exits 0 (base installs the source tree); the noise row exits 0 (last-line rule). Quoted.
- DoD: `python -B -m pytest forge/tests/test_score.py -q -p no:cacheprovider` and `python -B -m pytest forge/tests/test_arm_prepare.py -q -p no:cacheprovider` green; Grep `splitlines\(\)\[-1\]` in arm.py -> no digest read; Grep `^factory:` over measure/ -> 14 lines, none containing `/factory/bin/` (control: the same Grep on base finds 14 that do).

## 5. Readers of this part

Search as in the main draft section 5 (READER_ROOTS less RECORDS, -i).
- measure/tools/arm.py: importers in forge/tests (Grep `arm\b|import arm`: 6, test_arm_prepare.py and fixtures/refusing_arm.py among them) -- unchanged API (`install_factory` and `check_factory` keep their signatures; the new helpers are private); test_score.py (reaches `install_factory`; Grep `install_factory|free+factory|host_adapter` over forge/tests: test_score.py only) -- N4; measure/tools/seeded.py (`arm.compare`, `arm.fingerprint`) -- unchanged.
- forge/tools/factory_build.py: new reader arm.py, by path: `parse_digest`, `package_parts`, `CONFIG`, `PackageRefused` -- N1 ships them under these names (an edge for N1: no rename).
- forge/factory-build.json: transitive reader arm.py through `package_parts` -- unchanged; its `package` list now also decides what the arm accepts (one carrier, intended).
- the 14 cards: read by arm.py (`load_card` from the CLI argument; `factory` by `check_factory`, `install_factory`) -- N4; Grep `free-path/\w+/card|card(-[\w-]+)?\.yaml` -i over READER_ROOTS: 23 hits in 13 files, all under forge/specs/ (RECORDS), so no reader outside records (the hits are the positive control).
- test_score.py: pytest only -- unchanged.
- COORDINATOR.md Measuring runs: read by the Lead and every role at entry -- the Lead's line (item 7).
Blind spots (critic.md, Review form and plan gate):
- transitive readers: arm.py -> factory_build.py -> forge/factory-build.json; a change of the part list changes what the arm accepts.
- a built path or name: `<pkg>/bin/<t>/<name>` from the card; `<work>/.light-factory/factory/bin/<t>/<name>` built by `installed_exe` from install's layout; `<copies_root>/packages/<label>` written into the cards and the COORDINATOR line only.
- a pinned VALUE the plan changes: `DIGEST1` (test_score.py, N4); "one expected" (Grep: arm.py, this refusal and an unrelated fence refusal that stays).
- a short stem: `package` owes nothing.
- prose out of scope: forge/FACTORY.md free-path mentions (the free path concept, no card path) -- unchanged.
- stale base: the builder reads `git merge-base` at dispatch.

## 6. Forks of this part

- F5 What a measuring run installs. Today `factory/` whole (Go source, tests, go.mod, RULES.md), refusing more than one executable. (a) N4: the assembled package, any other tree refused by code (item 3); the Lead changes COORDINATOR Measuring runs; six builds per run start, and every `package` cell differs across the change, so `arm.py compare` across it needs `--allow package`; (b) keep measuring the source tree and state in COORDINATOR that it differs from the shipped one. Recommended and called: (a).
- F8 (new) Which cards move. The ruling names five; Grep finds 14 cards with `factory:`. (a) N4 re-points all 14 (the class, in N4's own reach): the eight worktree cards whose head predates N1 are refused at prepare until the Lead assembles a package for them, which needs the assembler at that head (a cherry-pick of N1 into that worktree); (b) N4 re-points the five `card.yaml` only; the nine others keep a source-tree path and item 3 refuses them at prepare -- the same outcome, but their `factory:` lines then name a tree the arm can never use. Recommended: (a). DECIDED by the Lead 19.12.2026: (a), the class in N4's reach.

## 7. Small choices closed

- C13 The gate sits in `check_factory`, before any clone and in a dry run, not after the install.
- C14 One package folder per card label under `<copies_root>/packages/`: two series at two heads never share a folder.
- C15 The gate compares top-level names only; file content and part presence stay with install and the assembler (one carrier each).
- C16 factory_build.py is loaded lazily, by free+factory only: a free arm never reads it.

## 8. Contradictions and analogs

- COORDINATOR Measuring runs prescribes `host` and a card names `factory/bin/...`: against one road -> F5, item 7.
- The ruling and the re-review count five cards; 14 carry `factory:` -> F8.
- Similar: other card readers of a factory path -- none (Grep, section 2); arm.py::tree_sha stays the `package` cell (main draft section 8).

## 9. Trail (one trail for both files)

Read (r1): recon 20261219-t-10521LOQ-release-package.md; factory_build.py; factory-build.json; release.yml; factory/START.md; factory/tools/install/install.go, tree.go, swap.go, state.go; install_smoke.py; test_install_smoke.py; test_factory_build.py; COORDINATOR.md (Package changes, Release, Dispatch form); factory/RULES.md; reviews/20261219-t-10525LOQ-install-smoke-review.md; part3b C4-14; frame spec section 1; mechanisms.json rows factory_build.py, factory-build.json, release.yml, ci:factory-build, install_smoke.py, ci:install-smoke; ci-jobs.json; owner-words W-565PGG, W-656LOQ, W-657LOQ; .gitattributes; universality.py::source_files; arm.py::install_factory.
Read (r2): the r1 draft; review t-10540LOQ; factory_build.py whole; test_score.py prepare world; arm.py::install_factory.
Read (r3): dispatch brief d393; re-review t-10547LOQ (whole); architect-queue-2 section L-393JGZ; the r2 draft (whole); factory_build.py (whole); install_smoke.py (whole); release.yml (whole); factory-build.json; root .gitattributes; test_factory_build.py FIXTURE_GO, BuildStory setUp and call; test_install_smoke.py::test_main_exit_codes; arm.py install_factory, check_factory, prepare; measure/free-path/onboard/card.yaml; test_score.py `world`; COORDINATOR Measuring runs.
Grep (r1): `func packageRoot|packageRoot\(`; `func installPackage`; `READER_ROOTS|RECORDS\s*=`; `blind spot|readers-search`; -i counts of `factory_build`, `factory-build\.json`, `release\.yml`, `install_smoke|install-smoke`, `gitattributes`; `PACKAGE_PARTS|package parts`; `factory-build/1`; `RELEASE_REF`; `bin` (.gitignore); `timeout|setup-go` (ci.yml); `timeout|runner` (ci.py); `START\.md|copytree`; `install|factory/bin|package` (arm.py); `factory:` (measure/free-path); `one expected|install_factory`; `arm\b|import arm`; `variety`, `^#|package|release` (frame spec); `C4-14`.
Grep (r2): `def test_ci_real_list_local_false_set`; `factory|install|DIGEST|def test_|FAKE`, `def armrun|^import|sys.path|DIGEST1` (test_score.py); `def install_factory`, `sys\.path|^import|^from|forge` (arm.py); `forge[/\\.]tools` -i; `def parse_digest|def clean_env|PACKAGE_PARTS` (install_smoke.py); `def call|class BuildStory|FIXTURE_GO|sys.argv|StringIO`; `"id": "(go-windows|install-smoke|factory-build)"`; `usage|argv|check` (ci.py); `filename\(|goos.{0,6}windows`; mechanisms.json release.yml row; `install.smoke|ci-jobs\.json` -i; `AR-(9|27|28)`; `ci-jobs` -i; `mechanisms\.json` -i; `symbolic|Symlink` (tree.go).
Grep (r3, main draft): `host_target` outside forge/specs and logs (4 files: factory_build.py, install_smoke.py, test_install_smoke.py, worklist.yaml); `factory` in .gitattributes (9 rows, 8 under `factory/`); `gitattributes` -i in forge/**/*.py (test_worklist.py only); `filename\(|compare\(` over forge/tools, forge/tests, forge/hooks, measure/tools (factory_build.py 4, install_smoke.py 1; arm.py::compare and its callers in test_score.py, test_seeded.py, seeded.py are another function); `\bG[1-9]\b` -o in the main draft (each once, in Revision r3); `[^\x00-\x7F]` (one `ä`); size: Grep `[\s\S]` multiline count (control: `[\s\S]{10}` gives a tenth).
Grep (r3, this part): `import price|^import|^from|def install_factory|def sh\b|one expected|splitlines\(\)\[-1\]|PKG\s*=|def tree_sha` (arm.py); `^factory:` over measure/ (14); `^copies_root:` count over measure/ (14 cards + project.yaml); `factory` -i in measure/mybooks/project.yaml (none); `\[.factory.\]|get\(.factory.` over forge/tools, hooks, tests, measure/; `factory["']?\s*[:=]|"factory":|install_factory|check_factory` in forge/tests/*{arm,score}*; `free\+factory|factory` in test_arm*.py (none); `FAKE|DIGEST1|exe = tmp_path|def world|factory:` (test_score.py); `free-path` -i outside records; `free-path/\w+/card|card(-[\w-]+)?\.yaml` -i over READER_ROOTS (23 in 13 files, all forge/specs); `except Refuse|class Refuse|rmtree\(arm|def prepare` (arm.py).
Glob: `factory/tools/install/*`; `factory/*`; `factory/*/`; `factory/bin/**/*`; `factory/{craft,data}/**/*`; `measure/tools/*.py`.
Not measured (no shell): Windows CRLF (checkout, Python stdout); CI time of six builds; dispatch.py counts (critic's run quoted); upload-artifact's default (critic's fetch quoted); red-before runs (builders quote them); `wc -c` of both files (the Lead's DoD run; my measure is the character count above).

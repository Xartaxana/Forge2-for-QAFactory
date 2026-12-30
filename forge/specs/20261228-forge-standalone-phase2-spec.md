# Phase 2: the forge's release (L-705ZSB, t-11357ZSB)

other-vendor: run 28.12.2026, one session, on cac7bc05; verdict and marks: `forge/specs/reviews/20261228-forge-standalone-phase2-spec-other-vendor-review.md`
other-vendor: the whole phase, run 28.12.2026 after N6, three sessions, on 7605a034f; verdict and marks: `forge/specs/reviews/20261228-forge-standalone-phase2-other-vendor-review.md`; 13 real, their homes named in the marks
Память: состав поставки форджа; сборка выпуска; подключаемые части; журнал изменений / release composition; release build; optional parts; changelog; manifest -- ничего о выпуске форджа (совпадения только о пакете фабрики)
designer: this file; the Lead applied the fixes of both reviews (the critic's: `forge/specs/reviews/20261228-forge-standalone-phase2-spec-review.md`)
manifest-skip: line-level readers of moved tools -- section 11 names the files; each builder greps the names again at its base

Brief: `forge/specs/20261228-forge-standalone-phase2-brief.md`; its ten rulings are fixed. Base: main with N14 (read in `C:/QAFactory/forge2-wt/t-11354ZSB`). Paths are from the repository root.

## 1. Scope, invariants, checks

| # | Invariant | Held by |
| --- | --- | --- |
| R1 | A release is a function of one commit: the working tree, the system and line-end settings do not reach it. | Section 3: every byte is read from the commit |
| R2 | No list of the core is kept by hand. A file no part names is core. | Section 3, step 3 |
| R3 | The core runs with every part absent. | CI row `release-tree-core` |
| R4 | One packer form (axis 1). The checks of the output folder, the staging and the rename have one carrier, used by the factory's package and by the forge's. | `factory_build.py::place_of`, `::staged` |
| R5 | A file changed by a project can be told from one that was not. | The manifest: path, digest, part |
| R6 | This repository works as before in every commit. | Each node moves a tool with its callers, tests and rows |

variety: none -- the factory's package does not change. For the forge the question is "a project without X"; section 7 answers it.
Factory lines (ROLES.md): nothing under `factory/` changes and `package` keeps its output, so `project differs:` and `free agent:` are not owed.
Siblings, axis 1: covered. `install_smoke.py` calls `factory_build.package`, unchanged. `replay.py::template` copies part of a tree to drive two checkouts: no release.

Checks added, owner and class: the build's data, part rows, manifest -- data (code), shape and xref; `VERSION` against the changelog and the tag -- data, xref; the description is there -- data, presence (its content: a role's judgment); the `release-tree*` rows -- data, presence; the owner records read and the push -- intent (the person), safety, no code.

## 2. Composition

A **part** is a group of files a project may leave out. Everything else is the core.

| Candidate | Verdict | Without it a project loses | Files | Key |
| --- | --- | --- | --- | --- |
| API connection | part `api` | sessions on another model paid by an API key | `forge/tools/chat_gateway.py`, `forge/tests/test_chat_gateway.py`, `forge/api.md` | none (fork F3) |
| Other vendor's adapter | part `other-vendor` | the second critic by Codex; the skill then skips the step and says so (`other_vendor.py::adapter`, exit 2, already built) | `forge/tools/codex_arm.py`, `tree_tools.py`, `forge/tests/test_codex_arm.py`, `test_tree_tools.py`, `fixtures/codex_stand.py` | `other_vendor_adapter` |
| Counting tool of the calibration | core | the numbers of the weekly reading, by hand instead | `forge/tools/calibration.py` and its two tests | `calibration_tool` |
| Board | core, no choice | -- : `worklist.py` imports `board.answers`, so the work list does not load without it | `forge/board/` | `board_areas` |
| Mod `cost-band` | core, asleep | nothing until a person installs the plugin | `forge/mods/`, `band.py` | `price_module`, `rates` stay null; the band then says there is no price module |
| Model of the writers | stays here (fork F2) | a proof that the locks of the stores hold; needed by whoever changes the locks | `forge/models/`, `tlc.py`, `replay.py`, `test_writers_model.py`, `test_tlc.py` | none |
| Role exams | stay here | comparing models on seeded tasks; they need `measure/` and the owner's word | `measure/tools/seeded.py` and its data | none |

A part depends on the core alone. A part that would need another part is folded into it, so part rows have no `needs` field. This holds today only after N5: `codex_arm.py` imports `arm.py`, which imports `chat_gateway.py`.

Tools and tests of parts stand flat in `forge/tools/` and `forge/tests/`: a folder per part would need new import paths and `code` rows.

**What general text assumes.** Core text names a part by its key or its name, never by a path; `refs.py check` in `release-tree-core` shows a breach. Rows of `forge/mechanisms.json` for absent files are only printed as `ignored` (`size_ratchet.py::owed`) and may stay in the general table.

**What stays under `measure/`:** `arm.py`, `collect_rank.py`, `price.py`, `score.py`, `seeded.py`, their tests, runs and data.

## 3. The build command

`python -B forge/tools/forge_build.py build OUT [--without PART]... [--against CHECKOUT]`
`python -B forge/tools/forge_build.py prove [--without PART]... [--no-tests]`

New file `forge/tools/forge_build.py`, a project file (only the forge's home releases). `import factory_build as fb`, as `install_smoke.py` does. Exit codes as in `factory_build.py package`: 0 done, 1 refused, 2 cannot build here. Every refusal is one line on stderr and ends with `; door: <act>`.

**Shared code.** `factory_build.py::package` is split and its behaviour kept:
- `place_of(out, root)`: the three checks of today (exists, parent is no folder, inside the repository), same texts and order; returns the absolute path.
- `staged(out, fill)`: makes the hidden folder beside `out`, calls `fill(stage)`, renames, removes the stage in `finally`, returns what `fill` returned. The texts of its two refusals stay.
- `package` calls `package_parts`, `place_of`, the toolchain and host checks, then `staged` with today's body. `test_factory_build.py` stays green with no expected text changed: that is the proof.

**Data:** `forge/forge-build.json`, one row per thing. No key has a default; an unknown or missing key is exit 2. The files cut at their marker, and the marker, are not repeated here: `ties.BLOCKED` and `ties.HEAD_LINE`.

```json
{"schema": "forge-build/1",
 "add": [
  {"from": "factory/data/secret-patterns.yaml", "to": "forge/secret-patterns.yaml", "part": "core"},
  {"from": "forge/project/LICENSE", "to": "forge/LICENSE", "part": "core"},
  {"from": "forge/project/LICENSE", "to": "LICENSE", "part": "page"},
  {"from": "forge/project/first-page.md", "to": "README.md", "part": "page"}],
 "parts": [
  {"id": "api", "gives": "a session on another model, paid by an API key", "files": ["forge/tools/chat_gateway.py", "forge/tests/test_chat_gateway.py", "forge/api.md"], "keys": {}},
  {"id": "other-vendor", "gives": "a second critic by another vendor's program", "files": ["forge/tools/codex_arm.py", "forge/tools/tree_tools.py", "forge/tests/test_codex_arm.py", "forge/tests/test_tree_tools.py", "forge/tests/fixtures/codex_stand.py"], "keys": {"other_vendor_adapter": "forge/tools/codex_arm.py"}}],
 "must": ["forge/docs/README.md"],
 "next": ["<the steps of section 5>"]}
```

`page` marks the release repository's own front, which phase 3 never installs into a project. The license stands in `forge/project/` here because it names the owner, which `ties.py` refuses in a general file; `forge/LICENSE` keeps the notice with every installed copy, as MIT asks.

**Functions of `forge_build.py`:**

`HEAD` is resolved to its full commit id once, at the start of `build`; below `HEAD` means that id, so a commit another session makes meanwhile reaches nothing.

1. `settings(root)` -> the data file, `project_files`, `forge/VERSION` and `forge/CHANGELOG.md`, all read at `HEAD` (`project.read(root, ("project_files",), HEAD)` for the first list; `git cat-file` for the rest). It judges the shape and the version.
2. `listed(root)` -> `{path: (mode, blob)}` from `git ls-tree -r -z --full-tree HEAD`. Names are decoded as UTF-8 from the raw bytes, so a Cyrillic name needs no quoting rule.
3. `chosen(listed, held, data, without)` -> `[(path, mode, blob, part)]`, sorted by path. General = covered by `ties.GENERAL` and not by `project_files` (`project.covers(held, path)`); a tracked file in neither is refused. Then the parts by exact path, then `add`. Pure function: no file, git or clock.
4. `contents(root, blobs)` -> `{blob: bytes}` through `secret_scan.blobs`, the reader that refuses a missing blob; its `Cannot` becomes exit 2.
5. `shaped(path, raw)` -> the bytes; for a path in `ties.BLOCKED`, everything up to and including the marker line, so that a project has the place for its own lines.
6. `digest_of(rows)` -> sha256 over one record per file in path order: path, NUL, `1` or `0` for executable, NUL, sha256 of the bytes in hex, LF. The manifest itself is not in it.
7. `manifest(...)` -> section 4. `build(root, out, without)` writes all through `fb.staged` in `wb` mode and sets the executable bit where the system has one.
8. `against(rows, checkout)` -> what differs (below). `prove(...)` -> section 6. `main(argv)`.

**Output of `build`.** stdout: one line, the digest. stderr, each line only when it holds:
- `version <v>, commit <12 hex>, <n> files, parts: <ids | none, the core alone>`
- `not in the build, HEAD is built: <n> changed or untracked files of the release: <first five>`
- `absent: forge/docs/README.md: this is legal only with a pre-release mark`
- `versions of <checkout> not judged: no --against`
- the lines of `next`, for the full build only

**`--against CHECKOUT`.** CHECKOUT is the top of a git checkout, else exit 1 before anything is built. The tool compares `git ls-files -s -z` there with the built files, by bytes and by the executable bit of the index, and prints `A`, `D`, `M` (`M mode` when only the bit differs) with the path, the three counts, and one `git update-index --chmod=+x -- <paths>` line, since a commit made on Windows loses the bit. It changes nothing there.

## 4. Manifest, version, changelog, first page, description

**Manifest**, `forge/manifest.json`, written by the build alone; it never exists here.

```json
{"schema": "forge-manifest/1", "version": "1.0.0-alpha.1", "source": "<40 hex of the commit>", "digest": "<64 hex>",
 "parts": [{"id": "api", "gives": "...", "keys": {}}],
 "files": [{"path": "forge/tools/words.py", "sha256": "<64 hex>", "part": "core"},
           {"path": "forge/hooks/git/pre-push", "sha256": "...", "part": "core", "exec": true}]}
```

A row of a cut file has `"until": "# project lines"`: its digest is that of the bytes up to and including that line, in the release and in a project alike. No such line in the project's file: the project changed it.

UTF-8, `ensure_ascii=False`, `files` one per line and sorted by path, LF. `parts` lists only the parts in this build. How phase 3 reads it (always the manifest that stands in the project, never the incoming one: only it tells a file a person removed from a part that was left out; a file renamed between releases is a removal and an addition):

| In the project | Means |
| --- | --- |
| bytes give the listed digest | not changed: may be replaced |
| bytes give another digest | the project changed it |
| the digest matches only after CR LF is folded to LF | not changed, the checkout converted line ends |
| absent | removed there by a person; a part this build left out has no rows here |
| a file under `forge/` that is not listed | the project's own |

**Version.** `forge/VERSION`, one line, `1.0.0-alpha.1`. General, so it ships. Form: `<n>.<n>.<n>` with an optional mark `-<word>[.<word>]*` of `[0-9a-z]`. Readers: `forge_build.py`, `start_project.py` (prints it), phase 3. The mark goes only with the owner's word in phase 5; no code guards that, since the push itself waits for her word (discipline; detector: the diff of `forge/VERSION` in review).

**Changelog.** `forge/CHANGELOG.md`, general. `# Changelog of the forge`, then `## <version>` headings, newest first, each with lines `- <what changed for a project that has the forge>`. The Lead writes the section when it raises `VERSION`, from the landings since `source` of the last released manifest. The build refuses when the first `## ` heading is not `VERSION`, or nothing stands under it. The first section says that it replaces v0.9.0 whole.
Row for the register in `forge/siblings.md`: `| forge/CHANGELOG.md | the Lead at each raise of forge/VERSION; the build refuses another top section |`.

**First page.** `forge/project/first-page.md`, written by hand, ships as `README.md`. The command `product_docs.py readme` is not taken: it builds a page beside a package folder and moves links into that folder. Its link reader is taken: the build calls `product_docs.relink(text, path, "", names)` with the release's files and folders as `names`; `ratchets.Refuse` becomes a refusal with exit 1. At most 60 lines: what the forge is, what it needs (git, Python 3.12, Claude Code or Codex), the start in three commands, the parts, links to the changelog, the description (from the node that brings it) and the license; no version number.

**Description of the mechanisms (L-707ZSB).** Place: `forge/docs/`, entry page `forge/docs/README.md`, general, so it ships with no row. The check is `must`: absent and the version has a mark -> the line above, exit 0; absent and no mark -> refused.

## 5. A release, step by step (the texts of `next`)

A published release is the full build: `--without` serves the proof and a trial.

1. The Architect has read `forge/forge-words.yaml` whole: those words will stand in a public repository.
2. The owner gives the word for this version.
3. In a fresh clone of the release repository, its tags with it: `build OUT --against CHECKOUT` first, then in the clone `git rm -r -q .`, copy the content of the built folder in, `git add -A`, run the printed `update-index` line.
4. One commit: `forge <version>`, a line `owner-word: <words> <date>`, a line `digest: <64 hex>`. After the commit and before the tag `build OUT2 --against CHECKOUT` runs from the same commit here: its three counts are 0 and no line says that the checkout is dirty, else no tag and no push. The tag `v<version>`. Then the push.

`forge/project/PAGES.md` gains one line (Q5): "A forge release: `forge_build.py build OUT --against CHECKOUT`, then the steps it prints; each push to that repository waits for the owner's word at that moment. (discipline; no detector)".

The release repository gets no workflow (why the start writes it): with no `project.json` its checks would be red. The proof runs here, on the same commit.

## 6. The CI rows and `prove`

`prove` does what the measurement did, in a temporary folder outside the repository, and removes the folder at the end:

1. `build`.
2. In the folder: `git init -q -b main`, a local name and mail, `start_project.py --session prove-session-0001 --chat-language en --product Bakery`, one commit.
3. The eight commands of the N14 spec, section 2 (`CHECKS` in the code): exit 0 each.
4. `python -B -m pytest forge/tests -q -p no:cacheprovider -n auto --dist loadfile`, unless `--no-tests`.

A red step of 3 or 4 does not stop the rest; its last 60 lines are printed; a green step prints its last line, where a check says what it did not judge. Exit 1 when any is red, 2 when the build cannot be made. The environment loses every `GIT_*`, `FORGE_BASE` and `FORGE_SESSION`.

Rows in `forge/project/ci-jobs.json`, `card` L-705ZSB, `state` built, `local` false, `setup` ["pip"], no `group` (each its own entry, beside the others):

| id | command | runner |
| --- | --- | --- |
| `release-tree` | `python -B forge/tools/forge_build.py prove` | the default |
| `release-tree-core` | `python -B forge/tools/forge_build.py prove --without api --without other-vendor` | the default |
| `release-tree-windows` | `python -B forge/tools/forge_build.py prove --no-tests` | `windows-latest` |

Event: that of the whole list, every pull request and push to main, so a general test that calls a project's tool is caught where it comes in (ruling 10). Price: about two minutes on Linux, measured, two entries in parallel; Windows two minutes, estimate.

**Windows faults of the measurement.** Fixed in N1: the two of two drives, in `words.py` and in `test_mutate_once.py`. Named and left: the fixture of `test_ratchets_root.py`, the three known reds. They are faults of tests, the same here, where the suite runs on Linux only. So the Windows row proves the start and the checks, without the tests.

## 7. What a new project gets

By `start_project.py`, unless said otherwise.

| Thing | How | Without it |
| --- | --- | --- |
| Secret table | a file of the release, `forge/secret-patterns.yaml`; `VALUES["secret_patterns"]` names it | the commit hook refuses every commit |
| CI | `.github/workflows/ci.yml`, a new target, written from the shipped `forge/start/ci.yml`; a `ci.yml` that stands already is the project's own and is not touched: the forge's is written as `.github/workflows/forge-ci.yml`, and the closing text says so in one line | nothing judges a push |
| `code` | `[{"path": "forge/tests", "uses": ["tests"]}]` | the row `tests` has no value for `{tests}`: exit 3, red on Actions for ever |
| `calibration_tool` | `forge/tools/calibration.py` | the weekly reading is by hand |
| Keys of parts | from the manifest: a part whose files all stand sets its `keys` | the person writes them by hand |
| `forge/remote.json` | with `--origin URL`: `origin`, `measure_cleared: null`, `old_roots: []`, the three keys `pre-push` requires | the push hook refuses; the closing text names the flag's form and the three keys |
| Board publishing | never; nothing in the release does it | the owner adds her own workflow |

**One text for two workflows.** Here the Go steps of `ci.yml` and their comment go between the lines `# project lines` and `# end of project lines`. One test in `test_home.py`: our `ci.yml` without those blocks equals `forge/start/ci.yml` byte for byte; else a repair of `all-green` would reach one of the two.

**Host files.** `AGENTS.md`, `CLAUDE.md`, `.claude/settings.json` and all of `.codex/` are the forge's and ship as they are; the model line is a default the project may change. `.gitignore` and `.gitattributes` are the forge's above their marker, this project's below it (`ties.BLOCKED`).

**Order of the targets:** `.github/workflows/ci.yml` and, when asked for, `forge/remote.json` stand before `project.json`, which stays last. `ci.yml` alone of the targets may stand already (the row CI above); it and `forge-ci.yml` both there: refused as any target that stands. The closing text drops the line about the secret table when the file is there, prints the version, and prints the parts line once.

| `forge/manifest.json` at the start | Outcome |
| --- | --- |
| there, sound | `parts: api, other-vendor`, or `parts: none, the core alone` |
| absent | no part key is set; `parts not judged: no forge/manifest.json, this copy is no release`; exit unchanged |
| empty, cut, not JSON, another schema, a key that `project.KEYS` does not have | refused, exit 2, nothing written; door: take the release again |
| a part with some of its files gone | its keys stay null; `part <id> is not whole: <path> is gone` |
| a part with all of its files gone | left out: its keys stay null, it is not named in the parts line |
| gone between the look and the write | not met: it is read once, in `judge` |

`--origin`: not a URL or `git@host:path` form, or a URL that holds a user name and password: refused in the common list of problems. Not given: no file; never guessed from `git remote`, which may be the release repository.

**The API part in use.** `chat_gateway.py` needs the standard library alone; port, upstream, the name of the key's variable and a log path are options. `forge/api.md` (at most 50 lines) gives `serve`, `ready`, `stop`, the variables that point a session at the port, and a log path that `.gitignore` already keeps out, `logs/budget/gateway.jsonl`. The key is only ever in the environment. The exact variables, and whether the model aliases of the role files reach the upstream, wait for Q4.

**A project of another kind:**

| It has no | Outcome |
| --- | --- |
| measuring folder | `measure_root` null, as today; `api` and `calibration` do not ask for it |
| Codex | part `other-vendor` left out or its key null: `other_vendor.py` says so, exit 2, no session |
| API key | `serve` refuses with exit 2 and names the variable; nothing else reads the part |
| English chat | `--chat-language`; the build and the manifest hold no chat text |
| an empty place for `ci.yml`: it has a workflow of that name | the forge's stands beside it as `forge-ci.yml` |
| GitHub | `ci.yml` lies unused; `ci.py --local` runs the quick rows, `ci.py` without the word all of them |
| any part | R3: the core alone, said once by the start |

## 8. Edges

| Edge | Outcome | Protects |
| --- | --- | --- |
| Dirty tree; an untracked general file | HEAD is built, exit 0; the files left out are counted and named | R1 |
| A tracked file missing on disk | no effect, its blob is read | R1 |
| A blob git cannot give (a shallow or partial clone) | exit 2, the path named; door: fetch it | R1 |
| No git, no HEAD | exit 2, git's first line | R1 |
| An object replaced by `git replace` | no effect: the commit's own object is read | R1 |
| A commit lands here while the build runs | the build stays at the commit it resolved at its start, and names it | R1 |
| OUT present, an empty folder or a dangling link included; its parent absent; OUT inside the repository | refused by `place_of`, today's texts | R4 |
| The build is cut | the hidden folder beside OUT may stay, OUT never half-made | R4 |
| OUT is made by another run before the rename | refused by `staged`, today's text | R4 |
| A part switched off that another needs | cannot arise: section 2; a breach is red in `release-tree-core` | R3 |
| `--without` a word that is no part, or `core`, `page`; the same part twice | exit 1, the known parts named; as once | R2 |
| A file named by two parts | exit 2, file and both parts; door: fix the data file | R5 |
| A file named by none | core | R2 |
| A tracked file outside `ties.py::GENERAL` and outside `project_files` (a new top-level file) | exit 2, the path; door: name it in `project_files`, or add its folder to `GENERAL` | R2, R5 |
| A part's `keys`: a name `project.KEYS` does not have, or a value that is no file of that part; a part with no files | exit 2, the part and the key; door: fix the data file | R5 |
| A part's file that is absent at HEAD, or is a project file | exit 2, the path; door: fix `project_files` or the part | R3, R5 |
| `add.from` absent; `add.to` that is a general file, stands twice, is `forge/manifest.json`, or is a folder of another built file (or has one as its folder) | exit 2, the path | R5 |
| The marker of a cut file absent or standing twice; its file absent | exit 2: never a guess what is the project's | R1 |
| A link (mode 120000) or a submodule (160000) among the chosen files | exit 1, the path; door: replace it by a file | R5 |
| A path outside (`..`, a drive, a leading `/`, a backslash) in the data file | exit 2 through `project.KEYS`' own path judge `project._path` | R4 |
| Two names that differ only by case, or by a trailing dot or space, in any folder part | exit 1, both named (`fb.host_name` per part): Windows would keep one | R5 |
| A Cyrillic name (`forge/board/Открыть доску.cmd`) | shipped, in the manifest as it is written; both rows prove it | R5 |
| A name OUT's system cannot write | exit 1, the path; nothing at OUT | R5 |
| Line ends | the blob's bytes; `core.autocrlf` is never applied | R1 |
| Two builds of one commit, on two systems | equal by construction; the digests are compared once (Q2) | R1 |
| Two commits with equal general files | equal digest, `source` differs | R5 |
| `VERSION` absent, empty, two lines, another form | exit 2, the form named | R5 |
| The tag `v<version>` exists in CHECKOUT | exit 1; door: raise `forge/VERSION` and the changelog | R5 |
| CHECKOUT not given; this repository; dirty | the tag not judged, said; exit 1, its `v*` tags are the factory's; its tracked names with bytes from its disk, said | R5 |
| A file of this project named by a general file | not judged here: `ties.py --home` is red on it in the same CI run | R3 |
| The first page links to a file that a left-out part holds | judged against the full build only; with `--without` the page's links are not judged | -- |

## 9. Tests

`forge/tests/test_forge_build.py`, a project file. World: a scratch repository with an invented data file, eight files and one commit. Strongest first.

| Test, rows | Expected | From |
| --- | --- | --- |
| `test_build`: the whole tree | the exact set of files, parts, `exec`; a cut file ends at its marker, and a line added below it leaves the digest of the part above equal; every digest recomputed by the test from the bytes; stdout is the one digest line | section 4 |
| `test_same_commit_same_bytes`: dirty file, untracked file, deleted file, `core.autocrlf=true` | the digest of the clean build each time; the first three also named on stderr | R1 |
| `test_refused`: a table, one row per refusal of section 8 | exit, the path, one line, `; door:`; nothing at OUT and no stage left | section 8 |
| `test_chosen`: by two parts, by none, `--without` each | parts per file, or the refusal | R2, R5 |
| `test_version_and_changelog`: absent, two lines, other heading, empty section, tag taken; `must` absent with a mark and without | exit and text | section 4 |
| `test_against`: one file added, gone, changed, executable | the four lines; the checkout's `git status` unchanged | section 3 |
| `test_prove_names_the_red_step`: a tree whose one check exits 1 | exit 1, its name, the later steps ran | section 6 |

| Elsewhere | Expected | From |
| --- | --- | --- |
| `test_factory_build.py`, whole | unchanged and green | R4 |
| `test_start_project.py`: manifest states (the table of section 7), `--origin` good, with a password, no URL, absent; the list of targets; a `ci.yml` of the project's own: unchanged byte for byte, `forge-ci.yml` written, exit 0 | the outcome of each row | section 7 |
| `test_home.py`: the two workflows | equal but for the marked blocks | section 7 |
| `test_words.py`: `carrier_name` with a root on another drive | the repo-relative name; None outside | N1 |
| `test_calibration.py`: code folders from an invented `code` key | the rows of that key alone counted | N4 |

## 10. Nodes

One at a time, in this order; each lands before the next begins. Every node: `tier: builder`, `axis 1: covered`, and in its DoD (`B` = the base):
`refs.py check --base B`, `words.py check`, `ties.py --home --base B`, `project.py check`, `size_ratchet.py --base B`, `vulture_ratchet.py`, `clone_ratchet.py`, `ci.py --local --head HEAD`: exit 0; the touched test files green but the known reds of this machine.

Moved files (a general file citing a project's record is red): the builder takes the id out, keeps the words, and writes `- <file>::<name>: <id>` under `## Tools` in `forge/rule-origins.md`. Known: `chat_gateway.py` W-357; `codex_arm.py` W-822CWD twice, D-100CWD; `calibration.py` D-48HOU; W-355 in the mechanism row of the gateway, W-365 and W-784CWD in that of the adapter; the tests are to be read. The text of a moved mechanism row is cleaned as the file is, the word `measure` too, and test data named after this project gets invented names.

### N1. What is left of the measurement

Its two causes are closed in N14's branch: the rows that call `carry.py` stand in `test_carry.py`, `replay.py` writes the rows of its throwaway list itself.

owns: `forge/tools/words.py`, `forge/hooks/git/pre-push`, `forge/hooks/session_start.py`, `forge/tests/{test_refs,test_words,test_mutate_once,test_home,test_hooks,test_start_tools}.py`, `forge/carriers.json`, `forge/project/{project,ci-jobs,mechanisms,carriers}.json`, `forge/ci-jobs.json`, `forge/mechanisms.json`, `forge/TESTING.md`, `forge/project/PAGES.md`
estimate: 8 code lines, the rest moves

- Two drives (Q6, answered): `words.py::carrier_name` holds a token that lost its drive letter (`/repo/forge/x.md`), and `os.path.relpath` reads it on the drive of the current folder. The name gets the drive of `root` before `relpath`: `os.path.splitdrive(os.path.abspath(root))[0] + name`. Test: root `Z:/repo`, the token `/repo/forge/x.md` with a line number after it -> `forge/x.md`, the same of `/other/x.md` -> None; Windows only, since a drive exists there alone.
- `test_mutate_once.py`, the word `OUTSIDE`: its `relpath` runs only in the row that uses the word, to a file beside the scratch tree, never to the runner on another drive.
- Fork F2 (a): `project_files` gains `forge/models/**`, `forge/tools/tlc.py`, `forge/tools/replay.py`, `forge/tests/test_writers_model.py`, `forge/tests/test_tlc.py`. `project_files` also gains `visual/**`: a README and nine pictures of the factory, which no check sees. The CI row `tlc` and the mechanism rows of these files (`tlc.py`, `replay.py`, `joint.json`, `ci:tlc`, those that exist) move to the twins byte for byte, but for a word of `ci:tlc` that names the general CI list. The two lines of `TESTING.md` on `tlc.problems` and `replay.trace_problems` move to the list of the same name in `PAGES.md`.
- `forge/carriers.json` and its twin gain the field `writer`, `hand` or `tool`, in every row, and the row of the plan and spec files names the path `forge/specs`: without the field the start prints `dirty hand files: unknown` in every project. A row in `test_home.py` reads both files.
- `pre-push`, `RELEASE_REF`: a release under another name goes out today with no owner's word (run: tag `1.0`, tag `release-1.0`, branch `release/1.0`). Held from now on: a tag that begins with `v`, with a digit or with `release`, and the branches `release`, `release/<x>` and `release-<x>`. Rows in `test_hooks.py`: `refs/tags/1.0`, `refs/tags/release-1.0`, `refs/heads/release/1.0` refused; `refs/tags/x1` and `refs/heads/released` pass. The paragraph of `forge/docs/README.md` on a push follows it when the page is in main.
- `session_start.py`, the worktree rows: a long path loses its end, so five worktrees printed one path. It keeps its last 60 characters behind `...`; a test row with two long paths that differ at the end.
- DoD also: `ci.py check --base B` exit 0 (no built row is gone); the start hook's line `dirty hand files:` in a scratch project.
- otherwise: a general test met that needs a moved file -> moved in the same way and named in the report.

### N2. The build

owns: `forge/tools/{forge_build,factory_build,start_project}.py`, `forge/forge-build.json`, `forge/project/{project,mechanisms}.json`, `forge/project/{LICENSE,first-page.md,PAGES.md}`, `forge/{VERSION,CHANGELOG.md,siblings.md,mechanisms.json}`, `.gitignore`, `.gitattributes`, `forge/tests/{test_forge_build,test_start_project}.py`
estimate: 230 code lines (190 in `forge_build.py`, 25 changed in `factory_build.py`), 170 test lines

- Sections 3, 4 and 5. `parts` is `[]` in this node; the rows come with their files (N4, N5).
- `project_files` gains `forge/forge-build.json` (beside `forge/factory-build.json`: a twin's cost row may not name a file under `forge/project/`), `forge/tools/forge_build.py` and `forge/tests/test_forge_build.py`; the rest it adds stands under `forge/project/`.
- `start_project.py`: `VALUES["secret_patterns"]` is `forge/secret-patterns.yaml`; the line about bringing the table is printed only when the file is not there.
- `LICENSE`: the text of the release repository's `LICENSE`, brought by the Lead in `given`.
- **Measured in this node (Q2):** the Lead runs `build` of the node's commit on both systems on Actions; the digests go to `forge/specs/recon/`.
- otherwise: a general file the build meets in no edge row -> it ships as core.

### N3. The proof on Actions

owns: `forge/tools/forge_build.py`, `forge/tests/{test_forge_build,test_home}.py`, `forge/project/{ci-jobs,mechanisms}.json`
estimate: 60 code lines, 30 test lines

- `prove` and the rows `release-tree` and `release-tree-windows` of section 6. The row of the core comes with the first part (N4). The new rows join the lists of `test_home.py::test_ci_real_list_local_false_set`: every row the set, the Windows row the list of runners too.
- DoD also: both rows green on the node's pull request, the link in the report.
- otherwise: a red test on Linux that is neither of the two causes -> named to the Lead, not worded away.

### N4. The API part and the counting tool

owns: `forge/tools/{chat_gateway,calibration}.py`, `forge/tests/{test_chat_gateway,test_calibration,test_calibration_signature,test_home}.py`, `forge/api.md`, the five old paths under `measure/`, `measure/tools/{arm,seeded}.py`, `measure/tests/test_seeded.py`, `measure/seeded/EXAMS.md`, `forge/forge-build.json`, `forge/project/{project,mechanisms,ci-jobs}.json`, `forge/mechanisms.json`, `forge/baselines/`, `forge/rule-origins.md`
estimate: 20 code lines changed, the rest moves; given: Q4; a decision record of the Lead for the seven renamed vulture keys of the gateway

- `git mv` of the two tools and three tests. `arm.py` puts `forge/tools` on `sys.path` before `import chat_gateway`, as `calibration.py` does today; `calibration.py` drops its insertion.
- `calibration.py::CODE_ROOTS` goes: the folders are the `code` rows with the word `ratchet`, read by `project.read` and `project.paths`; no such row: row 2 prints `unmeasured: no code row with the word ratchet`, and row 8 is counted as before. The data file absent or broken: row 2 prints `unmeasured: ` and the reader's first line. `calibration_tool` gets the new path.
- The moved tests: `test_chat_gateway.py` puts `forge/tools` on `sys.path`, not `measure/tools`. In `test_calibration.py` the check of the real `code` rows against `CODE_ROOTS` goes with the constant; in its place an invented `code` key with a row `ratchet`, a neighbour whose name only starts the same (`tools` and `toolshed`) and the case of no such row. The fixture of `test_calibration_signature.py` gets a data file with a `ratchet` row, so that it still reaches the git log.
- `seeded.py::ALWAYS` gains the two tools and the two calibration tests, so an examined role sees no more than today; `test_chat_gateway.py` is in it already under its new path.
- The part row `api`, the CI row `release-tree-core`, its id also in the set of `test_ci_real_list_local_false_set`.
- Baseline rows are keyed by path: the keys are renamed, the values kept; the commit carries a `ratchet-raise:` line for each of the seven, with that record.
- DoD also: `calibration.py --since <the last reading>` before and after, on one commit's journals and with nothing written between: equal output; the test files of `arm.py` and `seeded.py` green; `chat_gateway.py serve` against a local stub in a folder without `measure/`.

### N5. The adapter of the other vendor

owns: `forge/tools/{codex_arm,tree_tools}.py`, `forge/tests/{test_codex_arm,test_tree_tools,test_home}.py`, `forge/tests/fixtures/codex_stand.py`, `measure/tests/test_codex_arm_launch.py` (new), the four old paths under `measure/`, `measure/tools/seeded.py`, `measure/tests/test_seeded.py`, `measure/seeded/EXAMS.md`, `forge/forge-build.json`, `forge/project/{project,mechanisms,ci-jobs}.json`, `forge/mechanisms.json`, `forge/baselines/`, `forge/rule-origins.md`
estimate: 25 code lines, the rest moves

- `import arm` goes. Only three small functions of it are used: `sha`, `shown`, `strict_loads`. `codex_arm.py` gets its own `sha` and `shown`; `strict_loads` is `json.loads` with `ratchets.one_object` and `ratchets.no_constant`, the hooks `arm.py` itself uses through `price`.
- `test_codex_arm.py` is split. The rows that need `arm.py` (`test_launch_scores_only_the_ids_of_the_records_and_the_reroute`, `World.spec`) go to the new file, which takes `world` and `template` from `test_codex_arm`. `status()` goes; its one other caller asserts a non-zero exit and an `error` in the document. `codex_stand.py` leaves `project_files` and joins the part's `files`.
- `other_vendor_adapter` gets the new path; the part row `other-vendor`; `--without other-vendor` joins the command of `release-tree-core`; `ALWAYS` gains the two tools and their tests.
- The adapter's digest (`codex_arm.py version`) changes with its bytes: said in the report, no exam is run.
- DoD also: `test_home.py` rows of the adapter green; `grep -n "import arm\|measure" forge/tools/codex_arm.py forge/tools/tree_tools.py`: nothing.
- otherwise: a fourth name of `arm` met -> its function is copied if it is under ten lines, else back to the Lead.

### N6. The start of a project

owns: `forge/tools/{start_project,forge_build}.py`, `forge/start/ci.yml`, `.github/workflows/ci.yml`, `forge/tests/{test_start_project,test_home,test_forge_build}.py`, `forge/tools/{ci,crap_ratchet}.py`, `forge/tests/{test_code_key,test_ratchets}.py`, `forge/mechanisms.json`, `forge/rule-origins.md`
estimate: 75 code lines, 60 test lines

- Section 7: the two targets, `--origin`, `code`, `calibration_tool`, the keys of parts, the closing text. `project_files` of `VALUES` gains `.github/workflows/**` and `forge/remote.json`; `product_scope` becomes `project`, the id of the one board area: with null a person's word about the product, an answer on the board too, can only be stored as `unknown`. The line on the secret table says when the check begins: git runs the forge's commit and push checks after the first session start has set `core.hooksPath`; a commit made before it is not checked.
- `ci.py::commands` (Q3), never `fill`, which `crap_ratchet.py` and the feeds call too: `{base}` stands in the row's command, no base was resolved and HEAD is a commit with no parent -> the row's command becomes one that prints `not judged: the first commit has no base` and ends with 0. Any other missing value stays exit 3, red on Actions: a shallow clone, no HEAD. A base given that is no commit stays exit 2 for the whole run (`base_for`). No parent is read from the raw commit (`git cat-file commit <head, or HEAD>`: no `parent` line in its header), never from `HEAD^`, which a shallow clone hides. Test rows: a root commit, a second commit with no base (3), a base that is no commit (2), a clone of depth 1 of a second commit (3).
- The docstring of `ci.py` names the first commit as the one exception to exit 3. W-681LOQ leaves the head comment of both workflows and goes to `forge/rule-origins.md`.
- `crap_ratchet.py::write_rc` (Q3): no `code` row with the word `ratchet` -> coverage's `source` is the folders of the word `tests`. With an empty `source` coverage measured every file met, the removed scratch trees of tests too, and `coverage json` ended with `No source for code`. Test row: a data file with the word `tests` alone gives those folders in `rc`.
- The `code` row makes the project's CI run the forge's tests: a project may edit any file of the forge, and this tells it what it broke.
- `prove` gains step 5: `ci.py check` with the same base, then every entry that `ci.py matrix` lists, by `ci.py --base <none> --head HEAD` with `GITHUB_ACTIONS=true` on the first commit, and again on a second commit with the first as base. The entry `suite` (`tests` and `crap` in one call, so that `crap` takes its feed) runs on the first commit alone and replaces step 4, the other rows run on both. With `--no-tests` the entry `suite` is left out, and that is said.
- DoD also: `prove` green; a scratch project on Actions, its first push and one pull request: `all-green` green (the Lead).

**Cost rows** for the mechanism tables, one per new or moved item; moved tools take their rows along with the id changed. `forge/mechanisms.json` holds the general ones, the twin the rest. Here the rows of `forge/manifest.json` and `forge/secret-patterns.yaml` print `ignored`, since the files exist in a release only; there they are owed.

| id, table | protects | cost | pays | detector | skip |
| --- | --- | --- | --- | --- | --- |
| `forge/tools/forge_build.py`, twin | a release holds what one commit holds, each file with digest and part | 250 lines, seconds per run | the Lead, per release | `test_forge_build.py`; CI `release-tree` | a folder copied by hand: no manifest, no update |
| `forge/forge-build.json`, twin | what a release adds, cuts and calls a part | 20 lines | who adds a part | the build refuses a broken row | no |
| `ci:release-tree`, `ci:release-tree-core`, twin | the forge lives without this project and without its parts | two entries of 2 minutes per pull request | CI | the rows; `ci.py check` when one is dropped | a `retire-job:` line |
| `ci:release-tree-windows`, twin | a project starts on the owner's system | one entry, estimate 2 minutes | CI | the same | the same |
| `forge/manifest.json`, general | a changed file is told from an unchanged one | 1 line per file | phase 3's update | `start_project.py` refuses a broken one | no |
| `forge/secret-patterns.yaml`, general | no secret is committed | read at each commit | whoever commits | the commit hook refuses when it is absent | the key `secret_patterns` names another |

`origin` of every row: L-705ZSB, phase 2 of 28.12.2026.

## 11. Readers of what changes

| Name | Readers | Outcome |
| --- | --- | --- |
| `factory_build.py::package` | `release.yml`, `install_smoke.py`, `test_factory_build.py`, `forge/project/{COORDINATOR.md,PAGES.md,ci-jobs.json,mechanisms.json}`, `dispatch_go.py`, `test_dispatch_go.py`, `test_home.py`, `version.go` | unchanged: command, output, texts |
| `start_project.py` | `project.py` (door text), `test_start_project.py`, `test_journal_dispatch.py`, `forge/mechanisms.json` | N2, N6; the second test reads the written `project.json`: checked by the builder |
| `replay.py`, `tlc.py`, `forge/models/` | the two tests, `TESTING.md`, `size_ratchet.py::FORGE_MECH` (a pattern that then matches nothing in a project), the CI row | N1 |
| `chat_gateway.py` | `arm.py`, `seeded.py`, both tests, `EXAMS.md`, `forge/baselines/vulture.json`, the twin of mechanisms | N4 |
| `calibration.py` | keys and texts through `calibration_tool`; `dispatch.py` and `retro.py` name it in comments; `test_dispatch_checks.py`; `project.json` | N4 |
| `codex_arm.py`, `tree_tools.py` | `other_vendor.py` through the key, `test_home.py`, `EXAMS.md` | N5; old runs under `measure/runs/` name the old path: history, unchanged |
| `project_files` | `ties.py`, `refs.py::shipped`, `forge_build.py` | N1, N2: `ties.py` prints the changed boundary; the critic reads it |
| `.github/workflows/ci.yml` | GitHub; `test_home.py` | N6: two marker lines, the same steps |
| `forge/siblings.md` | the roles; a row in the register, no axis | N2 |
| `forge/remote.json` | `pre-push` alone reads it | unchanged here |
| `product_docs.relink` | `readme`, now `forge_build.py` | unchanged function; its second caller |

Who else writes the same: `forge/VERSION` and `forge/CHANGELOG.md`, the Lead alone; `forge/manifest.json`, the build alone: a person's edit of it in a project breaks phase 3's comparison, which must name that. A new project's `ci.yml` is the project's after the start. `first-page.md`: whoever changes a part.
Grep: `import (answers|digest|serve)` and `forge/board` over `forge/tools` and `forge/hooks`, 5 hits, one an import (`worklist.py`).

## 12. Forks for the owner

- **F1. The parts.** (a) Two, the API connection and the other vendor's adapter; the calibration tool in the core -- recommended: each part needs an account or a program of its own. (b) The API alone; the adapter stays here and a project has no second critic: saves N5. (c) The calibration tool a part too: a second tested form for 289 lines that import only forge tools.
- **F2. The model of the writers.** (a) Stays here -- recommended: it proves the locks when somebody changes them, and that is done here. (b) Ships: possible since `replay.py` writes its own rows; a project's CI spends the `tlc` entry on every run.
- **F3. Which role runs on which API model.** The goal document expects a record in the project's settings. (a) No key in phase 2: one session, one connection, by the variables `forge/api.md` names -- recommended: no tool would read such a key today. (b) A key `api_models` and a launcher that reads it: one more node, better after the first real use, in phase 5.

If no answer comes, the Lead builds by (a): each can be changed later.

Questions to measure, for the Lead:

- **Q1, answered 28.12.2026:** `100755` are `forge/hooks/git/pre-commit`, `pre-push` and `forge/tools/cloud_start.sh`. The bit is right here.
- **Q2.** Digest of one commit built on Linux and on Windows. In N2.
- **Q3, answered:** recon `20261228-L-705ZSB-started-project-ci.md`. As shipped, red are `secrets` (no table), `crap`, and on the first commit `worklist` and `landing`. With the table in place and the two changes of N6 every row is green, on the first push and on a pull request.
- **Q4.** One session of Claude Code through `chat_gateway.py serve`: which variables it needs, and what model id reaches the upstream for a role file that says `opus`. Costs a few cents and the owner's key. Before `forge/api.md` is written; without it the page says `not measured` at that line.
- **Q5, answered:** 39 bytes are left (`size_ratchet.py`, row `rules_coordinator`), so the line of section 5 stands in `forge/project/PAGES.md`; the build prints the steps at the moment of the act.
- **Q6, answered:** `words.py::carrier_name`; the log keeps no traceback, the call was found by reading. N1 closes it.

## 13. Small choices closed by the designer

Every published build raises the version. The secret table ships under `forge/`, so that an update can bring new patterns. No switch in `project.json` for a part: its files stand or they do not.

## 14. Reading trail

- Whole: the brief, the goal document, the phase 1 frame, the N14 spec, the measurement, `ROLES.md`, `siblings.md`, `PAGES.md`, `factory_build.py`, `start_project.py`, `project.py`, `project.json` (main); in N14's tree `ci.py`, `replay.py`, both `ci-jobs.json`, `ci.yml`, `remote.json`, `.gitignore`, `.gitattributes`, `.claude/settings.json`, `.codex/config.toml`.
- In part: `product_docs.py` (`relink` to `main`), `size_ratchet.py` (globs, rows, `owed`), `pre-push` (`read_cfg`, `old_roots`, release line), `chat_gateway.py` (head, `serve` to `main`), `codex_arm.py` (head to `version`), `other_vendor.py::adapter`, `secret-patterns.yaml` (12 lines), the two tests of N1.
- By Grep: uses of `arm.` in `codex_arm.py` (three names); imports of the moved tools; `W-`/`D-` ids in the four moved tools; `ALWAYS`; readers of `remote.json`, `CODE_ROOTS`; the board's import.
- Not read: the bodies of `mechanisms.json` rows, `release.yml`, `arm.py` beyond three functions, the moved tests, `EXAMS.md`. The cards say what the builder checks there.
- No shell: no command was run. Line counts of nodes and the minutes of the Windows row are estimates.

similar: the workflow's two copies: one carrier, or a test that holds them equal.
friction: the first measurement ran eight commands, not all CI rows; the second closed Q3.

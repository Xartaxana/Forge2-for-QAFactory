# Phase 1 frame, part 2: the data file, the split tables, edges, proof, readers (L-705ZSB, t-11236ZSB)

Part 1: `forge/specs/20261227-forge-standalone-phase1-frame-spec.md` (scope, boundary, words and stores, nodes, forks, small choices, trail). Section numbers run through both parts: this part holds 3, 5, 6 and 8. The invariants I1-I7 and the nodes N1-N15 are those of part 1.

## 3. The project data file

`forge/project/project.json`, JSON, UTF-8 (F3). The one reader is `forge/tools/project.py`, standard library only: `ci.py` imports the standard library alone and `ratchets.py` imports `ci.py`, so `project.py` imports neither and raises one error of its own, which each caller turns into its own refusal. Hooks load it through the loader `_io.py` already uses for `forge/tools` (`_io.py::tool_module`).

- `load(root, rev=None)` returns the data and the list of problems, from the working tree or from a commit. A commit with no such file is "born", which is legal.
- `rows(root, table, rev=None)` joins a split table (3.2). No other code joins them.
- A **tool** stops (exit 2) only on a problem of a key it reads. It prints every other problem as one line each and goes on.
- A **hook** does the same by the table of 3.3.
- A tool that needs no key does not load the file, so a broken file never blocks its own repair.
- `project.py check`, a CI row, judges the whole file: every problem, exit 1.
- When the file as a whole cannot be read, no key is sound: each tool that reads a key exits 2, the others work.

### 3.1 Keys

Every key is required. A missing key is an error for the tool that reads it, never read as `null`. A list is never `null`: `[]` means "none". "Nullable" says whether `null` is legal for a scalar.

| Key | Value here | Nullable | Read by |
| --- | --- | --- | --- |
| `schema` | `project/1` | no | `project.py` |
| `forge_home` | `true` | no | `ties.py`, `words.py`, `refs.py`, `memory.py`, `journal.py` |
| `names` | the ties patterns: factory, `measure/`, MyBooks, ao3, QAFactory, forge 2, Go tool names, old-forge id forms | list | `ties.py` |
| `project_files` | paths and globs of section 2 | list | `ties.py`, `words.py`; later the phase 2 build |
| `product_root` | `factory` | yes | `dispatch.py` (MECHANISM, READER_ROOTS, CHANGE_PATHS, the `otherwise` and CI-only conditions), `words.py` (WALK_TOPS, scope), `suppress_ratchet.py`, `mutate_once.py` |
| `product_scope` | `factory`, the `scope` value in word records | yes: the scopes are then `forge`, `both`, `unknown` | `words.py` |
| `product_rules` | `factory/RULES.md` | yes | `dispatch.py` |
| `product_design` | `forge/FACTORY.md` | yes | `words.py`, `session_start.py` |
| `docs_data` | `forge/product-docs.json` | yes | `dispatch.py::docs_lines` (today the constant `DOCS_DATA`), the default of `product_docs.py --data` |
| `code` | rows `{path, uses}`; `uses` names capabilities such as ratchet, dead-code, refs, rule-code, mutate-python, mutate-go, mechanism, product-lines, forge-lines, test-lines, tests, suppress | list | `ratchets.py`, `vulture_ratchet.py`, `refs.py`, `rule_cuts.py`, `mutate_once.py`, `size_ratchet.py`, `suppress_ratchet.py`, `dispatch.py`, `ci.py` (the token `{tests}`, section 7) |
| `counted_rows` | `factory/data/gate-rules.yaml`, `factory/data/dashboard.yaml` | list | `size_ratchet.py` |
| `measure_root` | `measure` | yes | `git/pre-push`, `dispatch.py` |
| `rates` | `measure/rates.yaml` | yes | `band.py` |
| `dispatch_module` (N5 card C) | `forge/tools/dispatch_go.py` | yes: a dispatch prints the general words only | `dispatch.py`: the project's own duty words and fact lines of a dispatch |
| `price_module` | `measure/tools/price.py` | yes: the band shows tokens only | `band.py` (today it puts `measure/tools` on `sys.path` and imports `price`) |
| `calibration_tool` | `measure/tools/calibration.py` | yes | rule texts; `project.py check` (it exists) |
| `other_vendor_adapter` | `measure/tools/codex_arm.py` | yes | `other_vendor.py` |
| `carry_ledgers` | `forge/specs/recon/carry` | yes | `dispatch.py` |
| `secret_patterns` | `factory/data/secret-patterns.yaml` | **no** (3.3) | `secret_scan.py` |
| `protected_roots` | the four roots of today | list | `foreign_write.py` |
| `other_repos` | the two old repositories with their notes | list | `session_start.py` |
| `board_areas` | two rows `{id, label, plan, epics, goal, aim}` with the texts `board.js` holds today; the first row is the default area | list | `board/serve.py`, which serves it to `board.js` |
| `chat_language` | `ru` | no | rule texts, `worklist.py`, `dispatch.py` (3.4) |
| `first_task` | `null` (numbering began long ago) | yes | `journal.py` |

There is no key for CI setups. `ci.py::SETUP`, `("go", "pip")`, stays a constant: both are supported environments (R5), the workflow has a step for these two and no other, and `check_fields` refuses an unknown word naming the supported ones, as today. The workflow file is the project's.

The forge's own folders (`forge/tools`, `forge/hooks`, `forge/board`, `forge/tests`) stand in `code` too. A project that does not want its ratchets to judge the forge's code leaves those rows out. A narrowed `code` is not silent: the list tools keep their roots in the `basis` of their baseline, and `ratchets.py::check_basis` refuses a changed one.

With a nullable key at `null` the tool says "this project keeps no <thing>: not judged" and exits 0. `docs_data: null`: a dispatch prints no `docs line:`.

Unknowns answered by reading: `ROOTS`, `CODE_DIRS`, `WALK_TOPS`, `TABLE` and `ADAPTER` are plain constants used as defaults. The product's name is used as a **condition** in the tools in four places: `dispatch.py::otherwise_problems`, `dispatch.py::ci_only_lines`, `words.py::cite_findings` and `suppress_ratchet.py`. Each condition becomes "under `product_root`" and is false when that key is `null`. It is a condition in the board too: `board.js` holds the map `areas`, the default area and the tests of `scope` (N15).

Hook cost: `foreign_write.py` reads this file in place of `protected-roots.json`. Three more gain a read they do not have today: `secret_scan.py` (run by pre-commit, pre-push and accept), `session_start.py` and `git/pre-push`. `estimate`: about a millisecond each. **N4** measures it, because N4 changes the hooks: the median of 20 runs of each of the four, before and after. More than 10 ms added at a median goes back to the Lead.

### 3.2 The split tables

| Table | Shape today | Key of a row | What joins | Read at a base commit by |
| --- | --- | --- | --- | --- |
| `forge/mechanisms.json` | object, list `rows` | `id` | `rows` | `size_ratchet.py::gaps`, `owed` |
| `forge/ci-jobs.json` | a list | `id` | the list | `ci.py::check`; `size_ratchet.py::ids` |
| `forge/budgets.json` | object, object `rows` | the row's name | `rows` | `size_ratchet.py::run`, `raised` |
| `forge/refs.json` | object: nine lists and the scalar `card_id` | `allow`: (`file`, `token`); `legacy`: `file`; `scan`, `code_kinds`, `line_ok`: `glob`; the string lists: the string | the nine lists; `card_id` is general only | `refs.py::base_findings` (`legacy`) |
| `forge/rule-cuts.json` | object: lists `files`, `not_confirming`; scalars `schema`, `keep`, `prefix`, `gist_min` | the string | the two lists; the scalars are general only | `rule_cuts.py::run`, `raised`; it reads HEAD as a commit too |
| `forge/carriers.json` | a list | the text `carrier` | the list | none |

- **Form of a twin.** `forge/project/<same name>`, the same shape, holding only what joins. A scalar in a twin is refused by name.
- **One revision.** Both halves are read at the same `rev`: the working tree, or one commit. A base from before N8 has no twin: legal, and its general half holds every row.
- **Order.** The general rows, then the project's. `ci.py::check_source` wants the source of a `feed` above its receiver, and in `refs.json` the first matching `code_kinds` row wins; so a project row may be fed by a general row, never the reverse.
- **Checks run on the joined table.** Every existing check (`ci.py::check_fields`, `check_groups`, `check_feeds`; `size_ratchet.py::check_rows`; `rule_cuts.py::CHECKS`; `refs.py::load_cfg`) takes the joined result. The same key in both halves is exit 2 naming both files.
- **Order inside `rule-cuts.json`.** `rule_cuts.py::raised` compares a list as written, so a reordered list reads as a changed setting. N1 already writes `files` with the project's entry (`factory/RULES.md`) last; N8's join then equals the base.
- **A row that counts both sides.** `budgets.json::forge_code` counts `forge/tools`, `forge/hooks`, `forge/board` and `measure/tools` in one number. It is general and carries `"uses": "forge-lines"` in place of `paths`: the paths are those of the `code` rows with that capability. `raised` compares the paths each side resolves to, `code` read at the same revision, so narrowing `code` is still "scan narrowed". A base with literal `paths` is read as it stands.
- `ci.py --list P` reads P alone, as today: it is a file named by hand.

### 3.3 Outcomes of the hooks, per consumer

| Consumer | Reads | `null` or `[]` | Key absent, broken, or the file unreadable | The table the key names is absent or malformed | A fault in another key |
| --- | --- | --- | --- | --- | --- |
| `foreign_write.py` (PreToolUse) | `protected_roots` | `[]`: no root, passes with no line (today an empty list reads as an unreadable table); `null` is a wrong type | one line "not checked: ...", exit 0, as today; the refusals for the main checkout and the pane road run before the roots are read, so they still work | -- | judged as usual, one problem line |
| `git/pre-commit` (staged scan) | `secret_patterns` | `null`: refused, the door names the key | refused; door: repair the key, or restore the file from git | refused, as today; the door names the key and the path | judged as usual, one problem line |
| `git/pre-push`, step `scan` | `secret_patterns` | the same | refused | refused | judged as usual |
| `git/pre-push`, step `measure` | `measure_root` | `null`: nothing to clear, passes | refused: an outward act fails closed | -- | judged as usual |
| `journal.py` accept (`secret_gate` runs `secret_scan.py`) | `secret_patterns` | scanner exit 2: "secret scan not judged", nothing written | the same | the same | the accept goes on |
| CI row `secrets` | `secret_patterns` | exit 2, red | exit 2, red | exit 2, red | judged as usual |
| `session_start.py` | `product_design`, `other_repos` | the line is left out | the line reads "not judged: <why>"; the start always goes on | -- | one problem line |

Two facts of the code for N4. `pre-commit` and the scan step choose their door by looking for `secret_scan.py::TABLE` in the error text; with the path in a key, the error must carry its kind another way, or the wrong door is printed. And accept keeps only the first 300 characters of the scanner's text, so the key and the door stand first in it.

`secret_patterns` is not nullable: a project without a table cannot commit, and is told so with the key's name. This is the effect of F5 as ruled. **Until phase 2 ships the table, `start_project.py` is exercised in tests and scratch copies only; a real new project arrives with phase 3's install.**

### 3.4 Chat language

- `ru`: as today.
- Another language: the check "holds no Russian" in `worklist.py` (question fields and `--probe-action`) is not judged and nothing is refused.
- `dispatch.py::memory_lines` asks for terms in the project's chat language and in English. The option names `--ru` and `--en` stay (F6): `--ru` carries the chat language's terms. For `en` the line prints `--ru none`, the explicit pass `memory.py::all_terms` already takes.

### 3.5 What `start_project.py` writes

A file that `project.py check` passes, with these values: `schema: "project/1"`, `forge_home: false`, `names: []`, `project_files`: the layer's own paths (`forge/project/**`, `forge/BOOT.md`, `forge/worklist.yaml`, `forge/worklist-rows.yaml`, `forge/owner-words.yaml`, `forge/baselines/**`, `forge/specs/**`, `forge/archive/**`, `logs/**`), `code`, `counted_rows`, `protected_roots`, `other_repos`: `[]`, `board_areas`: one row whose label is the product's name from `--product` (W-885ZSB: one board named by the product; a second row adds an area and the switch, as the forge's cards were added here), `chat_language` from the option, `first_task: 1`, `secret_patterns: "forge/project/secret-patterns.yaml"` (a path with no file yet: `project.py check` names it, and a commit is refused by 3.3), every nullable key `null`.

## 5. Edges

| Edge | Invariant | Node |
| --- | --- | --- |
| Data file absent, empty, not UTF-8, not JSON, not an object, over 256 KB | One line with the file, the cause and a door (restore from git, or `start_project.py`); a tool that reads a key exits 2; no factory name is used instead | N1 |
| Key missing, unknown, of the wrong type, out of range, or standing twice | File and key named; only a tool that reads the key stops; `project.py check` lists all problems in one run | N1 |
| Key that a newer release **adds** | The tool that reads it stops and names the key, what it means and that `null` (or `[]`) means none; for a key that is not nullable, the value it needs. Every other tool goes on. Adding the key during an update is phase 3's | N1 |
| Key that a newer release dropped | Reported as unknown, stops no tool; the door says "remove it, or see the schema" | N1 |
| Required value `null` | Legal only where the table of 3.1 says so; otherwise named | N1 |
| Path with a space, Cyrillic or a backslash | Space and Cyrillic work as written; a backslash in a repository path is refused with the `/` form shown; `protected_roots` accepts both slashes, as today | N1, N4 |
| Path value that leaves the repository or does not exist | Leaving is refused, except in `protected_roots`; not existing is named by `project.py check` | N1 |
| `protected_roots: []`, `secret_patterns: null`, a fault in a key the hook does not read | The table of 3.3 | N4 |
| Project's data broken while someone repairs it | Editing it is never refused: `foreign_write.py` prints and passes, as today | N4 |
| Project twin of a split table absent | `rows` returns the general rows; twin unreadable: exit 2 naming it; same key in both: exit 2 naming both | N1 |
| Base commit with no twin, or with no `project.json` | Legal: before the split the general half holds every row; at a base with no data file the ties check says "born" | N1 |
| Twin deleted at HEAD, present at the base | Its rows are gone: the checks that watch a loss (`ci.py check`, `gaps`, `raised`) are red as for any deleted row | N2, N3 |
| General CI row fed by a project row | Refused by `check_source` on the joined list | N2 |
| No measuring folder, no price module, no docs data | Said, nothing judged, exit 0; the band shows tokens | N3, N5 |
| General file names the project | `ties.py` red with `file:line: name`; until N14 a shrinking baseline holds the known ones, a new one is red at once | N1 |
| Folder name written as its own string (`"measure", "tools"`) | Matched too: each folder in `names` also matches as a whole quoted string | N1 |
| Change under review turns `forge_home` off or widens `project_files` | At home the CI row runs `ties.py --home`, red unless `forge_home` is true; every change of `project_files` and `names` against the base is printed | N1 |
| `names` empty at home | Exit 2, "cannot judge: no names": never green on no data | N1 |
| Untracked or binary file | Not judged; tracked files only, through the existing `ratchets.tracked` and `is_binary` | N1 |
| Word id in both registries, in neither, or superseded across files | Section 4 | N6 |
| Outside the home, a general file cites a forge record that the project's registry supersedes | Listed, never red (I1) | N6 |
| Two successors of one record after a merge, in one registry or one in each | Red, both named | N6 |
| `promote` of an id already there, or unknown | Named, nothing written | N6 |
| `promote` cut between its two writes | The id then stands in both files, because the receiving file is written first; that is red, and running `promote` again finishes the move when the bytes are equal | N6 |
| Store creation where any target exists | Refused whole, nothing created; the same refusal after a cut run, with every existing target named | N7 |
| First task in two fresh clones | Session tags differ in nearly every case. Two equal tags give one id twice: nothing prevents it, as today; `journal.py open` prints the collision and it is counted as two tasks | N7 |
| Project with no card and no record | `refs.py check` outside the home: "no cards yet: not judged", exit 0; at home it stays "cannot judge" | N3 |
| Project with a record or a first card of its own | Question Q2 (section 9): shipped code files name this forge's cards | N3 |
| `memory.py find` with no `memory-archive` folder | Outside the home: says "no conversations kept", answers from the registries, exit 0. At home, or for a folder named by `--memory` or `FORGE_MEMORY`: refused, as today | N5 |
| `chat_language` other than `ru` | 3.4 | N5, N6 |
| `board_areas` with one row | One board headed by that row's label, the product's name; no area switch. Each further row adds an area and the switch (W-885ZSB) | N15 |
| `board_areas: []` | One view of all epics with a neutral heading; no area switch | N15 |
| Role with no section in `ROLES.md`, or no such file | No line, no refusal | N5 |
| Linked worktree | `start_project.py` and `promote` refuse, as `words.py add` does | N6, N7 |

Battery `record-file` applies to one reader, `project.py::load`; every tool and hook reaches the file through it. Its test table (N1) holds one row for each: absent, empty, key absent, key null, wrong type, very large, duplicate key, unknown key, out of range, new key through the existing reader, key dropped by a release. The second reader is `rows`: it parses a twin by the same function, so it reuses that table and adds one row per distinct outcome of its own (twin absent, twin unreadable, same key in both, scalar in a twin, base with no twin, order), not a second full table (N1). The third is the second registry through the existing `words.parse_bytes` (N6); there an unknown key and an old-release row follow today's record checks. No missed edge was found to add to `forge/batteries.json`. Estimates of code and test lines are each node draft's.

## 6. How "works as before" is shown

Each node runs its commands on the commit before and after it and hands back the comparison.

- Walkers (N2, N3): the list of files each tool judges is identical.
- Hooks (N4): the existing hook tests pass with unchanged expected values. The start print is compared as text; the only differences allowed are those the node names.
- Tables (N8): the joined table equals the old file by key and row content: 156 mechanisms and 35 CI jobs today, plus the rows this phase adds. The order rule of 3.2 is checked apart: `ci.py matrix` gives the same entries, and `size_ratchet.py`, `refs.py check` and `rule_cuts.py` run against a base from before N8 and against N8 itself.
- Texts (N9 to N12): every moved line is found whole in its new home; `rule_cuts.py` is green (below).
- Tests (N13): the collected ids and the result of each (passed, failed, skipped) are compared on both sides, an old id mapped to its new path; a count alone is no proof. Collecting is local, results come from the CI runs of the base and of the branch.
- Separation (N14): in a scratch copy with every path of `project_files` deleted, `forge/tests` collects with no import error. A test that still needs a deleted file is misclassified.
- The factory: its CI jobs (`factory-build`, `install-smoke`, the `go-*` rows) are green on each pull request.

Current tests of general tools use `factory/...` paths as examples. Each code node gives its own tests a fixture `project.json` with an invented product, so the tests prove the key is read; one row per tool keeps this repository's real file.

**How moved rule lines stay visible to `rule_cuts.py`.** The tool applies HEAD's `files` globs to both trees and counts lines over the whole set, so a line moved between two files of the set is no cut. What follows from its code:

- N1 adds `forge/project/*.md` to `files` before any text moves. That is a changed setting, so N1's commit carries `ratchet-raise: rule-cuts.json files -- W-887ZSB`. The basis is the owner's word on these settings, given 27.12.2026 (W-887ZSB: the two rule checks count the project's pages too; no ceiling rises). N8 changes nothing in the joined list and needs no line.
- `carry:` and `rows:` ids moved to `forge/rule-origins.md` stay visible: ids are read there.
- Any **other** text moved to `forge/rule-origins.md` is a cut: `rule_cuts.py::parse` reads only ids in that file. A case tail is not affected, since `(case: ...)` is stripped before the comparison. The dropped calibration rows and their legend are affected: question Q1.
- A pointer removed from the open text of a sentence takes its digits along, and a sentence that lost a number is a cut even when its words stayed. The node writes `rule-reworded: "<old>" -- "<new>"` for it.

**Byte ceilings.** `budgets.json::rules_worker` gains `forge/project/ROLES.md` and `rules_coordinator` gains `forge/project/COORDINATOR.md`, both ceilings unchanged, so a moved line is still counted. Changed paths read as "scan narrowed", so N8 writes `ratchet-raise: budgets.json <key> -- W-887ZSB` for these two rows and for `forge_code`, on the same word.

## 8. Readers

| Changed | Who reads it | Answer |
| --- | --- | --- |
| `protected-roots.json` | `foreign_write.py`, `test_hooks.py`; `dispatch.py::MECHANISM` by folder | Change in N4 |
| `owner-words.yaml` through `words.py` | `carry`, `ratchets`, `refs`, `memory`, `worklist`, `landing`, `pre-push`, `board/answers.py`, `board/check_coverage.py` | Their calls stay; `words`, `worklist`, `landing` change in N6 |
| `owner-words.yaml` by path | `journal.clone_ids` | N7: it also reads `forge-words.yaml`, only at home; elsewhere the shipped words cite this repository's t- ids and would lift a new project's first number |
| the same | `replay.py` | Unchanged: it takes `words.REG` and `words.render([])` to build an empty store in a throwaway clone; the project's registry is the one the writers' model writes |
| the same | `board/serve.py::WORDS`, `board/answers.py` | Unchanged: the board shows and stamps the project's own words, and its answers are written there |
| the same | `measure/tools/seeded.py` | Unchanged: it names the file in a comment only (Grep, one hit) |
| `ci-jobs.json` | `ci.py`, `crap_ratchet`, `size_ratchet`, `dispatch.py` (through `ci.load`), `ci.yml` | N2, N5; `ci.yml` calls `ci.py`, and N8 checks its two mentions |
| `mechanisms.json`, `budgets.json` | `size_ratchet`; `crap_ratchet` and `go_checks` read budgets | N2; `go_checks.py` moves to `rows` in N8 |
| `refs.json`, `rule-cuts.json`, `carriers.json` | `refs`; `rule_cuts` and `carry`; `snapshot`, whose reader `session_start` uses | N3; N3, with `carry.py` in N8; N4 and N5 |
| `product-docs.json` by fixed path | `dispatch.py::docs_lines`, `product_docs.py` | N5, through `docs_data` |
| `board.js`, `index.html`, the payload of `/api/board` | the browser page; `test_serve.py` | N15 |
| `board-data.yml` | GitHub; `test_board_digest.py` reads the file | Unchanged, now a project file; N13 classes that test |
| `forge/tests/conftest.py::symlink_to` | seven test files (section 7) | N13 |
| `BOOT.md` | start hook, `words.py`, 96 files | Unchanged: path and content stay |
| `COORDINATOR.md` headings and quotes | `dispatch.py::SPEC_RULES` and its Dispatch form reader; the start hook's line range | N9 keeps the quoted texts; the existing guard test stays green |

Blind spot: a path built from parts is not found by a search for the whole path. This is real here: `foreign_write.py` joins `"forge", "hooks", "protected-roots.json"`, `refs.py` joins `"forge", "worklist.yaml"`, and `band.py` joins `"measure", "tools"`. Every node draft searches the bare file name too. The same spot exists in `ties.py`, and its patterns therefore match a folder name standing as its own string. A name assembled at run time stays unseen by both; no detector.

## Notes for the node drafts (found by N1's draft and its review)

- N4: `test_start_cloud.py` pins the text of `OLD_REPOS`. `git/pre-push` uses `"measure"` as a step name in its tables `DOORS` and `STEP`; the folder pattern catches a quoted string, so N4 renames the step or its row never leaves the baseline.
- N7: the door of a missing data file names `start_project.py`.
- N8: `refs.json` scans `forge/*.md`, not `forge/project/*.md`; N8 adds that `scan` row, or nobody judges citations in the moved rules.
- N10: one line in `critic.md`: read the `boundary:` lines of the CI row `ties` (the detector of the mechanism row of `ties.py`).
- N13: the `code` row `{"path": "measure/tests", "uses": ["tests", "test-lines"]}`, or `lint` and the token `{tests}` lose the folder.
- N14: once the last tie is gone `ties.py` exits 2 (`scanner found nothing`) until `ties.json` is deleted: both in one commit, with the lines `ratchet-raise: ties.json clear` and `ratchet-raise: ties.json basis`.
- N15: "forge2" also stands in `forge/mods/cost-band/` and in the owner's settings key `cost-band@forge2-mods`; the folder joins N15's owns, the key stays (a host tie, R5).
- The ties baseline is keyed by file and name (N1, fork 4), so a second line of a held name is red only after N14. Measured by the review on a prototype: 196 rows in 93 files today; `ties.py --home` takes 2.0 s.

Found by the drafts of N13 and N6, ruled by the Architect:
- N13 also writes eight test files beyond its row: `test_quality_ratchets`, `test_ratchets_root`, `test_start_cloud`, `test_ratchets`, `test_product_docs`, `test_journal_dispatch`, `test_token_tools`, `test_start_tools`; then the node of each tool. So N7, the owner of `test_journal_dispatch.py`, waits for N13 too. Its owns also gain `forge/refs.json`, `forge/mechanisms.json`, `measure/seeded/EXAMS.md` and the suppress baseline.
- Real-file rows of general tests live in one project test file, `forge/tests/test_home.py` (N13 creates it).
- N6: `test_worklist.py` takes an invented `worklist-rows.yaml` in place of the copied one, and its tests of `check_coverage.py` go to `test_home.py`. N15: the same for `test_serve.py`.
- N13 keeps the two old test paths in `seeded.py::ALWAYS`: the exam's export is pinned to a commit from before the move; they leave with the change that pins a later commit.
- N13 records one new row of the ties baseline, `forge/tools/lint_ratchet.py::measure`, by D-165ZSB; `lint_ratchet.py` has no baseline file, so its wider scope owes no raise line; N2 drops that row.
- N2: the token `{tests}` replaces the two literal paths; `lint_ratchet.py::EXTRA` and `size_ratchet.py::TESTS` come from `code`. N2 or N8: `test_home.py` reads `forge/ci-jobs.json` by path and expects the joined list; that read turns to `project.rows`.
- N3 goes after N13 and N6: `refs.py::words_findings` prefixes every record with `words.REG`, wrong for a forge record, and needs `words.read_halves`. `test_band.py` and `test_other_vendor.py` use real measuring modules through their tools.
- N5: `dispatch.py::READER_ROOTS` lists `measure/tools/` but not `measure/tests/`; `RECORDS` gains `forge/forge-words.yaml`.
- N6 also owns the keys of 3.1 that `words.py` and `worklist.py` read, `chat_language` among them (section 5).
- N9: the store list in `CLOUD.md` gains the second registry.
- N14: adds the nullable key `plan_page` (`words.py::PLAN` holds this project's plan path) to `project.py` and `project.json`; sets `words.py::STRICT = True`; branches open at N14 must have merged N6 first.
- N6 goes after N13: it writes `test_home.py`, which N13 creates (plan review of N6, F4).
- N15 goes after N6 and before N14: `board/serve.py::snapshot` reads the project's registry by path and drops a card's decision that is not there; it turns to `words.read_registry` and puts both files' bytes into `revision` (plan review of N6, F7; the row of section 8 that calls `serve.py` unchanged is corrected by this line).
- N13: lines moved between test files are not new test lines under item 5 of `TESTING.md`; ruled by the Architect for this card.
- N3 to N8: the separation check of N14 finds an import, not a read inside a body, and a search by file name misses a read through a tool's own constant. Each of these nodes traces what its general tests open; the plan review of N13 did it with an audit hook that logs every open under the root beside the test's name.
- N15 (its draft, ruled by the Architect): no settings file holds the key `cost-band@forge2-mods` (measured 28.12.2026: no hit under the user's `.claude` folder, control `forge-mods` three files), so the note above is corrected: the marketplace name becomes `forge-plugins` and no ties row of the node stays. Its owns gain `forge/board/board.css`, `forge/tests/test_home.py` and `forge/worklist-rows.yaml` (the fields `tone` and `open`: the page no longer names epics by id); the brand number "02" of the page goes by R6.
- N4: `test_cap_at_the_boot_page_ceiling_on_the_cloud_host` (in `test_home.py` after N13) composes the start text from the checkout it runs in, so it is red in a worktree with many neighbours (9589 against 9500 in the builder's tree of N13, green in a clean clone); N4, the owner of `session_start.py`, gives it a fixed checkout.

# Phase 1 frame: the project's layer apart from the forge (L-705ZSB, t-11236ZSB)

designer: this file (first draft, for the Lead's acceptance); fix round r1 below
part 2: `forge/specs/20261227-forge-standalone-phase1-frame-spec-part2.md` holds sections 3 (data file, split tables, hook outcomes), 5 (edges), 6 (proof) and 8 (readers); both parts are one spec
manifest-skip: readers of every touched file -- the frame names files by class; each node's draft brings its own list
Память: вынести фордж отдельный репозиторий фреймворк любые проекты / forge standalone framework separate repository any project -- ничего (a miss is no proof); nearest W-414JGZ, W-565PGG, both about the factory's release

other-vendor: planned, one session, on the commit our plan critic reads (`.claude/skills/other-vendor/SKILL.md`, place 1); its verdict: `forge/specs/reviews/20261227-forge-standalone-phase1-frame-other-vendor-review.md`
forks ruled by the Architect, 27.12.2026 (technical choices; the owner may undo each): F2 (a), F3 (a) without the key `ci_setups`, F4 (a), F5 (a) with its effect stated in 3.3: no commit in a project without the secret table, F6 (a). F1 is ruled by the owner (section 9).
questions of the fix round, ruled by the Architect, 27.12.2026: Q1 (a), Q2 (a), section 9

Goal document: `forge/specs/20261227-forge-standalone-plan.md`. This is a frame. Every node draft follows it and settles only what its row in section 7 leaves open. "Maps" are t-11217ZSB (tools), t-11218ZSB (hooks and data) and t-11219ZSB (rules).

## Revision r1

By `forge/specs/20261227-forge-standalone-phase1-frame-fixes.md`, one line per row: row -> change -> section.

1. Table of the six split tables; `rows(root, table, rev)`; joined order -> 3.2
2. Classes for tests, `.gitignore`, the plugin file, the board; comparison by ids and results -> 2, 6, 7 (N13, N15)
3. A tool stops only on its own key; `project.py check` judges all; edge of an added key -> 3, 5
4. `baselines/ties.json` shared, with its rule -> 7
5. Class R11 for `L-`, `plan` and card citations; empty project in `refs.py` and `memory.py` -> 2, 5, 7 (N3, N5, N11); two gaps returned as Q1, Q2 -> 9
6. Superseded forge record outside the home: listed -> 4, 5
7. Key `price_module`; folder name as its own string -> 3.1, 5, 8
8. Merge of a moved record; two successors; the cut; `carrier` and `executed_in` -> 4, 5, 7 (N6)
9. `clone_ids` reads the forge's words only at home; equal tags -> 4, 5, 8
10. Nullable column; outcomes per consumer; F5's effect -> 3.1, 3.3, 3.5
11. Byte ceilings; mechanism glob; N6 writes `mechanisms.json` -> 6, 7
12. `conftest.py` helpers; form of the `tests` row -> 7
13. Hook cost in N4, the hooks named -> 3.1, 7
14. `chat_language` other than `ru` -> 3.4
15. Release line split; precedence of the classes -> 2
16. No calibration tool: the Architect by hand -> 2 (R2)
17. No key `ci_setups` -> 3.1
18. Key `docs_data` -> 3.1, 7 (N5)
19. N12 owns the walk over both principle files -> 4, 7
20. `ties.py --home`; changes of the boundary printed -> 5, 7 (N1)
21. Basis of the `rule-cuts.json` setting; visibility of moved lines -> 6
22. `board-data.yml` is the project's; readers answered -> 2, 8
23. `rows` reuses the parser's test table; estimates are the node drafts' -> 5

## 1. Scope, invariants, variety

After phase 1 a general file names nothing of this project, and this repository works as before. The package, the install, the update and the release build belong to phases 2 and 3.

| # | Invariant | Shown by |
| --- | --- | --- |
| I1 | A project may edit any general file at home (W-875ZSB). No general file becomes read-only, generated or hash-checked. | Checks that hold a general file to "names no project" run only where `forge_home` is true |
| I2 | Behaviour here does not change. | Each node: the same command before and after gives the same output (section 6) |
| I3 | Code reads a project's value by key and never supplies a default that names the factory. | The ties check; the edge rows of section 5 |
| I4 | One road for one action (axis 1). | One reader of the data file, one function that joins split tables, at the working tree and at a commit alike, one creator per store |
| I5 | The meaning of a rule line does not change. | `rule_cuts.py` on each text node, and a critic who compares moved lines |
| I6 | An id means one record. | `words.py check`: an id in both registries is red |
| I7 | Code that cannot read the project's data says so and never locks a role in (P1, P15). | Section 3.3: the outcome of each hook per consumer |

variety: none -- the factory's package does not change, so its twelve axes are untouched. The forge's own question, "what if the project is built another way", is answered by the keys of section 3.
Invariants of `factory/RULES.md`: none touched. The only possible move under `factory/`, the secret table, is declined in F5.
Siblings, axis 1: covered. The forge's future delivery build must reuse the form of `factory_build.py` (package list, digest). Phase 1 builds neither, and node drafts add no second packer.

Checks this frame adds or alters:

| Check | Owner served | Class |
| --- | --- | --- |
| `project.py check` (data file) | data (code) | shape |
| `ties.py` (a general file names the project) | data (code); the class of a new line is a role's judgment | presence |
| `ties.py --home` (the home's own CI row) | data (code); whether a widened boundary is right is the critic's | presence |
| Duplicate row key across a split table | data (code) | xref |
| `words.py check`: id in both registries; at home, a general file cites a project record; a principle key in both files | data (code) | xref |
| Which records and principles are general | intent (the owner, F1, ruled); the Lead for records | judgment |

## 2. The boundary

**General** ships. **Project** stays. **Split** becomes one general file plus one project file. The boundary is data: the key `project_files` lists the project's paths and globs, and every other tracked file under `CLAUDE.md`, `AGENTS.md`, `.claude/`, `.codex/`, `.github/` and `forge/` is general. Project tools therefore stay where they are; moving them would only rewrite their callers. New project files go to the folder `forge/project/`.

### Tools (map t-11217ZSB, 32 files)

| Class | Files |
| --- | --- |
| Project (5) | `factory_build.py`, `go_checks.py` (with `go_metrics/`), `install_smoke.py`; also `universality.py` and `carry.py` (see below) |
| General, no name in code (10) | `clone_ratchet`, `crap_ratchet`, `landing`, `lint_ratchet`, `product_docs` (its default data path becomes the key `docs_data`), `replay`, `snapshot`, `tlc`, `trail`, `trim` (comment-only names are reworded by the node that owns the file) |
| General, names go to keys (17) | `archive`, `band`, `ci`, `dispatch`, `journal`, `memory`, `mutate_once`, `other_vendor`, `ratchets`, `refs`, `retro`, `rule_cuts`, `size_ratchet`, `suppress_ratchet`, `vulture_ratchet`, `words`, `worklist` |

The frame departs from the map twice. `universality.py` scans only `factory/` for the factory's own rule. `carry.py` checks the ledger of the move from the old forge. Both are general in form and project in subject. `dispatch.py` imports `carry` late, so that call is made only when the key `carry_ledgers` is not null.

`archive`, `memory` and `retro` hold only host ties (Windows, Claude and Codex folders, PowerShell). Those are supported environments and stay; only text that names this project changes.

### Hooks, board, CI, settings, data (map t-11218ZSB, 36 files)

| Class | Files |
| --- | --- |
| Project | `.github/workflows/ci.yml`, `release.yml` and `board-data.yml`, `forge/remote.json`, `forge/factory-build.json`, `forge/product-docs.json`, `forge/universality-names.json`, `forge/board/check_coverage.py` |
| Folded into the data file, then deleted | `forge/hooks/protected-roots.json` (key `protected_roots`) |
| Split tables (shapes and keys: 3.2) | `forge/mechanisms.json`, `forge/ci-jobs.json`, `forge/refs.json`, `forge/budgets.json`, `forge/carriers.json`, `forge/rule-cuts.json`; the project's rows go to `forge/project/<same name>` |
| General, names go to keys | `secret_scan.py`, `session_start.py`, `foreign_write.py`, `git/pre-push` |
| General, host ties stay | `_io.py`, `budget.py`, `codex_hook.py`, `git/pre-commit`, `.claude/settings.json`, `.codex/hooks.json`, `.codex/config.toml` |
| General, `_ru` fields and Russian screen text stay in 1.0.0 (F6) | `board/serve.py` (it also serves `board_areas`), `board/digest.py` |
| General, unchanged | `hio.py`, `limits.json`, `pre_compact.py`, `dispatch_line.py`, `usage_line.py`, `board/answers.py`, `caps.json`, `batteries.json` |

`board-data.yml` names no project, but it acts: on a push to main it holds `contents: write` and force-pushes the branch `board-data`. In a new project that publication is switched on by its owner, who adds such a workflow; it never arrives switched on.

### Files no map covered (found by Glob for this draft)

| Class | Files |
| --- | --- |
| Project | `README.md`, `forge/BOOT.md` (keeps its path; its readers do not change), `forge/FACTORY.md`, `forge/rule-origins.md`, `forge/worklist.yaml`, `forge/owner-words.yaml`, `forge/worklist-rows.yaml`, `forge/baselines/*`, `logs/`, `forge/specs/`, `forge/archive/` |
| Split | `forge/PRINCIPLES.md` (F1); `.gitattributes` and `.gitignore` (the factory's lines, `factory/bin/` among them, stand under a comment head; the ties check skips the block) |
| General | `AGENTS.md`, `forge/siblings.md` (its product-docs row goes to the project's page), `.codex/agents/*.toml`, `forge/models/`, `forge/mods/` with `forge/mods/.claude-plugin/marketplace.json` ("forge 2" becomes "the forge", N15), `forge/tools/cloud_start.sh`, `forge/ci-requirements.txt` |
| General, the product's name is a condition in code today | `forge/board/board.js` (the map `areas`, the default area, the tests of `scope`, headings and goal texts), `forge/board/index.html` (the two area links). The names come from the key `board_areas` in the data the board is served; `board.js` builds the links (N15) |

`rule-origins.md` is a project file because it is this repository's history. Its 48 citations therefore stop holding records in the shipped registry. Baselines are a project's own state, remade by each tool's `--update`; that removes the 36 citations of `baselines/suppress.json` in the same way.

### Tests (`forge/tests/`): a test has the class of the tool and the data it tests

| Class | Files |
| --- | --- |
| Project, stay in place beside their tools, listed in `project_files` | `test_factory_build.py`, `test_go_checks.py`, `test_install_smoke.py`, `test_carry.py`, `test_universality.py` (new: the `universality.py` tests of `test_budgets.py`), the fixtures `go_control/` and `crap4go/` |
| Project, move to `measure/tests/` | The tests of measuring tools (section 7) |
| General | Every other test and fixture |

A general test does not read a real project file: it takes an invented fixture. A row that must read one stands in a project test and says which file. Known now: `test_hooks.py` opens the real `factory/data/secret-patterns.yaml`; `test_board_digest.py` reads `board-data.yml`. Fifteen test files name a project file or a split table (Grep; section 11), and N13's draft classes each: a fixture path of that name, or a real read.

### Rules (map t-11219ZSB, 17 files): each class decided once

A builder never decides a line alone. A line that fits no class goes back to the Lead.

**Precedence when a line fits two classes:** R1 wins when the duty exists only for the product; otherwise the line stays, and each named thing in it is reworded by its own class.

| Class | Decision |
| --- | --- |
| R1. A duty that exists only for the product (`factory/`, `factory/RULES.md`, Go checks, measuring runs, the package, its release) | Moves whole to the project layer. Coordinator lines go to `forge/project/COORDINATOR.md`; role lines go to `forge/project/ROLES.md`, one heading per role |
| R2. A general duty that names a tool or folder under `measure/` | Stays; the path becomes "the project's `<key>`" (`calibration_tool`, `measure_root`, `other_vendor_adapter`). For calibration the text says "where the project has a calibration tool", and names who does it otherwise: the Architect reads the journal by hand until the project has one |
| R3. "she", "her" for the owner | Stays; becomes "the owner" |
| R4. "in Russian", the label `Память:` | Stays; becomes "in the project's chat language (`chat_language`)". The label remains the literal the tool prints (F6) |
| R5. Named models, vendors, hosts, Windows commands, GitHub, CRLF | Stays as it is: the goal document counts these as supported environments |
| R6. "forge 2", "none yet in forge 2" | Stays; becomes "the forge", "none yet" |
| R7. "the factory" or "other factories" used loosely in a general rule | Stays; becomes "the product", "other products" |
| R8. A case tail with an old-forge pointer (`dev1.jsonl`, `FH-`, `fr:`, `fp:`, `FR-`, a `C:/QAFactory` path); 35 lines | The words of the event stay at the rule. The pointer moves to `rule-origins.md` under the same heading |
| R9. `carry:` lines (17), dropped and not-kept calibration rows and their legend (44 project-only lines in all) | The `carry:` lines move whole to `rule-origins.md`. The calibration rows and legend leave the general file too; their home is question Q1 |
| R10. "a free-agent arm" as a way to compare | Stays: a method, not a name |
| R11. A citation of this forge's work in a general file: `L-<n>`, `plan <h>`, a card (`B18`, `C1-8`) | Like R8: the words stay, the pointer moves to `rule-origins.md` under the same heading. N11 takes the 40 `L-` of `calibration.md`, each text node its own files (`CLOUD.md` 4, `TESTING.md` 4, `COORDINATOR.md` 3, skills 3, `plan 3.8` in `siblings.md`, `plan 3.11` in `CLAUDE.md`, and the card ids beside them). The words that describe the id form itself (`L-<n>`) stay |

Sections that move:
- `COORDINATOR.md`, Measuring runs: all 4 lines (R1).
- Package changes: 4 of 6 lines (the `factory/RULES.md` pass, `given`, the estimate, the CHANGELOG).
- Release: the line of the frozen repository moves whole. The line of the release copy is mixed and is split: the copy, its fingerprint and "no package update while a request's step runs" move; **"publication only on the owner's word" stays general**, in Release.

**Contradiction with the goal document.** It calls all 13 lines of those sections "entirely about the factory". Three are not: "asks a builder for more locally than the `forge/TESTING.md` scope", "at most one wait loop per round" and "Before a release (skill `product-docs`, C)". They stay general. The first two move to Dispatch form; the third stays in Release. Moving them out would drop general duties from the shipped forge. The publication duty above is a fourth, half a line.

**How a moved role line still reaches the role.** `dispatch.py new` prints the section of `forge/project/ROLES.md` for the dispatched role into its context lines, through the section reader it already has (`dispatch.py::section`). `CLAUDE.md` carries one general line: "the project's own rules for your role: `forge/project/ROLES.md`, when it exists". The start hook adds `forge/project/COORDINATOR.md` to its re-read line. This is one road on every host.

## 3. The project data file

Part 2, section 3: keys and which are nullable (3.1), the split tables (3.2), hook outcomes per consumer (3.3), chat language (3.4), the starter file (3.5).

## 4. Owner words, principles, stores

**Two registries, one reader.** `forge/owner-words.yaml` stays the project's registry at its path. `forge/forge-words.yaml` is new, has the same schema, and ships (F2). `words.py` alone reads both, so callers of `read_registry`, `resolve_id` and `id_cause` keep their calls.

- **Resolving.** An id is looked up in both files. Found in both: red, naming both. Found in neither: today's red line and door. `superseded` is computed over both, so a project's word can replace a forge word; the check of `supersedes` and `rests_on` ("names no earlier record") therefore counts the forge's records as earlier ones.
- **A replaced forge word outside the home.** Where `forge_home` is false, a general file's citation of a forge record that the project's registry supersedes is listed, never red: the project replaced one word and owes no edit of the shipped files that cite it (I1). At home it is red, as today.
- **Strict at home only.** With `forge_home` true, a general file that cites a record of the project's registry is red, with the door `words.py promote <id>`. In any other project such a citation is legal: the project edited a rule and cites its own word (I1). A project file may cite either registry.
- **Which records ship.** Exactly those that a general file cites after the text nodes, plus every record reached from them through `supersedes`, `rests_on` and the W-/D- ids in the fields `words.py` checks. Being cited decides, not the `scope` field: W-662LOQ has scope factory yet is cited by the roles today, and its lines leave with R1.
- **History inside a shipped record.** Its `carrier` and `executed_in` point into folders that do not ship. They are history: outside the home no check judges them (`words.py`, and `refs.py::words_findings`, which judges line references of a record). At home they are judged as today.
- **Moving.** `words.py promote <id>...` moves records and their closure byte for byte, under the journal lock, and prints what moved. It writes the receiving file first; section 5 holds the cut. `words.py add` writes only the project's registry. The records are verbatim quotes, so the ties check does not judge `forge-words.yaml`; it prints that it skipped it.
- **New numbers.** `add` takes 1 + the largest number over both files, plus the session tag. Two repositories can still issue the same number with the same tag (tags have 17,576 values). The both-files red catches that; phase 3's update must stop on it.
- **Merging.** `.gitattributes` and `worklist.py::STORES` get a row for the new file. Today `words.py::merge3` calls a base record that is gone on one side a loss, and `worklist.py::store_loss` does the same per merge commit in CI. After this phase a record is **moved**, not lost, when the same record, equal byte for byte, stands in the other registry of the same side; anything else stays a loss. In CI the side is a commit and the other file is read there. In git's merge driver only the three versions of one path arrive (`worklist.py::driver`), so N6 first measures how the driver learns the side's commit (N6's row); if it cannot, the driver stops as today, with a door naming the move. Two successors of one record after a merge are red and both are named, across the two files as well.

Size of the shipped registry, `estimate`: well under the 347 citations of the spike, since 84 leave with `rule-origins.md` and the suppress baseline. Command for the Lead after N11: `python -B forge/tools/words.py promote --dry-run --cited`.

**Principles.** General ones stay in `forge/PRINCIPLES.md`; the project's go to `forge/project/PRINCIPLES.md`. `words.py` reads both, and a key in both is red. Its walk, `words.py::principle_findings`, covers today `P_FILES` and `.claude/agents/*.md`; it gains the pages of `forge/project/`, so a citation of `P101` in `ROLES.md` is judged. Numbers stay as they are. A new project numbers its own from P101, so the citation pattern widens from two digits to three. The split is F1.

**Starting a new project.** One command: `python -B forge/tools/start_project.py --session S --chat-language L --product NAME`. Until phase 2 ships the secret table it is exercised in tests and scratch copies only (3.3).

1. It looks first. If any target exists, it names every one, creates nothing and exits 2. An empty file counts as existing; the door is "restore it from git, or remove it yourself". A run that was cut half-way meets the same refusal and the same door.
2. It creates the empty work list and the empty word registry through new functions in `worklist.py` and `words.py`, each store's only writer (both use their existing `render`, which also seals the work list).
3. It creates `logs/journal/`, a valid `project.json` with every key (its values: 3.5), and starters of `forge/BOOT.md` (with the two lines `words.py` requires exactly once), `forge/project/COORDINATOR.md`, `ROLES.md` and `PRINCIPLES.md`.

**First task.** While no journal line carries `issued`:
- `first_task` a number: `dispatch.py new` issues the larger of that number and 1 + the largest id in the journals and `clone_ids`. It does not grep the tracked files, because the shipped texts cite this repository's t- ids. For the same reason `clone_ids` reads `forge-words.yaml` only where `forge_home` is true.
- `first_task: null`: today's road, `--seed-from`, kept for a project that brings an older journal. The refusal then names both doors.

A refused issue writes no `prepare` line, as today. This repository has issued lines, so neither branch runs here.

## 5. Edges

Part 2, section 5.

## 6. How "works as before" is shown

Part 2, section 6. It also holds the basis of the changed `rule-cuts.json` setting, how moved lines stay visible to `rule_cuts.py`, and the byte ceilings of the pages in `forge/project/`.

## 7. Nodes

Code nodes land before tables, tables before texts. Owns are disjoint among nodes that may run together. Files with several writers are listed below the table and are written strictly in order.

| Node | Owns | After | Its draft still decides |
| --- | --- | --- | --- |
| N1 Data file, reader, ties check | `forge/tools/project.py` (`load`, `rows`, `check`), `ties.py`, `forge/project/project.json` (every key), `forge/baselines/ties.json`, `forge/rule-cuts.json` (`files`), the CI rows `project` and `ties` (`ties.py --home`, the project's row) and the mechanism rows of all these, `test_project.py`, `test_ties.py` | -- | The type table of keys; the exact `names` patterns, starting from the scouts' T1-T9, a folder name as its own string among them |
| N13 Tests of measuring tools and classes of tests | `measure/tests/`, the moved files of `forge/tests`, `forge/tests/conftest.py`, `forge/tests/helpers.py` (new), `test_universality.py` (new) and the split of `test_budgets.py`, `measure/tools/seeded.py::ALWAYS`, the `tests` row and test globs, the test lines of `project_files` | N1 | The class of each of the fifteen test files of section 2; how results are taken from two CI runs |
| N2 Ratchets | `ratchets.py`, `lint_`, `clone_`, `crap_`, `vulture_`, `suppress_`, `size_ratchet.py`, `ci.py`, their tests | N13 | The final `uses` words, so each tool's file list is unchanged; the token `{tests}` (below) |
| N3 Reference and mutation tools | `refs.py` (the empty project included), `rule_cuts.py`, `mutate_once.py`, `band.py`, `other_vendor.py`, their tests | N13 | How `mutate_once.py` offers Go when no Go root is listed; Q2 |
| N4 Hooks | `secret_scan.py`, `foreign_write.py`, `session_start.py`, `_io.py`, `git/pre-push`, `git/pre-commit`, `protected-roots.json` (deleted), their tests | N13 | Which start lines vanish when a key is `null`; the 9,500-byte cap still holds; the hook cost, measured before and after for each hook of 3.1; the doors of 3.3 |
| N5 Dispatch | `dispatch.py`, `product_docs.py`, `memory.py` (`find` with no archive), `retro.py`, `snapshot.py`, their tests | N13 | The form and size cap of the printed role section |
| N6 Two registries | `words.py`, `worklist.py`, `landing.py`, `forge/forge-words.yaml` (empty) and its row in `forge/mechanisms.json`, `.gitattributes`, `.gitignore`, their tests | N1 | Exact closure fields; the strict check stays "listed" until N14. **Measured first:** what the merge driver can read of each side's commit (`unknown`; command: a merge in a scratch repository whose driver prints its environment and `git rev-parse MERGE_HEAD`). Test rows: a record moved on one side while the other added a record; two successors |
| N7 Starting a project | `start_project.py`, `journal.py`, their tests | N6 | Texts of the starters |
| N8 Split tables | The six tables of section 2 and their twins; `carry.py`, `go_checks.py` (table reads only) and their tests | N2-N5, N7 | The side of each mechanism row (86 tied) by its protected file; the rows owed by the twins themselves |
| N15 Board and plugin names | `forge/board/board.js`, `index.html`, `serve.py`, `test_serve.py`, `forge/mods/.claude-plugin/marketplace.json` | N1 | One area: its label is the heading, no switch (W-885ZSB); shown by a before and after screenshot of both areas |
| N9 Coordinator's rules | `COORDINATOR.md`, `TESTING.md`, `CLOUD.md`, `siblings.md`, `forge/project/COORDINATOR.md` | N4, N8 | Class R1-R11 for each line, as a table |
| N10 Roles and skills | `CLAUDE.md`, `AGENTS.md`, `.claude/agents/`, `.claude/skills/`, `.codex/agents/`, `forge/project/ROLES.md` | N5, N9 | The same table |
| N11 Calibration and history | `calibration.md`, `rule-origins.md`, and the page Q1 names | N10, the answer to Q1 | Which calibration rows serve only the factory (K18, K19, K24, K25 are candidates) |
| N12 Principles | `PRINCIPLES.md`, `forge/project/PRINCIPLES.md`; in `words.py` the `P` pattern row, the walk of `principle_findings` over both principle files and the pages of `forge/project/`, and the red line for a key that stands in both | N6 | Nothing beyond the table F1 names |
| N14 Close | `forge-words.yaml` and `owner-words.yaml` through `promote`; strict check on; `baselines/ties.json` removed; leftover names in comments of files no node owned; the separation check of section 6 | all | What the baseline still holds |

Shared files, one writer at a time:
- `forge/baselines/ties.json`: N1 creates it; every later node that removes a name writes it, since a stale row is red (`ratchets.py::conclude`). The rule: rows are keyed by file (`<file>::<name>`); a node drops only the rows of its own files; one landing at a time, `ties.py --update` rerun after main is merged in.
- `forge/mechanisms.json`: N1, N6, N13, N2, N7, N8. `forge/ci-jobs.json`: N1, N13, N2, N8. `forge/rule-cuts.json`: N1, N8. `forge/budgets.json`: N8 only.
- `forge/project/project.json`: N1 writes every key; then N13 (`project_files`: the test lines). Another node that must change a value lands alone.
- The test globs in `size_ratchet.py` and `lint_ratchet.py`: N13, then N2.
- `forge/rule-origins.md`: N9, N10 and N11, each under the headings of its own files.
- `words.py`: N6, N12, N14. `worklist.py`: N6 only; N7 calls its function.
- `test_hooks.py`, `test_budgets.py`, `test_board_digest.py`: N13, then the node that owns the tool. N4 therefore comes after N13, no longer beside it.

N6 also builds the two store-creating functions that N7 calls.

**Mechanism rows of the project's tables.** `size_ratchet.py::MECH` matches one folder level, so `forge/project/*.json` is not seen today. N2 adds that glob. N1 writes the row for `project.json` beforehand (an extra row is only printed as ignored), N8 the rows for the twins. `forge/forge-words.yaml` is matched already, so its row lands with N6.

**Tests that move (N13).** The spike found 17 files that do not load without `measure/`; 15 import a measuring module.
- Move whole, their subject being only a measuring tool: `test_arm_prepare`, `test_calibration`, `test_cells`, `test_chat_gateway`, `test_codex_arm`, `test_collect_rank`, `test_prompt_templates`, `test_score`, `test_seeded`, `test_tree_tools`; and, by their imports from `measure/free-path/road`, `measure/tools` with `measure/mybooks/seeded`, and `measure/mybooks/traps`: `test_free_road`, `test_thin_pass`, `test_trap_scan`.
- Split, their subject being mixed: `test_log_signature` (calibration beside `ci`, `ratchets`, `rule_cuts`; it also imports helpers from `test_landing` and `test_hooks`) and `test_budgets` (one late import of `calibration`, and the `universality.py` tests).
- Stays: `test_other_vendor`; the helpers it takes from `test_codex_arm` move to `forge/tests/fixtures/`, where `fake_codex.py`, used by both, stays. `harness.py` and `refusing_arm.py` move with `test_seeded`.

**Helpers the moved tests need.** `forge/tests/conftest.py` gives two things: `symlink_to`, imported by `test_arm_prepare`, `test_collect_rank`, `test_score`, `test_tree_tools` (moved) and `test_factory_build`, `test_product_docs`, `test_ratchets_root` (staying); and the setting that turns off git's background maintenance for the run. Both go to `forge/tests/helpers.py`. Each folder's `conftest.py` applies the setting from there, and tests import `symlink_to` from `helpers`: two modules named `conftest` in one run make `from conftest import` ambiguous.

**The `tests` row and `crap`.** The pair `tests` -> `crap` stays general and is one pytest run over both folders, so the coverage of `measure/tools` still reaches `crap` through the one `feed`. The command names its folders by the token `{tests}`, which `ci.py::fill` replaces by the paths of the `code` rows with the capability `tests` (here `forge/tests measure/tests`); no such row: the token has no value, exit 3, as for the other tokens. N13 lands the two paths literally, with a row in the ties baseline; N2, the owner of `ci.py` and `crap_ratchet.py` (which runs the `tests` command itself when no coverage file is given), brings the token and drops that row.

Before and after are compared by collected ids and results (section 6). Today 48 test files, 4169 collected tests.

**A leak N13 must close in the same commit.** `measure/tools/seeded.py::ALWAYS` hides `forge/tests/test_seeded.py`, `test_chat_gateway.py` and `forge/tests/fixtures` from a role under exam. Moved without that list, the exam's answers become readable. The list gains `measure/tests` and keeps `forge/tests/fixtures`. This is one path constant under `measure/`, a direct result of the move the brief allows.

**Found by N1's draft, for the node drafts.** N8: `refs.json` scans `forge/*.md`, not `forge/project/*.md`; it adds that `scan` row. N13: the `code` row `{measure/tests: tests, test-lines}`. N14: deleting `ties.json` needs the lines `ratchet-raise: ties.json clear` and `basis`. N15: "forge2" also stands in `forge/mods/cost-band/` and in the owner's settings key `cost-band@forge2-mods`; the folder joins its owns, the key stays (a host tie, R5). N4: `test_start_cloud.py` pins the text of `OLD_REPOS`. The ties baseline is keyed by file and name (N1, fork 4), so a second line of a held name is red only after N14.

**L-631EVD (held)** writes the same rule files. The sections this phase changes are, in `COORDINATOR.md`: Acceptance, Tiers and roles, Escalation and delegation, Delegation and roles, Parallel writers, Owner's words and questions, Journal sessions and retro, Measuring runs, Cost of a mechanism, Package changes, Release, Dispatch form; and in the role files, the lines of map t-11219ZSB. L-631EVD waits for N11, or takes only sections not listed.

Price, `estimate`: 15 nodes, one over the goal document's 11-14: the board got a node of its own (N15, small). N2, N6 and N9 are the heaviest. Command to size a code node: `git diff --stat` of its branch against the draft's estimate.

## 8. Readers

Part 2, section 8.

## 9. Forks

- **F1. Which principles are general** -- ruled by the owner (W-885ZSB, W-886ZSB). Nine ship: P1, P9, P10, P11, P12, P14, P15 and the general parts of P22 and P27, in the words of `forge/specs/20261227-forge-standalone-principles-table.md` ("agent", not "role"; no stage, gate or tested project). Twenty-three stay with the factory; what is left of P27 and P22 stays there as P33 and P34. The same file names what follows for N10 and N12.
- **F2. The forge's own words.** (a) A second registry file -- recommended: the package copies a whole file, and an update never touches the project's. (b) One file with a scope mark: no second path, but each update must merge into the project's own store, the trouble the goal document describes in the old kit.
- **F3. Name and format of the data file.** (a) `forge/project/project.json` -- recommended: standard library, duplicate keys detectable, one folder for the whole layer. (b) YAML: comments allowed, but it needs a parser that hooks do not have. (c) A top-level folder: more visible, but a second root for every walker.
- **F4. Tools under `measure/` that serve the forge itself** (`calibration.py`, `codex_arm.py`, `chat_gateway.py`). (a) Phase 1 reaches them by key; phase 2 decides which move into the package -- recommended, since the brief bars wider change under `measure/`. (b) Move them now: two more nodes. Until this is decided, a new project has calibration rules and no counting tool; the duty is the Architect's, by hand (R2).
- **F5. The secret-pattern table.** Go code in `factory/` reads it too. (a) It stays; the key points to it, and phase 2's build copies it into the forge's package -- recommended: one source. (b) Move it under `forge/`: the factory's package would then depend on a forge path. Effect of (a), as ruled: until phase 2 a project without the table is refused at every commit, with a door that names the key (3.3), so no real new project starts before phase 3's install.
- **F6. Chat language.** (a) `chat_language` is read by texts and by the one Russian check; the `_ru` fields, the board's screen text and the `Память:` label stay -- recommended: 1.0.0 is for this owner. (b) Rename the fields: a rewrite of the work list and its history.

Questions from the fix round. In both, the code does not carry the direction as written. Ruled by the Architect: (a) in both.

- **Q1. Home of the dropped calibration rows and their legend (rows 5 and 21, class R9).** `rule_cuts.py::parse` reads only `carry:` and `rows:` ids in `forge/rule-origins.md`, so text moved there counts as cut and turns the check red. (a) They go to a page in the rule set, `forge/project/calibration-history.md`, seen through the glob `forge/project/*.md` -- recommended: the move is then visible and nobody has to confirm a cut. (b) They go to `rule-origins.md`, and N11's commit carries `rule-cut:` lines on an owner's word that covers this cut. Blocks only these rows in N11.
- **Q2. A new project after its first record or first card (row 5).** The direction covers a project with no card and no record. The next step breaks it twice. With a record and no card, `refs.py::check` again says "cannot judge". With one card of its own, every shipped code file is red, because each names a card of this forge in its first three lines (`# card: B13`) and `card_line_findings` wants a heading for it. (a) Outside the home the card line of a general file is not judged, and with no card heading only card ids are left out while the rest is judged -- recommended: the lines are history there, as `carrier` is. (b) The card lines leave the shipped code: every general code file changes, and `refs.py` needs another rule at home. Blocks only this part of N3.

## 10. Small choices closed by the designer

- Project tools keep their paths; the list `project_files` marks them. Their tests stay beside them in the same way.
- `forge/remote.json` stays a separate project file: it is push state, with one reader.
- `product_scope` keeps the old value, so no word record is rewritten.
- `ties.py` is a list tool of the existing `ratchets.py` driver, not a new form. `names` stands in its basis, so a changed pattern is a basis change.
- A missing twin table is legal; a missing key is not.
- `dispatch.py::CI_ONLY` becomes a field on the project's CI rows, not a key.
- Outside the forge's home the ties check prints "not judged here" and exits 0. The home's own CI row passes `--home`; deleting that row is red by `ci.py check`, as for any built row.
- The board's names are a key, `board_areas`, and not a field of the work list: the store's schema does not change.
- `start_project.py` names a secret table that does not exist yet, so the refusal at commit names the file to bring.

## 11. Reading trail

- Whole: the goal document, the three maps, both spike reports, `siblings.md`, `PRINCIPLES.md`, `BOOT.md`, `ci-jobs.json`, `carriers.json`, `AGENTS.md`, `.gitattributes`. The readers file: its first 13 of 81 lines.
- In part: `words.py` (registry, citations, BOOT, principles, add), `journal.py` (`clone_ids`, `issue`), `worklist.py` (`read_store`, seal lines), `dispatch.py` (constants), `ratchets.py`, `carry.py` and `session_start.py` (heads), `foreign_write.py::load_roots` and its caller, `COORDINATOR.md` (Measuring runs to Release; elsewhere the starts of lines), `rule-cuts.json`.
- Measured by Grep: word records of scope forge or both 431, factory or unknown 611; readers of `owner-words.yaml` 18 files, 53 hits; test files 48 by Glob.
- Not read: test bodies, `go_checks.py`, `size_ratchet.py` beyond its constants, the measuring tools beyond `seeded.py::ALWAYS`. Where a node rests on them, its row says what the draft decides.
- No shell: no command here was run by the designer. Counts of runs come from the spike report.
- Fix round, whole: the fixes file, both reviews, the goal document, the six split tables but `mechanisms.json`, `ci.py`, `size_ratchet.py`, `rule_cuts.py`, `ratchets.py`, `refs.py`, `words.py`, `band.py`, `secret_scan.py`, `foreign_write.py`, `_io.py`, `git/pre-push`, `git/pre-commit`, `forge/tests/conftest.py`, `ci.yml`, `board-data.yml`, `.gitignore`, `marketplace.json`, `protected-roots.json`.
- Fix round, in part: `dispatch.py` (constants, `section`, CI, memory and docs lines), `journal.py` (`clone_ids`, `issue`, `secret_gate`), `memory.py` (`memory_dir`, `all_terms`, `find`, `main`), `worklist.py` (question check, stores and merge driver), `replay.py` (head), `COORDINATOR.md` (Measuring runs to Dispatch form), record W-881ZSB.
- Fix round, by Grep: `factory` in `forge/board` (7 lines of `board.js` and `index.html`); the names of project files and split tables in `forge/tests` (pattern `factory-build.json|remote.json|product-docs.json|ci-jobs.json|secret-patterns.yaml|universality-names.json|go.mod|protected-roots|ci.yml|board-data.yml|release.yml`): `test_product_docs`, `test_dispatch_checks`, `test_token_tools`, `test_ratchets`, `test_score`, `test_factory_build`, `test_journal_dispatch`, `test_hooks`, `test_dispatch_paths`, `test_log_signature`, `test_budgets`, `test_mutate_once`, `test_board_digest`, `test_irreversible`, `test_go_checks`; users of `symlink_to` (7 files).
- Taken from our critic's review, not measured again: the 54 `L-` citations and their split by file, 4169 collected tests, the fixtures `go_control/` and `crap4go/`.
- W-881ZSB holds the owner's answers to three questions of the plan; no sentence of it speaks of the `rule-cuts.json` setting. It is cited as basis by the Architect's direction (row 21).

similar: the join of a general table with its project twin is one function for six tables, at the working tree and at a commit alike; the "exists, refuse" rule is one for every store; the exam's hidden-path list is a sibling of every test move; a card line in shipped code (Q2) is a sibling of the citations of R11.
friction: the readers list is mostly archive files (for `COORDINATOR.md`, 192 names, most under `forge/archive/`); a list without `forge/archive/` would fit one read. Fix round: the shapes and base readers of six tables had to be read from six tools, about 200,000 tokens; a digest of them in `given` would have halved the round.

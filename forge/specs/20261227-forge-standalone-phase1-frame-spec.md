# Phase 1 frame: the project's layer apart from the forge (L-705ZSB, t-11236ZSB)

designer: this file (first draft, for the Lead's acceptance)
manifest-skip: readers of every touched file -- the frame names files by class; each node's draft brings its own list
Память: вынести фордж отдельный репозиторий фреймворк любые проекты / forge standalone framework separate repository any project -- ничего (a miss is no proof); nearest W-414JGZ, W-565PGG, both about the factory's release

other-vendor: planned, one session, on the commit our plan critic reads (`.claude/skills/other-vendor/SKILL.md`, place 1); its verdict: `forge/specs/reviews/20261227-forge-standalone-phase1-frame-other-vendor-review.md`
forks ruled by the Architect, 27.12.2026 (technical choices; the owner may undo each): F2 (a), F3 (a), F4 (a), F5 (a), F6 (a). F1 is the owner's and blocks only N12.

Goal document: `forge/specs/20261227-forge-standalone-plan.md`. This is a frame. Every node draft follows it and settles only what its row in section 7 leaves open. "Maps" are t-11217ZSB (tools), t-11218ZSB (hooks and data) and t-11219ZSB (rules).

## 1. Scope, invariants, variety

After phase 1 a general file names nothing of this project, and this repository works as before. The package, the install, the update and the release build belong to phases 2 and 3.

| # | Invariant | Shown by |
| --- | --- | --- |
| I1 | A project may edit any general file at home (W-875ZSB). No general file becomes read-only, generated or hash-checked. | Checks that hold a general file to "names no project" run only where `forge_home` is true |
| I2 | Behaviour here does not change. | Each node: the same command before and after gives the same output (section 6) |
| I3 | Code reads a project's value by key and never supplies a default that names the factory. | The ties check; the edge rows of section 5 |
| I4 | One road for one action (axis 1). | One reader of the data file, one function that joins split tables, one creator per store |
| I5 | The meaning of a rule line does not change. | `rule_cuts.py` on each text node, and a critic who compares moved lines |
| I6 | An id means one record. | `words.py check`: an id in both registries is red |
| I7 | Code that cannot read the project's data says so and never locks a role in (P1, P15). | Hooks keep today's outcome for an unreadable table |

variety: none -- the factory's package does not change, so its twelve axes are untouched. The forge's own question, "what if the project is built another way", is answered by the keys of section 3.
Invariants of `factory/RULES.md`: none touched. The only possible move under `factory/`, the secret table, is declined in F5.
Siblings, axis 1: covered. The forge's future delivery build must reuse the form of `factory_build.py` (package list, digest). Phase 1 builds neither, and node drafts add no second packer.

Checks this frame adds or alters:

| Check | Owner served | Class |
| --- | --- | --- |
| `project.py check` (data file) | data (code) | shape |
| `ties.py` (a general file names the project) | data (code); the class of a new line is a role's judgment | presence |
| Duplicate row id across a split table | data (code) | xref |
| `words.py check`: id in both registries; at home, a general file cites a project record | data (code) | xref |
| Which records and principles are general | intent (the owner, F1); the Lead for records | judgment |

## 2. The boundary

**General** ships. **Project** stays. **Split** becomes one general file plus one project file. The boundary is data: the key `project_files` lists the project's paths and globs, and every other tracked file under `CLAUDE.md`, `AGENTS.md`, `.claude/`, `.codex/`, `.github/` and `forge/` is general. Project tools therefore stay where they are; moving them would only rewrite their callers. New project files go to the folder `forge/project/`.

### Tools (map t-11217ZSB, 32 files)

| Class | Files |
| --- | --- |
| Project (5) | `factory_build.py`, `go_checks.py` (with `go_metrics/`), `install_smoke.py`; also `universality.py` and `carry.py` (see below) |
| General, no name in code (10) | `clone_ratchet`, `crap_ratchet`, `landing`, `lint_ratchet`, `product_docs`, `replay`, `snapshot`, `tlc`, `trail`, `trim` (comment-only names are reworded by the node that owns the file) |
| General, names go to keys (17) | `archive`, `band`, `ci`, `dispatch`, `journal`, `memory`, `mutate_once`, `other_vendor`, `ratchets`, `refs`, `retro`, `rule_cuts`, `size_ratchet`, `suppress_ratchet`, `vulture_ratchet`, `words`, `worklist` |

The frame departs from the map twice. `universality.py` scans only `factory/` for the factory's own rule. `carry.py` checks the ledger of the move from the old forge. Both are general in form and project in subject. `dispatch.py` imports `carry` late, so that call is made only when the key `carry_ledgers` is not null.

`archive`, `memory` and `retro` hold only host ties (Windows, Claude and Codex folders, PowerShell). Those are supported environments and stay; only text that names this project changes.

### Hooks, board, CI, settings, data (map t-11218ZSB, 36 files)

| Class | Files |
| --- | --- |
| Project | `.github/workflows/ci.yml` and `release.yml`, `forge/remote.json`, `forge/factory-build.json`, `forge/product-docs.json`, `forge/universality-names.json`, `forge/board/check_coverage.py` |
| Folded into the data file, then deleted | `forge/hooks/protected-roots.json` (key `protected_roots`) |
| Split tables | `forge/mechanisms.json`, `forge/ci-jobs.json`, `forge/refs.json`, `forge/budgets.json`, `forge/carriers.json`, `forge/rule-cuts.json`; the project's rows go to `forge/project/<same name>` |
| General, names go to keys | `secret_scan.py`, `session_start.py`, `foreign_write.py`, `git/pre-push` |
| General, host ties stay | `_io.py`, `budget.py`, `codex_hook.py`, `git/pre-commit`, `.claude/settings.json`, `.codex/hooks.json`, `.codex/config.toml` |
| General, `_ru` fields and Russian screen text stay in 1.0.0 (F6) | `board/serve.py`, `board/digest.py` |
| General, unchanged | `hio.py`, `limits.json`, `pre_compact.py`, `dispatch_line.py`, `usage_line.py`, `board/answers.py`, `board-data.yml`, `caps.json`, `batteries.json` |

### Files no map covered (found by Glob for this draft)

| Class | Files |
| --- | --- |
| Project | `README.md`, `forge/BOOT.md` (keeps its path; its readers do not change), `forge/FACTORY.md`, `forge/rule-origins.md`, `forge/worklist.yaml`, `forge/owner-words.yaml`, `forge/worklist-rows.yaml`, `forge/baselines/*`, `logs/`, `forge/specs/`, `forge/archive/` |
| Split | `forge/PRINCIPLES.md` (F1), `.gitattributes` (the factory's lines stand under a comment head; the ties check skips the block) |
| General | `AGENTS.md`, `forge/siblings.md` (its product-docs row goes to the project's page), `.codex/agents/*.toml`, `forge/models/`, `forge/mods/`, `forge/tools/cloud_start.sh`, `forge/ci-requirements.txt`, board assets |

`rule-origins.md` is a project file because it is this repository's history. Its 48 citations therefore stop holding records in the shipped registry. Baselines are a project's own state, remade by each tool's `--update`; that removes the 36 citations of `baselines/suppress.json` in the same way.

### Rules (map t-11219ZSB, 17 files): each class decided once

A builder never decides a line alone. A line that fits no class goes back to the Lead.

| Class | Decision |
| --- | --- |
| R1. A duty that exists only for the product (`factory/`, `factory/RULES.md`, Go checks, measuring runs, the package, its release) | Moves whole to the project layer. Coordinator lines go to `forge/project/COORDINATOR.md`; role lines go to `forge/project/ROLES.md`, one heading per role |
| R2. A general duty that names a tool or folder under `measure/` | Stays; the path becomes "the project's `<key>`" (`calibration_tool`, `measure_root`, `other_vendor_adapter`) |
| R3. "she", "her" for the owner | Stays; becomes "the owner" |
| R4. "in Russian", the label `Память:` | Stays; becomes "in the project's chat language (`chat_language`)". The label remains the literal the tool prints (F6) |
| R5. Named models, vendors, hosts, Windows commands, GitHub, CRLF | Stays as it is: the goal document counts these as supported environments |
| R6. "forge 2", "none yet in forge 2" | Stays; becomes "the forge", "none yet" |
| R7. "the factory" or "other factories" used loosely in a general rule | Stays; becomes "the product", "other products" |
| R8. A case tail with an old-forge pointer (`dev1.jsonl`, `FH-`, `fr:`, `fp:`, `FR-`, a `C:/QAFactory` path); 35 lines | The words of the event stay at the rule. The pointer moves to `rule-origins.md` under the same heading |
| R9. `carry:` lines (17), dropped and not-kept calibration rows and their legend (44 project-only lines in all) | Move whole to `rule-origins.md` |
| R10. "a free-agent arm" as a way to compare | Stays: a method, not a name |

Sections that move:
- `COORDINATOR.md`, Measuring runs: all 4 lines (R1).
- Package changes: 4 of 6 lines (the `factory/RULES.md` pass, `given`, the estimate, the CHANGELOG).
- Release: 2 of 3 lines (the frozen repository, the release copy).

**Contradiction with the goal document.** It calls all 13 lines of those sections "entirely about the factory". Three are not: "asks a builder for more locally than the `forge/TESTING.md` scope", "at most one wait loop per round" and "Before a release (skill `product-docs`, C)". They stay general. The first two move to Dispatch form; the third stays in Release. Moving them out would drop general duties from the shipped forge.

**How a moved role line still reaches the role.** `dispatch.py new` prints the section of `forge/project/ROLES.md` for the dispatched role into its context lines, through the section reader it already has. `CLAUDE.md` carries one general line: "the project's own rules for your role: `forge/project/ROLES.md`, when it exists". The start hook adds `forge/project/COORDINATOR.md` to its re-read line. This is one road on every host.

## 3. The project data file

`forge/project/project.json`, JSON, UTF-8 (F3). The one reader is `forge/tools/project.py`, standard library only. Hooks load it through the loader `_io.py` already uses for `forge/tools`.

- `load(root)` returns the data and the list of problems.
- A **tool** prints the problems and exits 2.
- A **hook** uses its own key when that key is sound, prints the problem line, and otherwise keeps today's outcome for an unreadable table (`foreign_write.py`: "not checked", exit 0; `secret_scan.py`: "cannot judge").
- A tool that needs no key does not load the file, so a broken file never blocks its own repair.
- `rows(root, "<table>")` joins a general table with its project twin. No other code joins them.

Every key is required. `null` or `[]` means "this project has none" and is written on purpose. A missing key is an error, never read as `null`.

| Key | Value here | Read by |
| --- | --- | --- |
| `schema` | `project/1` | `project.py` |
| `forge_home` | `true` | `ties.py`, `words.py` |
| `names` | the ties patterns: factory, `measure/`, MyBooks, ao3, QAFactory, forge 2, Go tool names, old-forge id forms | `ties.py` |
| `project_files` | paths and globs of section 2 | `ties.py`, `words.py`; later the phase 2 build |
| `product_root` | `factory` | `dispatch.py` (MECHANISM, READER_ROOTS, CHANGE_PATHS, the `otherwise` and CI-only conditions), `words.py` (WALK_TOPS, scope), `suppress_ratchet.py`, `mutate_once.py` |
| `product_scope` | `factory`, the `scope` value in word records | `words.py` |
| `product_rules` | `factory/RULES.md` | `dispatch.py` |
| `product_design` | `forge/FACTORY.md` | `words.py`, `session_start.py` |
| `code` | rows `{path, uses}`; `uses` names capabilities such as ratchet, dead-code, refs, rule-code, mutate-python, mutate-go, mechanism, product-lines, test-lines, suppress | `ratchets.py`, `vulture_ratchet.py`, `refs.py`, `rule_cuts.py`, `mutate_once.py`, `size_ratchet.py`, `suppress_ratchet.py`, `dispatch.py` |
| `counted_rows` | `factory/data/gate-rules.yaml`, `factory/data/dashboard.yaml` | `size_ratchet.py` |
| `ci_setups` | `["go", "pip"]` | `ci.py` |
| `measure_root` | `measure` | `git/pre-push`, `dispatch.py` |
| `rates` | `measure/rates.yaml` | `band.py` |
| `calibration_tool` | `measure/tools/calibration.py` | rule texts; `project.py check` (it exists) |
| `other_vendor_adapter` | `measure/tools/codex_arm.py` | `other_vendor.py` |
| `carry_ledgers` | `forge/specs/recon/carry` | `dispatch.py` |
| `secret_patterns` | `factory/data/secret-patterns.yaml` | `secret_scan.py` |
| `protected_roots` | the four roots of today | `foreign_write.py` |
| `other_repos` | the two old repositories with their notes | `session_start.py` |
| `chat_language` | `ru` | rule texts, `worklist.py` (the "holds no Russian" check), `dispatch.py` (label) |
| `first_task` | `null` (numbering began long ago) | `journal.py` |

The forge's own folders (`forge/tools`, `forge/hooks`, `forge/board`) stand in `code` too. A project that does not want its ratchets to judge the forge's code leaves those rows out.

`measure_root`, `rates`, `calibration_tool` and `other_vendor_adapter` may be `null`. The tool then says "this project keeps no <thing>: not judged" and exits 0.

Unknowns answered by reading: `ROOTS`, `CODE_DIRS`, `WALK_TOPS`, `TABLE` and `ADAPTER` are plain constants used as defaults. The product's name is used as a **condition** in four places: `dispatch.py::otherwise_problems`, `dispatch.py::ci_only_lines`, `words.py::cite_findings` and `suppress_ratchet.py`. Each condition becomes "under `product_root`" and is false when that key is `null`.

Hook cost: one read of a file of a few KB per call, in place of the `protected-roots.json` read that `foreign_write.py` does today. `estimate`: about a millisecond. N1 measures it with the median of 20 runs of each hook before and after. More than 10 ms added at the median goes back to the Lead.

## 4. Owner words, principles, stores

**Two registries, one reader.** `forge/owner-words.yaml` stays the project's registry at its path. `forge/forge-words.yaml` is new, has the same schema, and ships (F2). `words.py` alone reads both, so callers of `read_registry`, `resolve_id` and `id_cause` keep their calls.

- **Resolving.** An id is looked up in both files. Found in both: red, naming both. Found in neither: today's red line and door. `superseded` is computed over both, so a project's word can replace a forge word at home.
- **Strict at home only.** With `forge_home` true, a general file that cites a record of the project's registry is red, with the door `words.py promote <id>`. In any other project such a citation is legal: the project edited a rule and cites its own word (I1). A project file may cite either registry.
- **Which records ship.** Exactly those that a general file cites after the text nodes, plus every record reached from them through `supersedes`, `rests_on` and the W-/D- ids in the fields `words.py` checks. Being cited decides, not the `scope` field: W-662LOQ has scope factory yet is cited by the roles today, and its lines leave with R1.
- **Moving.** `words.py promote <id>...` moves records and their closure byte for byte, under the journal lock, and prints what moved. `words.py add` writes only the project's registry. The records are verbatim quotes, so the ties check does not judge `forge-words.yaml`; it prints that it skipped it.
- **New numbers.** `add` takes 1 + the largest number over both files, plus the session tag. Two repositories can still issue the same number with the same tag (tags have 17,576 values). The both-files red catches that; phase 3's update must stop on it.
- **Merging.** `.gitattributes` and `worklist.py::STORES` get a row for the new file.

Size of the shipped registry, `estimate`: well under the 347 citations of the spike, since 84 leave with `rule-origins.md` and the suppress baseline. Command for the Lead after N11: `python -B forge/tools/words.py promote --dry-run --cited`.

**Principles.** General ones stay in `forge/PRINCIPLES.md`; the project's go to `forge/project/PRINCIPLES.md`. `words.py` reads both, and a key in both is red. Numbers stay as they are. A new project numbers its own from P101, so the citation pattern widens from two digits to three. The split is F1.

**Starting a new project.** One command: `python -B forge/tools/start_project.py --session S --chat-language L`.

1. It looks first. If any target exists, it names every one, creates nothing and exits 2. An empty file counts as existing; the door is "restore it from git, or remove it yourself".
2. It creates the empty work list and the empty word registry through new functions in `worklist.py` and `words.py`, each store's only writer (both use their existing `render`, which also seals the work list).
3. It creates `logs/journal/`, a `project.json` with every key (`forge_home: false`, `first_task: 1`, `chat_language` from the required option `--chat-language`, the layer's own paths in `project_files`, the rest `null` or `[]`), and starters of `forge/BOOT.md` (with the two lines `words.py` requires exactly once), `forge/project/COORDINATOR.md`, `ROLES.md` and `PRINCIPLES.md`.

**First task.** While no journal line carries `issued`:
- `first_task` a number: `dispatch.py new` issues the larger of that number and 1 + the largest id in the journals and `clone_ids`. It does not grep the tracked files, because the shipped texts cite this repository's t- ids.
- `first_task: null`: today's road, `--seed-from`, kept for a project that brings an older journal. The refusal then names both doors.

This repository has issued lines, so neither branch runs here.

## 5. Edges

| Edge | Invariant | Node |
| --- | --- | --- |
| Data file absent, empty, not UTF-8, not JSON, not an object, over 256 KB | One line with the file, the cause and a door (restore from git, or `start_project.py`); tools exit 2; no factory name is used instead | N1 |
| Key missing, unknown, of the wrong type, out of range, or standing twice | File and key named; `project.py check` lists all problems in one run | N1 |
| Key that a newer release dropped | Reported as unknown; the door says "remove it, or see the schema" | N1 |
| Required value `null` | Legal only for keys marked nullable in the schema table of `project.py`; otherwise named | N1 |
| Path with a space, Cyrillic or a backslash | Space and Cyrillic work as written; a backslash in a repository path is refused with the `/` form shown; `protected_roots` accepts both slashes, as today | N1, N4 |
| Path value that leaves the repository or does not exist | Leaving is refused, except in `protected_roots`; not existing is named by `project.py check` | N1 |
| `protected_roots: []` | Legal, "none". Today an empty list reads as an unreadable table | N4 |
| Project's data broken while someone repairs it | Editing it is never refused: `foreign_write.py` prints and passes, as today | N4 |
| Project twin of a split table absent | `rows` returns the general rows; twin unreadable: exit 2 naming it; same id in both: exit 2 naming both | N1 |
| No measuring folder | Counting tools say so and judge nothing, exit 0 | N3, N5 |
| General file names the project | `ties.py` red with `file:line: name`; until N14 a shrinking baseline holds the known ones, a new one is red at once | N1 |
| `names` empty at home | Exit 2, "cannot judge: no names": never green on no data | N1 |
| Untracked or binary file | Not judged; tracked files only, through the existing `ratchets.tracked` and `is_binary` | N1 |
| Word id in both registries, in neither, or superseded across files | Section 4 | N6 |
| `promote` of an id already there, unknown, or cut half-way | Named, nothing written; new files are written first, and a cut leaves the id in both files, which is red, never in none | N6 |
| Store creation where any target exists | Refused whole, nothing created | N7 |
| First task in two fresh clones | The session tag keeps the ids apart, as today | N7 |
| Role with no section in `ROLES.md`, or no such file | No line, no refusal | N5 |
| Linked worktree | `start_project.py` and `promote` refuse, as `words.py add` does | N6, N7 |

Battery `record-file` applies to one reader, `project.py::load`; every tool and hook reaches the file through it. Its test table (N1) holds one row for each: absent, empty, key absent, key null, wrong type, very large, duplicate key, unknown key, out of range, new key through the existing reader, key dropped by a release. The second reader is `rows`, with the same table over a twin file (N1). The third is the second registry through the existing `words.parse_bytes` (N6); there an unknown key and an old-release row follow today's record checks. No missed edge was found to add to `forge/batteries.json`.

## 6. How "works as before" is shown

Each node runs its commands on the commit before and after it and hands back the comparison.

- Walkers (N2, N3): the list of files each tool judges is identical.
- Hooks (N4): the existing hook tests pass with unchanged expected values. The start print is compared as text; the only differences allowed are those the node names.
- Tables (N8): the joined rows equal the old file's rows as a set, by id: 156 mechanisms and 35 CI jobs today, plus the rows this phase adds.
- Texts (N9 to N12): every moved line is found whole in its new home; `rule_cuts.py` is green. Its `files` list gains the `forge/project/*.md` pages in N1, before any text moves.
- Tests (N13): the count of collected tests before and after is the same.
- The factory: its CI jobs (`factory-build`, `install-smoke`, the `go-*` rows) are green on each pull request.

Current tests of general tools use `factory/...` paths as examples. Each code node gives its own tests a fixture `project.json` with an invented product, so the tests prove the key is read; one row per tool keeps this repository's real file.

## 7. Nodes

Code nodes land before tables, tables before texts. Owns are disjoint among nodes that may run together. Files with several writers are listed below the table and are written strictly in order.

| Node | Owns | After | Its draft still decides |
| --- | --- | --- | --- |
| N1 Data file, reader, ties check | `forge/tools/project.py`, `ties.py`, `forge/project/project.json` (every key), `forge/baselines/ties.json`, `forge/rule-cuts.json` (`files`), `test_project.py`, `test_ties.py` | -- | The type table of keys; the exact `names` patterns, starting from the scouts' T1-T9; hook cost measured |
| N13 Tests of measuring tools | `measure/tests/`, the moved files of `forge/tests`, `measure/tools/seeded.py::ALWAYS`, the `tests` row and test globs | N1 | The list of moved and split files (below) |
| N2 Ratchets | `ratchets.py`, `lint_`, `clone_`, `crap_`, `vulture_`, `suppress_`, `size_ratchet.py`, `ci.py`, their tests | N13 | The final `uses` words, so each tool's file list is unchanged |
| N3 Reference and mutation tools | `refs.py`, `rule_cuts.py`, `mutate_once.py`, `band.py`, `other_vendor.py`, their tests | N13 | How `mutate_once.py` offers Go when no Go root is listed |
| N4 Hooks | `secret_scan.py`, `foreign_write.py`, `session_start.py`, `_io.py`, `git/pre-push`, `protected-roots.json` (deleted), their tests | N1 | Which start lines vanish when a key is `null`; the 9,500-byte cap still holds |
| N5 Dispatch | `dispatch.py`, `memory.py`, `retro.py`, `snapshot.py`, their tests | N13 | The form and size cap of the printed role section |
| N6 Two registries | `words.py`, `worklist.py`, `landing.py`, `forge/forge-words.yaml` (empty), `.gitattributes`, their tests | N1 | Exact closure fields; the strict check stays "listed" until N14 |
| N7 Starting a project | `start_project.py`, `journal.py`, their tests | N6 | Texts of the starters |
| N8 Split tables | The six tables of section 2 and their twins; `carry.py`, `go_checks.py` (table reads only) and their tests | N2-N5, N7 | The side of each mechanism row (86 tied) by its protected file |
| N9 Coordinator's rules | `COORDINATOR.md`, `TESTING.md`, `CLOUD.md`, `siblings.md`, `forge/project/COORDINATOR.md` | N4, N8 | Class R1-R10 for each line, as a table |
| N10 Roles and skills | `CLAUDE.md`, `AGENTS.md`, `.claude/agents/`, `.claude/skills/`, `.codex/agents/`, `forge/project/ROLES.md` | N5, N9 | The same table |
| N11 Calibration and history | `calibration.md`, `rule-origins.md` | N10 | Which calibration rows serve only the factory (K18, K19, K24, K25 are candidates) |
| N12 Principles | `PRINCIPLES.md`, `forge/project/PRINCIPLES.md`, the `P` pattern row of `words.py` | N6, the owner's answer to F1 | Nothing beyond F1 |
| N14 Close | `forge-words.yaml` and `owner-words.yaml` through `promote`; strict check on; `baselines/ties.json` removed; leftover names in comments of files no node owned | all | What the baseline still holds |

Shared files, one writer at a time:
- `forge/mechanisms.json` and `forge/ci-jobs.json`: N1, N13, N7, N8. `forge/rule-cuts.json`: N1, N8.
- The test globs in `size_ratchet.py` and `lint_ratchet.py`: N13, then N2.
- `forge/rule-origins.md`: N9, N10 and N11, each under the headings of its own files.
- `words.py`: N6, N12, N14. `worklist.py`: N6 only; N7 calls its function.
- `project.json`: N1 writes every key; a later node that must change a value lands alone.

N6 also builds the two store-creating functions that N7 calls.

**Tests that move (N13).** The spike found 17 files that do not load without `measure/`; 15 import a measuring module.
- Move whole, their subject being only a measuring tool: `test_arm_prepare`, `test_calibration`, `test_cells`, `test_chat_gateway`, `test_codex_arm`, `test_collect_rank`, `test_prompt_templates`, `test_score`, `test_seeded`, `test_tree_tools`.
- To be judged by the draft from their imports: `test_free_road`, `test_thin_pass`, `test_trap_scan`.
- Split, their subject being mixed: `test_log_signature` (calibration beside `ci`, `ratchets`, `rule_cuts`) and `test_budgets` (one late import of `calibration`).
- Stays: `test_other_vendor`; the helpers it takes from `test_codex_arm` move to `forge/tests/fixtures/`.

Count: 48 test files before. Collected tests before: the Lead runs `python -m pytest forge/tests --collect-only -q` on N13's base; after, the same over `forge/tests measure/tests`; the two numbers are equal.

**A leak N13 must close in the same commit.** `measure/tools/seeded.py::ALWAYS` hides `forge/tests/test_seeded.py`, `test_chat_gateway.py` and `forge/tests/fixtures` from a role under exam. Moved without that list, the exam's answers become readable. This is one path constant under `measure/`, a direct result of the move the brief allows.

**L-631EVD (held)** writes the same rule files. The sections this phase changes are, in `COORDINATOR.md`: Acceptance, Tiers and roles, Escalation and delegation, Delegation and roles, Parallel writers, Owner's words and questions, Journal sessions and retro, Measuring runs, Cost of a mechanism, Package changes, Release, Dispatch form; and in the role files, the lines of map t-11219ZSB. L-631EVD waits for N11, or takes only sections not listed.

Price, `estimate`: 14 nodes, the top of the goal document's 11-14. N2, N6 and N9 are the heaviest. Command to size a code node: `git diff --stat` of its branch against the draft's estimate.

## 8. Readers

| Changed | Who reads it | Answer |
| --- | --- | --- |
| `protected-roots.json` | `foreign_write.py`, `test_hooks.py`; `dispatch.py::MECHANISM` by folder | Change in N4 |
| `owner-words.yaml` by path | 18 files of code and data (Grep, 53 hits). Through `words.py`: `carry`, `ratchets`, `memory`, `pre-push`. By path: `journal.clone_ids`, `landing`, `worklist`, `refs`, `replay`, `board/answers.py`, `board/serve.py`, `seeded.py` | `words`, `worklist`, `landing` in N6; `journal` in N7; `refs` in N3. For `replay`, the board and `seeded.py` N6's draft says whether they need the second file; the board shows the project's words, so it is expected unchanged |
| `ci-jobs.json` | `ci.py`, `crap_ratchet`, `size_ratchet`, `dispatch.py`, `ci.yml` | N2, N5; `ci.yml` calls `ci.py`, and N8 checks its two mentions |
| `mechanisms.json`, `budgets.json` | `size_ratchet`; `crap_ratchet` and `go_checks` read budgets | N2; `go_checks.py` moves to `rows` in N8 |
| `refs.json`, `rule-cuts.json`, `carriers.json` | `refs`; `rule_cuts` and `carry`; `session_start` and `snapshot` | N3; N3, with `carry.py` in N8; N4 and N5 |
| `BOOT.md` | start hook, `words.py`, 96 files | Unchanged: path and content stay |
| `COORDINATOR.md` headings and quotes | `dispatch.py::SPEC_RULES` and its Dispatch form reader; the start hook's line range | N9 keeps the quoted texts; the existing guard test stays green |

Blind spot: a path built from parts is not found by a search for the whole path. This is real here: `foreign_write.py` joins `"forge", "hooks", "protected-roots.json"`, and `refs.py` joins `"forge", "worklist.yaml"`. Every node draft searches the bare file name too.

## 9. Forks

- **F1. Which principles are general** (for the owner; blocks only N12). Test used: general if it says how agents, code and people work together; the project's if it says how software is tested or what the factory does.
  - General (14): P1, P3, P9, P10, P11, P12, P13, P14, P15, P18, P22, P25, P27, P31.
  - Project (18): P2, P4, P5, P6, P7, P8, P16, P17, P19, P20, P21, P23, P24, P26, P28, P29, P30, P32.
  - General rule files today cite P1, P13, P18, P27 and P31, all in the general group.
  - The 14 say "the factory" in the owner's own text. Options: (a) the owner approves one table of 14 rewordings, "the factory" to "the system" -- recommended, one sitting, and the shipped text reads true; (b) ship them verbatim with a note, and exempt the file from the ties check.
- **F2. The forge's own words.** (a) A second registry file -- recommended: the package copies a whole file, and an update never touches the project's. (b) One file with a scope mark: no second path, but each update must merge into the project's own store, the trouble the goal document describes in the old kit.
- **F3. Name and format of the data file.** (a) `forge/project/project.json` -- recommended: standard library, duplicate keys detectable, one folder for the whole layer. (b) YAML: comments allowed, but it needs a parser that hooks do not have. (c) A top-level folder: more visible, but a second root for every walker.
- **F4. Tools under `measure/` that serve the forge itself** (`calibration.py`, `codex_arm.py`, `chat_gateway.py`). (a) Phase 1 reaches them by key; phase 2 decides which move into the package -- recommended, since the brief bars wider change under `measure/`. (b) Move them now: two more nodes. Until this is decided, a new project has calibration rules and no counting tool.
- **F5. The secret-pattern table.** Go code in `factory/` reads it too. (a) It stays; the key points to it, and phase 2's build copies it into the forge's package -- recommended: one source. (b) Move it under `forge/`: the factory's package would then depend on a forge path. Until phase 2 a new project's secret scan says "cannot judge".
- **F6. Chat language.** (a) `chat_language` is read by texts and by the one Russian check; the `_ru` fields, the board's screen text and the `Память:` label stay -- recommended: 1.0.0 is for this owner. (b) Rename the fields: a rewrite of the work list and its history.

## 10. Small choices closed by the designer

- Project tools keep their paths; the list `project_files` marks them.
- `forge/remote.json` stays a separate project file: it is push state, with one reader.
- `product_scope` keeps the old value, so no word record is rewritten.
- `ties.py` is a list tool of the existing `ratchets.py` driver, not a new form.
- A missing twin table is legal; a missing key is not.
- `dispatch.py::CI_ONLY` becomes a field on the project's CI rows, not a key.
- Outside the forge's home the ties check prints "not judged here" and exits 0.

## 11. Reading trail

- Whole: the goal document, the three maps, both spike reports, `siblings.md`, `PRINCIPLES.md`, `BOOT.md`, `ci-jobs.json`, `carriers.json`, `AGENTS.md`, `.gitattributes`. The readers file: its first 13 of 81 lines.
- In part: `words.py` (registry, citations, BOOT, principles, add), `journal.py` (`clone_ids`, `issue`), `worklist.py` (`read_store`, seal lines), `dispatch.py` (constants), `ratchets.py`, `carry.py` and `session_start.py` (heads), `foreign_write.py::load_roots` and its caller, `COORDINATOR.md` (Measuring runs to Release; elsewhere the starts of lines), `rule-cuts.json`.
- Measured by Grep: word records of scope forge or both 431, factory or unknown 611; readers of `owner-words.yaml` 18 files, 53 hits; test files 48 by Glob.
- Not read: test bodies, `go_checks.py`, `size_ratchet.py` beyond its constants, the measuring tools beyond `seeded.py::ALWAYS`. Where a node rests on them, its row says what the draft decides.
- No shell: no command here was run by the designer. Counts of runs come from the spike report.

similar: the join of a general table with its project twin is one function for six tables; the "exists, refuse" rule is one for every store; the exam's hidden-path list is a sibling of every test move.
friction: the readers list is mostly archive files (for `COORDINATOR.md`, 192 names, most under `forge/archive/`); a list without `forge/archive/` would fit one read.

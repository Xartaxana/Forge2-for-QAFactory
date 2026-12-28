# N8: the six tables split into a general half and the project's (L-705ZSB, t-11283ZSB)

designer: this file; fix round by the Lead, 28.12.2026, after the plan review `reviews/20261228-forge-standalone-n8-split-tables-review.md` (findings 1-7)
second file: `forge/specs/20261228-forge-standalone-n8-split-tables-rows.md` (called "rows file"): scripts A, C, D, the whole halves B, the new rows E, F
Память: раздельные таблицы; таблица механизмов; общая и проектная половина / split table; mechanisms row; twin; two halves -- found only the history of single mechanism rows (L-656BVV, L-633EVD), nothing on a split (from the brief; not searched again, no shell)
manifest-skip: a run of any command -- the designer has no shell; every number marked `estimate` has its command

## 1. Scope, invariants, variety

Six tables (`mechanisms`, `ci-jobs`, `budgets`, `refs`, `rule-cuts`, `carriers`, all `forge/*.json`) are cut into a general half at the old path and a twin `forge/project/<same name>`. `carry.py` and `go_checks.py` stop reading a half by itself. No row loses a check, no ceiling rises.

**The two requirements that pull apart.** The Lead's way out holds: commit 2 is the pure move, shown equal by a command; commits 3 and 4 change words and settings, and the same command then prints exactly the changed rows. One correction to the size: 53 rows of general files name the project, but 33 of them (Go and factory CI rows, `rates`, `universality`, `go_metrics`, the views and gates) go to the twin with their words untouched but for the path of the job list. **20 are reworded.**

Invariants of the frame: I1 (a project may still edit the general half), I2 (section 5), I3 (`go_checks.py` keeps no fallback), I4 (one joiner, `project.rows`, reached through `ratchets.table`), I7 (a broken half is named, exit 2).
variety: none -- the factory's package does not change.
Invariants of `factory/RULES.md`: none touched. It names `forge/budgets.json` once, for `stage_start_load`, a row that stays general, so its sentence stays true.
`project differs:` a project with other files writes its own twin or none; every tool works with no twin (T2). `free agent:` nothing here starts or limits an agent; the tables are data on any harness.

| Check altered | Owner served | Class |
| --- | --- | --- |
| `refs.py` also scans `forge/project/*.md` and checks paths in the two rule pages | data (code) | xref |
| `size_ratchet.py` also counts the project's two rule pages | data (code); the word is the owner's, W-887ZSB | presence |
| T3: no general file's mechanism row stands in the twin | data (code) | xref |

Lands after N2, N3, N4, N5, N6, N7. If one is missing, the builder stops: before N2, N3 and N5 the tools read the general half alone and every moved row would lose its check.

## 2. The side of each row

### 2.1 The rule (script A decides; the builder judges nothing)

"Named" means a pattern of the key `names` matches, through `ties.pattern_of`. "Own" means a path is covered by `project_files` and is not a **place**. A place is a path that the starter (frame 3.5) or a general tool's own code names in every project: `forge/project/**`, `BOOT.md`, `worklist.yaml`, `worklist-rows.yaml`, `owner-words.yaml`, `baselines/**`, `specs/**`, `archive/**`, `logs/**`, `rule-origins.md` (`rule_cuts.py` reads ids there), `remote.json` (`pre-push` refuses without it). Their content is the project's, but the row about them holds everywhere.

| Table | A row is the project's when |
| --- | --- |
| `ci-jobs.json` | its command or a feed command names an own path, or passes ` --home` (the frame gives that row to the home) |
| `mechanisms.json` | a path id: own. `ci:<id>`: the side of that job. A prefix of `counted_rows` (`gate:`, `view:`): always. `settings:`: never |
| `refs.json`, `allow`, `legacy` | the file is covered by `project_files` (content, so places count too), or the token is a record or card key, `card line`, or named |
| `refs.json`, `scan`, `line_ok`, `path_scan`, `code_kinds`, `path_suffixes` | the glob or string is own or named |
| `refs.json`, `line_ref_aliases`, `local_roots` | always: `refs.py` itself calls the aliases "those of this repository" |
| `budgets.json`, `rule-cuts.json`, `carriers.json` | whole halves in the rows file, B; no other node writes them |

A row the rule does not know (another prefix, a `ci:` row with no job) stops the script with `undecided:`; it goes to the Lead. New rows of N2 to N7 are decided by the same rule; the field N5 adds to five Go rows travels with its row.

### 2.2 What it gives today

- `ci-jobs.json`, project, 21: `universality`, `install-smoke`, `install-smoke-windows`, `factory-build`, `carry`, `rates`, `ties` and the 14 `go-*`. General, 16: `tests`, `lint`, `clone`, `crap`, `size`, `suppress`, `vulture`, `secrets`, `words`, `rule-cuts`, `worklist`, `refs`, `landing`, `product-docs`, `tlc`, `project`.
- `mechanisms.json`, project, 81: 44 own files, `forge/tools/go_metrics` (the facts file marks it general; the glob `go_metrics/**` covers the folder itself), 10 views, 5 gates, 21 `ci:`. General, 80, among them five that the facts file marks `project`: `worklist.yaml`, `worklist-rows.yaml`, `owner-words.yaml`, `remote.json`, `project/project.json`. **Why:** `size_ratchet.py` finds these files in every project, so without a shipped row a new project is red on files the forge itself made it create.
- `refs.json`: the table in the rows file. The five general `allow` rows are `n/a` and `before/after` of `builder.md`, `origin/main` of `critic.md`, `n/a` and `.md` of `COORDINATOR.md`. `TESTING.md::factory/hooks/` is the project's: its token names the factory, and N9 drops it with the words.
- `budgets.json`, project: `factory_code`, `gate_rules`, `go_cyclomatic`, `go_cognitive`, `go_coverage` (read by `go_checks.py` alone). `rule-cuts.json`: `factory/RULES.md`, `W-188`. `carriers.json`: the row of measuring runs.

### 2.3 Order

`project.rows` gives the general rows, then the twin's.
- The one feed (`tests` to `crap`) stands whole in the general half, so no general row is fed by a project row. `ci.jobs` judges the joined list and refuses the reverse.
- `code_kinds` keeps all ten rows in the general half, so its first match is unchanged.
- `rule-cuts.json::files` ends with `factory/RULES.md` today, so the join is the same list and `rule_cuts.py` sees no changed setting. This is why `rule-origins.md` stays general: moving it would reorder the list.
- `carriers.json`: the moved row is the last one.

## 3. Code

`forge/tools/go_checks.py`. `go_metrics` reads one file by path and needs `crap_limit` (general) with `go_cyclomatic` and `go_coverage` (project). So it gets the joined table as one temporary file; each half alone would end in "budgets require".

```python
BUDGETS = "forge/budgets.json"


def budgets_file(data, folder):
    """The joined table as one file: go_metrics takes a path, and neither half holds all three of its rows."""
    path = os.path.join(folder, "budgets.json")
    with open(path, "w", encoding="utf-8") as handle:
        json.dump(data, handle)
    return path
```

- `cognitive_args(root)`: `data = ratchets.table(root, BUDGETS)`; `rel` goes. The rest stays.
- `metrics`: `data = ratchets.table(root, BUDGETS)` in place of the two lines that build and read the path; inside the temporary folder `budgets = budgets_file(data, folder)`.
- `zeroed_budgets(root)`: `data = ratchets.table(root, BUDGETS)`; its key check stays; its text becomes `"%s or its twin in forge/project: rows.%s.ceiling must be an integer" % (BUDGETS, key)`. `crap4go_findings`: `rows = zeroed_budgets(root)`, `zero = budgets_file(rows, folder)`; the own `open` goes.

`forge/tools/carry.py`, `Rules.__init__`: the file check and the JSON step become

```python
        cfg = ratchets.table(root, rule_cuts.REL)  # F4 of review 3: only `files` is judged here; the other keys are rule_cuts.py's alone
```

`Refuse` is `Cannot` here, so exit 2 stays. `import json` goes (its one use), and the docstring says "the joined `files`". Two texts for a broken file change: `forge/rule-cuts.json: absent` and `forge/rule-cuts.json: not valid JSON (...)`.

`.github/workflows/ci.yml`, comments only. Line 1: `The job list is forge/ci-jobs.json and its twin, joined by ci.py: this file names no job.` In the line on matrix entries: `is a group of rows of that list (`group` key) ...`. **The words `forge/project/` must not stand in this file:** `test_ci_setup_steps_in_workflow` refuses any job id there as a word, and `project` is a job id. The calls of `ci.py` pass no `--list`, so they take the joined list since N2.

`forge/FACTORY.md`, the table row of the gate ceiling: the path becomes `forge/project/budgets.json`.

## 4. Lines owed

| Row | Line in commit 4 | Rests on |
| --- | --- | --- |
| `budgets.json::rules_worker`, gains `forge/project/ROLES.md` | `ratchet-raise: budgets.json rules_worker -- W-887ZSB` | the owner's word (record read): the project's pages may be counted, no ceiling rises |
| `budgets.json::rules_coordinator`, gains `forge/project/COORDINATOR.md` | `ratchet-raise: budgets.json rules_coordinator -- W-887ZSB` | the same |
| `budgets.json::forge_code`, `uses` in place of `paths` | none: N2 resolves `forge-lines` to the same four globs in the same order | N2's draft and its review. If `size_ratchet.py` prints `scan narrowed` for it, the builder stops: the lists differ |
| `rule-cuts.json`, `refs.json`, `ci-jobs.json`, `mechanisms.json`, `ties.json` | none: equal after the join; `ties.json` only shrinks | section 5 |

**The scan row.** `refs.json::scan` gains `forge/project/*.md`. On the day it finds nothing: the folder holds only `project.json` (Glob, 28.12.2026). If N12's page lands first, `refs.py check` judges it; a red line there goes to the Lead.
**One row beyond the wish.** `path_scan` gains `forge/project/COORDINATOR.md` and `ROLES.md`. `CLAUDE.md`, the role files and `COORDINATOR.md` have their paths checked today; without these entries every line N9 and N10 move would lose that check.

**Ties rows that leave, 17:** `budgets.json::{factory,measure}`, `carriers.json::measure`, `ci-jobs.json::{factory,measure,go-gates}`, `mechanisms.json::{factory,measure,forge-2,go-gates,old-forge}`, `refs.json::{factory,measure,qafactory,forge-2,old-forge}`, `rule-cuts.json::factory`. After that a project's row that holds one of the names is red in `ties` when a later branch puts it into a general half. A row that holds none (36 today, the three Go limits and `W-188` among them) has no detector there; the critic of that branch reads its side by rule 2.1.

## 5. Before and after, per reader

`B` is the commit the branch starts from, `S` the commit of the pure move, `N` the branch's head. Each command runs at `B` and at `N`, and the outputs are compared.

| Reader | Command | Allowed difference |
| --- | --- | --- |
| all six tables | script C with `B`, at `S` | none: exit 0 |
| the same | script C with `B`, at `N` | the rows of the rows file, D, E, F, and nothing else |
| `ci.py` | `ci.py matrix`, `ci.py check --base B` | the order of entries (`tlc` comes third; inside `quick-a` general jobs run first); the set, runners and `go`/`pip` flags are equal |
| `size_ratchet.py` | `--base B` | order of the budget lines; `mechanism rows:` counts six more items; no `ignored:` line that `B` lacks; `forge_code` and the figure line move by the size of the diff |
| `refs.py` | `check --base B` | none |
| `rule_cuts.py` | `--base B` | none, no `files key changed` |
| `carry.py` | `check`, `dropped` | none |
| `snapshot.py` | `--close` | none, the row order included |
| `dispatch.py` | the `ci jobs:` line of a `new` in a scratch clone | order of ids |
| `crap_ratchet.py` | `--list` with no coverage file | none |
| `go_checks.py` | `cognitive`, `crap`, `crap4go` | none; in CI if Go is not at hand |
| `ties.py` | `--home --list` | the 17 rows are gone |
| `words.py` | `check` | 17 citations fewer (`D-162ZSB` of the ties rows that leave); fewer records in the line on general files; `scope mismatch` lines name the twin |

**Against N8 itself.** In a scratch clone one empty commit on top of `N`, then the same commands with `--base N`: all green, no `born:` line.
**A twin deleted at HEAD.** In the same clone, each twin deleted in a commit of its own, base `N`: `ci.py check` 1; `size_ratchet.py` 1 (mechanisms, and `row removed` for budgets); `refs.py check` 1; `rule_cuts.py` 1. For `carriers.json` no tool is red: T3 is its detector.
**No direct reader is left:** `git grep -nE "(mechanisms|ci-jobs|budgets|refs|rule-cuts|carriers)\.json" -- forge/tools forge/hooks forge/board`; every hit is a constant given to the joiner, a message or a comment.

**What only CI can show.** The step that lists jobs is green and gives the same set of entries as the last run on main; each Go job has its Go set-up; `go-crap` prints `go-crap: 0 findings` twice (both modules read the temporary file); `install-smoke-windows` and `go-windows` run on Windows; `all-green` is green. The first pull request after the landing judges a base that already has twins: the Lead reads its `ci.py check`, `size` and `rule-cuts` lines once.

## 6. Tests, strongest first

Code added: about 14 nonblank lines (`estimate`; `git diff --stat` of commit 1). The rows T1 to T4 take about 50, as built by the plan review. See fork F3 on the limit of `TESTING.md`.

test: T1 `test_go_checks.py::test_both_halves_reach_the_go_tools`: general half `crap_limit` 20, twin `go_cyclomatic` 15, `go_coverage` 85, `go_cognitive` 13. `crap`: the file after `-budgets` holds all four rows; `cognitive`: `-over 13`; `crap4go`: both ceilings 0 in its file. The twin `{bad`: exit 2 and the text names `forge/project/budgets.json`.
test: T2 `test_home.py::test_the_general_halves_stand_alone`: the six real general halves copied to an empty folder, no twin, no data file: `ci.jobs` accepts the list (so no general row is fed from the twin), `size_ratchet.check_rows`, `refs.load_cfg` and every `rule_cuts.CHECKS` entry accept theirs, `snapshot.carrier_rows` gives rows.
test: T3 `test_home.py::test_each_half_holds_its_own_rows`: in the real twin of `mechanisms.json` every id without a colon is covered by `project_files` and is none of `forge/worklist.yaml`, `forge/worklist-rows.yaml`, `forge/owner-words.yaml`, `forge/remote.json`, `forge/project/*.json` (their rows ship); its `ci:` ids are exactly the ids of the real twin of `ci-jobs.json`; the joined carriers hold a row that starts with `measure/runs`.
test: T4 `test_carry.py`, one row in `test_rule_homes`: a twin whose `files` names one more page; a carry line of that page is judged, though the general half does not name it.

Existing rows that change: `test_rule_cuts_unread`, two expected texts (section 3), the same exit 2. No other expected value changes.

**What each test file of the node opens**

| File | Opens | After N8 |
| --- | --- | --- |
| `test_go_checks.py` | invented `budgets.json` in a temporary root; its two fixtures | the same, and an invented twin |
| `test_carry.py` | invented tables only | the same, and an invented twin |
| `test_home.py` | the real job list through `ci.jobs` (N2), the general `budgets.json` for `boot_page`, `ci.yml` | T2 and T3 add the six halves; `boot_page` stays general, so its line is untouched |
| `test_ratchets.py::test_ci_real_feed` | the row `crap` | unchanged, a general row |
| `test_token_tools.py` | the real `carriers.json` | unchanged: it reads the general half as sample data; its row names no count (to be confirmed by the run) |
| `test_log_signature.py` | copies the general `rule-cuts.json` | unchanged: the half is valid alone, `not_confirming: []` passes `CHECKS` |
| `test_budgets.py`, `test_refs.py`, `test_rule_cuts.py`, `test_project.py` | invented tables (Grep) | unchanged |

The frame asks for a trace: the builder runs the first three files once under an audit hook that logs each open under the repository's root, and hands the list back.

## 7. Edges

| Edge | Outcome | Shown by |
| --- | --- | --- |
| Every row has a side | rule 2.1; an unknown row stops the script | script A, its counts |
| A general row that only names the project | reworded, never moved | rows file D; `ties.py --home` |
| Joined equals old | equal by key and content | script C at `S` |
| General row fed by a project row | refused, exit 2 | T2; N2's test J |
| `forge_code` by `uses` | same number, no line | `size_ratchet.py --base B` |
| No twin at all, a new project | each table is accepted alone | T2 |
| Twin absent, in the tree or at a commit | the general rows | `test_project.py`; T2 |
| Twin empty, `null`, broken, a scalar in it, the same key in both | exit 2, the file named | `test_project.py`, one road; T1 for this node's readers |
| Twin deleted at HEAD | section 5 | the scratch clone; T3 for carriers |
| Main brings new rows while the branch is open | the builder takes main's six files, deletes the twins, runs A, B, D, E, F again | script C against the new `B` |

Battery `record-file`. Both readers of the node (`go_checks.py`: budgets, `carry.py`: rule cuts) reach the file only through `project.rows`, whose table in `test_project.py` holds the parser's rows.

| Battery row | `go_checks.py` | `carry.py` |
| --- | --- | --- |
| absent file | not applicable apart: `rows` raises, exit 2 | `test_rule_cuts_unread`, row 1 |
| empty file | the parser's row in `test_project.py` | the same |
| a key absent | `test_crap4go`, row `budget`; `test_checks`, `invalid` | `files` absent: today's row |
| a key null | not applicable apart: read as a wrong type by the present checks | the same |
| a value of the wrong type | the present key checks, unchanged | `test_rule_cuts_unread`, row 3 |
| a very large file | `project.TABLE_LIMIT`, `test_project.py` | the same |
| a duplicate key | the parser's row; the same row in both halves: `test_project.py` | the same |
| an unknown extra key | in a general half ignored, as today; in a twin refused by `rows` | the same |
| a value out of range | `go_metrics` judges its limits, `main_test.go` | not applicable: a list of texts |
| a new key through an existing reader | `uses` is read by `size_ratchet.py` (N2's table); `go_metrics` ignores it | not applicable: no new key |
| a row a new release no longer permits | not applicable: no form is withdrawn here | the same |

No missing row was found for `forge/batteries.json`.

otherwise:

| Choice | A case it does not name |
| --- | --- |
| The side of a row (script A) | stops, `undecided:`, to the Lead; the row stays where it is |
| Old words not found (script D) | printed; allowed only for rows of N2, N4, N5, N6, else to the Lead |
| A name left in a general row | printed, exit 1, to the Lead; no words of the builder's own |
| A half that cannot be read | exit 2 naming the file, never read as "no rows" |
| A script C difference at `S` | the move is not committed |

## 8. The builder's card (one card; it fits one builder)

- goal: the six tables stand in two halves; every tool gives the output of section 5.
- owns: the six `forge/*.json` tables and six twins `forge/project/*.json` (without `project.json`), `forge/tools/{go_checks,carry}.py`, `forge/tests/{test_go_checks,test_carry,test_home}.py`, `forge/baselines/ties.json`, `.github/workflows/ci.yml` (two comments), `forge/FACTORY.md` (one path).
- given: this file, the rows file, `forge/tools/project.py`, the landed `ratchets.table`, `ci.jobs`.
- commits, in this order:
  1. `go_checks.py`, `carry.py`, T1, T4. No table changes yet, so every output is that of `B`.
  2. The pure move: script A with `--write`, the halves of B by hand; script C exits 0 before the commit; its output is in the hand-back.
  3. Script D, then the rows of E; `ci.yml`, `FACTORY.md`; T2, T3.
  4. The rows of F, with the two `ratchet-raise:` lines of section 4 in the message.
  5. `python -B forge/tools/ties.py --home --update`; the diff of the baseline is 17 rows removed, none added.
- the six rows of E owe nothing before commit 3, because checks judge the head; the branch is pushed only after commit 5.
- alone: no other branch that writes one of the six tables lands between commit 2 and the merge.
- narrow commands: `python -B -m pytest forge/tests/test_go_checks.py forge/tests/test_carry.py forge/tests/test_home.py -q -p no:cacheprovider`; `python -B forge/tools/ci.py --only size,refs,rule-cuts,carry,ties,project,words --base B`; the commands of section 5.
- stop: `forge_code` reads as narrowed; script A says `undecided:`; a table of B differs from the facts file.
- size, `estimate`: code +16/-20 lines, tests about 50; the rest is data that moves.

## 9. Readers

The Lead's list, live names; blind spot by Grep of the bare file names over `measure/**/*.py` (2 hits, both a frozen exam input), the rule pages, `factory/RULES.md`, `FACTORY.md`, `worklist-rows.yaml`.

| Read by | Answer |
| --- | --- |
| `size_ratchet`, `ci`, `crap_ratchet`; `refs`, `rule_cuts`; `dispatch`, `snapshot` and through it `session_start` | unchanged here: joined by N2, N3, N5 |
| `go_checks.py`, `carry.py`, their tests; `test_home.py` | changed, sections 3 and 6 |
| `project.py`, `test_project.py` | unchanged |
| `test_budgets`, `test_ratchets`, `test_refs`, `test_rule_cuts`, `test_log_signature`, `test_token_tools`, `test_start_tools`, `test_hooks`, `test_dispatch_checks`, `test_dispatch_paths` | unchanged, section 6 |
| `ci.yml`, `FACTORY.md`, `baselines/ties.json` | changed |
| `factory/RULES.md`, `worklist-rows.yaml`, `fixtures/go_control/cognitive.go`, `CLAUDE.md`, `TESTING.md`, `calibration.md` | unchanged: they name the table, and its name stays |
| `COORDINATOR.md` (Cost of a mechanism), `builder.md`, skills `boot-diet`, `session-handoff` | unchanged here; N9 and N10 say which half takes a new row: a row about a project file goes to `forge/project/`. N10 owns one more condition: `rules_worker` now counts `forge/project/ROLES.md` and had 46 bytes free on 28.12.2026, so N10's commits leave the general files small enough for N7's starter of that page; its DoD runs `size_ratchet.py` in a tree with the starter. |
| `carry.py` read by `dispatch`, `refs`, `rule_cuts`, `test_token_tools`; `go_checks.py` by `critic.md`, `CLOUD.md`, `test_dispatch_checks` | unchanged: commands and exits stay |

**Wishes left to N8, each answered**

| From | Wish | Answer |
| --- | --- | --- |
| Frame, notes | the scan row | section 4, with `path_scan` |
| Frame, 3.2 and section 6 | three raise lines | two; `forge_code` owes none (N2) |
| Frame, section 7 | rows owed by the twins | rows file E |
| Frame, section 8 | two mentions in `ci.yml` | section 3 |
| N1 | `rule-cuts.json` joins to the same order | 2.3 |
| N13, N2 | the read of `test_home.py` | done by N2 |
| N13 | `test_ci_real_feed` stays general | yes, `crap` is general |
| N3 | card and work-list rows of `allow`, `W-188` | the twins, 2.2 |
| N4 | the row of `protected-roots.json` | N4 deletes it (ruled) |
| N5, N7 | none | N5's new field and N7's row pass through script A |

## 10. Forks

- **F1. Where the paths of measuring runs go when they leave eight places of general rows.** (a) The row keeps its numbers and names the record (L-677NVY, L-97, L-513LOQ, L-681YTF), which holds the path -- recommended: no other file, and the number keeps its carrier. (b) The pointers move to `forge/rule-origins.md`, as class R8 does for rule texts: one more writer of a file that N9 to N11 own, about eight lines. (c) The rows stay as they are under the ties baseline until N14: no work now, but N14 needs an empty baseline.
- **F2. In which half the twins' own mechanism rows stand.** (a) General -- recommended: a twin is a place the forge defines; a project that makes its first twin is not red for lack of a row. Cost: a project without twins reads up to six `ignored:` lines. (b) In the twin: no such lines, but each new project writes the forge's reasons itself.
- **F3. Tests beyond the code's lines.** The branch adds about 14 lines of code and splits 300 rows of data. (a) T1 to T4 all stand, about 35 lines over -- recommended: T2 and T3 are the only standing guards of the split itself. (b) By the letter of `TESTING.md` only T1 stands; T2 and T3 become commands run once, and a general row put into a twin later is found by nobody before phase 2.

Ruled by the Lead, 28.12.2026, the owner away, until the Architect's check: (a) in all three. F3 is an exception to the volume rule of `TESTING.md` item 5 for this node alone: what T2 and T3 guard is split data, not the 14 lines of code.

## 11. Small choices closed

- `remote.json` and `rule-origins.md` count as places, though the starter does not write them: general code names both.
- The scripts are not committed: a kept tool would owe a card line, a mechanism row and tests for one use.
- `code_kinds` for Go and TypeScript stay general: kinds of files, not this project.
- `product-docs` and `tlc` stay general with their set-up: their tools are general.
- The count "34 today" and "six rows" leave the rows of `ci-jobs.json` and `carriers.json`; a half makes them false.
- Two mechanism rows, `pre-push` and `remote.json`, are reworded though `ties.py` does not match "measure clearance"; the facts file counted them.

## 12. Reading trail

- Whole: the facts file, both frame parts, `project.py`, `project.json`, `ci-jobs.json`, `budgets.json`, `rule-cuts.json`, `carriers.json`, `carry.py`, `go_checks.py`, `ci.py`, `size_ratchet.py`; record W-887ZSB.
- In part: `mechanisms.json` (lines 1-60, 94-99, 135-165; of the other rows only the ids), `refs.json` (lines 1-130, 480-546; the `allow` rows of general files by Grep), N2's draft (sections 4.1 to 4.5), N3's draft (section 14), `ties.py` (12-75), `test_home.py` (60-154), `test_go_checks.py`, `test_carry.py`, `go_metrics/main.go` (`readLimits`), `ci.yml` (head).
- By Grep: `N8` in all standalone drafts; `refs.py`, `rule_cuts.py`, `ratchets.py` (functions named here), `pre-push`; ties rows of the six tables (17).
- Not read: the drafts of N1, N4, N5, N6, N7, N13 beyond their lines on N8 and the tables; `test_token_tools.py`, `test_log_signature.py` beyond the lines Grep showed; the words of the 71 mechanism rows not listed above.
- `estimate, not verified`: the three scripts, all counts of 2.2 (command: script A without `--write`), the outcomes of section 5.

similar: a tool that hands a table's path to another program (`go_metrics`) is a reader no import search finds; a job id that is also a folder name (`project`) makes the workflow's text test catch paths; counts written into mechanism rows ("34 today") go stale at each change of a table.
friction: `mechanisms.json` costs about 35,000 tokens to read in full; a digest of the 20 general rows would have halved this draft's reading.

# Node N1: the project data file, its reader, the ties check (L-705ZSB, t-11242ZSB)

designer: this file; fix round by the Architect after the plan review `forge/specs/reviews/20261227-forge-standalone-n1-data-file-review.md` (fixes 1-9, texts as the review gives them)
frame: `forge/specs/20261227-forge-standalone-phase1-frame-spec.md` and its part 2; section numbers "frame n" point there
Память: файл данных проекта; проверка привязок к проекту; общий файл называет проект / project data file; ties check; a general file names the project -- found: three conversations hold the words "файл данных проекта" in another sense (the product's description, a task list); on the ties check: ничего
variety: none -- no line under `factory/` changes; the forge's own question, "what if the project is built another way", is answered by the keys
landing: the owner's word on the ratchet settings is given: W-887ZSB.
forks ruled by the Architect, 27.12.2026: (a) in all six of section 11; question 1: D-162ZSB; question 2: W-887ZSB.

## 1. Scope

No existing tool reads the new file yet; N2 to N15 move them to it. Owns: `forge/tools/project.py`, `forge/tools/ties.py`, `forge/project/project.json`, `forge/baselines/ties.json`, `forge/rule-cuts.json` (list `files` only), rows `project` and `ties` of `forge/ci-jobs.json`, five rows of `forge/mechanisms.json`, `forge/tests/test_project.py`, `forge/tests/test_ties.py`.

Invariants in play: I1 (nothing is judged outside the home), I2 (no existing tool changes), I3 (no default for a missing key), I4 (one reader, one joiner, the existing list-tool driver).
Invariants of `factory/RULES.md`: none touched.

| Check added | Owner served | Class |
| --- | --- | --- |
| `project.py check` | data (code) | shape |
| `ties.py` | data (code); the class of a new line is a role's judgment | presence |
| `ties.py --home` | data (code); whether a widened boundary is right is the critic's | presence |
| same key in both halves of a split table | data (code) | xref |

No existing function takes a more consequential role.
Direction of error: `project.py` errs red. `ties.py` errs red on a common word equal to a name, green on a name built at run time (no detector).

## 2. `forge/tools/project.py`

First line `# card: L-705ZSB`, then the docstring. Standard library only, never `ci`, `ratchets` or `journal` (they will import it). `argparse` is imported inside `main`, since hooks load this module on every call. No text in it names this project: the ties check judges it.

Constants: `REL = "forge/project/project.json"`, `LIMIT = 262144` bytes for the data file, `TABLE_LIMIT = 1048576` for one half of a split table (`mechanisms.json` is over a hundred KB, `estimate`; `wc -c forge/mechanisms.json`). A file of exactly the limit is read.

`class Broken(Exception)`: the one error. Each caller turns it into its own refusal.
`Problem(key, text)`: a namedtuple; `key` is `None` when the file as a whole cannot be read. `text` is one printed line and starts with `REL`; with a `rev` it starts `<first 12 characters of rev>:<REL>: ` and carries no door.

| Function | Behaviour |
| --- | --- |
| `load(root, rev=None)` -> `(data, problems)` | Never raises: a `Broken` of the byte reader becomes a problem with key `None`. `data` holds only sound keys. Whole file unreadable, or absent in the working tree: `({}, [Problem(None, ...)])`. Absent at a commit: `(None, [])`, "born", legal |
| `read(root, keys, rev=None, out=print)` -> `{key: value}` | What every tool calls. Prints a problem of another key as one line through `out`; raises `Broken` with the joined lines for a problem of `keys` or of the whole file; `None` for "born" |
| `rows(root, table, rev=None)` | Joins a split table, section 4 |
| `covers(patterns, rel)` | True when `rel` matches one path or glob of `patterns`, section 3.3 |
| `check(root, out=print)` -> exit code | Judges the whole file, section 5 |
| `main(argv)` | `project.py check [--root D]`; `--root` defaults to the repository this file stands in. It first sets `errors="backslashreplace"` on stdout and stderr, as `ratchets.guarded` does. A usage error is argparse's exit 2 |

**Reading bytes.** One private function serves the data file and both halves of a table.
- Working tree: read `limit + 1` bytes. `FileNotFoundError` is "absent"; any other `OSError` is "cannot be read (<strerror>)", with no absolute path.
- Commit: `git ls-tree -z --full-tree <rev> -- <rel>`. Empty output is "absent at the commit"; a failed command is `Broken` naming the revision, never "born". Then `git cat-file blob <rev>:<rel>`. Run git with a 30 s timeout and with every `GIT_*` variable removed, as `journal.py::git_rc` does: a git hook's `GIT_DIR` would answer for another tree.
- Over the limit: `Broken`, "over <limit> bytes".

**Parsing.** Strict UTF-8, then `json.loads` with a pairs hook and with `parse_constant` raising (`NaN` is no value). An empty or blank file says "empty". `ValueError` and `RecursionError` are "not valid JSON". A top level that is not an object says "not one JSON object".
The pairs hook returns a dict subclass that remembers its repeated keys. A top-level repeat is a problem of that key ("stands twice") and the key is left out of `data`. A repeat inside a value is a problem of the top-level key that holds it. In a split table any repeat is `Broken`.

**Text of a problem.**

| Case | Text after `forge/project/project.json: ` |
| --- | --- |
| whole file | `<cause> (door: restore it from git, or write a new one with forge/tools/start_project.py)` |
| key absent, nullable | `key <k>: missing: <means>; null means none` |
| key absent, a list | `key <k>: missing: <means>; [] means none` |
| key absent, otherwise | `key <k>: missing: <means>; a value is needed` |
| `null` where not legal | `key <k>: null is not legal: <means>`; for a list add `; write [] for none` |
| unknown key | `key <k>: unknown: remove it, or see KEYS in forge/tools/project.py` |
| wrong type or value | `key <k>: <what is wrong and the form it needs>`; in a list the row's number, from 1, stands first |

`<means>` is the third field of the key's row in the table `KEYS`, written in the code as `key: (judge, nullable, means)`, in the order of 3.1. A judge takes the value and returns the fault's text or `""`.

## 3. Keys

### 3.1 The type table

"On disk": `project.py check` also says when the path does not exist. Every key is required.

| Key | Type | Null | On disk | Reader | `means` |
| --- | --- | --- | --- | --- | --- |
| `schema` | the text `project/1` | no | | `project.py` | the form of this file |
| `forge_home` | boolean | no | | `ties`, `words`, `refs`, `memory`, `journal` | true only in the repository where the forge itself is developed |
| `names` | list of name rows | list | | `ties` | the names of this project a general file must not hold |
| `project_files` | list of globs | list | yes | `ties`, `words`, the phase 2 build | the paths that belong to the project, not to the forge |
| `product_root` | path | yes | yes | `dispatch`, `words`, `suppress_ratchet`, `mutate_once` | the folder of the product |
| `product_scope` | word, none of `forge`, `both`, `unknown` | yes | | `words` | the scope word of the product in the owner's records |
| `product_rules` | path | yes | yes | `dispatch` | the product's own rule file |
| `product_design` | path | yes | yes | `words`, `session_start` | the product's design page |
| `docs_data` | path | yes | yes | `dispatch`, `product_docs` | the map of the product's code to its pages |
| `code` | list of code rows | list | yes | `ratchets`, `vulture_ratchet`, `refs`, `rule_cuts`, `mutate_once`, `size_ratchet`, `suppress_ratchet`, `dispatch`, `ci` | the code folders and what judges each |
| `counted_rows` | list of `{path, prefix}` | list | yes | `size_ratchet` | the data files whose rows count as mechanisms |
| `measure_root` | path | yes | yes | `git/pre-push`, `dispatch` | the folder of measuring runs, held back from a push |
| `rates` | path | yes | yes | `band` | the price table of models |
| `price_module` | path | yes | yes | `band` | the module that turns tokens into money |
| `calibration_tool` | path | yes | yes | rule texts | the tool that counts calibration rows |
| `other_vendor_adapter` | path | yes | yes | `other_vendor` | the program that runs another vendor's session |
| `carry_ledgers` | path | yes | yes | `dispatch` | the folder of carry ledgers |
| `secret_patterns` | path | **no** | yes | `secret_scan` | the table of secret paths and values |
| `protected_roots` | list of absolute paths | list | | `foreign_write` | folders outside the repository no agent writes to |
| `other_repos` | list of `{repo, note}` | list | | `session_start` | other repositories a session is told about |
| `board_areas` | list of `{id, label, plan, epics, goal, aim}` | list | | `board/serve.py` | the areas of the board; the first is the default |
| `chat_language` | two or three lower-case letters | no | | rule texts, `worklist`, `dispatch` | the language of the chat with the owner, for example en |
| `first_task` | whole number from 1; a boolean is not one | yes | | `journal` | the number of the first task of a new project |

### 3.2 Forms

- **Path.** A non-empty string relative to the repository, written with `/`. Refused, each with its own text: a backslash (the text shows the `/` form); a leading `/`, a drive letter or a `..` part ("leaves the repository"); an empty or `.` part, a trailing `/`, a control character, and `*` or `?` outside `project_files` ("names one path"). A space and Cyrillic are legal.
- **Absolute path** (`protected_roots`). A drive letter with either slash, or a leading `/`, as `foreign_write.py::load_roots` takes today; both slashes are legal; existence is not judged, since the folders live on one machine.
- **Word.** `[a-z0-9][a-z0-9_-]*`. Used for `product_scope`, `prefix`, the `id` of an area and of a name.
- **Rows.** Each row holds exactly its fields; a missing or extra field is a fault naming it. Text fields are non-empty strings. An `id` stands once in its list.
- **Name row** `{id, kind, value}`. `kind` is `folder` or `regex`. A `folder` value is one path part. A `regex` value must compile and must not match the empty text; `re.error`, `OverflowError` and `RecursionError` are each a fault of `names`.
- **Code row** `{path, uses}`. `uses` is a non-empty list of words from the table below. A path may stand in several rows, a path with the same word once: the list tools keep their roots, in order, in the `basis` of their baselines, and `suppress` needs another order than `ratchet`.

The words of `uses` are closed here, so N2 and N3 only read them. Each reproduces today's constant.

| Word | What it says of the path | Constant it replaces |
| --- | --- | --- |
| `ratchet` | Python judged by clone, crap, lint | `ratchets.ROOTS` |
| `dead-code` | Python judged by vulture | `vulture_ratchet.ROOTS` |
| `refs` | a card that owns a path here is a code card | `refs.CODE_DIRS` |
| `rule-code` | a rule may move to code here | `rule_cuts.CODE` |
| `mutate-python` | a Python mutant may be placed here | `mutate_once.PY_DIRS` |
| `mutate-go` | the root of a Go module for mutants | `mutate_once.py::go_paths` |
| `mechanism` | a folder: its `*.py` and `*.yaml`, one level deep; a file: itself | the project's and tool rows of `size_ratchet.MECH` |
| `go` | each Go package here is a mechanism and product lines | `size_ratchet.GO_ROOTS` |
| `product-lines` | Python lines counted as product | `size_ratchet.PRODUCT` |
| `forge-lines` | Python lines counted in `forge_code` | `budgets.json` row `forge_code` |
| `test-lines` | Python lines counted as tests | `size_ratchet.TESTS` |
| `tests` | a folder the `tests` job runs, and lint reads beside `ratchet` | the CI row `tests`, `lint_ratchet.EXTRA` |
| `suppress` | Python searched for suppression comments | `suppress_ratchet.SCOPE`, the `.py` globs |
| `suppress-go` | Go searched for them | the same, the `.go` glob |

The globs that hold for every project (`forge/hooks/git/*`, `forge/*.json`, `forge/tools/*.sh` and the like) stay constants of their tools.

### 3.3 `covers`

Compare part by part, split at `/`: `**` as a whole part stands for any number of parts, none included; any other part goes through `fnmatch.fnmatchcase`, so `*` never crosses a folder; `[` is an ordinary character. No matcher of today fits: `rule_cuts.in_set` and `size_ratchet.glob` know no `**`, `refs.glob_match` matches under any folder, `ratchets.files_of` reads the disk, not a commit.

### 3.4 Values for this repository: `forge/project/project.json`

Write this file as it stands, UTF-8, LF, no BOM.

```json
{
  "schema": "project/1",
  "forge_home": true,
  "names": [
    {"id": "factory", "kind": "regex", "value": "(?i:(?<!qa)(?<!qa-)(?<!tmp_path_)(?<!default_)(?<!row_)(?<!satis)factor(?:y|ies)|фабри[кч])"},
    {"id": "measure", "kind": "folder", "value": "measure"},
    {"id": "mybooks", "kind": "regex", "value": "(?i:mybooks)"},
    {"id": "ao3", "kind": "regex", "value": "(?i:(?<![a-z0-9])ao3(?![a-z0-9]))"},
    {"id": "qafactory", "kind": "regex", "value": "(?i:qa-?factory|xartaxana|(?<![a-z0-9])i_mas(?![a-z0-9]))"},
    {"id": "forge-2", "kind": "regex", "value": "(?i:forge[ -]?2(?![0-9]))"},
    {"id": "go-gates", "kind": "regex", "value": "go_checks|go_metrics|gofmt|golangci|staticcheck|errcheck|crap4go|(?<![\\w-])go-(?:fmt|vet|test|mod|dead|crap|cognitive|clone|race|fuzz|windows|cover)(?![\\w-])"},
    {"id": "old-forge", "kind": "regex", "value": "(?<![\\w-])(?:F[HSR]-|FG)\\d|(?<![\\w:])f[rp]:[A-Z]|dev1\\.jsonl|forge-repo"}
  ],
  "project_files": [
    "README.md", "factory/**", "measure/**", "logs/**",
    "forge/project/**", "forge/specs/**", "forge/archive/**", "forge/baselines/**",
    "forge/BOOT.md", "forge/FACTORY.md", "forge/rule-origins.md",
    "forge/worklist.yaml", "forge/worklist-rows.yaml", "forge/owner-words.yaml",
    "forge/remote.json", "forge/factory-build.json", "forge/product-docs.json", "forge/universality-names.json",
    "forge/board/check_coverage.py",
    "forge/tools/factory_build.py", "forge/tools/go_checks.py", "forge/tools/go_metrics/**", "forge/tools/install_smoke.py",
    "forge/tools/universality.py", "forge/tools/carry.py",
    ".github/workflows/ci.yml", ".github/workflows/release.yml", ".github/workflows/board-data.yml"
  ],
  "product_root": "factory",
  "product_scope": "factory",
  "product_rules": "factory/RULES.md",
  "product_design": "forge/FACTORY.md",
  "docs_data": "forge/product-docs.json",
  "code": [
    {"path": "factory", "uses": ["ratchet", "mutate-go"]},
    {"path": "forge/tools", "uses": ["ratchet", "dead-code", "refs", "rule-code", "mutate-python", "mechanism", "go", "product-lines", "forge-lines"]},
    {"path": "forge/hooks", "uses": ["ratchet", "dead-code", "refs", "rule-code", "mutate-python", "mechanism", "product-lines", "forge-lines"]},
    {"path": "forge/board", "uses": ["ratchet", "dead-code", "refs", "rule-code", "mutate-python", "product-lines", "forge-lines"]},
    {"path": "measure/tools", "uses": ["ratchet", "dead-code", "refs", "rule-code", "mutate-python", "mechanism", "product-lines", "forge-lines"]},
    {"path": "forge/tests", "uses": ["tests", "test-lines"]},
    {"path": "forge/mods", "uses": ["refs"]},
    {"path": "factory/tools", "uses": ["refs", "rule-code", "mechanism", "go", "product-lines"]},
    {"path": "factory/cmd", "uses": ["refs", "rule-code", "go"]},
    {"path": "factory/data", "uses": ["mechanism"]},
    {"path": ".github/workflows/release.yml", "uses": ["mechanism"]},
    {"path": ".github/workflows/board-data.yml", "uses": ["mechanism"]},
    {"path": "forge", "uses": ["suppress"]},
    {"path": "measure", "uses": ["suppress"]},
    {"path": "factory", "uses": ["suppress", "suppress-go"]}
  ],
  "counted_rows": [
    {"path": "factory/data/gate-rules.yaml", "prefix": "gate"},
    {"path": "factory/data/dashboard.yaml", "prefix": "view"}
  ],
  "measure_root": "measure",
  "rates": "measure/rates.yaml",
  "price_module": "measure/tools/price.py",
  "calibration_tool": "measure/tools/calibration.py",
  "other_vendor_adapter": "measure/tools/codex_arm.py",
  "carry_ledgers": "forge/specs/recon/carry",
  "secret_patterns": "factory/data/secret-patterns.yaml",
  "protected_roots": [
    "C:/QAFactory/ao3-wrapper", "C:/QAFactory/mybooks-stand/MyBooks",
    "C:/QAFactory/mybooks-stand/test-automation-framework", "C:/QAFactory/forge-repo"
  ],
  "other_repos": [
    {"repo": "Xartaxana/QAFactory", "note": "qa-factory/"},
    {"repo": "Xartaxana/Forge-for-QAFactory", "note": "old forge, frozen 25.11.2026, ai-packages/qa-factory/"}
  ],
  "board_areas": [
    {"id": "factory", "label": "Фабрика", "plan": "План фабрики", "epics": "Эпики фабрики",
     "goal": "Цель фабрики — повышать качество выпускаемого продукта.", "aim": "Повышать качество выпускаемого продукта"},
    {"id": "forge", "label": "Forge", "plan": "План Forge", "epics": "Эпики Forge",
     "goal": "Forge создаёт и поддерживает инструменты для разработки фабрики.", "aim": "Создавать и развивать лёгкую QA-фабрику"}
  ],
  "chat_language": "ru",
  "first_task": null
}
```

Sources: `board_areas` from `board.js` (map `areas`; `render` for plan, epics, goal; `tree` for aim); `other_repos` from `session_start.py::OLD_REPOS`; `protected_roots` from `protected-roots.json`. The builder compares these texts by a small script, not by eye.

Left out on purpose:
- `factory/hooks` and `factory/tests`, which today's constants name, hold no file (Glob), so the judged lists do not change.
- The test files of project tools: N13 writes the test lines of `project_files`. Until then their hits stand in the baseline.

### 3.5 Source of each name

T1-T9 are the patterns in the Trail of map t-11217ZSB; the other two maps are named by task.

| `id` | Map row it comes from | Note |
| --- | --- | --- |
| `factory` | T1 (148 hits in 16 tools); t-11218ZSB and t-11219ZSB, `factory` | Any case. pytest's `tmp_path_factory`, `default_factory`, `row_factory` and `satisfactory` are excluded: general code may use them, the hits would never reach zero. The Russian word stands in `board.js` |
| `measure` | T2 `measure/`; t-11218ZSB row `git/pre-push` | A path form and a whole quoted string |
| `mybooks`, `ao3` | T2; t-11218ZSB row `protected-roots.json` | |
| `qafactory` | T5, `i_mas` included; T6; t-11218ZSB rows `session_start.py`, `remote.json` (the account name) | `factory` skips these hits |
| `forge-2` | T6 `forge2-repo`; t-11219ZSB, "forge 2" | Also `forge2-mods` |
| `go-gates` | T3 `gofmt`, `golangci`; T4 `go-`; t-11218ZSB rows `ci-jobs.json`, `mechanisms.json`; t-11219ZSB rows of `builder.md`, `critic.md` | Fork 2 |
| `old-forge` | T6 `forge-repo`; t-11219ZSB, the old-forge id search | Ids only; fork 3 |

Not taken: T7 (she, her, Russian text): R3, R4, F6; T8 (models), T9 (Windows): R5.

## 4. `rows(root, table, rev=None)`

`table` is the general file's path. The twin is `forge/project/<same file name>`. Both are read at the same `rev`.

| Table | Joined list -> key of a row |
| --- | --- |
| `forge/mechanisms.json` | `rows` -> `id` |
| `forge/ci-jobs.json` | the whole file, a list -> `id` |
| `forge/budgets.json` | `rows`, an object -> its own keys |
| `forge/refs.json` | `allow` -> (`file`, `token`); `legacy` -> `file`; `scan`, `code_kinds`, `line_ok` -> `glob`; `line_ref_aliases`, `local_roots`, `path_scan`, `path_suffixes` -> the string |
| `forge/rule-cuts.json` | `files`, `not_confirming` -> the string |
| `forge/carriers.json` | the whole file, a list -> `carrier` |

It returns a document of the general file's shape: general rows first, then the project's, each in its written order.

| Outcome | Result |
| --- | --- |
| twin absent, in the tree or at the commit | the general document as it is |
| general file absent at a commit | `None`: the caller prints "born", as `ratchets.base_doc` does |
| general file absent in the working tree | `Broken` naming it |
| either half unreadable, not JSON, a key twice, over `TABLE_LIMIT` | `Broken` naming that half |
| the same row key in both halves | `Broken` naming both files and the key |
| the twin holds a key that does not join (a scalar such as `schema`) | `Broken` naming the twin and the key |
| a joined part of another type than the general one | `Broken` naming the twin |
| a joined list the twin lacks | the general list as it is |
| a joined list the twin holds and the general half lacks | `Broken` naming the general file and the list |
| `table` is none of the six | `Broken`, "no split table" |

A row with no key, or a row key twice inside one half, is left to the table's own checks on the joined result. No caller exists until N2 and N3.

## 5. `project.py check`

It prints every problem of the file in one run, then every path marked "on disk" that does not exist, as `<REL>: key <k>: not there: <path>`. A glob counts as there when one file matches (`glob.iglob` with `root_dir`, `recursive` and `include_hidden`, stopped at the first match). The last line is `project: green, <n> keys, <file>` or `project: red, <n> problems, <file>`; `<file>` is the full path, so a run from a copy shows which tree it judged.

Exit 1 on any problem, a whole-file one included. A path that is not there is exit 1 where `forge_home` is true and only printed elsewhere (fork 1).

## 6. `forge/tools/ties.py`

First line `# card: L-705ZSB`. A list tool of the driver in `ratchets.py`: a module with `SPEC`, `basis()`, `scan(root, args, data)` and `main(argv)`.

- `SPEC = ratchets.Spec("forge/baselines/ties.json", scope=<the globs below>)`; rows `{id, reason}`.
- **What is judged.** Tracked files (`ratchets.tracked`) that exist on disk and are `CLAUDE.md`, `AGENTS.md`, `.gitattributes`, `.gitignore`, or stand under `.claude/`, `.codex/`, `.github/`, `forge/`; less those `project.covers(project_files, rel)` takes; less binary ones (`ratchets.is_binary`, printed through `ratchets.listed_row`); less `forge/forge-words.yaml`, which is printed as `not judged: forge/forge-words.yaml (verbatim records)` when tracked.
- `tracked` answers `None`: `Refuse`, "git cannot list the files". No general file left: `Refuse`, "no general file", never green on no data.
- **Block of the project's lines.** In `.gitattributes` and `.gitignore` reading stops at a line that is exactly `# project lines`. N6 puts that head above the product's lines; until then the baseline holds both files.
- **Match.** Line by line. `regex`: `re.search`. `folder` X, any case: X followed by `/` or `\` and not preceded by a letter, digit, `_`, `.` or `-`; or X as a whole string in single or double quotes. So `"measure", "tools"` is found.
- **Site.** One per file and name: identity `ratchets.encode("<file>::<id>")`, detail `<file>:<line>: <id>` for the first line, then `, also lines ...` with at most five more numbers and `+<n>` for the rest. (`suppress_ratchet.update_with_record` writes a row per site, and a repeated id is refused at the next read.)
- Files are read by `ratchets.parse_all(..., read=ratchets.utf8_of)`: a tracked text file that is not UTF-8 is a red "cannot parse", never clean.
- `basis()` is `{"tool": "ties/1", "roots": [...], "names": <the rows as written>}`. No `python` key: the result does not depend on it. A changed pattern is a basis change: exit 2 with the driver's door, then `ratchet-raise: ties.json basis -- <id>`.

**`main`.** `basis()` is called with no argument, so `main` loads first, in this order, under `ratchets.guarded`; any other exception prints `cannot judge: ...`, exit 2, as in `vulture_ratchet.main`:

1. A parser from `ratchets.parser` plus `--home` takes its own options by `parse_known_args`; the rest goes on unchanged. Root: `ratchets.root_of`.
2. `project.read(root, ("forge_home", "names", "project_files"))`; `Broken` becomes `ratchets.Refuse`, exit 2.
3. `forge_home` false: with `--home` print `ratchets.finding(project.REL + "::forge_home", "is not true: the home's own check cannot be switched off")`, exit 1; without it print `ties: not judged here: forge_home is false`, exit 0.
4. `names` empty: `Refuse`, "no names", exit 2.
5. The three values go to a module-level dict that `basis()` and `scan()` read.
6. Base: `ratchets.base_of(root, args.base)`, once. Unless `--basis` is given, print the changes of the boundary: for each entry of `project_files` and `names` added or gone against the base, `boundary: <key> + <entry>` or `- <entry>`. A base with no data file: `born: <base> holds no forge/project/project.json`. A base whose keys cannot be read: `boundary not compared: <why>`. These lines never change the exit code.
7. Hand on `["--root", root]`, `["--base", base]` when there is one, and the rest: first to `suppress_ratchet.update_with_record(module, argv)`, then, when that returns `None`, to `ratchets.entry(module, argv)`. Only the first writes new rows of a baseline (`vulture_ratchet` takes the same road); `ratchets.update` only removes.

Exit codes: 0 green or not judged here, 1 red, 2 cannot judge. Code 3 cannot occur.

## 7. Data rows

**`forge/baselines/ties.json`.** The builder's last step, once the rest is committed, and again after main is merged in: `python -B forge/tools/ties.py --update --record D-162ZSB`. Report the row count. A general file that is not UTF-8: stop and name it to the Lead.

**`forge/rule-cuts.json`, `files`**, in this order (the project's entry last, so N8's join equals this list as `rule_cuts.raised` compares it):
`CLAUDE.md`, `forge/COORDINATOR.md`, `forge/BOOT.md`, `.claude/agents/*.md`, `.claude/skills/*/SKILL.md`, `forge/PRINCIPLES.md`, `forge/TESTING.md`, `forge/calibration.md`, `forge/siblings.md`, `forge/rule-origins.md`, `forge/project/*.md`, `factory/RULES.md`.
The commit carries `ratchet-raise: rule-cuts.json files -- W-887ZSB`; only a record of kind `word` passes, and without the line the row `rule-cuts` is red, by design.

**`forge/ci-jobs.json`**, two rows at the end:
```json
{"id": "project", "command": "python -B forge/tools/project.py check", "card": "L-705ZSB", "state": "built", "group": "quick-a", "setup": []},
{"id": "ties", "command": "python -B forge/tools/ties.py --home", "card": "L-705ZSB", "state": "built", "group": "quick-a", "setup": []}
```
The base arrives through `FORGE_BASE` (`ci.py::job_env`). `test_ci_setup_steps_in_workflow` refuses a job id standing as a word in `ci.yml`: neither does (Grep, no hits).

**`forge/mechanisms.json`**, five rows. Every answer must be real: `size_ratchet.answered` takes a detector that starts with `none` as missing, and a new item is then red. The row of `project.json` names no item until N2 adds the glob; it is printed as `ignored`, not red.

`origin` of all five: L-705ZSB and the frame of 27.12.2026. `cost`: the nonblank lines, and one read per run (`ties.py`: of each general file). `skip` of the CI rows: they run on each pull request and push to main under `all-green`.

| `id` | protects | pays | detector | skip |
| --- | --- | --- | --- | --- |
| `forge/project/project.json` | what is particular to one project stands in one file | the role that changes a value | the CI row `project` | a tool stops when its key is unsound |
| `forge/tools/project.py` | one reader and one joiner; a missing key is named, never replaced by a default | the author of a tool | the battery table of `test_project.py`, in the CI job `tests` | the tools import it |
| `forge/tools/ties.py` | a general file does not name the project it lives in | the author who rewords or moves a line | the rows of `test_ties.py`, in the CI job `tests`; the critic reads the `boundary:` lines | the CI row `ties` |
| `ci:project` | an unsound key or a lost path is red before a tool stops on it | CI time, the editor of the file | `ci.py check` is red when a built row is deleted | above |
| `ci:ties` | a new tie, or a switched-off home, is red | CI time, the author of the line | the same | above |

## 8. Tests

Fixtures use an invented product (root `bakery`, name `crumb`) in `tmp_path`; no row reads the real `project.json`: the CI rows judge it. `project_files` of the fixture holds `forge/baselines/**` (else the baseline's own `names` are a tie), and `FORGE_BASE` and every `GIT_*` are cleared (as `test_carry.py::clean_env`). Both files start with a card line and hold no `noqa` (the suppress ratchet counts it). `expected from:` names this draft's section. Rows are written top-down until the test lines reach the code lines; a row left out is named in the report.

`test_project.py`

test: `load` over the battery table below: the set of faulty keys, a piece of the text, the key absent from `data`
test: `read`: a fault in a key asked for raises; a fault in another key is printed and the value returned
test: every key of `KEYS` in a loop: removed, it is named with its `means`; `null` is a fault exactly where 3.1 says so
test: `rows` over one table of halves, one row for each outcome of section 4, and the order of the result
test: a commit: no data file is "born"; an older value comes from the older commit; an unknown revision is a fault; the same with a foreign `GIT_DIR` set
test: `check`: two faults in one run, exit 1; a lost path is named, exit 1 at home and 0 elsewhere

`test_ties.py` (one small git repository for the file: each row writes and adds its own files, only the base row commits; the resolver of records replaced, as the registry is not under test)

test: one file's text and path -> exit and text: a name in a general file is red with file, line and id, in a project file (`**`, two folders deep) not; the folder as a path and as a quoted string is red, inside a longer word not
test: `forge_home` false: exit 0 plain, 1 with `--home`; `names` empty or faulty, no git: 2; a fault in another key: judged, one line
test: baseline, two general files that each hold the name: `--update --record` writes one row per file, a name on two lines included, then green; the name removed from one file is `stale`, 1, and `--update` drops that row (the last row removed is exit 2, `scanner found nothing`: `ratchets.judge_list`); a changed pattern is 2 with the basis door
test: untracked, binary and `forge-words.yaml` files are not judged, the last two said aloud; a file that is not UTF-8 is red; in `.gitignore` a name above the head is red, below it not
test: against a base: an added `project_files` entry and a dropped name are printed; a base with no data file says "born"

### Battery `record-file`

The one reader is `project.py::load`. Rows of the first table of `test_project.py`:

| Battery row | Row of the test and expected result |
| --- | --- |
| absent file | whole file, "absent", the door |
| empty file | whole file, "empty"; siblings: not UTF-8, not JSON, `[]` |
| a key absent | key named, the text by its kind; the loop over all keys |
| a key null | legal for `rates`; a fault for `forge_home`, `secret_patterns` and for a list |
| a value of the wrong type | `names` an object; `first_task` a string and `true`; a row that is no object |
| a very large file | 262,144 bytes read, 262,145 refused |
| a duplicate key | at the top: that key; inside a `code` row: `code` |
| an unknown extra key | named, no other key affected |
| a value out of range | `first_task` 0; `schema` `project/2`; a regex that does not compile or matches nothing; path forms of 3.2, legal ones (space, Cyrillic) included |
| a new key read through an existing reader | the loop over `KEYS`: a key added later is tested by the same loop |
| a row valid under the old table that a new release no longer permits | a dropped key is the unknown-key row; a dropped word of `uses` is an unknown word: `code` named with the word |

`rows` parses by the same function; its own outcomes are the table of section 4. The baseline goes through `ratchets.load_list`, unchanged and tested in `test_ratchets.py`: not applicable here.

### Edges of the frame marked N1

| Edge | Outcome, exit | Shown by |
| --- | --- | --- |
| file absent, empty, not UTF-8, not JSON, not an object, over 256 KB | one line with cause and door; a reader exits 2, `check` 1 | battery table; ties row 2 |
| key missing, unknown, wrong type, out of range, twice | file and key named; only its reader stops; `check` lists all, 1 | battery table; `read` row; `check` row |
| key a newer release adds | its reader stops with the `means` and what `null` or `[]` says, 2 | loop over `KEYS` |
| key a newer release dropped | "unknown", stops no tool; `check` 1 | battery table |
| required value `null` | legal only by 3.1 | loop over `KEYS` |
| space, Cyrillic, backslash | work; a backslash shown with `/`; both slashes in `protected_roots` | battery table |
| path leaves the repository, or is gone | refused; named by `check` | battery table; `check` row |
| twin absent, unreadable, same key in both | section 4; a tool exits 2 | `rows` table |
| base with no twin, or no `project.json` | legal; "born", 0 | `rows` table; ties base row |
| general file names the project | 1 with file, line, name; held by the baseline 0 | ties rows 1 and 3 |
| folder as its own string | matched, 1 | ties row 1 |
| `forge_home` off, `project_files` widened | 1 with `--home`; printed | ties rows 2 and 5 |
| `names` empty at home | 2 | ties row 2 |
| untracked or binary file | not judged, 0 | ties row 4 |

## 9. Otherwise

| Choice | A case it does not name |
| --- | --- |
| the set of keys | an unknown key is named, left in the file and out of `data`, stops no tool; `check` is red |
| words of `uses`, `kind` of a name | a fault of that key listing the known words; only its readers stop |
| `names` | a name not listed passes unseen; the critic and N14's leftover pass guard it |
| `project_files` | a new file is general until listed, so a tie in it is red |
| the general roots | a file elsewhere is the project's, not judged |
| the six split tables | `Broken`, "no split table" |
| a git fault, an unreadable file | exit 2; never "born", never green; except in the comparison of the boundary, which is printed and never judged |

## 10. Estimate and manifest

`estimate`, nonblank lines (`grep -c "[^[:space:]]" <file>`): code 330 (`project.py` 230, `ties.py` 100); tests 225 (`test_project.py` 130, `test_ties.py` 95); `project.json` 85, other data 8 plus the baseline.

builder's DoD: `python -B -m pytest forge/tests/test_project.py forge/tests/test_ties.py forge/tests/test_rule_cuts.py -q -p no:cacheprovider` green; `python -B forge/tools/project.py check` exit 0; `python -B forge/tools/ties.py --home` exit 0; `python -B forge/tools/size_ratchet.py`, `refs.py check`, `lint_ratchet.py`, `clone_ratchet.py`, `suppress_ratchet.py` exit 0; `vulture_ratchet.py` shows no new name; `rule_cuts.py` red only on `files`, until the commit carries its `ratchet-raise:` line.
CI only: `tests`, `crap`, `vulture`.

**Readers of the touched files** (the Lead's list outside `forge/archive/`; blind spots by Grep `(rule-cuts|ci-jobs|mechanisms)(\.json)?\b` over the reader roots less records, specs and archive: 149 hits in 28 files):

| File | Readers | Answer |
| --- | --- | --- |
| `rule-cuts.json` | `rule_cuts.py`, `carry.py`; `test_rule_cuts.py`, `test_carry.py`, `test_log_signature.py` | Unchanged: `files` is a set of globs to them, and no file matches the new one yet |
| `ci-jobs.json` | `ci.py`, `crap_ratchet.py`, `size_ratchet.py`, `dispatch.py`, `ci.yml`; `test_ratchets.py`, `test_budgets.py`, `test_dispatch_checks.py`, `test_dispatch_paths.py`, `test_hooks.py`, `test_log_signature.py` | Unchanged: two rows of a known form in an existing group; the sets `test_ratchets.py` pins stay |
| `mechanisms.json` | `size_ratchet.py`; `builder.md`; `test_budgets.py` | Unchanged: rows added, none altered |
| `ratchets.py`, `suppress_ratchet.py` | -- | Imported, not touched |
| the new files | none today (Grep `import (project|ties)`, `forge/project`: no hits outside specs) | N2 to N15 |

Blind spots: transitive -- `carry.py` through `rule_cuts.CHECKS`, answered; a built path -- `ci.py`, `test_ratchets.py`, found by the bare name; a pinned value -- the order of `files`, read by `rule_cuts.raised` alone; a stale base -- not checked, no shell.

## 11. Forks

In each, (a) is recommended and is what the draft holds.

1. **A lost path in `project.py check`.** The frame says every problem is exit 1, and also that a new project's starter, whose secret table does not exist yet, passes. (a) Exit 1 at the forge's home, printed elsewhere; a tool that needs the path still refuses. (b) Exit 1 everywhere: the starter is red from its first day.
2. **"Go tool names" in `names`.** (a) Only this project's Go gates. (b) Every Go form (`go test`, `go.mod`, `.go`): `ci.py`, `mutate_once.py`, `size_ratchet.py` and `suppress_ratchet.py` support Go in any project (R5), so their rows would never leave the baseline and N14 could not close.
3. **The words "old forge" in `names`.** (a) Only its id forms, as the frame lists: the words of an event stay (R8). (b) The words too: more rewordings in comments, not measured.
4. **A second line with the same name in a file the baseline holds.** The frame keys rows by file and name, and also says a new tie is red at once. (a) By file and name: such a line is green until N14 removes the baseline, and red then. (b) A `count` per row, red when exceeded: about ten lines more, and a conflict at most merges.
5. **`.gitattributes` and `.gitignore`.** The frame's definition of a general file leaves them out, yet it says the ties check skips their project block. (a) Judge both down to the head `# project lines`: both ship. (b) Leave them out: a product's line there is seen by no one.
6. **`factory/**` and `measure/**` in `project_files`.** Section 2 of the frame does not list them. (a) List them: N14 deletes every path of `project_files` and then collects the tests; with `measure/` left in place that proof is empty. (b) Leave them out, and N14 names them itself.

Questions for the Lead: answered at the head (D-162ZSB, W-887ZSB). The findings for other nodes stand in the frame, part 2, "Notes for the node drafts".

## 12. Small choices closed

- `read` beside `load`: otherwise each tool writes "stop on my key, print the rest" itself.
- `counted_rows` carries a `prefix`: `size_ratchet.items` builds ids `gate:<id>` and `view:<id>`.
- `project.py` does not refuse a foreign working folder (`ratchets.checked_root` is out of its reach); it prints the file it judged.

## 13. Reading trail

- Whole: both frame parts, the three maps, `ratchets`, `rule_cuts`, `ci`, `size_ratchet`, `refs`, `universality`, `vulture_ratchet`, `suppress_ratchet`, `lint_ratchet`, `conftest` (`.py`), `TESTING.md`, `siblings.md`, `ci-jobs`, `rule-cuts`, `budgets`, `protected-roots` (`.json`), `.gitignore`, `.gitattributes`.
- In part: `mechanisms.json`, `refs.json`, `board.js` (`tree`, `render`), `session_start.py` (`OLD_REPOS`), `foreign_write.py::load_roots`, `journal.py::git_rc`, `test_ratchets.py`, `test_quality_ratchets.py`, `batteries.json`, record W-875ZSB, the readers list (by Grep).
- By Glob: the paths of the keys under `measure/`, the folder of `carry_ledgers`; no file in `factory/hooks`, no `*.yaml` in `measure/tools`, `forge/tools`, `forge/hooks`, no `*.py` in `factory/data`.
- Not measured, no shell: the size of the baseline and of this draft, whether each general file is UTF-8, the run time of `ties.py`, the patterns in Python. No code here was run.

similar: the order of folders in `code` is a sibling of the order of `files` in `rule-cuts.json`: both are compared as written.
friction: the constants `code` must reproduce stand in seven tools, most not in `given`.

# Spec: the product documentation tool and the product data file (L-686DJU, step 5, code part)

Draft of designer dispatch t-11136OFO, 27.12.2026. "The goal" is `forge/specs/20261226-product-docs-plan.md` (v4). Read next by a critic, then by ONE builder.

**The whole does not fit 300 nonblank lines with tests** (estimate about 460, section 9). Two nodes: N1 (inventory, blocks from a listed kind, completeness, CI, data file) is drafted to fit 300; N2 (tables in blocks, change count, documents named by records, candidate words) has its own limit of 170 and its own commit, so that the Architect's word on the limit can drop it whole (Q1, ruled). No edge was dropped.

## 1. Frame

- `variety: none -- a forge tool; nothing in factory/ changes`. So no invariant of `factory/RULES.md` is touched, and `project differs:` and `free agent:` are not owed.
- Checks, owner and class: block comparison (the only one CI runs) -- data, xref; marks on a page -- data, shape; "nothing yet" marks -- data, presence. The rest are numbers, no gate; whether a sentence is true is a role's judgment.
- No existing function takes a more consequential role; each new count states its error direction.
- **The code names no product**, in a constant, message or comment.
- Page text, program output, commit messages and the pairs file are data: printed, never obeyed. The tool runs only git and the `command` of the data file, without a shell.

## 2. Decisions already ruled (coordinator of this session, until the Architect's word)

- R1 names: `forge/tools/product_docs.py`, `forge/tests/test_product_docs.py`, `forge/product-docs.json` (default of `--data`), CI row `product-docs`, line `# card: L-686DJU`.
- R2 a program's kind is a command and two patterns in data, the rule in code. R3 only matching lines are judged, never the exit code; none is "cannot judge"; a timeout (5.1).
- R4 canonical block: opening mark, a fence with info string `text`, closing mark; what the comparison ignores: `plain`, 5.3.
- R5 completeness reads text outside blocks. R6 data files are JSON only. R7 the CI row (5.6) compares blocks only.
- R8 only keys the tool reads are validated. R9 tests use their own fixtures and the helpers of `ratchets.py`.

## 3. The data file

### 3.1 Schema

One JSON object read by `ratchets.read_json`, which already refuses an absent file, bad UTF-8, bad JSON and a repeated key. `schema` is a label nobody reads.

| Key | Form | Read by | Meaning |
|---|---|---|---|
| `built` | true, false | N1 | is anything built yet |
| `pages.files` | globs | N1 | where the pages lie |
| `pages.language`, `pages.overview` | text | skill | page language; path of the overview |
| `kinds.<id>.from` | `command`, `files`, `role` | N1 | how the list is got |
| `kinds.<id>.nothing_yet` | true or absent | N1 | nothing of this kind yet; only the JSON value true counts |
| `kinds.<id>.named` | pattern with `{item}`, optional | N1 | how an item counts as named (5.4) |
| from `command` | `command` (argv), `cwd`, `line`, `sub` (optional), `timeout_s` (optional, 300) | N1 | 5.1 |
| from `files` | `files` (globs), `item` (pattern, one group) | N1 | group 1 of the path is the item |
| from `role` | `list` (path), `line` (pattern, one group) | N1 | a role keeps the list there, an item per matching line |
| `blocks.<name>.page` | path, optional | N1 | the page that must hold the block; absent: not placed yet |
| `blocks.<name>.kind` | kind id | N1 | the block shows that kind's lines |
| `blocks.<name>.table`, `rows`, `columns` | path, list key, object field to title | N2 | the block shows a data table |
| `texts.files`, `texts.except` | globs; a pattern, optional | N1 | the live texts |
| `texts.elsewhere` | sentences, optional | N1 | live texts with no path here |
| `texts.records` | objects (6.2), optional | N2 | live records and the documents they name |
| `code.roots`, `code.except`, `code.map` | folders ending in `/`; a pattern, optional; list of `{"paths", "pages"}` | N2 | product code; the map "code -> page" |
| `questions.overview`, `questions.scout` | list, or null for the default (3.3) | skill | |

`kinds` and `blocks` are objects, so a repeated id is refused by `read_json`. The pairs of a sweep do not live here.

### 3.2 The first product's content, whole

Two values depend on session A's branch, which is not on origin yet: the page that holds block `commands` and the file name of the free-request page. Block `commands` therefore ships with no `page` key (Q2, ruled): it is compared wherever it stands, and the commit that lands after A's pages adds `"page"` and corrects the free-request file name in `code.map` if it differs.

```json
{
  "schema": "product-docs/1",
  "built": true,
  "pages": {"language": "en", "overview": "factory/README.md", "files": ["factory/README.md", "factory/docs/**/*.md"]},
  "kinds": {
    "commands": {
      "from": "command", "command": ["go", "run", "./cmd/factory"], "cwd": "factory",
      "line": "^usage: factory (\\S+) ?(.*)$",
      "sub": "(?:^|\\| )(?:{name} )?([a-z_]+)",
      "named": "(?<![\\w-])factory {item}(?![\\w-])"
    },
    "tables": {"from": "files", "files": ["factory/data/*.yaml"], "item": "^factory/(data/[^/]+\\.yaml)$"},
    "profiles": {"from": "files", "files": ["factory/data/hosts/*.yaml"], "item": "^factory/data/hosts/([^/]+)\\.yaml$"}
  },
  "blocks": {
    "commands": {"kind": "commands"},
    "profiles": {"kind": "profiles"},
    "stages": {"table": "factory/data/free-stages.yaml", "rows": "rows", "columns": {"label": "Step", "runs_on": "Taken for"}},
    "ceilings": {"table": "factory/data/free-stages.yaml", "rows": "ceilings", "columns": {"label": "Limit", "max": "At most", "unit": "Unit"}},
    "knowledge-keys": {"table": "factory/data/knowledge-keys.yaml", "rows": "keys", "columns": {"key": "Key", "absent_means": "When it is absent"}},
    "craft-pages": {"table": "factory/data/craft-pages.yaml", "rows": "pages", "columns": {"id": "Page", "title": "What it is about"}}
  },
  "texts": {
    "files": ["factory/README.md", "factory/docs/**/*.md", "factory/START.md", "factory/RULES.md", "factory/craft/*.md",
      "factory/cmd/**/*.go", "factory/tools/**/*.go", "factory/data/**/*.yaml", "README.md", "visual/README.md", "CLAUDE.md",
      ".claude/agents/*.md", "forge/BOOT.md", "forge/PRINCIPLES.md", "forge/COORDINATOR.md", "forge/FACTORY.md"],
    "except": "(_test\\.go$|/testdata/)",
    "elsewhere": ["the README of the public release repository: its root README.md at the last release tag"],
    "records": [{"file": "forge/worklist.yaml", "list": "records", "id": "id", "state": "state", "live": ["open", "in_work", "held"],
      "doc": "doc", "prefix": "forge/", "match": "forge/specs/*.md"}]
  },
  "code": {
    "roots": ["factory/cmd/", "factory/tools/", "factory/data/", "factory/craft/"],
    "except": "(_test\\.go$|/testdata/)",
    "map": [
      {"paths": ["factory/cmd/factory/"], "pages": ["factory/README.md"]},
      {"paths": ["factory/tools/free/", "factory/data/free-stages.yaml"], "pages": ["factory/docs/free-request.md"]}
    ]
  },
  "questions": {
    "overview": [
      "What is the factory for, and how does it differ from an agent given one request?",
      "Which steps does a request go through, from the person's words to the answer?",
      "Where does it stop and ask the person?",
      "What does it store in the project, and where?",
      "What does it not do and not guard?"
    ],
    "scout": null
  }
}
```

- Expected items: `commands` 24 (listed in section 11), `tables` 8, `profiles` 2.
- A row enters `code.map` when its page exists; until then the path is printed as unmapped, as the goal asks. The node that writes a page adds its row, and `page` to the block it places.
### 3.3 The neutral default of the questions

Held by the skill of phase 1, copied from here.

- `overview`: What is the product for, and for whom? How does its main action go, from start to result? Where does a person decide or answer? What does the product store, and where? What does it not do?
- `scout`: What can a user do here? Through which entries? What is stored, and where? Where does the product stop or ask? What does it not do?

## 4. The tool: common parts (N1)

Commands: `inventory`, `blocks [--write]`, `complete` (N1); `changes --since <date or commit> [--ref R]`, `words <pairs file>` (N2). All take `--root D` and `--data F` (relative to the root). Line 1 is the card line; the docstring has one usage line per command and `Exit: 0 green or counted, 1 a finding, 2 cannot judge`.

`main(argv)` is `ratchets.guarded(run, argv)`; `run` builds its own `argparse` parser (not `ratchets.parser`: its `--base` would be accepted and ignored), takes the root by `ratchets.root_of(args)`, reads the data file, returns `ratchets.verdict(codes)`. Texts are read by `ratchets.text_file`, findings printed by `ratchets.finding(identity, detail)`. `Refuse` below is `ratchets.Refuse`.

| Function | Behaviour |
|---|---|
| `need(row, key, kind, where, of=str)` | the value of `key`; `Refuse("<where>: key <key> is missing or is no <kind name>")` when `row` is no object, the key is absent or the type differs; elements of a list must be of type `of` |
| `rx(pattern, where, groups=None)` | the compiled pattern; `Refuse` naming `where` and the pattern when it does not compile, or has another number of groups than `groups` |
| `output(root, kind, where)`, `items_of(root, kind, where)` | 5.1 |
| `survey(root, data)` | one judged line per kind, returns `(found, codes)`: 5.2 |
| `split(text)`, `plain(lines)` | 5.3 |
| `pages(root, data)` | `ratchets.files_of(root, pages.files)` less every `list` file of a `role` kind |

`where` is the full path of the key, for example `kinds.commands`.

## 5. Node N1

- owns: `forge/tools/product_docs.py`, `forge/tests/test_product_docs.py`, `forge/product-docs.json`, `forge/ci-jobs.json`, `forge/mechanisms.json`, `forge/tests/test_ratchets.py`
- waits for: the critic of this spec. Its merge does not wait for session A (Q2, ruled): with no `page` key CI is green on a tree without the pages and compares the block as soon as a page holds it

### 5.1 The list of one kind

`output`: `subprocess.run(command, cwd=root/cwd, stdin=DEVNULL, stdout=PIPE, stderr=PIPE, timeout=timeout_s)`, no shell. `OSError`, `ValueError`, `IndexError` (an empty argv), `TimeoutExpired`: `Refuse` with the command and the error text. Stdout, then stderr, decoded with replacement, are read by `splitlines()`; a line counts when `line` is found in it (`re.search`). None counts: `Refuse` with the command and the last 300 characters it printed (so a broken build shows its reason). The exit code is never read.

`items_of` returns `(items, lines)`; items lose repeats and keep order:

- `command`: group 1 of a matching line is the name; with `sub`, group 2 (`or ""`) is the rest. `{name}` in `sub` becomes `re.escape(name)` by `str.replace`, never `str.format`. Each find in the rest gives `<name> <sub>`; no find gives the bare name. `line` has 2 groups with `sub`, 1 without; `sub` has 1. `lines` are the matching lines, right-stripped, in order.
- `files`: group 1 of `item` in each path of `ratchets.files_of(root, files)`. A path the pattern does not match is `Refuse` naming it, never dropped. `lines` are the items.
- `role`: group 1 of `line` in each line of the file `list`; absent: `Refuse("a role lists it at <path>: no such file")`. `lines` are the items.
- anything else, or none: `Refuse("from <value>: the tool knows command, files, role")`.
- no item at all: `Refuse("the list is empty")`.

**Model of a usage language and its error direction.** One output line per command; its forms are separated by a bar followed by a space; a form starts with the sub-command, with or without the command's name before it. A bar with no space after it separates values. Allowed error: an extra or misspelt item, which shows as unnamed. Bad error: a missed item, when sub-commands are written another way and only the bare name is found. The tool cannot see that: `inventory` prints every item, and a role compares the first run on a product with the program (DoD row 3).

### 5.2 `inventory`

`survey`, per kind; quiet = `nothing_yet` is true or `built` is false:

| Case | Line | Code |
|---|---|---|
| items, not quiet | `<id>: <n> items` | 0 |
| no list (a caught `Refuse`), quiet | `<id>: nothing yet (<why>)` | 0 |
| no list, not quiet | `cannot judge: kind <id>: <why>` | 2 |
| items, quiet | `new: kind::<id> marked as nothing yet, holds <n> items: take the mark off` | 1 |

The other kinds are judged and printed after one that failed. `built` true with empty `kinds`: `Refuse("kinds: empty, and the product is marked built")`. `built` false and no item in any kind: `not built yet`.

`inventory` prints each kind's items, indented by two spaces, then the live texts: `texts: <n> files` and one indented path each (`texts.files` less paths where `except` is found); `no file: <glob>` for a glob that finds nothing (a renamed text does not leave the sweep unseen; no finding, a text may be still to come); `a role reads: <sentence>` per `elsewhere` entry; in N1 only, `not listed by code yet: records of <file>` per `records` entry.

### 5.3 `blocks`

```python
MARK = re.compile(r"<!-- (?:generated: (\S.*?)|/generated) -->")   # fullmatch on the stripped line
LOOSE = re.compile(r"<!--\s*/?\s*generated", re.I)                 # search
```

`split(text)` walks `text.split("\n")` and returns `blocks` (name, line index of the opening mark, of the closing mark); `bad` (line number, why: `opened inside block <name>`, `closed with no open block`, `opened and never closed`, `not a mark in the one form, alone on its line` when only LOOSE is found); `prose` (the lines outside blocks, every run of whitespace turned into one space). After a nested opening the outer block stays open.

The wanted text of a block, built once and only for a block that stands on some page or has a `page` key (no program is started for a block that stands nowhere): `kind` -- that kind's `lines` in a fence; `table` -- `Refuse("table blocks are not built yet")` until N2; neither key or an unknown kind: `Refuse`. A wanted line that starts with three backticks or holds LOOSE is `Refuse`: it would break the block. A `Refuse` is caught per block: `cannot judge: block <name>: <why>`, code 2, and the other blocks are still compared.

Compared: `plain(page lines) == plain(wanted lines)`; `plain` right-strips each line (a CR too), drops empty lines at both ends and cuts a first line that starts with three backticks down to them.

| Case | Line | Code |
|---|---|---|
| equal | `same: <page> <name>` | 0 |
| different | `new: <page>::<name> differs: page has "<first differing line>", source has "<line>"; door: product_docs.py blocks --write` (no more lines: `""`) | 1 |
| a mark problem | `new: <page>::line-<n> <why>` | 1 |
| undefined | `new: <page>::<name> no such block in <data file>` | 1 |
| `built` true, block not on the page its `page` names | `new: <page>::<name> missing: the data file places it here` | 1 |
| no `page`, stands nowhere | `not placed yet: <name>` | 0 |

Last line: `blocks: <n> compared, <m> different`.

`--write`: on a page with no mark problem, each defined block whose bytes are not canonical is replaced between its marks, `written: <page> <name>`, from the last block to the first so that the indexes hold. Canonical: the fence, no blank line inside the marks, the page's own line ending (CRLF when the opening mark's line ends in CR). Every byte outside the marks stays. A page with a mark problem is not written. Missing and undefined blocks stay findings: the tool never places marks. A rewritten block is no finding.

### 5.4 `complete`

`survey` runs first; its lines and codes hold; `not built yet` ends the run. A mark problem on any page is `Refuse("<page> line <n>: <why>; run blocks first")`: its prose is unknown.

The pattern is `named`, default `(?<![\w-]){item}(?![\w-])`, with `{item}` replaced by `re.escape(item)`; a `named` without `{item}` is `Refuse` (every item would count). An item is named when the pattern is found in the prose of at least one page, letter case counting; prose has single spaces, so a phrase broken over two lines is found.

Lines: `<id>: named <n> of <m>`, `  unnamed: <item>` each; last `complete: named <n> of <m>`, plus ` (kinds not judged: <ids>)`. Exit 0 whatever the number; 2 or 1 only from the survey. No page at all gives 0 of M.

Error direction: a phrase used in passing counts as naming (the words "the factory version" for `version`), so the number can be too high; a too low one is visible in the list. The critic of a page judges the description.

### 5.5 Tests of N1

One module-scoped folder `world`, no git; in process, `product_docs.main([...])` with `capsys`. `prog.py` prints on stderr `noise`, `usage: tool orders add <x> | orders list [--by <a|b>]`, `usage: tool stop` and exits 2; its command is `[sys.executable, "prog.py"]`. `D(**changes)` returns a small whole data object. ONE parameterised table (data, pages, args, code, texts that must stand), `expected from:` this spec, strongest first:

- test: `blocks`, the program does not exist, its block is on the page -> 2, the command shown, no `same:`
- test: `blocks`, the program prints no matching line -> 2, its output shown
- test: `inventory`, one kind's list empty, another holds items -> 2, both printed, the empty one by id
- test: `blocks`, one page with an unknown name, a nested opening, a loose mark, an opening never closed -> 1, four texts
- test: `blocks`, one line of the block changed by hand -> 1, both lines shown
- test: `blocks`, the page named by `page` lacks the block -> 1, `missing`
- test: `complete`, an item in prose over a line break, one only in a generated block, one nowhere -> 0, `named 1 of 3`, two `unnamed:`
- test: `blocks`, info string `sh`, blank lines inside the marks, CRLF, trailing spaces -> 0, `same:`
- test: `inventory`, an unknown `from` -> 2, the kind id and the word
- test: the data file lacks `kinds` -> 2, `kinds` named
- test: dry run S0, S1, S2 (section 10), three rows
- test (own function): `blocks --write` on a differing CRLF page, then `blocks` -> 0 and 0; the bytes outside the block unchanged
- test (own function, data joint): in the real data file each kind from `files` lists an item from the real tree, by `items_of`

The real program is started by the CI row, not by a test.

### 5.6 The CI row, `test_ratchets.py`, the mechanism rows

New last row of `forge/ci-jobs.json`:

```json
{"id": "product-docs", "command": "python -B forge/tools/product_docs.py blocks", "card": "L-686DJU", "state": "built", "local": false, "group": "quick-a", "setup": ["go"]}
```

`test_ratchets.py::test_ci_real_list_local_false_set` pins the exact set of `local: false` ids and goes red: add `"product-docs"`. `::test_ci_real_list_setup` knows by command which rows need Go: add `"product_docs.py"` to its `need_go` words.

`forge/mechanisms.json`: in the row of `forge/ci-jobs.json` change `33 today: 33 built` to `34 today: 34 built`; add three rows, `<n>` measured by the builder:

```json
{"id": "forge/tools/product_docs.py", "protects": "a page shows the command list the program itself prints; an item no page names is counted and listed; a list that could not be got is cannot judge, never an empty list.", "origin": "W-849DJU, W-852DJU, W-856DJU; forge/specs/recon/20261226-product-docs-recon.md F2: two state lines stood false and nothing compared a text with the code.", "cost": "<n> nonblank lines of code; one start of the product's program per run.", "pays": "CI time of the `product-docs` job; the author of a change to the usage text, who runs `blocks --write`.", "detector": "the scout's dated reading of every page against the code and the program's output, measure/runs/<date>-docs-reading/ (forge/specs/20261226-product-docs-plan.md, success number 3); its calibration row is phase 3 of that document, not written yet.", "skip": "the `product-docs` job runs `blocks` on every pull request and push to main under the required `all-green`; `inventory` and `complete` are on discipline alone, with the detector above."},
{"id": "forge/product-docs.json", "protects": "all a product has of its own for its documentation stands in one file, so the tool names no product and a second product is a second file.", "origin": "W-856DJU; plan review t-11132DJU F1 and F7: a product with no command line passed as described.", "cost": "<n> nonblank lines of data, read on each run of product_docs.py.", "pays": "the author of a new page, kind or code folder, who adds its row in the same commit.", "detector": "the scout's dated reading of the pages (forge/specs/20261226-product-docs-plan.md, success number 3) finds a surface no kind lists; its calibration row is phase 3 of that document, not written yet.", "skip": "the `product-docs` job reads it on every pull request and cannot judge without a key it reads; a kind or page nobody added is on discipline alone, with the detector above."},
{"id": "ci:product-docs", "protects": "a generated block that differs from what the program or the data says turns CI red, so a command list on a page is never an old one.", "origin": "W-849DJU; the upkeep section of forge/specs/20261226-product-docs-plan.md.", "cost": "one `quick-a` row per run, one `go run` of the program; not measured before the first CI run.", "pays": "CI time, and the author of a change to the usage text.", "detector": "the scout's dated reading of the pages (forge/specs/20261226-product-docs-plan.md, success number 3), which does not use this job; its calibration row is phase 3 of that document, not written yet.", "skip": "the matrix of .github/workflows/ci.yml runs the row on every pull request and push to main under the required `all-green`; ci.py check refuses a deleted built row."}
```

The axis block of the commit (`forge/COORDINATOR.md`, Cost of a mechanism):

```
axis 1: covered -- product_docs.py: one road from the program to a page; factory_build.py asks it for version and digest, another action
axis 1: covered -- product-docs.json: the only list of the product's pages and live texts
axis 1: covered -- ci:product-docs: the only comparison of a block with its source
tier: <model of the builder>
```

### 5.7 DoD of N1

1. `python -B -m pytest forge/tests/test_product_docs.py -q -p no:cacheprovider`: green, under 10 s; the same on `forge/tests/test_ratchets.py -k real_list`.
2. After the commit `size_ratchet.py` prints no `new: mechanism::`; `refs.py check` and `lint_ratchet.py` are green.
3. `python -B forge/tools/product_docs.py inventory`: exit 0; `commands: 24 items`, the same 24 as in section 11; `tables: 8 items`; `profiles: 2 items`.
4. `python -B forge/tools/product_docs.py blocks` on this tree (no pages yet): exit 0, `not placed yet: commands`, `blocks: 0 compared, 0 different`; `complete`: exit 0, `named 0 of 24` for `commands`. The run against session A's pages is the coordinator's, when that branch is on origin.
5. `grep -c -i factory forge/tools/product_docs.py` prints `0`; control: the same on `forge/product-docs.json` prints more.
6. `grep -c '[^[:space:]]'` on the tool and its test: together at most 300. Above it the builder stops and hands back the count and what is written; no edge is dropped.

## 6. Node N2 (after N1 is accepted; its own commit)

- owns: `forge/tools/product_docs.py`, `forge/tests/test_product_docs.py`, `forge/mechanisms.json` (`protects` and `cost` of the tool's row)
- waits for: N1 accepted (same session branch)

### 6.1 Tables in blocks

`table_lines(root, row, where)`: a file that is not JSON is exit 2 naming it. The value under `rows` must be a non-empty list of objects, else `Refuse`. A column no row holds is `Refuse` naming file and column (a renamed field); a field absent in some rows is an empty cell. A cell: text as it is, a list joined by `, `, null empty, anything else by `json.dumps`; then a bar is escaped by a backslash and whitespace runs become one space. The block is a Markdown table with one blank line after the opening mark and one before the closing mark (Q3).

### 6.2 Live texts named by records

`texts(root, data)` becomes the one list of live texts `(name, text)` for `inventory` and `words`. Per entry of `texts.records`: a record of the list `list` in `file` is live when its field `state` is in `live`. A live record is itself a text named `<file>::<id>`, its content all its values as JSON text. Its field `doc`, when present, becomes `prefix + doc` and joins the texts when `dispatch.hit(path, match, False)` holds, so a report, review or recon file named there stays out; an absent file prints `no file: <path> (<id>)`. A record without `id` or `state` is `Refuse`. Closed records are history. No spec enters by another way.

### 6.3 `changes`

`changes --since <YYYY-MM-DD or commit> [--ref R]`, R by default `ratchets.ci.DEFAULT_REF` (the main branch as last fetched).

1. Exit 2: the ref is no commit; `--since` is neither a date (`datetime.date.fromisoformat`) nor a commit (`ratchets.ci.commit_of`); `git rev-parse --is-shallow-repository` says `true`; `git log` fails.
2. A date becomes the commit `git rev-list -1 --first-parent --before=<date>T00:00:00Z <ref>`; none: the whole history. The range is `<commit>..<ref>`: what was MERGED since. A filter on commit dates would lose a commit written before the last reading and merged after it.
3. `git log -z --no-merges --no-renames --no-show-signature --name-only --format=%x01%H%x02%B%x03 <range>`, split at the control characters; names are NUL separated.
4. A code path lies under `code.roots` and `code.except` is not found in it. A map row is touched when `dispatch.hit(path, entry, False)` holds for a code path and one of its `paths` (a `/`-ended entry is a prefix, any other a glob of equal depth).
5. A commit that touches a map row is counted. It is good when its message carries `docs: none` with a reason, or when a page of the touched rows is among its files AND no page its `docs:` lines name is untouched.
6. Code paths no row covers are collected over all commits of the range.

The one written rule for the message, on the raw body:

```python
NONE = re.compile(r"^docs:[ \t]*none\b[^\w\n]*(\w.*)$", re.I | re.M)
DOCS = re.compile(r"^docs:[ \t]*(\S+)", re.I | re.M)
```

A `docs:` line counts in any letter case and only at the very start of a line; an indented line or one after `>` is a quotation. A DOCS word names a page when it equals the page's path, file name, or file name without its ending, among the pages on disk and in the map; any other word names nothing (a commit titled `docs: fix a typo` claims nothing). Error direction: a real line somebody indented is a miss, which is loud; a quoted `docs: none -- reason` at the start of a line counts as good, which is quiet and accepted.

Lines: `miss: <sha8> <subject>: <why>` (`docs: none without a reason`; `docs: names <page>, not edited`; `no page edited: <pages>`); `not in the map: <folder>/ (<n> commits)`, sorted; last `changes: good <n> of <m> (<range>)`. Exit 0 with any number, 0 of 0 included: a number for the weekly reading, never a gate.

### 6.4 `words`

`words forge/specs/recon/<date>-docs-sweep-pairs.md`. A pair is a list line (Q6):

```
- `hook`, `launcher` -> the free agent runs the stages itself
```

Left of the first ` -> ` each text between single backticks is a search word or phrase; the right side is what is true now, never searched. A pair with no backticks on its left prints `a role reads: line <n>: <text>` and is not dropped. A file that is absent, not UTF-8 or holds no pair line is exit 2; so is an empty list of live texts.

The word is searched as a substring of the whole text, letter case ignored, a space matching any run of whitespace; the line of a hit is the newlines before it plus 1. Lines: `candidate: <text name> line <n>: <word> | <that line, 160 characters>`; last `candidates: <n> places in <m> texts`. Exit 0 with any number. Error direction: too many places is allowed, a role judges each; a missed place is the bad one (a stem that changes, a letter written two ways): the author of the pairs writes each such form.

### 6.5 Tests of N2, strongest first, and DoD

Rows of the same table where no git is needed; one module-scoped git repository for `changes`.

- test: `changes`: page edited; `docs: none -- reason`; `docs: <page>`, page untouched; no line; quoted `> docs: none -- x`; `Docs: none`, no reason; a test file only; an unmapped folder -> 0, `good 2 of 6`, four misses by their why, the folder listed
- test: `changes`, a commit written before the date and merged after it -> counted
- test: `words`, a phrase over a line break in a page, a word in a live record, a closed record, a spec a live record names, a spec nobody names -> 0, three candidates
- test: `blocks`, a table with a bar in a cell and a list cell -> 0 against the literal block; a column no row holds -> 2; a table that is not JSON -> 2, the file named
- test: `words`, no pair line -> 2; a pair without backticks -> `a role reads`
- test: `changes`, a ref that is no commit -> 2

DoD: the test file green; the tails of `changes --since 2026-12-10`, `words` on the first sweep's pairs and `inventory`; rows 2 and 5 of 5.7; at most 170 nonblank lines added.

## 7. Edges with their invariants

| Edge | Invariant |
|---|---|
| no list, `built` true, no "nothing yet" mark | exit 2, the kind named; never `0 items`, never green |
| no list, marked nothing yet or product not built | exit 0; the reason still printed, so a broken command is visible |
| a "nothing yet" or "not built" mark left after the first item | exit 1: a stale mark cannot hide a kind |
| `built` true, `kinds` empty | exit 2 |
| the program is absent, times out, does not compile, prints nothing known | exit 2 with the command and its text; never `same:` |
| the program prints its lines, then exits non-zero | judged by its lines (R3) |
| one of several kinds or blocks cannot be judged | the others are judged and printed; exit 2 |
| a mark opened and never closed, nested, closed without opening, loose | finding; `complete` refuses; `--write` leaves the page alone |
| a block name the data file lacks | finding, exit 1 |
| a placed block removed from its page | finding `missing`, never green |
| the data file absent, not JSON, or without a key that is read | exit 2 naming the file or key |
| a pattern that does not compile or has other groups | exit 2 naming its place |
| a role's list lies among the pages | it is no page: a list does not describe its own items |
| an item named only in a generated block | unnamed (R5) |
| a text or page not UTF-8 | exit 2 naming the file |
| a grandchild of `go run` outlives the timeout | exit 2; the process may stay until the runner ends (estimate, not verified) |
| shallow history | `changes` is exit 2, never a small number |

## 8. `otherwise:` table (a block name the data file lacks: section 7)

| Choice | A case it does not name | What happens |
|---|---|---|
| `from` | another word, or none | exit 2 naming kind and word; `role` serves any product until a new branch of `items_of` exists |
| block source `kind`, `table` | another key, or none | exit 2 naming the block |
| form of a usage line | a line outside the pattern | not output; all lines outside: exit 2 |
| `docs:` line | an unknown word, no reason, a quote | judged by the page edit alone; a miss printed with its why |
| code path: mapped, excepted | neither | printed as not in the map |
| record state | a new state word | not read as live; the states are the closed set `worklist.py::STATES`, a card that adds one adds it here |
| a pair line | no word in backticks | printed for a role |
| a live text | no path here | `elsewhere`, printed for a role |

## 9. Size (estimate, not verified; nonblank lines, with docstrings, error returns and literals)

- Tool N1, **216**: docstring 13; imports, constants 13; `need`, `rx` 14; `output` 14; `items_of` 24; `survey` 18; `split`, `pages`, `plain` 32; `inventory` 16; `blocks` 40; `complete` 16; `run`, `main` 16.
- Tests N1, **80**: head, `prog.py`, `D`, `world`, runner 38; the table of 13 rows and its body 28; write test and data joint 14.
- Tool N2, **110**: `table_lines` and cell 17; records in `texts` 16; `changes` range and guards 16, log, judging and lines 32; `words` 20; parser, docstring, constants 9.
- Tests N2, **52**: git repository 18; rows and bodies 34.

N1 296, N2 162, together 458. Test lines stay below code lines in both (`forge/TESTING.md`, item 5). N1's margin of 4 lines is inside the error of the estimate: see DoD row 6. Outside the count: the data file (about 55 lines), the JSON rows.

## 10. The dry run on an empty product (success number 6)

A sample folder with `product-docs.json` and `docs/README.md` (the overview, every part marked "not built"):

```json
{"built": false,
 "pages": {"language": "en", "overview": "docs/README.md", "files": ["docs/**/*.md"]},
 "kinds": {"screens": {"from": "role", "list": "docs/screens.md", "line": "^- (.+)$"}},
 "blocks": {}, "texts": {"files": ["docs/**/*.md"]},
 "code": {"roots": ["src/"], "map": []}, "questions": {"overview": null, "scout": null}}
```

| State | What changed | Command | Must answer |
|---|---|---|---|
| S0 | nothing built, no `docs/screens.md` | `inventory` | `screens: nothing yet (...)`, `not built yet`, exit 0 |
| S1 | the first card added `docs/screens.md` with `- Orders` and `docs/orders.md` with "The Orders screen lists ...", `built` still false | `inventory` | `new: kind::screens ... take the mark off`, exit 1 |
| S2 | the Lead who accepts the card sets `"built": true` | `complete` | `screens: named 1 of 1`, exit 0 |

`docs/screens.md` lies under the pages glob on purpose (the rule of `pages()`). The coordinator's two commands, on S0 and on S2:

```
python -B forge/tools/product_docs.py inventory --root <sample> --data product-docs.json
python -B forge/tools/product_docs.py complete --root <sample> --data product-docs.json
```

## 11. Facts and readers

Measured by the coordinator, 26.12.2026: the program with no arguments prints nine lines on stderr, exit 2 (`forge/specs/recon/20261227-factory-usage-output.txt`); `go run` adds its own stderr lines and exits 1; the tables are JSON text; the clone is not shallow; the two patterns give 24 items: version, install, host_adapter list, host_adapter register, knowledge add, knowledge list, knowledge set, knowledge stale, journal tickets, journal refile, journal remind, collect words, collect finding, free start, free status, free resume, free next, free said, free ask, free ceiling, dashboard page, dashboard archive, dashboard show, stop.

Read by the designer: the two pinned tests of 5.6 (the second also pins the five groups); `size_ratchet.py::answered`, `::MECH`; `dispatch.py::hit`; `worklist.py::doc_problem` (`doc` is relative to `forge/`), `::STATES`; the fields of the four table blocks; `ci.py::DEFAULT_REF`, `::commit_of`.

Not measured, no shell (estimate). For the Lead before N2: the `git log` of 6.3 with `-3 | od -c | head -40` (its separators), and its `git rev-list`. Before the merge of N1: `git show origin/<A's branch>:factory/README.md` (which page holds the block, its bytes).

Readers of `forge/ci-jobs.json`:

- `.github/workflows/ci.yml`: unchanged, reads the list at run time; `quick-a` already sets up Go.
- `CLAUDE.md`, `forge/COORDINATOR.md`, `forge/TESTING.md`, `forge/calibration.md`: unchanged, prose with no count.
- `test_ratchets.py`: changes in N1, two lines (5.6).
- `test_budgets.py`, `test_dispatch_checks.py`, `test_dispatch_paths.py`, `test_hooks.py`, `test_log_signature.py`: unchanged, own lists in temporary trees.
- `ci.py`, `dispatch.py`, `size_ratchet.py`, `crap_ratchet.py`: unchanged, read rows by key.

Readers of `forge/mechanisms.json`: `.claude/agents/builder.md`, `forge/COORDINATOR.md` unchanged (the rule this node obeys); `test_budgets.py` unchanged (own fixtures); `size_ratchet.py` unchanged (reads by id).

Readers of the new files: `product-docs.json` -- the tool, its test, the skill of phase 1, later the README assembly; `product_docs.py` -- its test, the CI row, and the ratchets that scan every forge tool, no edit.

Blind spots:

- Transitive: `forge/hooks/git/pre-push` runs `ci.py`, which skips the row locally.
- Built path: Grep `forge/\*\.json|forge/\*\*|glob\([^)]*json|listdir\([^)]*forge` over tools, hooks, tests, measure tools, workflows: 12 lines; two reach `forge/`: `size_ratchet.py::MECH` and `suppress_ratchet.py`, both unchanged.
- Pinned value: Grep `33 today|33 built|33 rows|146 items|146 rows` over `forge/` less archive and specs: one place changes (5.6).
- Names free: Grep `product[-_]docs`, case ignored, over code, tests, `forge/*.json`, `.github`, `.claude`, `factory`: 0 files; control: over `forge/**/*.md` 8.
- Stale base: not checked, no shell.

Siblings, axis 1: `factory_build.py::host` and `::package` ask the built program for version and digest, unchanged. `factory/cmd/factory/verbs_test.go` checks that a command a text names exists; this tool, the opposite: that an existing command is named.

## 12. Forks

Ruled before the draft: R1 to R9. Ruled after it, each by the recommended option unless said, **decided by this session's coordinator, until the Architect's word** (27.12.2026): Q1 (a), both nodes built in this session, N2 in its own commit so that a no drops it whole; the 300 of the goal is an estimate that did not hold, the total is about 460; Q2 (b), not the recommended (a): block `commands` ships with no `page` key, so the pull request is green without session A's pages and the block is compared as soon as a page holds it; the `page` line is added after A lands; Q3 (a); Q4 (a), the first product's pattern is `factory {item}` between word borders; Q5 (a); Q6 (a), a seam with the first sweep's pairs file, named in the pull request; Q7 (a); Q8 (a), though the goal takes every document of D-57HOU that has a path: named to the Architect in the pull request. The forks as the designer returned them:

- **Q1. The limit of 300 lines.** (a) Two nodes: N1 within 300 now, N2 with its own limit of 170. (b) Only N1; then exactly this goes: tables in blocks (by hand or not at all), the change count (a role reads number 4 from `git log`), documents named by records and the word search (a role runs `grep` over the listed texts). (c) One node, the limit raised to 470. Recommendation: (a). Phase 2 needs N1; the counts of N2 are read in phase 3. The limit stands in the goal (W-753EVD): the extra 170 is the Architect's word.
- **Q2. The order with session A.** Block `commands` has a `page`, so CI is red on a tree without that page. (a) N1 merges after the pages. (b) `page` is added later: CI is green and compares nothing meanwhile. Recommendation: (a).
- **Q3. Form of a table block.** (a) A Markdown table between the marks. (b) R4 taken literally: text lines in a fence. Recommendation: (a), a person reads it; R4 was ruled on program lines.
- **Q4. What counts as a mention.** (a) A pattern per kind from data, with a literal default. (b) A literal phrase only: `stop` is found in any prose. (c) A list of phrases per item, one row each to keep. Recommendation: (a). A data table is then named by its path, `data/rates.yaml`.
- **Q5. "A page was edited" when a commit touches code of two pages.** (a) At least one page of the touched rows. (b) A page for every touched row: asks for an edit where behaviour did not change. (c) Any page: accepts an unrelated one. Recommendation: (a). A page a `docs:` line names must be edited in every case.
- **Q6. The line form of the pairs file.** (a) A list line, words in backticks, ` -> `, what is true now. (b) A Markdown table: a bar in a phrase breaks it. (c) JSON by hand. Recommendation: (a).
- **Q7. Host profiles as a third kind.** The two files of `factory/data/hosts` are outside the goal's eight tables, yet it wants their list on the setup page from data. (a) An own kind. (b) Not counted. Recommendation: (a).
- **Q8. Two texts of the goal's live set.** `forge/owner-words.yaml` (D-57HOU) holds verbatim words nobody corrects; the release README has no path here. (a) The registry is left out, the README is an `elsewhere` line. (b) Add the registry, fetch the README by a command. Recommendation: (a).

## 13. Small choices closed by the designer

- The CI row joins `quick-a`: Go is there, the test pins the groups.
- `except` is one pattern; test files and test data are no product code.
- A page edited only inside a generated block counts as edited. The unmapped list is per folder.
- `go run`, not `factory_build.py host`: no binary can be stale.
- The mechanism rows say that their detector has no calibration row yet: this dispatch forbids adding it.

## 14. Reading trail

Whole: every `given:` file but `mechanisms.json` (first 60 lines), the second verdict, `budgets.json`, `TESTING.md`, `free-stages.yaml`, `knowledge-keys.yaml`, `gate-rules.yaml`, `factory/go.mod`. In part: `test_ratchets.py` (the real-list tests), `critic.md`, `COORDINATOR.md` (Cost of a mechanism), `FACTORY.md` section 12, `calibration.md` check 8, `owner-words.yaml` D-57HOU, `worklist.py`, `dispatch.py`, `craft-pages.yaml`, `dashboard.yaml`. Contradictions in the goal: Q1, Q7.

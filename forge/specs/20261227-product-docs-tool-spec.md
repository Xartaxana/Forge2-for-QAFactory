# Spec: the product documentation tool and the product data file (L-686DJU, step 5, code part)

Draft of designer dispatch t-11136OFO, 27.12.2026, revision r1. "The goal" is `forge/specs/20261226-product-docs-plan.md` (v4). Two nodes, one builder each, one pull request: N1, section 5; N2, section 6, its own commit.

## Revision r1

Verdict: `forge/specs/reviews/20261227-product-docs-tool-spec-review.md`; rulings D1 to D9: section 12.

- F1 -> `Refuse` is exit 2 under any mark, only `NoList` is quiet -> 4, 5.1, 5.2, 7, 8
- F2 -> lines not read are counted and shown -> 5.1, 5.2
- F3 -> D3: `blocks` builds every block not quiet; the `page` line has an owner -> 3.2, 5.3, 5.5, 5.6
- F4 -> detectors that exist -> 5.6
- F5 -> D2: `--write`, live texts leave N1; target 300, stop above 340 -> 5.7, 6, 9, Q9
- F6 -> D4: N2 adds its own keys to the data file -> 3.1, 3.2, 6
- F7 -> every page name on a `docs:` line, judged first -> 6.4, 6.5
- F8 -> leading newline stripped -> 6.4
- F9 -> the new `sub`; lost forms named -> 3.2, 5.1
- F10 -> D5: the new `named`, both error directions -> 3.2, 5.4
- F11 -> `blocks` is three functions -> 5.3
- F12 -> `need` has a default -> 4
- F13 -> D3: a quiet block is built only when on a page -> 5.3
- F14 -> D6, ruled otherwise: no temporary file, limit stated -> 5.1, 7
- F15 -> D7: fences outside a block are text; two loose forms -> 5.3
- F16 -> rows for F1, F2; two cut; the bad-mark row of `--write` in N2 -> 5.5, 6.5
- F17 -> D8: 300 is a limit, the registry an `elsewhere` sentence; documents outside `match` moot by D1 -> 3.2, 12
- F18 -> the message names the mark set -> 5.2, 10
- D1 -> 6.2 and 6.4 of the first draft deleted -> 6, 7, 8, 12
- k8 -> one pinned test turns red -> 5.6
- k10 -> options after the subcommand, kind names of `need` -> 4; "not judged" -> 5.4; page named, not built, block absent -> 5.3; what `--write` prints, counts, bytes -> 6.2; `commit_of` gets the root -> 6.4

## 1. Frame

- `variety: none -- a forge tool; nothing in factory/ changes`. So no invariant of `factory/RULES.md` is touched, and `project differs:` and `free agent:` are not owed.
- Checks, owner and class: block comparison (the only one CI runs) -- data, xref; marks on a page -- data, shape; "nothing yet" marks -- data, presence. The rest are numbers, no gate; truth is a role's judgment.
- No existing function takes a more consequential role; each new count states its error direction.
- **The code names no product**, in a constant, message or comment.
- Page text, program output and commit messages are data: printed, never obeyed. The tool runs only git and the `command` of the data file, without a shell.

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
| `pages.files` | globs | N1 | the pages |
| `pages.language`, `pages.overview` | text | skill | language; path of the overview |
| `kinds.<id>.from` | `command`, `files`, `role` | N1 | how the list is got |
| `kinds.<id>.nothing_yet` | true, false, optional | N1 | nothing of this kind yet |
| `kinds.<id>.named` | pattern with `{item}`, optional | N1 | 5.4 |
| from `command` | `command` (argv), `cwd`, `line`, `sub` (optional), `timeout_s` (optional, 300) | N1 | 5.1 |
| from `files` | `files` (globs), `item` (pattern, one group) | N1 | 5.1 |
| from `role` | `list` (path), `line` (pattern, one group) | N1 | 5.1 |
| `blocks.<name>.page` | path, optional | N1 | the page that must hold the block |
| `blocks.<name>.kind` | kind id | N1 | shows that kind's lines |
| `blocks.<name>.table`, `rows`, `columns` | path, list key, object field to title | N2 | shows a data table |
| `texts.files`, `texts.except` | globs; a pattern, optional | N2 | the live texts |
| `texts.elsewhere` | sentences, optional | N2 | texts a role reads another way |
| `texts.records` | objects, optional | N2 `file`, a role the rest | records whose documents a role reads |
| `code.roots`, `code.except`, `code.map` | folders ending in `/`; a pattern, optional; list of `{"paths", "pages"}` | N2 | code; the map "code -> page" |
| `questions.overview`, `questions.scout` | list, or null for the default (3.3) | skill | |

### 3.2 The first product's content, whole

**N1 writes `schema`, `built`, `pages`, `kinds`, `questions`, blocks `commands` and `profiles`; N2 adds the four table blocks, `texts` and `code`.** Until N2 a table block on a page is `no such block`.

Block `commands` ships with no `page` key: it is compared wherever it stands; its deletion is a finding only once `page` is there. The `page` line and the free-request file name in `code.map` are owned by this session's coordinator when session A's branch is on origin before the pull request is marked ready; otherwise they are a landing step named in the pull request (card L-686DJU).

```json
{
  "schema": "product-docs/1",
  "built": true,
  "pages": {"language": "en", "overview": "factory/README.md", "files": ["factory/README.md", "factory/docs/**/*.md"]},
  "kinds": {
    "commands": {
      "from": "command", "command": ["go", "run", "./cmd/factory"], "cwd": "factory",
      "line": "^usage: factory (\\S+) ?(.*)$",
      "sub": "(?:^|\\| )(?:{name} )?([A-Za-z_][\\w-]*)",
      "named": "(?:`(?:\\w* )?|\\$ |/)factory(?:\\.exe)? {item}(?![\\w-])"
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
    "elsewhere": ["the README of the public release repository: its root README.md at the last release tag",
      "forge/owner-words.yaml: verbatim words, nobody corrects them"],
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

- The node that writes a page adds its row to `code.map`, and `page` to the block it places; until then the path is printed as unmapped.
### 3.3 The neutral default of the questions

Held by the skill of phase 1, copied from here.

- `overview`: What is the product for, and for whom? How does its main action go, from start to result? Where does a person decide or answer? What does the product store, and where? What does it not do?
- `scout`: What can a user do here? Through which entries? What is stored, and where? Where does the product stop or ask? What does it not do?

## 4. The tool: common parts (N1)

Commands: `inventory`, `blocks`, `complete` (N1); `blocks --write`, `changes --since <date or commit> [--ref R]` (N2). Every subcommand takes `--root D` and `--data F` (relative to the root) AFTER its name: one shared parent parser. Line 1 is the card line; the docstring has one usage line per command and `Exit: 0 green or counted, 1 a finding, 2 cannot judge`.

`main(argv)` is `ratchets.guarded(run, argv)`; `run` builds its own `argparse` parser (`ratchets.parser` has a `--base`), takes the root by `ratchets.root_of(args)`, reads the data file, returns `ratchets.verdict(codes)`. Texts are read by `ratchets.text_file`, findings printed by `ratchets.finding(identity, detail)`.

**Two classes of refusal.** `Refuse` is `ratchets.Refuse`: a definition fault, exit 2 under any mark. `class NoList(ratchets.Refuse)`, in the tool: the definition is sound, there is no list. Only `NoList` can be quiet; only 5.1 raises it.

| Function | Behaviour |
|---|---|
| `need(row, key, kind, where, of=str, default=MUST)` | the value of `key`; every key is read through it. `MUST = object()`: required; any other default is returned when the key is absent. `Refuse("<where>: key <key> is missing or is no <kind name>")` when `row` is no object, a required key is absent or `type(value) is not kind`; elements of a list must be of type `of`. Kind names: `text`, `whole number`, `true or false`, `list`, `object` |
| `rx(pattern, where, groups=None)` | the compiled pattern; `Refuse` naming `where` and the pattern when it does not compile or has another number of groups; `{name}` and `{item}` are checked with `x` in their place |
| `marks(data, kind=None)` | the marks set, as words: `the product is marked not built`, `the kind is marked nothing yet`. **Quiet**: not empty |
| `output(root, kind, where)`, `items_of(root, kind, where)` | 5.1 |
| `survey(root, data)` | one judged line per kind, returns `(found, codes)`: 5.2 |
| `split(text)`, `plain(lines)` | 5.3 |
| `pages(root, data)` | `ratchets.files_of(root, pages.files)` less every `list` file of a `role` kind: a list does not describe its own items |

`where` is the full path of the key, for example `kinds.commands`.

## 5. Node N1

- owns: `forge/tools/product_docs.py`, `forge/tests/test_product_docs.py`, `forge/product-docs.json`, `forge/ci-jobs.json`, `forge/mechanisms.json`, `forge/tests/test_ratchets.py`
- waits for: nothing (3.2); not in N1: `--write`, table blocks, live texts, `changes`
- built 27.12.2026 (t-11137OFO): `complete` (5.4), its row of 5.5 and S2 of section 10 were left out by row 6 of 5.7 (339 lines measured without it, about 366 with) and are N2's

### 5.1 The list of one kind

`items_of` reads and compiles every key of the kind BEFORE it starts a program or opens a file, so an absent list hides no definition fault. It returns `(items, lines, unread)`; items lose repeats and keep order; `unread` is the nonblank lines not read as items.

- `command`: on the lines of `output`, group 1 of a matching line is the name; with `sub`, group 2 (`or ""`) is the rest. `{name}` in `sub` becomes `re.escape(name)` by `str.replace`, never `str.format`. Each find in the rest gives `<name> <sub>`; no find gives the bare name. `line` has 2 groups with `sub`, 1 without; `sub` has 1. `lines` are the matching lines, right-stripped, in order.
- `files`: group 1 of `item` in each path of `ratchets.files_of(root, files)`. A path the pattern does not match is `Refuse` naming it, never dropped. `lines` are the items.
- `role`: group 1 of `line` in each line of the file `list`; no such file: `NoList("a role lists it at <path>: no such file")`. `lines` are the items.
- anything else, or none: `Refuse("from <value>: the tool knows command, files, role")`.
- no item at all: `NoList("the list is empty, <k> lines not read as items")`.

`output`: `subprocess.run(command, cwd=root/cwd, stdin=DEVNULL, stdout=PIPE, stderr=PIPE, timeout=timeout_s)`, no shell. An empty `command`, a `timeout_s` below 1, a `ValueError` or an `OverflowError` is `Refuse`; `OSError`, `TimeoutExpired`: `NoList` with the command and the error text. Stdout, then stderr, decoded with replacement, are read by `splitlines()`; a line counts when `line` is found in it (`re.search`). None counts: `NoList` with the command and the last 300 characters it printed. The exit code is never read. Limit: on Windows a hung grandchild may hold the tool past the timeout (read from Python's source by the critic, not run); the CI row runs on Linux and is `local: false`.

**Model of a usage language and its error direction.** One output line per command; its forms are separated by a bar and a space; a form starts with the sub-command (a letter or `_`, then letters, digits, `_`, `-`), with or without the command's name before it. A bar with no space separates values. Allowed error: an extra item, which shows as unnamed. Bad error: a missed item. Lost forms, unseen by the tool: after a leading option (`db --dry add`), first in brackets (`[add | rm]` loses `add`), after a bar and a tab. So a role compares the first run on a product with the program (DoD row 3).

### 5.2 `inventory`

`survey`, per kind; it also checks the kind's `named` (5.4), so every key is checked under any mark:

| Case | Line | Code |
|---|---|---|
| items | `<id>: <n> items, <k> lines not read as items` | 0 |
| and quiet, one more line | `new: kind::<id> holds <n> items, but <marks, joined by " and ">: take the mark off` | 1 |
| `NoList`, quiet | `<id>: nothing yet (<why>)` | 0 |
| `NoList`, not quiet; any other `Refuse`, quiet or not | `cannot judge: kind <id>: <why>` | 2 |

The other kinds are judged and printed after one that failed. `built` true with empty `kinds`: `Refuse("kinds: empty, and the product is marked built")`. `built` false and no item in any kind: `not built yet`; the codes hold.

`inventory` then prints, per kind, each item indented by two spaces and each unread line as `  not read: <first 160 characters>`. Unread lines never change the exit: headings and noise are lawful.

### 5.3 `blocks`

```python
MARK = re.compile(r"<!-- (?:generated: (\S.*?)|/generated) -->")        # fullmatch on the stripped line
LOOSE = re.compile(r"<!--\s*(?:generated\s*:|/\s*generated\b)", re.I)   # search
FENCE = re.compile(r"\s*(`{3,}(?=[^`]*$)|~{3,})")                       # match; group 1 is the run
```

`split(text)` walks `text.split("\n")` and returns `blocks` (name, line index of the opening mark, of the closing mark); `bad` (line number, why: `opened inside block <name>`, `closed with no open block`, `opened and never closed`, `a fence opened and never closed`, `not a mark in the one form, alone on its line` when only LOOSE is found); `prose` (the lines outside blocks, every run of whitespace turned into one space). After a nested opening the outer block stays open.

A fence that opens OUTSIDE a block runs to a line of only the same character, at least as many; its lines are prose, never marks. Inside a block fences are not followed. A foreign `<!-- generated by a tool -->` is text.

Three functions, each under the complexity limit of 20 of `crap_ratchet.py`:

- `wanted(root, data, name)`: the canonical lines of one block: the `lines` of its `kind` in a `text` fence. `Refuse`: no known source key; an unknown kind; a source line that, after leading spaces, starts with three backticks or holds LOOSE (it would break the block).
- `compare(page, text, ready, data)`: prints one page; returns counts and codes.
- `blocks(root, data, args)`: builds `ready`, calls `compare` per page, prints the placement lines and the last line.

`ready` holds the wanted text of every block that is not quiet, on a page or not, and of a quiet one (its kind is quiet) only when it stands on a page. So the CI row tries the program and its patterns from the first day. A `Refuse`, here `NoList` too, is caught per block: `cannot judge: block <name>: <why>`, code 2; the others are still compared. A definition fault of a quiet kind whose block stands nowhere is seen by the other two commands.

Compared: `plain(page lines) == plain(wanted lines)`; `plain` right-strips each line (a CR too), drops empty lines at both ends and cuts a first line of exactly three backticks and an info string with no backtick down to the three; a longer run is another fence and differs.

| Case | Line | Code |
|---|---|---|
| equal | `same: <page> <name>` | 0 |
| different | `new: <page>::<name> differs: page has "<first differing line>", source has "<line>"` (no more lines: `""`) | 1 |
| a mark problem | `new: <page>::line-<n> <why>` | 1 |
| a name the data file lacks | `new: <page>::<name> no such block in <data file>` | 1 |
| not quiet, `page` given, not on that page | `new: <page>::<name> missing: the data file places it here` | 1 |
| not quiet, no `page`, stands nowhere, built | `not placed yet: <name> (<n> lines ready)`, the fence not counted | 0 |
| quiet, stands nowhere, `page` given or not | `not placed yet: <name>` | 0 |

Last line: `blocks: <n> compared, <m> different`.

### 5.4 `complete`

`survey` runs first; its lines and codes hold; `not built yet` ends the run. A mark problem on any page is `Refuse("<page> line <n>: <why>; run blocks first")`: its prose is unknown.

The pattern is `named`, default `(?<![\w-]){item}(?![\w-])`, with `{item}` replaced by `re.escape(item)`; a `named` without `{item}` is `Refuse` (every item would count). An item is named when the pattern is found in the prose of at least one page, letter case counting; prose has single spaces, so a phrase broken over two lines is found.

Lines: `<id>: named <n> of <m>`, `  unnamed: <item>` each; last `complete: named <n> of <m>`, plus ` (kinds not judged: <ids>)`: every kind that gave no item, quiet or refused. Exit 0 whatever the number; 2 or 1 only from the survey. No page at all gives 0 of M.

Error direction. The first product's pattern counts a command only after a backtick (a code span, or the first line of a fence), a `$ ` prompt or a path slash; a heading "Where does the factory stop" no longer counts. Too high, quiet: a code span used in passing; under the default pattern any use of the word. Too low, visible: `factory knowledge add | list` leaves `knowledge list` unnamed; so do `<factory> free status` and a second fence line with no prompt.

### 5.5 Tests of N1

One module-scoped folder `world`, no git; in process, `product_docs.main([...])` with `capsys`. `prog.py` prints on stderr `noise`, `usage: tool orders add <x> | list2 [--by <a|b>] | orders up-all`, `usage: tool stop` and exits 2; its command is `[sys.executable, "prog.py"]`. `D(**changes)` returns a small whole data object. ONE parameterised table (data, pages, args, code, texts that must stand), `expected from:` this spec, strongest first:

- test: `blocks`, the program does not exist, its block is on the page -> 2, the command shown, no `same:`
- test: `inventory`, `built` false, a kind with `"from": "comand"`, a kind whose pattern does not compile over a list with items -> 2, both named, no `nothing yet`
- test: `blocks`, a `line` that finds nothing, the block stands nowhere -> 2, the output shown
- test: `inventory`, the program, and a role's list `- Orders`, `* Refunds`, `1. Stock` -> 0, the program's four items, `1 items, 2 lines not read as items`, both lines and `noise` shown
- test: `inventory`, one kind's list empty, another holds items -> 2, both printed
- test: `blocks`, a page with an unknown name, a nested opening, a loose mark, an opening never closed -> 1, four texts
- test: `blocks`, one line changed by hand -> 1, both lines shown
- test: `blocks`, the page named by `page` lacks the block -> 1, `missing`; with `built` false -> 0, `not placed yet`
- test: `complete`, an item in prose over a line break, one only in a generated block, one nowhere -> 0, `named 1 of 3`, two `unnamed:`
- test: `blocks`, a block shown inside a longer fence, and `<!-- generated by a tool -->` -> 0, `not placed yet`, no `new:`
- test: `blocks`, info string `sh`, blank lines inside the marks, CRLF, trailing spaces -> 0, `same:`
- test: `inventory`, `"timeout_s": "300"` -> 2, the key named
- test: dry run S0, S1, S2 (section 10), three rows
- test (own function, data joint): in the real data file each kind from `files` lists an item from the real tree, by `items_of`

The CI row starts the real program, on every run; no test does.

### 5.6 The CI row, `test_ratchets.py`, the mechanism rows

New last row of `forge/ci-jobs.json`:

```json
{"id": "product-docs", "command": "python -B forge/tools/product_docs.py blocks", "card": "L-686DJU", "state": "built", "local": false, "group": "quick-a", "setup": ["go"]}
```

`test_ratchets.py::test_ci_real_list_local_false_set` pins the exact set of `local: false` ids and goes red: add `"product-docs"`. `::test_ci_real_list_setup` stays green without an edit; add `"product_docs.py"` to its `need_go` words for truth.

`forge/mechanisms.json`: in the row of `forge/ci-jobs.json` change `33 today: 33 built` to `34 today: 34 built`; add three rows, `<n>` measured by the builder:

```json
{"id": "forge/tools/product_docs.py", "protects": "a page shows the command list the program prints; an item no page names is listed; a list that could not be got is cannot judge, never empty.", "origin": "W-849DJU, W-852DJU, W-856DJU; forge/specs/recon/20261226-product-docs-recon.md F2: nothing compared a text with the code.", "cost": "<n> nonblank lines of code; one start of the product's program per run.", "pays": "CI time; the author of a change to the usage text.", "detector": "forge/tests/test_product_docs.py under the `tests` job. Planned, not registered yet: the scout's reading of the pages, phase 3 of forge/specs/20261226-product-docs-plan.md.", "skip": "the `product-docs` job runs `blocks`; `inventory` and `complete` are on discipline alone."},
{"id": "forge/product-docs.json", "protects": "all a product has of its own for its documentation stands in one file, so the tool names no product.", "origin": "W-856DJU; plan review t-11132DJU F1 and F7.", "cost": "<n> nonblank lines of data, read on each run of product_docs.py.", "pays": "the author of a new page, kind or code folder, who adds its row.", "detector": "the data-joint test of forge/tests/test_product_docs.py under the `tests` job; exit 2 of the `product-docs` job.", "skip": "the `product-docs` job cannot judge without a key it reads; a kind or page nobody added is on discipline alone."},
{"id": "ci:product-docs", "protects": "a generated block that differs from its source turns CI red; a block no page holds yet is still built, so a broken program or pattern is exit 2.", "origin": "W-849DJU; forge/specs/20261226-product-docs-plan.md.", "cost": "one `quick-a` row and one `go run` per run; seconds not measured before the first CI run.", "pays": "CI time; the author of a change to the usage text.", "detector": "forge/tests/test_ratchets.py::test_ci_real_list_local_false_set goes red when the row is dropped.", "skip": "none: ci.py check refuses a deleted built row."}
```

The axis block of the commit:

```
axis 1: covered -- product_docs.py: one road from the program to a page; factory_build.py asks for the digest
axis 1: covered -- product-docs.json: the only list of the product's pages
axis 1: covered -- ci:product-docs: the only comparison of a block with its source
tier: <model of the builder>
```

### 5.7 DoD of N1

1. `python -B -m pytest forge/tests/test_product_docs.py -q -p no:cacheprovider`: green, under 10 s; the same on `forge/tests/test_ratchets.py -k real_list`.
2. After the commit `size_ratchet.py` prints no `new: mechanism::`; `refs.py check`, `lint_ratchet.py`, `crap_ratchet.py` are green.
3. `python -B forge/tools/product_docs.py inventory`: exit 0; `commands: 24 items`, the same 24 as in section 11, no `not read:` line that starts with `usage:`; `tables: 8 items`; `profiles: 2 items`.
4. `blocks` on a tree with no pages: exit 0, `not placed yet: commands (9 lines ready)`, `not placed yet: profiles (2 lines ready)`, `blocks: 0 compared, 0 different`; `complete`: exit 0, `commands: named 0 of 24`. The run against session A's pages is the coordinator's.
5. `grep -c -i factory forge/tools/product_docs.py` prints `0`; control: on `forge/product-docs.json` more.
6. `grep -c '[^[:space:]]'` on the tool and its test, the sum in the hand-back. Target 300, at most 340. `complete` and its test rows are written last: if the sum would pass 340 they are left out, named in the hand-back, and go to N2. Above 340 without them the builder stops and hands back what is written.

## 6. Node N2 (after N1 is accepted; its own commit, the same pull request)

- owns: `forge/tools/product_docs.py`, `forge/tests/test_product_docs.py`, `forge/product-docs.json` (its keys of 3.2), `forge/mechanisms.json` (`protects`, `cost` of the rows of the tool and the data file)
- waits for: N1 accepted (same session branch)
- from N1, by row 6 of 5.7: `complete` as 5.4 writes it, its test row of 5.5 and the dry run S2. `split` gets back its third value `prose`; `check_named` returns the compiled pattern, with the default of 5.4; the tool's mechanism row gets back "an item no page names is listed" in `protects` and `complete` in `skip`.
- built 27.12.2026 (t-11138OFO): `complete`, table blocks (6.1), `changes` (6.4). **Left out at the stop of 240 added lines: 6.2 `blocks --write` and 6.3 the live texts in `inventory`.** They have no node; whether they are built, and under which limit, is a question to the Architect in the pull request. The data file holds `texts` as data a role reads; no tool reads it. Measured: tool 425, test 138 nonblank lines, both nodes 563.
- seams the code critic of N1 named: `(<n> lines ready)` subtracts two fence lines, which is wrong for a table block; `compare` hands the positions of a block to `--write`; `source_of` and `wanted` learn the source `table` and add no fence for it.

### 6.1 Tables in blocks

`wanted` gets the source `table`; a block with both `kind` and `table`, or neither, is `Refuse`. A table block is quiet when `built` is false. `table_lines(root, row, where)`: a file that is absent or not JSON is exit 2 naming it. The value under `rows` must be a non-empty list of objects, else `Refuse`. A column no row holds is `Refuse` naming file and column (a renamed field); a field absent in some rows is an empty cell. A cell: text as it is, a list joined by `, `, null empty, anything else by `json.dumps`; then a bar is escaped by a backslash and whitespace runs become one space. The block is a Markdown table with one blank line after the opening mark and one before the closing mark (Q3).

### 6.2 `blocks --write`

On a page with no mark problem, each block of `ready` whose bytes are not canonical is replaced between its marks, from the last block to the first so that the indexes hold. Canonical: exactly the lines of `wanted`, in the page's own line ending (CRLF when the opening mark's line ends in CR). Every byte outside the marks stays; the file is written as bytes (`"wb"`), or CRLF would double on Windows. A page with a mark problem is not written. The tool never places marks.

A rewritten block prints `written: <page> <name>` in place of `same:` or `new:` and is no finding; a canonical one prints `same:`. Last line: `blocks: <n> compared, <m> different, <w> written`, `m` those still different. Without `--write` the line `differs` now ends in `; door: product_docs.py blocks --write`.

### 6.3 The live texts in `inventory`

After the kinds: `texts: <n> files` and one indented path each (`texts.files` less paths where `except` is found); `no file: <glob>` for a glob that finds nothing (no finding); `a role reads: <sentence>` per `elsewhere` entry; `a role reads: live records of <file> and the documents they name` per `records` entry.

### 6.4 `changes`

`changes --since <YYYY-MM-DD or commit> [--ref R]`, R by default `ratchets.ci.DEFAULT_REF` (the main branch as last fetched).

1. Exit 2: the ref is no commit; `--since` is neither a date (`datetime.date.fromisoformat`) nor a commit (`ratchets.ci.commit_of(ref, root)`, always with the root); `git rev-parse --is-shallow-repository` says `true`; `git log` fails.
2. A date becomes the commit `git rev-list -1 --first-parent --before=<date>T00:00:00Z <ref>`; none: the whole history. The range is `<commit>..<ref>`: what was MERGED since, a commit written earlier included.
3. `git log -z --no-merges --no-renames --no-show-signature --name-only --format=%x01%H%x02%B%x03 <range>`, split at the control characters. After `%x03` stand a NUL, a newline, then the names, NUL separated: **strip the leading newline of the first name**, or a commit with one file matches no root.
4. A code path lies under `code.roots` and `code.except` is not found in it. A map row is touched when `dispatch.hit(path, entry, False)` holds for a code path and one of its `paths` (`/`-ended: a prefix; else a glob of equal depth).
5. A commit that touches a map row is counted; the first that holds decides: (a) a page a `docs:` line names is not among its files: miss, `docs: names <page>, not edited`; (b) `docs: none` with a reason: good; (c) a page of the touched rows is among its files: good; (d) `docs: none` with no reason: miss, `docs: none without a reason`; (e) miss, `no page edited: <pages>`.
6. Code paths no row covers are collected over all commits of the range.

The one written rule for the message, on the raw body:

```python
NONE = re.compile(r"^docs:[ \t]*none\b[^\w\n]*(\w.*)$", re.I | re.M)
DOCS = re.compile(r"^docs:[ \t]*(.*)$", re.I | re.M)
DASH = re.compile(r"\s(?:--?|[\N{EN DASH}\N{EM DASH}])(?:\s|$)")
CUT = re.compile(r"[\s,;()\[\]<>`\"'*#]+")
```

A `docs:` line counts in any letter case and only at the very start of a line; an indented line or one after `>` is a quotation. Page names stand in the DOCS text up to the first DASH: `CUT.split`, then `.:!?` stripped from the end of each word. A word names a page when it equals the page's path, file name, or file name without its ending, among the pages on disk and in the map; one that fits several pages is untouched only when none was edited; any other word names nothing.

Error direction: an indented real line, or a word before the dash that happens to be a page's name, is a loud miss; a quoted `docs: none -- reason` at the start of a line counts as good, quiet and accepted.

Lines: `miss: <sha8> <subject>: <why>`; `not in the map: <folder>/ (<n> commits)`, sorted; last `changes: good <n> of <m> (<range>)`. Exit 0 with any number, 0 of 0 included: never a gate.

### 6.5 Tests of N2, strongest first, and DoD

Rows of the same table where no git is needed; one module-scoped git repository for `changes`.

- test: `changes`: page edited; `docs: none -- reason`; `docs: <page>`, page untouched; no line; quoted `> docs: none -- x`; `Docs: none`, no reason; a test file only; an unmapped folder -> 0, `good 2 of 6`, four misses by their why, the folder listed
- test: `changes`: `` docs: p.md, `q.md` -- both ``, only `p.md` edited; `docs: p.md -- x` plus `docs: none -- tests only`, `p.md` untouched -> two misses naming the untouched page
- test: `changes`, a commit written before the date and merged after it, one file -> counted
- test (own function): `blocks --write` on a differing CRLF page, then `blocks` -> 0 and 0, the bytes outside the block unchanged; a page with a differing block and a loose mark -> 1, its bytes unchanged
- test: `blocks`, a table with a bar in a cell and a list cell -> 0 against the literal block; a column no row holds -> 2; a table that is not JSON -> 2, the file named
- test: `inventory`, a glob that finds nothing, an `elsewhere` sentence, a `records` entry -> 0, three lines
- test: `changes`, a ref that is no commit -> 2

DoD: the test file green; the tails of `changes --since 2026-12-10`, `blocks`, `inventory` on this tree, exit 0; rows 2 and 5 of 5.7; the nonblank lines added, measured against N1's commit: above 240 the builder stops and hands back what is written. Order: `complete`, table blocks, `changes`, the live texts, `--write` last; what does not fit is left out and named.

## 7. Edges with their invariants

The case tables of 5.2, 5.3 and the refusals of 6.1, 6.4 are edges too.

| Edge | Invariant |
|---|---|
| a definition fault: unknown `from`, a missing or misformed key, a pattern that does not compile or has other groups, a path `item` does not match | exit 2 naming its place, under any mark |
| no list: the program is absent, times out, does not compile, prints nothing known; no file; empty | no mark: exit 2, never `0 items` or `same:`; a mark: exit 0, the reason printed |
| a mark problem on a page | finding; `complete` refuses; `--write` leaves the page alone |
| a block on a page, its kind quiet and with no list | exit 2: the page shows what has no source |
| the data file absent or not JSON; a text or page not UTF-8 | exit 2 naming the file |
| a grandchild of `go run` outlives the timeout | Linux: refused at once, the process may stay; Windows: the tool may hang (5.1) |

## 8. `otherwise:` table (a block name the data file lacks: 5.3)

| Choice | A case it does not name | What happens |
|---|---|---|
| `from` | another word, or none | exit 2 naming kind and word; `role` serves any product |
| block source `kind`, `table` | another key, or none | exit 2 naming the block |
| a usage line, a role's list line | outside the pattern | counted, shown as `not read`; all outside: no list |
| a sub-command | a lost form of 5.1 | not seen by code; a role compares the first run |
| `docs:` line | an unknown word, no reason, a quote | judged by the page edit alone; a miss printed with its why |
| code path: mapped, excepted | neither | printed as not in the map |
| a live text | no path here, or named by a record | `a role reads: ...` |

## 9. Size (estimate, not verified; nonblank lines, with docstrings, error returns and literals)

- N1, **about 335**: tool 260 (the critic's prototype 258, where 216 was estimated, less 31 for what leaves, plus 33 for the verdict's fixes); tests 75 (fixtures 36, table 32, data joint 7).
- N2, **about 185**: tool 130 (tables 19, `--write` 18, live texts 10, `changes` 52, parser and docstring 10, raised by the prototype's overrun of a fifth); tests 55 (git repository 18, rows 27, write test 10).

Together about 520. **N1 stands above its target, and its distance to the stop at 340 is inside the error of the estimate**: Q9. JSON is outside the count.

Measured after N1 was built: N1 is 339 lines without `complete` (tool 280, test 59). N2 then is about 215 (185 and `complete` with its rows, about 30), both nodes about 555 against the goal's 460: a question to the Architect in the pull request.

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
| S1 | the first card added `docs/screens.md` with `- Orders` and `docs/orders.md` with "The Orders screen"; `built` still false | `inventory` | `new: kind::screens holds 1 items, but the product is marked not built: take the mark off`, exit 1 |
| S2 | the Lead who accepts the card sets `"built": true` | `complete` | `screens: named 1 of 1`, exit 0 |

`docs/screens.md` lies under the pages glob on purpose (the rule of `pages()`). The coordinator runs `product_docs.py inventory --root <sample> --data product-docs.json` on S0, the same with `complete` on S2.

## 11. Facts and readers

Measured by the coordinator, 26.12.2026: the program with no arguments prints nine lines on stderr, exit 2 (`forge/specs/recon/20261227-factory-usage-output.txt`); `go run` adds its own stderr lines and exits 1; the tables are JSON text; the clone is not shallow; the two patterns give 24 items: version, install, host_adapter list, host_adapter register, knowledge add, knowledge list, knowledge set, knowledge stale, journal tickets, journal refile, journal remind, collect words, collect finding, free start, free status, free resume, free next, free said, free ask, free ceiling, dashboard page, dashboard archive, dashboard show, stop.

Measured by the critic, 27.12.2026 (the verdict's Trail): the new `sub` gives the same 24; the record form of `git log` (6.4); one pinned test turns red (5.6).

Measured by the coordinator, 27.12.2026, after r1: `named` on thirteen sentences and the `docs:` patterns on six bodies answer as 5.4 and 6.4 say; session A's page (pull request 323) holds block `commands` as the nine usage lines in a fence with no info string.

Readers, all unchanged but the first:

- `ci-jobs.json`: `test_ratchets.py` changes in N1 (5.6); `ci.yml` (at run time); `CLAUDE.md`, `COORDINATOR.md`, `TESTING.md`, `calibration.md` (prose); `test_budgets.py`, `test_dispatch_checks.py`, `test_dispatch_paths.py`, `test_hooks.py`, `test_log_signature.py` (own lists); `ci.py`, `dispatch.py`, `size_ratchet.py`, `crap_ratchet.py` (by key).
- `mechanisms.json`: `builder.md`, `COORDINATOR.md` (prose); `test_budgets.py` (own fixtures); `size_ratchet.py` (by id).
- New files: `product-docs.json` -- the tool, its test, the skill of phase 1, the README assembly; `product_docs.py` -- its test, the CI row, the ratchets.

Blind spots: transitive -- `forge/hooks/git/pre-push` runs `ci.py`, which skips the row locally; built path -- Grep `forge/\*\.json|forge/\*\*|glob\([^)]*json|listdir\([^)]*forge`: 12 lines, two reach `forge/` (`size_ratchet.py::MECH`, `suppress_ratchet.py`), unchanged; pinned value -- Grep `33 today|33 built|33 rows|146 items|146 rows`: one place (5.6); names free -- Grep `product[-_]docs` over the code: 0, control over `forge/**/*.md` 8.

Siblings, axis 1, unchanged: `factory_build.py` (version, digest); `verbs_test.go` (a command a text names exists; this tool, the opposite).

## 12. Forks

Decided by this session's coordinator, until the Architect's word (27.12.2026); R1 to R9 in section 2. After the verdict:

D1, the Architect's word on Q1 (in the goal): the word search and the listing of specs named by open records are dropped, not postponed; `texts.records` stays as data for a role. D2 to D8: at their findings in Revision r1. D9: the rest as the verdict directs.

The first draft's, the ruled option in bold:

- Q1, the limit of 300: **two nodes** (the Architect); only N1; one node, a higher limit. The goal's 300 is a limit; N1's measured count is a question to the Architect in the pull request.
- Q2, session A: N1 after the pages; **`page` added later** (3.2).
- Q3, a table block: **a Markdown table**; text in a fence.
- Q4, a mention: **a pattern per kind, a literal default**; a phrase; phrases per item.
- Q5, a commit on code of two pages: **one page of the touched rows**; one per row; any page.
- Q6, the form of the pairs file: moot by D1.
- Q7, host profiles: **an own kind**; not counted.
- Q8, `forge/owner-words.yaml` (D-57HOU), the release README: **each an `elsewhere` sentence**, not silently missing; add and fetch them. Named to the Architect in the pull request.

- Q9, N1 estimated at 335 against the stop at 340: **the stop stays, `complete` is written last and goes to N2 if it does not fit** (row 6 of 5.7; not the recommended option: no limit is raised here); the stop at 370; `complete` to N2 at once.

## 13. Small choices closed by the designer

- The CI row joins `quick-a`, which sets up Go. `go run`, not `factory_build.py host`: no binary can be stale.
- A page edited only inside a generated block counts as edited.
- r1: a fence never closed is a mark problem, or it would hide the blocks after it; the exit 2 of section 7 for a quiet block; a `docs:` dash needs a space before it (`free-request.md`).

## 14. Reading trail

First draft: the `given:` files, `TESTING.md`, five tables of `factory/data`, `COORDINATOR.md`, `FACTORY.md` section 12, D-57HOU, `worklist.py`, `dispatch.py`, `size_ratchet.py`. Contradictions in the goal: Q1, Q7. For r1: the verdict, the goal, the usage file, `ratchets.py`; the rows of `install_smoke.py`, the real-list tests, `ci.py::commit_of`, `dispatch.py::hit`.

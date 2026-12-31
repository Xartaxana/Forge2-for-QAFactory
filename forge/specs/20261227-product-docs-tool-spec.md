# Spec: the product documentation tool and the product data file (L-686DJU, step 5, code part)

Draft of designer dispatch t-11136OFO, 27.12.2026, revision r1; amended as r2 by t-11179JZI, 27.12.2026. "The goal" is `forge/specs/20261226-product-docs-plan.md` (v4). Three nodes, one builder each: N1, section 5, and N2, section 6, are built and on main (b94ef4f4); N3, section 6A, finishes the tool and is the only card left to build.

## Revision r2

The plan critic's verdict (`forge/specs/reviews/20261227-product-docs-tool-n3-spec-review.md`, B1, B2, F1 to F10) is applied in the text by the Lead, 27.12.2026; F4 without an edit of `landing.py`.

Source: the brief of t-11179JZI (items 1 to 9) and the coordinator's message during it (items 10 and 11). "Vendor F1" to "vendor F9" are the findings of the other vendor's critic as the brief numbers them; F1 to F17 of r1 are another verdict's.

- 1 -> `blocks --write` rewritten: writes what the compare calls different, all in memory first -> 6.2, 5.3
- 2 -> live texts in `inventory` rewritten: yes or no per entry, records resolved to documents -> 6.3, 3.1
- 3 -> `code.unpaged`, the reason printed; what is split out of `changes` -> 6.4, 3.1, 6A.3
- 4 (vendor F1) -> a failed read is exit 2, only a confirmed absence is quiet -> 4, 5.1, 7
- 5 (vendor F2) -> the static part of a definition is judged before the quiet skip -> 5.1, 5.3, 7
- 6 (vendor F5) -> an ambiguous bare name on a `docs:` line is a miss naming the candidates -> 6.4
- 7 (vendor F8) -> one list per kind per call -> 5.1, 5.3
- 8 (vendor F9) -> each command count tied to its commit; the size limits retired -> 5.7, 6.5, 9, 11, 12
- 9 -> the new texts of the two mechanism rows -> 6A.5
- 10 -> a cell's text shows as it stands: the model, the escaped set, the error direction -> 6.1
- 11 -> `changes` counts landings, not commits; vendor F6 is closed by it -> 6.4 rewritten whole, 6.5
- also: the old "left out" sentence is history -> 6; vendor F3 and F4 as rulings -> 12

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
| `texts` | object, optional | N3 | absent: one line says so (6.3) |
| `texts.files`, `texts.except` | globs; a pattern, optional | N3 | the live texts |
| `texts.elsewhere` | sentences, optional | N3 | texts a role reads another way |
| `texts.records` | list of objects, optional: `file`, `list`, `id`, `state`, `doc`, `match` texts, `live` a list of texts, `prefix` a text, optional (empty) | N3 | records whose documents are live texts (6.3) |
| `code.roots`, `code.except`, `code.map` | folders ending in `/`; a pattern, optional; list of `{"paths", "pages"}` | N2 | code; the map "code -> page" |
| `code.unpaged` | list of `{"paths", "why"}`, optional | N3 | code that owes no page, and the reason (6.4) |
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
    "craft-pages": {"table": "factory/data/craft-pages.yaml", "rows": "pages", "columns": {"id": "Page", "title": "Title"}}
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

Commands: `inventory`, `blocks`, `complete` (N1); `changes --since <date or commit> [--ref R]` (N2); the option `--write` of `blocks` (N3). Every subcommand takes `--root D` and `--data F` (relative to the root) AFTER its name: one shared parent parser. Line 1 is the card line; the docstring has one usage line per command and `Exit: 0 green or counted, 1 a finding, 2 cannot judge`.

`main(argv)` is `ratchets.guarded(run, argv)`; `run` builds its own `argparse` parser (`ratchets.parser` has a `--base`), takes the root by `ratchets.root_of(args)`, reads the data file, returns `ratchets.verdict(codes)`. Texts are read by `text_of`, file sets by `files_of` (both below, N3), findings printed by `ratchets.finding(identity, detail)`.

**Two classes of refusal.** `Refuse` is `ratchets.Refuse`: a definition fault, exit 2 under any mark. `class NoList(ratchets.Refuse)`, in the tool: the definition is sound, there is no list. Only `NoList` can be quiet; only 5.1 raises it.

| Function | Behaviour |
|---|---|
| `need(row, key, kind, where, of=str, default=MUST)` | the value of `key`; every key is read through it. `MUST = object()`: required; any other default is returned when the key is absent. `Refuse("<where>: key <key> is missing or is no <kind name>")` when `row` is no object, a required key is absent or `type(value) is not kind`; elements of a list must be of type `of`. Kind names: `text`, `whole number`, `true or false`, `list`, `object` |
| `rx(pattern, where, groups=None)` | the compiled pattern; `Refuse` naming `where` and the pattern when it does not compile or has another number of groups; `{name}` and `{item}` are checked with `x` in their place |
| `marks(data, kind=None)` | the marks set, as words: `the product is marked not built`, `the kind is marked nothing yet`. **Quiet**: not empty |
| `there(root, rel)` (N3) | by `os.lstat`: True when something stands at the path; False only on `FileNotFoundError`; any other `OSError` or `ValueError` is `Refuse("<rel>: <ratchets.describe(exc)>")` |
| `text_of(root, rel)` (N3) | `ratchets.text_file`; an `OSError` or `ValueError` of the read is the same `Refuse`. A folder or a dangling link in the file's place is therefore a refusal, never an absence |
| `files_of(root, patterns)` (N3) | `ratchets.files_of`, which takes a folder it cannot read for an empty one. Before it, for each pattern, `os.walk` from the folder that holds the first path part with one of `*?[` (with none of them: the folder that holds the file): all depths when the pattern holds `**`, else as many levels below that folder as `/` stands in the rest of the pattern: a folder that cannot be listed is `Refuse` naming it relative to the root; an absent folder is lawful. Links are followed; each folder walked must also let itself be entered; then each path the pattern finds must answer a stat, or it is the same `Refuse`; a dangling link the pattern finds is no absence |
| `sound(kind, where)` (N3), `output(root, kind, where)`, `items_of(root, kind, where)` | 5.1 |
| `survey(root, data)` | one judged line per kind, returns `(found, codes)`: 5.2 |
| `split(text)`, `plain(lines)` | 5.3 |
| `fits(path, entries)` (N3) | the one path language of the map, `unpaged` and `match`: `dispatch.hit(path, entry, False)` for any entry (`/`-ended: a prefix; else a glob of equal depth); `dispatch` is imported late, here only |
| `skip_of(row, where)` (N3) | the test "the row's optional `except` is found in this path"; no key: never |
| `pages(root, data)` | `files_of(root, pages.files)` less every `list` file of a `role` kind: a list does not describe its own items |

`where` is the full path of the key, for example `kinds.commands`.

## 5. Node N1

- owns: `forge/tools/product_docs.py`, `forge/tests/test_product_docs.py`, `forge/product-docs.json`, `forge/ci-jobs.json`, `forge/mechanisms.json`, `forge/tests/test_ratchets.py`
- waits for: nothing (3.2); not in N1: `--write`, table blocks, live texts, `changes`
- built 27.12.2026 (t-11137OFO): `complete` (5.4), its row of 5.5 and S2 of section 10 were left out by row 6 of 5.7 (339 lines measured without it, about 366 with) and are N2's

### 5.1 The list of one kind

`sound(kind, where)` (N3) is the static part: it reads every key of the source and compiles every pattern of the source (`named` stays with `check_named`), starts no program, opens no file, and returns the source word and the compiled `line` or `item`. The unknown `from`, the empty `command` and the `timeout_s` below 1 are judged in it. `items_of` calls it first, so an absent list hides no definition fault; the three readers then use the keys without checking them again. `items_of` returns `(items, lines, unread)`; items lose repeats and keep order; `unread` is the nonblank lines not read as items.

**One list per kind per call** (N3): `blocks` asks `shared(lists, root, kind, where)`, which keeps in the dict `lists`, made anew by each call of the command, the answer of `items_of` for `where` or its refusal, and gives the same answer again. Two blocks of one kind start the program once, its failure and its timeout included, and show one snapshot; `--write` writes that same snapshot.

- `command`: on the lines of `output`, group 1 of a matching line is the name; with `sub`, group 2 (`or ""`) is the rest. `{name}` in `sub` becomes `re.escape(name)` by `str.replace`, never `str.format`. Each find in the rest gives `<name> <sub>`; no find gives the bare name. `line` has 2 groups with `sub`, 1 without; `sub` has 1. `lines` are the matching lines, right-stripped, in order.
- `files`: group 1 of `item` in each path of `files_of(root, files)`. A path the pattern does not match is `Refuse` naming it, never dropped. `lines` are the items.
- `role`: group 1 of `line` in each line of the file `list`, read by `text_of`; `there` says False: `NoList("a role lists it at <path>: no such file")`; anything there that cannot be read is `Refuse`, under any mark. `lines` are the items.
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

The functions, each under the complexity limit of 20 of `crap_ratchet.py`:

- `source_of(data, name)`: the block row, the kind it shows or None for a table, the place of the source. Since N3 it judges the whole static part: for a kind, `sound`; for a table, `table`, `rows` and `columns`, at least one column, every title a text.
- `wanted(...)`: the canonical lines of one block: the `lines` of its `kind`, taken through `shared` (5.1), in a `text` fence, or its table (6.1). `Refuse`: no known source key; an unknown kind; a source line that, after leading spaces, starts with three backticks or holds LOOSE (it would break the block).
- `ready_blocks(root, data, standing)` (N3, split out of `blocks`): the wanted lines per block, its marks and `page`, the codes.
- `compare(...)`: prints one page; returns counts, codes and, when writing, the blocks to replace (6.2).
- `blocks(root, data, args)`: calls `ready_blocks`, then `compare` per page, prints the placement lines, writes (6.2), prints the last line.

`ready` holds the wanted text of every block that is not quiet, on a page or not, and of a quiet one (its kind is quiet) only when it stands on a page. So the CI row tries the program and its patterns from the first day. `source_of` runs for EVERY block before its marks are asked: a static fault of a quiet block that stands nowhere is exit 2 too, with no program started and no source opened. A `Refuse`, here `NoList` too, is caught per block: `cannot judge: block <name>: <why>`, code 2; the others are still compared. What `blocks` does not judge: a kind no block shows, and the key `named`, which no block reads; `inventory` and `complete` judge both.

Compared: `plain(page lines) == plain(wanted lines)`; `plain` right-strips each line (a CR too), drops empty lines at both ends and cuts a first line of exactly three backticks and an info string with no backtick down to the three; a longer run is another fence and differs.

| Case | Line | Code |
|---|---|---|
| equal | `same: <page> <name>` | 0 |
| different | `new: <page>::<name> differs: page has "<first differing line>", source has "<line>"; door: product_docs.py blocks --write` (no more lines: `""`; the door since N3, left out when the page has a mark problem: its door is the `line-<n>` finding) | 1 |
| a mark problem | `new: <page>::line-<n> <why>` | 1 |
| a name the data file lacks | `new: <page>::<name> no such block in <data file>` | 1 |
| not quiet, `page` given, not on that page | `new: <page>::<name> missing: the data file places it here` | 1 |
| not quiet, no `page`, stands nowhere, built | `not placed yet: <name> (<n> lines ready)`, the fence not counted | 0 |
| quiet, its definition sound, stands nowhere, `page` given or not | `not placed yet: <name>` | 0 |

Last line: `blocks: <n> compared, <m> different`. With `--write`: 6.2.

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
3. `python -B forge/tools/product_docs.py inventory`: exit 0; on the tree of 26.12.2026 `commands: 24 items`, the same 24 as in section 11 (on main b94ef4f4: 25, `collect pack` added), no `not read:` line that starts with `usage:`; `tables: 8 items`; `profiles: 2 items`.
4. `blocks` on a tree with no pages: exit 0, `not placed yet: commands (9 lines ready)`, `not placed yet: profiles (2 lines ready)`, `blocks: 0 compared, 0 different`; `complete`: exit 0, `commands: named 0 of 24` (the tree of 26.12.2026). The run against session A's pages is the coordinator's.
5. `grep -c -i factory forge/tools/product_docs.py` prints `0`; control: on `forge/product-docs.json` more.
6. `grep -c '[^[:space:]]'` on the tool and its test, the sum in the hand-back. (N1 was built under a target of 300 and a stop at 340, by which `complete` went to N2. The Architect retired both limits: D12.)

## 6. Node N2 (after N1 is accepted; its own commit, the same pull request)

- owns: `forge/tools/product_docs.py`, `forge/tests/test_product_docs.py`, `forge/product-docs.json` (its keys of 3.2), `forge/mechanisms.json` (`protects`, `cost` of the rows of the tool and the data file)
- waits for: N1 accepted (same session branch)
- from N1, by row 6 of 5.7: `complete` as 5.4 writes it, its test row of 5.5 and the dry run S2. `split` gets back its third value `prose`; `check_named` returns the compiled pattern, with the default of 5.4; the tool's mechanism row gets back "an item no page names is listed" in `protects` and `complete` in `skip`.
- built 27.12.2026 (t-11138OFO): `complete`, table blocks (6.1), `changes` (6.4, then by commits). Measured on b94ef4f4: tool 424, test 138 nonblank lines.
- history: 6.2 and 6.3 were left out of N2 at its stop of 240 added lines; the Architect gave them to N3 (section 6A).
- seams the code critic of N1 named: `(<n> lines ready)` subtracts two fence lines, which is wrong for a table block; `compare` hands the positions of a block to `--write`; `source_of` and `wanted` learn the source `table` and add no fence for it.

### 6.1 Tables in blocks

`wanted` gets the source `table`; a block with both `kind` and `table`, or neither, is `Refuse`. A table block is quiet when `built` is false. `table_lines(root, row, where)`: a file that is absent or not JSON is exit 2 naming it. The value under `rows` must be a non-empty list of objects, else `Refuse`. A column no row holds is `Refuse` naming file and column (a renamed field); a field absent in some rows is an empty cell. A cell: text as it is, a list joined by `, `, null empty, anything else by `json.dumps`; then whitespace runs become one space and the text is escaped as below. The block is a Markdown table with one blank line after the opening mark and one before the closing mark (Q3).

**What a reader sees is the text of the data (N3).** The model is the inline text of GitHub Flavored Markdown inside a table cell: a bar splits cells; a backslash before punctuation is eaten; a backtick opens code; `*` opens emphasis anywhere, `_` only where it has no letter or digit on one of its sides; `~` strikes out; `<` opens a tag or an address; `[` opens a link, a picture or a footnote; `&name;` and `&#n;` are characters. Block marks (`#`, `-`, `1.`) mean nothing inside a cell. The escaped set, a backslash before each match, once, over the finished cell text (a list already joined) and over the title cells by the same `table_row`:

```python
INLINE = re.compile(r"[\\|`*<\[~$]|(?<![^\W_])_|_(?![^\W_])|&(?=#?\w+;)")
```

So `variants.*.build_identity` is written `variants.\*.build_identity`, and `work_s` stays as it is. Escaping the backslash too also repairs a cell that holds a backslash before a bar, which splits the row today. Allowed error: a needless backslash in the raw text (`a__b`, a lone `<`, a price's `$`). Not allowed: a changed reading. Limits, none of them in a shipped table: `:word:` is GitHub's addition outside that model and is not escaped (`$...$` is, by its `$`); in a bare web address an escaped character may show its backslash (estimate, not verified). Of the shipped table blocks (`stages`, `ceilings`, `knowledge-keys`, `craft-pages`) only `knowledge-keys` changes, and only where it shows the field paths; `commands` and `profiles` are fences and are never escaped.

### 6.2 `blocks --write` (node N3)

It runs the whole of 5.3 and then writes exactly the copies the compare calls different, from the same `wanted` lines and at the positions the same `split` gave. A copy that is `same` by `plain` is not touched, canonical bytes or not. The tool never places marks and never inserts a block.

1. `ready_blocks` first. Any code 2 in it: nothing is written in this run, and everything prints as without `--write`.
2. `compare` hands back, per page with no mark problem, the differing copies as (name, opening line, closing line) in place of their findings. On a page with a mark problem they stay findings.
3. The placement lines are printed.
4. `rewritten(text, stale, ready)` builds each such page in memory, all pages before the first is opened: over `text.split("\n")`, from the last copy to the first so that the indexes hold, the lines between the two marks become the wanted lines, each with a CR when the opening mark's line ends in CR; then `"\n".join`, encoded as UTF-8. Every byte outside the marks and both mark lines stay.
5. `write_pages` opens each of these pages, and no other, as `"wb"`: text mode would double the CR on Windows. `written:` is printed after its page is closed. An `OSError`, or a `ValueError` of the encoding (step 4), is `Refuse("<page>: not written (<ratchets.describe(exc)>)")`.

| A copy, or the run | Line | The page | Code |
|---|---|---|---|
| same by `plain` | `same: <page> <name>` | not touched | 0 |
| differs, the page's marks sound; a second copy, a quiet block on a page, the same | `written: <page> <name>`, one per copy | its lines replaced | 0 |
| differs, a mark problem on its page | the `line-<n>` findings and `differs` | not opened | 1 |
| a name the data file lacks | the finding of 5.3 | that block stays; the page's other blocks are written | 1 |
| placed by `page`, not on that page | `missing`, 5.3 | no insertion | 1 |
| any block cannot be judged | `cannot judge: block ...`; differing copies as findings | no page is opened | 2 |
| a wanted line cannot be encoded | `cannot judge: <page>: not written (...)` | no page is opened | 2 |
| a page cannot be written | the same line, the run ends there | pages before it stay written, pages after it are not opened | 2 |
| a page with no marks, or nothing to replace | none | not opened | 0 |

Last line of a `--write` run in which `ready_blocks` gave no code 2: `blocks: <n> compared, <m> different, <w> written`, `m` those still different; it is absent when a write failed. With a code 2 it is the line of 5.3. After a run that wrote, a plain `blocks` exits 0 unless one of the findings above stays. No temporary file (D6): a write cut in the middle leaves a broken page, which git holds.

### 6.3 The live texts in `inventory` (node N3)

After the kinds, their items and unread lines, whatever the kinds answered, `live_texts(root, data)` prints; a text that is not there is a line, never a finding.

| Case | Line | Code |
|---|---|---|
| no key `texts` | `texts: none named in the data file` | 0 |
| an entry of `texts.files` that finds a file | `text: <entry>: yes, <k> files`; `k` is what `except` leaves, 0 included | 0 |
| an entry that finds none | `text: <entry>: no, 0 files` | 0 |
| then, once | `texts: <n> files` and each path, indented by two spaces, sorted, a file two entries find once | 0 |
| a sentence of `elsewhere` | `a role reads: <sentence>`, as it stands | 0 |
| per row of `records` | `records of <file>: <l> live of <t>, <d> documents, <u> live name none that fits <match>` | 0 |
| per document, sorted | `  <path>: yes (<id>, <id>)`, or `no` when no file stands there (nothing, a folder, a link to nothing) | 0 |
| `elsewhere`, `records` or `except` absent | nothing for it | 0 |
| a records file absent, unreadable or not JSON, no list of objects under `list`, a key of the row misformed, a document's path that cannot be reached | `cannot judge: texts.records: <why, the file named>`; the other rows are still read | 2 |
| `texts` or another key of it misformed, a folder that cannot be listed | `cannot judge: ...`, the run ends | 2 |

`record_texts(root, row)`: a record is live when its `state` value is in `live`. Its document is `prefix` + its `doc` value; it counts when the value is a text and `fits(path, [match])` holds. A live record with no `doc`, or with one outside `match`, is in `u`, never dropped. A live record with no id is shown as `no id`, an id that is no text by `cell`. `t` shows a renamed `state` field: `0 live of 900`. A review, a recon report or an archived file a record names is outside `match` on purpose: the goal calls it history. Error direction: a wrong `prefix` or `match` moves documents into `u`, which is printed; no document is lost quietly.

### 6.4 `changes` (rewritten by node N3: it counts landings)

`changes --since <YYYY-MM-DD or commit> [--ref R]`, R by default `ratchets.ci.DEFAULT_REF` (the main branch as last fetched).

**A landing** is one commit of the ref's first-parent line. For a merge M it is the range `M^1..M`: M and every commit it brought. A first-parent commit that is no merge is a landing of its own. **A landing's files** are the diff of the range, M against `M^1`: code changed and changed back inside it is no change. **A commit's own files** are its diff against its parent; for a merge, inside the branch or M itself, only what the merge changed beyond git's own merge of its parents (a conflict's answer, an added edit); a clean merge has none.

1. Exit 2: the ref is no commit; `--since` is neither a date (`datetime.date.fromisoformat`) nor a commit (`ratchets.ci.commit_of(ref, root)`, always with the root); `git rev-parse --is-shallow-repository` says `true`; `git log` fails.
2. A date becomes the commit `git rev-list -1 --first-parent --before=<date>T00:00:00Z <ref>`; none: the whole history. The landings are the first-parent commits in `<commit>..<ref>`: what was MERGED since, a commit written earlier included. A `--since` commit that lies inside a branch: the landing that brought it is counted whole.
3. `history(root, before, form, span)`, `before` (what stands before `log`), `form` and `span` lists, is one `git log -z --no-renames --no-show-signature --no-relative --root --ignore-submodules=none --encoding=UTF-8 --name-only --format=%x01%H%x02%P%x02%B%x03`, split at the control characters into (sha, parents, message, files). After `%x03` stand a NUL, a newline, then the names, NUL separated: **strip the leading newline of the first name**, or a commit with one file matches no root. `landings(root, span)` calls it twice, with `--` as the last argument; with no landing the second log is not run:
   - `--first-parent --diff-merges=first-parent <commit>..<ref>`: the landings and their files;
   - `--diff-merges=remerge <ref> ^<first parent of the oldest landing>` (no `^` when that is a root commit): every commit of all these landings and its own files. Not `^<since>`: it would hide commits of a landing whose branch holds the since commit, and a hidden commit is a quiet good.

   The commits are dealt out in Python: landings from the oldest to the newest, each walks the parents from its own sha and takes every commit not yet taken. What an older landing took is what `M^1` reaches, so the rest is `M^1..M`.
4. A code path lies under `code.roots` and `skip_of(code)` does not hold. A map row is touched when `fits` holds for a code path and its `paths`. A map row with no page is exit 2: code that owes none stands in `code.unpaged`. `owed(files, code)` gives, per code path, the pages of the rows it touches; it serves the landing's files and a commit's own files alike.
5. A landing whose files touch a map row is counted. The first that holds decides:

| | Case | Answer |
|---|---|---|
| a | a word of a `docs:` line of ANY commit of the landing is a bare name that fits several pages | miss: `docs: <word> fits <page>, <page>; write the path` |
| b | such a word names one known page, and the landing's files lack it | miss: `docs: names <page>, not edited` |
| c | a page of a touched row is among the landing's files | good |
| d | at least one commit's own files touch a map row, and EVERY such commit carries `docs: none` with a reason | good |
| e | else; no commit's own files showing the edit is here too, never a good over nothing | miss: `no page edited: <pages>` |

   a and b are asked word by word, commit by commit, in one pass. In b and c a page counts as edited only when it also stands on disk (`there`): a deleted page is no edit.
6. A code path of a landing's files that no map row covers is counted by its folder, once per landing: with the `why` of the first row of `code.unpaged` that `fits` it, else as not in the map. **The map wins**: a path in both owes its page, so a mapped subfolder may stand inside an unpaged folder. One folder may print both lines, for different files. An empty `why` is no reason: `not in the map`. `paths` or `why` missing or misformed is exit 2.

Git starts: six per run, however many landings: the ref, the since value, the shallow test, the empty tree, two logs; one more for the root when `--root` is not given. `history` gives git 300 seconds in place of the 30 of `journal.git_text`; past them exit 2. A git that cannot answer the second log is exit 2 (below), never the older `dense-combined`, which lists files a clean merge joined.

**The second log merges again, so the merge settings of the tree and of the person must not run in it.** Measured on main cf768857: this repository's merge driver for its stores (`.gitattributes`, `merge=forge-store`) was started for each such merge, its own output (174 lines `merged ...`) stood inside the log's output, and the call took 47 to 50 s; with the attributes off, 4.1 s, no foreign line, the same files under the product's folder. So the second log is `git --attr-source=<empty tree> -c merge.renames=true -c merge.directoryRenames=conflict -c merge.renameLimit=0 -c merge.default=text -c merge.renormalize=false -c core.attributesFile=<os.devnull> log ...`. The five `merge.*` settings are not typed again: they are what stands in `landing.MERGE_TREE` before its word `merge-tree` (`landing` is imported late, in `landings` only; that file is not edited); the empty tree's name is `landing.git(root, "hash-object", "-t", "tree", "--stdin", feed="")`, a sixth start, so no hash form is typed in. The empty `feed` is owed: `journal.git_text` hands on the caller's stdin, and from a terminal git would wait on it, while pytest stays green. The floor is git 2.43: that spec measured 2.40 refusing the option and 2.41, 2.42 crashing with it. Any failure of this log is exit 2 with git's words and `(a merge's own edits need git 2.43 or newer)`. What this gives up: a file only the driver could join is listed as the merge's own edit, a loud miss when it is mapped code, never a quiet good. A driver named in `.git/info/attributes` still runs: a loud miss, or a foreign line among a commit's names.

The one written rule for the message, on the raw body:

```python
NONE = re.compile(r"^docs:[ \t]*none\b[^\w\n]*(\w.*)$", re.I | re.M)
DOCS = re.compile(r"^docs:[ \t]*(.*)$", re.I | re.M)
DASH = re.compile(r"\s(?:--?|[\N{EN DASH}\N{EM DASH}])(?:\s|$)")
CUT = re.compile(r"[\s,;()\[\]<>`\"'*#]+")
```

A `docs:` line counts in any letter case and only at the very start of a line; an indented line or one after `>` is a quotation. Page names stand in the DOCS text up to the first DASH: `CUT.split`, then `.:!?` stripped from the end of each word. Among the pages on disk and in the map, a word names the page whose whole path it equals; else it is a bare name, and fits each page whose file name, with or without its ending, it equals; one that fits several is a miss even when one of them was edited; any other word names nothing.

This agrees with the builder's rule "the line in every commit that touches product code, the page edit anywhere in the same branch": who follows it is good by c or d, but for the loud cases below. A person who answers a conflict in mapped code owes the line on that merge commit too, when no page is edited.

Error direction. Loud: an indented real line; a word before the dash that happens to be a page's name; a branch pushed to the ref without a merge commit, whose code commit and page commit are two landings; a page edit the ref already held (the same edit reached it first by another road), so the landing's diff lacks it: "edited" is read by the diff everywhere, since the other reading makes a page edited and then reverted a quiet good. Quiet and accepted: a landing that deleted its page, once a later commit brought the page back (`there` asks the checkout, not the landing's tree); a quoted `docs: none -- reason` at the start of a line; a landing over two rows with the page of one edited (Q5); a merge of three or more parents, whose own edits git does not show (measured on 2.43; its warning line lands among that commit's names and matches no root; case e catches it when nobody else touched the code); a ref that took a branch into which the ref itself had been merged, so the first parent is the branch and other people's landings lie inside one (Q10).

Lines, landings from the oldest: `miss: <sha8> <subject>: <why>`, then, indented by two spaces, one line per commit whose own files touch a map row and that lacks the line: `no "docs: none -- why": <sha8> <subject>`, or `"docs: none" gives no reason: <sha8> <subject>`; `no page owed: <folder>/ (<n> landings): <why>` and `not in the map: <folder>/ (<n> landings)`, sorted by folder; last `changes: good <n> of <m> (<range>)`, landings. Exit 0 with any number, 0 of 0 included: never a gate.

### 6.5 Tests of N2, strongest first, and DoD

Rows of the same table where no git is needed; one module-scoped git repository for `changes`. Built; what N3 changes in them is in 6A.4.

- test: `changes`: page edited; `docs: none -- reason`; `docs: <page>`, page untouched; no line; quoted `> docs: none -- x`; `Docs: none`, no reason; a test file only; an unmapped folder -> 0, `good 2 of 6`, four misses by their why, the folder listed
- test: `changes`: `` docs: p.md, `q.md` -- both ``, only `p.md` edited; `docs: p.md -- x` plus `docs: none -- tests only`, `p.md` untouched -> two misses naming the untouched page
- test: `changes`, a commit written before the date and merged after it, one file -> counted
- test: `blocks`, a table with a bar in a cell and a list cell -> 0 against the literal block; a column no row holds -> 2; a table that is not JSON -> 2, the file named
- test: `changes`, a ref that is no commit -> 2

DoD: the test file green; the tails of `changes --since 2026-12-10`, `blocks`, `inventory` on this tree, exit 0; rows 2 and 5 of 5.7; the nonblank lines added, measured against N1's commit. (N2's stop of 240 added lines is retired: D12.)

## 6A. Node N3, the card

### 6A.1 Frame

- owns: `forge/tools/product_docs.py`, `forge/tests/test_product_docs.py`, `forge/mechanisms.json` (the rows `forge/tools/product_docs.py` and `forge/product-docs.json`, the fields of 6A.5)
- waits for: nothing. Not in N3: `forge/product-docs.json` and every page. Node N4 owns them and writes the rows of `code.unpaged`; until they are on main `changes` prints `not in the map` as today, which is lawful.
- landing step with an owner: block `knowledge-keys` is placed only after N3 is on main, by the session that lands N4, with `blocks --write`; placed before, its stars are not escaped and N3 turns the CI row red.
- what it builds: 6.1 (the escape), 6.2, 6.3, 6.4, and the parts of 4, 5.1 and 5.3 marked N3
- commits, in this order, each green: the reading, the static part and the one list per kind; `--write` with the escape; the live texts; `changes`. All of them edit the same two files, so the node is not cut into parallel parts.

### 6A.2 Edges

Every row of the case tables of 6.2, 6.3 and 6.4 is an edge. Beyond them:

| Edge | Answer |
|---|---|
| a role's list is a folder, a dangling link, or not permitted, its kind quiet or not | `inventory` exit 2, the path named; never `nothing yet` |
| the same list absent, its kind quiet | `nothing yet (a role lists it at <path>: no such file)`, exit 0, as today |
| a page is listed and cannot be read | exit 2 naming the page, in `blocks` and `complete`, no traceback |
| a folder of a glob cannot be listed (`pages.files`, a kind's `files`, `texts.files`) | exit 2 naming the folder; the folder absent: no files, as today |
| `built` false, a block nowhere, its table with a title that is no text or with no columns, its kind with a pattern that does not compile | `blocks` exit 2, `cannot judge: block <name>`; no `not placed yet` for it, no program started |
| `built` false, a block nowhere, its definition sound, its program or table absent | `not placed yet: <name>`, exit 0: opening a source is not the static part |
| two blocks of one kind, equal or not, the program answering or not | one start; two kinds with one command are two starts |
| CRLF, LF or both on one page | each replaced copy takes the ending of its own opening mark; the rest is byte-identical |
| a landing with no code path; one that touches only excepted files; 0 landings | not counted; `good 0 of 0`, exit 0 |
| the same page named by path in one commit and edited in another of the landing | good |

### 6A.3 Structure

`changes` stands at complexity 20, the limit of `crap_ratchet.py`. Split out of it: `code_of(data)` (every key of `code`, read and compiled before git starts), `fits`, `skip_of`, `owed`, `landings` with `history`, and out of `miss_of` the word pass (cases a and b). What stays: the environment, the loop over landings, the counters, the lines; about 14 by the ratchet's own count (counted by hand, not run). `blocks` stood at 17: `ready_blocks` and `write_pages` leave it. No function may pass 20; one above 4 needs the cover the ratchet asks.

The docstring's usage lines become:

```
product_docs.py inventory [--root D] [--data F]  -- each kind's list, the lines not read as items, and the live texts
product_docs.py blocks [--write] [--root D] [--data F]  -- the generated blocks of the pages against their sources; --write puts the source's lines into the blocks that differ
product_docs.py changes --since S [--ref R] [--root D] [--data F]  -- landings since S whose code has its page edited, or "docs: none -- why" in every commit that touches it
```

### 6A.4 Tests, strongest first

`expected from:` 6.1 to 6.4 and 6A.2. Rows of the two tables of the file where not said otherwise. The test lines added stay at or below the code lines added; what does not fit is left out from the bottom and named.

1. test (own function): `blocks --write`. Page `a`: bytes outside the marks with trailing spaces, one differing copy in CRLF, one in LF, no newline at the end; `b`: a differing copy and a loose mark; `c`: a copy with info string `sh`; `d`: no marks. First with one more block whose program does not exist -> 2 and the bytes of all four as before; then without it -> 1, `a` equal to a literal byte string, `b`, `c`, `d` as before, `written: docs/a.md cli` twice, `1 different, 2 written`; `b` removed, plain `blocks` -> 0; `a` made to differ again and `open` refusing `"wb"` by `monkeypatch` -> 2, `docs/a.md: not written`
2. test: `changes`, landings built with `merge --no-ff`: first commit changes code, second edits the page -> good; two code commits, one with `docs: none -- why`, one bare -> a miss with the bare commit's subject on its `no "docs: none -- why"` line and not the other's; every code commit with the line, merged cleanly -> good; commits that touch no mapped code, the merge's own edit does, no page -> a miss naming the merge; code changed and reverted inside -> not counted. One row: `good 2 of 4`. The repository of this test carries a `.gitattributes` with a merge driver over its files that prints a line and exits 1, put into the repository's config after the merges are made: the answers are the same. The first and the third landing's branches are cut from one commit and change different lines of one mapped file, so the third is a real three-way merge and the driver would be reached
3. test: `inventory`, `built` false, a role's list that is a folder and a kind over `prog.py/*.md` -> 2, both named, no `nothing yet`
4. test (the row `a table row under a mark`, widened): a table with no `rows`, a title that is a number, a kind whose `line` does not compile, none on a page -> 2, the three keys named, no `not placed yet`
5. test: `blocks`, two blocks of one kind on a page, a program that prints another line at each start -> 0, `2 compared, 0 different`
6. test: `inventory`, a glob that matches, one that does not, one path excepted, an `elsewhere` sentence, records: one document named by two live records, a live one with no doc, one with a doc outside `match`, one whose file is gone, a closed one -> 0, `yes` and `no` for each, both ids on one line, `5 live of 6, 2 documents, 2 live name none`
7. test (the row `table cells`, widened): a cell `v.*.b, v.*.c_d` and a cell `_x_ <n> [l](u) &lt; \|` -> `same:` against the literal escaped block
8. test: `changes`, two pages with one file name: the bare name with one of them edited -> a miss naming both; the whole path, edited -> good
9. test (own function, short): the read of a page refusing by `monkeypatch` -> 2, the page named
10. test: `inventory`, a records file that is absent -> 2, the file named, the `elsewhere` sentence still printed
11. test: `changes`, a commit in an unpaged folder -> `no page owed: <folder>/ (1 landings): <why>`; `unpaged` also names a mapped folder, whose landings are still counted

Rows that change because the meaning does: `merged since the date` (the miss is the merge's, its line names the commit `old`); `first that holds decides` (`empty` is `no page edited` with `gives no reason`); the counts of the rows that gain commits. The fixture `FAULTY`, block `bad`: its `columns` `{}` becomes one column, or the empty set is refused before the file is read. Not testable here, named: a git older than 2.43; a folder without permission, since the runner may be root.

### 6A.5 The texts of `forge/mechanisms.json`

`<n>` is measured by the builder on its last commit. Fields not named stay.

Row `forge/tools/product_docs.py`:

```
"protects": "a page shows the command list the program prints, and `blocks --write` puts it there; a table cell reads as the data has it; an item no page names is listed; landings that edited a page of their code are counted; the live texts are listed, with a no where a path or a record's document has no file; a list or file that could not be read is cannot judge, never empty."
"cost": "<n> nonblank lines of code; one start of the product's program per kind and run, none in `changes`, which starts git at most seven times."
"skip": "the `product-docs` job runs `blocks` without `--write`; `blocks --write`, `inventory`, `complete` and `changes` are on discipline alone."
```

Row `forge/product-docs.json`:

```
"cost": "<n> nonblank lines of data, read on each run of product_docs.py."
"skip": "the `product-docs` job cannot judge without a key it reads; a kind, page or live text nobody added is on discipline alone; a wrong row under `texts` is seen by `inventory` and one under `code` by `changes`, which no job runs."
```

`protects` of the second row and the whole row `ci:product-docs` stay true.

### 6A.6 Estimate and DoD

Estimate, not verified, nonblank lines added to the tool: reading 24, the static part 10, one list per kind and `ready_blocks` 14, `--write` 31, live texts 57, `changes` 43, the escape 3, parser and docstring 5: 187, and a tenth more by the overrun of N1 and N2: **about 205** (185 to 240), the tool about 630. Tests: **about 85** (75 to 100), the file about 225. No stop: the lines written are reported (D12).

1. `python -B -m pytest forge/tests/test_product_docs.py -q -p no:cacheprovider`: green, under 10 s.
2. After the commit `size_ratchet.py`, `refs.py check`, `lint_ratchet.py`, `clone_ratchet.py` are green; the complexity of `changes`, `blocks`, `split` in the hand-back.
3. On the tree: `blocks` exit 0 and no `git status` line; `blocks --write` on a scratch copy with one line of a block changed -> `written:`, then `git diff` empty against the source; `inventory` exit 0 with 16 `text:` lines, `99 live` and `69 live name none` (b94ef4f4; the numbers move with the work list).
4. `changes --since 2026-12-10`: exit 0, its time in the hand-back, the last line, and three misses checked by hand with `git show`. The count is new: no earlier number is comparable.
5. The table block `knowledge-keys` through `pandoc -f gfm`: the stars stand (pandoc is at `/usr/bin/pandoc` on this host). Measured by the coordinator on the cells of test 7: each shows its own text; the unescaped row loses its stars to emphasis.
6. `grep -c -i factory forge/tools/product_docs.py` prints `0`; control: on `forge/product-docs.json` more.
7. `grep -c '[^[:space:]]'` on the tool and its test, both numbers in the hand-back.

## 7. Edges with their invariants

The case tables of 5.2, 5.3 and the refusals of 6.1, 6.4 are edges too.

| Edge | Invariant |
|---|---|
| a definition fault: unknown `from`, a missing or misformed key, a pattern that does not compile or has other groups, a path `item` does not match | exit 2 naming its place, under any mark |
| the static part of a definition behind a quiet block that stands nowhere (N3) | exit 2 in `blocks` too, no program started, no source opened |
| a list, page or folder that is there and cannot be read (N3) | exit 2 naming it, under any mark; never an empty list, never a traceback |
| a page cannot be written (N3) | exit 2 naming it; pages before it stay written |
| no list: the program is absent, times out, does not compile, prints nothing known; no file, by a confirmed absence; empty | no mark: exit 2, never `0 items` or `same:`; a mark: exit 0, the reason printed |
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
| code path: mapped, unpaged, excepted | none of them | printed as not in the map |
| a live text | no path here | a sentence of `elsewhere`: `a role reads: ...` |
| a record: live with a document that fits | live, with none | counted in the row's line (6.3); a state not in `live`: in `<t>` only |
| a landing: a merge, one commit | a merge of three or more parents | its files judged; its own edits not seen (6.4) |
| a character of a cell | outside the set of 6.1 | written as it is |

## 9. Size (estimate, not verified; nonblank lines, with docstrings, error returns and literals)

- N1, **about 335**: tool 260 (the critic's prototype 258, where 216 was estimated, less 31 for what leaves, plus 33 for the verdict's fixes); tests 75 (fixtures 36, table 32, data joint 7).
- N2, **about 185**: tool 130 (tables 19, `--write` 18, live texts 10, `changes` 52, parser and docstring 10, raised by the prototype's overrun of a fifth); tests 55 (git repository 18, rows 27, write test 10).

Together about 520. **N1 stands above its target, and its distance to the stop at 340 is inside the error of the estimate**: Q9. JSON is outside the count.

Measured after N1 was built: N1 is 339 lines without `complete` (tool 280, test 59). N2 then is about 215 (185 and `complete` with its rows, about 30), both nodes about 555 against the goal's 460.

Measured on b94ef4f4: tool 424, tests 138. N3's estimate: 6A.6. The limits this section speaks of (300, 340, 240) are history: D12.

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

Measured by the coordinator, 26.12.2026: the program with no arguments prints nine lines on stderr, exit 2 (`forge/specs/recon/20261227-factory-usage-output.txt`); `go run` adds its own stderr lines and exits 1; the tables are JSON text; the clone is not shallow; the two patterns give 24 items on the tree of that day (on main b94ef4f4: 25, `collect pack` added; the CI row, not this number, holds the list): version, install, host_adapter list, host_adapter register, knowledge add, knowledge list, knowledge set, knowledge stale, journal tickets, journal refile, journal remind, collect words, collect finding, free start, free status, free resume, free next, free said, free ask, free ceiling, dashboard page, dashboard archive, dashboard show, stop.

Measured by the critic, 27.12.2026 (the verdict's Trail): the new `sub` gives the same 24; the record form of `git log` (6.4); one pinned test turns red (5.6).

Measured by the coordinator, 27.12.2026, after r1: `named` on thirteen sentences and the `docs:` patterns on six bodies answer as 5.4 and 6.4 say; session A's page (pull request 323) holds block `commands` as the nine usage lines in a fence with no info string.

Readers, all unchanged but the first:

- `ci-jobs.json`: `test_ratchets.py` changes in N1 (5.6); `ci.yml` (at run time); `CLAUDE.md`, `COORDINATOR.md`, `TESTING.md`, `calibration.md` (prose); `test_budgets.py`, `test_dispatch_checks.py`, `test_dispatch_paths.py`, `test_hooks.py`, `test_log_signature.py` (own lists); `ci.py`, `dispatch.py`, `size_ratchet.py`, `crap_ratchet.py` (by key).
- `mechanisms.json`: `builder.md`, `COORDINATOR.md` (prose); `test_budgets.py` (own fixtures); `size_ratchet.py` (by id).
- New files: `product-docs.json` -- the tool, its test, the skill of phase 1, the README assembly; `product_docs.py` -- its test, the CI row, the ratchets.

Blind spots: transitive -- `forge/hooks/git/pre-push` runs `ci.py`, which skips the row locally; built path -- Grep `forge/\*\.json|forge/\*\*|glob\([^)]*json|listdir\([^)]*forge`: 12 lines, two reach `forge/` (`size_ratchet.py::MECH`, `suppress_ratchet.py`), unchanged; pinned value -- Grep `33 today|33 built|33 rows|146 items|146 rows`: one place (5.6); names free -- Grep `product[-_]docs` over the code: 0, control over `forge/**/*.md` 8.

For N3, 27.12.2026:

- Measured by the coordinator: git 2.43.0; since 2026-12-10 the ref has 230 landings, 143 of them merges; `--diff-merges=remerge --name-only` lists only what a merge itself changed, `dense-combined` the cleanly joined files too (35 merges against 13 under the product's folder); 99 live records, 70 with a doc, 32 distinct.
- Measured by the designer: Grep on `forge/worklist.yaml`, a live `state` and a `doc` of `specs/<file>.md` on one line: 30 records, so 69 name none that fits; the control, live `state` alone: 99.
- Readers of `product_docs.py`: its test -- changes in N3; the CI row -- unchanged, it runs `blocks` with no option, and its output gains the door only on a red line; `test_ratchets.py` (the file's name, twice) -- unchanged; `mechanisms.json` -- 6A.5; `.claude/agents/builder.md` (names `mechanisms.json`, prose) -- unchanged. Readers of `product-docs.json`: not edited by N3; the tool now reads `texts` and `code.unpaged`.
- Blind spots: names -- Grep `product[-_]docs` over `dispatch.py::READER_ROOTS` less `RECORDS`: `ci-jobs.json`, `mechanisms.json`, `product-docs.json`, the tool, its test, `test_ratchets.py`; `.github` and `.claude` 0, controls `ci-jobs` and `mechanisms.json` found there. Pinned values -- `no tool reads the key`, `424 nonblank`: `mechanisms.json` only (6A.5). Printed forms -- `not in the map: `: the tool and its test only. Transitive -- nobody imports the tool but its test.
- Sibling reader of landings: `landing.py` reads the store's history with `--diff-merges=first-parent`; other data, unchanged; `changes` takes its merge settings and its `git` from it, and neither is edited.

Siblings, axis 1, unchanged: `factory_build.py` (version, digest); `verbs_test.go` (a command a text names exists; this tool, the opposite).

## 12. Forks

Decided by this session's coordinator, until the Architect's word (27.12.2026); R1 to R9 in section 2. After the verdict:

D1, the Architect's word on Q1 (in the goal): the word search and the listing of specs named by open records are dropped, not postponed; `texts.records` stays as data for a role. D2 to D8: at their findings in Revision r1. D9: the rest as the verdict directs.

For r2, ruled by the Architect and the Lead (the brief of t-11179JZI and its message):

- D10, vendor F3: a block may stand on several pages or twice on one; each copy is compared and each written.
- D11, vendor F4: a block's deletion is a finding because the commit that places a block sets its `page` key; no more code for it.
- D12, vendor F9: the size limits 300, 340 and 240 are retired; a node carries an estimate, the lines written are reported.
- D13, vendor F6: closed by counting landings (6.4), in place of its earlier drop. The goal's success number 4 still says "commits".
- D14, vendor F7: control characters in names stay dropped.
- D15: a copy that is `same` by `plain` is not rewritten; this replaces "bytes not canonical" of the first draft.

The first draft's, the ruled option in bold:

- Q1, the limit of 300: **two nodes** (the Architect); only N1; one node, a higher limit. The goal's 300 is a limit; N1's measured count is a question to the Architect in the pull request.
- Q2, session A: N1 after the pages; **`page` added later** (3.2).
- Q3, a table block: **a Markdown table**; text in a fence.
- Q4, a mention: **a pattern per kind, a literal default**; a phrase; phrases per item.
- Q5, a commit on code of two pages: **one page of the touched rows**; one per row; any page.
- Q6, the form of the pairs file: moot by D1.
- Q7, host profiles: **an own kind**; not counted.
- Q8, `forge/owner-words.yaml` (D-57HOU), the release README: **each an `elsewhere` sentence**, not silently missing; add and fetch them. Named to the Architect in the pull request.

- Q9, N1 estimated at 335 against the stop at 340: **the stop stays, `complete` is written last and goes to N2 if it does not fit** (row 6 of 5.7; not the recommended option: no limit is raised here); the stop at 370; `complete` to N2 at once. (The stop is retired: D12.)

Ruled by the Lead, 27.12.2026: Q10 as recommended. Measured since 2026-12-10: one such merge among 231 landings; 2 merges of three or more parents among 3164 commits.

- Q10, a push that swaps the parents. When a branch has merged the ref into itself and is then pushed to the ref as a fast-forward, the first parent of that merge is the branch: the branch's commits become landings of their own, and what others landed meanwhile lies inside one landing, where one page edit can make it good, quietly. Options: **as ruled, first parent alone, the limit stated in 6.4 (recommended: the number is no gate)**; land by merge commits made on the ref only, a rule for the forge's pages and no code; print such merges, which needs a way to tell them that git does not record. How often it happened: `git log --first-parent --merges --since=2026-12-10 --format=%s origin/main`, counting the subjects that merge the main branch into another.

## 13. Small choices closed by the designer

- The CI row joins `quick-a`, which sets up Go. `go run`, not `factory_build.py host`: no binary can be stale.
- A page edited only inside a generated block counts as edited.
- r1: a fence never closed is a mark problem, or it would hide the blocks after it; the exit 2 of section 7 for a quiet block; a `docs:` dash needs a space before it (`free-request.md`).
- r2: a page that cannot be written ends the run, since the next run repairs the rest; a records file that cannot be read is exit 2, as every other file a key names; the map wins over `unpaged`; a whole path wins over a bare name, or a page at the root could not be named beside its namesakes.
- r2, widened within the tool: vendor F1 named the role's list and the page; a folder that cannot be listed made a `files` kind quietly empty by the same road, so `files_of` closes it. A folder that lists its names and lets none be opened, and a dangling link, are `Refuse` too (code review F1). Limit: a dangling link to a folder is `Refuse` only where the pattern finds the link itself, or where it is the folder the walk starts from; otherwise what stood below it reads as absent. A role's list below one always reads as absent.
- r2: the person's `merge.*` settings and the attributes of the tree are pinned (6.4); `.git/info/attributes` still applies.

## 14. Reading trail

First draft: the `given:` files, `TESTING.md`, five tables of `factory/data`, `COORDINATOR.md`, `FACTORY.md` section 12, D-57HOU, `worklist.py`, `dispatch.py`, `size_ratchet.py`. Contradictions in the goal: Q1, Q7. For r1: the verdict, the goal, the usage file, `ratchets.py`; the rows of `install_smoke.py`, the real-list tests, `ci.py::commit_of`, `dispatch.py::hit`.

For r2: the tool, its test, the data file, `ratchets.py`, the three mechanism rows, the goal, the sweep list, `TESTING.md`, the first run's record, the N2 code review; in part `crap_ratchet.py` (how complexity is counted), `dispatch.py::hit`, `size_ratchet.py::glob`, `journal.py::git_text`, `worklist.py::doc_problem`, `knowledge-keys.yaml`, `free-stages.yaml`, the titles of `craft-pages.yaml`, N4's data file in its worktree. No shell: nothing here was run; what git and Markdown do beyond the coordinator's measurements is an estimate that tests 2 and 7 and rows 4 and 5 of 6A.6 check.

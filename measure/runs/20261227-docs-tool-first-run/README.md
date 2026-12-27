# The product documentation tool: its first run on the factory and the dry run on an empty product (L-686DJU)

Run by the coordinator of the cloud session de1888d4 on 27.12.2026, on head b16d8295 of branch
`claude/ecstatic-gauss-3z6k2o` (both nodes of `forge/specs/20261227-product-docs-tool-spec.md` merged).
Every command below was run with `PATH=/root/.forge-venv312/bin:$PATH GOTOOLCHAIN=go1.26.12` from the repository root.
The tool is `forge/tools/product_docs.py`; the product's data stand in `forge/product-docs.json`.

## 1. The factory as it stands on this branch (no page about the product yet)

`python -B forge/tools/product_docs.py inventory` -- exit 0:

```text
commands: 24 items, 1 lines not read as items
tables: 8 items, 0 lines not read as items
profiles: 2 items, 0 lines not read as items
  version
  install
  host_adapter list
  host_adapter register
  knowledge add
  knowledge list
  knowledge set
  knowledge stale
  journal tickets
  journal refile
  journal remind
  collect words
  collect finding
  free start
  free status
  free resume
  free next
  free said
  free ask
  free ceiling
  dashboard page
  dashboard archive
  dashboard show
  stop
  not read: exit status 2
  data/assignments.yaml
  data/craft-pages.yaml
  data/dashboard.yaml
  data/free-stages.yaml
  data/gate-rules.yaml
  data/knowledge-keys.yaml
  data/rates.yaml
  data/secret-patterns.yaml
  claude-code
  codex
```

The one line not read is `go run`'s own `exit status 2`; the nine usage lines of the program are all read.

`python -B forge/tools/product_docs.py blocks` -- exit 0 (the same command is the CI row `product-docs`):

```text
not placed yet: commands (9 lines ready)
not placed yet: profiles (2 lines ready)
not placed yet: stages (7 lines ready)
not placed yet: ceilings (4 lines ready)
not placed yet: knowledge-keys (6 lines ready)
not placed yet: craft-pages (35 lines ready)
blocks: 0 compared, 0 different
```

`python -B forge/tools/product_docs.py complete` -- exit 0: `commands: named 0 of 24`, `tables: named 0 of 8`,
`profiles: named 0 of 2`, `complete: named 0 of 34`. No page exists on this branch, so nothing is named.

`python -B forge/tools/product_docs.py changes --since 2026-12-10` -- exit 0, last line
`changes: good 0 of 133 (4f54aab9..refs/remotes/origin/main)`.
133 commits merged into main since 10.12.2026 touch code of a mapped page; none edits its page or carries a
`docs:` line: the pages did not exist. By the page the map names: 110 `factory/docs/free-request.md`,
16 `factory/README.md`, 7 both. The number is a count, never a gate.

Code folders no row of the map covers (commits in the range): `factory/craft/` 128, `factory/data/` 147,
`factory/data/hosts/` 9, `factory/tools/changes/` 5, `collect/` 14, `context/` 2, `dashboard/` 59, `exit_check/` 3,
`hook/` 9, `host_adapter/` 40, `install/` 13, `journal/` 35, `knowledge/` 36, `local/` 21, `opened/` 10,
`pages_check/` 10, `paths/` 11, `record/` 8, `rows/` 20, `secret_rows/` 5, `stop/` 2, `testpkg/` 6
(the last twenty under `factory/tools/`). The node that writes a page adds its row to `code.map`.

## 2. The same tool on the first pages (session A, pull request 323)

A scratch worktree of this branch with `factory/README.md` and `factory/docs/free-request.md` taken from
`origin/claude/gallant-faraday-nj568o` at e5c03363; nothing of that branch was changed.

`blocks` -- exit 0:

```text
same: factory/README.md commands
not placed yet: profiles (2 lines ready)
not placed yet: stages (7 lines ready)
not placed yet: ceilings (4 lines ready)
not placed yet: knowledge-keys (6 lines ready)
not placed yet: craft-pages (35 lines ready)
blocks: 1 compared, 0 different
```

The hand-written block `commands` of the page (the nine usage lines in a fence with no info string) equals what the
program prints: the seam holds.

`complete` -- exit 0: `commands: named 11 of 24`, `tables: named 1 of 8`, `profiles: named 0 of 2`,
`complete: named 12 of 34`. Unnamed:

- commands: `version`, `host_adapter list`, `knowledge add`, `knowledge list`, `knowledge set`, `knowledge stale`,
  `journal tickets`, `journal refile`, `collect words`, `collect finding`, `dashboard page`, `dashboard archive`,
  `dashboard show`
- tables: `data/assignments.yaml`, `data/craft-pages.yaml`, `data/dashboard.yaml`, `data/gate-rules.yaml`,
  `data/knowledge-keys.yaml`, `data/rates.yaml`, `data/secret-patterns.yaml`
- profiles: `claude-code`, `codex`

A command counts only in prose outside the generated block, after a backtick, a `$ ` prompt or a path slash and the
program's name. The code critic checked three named and three unnamed items against the page text: none is wrong
in the bad direction (named, though not described); `version` and `journal tickets` stand in code spans without the
program's name and so read as unnamed, the visible direction.

## 3. The dry run on an empty product (success number 6 of the goal)

A sample folder outside the repository with two files. `product-docs.json`:

```json
{"built": false,
 "pages": {"language": "en", "overview": "docs/README.md", "files": ["docs/**/*.md"]},
 "kinds": {"screens": {"from": "role", "list": "docs/screens.md", "line": "^- (.+)$"}},
 "blocks": {}, "texts": {"files": ["docs/**/*.md"]},
 "code": {"roots": ["src/"], "map": []}, "questions": {"overview": null, "scout": null}}
```

`docs/README.md`: an overview whose five parts each say "not built".

S0, nothing built: `python -B forge/tools/product_docs.py inventory --root <sample> --data product-docs.json` -- exit 0:

```text
screens: nothing yet (a role lists it at docs/screens.md: no such file)
not built yet
```

S1, the first card added `docs/screens.md` (`- Orders`) and `docs/orders.md` ("The Orders screen shows the orders
of one day."); `built` still false. The same command -- exit 1:

```text
screens: 1 items, 0 lines not read as items
new: kind::screens holds 1 items, but the product is marked not built: take the mark off
  Orders
```

S2, the mark taken off (`"built": true`): `... complete --root <sample> --data product-docs.json` -- exit 0:

```text
screens: 1 items, 0 lines not read as items
screens: named 1 of 1
complete: named 1 of 1
```

The three states answer as section 10 of the spec says. The tool's code holds the word "factory" 0 times
(`grep -c -i factory forge/tools/product_docs.py`; control on `forge/product-docs.json`: 17 lines).

## 4. What this run does not show

- `blocks --write` and the listing of the live texts in `inventory` are not built (left out at the size stop of the
  spec), so no run of them exists.
- No block has a `page` key yet: a deleted block is not a finding until the pages are on main and the key is added.
- Nothing ran on Windows.

## 5. After main moved: the same pages over main e8c3879c (27.12.2026, about 02:00 UTC)

main took the collect skill (pull request 324); this branch merged it at 1554035a. The pages of pull request 323
(head e5c03363, unchanged) were copied over a scratch tree of 1554035a and the tool was run again:

```
python -B forge/tools/product_docs.py blocks --root <scratch tree> --data <scratch tree>/forge/product-docs.json
new: factory/README.md::commands differs: page has "usage: factory host_adapter list | register --print [--profile <id>] [--name <name>]", source has "usage: factory host_adapter list | register --print [--profile <id>] [--name <name>] [--command <name>]"
blocks: 1 compared, 1 different
exit 1

python -B forge/tools/product_docs.py complete --root <scratch tree> --data <scratch tree>/forge/product-docs.json
commands: named 11 of 25
tables: named 1 of 8
profiles: named 0 of 2
complete: named 12 of 35
exit 0
```

The hand-written block was equal to the program's output one hour earlier (section 2) and is stale now: the collect
skill added the option `--command <name>` to one usage line and the command `collect pack`. This is the case the
tool is for. It also means the two pull requests cannot both land as they are: on a tree that holds this tool and
that page, the CI row `product-docs` is red until the block on the page is rebuilt from the program's output.

On this branch alone (no page) the merged tree gives 25 commands, 8 tables, 2 profiles; six blocks built, none
placed, exit 0.

## 6. After the page was rebuilt: pull request 323 at a54f7f7e (27.12.2026, about 02:30 UTC)

Session A merged main e8c3879c and rebuilt the block from the program's usage output. Its pages at a54f7f7e were
copied over a scratch tree of this branch's head 3f782870 and the tool was run a third time:

```
python -B forge/tools/product_docs.py blocks --root <scratch tree> --data <scratch tree>/forge/product-docs.json
same: factory/README.md commands
blocks: 1 compared, 0 different
exit 0

python -B forge/tools/product_docs.py complete --root <scratch tree> --data <scratch tree>/forge/product-docs.json
commands: named 12 of 25
tables: named 1 of 8
profiles: named 0 of 2
complete: named 13 of 35
exit 0
```

The seam holds again, so the two pull requests can land in either order as they stand now; it holds only until
the program's usage output changes again, and then the CI row says so. Session A's own hand count on the same pages
is 15 of 35 named by name in the pages' text; the tool counts 13 by the pattern of the data file (a backtick, a
prompt or a path slash before the program's name). The two rules differ; which one the count follows is the
Architect's (question 3 in the text of pull request 323).

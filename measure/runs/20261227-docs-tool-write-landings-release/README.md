# The product documentation tool: `blocks --write`, live texts, landings, the release's first page (L-686DJU)

Run by the coordinator of the cloud session 6b3c9fe1 on 27.12.2026 from the repository root, with
`PATH=/root/.forge-venv312/bin:$PATH`. Sections 1 to 4 on e577093c (nodes N3 and N4 merged), section 5 on the head it names.
The tool is `forge/tools/product_docs.py`, the product's data `forge/product-docs.json`. The first run is `../20261227-docs-tool-first-run/`.

## 1. `blocks` and `complete`

`python -B forge/tools/product_docs.py blocks` -- exit 0:

```text
same: factory/README.md commands
same: factory/docs/craft-pages.md craft-pages
same: factory/docs/free-request.md ceilings
same: factory/docs/install.md profiles
same: factory/docs/knowledge.md knowledge-keys
not placed yet: stages (7 lines ready)
blocks: 5 compared, 0 different
```

`python -B forge/tools/product_docs.py complete` -- exit 0:

```text
commands: 25 items, 1 lines not read as items
tables: 8 items, 0 lines not read as items
profiles: 2 items, 0 lines not read as items
commands: named 25 of 25
tables: named 8 of 8
profiles: named 2 of 2
complete: named 35 of 35
```

## 2. `blocks --write` on a stale copy

In a scratch clone of e577093c one line of the block `knowledge-keys` and one of the block `profiles` were changed by hand.

`blocks` -- exit 1:

```text
same: factory/README.md commands
same: factory/docs/craft-pages.md craft-pages
same: factory/docs/free-request.md ceilings
new: factory/docs/install.md::profiles differs: page has "codeks", source has "codex"; door: product_docs.py blocks --write
new: factory/docs/knowledge.md::knowledge-keys differs: page has "| area |  | person |", source has "| areas |  | person |"; door: product_docs.py blocks --write
not placed yet: stages (7 lines ready)
blocks: 5 compared, 2 different
```

`blocks --write` -- exit 0:

```text
same: factory/README.md commands
same: factory/docs/craft-pages.md craft-pages
same: factory/docs/free-request.md ceilings
not placed yet: stages (7 lines ready)
written: factory/docs/install.md profiles
written: factory/docs/knowledge.md knowledge-keys
blocks: 5 compared, 0 different, 2 written
```

`git diff` after it: empty, so no byte outside the two blocks moved.

## 3. `inventory`, its heads without the item lines

```text
commands: 25 items, 1 lines not read as items
tables: 8 items, 0 lines not read as items
profiles: 2 items, 0 lines not read as items
text: factory/README.md: yes, 1 files
text: factory/docs/**/*.md: yes, 8 files
text: factory/START.md: yes, 1 files
text: factory/RULES.md: yes, 1 files
text: factory/craft/*.md: yes, 33 files
text: factory/cmd/**/*.go: yes, 3 files
text: factory/tools/**/*.go: yes, 70 files
text: factory/data/**/*.yaml: yes, 10 files
text: README.md: yes, 1 files
text: visual/README.md: yes, 1 files
text: CLAUDE.md: yes, 1 files
text: .claude/agents/*.md: yes, 5 files
text: forge/BOOT.md: yes, 1 files
text: forge/PRINCIPLES.md: yes, 1 files
text: forge/COORDINATOR.md: yes, 1 files
text: forge/FACTORY.md: yes, 1 files
texts: 139 files
a role reads: the README of the public release repository: its root README.md at the last release tag
a role reads: forge/owner-words.yaml: verbatim words, nobody corrects them
records of forge/worklist.yaml: 100 live of 764, 17 documents, 69 live name none that fits forge/specs/*.md
```

## 4. `changes --since 2026-12-10`

By commit, before node N3 (f152080f): `changes: good 0 of 135 (4f54aab9..refs/remotes/origin/main)`.
By landing, node N3 with the old map: `changes: good 0 of 35`. By landing with the map of node N4 -- exit 0, 48 `miss:` lines, then:

```text
no page owed: factory/craft/ (25 landings): the text of the craft pages: the page describes what the program does with them, and a page added or renamed changes the table, which is mapped
no page owed: factory/data/ (7 landings): gone from the tree by 27.12.2026; code here again needs a map row
no page owed: factory/tools/context/ (2 landings): gone from the tree by 27.12.2026; code here again needs a map row
no page owed: factory/tools/exit_check/ (3 landings): gone from the tree by 27.12.2026; code here again needs a map row
no page owed: factory/tools/local/ (11 landings): a helper of the commands: typed options, refusals, and the reading of package data and given files
no page owed: factory/tools/paths/ (5 landings): a helper of the commands: finds the project folder and places paths in it
no page owed: factory/tools/record/ (6 landings): gone from the tree by 27.12.2026; code here again needs a map row
no page owed: factory/tools/rows/ (15 landings): a helper: reads the free request's data tables, its stages, its briefs and the slots of a brief
no page owed: factory/tools/testpkg/ (5 landings): a helper of the tests: gives a test its own copy of the factory package data
changes: good 0 of 48 (4f54aab9..refs/remotes/origin/main)
```

Zero is the starting state: the pages came with the landing b94ef4f4 of 27.12.2026, which changed no code of the product and so is not counted, and no counted landing before it could edit them.

## 5. `readme`: the first page of a release

On 30b01bea (node N5 and origin/main 949d766d merged). The package was built by
`GOTOOLCHAIN=go1.26.12 python -B forge/tools/factory_build.py package <scratch>/rel/package`; nothing was published and no
release repository was read or written. The notes are those of 1.3.0, taken as a real text of the right form: 1.3.0 itself was
published before this command, with a README written by hand.

`python -B forge/tools/product_docs.py readme --package <scratch>/rel/package --notes forge/specs/20261225-1.3.0-release-notes.md --out <scratch>/rel/README.md`:

```text
written: <scratch>/rel/README.md (version 1.3.0)
exit 0
```

The same command again:

```text
cannot judge: <scratch>/rel/README.md exists; door: name a file that does not exist
exit 2
```

The page has 180 nonblank lines; pandoc finds 13 links in it, and each relative one names a file that is there.
On the same head: `blocks: 5 compared, 0 different`; `complete: named 35 of 35`; `changes: good 0 of 48`; `68 passed` for
`forge/tests/test_product_docs.py`; `go test ./cmd/factory/` ok.

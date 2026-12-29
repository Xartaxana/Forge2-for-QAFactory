# The description of your product

The forge can keep a description of what your product does today. The other pages start at [README.md](README.md).

## What is kept

By rule, the description is one overview with diagrams and a page for each capability, a thing a person can do with the product. Beside them stands one data file, the one the key `docs_data` of `forge/project/project.json` names. It says where the pages are, how to list what the product has, which blocks of a page are generated and which code belongs to which page.

A new project has `"docs_data": null`. The five commands below then print `this project keeps no documentation map (key docs_data is null): not judged, nothing written` and exit 0, so the CI job passes without judging anything. To turn it on, the data file is written and its path is put in that key. By rule the session follows [the product-docs skill](../../.claude/skills/product-docs/SKILL.md).

## Does it update itself?

Mostly no. Programs compare and count; agents write the text, and they do so by rule.

What code does:

- lists what the product has, the way the data file says;
- compares each generated block of a page with its source, and writes it when someone runs `blocks --write`;
- names the landed changes that neither edited a page the data file maps to their code nor said `docs: none` with a reason, and those whose `docs:` line names a page they did not edit (a landing is a merge into `main`, or a commit made on it directly);
- runs the block comparison in CI, as the job `product-docs`, and warns at a push about misses.

What agents do by rule, with no code holding it:

- whoever changes the code edits the page in the same commit, when the page should say something else;
- a critic, where one is owed, reads the page against the change, and a false sentence goes back to be corrected;
- weekly and before a release, scouts read the pages against the code, and a sentence confirmed false is fixed;
- when your word or a decision cancels something, a sweep looks for the texts that still say the old.

Code refuses no push, commit or task because a page was not edited, a `docs:` line is missing or a sentence is false. Finding and fixing a stale sentence rests on the rules above. What goes red is the CI job: for example when a generated block differs from its source, or when the tool cannot judge it. The check before a push leaves this job out.

## How a change reaches a page

By rule, a builder's task on product code carries a `docs:` line, and so does each commit on such code. It reads `docs: <page> -- <what changes>`, or `docs: none -- <why>` when no page needs an edit. `none` is the author's statement: the tool does not judge the reason.

```mermaid
flowchart TD
  change["An agent changes product code"] --> says{"Does it change what a page should say?"}
  says -- "yes" --> edit["It edits the page; the commit says docs: page -- what changes"]
  says -- "no" --> none["The commit says docs: none -- why"]
  edit --> owed{"Is a critic owed for this work?"}
  none --> owed
  owed -- "no" --> push{"At the push: is a miss found?"}
  owed -- "yes" --> critic["The critic reads the pages named by the docs: lines against the whole change"]
  critic --> found{"A false or incomplete sentence, a missing line, or a wrong none?"}
  found -- "yes" --> fix["The work is corrected"]
  fix --> says
  found -- "no" --> push
  push -- "yes" --> warn["A warning is printed; the push goes on"]
  push -- "no" --> ci{"In CI: does the block check pass?"}
  warn --> ci
  ci -- "yes" --> green["The job is green"]
  ci -- "no" --> red["The job is red"]
```

The push warning needs the forge's git hooks to be on and the other push checks to pass. It can also print `docs: not judged: <why>`; a first push to an empty remote did.

## The four procedures

These are rules.

- **A product already built.** The data file is written, code lists the product and scouts read it. The session proposes the list of pages and **you confirm it**; meanwhile only the overview and one sample page go ahead. Builders then write, and a critic checks the sentences against code and runs.
- **A product from its first idea.** The data file says it is not built. After your yes to the goal document, an overview names its parts as `(not built)`. The first merged task that gives a person something to use creates the first capability page.
- **Upkeep.** The page changes with the code, as above. Weekly and before a release, scouts read the pages against the code.
- **A change of the idea.** When your word or a decision cancels something, whoever records it starts a sweep: old and new statements are written in pairs, places that still say the old are listed with a verdict, a critic judges them and a builder fixes them.

## Commands you may run

Each is `python -B forge/tools/product_docs.py <command>`. The outputs below are shortened samples from a scratch project with an invented program that has the commands `add` and `total`.

| Command | What it does | Sample output |
|---|---|---|
| `inventory` | lists each kind of thing the product has, and the texts the data file names | `commands: 2 items, 0 lines not read as items`, then `add` and `total` |
| `blocks` | compares the generated blocks; `--write` rewrites the differing ones | `blocks: 1 compared, 0 different` |
| `complete` | says which items the text of the pages, outside the blocks, names | `commands: named 1 of 2` and `unnamed: total` |
| `changes --since <date or commit>` | counts the landings on mapped code and names the misses | `miss: <commit> add: round the sum: no page edited: docs/adding.md` and `changes: good 2 of 3` |
| `readme` | builds a release's first page from the overview and your notes | `written: <path> (version 1.0)` |

`changes` reads `origin/main` unless you give `--ref`. It exits 0 even when it prints misses, and `complete` exits 0 with items unnamed. `readme` needs `--package`, `--notes`, `--out` and `--version`; the file of `--out` stands beside the package folder and must not exist yet.

`inventory`, `blocks` and `complete` run the listing commands that the data file holds, and the CI job runs them too: put there only what you would run yourself.

## Diagrams of a page

A diagram on a page is text in the Mermaid language, which GitHub shows as a picture. A mistake in that text leaves the
reader without one. `python -B forge/tools/diagrams.py check <page or folder>` draws every such diagram in a browser that
is already on your computer (Edge, Chrome or Chromium) and names the line of each one that cannot be drawn.
`diagrams.py draw <page or folder> --out <folder>` also writes a picture of each.

It needs one library file: `diagrams.py fetch` downloads it once and checks it, or `--library <file>` names a copy you
have. Another version of the library is refused. With no library or no browser it judges nothing and exits 2. It does not
say whether a picture is easy to read, and no hook or CI job runs it.

## What it does not do

- No program judges whether a sentence is true. A mapped page edited with no `docs:` line counts as good for `changes`.
- `changes` judges the code the data file maps to a page. Other code under the listed code folders is printed by folder and not counted.
- The tool writes no sentences of its own about your product, no diagram text and no data file.

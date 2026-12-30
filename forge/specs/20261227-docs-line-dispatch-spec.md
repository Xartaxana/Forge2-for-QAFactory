# Spec: the `docs:` line of a dispatch (L-686DJU, phase 1 of forge/specs/20261226-product-docs-plan.md)

By the Architect's ruling of 27.12.2026 (session 2cf7c849). The case: builder t-11169JHC changed 16 files under `factory/tools/free` and no page
under `factory/docs`; its dispatch had no `docs:` line and no rule file named one. One node, one builder.

other-vendor: skipped -- the built work was read by the other vendor on 29.12.2026 in `forge/specs/reviews/20261229-forge-pages-against-code-other-vendor-review.md`, which opened `dispatch.py` and `product_docs.py` and spoke of the `docs:` line (the Architect's ruling on row F24 of `forge/specs/20261230-retro-sweep-decisions.md`)

## The form (exists, not invented here)

`docs: <page path> -- <what changes on it>` or `docs: none -- <why no page changes>`, the same in the dispatch and in the commit message: what
`forge/tools/product_docs.py` reads (`DOCS`, `NONE`, `miss_of`).

## K1. `forge/tools/dispatch.py new --docs "<text>"`

- `--docs` takes one text like `--siblings` and is refused with a newline like it (`form_problems`). A blank text counts as not given.
- Given, for any role: `header()` prints `docs: <text, stripped>`, once, before `duties:`, and `docs` joins `NAMES`, so `check` knows the name (an
  absent line is no `missing:`; a repeated one is `repeated: docs` as for every name). The stored header holds it, so `dispatch.py header <task>`
  prints it again. No line is printed that says the value has a wrong form.

## K2. The fact line when it is not given

For role `builder` with no `--docs`, `fact_lines` adds at most ONE line, beginning `docs line: ` (never `docs: `: that is the header's own name, and
a pasted fact must not read as the header line). It refuses nothing and changes no exit.

- An owns entry is product code when it is under a `code.roots` entry of `forge/product-docs.json` or is a folder that holds one, and its path does not match `code.except`; the
  pages owed are those of every `code.map` row one of whose `paths` hits the entry. The test of a path is `dispatch.hit`, as `product_docs.changes`
  uses it, with the directory flag set as `mechanism_paths` sets it, so an owned folder counts as well as a file, and a `(new)` path as well.
- No owns entry is product code: no line.
- Otherwise: `docs line: not given -- forge/product-docs.json maps these owns to: <pages, comma-parted, in map order, each once>; no page mapped for: <owns
  entries>; write --docs "<page> -- <what changes on it>" or "none -- <why>"`. The part `maps these owns to` or `no page mapped for` is left out when it is
  empty (each part keeps the sentence readable without the other).
- The data file cannot be read, is not an object, or lacks a key this line reads: `docs line: not judged: <the reason>`; never a traceback, never a
  refusal. This holds for any builder with owns, since without the file nobody knows what product code is.

Read through the tool's own reader: `ratchets.read_json` and `product_docs.need` and `product_docs.rx` (a late import, as `ci` is in `ci_lines`), never a
second parser of the file. `forge/tools/product_docs.py` and `forge/product-docs.json` belong to another session and are not edited.

## K3. The two printed helps

One line in `REQUIREMENTS` (ASCII, under 200 characters): a builder owning product code names `--docs`; absent: a fact line, no refusal. The usage line of
the module's docstring shows `[--docs X]`, and its text says what `new` prints when the flag is absent, in one sentence.

## Tests (forge/tests/test_dispatch_checks.py, strongest first)

test: rows of `FACTS` where they fit its form; the data file is a small one in the test's own tree, never the repository's.
1. Absent, an owned folder and an owned file that two map rows hit, one path without a row: one line names both pages once and the path without a row; exit 0.
2. Data file absent, and one that is not JSON, and one with `code` missing: `docs line: not judged:`, exit 0.
3. Given: `docs: <text>` stands once in the printed header and in `dispatch.py header <task>`; no `docs line:`.
4. No line: owns outside the roots; owns only under `code.except`; role critic.

## Out

No refusal for an absent line (phase 4 of the plan, by a number). No check of the text's form or of the page's name. No change of `check`'s verdict for a
header without the line.

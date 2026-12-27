# Report: t-11179ZSW, the `docs:` line of a dispatch (L-686DJU)

Code commit: 1ccc59a5 on w/t-11179ZSW, not pushed. This report is a second commit, made after the ci.py run below.

## Items

- K1 `--docs`, header line, `NAMES`, newline refusal: DONE (forge/tools/dispatch.py)
- K2 fact line: DONE (forge/tools/dispatch.py: `docs_map`, `product_owns`, `docs_lines`)
- K3 `REQUIREMENTS` line and module docstring: DONE (forge/tools/dispatch.py)
- Tests, the four rows of the spec: DONE (forge/tests/test_dispatch_checks.py)

## dispatch check: clean

1. Claims hold: product_docs.py reads `docs:` by `DOCS`, `NONE`, `miss_of`; `--siblings` is refused with a newline in `form_problems`; `input_kinds` tolerates a namespace with no `input`.
2. fit. Silent edges, none needing a decision:
   - A new name in `NAMES` would make `check` print `missing: docs` for every role; spec K1 settles it (`"docs": None` in `problems`).
   - A matched map row with an empty `pages` list: the entry is listed under `no row for`.
   - A hand header with an empty `docs:` line: `missing: docs`, as for any name.
3. Outside owns: none for the code to work. See Needed from integration.
4. mechanism: forge/tools/dispatch.py (MECHANISM, MECH), commit 1ccc59a5; no other mechanism path.

## Effect claimed, check, unproven

- Effect: a builder dispatch owning product code and lacking `--docs` prints the pages owed.
- Least refuting check: `dispatch.docs_lines` for role builder, owns `factory/tools/free`, on the repo's data file, printed `... maps these owns to: factory/docs/free-request.md; write --docs ...`.
- Unproven: that the Lead acts on the line; no refusal exists.

## Finding (decided by the spec's words, worth a look)

An owns entry `factory` (a parent of the roots) prints no line: it is not "under a `code.roots` entry". The same owns holds product code. `factory/tools` does print.

## Witness, after the last edit

`python -B -m pytest forge/tests/test_dispatch_checks.py forge/tests/test_dispatch_line.py forge/tests/test_dispatch_paths.py -q -p no:cacheprovider`

    ..                                                                       [100%]
    290 passed in 9.55s

Red before the code, `-k docs`: `7 failed, 3 passed, 50 deselected` (the 3 passing rows are the "no line" controls).

`python -B forge/tools/ci.py --local --head HEAD` at 1ccc59a5: exit 0. Tail:

    ok   landing  0.6 s
    ok   rates  0.1 s
    not run here: product-docs (local: false; Actions runs it)
    not built: 0

staticcheck: n/a, no Go code.

## Complexity (crap_ratchet --local --list, limit 20)

`docs_lines` 17, `docs_map` 3, `product_owns` 8, `header` 19, `form_problems` 9, `problems` 13, `fact_lines` 1. `header` is one below the limit. The first form of `docs_lines` scored 24 and was split.

## Volume

Test lines added 31, code lines added 44 (`git diff --numstat origin/main...HEAD`). No test row left out.

## similar / friction

similar: `git grep -n -i 'code\.map|"code", dict|dispatch\.hit' -- forge/tools forge/hooks` -> product_docs.py::changes and the new dispatch.py lines (the control); differs: product_docs.py is the other session's. One shared function would be better, in product_docs.py next to `need`/`rx`: it would return (roots, except, rows) for both `changes` and `docs_map`, and the roots/except test with it.

friction: `dispatch.py new`: not measured: calls and refusals unchanged by design (no refusal added); one more printed line for a builder of product code without `--docs`.

carry: L-686DJU -> none (the dispatch carries no row).

## Needed from integration

forge/COORDINATOR.md, Dispatch form, the first bullet lists the header lines and does not name `docs:`. Suggested text after "`siblings:`, `test:`": `docs:` (optional; `--docs "<page> -- <what changes>"` or `"none -- <why>"`, for a builder owning product code). Rule files are a non-goal here.

forge/tools/retro.py takes its header names from `dispatch.NAMES`, so a `docs:` line now counts as a header line there; no edit needed.

## Deviations, beyond the manifest

Deviations: none. Read beyond given: forge/tools/ratchets.py (`read_json`), forge/tools/retro.py (the `NAMES` reader), forge/tests/test_token_tools.py (`BASE`, its own name tuple), forge/COORDINATOR.md (Dispatch form).

# L-518LOQ -- dispatch checks for the three causes of the 19.12.2026 escalations

Cause: the Architect's answers `forge/specs/reviews/20261219-architect-queue-2.md`, section "The common cause of today's escalations": seven escalations in one day, three classes, each under a standing rule of `forge/COORDINATOR.md` Dispatch form that nobody checked at dispatch. That section says a checklist miss is promoted to a machine layer on its recurrence. The owner gave her go on 19.12.2026. Joins L-105 (CI-only checks in a factory builder's DoD) and L-517LOQ (`words.py check` reads an ignored local build).
Drafted by the Lead below the designer's draft (a `dispatch_skipped` line names why). Every new check only prints facts, except the two refusals named in items 2 and 3.

## Item 1 -- `--changes`: readers of a changed value (class 2)
- `dispatch.py new` takes `--changes <text> [<text> ...]` (extend, like `--given`): each is a value, a name or a text the task changes.
- For each text: a case-insensitive LITERAL search (not a regex) over the files of `READER_ROOTS` less `RECORDS` less `forge/archive/`. Use the same byte reader as `reader_lines` (`read_text`), and skip binary or unreadable files the same way.
- Print one line per text: `changes: <text>: <n> outside owns and given: <names, at most 10, then "and <k> more">`, or `changes: <text>: 0 outside owns and given`. A file counts when it is neither in the owns nor in the given.
- Edges:
  - an empty or whitespace-only text prints `changes: empty text, skipped`;
  - a text shorter than 3 characters after strip prints `changes: <text>: too short to search, name a longer text`;
  - the same text given twice is searched once;
  - regex specials are searched as literal characters;
  - a non-ASCII text folds its case the way Python's `casefold` does. CLAUDE.md warns that grep does not fold Cyrillic case: the row must use a Cyrillic text.
- A builder dispatch with an owned path under `factory/` or `forge/tools/` and no `--changes` prints one line: `changes: none named -- name each changed value, name or text with --changes (COORDINATOR Dispatch form, checklist (3))`. Nothing is refused.
- Rows:
  - a literal found only in a file outside owns;
  - the same file inside owns, which counts 0;
  - the same file named in given, which counts 0;
  - each edge above;
  - the `none named` line, and its absence for a role that is not a builder.

## Item 2 -- `--input` and the battery catalogue (class 3)
- New registry `forge/batteries.json`: `{"<kind>": {"rows": ["<edge>", ...], "cases": "<where it was missed>"}}`. Seed it with exactly these kinds:
  - `generic`:
    - rows: magnitude (empty, one, very large); nesting deeper than expected; encoding (not UTF-8, a BOM, CRLF); empty or absent input; broken input (truncated, wrong type); every limit AT and BEYOND it;
    - cases: W-85, W-86.
  - `os-error-text`:
    - rows: the words of an OS error differ per OS (assert the cause with errors.Is or take the words from the OS); a missing folder; a regular file where a folder is expected; a link in the last component and in a parent; permission denied; the cause kept through each wrap, the file name not doubled;
    - cases: L-462PGG, L-463PGG, t-10557LOQ.
  - `record-file`:
    - rows: absent file; empty file; a key absent; a key null; a value of the wrong type; a very large file; a duplicate key; an unknown extra key; a value out of range;
    - cases: L-485LOQ, L-449PGG F12.
  - `transcript`:
    - rows: a person's record with no origin; an unknown origin kind; harness markers isMeta, isCompactSummary, isSidechain; a null usage; a quoted path with spaces; a string where an object is expected;
    - cases: L-430PKP N1, t-10571LOQ.
  - `money`:
    - rows: an absent token kind is unknown, never zero; a known value EQUAL to a tier edge; an empty correction path; a missing rate; a sum with one part unknown;
    - cases: L-430PKP N3, t-10572LOQ.
  - `cli-args`:
    - rows: quotes; spaces; non-ASCII; an empty argument; a flag given twice;
    - cases: t-9753JGZ.
- `dispatch.py new` takes `--input <kind> [<kind> ...]`. For each kind it prints `battery: <kind>: <row>`, one line per row, then once `battery: each row above is a table row of the test, or named not applicable with why, for every reader of that input in the owns, listed in the first round; a review that finds a missed edge of this kind names the row to add to forge/batteries.json`. This prints for every role, the critic included.
- Edges:
  - an unknown kind is REFUSED and the refusal names the known kinds;
  - an absent or unparsable catalogue prints `battery: catalogue unreadable: <why>`, and nothing is refused;
  - a kind given twice prints once;
  - a kind with an empty `rows` prints `battery: <kind>: no rows`.
- A row in `forge/mechanisms.json` for the new registry, with all seven keys (`size_ratchet.py` refuses it otherwise). The detector is calibration's read of reviews that find a missed input edge.
- Rows: each edge above; a known kind printing all its rows; the catalogue itself parses and every kind has a non-empty `rows` and `cases`.

## Item 3 -- `--unknowns` on a designer dispatch (class 1)
- `dispatch.py new --role designer` needs `--unknowns`. It takes either one or more `<property> | <how to measure>` lines, or `none -- <why>`.
  - Missing: refused, with the line `missing: unknowns`.
  - `none` without `-- <why>`: refused.
- The header prints `unknowns:` with the given text. The designer's printed `duties:` gain one clause: a node that rests on an `unknowns:` property is drafted as its measuring step and stops there until the measurement's file is in given.
- The `check` subcommand on a designer header without `unknowns:` names it missing. No other role needs it.
- Rows:
  - a designer without it is refused;
  - `none` without why is refused;
  - `none -- why` passes;
  - a property line passes and prints;
  - a builder with no `--unknowns` is not refused.

## Item 4 -- CI-only checks in a factory builder's DoD (L-105)
- When a builder's owns hold a path under `factory/`, `new` prints one line per job id `go-crap`, `go-cognitive`, `go-errcheck` and `go-dead` (the last two added 19.12.2026 after defects of t-10571LOQ and t-10572LOQ: both red on CI only, both run locally under python3.12) (read from `forge/ci-jobs.json`) whose command is not in the DoD: `ci-only: <id> \`<command>\` runs on CI only (local false): name it in the DoD`. `universality` is already named by the `ci jobs:` line.
- Edges:
  - an id absent from `forge/ci-jobs.json` prints `ci-only: <id> absent from forge/ci-jobs.json`;
  - a DoD naming the command prints nothing for it;
  - owns outside `factory/` print nothing.
- Rows: each edge.

## Item 5 -- `words.py check` reads tracked files only (L-517LOQ)
- The walk in `forge/tools/words.py` (the `os.walk` over the tops) judges only the files that `git ls-files` lists under that top. An ignored local build such as `factory/bin/linux-amd64/factory` is never read.
- Edges:
  - git unavailable, or the root is not a repository: the old walk runs and one line says `words: git ls-files unavailable, walked the tree`;
  - an untracked but not ignored file is not read either (only tracked files count).
- Rows:
  - an ignored binary in a fixture repository does not turn the check red;
  - a tracked file is still judged;
  - the fallback line.

## Not in this card
- The rule-file text (COORDINATOR Dispatch form): the Lead edits it after accept, within the byte budget.
- The existing `readers:`, `ci jobs:` and header lines stay as they are.

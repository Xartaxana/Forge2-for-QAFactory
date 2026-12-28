# Node N5: dispatch.py, product_docs.py, memory.py, retro.py, snapshot.py read the project's names from keys (L-705ZSB, t-11265ZSB)

designer: this file; fix round by the Lead, 28.12.2026, after the plan review `reviews/20261228-forge-standalone-n5-dispatch-review.md` (fixes 1-15)
Память: диспетчер печатает раздел роли; память без архива; ретро; снимок / dispatch prints the role section; memory find with no archive; retro; snapshot -- ничего по теме (a miss is no proof); the search returned only records on the retro's content (L-459WAS, L-677NCK, L-682YTF), none on these keys
Frame: `forge/specs/20261227-forge-standalone-phase1-frame-spec.md` and its part 2 ("frame"). Its decisions are not reopened.
Unrun: the designer has no shell. Every claim about what a command prints is marked `estimate, not verified`; the rest was read in the carrier.

## 1. Scope and invariants

After N5 the five tools name nothing of this project. Here they print what they print today, except the lines of section 5.

| Invariant of the frame | How it is held here |
| --- | --- |
| I2 same behaviour here | Section 5 names every changed line; section 9 compares the rest |
| I3 value by key, no default that names the product | Every value comes from `project.read`; a fault is exit 2 with the key's name |
| I4 one road | One reader (`project.py`); one place in `dispatch.py` takes the keys (section 3); a check that serves only the product asks one question, "is this path under `product_root`" |
| I7 no lock-out | `form`, `header`, `new --help` and the hooks that import `dispatch.py` read no key |

variety: none -- the factory's package does not change (frame, section 1).
Invariants of `factory/RULES.md`: none touched; no file under `factory/` changes.

| Check altered | Owner served | Class |
| --- | --- | --- |
| `otherwise` of a builder who owns product paths | judgment (the critic of the node) | shape |
| `ci-only`, `docs line`, `changes: none named` (facts, no refusal) | data (code) | presence |
| `carry` where the project keeps no ledgers | data (code) | xref |
| a fault in a key the tool reads | data (code) | shape |

No check gets a stronger role than it has today. Direction of error where a key is `null`: the check is silent and refuses nothing. Where a key is broken: the tool stops, never judges with a guess.

### Contradictions found in the brief, with the answer used

1. "`docs_data` null or absent: nothing judged, exit 0" against "a key absent: exit 2 naming the key". The frame decides (3.1: a missing key is never read as `null`): key `null` -> exit 0; key missing -> exit 2; key sound and its file missing -> as today.
2. "The factory-only checks: `factory/RULES.md` in `given`, `estimate`, the go gates". The code of `dispatch.py` holds no check of `given` for that file and none of an estimate (whole file read; the word `estimate` does not stand in it). Those two are rule lines of `COORDINATOR.md`, which N9 moves. In code there are three product conditions: `otherwise`, `ci-only`, `changes: none named`.
3. "retro.py reads carriers and the old-forge names from keys". `retro.py` holds none of the names (Grep over the file, case-insensitive, pattern `factor|measure|mybooks|ao3|forge[ -]?2|go_checks|FH-|fr:|dev1|forge-repo|carriers`: 0 hits; the same call over `product_docs.py` hits) and has no row in the ties baseline. **`retro.py` does not change.** `snapshot.py` holds one old-forge id in a comment; no code there takes such a name.
4. The row `test_journal_dispatch.py::factory` is not N5's: its one hit is the path of the secret table in `test_accept_scans_the_task_branch_for_secrets`, which tests `secret_scan.py`. N4's draft changes that test, so the row leaves with N4. Nine rows are left to N5.
5. `replay.py` is not in the frame's row, yet N5 breaks it (section 6). The card's owns are widened by that file.

## 2. Constants that name the project, and what replaces them

| Tool, constant or place | Today | Replaced by |
| --- | --- | --- |
| `dispatch.py::DOCS_DATA` | `forge/product-docs.json` | key `docs_data`; the constant goes |
| `dispatch.py::MECHANISM` | holds `factory/RULES.md` | the constant keeps the general entries and gains `forge/project/*.md` (moved rule pages stay mechanism paths); `product_rules` is added when not `null`. The glob `forge/project/*.json` is `size_ratchet.py::MECH`'s, N2 |
| `dispatch.py::READER_ROOTS` | holds `factory/`, `measure/tools/` | the constant keeps `forge/`, `.claude/`, `.github/`, `CLAUDE.md`, `AGENTS.md`; `product_root` and the paths of `code` are added (section 3) |
| `dispatch.py::RECORDS` | four entries | gains `forge/forge-words.yaml`; no key |
| `dispatch.py::CHANGE_PATHS` | `factory/`, `forge/tools/` | constant `forge/tools/`, plus `product_root` |
| `dispatch.py::CI_ONLY` | five Go job ids | a field on the rows of the job list (fork F1); the constant goes |
| `dispatch.py::otherwise_problems` | `related(o, "factory")`, text `factory/RULES.md` | `product_root`, `product_rules` |
| `dispatch.py::ci_only_lines` | `startswith("factory/")` | `product_root` |
| `dispatch.py::code_owns` through `ratchets.ROOTS` | five folders | `project.paths(own["code"], "ratchet")` (N2's function): the same five folders today |
| `dispatch.py::mechanism_paths` through `size_ratchet.MECH` | a constant | `size_ratchet.mech_globs(own["code"])` (N2's function); the printed word stays `MECH` |
| the bridges `__getattr__` N2 leaves in `ratchets.py` and `size_ratchet.py` | give `ROOTS`, `MECH` until N5 | removed here (N2's draft, its fork F1) |
| three calls of `ci.load` on the fixed path | the general list | `ci.jobs(a.root)` (N2's function), so after N8 the project's jobs stay in the `ci jobs:` line |
| `dispatch.py::carry_line`, `carry_problems` | always call `carry.py` | only when `carry_ledgers` is not `null` |
| `dispatch.py::memory_lines` | Russian fixed | key `chat_language` |
| `dispatch.py::REQUIREMENTS`, three lines | `factory/`, `forge/product-docs.json` | fixed general words, no key (texts in section 5) |
| `dispatch.py`, comments and docstrings | `factory builder`, `a factory/ path`, a case path, the module docstring's map file | reworded: "a builder of the product", `docs/RULES.md;`, "the map named by the key `docs_data`"; `a key may be the prefix of its sibling: the word must end there` (`ci_only_lines`); `t-11169JHC changed product code and no page` (`docs_lines`) |
| `product_docs.py`, default of `--data` | `forge/product-docs.json` | key `docs_data` |
| `memory.py` | none | reads `forge_home` in one case (section 4) |
| `snapshot.py::carrier_rows` | opens `forge/carriers.json` | `project.rows(root, "forge/carriers.json")`: the split table's one joiner |
| `snapshot.py`, comment of `GIT_DEADLINE_S` | `B17 (FH-2060)` | `B17` |
| `retro.py` | none | unchanged |

A name with no key in the frame: only the five job ids of `CI_ONLY`; the frame's small choices name the field, but not who writes it (F1).

## 3. dispatch.py

### 3.1 One place that takes the keys

```
KEYS_OF = {"new": (product_root, product_rules, docs_data, code, measure_root, carry_ledgers, chat_language),
           "check": (product_root, product_rules, carry_ledgers),
           "context": (product_root, product_rules, code, measure_root)}
```

- `import project` stands beside `import journal`. The values travel as one dict: `a.project` for the functions that take the namespace, a parameter `own` for the others.
- `new`: `project.read(a.root, ...)` runs beside `form_problems`. A `project.Broken` joins the list `bad`, so one call still names every problem (L-464WAS) and exits 2; `carry_line` is not called then. Nothing is written.
- `check`: `check(text, root, bases=None, own=None)`; `own is None` reads the keys. `Broken`: its text is printed, exit 2, no header line is judged.
- `context`: `Broken`: its text is printed, exit 2. With no `--owns`: as today, before any read.
- `form`, `header`, `new --help`, `caps_line`, `runs_new`, `form_text`, `python_run`, `foreign_write` read nothing: `budget.py`, `dispatch_line.py`, `retro.py` go on with a broken data file.
- `project.read` prints the faults of other keys as one line each before the header. None exists here today (CI row `project` is green).

### 3.2 `mechanism_paths(paths, root, own=None)`

Two callers live outside this node: `journal.py::mechanism_line` and `measure/tools/calibration.py`. They read no key and must not stop. So with `own=None` the function reads `product_rules` and `code` itself, passing `out` that prints nothing; on `Broken` it uses the general `MECHANISM` and `size_ratchet.FORGE_MECH` and adds the tail ` (project keys not read)`, the form of today's ` (size_ratchet.MECH not read)`, which stays for a module that does not load. The call with two arguments stays legal; neither caller changes. `on_mechanism` passes `own`.

### 3.3 Reader roots

`is_reader(name, own)` answers the two callers (`changes_texts`, `reader_lines`):
- `name.startswith(READER_ROOTS)`, or
- `name` equals or lies under `product_root` or a path of `code`; but a name under `measure_root` counts only when a path longer than `measure_root` covers it (here `measure/tools`, `measure/tests`), since runs are data.

Here the result is today's set plus `measure/tests/`: `project.json` has the rows `measure/tools`, `measure/tests` and `measure`, and the last is `measure_root` itself, not a longer path. "Under" is by path parts, so `shop` does not cover `shop2/x`. The first context line keeps its text ("scope: dispatch.py::READER_ROOTS less RECORDS").

### 3.4 Checks that serve only the product

One helper: `on_product(path, own)` is false when `product_root` is `null`, else `related(path, product_root)`.

| Check | Condition | `product_root: null` |
| --- | --- | --- |
| `otherwise` | designer; or builder with an owns path `.` or `on_product` | designers only |
| `ci-only` | builder, an owns path inside the product, rows marked in the job list | no line |
| `changes: none named` | builder, an owns path under `forge/tools/` or the product | `forge/tools/` only |

`otherwise` uses `related` today (a parent folder counts), the other two `startswith` (it does not). Each keeps its reading: for the last two the helper is called with `inside_only=True`: true only for a path that begins with `<product_root>/` after ` (new)` is cut; the folder itself does not count, as today. The refusal text of `otherwise` holds `(<product_rules>, Every choice has an otherwise)`; with `product_rules: null` the bracket and the space before it go.

### 3.5 Carry

- `carry_ledgers` not `null`: as today.
- `null`, `new`: `carry.py` is not run or imported. A builder's line is `carry: skipped -- <--carry-skip, or: this project keeps no carry ledgers>`; with `--card X` it is `carry: X -- skipped: <the same>`. Both pass today's grammar. Another role gets a line only when it gave a flag, as today.
- `null`, `check`: the form of the line is judged; row ids are not looked up.

### 3.6 Docs line

`docs_data: null`: no line, and `product_docs` is not imported. Not `null`: as today, with the key's path in the text. The named file missing or malformed: `docs line: not judged by <path>: <why>`, exit unchanged.

### 3.7 Memory line (frame 3.4)

| `chat_language` | The command | The label |
| --- | --- | --- |
| `ru` | byte for byte as today | byte for byte as today |
| `en` | `find --ru none --en "<term>; <term>"` | `Память: none / <en> -- <found | nothing>` |
| another, e.g. `de` | `find --ru "<term>; <term>" --en "<term>; <term>"`, then ` (--ru takes the terms in the chat language, de)` | `Память: <de> / <en> -- <found | nothing>` |

### 3.8 The printed role section (fork F2, drafted by its option (a))

`role_lines(root, role)` reads `forge/project/ROLES.md` (constant `ROLE_PAGE`) through `section(root, ROLE_PAGE, "## " + role)`; the headings are `## scout`, `## builder`, `## critic`, `## designer`. `prepared` prints the lines right after the header, before the context lines, for every role, with owns or without.

```
role rules: forge/project/ROLES.md, "## builder" -- the project's own rules for this role, a part of the launch text
  - <first line of the section>
  - <next line>
  [cut: 2 more lines, read "## builder" in forge/project/ROLES.md]
```

- Nonblank lines, indented by two spaces, as `section` returns them. So no line of a section can be read as a header line, and `retro.py::HEADER` does not match `role rules:`.
- Cap `ROLE_MAX = 6000`: UTF-8 bytes of the printed section lines with their line ends. Whole lines only; the first line that would pass the cap and all after it are counted in the cut line. A first line over the cap: the head and the cut line alone.
- No file, no heading, or a heading with nothing under it: no line, no refusal.
- A folder at that path, over 1 MiB, or not UTF-8: one line `role rules: not printed: <section's reason>`, exit unchanged.
- The heading stands twice: the first section is printed and its last line is `  (<section's reason>)`.
- The printed lines hold an odd number of fence lines (`FENCE`): a last line `  (a code block stands open here: read "## <role>" in forge/project/ROLES.md)`.
- The stored header (`header <task>`) does not hold the section: it stays the header alone, and the page is there to read.

Here no such page exists before N10, so nothing is printed.

## 4. The other tools

**product_docs.py.** `--data` has the default `None`. When it is not given, `run` reads `docs_data` after `root_of`; `Broken` becomes `ratchets.Refuse` (exit 2). `null`: every command prints `this project keeps no documentation map (key docs_data is null): not judged, nothing written` and exits 0. With `--data F` no key is read. The file named by the key and absent: exit 2 as today.

**memory.py.** Only `find`, and only when neither `--memory` nor `FORGE_MEMORY` names a folder and nothing stands at the default path:
- `forge_home` true: today's refusal, same text, exit 2.
- `forge_home` false: no refresh, no folder made; the registries are searched; under `== conversations` stands `no conversations kept: <path> is absent`; exit 0, a miss included.
- key broken: `refused: <the reader's text>`, exit 2. Faults of other keys go to stderr.
- A file (not a folder) at the default path: refused as today, at home and outside.

`refresh` and `contents` with no folder stay refused: they have nothing else to answer from. In every other case the data file is not opened. `forge_home` is read from `--root`, as the registries are; the default path stays beside the main checkout.

**What N5 needs from N6:** nothing new. `memory.py` calls `words.read_registry`, `words.superseded`, `words.judged_texts` and `worklist.read_store`; N6's draft keeps these calls and joins both word files behind `read_registry`. `registries` shows the reader's own error text, so a fault in `forge-words.yaml` is named by that file. The docstring of `registries` gains the second file.

**snapshot.py.** `carrier_rows(root)` keeps its signature and both outcomes. `import project` stands inside `carrier_rows`: `test_hooks.py::test_pre_compact_writes` copies `snapshot.py` alone. The check that the file is there stays first: `project.rows` raises for an absent table.
- no `forge/carriers.json`: `ABSENT`, same text, whether or not a twin exists;
- `project.Broken`: `forge/carriers.json malformed: <text>`; the text names the twin when the twin is at fault;
- the joined value is not a list: as today.

It reads no key and never stops. `carriers()` is unchanged. `session_start.py` (N4) calls both and needs no edit.

## 5. Every line that differs in this repository

| Where | Difference |
| --- | --- |
| `form`, `new --help` | `- a designer, and a builder owning paths of the product, needs --otherwise ...` (rest as today) |
| the same | `- a builder owning paths of the product or forge/tools/ names changed values by --changes ...` |
| the same | `- a builder owning product code (the map of the key docs_data, code) names --docs; ...` |
| the same | `- a builder needs --test, at least one --owns, and, where the project keeps carry ledgers, --card <id> or --carry-skip "<reason>"` |
| `new --help` | the words of the module docstring about the map file |
| `context:` lines `readers:` and `changes:` | may also name files of `measure/tests/`; `forge/forge-words.yaml` is never named |
| `mechanism:` and the duties clause | a page `forge/project/*.md` counts; `forge/forge-words.yaml` does not |
| `ci-only:` lines | in the order of the job list, not of the constant; the line "`<id>` absent from forge/ci-jobs.json" is gone, since the list itself says which jobs count |
| `snapshot.py --close` on a broken table | the cause after `malformed:` in `project.py`'s words |
| `ci jobs not printed:`, `ci-only not printed:` | the cause in the words of `project.py`, the path relative |
| start print, `carriers checklist:` and `dirty hand files:` on a broken table | the cause after `malformed:` in `project.py`'s words |

No refusal changes. Every requirement line stays ASCII and under 200 characters (guarded by `test_form_prints_the_section_or_the_reason`).

## 6. replay.py

`replay.py::template` builds a scratch repository from `forge/tools`, `forge/board` and `forge/hooks` and runs `dispatch.py new --root <clone>` in it. It copies no data file, so after N5 every `prepare` of a trace would exit 2 and `forge/tests/test_writers_model.py` would fail. Fix in the same card: `template` also copies the folder `forge/project` when the tree under test has it (a tree from before N1 has none, and its own `dispatch.py` asks for none). One added statement. `test_writers_model.py` replays the traces with the real tools and does not change; it guards this line.

## 7. Edges

| Edge | Outcome | Test (section 8) |
| --- | --- | --- |
| Role with no section, no page, empty section | no line, no refusal | T3 |
| Section at the cap, one byte over, first line over, open code block, page not UTF-8 | 3.8 | T3 |
| `docs_data: null` | `new`: no line; `product_docs.py`: said, exit 0 | T5, T9 |
| `docs_data` missing | exit 2, key named | T1, T9 |
| File named by `docs_data` missing | `new`: "not judged by", exit 0; `product_docs.py`: exit 2 | T5, T9 |
| `measure_root: null` | no exception among `code` rows; nothing else judged | T4 |
| No price module | not applicable: no tool of N5 reads `price_module` or `rates` (Grep in `retro.py`, 0 hits); `band.py` is N3's | -- |
| `find` with no archive outside the home | exit 0, registries answered | T7 |
| The same at home; folder named by flag or variable and absent | refused as today | T7 |
| `chat_language` `ru`, `en`, `de` | 3.7 | T6 |
| `product_root: null` | the three product checks silent; designer still asked | T2 |
| `product_root` with a space or Cyrillic, a sibling folder with the same beginning | works; the sibling is no product | T2 |
| `product_rules: null` | no pointer in the text, no path in the mechanism list | T2, T4 |
| `carry_ledgers: null` | 3.5 | T8 |
| Key absent, `null` where not legal, wrong type | exit 2 naming it, nothing written, other problems of the call named too | T1 |
| Fault in a key the tool does not read | one line, the work goes on | T1 |
| Broken data file, commands with no key | `form`, `header`, `--help`, `--data F` work | T1, T9 |
| Direct callers of `mechanism_paths` with no data file | general list and the tail | T4 |
| Twin of the carriers table: rows after the general ones; broken twin; same carrier in both | joined; `malformed:` naming the twin; `malformed:` | T10 |

**Battery `record-file`.** The readers of `project.json` in these owns are `dispatch.py`, `product_docs.py` and `memory.py`, all through `project.read`; the reader's own table is `test_project.py` (N1), which holds every row. Per tool only the distinct outcomes "sound" and "fault in my key" exist, so:

| Battery row | dispatch.py | product_docs.py | memory.py |
| --- | --- | --- | --- |
| absent file | T1 | T9 | T7 |
| a key absent | T1 | T9 | T7 |
| a key null | T2, T4, T5, T8 (legal); T1 `code: null` (not legal) | T9 | T1's reader; `forge_home: null` is the same `Broken` |
| a value of the wrong type | T1 | n/a: same `Broken` as a key absent | T7 `forge_home: "no"` |
| an unknown extra key | T1: printed, goes on | n/a: same branch of `project.read` | n/a: the same |
| empty, very large, duplicate key, out of range, a row an older release allowed | n/a: one `Broken` or one problem line of `load`, tested in `test_project.py` | n/a | n/a |
| a new key through an existing reader | T1 runs over every key of `KEYS_OF["new"]`, so a key added there is covered | T9 | T7 |

For `forge/carriers.json` and its twin through `project.rows`: absent file, broken text and duplicate carrier in T10; the rest in `test_project.py`. `ROLES.md` is a text page, no record file.

**otherwise:** choices this node holds or reads.

| Choice | A case it does not name |
| --- | --- |
| the role (`ROLES`) | refused as today, exit 2; no section is looked for |
| a heading of `ROLES.md` that is no role (`## owner`) | not printed by any dispatch; stays in the page for its reader |
| `chat_language` | any code of two or three letters gets the general form of 3.7 |
| state of the archive folder | absent / a folder / anything else: the last is refused as today |
| the capability words of `code` | a row without `ratchet` gives no crap clause; it still counts as a reader root |
| the mark of a CI row (F1) | a row without the mark is never asked for in a DoD |
| `product_rules` or `product_root` that names a missing path | not judged here; `project.py check` names it |

## 8. Tests

### 8.1 The invented project

General tests take the invented bakery of `test_project.GOOD` through `helpers.data_file(**changes)`, which N2 or N4 writes first (both drafts give the same signature: `{"forge/project/project.json": <text>}`). N5 writes no second one. `test_token_tools.py` gains the dict `BAKERY` of these changes, and `seeded` and `full` put `data_file(**BAKERY)` into their root:

| Key | Value in `BAKERY` (the rest as in `GOOD`: root `bakery`, `bakery/RULES.md`, `bakery/docs.json`, `runs`) |
| --- | --- |
| `code` | `forge/tools`, `forge/hooks` with `ratchet`, `mechanism`; `bakery`, `runs/tools` with `ratchet`; `runs/tests` with `tests`; `runs` with `suppress` |
| `carry_ledgers` | `forge/specs/recon/carry` |
| `chat_language` | `ru` |

**Seam with N4**, which changes `gitted` in the same file: `gitted` writes its data file only where none stands, as it does with the table; both use `bakery/s.yaml`. N5-B's first commit makes this edit in `gitted`: N4 has landed by then.

Fixtures that must lay the file down, or every `new`, `check` and `context` in them exits 2: in `test_token_tools.py` `seeded`, `full`, `repo` and the odd roots of `test_dispatch_new_carry` (through `seeded`); in `test_dispatch_paths.py` `fresh`, `made`, `lines`, `world` (after the commit, so the file is untracked and the reader counts stay), `test_context_no_repository`, `test_duties` and the rows that call `check` on a bare `tmp_path`; in `test_dispatch_checks.py` `tpl` and the four tests that call `dispatch.check`; in `test_dispatch_line.py` `test_new_refusal_and_missing_values_name_both` and the header tests through `seeded`.

### 8.2 Rows, strongest first

T1-T6 and T8 stand in `test_dispatch_checks.py`, T7 in `test_memory.py`, T9 in `test_product_docs.py`, T10 in `test_token_tools.py::test_snapshot`.

- T1. For each key of `KEYS_OF["new"]`: the key removed -> exit 2, the key named, no `prepare` line, and an unknown role of the same call named too. Then: file absent; `code: null`; `product_root: 5`; an unknown extra key -> its line is printed, exit 0. `check` and `context` with `product_root` removed -> exit 2. `form`, `header <task>` and `new --help` with a file of `{` -> as with a sound one.
- T2. `otherwise`, `ci-only`, `changes: none named` over owns in `bakery`, in `bakery2`, in `forge/tools`, with `product_root` as given, `null`, and `пекарня a`; `product_rules: null` leaves no bracket.
- T3. Role section: rows of 3.8, one per outcome but "heading twice", which `section` itself holds, with an open code block in its place, the cap at 6000 and 6001 bytes with a Cyrillic line, so bytes and characters differ.
- T4. Reader roots: files under `runs/tests/`, `runs/tools/`, `runs/x/`, `bakery2/` and `forge/forge-words.yaml` that all name one owned file: the first two are listed, the others not; `measure_root: null` also lists `runs/x/`, since the row `runs` is then an ordinary code row. `mechanism_paths` with two arguments: with a file, and without one (the tail).
- T5. Docs line: today's table with `bakery/docs.json`; a row `docs_data: null` -> no line.
- T6. Memory line for `ru` (the whole line pinned), `en`, `de`.
- T7. `find` with no archive: outside the home, a hit and a miss; at home; `forge_home` missing, `"no"`, file absent; `FORGE_MEMORY` naming an absent folder outside the home; a file at the default path. In each exit-0 row no folder was made.
- T8. `carry_ledgers: null`: no flag, `--card`, `--carry-skip`; `check` with row ids.
- T9. `product_docs.py` without `--data`: key sound, `null` (for `blocks` and `readme`, `--out` not written), missing, its file absent; with `--data` and a broken data file -> works.
- T10. `snapshot.py --close`: twin present (order), twin `{bad`, same carrier in both.
- Regression of section 6: `test_writers_model.py`, unchanged.

### 8.3 What each test file opens, and which rows N5 changes

| File | Real files it opens | Change |
| --- | --- | --- |
| `test_dispatch_checks.py` | `forge/batteries.json` (general) | names -> bakery; job rows get the mark of F1; `test_ci_only_absent_id_and_owns_outside_factory` keeps its second half under the name `test_ci_only_owns_outside_the_product`; T1-T6, T8 |
| `test_dispatch_paths.py` | the evidence skill page and `COORDINATOR.md` (general) | names -> bakery, runs; the fixtures above |
| `test_dispatch_line.py` | the hook and the tools (general) | the data file in one test |
| `test_token_tools.py` (shared with N4) | `forge/carriers.json` in `test_snapshot`, row `real`: a split table | N5's tests: `test_dispatch_new`, `test_dispatch_other`, `test_dispatch_check`, `test_dispatch_new_carry`, `test_dispatch_check_carry_ids`, `test_snapshot`, `test_mechanism_line_lists_the_branch_paths` (the data file, else the tail stands in its pinned text), and the fixtures of 8.1. The row `real` moves to `test_home.py` as `test_carriers_table_prints_every_row`, reads through `project.rows`. The journal tests that run no `dispatch.py new`, the trim, retro and budget-hook tests: not N5's. `gitted`: N4's |
| `test_start_tools.py` (shared with N4) | the real `retro.py` | none: N4's draft takes the old id out of line 2, and `test_snapshot_git_facts_share_one_deadline` stays as it is |
| `test_journal_dispatch.py` (shared with N4) | not N5's | none (section 1, item 4) |
| `test_memory.py` | none: a made-up home, archive and repository | the folder `mybooks` -> `bakery`; T7 |
| `test_product_docs.py` | none: `d.json` in `tmp_path` | T9 |
| `test_home.py` (shared with N4) | its own list | N5 adds two rows: `test_dispatch_reads_this_projects_keys` (the reader roots answer yes for `factory/x`, `measure/tools/x`, `measure/tests/x`, no for `measure/runs/x`; the mechanism list holds `factory/RULES.md`; the five Go jobs are the marked ones), and the moved carriers row |
| `test_retro_destructive.py`, `test_worklist.py` | not N5's | none |
| `test_ratchets_root.py` | runs tools from a foreign folder | none: it names neither `product_docs` nor `dispatch` (Grep) |

A trace is asked for by the frame ("N3 to N8"): the builder runs the changed general files once under an audit hook that logs each open under the repository root, and hands back the list. Expected: the table above and nothing else.

## 9. Before and after

Two copies of one scratch clone, so ids and dates of the data are equal: `git clone -q C:/QAFactory/forge2-repo <scratch>/A` at the base commit, then a byte copy `<scratch>/B`, into which the branch's `forge/ci-jobs.json` is copied (the marks of F1 are data of the root, not of the tool). "Before" is the tool of a worktree at the base, run with `--root A`; "after" is the branch's tool with `--root B`. **`new` is never run without `--root <scratch copy>`; never in the main checkout or in the builder's worktree.** The clone has its own journals, so an issued id is lost with it. Every expectation is `estimate, not verified`.

1. `form`; `new --help`: only the lines of section 5.
2. `new`, seven calls: builder owning `factory/tools/x.go (new)` without `--otherwise`; the same with it; the same with `--docs`; builder owning `forge/tools/dispatch.py` with `--card`; builder with `--carry-skip`; designer; critic with no owns. Compare whole outputs and exits, the root's path replaced by one word. Each call names a path of its own (`x1.go`, `x2.go`, ...): a prepared task holds its path. `--card` takes a card that `carry.py rows --card` answers. The time in the `prepare` line differs. Expected in the calls that own `factory/...`: the five `ci-only:` lines in both outputs.
3. `check` on each header those calls stored.
4. `context --all --owns` with the five tools: only added names under `measure/tests/`, and the `invariants:` lines of a docstring that changed.
5. `product_docs.py changes --since 2026-12-20 --ref main --root A|B`; `blocks` is compared in the CI job.
6. `snapshot.py --close --root A|B`: the carrier lines.
7. `memory.py find --ru "архив" --en "archive"` from both worktrees, one after another: the part `== records` (conversations grow meanwhile).
8. Collected test ids and results of the base and the branch, from their CI runs.

Ties rows that leave (nine): `dispatch.py::factory`, `::measure`, `::go-gates`; `snapshot.py::old-forge`; `test_dispatch_checks.py::factory`, `::go-gates`; `test_dispatch_paths.py::factory`, `::measure`; `test_memory.py::mybooks`. By `ties.py --update`, rerun after main is merged in. The new rows of `test_home.py` name the project legally: it is a project file.

## 10. Readers

From the readers file, each answered; "unchanged" means its calls or its mention stay true.

| Changed | Reader | Answer |
| --- | --- | --- |
| `dispatch.py` | `budget.py` (`form_text`, `runs_new`), `dispatch_line.py` (`ROLES`), `retro.py` (`foreign_write`, `python_run`, `EVIDENCE`, `NAMES`) | unchanged: no key on these roads; the hooks load `project.py` as one more standard-library module |
| | `journal.py` (`related`, `mechanism_paths`), `measure/tools/calibration.py` (`mechanism_paths`) | unchanged: 3.2 |
| | `replay.py` | **changed**: section 6 |
| | `ci.py`, `size_ratchet.py` (comments), `session_start.py` (a text naming `new`), `Journal.tla`, `joint.json` | unchanged |
| | `ci.py`, `forge/ci-jobs.json` | changed by F1 (a) |
| | `mechanisms.json` | unchanged: no new mechanism, no row's file moves |
| | `suppress.json` | by its own tool, only if a marked line moves |
| | `ties.json` | changed: section 9 |
| | `builder.md`, `designer.md`, the other-vendor skill, `CLAUDE.md`, `COORDINATOR.md`, `calibration.md`, `factory/RULES.md` | unchanged: they name commands and `READER_ROOTS`, `RECORDS`, `REQUIREMENTS`, which keep their names; N9 and N10 own the texts |
| | `test_hooks.py` | unchanged: it uses the module only through the hooks |
| `product_docs.py` | the product-docs skill, `COORDINATOR.md`, `calibration.md`, `ci-jobs.json` (`blocks` with no `--data`), `mechanisms.json` | unchanged: here the key gives the same path |
| | `test_home.py`, `test_product_docs.py` | the first passes its data file by hand: unchanged there; the second: T9 |
| `memory.py` | the idea-goal skill, `CLOUD.md`, `session_start.py`, `mechanisms.json`, `test_start_tools.py` | unchanged: the command's form stays |
| | `test_dispatch_checks.py`, `test_memory.py` | changed: T6, T7 |
| `retro.py` | all listed | unchanged: the file does not change |
| `snapshot.py` | `pre_compact.py`, `session_start.py`, `suppress.json`, `mechanisms.json`, `test_hooks.py` | unchanged: same signatures and texts |
| | `test_token_tools.py`, `ties.json`; `test_start_tools.py` | changed as in 8.3; unchanged |

Blind spots, by Grep over `forge/tools`, `forge/hooks`, `forge/board`, `measure`, `.github/workflows` for `dispatch.<name>`, `dispatch.py` and imports of the four modules: 53 lines shown; the readers above, and `measure/runs/20261226-writers-protocol/experiments/`, a finished run that nobody starts again: unchanged. `release.yml` holds no call of `product_docs.py` (Grep, 0 hits; the same call hits `ci-jobs.json`).

## 11. Estimates

Nonblank lines, `estimate, not verified`.

| File | Code added / removed | Test lines added |
| --- | --- | --- |
| `dispatch.py` | 114 / 35 | 95 (T1-T6, T8, fixtures) |
| `ci.py` and five rows of the job list (F1 a); the two bridges | 4 / 9 | 3 |
| `replay.py` | 2 / 0 | 0 |
| `product_docs.py` | 10 / 2 | 14 |
| `memory.py` | 19 / 3 | 22 |
| `snapshot.py` | 3 / 7 | 8 |
| `test_home.py` | -- | 14 |
| Total | 152 / 56 | 156 |

Code measured on the plan critic's build. N5-A: code 32, tests about 50; N5-B: code about 121, tests about 106, plus about 39 lines that only change a name. The builder writes top-down (T1 first) and stops at the branch's code lines; the rows that then fall away, weakest first. N5-A: T10 same carrier in both (held by `test_project.py`), T9 `--data`, T7 `FORGE_MEMORY` naming an absent folder (`test_refusals` holds the branch by `--memory`), T7 file absent. N5-B: T1 `code: null` and `product_root: 5` (the same `Broken` as a removed key), T8 `check`, T3 folder at the path. Lines that only change a name are reported apart and do not count (ruled by the Lead, 28.12.2026: they replace a line and add no row).
`forge_code` has no ceiling (`size_ratchet.py`, 28.12.2026: 23985 nonblank lines, measured only), so no free lines are owed before the launch.

## 12. Cards

Two cards, one after the other: together they pass the 18 edges of one builder header. Both share `test_token_tools.py`, `test_home.py` and `ties.json`.

### Card N5-A: product_docs.py, memory.py, snapshot.py

- After: N13, N4, N6.
- owns: `forge/tools/product_docs.py`, `forge/tools/memory.py`, `forge/tools/snapshot.py`, `forge/tests/test_product_docs.py`, `forge/tests/test_memory.py`, `forge/tests/test_token_tools.py`, `forge/tests/test_home.py`, `forge/baselines/ties.json`
- Do: section 4; the docstring of `product_docs.py` names each key of the data file in one line of its own (the nine top keys and what each holds, as `forge/specs/20261227-product-docs-tool-spec.md` and the code have them): that spec does not ship, and after N10b nothing else would tell a new project the form (ruled by the Lead with N10b's fork F2, 28.12.2026); T7, T9, T10; the row `real` to `test_home.py`; two ties rows (`snapshot.py::old-forge`, `test_memory.py::mybooks`).
- Commits: 1) `snapshot.py` with T10; 2) `product_docs.py` with T9; 3) `memory.py` with T7; 4) ties.
- Each commit: `axis 1: covered` (one reader, one joiner), `tier: builder`.
- DoD: `python -B -m pytest forge/tests/test_memory.py -q`; `python -B -m pytest forge/tests/test_product_docs.py -q`; `python -B -m pytest forge/tests/test_token_tools.py -q -k snapshot`; `python -B -m pytest forge/tests/test_hooks.py -q -k "compact or snapshot"`; `python -B -m pytest forge/tests/test_home.py -q -k carrier`; `python -B forge/tools/ties.py --home`; section 9, items 5-7; the trace of 8.3 for its files.

### Card N5-B: dispatch.py

- After: N5-A, N2 (`ci.jobs`, `project.paths`, `mech_globs`).
- owns: `forge/tools/dispatch.py`, `forge/tools/replay.py`, `forge/tools/ci.py`, `forge/tools/ratchets.py` and `forge/tools/size_ratchet.py` (the bridges only), `forge/ci-jobs.json`, `forge/tests/test_dispatch_checks.py`, `forge/tests/test_dispatch_paths.py`, `forge/tests/test_dispatch_line.py`, `forge/tests/test_token_tools.py`, `forge/tests/test_home.py`, `forge/tests/test_ratchets.py` (the row `local`, for `ci.py::check_fields`), `forge/baselines/ties.json`
- Do: sections 3, 5, 6; F1 and F2 as ruled; T1-T6, T8; seven ties rows.
- Commits: 1) the data file in the fixtures, tools unchanged, tests green; 2) the CI mark (`ci.py`, the five rows, its test); 3) `dispatch.py`, `replay.py` and the removed bridges with T1, T2, T4, T5, T8 and the renamed fixtures (before it a Grep for `ratchets.ROOTS` and `size_ratchet.MECH` shows no other reader); 4) the role section with T3, the memory line with T6; 5) ties.
- Each commit: `axis 1: covered`, `tier: builder`. The Lead's own dispatches use the main checkout's tool, so a half-made branch blocks nobody. `prepared` stands at complexity 20, the limit: it takes the role section inside its present list of lines, with no new branch.
- DoD: `python -B -m pytest forge/tests/test_dispatch_checks.py -q`; `python -B -m pytest forge/tests/test_dispatch_paths.py -q`; `python -B -m pytest forge/tests/test_dispatch_line.py -q`; `python -B -m pytest forge/tests/test_token_tools.py -q -k "dispatch or mechanism or carry or prepare or new or owns or first_issue or odd_files"`; `python -B -m pytest forge/tests/test_home.py -q -k dispatch`; `python -B forge/tools/ci.py check --base origin/main`; `python -B forge/tools/ties.py --home`; section 9, items 1-4; `python -B -m pytest forge/tests/test_writers_model.py -q`; the CI job `tests`; the complexity of each touched function from `python -B forge/tools/crap_ratchet.py --local --list`.

## 13. Forks

- **F1. Who gives a CI row the mark that replaces `CI_ONLY`.** The frame makes it a field on the rows, but `ci.py::check_fields` refuses an unknown field, and N2's draft, which writes `ci.py` and `forge/ci-jobs.json`, does not bring the mark (Grep, `CI_ONLY`: 0 hits). So it has no producer.
  - (a) N5-B adds it after N2 lands: optional field `in_dod`, a JSON boolean, "a builder of the product names this job in the DoD"; one check in `check_fields` in the form of `local`; the refusal text and the module docstring of `ci.py` name `in_dod` too; `true` on `go-crap`, `go-cognitive`, `go-errcheck`, `go-dead`, `go-staticcheck`. **Recommended**: producer and consumer land in one commit.
  - (b) N2 adds the field and the rows; N5-B only reads it and loses those two files. Then N2's draft must carry it.
  - (c) No field: every row with `local: false` and the setup `go`. It asks for more jobs than today (`go-fmt`, `go-vet`, `go-test` and others), so behaviour changes. Not recommended.
- **F2. Form and cap of the role section.** The worker is also told by `CLAUDE.md` to read the page (frame, section 2), so a cut loses nothing for good.
  - (a) The section whole, up to 6,000 bytes in whole lines, then a cut line that names the page. **Recommended.** The product lines in today's role files are 4 in `builder.md`, 3 in `designer.md` and about 6 in `critic.md`; about 2-3 KB for the longest, `estimate, not verified`. Command after N10: `python -B -c "import sys; sys.path.insert(0, 'forge/tools'); import dispatch; print({r: sum(len(x.encode()) + 1 for x in dispatch.section('.', 'forge/project/ROLES.md', '## ' + r)[0]) for r in dispatch.ROLES})"`.
  - (b) 14 lines, as the retry rule. Fewer tokens, but a line count says nothing about size: rule lines here run to 700 bytes.
  - (c) One line that names the page and its heading, no text. Cheapest; but the rule then reaches the role only if it opens the file, which is what the frame wanted to avoid.

Ruled by the Lead, 28.12.2026: F1 (a), F2 (a).

## 14. Small choices closed by the designer

- A broken key is one more entry in `new`'s list of problems, not an earlier stop.
- `REQUIREMENTS` uses fixed words and reads no key: `form` runs inside a hook and must work with a broken file.
- `carry_ledgers: null` prints the reason by itself; a project with no ledgers owes no flag. The requirement line about `--card` names that condition; a given flag is still legal.
- `docs_data: null` with `readme` exits 0, as the frame says for every nullable key, and says "nothing written"; a release that needs the page sees the missing file.
- `contents` and `refresh` without an archive stay refused; the frame opens only `find`.
- The role section is printed for a refused call too, as the context lines are.
- Reader roots come from every `code` row, not only those below `measure_root`: a project whose code lies elsewhere is then read as well.

## 15. Reading trail

- Whole: both frame parts, the readers file, `project.json`, `project.py`, `dispatch.py`, `memory.py`, `snapshot.py`, `ties.json`, `test_home.py`, `test_dispatch_checks.py`, `helpers.py`.
- In part: `product_docs.py` (end; the rest by Grep), `replay.py` (`call` forms, `template`), `test_token_tools.py` (fixtures, dispatch, snapshot, carry), `test_dispatch_paths.py` (fixtures, context, CI lines, form), `test_memory.py` (world, refusals), `test_project.py` (`GOOD`), `journal.py::mechanism_line`.
- By Grep only: `retro.py`, `ci.py`, `ratchets.py`, `size_ratchet.py` constants, N6's draft, `test_start_tools.py`, `test_dispatch_line.py`, `test_journal_dispatch.py`, `test_product_docs.py`, the role files.
- N2's and N4's drafts appeared while this one was written: only their lines on these files, by Grep (the bridges, `jobs`, `mech_globs`, `data_file`, `gitted`).
- Not read: N1's and N13's drafts, `test_worklist.py`, `test_retro_destructive.py`.

similar: a scratch repository built by hand lacks the data file for every tool that will read a key: `replay.py::template` here, and the same template meets N7 (`journal.py` reads `forge_home`); a pinned text of `mechanism_paths` in a test of `journal.py`; `CI_ONLY` is a sibling of every constant whose new home belongs to another node.
friction: the ties rows were counted by file, not by the tool a line tests, so one stood at the wrong node; the readers file names `replay.py` among 24 names without saying that it runs the tool in a repository of its own.

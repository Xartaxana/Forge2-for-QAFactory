# Review: node N5 as built, the dispatch and its neighbours read the project's keys (t-11341ZSB)

Reviewed: `7d3bb9c34..f5cb52d9a`, branch `w/t-11334ZSB`, against `forge/specs/20261228-forge-standalone-n5-dispatch-spec.md` and card C's brief.

**N5 build: blocker -- cards A and B hold as drafted; in card C a fault in what the project's module gives back, prints or changes is not one line: it refuses the dispatch, crashes it, or alters the stored owns. One patch, tried here, closes it.**
failure_class: capability
blocking: 1 (finding 1); fix before merge: 2, 3, 4

## Findings

1. **`forge/tools/dispatch.py:615-628`, `project_words`. Blocks.** The brief: any fault of the module is one line and `new` goes on. Only a raised `Exception` or `SystemExit` and a return that is no text are caught. Run in my clone with an invented module:

   | The module | What `new` does now |
   | --- | --- |
   | `duty` returns `"; X\nrole: critic"` | `repeated: role`, exit 1, nothing issued: a project's word refuses a dispatch |
   | `duty` returns text with a line break | exit 0, the header is broken in two lines and stored so |
   | `duty` returns a lone surrogate | traceback, exit 1, no header shown |
   | it prints, at load or in a call | its text stands above `task:`; a printed `role: ...` becomes the first line of the launch text |
   | `duty` appends to the `rels` it was given | the journal's `prepare` line holds the added path as owned |
   | `facts` returns a text | one line per character, no fault named |

   The shipped `dispatch_go.py` does none of this; the road is there for every other project.

2. **`dispatch.py:1194`, called under the journal lock. Fix before merge.** A module that hangs holds the lock: a second session's `new` ended after 10 s with `journal busy ... nothing written`. The context lines are built before the lock for this reason. With the patch the second session is served in 0.6 s and only the caller waits. I ask for no time limit: the caller sees the hang and stops it.

3. **`dispatch.py:1007-1008`, `ci_only_lines`. Fix before merge.** A row `{"in_dod": true}` with no `local` prints `runs on CI only (local false)`, which is false; the same job also stands in the `ci jobs:` line. The patch leaves such a row to that line.

4. **`forge/tests/test_memory.py:320`, two guards of `kept_nowhere` have no row. Fix before merge.** The mutant that drops both `a.cmd != "find"` and `FORGE_MEMORY` survives. Without the first, `contents` outside the home answers with an empty table instead of the refusal section 4 orders; without the second, a mistyped `FORGE_MEMORY` is passed over in silence. Both rows are owed and cost 5 added lines. (Section 11 lets the variable's row fall because `--memory` holds "the branch"; it does not hold this one.)

### Replacement: one patch for 1 to 4

Also as a file, `git apply` accepts it on f5cb52d9a: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11341ZSB-1/fix.patch`.

`forge/tools/dispatch.py`, in place of `project_words` up to its `except`:

```python
def one_line(text):
    """A text of the project's module that may stand in a printed line; no text, a line break or a lone surrogate raises."""
    ("" + text).encode()
    if text and text.splitlines() != [text]:
        raise ValueError("a line break in %r" % text)
    return text


def project_words(a, dod, rels):
    """(duty text, fact lines) of the project's own module (key dispatch_module), loaded from --root; no module: nothing.
    It is code of that tree and runs with the caller's rights. A fault of it, at load, in a call or in what it gives back, is one
    line and `new` goes on as with none: a project's words never refuse a dispatch. What it prints goes to stderr, no launch text."""
    rel = a.project["dispatch_module"]
    if rel is None:
        return "", []
    try:
        with contextlib.redirect_stdout(sys.stderr):
            mod = hook(os.path.join(a.root, rel), "forge_project_dispatch")
            # copies: the journal line keeps the owns as given, whatever the module does to its list
            duty, facts = mod.duty(a.role, a.root, list(rels), on_cloud()), mod.facts(a.role, a.root, dod, list(rels))
        return one_line(duty), [one_line(x) for x in [] + facts]  # `[] +`: a bare text is a fault, not a line per character
```

`new`, after `ctx = context_of(a, bases)`:

```python
    if a.dod and not TICKS.search(a.dod):
        a.dod = "`%s`" % a.dod
    a.dod = with_ci_run(a, a.dod)
    a.module_duty, said = project_words(a, a.dod, owns_forms(a, "", bases)[0])  # before the lock: a module that hangs holds no other session
```

`prepared` takes a last parameter `said`, given by its one call in `new`; its six lines from `dod = a.dod` to `a.module_duty, said = ...` become `dod, (rels, shown) = a.dod, owns_forms(a, task, bases)`.

`ci_only_lines`, last line:

```python
            for r in rows if r.get("in_dod") and not ci.runs_locally(r) and not named(r)]  # a local one stands in the `ci jobs:` line
```

`test_dispatch_checks.py::test_the_projects_module`, three rows:

```python
    (module(duty="return '; OVEN\\nrole: critic'"), "ValueError"), (module(facts="return 'oven'"), "TypeError"),
    (module('print("role: critic"); a[2].append("x"); return ""', "return []"), ""),
```

`test_ci_only_owns_outside_the_product`: the list gains `dict(JOBS[2], local=True)`; the assert becomes `out.count("ci-only: ") == 1 and "ci-only: oven-cognitive" in out`.

`test_memory.py::test_no_archive`: the rows `({"forge_home": False}, "env", FIND, 2, "memory folder")` and `({"forge_home": False}, None, ["contents"], 2, "memory folder")`; the parameter `monkeypatch`; and `if there == "env": monkeypatch.setenv("FORGE_MEMORY", str(world.mem / "gone"))`.

Tried: the four changed dispatch rows are red on the reviewed `dispatch.py`; with the patch 429 tests of the five files pass; every row of the table in finding 1 ends in exit 0 with one named fault or, for print and `append`, no trace in the launch text; `prepared` falls from complexity 20 to 18, `new` rises to 15; `lint`, `clone`, `size`, `suppress` are ok.

## Edges

- **Cards against the draft:** nothing missing, nothing added. `retro.py` is unchanged as ruled; both bridges are gone, and a search for `ratchets.ROOTS` and `size_ratchet.MECH` finds only texts (control: `mechanism_paths` finds its two outside callers).
- **Base and head, 17 calls and 8 `check`s on two copies of one clone.** Differing lines, all owed: four requirement lines (`form`, `new --help`); the order of the `ci-only:` lines, six in both; the Go duty after the cloud words; `readers:` counts that gain `measure/tests/`. `context --all` over the five tools, designer, critic, scout, an unknown role and every stored header: no difference.
- **A broken key per command, null per nullable key:** the rows of T1 to T9 run each and pass; `code: null` is refused.
- **`is_reader`:** `bakery2/x`, `runs/r1/a`, `app/runs/r1/a` no; `bakery`, `runs/tools/a`, `app/runs2/a` yes. Runs kept under `forge/` count as readers, as 3.3 says.
- **`on_product`:** the folder, a parent and `.` count for `otherwise` only; `bakery2/x` never; null: never.
- **Role section:** absent, twice, a first line over the cap, CR, BOM, a folder, over 1 MiB: as 3.8. A Cyrillic line at the cut stays whole (5997 bytes printed). `role: critic` and a line after U+2028 stay indented, and `parse` reads no header line from them. A closed ```` ```` ```` block around a ```` ``` ```` line gets the "stands open" remark: harmless, the draft counts fences by parity.
- **Memory line:** `ru`, `en`, `de` as 3.7.
- **Module:** finding 1. `sys.path` changed: no effect seen. `dispatch.py` imported a second time: 16 ms, one more `sys.path` entry, one shared `journal`, its own loader cache; nothing is written twice. A module that writes the journal was not run; with the patch the journal is read after it.
- **Loaded from `--root`:** `new --root X` runs X's Python with the caller's rights, a branch nobody has reviewed included; before, `new` only read data there. The key comes from the same tree, so I propose no change, only the sentence in the docstring. A checkout from before this node is refused: `key dispatch_module: missing`, exit 2.
- **Left as it is:** `KeyboardInterrupt`, another `BaseException` and an exception whose own `repr` raises still end `new`; with the patch no lock is held then.
- **`journal.py`, `calibration.py`:** two arguments work with a sound file and, with none, print the tail.
- **memory, snapshot, product_docs, base against head:** `== records` for `архив`/`archive` equal (14 lines, my own empty folder); carrier lines equal (6); `changes` equal but for one line naming the new key. No carriers table: `ABSENT`. An old memory index: `refresh` is untouched by this diff.
- **Unwritten rows:** `contents` and `FORGE_MEMORY` owed (finding 4). The trace of 8.3 is owed as evidence, not as a row; I ran it on six test files whole and on the snapshot, dispatch and mechanism rows of `test_token_tools.py`. Beside code they open `batteries.json`, `COORDINATOR.md`, the evidence page, `limits.json`, `.gitignore`: general files only.
- **Volume:** 368 test lines added against 314 of code (`git diff --numstat`); 84 old test lines were replaced, so the growth is 284. Within the limit under the Lead's ruling, over it by the plain count. The patch adds 9 test lines and 23 of code.
- **Seam with N3** (939f8f7d5): two text conflicts, no conflict of meaning. `ties.json`: keep only the rows both sides hold; `test_home.py`: keep both blocks. So merged: `ties.py --home` 0, 119 passed, only the 15 known errors.
- **Seam with N8:** the row of `dispatch_go.py` stands rightly in `forge/mechanisms.json` today, beside `carry.py` and `go_checks.py`. N8's script moves it to the twin, since `project_files` holds the path; `in_dod` travels with its row. N8's "five Go rows" are six now.

## Verdict lines

- Q1 fit to the spec: finding 1.
- Q2 silent decisions: findings 2, 3.
- Q3 seams: fit.
- Q4 class completeness: surface "what a project's module can do to its caller"; walked load, call, return, print, arguments, time, encoding. Twins of the loader: `caps_line`, `on_cloud` and `foreign_write` load the forge's own hooks, `band.py` (N3) a price module; none joins its text to a header.
- class completeness: axis 1 walked; axes 2 and on: none -- the defect is one function.
- Q5 tests: finding 4. Expected values trace to the draft or a named record; one duplicate looked for, none found.
- Q6 DUPLICATION AND CONSISTENCY: none found: searched `spec_from_file_location`, `ci.load`, `carriers.json`, `product-docs.json`; one loader, one job list, one joiner.
- Q7 CODE QUALITY: none found: highest complexity 20 (`prepared`), at the limit.
- Q8 hygiene: fit. Q9: `ties.json` loses nine rows; nothing is raised.
- Q10 architecture: I2, I3, I4, I7 hold; VARIETY: finding 1, a project's odd word stops a dispatch.
- Q11: none.
- Q12 one road: fit; the Go words reach a dispatch through one nullable key.
- factory node: n/a, no file under `factory/`.
- otherwise: a module answer that is no line -> finding 1; an `in_dod` row that runs locally -> finding 3; a heading `## builder rules` -> no line; `chat_language` `de` -> the general form.
- kept exclusions: none.
- replacement texts: 1 to 4 re-read; not re-read: none.

## Probes (`mutate_once.py`, own clone, control green each time)

1. `memory.py`, `kept_nowhere` without `find` and `FORGE_MEMORY`; `test_no_archive`: **survived** (finding 4).
2. `dispatch.py`, `is_reader` without the exception for runs; `test_reader_roots_come_from_the_keys`: killed.
3. `dispatch.py`, the cap counted in characters; `test_role_section_follows_the_header`: killed.

## Trail

Commands on f5cb52d9a: `test_dispatch_checks`, `_paths`, `_line`, `_go`, `test_memory`, `test_product_docs`, `test_project`: 570 passed. `test_token_tools.py` with the card's filter and `snapshot`: 104 passed. `test_writers_model`, `test_home`, `test_ratchets`, filtered: 171 passed, 1 skipped. `test_hooks -k "compact or snapshot"`: 12 passed. `ties.py --home` 0; `ci.py check` ok; `project.py check` green, 24 keys. Not run: `blocks`, `vulture`, the CI run (none was named).
Read whole: the draft, its review, the diff, `project.py`, `dispatch_go.py`. In part: `dispatch.py`, `ci.py`, N8's draft (2.1, 2.2). By search only: `retro.py`, `journal.py`, N7's draft.
Scratch: `scratchpad/t-11341ZSB-1` (`scr/cmp.py`, `mod.py`, `unit.py`, `fix.py`). The reviewed worktree is clean.

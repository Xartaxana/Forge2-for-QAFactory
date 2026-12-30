# Review: N2, the ratchets and ci.py read the project's rows (t-11266ZSB)

N2 draft at b3eb4091d: blocker -- the design holds (every file list and basis came out equal on a build of section 4), but its text as written makes a CI job red, breaks `size_ratchet.py` on a name clash, passes a wrong budget number, and orders more tests than the branch carries.
failure_class: spec. All fixes are texts below; no fork is reopened.

Build: `scratchpad/t-11266ZSB-1/rB` (section 4 whole), compared with `repo` at b3eb4091d.

## Findings

**1. Blocks. The bridge turns the `vulture` job red** (4.2, 4.4, 13). Built as written, `vulture_ratchet.py` exits 1: `new: forge/tools/ratchets.py::function::__getattr__`. vulture skips special names for methods and variables, not for module-level functions. The job is `local: false`, so only CI shows it. In 4.2 replace the block by:

```python
def _late(name):  # dispatch.py reads ROOTS until node N5 gives it the key; this repository's own rows, as the constant was
    if name == "ROOTS":
        return tuple(project.paths(settings(ROOT, ("code",), str)["code"], "ratchet"))
    raise AttributeError(name)


__getattr__ = _late  # a variable: vulture skips a special name there, not on a module-level def
```

4.4, last bullet: "Bridge `_late` and `__getattr__ = _late` for `MECH`, as in 4.2". Section 13: strike "vulture skips names of the form `__x__`, so the bridges add no finding". Built: vulture, lint, clone 0.

**2. Blocks. `KEYS` is already taken in `size_ratchet.py`** (4.4): `ROWS, KEYS = "forge/mechanisms.json", ("protects", ...)`, read by `gaps` and `owed`; section 3 keeps that line. Whichever stands second breaks the other. Name the new one `DATA_KEYS = ("code", "counted_rows")` and use it in `rows_at` and `run`; `KEYS` stays the six answers. `rows_at` also prints the commit twice on a broken base (`4486d041cd18: 4486d041cd18:forge/project/...`). Replace it by:

```python
def rows_at(root, rev, out=str):
    """The project's rows at rev; the working tree's, said through out, when rev holds none that can be read."""
    try:
        found, why = project.read(root, DATA_KEYS, rev, str), "%s holds no %s" % (rev[:12], project.REL)
    except project.Broken as exc:
        found, why = None, str(exc)
    if found is None:
        out("%s; the rows of the working tree are taken" % why)
    return found or ratchets.settings(root, DATA_KEYS, str)
```

**3. Blocks. A budget row with a Go word passes silently** (4.4, `resolved`). `{"uses": "go", "ceiling": 1}` over a 3-line Go file prints `absent: 0`, exit 0: every word is given `.py`. A word with no path also prints `absent: 0` with no `not judged:` line, since `WORDS` lacks it. Replace the sentence that begins "After `check_rows`, `resolved(rows, code)`" up to its first colon by the block, and add: "The `not judged:` line of `run` is printed after `check_rows` and covers `WORDS` and the words of the budget rows."

```python
def resolved(rows, code):
    """The rows; one with `uses` gets the globs of its word's paths: Go files for a Go word, Python files for any other."""
    out = {}
    for key, row in rows.items():
        if isinstance(row, dict) and "uses" in row:
            suffix = ".go" if row["uses"] in ("go", "mutate-go", "suppress-go") else ".py"
            row = dict(row, paths=ratchets.suffixed(project.paths(code, row["uses"]), suffix))
        out[key] = row
    return out
```

Built: `value 3 > ceiling 1`, exit 1; `forge-lines` still equals the four literal globs.

**4. Blocks. `test_coverage_child_in_a_subfolder` goes red on CI only** (section 6, `test_ratchets.py`). It uses `put`, not `world`, and calls `run_coverage` -> `write_rc`, which now needs the data file: `Refuse forge/project/project.json: absent` (run). Here it is skipped (no coverage). Add to the row: "`test_coverage_child_in_a_subfolder`, which does not use `world`, puts `data_file()` too".

**5. Blocks. The test table does not fit, and K repeats a battery** (5, 6, 9). My build has about 199 nonblank code lines (A 78, B 121), not 215. The plan has about 210 test lines: 120 new, about 90 in place (25 renamed lines in A's two files, 40 in `test_budgets.py`, both counted with the `names` patterns, plus fixtures). The branch adds none yet. K repeats `test_project.py::test_load_battery` for five tools, while the frame (part 2, Battery) puts the whole battery on the one reader. Replace K by:

"- test K: tool (crap, lint, clone, suppress, vulture) by three faults: no file and `code: null`, exit 2 with the cause; an unknown extra key, exit 0 with one line; plus `product_root` missing for suppress. `importorskip` for vulture. The other rows of the battery stand in `test_project.py::test_load_battery`."

In the battery table of section 5: "absent file; key null; unknown extra key: K. Every other row: `test_project.py::test_load_battery`, one reader." In U: "K's three faults, and `counted_rows: null`, for `size_ratchet`". Then cut, weakest first: T's `crap.tests_command gives the same words` (section 7 compares it), U's "`uses` beside `paths`", N's bracket. Add to section 9: "Both cards are one branch; its volume is counted at the end of B."

**6. Blocks. Three expected values are wrong** (section 6).
- U, "a base with no data file says so and owes nothing new": `forge/project/*.json` makes the data file an item, so the run is red with `new: mechanism::forge/project/project.json` (run). Write: "a base with no data file says so, and the data file's own row is the only one owed".
- `test_budgets.py`, `test_go_packages`: `other_test.go` stands in no `go` folder, so the figure is `tests: 2 lines, product: 3 lines (ratio 0.67)`, not 3 and 1.00 (run). Add it to the row.
- `def basis(mod)`: `test_list_rules` has a parameter `basis` that hides it, 11 rows fail with `'dict' object is not callable` (run). Name it `basis_of`.

**7. Blocks. Three `-k` filters of the DoD** (section 9).
- A, `test_ratchets.py`: misses `test_complexity`, 11 rows card A breaks. Write `-k "crap or list_rules or driver or clone or lint or unreadable or clean or coverage or complexity"`.
- A, `test_home.py -k "root or board"`: selects 15 rows of `..._naming_both_roots`, all errors on this machine. Write `-k "roots_hold or code_root_lists"`.
- B, `test_hooks.py -k origin_main_as_base`: misses two of the three tests that call `_push68`. Write `-k pre_push_ci` (4 passed with `project.py` copied, 4 failed without).

**8. Fix before merge. A `ratchet` row that names a file, beside folder rows** (4.3, 5). `write_rc` keeps folders only, so that file is `not measured`, exit 3, red on Actions for ever (by reading; no coverage here). In `write_rc`:

```python
    folders = dict.fromkeys(r if os.path.isdir(os.path.join(root, r)) else os.path.dirname(r) or "." for r in SPEC.roots
                            if os.path.exists(os.path.join(root, r)))  # coverage takes folders, so a file's row gives its folder
    roots = "".join("    %s\n" % f for f in folders)
```

Built: today's rc file is unchanged.

**9. Fix before merge, texts.**
- Section 6, `test_ci_real_feed`: moved in A it still calls `ci.load`; add "B turns it to `ci.jobs()`".
- F1's claim: `mechanism:` lines do change for `forge/project` and `forge/project/project.json` (none -> MECH). Nothing else tracked changes.
- `ci.py`, comment at `BASE_DOOR`, "imports the standard library alone": add "(and `project.py`, late)".

## Verdict lines

- file lists, seven tools: fit -- `diff` empty for lint, clone, crap, vulture, suppress; size `read:` equal but for two specs another session committed between the runs; items +1, `forge/project/project.json`; lint has 119.
- basis of crap, vulture, suppress (and lint, clone): fit -- equal, byte for byte.
- key absent, null, wrong type, unreadable: fit -- six tools by eight faults, exit 2 with the cause; `counted_rows` null stops size only, `product_root` missing stops suppress only.
- no row of a capability: fit_with_fixes -- `not judged:`, exit 0; `{tests}` 3 (finding 3 for budget words).
- token: fit -- `"a b"`, `"a'b&c"` quoted, `$` refused; a broken key gives 2, `--local` 0.
- bridge: fit_with_fixes -- `ROOTS` equal; `MECH` compared over 11,876 paths (findings 1, 9).
- `project.rows`, null: fit -- six tables refuse; no caller outside tests today.
- commits stay green: fit_with_fixes -- findings 4, 6, 7. With A alone `test_universality`, `test_ties`, `test_project`, `test_dispatch_paths`, `test_dispatch_checks`, `test_log_signature` pass.
- owns: fit -- every file of 4 and 6 is in a card.
- tests can fail (Q5): fit_with_fixes -- findings 5, 6.
- general tests that open real files: fit_with_fixes -- finding 4; the rest as listed.
- ties: fit -- the 13 rows exist; the build makes the 8 of the tools stale and adds none; the 5 of tests by reading.
- estimates: fit_with_fixes -- finding 5.
- requirements and silent points (Q1, Q2): fit_with_fixes -- finding 3 let an unknown pass.
- seams (Q3): fit -- `Spec` arguments have defaults; `universality` and `ties` untouched.
- duplication (Q6): fit -- none found: grepped `project.read|rows|load` and `ROOTS|MECH|EXTRA|GO_ROOTS|PRODUCT`; one reader, one path from rows to lists (axis 1).
- code quality (Q7): fit -- highest complexity 18 (`check_rows`), limit 20; clone green.
- one road (Q12): fit -- the F1 bridge has its end, N5; no new exclusion.
- frame invariants, VARIETY (Q10): fit_with_fixes -- finding 3.
- otherwise: fit_with_fixes -- tried: a Go word in a budget row (3), a file as a `ratchet` row (8), a broken base (said), a twin deleted (red in all three checks), a general CI row fed by a project row (2).

class completeness: axis 1 walked; neighbours of finding 1: both bridges; of 4: every test that calls `write_rc`; of 7: every filter.

## Spot-checks

- Readers: grep `ratchets\.ROOTS|size_ratchet\.MECH|ci\.load|figure\(` over `forge`, `measure`, `.claude`, `.github`: `dispatch.py`, `test_calibration`, `test_budgets`, `test_home`, `test_ratchets`, all in section 10 or 6. Positive control: the search finds `dispatch.py`'s own lines.
- `_push68` is the only fixture that copies the real `ci.py`.
- pytest on a missing folder: exit 4. N8's raise line is not needed: confirmed.
- Not run: anything under coverage, Linux rows, `dispatch.py new` with a broken key, `ties.py --update`.
- `test_budgets.py`: 125 s with A, 310 s with A and B under other load; the builder times it.
- Also red on b3eb4091d, not the draft's: `test_dispatch_line.py::test_header_is_stored_and_reprinted`.

probe: none -- plan gate, no code of the node.
replacement texts: 1, 2, 3, 6, 7, 8 re-read; code of 1, 2, 3, 8 built and run (inputs: today's tree, no data file at the base, a broken base, a Go word, a word with no row, a file row); 4, 5, 9 re-read, not run; not re-read: none.

## Trail

Read whole: the draft, `project.py`, `project.json`, the eight tools, `ties.py`, `TESTING.md`, `test_ratchets`, `test_quality_ratchets`, `test_budgets`, `test_home`; in part: the frame (section 7; part 2 by grep), N13, readers file, `test_project`, `test_hooks`, `dispatch.py`.
Run in the scratch folder: `sec7.sh` before and after, `cmp.py` (bridge), `edge.py`, `edge2.py`, `edge3.py`, `e4.py`, `tests_patch.py` (section 6's changes to three test files), then pytest on them: `test_ratchets` 235 passed, 11 failed (finding 6); `test_quality_ratchets` 9 passed; `test_budgets` 78 passed, 4 failed (the known red, finding 6, "file null" and `test_code_root_lists`, both planned).

# Critic, round 2: the fixes F1 to F4 of the `docs:` line of a dispatch (t-11185ZSW, L-686DJU)

Read: `git show 406f56a6` for the three files, against forge/specs/reviews/20261227-docs-line-dispatch-critic.md. No blocker; three small fixes, none blocking.

- forge/tools/dispatch.py: fit_with_fixes -- F1, F3, F4 behave as asked on every input tried; one docstring clause names the wrong thing (R3)
- forge/tests/test_dispatch_checks.py: fit_with_fixes -- the F1 row kills; F3 and the name boundary F1 opened are checked by no row (R1, R2)
- forge/specs/20261227-docs-line-dispatch-spec.md: fit -- K2 says what the code does, no sentence contradicts another
- F1: closed -- a folder that holds a root prints the line
- F2: closed, with R3
- F3: closed -- 39 of 39 bad data files give one line that begins `docs line: not judged: forge/product-docs.json: `
- F4: closed -- the new words stand in the code, spec K2 (twice) and `OWED`; the old words stand only in the round 1 verdict
- Tests (Q5): fit_with_fixes -- 2 of 3 mutants survived (R1, R2); no duplicate row; no file or world added
- Fit to the spec (Q1): fit -- E1, E2, E3 below
- Silent points (Q2): fit -- `except` is tested on the folder's own path; a folder it matches is silent, as every file under it is for `product_docs.py changes` with the real pattern
- Seams (Q3): fit -- only `docs_map`, `product_owns`, one text of `docs_lines` and the docstring change
- Class completeness (Q4): fit -- see below
- DUPLICATION AND CONSISTENCY (Q6): none found beyond F5, now L-702ZSW (a non-goal here); the record exists in forge/worklist.yaml with its executor
- CODE QUALITY (Q7): fit -- `product_owns` 11, `docs_map` 3, `docs_lines` 17; no dead branch
- Hygiene (Q8): fit -- no CR in `dispatch.py`; `git show --check` prints no fault
- Ratchets (Q9): fit -- no baseline row in the diff
- Architecture (Q10): fit -- no new reader, writer or form; no AR-n named or found touched
- VARIETY (Q10): fit -- an unreadable or misshapen file is one said line, nothing stops
- Judgment in code (Q11): fit -- path joins only
- One road (Q12): fit -- no project or language name in the code
- otherwise: fit -- cases tried: a folder equal to a root, holding one, under one, only beginning its name, matching `except`; a root with no closing slash; no roots; a data file of an unforeseen shape
- Factory node (`project differs:`, `free agent:`): n/a -- a forge tool, no package file

class completeness: surface of F1 is the relation of an owned path to a root; all five relations walked (E1). Surface of F3 is the refusal text; all five `need` calls, `rx` and `read_json` walked (E3).

## Findings

**R1. fix, not blocking. `forge/tests/test_dispatch_checks.py:198`: no row checks F3.**
With `need(..., "code", dict, "top")` and `at = "code"` back in place, the table is green (probe 2), so the wording F3 repaired can return unseen. Replace the line, no line added:

```python
    *[(d, "builder", ("factory/own.go",), [], 0, "docs line: not judged: forge/product-docs.json: ") for d in (None, "{", {})],
```

**R2. fix, not blocking. `forge/tests/test_dispatch_checks.py:200`: no row checks the boundary that F1 opened.**
Before F1 a folder whose name only begins a root's name could not match. Now the added `/` in `product_owns` alone prevents it: without it, owns `factory/tool` beside root `factory/tools/` would print a false line, and the table stays green (probe 3). Round 1 asked no row for this; I disagree, since F1 made the case reachable. Replace the first tuple of the line, no line added; it still covers a file outside the roots:

```python
    ({"code": dict(MAP["code"], roots=["forge/toolsmith/"])}, "builder", ("forge/tools", "forge/tools/other.py"), [], 0, ""),
```

**R3. fix, not blocking. `forge/tools/dispatch.py:19`: "why that file was not judged".**
`that file` is forge/product-docs.json, but what is not judged is the owns; the file is what could not be read. Replacement for the clause: `or, for any owns, why that file could not be used (no refusal).`

## Edges asked (`docs_lines` called on temporary trees)

- E1, real map: `factory` (holds) names both pages; `factory/tools`, `factory/data` style roots (equal) and `factory/tools/free` (under) print; `factory/tool`, `fact`, `factory/toolsmith` (name only), `forge`, `factory/docs`: nothing.
- E2: root `x/testdata/r/`, except `/testdata/`: owns `x/testdata` nothing, owns `x` names the page. Except `^x/$`: owns `x` nothing. No `except`: named.
- E3: absent, empty, `{`, 100000 `[`, a duplicate key, `NaN`, wrong types of the top, `code`, `roots`, `map`, `paths`, `pages`, `except`, three patterns that do not compile: 39 of 39 name the file, no crash.

## Seam and class notes

- The lone surrogate: I agree with the Lead's drop. It needs a hand-written escape in a reviewed file, and it is loud.
- `factory (new)` in a tree with no such folder prints nothing. It needs a data file that names a root absent from the tree; all four real roots exist. No fix asked.
- A folder holding several roots, only some of them mapped, prints the mapped pages and not the unmapped parts. This is the spec's rule per entry, settled in round 1.

## Probe

`mutate_once.py --root <clone>`, clean clone at 406f56a6, status empty before and after each. Test: `test_docs_fact_line`, control 10 passed each time.

1. `any(r.startswith(path) for r in roots)` -> `any(path.startswith(r) for r in roots)`: `outcome: killed` (AssertionError in the F1 row).
2. `"code", dict, DOCS_DATA), DOCS_DATA + ": code"` -> `"code", dict, "top"), "code"`: `outcome: survived` (R1).
3. `for path in [q + "/" if d else q]` -> `for path in [q]`: `outcome: survived` (R2).

replacement texts: R1, R2, R3 re-read; not re-read: none. R1 and R2 applied in a second clone: the DoD files give 291 passed. On the `dispatch.py` before 406f56a6 the R1 row for `{}` fails. R2 red under mutant 3 is traced, not run (the cap of three): the owned folder exists in the test tree, and `"forge/toolsmith/".startswith("forge/tools")` is True, with the slash False.

## Trail

- Read: the round 1 verdict, the spec, the diff, `dispatch.py` 880-941, `product_docs.py` `need`, `rx`, `changes`, `ratchets.read_json`, the code part of forge/product-docs.json, L-702ZSW.
- Run in the clone: the DoD command -> `291 passed in 9.94s`; `crap_ratchet.py --local --list` -> the three numbers of Q7.
- `git grep "no row for: "` outside the archive and journals -> only the round 1 verdict; control `no page mapped for` -> spec 2, verdict 1, test 1, tool 1.
- CI: run 52124781296 is success, but on fd99f78b. No run for 406f56a6 existed when read; the Lead reads that one.
- Scripts: /tmp/claude-0/s/486228436032/scratchpad/t-11185ZSW-1 (`probe.py`, `fix.py` = R1 and R2).

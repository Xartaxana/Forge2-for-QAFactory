# Critic: the `docs:` line of a dispatch (t-11182ZSW, L-686DJU)

Read: `git diff a5fc1fe2 fd99f78b -- forge/tools/dispatch.py forge/tests/test_dispatch_checks.py`, with its spec.

- forge/specs/20261227-docs-line-dispatch-spec.md: fit_with_fixes -- K2's test of an owns entry misses a folder that holds the roots (F1)
- forge/tools/dispatch.py: fit_with_fixes -- F1, F2, F3, F4; nothing refuses, no shape of the data file tried crashes it but one contrived value (Seam notes)
- forge/tests/test_dispatch_checks.py: fit_with_fixes -- one mutant survived; the row of F1 covers its real case
- Tests (Q5): fit_with_fixes -- 1 of 3 mutants survived; no duplicate row; 31 test lines for 44 code lines
- Fit to the spec (Q1): fit -- K1, K2, K3 hold as written; the ruling is met except for the folder of F1
- Silent points (Q2): fit_with_fixes -- the builder named two (`factory`, a row with empty `pages`); F1 and F4 settle them
- Seams (Q3): fit -- `docs` is added to `NAMES`, the flags and `fact_lines`; nothing is reordered
- Class completeness (Q4): fit_with_fixes -- see below
- DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- F5
- CODE QUALITY (Q7): fit -- `docs_lines` 17, `header` 19, `product_owns` 8, limit 20; no function over 60 lines, no dead branch
- Hygiene (Q8): fit -- no CR in the file before or after; `git diff --check` prints nothing
- Ratchets (Q9): fit -- no baseline row is touched
- Architecture (Q10): fit -- one writer (`header`), readers `check`, `header <task>` and `retro.py` HEADER, which takes its names from `dispatch.NAMES`; the commit and the report name no AR-n; I did not walk the frame spec for one
- VARIETY (Q10): fit -- an unknown state of the data file is one said line, the id is still issued
- Judgment in code (Q11): fit -- the code joins paths to pages; which page and whether one is needed stays with the role
- One road (Q12): fit -- no project or language name in the new code; roots, exceptions and pages come from the data file
- otherwise: fit_with_fixes -- cases tried: owns that hold a root (F1), a map row with no page (F4), a data file of another shape (said), a role other than builder with `--docs` (printed), `--docs none` with no reason (printed; the spec leaves the form to `product_docs.py changes`, which counts it as a miss)
- Factory node (`project differs:`, `free agent:`): n/a -- a forge tool, no package file

class completeness: axis 1 (one road for one action) walked: a second reader of `code` stands, F5. Neighbours in the same artifact walked: `otherwise_problems` counts a parent of `factory` through `related`, `mechanism_paths` through `hit`; only `product_owns` does not, F1.

## Findings

**F1. fix before merge. `forge/tools/dispatch.py:896`, spec K2 first bullet. Surface: the size of an owned folder against a root.**
Input: builder, owns `factory`, no `--docs`. Output: nothing. Those owns hold every root, so the Lead reads silence as "no product code here", which is false (edge E4: yes, it should print). The spec contradicts itself: "an owned folder counts as well as a file", but the test is "under a root". Frequency: none of the 631 builder tasks in the journals owns `factory` or `.`, so this is a wrong answer on a legal input, not a live loss. `.` cannot arrive: `new` refuses it.

Code:

```python
    return [(q, d) for q, d in owns for path in [q + "/" if d else q]
            if (path.startswith(roots) or d and any(r.startswith(path) for r in roots)) and not (skip and skip.search(path))]  # a folder that holds a root holds product code
```

Row of `test_docs_fact_line`, red on the present code:

```python
    ({"code": dict(MAP["code"], roots=["factory/a/"])}, "builder", ("factory",), [], 0, "maps these owns to: P.md, Q.md; write"),
```

Spec K2: "An owns entry is product code when it is under a `code.roots` entry of `forge/product-docs.json` or is a folder that holds one, and its path does not match `code.except`".

**F2. fix before merge. `forge/tools/dispatch.py:18`, the docstring claims more than the body does.**
"`new` of a builder with no --docs prints one `docs line:`": a builder owning only `forge/tools/dispatch.py` gets none. It also omits the `no row for` and `not judged` answers. Replacement:

```text
`new` of a builder with no --docs whose owns hold product code prints one `docs line:` naming the pages the map of forge/product-docs.json gives
them and the owns it has no page for, or, for any owns, why that file was not judged (no refusal).
```

**F3. fix before merge. `forge/tools/dispatch.py:888-891`, the `not judged` line does not name the file on a wrong shape.**
Input: the data file is `[]`. Output: `docs line: not judged: top: key code is missing or is no object`. The reader of a dispatch cannot tell what `top` is; only the absent and not-JSON cases name the file. Replacement, which names it once in every case:

```python
    code, at = need(ratchets.read_json(os.path.join(root, DOCS_DATA), DOCS_DATA), "code", dict, DOCS_DATA), DOCS_DATA + ": code"
    pattern = need(code, "except", str, at, default=None)
    return (tuple(need(code, "roots", list, at)), None if pattern is None else product_docs.rx(pattern, at + ".except"),
            [(need(row, "paths", list, at + ".map"), need(row, "pages", list, at + ".map")) for row in need(code, "map", list, at, of=dict)])
```

**F4. not blocking, this round. `forge/tools/dispatch.py:913`, "no row for" is false for a row with `"pages": []`.**
Input: a map row `{"paths": ["f/a/"], "pages": []}`, owns `f/a/x.go`. Output: `no row for: f/a/x.go`, though the row exists. The shape is legal to the reader, and no row has it today. `no page mapped for: ` is true in both cases; the same words go into spec K2 and the test's `OWED`.

**F5. not blocking, needs a node. `forge/tools/dispatch.py:885-896` is a second reader of the `code` part.**
The first is `forge/tools/product_docs.py:441-445` (roots, except, map) with its path test at line 451. The diff reuses `need`, `rx`, `read_json` and `hit`, which is all it could do while that file is another session's. Two copies remain: a key renamed there makes every builder dispatch print `not judged`, or answer by the old meaning. The commit says `axis 1: queued`, which is no exit: the class leaves the round only as a node with an executor.
Proposed node, child of L-686DJU, executor the session that owns `product_docs.py`: "one function in `product_docs.py` returns (roots, except, rows) and tells whether a path is product code; `changes` and `dispatch.docs_lines` both call it". The coordinator opens it.

## Seam and class notes

- A partly mapped folder (`factory/tools`) prints `free-request.md` and does not say that its other tools have no row. This is the spec's own rule (an entry any row hits is mapped), and the line still asks for `--docs`; no fix asked.
- A page name holding a lone surrogate (`"\ud800"` in the JSON) ends `new` with `UnicodeEncodeError`, exit 1, no `task:` line shown. This departs from the ruling's "never a crash". I propose dropping it: it takes a hand-written escape in a reviewed file, and it is loud. The Lead decides.
- With no data file under the root, every builder with owns gets the `not judged` line, a `forge/`-only one included. The spec says so and gives the reason.

## Edges asked

- E1: absent, a directory, `[]`, `3`, `null`, `{}`, wrong types of `code`, `roots`, `except`, `map`, a row without `pages`, a pattern that does not compile, BOM, UTF-16, empty, duplicate key, 100000 `[`: each one line. By the command line with the file absent: `task:` printed, exit 0.
- E2: `""` and blank count as not given; a newline is refused, exit 2.
- E3: outside the roots and under `except`: no line; no row: named; a `(new)` file or folder: judged, the mark removed.
- E4: F1.
- E5: critic: no line. `--docs` has no role condition in `header`.
- E6: `header <task>` prints the line once; `check` of that text: `ok`, exit 0; the line twice: `repeated: docs`, exit 1; the line absent: `ok`; the line empty: `missing: docs`, exit 1.

## Spot-checks

- "Red before the code": the builder's line is 7 failed, 3 passed. The three that pass are controls whose expected answer is no line. Not re-run.
- "No other place reads the map": `git grep -n -E 'startswith\(roots\)|need\(code, "(roots|map|except)"' -- forge measure` finds `dispatch.py` and `product_docs.py` only, the second being the positive control.
- Expected values: `OWED` is the spec's sentence, not a copied output.
- The spec asks for rows of `FACTS` "where they fit": the new table writes a data file per row, which `FACTS` has no column for. Accepted.
- CI run 52124781296 on fd99f78b: when last read, every listed job was green except `go-race`, still running. The Lead reads its end.

## Probe

By `mutate_once.py --root <clone>`, in a clean clone at fd99f78b (status empty before and after). Control: the three DoD files, 290 passed. Test: `test_docs_fact_line`, 9 passed unmutated before each mutant.

1. `for path in [q + "/" if d else q]` -> `for path in [q]`: `outcome: survived`. The case is an owned folder equal to a root (`factory/tools`, `factory/data`, `factory/craft`; four tasks in the journals own one): with the mutant they print nothing. After F1 its new branch covers that case whichever way the slash goes; what the slash then still guards is an owned `testdata` folder and a folder whose name only begins a root's name. No further row asked.
2. `hit(q, p, d)` -> `hit(q, p, False)`: AssertionError in the test, killed.
3. `return ["docs line: not judged: ..."]` -> `return []`: AssertionError in the test, killed.

My output filter cut the `outcome:` lines of 2 and 3; the verdict "killed" rests on the green control, the AssertionError and the clean tree after.

replacement texts: F1, F2, F3, F4 re-read; not re-read: none. All four were applied together in another clone: the DoD files give 291 passed; the F1 row fails on the present code (1 failed, 9 passed). Traced on 17 owns forms and 25 data files: only `factory` changes from silence to a line, and otherwise only the wording of F3 and F4 changes. `product_owns` goes from complexity 8 to 11.

## Trail

- Read: the spec, the report, the diff; `dispatch.py` (header, problems, parse, check, prepared, new, main, hit, mechanism_paths), `product_docs.py` whole, `product-docs.json`, `ratchets.read_json`, `size_ratchet.glob`, `retro.py` HEADER, forge/TESTING.md, the Dispatch form of forge/COORDINATOR.md, the message of 1ccc59a5, `measure/runs/20261227-docs-line-live/README.md` (first part).
- Run: `python -B -m pytest forge/tests/test_dispatch_checks.py forge/tests/test_dispatch_line.py forge/tests/test_dispatch_paths.py -q -p no:cacheprovider` -> `290 passed in 9.80s`; with the four fixes `291 passed in 9.88s`.
- Run: `crap_ratchet.py --local --list` in the fixed clone -> `docs_lines` 17, `docs_map` 3, `header` 19, `product_owns` 11; the 8 of `product_owns` today is the report's number.
- Copies and scripts: /tmp/claude-0/s/486228436032/scratchpad/t-11182ZSW-1 (`probe.py`, `fix.py`, `fix.diff` = F1 to F4 as one patch).
- One `git checkout` inside a scratch clone was refused by the foreign_write hook; it was not needed and not retried. The checkout's git state is unchanged.

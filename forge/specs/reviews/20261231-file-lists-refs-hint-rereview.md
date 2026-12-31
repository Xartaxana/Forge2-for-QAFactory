# Re-review t-11792THK: fixes F1 to F4 (6960bfa02..2b4d6cc5b)

## Verdicts
- F1 (install.py, link loop under a byte row): fit -- fixed: exit 2 with the link and its door, no traceback; the row is red without the catch (probe 3)
- F2 (project.py `_there`): fit_with_fixes -- the defect is fixed, but the fix adds one wrong pass: a pattern ending in `/**` is met by a plain file of the folder's name (R1)
- F3 (worklist.py `print_hints`): fit_with_fixes -- the behaviour is fixed on the real command; the closed-stderr half has no row and its mutant survived (R2)
- F4 (take's hint): fit -- fixed: test_take_story asserts one `hint:` line; the builder's mutant went red
- Tests (Q5): fit_with_fixes -- in words below; R1 and R2 each owe lines in a test that stands
- DUPLICATION AND CONSISTENCY (Q6): none found: the fallback uses the existing `covers`; the loop message stands once
- CODE QUALITY (Q7): none found: read the four changed functions, all short, no dead branch
- Builder decisions, seams (Q2, Q3): fit -- both applied the first verdict's texts as written, additive and local
- Q8, Q9, Q10, Q11, Q12: nothing new in the fix diff
- factory/ and Go role rules: n/a, no such code in the diff
- class completeness: axis walked: `covers` against glob on `**` (first, middle, last), `*`, `?`, `[`, dot names, letter case, `./`, trailing slash, links. Neighbour walked: the other `ratchets.Refuse` catch in install.py

Overall: fit_with_fixes. Nothing blocks the merge by itself; R1 and R2 are to be fixed before it. Both gaps come from the first verdict's ready texts, not from a builder's slip.

## Findings and fixes
R1. forge/tools/project.py, `_there`, the fallback (lines 580 to 584). Blocks: no, fix before merge.
Input: `project_files: ["s/**/x/**"]`, a plain file `s/x`, a link `s/l -> ..`. Result: True, so the lost path is not reported. Without the link, glob says False; before the fix the answer was exit 2. An unknown became a pass. Cause: in `covers` a last `**` also stands for no part, so the file itself matches; glob needs a folder there. 3000 random trees with a loop: 28 wrong passes, the example of the class has this shape.
Replacement for the `for folder` line and the `any(` line; the `at =` line between them stays:
```python
        want = path + "/*" if path.split("/")[-1] == "**" else path  # glob: what stands before a last `**` is a folder, never the file
        for folder, _, names in os.walk(root):
            at = os.path.relpath(folder, root).replace(os.sep, "/")
            if any(covers([want], name if at == "." else at + "/" + name) and os.path.isfile(os.path.join(folder, name)) for name in names):
```
Added at the end of test_check_cannot_judge_a_link_loop:
```python
    put(tmp_path, project.REL, doc(project_files=["s/**/no.x/**"]))  # no.x is a file, so nothing is found under it
    assert project.check(str(tmp_path)) == 2
```
Run on a clone: green with the fix, red without it; the same 3000 trees then give 0 wrong passes.

R2. forge/tests/test_worklist.py, end of test_refs_hint. Blocks: no, fix before merge.
With `if sys.stderr:` turned into `if True:` the test stays green (survived), though the hint then lands in stdout, where scripts read the id. Added at the end:
```python
    monkeypatch.setattr(sys, "stderr", None)  # closed: the hint goes nowhere, never into stdout
    assert box("set", b, "--note", "n") == (0, "set %s\n" % b)
```
Run on a clone: green; red under that mutant, with the hint in stdout.

replacement texts: R1, R2 re-read; not re-read: none. R1 traced by run on a file beside a loop (True), a file named like the folder (exit 2), an absent file (exit 2), no loop (as before).

## Edges by name (F2)
- Present file met through no link, beside a loop: found, also under a dot folder. Met.
- Unfound with a loop: exit 2. Met, except R1.
- No loop: as before. Met: the new code runs only after Loop; 3000 random trees, 0 differences.
- Time on this repository: `project.check` 0.012 to 0.015 s before and after, three runs each. With a loop added on a clone of 12693 files: 0.002 s for a found pattern, 0.039 s for an unfound one.
- `covers` against glob: `**` in the first or middle place, `*`, `?`, `[` and dot names agree. The last `**` does not (R1). Allowed differences, all toward exit 2: a file reached only through a link, a path written `./s/**`, and on Windows a letter-case difference (by reading).

## Tests, in words
- F1 row: would have shown the failure; it was red with the traceback.
- F2 lines: would have shown the refused present file; would not have shown R1.
- F3 line: would have shown a failing write turning into a wrong exit; would not have shown the hint in stdout (R2).
- F4 line: would have shown the dropped call.
- No duplicate row.

## Builder claims
- t-11785THK "a file reachable only through a link beside a loop stays exit 2": holds. Its open point, the fallback's time, is measured above.
- t-11787THK used a stubbed print_hints for its process runs. Repeated here with the whole `set` command on a clone, record_hints made to raise: normal, closed and dead stderr all exit 0 with only `set L-...` in stdout.
- `sys.stderr = None` reaches no long-lived process: print_hints has no caller outside worklist.py (grep over tools, board, hooks; the same grep shape hits inside worklist.py).
- Not rerun: `ci.py --local`, F4's mutant. Windows stays unproven. No CI run was looked up.

## Trail
- Read: both fix diffs, the first verdict, both reports, the changed functions with `_match`, `covers`, `no_loop`, write_out, take.
- Control: the 5 rows (`-k 'loop or budget_link or hint or take_story'`) green in the review tree; status empty before and after the probes.
- probe 1, project.py, the fallback's `raise` made `return False`: outcome: killed.
- probe 2, worklist.py, `if sys.stderr:` made `if True:`: outcome: survived (R2).
- probe 3, install.py, the catch back to `except Cannot`: outcome: killed (1 failed, 58 passed).
- Other runs on a clone and random trees in the scratchpad folder t-11792THK-1.

## R2, checked by the Lead (31.12.2026)

Base 2b4d6cc5b, fix diff `git diff a2c719f75..24e169e74` (t-11787THK): two test lines, the verdict's words. Border 0.
- R2 fixed: forge/tests/test_worklist.py, end of test_refs_hint; the mutant `if True:` is killed (the builder's mutate_once run).
- Q1 fit. Q2 to Q4: no code changed. Q5: the row was red under the mutant. Q6, Q7: nothing added. Q8 to Q12: n/a, a test row.

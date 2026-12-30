# Third re-review t-11727QAK: finding E of node N1

Reviewed: `git show 2d7de8094` on w/t-11696QAK, against finding E of 20261230-n1-batch-rereview-2.md. Nothing else of the node.

## Verdict

- finding E, whole fix diff: fit_with_fixes -- E is fixed; one fix, F, in a test, does not block the merge
- blocking findings: 0. No tried sequence is worse than main, and a Read of the page stops the reminder in every one.

## Findings

**F. No test sees the cut line printed after a real Read. Does not block; one line.**
forge/tests/test_hooks.py:1717. Surface: which of the two reads prints the line. With `return [PRINT_CUT] if printed else []` changed to `return [PRINT_CUT]`, the Read tool itself would answer "a shell print can be cut", and the test stays green: `seen` looks for `reminder: forge/COORDINATOR.md`, which the new line does not contain. The code is right today.

Fix, in place of line 1717:

```python
    assert "COORDINATOR.md" not in call(root, tp, "Read", agent=None, file_path="x/forge/COORDINATOR.md")[1]  # read first: never reminded
```

## Finding E, the sequences

Each run through `coordinator_line` of the three versions with a fresh state. `remind` is the old reminder, `cut` the new line, 0 nothing.

| calls of one window | origin/main e0705985d | before, 7ed0a1bd6 | reviewed, 2d7de8094 |
|---|---|---|---|
| 1. whole print, act, act | remind, 0, 0 | 0, 0, 0 | cut, 0, 0 |
| 2. print `2>&1 \| wc -c`, act, act | remind, 0, 0 | 0, 0, 0 | cut, 0, 0 |
| 3. `ls`, print, act | remind, 0, 0 | remind, 0, 0 | remind, cut, 0 |
| 4. Read, act, act | 0, 0, 0 | 0, 0, 0 | 0, 0, 0 |
| 5. print `> x`, act, act | remind, 0, 0 | remind x3 | remind x3 |
| 6. print, print, Read, print, act | remind, 0, 0, 0, 0 | 0 x5 | cut, 0, 0, 0, 0 |
| 7. PowerShell `Get-Content -Raw`, act | remind, 0 | 0, 0 | cut, 0 |
| 8. act, Read, act, `ls` | remind, 0, 0, 0 | same | same |
| 9. print and act in one command, act, Read, act | remind, 0, 0, 0 | remind, remind, 0, 0 | remind, remind, 0, 0 |
| 10. `ls`, Read, print, `ls` | remind, 0, 0, 0 | same | same |

Rows 1 to 5 are the table of finding E, and the reviewed column equals its "with the fix" column. The cut line comes at most once between two resets, and never after a Read.

## Notes, no fix asked

- The comment "5 such prints" counts the prints that set the mark. The pattern alone matches 6 commands in the transcripts; the sixth, `sed -n 1,90p <page> | cut -c1-2500 | head -c 29000`, ran in a window already marked and was shown at 28,974 characters.
- The line names the Read tool, which Codex does not have. There it still says that the print may be cut; it gives no other road.
- The page sentence is a little wider than the code: a print in one command with an act, or by `nl` or `head -c`, does not count as reading. That is a reminder too many, the allowed direction.

## The critic's questions

- Q1 fit to the spec: fit -- code, comment, test and page sentence are those of finding E
- Q2 silent points: fit -- the builder chose nothing of its own
- Q3 seams: fit -- local edits, nothing reordered
- Q4 class: fit -- both reads and all shell tools go through this one function
- Q5 tests: fit_with_fixes -- F
- Q6 duplication and consistency: none found: `git grep` of the new and old reminder texts outside specs and logs finds one definition each, one use of `PRINT_CUT`, the test and the page
- Q7 code quality: fit -- one named condition, no new branch level
- Q8 hygiene: fit -- `git diff --check 7ed0a1bd6 2d7de8094` prints nothing
- Q9 ratchets: fit -- the diff touches no ratchet file
- Q10 frame: n/a -- forge tools only; VARIETY: nothing blocks on an unknown value
- Q11 judgment in code: fit -- a print, no refusal; the session decides whether the print was cut
- Q12 one road: fit -- one text for both hosts
- factory node: n/a -- no factory file in the diff
- otherwise: fit -- the case tried was a counting command that the pattern takes for a print (row 2): it gets the line
- docs: fit -- the `docs:` line names session.md, and its new sentence holds, with the third note
- volume: 3 test lines added and 1 removed, against 7 and 4 in budget.py

class completeness: which read (Read tool, Bash, PowerShell), order (print first, after another call, after a Read, twice), the command (print, count, redirect, joined with an act).

replacement texts: F re-read; not re-read: none. It ran in a scratch clone: green on the reviewed hook, red on the mutant of F.

## Probe

Scratch clones at 2d7de8094, clean before and after; control: 1 passed. Runner `mutate_once.py --root <clone>`, target budget.py, 3 runs:
- `return [PRINT_CUT] if printed else []` to `return []`: `outcome: killed`, by assertion at test_hooks.py:1732
- the same line to `return [PRINT_CUT]`: `outcome: survived` -- F
- the second mutant again with the test line of F: `outcome: killed`, by assertion

## Trail

- Read: the commit, the verdict before it, forge/TESTING.md, ROLES.md critic section, `coordinator_line` at the three commits, its caller in `evaluate`, the whole reminder test.
- Narrow run in the reviewed tree: `python -B -m pytest -q forge/tests/test_hooks.py -k coordinator_reminder` -> `1 passed, 454 deselected in 6.57s`. `git status --porcelain` there prints nothing, before and after; HEAD is 2d7de8094.
- The premise of E, checked by my own search of this project's main-session transcripts with the reviewed `PAGE_READ`: 5 of the 6 matching commands returned `Output too large`, 2,138 or 2,212 characters. The sixth is in the first note.
- Not checked: CI of this branch; other tests; a live hook call in either host.

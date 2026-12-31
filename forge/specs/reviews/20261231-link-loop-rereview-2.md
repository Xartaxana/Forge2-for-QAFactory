# Re-review t-11793THK: fix R1 (b3faba3d6..47ec7c377, read at 5ece4d7fc)

## Verdicts
- R1 (project.py `_there`): fit -- fixed: beside a loop, a pattern ending in `**` is no longer met by a plain file of the folder's name; the answer is exit 2
- Tests (Q5): fit -- the added lines go red without the fix (probe below); the expected value comes from glob's own answer; no duplicate row
- Q1, Q2, Q3: fit -- the first verdict's text applied word for word, local, nothing reordered; project.py is unchanged from 47ec7c377 to 5ece4d7fc
- DUPLICATION AND CONSISTENCY (Q6): none found: the fix reuses `covers`, and `grep -n _there` shows one definition and one product caller
- CODE QUALITY (Q7): none found: one added line in a 15-line function; its comment is true
- Q8 to Q12: nothing new in the fix diff
- factory/ and Go role rules: n/a, no such code
- class completeness: `**` first, middle, last, doubled, tripled and bare, with `*`, `?`, `[`, dot names, `x**`, a trailing slash, `//`, `./`

Overall: fit. Blocking: 0.

## Findings
None. replacement texts: none.

## Edge: no pattern passes that glob would not meet
Random trees with one to three folder loops, seed 11793, 6000 trees. `_there` was asked with the links in place, glob on the same tree with them removed. The same run on both versions:

| version | loop cases | wrong passes | stricter than glob |
|---|---|---|---|
| b3faba3d6 (before, the positive control) | 46445 | 3329 | 232 |
| 5ece4d7fc (after) | 46445 | 0 | 232 |

- Before the fix, all wrong passes had a last `**` (`*/**`, `**/x/**`, `**/x/**/**` and the like).
- The fix lost no right pass: 13986 found before and after.
- The 232 stricter answers are only the spellings `./s/**` and `s//**`: exit 2 where glob finds. This is the allowed error, and it is not new.
- Not covered: links to files (only folder links were made) and Windows.

## Trail
- Read: the fix diff, the previous verdict (R1), the builder's report p1c.md, `_match`, `covers`, `_descend`, `no_loop`, `_there`, the start of `check`.
- Control: `pytest -q forge/tests/test_project.py -k 'loop or check'` in the review tree: 2 passed, 97 deselected.
- probe, mutate_once.py, project.py, `want = ...` made `want = path`, on test_check_cannot_judge_a_link_loop: outcome: killed (assertion, 1 failed).
- `git status --porcelain` in the review tree: empty before and after.
- Random run: `fuzz.py new` and `fuzz.py old` in the scratchpad folder t-11793THK-1, on exported copies.
- Builder's `similar:` and `friction:` match the diff. Not rerun: `ci.py --local`; no CI run was looked up.

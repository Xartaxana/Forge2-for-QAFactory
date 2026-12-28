# Re-review: `universality.py text`, the fix round, and the hook's `names_it` (t-11319CWD)

Judged: f4925c70a on w/t-11312CWD, by the texts of `20261228-universality-text-build-review.md`; 877730600 in the local main, against b2bf85ff6 for foreign_write.py (equal, by `cmp`, to its parent's file). `T` is `python -B forge/tools/universality.py text`.

## Verdict lines

- F1, the false sentence: closed -- "no gate seeks it in a commit message or PR text" is true beside `rule_cuts.py`, which reads messages for something else; `git show f4925c70a`
- F2, the PowerShell pipe: closed for its cause, the file road is named; the command beside it was shortened and no longer runs as written (N1)
- F3, one revision as a range: closed -- `T --range good`, `HEAD`, `^base`, `w^!`, `w^-`: exit 2, `not A..B`; probe 1 killed
- F4, the order of an empty source: closed -- probe 2, the mutant that survived last time, is killed by the turned row
- F5, five nesting levels: closed -- `text_judge` equals the review's text, three loops deep; `crap_ratchet.py --local --list`: 7, `text_main` 6
- commit f4925c70a: fit_with_fixes -- N1
- commit 877730600: fit -- `names_it` answers as the code before it; `learn` 16, `names_it` 5 by the same list (limit 20)
- range forms (Q1): fit -- see Spot-checks; no form tried lets the commits of the B side pass unread with exit 0
- carry.py, the late import: fit -- `carry.py check` green from a foreign folder; 0.09 microseconds a repeated import; no reader of `carry.universality` is left
- tests (Q5): fit -- one row added, one turned, both kill their mutant; no duplicate row
- duplication and consistency (Q6): fit -- none found: grepped `NAMED`, `GLUED`, `learn(` over forge, one user each
- code quality (Q7): fit -- no dead branch, no unread result
- seams, hygiene (Q3, Q8): fit -- four files in the first commit, one in the second
- ratchets (Q9): fit -- no baseline touched; `rule_cuts.py --base main` exit 0
- otherwise, VARIETY: fit -- cases tried: a range open on either side, three dots, a revision that itself holds `..`; each ends in an answer or in exit 2 with its reason
- class completeness: walked the range's form, the order of sources, the shell that runs the command, the word forms of the name rule, late imports

## Findings

**N1. Fix before merge, does not block. CLAUDE.md:8, the command `forge/tools/universality.py text` cannot be run as written.**
The file has no `#!` line and mode 100644. Typed in Git Bash, `forge/tools/universality.py text --range main..HEAD` is read as a shell script: `import: command not found`, then a syntax error at line 38, exit 2. With `python -B` before it: `text: 36 lines read, 0 with Cyrillic`, exit 0. It errs to the safe side in Bash. In PowerShell it was not run: `.py` is not in PATHEXT and `assoc .py` knows no program, so it could open a window on the owner's screen. The other commands of the same page and of the critic's page carry `python -B`.

Fix, in place of "run `forge/tools/universality.py text` on both":

```
run `python -B forge/tools/universality.py text` on both
```

It is 10 bytes more: CLAUDE.md with .claude/agents becomes 49999, the ceiling of `rules_worker` in `forge/budgets.json` is 50000. The merge with the local main of now holds the same 49989 as the branch, so the sum stays 49999 after it. The commit's `rule-reworded:` line stays valid.

replacement texts: N1 applied in a scratch clone and re-read, `rule_cuts.py` there exit 0; not re-read: none.

## Seam and class notes

- Late imports in forge/tools: `git grep` by eye over the list, about 30, each inside a function with its reason beside most. The new one follows `dispatch.py` (`import ci`). No sibling to fix.
- `rule_cuts.py` prints the branch's `rule-reworded:` line as `unused:`, and that of a610f18bb as naming no new text. By its docstring this is evidence, not a verdict: the new sentence is near enough to count as kept. Nothing to do.
- Not a finding: a revision that holds `..` inside, `HEAD^{/a..b}` or `:/a..b`, passes the check and is read as a whole history. Nobody types it for a range by accident (estimate, not verified).

## Spot-checks

- Ranges, in a scratch repository (main has one message with Cyrillic, `w` one, `good` none; HEAD on `w`):

| Range | Answer |
|---|---|
| `base..w`, `main..w`, `base..` | exit 1, the one line |
| `base..good`, `..good`, `HEAD~1..` | exit 0; 1 line read |
| `main...w`, `main...good` | exit 1: both sides are read, so main's own line reddens too; more, never less |
| `..w`, `w..`, `..`, `...`, `w..base` | exit 2, 0 lines read |
| `base..w..good`, `^base w`, `base ..w` | exit 2, git's error |
| `base..good` with `good`; `good..good` with `base..good` | exit 2 |

- `names_it`: 2,062,200 pairs of word and name, built from 27 pieces (dashes, `=`, `+=`, `[0]`, `$`, braces, a line end, a letter outside ASCII, the empty word) up to four long, the longest sampled at 35 %: 10,186 forget the name, 0 differ. `learn` whole, 400,000 random calls with every kind of `op`, `piped` and `export`: 37,873 change the names, 0 differ. By reading, too: the condition is the old one word for word, and the order of deletion does not matter.

Probe (`mutate_once.py`, 2 runs; status empty before and after; control `-k test_text`: 21 passed):
- `if ".." not in span:` made `if False:`, `test_text_range`: `outcome: killed`, by the row `not A..B`
- `empty = read == before`, `test_text`: `outcome: killed`, by the turned row

## Trail

Read: both commits whole, the first review, the hook's last re-review, universality.py 28-54 and 155-222, the head of rule_cuts.py. Ran, one process at a time: the above, `crap_ratchet.py --local --list` in both trees, `carry.py check`. Scripts: `fuzz.py`, repository `r`, clone `cl` in the scratch folder `t-11319CWD-1`. Not run: `ci.py --local`, CI, the hook's 60 rows and the whole test files (the Lead's witness).

fit_with_fixes

# Review of N2 (F8): an allow row of refs.json may name its files by a glob

Task t-11713QAK, critic. Reviewed: commit 741430e1b on w/t-11697QAK, `git diff e465e9067 741430e1b`. Spec: dispatch t-11697QAK and row F8 of forge/specs/20261230-retro-sweep-decisions.md.

N2 allow glob: fit_with_fixes -- the code does what the spec says in every case I ran and the one row covers exactly the 104 files; no test row holds the glob reader (one mutant survived), and one runbook sentence promises more than the row gives. Blocking: 0.

## Verdict lines
- spec fit (Q1): fit -- every edge of the dispatch ran as written (cases below).
- silent points (Q2): fit -- a glob that matches nothing, an unclosed bracket, an empty, absolute or `../` file is stale and red.
- seams (Q3): fit -- one line of `check()` changed, `allow_sites` added; `ratchets.py` untouched; in the list only the 104 rows went and one came.
- class completeness (Q4): axes walked: token, folder, bracket name, two rows over one finding, stale, reason, untracked file, deleted file, letter case, slash, dot folder, finding kind (line, path, card line), edited copy with a legacy row, malformed `file`. Neighbours: the readers of an allow row. Leftover: none beyond F1 to F3.
- tests (Q5): fit_with_fixes -- F1. Two of three mutants killed. 10 test lines against 18 added code lines in refs.py. No duplicate row found among the six.
- duplication and consistency (Q6): none found: `fnmatch|glob.glob|glob_match` grepped over forge/tools, forge/hooks, measure/tools. The diff reuses `refs.py::matching` (over `ratchets.files_of`), the reader the spec names; the second matcher in the file, `refs.py::glob_match`, is for paths that may not exist and is rightly not used.
- code quality (Q7): none found: `allow_sites` is 13 lines, nesting 1, its docstring true to the body; complexity 10 and 15 are the builder's numbers, not re-derived.
- hygiene (Q8): fit -- all four files LF in the index and in the tree.
- ratchets (Q9): no baseline row in the diff. CI not read: the branch has no pull request and is not on origin; the layer holds `ci.py --local --head HEAD` rc 0.
- architecture (Q10): fit -- one judge (`ratchets.judge_list`) and one reader stay. VARIETY: an unknown pattern is red with its name, never a silent pass.
- role judgment in code (Q11): none -- the diff judges paths and tokens.
- one road (Q12): fit -- the glob is a data row, no name of a project in the code.
- runbook sentence: fit_with_fixes -- F2.
- builder's `similar:` and `friction:` lines: not checked, they were not in what I was given.

## Findings

**F1. No test row holds what the glob reader is.** Does not block; fix in this round. forge/tools/refs.py:143, forge/tests/test_refs.py:82-89.
Mutant: `set(matching(root, rels, [r["file"]]))` replaced by `{x for x in rels if glob_match(r["file"], x)}`, the other matcher of the same file, whose `*` crosses folders and which matches under any folder. `test_refs` stays green: `outcome: survived`. The mutant is not equivalent: with files `m/a.mjs` and `m/sub/b.mjs` and the row `m/*.mjs`, the code is red on `m/sub/b.mjs` and the mutant is green. A later swap of the reader would widen every glob row in silence.
Fix, one row after the bracket row (the same input ran: rc 1 with one finding on the code, rc 0 on the mutant):
```
    ({"m/a.mjs": "// x\n", "m/sub/b.mjs": "// x\n"}, {"allow": [{"file": "m/*.mjs", "token": "card line", "reason": "r"}]}, ["check"], 1,
     "in the first 3 lines\nrefs: red, 1 findings"),
```

**F2. The runbook says that an outcome's test files need no row; some do.** Does not block; fix in this round. measure/mybooks/seeded/runbook.md:197.
The row allows the token `card line` only. A test file whose first three lines hold `// card: login form` gets the token `login` (refs.py:248-249), and `// card: B99` the token `B99`: both are red under the glob row. The code is right by the spec (another token stays red); the sentence is too wide, and its reader meets a refused push, the very case F8 is about. None of today's 104 files is such a file.
Fix, in place of the sentence that starts `Test files committed in the results folder need no row`:
```
Test files committed in the `outcome-<letter>` folders need no row of their own: the one row `measure/runs/*/outcome-*/**` of `forge/project/refs.json` covers a file with no card line, so the folders keep that name. A file whose first three lines hold a `card:` comment that names no card of the forge is still red: it gets a row of its own, its token the name the red line prints.
```

**F3. The glob is wider than the folders it is for (against the spec, the Lead decides).** Does not block. forge/project/refs.json, the row `measure/runs/*/outcome-*/**`.
What it will hide tomorrow: any code file of ours with no card line in a folder whose name starts with `outcome-`, e.g. `measure/runs/<run>/outcome-tools/judge.py` (ran: green). With hand rows it was red. All 24 such folders today are `outcome-a` to `outcome-d`, and the runbook names them by a letter.
Fix, if taken: `measure/runs/*/outcome-[a-z]/**` in the row, its reason and the runbook. On the real findings it covers the same 104 with no stale line. A script of ours put inside `outcome-a/` stays hidden either way; that is the price of any glob here.

replacement texts: F1, F2, F3 re-read; not re-read: none. Inputs run for F1: the code and the mutant reader. For F2: a file with no card line, one with a loose comment and its own row, one with a real card: green together. For F3: the real findings, and a small world with `outcome-?`, where `outcome-tools` is red.

## Noted, no fix asked
- A row for a file really named `a[1].md` becomes a glob once that file is gone: it then allows `a1.md` and is not stale (ran: green). The spec orders this reading; no row of the list today is of that kind.
- On Windows a row written with backslashes, or as `OUTCOME-*`, is green (ran). On Linux CI it should be stale and red: estimate, not verified, from how Python's `glob` folds case and slashes per system. It comes from `ratchets.files_of`, is older than this diff, and is loud on CI.
- A glob row repeated, or one inside a wider one, is never stale. The spec asks for this of an exact row beside a glob row; a repeated exact row behaved so before.
- A `file` that is a number or a list ends in a TypeError, as with the old reading of the rows (both ran). In forge/project/refs.json `project.py::_misshapen` refuses it first.

## Spot-checks
- 104 for 104: the files of the removed rows and the files with a `card line` finding under the glob are equal as sets. The glob matches 691 tracked files; no finding with another token stands in them. Two `card line` findings stand outside it (`20261228-token-usage/drill.py`, `window.py`) and keep their hand rows.
- Row dropped in memory: 104 more open findings (160 against 56; the 56 are the findings other rules cover, the check itself is green).
- Row corrupted in the scratch copy on disk (`outcome-[ab]`), the command run: rc 1, `refs: red, 72 findings`, 30 in outcome-c and 42 in outcome-d. Restored by byte copy, status empty.
- Passes green and should not, small worlds: another token in a covered file, red; the same token outside the glob, red; a sibling folder `framework/`, red; a deeper `x/outcome-a/`, red; a stale exact row beside a live glob, red; a reasonless exact row beside a glob, red once; a stale glob beside a live one, red once; an untracked file as the only match, stale; a glob in a token or in a legacy row, red. Two globs, or a glob and an exact row, over one finding: green, as the spec asks.
- Edited spec copy: a glob row over a legacy token leaves the legacy row live; a new reference in the copy is red without a row and green with one.
- Other readers of the allow list: `cfg["allow"]` is read only in `load_cfg` and `check()` (grep over forge and measure/tools; the same grep finds those two, its positive control). carry.py reads card ids, aliases and `glob_match`, never the allow rows; project.py joins the rows by exact (file, token) and judges no path.
- The reason's ids exist: L-646CWD and L-698CWD in the work list, card A27 in spec part 7. The five old reasons cite the same three.
- Cost: `allow_sites` took 0.44 s on the real tree.

## Trail
- Read: refs.py 60-260, 400-415, 490-719; ratchets.py 115-125, 266-277, 437-481; project.py 335-440; test_refs.py 1-40, 172-235 and the diff; TESTING.md 1-49; runbook 160-205; the header of t-11697QAK; both commit messages.
- All runs in a clone at 741430e1b: scratchpad/t-11713QAK-1/repo. The reviewed folder was not written; its status is empty at the end.
- Control: `python -B forge/tools/refs.py check` -> `refs: green`, rc 0. `python -B -m pytest -q forge/tests/test_refs.py` -> `102 passed in 75.28s`.
- Probes, `python -B forge/tools/mutate_once.py --root <clone> --target forge/tools/refs.py --test forge/tests/test_refs.py::test_refs`, status empty before and after each:
  1. `if key[1] == tok and rel in files]` -> `if rel in files]`: `FAILED test_refs[28] - assert 0 == 1`, `outcome: killed`.
  2. `and r["file"] not in rels` dropped: `FAILED test_refs[30] - assert 0 == 1`, `outcome: killed`.
  3. the reader replaced by `glob_match`: `outcome: survived` (F1).
- Scripts beside the clone: real.py (the real findings under 11 lists of rows), cases.py (34 small worlds), c31.py (malformed rows, old and new reading), repl.py (replacement texts), probe.sh. Two early runs of repl.py are void: one reused old folders, one read refs.py while probe 3 had it changed; the third run, after the restore, is the one cited.

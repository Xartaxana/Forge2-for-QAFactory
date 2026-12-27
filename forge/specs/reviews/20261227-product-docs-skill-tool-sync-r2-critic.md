# Re-review: the fix round of the skill, K24 and the docs fact line (t-11191ZSW)

Reviewed: `git diff 26a335f0..2282ac41`, against 20261227-product-docs-skill-tool-sync-critic.md (F1 to F6).

## Verdict

**fit_with_fixes** -- the blocker F1 is closed and F2 to F6 are applied. One new finding, N1, does not block: the clause that F1's text added has no test.

- E1 F1 to F6 applied as written: fit -- F1 to F5 match the first verdict's texts; F6 too, except `about 175 lines` for its `about 170`: right, SKILL.md has 175 lines after this diff
- E2 complexity and the fact line: fit -- `docs_lines` 16, `product_owns` 8, limit 20 (22 before the fix); old and new answers equal on 906 inputs
- E3 the git command of K24: fit -- runs as written for a merge landing and for a commit made straight on main
- E4 f3683ee4: fit -- the merge of pull request 335 into main; the rule is in none of its first parent's three role texts and in all three of its own
- E5 numbers in mechanisms.json: fit -- dispatch.py 999, product_docs.py 718, product-docs.json 82 nonblank lines; SKILL.md 175 lines
- dispatch.py size row (beyond the first verdict): fit -- 999 is the file's count
- Q1 fit to the task: fit
- Q2 silent points: fit -- naming the commit instead of the pull request number is the safer form, it can be pasted into `--since`
- Q3 seams: fit -- local edits, nothing reordered
- Q4 class completeness: fit -- see the line below
- Q5 tests: fit_with_fixes -- N1
- Q6 DUPLICATION AND CONSISTENCY: none found: `product_owns` calls the one reader and `on_code`, it reads no key of the data file; grepped `product_owns`, `on_code`, `code_of`, `product-docs.json` over the Python files of `forge`
- Q7 CODE QUALITY: fit -- `product_owns` is 5 lines, one level deep; no dead branch, no unread result
- Q8 hygiene: fit -- no CR in the four changed files
- Q9 ratchet raises: none in the diff
- Q10 architecture: fit -- no AR-n named, none seen touched. VARIETY: fit -- an unreadable data file is still one said line
- Q11 role's judgment in code: fit
- Q12 one road: fit -- no language, project or case name added
- Factory node: n/a -- no package file
- otherwise: cases tried: a landing that is no merge (K24's range gives that commit); a `Docs:` line in capitals (found, as the tool finds it); a root wholly under `except` (N1: silent, rightly)
- class completeness: axes walked: the four rows of mechanisms.json that hold a size of the changed files, and the three role texts of the `docs:` line for E4; neighbours of the fact line: file, folder, folder that holds a root, test file, `(new)` path, mixed list
- replacement texts: N1 re-read and run; not re-read: none
- probe: 3 mutants, 1 survived (N1), 2 killed, and 1 invalid run; see Trail

## Findings

**N1. fix in this round, does not block. `forge/tools/dispatch.py:890`, `and product_docs.on_code(r, code)`; its test table `forge/tests/test_dispatch_checks.py:200`. Surface: a folder that holds a root which `except` takes out.**
This clause is the one deliberate change of behaviour in the round, and no row sees it. Run: the clause removed, `test_docs_fact_line` stays green, `11 passed`, `outcome: survived`. Without it the fact line asks for a page for `factory` although `changes` never counts a path there. Neighbours: the clause for a folder that holds a root is guarded (mutant killed); a file under `except` has its row (`factory/a_test.go (new)`).

Fix: one more value in the existing table, on line 200, before `(MAP, "builder", ("factory/a_test.go (new)",), [], 0, "")`:

```python
({"code": dict(MAP["code"], roots=["factory/a/"], **{"except": "^factory/a/"})}, "builder", ("factory",), [], 0, ""),
```

Run in a copy: `12 passed`; the same mutant is then killed, by this row only.

## Seam and class notes

- The first verdict's note on K24 (it named an open pull request) is closed: 335 is merged and K24 names its merge.
- f3683ee4 is in origin/main and not yet in this branch's history. Taking main in or landing the branch settles it; no fix.
- `w/product-docs-part2` is not on origin and has no pull request, so no CI run exists. The complexity part is judged above by the ratchet's own counter; the other ratchets are not judged here. The branch still owes a draft pull request.

## Spot-checks

- E4: `docs:` counted in builder.md, critic.md and COORDINATOR.md: 0, 0, 0 at f3683ee4^1; 1, 1, 1 at f3683ee4 (the positive control). GitHub: 335 `merged` true, `merge_commit_sha` f3683ee4, base main.
- K24's first reading, `changes --since f3683ee4`: exit 0, `good 0 of 0`: nothing has landed since. K24 says what that means.
- E3, scratch repository: for `miss: 8a14c6dd land: docs: names docs/a.md, not edited` the command lists `later test only`, which the tool does not print; for `miss: 0a01aa2f straight to main` it lists that commit.
- E2: 898 inputs (each file under `factory`, each folder with tracked files, two `(new)` files, one `(new)` folder, a mixed list) byte-equal, 139 of them with a line; 8 more (folders above the roots among them) equal.

## Trail

- Read: the diff whole; the first verdict; product_docs.py 577-722; dispatch.py `product_owns`, `docs_lines`; test_dispatch_checks.py 162-216.
- DoD in the tree: `130 passed in 2.09s`; `git status --porcelain` empty before this file was written.
- Scratch: `/tmp/claude-0/s/486228436032/scratchpad/t-11191ZSW-1` (clones `c` at 2282ac41 and `old` at 26a335f0; `cx.py`, `cmp.py`, `anc.py`), `-2` (`k24.py`).
- `crap_ratchet.py --base dbed5219 --local` gives exit 3, `tests row is local: false`; the complexity numbers come from its `function_rows`.
- Probes ran in the clone `c`, not in the named tree, because the dispatch allows no other write there. `mutate_once.py`, test `test_dispatch_checks.py::test_docs_fact_line`:
  - the `on_code(r, code)` clause removed -> control `11 passed`, `outcome: survived`
  - the clause for a folder that holds a root made false -> `outcome: killed` (data6, an assertion)
  - the first mutant again with N1's row -> `outcome: invalid` (the clone had the row uncommitted), then, the row committed in the clone only, `outcome: killed` (data8, an assertion)
  - with the invalid run that is four runs, one over the limit of three.
- The clone's `git status --porcelain` printed nothing after them.

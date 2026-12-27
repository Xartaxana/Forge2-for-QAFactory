# Code gate: product documentation tool, node N2 (t-11138OFO, critic, 27.12.2026)

Reviewed: commit 1c2353ef on `w/t-11138OFO` against 8dc21392, four files, by spec 5.4, 6.1, 6.4, 6.5, 7, 8 and dry run S2. `blocks --write` and the live texts are not judged. "Run" means run by me on fixtures or clones in my scratch folder.

## Verdict

- node N2: fit_with_fixes -- F1 to F4, none blocks the merge; all are for this round, and the sum of tool and test falls by one line
- `forge/tools/product_docs.py`: fit_with_fixes -- F1, F2, F4
- `forge/tests/test_product_docs.py`: fit_with_fixes -- F3
- `forge/mechanisms.json`: fit_with_fixes -- F4
- `forge/product-docs.json`: fit -- `texts`, `code` and the four table blocks hold what spec 3.2 gives N2
- Q1 fit to the spec: fit_with_fixes -- F2 (spec section 7, a definition fault under a mark); every edge of the dispatch answers as written
- Q2 silent points: fit_with_fixes -- F1; the builder's named settlements are fit (k3)
- Q3 seams: fit -- `split`, `source_of`, `wanted` extended in place; two mechanism rows edited; nothing reordered
- Q4 class completeness: fit_with_fixes -- line below
- Q5 tests: fit_with_fixes -- 138 nonblank test lines against 425 code lines; three of three mutants survive (F3)
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `"log"`, `first-parent`, `--before` over `forge/tools`, `measure/tools`. The other `git log` readers (`landing.py:69,163,207`, `calibration.py:203`, `ci.py:436`) take other data; `commit_of`, `hit`, `git_text` are reused; clone ratchet exit 0
- Q7 CODE QUALITY: none found: read whole; longest function `changes`, 31 lines, nesting 2; complexity 20 at the limit (k4)
- Q9 ratchet raises: none -- no ceiling, baseline or allow row changes
- Q10 architecture, VARIETY: fit -- no factory invariant touched; an unknown `docs:` word, folder or kind is printed or judged by the page edit, never a stop
- Q11 role's judgment in code: fit -- counts only; whether a page is true stays with a role
- Q12 one road: fit -- code folders, map and tables are data rows; the tool's code, messages and comments name no product (edge 17); no exclusion added
- factory node: fit -- nothing in `factory/` changes; no harness is named or needed
- otherwise: fit_with_fixes -- tried: a third source key (exit 2); a cell that is an object, a float, a nested list (written); a map row with no pages (loud miss); a map folder without its slash (`not in the map`); a `docs:` word that is no page (judged by the edit); `none` with its reason on the next line (loud miss); a future date (0 of 0); no `code` key (exit 2); a git setting that hides the first commit (F1)
- probe: 3 mutants through the runner, each with a green control, each restored:
  - `"-1", "--first-parent", ` to `"-1", ` -- **survived**
  - `NAMED` to `{item}` alone -- **survived**
  - `DASH.split(text, maxsplit=1)[0]` to `text` -- **survived**
- CI: 0 Actions runs for 1c2353ef; the `crap` and `product-docs` jobs are not judged until the pull request's run
- replacement texts: F1 to F4 re-read, applied together and run; not re-read: none

## Findings

**F1. A git setting silently drops a commit from the count. `product_docs.py:415`. Not blocking.** `history` says its options "pin what a config or .gitmodules would change". With `log.showRoot=false` git lists no files for the first commit. Input: a repository whose first commit touches `src/a/`, `changes --since 2000-01-01`. Run: `good 7 of 26`, right is `7 of 27`, exit 0. Only a range holding a root commit is hit. Fix: `--root`, as `landing.py` does. Of fourteen other settings none is quiet.

**F2. A misformed table row is quiet under a mark. `product_docs.py:238-239`. Not blocking.** Spec section 7: a missing or misformed key is exit 2 "under any mark". Input: `built` false, block `{"table": "t.json"}` with no `rows` and no `columns`. Run: `not placed yet: t`, exit 0. Nobody hears of it until `built` turns true.

**F3. Load-bearing behaviour with no row. `test_product_docs.py`. Not blocking.** The three survivors:
- edge 10, first parent: the row "merged since the date" passes without `--first-parent`, because the late commit is older than everything else;
- edge 1, the default pattern: with a bare `{item}`, `Stock-take` counts `Stock` as described, the quiet, bad direction;
- edge 14, the first dash: a page name inside the reason would be read as a named page.

Also unasserted: `docs: none` with no reason on a commit that did edit its page is good (edge 13, third before fourth), and three of the four exits of edge 9.

**F4. Texts that say less, or more, than the code. `product_docs.py:8-9`, `mechanisms.json`. Not blocking.** The usage of `complete` hides that it lists what is NOT named, its use. `changes` leaves out `--root`, `--data`, and that `docs: none` with a reason counts, so a reader of a `miss:` line has no place that shows the form. The tool's row says one start of the program "per run"; `changes` starts none. The data file's row does not say that no tool reads `texts`.

## fixes:

Applied together in a scratch clone: `31 passed`; tool 424, test 138, sum 562 (was 563). Exit 0: size, lint, suppress, clone, vulture, universality, refs, rule_cuts; `test_ratchets.py` 252 passed; `blocks` and `changes` answer as before on this tree. On the old tool the new hostile test fails by assertion.

1. F1, tool line 415: after `"--no-relative",` add ` "--root",`.
2. F2, tool line 239: `return dict(row, rows=need(row, "rows", str, where), columns=need(row, "columns", dict, where)), None, where`; lines 260-261 become one: `path, key, columns = row["table"], row["rows"], row["columns"]`.
3. F2, test, new row before `absent program`: `("a table row under a mark", {**TABLED, "built": False, "blocks": {"t": {"table": "t.json"}}}, {}, "blocks", 2, ["blocks.t: key rows"], ["not placed yet"]),`.
4. F3, row `prose over a line break`: in the page, `Order\nview\n` becomes `Order\nview Stock-take\n`.
5. F3, `ONE`: `"edited"` becomes `"edited\n\ndocs: none"`; `docs: none -- a rename` becomes `docs: none -- a rename, p.md stays`.
6. F3, line 121: the date of `old` becomes `2026-03-15T12:00:00Z`.
7. F1, line 116: `("base", [("root", "src/a/x"), ("base", "docs/p.md", "docs/q.md")])`; row `no commit before the date`: `good 2 of 7`.
8. F3, `SINCE`, new last row: `("no since", "nosuch", "one", 2, ["since nosuch is neither a date nor a commit"]),`.
9. F1 and F3: `HOSTILE` and `test_changes_reads_the_same_under` (16 lines) give way to these two tests (14 lines):

```python
def test_changes_reads_the_same_under_a_hooks_environment_and_a_hiding_config(repo, capsys, monkeypatch):
    git(repo, "config", "diff.ignoreSubmodules", "all")
    git(repo, "config", "log.showRoot", "false")
    monkeypatch.chdir(repo / "docs")
    monkeypatch.setenv("GIT_DIR", "nowhere")
    monkeypatch.setenv("GIT_WORK_TREE", "nowhere")
    assert product_docs.main(["changes", "--root", str(repo), "--data", "d.json", "--since", "2000-01-01", "--ref", "main"]) == 0
    out = capsys.readouterr().out
    assert "submodule: no page edited" in out and "root: no page edited" in out, out


def test_changes_refuses_a_shallow_clone(repo, capsys, tmp_path):
    git(repo, "clone", "-q", "--depth", "1", "--branch", "one", repo.as_uri(), str(tmp_path / "s"))
    (tmp_path / "s" / "d.json").write_text(json.dumps(CHANGES))
    assert product_docs.main(["changes", "--root", str(tmp_path / "s"), "--data", "d.json", "--since", "2000-01-01", "--ref", "one"]) == 2
    assert "the clone is shallow" in capsys.readouterr().out
```

10. F4, tool line 8, the end: `-- the items the prose of the pages names, and those it does not`; line 9: `product_docs.py changes --since S [--ref R] [--root D] [--data F]  -- commits merged since S that edit a page of their code, or say "docs: none -- why"`.
11. F4, `mechanisms.json`: tool row, `cost`: `424 nonblank lines of code; one start of the product's program per run, none in `changes`.`; data file row, end of `skip`: `; no tool reads the key `texts`.` (measure 424 again after the round).

Inputs run old against new: my table and `complete` fixtures (only the F2 input changed), fifteen git settings (only F1 changed), the real tree. That fixes 4, 5 and 6 turn the three survivors red is traced, not run: the cap of three mutant runs was spent.

## Answers

- **k1.** Run on my fixtures. No edge of the dispatch is wrong.
  - With a row: 2, 4, 11, 12, 15, 16; in part 1, 3, 9, 10, 13, 14.
  - Right, no row, cheap: the points of F3.
  - Right, no row, leave out: 3 (neither key, absent file, empty or non-object rows), 5 (on a page `same:`, nowhere `not placed yet`), 9 (`git log` fails: exit 2 with git's words, run with a missing tree object), 13 (a word fitting two pages), 16 (0 of 0).
- **k2.** On this repository my own count (`git show --name-status`, one commit at a time over 2162) gives the same 133 commits, difference empty; 28 commits of the range were written before the date and are rightly in it. F7: two pages on one line, a page in backticks, a Markdown link, and `docs: p.md -- x` with `docs: none -- y` are all misses naming the untouched page. F8: a commit with one file is counted.
  - Printed, right: 5a8ffa18, 278ee452, f8494e6e, 48b9eabb, 95a0a3fd: each touches `factory/tools/free/` or `factory/cmd/factory/` outside tests, no page, no `docs:` line.
  - Not printed, right: 2eb68b9b, 92395f09, d5a60a59, 8bbf0502, 4b7e1571: only tests, or folders outside the map.
- **k3.** Right. `ci.commit_of` passes the environment on, while `journal.git_text` drops `GIT_*`, so without the deletion two trees could answer in one run. Changed for a caller, in this process only: a `GIT_DIR` set on purpose is ignored (`--root` is the way); a `safe.directory` given by `GIT_CONFIG_*` is lost, so git refuses and the tool says `ref ... is no commit`: exit 2, loud, a misleading reason, and the same in every tool using `git_text`. Not too narrow. The order (a) to (e) is kept. A word fitting several pages: with one edited it is no miss, with none all are named, as spec 6.4 says.
- **k4.** It holds: the limit is 20 and red is above it, but at 20 CRAP passes only with full coverage. Measured: `changes` 20 at 100 %, CRAP 20.00; next `blocks` 17.00, `split` 15.01. One more branch, or one uncovered line in `changes`, turns the job red. No split is needed; fixes 1 to 11 add no branch to it and keep it covered. The ratchets listed under fixes exit 0 on 1c2353ef too. Not run: `crap_ratchet.py` itself (the whole test set).
- **k5.** Strongest first, yes; expected values stand in the spec. Three mutants, three survivors: F3. Cut: the `HOSTILE` pair (one test does both). Next to cut if needed: `one list empty`. Added: fixes 3, 8 and the shallow clone.
- **k6.** No answer is wrong in the bad direction. Named and described: `free ceiling` (README, "A ceiling"), `journal remind` (free-request, the 7 days sentence), `stop` (both pages say what it does). Unnamed: `knowledge add` and `dashboard page` stand only in the generated block, right; `collect words` is unnamed though the README mentions `factory collect` without the sub-command, right. Too low, visible, as spec 5.4 states: `version`, `journal tickets` in code spans without the program's name.
- **k7.** Every cell compared with the files, not three: stages 10, ceilings 6, knowledge-keys 8, craft-pages 66, all equal. All four are usable tables. One weak spot, from the spec's columns: `stages` shows route ids (`onboard`) the page must explain.
- **k8.** F4. Nothing promises `--write` or a texts listing: grepped `write`, `texts`, `door` in the tool and the three rows; the control `docs:` is found.
- **k9.** No. Old and new tool on 42 pairs (each fixture of the test file under `inventory` and `blocks`): only the two table fixtures differ, as 6.1 asks.

## Seam and class notes

- `complete` counts a word inside an HTML comment, or a phrase whose halves stand on either side of a generated block. Both follow the spec's "prose outside blocks"; session A's pages hold neither. No fix.

class completeness: walked axis 1 (all `git log` readers of both tool folders: `landing.py` pins `--root` in its patch reader; those that read messages only cannot lose files); git settings (15); definition faults of a table row, marked and unmarked; cell types (14); `docs:` line forms; range forms (date, compact date, future, commit, option-like words, shallow, no repository).

## Spot-checks

- Coordinator's layer reproduced: `29 passed`; 133 misses and the last line; `named 11 of 24`, `1 of 8`, `0 of 2`, `12 of 34`; `same: factory/README.md commands`; 425, 138 and 51 lines; complexity 20, 17, 15, 12, 10, 9.

## Trail

- Read whole: the tool, its test, the diff, the N1 verdict, `TESTING.md`. In part: the spec (Revision, sections 1 to 3.1, 5.4, 5.5, 6 to 14), the plan verdict (F and k lines), `ratchets.py`, `journal.py`, `ci.py`, `dispatch.py`, `crap_ratchet.py`, `mutate_once.py`, `siblings.md`, three data tables, session A's two pages.
- Run, scratch `t-11138OFO-3`: `adv.py`, `adv2.py` (fixtures), `ind.py` (own count), `diffold.py` (old against new), `fix.py`, `fix2.py` (the fixes, in clone `fixed`), `mutate_once.py` three times on clone `mut`, coverage of the test file, the ratchets, `gh api .../actions/runs?head_sha=...`: 0.
- One command, a checkout inside my own clone, was refused by the hook `foreign_write`; the clone already stood on 1c2353ef, so none was needed.
- The builder's worktree: status empty, HEAD 1c2353ef.

## Fix round 1, checked by the coordinator (27.12.2026)

Base: the reviewed head 1c2353ef, an ancestor of the fix commit 0ebbb5fc. The fix diff: tool 5 lines for 6, test 22 for 22, two mechanism rows. Border 0: no new function of the tool, branch of logic, state or write path; every changed line is one the `fixes:` list writes.

- fix 1: fixed -- `history`, `"--root"` in the `git log` call
- fix 2: fixed -- `source_of` checks `rows` and `columns` before any mark is read; `table_lines` takes them from the row
- fix 3: fixed -- row `a table row under a mark`
- fix 4: fixed -- `Stock-take` in the page of row `prose over a line break`
- fix 5: fixed -- `ONE`: `docs: none` on the commit that edits its page; a page name inside the reason
- fix 6: fixed -- the date of `old`
- fix 7: fixed -- the `root` commit in `base`; `good 2 of 7`
- fix 8: fixed -- row `no since`
- fix 9: fixed -- the two tests in place of `HOSTILE` and its test
- fix 10: fixed -- the usage lines of `complete` and `changes`
- fix 11: fixed -- `cost` of the tool's row (424, measured), `skip` of the data file's row

- Q1 fit to the spec: a table row with a missing key is exit 2 under any mark
- Q2 silent points: a root commit is counted under `log.showRoot=false`
- Q3 seams: no row moved, no file added
- Q4 class completeness: the verdict's walk stands; one analog outside this node is named below
- Q5 tests: 31; the three surviving mutants are killed (the builder ran each on a scratch copy: rows `merged since the date`, `prose over a line break`, `first that holds decides`)
- Q6 duplication: none added
- Q7 quality: `changes` unchanged at complexity 20, fully covered by the test file; touched functions 4 and 9
- Q9 ratchet raises: none
- Q10 architecture: unchanged
- Q11 role's judgment in code: unchanged
- Q12 one road: unchanged

Run by the coordinator on 0ebbb5fc: `python -B -m pytest forge/tests/test_product_docs.py -q -p no:cacheprovider`: `31 passed in 0.63s`; nonblank lines 424 and 138; `grep -c -i factory` on the tool: 0.

Dropped knowingly:
- the builder's snag (a), a table column title that is no text is quiet while `built` is false: it is exit 2 on the first run after the mark comes off, a table block of a product marked not built shows nothing, and moving the check is new logic for no wrong output;
- the builder's snag (b), a block of a faulty kind that stands on no page is quiet under `blocks`: spec 5.3 gives that fault to `inventory` and `complete`;
- the analog `measure/tools/calibration.py`, whose `git log --numstat` has no `--root`: its weekly window never reaches a root commit, and the calibration tool is outside this node;
- the seam note of the verdict (`complete` counts a word inside an HTML comment or across a generated block): it follows the spec, and no page holds either.

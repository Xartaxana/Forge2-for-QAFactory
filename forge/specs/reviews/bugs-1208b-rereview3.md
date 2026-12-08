# bugs-1208b re-review 3 (t-9580): t-9570 fix diff 9d87978..e84df34 against N3, T1, N4, N5 of t-9579

N3: fit -- judged_trees now returns the git-dir side alone when the work side differs from it and the work side reads as journal.NO_REPO. Measured with the 9d87978 module against e84df34 (Trail 3). From a linked worktree, `--work-tree=<out> checkout HEAD -- .` gives a -> 0 and `add -A` gives c -> 0. From a clone, `checkout HEAD -- .` gives a -> 0. Main's checkout named as the work tree is still refused: `GIT_WORK_TREE=<main> git stash` and `--work-tree=<main> clean -fd` from the clone give a/a, and `--git-dir=<main>/.git --work-tree=<main> checkout -b q` gives b/b. An unknown git dir is still refused: `--git-dir=<out> --work-tree=<out>` gives b/b, `--git-dir=<out2> --work-tree=<out>` gives b/b, and `--git-dir=<main>/.git --work-tree=<out>` gives b/b. A work side git fails on keeps both halves: `--work-tree=<nonexistent> add -A` gives c/c (linked_worktree answers `unknown`, "cannot change to"). That over-refusal is harmless, because git itself fails there (`fatal: this operation must be run in a work tree`, exit 128). It has no row (T2).
sibling the builder names (plain cwd with a named git dir): fit -- from cwd `<out>`: `--git-dir=<clone>/.git checkout -b q` gives b -> 0, `--git-dir=<main>/.git/worktrees/wt checkout -b q` gives b -> 0, `--git-dir=<main>/.git checkout -b q` gives b/b, plain `git checkout -b q` gives b/b (unchanged: git cannot run there), and `git -C <out> --git-dir=<main>/.git add -A` from the clone gives c/c.
T1: fit -- `(export GIT_DIR=<main>/.git); git checkout -b q` -> 0 is in the table. The pop-only-cwd mutant of walk gives b on that row, so the row kills it (Trail 3, M1).
N4: fit -- commit e84df34 names AR-27 ("AR-27 holds: an unknown git dir ... still errs to refusing"). The judged_trees docstring also names it.
N5: fit -- `ASSIGN = re.compile(r"[A-Za-z_]\w*=")` is the one module constant. parse and walk both read it. A grep for the literal `[A-Za-z_]\w*=` over forge/hooks and forge/tools finds only the constant.
tests (Q5): fit_with_fixes -- 5 tuple entries in the existing world's one table, expected values sourced ("dispatch t-9570 edges R1, R2, N1, N2, N3, T1"). At 9d87978 the 3 N3 defect rows fail inside the assert (a, c, a against 0), which is not a collection red. The out/out row (b/b) is a control. The T1 row is green at base, which is right: export scope is existing behaviour that had no row. No duplicate row: wt and clone are distinct cwd kinds, and a and c are distinct letters (only a reaches dirty_paths). Gap: T2.
duplication and consistency: fit -- the no-repository reading is journal.NO_REPO, read through is_main_checkout, the same constant dispatch.py reads. There is no second copy of the string. The tokenizer (parse) only swaps the regex for ASSIGN. The refusal-text builder is untouched. The path resolver is still git_target/path_form.
code quality: fit_with_fixes -- judged_trees is 11 lines with one if: no length or nesting finding, no dead branch, and every result is read. One ordering defect: N6.
architecture: fit_with_fixes -- AR-27 is touched and named. Producer and readers were walked both ways: git_target -> judged_trees -> main_refusal. git_writes (the foreign-root half) is untouched by the diff. Positive control: the main-named work-tree rows still refuse. N6 is a reader-order seam: main_rule now raises before judge for more commands.
VARIETY: fit_with_fixes -- the unmet door of N3 is gone. With journal.py broken, a named-tree git command with no letter now goes to the guard's `not checked` pass instead of to judge (N6). The line is visible, but the stop of the protected-root rule is lost.
one road: fit -- no language, project or case branch. Bash and PowerShell share walk, parse, git_target and judged_trees.
factory node: n/a -- a forge hook.
siblings (another reader of NO_REPO that turns 'no repository' into main): none found -- NO_REPO is read only by journal.linked_worktree (the source), dispatch.worktrees, dispatch.in_main and now judged_trees. The other linked_worktree readers (_io.main_checkout, session_start.linked_kind, journal.linked/words.add) judge the forge's own root, never a path named in an agent's command. Inside foreign_write, main_refusal still reads "no repository" as main for the git-dir side and for a bare plain cwd. That is AR-27 by design, and git cannot run there. Positive control: the grep's 6 hits include the new judged_trees line.
probe: none -- no runner with --root in forge 2 (tool: none yet). In its place, an in-memory comparison of 3 mutants of e84df34 and the 9d87978 module on scratch repos. No tree was edited, and git status printed nothing before and after. Control: the DoD ran green in the same tree.
class completeness: axes walked: work side (main, plain dir, nonexistent, linked worktree, clone, a plain dir equal to the git dir), git-dir side (<main>/.git, <clone>/.git, worktrees/<w>, bare (t-9579), plain dir), cwd (main, worktree, clone, plain dir), naming (option, -C into a plain dir plus git dir, GIT_WORK_TREE=), subcommand (letter / no letter: N6), journal state (loadable / broken: N6), work side git failure (T2).
t-9570 fix diff: fit_with_fixes -- 0 blocking; N6, T2 fix before merge

## Findings

**N6 (fix before merge, not blocking) judged_trees spends a journal call before the letter is known, so a broken journal.py now skips judge for named-tree git commands that have no letter.** foreign_write.py, def judged_trees (the `if work != gd and HIO.tool_module("journal")...` line), called from main_rule for every git subcommand. main_refusal reaches is_main_checkout only after LETTERS gives a letter. Simulation in memory (Trail 4), with journal's import raising and the command `git --work-tree=<prot> rm -r x` from a clone, where `<prot>` is a protected root: judge says refuse. At 9d87978, main_rule returns None and body goes on to judge, which refuses. At e84df34, main_rule raises, guard `warn` exits 0, and judge never runs. The same happens for `--work-tree=<X> status`. The class already existed for letter commands (main_refusal raises the same way), but the diff widens it to rm, mv, apply, merge and every other subcommand. It also adds one `git rev-parse` per named-tree read command. Surface: the order of calls in main_rule. Neighbour walked: the letter commands (pre-existing, same outcome at base). Fix direction (the design is the builder's): run the NO_REPO test only for a subcommand in LETTERS (for example, gate judged_trees' call in main_rule on `c.args[t.i] in LETTERS`), which brings the exposure back to the base's. This is t-9570's fourth and last round, so: proposal, the decision is the Lead's. Either a closing touch inside this node, or a node "bugs-1208b N6/T2: letter-gate judged_trees + git-failure row" with the Lead as owner.

**T2 (fix before merge, not blocking) the edge "a git failure keeps both halves" has no row.** test_hooks.py, test_main_checkout_rule_scratch_clone, the table. By trace: every table row where work != gd has why "" (main) or NO_REPO. So the mutant `if work != gd and HIO.is_main_checkout(work)[1]:` (any failure read as no repository) gives the same answer on every row and survives. On a timeout over main as the work side, that mutant would drop main and let `GIT_WORK_TREE=<main> git reset --hard` from a clone through. Cheap row: `(wt, "git --work-tree=%s add -A" % <tmp_path/nope>, "c")`. linked_worktree answers `unknown` there, the new code gives c, and the mutant gives 0 (trace: [wt] is linked, so None). It goes in the same table, with one sentence of source.

## Seam and class notes

- git_writes (the protected-root half) does not read judged_trees. A plain named work tree is still judged there as a write target, which is right: git writes its files.
- `--git-dir=<main>/.git --work-tree=<out> stash` from main gives a/a. main_refusal reads main's dirt, while git's stash resets `<out>` and writes main's refs/stash. It errs toward refusing, and is not a finding.

## Spot-checks

- Builder: "N3 rows red at 9d87978, green at e84df34". Reproduced for the 3 defect rows. The out/out row and the T1 row are green at both, as controls (Trail 3).
- Builder: "the same line covers a plain cwd with a named git dir". Reproduced (sibling line above).
- Builder (commit axis 1): "dispatch.py reads the same constant". dispatch.py has 2 reads of journal.NO_REPO (worktrees, in_main).
- CRLF: 0 CR in the diff and 0 in foreign_write.py at e84df34. LF is kept.

## Trail

1. `git status --porcelain` -> empty. `git log --oneline -5` -> HEAD e84df34. `git diff --stat 9d87978..e84df34` -> foreign_write.py 14 (+10/-4), test_hooks.py 9 (+7/-2). Read: the full diff and the e84df34 message; foreign_write.py def git_chain, git_target, git_writes, other_repository, main_refusal, main_rule, judged_trees, body, run; _io.py def tool_module, is_main_checkout, guard, main_checkout (head); journal.py NO_REPO, git_text, linked_worktree, linked; dispatch.py worktrees, in_main; session_start.py linked_kind; words.py add; test_hooks.py mr, scratch_clone, test_main_checkout_rule_scratch_clone; the t-9579 verdict.
2. DoD in /home/user/wt/t-9570: `python -B -m pytest forge/tests/test_hooks.py forge/tests/test_irreversible.py -q -p no:cacheprovider -k "foreign or journal or git or wrapper"` -> `76 passed, 249 deselected in 3.34s`.
3. /tmp/claude-0/s/162320899550/scratchpad/t-9580-1/edges.py (base = `git show 9d87978:forge/hooks/foreign_write.py`; M1 = pop only cwd; M2 = N3 branch dropped; M3 = `if work != gd:`), verbatim:
```
wt    base=a  new=0  M1pop=0  M2noN3=a  M3anyw=0 | git --work-tree=D/out checkout HEAD -- .
wt    base=c  new=0  M1pop=0  M2noN3=c  M3anyw=0 | git --work-tree=D/out add -A
clone base=a  new=0  M1pop=0  M2noN3=a  M3anyw=0 | git --work-tree=D/out checkout HEAD -- .
clone base=b  new=b  M1pop=b  M2noN3=b  M3anyw=b | git --git-dir=D/out --work-tree=D/out checkout -b x
clone base=0  new=0  M1pop=b  M2noN3=0  M3anyw=0 | (export GIT_DIR=D/main/.git); git checkout -b q
clone base=a  new=a  M1pop=a  M2noN3=a  M3anyw=0 | GIT_WORK_TREE=D/main git stash
clone base=a  new=a  M1pop=a  M2noN3=a  M3anyw=0 | git --work-tree=D/main clean -fd
clone base=b  new=b  M1pop=b  M2noN3=b  M3anyw=b | git --git-dir=D/main/.git --work-tree=D/main checkout -b q
out   base=b  new=0  M1pop=0  M2noN3=b  M3anyw=0 | git --git-dir=D/clone/.git checkout -b q
out   base=b  new=b  M1pop=b  M2noN3=b  M3anyw=b | git --git-dir=D/main/.git checkout -b q
out   base=b  new=0  M1pop=0  M2noN3=b  M3anyw=0 | git --git-dir=D/main/.git/worktrees/wt checkout -b q
out   base=b  new=b  M1pop=b  M2noN3=b  M3anyw=b | git checkout -b q
clone base=b  new=b  M1pop=b  M2noN3=b  M3anyw=b | git --git-dir=D/out2 --work-tree=D/out checkout -b x
clone base=b  new=b  M1pop=b  M2noN3=b  M3anyw=b | git --git-dir=D/main/.git --work-tree=D/out checkout -b x
main  base=b  new=b  M1pop=b  M2noN3=b  M3anyw=b | git --work-tree=D/out checkout -b q
main  base=a  new=a  M1pop=a  M2noN3=a  M3anyw=a | git --work-tree=D/out stash
wt    base=c  new=c  M1pop=c  M2noN3=c  M3anyw=0 | git --work-tree=D/nope add -A
clone base=b  new=0  M1pop=0  M2noN3=b  M3anyw=0 | git --git-dir=D/clone/.git --work-tree=D/out checkout -b x
clone base=c  new=c  M1pop=c  M2noN3=c  M3anyw=c | git -C D/out --git-dir=D/main/.git add -A
```
Each mutant is killed by a table row: M1 by the T1 row, M2 by the 3 N3 rows, M3 by the GIT_WORK_TREE=/--work-tree=<main> rows. `journal.linked_worktree` on nope/out/main -> ('unknown', "fatal: cannot change to ..."), ('main', 'fatal: not a git repository ...'), ('main', ''). In the scratch worktree, `git --work-tree=<D>/nope add -A` -> `fatal: this operation must be run in a work tree`, exit 128.
4. /tmp/claude-0/s/162320899550/scratchpad/t-9580-1/broken.py (journal import patched to raise, restored after), verbatim:
```
judge: refuse | git --work-tree=D/prot rm -r x
  base main_rule -> None
  new main_rule raises ImportError('journal.py broken (simulated)') (guard warn: exit 0, judge never runs)
judge: pass | git --work-tree=D/prot status
  base main_rule -> None
  new main_rule raises ImportError('journal.py broken (simulated)') (guard warn: exit 0, judge never runs)
```
5. `grep -rn -F 'NO_REPO' forge/hooks forge/tools` -> 6 lines (journal 2, dispatch 2, foreign_write 2: docstring and the check). `grep -rn -F '[A-Za-z_]\w*=' forge/hooks forge/tools` -> 1 (the ASSIGN line). `grep -rn -i -E 're\.(match|fullmatch|compile|search)\(r"\^?\[A-Za-z_\]'` -> 1 (ASSIGN). `git diff 9d87978..e84df34 | grep -c $'\r'` -> 0, `git show e84df34:forge/hooks/foreign_write.py | grep -c $'\r'` -> 0.

# bugs-1208b re-review 2 (t-9579): t-9570 fix diff 63de36c..b3408ba against R1, R2, N1, N2 of t-9577

R1: fit -- main_rule now judges the letter, the branch move and the dirty test on the named place: judged_trees(git_target(...)) gives the work tree (else the chain's tree) and the git dir's checkout (else the chain's tree). Measured from a clone with main dirty: `--git-dir=<main>/.git --work-tree=<main>` with `checkout side` -> b, `stash`, `reset --hard`, `cd <clone> && ... clean -fd` -> a (base 63de36c: None on all four). The clone itself stays allowed (`git checkout -b y` -> None). git_chain has one caller (git_target); git_writes and main_rule both read git_target.
R2: fit -- `GIT_WORK_TREE=<main> git stash` and `git --work-tree=<main> clean -fd` from the clone are rows (-> a; base None). A judged_trees that drops the work-tree half fails both rows (by reading: they leave only the clone).
N1: fit -- a linked worktree naming main, `git --git-dir=<main>/.git --work-tree=<main> checkout -b q`, -> b (base None); plain `git stash` in the worktree stays None.
N2: fit_with_fixes -- `export GIT_DIR=<main>/.git; git checkout -b q` -> b, `(export ...); git ...` -> None, `(export ...; git ...)` -> b. The `env` wrapper form passes, by W-253 and D-31: not a finding. The scope by parenthesis has no row (T1). Whether this is a spelling chase against W-252: see N2-chase.
N2-chase (W-252): fit_with_fixes -- it is a spelling chase in kind: one more way to name a repository, no journal case of a leak behind it, and it names three more spellings in the same breath (`set -a`, `declare -x`, PowerShell `$env:X=`). But W-252's record says what is open: "no further round chases a spelling of a wrapped command", and `export` is no wrapper. It is 4 lines in the ONE walker, next to the existing `cd` carry, with no new reader. Proposal (the decision belongs to the Lead): if the Lead reads W-252 as wrapper-only, the lines stay. Either way, the residual list in parse's docstring is where it stops, and no round goes after `unset`, `set -a` or `declare -x`.
behaviour changes the builder names: fit -- (1) a clone naming itself now passes: `--git-dir=<clone>/.git --work-tree=<clone> checkout -b z` and `--git-dir=<clone>/.git checkout -b z` -> None (base b). This is L-78's own direction. (2) a named bare git dir counts as main: `--git-dir=<D>/bare.git --work-tree=<D>/out checkout -b x` -> b. It errs toward refusing (AR-27) and the builder named it. Not named: N3.
main and plain linked-worktree rows unchanged: fit -- main `git stash` a/a, `git checkout side` b/b, `git -C <clone> checkout -b y2` from main None/None, worktree `git stash` None/None, `--git-dir=.git --work-tree=. checkout -b q` in the worktree None/None.
test_irreversible wrapper_scope: fit -- green in the DoD run (76 passed).
tests (Q5): fit_with_fixes -- 12 rows in the existing world's one table, expected values sourced ("dispatch t-9570 edges R1, R2, N1, N2"). Red at base: rows 4-7 and 9-12 assert inside the body (base 0, an AssertionError, not a collection red). The 3 moved F2 rows are still in the same table. No duplicate row. Gap: T1.
duplication and consistency: fit_with_fixes -- the one resolver holds (grep below). One second copy: the `VAR=` assignment pattern `[A-Za-z_]\w*=` is now written in both parse and walk (N5). Tokenizer: parse only gains env. Refusal-text builder: untouched. Path resolver: git_target uses path_form, and git_writes lowers the result, which is the old norm.
code quality: fit -- judged_trees is 8 lines, git_target 6. main_rule nests for/for/if (3 levels, not over). No dead branch. The result of every new call is read.
architecture: fit_with_fixes -- AR-27 (an unknown never passes) is touched: judged_trees' "the rest errs to refusing" and N3 rest on it. The commit names no AR-n (N4). Producer git_target and its readers git_writes and main_rule were walked both ways. Positive control: `-C <clone>` from main still passes. No producer was removed while a reader stayed.
VARIETY: fit_with_fixes -- an unreadable named work tree refuses, and its door cannot be met (N3). The stop is narrow, but it is a block on a tree git cannot read.
one road: fit -- no language, project or case branch. Bash and PowerShell share walk, parse and git_target. `export` is a POSIX shell word and does nothing in PowerShell, which is named as a residual.
factory node: n/a -- a forge hook.
class completeness: axes walked: naming form (option = and space form, VAR= prefix, export, `env` (out of scope), -C before and after), half named (git dir alone, work tree alone), letter source (b/c that do not read the tree, checkout <branch>, a), cwd kind (main, clone, linked worktree), git dir kind (<X>/.git, bare, worktrees/<w>), work tree kind (a repository, a directory outside any repository: N3), export scope (`;`, `&&` with cd, parenthesis on either side, pipe, unset). Over-refusals in the safe direction: export before a pipe, and `unset GIT_DIR` after an export (-> b). They are notes, not findings.
siblings: none found -- a grep over forge/hooks and forge/tools for git_chain, git_target, git_writes, judged_trees, GIT_DIR and the literal "-C". Every hit outside foreign_write.py is a hook or tool's own git call (secret_scan, session_start, ci, worklist, ratchets, snapshot, rule_cuts), not a reader of an agent's command. Positive control: the hit on def git_chain.
probe: none -- no runner with --root in forge 2 (tool: none yet). Instead, an in-memory comparison ran on scratch repos: the 63de36c module against b3408ba. No tree was edited.
t-9570 fix diff: fit_with_fixes -- 0 blocking; N3, T1, N4, N5 fix before merge

## Findings

**N3 (fix before merge, not blocking) a named work tree outside any repository is judged as the main checkout.** foreign_write.py, def judged_trees. The work-tree half goes to main_refusal. is_main_checkout then reads "not a git repository" as an unknown, which counts as main. Measured (Trail 3) from a linked worktree, with `<D>/out` a plain directory:
- `git --work-tree=<D>/out checkout HEAD -- .` -> base None, new `a`. The door is "run git status; retry on a clean tree", and that door can never be met in `out`.
- `git --work-tree=<D>/out add -A` -> base None, new `c`. The clone gives the same result.
Real git writes `out` and the worktree's own index here, not main. The builder named the change for a bare git dir, but not this one. No forge text or tool uses `--work-tree`: a grep outside foreign_write.py, tests and specs found 0 hits, so the stop is rare. Fix direction (the design is the builder's): judge a work tree that is no repository's checkout through the git-dir side alone. Or name it as a behaviour change and residual. Either way, add one row.

**T1 (fix before merge, not blocking) export scope has no row.** test_hooks.py, test_main_checkout_rule_scratch_clone, the table. The dispatch edge "scoped by parentheses" is new behaviour. A mutant that pushes only cwd onto the stack in walk leaves `(export GIT_DIR=<main>/.git); git checkout -b q` refused, and no row fails (by reading). rows.py holds this row, with 0, but the test does not. Fix: one tuple entry in the same table.

**N4 (fix before merge, not blocking) AR-27 touched, not named.** commit b3408ba message: 0 hits for "AR-". judged_trees errs to refusing on an unknown git dir (AR-27). Fix: name AR-27 in the commit or the hand-back.

**N5 (fix before merge, not blocking) the VAR= pattern is written twice.** foreign_write.py, def parse and def walk: the same `re.match(r"[A-Za-z_]\w*=", ...)` decides what an assignment is. Fix: one module constant that both read.

## Seam and class notes

- export also reaches targets() through Cmd.env: `export GIT_DIR=<protected>/.git; git commit -m x` from a clone is now refused by judge (base: pass). This is the safe direction, and it follows from the commit's own words ("reaches the shared parser").
- `GIT_DIR=<main>/.git/worktrees/wt git checkout -b q` from the worktree -> None, base None. is_main_checkout reads worktrees/<w> as linked, which is right: git moves the worktree's branch.

## Spot-checks

- Builder: "rows red at 63de36c, green at b3408ba". Reproduced with rows.py run from my own `git archive 63de36c` copy (Trail 2). The one BAD line is the `env` row, which is out of scope by W-253 and D-31.
- Builder: "git_chain has one caller". grep finds def git_chain and one call, in git_target. Positive control: the def hit.
- CRLF: 0 CR in the diff and 0 in the base file. LF is kept.

## Trail

1. `git status --porcelain` -> empty. `git log --oneline -4` -> HEAD b3408ba. `git diff --stat 63de36c..b3408ba` -> 2 files, 62+/26-. Read: the full diff; foreign_write.py def norm, path_form, git_chain, git_target, git_writes, parse, walk, usable, judge, the LETTERS helpers, other_repository, main_refusal, main_rule, judged_trees; _io.py def is_main_checkout, dirty_paths; owner-words.yaml W-252, W-253, D-31; COORDINATOR.md Cost of a mechanism; test_irreversible.py wrapper_scope.
2. DoD in /home/user/wt/t-9570: `python -B -m pytest forge/tests/test_hooks.py forge/tests/test_irreversible.py -q -p no:cacheprovider -k "foreign or journal or git or wrapper"` -> `76 passed, 249 deselected in 4.49s`. Then rows.py, copied to /tmp/claude-0/s/162320899550/scratchpad/t-9579-1 over `git archive 63de36c forge`: 18 OK and 1 BAD (`env GIT_DIR=... GIT_WORK_TREE=... git checkout -b q`: want b, new 0).
3. /tmp/claude-0/s/162320899550/scratchpad/t-9579-1/edges.py (D = scratch dir), verbatim:
```
wt    base=0  new=a  git --work-tree=D/out checkout HEAD -- . | run git status; retry on a clean tree / git status failed: fatal: not a git repository
wt    base=0  new=c  git --work-tree=D/out add -A
clone base=0  new=a  git --work-tree=D/out checkout HEAD -- .
wt    base=0  new=0  GIT_DIR=D/main/.git/worktrees/wt git checkout -b q
clone base=b  new=b  git --git-dir=D/bare.git --work-tree=D/out checkout -b x
clone base=b  new=0  git --git-dir=D/clone/.git checkout -b z
clone base=0  new=a  GIT_DIR=D/main/.git git stash
clone base=0  new=b  export GIT_DIR=D/main/.git; unset GIT_DIR; git checkout -b q
clone base=0  new=b  export GIT_DIR=D/main/.git && cd D/wt && git checkout -b q
clone base=0  new=b  (export GIT_DIR=D/main/.git; git checkout -b q)
clone base=0  new=b  export GIT_DIR=D/main/.git | git checkout -b q
main  base=b  new=b  git --git-dir=.git --work-tree=. checkout side
wt    base=0  new=0  git --git-dir=.git --work-tree=. checkout -b q
E10 fw_base pass / foreign_write refuse
```
4. `grep -rn -i -e '"-C"' -e "git_chain\|git_target\|git_writes\|judged_trees" -e GIT_DIR forge/hooks forge/tools` -> foreign_write.py: 1 def git_chain, 1 call, plus own-git-call hits in 7 other files. `grep -rn -e "--work-tree\|GIT_WORK_TREE\|export GIT_DIR"` outside specs, tests and foreign_write.py -> 2 hits, env keep lists (_io.py, secret_scan.py). `git diff ... | grep -c $'\r'` -> 0. `git show b3408ba -s --format=%B | grep -c AR-` -> 0.

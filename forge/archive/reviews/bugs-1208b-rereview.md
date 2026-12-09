# bugs-1208b re-review (t-9577): t-9570 fix round c5e7d06..2f89332 against F2, F8 of t-9575

F2: not fixed (partly) -- every naming form (--git-dir/--work-tree, = and space form, GIT_DIR=/GIT_WORK_TREE= prefix, alone or with -C, `cd X &&`) now refuses the letters that do not read the tree (checkout -b, switch, add -A, commit). But a named main checkout is still judged by the cwd clone wherever main_refusal reads the tree (checkout <branch>, the dirty test of letter a). Measured: `git --git-dir=<main>/.git --work-tree=<main> checkout side` and `... stash` from a clone pass, and git moves main's HEAD / stashes main's changes (R1).
F8: fixed -- `git -C <clone> checkout -b y2` replaces the no-power half (base `b`, new None), and the repeated `got(c, "git checkout side") is None` is gone.
t-9570 fix round: blocker -- 1 blocking (R1, failure_class: capability); R2 fix before merge
tests (Q5): fit_with_fixes -- the F2 rows are red at c5e7d06 (None[1], TypeError in the row body, not at collection) and green at 2f89332; no row for a --work-tree-only or GIT_WORK_TREE-only form (R2)
duplication and consistency: blocker -- main_rule reads --git-dir/--work-tree a second way (git_chain plus "is any raw set"), next to git_writes (foreign_write.py, def git_writes), whose docstring calls it "The ONE target-tree resolver". This partial second reading is why letters and the dirty test still see the cwd tree (R1). Grepped: git_chain|main_refusal over the repo; tokenizer (parse) and path resolver (path_form, norm) are untouched by the diff
code quality: fit -- 3 lines changed, no new function, no dead branch; `raw` is now read; default tuple `("", {}, 0)` keeps the any() call safe (and it is only evaluated when tree is set)
architecture: fit -- AR-27 named in the commit title; one producer (git_chain raw) and one reader (main_rule) walked; no second form of output; the refusal text is unchanged
VARIETY: fit -- an unknown repository errs toward refusing: a named clone2 from a clone is refused `b` (over-refusal, the safe direction). No silent pass on an unknown value was added; R1 is a known value read on the wrong tree
one road: fit -- no language, project or case branch added; the change applies to every shell (Bash/PowerShell alike, through walk/parse)
factory node: n/a -- forge hook, not a factory node
class completeness: axes walked: naming form (=, space, prefix, `env X= git`, `export X=;`, `cd X &&`, -C before/after), single option (--work-tree or GIT_DIR alone), letter source (tree-free b/c vs tree-reading checkout <branch> and letter a), cwd kind (clone, main, linked worktree), empty value (`GIT_DIR=`: git exits 128, no gap). Gaps: R1 (in scope), N1 and N2 (out of scope, proposed nodes)
siblings: none found -- git_chain has two callers (git_writes passes env and keeps raw; main_rule), main_refusal has one (main_rule); the grep also hit the defs (positive control)
probe: none -- no runner with --root in forge 2 (tool: none yet). Instead, an in-memory comparison ran on scratch repos: the c5e7d06 main_rule body, rebuilt over the same fw functions, against 2f89332. No tree was edited

## Findings

**R1 (BLOCKS, failure_class: capability) a named main checkout is still judged by the clone's tree in the tree-reading letters.** foreign_write.py:559-561. The fix keeps `tree` = the -C/cwd tree and only drops `root`. So main_refusal still runs `LETTERS[sub](rest, tree)` and `HIO.dirty_paths(ss.git, tree)` on the clone while git writes main. Measured with main dirty, clone clean (Trail 3, 4):
- `git --git-dir=<main>/.git --work-tree=<main> checkout side` from the clone -> new None (also None with the GIT_DIR=/GIT_WORK_TREE= prefix). `side` is no local branch of the clone, so checkout_letter gives None. Real git moves main's HEAD: `Switched to branch 'side'`, `main branch now: side`.
- `... stash`, `... reset --hard`, `... clean -fd` from the clone -> new None, while `git stash` in main gives `a`. Real git stashes main's changes: main dirty count goes to 0, `stash@{0}: WIP on side`.
This is the dispatch edge "every way of naming the repository ... from a clone into main is refused", and the same cause F2 named ("judges the cwd clone while git writes the main checkout"). It is not a regression of this batch: c5e7d06 and the pre-t-9570 base also pass these forms, and t-9575's F2 measured only `checkout -b`. Fix direction (the design is the builder's): judge the repository git resolves, from the resolver git_writes already has, not the cwd tree, for the letter and the dirty test. A row per letter source: `checkout side` and `stash` with the named dirty main. Taking the coordinator's exit instead (moving R1 to a node with an executor, as a pre-existing gap) is the Lead's decision, not this verdict's.

**R2 (fix before merge, not blocking) half of the any() has no row.** test_hooks.py:1615-1617. All three F2 rows set --git-dir or GIT_DIR. A mutant `raw["--git-dir"]` in place of `any(raw.values())` survives (by reading: rows 1 and 2 carry --git-dir, row 3 is --git-dir alone). `--work-tree=<main> checkout -b q` from a clone is refused by the code (Trail 3: new `b`), yet no row holds it. Fix: make one tuple entry `GIT_WORK_TREE=<main> git checkout -b q` (same loop, no new world).

## Seam and class notes

- N1 (proposed node, owner: the Lead opens it with an executor for foreign_write): from a linked worktree, `git --git-dir=<main>/.git --work-tree=<main> checkout -b q` (also the prefix form) passes at c5e7d06 and at 2f89332. is_main_checkout(wt) is False, so it is the same wrong-tree cause as R1. The dispatch keeps linked-worktree rows unchanged, so it is out of this round. A fix to R1 that judges the resolved repository closes it too.
- N2 (proposed node, same owner): `env GIT_DIR=<main>/.git GIT_WORK_TREE=<main> git checkout -b q` and `export GIT_DIR=<main>/.git; git checkout -b q` pass in both trees. parse (foreign_write.py, def parse) reads only leading VAR= words, so head is `env`, and an exported variable is never carried. The surface is the shared tokenizer, so git_writes, the ONE resolver, misses it too. PowerShell `$env:GIT_DIR=` is the same surface.
- Over-refusal: from a clone, a named clone2 is refused `b` and named "the main checkout". This errs toward refusing (main_refusal docstring). It is a note, not a finding.

## Spot-checks

- Builder's claim "red-before at c5e7d06 was a TypeError (None) on the F2 row": reproduced. Old body: None on all three loop rows (Trail 3), so `None[1]` raises TypeError inside the test body. That is a real red, not a collection error.
- F8 base power of the new y2 row: old `git -C <clone> checkout -b y2` from main -> None at c5e7d06 (the clone exemption). t-9575 Trail 3 records `b` at the pre-t-9570 base, so the row kills a lost exemption.
- Controls unchanged: `git checkout side` in main old b / new b, `git stash` in dirty main old a / new a, plain `git checkout -b y` in the clone None / None.
- CRLF: CR count 0 in the diff and 0 in the base file; the LF form is kept.

## Trail

1. `git log --oneline -3; git status --porcelain; git diff --stat c5e7d06..2f89332` -> HEAD 2f89332, status empty, 2 files, 8 insertions, 5 deletions. The full diff and foreign_write.py def git_chain, def other_repository, def main_refusal, def main_rule, def parse, and the LETTERS helpers were read. _io.py def is_main_checkout, def main_checkout, def dirty_paths were read. test_hooks.py fixtures mr, scratch_clone, run, mkrepo and test_main_checkout_rule_scratch_clone were read.
2. DoD in /home/user/wt/t-9570: `python -B -m pytest forge/tests/test_hooks.py -q -p no:cacheprovider -k "foreign or journal or git"` -> `70 passed, 232 deselected in 14.68s`.
3. Scratch comparison /tmp/claude-0/s/162320899550/scratchpad/t-9577-1/probe.py and probe2.py (built with test_hooks' mkrepo, main dirty). Verbatim rows (D = scratch dir):
```
clone old=None new=b    git --work-tree=D/main checkout -b q
clone old=None new=b    GIT_WORK_TREE=D/main git checkout -b q
main  old=None new=b    git -C D/clone --git-dir D/main/.git checkout -b q
clone old=None new=None env GIT_DIR=D/main/.git GIT_WORK_TREE=D/main git checkout -b q
clone old=None new=None export GIT_DIR=D/main/.git; git checkout -b q
clone old=None new=None git --git-dir=D/main/.git --work-tree=D/main stash
clone old=None new=None git --git-dir=D/main/.git --work-tree=D/main reset --hard
main  old=a    new=a    git stash
wt    old=None new=None git --git-dir=D/main/.git --work-tree=D/main checkout -b q
clone old=None new=b    git --git-dir=D/clone2/.git --work-tree=D/clone2 checkout -b q
clone old=None new=None git --git-dir=D/main/.git --work-tree=D/main checkout side
clone old=None new=b    git --git-dir=D/main/.git --work-tree=D/main switch side
clone old=None new=c    git --git-dir=D/main/.git --work-tree=D/main add -A
```
4. Real git effect, scratch repos, /tmp/claude-0/s/162320899550/scratchpad/t-9577-1/measure.py -> `checkout side: M f / Switched to branch 'side'`, `main branch now: side`, `stash: Saved working directory and index state WIP on side`, `main dirty count: 0 stash list: stash@{0}: WIP on side: fe85eee b`. Empty `GIT_DIR=`: `fatal: not a git repository: ''`, rc=128.
5. `grep -rn -i "git_chain\|main_refusal" .` -> 5 code hits, all in foreign_write.py (2 defs, 3 calls), plus 1 prose hit in a recon doc.

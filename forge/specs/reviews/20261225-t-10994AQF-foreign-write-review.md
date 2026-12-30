# Review t-10994AQF: foreign_write.py, main-checkout rule (L-642XKW), commit 53a1a4a2 and fix-round plan F1-F5

code: blocker -- 53a1a4a2 fixes L-642XKW but opens the main checkout after a failed cd, `cd -` and popd (findings 1-3)
plan: blocker -- F1 as written still opens main (finding 1) and refuses the L-642XKW commands again when the call starts in main (finding 2); failure_class: spec
E1: fit -- a tree in no repository passes; P1-P5 pass; killed when any git error is read as "not main" or `at` is `tree`
E2: fit -- a clone and an absent directory in it pass
E3: fit_with_fixes -- (c) holds; checkout of a branch in an absent subdirectory passes (F3), and (a) and the changed-files hint read the absent path (finding 4)
E4: fit_with_fixes -- the named literal forms are refused; `cd /nonexistent; git -C m commit` from main's parent is not (finding 1)
E5: fit -- a junk `.git` is refused with git's error
E6: fit_with_fixes -- behaviour kept (measured), but no row holds it: a mutant survived (finding 5)
E7: fit -- linked worktrees pass, rows of test_main_checkout_rule
F1: blocker -- wrong both ways, findings 1 and 2; replace with the rule below
F2: fit_with_fixes -- P alone is right when the command's directory exists; when it does not, an absolute `-C` must not be refused for L, and a relative one must be resolved against L (finding 1, 2)
F3: fit_with_fixes -- right for the letter; extend to the dirt check, the hint and `..` pathspecs (finding 4)
F4: fit_with_fixes -- too narrow: it covers only a call that first cds to an EXISTING plain directory (finding 2)
F5: fit -- as today; no change needed

Notation: M = main checkout, X = its plain parent directory (M = X/m), P = a plain directory, CI = `git commit --allow-empty -m x`. "Real" = the command run by bash in a throwaway world, M's HEAD, branch, stash, index and status compared before and after.

## Findings

1. **F1's L ("last directory of the walk that exists") is not where the shell stands. Blocks. Errs green.** The walk assumes every cd worked, so a later cd is resolved from the wrong place. Each of these passes in 53a1a4a2 AND under F1, was refused before round 1, and really commits to M:
   - cwd M/sub: `cd P/gone; cd ..; CI` (walk ends in P, which exists)
   - cwd X: `cd /nonexistent; cd m; CI`
   - cwd X: `cd /nonexistent; git -C m commit --allow-empty -m x`, same with `--git-dir=m/.git`
2. **F1 refuses the legal scratch commands again. Blocks. Errs red.** From cwd M (where a main session's calls start) F1 gives a letter to commands 53a1a4a2 passes and that never touch M:
   - `mkdir -p P/n && cd P/n && git init -q && CI`
   - `git init -q P/n && cd P/n && CI`
   - `git clone -q M P/n && cd P/n && git checkout -b y`
   - `git worktree add -q -b w2 P/n && cd P/n && CI` (the road door (b) itself recommends)
   - `cd /nonexistent; git init -q P/r2; git -C P/r2 commit --allow-empty -m x` (absolute -C)

   Cause: the plan says the walker does not know `&&` from `;`. The tokens do carry it (`tokens`, `op_at`); only `events` drops it. After `cd D &&` a failed cd never reaches git, so row R7 (`cd /nonexistent && git commit` -> c) asserts a refusal that protects nothing. It must become a pass row.
3. **`cd -`, popd, and a cd in a pipe or background. Blocks. Errs green, new in round 1 (all refused at d1848f6e when P is plain).** From cwd M, each really commits to M and passes in 53a1a4a2 and under the plan: `cd P && cd - && CI`; `pushd P && popd && CI`; `cd P | cat; CI`; `cd P & CI`. `new_cwd` leaves the base at P for `-`; popd is not in `CD`. In PowerShell, `chdir M; git commit -m x` and `Push-Location M; ...` from P now pass: neither word is in `CD`.
   For the plan's `siblings:` question: L as defined does not hold for popd. It does hold for a subshell, provided the shell track is pushed and popped with cwd (`(cd /nonexistent; CI)` from M is refused, `(cd P); CI` too).
4. **F3 stops at the letter. Fix before merge.** `main_refusal` calls `dirty_paths(ss.git, tree)` and `main_rule` returns `tree` for `changed_line`, both the absent path:
   - cwd M, CLEAN: `mkdir newsub && cd newsub && git reset --hard` is refused (a) with "cannot change to .../newsub" and the door "retry on a clean tree", which is already clean. Errs red, before and after round 1.
   - the R3 refusal loses its "changed in ..." line (L-625EVD), since git cannot run in newsub.
   - `mkdir newsub && cd newsub && git add ../sub` gets no letter (`isdir("newsub/../sub")` is False while newsub is absent). Joining it to P still errs green: normalise it against the walk's tree.
5. **E6 has no row. Fix before merge.** Mutant `if not main or (NO_REPO in why or other_repository(at, known))`, dropping `known and`, survived test_main_checkout_rule_tree_not_there. By reading, no other row judges a plain directory with no root (test_hooks.py:1973 uses an absent path, whose error is not NO_REPO). Behaviour today is right: P, root None, `git commit -m x` -> c.
6. **Docstrings. Fix before merge.** `main_refusal` lists `cd <absent>;` as a residual (to be removed) and `cd $VAR` but not `git -C $VAR`. The module docstring's rule 3 does not say that a tree in no repository passes, nor its residuals. Name those listed under Residuals below.

## The builder's points (iii)

- **`cd $R && git commit` from P with R = M (also `git -C $R commit`): acceptable named residual, do not close.** The module docstring already says a variable errs green, and from a clone or worktree the same command passed before round 1. Closing it would refuse `T=$(mktemp -d); cd $T && git init && CI` from P, the exact legal shape of L-642XKW, because the hook cannot tell the two apart. It is newly green from P only; name both forms in the docstring.
- **`git --git-dir=M/.git reset --hard` from P on a clean M: acceptable, and not new.** d1848f6e passes it too (measured). `reset --hard HEAD~1` moves M's branch both this way and from inside M; that is the letter's own rule, outside this review.

## The fix: replaces F1, F2 and F4, extends F3

File forge/hooks/foreign_write.py. A working prototype diff on 53a1a4a2 is `/tmp/claude-0/s/045743435767/scratchpad/t-10994AQF-c1/proto.diff` (sha256 f68b6f30...); the rule in words binds, the prototype is an aid.

- **A. `events`, `end`**: a segment also carries the operator that ended it, appended as the LAST element (`("seg", words, reds, op)`). dispatch.py and retro.py read `fw.events` by index and are unaffected (dispatch.py:671, retro.py:160 read).
- **B. `walk`**: keeps its yield and its base, so `targets` (protected roots) does not change; test_hooks.py:1959 reads the base as the last element. The same single walker additionally gives main_rule a SHELL TRACK: where the shell stands if every cd to an absent directory fails.
  - cd to a literal directory that exists, resolved against the track: the track moves there. Absent, or a variable or `~`: it stays.
  - `cd -` returns to the previous directory; pushd/Push-Location push, popd/Pop-Location pop; chdir counts as cd. These extra words serve the track only, not `CD`.
  - a cd ended by `|` or `&`, or preceded by `|`, does not move it.
  - `(` saves it and `)` restores it, with cwd and env.
  - HELD: after a cd to an absent directory ended by `&&` and not preceded by `||`, the track is not judged while the segments are joined by `&&` or `|`. While held, further cds do not move it. Any other operator, or a `)`, ends the hold.
- **C. `main_rule`**: judges `git_target(args, base, env)` and, when the track is not held and differs from the base, also `git_target(args, track, env)`. Re-resolving the whole command makes a relative `-C`/`--git-dir` land in M and leaves an absolute one alone. Each resulting tree goes through `judged_trees` and `main_refusal` with P as in round 1.
- **D. Door**: a refusal that comes only from the track while the base is absent says: "if an earlier cd fails, this command runs in the main checkout: join them by &&, or use git -C <dir>". "Name your files" would mislead there.
- **E. F3**: `commit_word` runs in `existing_dir(tree)`; `broad` also tests `isdir(path_form(p, tree))`; `dirty_paths` reads `at`; the tree returned for `changed_line` is the existing directory.

Test rows, in test_main_checkout_rule_tree_not_there (one table, one world; roots passed as now):

| row | cwd | command | want |
|---|---|---|---|
| R6 | M | `cd /nonexistent; CI` | c, door D |
| R7 -> P9 | M | `cd /nonexistent && CI` | 0 |
| R8 | M | `mkdir newsub && cd newsub && git checkout side` | b |
| R9 | M/sub | `cd P/gone; cd ..; CI` | c |
| R10 | X | `cd /nonexistent; git -C m commit -m x` | c |
| R11 | M | `cd /nonexistent && git init -q; CI` | c |
| R12 | M | `true \|\| cd /nonexistent && CI` | c |
| R13 | M | `cd P && cd - && CI` | c |
| R14 | M | `pushd P && popd && CI` | c |
| R15 | M | `cd P \| cat; CI` | c |
| R16 | M | `cd /nonexistent && cd P; CI` | c |
| R17 | P, root None | `git commit -m x` | c |
| P6-P8 | M | as the plan has them | 0 |
| P10 | M | `git clone -q M P/n && cd P/n && git checkout -b y` | 0 |
| P11 | M | `cd /nonexistent; git -C P/r2 commit -m x` | 0 |
| P12 | M, clean | `mkdir newsub && cd newsub && git reset --hard` | 0 |

If the row budget binds, cut weakest first: P8, P7, R15. R17 calls main_rule without a root, so it is one assert beside the table.

**Read against the same question.** I ran the prototype on 74 commands beside d1848f6e, 53a1a4a2 and the plan taken literally:

| version | changes M but passes | leaves M alone but refused |
|---|---|---|
| d1848f6e | 6 | 31 |
| 53a1a4a2 | 32 | 6 |
| plan F1-F5 | 20 | 19 |
| proposed | 8 | 8 |

The set was chosen to probe weak spots: the counts compare versions, they are not rates. Two of the last 8 refusals are right (`git add .` and `git add ../sub` from newsub had nothing to add). The first draft had two holes found this way (`cd -` with `&&`; R16), both closed in the text above. Existing tests on the prototype: 103 passed (test_hooks and test_irreversible, narrowed by -k). Complexity: `step` 17, `main_rule` 18, ceiling 20.

**Residuals of the proposed rule, to be named in the docstring**
- Errs green: a variable (3 of the 8); `reset --hard HEAD~1` on a clean M (2, letter rule); a skipped cd to an existing directory, `false && cd P; CI`; a symlink made by the same call; a wrapper head, `command cd M && CI`. The skipped cd stays because refusing it would refuse `mkdir -p P/d && cd P/d; ...` whenever P/d already exists.
- Errs red: from M, `mkdir -p P/n; cd P/n; git init -q; CI` with `;`, newlines, `|| exit 1` or `set -e`. This is deliberate: when the mkdir or clone fails the commit does land in M (real: `mkdir P/q/z; cd P/q/z; git init -q; CI` with P/q absent). Door D gives the way out. Also `T=$(mktemp -d) && cd $T && ...` from M, refused before too.
- Errs red, E3: a repository or worktree created INSIDE M by the same call.

## Seam and class notes

class completeness: walked cd, pushd/popd, `cd -`, subshell, -C (relative, absolute, absent), --git-dir, GIT_DIR= prefix and export, --work-tree, variable, symlink, PowerShell names, and the separators `&&` `||` `;` newline `|` `&`; what stays open is named above. `~` read in code only (`usable`), same class as a variable.
one road: fit -- no language, project or case name enters a shared mechanism; `NO_REPO` comes from journal.py
factory node: none -- a forge hook, not a factory node; the header says so in `otherwise:`
otherwise: fit_with_fixes -- unknown main -> judged as today (P, root None -> c); other git error -> refused (junk .git); unresolvable cd word -> track stays (`cd $R`); unlisted separator -> ends the hold, i.e. refuses
VARIETY: fit -- a refusal costs one call and names a door; no stage stops. AR-27 (an unknown never reads as a pass) is the invariant touched; the commit message does not name it, the next one should
tests: fit_with_fixes -- 2 of 3 mutants killed, the E6 row is missing (finding 5); builder's P2 uses `checkout -b y` instead of `checkout main`, rightly: the latter got no letter on the old code, so it is not red before; the changed scratch_clone rows follow E1
DUPLICATION AND CONSISTENCY: none found: grepped `NO_REPO`, `is_main_checkout`, `other_repository`, `existing_dir` over forge/*.py; the round reuses journal's constant. The fix must keep one walker (B)
CODE QUALITY: fit -- main_refusal complexity 11, existing_dir 3; no function over 60 lines
ratchet raises: none in the diff (two files changed)

## Spot-checks

- Builder's layer rerun: `25 passed, 366 deselected in 5.11s`. `ci.py --local` rc 0 not rerun, taken from the builder.
- Builder's claims (i), (ii), (iii) reproduced; the reset form is not new.
- `similar:` and `friction:` lines of the builder: not attached to the dispatch, not checked.

probe 1: `NO_REPO in why` -> `why`: control 1 passed, outcome: killed (the bad/.git row)
probe 2: `known and` dropped: control 1 passed, outcome: survived (finding 5)
probe 3: `at = existing_dir(tree) if known else tree` -> `at = tree`: control 1 passed, outcome: killed (row P1)

All by `forge/tools/mutate_once.py --root /home/user/wt/t-10994AQF`, test `forge/tests/test_hooks.py::test_main_checkout_rule_tree_not_there`; `git status --porcelain` empty before and after.

## Trail

Read: foreign_write.py whole; _io.py checkout functions; journal.py 205-260; test_hooks.py 1840-1975; both headers. Matrix: `python -B matrix.py` in `/tmp/claude-0/s/045743435767/scratchpad/t-10994AQF-c1`, output `out2.txt` (columns: real, d1848f6e, 53a1a4a2, plan, proposed). Hook probes went through `fw.main_rule` on throwaway repositories there, never the live main checkout.

# t-10919EVD: review of t-10915EVD, the ready command (L-625EVD, Node B)

Diff `808af92f..d5cee7e1`, tree /home/user/wt/t-10915EVD. "Block" below = fix before merge.

## Verdict lines

- forge/hooks/foreign_write.py: blocker -- F1: a call refused before now passes; F2: a ready line commits another file or another tree
- forge/tools/worklist.py: fit -- no value accepted before changes (Q3); "done" names the right commit
- forge/tests/test_hooks.py: fit_with_fixes -- F2: one row pins a line that fails when pasted; F7: a surviving mutant
- forge/tests/test_worklist.py: fit_with_fixes -- F7: a surviving mutant
- fit to the spec: blocker -- "It refuses exactly what it refuses now" is broken by F1
- tests: fit_with_fixes -- F7
- one road: fit -- no language, project or case name in the shared code; PowerShell quoting was dropped by the Lead
- factory node: n/a -- no file under factory/ is touched
- architecture: fit_with_fixes -- the refusal road is touched (AR-27, an unknown errs to refusing); F1 breaks it. The commits name no AR-n
- VARIETY: fit_with_fixes -- an unknown value lets the call pass (F1)
- DUPLICATION AND CONSISTENCY: none found: grepped `porcelain|"-z"|--grep|show-prefix|shlex.` over forge/tools, forge/hooks, forge/board. `_io.dirty_paths` only counts, and `journal.git_text` is reused; no other parser of `status -z`
- CODE QUALITY: fit -- no function over 60 lines or 3 nesting levels in the added code; no dead branch found
- class completeness: axis 1 walked. foreign_write (a), (b), the pane refusal and the protected-root refusal are unchanged and get no ready line (the statement covers (c) only); worklist source, doc, goal and done walked. Neighbours of the input surface walked: strange names, directory change, environment, options, index states, operations in progress
- failure_class: capability (F1, F3, F4, F5); spec for F2 (the rulings cover `-C`, not `cd` or `GIT_DIR=`)

## Findings

**F1. Block. An error inside the new code turns the refusal into a pass.** foreign_write.py, `main_rule`, the call of `ready_line`. `journal.git_rc` catches only OSError and SubprocessError, and the hook's guard has policy `warn`, so any other exception exits 0. Same input to both versions:

| command | base | new |
|---|---|---|
| `git add -A '<lone surrogate U+D83D>'` | exit 2, refused | exit 0, `not checked: own error: UnicodeEncodeError` |
| `git add -A 'a<NUL>b'` | exit 2, refused | exit 0, `own error: ValueError('embedded null byte')` |

Such names are rare, but any later error in these 50 lines opens the guard the same way.
Fix: in `main_rule`, compute the ready line under `try/except Exception` with `""` as the result; add one row with a lone surrogate.

**F2. Block. After `cd`, or with `GIT_DIR=`/`GIT_WORK_TREE=` before git, the line names files relative to a directory the person is not in.** The refused call never ran, so its `cd` never happened; the shell still stands in the payload's cwd. Run in temp repositories:

- cwd = a linked worktree, `cd <main> && git commit -am x`, a.py dirty in both. Line: `git add -- a.py && git commit -m <msg> -- a.py`. Pasted: exit 0, it commits the worktree's a.py on `w/x`; main's a.py stays dirty.
- cwd = repo root, `cd d && git commit -m x -- 'ab*.py'`, ab.py dirty in both places. Pasted: it commits the root's `ab.py`; `d/ab.py` stays dirty.
- `cd d && git add .`: exit 128, `pathspec 'n.py' did not match any files`.
- `GIT_DIR=<r>/.git GIT_WORK_TREE=<r> git add -A` from `d`: line `git add -- a.py`; exit 0, the root's a.py is not staged.

The row `cd d && git add .` -> `git add -- x.py ../u` in READY pins the failing text. The commit title says "the ready line runs when pasted".
Fix: when the walker's base differs from the payload's cwd, start the line with `cd <quoted base> && `; when `c.env` is not empty, give no line. Correct that row.

**F3. Block. `git rm --cached f` then `git commit -m x`: the line undoes the removal.** `ready_files`/`dirty_entries`. Line: `git commit -m <msg> -- a.py`. A partial commit takes the file from disk. Run: with a.py edited after the removal, the pasted line committed `M a.py`, so the content the person was taking out of git went in (a secret file is the typical case). With no edit: exit 1, nothing to commit.
Fix: no ready line when an entry is `D ` and the file still exists on disk (`os.path.lexists`).

**F4. Block. The line drops options that change what the command does.** Run:

- `git commit -a --dry-run` -> a line that really commits.
- `git add -n .` -> a line that really stages; `git add -N .` -> stages the content.
- `git commit --amend --no-edit` -> a line that makes a new commit.

By reading, not run: `--fixup=<c>`, `--squash=<c>` and `-p` fall in the same class.
Fix: no ready line when the call carries one of these (for `add`: `-n`, `--dry-run`, `-N`, `--intent-to-add`, `-p`, `-i`, `-e`; for `commit`: `--dry-run`, `--amend`, `--fixup`, `--squash`, `-p`, `--interactive`).

**F5. Block. The hook refuses some of its own ready lines.** I fed every printed line back to `main_rule`. Refused again with (c):

- a name with `[`, `*` or `?`: `git add -- '[id].py' i.py`. Git also reads `[id].py` as a pattern, so with only that name kept the line can take `i.py` too (by reading).
- an untracked nested repository and a moved submodule: `git add -- sub` (`broad` sees a directory).

The person gets the same refusal twice.
Fix: give no line when `broad(name, tree)` is true for any offered name; one row.

**F6. Not blocking alone, fix in this round. Cherry-pick.** See Q4.

**F7. Not blocking alone, fix in this round. Two load-bearing conditions have no row.**

- `if not all(map(usable, opts))` replaced by `if False`: 11 passed, survived. Add the row `git -C "$D" add -A` -> no line; my run confirms the code is right.
- `and not there(goal)` removed in `read_forms`: 6 passed, survived. This condition alone keeps an accepted `--goal` unchanged when both `<p>` and `forge/<p>` exist. Add that row.

Room for the rows: the `git add '*.py'` row and the `git add d/` row check the same path filter; the weaker is `git add d/`.

The builder counts 69 code lines of 70, so F1 to F6 will pass the limit. Raising it is the Lead's decision. F3, F4 and F5 are all "no line when unsure" and can share one condition.

## Answers

**Q1. No.** Every condition that decides a refusal is unchanged, but F1 makes two inputs pass. The other error cases keep exit 2 with the old text, run through the hook's guard:

| case | base | new |
|---|---|---|
| git absent, add and commit | 2 | 2 |
| `git status` sleeping 20 s | 2 in 0.1 s | 2 in 5.1 s |
| a 300,000-character argument | 2 in 3.9 s | 2 in 3.3 s |
| lone surrogate in the commit message | 2 | 2 |

A file name that is not utf-8 and a missing `cd` directory still give a refusal and no line. By reading, the worst wait on a commit is three calls of 5 s.

**Q2. Yes when the shell already stands in the judged tree and the index holds no special state; otherwise F2, F3, F5.** Pasted, with `<msg>` replaced by a word:

| refused call | result |
|---|---|
| `git commit -m x -- d/`, untracked file inside | commits only `d/n.py`; `u` stays untracked |
| rename plus edit | commits the rename, tree clean |
| staged removal; file deleted on disk | commits the deletion |
| `git -C d commit -am x` | commits `d/a.py` |
| nested repository, submodule | git accepts the line, the hook does not (F5) |

A space, a quote and Cyrillic are covered by the builder's rows and the builder's shell test; I did not run them again. My own case for them printed no line, correctly: `commit -a` leaves untracked files out.

**Q3. No accepted value changes.** I judged 22 values with the old checks, then after `read_forms`. Changed from refused to accepted: `--doc forge/f.md`, `--goal f.md`, and `--doc forge/none` when a file `forge/none` exists (it then reads as `none` and drops the field). I propose to drop that last one: no such file exists. `--source W-1` reads as `owner:W-1` and is then resolved as before. `both.md`, present in both places, stays as given.

**Q4. Worth one line for cherry-pick; drop revert.** Measured: during a cherry-pick the line ends with `fatal: cannot do a partial commit during a cherry-pick`, exit 128, index unchanged. During a revert the same line committed, exit 0, so the builder's note is wrong about revert. Fix: test `CHERRY_PICK_HEAD` beside `MERGE_HEAD`, with one row.

## Probe

`forge/tools/mutate_once.py --root /home/user/wt/t-10915EVD`, three runs, each control green, tree clean after:

1. `ready_files`: `return [e for e in got if e[0] != "??"]` -> `return got`: killed (2 failed, 9 passed).
2. `ready_line`: the `usable` condition -> `if False:`: survived (F7).
3. `read_forms`: `not there(goal)` removed: survived (F7).

## Spot-checks

- Builder's 85 passed: reproduced, `85 passed, 279 deselected in 19.29s`.
- "Nothing is refused that was not, and nothing passes that was refused": not reproduced (F1).
- "cherry-pick and revert refuse a partial commit": half right (Q4).
- "done" text: `L-62` against `L-625EVD` is covered by a builder row, read and not re-run alone.
- Line ends: the four files are LF in index and tree, attribute `-text`.
- CI: `gh run list --commit d5cee7e1` printed nothing and the commit is only on `w/t-10915EVD`; the ratchets are not judged here. `universality.py` said `not judged here: python 3.13, basis 3.12`.
- The 275, 23 and `ci.py --local` results were not re-run.

## Trail

- Read: the spec, Node B; forge/siblings.md; foreign_write.py (`positional`, `git_target`, `walk`, `usable`, `broad`, the letters, `main_refusal`, the new code, `judged_trees`, `body`); `_io.py` (`tool_module`, `is_main_checkout`, `guard`, `journal`); journal.py (`git_rc`, `git_text`); worklist.py (`source_problem`, `add_checks`, `doc_value`, `doc_problem`, `plain_values`, `done_fields`, `newest_naming`, `read_forms`, the parser); the whole diff.
- Ran: `python -B -m pytest forge/tests/test_hooks.py -q -p no:cacheprovider -k 'main or foreign'`.
- Ran: my scripts `probe.py`, `p2.py` (scratchpad `t-10919EVD-1`) and `wl.py` (`t-10919EVD-2`). They import the tree's modules and work in temp repositories. The base hook came from `git show 808af92f:forge/hooks/foreign_write.py`; both versions ran under the same guard and `_io.py`, with no `--root`, so no journal line was written.

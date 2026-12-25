# Code review t-10962HJZ: landing.py kept-side judgment (L-513LOQ), 59ef8ac2, read at b166222c

diff as a whole: blocker -- the judgment itself is right on every shape tried, but with `log.showSignature=true` in the user's git config it crashes with a traceback on this repository's own history (F1); failure_class: capability
rules 1-6 as written: fit -- each rule traced in the code and run; the red, door, note and green texts match the spec
builder's deviations: fit -- all three hold (Seam notes)
wrong green: fit -- none found that the spec does not allow (Spot-checks)
wrong red or crash: blocker -- F1, a traceback and a false "cannot judge"; F2, two more settings move the verdict
two existing judgments: fit_with_fixes -- their rows are unchanged; the deletion reader has F1's defect too and is fixed with it
cost: fit -- dash-int 17.2 s, ccr 5.9 s, HEAD 0.5 s; no ls-tree per commit
tests: fit_with_fixes -- every spec row has its row, values come from the spec, two builder mutants killed; no row for a failing merge-tree or for local config (F1, F3)
mechanisms.json row: fit -- `protects`, `cost`, `detector` and `skip` say what the code does; no CRLF on either side
git below 2.43.0: fit_with_fixes -- F3, the message never says that git must be updated
DUPLICATION AND CONSISTENCY: fit_with_fixes -- F4, the merge list is read twice in one file
CODE QUALITY: fit_with_fixes -- F2, the comment at landing.py:41 claims more than the code does; no function over 60 lines or 3 levels, no dead branch
one road: fit -- one home, called alike by pre-push and the CI row; no project, language or runner name in a branch; the driver names come from the attribute, not from a list
factory node answers: fit -- not a factory node (a forge tool); nothing under factory/ is touched
architecture and VARIETY: fit_with_fixes -- an unknown driver gives a note and stops nothing; F5, the commit does not name its invariants
otherwise: fit_with_fixes -- tried: an unknown driver (note), a path that `kept:` cannot name (restore clears it), a merge-tree exit that is no tree (exit 2), local config (F1, F2), an old git (F3)

## Findings

**F1. BLOCKS. `log.showSignature=true` breaks the check. landing.py:140 (`uncleared`), sibling landing.py:59 (`deleted_by_commits`).**
Under that setting `git log` prints signature text on stdout before each signed commit's format line ("No signature" when the machine cannot verify). The tree list in `uncleared` is then garbage. 59 of the last 400 non-merge commits of main are signed, so any user with this ordinary setting meets it on a span with a kept path:

| head, base origin/main | normal | with `log.showSignature=true` |
|---|---|---|
| origin/w/dash-int | exit 1, 18 rows | `IndexError: list index out of range` at line 132, exit 1 |
| origin/ccr-31bbe3ed-ng613n | exit 1, 54 + 27 rows | `cannot judge: git diff-tree: 0 of 118 tree pairs answered`, exit 2 |

The sibling is older than this diff: a signed commit that deletes `z` turns from green to `red, 1 path(s) in the base lost with no deleting commit`.

Fix:
- line 140: `git(root, "log", "--no-show-signature", "--encoding=UTF-8", "-z", "--no-merges", ...)` (`--encoding` is F2).
- line 59: `git(root, "log", "--no-show-signature", "--no-merges", ...)`.
- `brought_back`, line 131: `if token:` followed by `if not differs: raise Refuse("git diff-tree: an answer before the first tree pair")`, so unexpected output is exit 2 and never a traceback.

I ran the two `log` changes in a scratch copy: both heads give their normal rows, and the signed deletion is green. The `brought_back` guard was not run.

Test row (no signing tool needed). In `kw`, add a head `signed`: a commit object over `b`, written with `git hash-object -t commit -w <file>`, with tree `b^{tree}`, parent `b` and the header `gpgsig -----BEGIN SSH SIGNATURE-----` / ` abc` / ` -----END SSH SIGNATURE-----`. Run it with env `GIT_CONFIG_COUNT=1`, `GIT_CONFIG_KEY_0=log.showSignature`, `GIT_CONFIG_VALUE_0=true`. Expected: exit 1 and the row `k.txt  (merge <x8> kept its parent 1's text)`. Today it is exit 2.

**F2. Fix before merge, does not block alone. Two more settings move the verdict; landing.py:41-43 and :140.**
The comment "every setting that moves the automatic merge is pinned" is false, and the spec's "Local git config ... must not move the verdict" is not met.
- `merge.renormalize=true`: a file with the attribute `text`, a CRLF blob on one side and an edit on the other. Plain: conflict, exit 0. With the setting: exit 1, `crlf  (merge 56000ee0 kept its parent 1's text)`. Fix: add `"-c", "merge.renormalize=false"` to `MERGE_TREE`.
- `i18n.logOutputEncoding=koi8-r`: a declared `kept: sp aceф` is not recognised, exit 1 instead of 0. Fix: `--encoding=UTF-8` (F1).

Both fixes were run and give the plain verdict. The spec's rule 1 command and its "four `-c` settings" (rule 1, Awkward inputs) become five; that text is the coordinator's edit.

**F3. Fix before merge, does not block alone. landing.py:99 (`auto_merge`): the old-git message does not say what to do.**
With a shim that makes git die as 2.41 and 2.42 do, the person whose push is refused reads only `landing: cannot judge: git merge-tree: exit -11`. With an unknown option, as on 2.40, they read `unknown option: ...` and git's usage text. The floor stands only in the docstring. Replacement:

```python
raise Refuse("git merge-tree: %s (needs git 2.43.0 or newer; this is %s)" % (
    r.stderr.decode("utf-8", "replace").strip() or "exit %d" % r.returncode, git(root, "--version").strip()))
```

It was run under both shims. The spec's message form gains the same tail (coordinator).

Test row: head `b` with env config `merge.verbosity=x`, which only merge-tree refuses. Expected: exit 2, output holds `cannot judge: git merge-tree` and `2.43.0`. This row also kills the surviving mutant M3.

**F4. Fix before merge, does not block alone. landing.py:72 and :159 read the merge list twice.**
Both run `rev-list --merges --parents --reverse` and split each line by hand; only the new one passes `--topo-order`. So under a clock skew the two reds can disagree on which merge is the oldest. Fix: one helper `merges_of(root, span)` returning `[(sha, parents)]` with `--topo-order`, used by `first_merge` and `kept`. Existing test rows must stay as they are.

**F5. Fix before merge, does not block alone. The commit message names no invariant.**
The diff touches AR-9 (the door) and AR-27/AR-28 (an unknown is never green); the docstring names them, the commit body names only axis 1. Name them in the fix commit or the pull request body.

## Seam and class notes

class completeness: surface = "what outside the two parents can change what git answers". Walked: signature output, log encoding, merge verbosity and renormalize, attributes of another checkout, exit codes, a crash with empty stderr. Neighbours in the file: `deleted_by_commits` has the defect (F1); `rev-list`, `diff-tree`, `check-attr` and `ls-tree` print no signature text. Not walked: `.git/info/attributes` (excluded by the spec), Windows, `secret_scan.py` (named only; it reads `diff-tree`, not `log`).

Deviations:
1. Clearing reads every non-merge descendant. This is the spec's rule 3(i), and it is right: a commit that touches another path still carries git's entry when a merge brought it back.
2. The head `both`. `-merge` moves git's merge only where both parents edit the file, so the spec's own guard on row 1's head could not fail. The addition is the stronger row, and `b` still runs under the same checkout.
3. A newline path. `kept:` cannot name it; restoring it clears it (run: exit 1, then 0).

Standing exclusion: rule 4's driver skip. Mechanism: the `merge` attribute at head, printed as a note. Today it covers `forge/worklist.yaml` and `forge/owner-words.yaml`.

Ratchets: no ceiling or baseline row is raised by the diff.

Not checked: the hand-back quoted to me held no `similar:` or `friction:` line. The branch is not on origin, so there is no CI run to read.

## Spot-checks

- Red as due: `kept:` for another path; `kept:` on a commit not descending from the merge; `kept:` in a merge's message; a restore on a side branch dropped again by a second ours merge (names the second merge); main's deletion declined; a rename on either side; a symlink; a submodule; a criss-cross; an annotated tag as head.
- Restored, then dropped by a plain commit: green. The spec allows it: a non-merge commit says so.
- Unrelated histories, ours and real merge: exit 0, no crash.
- dash-int shows 18 rows where the premise counted 4: 15 name 514b3e85 or 92dea137, which that branch also holds, and 3 name a9273847, whose fourth path is listed under an older merge.
- Control: 21 passed in 6.85 s.

Probe, all by `mutate_once.py --root`, test `test_a_merge_that_kept_one_side`, control 14 passed each time:
- M1, `--ancestry-path` dropped: `outcome: killed` (row `later`).
- M2, only the first parent judged: `outcome: killed` (row `mirror`).
- M3, the refusal of a failed merge-tree dropped: `outcome: survived`. In a scratch copy the run still ended in exit 2, because the next `diff-tree` refuses the empty tree, so no wrong green follows; what is lost is the message (F3's row).

## Trail

- Read whole: the spec, landing.py, test_landing.py, plan review r2, measure.py, mutate_once.py; in part: result.md, ratchets.py (`git`, `text_of`, `tree_names`, `base_of`), rule_cuts.py (`batch`), ci-jobs.json, siblings.md, the mechanisms.json diff.
- Grep `input=|diff-tree|check-attr|merge-tree` over forge/tools and forge/hooks: hits in landing.py, rule_cuts.py and secret_scan.py; no other maker of an automatic merge.
- `landing.py --base origin/main --head <ref>` on HEAD, dash-int, ccr-31bbe3ed-ng613n, trends: exits and counts as the builder reported.
- clone, universality, size, suppress and lint ratchets: exit 0 each. clone printed that its base holds no baseline, `raises not judged`.
- Scratch, `/tmp/claude-0/s/693822275173/scratchpad/t-10962HJZ-2`: `p.py`, `p2.py`, `p3.py` (the shapes above), `syn.py` (the unsigned-tool test commit), `landing_fix.py` (F1 without the guard, F2, F3 applied).
- After the probes `git status --porcelain` printed nothing and landing.py's sha256 equalled HEAD's (a3fb6015...).

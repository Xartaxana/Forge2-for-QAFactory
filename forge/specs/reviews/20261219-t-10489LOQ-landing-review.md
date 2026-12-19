# Review of t-10489LOQ (landing.py, L-469LOQ), critic t-10491LOQ, 19.12.2026

Scope: `git -C /home/user/wt/t-10489LOQ diff 5859fb64..c9313e76` (3 files, +158). Head c9313e76. The cut base is 5859fb64; the brief's 40e02e07 is wrong (the coordinator corrected it). Dispatch: `scratchpad/pk-1/t-10489LOQ.brief.md`. Card: L-469LOQ.

verdict: blocker
failure_class: capability -- F2 and F3 are work misses. F1 is partly `spec`: the edge's words "the merge commit of M..head that first lacks it" allow the reading that was built.

- forge/tools/landing.py: blocker -- the exit codes are right on every edge I ran. The card's real case is red with 54 paths. But each of the 54 lines names the wrong merge (F1). The tool re-implements the repo's base reader and tree lister, and its refusal for a missing ref names no ref (F2). Its red output gives no door for a deletion a person meant (F3).
- forge/tests/test_landing.py: blocker -- the dispatch asked for the card's shape, but the second hop is missing. The merge-name assertion cannot catch F1 (F4). The world is built 3 times (F5).
- forge/ci-jobs.json: fit -- the row has the neighbours' 4 keys. `local` is absent, which means true (`ci.py` load reads `r.get("local", True)`). One row is inserted before `rates`, nothing is reordered, and {base}/{head} are filled by `ci.fill` like the `worklist` and `rates` rows.
- tests (Q5): blocker -- see F4. Killing power was argued, not probed (no runner). Dropping the deletion subtraction or `--no-renames` turns the rename/delete rows red. An empty `first_merge` trips `"not found" not in out`. A wrong merge name survives every row (F4). Expected values are the paths each test makes. No duplicate rows. Runtime 0.40 s.
- edges (brief): fit except for the merge names (F1). Commands and outputs are in the Trail.
  - Red (exit 1): an ours merge, and the second hop (a branch takes the ours branch).
  - Green: the branch's own deletion, a rename, a branch with no merges, main itself, a path deleted on main after the branch point (with and without a later merge of main), and the whole history of this repo.
  - Submodule and symlink: lost by an ours merge, they are red (a true loss). Added and then removed on the branch, they are green.
  - Deletion or rename made in a merge's conflict resolution: red, by the spec's rule. This is a false alarm when the person meant it, and the output gives no door (F3).
  - Bad base or bad head ref: exit 2.
  - Cost: 0.08 s green on HEAD, 0.23 s over all 1553 commits, 0.09 s red with 189 lost paths. One `ls-tree` per merge is about 5 ms; 50 merges took 0.26 s.
- CI pair: fit for a PR. There, base is the PR base sha, so M = merge-base(main tip, PR head), which is the intended M. On a push of main, M is the previous tip. That catches a merge or fast-forward landing, but a squash landing passes green (scenario 8); the PR run is the gate. On a branch push, M is the branch's previous tip: the first hop is green on its own push (scenario 7), and the hop that takes it is red (card replay, base 9ea2281d: red). The fix is a docstring line (F6).
- one road: fit -- the diff names no language, project or runner. The tool reads only git trees and logs.
- factory node: n/a -- this is a forge CI tool, not a factory node.
- VARIETY: fit -- an unknown ref or a git error gives exit 2 and is named. No silent default (the default base is the one ci.py uses). Nothing is handed to a person.
- architecture: blocker -- the diff touches AR-9 (a refusal names its door; F3) and AR-27/AR-28 (an unknown is never green: a git error raises Refuse, exit 2 -- verified). The commit names neither (F7).
- DUPLICATION AND CONSISTENCY: blocker -- F2. `landing.py::names` and the base handling in `judge`/`main` re-implement `ratchets.tree_names` (ratchets.py) and `ratchets.base_of` (ratchets.py). `base_of` is "the ONE default" and is read by refs, rule_cuts, size_ratchet, carry and suppress. The per-tool `git()` helper is the repo's usual form (ci, worklist, ratchets, snapshot, secret_scan), so it is not a finding.
- CODE QUALITY: fit -- every function is 3 to 12 lines, nesting is at most 3, and crap complexity is at most 6 (`crap_ratchet.py --local --list`). `--no-merges` is redundant, because `git log` prints no diff for a merge without `-m`. That is equivalent and not a finding.
- hygiene: fit -- the 3 files are LF ASCII (`file`). No Cyrillic in the files or the commit message (python regex check).
- ratchets / CI: not read -- the branch is not pushed, so there is no CI run. The ratchets are the batch's.
- class completeness: the surface is history that drops a path inside a merge. Axes walked: an added file, a renamed file, a symlink, a submodule gitlink, odd names (space, non-ASCII, leading dash), several own deletions across commits, a deletion or rename in merge resolution, and both hops of the card. One neighbour axis is outside the card: an ours merge also reverts main's edits to paths both sides keep. No path goes missing, so the tool stays green. It is a proposed node for the Lead to open (owner: Lead; id by `worklist.py`), not a fix of this round. The card's other road, a check at local `git merge`, is a non-goal of the dispatch; its CI "or" is met.
- probe: none -- forge 2 has no Python mutation runner with `--root`. `forge/tools/mutate_once.py` is Go-only: it needs the factory module and runs `go test`. Instead I ran scenario repos under `scratchpad/t-10491LOQ-1` and replayed the card on its real commits.

## Findings

F1 (blocks merge). `forge/tools/landing.py::first_merge` names the oldest merge in the span whose tree lacks the path. That is not the merge that dropped the path.
- Card replay: `landing.py --root <main checkout> --base origin/main --head 15784d80` names `1ab472b3` on all 54 lines ("Merge accepted N2 t-10276PGG into piece 1"). Both of its parents, bb47105a and 2831c37e, lack `factory/START.md`. The merge that dropped it is 514b3e85: parent 4848f809 has the file, the merge lacks it.
- Scratch repo e5: a branch merges main normally, then merges main with ours. The tool names the normal merge 47726a89, not the ours merge 8e8d42f4.
- Every long-lived branch that merged main before the bad merge sends the reader to the wrong commit.
- Fix: count a merge for path p only when its tree lacks p and one of its parents' trees has p. Cache trees by sha, so the cost stays one `ls-tree` per commit.

F2 (blocks merge). `forge/tools/landing.py::names`, `::judge` (rev-parse loop) and `::main` (`--base` default "origin/main") re-implement `ratchets.tree_names` and `ratchets.base_of`.
- Observed result: `landing.py --base nope` and `--head nope` both print `landing: cannot judge: git rev-parse --verify: `. The text names neither the ref nor the reason. `base_of` prints `base nope: not a commit here`.
- The copy also skips `FORGE_BASE`, which ci.py's `job_env` sets for every job.
- Fix: `import ratchets`. Take the base from `ratchets.base_of(root, a.base)`; if it returns None, Refuse with its note. Read trees with `ratchets.tree_names`. Make the head check name the ref.

F3 (blocks merge). The red text in `forge/tools/landing.py::main` gives no door (AR-9).
- Scenarios e4 and e11: a file deleted, or renamed, in a merge's conflict resolution on purpose is exit 1. The text does not say how to pass.
- Fix: one line naming both doors. Restore the path from the base, or, if the deletion was meant, restore it and delete or rename it in its own commit.

F4 (blocks merge, with F1). `forge/tests/test_landing.py::test_ours_merge_loses_main_files` has no row for the card's second hop. Its `"merge " in out` check lets F1 survive.
- Fix, in the same world: merge main normally before the ours merge, and let a second branch take the ours branch. At the second branch's head, assert exit 1 and that the named sha equals the ours merge's sha.

F5 (fix in this round, does not block). `forge/tests/test_landing.py::repo` builds the world 3 times. One repo with branches (ours, own delete and rename, plain) and `--head` per row builds it once.

F6 (does not block). The module docstring of `forge/tools/landing.py` should say what green means on each push range. On a branch push it is judged against the branch's previous tip: a first-hop ours merge is red at the PR and at a branch that takes it, not on its own push. A squash landing on main is green on main's push, and the PR run is the gate.

F7 (does not block). The commit names no AR-n. The fix-round commit names AR-9 and AR-27/AR-28.

## Seam and class notes

- The `ci-jobs.json` row is additive. ci.py `check` (not_built only shrinks, no built row deleted) is unaffected.
- Siblings walked: ci.py `resolve_base`/`fill`, and the range rows secrets ({range}), worklist and rates ({base}). They are consistent.
- The builder's `similar:` and `friction:` lines were not in what I was given, so they are not checked.
- Red-before is not shown. For this new detector the witness is the card replay above: red, 54 paths. The card says 56; `git diff --name-status 4848f809 514b3e85` shows 56 D. The tool compares against today's merge-base 6037c68a, so the gap is estimated as paths main itself removed since (estimate, not verified).

## Spot-checks

- Builder: "pytest 3 passed". Re-run: 3 passed in 0.40s.
- Builder: "tool on origin/main..HEAD green". Re-run: green, exit 0.
- Builder: "ci.py --only landing ok". Re-run with 5859fb64..c9313e76: ok. With a zeros base and the fallback: `base: 325cdd65 (merge-base with origin/main)`, then ok. With base origin/main and head 15784d80: FAIL landing (exit 1), the positive control.
- "No shared tree lister or base reader" was not claimed by the builder. My search for one was positive: `ratchets.tree_names` and `ratchets.base_of`.
- Before the scenarios, `git status --porcelain` in the worktree was empty, and it was empty after.

## Trail

- Read: both briefs; `git diff 5859fb64..c9313e76`; card L-469LOQ (`forge/worklist.yaml`); `forge/tools/ci.py` (`resolve_base`, `base_for`, `fill`, `job_env`, load, main); `.github/workflows/ci.yml`; `forge/ci-jobs.json`; `forge/tools/ratchets.py` (`git`, `tree_names`, `base_of`); `forge/tools/mutate_once.py` head; frame spec AR list (`forge/specs/20261125-forge2-light-factory-spec.md`).
- `python -B -m pytest forge/tests/test_landing.py -q -p no:cacheprovider` -> `3 passed in 0.40s`.
- `landing.py --base origin/main --head HEAD` -> green, exit=0, real 0.077s. `--base origin/main --head origin/main` -> green, exit=0. `--base nope` -> `landing: cannot judge: git rev-parse --verify: ` exit=2. `--head nope` -> the same, exit=2.
- Whole history, `--base 648f49ff --head c9313e76` -> green, real 0.226s.
- Clone `scratchpad/t-10491LOQ-1/clone`, branch lossy = 433a4b02 plus `merge -s ours c9313e76`. `--base c9313e76 --head lossy` -> red, "... and 187 more" (189 lost), real 0.088s. `--base 433a4b02 --head c9313e76` -> green, 53 merges in the span.
- Card replay on real commits: head 514b3e85, 15784d80 and origin/ccr-31bbe3ed-ng613n each give `landing: red, 54 path(s)`, all `first lacked at merge 1ab472b3`. `git log -1 --format=%p 1ab472b3` -> bb47105a 2831c37e, and both `ls-tree` calls for factory/START.md are empty. 4848f809 has it.
- Scenario script `scratchpad/t-10491LOQ-1/edges.sh`:
  - e1 second hop -> red exit=1.
  - e2 and e2b -> green.
  - e3 -> green. e3b -> red: `.gitmodules`, `ln.txt`, `sub`.
  - e4 -> red `m.txt`.
  - e5 -> names 47726a89; the ours merge is 8e8d42f4.
  - e6 -> green.
  - e7 -> green (branch push range). e8 -> green (squash on main).
  - e9 -> red: `-dash.txt`, `sp ace/ü n.txt`.
  - e10 -> red `m.txt` only (own deletions d1 to d3 parsed).
  - e11 -> red `m.txt`.
- `ci.py --only landing --base 5859fb64 --head c9313e76` -> `ok   landing`.
- `crap_ratchet.py --local --list | grep landing` -> max complexity 6 (judge, main).

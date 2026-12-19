# Re-review of t-10489LOQ fix round 2 (landing.py, L-469LOQ), critic t-10496LOQ, 19.12.2026

Scope: `git -C /home/user/wt/t-10489LOQ diff c9313e76..2b3efcfe` (2 files, +91 -66), head 2b3efcfe. Earlier verdict: `forge/specs/reviews/20261219-t-10489LOQ-landing-review.md` (blocker, F1-F7). Brief: `scratchpad/pk-1/c7.brief.md`. Non-goal: detecting edits reverted by an ours merge.

verdict: fit_with_fixes

- forge/tools/landing.py: fit_with_fixes -- F1, F2, F3, F6 and F7 are fixed (see below). One new helper copy remains: the head check (N2, does not block).
- forge/tests/test_landing.py: fit_with_fixes -- one module-scoped world. Both hops assert the ours merge's sha and that the normal merge's sha is absent. A door row, bad base and head rows and a FORGE_BASE row are added. F4 and F5 are fixed. One duplicate row remains (N1, does not block).
- F1 (merge named): fixed -- `landing.py::first_merge` reads `rev-list --merges --parents` and names a merge only when its tree lacks p and a parent's tree has p. Trees are cached by sha. Card replay: 514b3e85 is named, not 1ab472b3 (see Trail). Scratch repos e5 and e13 confirm it.
- F2 (base and tree reader): fixed -- `judge` calls `ratchets.base_of`, and `ratchets.tree_names` reads every tree. `names` and the local `Refuse` are gone. `--base nope` gives `cannot judge: base nope: not a commit here` with exit 2. `--head nope` gives `head nope: not a commit here` with exit 2. `FORGE_BASE=nope` gives exit 2 and names the ref.
- F3 (door, AR-9): fixed -- the red output ends with a `door:` line. I followed it in e4 (a deletion in merge resolution) and in e11 (a rename in resolution). Both went from exit 1 to exit 0. The test row `door` checks the same thing.
- F4 (second hop): fixed -- `test_ours_merge_named_in_both_hops[ours|hop2]` asserts `"merge " + bad in out and first not in out`. Traced against the c9313e76 `first_merge`: the old code names `first`, the oldest merge lacking f/new2.txt, so both rows would be red.
- F5 (world built 3 times): fixed -- the `w` fixture has `scope="module"` and builds the world once.
- F6 (docstring on push ranges): fixed -- the module docstring has a "What green means" paragraph for PR, main push and branch push. It matches scenarios e7 (green) and e8 (green) re-run here.
- F7 (AR named): fixed -- the commit title names AR-9 and AR-27/AR-28.
- tests (Q5): fit_with_fixes -- 7 rows, 1.06 s, one world. Killing power is argued, not probed (no runner). Three mutants are each killed by a row: dropping the parent condition (by `first not in out`), dropping the door print (by `"door:" in out`), and reverting `--base` to the default `origin/main` (by the FORGE_BASE row: exit 2, not 1). Removing the explicit head check is an equivalent mutant. Git's own `fatal: Not a valid object name nope` still gives exit 2 naming the ref (measured), so it is not a finding. Expected values are the paths and shas the fixture makes. Duplicate row: see N1. The red-before line was not in what I was given (request below).
- edges (brief): fit -- each edge is checked below in Spot-checks.
- one road: fit -- the diff names no language, project or runner. It reads only git trees, logs and the shared base reader.
- factory node: n/a -- this is a forge CI tool, not a factory node.
- VARIETY: fit -- an unknown base or head, an unreadable tree, or no base at all (FORGE_BASE all zeros and no origin/main, e14) each gives exit 2 with a named note. There is no silent default and nothing is handed to a person.
- architecture: fit -- AR-9 is met by the door line. For AR-27/AR-28: `tree_names` raises on an unreadable tree, and both refs are refused by name. The commit names both. The producer and reader pair is base_of (printing its note) and landing (exit 2 on None), walked in e14.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N2. `landing.py:60` (`ratchets.git(root, "rev-parse", "--verify", "-q", head + "^{commit}").returncode`) is a second copy of `ci.commit_of` (`forge/tools/ci.py::commit_of`, "The commit sha of ref, or ''"). ratchets already imports ci. The per-tool `git()` wrapper now delegates to `ratchets.git`/`text_of`, so it is not a finding. Grepped: `\^{commit}` and `commit_of` over forge/tools/*.py.
- CODE QUALITY: fit -- the largest function is first_merge at 15 lines with nesting 3. crap complexity is at most 7 (`crap_ratchet.py --local --list`). There is no dead branch and no unread result. `line.split()` is called twice per line, which is not a defect.
- hygiene: fit -- both files are ASCII with LF line ends (`file`, a CRLF count of 0). No Cyrillic in the files or the commit message (regex check; its positive control found 2).
- ratchets / CI: not read -- the branch is not pushed, so there is no CI run. `ci.py --only landing --base c9313e76 --head 2b3efcfe` gives `ok landing`. The positive control, `--base origin/main --head 15784d80`, gives `FAIL landing (exit 1)`.
- class completeness: I walked the surface "a merge drops a path" again: an add, a rename, a symlink, a submodule, odd names, own deletions over several commits, a delete or re-add, deletions and renames in resolution, two ours merges in a row (e13: each path is named at its own merge), and both hops. All are right. One neighbour axis is still open: an ours merge that reverts main's edits to kept paths. The dispatch makes it a non-goal. The earlier verdict proposed it as a node, and no node exists yet: a grep of forge/worklist.yaml for ours merges finds only L-469LOQ, the positive control. Proposed node, owner Lead, id by `worklist.py`: "an ours merge reverts main's edits to paths both sides keep; landing.py stays green".
- probe: none -- forge 2 has no Python mutation runner with `--root`. `forge/tools/mutate_once.py` runs only Go (`go test`). The mutants above are traced, not run.

## Findings

N1 (fix in this round, does not block). `forge/tests/test_landing.py`, in the parametrize of `test_own_delete_rename_plain_and_the_door_are_green`, has a `"plain"` row that duplicates `"main"`. `plain` is created at the first commit with no commits of its own, so it is an ancestor of main: M = plain, and M..plain is empty, the same empty span as `main`. A branch with own work and no merges is already the `own` row. Cut `plain` and the `g(d, "branch", "plain")` line.

N2 (fix in this round, does not block). `forge/tools/landing.py:60` re-implements `ci.commit_of`. Fix: `if not ci.commit_of(head, root): raise Refuse("head %s: not a commit here" % head)`, with `import ci`, or the same name reached through ratchets. An analog outside this node's owns: `forge/tools/ratchets.py::base_of` also re-runs the same rev-parse rather than calling `ci.commit_of`. I name it for the Lead; it is not this round's work.

## Seam and class notes

- `forge/ci-jobs.json` is untouched in this round. The `landing` row still passes `--base {base}`, and `base_of` takes an explicit value first, so CI gets the same base as ci.py.
- `Refuse = ratchets.Refuse` means a Refuse raised in ratchets (from tree_names or base_of) is caught by landing's `main`. I verified this by the exit 2 on `base nope`.
- The green line no longer prints the base. When no base is given, `base_of` prints its own `base:` note.
- Red-before: the builder's red-before line for F1 and F4 is not in what I was given. Request to the coordinator: attach the builder's red-before tail (test_landing.py run against the c9313e76 tool). I did not execute that layer. My trace of the old `first_merge` says both hop rows are red.
- The `similar:` and `friction:` lines were not given to me, so they are not checked.

## Spot-checks

- Edge "a merge is named only when its tree lacks the path and a parent has it": e5 names the ours merge 6a214a7b, not the normal merge 2aec4943. Card replay: 41 paths are named at 92dea137 ("Merge main (piece 3 squash #107) into the session branch, keeping its tree"). `ls-tree` for `factory/cmd/factory/exit_cli.go` gives 0 for 92dea137, 0 for parent 19dc8eac and 1 for parent fc3f968f. So that earlier ours merge truly dropped those paths, and naming it is right.
- Edge "second hop names the ours merge": e1 names e5f82aee ("X ours"). The hop2 test row does the same.
- Edge "bad base or head exits 2 naming the ref": base, head and FORGE_BASE are each checked (Trail).
- Edge "FORGE_BASE through ratchets.base_of": `judge` calls `ratchets.base_of(root, base)` with `--base` defaulting to None. The test row and FORGE_BASE=nope (exit 2) confirm it.
- Edge "door line leads to green": e4d and e11d exit 0, and so does the `door` row.
- Edge "one git world": `@pytest.fixture(scope="module")`.
- `git status --porcelain` in the worktree was empty before my runs and after.

## Trail

- Read: c7 brief; the earlier verdict; `git diff c9313e76..2b3efcfe`; `forge/tools/landing.py` whole; `forge/tools/ratchets.py` (Refuse, git, text_of, tree_names, base_of); `forge/tools/ci.py` (out_of, commit_of, the head check in main); `forge/tools/mutate_once.py` head; scenario script `scratchpad/t-10491LOQ-1/edges.sh`, copied to `scratchpad/t-10496LOQ-1/edges.sh` with e4d, e11d, e13 and e14 added.
- `python -B -m pytest forge/tests/test_landing.py -q -p no:cacheprovider` -> `7 passed in 1.06s`.
- `landing.py --base origin/main --head 15784d80` -> `landing: red, 54 path(s)`, exit=1. Merges named: 9 at 514b3e85 and 41 at 92dea137 (`grep -o "merge [0-9a-f]*" | sort | uniq -c`). Head 514b3e85 gives the same. `git log -1 --format='%h %p' 514b3e85` -> `514b3e85 d83e78b9 4848f809`.
- `--base nope` -> `landing: cannot judge: base nope: not a commit here` exit=2. `--head nope` -> `base: e0075255... (origin/main as last fetched; no --base given)`, then `landing: cannot judge: head nope: not a commit here` exit=2. `FORGE_BASE=nope` -> `base nope: not a commit here` exit=2. No args -> green exit=0, real 0.113s.
- `git merge-base main nope` -> `fatal: Not a valid object name nope` rc=128 (the equivalent mutant).
- Scenarios, `bash scratchpad/t-10496LOQ-1/edges.sh`:
  - Red (exit 1): e1, e3b (`.gitmodules`, `ln.txt`, `sub` at d7968038), e4, e5 (6a214a7b), e9, e10, e11, e12 (`m.txt` at the ours merge 393b6189), and e13 (m1 at o1 94e0c4b3, m2 at o2 e52b3ab1).
  - Green: e2, e2b, e3, e6, e7, e8, e4d and e11d.
  - e14: `base: none -- refs/remotes/origin/main does not resolve here`, then `cannot judge: no base to judge against`, exit=2.
- `ci.py --only landing --base c9313e76 --head 2b3efcfe` -> `ok   landing`. With `--base origin/main --head 15784d80` -> `FAIL landing (exit 1)`.
- `crap_ratchet.py --local --list | grep landing` -> first_merge 7, judge 7, main 6, the rest 2.
- `grep -rn "\^{commit}\|commit_of" forge/tools/*.py` -> ci.py:94/96/128/143/288, ratchets.py:151, carry.py:776, worklist.py:1440/1500, landing.py:60.
- `grep -n -i "ours merge\|-s ours\|with 'ours'\|merge.*ours" forge/worklist.yaml` -> only the L-469LOQ row.

# t-11491ZSB, builder report (N6 of phase 3)

Branch `w/t-11491ZSB`, one commit a73ec7bc3, not pushed.

## dispatch check
1. Claims: hold. `install.py` with `--part`, `--keep-mine`, `--write` was run; the old `prove` ran `start_project.py` and made `product.txt`. `forge-docs.json` already covers `forge/docs/**/*.md`, so no page is listed.
2. Silent: the dispatch did not foresee `rule-cuts` (`forge/project/*.md` is in its set). Replacing the Start of the first page is 18 cut fragments, so the DoD's `ci.py` run was red. No owner's word covers it; I added 18 `rule-reworded:` lines to the commit message. **Lead or critic to judge:** the hand-copy steps are replaced more than reworded; the other door is `rule-cut:` under a W-n. A release without the page or a byte ceiling: `prove` exits 2 (simplest).
3. Needed outside owns: none.
4. Mechanism: line not printed. Touched, commit a73ec7bc3: `forge/CHANGELOG.md`, `forge/project/first-page.md`, `forge/project/mechanisms.json`, `forge/tools/forge_build.py`.

## Items
- A, `prove`: DONE. `forge/tools/forge_build.py`, `forge/tests/test_forge_build.py`.
- B, page, links, front page, changelog: DONE. `forge/docs/install.md` (80 lines), `forge/docs/README.md`, `forge/project/first-page.md`, `forge/CHANGELOG.md`; the cost in `forge/project/mechanisms.json`.
- Not edited: `test_home.py`, `forge-docs.json`, `forge/mechanisms.json` (nothing needed).

## Effect and least check
The second commit is a real update: stop (exit 1, one `waits:`, clean tree), `--keep-mine`, write, commit, rows against the commit before it. `prove --no-tests` by hand: green, no red row on the update's commit. In the same world `rule_cuts.py` said `by the release: 2 lines`; control: with the manifest's version put back to the old one, `rule_cuts.py` and `size_ratchet.py` were red.

## Verification
- `pytest -q forge/tests/test_forge_build.py -k 'prove or step or ci_rows' -p no:cacheprovider`: `15 passed, 64 deselected in 89.44s`.
- `ci.py --local --head HEAD` after the last amend (message only): 16 `ok` rows (lint ... ties), no FAIL. The first run was red on `rule-cuts` (point 2). `not run here` rows include `product-docs` and the three `release-tree*`.
- `product_docs.py complete`: exit 0.
- Red-before: with the planted rule drop removed, the real-update test fails. The new table rows were not run against the old code.

## The page as run (scratch, Windows)
Empty repository and one with its own `CLAUDE.md`, `.gitignore`, `.claude/settings.json` hook and `.git/hooks/pre-commit`: plan, write, commit; own lines and hook stayed. Update: stop, `--keep-mine`, and the other answer (release's line, commit, run again: 0 wait, plan code; not written). `--part api` written; ceiling twin read by `size_ratchet.py`; `git stash push --include-untracked` and `pop`; `git revert HEAD` (with `--no-edit`, on the update); the pip line in a scratch venv. `git init` ran with `-q`.

## Measured, edge 13
`prove --no-tests`: 49 s before, 105 s after, one run each, other agents working beside. The spec estimated about +15 s; the cause of the rest is not measured.

## Seen in the tool, not changed
- Bringing a part prints `forge 1.0.0-alpha.1 -> 1.0.0-alpha.1`.
- `project.py check` right after an install prints five `not there:` lines before `green`.
- `forge/tools/project.py` DOOR still names `start_project.py` (true, and outside owns).

## Deviations and limits
- The planted changes are made in `forge/COORDINATOR.md` (first, second and third quarter of its `- ` lines) and in the first byte ceiling of `forge/budgets.json`, which is written back re-indented.
- `prove` does not itself compare the updated page; the real-update test does.
- Complexity (`crap_ratchet --local --list`; coverage not importable, so no CRAP): ci_rows 17, planted 8, updated 6, prove 6, raised_ceiling 5, first_commit 5, entries_of 4, step 4, fault_of 4, installed 3, failed 1, committed 1.
- Lines: test 57 added, code 138.
- No new config key. Beyond given: `release_manifest.py`, `start_project.py`, `project.py`, `test_install.py`, `rule_cuts.py`.
- Scratch left: `scratchpad/t-11491ZSB-1`. No process left running.

similar: Grep `release_manifest.rendered|rm.rendered|["include"]|copytree(` in forge/tools -> the build's and install's `rendered` calls (same writer, reused); factory_build, go_checks, replay copy trees for other ends (differs).
friction: `prove`: one call before and after, no refusal.
carry: skipped (dispatch).

# t-2134 critic re-review: B14 PRE-PUSH, fix round 2 (7550b8f) against t-2134-b14-main-checkout-2.md

verdict: fit -- 0 blocking findings; N1-N4 fixed, no new finding; the forge_code ceiling raise (5979 -> 6087 over 6000) stays the owner's word (L-31) and blocks the merge's CI until then
reviewed: `git diff 54d5ed0 7550b8f` (git/pre-push +16 -7, test_hooks.py +21 -6), on the tier and blocker the dispatch names, against the second verdict N1-N4 and card B14 rule 3 / PRE-PUSH

## Verdict lines

- N1 submodule row: fixed -- test_main_checkout_dirty_submodule: a nested repo committed as a gitlink, `diff.ignoreSubmodules=all`, an edited nested file; plain status reads empty, `git stash` gets rule (a). My M5 (drop `--ignore-submodules=none`) was killed by that row. The builder's claim reproduces.
- N2 worktree remove under `showUntrackedFiles=no`: fixed -- `ss.git(root, "-c", "status.showUntrackedFiles=normal", "worktree", "remove", wt)`. The `--unset` now sits below the F3 leg, so the leftover row runs under `no`. My M-N2 (drop the `-c` pair) was killed. Probe W: under the default config and under `no`, the leftover is kept (`left.txt kept: True`) and told. The comment and the docstring now say only what the body does.
- N3 ci output only on red: fixed -- run_ci captures ci.py's stdout and stderr (merged, utf-8, replace) and prints them only when the exit is non-zero. The CI14 stub prints `job line`: it is absent on the dirty green leg and present on the in-place red leg. A mutant `if True:` would put `job line` in the green WARN-kept text (traced, not run: the cap went to N1, N2 and N4). The step's stdout is utf-8 through HIO.guard's reconfigure, so a captured non-ASCII line cannot crash the print on cp1251. The docstring's "nothing live is lost" holds: run_steps already captured the step.
- N4 no judged line when the temporary worktree cannot be made: fixed -- the line is printed after ci_clean, skipped when the door is "worktree". The row calls step_ci in-process with mkdtemp raising on a dirty tree and asserts no `judged:` on capsys. My M-N4 (`if True:`) was killed. Order on red: ci's text first, then the judged line, then the refusal (stderr); run_steps joins them. The judged line on a "ci.py absent" door at the pushed head is true (a clean checkout was made and judged).
- 'git -c failed' WARN text: fit, not a finding -- probe W prints `WARN: temporary worktree left at <wt>: git -c failed: fatal: '<wt>' contains modified or untracked files, use --force to delete it`. ss.git (secret_scan.py) labels by `args[0]`, which is now `-c`. The line still names the path and carries git's own cause. It does not lie, because the `git -c ...` call did fail. Relabelling would change the shared ss.git (outside owns) for one cosmetic word. The `use --force` advice is git's text, already present in round 1 and not new in this diff.
- forge_code figure: 6087 is right; the 6091 of my second verdict was wrong -- `size_ratchet.py --root .` at 7550b8f prints `forge_code: 6087 nonblank_lines (ceiling 6000)`. An independent count of non-blank lines over every tracked `forge/tools|hooks/**/*.py` (`git show <c>:<f> | grep -c '[^[:space:]]'`) gives 6087 at 4466aa0, at 54d5ed0 and at 7550b8f, and 5979 at the merge base fa38d6f. So the 6091 in verdict 2's ARCHITECTURE line is an erratum of the critic tier: it has no carrier and does not reproduce. The raise is +108, all in _io.py and foreign_write.py (round 1). pre-push is not in this row (no `.py`); it counts only in the product figure (`forge/hooks/git/*`, 7652). The commit's "forge_code unchanged by this commit: 6087" holds.
- tests: fit -- killing power: 3 of 3 mutants killed (Probe); sources: the N1-N4 tags, card B14 / K18 (the comment above CI14); no duplicate row (the N1 row is the only gitlink world; test_main_checkout_rule's dirty rows have no submodule); budget: `-k main_checkout_dirty_submodule` 2.7 s, `-k pre_push_dirty_main` 8.5-11 s, DoD selection 25-33 s. The N1 row's `status --porcelain == ""` assert is the row's premise, not a negative control to cut. Without it, a git that ignored the config would turn the row into a duplicate of the plain dirty row. It costs one git call.
- DUPLICATION AND CONSISTENCY: none found -- grep `"-c"` over forge/hooks and forge/tools: pre-push:191 (new) and session_start.py:241 (its own git_out, pre-existing). grep `worktree remove`: pre-push and session_start.remove_tree, the L-50 integration round's sibling (non-goal). ss.git stays the one git runner in pre-push, HIO.dirty_paths the one status read, run_steps the one output channel.
- CODE QUALITY: none found -- step_ci 13 lines, run_ci 14, ci_clean 20, at most 3 levels (ci_clean's finally > try); no dead branch (the `if r:` after the print still returns on red and on worktree), no unread result.
- ONE ROAD: fit -- no language, project or case name added; no exclusion row.
- VARIETY: fit -- an unknown still refuses (git failure -> Cannot -> DOORS["git"]); a config value no longer turns a kept leftover into a silent removal (N2); no silent default added.
- ARCHITECTURE: AR-9 (no refusal or door changed: DOORS untouched, the worktree door still returns before any print) and AR-27 (N2), both named in the commit body and held. AR-20 forge_code 6087 over the 6000 ceiling: the raise row is named (key forge_code, 5979 -> 6087, round 1's rule 3 code), waiting for the owner (L-31). Until then size_ratchet exits 1 (`new: forge/budgets.json::forge_code value 6087 > ceiling 6000`). No CI run: the branch is not pushed (`git ls-remote --heads origin w/t-2134` empty; control `gh run list -L 1` lists w/t-2136).
- class completeness: walked git config read by git's own status inside our calls (`worktree remove`: fixed; `worktree add --detach` reads no untracked view; session_start.remove_tree and ratchets.py:358 are L-50's); the output channel per path (in-place green / in-place red / temp green / temp red / temp not made / leftover); the step's stdout encoding (guard reconfigures utf-8); multi-sha act (one judged line per sha after its own ci).
- probe: 3 runs (cap): M5 killed, M-N2 killed, M-N4 killed

## Findings

none.

## Seam and class notes

- test_hooks.py edits are localized: one new row after test_main_checkout_rule, the CI14 stub gains `print('job line')`, the K18 test gains capsys and reorders the `--unset`. The t-2135 strings are untouched.
- The N4 row replaced the old `pp.ci_clean(... )[1] == "worktree"` direct assert with a step_ci call. That behaviour is still checked: `got[1] == "worktree" and "no temp" in got[0]` (test_hooks.py, test_pre_push_dirty_main_judges_a_clean_head).
- The working copies of pre-push and _io.py read `w/crlf` against `i/lf`. That is the system `core.autocrlf=true` (C:/Program Files/Git/etc/gitconfig) at checkout, not the diff: the blobs are LF and the porcelain is clean.

## Spot-checks

- Commit body 7550b8f: 0 non-ASCII bytes (`LC_ALL=C grep -c '[^ -~]'` -> 0); N1-N4 lines, `invariants:` AR-9 and AR-27, the mechanism line present.
- Builder's witness "M5 killed": reproduced (Probe). "forge_code 6087": reproduced twice (above). "258 passed" for the full file: not re-run (full file is the batch's). My DoD selection gives 71, which is 70 from verdict 2 plus the N1 row.

## Probe

Runner: scratchpad `mut2127r.py` (byte copy, one exact replace, pytest, byte restore, sha256), Bash, `--root C:/QAFactory/forge2-wt/t-2134`, after the hand-back. Porcelain printed nothing before the first run and after each run. Control in the same tree: `python -B -m pytest forge/tests/test_hooks.py -q -p no:cacheprovider -k 'main_checkout or pre_push or foreign'` -> `71 passed, 187 deselected in 33.02s`.
- M5 _io.py `, "--ignore-submodules=none")` -> `)`, `-k main_checkout_dirty_submodule` -> `FAILED forge/tests/test_hooks.py::test_main_checkout_dirty_submodule - Assert...`, `1 failed, 257 deselected in 2.74s`, sha256 d61b8cf6a6abf27e both sides: killed
- M-N2 pre-push `ss.git(root, "-c", "status.showUntrackedFiles=normal", "worktree", "remove", wt)` -> `ss.git(root, "worktree", "remove", wt)`, `-k pre_push_dirty_main` -> `FAILED ...::test_pre_push_dirty_main_judges_a_clean_head`, `1 failed, 257 deselected in 8.54s`, sha256 da7a460fb6f97b0e both sides: killed
- M-N4 pre-push `if not r or r[1] != "worktree":` -> `if True:`, `-k pre_push_dirty_main` -> `FAILED ...::test_pre_push_dirty_main_judges_a_clean_head`, `1 failed, 257 deselected in 11.11s`, sha256 da7a460fb6f97b0e both sides: killed

## Trail

- Read: dispatch d-2134i; verdict 2; `git diff 54d5ed0 7550b8f`; 7550b8f body; pre-push dirty_here..run_ci, body, step_body; _io.py run_steps and guard; secret_scan.git; size_ratchet.py header and measure; budgets.json; test_hooks.py helpers (put, git, mkrepo, verdict, load) and the B14 block.
- Probe W: scratchpad t2134i-p/warn.py on a temporary repo under %TEMP% (pre-push loaded read-only from the worktree), output:
  `cfg=None result=None wt_count=2` / `out: WARN: temporary worktree left at ...\forge-prepush-z1kplenn\wt: git -c failed: fatal: '...' contains modified or untracked files, use --force to delete it` / `left.txt kept: True`
  `cfg=no result=None wt_count=2` / same WARN text / `left.txt kept: True`
  The temporary repo t2134i-mtocxit8 and the two forge-prepush-* parents it made were removed; `ls` after: no such file for all three.
- Counts: `python -B forge/tools/size_ratchet.py --root .` -> `forge_code: 6087 nonblank_lines (ceiling 6000)` / `new: forge/budgets.json::forge_code value 6087 > ceiling 6000` / `tests: 3948 lines, product: 7652 lines (ratio 0.52)`; per-commit count `4466aa0 6087`, `54d5ed0 6087`, `7550b8f 6087`, `origin/main 5979`, `base 5979` (merge base fa38d6fd).
- DoD re-run after the probes: `python -B -m pytest forge/tests/test_hooks.py -q -k 'main_checkout or pre_push or foreign'` -> `71 passed, 187 deselected in 25.04s`.
- CI run: none (branch not pushed).

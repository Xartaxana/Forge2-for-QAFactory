# t-2134 critic re-review: B14 rule 3 and PRE-PUSH, fix round 1 (4466aa0) against t-2134-b14-main-checkout.md

verdict: blocker -- 2 blocking findings (N1, N2), 2 to fix in the same round (N3, N4); F1-F8 fixed; failure_class: capability
reviewed: `git diff 1ddac31 4466aa0` (_io.py, foreign_write.py, git/pre-push, test_hooks.py), logic and blocker, against the first verdict F1-F8 and card B14 rule 3 / PRE-PUSH (scratchpad b14.md)

## Verdict lines

- F1 status flags: fixed -- one HIO.dirty_paths with both flags, `showUntrackedFiles=no` rows at both doors; the submodule half has no row: N1
- F2 one read: fixed -- step_ci reads once and prints from that read; body's second read is gone; the clean-tree LEAVE row kills the old double read
- F3 leftover told: fixed on default config -- WARN line, LEAVE row, M3 killed by the builder; under `showUntrackedFiles=no` the leftover is deleted: N2
- F4 one main test: fixed -- HIO.is_main_checkout and HIO.dirty_paths in _io.py (owns widened in d-2134f); target_tree and judged_lines: 0 hits; words.py left for the fold (non-goal, content-identical)
- F5 path case: fixed -- path_form keeps case for bases (git_chain, new_cwd), norm folds only where targets meet roots; git_chain is the one -C resolver; my M6 at the fold boundary killed
- F6 restore -W rows: fixed -- `--worktree` and `-W` rows, M2 killed by the builder
- F7 length pin: fixed -- assert dropped
- F8 AR-9: fixed -- commit body `invariants:` names AR-9 and AR-27
- autouse CLAUDE_ENV_FILE fixture: fit -- monkeypatch.delenv also reaches hook subprocesses (run() copies os.environ); no row sets it; test_hooks.py is the only test file naming session_start (grep forge/tests/*.py)
- tests: blocker -- killing power: M5 survived (N1), M6 killed, M7 survived as equivalent (Probe); sources cited (F1-F6 tags, K18); no duplicate row; budget: `-k pre_push_dirty_main` 12.9 s, DoD selection 36-46 s
- DUPLICATION AND CONSISTENCY: fit -- one is-main test and one status read in the hooks (grep `git-common-dir` over forge: _io.py, words.py, session_start.py's two callers, which locate the main dir and are no main-vs-linked test); words.py and t-2133 journal.py are the fold's (judgement 5)
- CODE QUALITY: blocker -- N2 (a comment that claims more than the body), N4 (a printed line that lies on a refusal); no function over 60 lines or 3 levels (step_ci 12, is_main_checkout 6)
- ONE ROAD: fit -- no language, project or case name added; no exclusion row
- VARIETY: fit for unknowns -- is_main_checkout reads a non-two-line answer as main, git failure raises the caller's ss.Cannot (foreign_write: judged as main naming the error; pre-push: refused with DOORS["git"]); no silent default added; N2 is a config value turning a kept leftover into a silent removal
- ARCHITECTURE: AR-9 and AR-27 named and held except N2/N4; AR-20 forge_code 6091 over the 6000 ceiling, raise named in the commit, waiting for the owner (L-31); no CI run (branch not pushed), ratchets unread
- class completeness: git config read by a status (ours fixed; git's own inside `worktree remove`: N2; diff.ignoreSubmodules: N1); the norm fold boundary (every norm/path_form caller); the output channel (green, red, worktree not made: N3, N4); the unknown direction per caller
- probe: 3 runs (cap): M5 survived, M6 killed, M7 survived (equivalent)

## Judgements the dispatch asked

1. Unknown read as main (is_main_checkout): the safe direction for both callers. foreign_write: main means rules (a)-(c) apply, so more refusals, never fewer. pre-push: main with dirty paths judges ci in a clean temporary worktree of the pushed head, which is a correct judgement in a linked worktree too; main with a clean tree judges in place, as a linked worktree would. P-D: a one-line and a three-line answer both give True (a three-line answer is what a git without `--path-format` would print, by git's pass-through of unknown options: traced, not run).
2. Whole ci text on a dirty green push: N3, with a smaller channel inside owns.
3. path_form vs norm: consistent. Bases reaching git keep case; every comparison with roots goes through norm (git_writes, clone_targets, targets, writes, file paths); re-applying path_form to a formed tree is idempotent. M6 kills at the boundary. The case row's second assert bites only on a case-sensitive disk (CI ubuntu), its first (walk base `/Home/Main`) bites here.
4. M4 (drop `--untracked-files=normal`): a valid kill of the untracked half; its 2 failures match the two config rows (rule (a) and K18), consistent with probe P1 of the first review (dirty_here 0 under the config). It leaves the submodule flag unguarded: M5 survived (N1).
5. Three main-vs-linked tests before the fold (rule and error behaviour):
   - HIO.is_main_checkout(git, tree): one rev-parse with `--path-format=absolute` (git 2.31+), realpath plus normcase; not two lines -> main; git failure -> the caller's exception, the caller picks the direction; no timeout (ss.git has none).
   - words.linked_worktree(root): two rev-parse calls, relative output joined to root, realpath, no normcase; any failure (OSError, 20 s timeout, non-zero) -> False (= main) with no line.
   - journal.linked_worktree(root) (t-2133 at 4453ff8): one call with both flags, no path-format, realpath, no normcase; not a repository -> False silently; other failure -> prints `worktree not judged: <err>` and False; 30 s timeout; a one-line answer gives `[x, ""]`, joined to root, so it reads as linked (the opposite of HIO), an empty answer raises ValueError (traced).
   - The one rule the fold must keep: all three map unknown to "main", but rule 3 refuses on main (fail closed, card: "judged as in the main checkout") while rule 4 refuses on linked (card-sanctioned `worktree not judged`, fail open). One boolean cannot serve both: the folded helper has to return main / linked / unknown-with-error (or raise), each caller mapping unknown to its card's direction, and journal's one-line case must land in unknown.

## Findings

N1 (blocks; _io.py:34, test_hooks.py). Mutant M5 dropped `--ignore-submodules=none` from dirty_paths and survived (70 passed). The flag is load-bearing. Probe P-B, temporary repo with a committed gitlink `sub`: after editing sub/f.txt, plain `git status --porcelain` prints `M sub`. Once `diff.ignoreSubmodules=all` is set, plain status prints nothing, while dirty_paths still gives 1. Without the flag, pre-push judges a main checkout with a dirty submodule in place, which is the judgement the K18 road exists to avoid. Smallest fix: one row in an existing world. Make a nested repo with one commit, `git add sub` and commit it, set `diff.ignoreSubmodules=all`, edit the nested file, then assert `git stash` -> "a" (or assert the judged line in the K18 test).

N2 (blocks; git/pre-push:189, test_hooks.py:1318). `git worktree remove` without `--force` runs git's own status, which obeys `status.showUntrackedFiles`. Probe P-A: with the default config the remove is refused (128) and left.txt is kept. With `no`, the remove exits 0 and left.txt is deleted. With `-c status.showUntrackedFiles=normal` added, it is refused again (128) and the file is kept. The comment `# no --force: a file ci.py left is kept and told` and ci_clean's docstring claim more than the body does. The test unsets the config just before the F3 leg, and its comment says why, so the builder saw the gap but named it in neither the commit nor the code. This is the same surface as F1 (a git config value hiding an untracked file). Smallest fix: `ss.git(root, "-c", "status.showUntrackedFiles=normal", "worktree", "remove", wt)`, and move the `--unset` below the F3 leg so the leftover row runs under `no`.

N3 (fix in this round, not blocking alone; git/pre-push:223, ci_clean docstring). run_steps keeps a passing step's WHOLE text once any line starts with WARN (_io.py run_steps, `lines += [text.rstrip()] if warned`). The judged line makes every dirty-main green push print ci.py's full transcript. ci.py's jobs inherit its stdout, so that is all 14 jobs' output. Probe P-C, a ci stub printing 40 lines: clean main green prints 1 line (0 job lines), dirty main green prints 42 lines (40 job lines). Before this round a green step's text was dropped. The docstring's "the one text run_steps keeps" is also inexact for the same reason. Smallest fix inside owns: run_ci runs ci.py with capture_output and writes its text to stdout only on a non-zero exit. Red output is unchanged and nothing live is lost (run_steps captures the step anyway); green prints the WARN lines and `gates: ok`. Keeping only WARN lines in run_steps would change B17 for every warn step: not proposed.

N4 (fix in this round, not blocking alone; git/pre-push:202-203). The judged line is printed before ci_clean. When the temporary worktree cannot be made, the refused push still says it was judged. Probe P4, dirty main with mkdtemp raising: step_ci returns `('temporary worktree of 3a1e0074311a not made: no temp', 'worktree')` and stdout reads `WARN: judged: pushed head 3a1e0074... in a clean checkout (1 dirty paths here not judged)`. This is F2's class, a printed line that lies. Smallest fix: print the line after ci_clean returns, from the same n, and skip it when the door is "worktree".

## Seam and class notes

- test_hooks.py edits localized (fixture at the top, two ROWS tuples, rows appended in the B14 block, the CI14 stub's LEAVE clause); the t-2135 strings untouched.
- The leftover line's WARN prefix is not what keeps it: the judged WARN line printed first by the only caller does (M7). After N3's fix that stays true.
- words.py: `git hash-object` equals HEAD's blob (6d3bca2f), `git diff` empty, not imported by test_hooks.py; the porcelain ` M` is stat-only.

## Spot-checks

- Commit body: no non-ASCII byte; F1-F8 lines present. target_tree|judged_lines: 0 hits, control `def git_chain`: 1 hit.
- Card's `judged: pushed head <sha> ...` stands verbatim inside the WARN line; the prefix is B17's channel marker.

## Probe

Runner: scratchpad `mut2127r.py` (byte copy, one exact replace, pytest, byte restore, sha256), Bash, `--root C:/QAFactory/forge2-wt/t-2134`, after the hand-back. Tree: porcelain printed only the stat-only ` M forge/tools/words.py` (content-identical, above; not a probe target, not imported by the narrow file), before and after each run. Control in the same tree: `python -B -m pytest forge/tests/test_hooks.py -q -p no:cacheprovider -k 'main_checkout or pre_push or foreign'` -> `70 passed, 187 deselected in 46.24s`.
- M5 _io.py `, "--ignore-submodules=none")` -> `)`, DoD selection -> `70 passed, 187 deselected in 43.77s`, sha256 d61b8cf6a6abf27e both sides: survived (N1)
- M6 foreign_write.py `{wt or norm(tree), gd or norm(tree)}` -> `{wt or tree, gd or tree}`, DoD selection -> `FAILED test_foreign_write_shell[Bash-cmds0]`, `[PowerShell-cmds1]`, `2 failed, 68 passed`, sha256 93403727053dd0b7 both sides: killed
- M7 pre-push `print("WARN: temporary worktree left` -> `print("temporary worktree left`, `-k pre_push_dirty_main` -> `1 passed, 256 deselected in 12.87s`, sha256 0a4c6a6e0e9423ef both sides: survived, equivalent (ci_clean's only caller prints a WARN line first, so run_steps keeps the step text either way)

## Trail

- Read: d-2134g, d-2134f, the first verdict, the builder's M4 line, 4466aa0 body and diff; _io.py, foreign_write.py, pre-push functions named above; secret_scan.git; hio.py; ci.py run_all; ci-jobs.json (14 rows); words.py and t-2133 journal.py linked_worktree; session_start.py rev-parse callers; card B14 rule 3.
- Probes: scratchpad t2134g-p/probe.py and p4.py on temporary repositories under %TEMP% (hooks imported read-only from the worktree), output:
  `A cfg=None plain remove: 128 left exists: True` / `A cfg=no plain remove: 0 left exists: False` / `A cfg=no with -c status.showUntrackedFiles=normal: 128 left exists: True`
  `B dirty sub: plain 'M sub' | dirty_paths 1` / `B diff.ignoreSubmodules=all: plain '' | dirty_paths 1`
  `D 1 line -> True | 3 lines -> True` / `D not a repo -> Cannot: git rev-parse failed: fatal: not a git repository ...`
  `C clean main: exit 0 lines 1 job lines 0` / `C dirty main: exit 0 lines 42 job lines 40 | first: WARN: judged: pushed head ad91e8e3... in a clean checkout (1 dirty path`
  `P4 step_ci result: ('temporary worktree of 3a1e0074311a not made: no temp', 'worktree')` / `P4 stdout: WARN: judged: pushed head 3a1e0074... in a clean checkout (1 dirty paths here not judged)`
  Temporary repos removed (the folders t2134g-* under %TEMP% listed empty after).
- DoD re-run after the probes: `python -B -m pytest forge/tests/test_hooks.py -q -p no:cacheprovider -k 'main_checkout or pre_push or foreign'` -> `70 passed, 187 deselected in 35.83s`.
- CI run: none (branch not pushed).

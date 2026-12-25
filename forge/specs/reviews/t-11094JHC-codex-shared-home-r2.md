# Re-review t-11096JHC (critic) of t-11094JHC: the fix round for F1-F7

Diff: 44a36a3c..4dc5da17 on w/t-11094JHC (measure/tools/codex_arm.py +18/-9, forge/tests/test_codex_arm.py +20/-2, git diff --numstat). Against: forge/specs/reviews/t-11094JHC-codex-shared-home.md (F1-F7).

## Verdict lines

- codex_arm.py empty() (F1): fit -- the text of F1 word for word: `except FileNotFoundError: return not os.path.lexists(path)` before `except OSError: return False`
- codex_arm.py keep_marks (F2): fit -- `contextlib.suppress(FileNotFoundError)` around `os.remove(refused)`, as F2 wrote
- codex_arm.py sub_agent (F3): fit -- F3's replacement block word for word; the refusal goes out through tools_why as exit 17 (the new parallel row asserts `(17, 0)`)
- codex_arm.py paused() (F4, F5): fit -- F4/F5's block word for word; exists() dropped, FileNotFoundError -> False, any other read or shape error read once more after SETTLE, then exit 10
- tests (Q5): fit -- 3 probes, 3 killed (trail); one row per behaviour, no duplicate; the F6 rows now run on an empty lock and assert each why
- builder deviation 1, F3 wording and exit 17: fit -- it is the wording and the exit F3 itself proposed, not a deviation from it
- builder deviation 2, F1 row on `.sqlite-maintenance.lock` in a shared table: fit -- both lock names reach the same call, `empty(os.path.join(folder, n))` in home_why (codex_arm.py, the `full = [...]` line), so the root lock exercises the same branch as a thread lock. Probe 1 kills the row. One table for the four races (F1, F2, F4, F5) is one row per behaviour
- new holes (edge): none found -- a vanished lock is admitted only when lexists is false (a dangling-symlink lock: stat FileNotFoundError, lstat finds it -> False -> exit 12, the safe way); a pause that fails to parse is read again once after SETTLE, then exit 10; a pause removed between the two reads -> False (a neighbour's had_pause removal, as F4 meant); a missing home -> False, as before (exists() gave False)
- duplication and consistency (Q6): none found: grepped `for again in (True, False)` (paused, first_record: different contracts, a parse retry and a wait for a newline), `contextlib.suppress(FileNotFoundError)` (keep_marks twice, the same form), `os.path.lexists` (empty() only)
- code quality (Q7): none found -- paused() 18 lines, nesting 3 (not over); the new test function 13 lines; no dead branch, no unread result
- hygiene (Q8): fine -- both files `i/lf w/lf attr/-text`; 0 CR bytes in `git show 4dc5da17`
- ratchets (Q9): none -- no ratchet file in the diff. CI: run 51847476398 on head 4dc5da17 (draft PR 296, MERGEABLE), read once and still in progress: list, quick-a/b/c, go-staticcheck, go-crap4go and install-smoke pass; suite, go-cover, go-race, go-windows and install-smoke-windows were pending (not waited on, per the dispatch)
- architecture (Q10): no AR-n touched (as in r1). VARIETY: fit -- the unknown first record that passed silently is now a non-zero exit (F3); no new block or silent default
- role judgment in code (Q11): none -- data shape and file presence only
- one road (Q12): n/a -- a measure/ adapter of one harness; no branch on a project, language or case
- factory node: n/a -- not a factory/ node
- otherwise: lock: empty / one byte / gone at stat / dangling (lexists true) / unreadable size; pause: none / gone at read / gone at the second read / half-written then whole / `{` (stays broken) / passed / future / "unknown"; refused.json: present / gone at remove; first record: session_meta ours / a neighbour's / `{"type": "x"}` / empty / unended / not JSON -- each traced to its exit above
- siblings: the three siblings r1 dropped (two exits 15 at once, a fresh pause removed by a had_pause session, limits_seen whole reads) stay dropped: the fix does not touch them (the exit-15 `open(refused, "w")` branch, the paused.json removal in keep_marks and limits_seen are unchanged)
- class completeness: surface as in r1 (a shared-home file a neighbour changes between our check and our use); all four sites r1 named are closed (empty, keep_marks remove refused, paused exists->read, paused during write_pause); no new site added by the diff
- probe: 3 runs through forge/tools/mutate_once.py --root C:/QAFactory/forge2-wt/t-11094JHC, a green control beside each: 3 killed
- replacement texts: none
- verdict: fit -- 0 blocking. Accept still needs the final green of CI run 51847476398 (the Lead's acceptance step, COORDINATOR Acceptance)

## Findings, one line per r1 finding

- F1: fixed -- the code matches F1's text; row `[os-stat-.sqlite-maintenance.lock--None-0]`; probe 1 killed it
- F2: fixed -- the code matches F2's text; row `[os-remove-refused.json--None-0]`, traced: on ea1d3933 the unsuppressed remove raised FileNotFoundError -> main exit 1 != 0; the path the patch compares is `os.path.join(a.home, "refused.json")` with a.home = `str(world.home)`, the same string form probe 1 showed matching for `os.path.join(folder, n)`
- F3: fixed -- the code matches F3's block; the row `('{"type": "x", "payload": {}}\n', "", (17, 0))` was added as F3 wrote. Traced: on ea1d3933 sub_agent returned None for this row -> exit 0 != 17
- F4: fixed -- the code matches; row `[Path-read_bytes-paused.json-{"reset": 1}-None-0]`; probe 2 shows the row reaches the race branch (a removal by the neighbour at read time made exit 10 -> killed)
- F5: fixed -- the code matches; row `[time-sleep-paused.json--{"reset": "unknown"}-23]`; probe 3 (no second read) killed it
- F6: fixed -- `lock.write_text("")` before the loop, each name asserts `{"exit": 12, "why": "the home holds thread-writer-locks/" + name}`. Traced against r1's probe 1 (`.lock(\.bak)?`): the empty `.lock.bak` would pass the name rule and the size check -> exit 0 -> the assert fails. The builder reports probe 1 killed; I did not re-run it (the 3-run cap)
- F7: fixed -- the dispatch carries the builder's layer (66 passed; red-before on ea1d3933 5 failed; size_ratchet, lint_ratchet, ci.py --local exit 0); draft PR 296 is open and its CI run has started (see Q9)

## Seam and class notes

The diff touches only codex_arm.py functions this node owns (empty, paused, sub_agent, keep_marks) and adds rows to test_codex_arm.py; it reorders nothing. The F3 refusal holds on Codex's own files: the price spec measures session_meta as the first record of all 46 files, and a killed leftover (in `old`) or our own file (`own`) is skipped before the check.

## Spot-checks

- The builder's red-before claim (5 failed on ea1d3933) was not re-run: that needs a checkout of ea1d3933 in a tree I may not change. It is consistent with probes 1-3 (each puts back the old behaviour of one row and fails exactly that row) and with the traces of F2 and F3 above
- The four row ids failed singly under the mutants: each mutant failed 1 row and left 3 passing, so the rows do not depend on one another

## Trail

- Read: r1 verdict (whole); `git diff 44a36a3c..4dc5da17`, `git log -1 4dc5da17`; codex_arm.py lines 34, 40-70, 168-224, 338-370, 430-480, 575-640; test_codex_arm.py grep of world/home/rows (World passes `--home str(self.home)`).
- `git status --porcelain` before the probes, after them and after the DoD run: empty each time.
- `gh pr checks 296` (once); `gh pr view 296` -> head 4dc5da17, draft, MERGEABLE; `gh run view 51847476398` -> head 4dc5da17, in_progress.
- Probe 1: `        return not os.path.lexists(path)  # gone since the walk` -> `        return False  # gone since the walk`, test ::test_a_file_a_neighbour_changes_under_us_is_no_failure: control `4 passed in 3.77s`; mutant `1 failed, 3 passed in 4.88s` (FAILED [os-stat-.sqlite-maintenance.lock--None-0], AssertionError at test line 255); `outcome: killed`.
- Probe 2: the FileNotFoundError clause of paused() returns exit 10 when the read was cut by the neighbour (a reachability mutant: does the row reach the race), same test: control `4 passed in 7.49s`; mutant `1 failed, 3 passed in 6.00s` (FAILED [Path-read_bytes-paused.json-{"reset": 1}-None-0], AssertionError); `outcome: killed`.
- Probe 3: `            if not again:` -> `            if again:` (no second read), same test: control `4 passed in 2.96s`; mutant `1 failed, 3 passed in 3.35s` (FAILED [time-sleep-paused.json--{"reset": "unknown"}-23], AssertionError); `outcome: killed`.
- DoD: `python -B -m pytest forge/tests/test_codex_arm.py -q -p no:cacheprovider` (worktree): `66 passed in 45.45s`.
- `git ls-files --eol` on both files: `i/lf w/lf attr/-text`; `git show 4dc5da17 | grep -c $'\r'` -> 0.

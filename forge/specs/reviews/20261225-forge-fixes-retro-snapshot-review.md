# Review t-11082RIL: retro git refusals split, snapshot untracked count

Reviewed: `git diff origin/main...f3ae27f8` (b5327136 to f3ae27f8), worktree /home/user/wt-f/t-11082RIL.

Verdict: fit_with_fixes. Blocking: 0. Two fixes, both for this round.
failure_class: spec (F1: the edges ask `sum` to leave the shared part out and do not ask it to say so; F2: a prose reader outside the owns)

## Verdict lines

- retro write (G1, G2, G3, G4, G6): fit -- run over a copy of all 31 sessions: own and shared are apart, for example `refuse (git hooks): pre-push=1; shared file, not split by session: pre-commit=4 pre-push=55` (ca8be048); at most 40 lines printed
- retro check (G5, question a): fit -- exit codes and verdict texts are identical for all 31 files on both heads
- retro sum (G5, question b): fit_with_fixes -- no shared line is added, but the omission is silent (F1)
- empty `session` value (question c): fit -- it goes to the shared part: printed, not claimed as own
- snapshot status (S1 to S5): fit -- clean, untracked only, staged plus untracked, deadline and git failure each give the right text
- fixtures of f3ae27f8 (question d): fit -- see Spot-checks 4
- open tasks snag (question e): fit -- drop it, reason in Seam and class notes
- readers of the old form (question f): fit_with_fixes -- no code parses it; one prose carrier is now false (F2)
- tests (Q5): fit -- 3 of 3 mutants killed; one row per new behaviour; tests +25, code +29
- duplication and consistency (Q6): none found: grepped `refuse \(git hooks\)`, `git-hooks`, `untracked` over forge/tools, forge/hooks, measure/tools; GIT_SHARED is one constant used by render, check and sum
- code quality (Q7): fit -- cmd_sum is 35 lines, no new function is over 10
- hygiene (Q8): fit -- no CR in the diff
- ratchet raises (Q9): none -- no baseline or budget file in the diff
- architecture (Q10): fit -- GIT_SHARED has one writer (render) and two readers (check, sum), walked both ways; the commits name no AR-n and I found none touched
- VARIETY: fit -- no value stops a stage
- role judgment moved to code (Q11): none
- one road (Q12): fit -- no language, project or case name in the diff
- factory node: n/a -- forge tools only, nothing under factory/
- otherwise: fit -- tried `session` absent, empty, own and foreign; a stored line `0; shared file...`; no git-hooks journal; git failing. A foreign key is left out of this session, as G3 asks
- class completeness: retro.py's other window readers of the shared file walked (`problems`, `tally` repeats, `git_word`); the snapshot's other sections walked; F2 is the one leftover

## Findings

**F1 (does not block; fix this round). `sum` drops the shared refusals without a word.** forge/tools/retro.py::cmd_sum, the `total_c.update({...})` line.
Input: the copy of logs, `sum --since 2026-11-01`. Base prints `pre-commit=26 pre-push=301` (each line once per overlapping window). Head prints `pre-push=7` and nothing else, though 21 of 31 sessions had shared lines. On seeded builder/T10's week, head prints `refuse (git hooks): 0` for a week with refusals. The B9 weekly reading uses this output, so it would read an unknown as zero. The owner's sentence also asks for the count to be "printed as shared".

In `session_counts`, before its `return`:

```python
    c["shared_in"] = int(GIT_SHARED in "\n".join(counts_lines(text) or []) or any(k.startswith("gitshared:") for k in c))
```

In `sum_tail`, before `if any(filed.values()):`:

```python
    if total_c["shared_in"]:  # left out is said, never a silent zero
        out.append("refuse (git hooks): shared-file lines not split by session, left out for %d of %d sessions" % (total_c["shared_in"], used))
```

In the module docstring, replace `` `sum` leaves it out; `` with `` `sum` leaves it out and says for how many sessions; ``.

In `test_retro_git_refusals_own_and_shared`, replace the line `assert retro_run(... "check" ...)[0] == 0 and mine + "\n" in sum_out(tmp_path, env)` with:

```python
    left = "refuse (git hooks): shared-file lines not split by session, left out for 1 of 1 sessions"
    assert retro_run(tmp_path, env, "check", str(path))[0] == 0 and all(l + "\n" in sum_out(tmp_path, env) for l in (mine, left))
```

and the last line with:

```python
    assert all(l + "\n" in sum_out(tmp_path, blind(tmp_path)) for l in (mine, left))
```

**F2 (does not block; fix this round). A mechanism row now describes the old behaviour.** forge/mechanisms.json, row `forge/tools/retro.py`, `protects`: "an older one from the frozen git-hooks.jsonl by window (L-650BVV)". A keyless line in the window is no longer counted. The file is outside the builder's owns. Replace that phrase with:

`a line of the frozen git-hooks.jsonl with no session key is printed apart as shared (L-650BVV, t-11082RIL)`

In the same row `667 nonblank lines of code` becomes `684` with F1 applied (681 without).
In the row `forge/tools/snapshot.py`, `108 nonblank lines of code` becomes `112`.

replacement texts: F1, F2 re-read; not re-read: none. Applied to a scratch copy: both test files 334 passed. Traced by run: `sum` with the shared file, without it on new-form files, without it on old-form files, and on T10's week; `check` on all 31 files is unchanged.

## Seam and class notes

- (b) One path can still add neighbours' refusals: `git_from_file`, for an old-form file on a host with no git-hooks journal. It gives `pre-commit=12 pre-push=200` on both heads. This is the builder's declared residual, allowed by G5. The journal is tracked by git, so an ordinary checkout never takes this path. No fix.
- (a) 15 of the 31 files are red under `check` on this copy, on base and head alike, and the git line is the only differing line in all 15. The cause was not traced. This diff neither causes nor changes it.
- (e) Drop the snag. Over the 211 snapshots on disk the open tasks section peaks at 35 lines, 601 characters; the status section reached 106 lines, 5705 characters. Open tasks are what the next session recovers from, so a cut would hide a dispatch to save almost nothing.
- Seeded packets quote the old figures (builder/T10 expects 6 from unpatched code). seeded.py exports arm trees from a pinned sha, so this diff does not reach them.

## Spot-checks

1. "None of the 105 lines has a session key": holds. `wc -l` 105, `grep -c '"session"'` 0, last line 2026-12-25T05:06:42Z.
2. "Same exit code for all 31 files": holds. `cmp` of the per-file exit code and verdict text is equal; 16 exit 0, 15 exit 1 on each head.
3. No parser of either form: `refuse \(git hooks\)` hits only retro.py (6), test_start_tools.py (12) and test_token_tools.py (8). forge/hooks, .claude/skills and measure/tools give 0. Positive control, same command shape: `\[cut: %d of` finds retro.py and snapshot.py. session_start.py reads snapshot names only; pre_compact.py reads the exit code and printed output. measure/tools/calibration.py takes only the transcript counts and `retro.GIT`.
4. Fixtures: the two keyed lines keep `pre-commit=2` as own. The two keyless lines lie outside the window, and HAND compares the whole block, so a window error would still show. `many` stages 205 files and expects `[cut: 200 of 205 lines shown]`, so it still tests the cut. The other `test_snapshot` rows are untouched.

## Trail

- Read: the whole diff; retro.py 1-229 and 355-807; snapshot.py whole; test_token_tools.py 366-520; the new test rows; the three commit messages; 20261225-git-hooks-journal-draft.md by grep; mechanisms.json rows of both tools; seeded builder/T10 card, task and part of its key.
- Control before the probes: `pytest test_start_tools.py test_token_tools.py -k "snapshot or own_and_shared or retro"`: 96 passed; `git status --porcelain` empty before and after.
- Probes, `mutate_once.py --root /home/user/wt-f/t-11082RIL`:
  - `place` counts every shared line as `git:`: `outcome: killed` (test_start_tools.py:710)
  - `if not split:` to `if False:`: `outcome: killed` (:713)
  - `status` keeps the `??` rows: `outcome: killed` (:20)
- Runs on `git archive` copies of origin/main and f3ae27f8 with a copy of logs/: `check` on 31 files, `sum`, and `write` then `check` for 31 sessions (all exit 0).
- CI: `git ls-remote origin refs/heads/w/t-11082RIL` prints nothing (control: main prints a sha), so the branch is not pushed and has no CI run. The ratchets are unread here; the pull request's run decides them.
- Scratch: /tmp/claude-0/s/850366463201/scratchpad/t-11082RIL-1/ (`fix/` holds F1 and F2 applied).

# Re-review t-11082RIL: fix round of F1 and F2

Reviewed: `git diff f3ae27f8..646c795a` (3 files, +9 -5), worktree /home/user/wt-f/t-11082RIL, against F1 and F2 of 20261225-forge-fixes-retro-snapshot-review.md.

Verdict: fit. Blocking: 0. No new findings.

## Fixes

- F1: fixed: forge/tools/retro.py (`session_counts`, `sum_tail`, module docstring); forge/tests/test_start_tools.py::test_retro_git_refusals_own_and_shared
- F2: fixed: forge/mechanisms.json, rows `forge/tools/retro.py` and `forge/tools/snapshot.py`

## Verdict lines

- diff equals the prescription: fit -- all four code blocks of F1, its docstring phrase and the F2 phrase stand word for word; the old F2 phrase is gone; nothing else changed
- sum with shared lines: fit -- it now names 21 of 31 sessions (since 2026-11-01), 20 of 21 (12-20) and 9 of 10 (12-25); that line is the only difference from f3ae27f8's output
- sum without shared lines: fit -- no such line; the output is byte-equal to f3ae27f8's, and its `refuse (git hooks): 0` is a true zero
- check: fit -- exit code and output are the same for all 31 files on both heads (16 exit 0, 15 exit 1; the red ones were red before this fix)
- mechanisms numbers: fit -- measured retro.py 684, snapshot.py 112, as written
- tests (Q5): fit -- 2 of 2 mutants killed; the existing row was extended, no duplicate row
- duplication and quality (Q6, Q7): none found: the branch reuses GIT_SHARED and `counts_lines`; the builder's complexity figures (5 and 6) were not re-measured
- VARIETY and otherwise: fit -- tried shared lines in the journal, shared lines only in the stored file (no git-hooks journal), and none; each is said rightly and nothing stops a stage
- one road, factory node: fit, n/a -- no language or project name; nothing under factory/
- hygiene (Q8), ratchet raises (Q9): fit, none -- no CR in the diff; no baseline or budget file in it
- class completeness: none -- a re-review of a fix round; the first review walked the class

replacement texts: none

## Trail

- Read: the fix diff whole; the first review whole; retro.py whole.
- Prescription: a script looked up each `python` block of the review, the docstring phrase and the F2 phrase in the files at 646c795a: all found. A word diff of mechanisms.json shows only the phrase and the two numbers.
- Runs on `git archive` copies of both heads, each with a copy of the main checkout's logs/:
  - `check` per file: `cmp` of exit codes and output hashes is equal, 31 files.
  - `sum --since` 2026-11-01, 2026-12-20, 2026-12-25: `diff` shows one added line each.
  - Quiet world: the full journal with only the 8 retro files whose window ended before the first git-hooks.jsonl line (2026-12-19T13:30:38Z). `sum` exits 0, `cmp` equal, `grep -c shared-file` 0. It was built this way because `--since` sets only a lower bound and every later date on the real logs still includes shared lines.
- Counts: `size_ratchet.nonblank` run on the 646c795a copy.
- Control before the probes: `git status --porcelain` empty; the test row: 1 passed.
- Probes, `mutate_once.py --root /home/user/wt-f/t-11082RIL --target forge/tools/retro.py`, on that row:
  - the stored-file half of `shared_in` dropped: `outcome: killed`
  - `if total_c["shared_in"]:` to `if False:`: `outcome: killed`
- After the probes: status empty, HEAD 646c795a.
- Not rerun: the builder's 334 passed and `ci.py --local` (attached layer).
- CI: `git ls-remote origin` shows no w/t-11082RIL (control: main prints a sha), so there is no CI run to read; the pull request's run decides the ratchets.
- Scratch: /tmp/claude-0/s/850366463201/scratchpad/t-11082RIL-3/

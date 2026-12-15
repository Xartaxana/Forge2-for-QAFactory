# Code review: L-462WAS part E (cloud start lines, old repos line) -- critic t-10349WAS

Reviewed: branch w/t-10346WAS at f4c2be74 (base 31fe1c51), builder t-10346WAS, against forge/specs/20261215-cal2-L-462WAS-draft.md N1 (rulings R1-R7) and the plan re-review. All runs were done in scratch copies (scratchpad/t-10349WAS-1..3). The builder worktree and the main checkout were not written; their `git status --porcelain` was empty before and after.

## Verdict lines

verdict: L-462WAS N1 (session_start.py, test_start_cloud.py, mechanisms.json): fit -- 0 blocking findings; the code is N1's exact text
- fit to the draft: fit -- both python blocks of N1 (1)-(2) appear byte-for-byte in the file (scripted `block in file`: True, True); render, fit, compose and the three docstrings are as drafted in (3)-(6); the mechanisms.json row equals the base with the draft's three replacements applied (scripted compare: True); the other row holding `742 nonblank` (carry.py) is untouched
- edges (N1 table, R5, R7): fit -- 1, 2, 3, 7 and 8 are checked live or by the tests; 4, 8 (file), 9 and 10 by function on scratch dirs (Spot-checks); 5 was not run, because uid 0 lists a 000 directory
- CAP 9500 at the boot_page ceiling (6104 B): fit -- every live start is at most 9490 B, and the re-read line is last in every case (Spot-checks)
- live states from a main-checkout-like copy: fit -- `not attached` x2, `attached` + `not attached`, `attached` x2 (folder `forge-for-qafactory`, lower case), `unknown -- linked worktree` x2; off the cloud the line has no states
- tests (Q5): fit -- 3 of 3 hand mutants killed; the control was green on and off the cloud; 3 passed in 0.42-0.91 s; one world; tests +43 vs product +43 nonblank (size_ratchet figure); every expected value comes from the draft, CAP or budgets.json; no duplicate row
- one road: fit -- the host signal is a data row (CLOUD_HOSTS); the repos line prints on every host by one road (Q4(a)); the Codex row is node N2 with its executor; the states-only-on-cloud branch serves the task's own condition
- factory node: n/a -- a forge hook; no factory/ file is touched
- VARIETY: fit -- an unknown attach state prints `unknown -- <why>` and never `not attached`; nothing blocks; exit 0 as before
- architecture: fit -- the forge invariants (1)-(5) of draft section 1 hold (order, CAP, never-cut set, level 5 after 4, docstring); the draft says no frame-spec section 1 invariant applies, and the commit carries the drafted `axis 1` line
- DUPLICATION AND CONSISTENCY: none found: a case-insensitive grep of `CLAUDE_CODE_REMOTE`, `add_repo`, `Xartaxana/QAFactory`, `Forge-for-QAFactory`, `listdir\(os\.path\.dirname|listdir\(parent` and `git show origin/<branch>` over forge, factory, .claude and CLAUDE.md (excluding forge/specs) hits only session_start.py and the new test in code; the other hits (owner-words.yaml, worklist.yaml, archive) are records. Positive control: the same grep finds session_start.py. `beside` reuses `linked_kind` and `clip`. It resolves no main-checkout path of its own (HIO.main_checkout, _io.py:373, is not needed, since `beside` runs only when kind is `main`). The tokenizer and the refusal-text builder are not touched.
- CODE QUALITY: fit -- the new functions are 9-13 lines with nesting at most 2; ruff C901 (max 1, to read the numbers) gives beside 3, cloud_text 2, repos_text 1, fit 7, all under 20; no noqa and no lambda were added to the hook; LF endings are kept (0 CR in base and head)
- seams: fit -- `git diff --stat 31fe1c51` names only the 3 owned files; the render tuple gains 2 names between WHERE and field, and nothing is reordered; the sibling drafts L-457/458/461/463 add no start-print line (Spot-checks)
- ratchet rows: none raised (no baseline file in the diff)
- ratchets/CI: not read -- `git ls-remote origin refs/heads/w/t-10346WAS` is empty and there is no CI run on the branch (control: `gh run list -L 1` lists a run); the batch's CI decides
- mechanical layer: not attached to this dispatch (builder DoD 1, 7 and 9 tails); a request to the Lead, not blocking. I measured M1 step 3 (785) and DoD 9 (+43/+43) myself.
- class completeness: walked cut levels -1..5 for cloud and off-cloud, with and without a session id, at today's BOOT (6022 B), at the ceiling, and above it (level 5 live); main checkout and linked worktree; attach states for none, one, both, mixed case, a FILE sibling, root named qafactory, a trailing separator, and an unknown linked_kind; sibling parts A-D and L-463
- probe: 3 mutants, 3 killed (M1-M3 below). The runner with `--root` does not exist (tool: none yet). Per the dispatch ("mutants by hand on scratch copies"), each mutant ran through a scratch script on scratchpad/t-10349WAS-2, never on the worktree: byte copy, edit, narrow test, byte restore, sha256 compare (2acc6b4e... before and after, `restore: ok` x3). Status was clean before and after; the control was green in the same tree.

## Findings

None blocking and none to fix before merge.

## Seam and class notes

N-1 (measured; a ruled decision, not reopened). On this repository's state today, every cloud start drops to level 4. The same scratch copy, `--root`, no session id, today's BOOT:
- base hook: 9440 B, no cut;
- new hook: 9308 B on the cloud, cut `names`, `open list`, `work list`, `2 rows`, `2 live neighbours`;
- new hook off the cloud: 9484 B, level 1.

Base slack is 60 B today, so the 546 B of repos line plus cloud block (168 + 378) pushes past four levels. The open list, the work list, the process rows and the live neighbours are cut on each cloud start, while the advice block stays whole. This is within R7 ("as for any growth") and R2 (cut LAST), so the code is right as ruled. Section 3's table (level 1 at today's BOOT) is stale against today's state. Proposal, the Lead's decision: if the neighbour rows should outrank the roads on the cloud, open a node (owner: the Lead) to move the cloud block's cut before level 4 or to shorten CLOUD_ROADS. Nothing changes in this round.

N-2. The edge 13 mutant (`n)), 5)` -> `4)`) is guarded only by the DoD 5 grep. That was the draft's named `tests not written` order, accepted at the plan gate, so it is not reopened.

## Spot-checks

- Exact texts: the cloud block is 378 B, the cut form 108 B, the repos line off the cloud 140 B (with newline), matching the draft's byte table. None holds `cut` except CLOUD_CUT. `' TRUE\n'` turns the block on and its head prints the row value `true`, not the raw value. `false`, `1`, an empty value and an absent variable all give `('', '')`.
- Live starts at BOOT 6104 B, main-like copy (a clone with the worktree's files and origin/main = d7ed7de3, matching the main checkout):
  - cloud: 9334 B with a session id, 9360 B without, both level 4;
  - off the cloud: 9380 / 9406 B, no cut;
  - linked worktree on the cloud: 9464 / 9490 B (level 4);
  - linked worktree off the cloud: 9487 / 9458 B;
  - in every case the repos line follows `landing:` (WHERE's last line) and `re-read now` is last.
- Level 5 live: a linked worktree with BOOT 6404 B (over the ceiling) printed `cloud host (CLAUDE_CODE_REMOTE=true) [cut: roads; CLOUD_HOSTS, CLOUD_ROADS in forge/hooks/session_start.py]`, then the re-read line. The start was 9520 B because a valid BOOT is never cut, which is base behaviour above the ceiling.
- Edges by function: root `p/me` beside `qafactory/.git` and a FILE `Forge-for-QAFactory` gives `attached; not attached`; the same with a trailing `/` gives the same; root `p/qafactory` gives `not attached` (itself excluded); linked_kind patched to `unknown` gives `unknown -- git timed out after 5 s` x2; a missing root gives `unknown -- fatal: cannot change to ...` (clipped).
- Mutants (narrow file, CLAUDE_CODE_REMOTE unset):
  - M1: render `[cut >= 5]` -> `[cut >= 4]`: killed, by test_cloud_block_cut_last;
  - M2: beside `if kind != "main"` -> `if kind == "unknown"` (a linked worktree gets listed): killed, by T3;
  - M3: cloud_text drops `.strip().lower()`: killed, by T3 (`' TRUE\n'`);
  - no failure was at import or collection.
- Tests: on the cloud the narrow file passed 3 in 0.91 s, and DoD 3 (`test_hooks.py test_start_tools.py -k ...`) passed 61; with `env -u CLAUDE_CODE_REMOTE`, 3 in 0.62 s and 61. In the builder worktree, 3 passed on and 3 off.
- Volume: size_ratchet on the base worktree reports tests 16274 / product 22397; on head, 16317 / 22440. That is +43 / +43, so `t1 - t0 <= p1 - p0` holds exactly. The nonblank count of session_start.py is 742 -> 785, which equals mechanisms.json `cost`.
- Siblings: owns lines of L-457 (retro.py, test_start_tools.py), L-458 (worklist/words), L-461 (seam row: session_start.py untouched; import of ci only), L-463 (part E untouched); none adds a print line.

## Trail

- Read: the given diff (whole); draft sections Revision r1/r2, 1 (frame lines), 2 (N1 whole: M1, code, exact output, edges, tests, DoD), 3; plan re-review (verdict lines, F8-F10, seam notes); session_start.py hunks plus driver_text, linked_kind, linked_line, write_session_env, body; journal.py linked_worktree; budget.py clear_marks; budgets.json boot_page.
- Commands:
  - python compare of the draft's code blocks with the file (`963 True`, `1986 True`);
  - mechanisms.json replace-and-compare (`True 1 2 1`);
  - the scratch copy built by `cp -a` + `git clone --no-checkout -b w/t-10346WAS` + `reset`;
  - pytest runs as above;
  - scratchpad/t-10349WAS-tools/meas.py (4 live starts per tree) on today's BOOT, the ceiling, attached siblings, wtL linked, and BOOT 6404;
  - the base hook from wtB with `--root` against the same copy;
  - scratchpad/t-10349WAS-tools/mut.py x3;
  - `ruff check --select C901`;
  - size_ratchet on wtB and head;
  - greps for duplication with a positive control;
  - `gh run list --branch w/t-10346WAS` (empty) with control `gh run list -L 1`;
  - `git ls-remote` (empty).
- Not run: ci.py ratchets (the batch CI's job), docker, full suites.

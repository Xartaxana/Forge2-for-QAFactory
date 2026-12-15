verdict: blocker
failure_class: recon (the designer's name search `^[A-Z_]+ = ` misses the tuple assignment `B, E = ...` in test_start_tools.py; the new table rebinds `B`)
reviewed: forge/specs/20261215-cal2-L-457WAS-draft.md at caa774c0 (round r1, t-10327WAS), fix diff scratchpad/l457-r1.diff, first verdict t-10332WAS (forge/specs/reviews/20261215-cal2-L-457WAS-plan-review.md)

(1) first verdict answered: fit -- finding 1 (i) rows 1-3, (ii) rows 4-5 and (iii) row 6 are kept as prescribed. Every cut row is listed under `tests not written` with its reason. Finding 2 (a) and (b) are worded as asked in Direction of error, each with an edge row in section 3.
(2) A1.1-A1.5 byte-identical to 87e5248f: fit -- the 7 code fences have equal sha256. Outside the fences only the A1.1 note and the A1.6 heading changed. The new A1.1 claim holds by trace (Spot-check 2).
(3) test lines at most code lines: fit -- the test block adds 31 lines (27 nonblank). retro.py adds 33 (31 nonblank) and removes 5.
(4) kept rows red on today's code, green on the draft code: blocker -- the -k run of the table gives 8 passed. The full narrow file DoD 1 names gives 8 failed, 56 passed (finding 1). Red-before: 3 of 8 rows (finding note 2).
tests (Q5): blocker -- finding 1. No duplicate row. Every expected value comes from the spec or the first verdict.
one road, factory node, variety, gate C1, F1, F2: not re-judged (first verdict fit; the code is unchanged)
duplication and consistency: none found: the table reuses retro_store_fixture, retro_run, blind and DAY. Grep of the six new module names over the base test file finds only `B` (finding 1).
code quality: none found beyond finding 1. The longest new line is 150 chars; the base file's longest is 192 (17 base lines are over 150).
class completeness: surface = module-level names of a block appended to a shared test file. Walked: A, B, STORE, PAST, GIT4, LIST_ONLY and the new test name against the base file. Only `B` collides; `A` has 1 hit, in a comment.
probe: none -- plan gate; forge 2 has no mutation runner with `--root`. The draft's code and table were applied verbatim to scratch trees, as the dispatch asks.

## Findings

1. Blocks the merge. In forge/specs/20261215-cal2-L-457WAS-draft.md, A1.6 fence, the line `A, B = ("  task t-9784JGZ: 2\n", ""), (...)` and the row lines that use `[A]`, `[B]` and `[A, B]`.
   - The table is appended at module level, so `B` replaces the base file's constant `B, E = "<!-- retro:counts:begin -->", "<!-- retro:counts:end -->"`. That constant is the file's last module-level `B, E` assignment, after DAY.
   - Input: append the fence verbatim and run DoD 1 (`pytest forge/tests/test_start_tools.py`).
   - Wrong output: 8 failed with `TypeError: can only concatenate tuple (not "str") to tuple` at the `edit_file(tmp_path, B, B + ...)` calls. The failing tests are test_retro_sum_old_file_stays_absent_without_the_transcript, test_retro_sum_reads_the_stored_git_hooks_line, test_retro_sum_ignores_a_stored_git_hooks_line_that_is_no_pairs x5 and test_retro_sum_with_a_git_hooks_journal_never_reads_the_stored_line.
   - The first verdict's table did not hit this: it bound no `B` (87 passed). The bug is new in r1.
   - The draft's snag clause covers only a failing `assert old in text`. A builder who follows the spec verbatim gets a red DoD 1 and has to deviate.
   - Fix: rename the pair, e.g. `EDIT_A, EDIT_B`, in the definition and in the 3 row uses. Measured on a scratch tree with the draft's code: 64 passed. The line count stays 31. The longest row line grows about 12 chars and stays under the file's 192. The section 9 trail should also name a search that sees tuple assignments, e.g. `^[A-Z_, ]+ = `.

Note 2 (measured, not a finding). On today's code with the table appended, 3 of 8 rows are red-before, all as assertion reds (`assert (1 == 0)` twice, then a missing PAST note): row 1 (real file untouched) and rows 4 and 5 (recount cut earlier). Rows 2, 3 and 6 (the (a), (b), (c), store-line and git-only exit-1 rows) pass on today's code. The first verdict predicted this (Spot-check 5: they guard the new code against over-hiding, the item-B shape, not against the false red) and prescribed them anyway in (i) and (iii). So the dispatch's edge "red-before on today's code" holds for the regression rows only, as the first verdict scoped it.

## Seam and class notes
- The owns are unchanged: only retro.py and test_start_tools.py. The table adds no `import retro`, as the section 5 readers row now says.
- The fix changes no expected value and no row, so the red-before set of note 2 stays the same (derived: a rename only).

## Spot-checks
1. Volume (DoD 9's claim). `diff orig tree` gives retro.py 33 `>` and 5 `<` lines, and test_start_tools.py 31 `>` lines. Nonblank: 31 code against 27 tests. This matches the draft's 31 (27 nonblank) and +33/-5.
2. The A1.1 claim that "the real-file untouched row proves CUT_RE", traced in recut. If CUT_RE missed the marker, `shown` would keep the marker line, so total = 24 and room = 20. The re-cut would then end in `[cut: 5 of 24 ...]`, which is not the file's `10 of 29`, so the row goes red. The claim holds.
3. The live file on the draft code: `retro.py check logs/retro/339087cb-...md` in the patched scratch tree gives the store note, `check ok` and exit=0.
4. Negative "no other collision": Grep for each of the six names over the base file. The positive control is `B` itself, with 25 lines. STORE, PAST, GIT4 and LIST_ONLY have 0; the new test name has 0.

## Trail
- Read: the first verdict (whole), the r1 diff (whole), TESTING.md items 1-8, and the draft's DoD (section 4). Also recut and judged_here in the patched retro.py, and lines 467-470, 495, 547 and 564 of the base test_start_tools.py.
- `git diff --stat d7ed7de HEAD -- retro.py test_start_tools.py test_token_tools.py` is empty. `git rev-parse --short=8 origin/main` gives d7ed7de3.
- Scratch /tmp/claude-0/s/474157687736/scratchpad/t-10337WAS-1:
  - old.md and new.md come from `git show 87e5248f:` and `git show caa774c0:` of the draft. new.md matches the worktree draft per cmp.
  - blocks.py: `blocks 8 8`. Fences 0-6 `True` with equal hashes. Fence 7 (tests) differs, 118 lines before and 31 after.
  - apply.py applies the draft's fences to a `git archive HEAD` tree. tree/ gets code and tests; base/ gets tests only, and its retro.py is unchanged.
  - `pytest forge/tests/test_start_tools.py -q -p no:cacheprovider -k test_retro_check_cut_file_after_a_host_local_drop`: tree `8 passed, 56 deselected in 1.45s`. Base `3 failed, 5 passed`, with the failures calls0, calls5 and calls6, each `assert (1 == 0)` or the missing PAST note.
  - Full file, tree: `8 failed, 56 passed in 10.69s`, `TypeError: can only concatenate tuple (not "str") to tuple` at test_start_tools.py:495, 547 and 564.
- Scratch /tmp/claude-0/s/474157687736/scratchpad/t-10337WAS-2:
  - ctl/ (HEAD, untouched): `56 passed in 9.98s`.
  - fix/ (draft code, table with `A, B` renamed to `EDIT_A, EDIT_B`): `64 passed in 11.44s`.
  - t-10337WAS-1/base full file: `11 failed, 53 passed` (the 8 collisions plus the 3 red-before rows).
- Line lengths: the base file's longest line is 192 chars (17 over 150); the new block's longest is 150.
- `git status --porcelain` in the main checkout shows only another session's draft (L-461WAS). This review wrote only this file.

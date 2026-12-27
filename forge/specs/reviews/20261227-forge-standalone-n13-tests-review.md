# Review: node draft of N13, tests of measuring tools (plan gate, t-11251ZSB)

Reviewed: `forge/specs/20261227-forge-standalone-n13-tests-spec.md` at e71a583431fb (39,794 bytes). The frame and the ruled forks are taken as given.

**node draft N13: blocker -- the design holds when built, but five of its statements stop a builder who follows it literally; all are text fixes, no new design**
failure_class: spec
blocking: 6 (fixes 1 to 6)

How it was checked: I built the draft in a scratch clone (the moves, the splits, `test_home.py`, helpers, the changed rows), wrote the comparing script by section 7, and ran both on real id lists. A tracer logged the project files that 29 general test files open.

## Findings

1. **Section 7. Blocks. The comparison can never be green.** Four ids hold an absolute path.
   - `test_seeded.py::test_launch_through_arm[verdict-judge-<root>/forge/tests/fixtures/refusing_arm.py-...]` changes with the move itself, on the runner too: 1 LOST, 1 NEW, always.
   - Three more hold the checkout's path (`test_arm_prepare` 2, `test_trap_scan` 1). They differ when the two lists come from two folders, and pytest replaces a long path by `field1` or `given2`.
   - Section 7, step 1, first sentence becomes: "In one worktree, at `B` (`git checkout --detach <B>`), then at `H`: some ids hold the checkout's path, so both lists come from the same folder."
   - Add to point 2 of the script: "In every id, `forge([\\/]+tests[\\/]+fixtures[\\/]+refusing_arm\.py)` becomes `measure\1`: one parameter of `test_launch_through_arm` is that file's path."

2. **Sections 2.3, 2.5, 3.4, 7. Blocks. Two general files read real project files, and the draft misses them.**
   - `test_hooks.py::test_table_real_seed_rows` and `::test_secret_moved_rules_python` call `ss.load_table(ROOT)`, the real `secret-patterns.yaml`. The draft says "one row of `test_scan_staged`" only.
   - `test_start_tools.py::test_retro_check_cut_file_after_a_host_local_drop`, the five rows with day `None`, reads the real `logs/retro/339087cb-...md` and the real journals. The draft lists the file under "None".
   - Section 2.3: `test_start_tools.py` moves from "None" to "Rows leave". Section 2.5, second table, gains: "`test_start_tools.py` | five rows (day `None`) read the real `logs/retro/339087cb-...md` and `logs/journal/` | they move to `test_home.py`". The `test_hooks.py` row of the first table becomes: "one row of `test_scan_staged`, and `test_table_real_seed_rows` and `test_secret_moved_rules_python` through `ss.load_table(ROOT)` | all three move to `test_home.py`".
   - Section 3.4, the first row of the table is replaced by three:
     - "`test_hooks.py::test_scan_staged`, last row | `test_real_secret_table_passes_itself` | Uses `leaky`, `put`, `git`, `hook`, `table`, `FIX` of `test_hooks`; the fixture table is put back at the end, as today"
     - "`test_hooks.py` | `test_table_real_seed_rows`, `test_secret_moved_rules_python` | whole; `ss` from `test_hooks`"
     - "`test_start_tools.py` | `test_retro_check_cut_file_after_a_host_local_drop`, the five rows with day `None` | the body becomes `cut_file_check(tmp_path, day, calls, tx, edits, code, note)` in the general file, called by a test of the same name in both; `EDIT_A`, `EDIT_B`, `STORE` are imported from there"
   - Section 7, the map: the `files4` id goes to `test_home.py::test_real_secret_table_passes_itself`; new line: "an id that starts with `test_start_tools.py::test_retro_check_cut_file_after_a_host_local_drop[None-`: the file becomes `test_home.py`". Point 2 gains: "in ids of that test `-calls<n>-` and `-edits<n>-` become `-calls-` and `-edits-`".
   - Section 8, owns, and the frame's list of N13's extra files (part 2, last notes) gain `test_start_tools.py`: eight files, not seven. N4 and N5 wait for N13 already.

3. **Sections 3.4, 6 (T2), 7. Blocks with fix 2. The new row `[catches a key]` is a duplicate.** "The new row replaces what 3.5 takes away" is false: `test_table_real_seed_rows` (`forge/tests/test_hooks.py:293`) already proves that the real table catches an `AKIA` key and eight other kinds. That a value is not printed is `test_scan_staged`'s row. Cut the row, cut T2, and cut item 3 of the "Green means" list.

4. **Sections 1, 4.5, 5, 8. Blocks. `forge/baselines/lint.json` does not exist and never did** (`git log --all` on the path is empty; control: `ties.json` and `suppress.json` are listed). The tool prints `born: ... holds no forge/baselines/lint.json`. "Gains `measure/tests` last, by hand" cannot be done, and a builder would invent the file. With both folders in `EXTRA` the tool exits 0 with no baseline.
   - Section 4.5: delete the row of `lint.json`. Section 5: delete the line `ratchet-raise: lint.json basis -- <R>`. Section 8: owns become `forge/baselines/{ties,suppress}.json`.
   - Section 5 gains: "`lint_ratchet.py` has no baseline file: the wider scope owes no raise line, and any finding in `measure/tests` is fixed."
   - For the Lead: D-164ZSB and the frame's last notes name a lint baseline and two raise lines. One remains; the record's first part covers it.

5. **Section 4.1 against 5 and 10. Blocks. The draft's own `helpers.py` adds a second new ties row.** Its docstring says `measure/tests`. Run: `new: forge/tests/helpers.py::measure forge/tests/helpers.py:2: measure`. Section 5 allows only one new row, and section 10 says the file names no project folder.
   - The docstring becomes: `"""What the tests of every test folder share: git's quiet setting, a link, a secret table."""` Rerun: only the row of `lint_ratchet.py` is new.

6. **Sections 6 and 8. Blocks. The DoD cannot be met on this machine, and the volume rule stops the builder.**
   - `test_ratchets_root.py` is not skipped on Windows: all 37 rows end in an error on the base too (`UnicodeDecodeError` in its fixture `world`, the byte `\xe9`). The rows moved to `test_home.py` do the same. DoD line 1 becomes: "`python -B -m pytest forge/tests/test_home.py forge/tests/test_universality.py -k "not refused_only" -q -p no:cacheprovider` green. `test_refused_only_from_a_foreign_cwd_naming_both_roots` runs on Linux only (on Windows its fixture cannot make the folder name): the pull request's CI run judges it, T4 included."
   - Volume, counted by `builder.md` (`git diff --numstat`, renames followed): 537 added test lines against 4 code lines, nearly all of them moved. A builder must return that as a question. Add to section 8: "Volume (`forge/TESTING.md`, item 5): lines moved between test files are not new test lines; the Lead rules so for this card. New rows are T1, T4 and T5 only." This needs the Lead's yes.
   - Cut T3 and `test_helpers.py` (the weakest row): item 1 of `TESTING.md` lists what is tested, and a test helper is not on it. It also stands outside the owns. Item 6 of the "Green means" list goes. "Rises by 7" becomes "rises by 6", and `test_helpers` leaves that list.

7. **Section 8, step 1. Does not block; same round.** The steps never order 2.6 and 2.7. After the new `conftest.py`, the seven files with the old import do not load. Step 1 becomes: "`git mv` of 2.1 and 2.4, then 2.6, 2.7 and all of section 4 but `mechanisms.json`."

8. **Section 8, DoD on lint. Does not block; same round.** `lint_ratchet.py` prints no number of files. Add the command: `python -B -c "import sys; sys.path.insert(0, 'forge/tools'); import lint_ratchet as l, ratchets as r; print(len(r.scope('.', r.ROOTS + l.EXTRA, tests=True)))"`. Measured: 113 on the base, 120 on my build with `test_helpers.py`, so 119 after fix 6.

9. **Section 2.5, last row. Does not block; same round.** The list of files that use a real project module through their tool is short. The trace adds `price.py` for `test_archive`, `test_start_tools`, `test_retro_destructive`, `test_journal_dispatch`, `test_token_tools`; `carry.py` through `dispatch.py` for `test_dispatch_line`, `test_token_tools`; `worklist-rows.yaml` through `replay.py` for `test_writers_model`. The row becomes: "these, through their tool, use the real `price.py`, `codex_arm.py`, `carry.py` or `worklist-rows.yaml` | stay; the node of the tool frees them (N3, N5, N6, N7)", with the names above.

10. **Section 9. Does not block.** The forks are ruled, and F1 still says N6 waits only for N1. Replace the section by: "F1-F5: option (a), as sections 2 to 7 are written. F6: D-164ZSB." This frees about 2,500 bytes, and T2 and T3 free about 600 more; the fixes above add about 2,300. The draft stays under 40,000.

## Verdict lines

- Q1 spec fit: blocker -- the frame's N13 is covered, but the class "a general test reads no real file" misses two files (fix 2)
- Q2 silent points: fit_with_fixes -- `test_home.py` needs no autouse fixture (its moved rows passed without one)
- Q3 seams: fit_with_fixes -- one file joins the owns (fix 2); `mechanisms.json` and `ties.json` have their order in the frame
- Q4 class completeness: blocker -- axis 1 walked: the hidden-path list has one writer (`seeded.py::always` is its only user), the `tests` command one home, `symlink_to` seven users, all named; the sibling not listed, a read through a tool's own constant, was the miss (fixes 2, 9)
- Q5 tests: blocker -- T1, T4 and T5 stand; T2's second row duplicates and T3 is outside item 1 (fixes 3, 6). Volume: 537 added test lines (about 10 new after the cuts, the rest moved, `estimate`) against 4 code lines; the branch is not cut yet
- Q6 duplication: fit_with_fixes -- fix 3; `quiet_git` and `codex_stand.wrap` each replace the only copy (searched `GIT_CONFIG_COUNT` and `CATALOG_SHA256`)
- Q7 code quality: fit -- the ready code ran; no function near 60 lines
- Q8 hygiene: fit -- no package file
- Q9 raises: fit_with_fixes -- one row, `forge/tools/lint_ratchet.py::measure`, under D-164ZSB: N2 is named, the name stood already, and rows fall. The lint line goes (fix 4)
- Q10 architecture and VARIETY: fit -- nothing under `factory/`; no unknown value stops a stage
- Q11 judgment in code: fit -- no new check; the three widened ones judge shape
- Q12 one road: fit -- the project's names stand in data rows or project files; the literal `measure/tests` has its door in N2
- factory node: n/a -- the node touches no factory file (`manifest-skip` stands)
- otherwise: fit_with_fixes -- tried: a teardown error (30 lines read, 30 in the total), XPASS and XFAIL, brackets, spaces, a newline and Cyrillic in an id, a count that is no number, a path in an id (fails, fix 1)
- leak: fit -- step 1 moves the tests and widens `ALWAYS` in one commit; the export's commit `ab6dc5f99317` is in `arms.yaml`
- ties count: fit -- 196 today; the 52 dropped rows and one added are right (145). My build ended at 140: `test_product_docs::factory`, `test_ratchets::go-gates` and three of `test_ratchets_root` leave too, as the draft allows
- readers: fit_with_fixes -- section 11 omits `forge/models/writers/joint.json` and `forge/refs.json` (tokens `test_ratchets.py:53`, `test_token_tools.py:249`), and that `test_dispatch_checks`, `_line` and `_paths` import `test_token_tools`. All unchanged: no named test moves. Add one row that says so
- readers, blind spots: transitive (`test_irreversible` through `test_hooks`: its imports stay); built paths, fix 2; pinned values, 145 is an estimate; `base e71a583431fb is origin/main: no` (local main is ahead)
- probe: none -- plan gate; one try of the T1 mutant in the scratch clone was refused by the runner (tree not clean), so whether T1 goes red is not shown here

replacement texts: fixes 1 to 10 re-read; not re-read: none. Run in the scratch clone: 2 (moves, map, normalisation), 5, the command of 8, and the shortened DoD line of 6 (`76 passed, 15 deselected`, `test_helpers` not in it). The regex of 1 was tried on a Windows and a POSIX id. Not run: both lists collected in one folder.

## Seam and class notes

- N14's separation check finds an import, not a read inside a body. The tracer I used (an audit hook that logs opens under the root beside the test's name) found in minutes what reading missed; N3 to N8 could use one for their own tests.

## Spot-checks

- `-v` with pytest-xdist 3.9.0 (the pinned version, installed in the scratch folder): `[gw0] [  3%] PASSED forge/tests/test_forge.py::test_v[a] `. The draft's expression reads it, and the count control holds.
- Two `conftest.py` in one run: both loaded, plain and with two workers. Two test modules of one name: `import file mismatch`, as section 3.3 says.
- Ids: 4,257 collected on the base. By the draft as written: `read 4257 4265`, `LOST or changed: 4`. With fix 2 the moved rows all map, and the same four path ids stay (my two clones are different folders).
- 13 files, 5,006 lines: right. 33 general files: right. The `noqa` counts 3, 6, 1, 10, 2: right; five suppress rows leave, none joins.
- `mechanisms.json` mentions: counts as the draft says.
- Classes: the fifteen files of 2.5 judged by searching every root path, import and copy in them, not read whole except `test_log_signature`, `test_budgets`, `test_board_digest`, `test_ratchets_root`; 29 general files traced. `test_serve`, `test_worklist` and `test_other_vendor` were judged by search only.

## Trail

- Read whole: the draft, `conftest.py`, `ci-jobs.json`, `project.json`, `ties.py`, `ratchets.py`, `lint_ratchet.py`, `suppress_ratchet.py`, `TESTING.md`, the four tests above and `test_start_cloud.py`; D-162ZSB and D-164ZSB. In part: the frame (tests, nodes, notes), `ci.py`, `ci.yml`, the readers file, the other tests at the places named. Not read: N1's spec.
- Runs on the build: `test_home` with `test_universality`, `test_helpers` and `test_ratchets_root`, 73 passed and 38 errors (all `refused_only`); `test_seeded -k tree_per_arm` 3 passed; the calibration, signature and tree tools files 28 passed, 1 skipped; other vendor, log signature and quality 64 passed; journal dispatch `-k secrets` 5 passed; the rows of fix 2, 16 passed.
- Checks on the build: `project.py check`, `refs.py check`, `lint_ratchet`, `size_ratchet`, `clone_ratchet`, `rule_cuts` exit 0; `ties.py --update --record D-164ZSB`: `updated: 140 rows recorded`, then exit 0.
- Trace control: it named the known reads of `test_product_docs` and `test_quality_ratchets`. Three tests of the first traced set failed in the clone (`test_refs` 1, `test_dispatch_line` 1, `test_writers_model` 1); the cause was not looked for. The result line of the second set was not seen; its log was.
- Scratch: `C:\Users\i_mas\AppData\Local\Temp\claude\s\255155151051\scratchpad\t-11251ZSB-1` (`proto.py`, `compare_ids.py`, `compare2.py`, `trace/sitecustomize.py`). Nothing in the repository was changed but this file.
- Not done: the T1 mutant; both id lists from one folder. The token cap (250,000) was passed at the end.

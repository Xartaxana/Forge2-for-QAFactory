# History taken out of 20261125-forge2-light-factory-spec-part3.md (pass 3, R2 (a), D-57HOU, 09.12.2026)

Moved verbatim; never edited again; answers only "why".

## 5. Trail

- Read whole: frame r1 (382 lines), part 2 (236 lines), verdict t-1915 (345 lines). Plan v1.3 read: 16-45, 523-940 (sections 1, 1a with the gate table, 1b, 1v, section 2 table V1-V30), 1078-1095, 1226-1296 ("Reshila sama"), 1380-1391 (V6 question). `docs/TESTING.md` 36-95. Host plan `20261124-host-profile-hooks-plan.md` 68-87, 173-219.
- Not read: the remaining original-plan material outside the sections listed above; host plan sections 10-16; `forge/TESTING.md` (not yet in forge2-repo per brief); nothing under `experiments/**/runs/`.
- Facts used from `facts:`: frame r1 at 12a00c2c8, 39286 bytes; 16 `P3` rows; part 2 19 bodies; handoff absent before this write.
- Readers (rule 7): every file owned here is new in `C:/QAFactory/forge2-repo`; their readers are those the frame names (2a "Readers", 2b-2g "Readers", field `readers`) and each body's deps; no `owns_readers.py` block attached and no shell here -> `estimate`, the Lead runs `python -B tools/owns_readers.py --paths <owns>` once the files exist.
- Re-review t-1919 read: "New defects of the round" N1-N9 (lines 37-102) and the fix list (118-127), per the Lead's mid-task note.
- Size: `estimate`, about 50 KB before the N-edits, more after (Grep line-length bands on this file: lines at least 50/100/200/300/500/600/800/1000 chars = 182/139/97/60/23/16/5/2 of 256; band midpoints sum about 51 KB) -> over the cap, hence the `decomposable:` line at the top (no shell); Lead runs `python -B -c "import os,sys;print(os.path.getsize(sys.argv[1]))" docs/tasks/specs/20261125-forge2-light-factory-spec-part3.md`. DoD command `grep -c -E '^### C[34]-[0-9] ' <this file>` -> 16 expected (Grep check below).
- Small choices closed: stage ids `sources, product, plan, tests, reds, report`; `parallel_max` 2 for `tests`; `record_lock_wait_s` 10, batch cap 500, answer kept whole at any size, `test_timeout_s` 1800 (the default of key `test_timeout_s`, C3-6, any, reader `run_tests.py`; the project's run timeouts or the person's word replace it; ruling К), run summary 20 lines (internal: the raw output stays whole); directory grouping over 50 unreferenced files (C3-4); `findings` `about: plan:<s>` for test-plan prose sections.


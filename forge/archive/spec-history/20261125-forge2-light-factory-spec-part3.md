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

## Forks and small choices, moved after their choices were stated in the cards (pass 3, L-203HOU)

## 3. Forks

F40 (G6.1/D1 timing) and F44 (carrier of an `other` reason's acceptance) of this draft are withdrawn: answered by the Lead's N4 and N7.

**F41** (C3-3; frame 2c `when: exit|after_critic` vs frame 3 rows owned by the critic, the person, `ask.py` and CI): (a) every frame-3 id stays a row of `gate-rules.yaml` (one home, F12 "How checked" generated from it, AR-19) and `when` gains `critic|stop|ask|ci`; `exit_check.py` evaluates only `exit|after_critic`. Cost: frame 2c enum grows. (b) C and P rows live only in stage rows (`critic`, `stop`), D3 in `ask.py`, W1 in `rows.py`; `gate-rules.yaml` holds data rows only -- How checked must then read three homes. Rec (a).

**F42** (C3-2, C4-1; frame 2b `grouped`, axis 11 "unknown value -> one group"): who forms stage-4 groups (N1's row `group` records the writing launch's group, not which requirements a launch gets). (a) The `plan` performer writes a group label on each `expectations` row (N2 section; judgment, axis 11 role); absent -> one group; a typed field + W1 reader (`context.py`, `run_stage.py`). (b) Code splits by a fixed count in id order -- related requirements split apart. (c) Always one group until the conductor splits on the window -- no parallel groups in practice. Rec (a). (D-54HOU: no group split; over the window rows go by reference, C3-2.)

**F43** (C4-1; frame 2a conductor out "rows `by: conductor`" names no section; N5 adds a target state but no section): (a) a new section `decisions` (decision, reason, option id, target state; `target_stage` added by SF-1, W-401JGZ) in frame 2a -- clean, as fix 6 split critic findings from `findings`. (b) `findings` rows `about: conductor` -- re-overloads `findings` (fix 6's defect). Rec (a). (D-54HOU: a `decisions` row is written `by: <its stage>` by the stage performer in a launch that carries a free-words answer, frame 2a.)

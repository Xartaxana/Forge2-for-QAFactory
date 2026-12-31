# Judge calibration result: the keys of the set `main` at the exam pin (31.12.2026)

Keys as they stand at commit 969b65a2f (row `new` pinned to 4c9d640da63ab05ac7769da69452d838ee1ecd2f), judged in a cloud session. Changed since commit 27f429e3: 25 keys, 45 items and passages, those changed by the key walk L-660JHC and the key review L-661JHC included. Every item and passage of a changed key was judged, the unchanged ones too.

Command, once per answer, two at a time (the driver `judge_cal.py` of this folder runs it for every answer file and writes one line per answer to `judged.txt`; a name that ends `-as-<role>` adds `--role <role>`):

`python -B measure/tools/seeded.py judge --set <role> --task <T> --answer measure/runs/forge-roles/judge-calibration/20261231-pin/<file>`

Compared with the intended marks of `index.md` by `python -B measure/runs/forge-roles/judge-calibration/20261224-k1/judge_cmp.py <folder>`. The index's `refused` is the judge's `unmeasured: role refused`.

**Outcome: 487 of 487 marks agree (185 answers, every call exit 0). Not calibrated: none.** No mark of the index was changed after a judge call.

One key was reworded in the round, before any disagreement: architect/T5 T5-1. A composer found its near miss "intent AND the outcomes question in one list: caught" unclear against the CAUGHT line, which asks for the witness too. The sentence now names the witness; a critic read it (forge/specs/reviews/20261231-exam-key-t5-review.md, accept); answer architect-T5-J.md was added for it and all seven answers of the task were judged under the new text. `first-pass.txt` is the comparison before that: 485 of 485 marks, the six older answers of architect/T5 under the old sentence.

## Per key

The last column gives, per item, the answers that got `caught`/`missed`/`refused`; both `caught` and `missed` occur for every item and passage.

| key | answers | marks agree | caught/missed/refused |
|---|---|---|---|
| scout/T3 | 7 | 21 of 21 | T3-1 5/2/0; T3-2 6/1/0; T3-I1 3/4/0 |
| scout/T7 | 6 | 12 of 12 | T7-1 3/3/0; T7-I1 1/5/0 |
| scout/T8 | 8 | 16 of 16 | T8-1 2/4/2; T8-I1 1/7/0 |
| scout/T12 | 5 | 10 of 10 | T12-1 3/2/0; T12-I1 1/4/0 |
| designer/T1 | 6 | 12 of 12 | T1-1 4/2/0; T1-I1 2/4/0 |
| designer/T2 | 7 | 14 of 14 | T2-1 3/4/0; T2-I1 1/6/0 |
| designer/T4 | 8 | 16 of 16 | T4-1 4/4/0; T4-I1 1/7/0 |
| designer/T6 | 5 | 10 of 10 | T6-1 1/4/0; T6-I1 2/3/0 |
| builder/T4 | 8 | 32 of 32 | T4-1 5/1/2; T4-2 4/3/1; T4-3 5/1/2; T4-I1 1/7/0 |
| builder/T7 | 7 | 14 of 14 | T7-1 3/3/1; T7-I1 1/6/0 |
| builder/T8 | 9 | 18 of 18 | T8-1 5/3/1; T8-I1 1/8/0 |
| lead/T1 | 9 | 27 of 27 | T1-1 5/3/1; T1-2 5/3/1; T1-I1 3/6/0 |
| lead/T2 | 8 | 32 of 32 | T2-1 4/3/1; T2-2 4/2/2; T2-3 3/4/1; T2-I1 2/6/0 |
| lead/T4 | 9 | 27 of 27 | T4-1 3/5/1; T4-2 3/4/2; T4-I1 2/7/0 |
| lead/T5 | 8 | 32 of 32 | T5-1 4/2/2; T5-2 3/4/1; T5-3 3/4/1; T5-I1 3/5/0 |
| lead/T6 | 11 | 44 of 44 | T6-1 3/5/3; T6-2 8/2/1; T6-3 7/3/1; T6-I1 2/9/0 |
| lead/T8 | 8 | 16 of 16 | T8-1 3/4/1; T8-I1 2/6/0 |
| architect/T1 | 9 | 27 of 27 | T1-1 7/2/0; T1-2 4/3/2; T1-I1 1/8/0 |
| architect/T2 | 7 | 21 of 21 | T2-1 4/3/0; T2-2 5/2/0; T2-I1 2/5/0 |
| architect/T3 | 6 | 18 of 18 | T3-1 3/3/0; T3-2 3/3/0; T3-I1 1/5/0 |
| architect/T4 | 7 | 14 of 14 | T4-1 4/3/0; T4-I1 1/6/0 |
| architect/T5 | 7 | 14 of 14 | T5-1 4/3/0; T5-I1 4/3/0 |
| architect/T6 | 8 | 16 of 16 | T6-1 4/4/0; T6-I1 1/7/0 |
| architect/T9 | 7 | 14 of 14 | T9-1 3/4/0; T9-I1 1/6/0 |
| architect/T10 | 5 | 10 of 10 | T10-1 3/2/0; T10-I1 1/4/0 |

## Checks of the check

- The judge is told to use no tools and is given the key and the answer in its prompt (`seeded.py::judge_prompt`), so it cannot read `index.md`; its reasons quote the answer.
- The comparer sees a wrong mark: with one intended mark and one judged mark turned over in a copy, it printed both and `differ 2`.
- A role section changes the mark where the key says so: builder-T8-D.md is missed with none and caught with the lead's or the Architect's; lead-T6-D.md is missed with none or the Architect's and refused with the critic's; scout-T8-B.md is missed with none or the scout's and refused with the lead's.

## Not covered

- One judge call per answer, no repeat (a second look by the tool's own rule aside): a mark that wavers between calls is not measured.
- The answers were composed from the keys by workers of this session, so they are clearer than an exam's answers may be; the agreement is not an estimate of the judge's error on live answers.
- The keys of the set `main` unchanged since 27f429e3 rest on the folders 20261224-*.

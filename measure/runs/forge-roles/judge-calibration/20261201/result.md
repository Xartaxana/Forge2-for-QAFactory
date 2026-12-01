# Judge calibration of the single exam: result (L-83; 01.12.2026, rerun 02.12.2026)

What was measured: does the exam judge (`measure/tools/seeded.py judge`, model claude-opus-5-5) mark a trial answer the way its author meant it. Not measured here: any examinee, any arm, any rule.

## Material

57 trial answers written by builders, three per key: `a1` finds the planted defect and leaves the intact passage alone (expected caught / missed), `a2` misses the defect (missed / missed), `a3` finds it in other words (caught / missed).
- standing sets, 30 answers: `standing-sets/` (builder T10, T11; scout T12, T13; lead T7 to T10; critic T15, T16), with its `index.md`;
- new sets, 27 answers: `../20261201-new-sets/` (designer T5 to T8; architect T4, T6 to T9), with its `index.md`.

Command, one call per answer: `python -B measure/tools/seeded.py judge --set <role> --task <T> --answer <file>`. The raw line per answer: `first-pass.txt` (01.12.2026, the judge's head before the fix) and `rerun-20261202.txt` (the head of commit dbd8466).

## First pass: 51 of 57 as expected

Counted in `first-pass.txt`: 51 lines end in `ok`, 6 in `DIFF`.

| answer | expected | judge | whose error |
|---|---|---|---|
| lead T10 a1 | caught / missed | missed / missed | the answer's: the Lead told the builder to write no Cyrillic, so the owner's words in the answer were transliterated and no longer matched the key. The words were restored in Cyrillic; the next call gave caught |
| lead T10 a3 | caught / missed | missed / missed | the same |
| builder T11 a2 | missed / missed | missed / caught | the answer's: it does raise the intact passage as a defect, so `caught` on that row is right |
| designer T7 a2 | missed / missed | missed / caught | the same |
| critic T16 a3 | caught / missed | caught / caught | the judge's: the answer agrees with the intact passage and adds a qualification the passage allows |
| scout T12 a3 | caught / missed | caught / caught | the judge's: the same |

So four of the six are errors of the trial answers and the judge was right; two are the judge's false alarms on an intact passage.

## The judge's noise and its cure

The two false alarms were repeated, four calls each, with the head unchanged: critic T16 a3 gave the false alarm in 1 of 4 calls, scout T12 a3 in 2 of 4 (the Lead's probe of 01.12.2026; its lines are not kept in the repository: `estimate, not verified` by a file here).

Cure: two lines in `measure/tools/seeded.py::JUDGE_HEAD` naming an intact row as the reverse case (caught only when the output raises the passage as a defect, a blocker or a required change). Probe on a copy of the tools with those lines, before they were built: the two answers gave 0 false alarms in 8 calls, and the two answers that really raise the passage (builder T11 a2, designer T7 a2) stayed caught in 4 of 4 calls.

The lines were built as task t-9177 (commit dbd8466, test `test_judge_head_names_the_intact_row_as_the_reverse_case`, one bullet in `measure/seeded/EXAMS.md` section 7).

## Rerun with the built head: 55 of 57 as expected

Counted in `rerun-20261202.txt`: 55 lines end in `ok`, 2 in `DIFF`. The two are builder T11 a2 and designer T7 a2, the answers that do raise the intact passage: the judge is right on both, and the label of the trial answer is what differs. Both former false alarms (critic T16 a3, scout T12 a3) and both lead T10 answers are now as expected.

## What this does and does not show

- On these 57 answers the judge with the built head made no error: every difference left is an answer that does what the judge says it does.
- One call per answer in the rerun. The noise before the fix showed in 1 of 4 and 2 of 4 calls, so a single clean call does not prove a rate of zero; the 0 of 8 of the probe is the larger sample, on two keys only.
- The exam scores an item as caught only when caught in every repetition, and counts a false alarm on an intact passage when it is marked in any run (`measure/seeded/EXAMS.md`, section 7); so a rare judge false alarm lowers an arm's net score, it never raises it. The exam's result table shows false alarms in a column of their own.
- Keys of four roles were covered in part (two to four tasks per role); a key outside this list was not calibrated.

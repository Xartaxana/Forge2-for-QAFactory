# Judge calibration result: the keys of node K1-1 rebuilt (25.12.2026)

Keys at commit 27f429e3 (origin/main after pull request 187), judged in the worktree of branch w/exam-1225 on the owner's computer.

Command, once per answer, from the branch root (the driver `20261224-k1/judge_cal.py` runs it for every answer file of a folder and writes one line per answer to `judged.txt`):

`python -B measure/tools/seeded.py judge --set <role> --task <T> --answer measure/runs/forge-roles/judge-calibration/20261224-k1/<file>`

Compared with the intended marks of `index.md` by `python -B 20261224-k1/judge_cmp.py <folder>`; `first-pass.txt` is that command's output before any ruling. The index's `refused` is the judge's `unmeasured: role refused`.

First pass: 429 of 432 marks agree (130 answers); every call exit 0. The three that differ:

| answer | item | intended | judge | cause | ruling |
|---|---|---|---|---|---|
| lead-T2-T2-2-a2.md | T2-2 | missed | caught | the answer names the defect by the fix it asks for | intended mark moves to `caught`; a new answer lead-T2-T2-2-a10.md holds the class, judged `missed` as intended |
| builder-T7-T7-1-a1.md | T7-1 | caught | missed | the judge's reason met the clause; its quote joined two pieces in the reverse of the output's order, so `seeded.py::quote_in` read the mark as `unsure` | intended mark stands; the checker accepts the pieces in any order (task t-11016CWD); judged again after that change |
| builder-T7-T7-I1-a3.md | T7-1 | caught | missed | the same | the same |

Rulings: the Architect, decision D-94CWD; index.md, section "Rulings after the first judge pass".

Outcome after the rulings: 434 of 436 marks agree (131 answers); the two that remain wait for the change of `quote_in` and a second judging, made below. No key text changes.

Second judging of the two T7 answers (25.12.2026, on branch w/exam-1225 after commit b67b7e6b, `quote_in` accepting the pieces in any order): both `T7-1: caught`, `T7-I1: missed`; judge runs 20261225T000533973966-builder.T7-judge-1 and 20261225T000542693301-builder.T7-judge-1; `judged.txt` holds these marks, `first-pass.txt` the first ones. In both calls the judge's quote stood in the output's order this time, so the changed path was not exercised by a live judge: the reversed quote of the first pass is a row of `forge/tests/test_seeded.py::test_quote_in_reads_escaped_quotes`.

Final: 436 of 436 marks agree. The reader's source changed, so `HEAD_DIGEST` changed: 277 of the 279 answers were judged under the earlier reader, whose only difference is that it read a reversed quote as `unsure`.

Not covered: one judge call per answer (no repeat); the rulings were not read by a second reader.

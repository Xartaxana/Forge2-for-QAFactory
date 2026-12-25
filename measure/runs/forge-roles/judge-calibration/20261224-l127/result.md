# Judge calibration result: the L-127 answers (25.12.2026)

Keys at commit 27f429e3 (origin/main after pull request 187), judged in the worktree of branch w/exam-1225 on the owner's computer.

Command, once per answer, from the branch root (the driver `20261224-k1/judge_cal.py` runs it for every answer file of a folder and writes one line per answer to `judged.txt`):

`python -B measure/tools/seeded.py judge --set <role> --task <T> --answer measure/runs/forge-roles/judge-calibration/20261224-l127/<file>`

Compared with the intended marks of `index.md` by `python -B 20261224-k1/judge_cmp.py <folder>`; `first-pass.txt` is that command's output before any ruling. The index's `refused` is the judge's `unmeasured: role refused`.

Outcome: 20 of 20 marks agree with index.md (10 answers); every call exit 0. No key goes to rework.

Not covered: one judge call per answer (no repeat).

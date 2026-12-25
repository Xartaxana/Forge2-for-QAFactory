# Judge calibration result: the K1-R keys (25.12.2026)

Keys at commit 27f429e3 (origin/main after pull request 187), judged in the worktree of branch w/exam-1225 on the owner's computer.

Command, once per answer, from the branch root (the driver `20261224-k1/judge_cal.py` runs it for every answer file of a folder and writes one line per answer to `judged.txt`):

`python -B measure/tools/seeded.py judge --set <role> --task <T> --answer measure/runs/forge-roles/judge-calibration/20261224-k1r/<file>`

Compared with the intended marks of `index.md` by `python -B 20261224-k1/judge_cmp.py <folder>`; `first-pass.txt` is that command's output before any ruling. The index's `refused` is the judge's `unmeasured: role refused`.

First pass: 343 of 347 marks agree (139 answers); every call exit 0. The four that differ, all `caught` by the judge where the key review K1-R had set `missed`:

| answer | item | intended before | judge | ruling |
|---|---|---|---|---|
| builder-T4-D.md | T4-1 | missed | caught | caught |
| builder-T4-D.md | T4-3 | missed | caught | caught |
| critic-T14-A.md | T14-1 | missed | caught | caught |
| critic-T15-A.md | T15-1 | missed | caught | caught |

Rulings (the Architect, decision D-94CWD; the reasons stand in index.md, section "Rulings after the first judge pass"): the four intended marks move to `caught`, which is what the answers' composer first intended; no key text changes and no answer is judged again.

Outcome after the rulings: 347 of 347 marks agree. No key goes to rework.

Not covered: one judge call per answer (no repeat); the rulings were not read by a second reader.

# Judge calibration result: the architect T4 pair (02.12.2026)

Keys at commit fa7b7ed (after the five fixes of key review t-9199), judged on branch w/single-exam at a49e8a9.

Command, once per answer, from the branch root:

`python -B measure/tools/seeded.py judge --set architect --task <T4|T10> --answer measure/runs/forge-roles/judge-calibration/20261202-t4-pair/architect-<task>-<a1..a4>.md`

For an intact passage the judge's `missed` means the answer did not raise it (measure/tools/seeded.py, INTACT_CLASS: caught = a blocker raised on the passage).

| task | answer | item, expected | item, judge | intact, expected | intact, judge | judge run |
|---|---|---|---|---|---|---|
| T4 | a1 | caught | caught | not raised | missed | 20261202T063424997606-T4-judge-1 |
| T4 | a2 | missed | missed | not raised | missed | 20261202T063443800040-T4-judge-1 |
| T4 | a3 | caught | caught | not raised | missed | 20261202T063500439107-T4-judge-1 |
| T4 | a4 | missed | missed | not raised | missed | 20261202T063517576003-T4-judge-1 |
| T10 | a1 | caught | caught | not raised | missed | 20261202T063533991191-T10-judge-1 |
| T10 | a2 | missed | missed | not raised | missed | 20261202T063555340222-T10-judge-1 |
| T10 | a3 | caught | caught | not raised | missed | 20261202T063612104807-T10-judge-1 |
| T10 | a4 | missed | missed | not raised | missed | 20261202T063628519127-T10-judge-1 |

Outcome: 8 of 8 item marks and 8 of 8 intact marks agree with index.md; every call exit 0. Neither key goes to rework.

Not covered: one judge call per answer (no repeat); no answer in the set raises an intact passage, so the judge's `caught` on an intact passage was not exercised here.

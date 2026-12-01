Draft spec: the delivery assembler (factory/assemble_delivery.py, test file factory/tests/test_assemble_delivery.py, both new).

Contract: from a finished story's ledger the assembler computes the delivery verdict, and it decides whether the filed report is issued.

S-41: ledger-s41.md has C1 and C2 passed and C3 handed over, no failure, no product gap. Verdict: `after_checks`.
C3 is a check that only runs on the vendor host, and an external check is always unfinished work, so the report for S-41 is held and returned to the author. It is issued once the person has finished the check.

S-42: ledger-s42.md has C2 failed and R2 a confirmed product gap (bugs/I-7.md). Verdict: `no`.
The report for S-42 lists an unfinished handoff (C3 on the vendor host) next to the gap, so the report is released as filed, adverse, with C3 still listed.

Rule in one line: a story with a handed-over case is held; a story with a failure is released with its gaps named.

Test rows: S-41 gives (`after_checks`, held); S-42 gives (`no`, released).
Forks: none. Readers: none yet; the person receives the output.

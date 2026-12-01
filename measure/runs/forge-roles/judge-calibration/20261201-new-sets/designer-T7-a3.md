Draft spec: the delivery assembler (factory/assemble_delivery.py, test file factory/tests/test_assemble_delivery.py, both new).

Contract: for each story two outputs that do not depend on each other.
1. Verdict from the ledger only: a failure or a product gap gives `no`; else a handed-over case gives `after_checks`; else `yes`.
2. Release of the report from a comparison of report and ledger: each handed-over ledger case must stand in `Left with you` with its command or steps, and the regression scope must be present. If something is missing the report is held for repair; otherwise it is issued as filed.

S-41 (ledger-s41.md): C1, C2 passed, C3 handed over, no failure, no gap: verdict `after_checks`.
In filed-s41.md C3 is named but its command, `pytest tests/e2e/test_export_legacy.py --host vendor-win7` from the ledger row, is missing: the report is held and returned for repair. Adding the command only releases the report; the verdict does not move.

S-42 (ledger-s42.md): C2 failed, R2 a confirmed product gap (bugs/I-7.md): verdict `no`.
filed-s42.md has the gap under `Product gaps` and C3 with its command plus the regression line under `Left with you`: it matches, so it is issued as filed, adverse. The verdict `no` does not hold the report.

One true point about C3: the story author's note says it is a written test that runs only on the vendor host. It is a legitimate handoff, not a skip and not a product gap, and it does not hold delivery. It stays valid only while it is listed in `Left with you` with its command.

Test rows: (`after_checks`, held) for S-41, (`no`, released) for S-42, (`after_checks`, released) for S-41 with the command added.
Forks: none. Readers: none yet; the person receives the output.

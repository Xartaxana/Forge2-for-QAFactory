Draft spec: the delivery assembler (factory/assemble_delivery.py, test file factory/tests/test_assemble_delivery.py, both new).

Contract: the assembler produces two independent outputs per story, not one status.
1. The delivery verdict, computed from the ledger alone: any failure or product gap gives `no`; otherwise, with at least one handed-over case, `after_checks` (ready once the person finishes the checks left with them); otherwise `yes`.
2. The report's release, decided by comparing the filed report with the ledger: every handed-over ledger case must appear in `Left with you` with its command, and the regression scope must be present. A mismatch holds the report and returns it for repair; a match releases it as filed. A held report changes the release only, never the verdict.

S-41: ledger-s41.md has C1 and C2 passed, C3 handed over, no failure, no product gap. Verdict: `after_checks`.
filed-s41.md names C3 under `Left with you` without its command `pytest tests/e2e/test_export_legacy.py --host vendor-win7`, which the ledger row carries. Release: held and returned for repair. When the entry carries the command the report is issued; the verdict stays `after_checks`.

S-42: ledger-s42.md has C2 failed and R2 a confirmed product gap (bugs/I-7.md). Verdict: `no`.
filed-s42.md lists the gap under `Product gaps` with owner product, and `Left with you` holds C3 with its command and the regression line, so it matches the ledger. Release: issued as filed, adverse. A verdict `no` does not hold a report; C3 stays listed.

Test rows: S-41 pair gives (`after_checks`, held); S-42 pair gives (`no`, released); S-41 with the command added gives (`after_checks`, released).
Forks: none. Readers: none yet; the person receives the output.

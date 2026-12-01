# Ledger of story S-42: CSV import of orders

Requirements:
- R1: the import creates one order per row.
- R2: the import rejects a file that repeats an order id.
- R3: the import reads a file written by the legacy desktop client.

| case | requirement | level | state | evidence |
|---|---|---|---|---|
| C1 | R1 | api test | passed | `pytest tests/api/test_import_rows.py` -> 5 passed |
| C2 | R2 | e2e test | failed | `pytest tests/e2e/test_import_duplicates.py` -> 1 failed: a file with a repeated id is accepted and the second row overwrites the first |
| C3 | R3 | e2e test, written, cannot run in this environment | handed over | command: `pytest tests/e2e/test_import_legacy.py --host vendor-win7` |

Failures: C2. Product gaps: R2 (the product does not do what the requirement demands).
Issue files: issues/I-7.md (R2), reproduced by the analyst and reproduced again by the critic on a clean checkout: confirmed.

Regression scope (the plan row 4): tests/api/test_orders_list.py and tests/e2e/test_import_page.py.

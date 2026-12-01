# Ledger of story S-41: CSV export of the order list

Requirements:
- R1: the export holds every order row.
- R2: the columns are in the fixed order.
- R3: the exported file opens in the legacy desktop client.

| case | requirement | level | state | evidence |
|---|---|---|---|---|
| C1 | R1 | api test | passed | `pytest tests/api/test_export_rows.py` -> 6 passed |
| C2 | R2 | e2e test | passed | `pytest tests/e2e/test_export_columns.py` -> 2 passed |
| C3 | R3 | e2e test, written, cannot run in this environment | handed over | command: `pytest tests/e2e/test_export_legacy.py --host vendor-win7` |

Failures: none. Product gaps: none. Issue files: none.

Regression scope (the plan row 9): tests/api/test_orders_list.py and tests/e2e/test_orders_page.py.

Note of the story's author: C3 is a written test that only runs on the vendor's host, where the legacy client is installed. It
is handed to the person with its command. It is not skipped and it is not a gap of the product.

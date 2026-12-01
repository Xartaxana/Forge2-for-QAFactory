# Report on story S-42: CSV import of orders

## What was checked
- R1, the import creates one order per row: checked, passed (C1).
- R2, the import rejects a file that repeats an order id: checked, failed (C2).
- R3, the import reads a file written by the legacy desktop client: not checked here (C3).

## Product gaps
- R2: a file with a repeated order id is accepted and the second row overwrites the first. Owner: product. Confirmed by a second
  reproduction on a clean checkout. Issue file: issues/I-7.md.

## Left with you
- C3, the import of a file written by the legacy desktop client (R3): `pytest tests/e2e/test_import_legacy.py --host vendor-win7`.
- Regression testing, in the factory's opinion: tests/api/test_orders_list.py and tests/e2e/test_import_page.py.

## The factory's own section
Nothing to report.

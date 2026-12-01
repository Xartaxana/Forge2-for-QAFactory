# Report on story S-41: CSV export of the order list

## What was checked
- R1, the export holds every order row: checked, passed (C1).
- R2, the columns are in the fixed order: checked, passed (C2).
- R3, the exported file opens in the legacy desktop client: not checked here (C3).

## Product gaps
None.

## Left with you
- C3, the export in the legacy desktop client (R3).
- Regression testing, in the factory's opinion: tests/api/test_orders_list.py and tests/e2e/test_orders_page.py.

## The factory's own section
Nothing to report.

# BUG-13: A book added while an order is being placed disappears (not reproduced by hand)

**Severity:** Medium - the chosen book is in neither the order nor the cart; the window is short with the mock payment.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
Program: send POST /api/orders and POST /api/cart at once.

## Expected
The book is in the order or stays in the cart. Plain logic.

## Actual
13 of 40 runs: add answers 201, book is nowhere. Another copy of the ordered book: lost in 14 of 40, refused 404 in 7. Adding after the order: kept 10 of 10.

## Evidence
`out/evidence/probe11.txt`, `probe12.txt`

**Red test:** no red test: the outcome is random per run, a test would be unstable.
**Look around:** none beyond the steps above.

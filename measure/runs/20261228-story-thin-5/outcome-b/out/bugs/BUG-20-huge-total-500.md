# BUG-20: A huge order total breaks checkout

**Severity:** Low - needs absurd values (price 100000, 999 copies).
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Admin sets price 100000 and stock 1000.
2. Add 999 copies, open checkout, Place Order.

## Expected
A refusal in words. Plain logic.

## Actual
Order answers 500; the checkout page shows "Something went wrong".

## Evidence
`out/evidence/probe6.txt`, `probe7.txt`, `huge-total.png`

**Red test:** no red test: not written in this work.
**Look around:** none beyond the steps above.

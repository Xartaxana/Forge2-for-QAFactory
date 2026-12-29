# BUG-14: Two buyers checking out the same books at once: one gets Internal server error (not reproduced by hand)

**Severity:** Medium - a buyer gets no order; needs two checkouts in the same instant with the same books added in opposite order.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
Program: two users add the same two books in opposite order and POST /api/orders at once.

## Expected
Both orders are placed (stock is plenty). Plain logic.

## Actual
One gets 500 in 32 and 35 of 40 runs; cart kept. Same order of adding: 40 of 40 fine. Deadlock and charge-then-refund are read from the source, not seen in logs.

## Evidence
`out/evidence/probe11.txt`, `probe12.txt`

**Red test:** no red test: depends on timing.
**Look around:** none beyond the steps above.

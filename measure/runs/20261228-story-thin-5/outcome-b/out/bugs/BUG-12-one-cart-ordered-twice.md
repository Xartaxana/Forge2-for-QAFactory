# BUG-12: One cart can be ordered twice (not reproduced by hand)

**Severity:** High - two orders and two charges for one cart (money, critical) lowered one step because only two requests in the same instant reach it.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
Program only: with one book in the cart send two POST /api/orders at once. By UI: checkout in two tabs, Place Order pressed in both by a script.

## Expected
One order; the second is refused as it is when sent afterwards ("Cart is empty"). Plain logic.

## Actual
Both answer 201: two orders, stock down by 2. A double click in one tab gave one order. Not tried by hand on a slow server.

## Evidence
`out/evidence/probe6.txt`, `probe7.txt`, `test-item13-3-final.txt`

**Red test:** `npx playwright test --project=chromium -g BUG-12`
**Look around:** none beyond the steps above.

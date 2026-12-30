# BUG-25: A deleted book disappears from the cart without saying which one

**Severity:** Low - rare admin action; the shopper may not notice the loss.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Put two books in the cart.
2. An admin deletes one.
3. Reload the cart.

## Expected
The book may leave the cart, but the shopper is told which one. Source: product owner's answer 3 (answer:r-xxxxxxxx/1).

## Actual
One line is gone, no message. Seen once by script and again by the test.

## Evidence
`out/evidence/answers-probe.txt` (c-deleted-book), `c-deleted-book.png`

**Red test:** tests/e2e/cart/cart-rules.spec.ts BUG-25. Run `npx playwright test -g "BUG-25" --project=chromium`.
**Look around:** A changed price is shown as the new price: correct per answer 3.

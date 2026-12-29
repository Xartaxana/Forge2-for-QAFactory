# BUG-24: Checkout opened with short stock shows an empty order summary

**Severity:** Medium - no sum, no explanation left on the page once the message is gone.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Put 5 copies of a book in the cart.
2. An admin lowers its stock to 2.
3. Open checkout and wait 5 seconds.

## Expected
The page shows the sum of the order again or says that it could not be loaded; the reason is clear. Source: product owner's answer 2 (answer:r-xxxxxxxx/1).

## Actual
"Order Summary" heading with nothing under it; the only reason was a message that is gone within 5 s; Place Order stays active (not a bug by itself). When the refusal comes from pressing Place Order on an already loaded page, the earlier sum stays. Seen once by script and again by the test.

## Evidence
`out/evidence/answers-probe.txt`, `b-refused-on-load-5s.png`, `b-refused-place-order.png`

**Red test:** tests/e2e/cart/cart-rules.spec.ts BUG-24. Run `npx playwright test -g "BUG-24" --project=chromium`.
**Look around:** No order was created in either case.

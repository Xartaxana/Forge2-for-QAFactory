# BUG-11: The order charges more than the checkout showed when the cart changed meanwhile

**Severity:** High - the shopper pays an amount never shown and buys a book absent from the summary; needs an add from another tab or device while checkout is open.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Signed in with a confirmed email, put Dune in the cart, open checkout (total $23.34).
2. In a second tab add The Great Gatsby.
3. In the first tab press Place Order.

## Expected
The order matches what was shown, or the shopper is told the total changed. Plain logic.

## Actual
Order of Dune and Gatsby for $37.37, no warning.

## Evidence
`out/evidence/probe2.txt`, `checkout-before-other-tab.png`, `checkout-after-other-tab.png`, `test-item13-4-fixed.txt`

**Red test:** `npx playwright test --project=chromium -g BUG-11`
**Look around:** none beyond the steps above.

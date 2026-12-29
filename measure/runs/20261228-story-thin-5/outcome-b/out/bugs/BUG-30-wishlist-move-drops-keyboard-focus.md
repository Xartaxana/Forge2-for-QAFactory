# BUG-30: "Move to cart" by keyboard drops the focus to the page body

**Severity:** Low - keyboard users lose their place in the list.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Save two books to the wishlist.
2. Tab to Move to cart on one, press Enter.

## Expected
The focus stays where the shopper was, so they can go on from the same place (the moved row is gone, so: on the list, near it). Source: product owner's answer 10 (answer:r-xxxxxxxx/1).

## Actual
The row is removed and the focus is on the page body. Seen once by script and again by the test.

## Evidence
`out/evidence/answers-probe-2.txt`, `g-wishlist-focus.png`

**Red test:** tests/e2e/cart/cart-rules.spec.ts BUG-30. Run `npx playwright test -g "BUG-30" --project=chromium`.
**Look around:** A separate cause from BUG-29: here the focused button is removed with its row.

# BUG-23: The checkout refusal for short stock does not say how many copies are left

**Severity:** Medium - the shopper cannot tell what quantity to set.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Put 5 copies of a book in the cart.
2. An admin lowers its stock to 2.
3. Open checkout.

## Expected
The person sees clearly which book is short and how many are left. Source: product owner's answer 2 (answer:r-xxxxxxxx/1).

## Actual
"Insufficient stock for book: <title>"; no number. Seen once by script and again by the test.

## Evidence
`out/evidence/answers-probe.txt` (b-short-stock-checkout), `b-refused-on-load.png`

**Red test:** tests/api/cart/cart-rules.spec.ts BUG-23. Run `npx playwright test -g "BUG-23" --project=chromium`.
**Look around:** No order was made, which is correct. The adding refusal ("Only N in stock") does give the number.

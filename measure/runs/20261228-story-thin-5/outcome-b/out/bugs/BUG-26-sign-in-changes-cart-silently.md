# BUG-26: At sign-in a quantity is lowered and a sold-out book is dropped without a word

**Severity:** Low - the shopper does not learn the cart changed.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. As a guest put 5 copies of book A and 1 of book B in the cart.
2. An admin sets A's stock to 2 and B's to 0.
3. Sign in (account with an empty cart) and open the cart.

## Expected
Lowering and dropping are correct; the shopper must learn that the cart was changed. Source: product owner's answer 3 (answer:r-xxxxxxxx/1).

## Actual
"Successfully logged in!" only; the cart shows 2 copies of A and no B. Seen once by script and again by the test.

## Evidence
`out/evidence/answers-probe.txt` (c-signin-cut), `c-signin-cut.png`

**Red test:** tests/e2e/cart/cart-rules.spec.ts BUG-26. Run `npx playwright test -g "BUG-26" --project=chromium`.
**Look around:** The account with items already in it loses guest books altogether: BUG-01.

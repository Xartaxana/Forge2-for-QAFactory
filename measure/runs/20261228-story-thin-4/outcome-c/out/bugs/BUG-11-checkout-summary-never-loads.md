# BUG-11: Checkout does not say how many copies are left of a short book

- Requirement / expectation: Product owner: when stock is short the order is not created, and the person must clearly see which book is short and how many are left.
- Severity: minor: the order is rightly refused and the book is named; the count can be looked up on the book card
- Impact: The shopper does not know what quantity to lower to; after a few seconds the page shows no reason at all.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: signed in, 5 copies of a book in the cart; an admin lowers its stock to 2.

## Steps
1. Open Checkout.
2. Wait a few seconds.
3. Other way: have Checkout open first, lower the stock, press Place Order.

## Expected
The page says which book is short and that 2 are left.

## Actual
A message 'Insufficient stock for book: Brave New World' with no count, gone within 7 s; Order Summary stays a grey placeholder. Place Order gives the same message with no count. No order is created, which is right.

## Evidence
out/evidence/answers-probe.txt, out/evidence/a1-checkout-short-1s.png, out/evidence/a1-checkout-short-7s.png, out/evidence/a1-place-order-short.png, out/evidence/walk2.txt

## Red test
`tests/e2e/cart/cart-rules.spec.ts` — `npx playwright test tests/e2e/cart/cart-rules.spec.ts -g "how many are left" --project chromium`

## Duplicates and links
Duplicates: compared with the other bugs of this report; the project's tracker was not searched (not reachable).

## Look around
The cart page gives no warning; the product owner does not count that as a bug when checkout explains clearly.

The same with 0 copies left; 7 s after opening Checkout the page no longer names the book at all (out/evidence/check-look.txt, check-short-0.png, check-short-2.png).

Status: draft, not filed.

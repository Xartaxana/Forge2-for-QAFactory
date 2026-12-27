# BUG-18: A book priced 0 can be saved and added to the cart, but ordering it gives "Internal server error"

- Requirement / expectation: Plain logic: a book the shop accepts at price 0 (the admin form and docs/openapi.json allow it) can be ordered, or the price is refused.
- Severity: minor: needs a free book ordered alone; together with a paid book the order goes through
- Impact: The shopper cannot get the free book and is told only that the server failed.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: an admin has saved a book with price 0.

## Steps
1. As a signed-in shopper add the free book to the cart.
2. Open Checkout (Total $0.00), fill the form, press Place Order.

## Expected
The order is placed.

## Actual
"Internal server error"; the cart is kept. Control: price 0.01 orders; a free and a paid book together order (201).

## Evidence
out/evidence/ui11.txt, out/evidence/ui10.txt, out/evidence/u10-free-order.png, out/evidence/probe-final2.txt, out/evidence/run6.txt

## Red test
`tests/api/cart/cart-consumers.spec.ts` — `npx playwright test tests/api/cart/cart-consumers.spec.ts -g "a free book" --project chromium`

## Duplicates and links
Duplicates: compared with the other bugs of this report; the project's tracker was not searched (not reachable).

## Look around
Read in code: the payment step throws on an amount of 0.

Status: draft, not filed.

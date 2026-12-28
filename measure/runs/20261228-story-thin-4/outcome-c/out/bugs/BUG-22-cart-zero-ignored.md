# BUG-22: Typing 0 as the quantity on the cart page is ignored without a message

- Requirement / expectation: Product owner: a quantity outside 1..min(stock, 999) is refused with a clear message.
- Severity: minor: the cart keeps the old quantity, nothing is lost
- Impact: The shopper gets no answer and does not learn that Remove is the way to take the book out.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: a book with quantity 2 in the cart.

## Steps
1. Open Cart.
2. Select the quantity and type 0.

## Expected
A message that the quantity must be at least 1.

## Actual
The field stays 2, no message.

## Evidence
out/evidence/answers-probe.txt, out/evidence/a5-cart-zero.png

## Red test
`tests/e2e/cart/cart-rules.spec.ts` — `npx playwright test tests/e2e/cart/cart-rules.spec.ts -g "0 on the cart page" --project chromium`

## Duplicates and links
Duplicates: compared with the other bugs of this report; the project's tracker was not searched (not reachable).

## Look around
Typing above stock shows "Only N in stock". The server refuses 0 with a message, but the page does not send it.

Status: draft, not filed.

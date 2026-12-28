# BUG-19: Repeated adds push a cart line past 999 copies

- Requirement / expectation: Product owner: a line holds 1 up to the stock and at most 999; beyond that the add is refused with a clear message and nothing is added.
- Severity: minor: needs 1000 or more copies in stock
- Impact: The shop accepts a line it forbids, and the shopper cannot step it down with the arrows.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: a book with stock 5000.

## Steps
1. On the book page enter 999 and Add to Cart.
2. Add 1 more.

## Expected
The second add is refused with a message; the line stays 999.

## Actual
Accepted; the line holds 1000 (two adds of 999 give 1998). Lowering by one is then refused with "Quantity must be at most 999". An order of 1000 copies is accepted.

## Evidence
out/evidence/answers-probe.txt, out/evidence/ui7.txt, out/evidence/u7-over999.png, out/evidence/probe-final2.txt

## Red test
`tests/api/cart/cart.spec.ts` — `npx playwright test tests/api/cart/cart.spec.ts -g "past 999" --project chromium`

## Duplicates and links
Duplicates: compared with the other bugs of this report; the project's tracker was not searched (not reachable).

## Look around
One request above 999 is refused; a change on the cart page is capped at 999.

On screen: with 999 in the line, the book page's Add to Cart answers "Book added to cart" and the line holds 1000 (out/evidence/check-look.txt, check-over-999.png). 998 plus 1 is rightly accepted; setting 1000 on the cart page is rightly refused.

Status: draft, not filed.

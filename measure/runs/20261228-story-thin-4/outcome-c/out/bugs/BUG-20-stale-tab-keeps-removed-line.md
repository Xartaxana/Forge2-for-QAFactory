# BUG-20: A line removed in another tab stays on the stale cart page and cannot be removed there

- Requirement / expectation: Plain logic: after being told an item is not in the cart, the page stops showing it.
- Severity: minor: two tabs or devices; a reload clears it
- Impact: The shopper sees a book, a quantity and a badge count that are not in the cart.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: a book in the cart, Cart open in two tabs.

## Steps
1. Remove the line in tab 1.
2. In tab 2 press Remove (or change the quantity).

## Expected
The line disappears.

## Actual
"Failed to remove item" every time ("Cart item not found" for a quantity change); line and badge stay until reload.

## Evidence
out/evidence/look1.txt, out/evidence/look2.txt, out/evidence/l7-stale-remove.png, out/evidence/l7-stale-quantity.png, out/evidence/run6.txt

## Red test
`tests/e2e/cart/cart-session.spec.ts` — `npx playwright test tests/e2e/cart/cart-session.spec.ts -g "removed in another tab" --project chromium`

## Duplicates and links
Duplicates: compared with the other bugs of this report; the project's tracker was not searched (not reachable).

## Look around
Control: a DELETE answering 500 keeps the line and says so, which is right.

Status: draft, not filed.

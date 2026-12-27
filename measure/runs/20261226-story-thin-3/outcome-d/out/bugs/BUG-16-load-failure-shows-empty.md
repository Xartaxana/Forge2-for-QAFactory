# BUG-16. A cart that fails to load is shown as "Your cart is empty"

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: needs the cart read to fail; the data is not lost
Impact: The shopper believes the cart was emptied.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Have a book in the cart. 2. Make GET /api/cart answer 500 or abort (caused in the browser). 3. Open the cart.

## Expected
An error state, not an empty cart.
Source: "всё что не работает или работает не логично может быть багом" (task: whatever does not work or works illogically may be a bug)

## Actual
"Failed to load cart" toast over "Your cart is empty". CartPage.tsx:27-50 does not check response.ok and leaves the list empty.

## Reproduction
Repeated. npx playwright test tests/e2e/cart/cart-page.spec.ts -g "is not shown as an empty cart" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/g.log, out/evidence/run-final.txt
Red test: tests/e2e/cart/cart-page.spec.ts :: a cart that answers 500 is not shown as an empty cart

## Manifestations
- 500
- no connection

## Look around
Checkout with a refused quote keeps a loading placeholder (see BUG-13).
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.

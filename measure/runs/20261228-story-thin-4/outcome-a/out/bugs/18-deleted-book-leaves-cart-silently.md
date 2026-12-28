# A book deleted by the admin disappears from the cart without a word

Requirement and source: Product owner: "Taking a deleted book out of the cart is fine, but not silently: the shopper must be told which book was removed."
Severity: minor: nothing is charged wrongly; deleting a book that sits in a cart is uncommon
Impact: A shopper loses a chosen book and can order without noticing it is missing.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test on fresh data); the steps have not been walked by hand.

## Start
A cart with 2 copies of book A and 1 copy of book B.

## Steps
1. As admin delete book A.
2. Open the shopper's cart.

## Expected
The shopper is told that book A was removed.

## Actual
The cart shows B only ("1 title, 1 copy"); A is named nowhere and there is no message.

## Evidence
out/evidence/runs/run10.log, out/evidence/answers/deleted-book-cart.png; out/evidence/second-look/sc-7.txt.

## Red test
`tests/e2e/cart/cart-page.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/cart-page.spec.ts -g "deleted book left"`; output: out/evidence/runs/run10.log

## Manifestations
Guest and signed-in carts.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
The cart itself stays usable and can be ordered.

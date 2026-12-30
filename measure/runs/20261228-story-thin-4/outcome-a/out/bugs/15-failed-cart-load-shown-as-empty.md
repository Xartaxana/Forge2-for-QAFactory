# A cart that failed to load is shown as "Your cart is empty"

Requirement and source: Plain logic (the request: illogical behaviour is a bug): the page states something false about the shopper's cart.
Severity: minor: a false statement that a reload cures; needs a server error on the cart request. A shopper who believes it can add the books again and double the quantity
Impact: A shopper is told their books are gone.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run and an independent reader of it (scripted browser and API on fresh data); no person has repeated it by hand.

## Start
A cart with 2 copies of a book. GET /api/cart is made to answer 500 (a caused failure).

## Steps
1. Open the cart.

## Expected
An error saying the cart could not be loaded, with a way to retry; no claim that it is empty.

## Actual
"Your cart is empty", "0 ITEMS", "Browse Books"; a "Failed to load cart" notice that is gone within 6 s. The server still holds the 2 copies.

## Evidence
out/evidence/repair/look.log, out/evidence/repair/C-cart-500.png, out/evidence/repair/C-cart-500-later.png; out/evidence/runs/run9.log.

## Red test
`tests/e2e/cart/cart-page.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/cart-page.spec.ts -g "failed to load"`; output: out/evidence/runs/run9.log

## Manifestations
One: the cart page.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
A 500 on the book details request shows "Something went wrong" instead (an honest error, not filed).

# Wishlist says "Moved to cart" although the book stays in the wishlist

Requirement and source: Product owner: a server error is never shown as success; a move that gets one leaves the book in the wishlist and says why.
Severity: minor: the copy is in the cart and nothing is lost; the wishlist is wrong until reload; needs a server error on one call
Impact: A shopper believes the book moved; on return it is still saved, and moving it again adds a second copy.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run and an independent reader of it (scripted browser and API on fresh data); no person has repeated it by hand.

## Start
A signed-in shopper with a saved book. DELETE /api/wishlist/{bookId} is made to answer 500 (a caused failure).

## Steps
1. Open the wishlist. 2. Press Move to cart. 3. Reload.

## Expected
No success claim; the shopper is told the move did not finish and the row stays.

## Actual
"Moved to cart" and the row disappears; after reload the book is back in the wishlist and 1 copy is in the cart.

## Evidence
out/evidence/repair/look.log, out/evidence/repair/D-move.png, out/evidence/repair/D-reload.png; out/evidence/runs/run9.log.

## Red test
`tests/e2e/cart/add-ways.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/add-ways.spec.ts -g "wishlist removal fails"`; output: out/evidence/runs/run9.log

## Manifestations
One: the move button.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
A 500 on the add half of the move is shown as an error (passes).

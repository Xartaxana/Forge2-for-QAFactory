# An add made while the connection drops is never completed

Requirement and source: Product owner: "If the connection drops while a product is being added, the system must complete the action." and "the add must still be carried out on the next visit."
Severity: major: connections drop routinely on phones; the chosen book is missing, and from the wishlist nothing is said
Impact: A shopper's chosen book never reaches the cart.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
A signed-in shopper on the catalog, a book page or the wishlist.

## Steps
1. Cut the connection (in the test: the add request is made to fail, a caused failure).
2. Press Add to Cart or Move to cart.
3. Restore the connection, wait; or reload or close the page first and come back.

## Expected
The book is in the cart once, in the chosen quantity.

## Actual
Nothing is retried. Card and book page say "Failed to add book to cart"; the wishlist move shows nothing and throws an uncaught "Failed to fetch".

## Evidence
out/evidence/look1/t8-wishlist-offline.png, out/evidence/look1/t8-card-offline.png, out/evidence/look1/look2.log; out/evidence/runs/run8.log.

## Red test
`tests/e2e/cart/lost-connection.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/lost-connection.spec.ts -g "is completed"`; output: out/evidence/runs/run8.log

## Manifestations
Catalog card; book page; wishlist move; page reloaded; page closed (rows kept: a partial fix could leave any of them).

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
A server error 500 is told correctly; a connection lost after the server applied the add does not double it.

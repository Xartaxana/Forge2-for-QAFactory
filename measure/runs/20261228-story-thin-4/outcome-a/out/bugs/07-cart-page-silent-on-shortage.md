# Cart page says nothing when a book in the cart is short or out of stock

Requirement and source: Product owner: "say at that book that there is not enough stock and how many copies are available ... If no copies are left, the page should say the book is out of stock."
Severity: major: the shopper meets the problem only when the order is refused; stock running short is ordinary in a shop
Impact: A shopper fills in checkout and is refused at payment without having been warned.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
A cart with 4 copies of a book whose stock then drops to 2 (or 0).

## Steps
1. Open the cart.

## Expected
The line stays 4 and says 2 are available (or out of stock).

## Actual
The line shows price, quantity and subtotal only.

## Evidence
out/evidence/look1/t7-shortage.png, out/evidence/look1/look.log; out/evidence/runs/run8.log.

## Red test
`tests/e2e/cart/cart-page.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/cart-page.spec.ts -g "below the line quantity"`; output: out/evidence/runs/run8.log

## Manifestations
Stock 2; stock 0.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
Lowering and removing work; the order above stock is refused and names the book.

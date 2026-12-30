# Cart page: a two-digit quantity cannot be typed, 12 is saved as 1

Requirement and source: API description "Set the quantity of a cart item" and the confirmed requirement: an accepted value is what the shopper typed.
Severity: major: every typed two-digit change stores a wrong amount; the arrows are the way round, one step at a time
Impact: A shopper who types 12 has 1 copy in the cart.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
A cart with 4 copies of a book with stock 30.

## Steps
1. Select the quantity.
2. Type 1, then 2, at a normal pace.

## Expected
Quantity 12.

## Actual
The page reloads after the first key, focus is lost, 1 is stored and the 2 goes nowhere.

## Evidence
out/evidence/look1/t7-keyed-12.png, out/evidence/look1/look.log; out/evidence/runs/run8.log.

## Red test
`tests/e2e/cart/cart-page.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/cart-page.spec.ts -g "two-digit quantity"`; output: out/evidence/runs/run8.log

## Manifestations
Any quantity of two digits or more.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
Arrows work (4 to 10 one at a time, then 3 quick presses down to 7). Deleting the content is refused at once with "Valid quantity is required" and the old value returns, so it cannot be cleared and retyped. Setting the whole value in one step by the automation works; pasting by hand was not tried. Evidence: out/evidence/repair/look.log, F-cleared.png, F-arrows.png.

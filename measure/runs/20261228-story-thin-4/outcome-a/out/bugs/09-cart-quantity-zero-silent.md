# Cart page: quantity 0 is put back with no reason

Requirement and source: Confirmed requirement: "over stock or invalid input is refused with a reason and the shown value stays true".
Severity: minor: nothing wrong is stored
Impact: A shopper who types 0 to drop a book sees the old number return and is not told to use Remove.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
A cart with 4 copies.

## Steps
1. Replace the quantity with 0.

## Expected
A reason is given.

## Actual
The value returns to 4 silently.

## Evidence
out/evidence/runs/run8.log.

## Red test
`tests/e2e/cart/cart-page.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/cart-page.spec.ts -g "quantity 0 on the cart page"`; output: out/evidence/runs/run8.log

## Manifestations
Value 0.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
31 with stock 30 is refused with a message.

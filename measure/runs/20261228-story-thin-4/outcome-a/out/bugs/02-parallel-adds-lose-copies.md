# Adds of the same book sent at the same moment are reported as done but copies are lost (not reproduced by hand)

Requirement and source: API description: "Add a book. Quantity is added to what is already in the cart."; a counted add must be kept.
Severity: minor: copies are lost, but only requests sent in the same instant do it; five quick clicks at human pace all counted
Impact: A shopper adding from two tabs or a retrying client ends with fewer copies than were confirmed.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
A signed-in account; a book with stock 100 not yet in its cart.

## Steps
Only a program makes this step: send 10 POST /api/cart {bookId, quantity 1} at the same moment, then read GET /api/cart.
The person's way (two tabs, Add to Cart pressed together) was not tried by hand: it cannot be timed.

## Expected
One line of 10.

## Actual
All 10 answer 201; the line holds 2 to 5. On an existing line 5 adds answer 201 and 2 or 3 are stored. Part of the requests for a new line can get 409 {"error":"Already exists"}, guest and signed-in alike (seen in every stock 3 round of run9).

## Evidence
out/evidence/look1/look.log, out/evidence/look1/look2.log, out/evidence/look1/look8.log; out/evidence/runs/run8.log. Reproduced in every run.

## Red test
`tests/api/cart/cart.api.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/api/cart/cart.api.spec.ts -g "parallel adds on"`; output: out/evidence/runs/run8.log

## Manifestations
New line; existing line (separate row: fixing one can leave the other); 409 on a new line. Guest and signed-in rows are both red in out/evidence/runs/run9.log.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
Stock was never exceeded and no 5xx was seen.

# POST /api/cart with a very large bookId answers 500

Requirement and source: API description: invalid input answers VALIDATION_ERROR, an unknown book 404 BOOK_NOT_FOUND.
Severity: minor: only a hand-made request reaches it; nothing is stored
Impact: A client program gets "Internal server error" instead of being told its input is wrong.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
Any visitor.

## Steps
Only a program makes this step: POST /api/cart {"bookId":2147483648,"quantity":1}.

## Expected
A 4xx answer.

## Actual
500 {"error":"Internal server error","code":"INTERNAL_ERROR"}; cart unchanged.

## Evidence
out/evidence/look1/look.log; out/evidence/runs/run8.log.

## Red test
`tests/api/cart/cart.api.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/api/cart/cart.api.spec.ts -g "larger than any id"`; output: out/evidence/runs/run8.log

## Manifestations
One input.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
Other invalid ids and quantities are refused with 400/404.

# BUG-11. Cart and book calls with an id above 2147483647 answer 500 instead of a client error

Severity: minor - a client error is answered as a server error and logged as one; no data effect, nobody is hurt, only a hand-made request reaches it (a page never sends such an id): the lowest step.
Status: draft; reproduced by me: tests/api/cart/cart-ids.spec.ts, 2 red, 1 green control (run-3.txt); also checkers' calls (3 of 3 call forms). Build: the product names no build. Stand: local.

## Expected and source
Plain logic + `docs/openapi.json`: the calls document 400/404 answers; the id 2147483647 answers 404, so one above should too.

## Steps (start: any state)
1. `POST /api/cart` with `{"bookId":2147483647,"quantity":1}` -> 404 (control).
2. The same with `2147483648` -> 500 `{"error":"Internal server error","code":"INTERNAL_ERROR"}`.
Same for `PUT` and `DELETE /api/cart/2147483648`, and `GET /api/books/2147483648` and `/9999999999`.

## Actual
500 INTERNAL_ERROR for every id above the limit (one root cause: the number reaches the database as a 32-bit integer unchecked).

## Evidence
out/evidence/checks/design10.txt (P2), design12.txt, api-look-b.txt; out/evidence/run-3.txt.
Red test: tests/api/cart/cart-ids.spec.ts -- `NODE_ENV=prod npx playwright test tests/api/cart/cart-ids.spec.ts --project=chromium` (2 fail, control passes).
Origin: cannot be established. Duplicates: not searched: tracker unreachable. Look around: quantities 0, 1000, 2147483648, -1, 2.5, "2", null, true all refused correctly.

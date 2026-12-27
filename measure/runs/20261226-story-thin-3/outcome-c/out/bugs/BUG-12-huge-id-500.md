# BUG-12: A too large book or cart item id answers 500

- Requirement / expectation: README: errors look like { error, code }; plain logic: bad input is a 4xx.
- Severity: minor: only a hand-made request reaches it, nothing is damaged
- Impact: An API client gets 'Internal server error' for its own bad input.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: any.

## Steps
1. POST /api/cart {"bookId":3000000000,"quantity":1} (program only).
2. DELETE /api/cart/99999999999.

## Expected
400 or 404.

## Actual
500 INTERNAL_ERROR for both. The same for PUT /api/cart/99999999999, POST /api/wishlist with bookId 3000000000, DELETE /api/wishlist/99999999999, and POST /api/cart with bookId 9007199254740991, the maximum the published description allows (out/evidence/api5.txt).

## Evidence
out/evidence/api-probe.txt

## Red test
`tests/api/cart/cart.spec.ts` — `npx playwright test tests/api/cart/cart.spec.ts -g "out of range" --project chromium`

## Duplicates and links
Duplicates: the other bugs of this run have different causes; the project's tracker was not searched (not reachable).

## Look around
Zero, negative, fractional, text and missing values are refused with 400.

Second test (change of a cart line): `tests/api/cart/cart-consumers.spec.ts` — `npx playwright test tests/api/cart/cart-consumers.spec.ts -g "huge cart line id" --project chromium`

Status: draft, not filed; seen only by this run.

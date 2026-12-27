# BUG-4: Simultaneous adds of one book are lost or refused (not reproduced by hand)

- Requirement / expectation: Plain logic: every add answered "added" is in the cart. Product owner: two quick adds lose nothing and add nothing beyond the clicks made.
- Severity: minor: only a program or two tabs in the same instant reaches it
- Impact: Copies the server confirmed are missing from the cart.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: a guest with 1 copy of a book (stock 15) in the cart.

## Steps
1. Send 5 POST /api/cart {bookId, quantity:1} at once (program only; not tried by hand).
2. GET /api/cart.

## Expected
Quantity 6.

## Actual
All 5 answer 201, quantity is 3. When the book is not yet in the cart, the extra simultaneous requests answer 409 'Already exists' instead of adding.

## Evidence
out/evidence/api-probe2.txt, out/evidence/api-probe.txt, out/evidence/run2.txt

## Red test
`tests/api/cart/cart.spec.ts` — `npx playwright test tests/api/cart/cart.spec.ts -g "simultaneous adds" --project chromium`

## Duplicates and links
Duplicates: the other bugs of this run have different causes; the project's tracker was not searched (not reachable).

## Look around
Stock was never exceeded. A double click on a card with a human pause adds 2 correctly.

The automated test now tries the race five times: a single attempt passed once (out/evidence/check-run12.txt) and fails over five (check-run13.txt).

Status: draft, not filed; seen only by this run.

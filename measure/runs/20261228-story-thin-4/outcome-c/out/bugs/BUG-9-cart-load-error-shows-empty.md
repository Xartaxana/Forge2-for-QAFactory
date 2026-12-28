# BUG-9: When the cart cannot be loaded the page says 'Your cart is empty'

- Requirement / expectation: Plain logic: an error is not reported as empty data.
- Severity: minor: only on a server failure; reload recovers
- Impact: The shopper believes their cart was lost.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: a book in the cart; the cart request answers 500 (caused by the test).

## Steps
1. Open Cart while GET /api/cart fails.

## Expected
An error state, without claiming the cart is empty.

## Actual
'Failed to load cart' toast, and the page permanently shows 'Your cart is empty' with 'Browse Books'.

## Evidence
out/evidence/walk.txt, out/evidence/cart-load-500.png

## Red test
`tests/e2e/cart/add-to-cart.spec.ts` — `npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "failed cart load" --project chromium`

## Duplicates and links
Duplicates: the other bugs of this run have different causes; the project's tracker was not searched (not reachable).

## Look around
Add and quantity-change failures show a message and keep the data.

Second trigger: with two lines, if loading one book answers 500 (caused by the test) the whole cart page becomes "Something went wrong"; Try again recovers (out/evidence/l6-cart-one-book-500.png, out/evidence/look3.txt).

Status: draft, not filed; seen only by this run.

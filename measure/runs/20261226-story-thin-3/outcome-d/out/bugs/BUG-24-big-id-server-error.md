# BUG-24. Ids above 2147483647 answer 500 Internal server error on cart and neighbouring routes

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: only a hand-made request reaches it; nothing is changed
Impact: API clients get a server error instead of a refusal; error monitoring fills with false server faults.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. POST /api/cart with {"bookId":3000000000,"quantity":1} (a program step).

## Expected
A 4xx refusal (BOOK_NOT_FOUND or VALIDATION_ERROR).
Source: docs/openapi.json error answers for the cart; common practice: invalid input is not a server error

## Actual
500 INTERNAL_ERROR. schemas.ts addToCartSchema and handler.ts parseId accept integers above the 32-bit column range.

## Reproduction
Repeated: look, suite, probe. npx playwright test tests/api/cart/cart-add.spec.ts -g "inside the documented range but unknown" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/c.log, out/evidence/run-final.txt, out/evidence/reds/bigid.log
Red test: tests/api/cart/cart-add.spec.ts :: a bookId inside the documented range but unknown is refused, not a server error

## Manifestations
- POST /api/cart bookId 2147483648 and 3000000000
- PUT /api/cart/3000000000
- DELETE /api/cart/3000000000
- GET /api/books/3000000000
- POST /api/wishlist bookId 3000000000

## Look around
2147483647 answers 404 correctly (control). Only the add route has a test.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
